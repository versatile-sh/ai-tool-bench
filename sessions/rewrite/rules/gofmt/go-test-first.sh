gofmt -w -r 'testutil.DoTestCase(a, b, c) -> testutil.DoTestCase(c, a, b)' .
gofmt -w -r 'DoTestCase(a, b, c) -> DoTestCase(c, a, b)' testutil
sed -i 's/func DoTestCase(m MarkdownToStringFunc, testCase MarkdownTestCase, t TestingT)/func DoTestCase(t TestingT, m MarkdownToStringFunc, testCase MarkdownTestCase)/' testutil/testutil.go
