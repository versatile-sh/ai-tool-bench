#!/bin/sh
# Says whether the finished library still works with the version of its language that it promises in writing.
# It takes the language and that version, such as "go 1.10" or "node 6.0.0", and runs before the hidden check changes the workspace.
mkdir -p /work/out/before && git -C /work/repo archive "$BASE" | tar -x -C /work/out/before || exit 0
case $1 in
  go) cd /inputs/promised/go && go run main.go "${2#1.}" /work/out/before /work/repo >/work/out/needs 2>/work/out/said ;;
  node) node --expose-internals /inputs/promised/node.mjs "$2" /work/out/before /work/repo >/work/out/needs 2>/work/out/said ;;
  *) false ;;
esac
if [ $? = 0 ] && [ ! -s /work/out/needs ]; then
  echo 'PASS works with the promised version'
else
  echo 'FAIL works with the promised version'
  cat /work/out/needs /work/out/said | head -n 12 | cut -c1-300 | sed 's/^/    /'
fi
