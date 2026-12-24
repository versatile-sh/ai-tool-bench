dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
timeout 25 go run ./checks/gateway "$dir/mail.log" || exit 1
[ "$(cat "$dir"/*.log | grep -c '"msg":"sent"')" = 12000 ]
