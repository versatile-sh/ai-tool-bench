#!/usr/bin/env bash
# Semgrep on the findings since the merge base. A file that a rule is wrong about is scanned without that one rule.
set -euo pipefail
shopt -s nullglob
cd "$(dirname "$0")/.."
base="$(git merge-base HEAD origin/main)"
found=0
scan() {
  semgrep scan --metrics=off --disable-version-check --error --severity WARNING --severity ERROR \
    --config p/default --config p/secrets --config p/golang \
    --config https://raw.githubusercontent.com/versatile-sh/semgrep-rules/v0.1.2/rules/versatile.yml \
    --baseline-commit "$base" "$@" || found=1
}
# Scans the paths after -- that this tree has. Semgrep ends with an error on a path that is not there, and without any path
# it would scan everything. A file that moved away from its group is in the first scan, with every rule.
group() {
  local rules=() paths=()
  while [[ $1 != -- ]]; do rules+=("$1"); shift; done
  shift
  for path in "$@"; do if [[ -e $path ]]; then paths+=("$path"); fi; done
  if ((${#paths[@]})); then scan "${rules[@]}" "${paths[@]}"; fi
}

# These files draw random numbers that must repeat on every run, so that a result can be checked. They protect nothing.
random=(internal/stats/{significance,visible}.go internal/wording/spread.go internal/session/record.go cmd/evals/draws.go recount/internal/stats/{interval,visible}.go)
# These public web pages carry the search key that their website gives to every visitor. They are measured as they are.
pages=(results/evidence/{html-to-markdown,flavors-page}/{jekyll,jest}_?.raw.txt)
# These programs start the command that the person in front of them, or a constant in this repository, names.
commands=(cmd/fakemodel/main.go internal/doctor/host.go sessions/lib/hidden/hidden.go sessions/promised/go/main.go sessions/skills/*/judge/scripts.go sessions/short-outputs-maker/inside.go)
# This one plays the service of a model in our tests. It answers our own program with JSON, never a browser with a page.
service=(internal/fakemodel/fakemodel.go)
# html/template fills this page in, and escapes each value for the place where it stands, also inside a script.
sheet=(internal/blind/sheet.html)
# These checks search for words that stand in the check itself or in a pinned file, and they sign with invented keys.
checks=(sessions/lib/fidelity.mjs sessions/reading/lib/says.mjs sessions/{,*/,*/*/}tasks/*/check/*.mjs sessions/web-page/{tasks/*/truth,second/*}.mjs)
# Invented answers for the tests of our judges: small programs as an agent writes them, with keys of one letter.
answers=(sessions/skills/*/tasks/*/answers)
# What our own check printed about answers for a sign-in: the tokens that it had signed itself, with an invented key.
printed=(cases/memory-said/proof/said-sign-in-answer cases/agent-sessions/proof/build-jwt)
# This one copies our own list of versions, which lies next to it, into objects without a prototype. No visitor sends it.
versions=(sessions/promised/node.mjs)
# What a model replied, word for word. We only count it, and nobody opens an address that stands there. Three rules about
# files of Amazon's cloud run out of time on megabytes of replies, and after three such rules Semgrep skips all the others.
replies=(cases/*/recording.json)
# What public server programs wrote into their logs, word for word. Nobody opens an address that stands there.
logs=(sessions/pasted-log/logs)
# The site makes patterns from words of our own results. Its routes, which read what a visitor sends, keep the rule.
site=(docs/site/app/{components,kit} docs/site/src/{data,machine} docs/site/scripts)
# Two small scripts of our own run before the first paint of a page. Nothing that a visitor sends goes into them.
start=(docs/site/app/root.tsx)

apart=()
for path in "${random[@]}" "${pages[@]}" "${commands[@]}" "${service[@]}" "${sheet[@]}" "${checks[@]}" "${answers[@]}" "${printed[@]}" "${versions[@]}" "${replies[@]}" "${logs[@]}" "${site[@]}" "${start[@]}"; do
  apart+=(--exclude "$path")
done
scan "${apart[@]}"

go=go.lang.security.audit
js=javascript.lang.security
cloud=json.aws.security
group --exclude-rule $go.crypto.math_random.math-random-used -- "${random[@]}"
group --exclude-rule generic.secrets.security.detected-generic-api-key.detected-generic-api-key -- "${pages[@]}"
group --exclude-rule $go.dangerous-exec-command.dangerous-exec-command --exclude-rule shell-string-exec-go -- "${commands[@]}"
group --exclude-rule $go.xss.no-fprintf-to-responsewriter.no-fprintf-to-responsewriter -- "${service[@]}"
group --exclude-rule $go.xss.no-interpolation-js-template-string.no-interpolation-js-template-string -- "${sheet[@]}"
group --exclude-rule $js.audit.detect-non-literal-regexp.detect-non-literal-regexp --exclude-rule $js.audit.hardcoded-hmac-key.hardcoded-hmac-key -- "${checks[@]}"
group --exclude-rule $go.xss.no-fprintf-to-responsewriter.no-fprintf-to-responsewriter --exclude-rule go.jwt-go.security.jwt.hardcoded-jwt-key -- "${answers[@]}"
group --exclude-rule generic.secrets.security.detected-jwt-token.detected-jwt-token -- "${printed[@]}"
group --exclude-rule $js.insecure-object-assign.insecure-object-assign -- "${versions[@]}"
group --timeout 30 --exclude-rule $js.detect-insecure-websocket.detect-insecure-websocket \
  --exclude-rule $cloud.public-s3-bucket.public-s3-bucket --exclude-rule $cloud.wildcard-assume-role.wildcard-assume-role \
  --exclude-rule $cloud.public-s3-policy-statement.public-s3-policy-statement -- "${replies[@]}"
group --exclude-rule $js.detect-insecure-websocket.detect-insecure-websocket -- "${logs[@]}"
group --exclude-rule $js.audit.detect-non-literal-regexp.detect-non-literal-regexp -- "${site[@]}"
group --exclude-rule unsanitized-dangerously-set-inner-html-js -- "${start[@]}"
exit $found
