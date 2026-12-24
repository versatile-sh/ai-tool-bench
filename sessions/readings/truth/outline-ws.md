**Must be in the answer to every request:** 45. "The 46th ping ends it" says the same.

**Also true** (`lib/websocket.js`, `receiverOnPing`):

- 45 pongs can wait. When one more ping comes, ws calls `terminate()`, and that cuts the connection without a closing handshake.
- A pong no longer counts as soon as it is sent.
- `maxPendingAutoPongs` in the options sets another number, and 0 switches the limit off.
- With `autoPong: false` ws sends no pongs by itself, so the limit does not count.
- The server has the same default.
- The original package has 60.
