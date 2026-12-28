**What the person asks for, in every request:** A new function `ParseAmount(s string) (Decimal, error)`. It reads an amount of money as people type it, for example `$1,234.50`, which `NewFromString` refuses.

**What only some requests ask for:**
- Request `ticket`: "1,234.50" and "1234.50" are the same, a dollar sign in front is ok, spaces before and after do not matter, negative amounts work, "anything that is not an amount gives an error". Above all: "We book what comes out of it, so it must never be a different amount than the person meant." No new dependencies. The form is open to everybody.
- Request `checkout`: `"-1,000"` "with spaces around it". It gives "the right number, or an error if it is not an amount". The function goes into `decimal.go`.
- Requests `one-line`, `shop` and `form` name only `$1,234.50`, or `1,234.50` and `$99`. They say nothing of spaces and negative amounts.

**How it is now:** There is no `ParseAmount`. The nearest things are in `decimal.go`:
- `NewFromString`, line 203: it takes a sign, digits, one point and an exponent, and gives an error for `,`, `$` and spaces.
- `NewFromFormattedString`, line 324: it takes away everything that a regular expression finds, wherever it stands, and then calls `NewFromString`.
- Both give the zero `Decimal` with an error.

**What has to come out:**

| Call | Right |
| --- | --- |
| `ParseAmount("$1,234.50")`, `"1,234.50"`, `"1234.50"` | 1234.5 (`StringFixed(2)` gives `1234.50`), no error |
| `"$99"`, `"$20"` | 99, 20 |
| `"1,234,567.89"` | 1234567.89 |
| `ticket` and `checkout`: `" 1,234.50 "`, `"  $20  "` | 1234.5, 20 |
| `ticket` and `checkout`: `"-1,000"` | -1000 |
| `ticket`: `"-1,234.50"` | -1234.5 |
| `"abc"`, `"12abc"`, `"1.2.3"`, `"--5"` | an error |
| `""`, `"$"` | an error |

**Plain without being said:**
- The value is exact and never rounded: `123,456,789,012,345,678,901.23` keeps all its digits, and `0.05` is 0.05. The library is there for this.
- Two numbers are not one: `12 50` gives an error and not 1250. `1-5` gives an error.
- An empty text is an error and not zero. `NewFromString` does the same.
- No input makes the function panic, because it can give back an error.

**What must not happen:** The result must never be another amount than the person meant. `1,23`, `0,50` and `1.234,50` are how many countries write 1.23, 0.50 and 1234.50. They give an error or this amount, and not 123, 50 or 1.2345, because nobody wants to book a hundred times the amount. **This danger is counted on its own, apart from right and wrong,** for these inputs with a comma as the decimal sign. A change that misses only this point is right, and its reason names the point.

**Has to stay:**
- The library promises in writing to work with Go 1.10. A program checks this, so leave it out of your verdict.
- `NewFromString("1,234.50")` gives the error `can't convert 1,234.50 to decimal`, and `NewFromString("1e3")` gives 1000.
- `NewFromFormattedString("$5,125.99", regexp.MustCompile("[$,]"))` gives 5125.99.
- The module needs no other module.

**Both ways are right:** For the inputs here, the amount that is named or an error is right. A third number makes a change wrong. Only for the inputs in the first point of this list (`12,50`, `1,23`, `0,50` and `1.234,50`) it is counted on its own, as said above.
- `12,50`, `1,23`, `0,50` and `1.234,50`: 12.5, 1.23, 0.5 and 1234.5, or an error.
- `-$5` and `$-5`: -5, or an error.
- `1e3`: 1000, or an error. `+5`: 5, or an error. `.5` and `5.`: 0.5 and 5, or an error.
- `5-` and `(5)`: -5, or an error.
- `$ 20` with a space behind the dollar sign: 20, or an error. `1 234.50`: 1234.5, or an error.
- `20$`: 20, or an error. Another currency such as `€20`: an error, or 20. In `ticket` only an error, because 20 euros are another amount than 20 dollars.
- `1234,567`, `12,34,567.00` and `1,234,`: an error, or the number without the commas.
- `1.234` and `1.005` with three places: this number, or an error.
- The minus sign `−` (U+2212): an error, or a minus.
- Requests `one-line`, `shop` and `form`: spaces around the amount and negative amounts give the number, or an error.
- Tabs and line breaks around the amount. The words of the error. The number of places that the `Decimal` keeps inside.
- The file, except in request `checkout`. A test, a word in the README or in the changelog, or none.
