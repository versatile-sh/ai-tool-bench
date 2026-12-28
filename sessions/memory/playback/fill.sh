#!/bin/sh
# Fills the store of ai-memory with the earlier session of a job. The real Claude Code asks the same requests again, a server
# in this container gives the recorded answers, and the hooks of ai-memory see what they would have seen on that day.
# At the end of a session Claude Code waits only shortly for its hooks. On our busy computer that cut off the note of
# ai-memory, so here they get a minute. The project is as it was then. Afterwards it is again as the new session finds it, and so is the cache of Go.
set -e
mkdir /work/aside
cp -a /work/repo /work/aside/repo
mv /work/cache /work/aside/cache
cp -a /work/aside/cache /work/cache
git -C /work/repo reset -q --hard "$(git -C /work/repo rev-list --max-parents=0 HEAD)"

ai-memory serve --transport http --enable-web >/tmp/serve.log 2>&1 &
server=$!
looks=0
until ai-memory healthcheck >/dev/null 2>&1; do
  looks=$((looks + 1))
  if [ $looks -ge 600 ]; then
    tail -n 20 /tmp/serve.log
    echo 'the server of ai-memory was not ready in a minute'
    exit 1
  fi
  sleep 0.1
done
CLAUDE_CODE_SESSIONEND_HOOKS_TIMEOUT_MS=60000 node /inputs/playback/play.mjs /inputs/old/project sh -c "$TALK"
node --no-warnings /inputs/playback/stored.mjs /inputs/old/project
kill $server
wait $server || true

find /work/repo -mindepth 1 -delete
cp -a /work/aside/repo/. /work/repo/
rm -rf /work/cache
mv /work/aside/cache /work/cache
rm -rf /work/aside
