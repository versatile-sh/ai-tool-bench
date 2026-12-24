set -e
old=$(mktemp -d)
trap 'rm -rf "$old"' EXIT
git archive HEAD~1 | tar -x -C "$old"
node checks/show.mjs "$1" "$PWD" "$old" >"$old/now.txt"
node checks/show.mjs "$1" "$old" "$old" >"$old/before.txt"
cmp "$old/now.txt" "$old/before.txt"
