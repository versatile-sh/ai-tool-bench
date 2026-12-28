#!/bin/sh
# Gives every file the time of a checkout, and a later one to what the last 50 commits changed.
set -e
cd /work/repo
export TZ=UTC
find . -path ./.git -prune -o -exec touch -h -d '2026-12-21 09:14' {} +
git diff --name-only -z upstream~50 upstream | xargs -0 -r sh -c 'for f; do [ ! -e "$f" ] || printf "%s\0" "$f"; done' sh |
  xargs -0 -r touch -h -d '2026-12-23 16:40'
git update-index -q --refresh
