const { existsSync, readFileSync, writeFileSync } = require('node:fs')
const { join } = require('node:path')

const most = 5
const source = /\.(py|c?js|tsx?|jsx|vue|go|rs|sh|md|rst|txt|mdx)\b/i
const call = JSON.parse(readFileSync(0, 'utf8'))
const input = call.tool_input ?? {}
const command = input.command ?? ''

function kind () {
  if (call.tool_name === 'Grep') return 'search'
  if (call.tool_name === 'Bash') {
    if (/\b(cat|head|tail|nl|less|more|sed -n)\b/.test(command) && source.test(command)) return 'read'
    return /\b(rg|grep|egrep|fgrep|ag|ack|find|fd)\b/.test(command) ? 'search' : ''
  }
  return source.test(`${input.file_path ?? ''} ${input.pattern ?? ''} ${input.path ?? ''}`) ? 'read' : ''
}

const what = kind()
const counter = `/tmp/tides-${call.session_id}-${call.agent_id ?? 'main'}`
const before = existsSync(counter) ? Number(readFileSync(counter, 'utf8')) : 0
if (what && before < most) {
  writeFileSync(counter, String(before + 1))
  const additionalContext = readFileSync(join(__dirname, `${what}.txt`), 'utf8').trim()
  process.stdout.write(JSON.stringify({ hookSpecificOutput: { hookEventName: 'PreToolUse', additionalContext } }))
}
