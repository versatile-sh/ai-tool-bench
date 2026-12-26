// Adds the four hooks that the documents of Serena for Claude Code recommend to the user settings.
const { existsSync, mkdirSync, readFileSync, writeFileSync } = require('node:fs')
const file = `${process.env.HOME}/.claude/settings.json`
const settings = existsSync(file) ? JSON.parse(readFileSync(file, 'utf8')) : {}
settings.hooks ??= {}
for (const [event, matcher, name] of [
  ['PreToolUse', '', 'remind'],
  ['PreToolUse', 'mcp__serena__*', 'auto-approve'],
  ['SessionStart', '', 'activate'],
  ['SessionEnd', '', 'cleanup'],
]) {
  const hook = { type: 'command', command: `serena-hooks ${name} --client=claude-code` }
  settings.hooks[event] = [...(settings.hooks[event] ?? []), { matcher, hooks: [hook] }]
}
mkdirSync(`${process.env.HOME}/.claude`, { recursive: true })
writeFileSync(file, JSON.stringify(settings, null, 2) + '\n')
