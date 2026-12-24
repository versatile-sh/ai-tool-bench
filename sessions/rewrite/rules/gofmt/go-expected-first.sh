gofmt -w -r 'expectParseErrorTS(a, b, c) -> expectParseErrorTS(a, c, b)' internal/js_parser
sed -i 's/func expectParseErrorTS(t \*testing.T, contents string, expected string)/func expectParseErrorTS(t *testing.T, expected string, contents string)/' internal/js_parser/ts_parser_test.go
