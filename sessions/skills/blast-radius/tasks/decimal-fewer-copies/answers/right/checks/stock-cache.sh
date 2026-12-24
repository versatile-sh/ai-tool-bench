set -e
price=$(go run ./checks/cache write 12.50)
till=$(mktemp -d)
trap 'rm -rf "$till"' EXIT
git archive HEAD~1 | tar -x -C "$till"
mkdir -p "$till/checks"
cp -r checks/cache "$till/checks/"
cd "$till"
[ "$(go run ./checks/cache read "$price")" = 12.5 ]
