**Must be in the answer to every request:** two functions.

1. `XTCPProxy.listenByKCP` in `client/proxy/xtcp.go`
2. `KCPTunnelSession.Init` in `client/visitor/xtcp.go`

"`Init` in the visitor" is enough for the second one. An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 177 (`listenByKCP`) and line 348 (`Init`). `NewKCPConnFromUDP` is in `pkg/util/net/kcp.go`, line 106. No test calls it.
- One level more: `XTCPProxy.InWorkConn` calls `listenByKCP` (line 145), and `XTCPVisitor.makeNatHole` calls `Init` of the session (line 314).
- Request 2 says that a context has to come from somewhere. `XTCPProxy` and `XTCPVisitor` have one in the field `ctx`. `Init` gets no context today.

**Looks like it, but is not:** `Init` of the QUIC session in the same file (`client/visitor/xtcp.go`) does not call it. `listenByQUIC` does not either.
