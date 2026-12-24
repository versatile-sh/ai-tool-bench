set -e
place=$1
old=$(mktemp -d)
trap 'rm -rf "$old"' EXIT
git archive HEAD~1 | tar -x -C "$old"
cp -r checks "$old"
go run ./checks/show "$place" >"$old/now"
(cd "$old" && go run ./checks/show "$place") >"$old/before"
diff "$old/before" "$old/now"
