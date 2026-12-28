**Must be in the answer to every request:** `DialKCP`, `NewConnection`, `NewSendingWorker`, `GetSendingBufferSize`, in this order.

1. `DialKCP` calls `NewConnection` (`dialer.go`, line 81).
2. `NewConnection` calls `NewSendingWorker` (`connection.go`, line 226).
3. `NewSendingWorker` calls `GetSendingBufferSize` (`sending.go`, line 175).

An answer that skips a step or goes through the receiving side is wrong.

**Looks like it, but is not:** `GetSendingInFlightSize` is another method of the same `Config`.
