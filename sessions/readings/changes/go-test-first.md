**Has to change, for every request:** the function `DoTestCase` in `testutil/testutil.go` takes `(t, m, testCase)`. All 45 calls of it follow: one inside `DoTestCases`, and 44 in `cjk_test.go` and in `footnote_test.go`, `linkify_test.go` and `table_test.go` of the folder `extension`. Many of them go over several lines.

**Has to stay:**

- `DoTestCases(m, cases, t)` and `DoTestCaseFile(m, filename, t, no...)` keep `t` where it is.
- Each call gets the same Markdown object and the same case as before. Some tests have two objects, such as `markdown` and `markdown2` in `linkify_test.go`, and a test can pass with the wrong one.
- Every text in a test case, with its spaces and line breaks.

**Both ways are right:** `t` can stand on a line of its own or behind the opening bracket.

**What was tested:** `go vet` and the tests of the project pass, without its ten tests of speed and without `TestDoc`.
