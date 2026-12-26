**Must be in the answer to every request:** every function outside the tests that calls `SendingWorker.FindFirstUnacknowledged` in `transport/internet/kcp/sending.go`.

1. `SendingWorker.ProcessReceivingNextWithoutLock` in `transport/internet/kcp/sending.go`, line 197.
2. `SendingWorker.processAck` in `transport/internet/kcp/sending.go`, line 220.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.
