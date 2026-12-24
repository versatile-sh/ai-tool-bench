**Must be in the answer to every request:** `server_no_context_takeover`.

**Also true** (`lib/permessage-deflate.js`, `normalizeParams`):

- It ends in the last `else` and throws `Unknown parameter "server_no_context_takeover"`.
- On the server the whole offer is skipped then. When no other offer fits, the connection works without compression.
- On the client a response with this parameter ends the handshake.
- The other three are accepted as before: `client_no_context_takeover`, `client_max_window_bits` and `server_max_window_bits`.
- These changes are on purpose: an offer with a mistake is skipped, and `accept` returns null when no offer fits.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.
