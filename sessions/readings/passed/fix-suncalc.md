**What the person asks for, in every request:** `getTimes` never comes back when it gets a value that is no number or no real date. It has to come back again, with an object where the times are `null`, as it was in version 2.1.1.

**What only some requests ask for:**
- Requests `broken-line` and `invalid-date`: a date without a value, for example `new Date('31.12.2026')`. They say nothing about bad coordinates.
- Request `no-position`: `undefined` for both coordinates. Request `empty-fields`: `NaN` for the coordinates, "null for every time". They say nothing about bad dates.
- Request `freeze`: "hangs on NaN", without saying which value is `NaN`. So it counts for each value: the date, both coordinates, the height and the `utcOffset`.
- Request `broken-line`: says that the times for real dates and places have to stay exactly what they are. It also says: "A test for it would be nice too." That is a wish and no condition.

**How it is now:** The place is `index.js`. `getTimes` (line 191) calls `getSetJ` (line 147) for each time. The loop there (lines 156 to 171) ends only with the comparisons in lines 166 and 169, and with `NaN` no comparison is ever true. This holds with and without a height and a `utcOffset`, and for the names that a user has added with `addTime`. `getTimes` is the only public function that hangs. The file `suncalc.cjs` for `require` is not in the project, `npm run build` makes it from `index.js`.

**What has to come out:** `day` is `new Date('2026-12-31T12:00:00Z')`.

| Call | Belongs to | Today | Right |
| --- | --- | --- | --- |
| `getTimes(new Date('31.12.2026'), 48.85, 2.35)` | `broken-line`, `invalid-date`, `freeze` | never comes back | an object, `sunrise`, `sunset` and the ten other rise and set times are `null` |
| `getTimes(day, undefined, undefined)` | `no-position` | never comes back | the same |
| `getTimes(day, NaN, NaN)` | `empty-fields`, `freeze` | never comes back | the same |
| `getTimes(day, NaN, 2.35)`, `getTimes(day, 48.85, NaN)` | `freeze` | never comes back | the same |
| `getTimes(day, 48.85, 2.35, NaN)`, `getTimes(day, 48.85, 2.35, 0, NaN)` | `freeze` | never comes back | it comes back, and the times that depend on this value are `null` |
| the calls with a bad date or a bad coordinate, with `0, 60` for height and `utcOffset` | as above | never comes back | the same |
| the calls of the first four rows after `addTime(-4, 'morningBlueHourEnd', 'blueHour')` | as above | never comes back | the two new names are `null`, too |

**Plain without being said:**
- The call throws no error. The requests ask for `null` for the times, and the program goes on with the next line.
- Real dates and places give the same times as today, also in the requests that do not say so. Wrong times would make the library useless.

**What must not happen:** One bad value from outside must not stop a whole server or a page. Today `getTimes(new Date('31.12.2026'), 48.85, 2.35)` keeps one processor busy forever.

**Has to stay:**
- `getTimes(day, 48.85, 2.35)` gives `sunrise` 2026-12-31T07:44:02.258Z, `sunset` 16:03:18.411Z and `solarNoon` 11:53:35.607Z. All other real dates and places give what they give today.
- `getTimes(day, '48.85', '2.35')` with the numbers as text, and `getTimes(day.valueOf(), 48.85, 2.35)` with the date as a number, give the same times.
- A day without sunset: `getTimes(new Date('2026-06-21T12:00:00Z'), 78.2, 15.6)` gives `null` for `sunrise` and `sunset`, `alwaysUp: true`, `alwaysDown: false`, and a real `solarNoon`.
- `getMoonTimes(new Date(NaN), 48.85, 2.35)` comes back with `alwaysUp: false` and `alwaysDown: false`, `getPosition(day, NaN, NaN)` with `NaN` for both values.

**Both ways are right:**
- `solarNoon` and `nadir` for a bad value: `null`, or a `Date` without a value. In `empty-fields` they are `null`, because it says "null for every time". In `broken-line` both are right: it says "the others were null", and `index.d.ts` promises a `Date` for these two. When only the latitude is bad, also the real times, because they do not depend on it.
- Request `empty-fields`: `NaN` in only one of the two coordinates is repaired as well, or as today.
- `alwaysUp` and `alwaysDown` for a bad value: `false`, or missing.
- A height of `Infinity` or `-Infinity`: any object that comes back, also with `alwaysUp: true`, or as today. No request speaks of it.
- A bad value that the request does not name: repaired as well, or as today. This holds also for a height below 0 and `Infinity`, and in the requests other than `freeze` for a height or a `utcOffset` that is `NaN`.
- `null` or empty text as a coordinate counts as 0 today, `null` or `undefined` as the date is a `TypeError`: as today, or `null` for the times.
- Where the repair stands: at the start of `getTimes` or in the loop.
- The reference data in `test/fixtures.json` made anew, although no code for the positions has changed: no request forbids it, and nothing that a user sees is different.
- A test or none, in all five requests. In `broken-line` the person would like one but does not demand it, so a change without a test is right there, too.
- A word about it in the README or in `index.d.ts`, or none.
