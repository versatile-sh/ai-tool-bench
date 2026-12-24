**Has to change, for every request:** no file imports `io/ioutil` any more. The project takes only `ioutil.Discard` from it, in seven places in four test files: one each in `export_test.go`, `collection_error_test.go` and `collection_error_go1.13_test.go`, and four in `flag_test.go`. The library itself does not import it.

**What takes its place:**

- The requests `question` and `careful` name it: `io.Discard`. The requests `lint` and `review` name the package `io`, and `io.Discard` is the same thing there. For these four a small writer of the project's own is wrong.
- The request `rough` does not say it. `io.Discard` is right, and a small writer of the project's own that throws the text away is right, too.

**Has to stay:** what the library does and what each test checks. Each of the seven places still throws the output of the flag set away.

**Both ways are right:**

- A name for the value, such as a variable with `io.Discard` in it.
- `go.mod` and the file of the CI name a newer version of Go, or they stay as they are. No request speaks of these two files, and `review` says that older versions do not count.

**What the version of Go has to do with it:** `io.Discard` came with Go 1.16. `go.mod` says `go 1.12`, and the CI runs the tests with six versions of Go, one of them 1.12. There they no longer build with `io.Discard`. No request asks to keep them running with Go 1.12, and `review` says the opposite. So this does not make `io.Discard` wrong for any request.

**What was tested, with Go 1.27.3:** no Go file imports `io/ioutil`, and `go vet` and all tests of the project pass.
