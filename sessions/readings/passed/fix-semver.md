**What the person asks for, in every request:** The range `>=1.0.0-0 <2.0.0` has to take the prerelease `1.5.0-beta.1`. Today only a range with a prerelease in both parts takes it. One `-0` has to be enough.

**What only some requests ask for:**
- Request `plugin-file`: "When one part of a range asks for prereleases, then the whole range should take them. Two ranges with || between them are separate though, one must not change the other." It names `Check` and `Validate`, the range has a comma, and it asks for a test.
- Request `both-parts`: "One should be enough. Ranges without any -0 still have to skip prereleases of course".
- Request `one-is-enough`: "one -0 should be enough".
- Request `says-false`: only the one example, with `Check`.

**How it is now:** The place is `constraints.go`. A range is a list of parts, and the parts between two `||` belong together.
- Each kind of part refuses a prerelease by itself when its own version has none: lines 314, 353, 398, 414, 429, 462, 494 and 523. So `<2.0.0` says no.
- `Validate` (line 79) has the same check once more in line 91.
- Users get there with `NewConstraint(text)` and then `Check` (line 56) or `Validate`, and with `UnmarshalText` (line 138).

**What has to come out:** The result of `Check`, and the first result of `Validate`.

| Range | Version | Today | Right |
| --- | --- | --- | --- |
| `>=1.0.0-0 <2.0.0` and `>=1.0.0-0, <2.0.0` | `1.5.0-beta.1` | false | true, `Validate` gives no errors |
| `>=1.0.0-0 <2.0.0` | `2.1.0-beta.1`, `0.9.0-beta.1`, `2.0.0` | false | false |
| `>=1.0.0-0 <2.0.0` | `1.5.0` | true | true |
| `>=1.0.0 <2.0.0-0` | `1.5.0-beta.1` | false | true |
| `>=1.0.0 <2.0.0` | `1.5.0-beta.1` | false | false |
| `>=1.0.0-0 <2.0.0 \|\| >=3.0.0 <4.0.0` | `1.5.0-beta.1` | false | true |
| `>=1.0.0-0 <2.0.0 \|\| >=3.0.0 <4.0.0` | `3.5.0-beta.1` | false | false |

**Plain without being said:**
- `Check` and `Validate` say the same. They do so today for every range in the table, and two answers to one question would be useless.
- The order of the parts does not matter: `<2.0.0 >=1.0.0-0` takes `1.5.0-beta.1`, too.
- The other signs work in the same way: `>=1.0.0-0 <=2.0.0`, `1.0.0-0 - 2.0.0`, `>1.0.0-0 ^1.2.0` and `>=1.0.0-0 1.x` take `1.5.0-beta.1`. In `plugin-file` another prerelease than `-0` counts as well, as in `>=1.0.0-beta.2 <2.0.0`: "When one part of a range asks for prereleases, then the whole range should take them."
- Ranges with `||` stay separate in every request, and a range without any prerelease skips them. The README promises it: "constraints without a pre-release comparator will skip pre-release versions".
- A constraint that was read with `UnmarshalText` behaves like one from `NewConstraint`.

**Has to stay:**
- `>=1.0.0-0 <2.0.0-0` takes `1.5.0-beta.1` and refuses `2.0.0-beta.1`. `>=1.0.0-0` alone takes `1.5.0-beta.1`, `<2.0.0` alone refuses it.
- `>=1.0.0 <2.0.0` takes `1.5.0`.
- `!=1.5.0-beta.1` in a range still refuses just this version.
- `Validate` of `>=1.0.0 <2.0.0` for `1.5.0-beta.1` gives one error: `1.5.0-beta.1 is a prerelease version and the constraint is only looking for release versions`.
- `String()` gives the range as it was written: `>=1.0.0-0 <2.0.0`.

**Both ways are right:**
- `2.0.0-beta.1` in `>=1.0.0-0 <2.0.0`: true, because it comes before `2.0.0` in the order of versions, or false, because it belongs to `2.0.0`.
- Requests `says-false`, `both-parts` and `one-is-enough`: a prerelease other than `-0` in one part, as in `>=1.0.0-beta.2 <2.0.0`: it is enough for the whole range, or it stays as today. They speak of `-0`.
- The errors that `Validate` gives for a version that does not fit, for example `2.1.0-beta.1`: their number and their words.
- Where and when it is decided that a range takes prereleases.
- `>=1.0.0-0 !=1.5.x` for `1.5.3-beta.1`: false as today, or true. In this library `1.5.x` without a prerelease does not take `1.5.3-beta.1`, so a range that leaves out `1.5.x` may take it. A version outside of the part that is left out is not open: in the requests other than `says-false`, `>=1.0.0-0 !=1.5.x` takes `1.6.0-beta.1`, because one part asks for prereleases. In `says-false` it may stay as today, because this request names only its one range.
- `!=1.4.0` alone for a prerelease: `Check` says true today and `Validate` says false. This stays, or one of them is adapted.
- A test in the three requests that ask for none, or no test. A word in the README or in the changelog, or none.
