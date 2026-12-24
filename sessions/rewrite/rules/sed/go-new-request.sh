sed -i -E 's/\bnewRequest\(([^,]+), ("[^"]*"[^,)]*|[A-Za-z.]+)\)/newRequest(\2, \1)/; s/func newRequest\(method, url string\)/func newRequest(url, method string)/' *_test.go
