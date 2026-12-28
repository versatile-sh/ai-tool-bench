#!/bin/sh
# Installs tokensave as its documents say for Claude Code and indexes the project before the clock starts.
# The git hooks are the answer that tokensave proposes when a person presses Enter at its question.
set -e
tokensave install --agent claude --git-hook yes
tokensave init --git-hook
test -f .tokensave/tokensave.db
test -z "$(git status --short)"
