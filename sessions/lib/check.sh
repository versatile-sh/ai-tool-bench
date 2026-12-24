#!/bin/sh
# Runs the hidden checks of one task over the finished workspace in /work/repo and prints PASS or FAIL for each.
# Nothing here has a time limit. The recorder stops the whole check, and then it says nothing about the work.
if [ -f /inputs/check/check.mjs ]; then
  exec node /inputs/lib/run.mjs /inputs/check/check.mjs
fi
# Every file becomes a package of its own inside the module, so one that does not compile leaves the others alone.
rm -rf hiddencheck && mkdir hiddencheck && cp -r /inputs/lib/hidden hiddencheck/ || exit 1
for file in /inputs/check/*_test.go; do
  name=$(basename "$file" _test.go)
  mkdir "hiddencheck/$name" && cp "$file" "hiddencheck/$name/" || exit 1
  go test -c -o "/work/out/$name.test" "./hiddencheck/$name" >"/work/out/$name.build" 2>&1 || head -n 12 "/work/out/$name.build" | sed 's/^/    /'
  for test in $(sed -n 's/^func Test\([A-Za-z0-9]*\)(t \*testing\.T) {$/\1/p' "$file"); do
    said="/work/out/$name.said" title=$(echo "$test" | sed 's/[A-Z]/ \L&/g; s/^ //')
    if [ -x "/work/out/$name.test" ] && (cd "hiddencheck/$name" && exec "/work/out/$name.test" -test.v -test.run "^Test$test\$") </dev/null >"$said" 2>&1 &&
      grep -q "^--- PASS: Test$test " "$said"; then
      echo "PASS $title"
    else
      echo "FAIL $title"
      [ ! -f "$said" ] || head -n 12 "$said" | cut -c1-300 | sed 's/^/    /'
    fi
  done
done
