**Must be in the answer to every request:** every function outside the tests that calls `mkcert.checkJava` in `truststore_java.go`.

1. `mkcert.Run` in `main.go`, line 197.
2. `mkcert.install` in `main.go`, line 293.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.
