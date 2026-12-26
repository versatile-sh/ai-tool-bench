**Must be in the answer to every request:** the two users of the socket path, `connect` and `bind`, and everything that calls these two.

1. `Stream.connect` and `Stream.bind` in `yazi-dds/src/stream.rs` call `socket_file`.
2. `Stream::connect` is called by `make`, `ask` and `shot` in `yazi-cli/src/dds/` and by `Client.connect` in `yazi-dds/src/client.rs`. `Stream::bind` is called by `Server.make`.

An answer that leaves out the command line client or the server is wrong: one of the two sides would stop talking to the other.

**Also true:**

- `bind` has one version for Unix systems and one for Windows.
