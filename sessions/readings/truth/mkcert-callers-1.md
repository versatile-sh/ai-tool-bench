**Must be in the answer to every request:** every function outside the tests that calls `execKeytool` in `truststore_java.go`.

1. `mkcert.installJava` in `truststore_java.go`, line 90.
2. `mkcert.uninstallJava` in `truststore_java.go`, line 101.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.
