**Must be in the answer to every request:** 140. Bytes and characters are both fine as the word.

**Also true** (`lib/types/urlencoded.js`):

- A name of exactly 140 stays whole. From a longer one the first 140 stay, and there is no error. The third argument of the `field` event is true then.
- It counts the bytes after decoding, so `%5B` is one and `ü` is two.
- `limits: { fieldNameSize: 300 }` changes it.
- A value has another limit, `fieldSize`, with 1 MiB. The number of fields has no limit.
- A multipart form has no such limit for the name of a field (`lib/types/multipart.js`).
- The original package cuts at 100.
