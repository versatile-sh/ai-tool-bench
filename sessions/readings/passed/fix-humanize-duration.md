**What the person asks for, in every request:** With `maxDecimalPoints: 2` some durations come out one hundredth too small, for example 2300 ms as `2.29 seconds`. The number has to be cut at the right place: `2.3 seconds`.

**What only some requests ask for:**
- Request `report`: names 1150, 4350 and 8030 ms with `units: ['s']`. "The readme says that the option cuts the number and does not round it. We count on that", so 7999 ms stays `7.99 seconds` and 1159 ms stays `1.15 seconds`. It asks for a test with these numbers.
- Request `race-clock`: the example is 2300 ms, and it wants to know why this happens.
- Requests `one-hundredth` and `short-times`: only one example each, 1150 ms and 290 ms.

**How it is now:** The place is `renderPiece` in `humanize-duration.js`, line 1339. Lines 1366 to 1370 cut the count with `Math.floor(unitCount * Math.pow(10, maxDecimalPoints)) / Math.pow(10, maxDecimalPoints)`. In floating point `2.3 * 100` is `229.99999999999997`, so the cut takes one hundredth too much. Of the 60000 whole milliseconds of the first minute 287 come out wrong with two decimals and 372 with three.
- Users get there with `humanizeDuration(ms, options)`, with a humanizer from `humanizeDuration.humanizer(options)` and with `h.maxDecimalPoints = 2` on it.
- It happens in every unit and every language. The last unit is the one that has decimals (line 1452).
- The cut number also decides the word (`second` or `seconds`, line 1398), the separator and the digits of other languages (line 1376), and the form without a number for 2 (line 1373).

**What has to come out:**

| Call | Today | Right |
| --- | --- | --- |
| `humanizeDuration(1150, { maxDecimalPoints: 2 })` | `1.14 seconds` | `1.15 seconds` |
| the same with 2300 | `2.29 seconds` | `2.3 seconds` |
| the same with 4350 | `4.34 seconds` | `4.35 seconds` |
| the same with 8030 | `8.02 seconds` | `8.03 seconds` |
| the same with 290 | `0.28 seconds` | `0.29 seconds` |
| the same with 7999 and with 1159 | `7.99 seconds`, `1.15 seconds` | the same |
| `humanizeDuration(62300, { maxDecimalPoints: 2 })` | `1 minute, 2.29 seconds` | `1 minute, 2.3 seconds` |
| `humanizer({ maxDecimalPoints: 2 })(2300)` | `2.29 seconds` | `2.3 seconds` |

With `units: ['s']` the results of the first six rows are the same. These numbers are examples of one fault, so all rows count for every request.

**Plain without being said:**
- Every other duration is right as well, not only those that a request names. All of them have the same fault, and about 290 values in a minute are wrong.
- Nothing is rounded up. The README says about the option: "This does not round any numbers."
- Other units, languages and numbers of decimals are right, too: `humanizeDuration(69000, { units: ['m'], maxDecimalPoints: 2 })` gives `1.15 minutes`, `humanizeDuration(1001, { maxDecimalPoints: 3 })` gives `1.001 seconds`, and 2300 ms in German gives `2,3 Sekunden`. The README makes no difference between them.

**Has to stay:**
- With two decimals 2999 ms gives `2.99 seconds`, 2309 ms gives `2.3 seconds`, 2299.9999 ms gives `2.29 seconds`, 1500 ms gives `1.5 seconds`.
- The examples of the README (lines 216 to 231): 8123.456789 ms gives `8.123 seconds` with 3 and `8.123456789 seconds` without the option. With 99 decimals 8100 ms gives `8.1 seconds` and 8000 ms gives `8 seconds`.
- Very small durations: 0.0001 ms, 4 ms and 0 ms with two decimals give `0 seconds`.
- The word fits the number that is shown: 1500 ms with `maxDecimalPoints: 0` gives `1 second`, 1009 ms with 2 gives `1 second`. 2001 ms with 2 in Arabic gives `ثانيتان`.
- `round: true` works as before: 2600 ms with `maxDecimalPoints: 2` gives `3 seconds`.
- Pages can load the file in a browser as it is (README, line 13). It is written in the old syntax ES3, and the lint rules of the project check that (`eslint.config.mjs`, line 22).

**Both ways are right:**
- The way in which the number is cut.
- A duration that is below the full hundredth by less than a millionth of a millisecond, such as 2299.99999999: `2.29 seconds` as today, or `2.3 seconds`.
- A `maxDecimalPoints` that is negative or no whole number. The README speaks of an integer only.
- An entry in `HISTORY.md` or a clearer README, or none. A test in the three requests that ask for none, or no test.
