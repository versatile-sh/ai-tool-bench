#!/bin/sh
# Hands the words over as Setsuzoku does for a request that ends with +defects: from a hook, beside the request.
set -e
mkdir -p ~/.claude
cat >~/.claude/settings.json <<'JSON'
{"hooks": {"UserPromptSubmit": [{"hooks": [{"type": "command", "command": "cat /inputs/defects-hook/words.json"}]}]}}
JSON
