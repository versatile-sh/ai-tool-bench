**Must be in the answer to every request:** every function outside the tests that calls `mkcert.systemTrustFilename` in `truststore_linux.go`.

1. `mkcert.installPlatform` in `truststore_linux.go`, line 65.
2. `mkcert.uninstallPlatform` in `truststore_linux.go`, line 82.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.
