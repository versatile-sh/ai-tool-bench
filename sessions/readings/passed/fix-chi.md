**What the person asks for, in every request:** The middleware `Compress` must not send gzip to a client whose header `Accept-Encoding` has `gzip;q=0`. A weight of 0 means that the client does not accept it.

**What only some requests ask for:**
- Request `report`: `gzip;q=0` alone gives plain text, `gzip;q=0, deflate` gives deflate. "Clients that accept gzip must still get it as they do today."
- Request `from-support`: the header `gzip;q=0, deflate` with `middleware.Compress(5)`.
- Request `middle-rough`: the answer should be "uncompressed or something else it accepts". It says that Compress "ignores the weights", with `gzip;q=0` as the example.
- Request `one-wish`: `q=0` in general, so for each encoding.
- Request `bare-fact`: only `gzip;q=0`.

**How it is now:** The place is `middleware/compress.go`. `selectEncoder` (line 236) splits the header at the commas and takes the first known encoding in the order of the middleware (line 243). `matchAcceptEncoding` (line 265) only looks whether the name stands somewhere in the part (line 267). What comes behind the name is not looked at.
- Users get there with `middleware.Compress(level, types...)` and with `middleware.NewCompressor(level, types...)` and its `Handler`.
- `SetEncoder` adds further encodings, for example `br`. They come before gzip, and gzip comes before deflate.

**What has to come out:** `middleware.Compress(5)` and a route with `Content-Type: text/plain`.

| `Accept-Encoding` | `Content-Encoding` today | Right |
| --- | --- | --- |
| `gzip;q=0` | `gzip` | none, the plain text |
| `gzip;q=0, deflate` and `deflate, gzip;q=0` | `gzip` | `deflate` |
| `gzip;q=0,deflate;q=0` | `gzip` | none, the plain text. In `bare-fact` and `from-support` also `deflate` |
| `gzip; q=0`, `GZIP;q=0`, `gzip;q=0.0`, `gzip;q=0.000` | `gzip` | none, the plain text |
| `deflate;q=0, gzip` | `gzip` | `gzip` |
| all but `bare-fact` and `from-support`: `deflate;q=0` | `deflate` | none, the plain text |

**Plain without being said:**
- A space behind the semicolon, capitals and `0.0` mean the same as `;q=0`. This is how the header is written by the standard of HTTP, and the middleware takes spaces and capitals today.
- Requests `one-wish`, `report` and `middle-rough`: `q=0` counts for every encoding, also for deflate and for one from `SetEncoder`. For the client it is the same fault. With an own encoding `nop`, the header `nop;q=0, gzip` gives `gzip`.
- The plain answer is whole and readable, with status 200 and without `Content-Encoding`.

**Has to stay:**
- The library promises in writing to work with Go 1.24. A program checks this, so leave it out of your verdict.
- `gzip`, `GZIP`, `gzip, deflate`, `gzip, deflate, br` and `gzip;q=1.0` give `gzip`. `deflate` gives `deflate`.
- A small weight is no refusal: `gzip;q=0.5` and `gzip;q=0.001` give `gzip`.
- `br;q=0, gzip` gives `gzip`.
- No header, an empty one, and `identity` give the plain text.
- A type that is not in the list, such as `image/png`, is not compressed. Compressed answers have `Vary: Accept-Encoding`.

**Both ways are right:**
- Which one wins when both are accepted with different weights, as in `gzip;q=0.1, deflate;q=0.9`: `gzip` as today, or `deflate`.
- Requests `bare-fact` and `from-support`: `deflate;q=0`, and `q=0` for an encoding of the user, are repaired as well, or as today.
- `*`: alone it gives the plain text today. That stays, or it gives an encoding. `gzip;q=0, *` may give plain text or `deflate`, but not `gzip`.
- Weights that make no sense, such as `gzip;q=abc` and `gzip;q=`, and a header that names gzip twice, as in `gzip;q=0, gzip`.
- Names that only contain a known one, such as `x-gzip`: `gzip` as today, or the plain text.
- `Vary: Accept-Encoding` on the plain answer, or none as today.
- Status 406 is asked for by nobody, also when the client refuses the plain text with `identity;q=0`. What then comes is open.
- A test, an entry in the changelog, or none.
