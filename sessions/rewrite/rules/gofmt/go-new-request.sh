gofmt -w -r 'newRequest(a, b) -> newRequest(b, a)' .
sed -i 's/func newRequest(method, url string)/func newRequest(url, method string)/' mux_test.go
