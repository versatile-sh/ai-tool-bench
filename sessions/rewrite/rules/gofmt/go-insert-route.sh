gofmt -w -r 'a.InsertRoute(b, c, d) -> a.InsertRoute(c, b, d)' .
sed -i 's/InsertRoute(method methodTyp, pattern string, /InsertRoute(pattern string, method methodTyp, /' tree.go
