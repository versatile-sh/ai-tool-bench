**Must be in the answer to every request:** the two functions between them, in this order.

1. `Prepare` in `pkg/nathole/nathole.go`
2. `Discover` in `pkg/nathole/discovery.go`

The whole way is `XTCPProxy.InWorkConn`, `nathole.Prepare`, `nathole.Discover`, `discoverConn.discoverFromStunServer`. The first and the last one may be left out. An answer that leaves out `Prepare` or `Discover`, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

Request 1 asks what happens, and for each function that is called on the way. So an answer to it may also name calls that return before the next step, such as `readNatHoleSid` and `listen`, in the order of time. It is only wrong when it says that such a call leads to the next step.

**Also true:**

- The calls are in `client/proxy/xtcp.go`, line 94, `nathole.go`, line 120, and `discovery.go`, line 39.
- `discoverFromStunServer` then calls `doSTUNRequest`. There the time limit is set, 3 seconds for each answer (`responseTimeout`, lines 26 and 98). The person did not ask for this, but it is right.
- `Discover` calls `listen` before that. It is a call of `Discover`, but not on the way.
- `XTCPVisitor.makeNatHole` in `client/visitor/xtcp.go` (line 269) calls `Prepare` too. This is the way of the other side of the connection. The command `frpc nathole discover` calls `Discover` directly.
