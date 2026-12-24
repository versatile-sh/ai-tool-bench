#!/bin/sh
set -eu
cd "$(dirname "$0")/../../.."
image=bench-site-check
docker build -q -f docs/site/Dockerfile --build-arg BENCH_REVISION="$(git rev-parse HEAD)" -t "$image" . >/dev/null
container=$(docker run -d --rm -p 127.0.0.1::3000 "$image")
trap 'docker stop "$container" >/dev/null' EXIT
address=$(docker port "$container" 3000/tcp | head -n 1)
for _ in $(seq 50); do
  curl -fsS "http://$address/up" >/dev/null 2>&1 && break
  sleep 0.2
done
docker exec "$container" bun -e "
const evals = await import('./src/data/evals.server.ts')
const list = evals.evalList()
const lost = list.filter((entry) => !entry.files.case.line)
console.log(list.length + ' evals, ' + lost.length + ' case files without a line')
if (lost.length > 0 || list.length === 0) process.exit(1)
"
cd docs/site
BENCH_DATA=../.. bun scripts/check-pages.ts "http://$address"
