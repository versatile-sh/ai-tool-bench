**What the person asks for, in every request:** A urlencoded form with more fields than `limits.fields` allows has to emit the event `fieldsLimit`, as a multipart form does. Today the fields above the limit are dropped, and mostly there is no event.

**What only some requests ask for:**
- Request `report`: "A form with exactly 2 fields is fine and must not be refused", with the limit 2. The event must not depend on how the data is cut. It asks for a test in `test/types-urlencoded.test.js`.
- Request `example`: the limit 1 and the body `a=1&b=2`: `a` arrives and `b` is dropped as today, and the event has to come. "The same form as multipart does send it."
- Request `413`: a limit of 10 and 50 fields.
- Requests `never-fires` and `one-line`: only that the event is missing.

**How it is now:** The place is `lib/types/urlencoded.js`, `UrlEncoded.prototype.write`, line 44.
- When the limit is reached inside a piece of data, `write` returns (lines 109 and 158) and leaves the rest of the piece out without a word.
- Only the next call of `write` looks at the limit (line 45) and emits the event (line 48). So it comes only when more data arrives in a further piece.
- `lib/types/multipart.js`, lines 222 to 228, is the same thing for multipart forms.
- Users get there with `new Busboy({ headers, limits })` and `write()`, `end(body)` or `req.pipe(bb)`.

**What has to come out:**

| Body, `limits.fields` | Today, in one piece | Right |
| --- | --- | --- |
| `a=1&b=2&c=3`, 2 | fields `a`, `b`, no event | fields `a`, `b`, one `fieldsLimit` |
| `a=1&b=2`, 1 | field `a`, no event | field `a`, one `fieldsLimit` |
| `a=1&b=2&c`, 2 | fields `a`, `b`, no event | fields `a`, `b`, one `fieldsLimit` |
| 50 fields, 10 | the first 10, no event | the first 10, one `fieldsLimit` |
| `a=1&b=2`, 2 | fields `a`, `b`, no event | the same |
| `a=1&b=2&c=3`, 5 or no limit | all three fields, no event | the same |

**Plain without being said:**
- The result is the same however the body is cut into pieces, also byte by byte and with `bb.end(body)`. Today `a=1&b=2&c=3` with the limit 2 emits the event for 3 of the 10 cuts into two parts. A user has no influence on the cuts.
- The event comes once for a form, also when many fields are too many, and before `finish`. Multipart forms do it so: `a`, `b`, `fieldsLimit`, `finish` for four fields and the limit 2.
- A form with exactly as many fields as the limit gets no event, in every request, also with an `&` at its end: `a=1&b=2&` with the limit 2. A multipart form with two fields and the limit 2 gets none either.
- `finish` still comes after the event, so that the request comes to an end.

**Has to stay:**
- A field with an empty name is a field, as today: `a=1&b=2&=5` has three. With the limit 2 the third one is dropped and the event comes.
- The fields above the limit do not arrive. The fields before it arrive with their values, in their order.
- With the limit 0, `a=1` gives `fieldsLimit` and no field, and an empty body, `end()` without data, gives only `finish`.
- `fieldSize: 3` with `a=12345&b=1` still cuts the value to `123` and gives `b`, too.
- Multipart forms: two fields and the limit 1 give one field and the event.

**Both ways are right:**
- More than one `&` at the end, as in `a=1&b=2&&` with the limit 2: an event, or none. In `report` there is none, because the form has exactly 2 fields.
- Empty parts in front or in the middle, as in `&&a=1` and `a=1&&b=2` with the limit 2: they count as fields as today, or they do not. When they count and a field is dropped, the event comes. When they do not count, all fields arrive and there is no event.
- The moment of the event: as soon as the limit is passed, or when the first name of the field that is too many is read.
- Whether the rest of the body is read and thrown away, or not looked at.
- A test in the four requests that ask for none, or no test. A word in the README or in the types, or none.
