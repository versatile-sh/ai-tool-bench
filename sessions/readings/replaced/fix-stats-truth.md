**What the person asks for, in every request:** `PercentileNearestRank` must not go one rank too far when `n * p / 100` is exactly a whole number.

**How it is now:** `float64(il) * percent / 100` in `percentile.go` can come out a tiny bit above the whole number, and `math.Ceil` then goes to the next one.

**What has to come out:**

| Values | Percent | Today | Right |
| ---: | ---: | ---: | ---: |
| 250 | 64.4 | 162 | 161 |
| 1000 | 99.9 | 1000 | 999 |

**Plain without being said:** the same for every percent with one digit after the point, not only for these two.

**Has to stay:** a rank that lies between two numbers goes up: 50% of 5 values is the third one, and 40.1% as well. The errors for wrong input stay, and so do all other functions.

**Wrong:** to round to the nearest whole number, or to round down.

**Both ways are right:** a small tolerance, whole numbers instead of fractions, or another order of the calculation, as long as the ranks are right; `DOCUMENTATION.md`; a test, or none.
