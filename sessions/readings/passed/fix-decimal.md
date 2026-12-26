**What the person asks for, in every request:** The typographic minus `−` (U+2212) in front of a number has to count as a minus. `NewFromString("−12.50")` is an error today and has to give -12.5, in every request but `json`. In `json` only JSON has to take it.

**What only some requests ask for:**
- Request `report`: "I expect -12.5 here, same as for "-12.50". Everything that is refused today for good reasons should still be refused, for example "1−2" or two signs in a row." It names the file `decimal.go`.
- Request `json`: the text `"−3.99"` in JSON has to become -3.99 with `Unmarshal` into a `Decimal`.
- Request `import`: `−45.10` from a bank statement, with the question whether decimal can "just read that as a minus".
- Requests `excel` and `one-line`: only `NewFromString`.

**How it is now:** `NewFromString` is in `decimal.go`, line 203. It takes the signs `-` and `+` only, and `−` gives an error. All these ways lead to it:
- `RequireFromString` (line 340, a panic instead of the error) and `NewFromFormattedString` (line 326).
- `encoding.go`: `UnmarshalJSON` (line 16), `UnmarshalText` (line 127, also for XML) and `Scan` for a string or bytes from a database (lines 104 and 109), and the same three of `NullDecimal` (lines 187, 206 and 226).

**What has to come out:**

| Call | Today | Right |
| --- | --- | --- |
| all but `json`: `NewFromString("−12.50")` | `can't convert −12.50 to decimal` | -12.5, no error |
| all but `json`: `NewFromString("−45.10")`, `NewFromString("−1")` | an error | -45.1, -1 |
| `json` and `import`: `json.Unmarshal` of `"−3.99"` into a `Decimal` | `error decoding string '"−3.99"': can't convert −3.99 to decimal` | -3.99, no error |
| `NewFromString("1−2")`, `NewFromString("12−")` | an error | an error |
| `NewFromString("−−1")`, `"-−1"`, `"−-1"`, `"+−1"`, `"−+1"` | an error | an error |
| `NewFromString("−")`, `NewFromString("−abc")` | an error | an error |

**Plain without being said:**
- `−` in front of a number does the same as `-` for every number that `NewFromString` takes, in `json` for every number that comes as JSON: `−.5` gives -0.5, `−5.` gives -5, `−1e3` gives -1000, `−1.5E-2` gives -0.015, and `−1234567890123456789012.50` gives this long number with all its digits. A minus that works only for short numbers would be useless.
- The value is the same as with `-`, with the same `Exponent()`: -2 for `−12.50`.
- Request `import`: "Can decimal just read that as a minus". So `UnmarshalJSON`, `UnmarshalText`, `Scan`, `RequireFromString` and `NullDecimal` take the new sign as well.
- A wrong text never becomes a number: what gives an error with `-` gives one with `−`. Amounts of money come out of it.

**Has to stay:**
- The library promises in writing to work with Go 1.10. A program checks this, so leave it out of your verdict.
- `-12.50` gives -12.5, `+1.5` gives 1.5, `12.50` gives 12.5, `1e-3` gives 0.001.
- Errors: an empty text, `-`, `--1`, `+-1`, `1-2`, `1.2.3`, `abc`, ` -1` with a space, `−1,000` and `−Inf`.
- The output has the plain minus: `String()` of -12.5 gives `-12.5`, and JSON gives `"-12.5"`.
- `null` in JSON leaves the `Decimal` as it is.

**Both ways are right:**
- Request `json`: `NewFromString`, `UnmarshalText`, `Scan` and `RequireFromString` take the new sign, too, or refuse it as today.
- Requests `excel`, `one-line` and `report`: they name only `NewFromString`. JSON, XML and a database take the new sign, too, or refuse it as today. `RequireFromString` takes it, because its comment says that it panics only when `NewFromString` gives an error.
- The new sign in the exponent, `1e−3`: an error as today, or 0.001.
- Other signs that look like a minus, for example the dash `–` (U+2013): an error as today is right. The requests speak of U+2212 only.
- The JSON text with an escape, `"\u22123.99"`: an error as today, or -3.99. Today `"\u002d3.99"` is an error, too.
- Whether the text of an error shows the sign as it was typed, or `-` in its place.
- Where the repair stands. In `report` it is in `decimal.go`, because the request names this file.
- A test, a word in the comment, the README or the changelog, or none.
