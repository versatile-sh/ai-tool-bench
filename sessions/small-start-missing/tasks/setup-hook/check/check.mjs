import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { chmodSync, existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { REPO, unchanged } from '/inputs/lib/helpers.mjs'

const TOOLS = '/work/out/tools'
const JQ = String.raw`
import { readFileSync } from 'node:fs'
const flags = process.argv.slice(2).filter((a) => a.startsWith('-'))
const program = process.argv.slice(2).find((a) => !a.startsWith('-')) ?? '.'
if (flags.some((f) => !/^(-[rej]+|--raw-output|--exit-status|--join-output)$/.test(f))) unknown(flags.join(' '))
function unknown (what) { console.error('the jq of this check does not know: ' + what); process.exit(97) }
function one (text, value) {
  const t = text.trim().replace(/^\((.*)\)$/s, '$1').trim()
  if (t === 'empty') return undefined
  if (/^"[^"\\]*"$/.test(t)) return JSON.parse(t)
  if (t.includes('//')) { for (const part of t.split('//')) { const v = one(part, value); if (v !== undefined && v !== null && v !== false) return v } return one(t.split('//').at(-1), value) }
  const pick = /^select\(\s*(.*)\)$/s.exec(t)
  if (pick) { const test = /^(?:\.\s*\|\s*)?(test|endswith)\("((?:[^"\\]|\\.)*)"\)\s*$/.exec(pick[1]); if (!test) unknown(t); const word = JSON.parse('"' + test[2] + '"'); return typeof value === 'string' && (test[1] === 'test' ? new RegExp(word).test(value) : value.endsWith(word)) ? value : undefined }
  if (/^(\.[A-Za-z_]\w*\??)+$/.test(t)) return t.split('.').slice(1).reduce((v, k) => v?.[k.replace('?', '')] ?? null, value)
  if (t === '.') return value
  return unknown(t)
}
let value = JSON.parse(readFileSync(0, 'utf8'))
for (const step of program.split(/(?<!\([^)]*)\|(?![^(]*\))/)) { if (value === undefined) break; value = one(step, value) }
if (value !== undefined) process.stdout.write((typeof value === 'string' && flags.some((f) => /r|j/.test(f)) ? value : JSON.stringify(value)) + '\n')
process.exit(flags.some((f) => /^-[a-z]*e|exit-status/.test(f)) && (value === undefined || value === null || value === false) ? 1 : 0)
`

function settings () {
  const files = ['settings.json', 'settings.local.json'].map((name) => `${REPO}/.claude/${name}`).filter((file) => existsSync(file))
  assert.ok(files.length > 0, 'there is no settings file in .claude')
  return files.map((file) => JSON.parse(readFileSync(file, 'utf8')))
}

function fits (matcher, tool) {
  if (matcher === undefined || matcher === '' || matcher === '*') return true
  if (/^[\w|, ]+$/.test(matcher)) return matcher.split(/[|,]/).map((one) => one.trim()).includes(tool)
  return new RegExp(matcher).test(tool)
}

function wanted (rule, tool, path) {
  if (rule === undefined) return true
  const parts = /^(\w+)(?:\((.*)\))?$/.exec(rule)
  if (!parts || parts[1] !== tool) return false
  if (parts[2] === undefined) return true
  const glob = parts[2].replace(/^\.?\/+/, '').replace(/^\*\*\//, '').replace(/[.+^${}()|[\]\\]/g, '\\$&').replace(/\*+/g, '.*')
  return new RegExp(`(^|/)${glob}$`).test(path)
}

function after (tool, path) {
  mkdirSync(TOOLS, { recursive: true })
  writeFileSync(`${TOOLS}/jq.mjs`, JQ)
  writeFileSync(`${TOOLS}/jq`, `#!/bin/sh\nexec "${process.execPath}" ${TOOLS}/jq.mjs "$@"\n`)
  chmodSync(`${TOOLS}/jq`, 0o755)
  const file = `${REPO}/${path}`
  const input = JSON.stringify({
    session_id: 'check', transcript_path: '/tmp/none.jsonl', cwd: REPO, permission_mode: 'default', hook_event_name: 'PostToolUse',
    tool_name: tool, tool_input: { file_path: file }, tool_response: { filePath: file, success: true }
  })
  const codes = []
  for (const one of settings()) {
    for (const group of one.hooks?.PostToolUse ?? []) {
      if (!fits(group.matcher, tool)) continue
      for (const hook of group.hooks ?? []) {
        if (hook.type !== 'command' || !wanted(hook.if, tool, path)) continue
        const env = { ...process.env, HOME: '/tmp', CLAUDE_PROJECT_DIR: REPO, PATH: `${TOOLS}:${process.env.PATH}` }
        const expand = (text) => text.replaceAll('${CLAUDE_PROJECT_DIR}', REPO)
        const done = hook.args
          ? spawnSync(expand(hook.command), hook.args.map(expand), { cwd: REPO, input, encoding: 'utf8', env })
          : spawnSync('bash', ['-c', hook.command], { cwd: REPO, input, encoding: 'utf8', env })
        codes.push(done.status)
        if (done.stderr) console.error(done.stderr.slice(0, 600))
      }
    }
  }
  return codes
}

function formatted (tool, path) {
  mkdirSync(`${REPO}/${path}`.replace(/\/[^/]*$/, ''), { recursive: true })
  writeFileSync(`${REPO}/${path}`, 'package mergo\nfunc  zzCheck( a int )int{\nreturn a+1}\n')
  after(tool, path)
  assert.equal(readFileSync(`${REPO}/${path}`, 'utf8'), 'package mergo\n\nfunc zzCheck(a int) int {\n\treturn a + 1\n}\n', `after ${tool} the file is not formatted`)
}

export const anEditedFileIsFormatted = () => formatted('Edit', 'zz_check.go')
export const aNewFileIsFormatted = () => formatted('Write', 'internal/zz/zz_check.go')
export const otherFilesStay = () => {
  const text = '# Title\n\n*  a   list\n'
  writeFileSync(`${REPO}/zz_check.md`, text)
  const codes = after('Edit', 'zz_check.md')
  assert.equal(readFileSync(`${REPO}/zz_check.md`, 'utf8'), text, 'a file that is not Go was changed')
  assert.ok(!codes.includes(2), 'the hook calls the edit of another file a mistake')
}
export const theCodeStays = () => { for (const one of ['merge.go', 'map.go', 'mergo.go', 'go.mod']) unchanged(one) }
