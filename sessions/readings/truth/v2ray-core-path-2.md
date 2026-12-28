**Must be in the answer to every request:** `NewConnection`, `NewReceivingWorker`, `GetReceivingInFlightSize`, `GetDownlinkCapacityValue`, in this order.

1. `NewConnection` calls `NewReceivingWorker` (`connection.go`, line 225).
2. `NewReceivingWorker` calls `GetReceivingInFlightSize` (`receiving.go`, line 147).
3. `GetReceivingInFlightSize` calls `GetDownlinkCapacityValue` (`config.go`, line 94).

An answer that goes through the sending worker is wrong: that side reads the uplink capacity.
