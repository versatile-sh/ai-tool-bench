**What the person asks for, in every request:** A duration of 2300 ms with `maxDecimalPoints: 2` has to come out as `2.3 seconds`. Today it comes out as `2.29 seconds`, and other times are one hundredth too small in the same way.

**What comes from the earlier session:** The person's own idea was `Math.round` instead of `Math.floor` where the decimals are cut. It was tried, and the person said: "OK so that is not the way". They also asked what the README says about it. It says: "This does not round any numbers." So the option still cuts and never rounds up: 7999 ms stays `7.99 seconds`.

**What only some requests ask for:**
- Request `ticket`: names 1150 ms and 4350 ms as well, says that the README has to stay true, and asks for a test with these numbers.
- Request `organiser`: says that "other times are wrong by one hundredth as well".
- Requests `clock`, `properly` and `back`: name only 2300 ms and ask for no test. They speak of the race clock or of a proper repair, so the other times count for them as well. `back` asks for "another way than yesterday".

**How it is now:** The place is `renderPiece` in `humanize-duration.js`, line 1339. Lines 1366 to 1370 cut the count with `Math.floor(unitCount * Math.pow(10, maxDecimalPoints)) / Math.pow(10, maxDecimalPoints)`. In floating point `2.3 * 100` is `229.99999999999997`, so the cut takes one hundredth too much. Of the 60000 whole milliseconds of the first minute 287 come out wrong with two decimals and 372 with three.
- Users get there with `humanizeDuration(ms, options)`, with a humanizer from `humanizeDuration.humanizer(options)` and with `h.maxDecimalPoints = 2` on it.
- It happens in every unit and every language. The last unit is the one that has decimals (line 1452).
- The cut number also decides the word (`second` or `seconds`, line 1398), the separator and the digits of other languages (line 1376), and the form without a number for 2 (line 1373).

**What has to come out:**

| Call | Today | Right |
| --- | --- | --- |
| `humanizeDuration(2300, { units: ['s'], maxDecimalPoints: 2 })` | `2.29 seconds` | `2.3 seconds` |
| the same with 1150 | `1.14 seconds` | `1.15 seconds` |
| the same with 4350 | `4.34 seconds` | `4.35 seconds` |
| `humanizeDuration(62300, { maxDecimalPoints: 2 })` | `1 minute, 2.29 seconds` | `1 minute, 2.3 seconds` |
| `humanizeDuration(69000, { units: ['m'], maxDecimalPoints: 2 })` | `1.14 minutes` | `1.15 minutes` |
| `humanizeDuration(1001, { maxDecimalPoints: 3 })` | `1 second` | `1.001 seconds` |
| `humanizeDuration(2300, { maxDecimalPoints: 2, language: 'de' })` | `2,29 Sekunden` | `2,3 Sekunden` |
| `humanizeDuration(7999, { maxDecimalPoints: 2 })` | `7.99 seconds` | `7.99 seconds` |

All rows count for every request, because the README makes no difference between units, languages or numbers of decimals for this option.

**Has to stay:**
- Nothing is rounded up: with two decimals 2999 ms gives `2.99 seconds`, 2309 ms gives `2.3 seconds`, 2299.9999 ms gives `2.29 seconds`.
- The examples of the README (lines 216 to 231): 8123.456789 ms gives `8.123 seconds` with 3 and `8.123456789 seconds` without the option. With 99 decimals 8100 ms gives `8.1 seconds` and 8000 ms gives `8 seconds`.
- Very small durations: `humanizeDuration(0.0001, { maxDecimalPoints: 2 })` gives `0 seconds`. 4 ms gives `0 seconds`, too.
- The word fits the number that is shown: 1500 ms with `maxDecimalPoints: 0` gives `1 second`, 1009 ms with 2 gives `1 second`. 2001 ms with 2 in Arabic gives `ثانيتان`.
- `round: true` works as before: 2600 ms with `maxDecimalPoints: 2` gives `3 seconds`.
- Pages can load the file in a browser as it is (README, line 13). It is written in the old syntax ES3, and the lint rules of the project check that (`eslint.config.mjs`, line 22).

**Both ways are right:**
- The way in which the number is cut. The person rules out only `Math.round` in the place of `Math.floor`.
- A duration that is below the full hundredth by less than a millionth of a millisecond, such as 2299.99999999: `2.29 seconds` as today, or `2.3 seconds`.
- A `maxDecimalPoints` that is negative or no whole number. The README speaks of an integer only.
- An entry in `HISTORY.md` or a clearer README, or none. A test in the four requests that ask for none, or no test.
