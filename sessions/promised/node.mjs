// Compares the files that a library publishes before and after a change with the version of Node.js that it promises.
// It prints what only the finished library needs and what that version does not have.
import { spawnSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join } from 'node:path'

const [promised, before, after] = process.argv.slice(2)
const { parse } = createRequire(import.meta.url)('internal/deps/acorn/acorn/dist/acorn')
const since = JSON.parse(readFileSync(new URL('node.json', import.meta.url), 'utf8'), (key, value) => value?.constructor === Object ? Object.assign(Object.create(null), value) : value)
const parts = (version) => version.split('.').map(Number).concat(0, 0).slice(0, 3)
const newer = (version) => {
  const [a, b] = [parts(version), parts(promised)]
  const i = a.findIndex((n, i) => n !== b[i])
  return i >= 0 && a[i] > b[i]
}
const syntax = parts(promised)[0] < 7 ? 2015 : 2025

function published (root) {
  const done = spawnSync('npm', ['pack', '--dry-run', '--json', '--ignore-scripts', '--offline'], { cwd: root, encoding: 'utf8', env: { PATH: process.env.PATH, HOME: '/tmp', npm_config_update_notifier: 'false' } })
  if (done.status !== 0) throw new Error('npm pack: ' + done.stderr)
  const packed = JSON.parse(done.stdout)
  const [first] = Array.isArray(packed) ? packed : Object.values(packed)
  return first.files.map((file) => file.path).filter((path) => /\.[cm]?js$/.test(path))
}

function walk (node, visit, above = []) {
  visit(node, above)
  for (const [key, value] of Object.entries(node)) {
    for (const child of Array.isArray(value) ? value : [value]) {
      if (typeof child?.type === 'string') walk(child, visit, [...above, { node, key }])
    }
  }
}

const read = (text, sourceType, ecmaVersion) => parse(text, { sourceType, ecmaVersion, allowHashBang: true, allowReturnOutsideFunction: true })

function tree (text, version) {
  let problem
  for (const kind of ['script', 'module']) {
    try {
      return read(text, kind, version)
    } catch (error) {
      if (!problem || error.pos > problem.pos) problem = error
    }
  }
  throw problem
}

const nameOf = (node) => node.computed ? node.property.type === 'Literal' && String(node.property.value) : node.property.name
const imported = (node) => node?.type === 'CallExpression' && node.callee.name === 'require' && typeof node.arguments[0]?.value === 'string' && node.arguments[0].value
const keyOf = (one) => one.key?.name ?? one.key?.value

function needs (root) {
  const out = new Set()
  const files = published(root).map((path) => [path, readFileSync(join(root, path), 'utf8')])
  const trees = []
  for (const [path, text] of files) {
    try {
      tree(text, syntax)
    } catch (error) {
      const line = text.split('\n')[error.loc.line - 1].trim().slice(0, 100)
      out.add(`${path}: Node.js ${promised} cannot read this file: ${error.message.replace(/ \(\d+:\d+\)$/, '')}, at: ${line}`)
    }
    trees.push([path, tree(text, 'latest')])
  }
  const own = new Set()
  for (const [, program] of trees) {
    walk(program, (node) => {
      if (['Property', 'MethodDefinition', 'PropertyDefinition'].includes(node.type) && !node.computed) own.add(keyOf(node))
      if (node.type === 'AssignmentExpression' && node.left.type === 'MemberExpression') own.add(nameOf(node.left))
    })
  }
  for (const [path, program] of trees) inspect(path, program, own, out)
  return out
}

function inspect (path, program, own, out) {
  const modules = new Map()
  const declared = new Set()
  const tested = new Set()
  const used = []
  const module = (name) => {
    if (name.startsWith('node:') && newer('14.18.0')) used.push([name, '14.18.0', name])
    const plain = name.replace(/^node:/, '')
    if (since.modules[plain]) used.push([plain, since.modules[plain], plain])
    return plain
  }
  const part = (from, name) => {
    const full = `${from}.${name}`
    if (since.modules[full]) used.push([full, since.modules[full], name])
  }
  const bind = (pattern, from) => {
    if (pattern.type === 'Identifier') modules.set(pattern.name, from)
    if (pattern.type === 'ObjectPattern') pattern.properties.forEach((one) => one.key && part(from, keyOf(one)))
  }
  const names = (pattern) => {
    if (!pattern) return
    if (pattern.type === 'Identifier') declared.add(pattern.name)
    for (const one of pattern.properties ?? pattern.elements ?? []) names(one?.value ?? one?.argument ?? one)
    names(pattern.left)
  }
  walk(program, (node) => {
    if (node.type === 'VariableDeclarator') {
      names(node.id)
      if (imported(node.init)) bind(node.id, imported(node.init).replace(/^node:/, ''))
    }
    if (/^(Function|ArrowFunction|Class)/.test(node.type)) {
      if (node.id) declared.add(node.id.name)
      node.params?.forEach(names)
    }
    if (node.type === 'CatchClause') names(node.param)
    if (node.type === 'ImportDeclaration') {
      const from = module(String(node.source.value))
      for (const one of node.specifiers) {
        declared.add(one.local.name)
        if (one.imported) part(from, one.imported.name)
        else modules.set(one.local.name, from)
      }
    }
    if (imported(node)) module(imported(node))
  })
  walk(program, (node, above) => {
    const { node: parent, key } = above.at(-1) ?? {}
    const asked = (parent?.type === 'UnaryExpression' && ['typeof', '!'].includes(parent.operator)) || key === 'test' || (parent?.type === 'LogicalExpression' && key === 'left')
    if (node.type === 'Identifier') {
      const named = (parent?.type === 'MemberExpression' && key === 'property' && !parent.computed) || (key === 'key' && !parent.computed) || key === 'label'
      if (named || declared.has(node.name)) return
      if (asked) tested.add(node.name)
      if (since.globals[node.name] && !(parent?.type === 'UnaryExpression' && parent.operator === 'typeof')) used.push([node.name, since.globals[node.name], node.name])
    }
    if (node.type === 'BinaryExpression' && node.operator === 'in' && node.left.type === 'Literal') tested.add(String(node.left.value))
    if (node.type !== 'MemberExpression') return
    const name = nameOf(node)
    const from = node.object.type === 'Identifier' ? node.object.name : ''
    if (asked) tested.add(name)
    const origin = modules.get(from) ?? (imported(node.object) || '').replace(/^node:/, '')
    if (origin) part(origin, name)
    else if (['process', 'Buffer'].includes(from) && !declared.has(from)) part(from === 'process' ? 'process' : 'buffer.Buffer', name)
    else if (since.statics[`${from}.${name}`] && !declared.has(from)) used.push([`${from}.${name}`, since.statics[`${from}.${name}`], name])
    else if (since.methods[name] && !own.has(name) && parent?.type === 'CallExpression' && key === 'callee') used.push([`.${name}()`, since.methods[name], name])
  })
  for (const [what, version, name] of used) {
    if (newer(version) && !tested.has(name)) out.add(`${path}: ${what} came with Node.js ${version}`)
  }
}

const had = needs(before)
for (const need of needs(after)) {
  if (!had.has(need)) console.log(need)
}
