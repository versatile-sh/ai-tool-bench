**Must be in the answer to every request:** 48 MiB, which is 50,331,648 bytes. People also write 48 MB for it, and that is fine.

**Also true** (`lib/websocket.js`, `initAsClient`, and `lib/receiver.js`):

- A message of exactly this size passes. For a bigger one the client closes the connection with the code 1009 and the error "Max payload size exceeded".
- It counts the whole message, all fragments together, and the size after decompression.
- `new WebSocket(url, { maxPayload: 200 * 1024 * 1024 })` changes it. 0 means no limit.
- The server in this package has another default for what it receives, 100 MiB.
- The original package has 100 MiB for the client, too.
