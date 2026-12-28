**Must be in the answer to every request:** every function outside the tests that calls `fatalIfErr` in `main.go`.

1. `mkcert.makeCert` in `cert.go`, line 56, 105, 112, 117.
2. `randomSerialNumber` in `cert.go`, line 205.
3. `mkcert.makeCertFromCSR` in `cert.go`, line 215, 225, 226, 255.
4. `mkcert.loadCA` in `cert.go`, line 288, 294, 301, 307.
5. `mkcert.newCA` in `cert.go`, line 312, 316, 323, 351.
6. `mkcert.Run` in `main.go`, line 176.
7. `mkcert.installPlatform` in `truststore_linux.go`, line 63.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- The files for macOS and Windows call it too (`installPlatform` and `uninstallPlatform` there). The language server only read the Linux build. Naming them is right.
