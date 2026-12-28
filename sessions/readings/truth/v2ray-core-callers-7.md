**Must be in the answer to every request:** every function outside the tests that calls `Config.GetUnixAddr` in `transport/internet/domainsocket/config.go`.

1. `Dial` in `transport/internet/domainsocket/dial.go`, line 19.
2. `Listen` in `transport/internet/domainsocket/listener.go`, line 37.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.
