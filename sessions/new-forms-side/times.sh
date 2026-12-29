#!/bin/sh
# Gives every file the time of a checkout. Then the last changes of the project become work that is staged and not
# committed yet, so that `git status` has something to say: 25 files or more. The files themselves stay as they are.
set -e
cd /work/repo
export TZ=UTC
find . -path ./.git -prune -o -exec touch -h -d '2026-12-21 09:14' {} +
git update-index -q --refresh
back=
for one in $(git log --first-parent --max-count=150 --format=%H upstream); do
  back=$one
  [ "$(git diff --name-only "$one" upstream | wc -l)" -lt 25 ] || break
done
export GIT_AUTHOR_DATE="2026-01-01T00:00:00Z" GIT_COMMITTER_DATE="2026-01-01T00:00:00Z"
git update-ref HEAD "$(git commit-tree -p HEAD -m Start "$back^{tree}")"
