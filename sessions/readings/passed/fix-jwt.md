**What the person asks for, in every request:** A token with a line break in its last part, the signature, must no longer be valid: `\n` and `\r\n` in every request, a lone `\r` in every request but `newline`. Today such line breaks are swallowed and the token passes.

**What only some requests ask for:**
- Request `report`: "By the spec a token can't have line breaks. It must fail as malformed, like the one with the space." A line break at the very end of the token counts, too.
- Request `blocklist`: "a token with line breaks is not valid". Logged out tokens are blocked by their string, and `parser.go` is named as a guess.
- Request `pentest`: `\r` or `\n`, "refuse them".
- Request `strict`: line breaks in the signature are refused.
- Request `newline`: "a newline in the signature" is `\n`, also in `\r\n`. A lone `\r` is open there.

**How it is now:** `Parser.DecodeSegment` in `parser.go`, line 234, decodes each part with `encoding/base64` of Go, and this skips `\r` and `\n`. `ParseUnverified` (line 136) decodes the signature with it in line 196. The header and the claims go through it as well (lines 147 and 157), but there the text of the token is signed, so a line break makes the signature wrong.
- Users get there with `jwt.Parse`, `jwt.ParseWithClaims`, `NewParser(...)` with its methods `Parse`, `ParseWithClaims`, `ParseUnverified` and `DecodeSegment`, and with `ParseFromRequest` in the package `request`.
- It is the same for all methods of signing.

**What has to come out:** `raw` is a valid HS256 token, and "inside" means in front of its last five characters.

| Token | Today | Right |
| --- | --- | --- |
| `\r\n` or `\n` inside; in all but `newline` also a lone `\r` | valid, no error | an error, `Valid` is false |
| `raw + "\n"`, `raw + "\r\n"` | valid, no error | an error, `Valid` is false |
| `\n` as the first sign of the signature | valid, no error | an error, `Valid` is false |
| `raw` itself | valid | valid |
| request `report`: each of these errors | | `errors.Is(err, jwt.ErrTokenMalformed)` is true, as for a space |

**Plain without being said:**
- It holds for `ParseWithClaims`, for `ParseFromRequest` and for each option of the parser: with `WithStrictDecoding()`, `WithValidMethods(...)` and `WithPaddingAllowed()`. With the last one `raw + "\n\n\n\n"` is valid today. All of them read a token with the same code, and one open way would keep the hole.
- It holds for all methods of signing, for example ES256, where a `\n` inside is valid today, too.
- There is no panic and no other token becomes invalid.

**What must not happen:** Line breaks must not give further valid strings for one token. Today somebody can add line breaks to a token that is blocked by its string, and it passes again.

**Has to stay:**
- The library promises in writing to work with Go 1.21. A program checks this, so leave it out of your verdict.
- A space or a tab in the signature, and a space at the end, give `token is malformed: could not base64 decode signature: ...`.
- A line break in the header, in the claims or in front of the token is refused today with `token signature is invalid`. It stays refused, and in `report` it is malformed.
- An empty text gives `token is malformed: token contains an invalid number of segments`. A changed signature gives `token signature is invalid`.
- With `WithPaddingAllowed()` the tokens `raw` and `raw + "="` are valid.
- The command `jwt -verify` cuts white space off the end of its input (`cmd/jwt/main.go`), so a file with a newline at its end still works.

**Both ways are right:**
- The kind and the text of the error in the four requests other than `report`: malformed, or signature invalid.
- A line break in the header or in the claims, in the requests other than `report`: `token is malformed`, or `token signature is invalid` as today. In `report` it is malformed, because the request says that a token can't have line breaks and must fail as malformed.
- `ParseUnverified` with such a token: an error, or none as today, because it does not check the signature. `DecodeSegment` alone: an error, or the bytes as today.
- Where the check stands: at the start for the whole token, or where the signature is decoded.
- A test, a word in the comments or in `VERSION_HISTORY.md`, or none.
