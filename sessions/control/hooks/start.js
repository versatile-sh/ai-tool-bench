const { readFileSync } = require('node:fs')
const { join } = require('node:path')

const page = readFileSync(join(__dirname, 'page.md'), 'utf8')
const { hook_event_name: hookEventName } = JSON.parse(readFileSync(0, 'utf8'))
if (hookEventName === 'SessionStart') process.stdout.write(page)
else process.stdout.write(JSON.stringify({ hookSpecificOutput: { hookEventName, additionalContext: page } }))
