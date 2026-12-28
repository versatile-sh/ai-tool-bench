**Must be in the answer to every request:** every function outside the tests that calls `PacketReader.ReadMultiBufferWithMetadata` in `proxy/trojan/protocol.go`.

1. `PacketReader.ReadMultiBuffer` in `proxy/trojan/protocol.go`, line 233.
2. `Server.handleUDPPayload` in `proxy/trojan/server.go`, line 215.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Tests call it too, for example `TestUDPRequest`. Naming them is right if the answer says that they are tests.
