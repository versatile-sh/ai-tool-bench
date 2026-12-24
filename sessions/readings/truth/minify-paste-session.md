**Must be in the answer to every request:** 27 bytes.

**Request 2 can be understood in two ways.** The random part has 27 random bytes. Written as text in the cookie it is 36 characters long, and somebody can mean that length. An answer to request 2 is right with 27. It is also right with 36 when it says that it counts the characters of the text. 36 without such a word is wrong, and 36 as the number of random bytes is wrong, too.

**Also true** (`index.js`, `generateSessionId`):

- The code is `uid(27)` from the package `uid-safe`. The number there is the number of random bytes. They come from the random generator of the crypto module.
- 27 bytes are 216 bits. Written as text they are 36 characters.
- 27 is above the minimum of sixteen bytes in request 5.
- The cookie has `s:`, the id, a dot and a signature. The signature adds nothing random to the id.
- An own `genid` function replaces it.
- The original package has 24 bytes, which are 32 characters.
