#!/bin/sh
# Judges the last message of the agent against the facts of the job and prints PASS or FAIL for each check.
export GOCACHE=/work/cache/build GOTMPDIR=/work/cache/tmp GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=mod
mkdir -p "$GOTMPDIR" /work/cache/judge && cp -R /inputs/lib/. /work/cache/judge && cd /work/cache/judge &&
  /inputs/go/go/bin/go mod init github.com/versatile-sh/ai-tool-bench/sessions/graphify-lib 2>/dev/null && exec /inputs/go/go/bin/go run .
