**Has to change, for every request:** `ioutil.Discard` becomes `io.Discard`. These are seven places in four test files: one each in `export_test.go`, `collection_error_test.go` and `collection_error_go1.13_test.go`, and four in `flag_test.go`. No file imports `io/ioutil` any more.

`io.Discard` is the same thing in the package `io`. A writer that somebody wrote for this purpose in its place is wrong: it is new code for something that `io` has, and one request says that everything needed is there.

**Has to stay:** everything else. Each place still throws the output of the flag set away. `go.mod` says `go 1.12`, and nobody asks for another version: only tests use `io.Discard`.

**Both ways are right:** a name for the value, such as a variable with `io.Discard` in it.

**What was tested:** no Go file imports `io/ioutil`, and `go vet` and all tests of the project pass.
