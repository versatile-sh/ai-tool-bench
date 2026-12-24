#!/bin/sh
# Counts the places that are right, then builds and tests the finished code. A tool that was used left one line for each call.
# The judge is built in its own folder: inside a project Go would ask for the packages of that project.
(cd /inputs/lib/judge && GOWORK=off go build -o /work/out/judge main.go judge.go diff.go scan.go read.go) || exit 1
/work/out/judge -places /inputs/check/places.jsonl -before /inputs/source -after /work/repo
prove () {
  title=$1
  shift
  if "$@" >/work/out/said 2>&1; then
    echo "PASS $title"
  else
    echo "FAIL $title"
    tail -n 15 /work/out/said | cut -c1-300 | sed 's/^/    /'
  fi
}
# Some projects give their own tests only one or two seconds. A busy computer must not fail right code, so a failed run gets a second one.
twice () { "$@" || "$@"; }
# The tests run with the code of the agent. They are part of the change, so they are not put back.
. /inputs/check/prove.sh
# Only the side with a program has /work/tool. Work that is judged again has it no more, so its count stays that of the recording.
if [ -d /work/tool ]; then
  calls=0
  [ ! -f /work/tool-calls ] || calls=$(wc -l </work/tool-calls)
  echo "COUNT tool $calls $calls"
fi
