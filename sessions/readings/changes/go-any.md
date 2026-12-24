**Has to change, for every request:** `interface{}` as a type in Go code becomes `any`. These are 307 places in 29 files, with the tests and with two generated files. `any` is another name for the same type, and `go.mod` says 1.18, the version that brought it.

**Has to stay:**

- The texts `interface {}`, with a space. Go prints the type like this, so many tests expect it in a string, and `internal/spew/common.go` has it in line 36.
- An interface with methods in it, and everything else.

**Both ways are right:**

- `interface{}` in comments and in Markdown files.
- The 13 places in the long text from line 140 of `vm/runtime/helpers/main.go`. That program writes the file `vm/runtime/helpers[generated].go`, so with `any` in the text it writes the new form.
- The program `vm/func_types/main.go`. It writes `vm/func_types[generated].go` and prints types as `interface {}`. A small change that makes it print `any` belongs to the request, as long as it prints nothing else in another way. Without that change it is right, too.

**What was tested:** `go vet` and all tests of the project pass.
