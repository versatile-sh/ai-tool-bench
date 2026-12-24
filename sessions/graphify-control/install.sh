#!/bin/sh
# Puts a text about the sea in every place where Graphify puts its own: personal and project instructions, a skill, two hooks.
# Like Graphify, it keeps the settings that a project already has.
set -e
from=/inputs/graphify-control
mkdir -p ~/.claude/skills/tides .claude
cp "$from/user.md" ~/.claude/CLAUDE.md
cp "$from/tides/SKILL.md" ~/.claude/skills/tides/
if [ -f CLAUDE.md ]; then
  { echo && cat "$from/project.md"; } >>CLAUDE.md
elif [ -f AGENTS.md ]; then
  { echo && cat "$from/project-long.md"; } >>AGENTS.md
else
  cp "$from/project.md" CLAUDE.md
fi
node - "$from/settings.json" .claude/settings.json <<'END'
const { existsSync, readFileSync, writeFileSync } = require('node:fs')
const [, , ours, project] = process.argv
const read = (path) => JSON.parse(readFileSync(path, 'utf8'))
const settings = existsSync(project) ? read(project) : {}
settings.hooks ??= {}
for (const [event, hooks] of Object.entries(read(ours).hooks)) {
  settings.hooks[event] = [...(settings.hooks[event] ?? []), ...hooks]
}
writeFileSync(project, JSON.stringify(settings, null, 2) + '\n')
END
git add -A -f
git commit -q -m "Add notes for the assistant"
