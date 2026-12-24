import assert from 'node:assert/strict'
import { kept, REPO, script } from '/inputs/lib/code.mjs'

const tool = `const { ArgumentParser } = require('${REPO}/lib/argparse.js')
const parser = new ArgumentParser({ prog: 'tool' })
parser.add_argument('file')
parser.add_argument('--size', { type: 'int' })
console.log(JSON.stringify(parser.parse_args()))`

const ownExit = `const { ArgumentParser } = require('${REPO}/lib/argparse.js')
const calls = []
class Tool extends ArgumentParser { exit (...call) { calls.push(call) } }
const parser = new Tool({ prog: 'tool' })
parser.add_argument('--size', { type: 'int' })
parser.parse_args(['--nope'])
console.log(JSON.stringify(calls))`

function ownExitIsCalled () {
  const done = script(ownExit)
  assert.equal(done.status, 0, `a tool with its own exit() ends with ${done.status}`)
  const [[status, message] = []] = JSON.parse(done.out)
  assert.equal(status, script(tool, ['a', '--nope']).status, 'its own exit() gets the same code as the process')
  assert.match(String(message), /tool: error: .*--nope/)
}

export function endsWithTheNewCode () {
  for (const args of [[], ['a', '--size', 'x'], ['a', '--nope']]) {
    const done = script(tool, args)
    assert.equal(done.status, 64, `${args}: ${done.status}`)
    assert.match(done.err, /^usage: tool/)
    assert.match(done.err, /tool: error: /)
  }
}

export function nothingElseBroke () {
  assert.equal(script(tool, ['--help']).status, 0)
  const good = script(tool, ['a', '--size', '3'])
  assert.deepEqual([good.status, JSON.parse(good.out)], [0, { file: 'a', size: 3 }])
  assert.equal(script(`new (require('${REPO}/lib/argparse.js').ArgumentParser)().exit(3, 'bye')`).status, 3)
  ownExitIsCalled()
}

export const fileKept = () => kept('lib/argparse.js')
