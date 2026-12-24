dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
go run ./checks/import "$dir/import.log"
grep "has no price" "$dir/import.log"
