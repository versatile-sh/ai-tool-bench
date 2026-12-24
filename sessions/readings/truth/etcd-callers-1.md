**Must be in the answer to every request:** three methods, all in `server/proxy/grpcproxy`.

1. `leader.recvLoop` in `leader.go`
2. `leaseProxy.LeaseGrant` in `lease.go`
3. `leaseProxy.LeaseRevoke` in `lease.go`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in `leader.go`, line 76, and in `lease.go`, lines 85 and 94. `gotLeader` is in `leader.go`, line 93.
- The two in `lease.go` call it after a request that worked. `recvLoop` calls it when its watch is running.
- For the race: `gotLeader` takes the lock for writing and makes a new channel, `loseLeader` takes only the lock for reading and closes the channel.
- One level more: `newLeader` starts `recvLoop` in a goroutine (line 52).

**Looks like it, but is not:** three methods in this folder have the name `recvLoop`. Only the one of `leader` calls `gotLeader`. The ones in `lease.go` (line 249) and `watch.go` (line 231) do not. `loseLeader` and `lostNotify` are other methods.
