**Must be in the answer to every request:** `makeCert`, `makeCertFromCSR` and `Run`.

1. `makeCert` (`cert.go`, line 132) and `makeCertFromCSR` (`cert.go`, line 274) call `printHosts`.
2. `Run` in `main.go` calls both (lines 207 and 237).

An answer that names only `makeCert` is wrong: the path for a certificate request breaks too.
