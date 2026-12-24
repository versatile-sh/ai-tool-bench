dir=$(mktemp -d)
go run ./checks/gateway "$dir/a.log" panic
grep -q reason "$dir/a.log"
