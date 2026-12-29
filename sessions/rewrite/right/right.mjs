// Finds the places of the JavaScript and TypeScript jobs with the TypeScript compiler, so that no tool under test decides what is right.
import { readdirSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join, relative } from 'node:path'

const [job, root, compiler] = process.argv.slice(2)
const ts = createRequire(import.meta.url)(compiler)

const files = readdirSync(root, { recursive: true, withFileTypes: true })
  .filter((f) => f.isFile() && /\.(js|mjs|cjs|ts|mts)$/.test(f.name))
  .map((f) => join(f.parentPath, f.name)).filter((f) => !/\/(node_modules|dist|\.git)\//.test(f)).sort()
const program = ts.createProgram(files, { allowJs: true, noEmit: true, target: 99, module: 199, allowImportingTsExtensions: true, skipLibCheck: true, strict: true, types: [] })
const types = program.getTypeChecker()

const texts = (nodes) => nodes.map((n) => n.getText())
const swap = ([a, b, ...rest]) => [b, a, ...rest].join(', ')

function parameters (node, free) {
  return { from: node.parameters[0].getStart(), to: node.parameters.at(-1).getEnd(), text: swap(texts(node.parameters)), free }
}

function swapped (node, name, free) {
  if (ts.isCallExpression(node) && node.expression.getText() === name) return { text: `${name}(${swap(texts(node.arguments))})`, free }
  if (ts.isFunctionDeclaration(node) && node.name?.text === name) return parameters(node, free)
}

function onError (node) {
  if (ts.isCallExpression(node)) {
    const name = node.expression.getText()
    if (!/(^|\.)onError$/.test(name)) return
    const kind = types.getTypeAtLocation(node.expression).aliasSymbol?.name
    if (kind === 'ComposeErrorHandler' || kind === 'FlowScalarErrorHandler') return swapped(node, name, kind !== 'ComposeErrorHandler')
  }
  if (ts.isTypeAliasDeclaration(node) && ['ComposeErrorHandler', 'FlowScalarErrorHandler'].includes(node.name.text)) {
    return parameters(node.type, node.name.text !== 'ComposeErrorHandler')
  }
  if (ts.isArrowFunction(node) && node.parameters.length > 2 && node.parameters[1].getText() === 'code') {
    return parameters(node, node.parameters[0].getText() === 'rel')
  }
}

function includes (node) {
  if (!ts.isBinaryExpression(node) || !ts.isCallExpression(node.left)) return
  const { expression: callee, arguments: args } = node.left
  if (!ts.isPropertyAccessExpression(callee) || callee.name.text !== 'indexOf' || args.length !== 1) return
  const compared = `${node.operatorToken.getText()} ${node.right.getText()}`
  const has = { '>= 0': '', '!== -1': '', '> -1': '', '< 0': '!', '=== -1': '!' }[compared]
  const unnamed = compared !== '< 0' && !node.getSourceFile().fileName.includes('/support/')
  if (has !== undefined) return { text: `${has}${callee.expression.getText()}.includes(${args[0].getText()})`, unnamed }
  if (compared === '=== 0') return { text: `${callee.expression.getText()}.startsWith(${args[0].getText()})`, free: true }
}

// "name:1,0" moves the arguments of every function of this name, and "=name:1,0" only of one that is called without an object.
function moved (job) {
  const [, bare, name, numbers] = /^(=?)(\w+):([\d,]+)$/.exec(job)
  const order = numbers.split(',').map(Number)
  const move = (list) => [...order.map((i) => list[i]), ...list.slice(order.length)].join(', ')
  return (node) => {
    if (ts.isCallExpression(node) && node.arguments.length >= order.length) {
      const callee = node.expression
      const called = ts.isIdentifier(callee) ? callee.text : !bare && ts.isPropertyAccessExpression(callee) ? callee.name.text : ''
      if (called !== name) return
      const args = node.arguments
      return { from: args[0].getStart(), to: args.at(-1).getEnd(), text: move(texts(args)) }
    }
    const made = ts.isVariableDeclaration(node) || ts.isPropertyAssignment(node) ? node.initializer : node
    if (made?.parameters?.length >= order.length && node.name?.getText() === name) {
      return { from: made.parameters[0].getStart(), to: made.parameters.at(-1).getEnd(), text: move(texts(made.parameters)) }
    }
  }
}

const jobs = {
  includes,
  'all-includes': (node) => {
    const found = includes(node)
    return found && { ...found, unnamed: undefined }
  },
  'has-own': (node) => {
    if (ts.isCallExpression(node) && node.expression.getText() === 'Object.prototype.hasOwnProperty.call') {
      return { text: `Object.hasOwn(${texts(node.arguments).join(', ')})` }
    }
  },
  'own-has-own': (node) => {
    const found = jobs['has-own'](node)
    return found && { ...found, free: node.getSourceFile().fileName.includes('/bin/') }
  },
  'throw-error': (node) => swapped(node, 'throwError'),
  'on-error': onError,
  'strict-equal': (node) => {
    if (ts.isPropertyAccessExpression(node) && node.getText() === 'assert.equal') return { text: 'assert.strictEqual' }
    if (ts.isObjectBindingPattern(node) && /^require\('node:assert/.test(node.parent.initializer?.getText())) {
      const names = texts(node.elements)
      const kept = names.filter((name) => name !== 'equal' || !names.includes('strictEqual'))
      const both = names.map((name) => name === 'equal' ? 'strictEqual: equal' : name)
      if (names.includes('equal')) return { text: [`{ ${kept.map((name) => name === 'equal' ? 'strictEqual' : name).join(', ')} }`, `{ ${both.join(', ')} }`], free: true }
    }
    const called = ts.isIdentifier(node) && node.text === 'equal' && ts.isCallExpression(node.parent) && node.parent.expression === node
    if (called && /\{[^}]*\bequal\b[^}]*\} = require\('node:assert/.test(node.getSourceFile().text)) return { text: 'strictEqual', free: true }
  },
  'test-fail': (node) => {
    if (ts.isBinaryExpression(node) && node.left.getText() === 'exports.testFail') return parameters(node.right)
    if (ts.isCallExpression(node) && /^\(\S+ \? testFail : test\)$/.test(node.expression.getText())) {
      const [when, [code, expected, options]] = [node.expression.expression.condition.getText(), texts(node.arguments)]
      const [error, tree] = [node.arguments[1].whenTrue.getText(), node.arguments[1].whenFalse.getText()]
      return expected && { text: `if (${when}) testFail(${error}, ${code}, ${options})\n    else test(${code}, ${tree}, ${options})`, open: true }
    }
    return swapped(node, 'testFail')
  }
}

function comments (tree) {
  const found = []
  const visit = (node) => {
    if (ts.isJSDoc(node)) return
    const inner = node.getChildren(tree)
    if (inner.length === 0 && node.kind !== ts.SyntaxKind.SyntaxList) found.push(tree.text.slice(node.getFullStart(), node.getStart(tree)))
    inner.forEach(visit)
  }
  visit(tree)
  return found.join('\n').replace(/^#!.*/, '').split(/\s+/).filter(Boolean).join(' ')
}

const find = jobs[job] ?? (job === 'comments' ? undefined : moved(job))
for (const file of files) {
  const tree = program.getSourceFile(file)
  if (job === 'comments') {
    console.log(JSON.stringify({ file: relative(root, file), old: comments(tree) }))
    continue
  }
  const visit = (node) => {
    const found = find(node)
    if (found) {
      const { from = node.getStart(), to = node.getEnd(), text, free, open, unnamed } = found
      const at = Buffer.byteLength(tree.text.slice(0, from))
      console.log(JSON.stringify({ file: relative(root, file), at, old: tree.text.slice(from, to), new: [text].flat(), free: free || undefined, open, unnamed: unnamed || undefined }))
    }
    if (!found || !ts.isCallExpression(node)) ts.forEachChild(node, visit)
  }
  visit(tree)
}
