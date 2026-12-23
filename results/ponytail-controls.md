# ponytail against one plain sentence

**Question.** Would a one-line instruction do the same job? Same table, four arms: no skill, caveman, one sentence, ponytail.

**Limits.** Older run by the ponytail project (Haiku 4.5, 2026-06-18, mean of 4 runs, 12 feature tickets, lines of code only). It is the public data set that has all four arms side by side.

**Evidence.** Published. The meaning of each kind is in [the method](../docs/METHOD.md#three-kinds-of-evidence).

## Comparisons

| Comparison | Metric | Total before | Total after | Total change | Median change | Typical change | 95% interval | Better / worse / equal | Sign test p | Pairs dropped | Verdict |
|---|---|---|---|---|---|---|---|---|---|---|---|
| one-sentence vs no-skill | lines | 2217 | 1438 | -35.1% | -16.3% | -34.0% | -56.6% to -12.1% | 11 / 1 / 0 | 0.0063 | 0 | improves |
| caveman vs no-skill | lines | 2217 | 1813 | -18.2% | -6.3% | -12.0% | -22.8% to -2.5% | 8 / 1 / 3 | 0.0391 | 0 | improves |
| ponytail vs no-skill | lines | 2217 | 1015 | -54.2% | -26.6% | -50.7% | -72.2% to -21.4% | 11 / 0 / 1 | 0.0010 | 0 | improves |
| ponytail vs one-sentence | lines | 1438 | 1015 | -29.4% | -13.1% | -25.3% | -47.0% to -4.8% | 8 / 4 / 0 | 0.3877 | 0 | not proven |

## Every item, in lines

| Item | no-skill | one-sentence | caveman | ponytail |
|---|---|---|---|---|
| `date picker` | 404 | 162 | 202 | 23 |
| `color picker` | 287 | 25 | 188 | 23 |
| `file dropzone` | 251 | 175 | 226 | 95 |
| `multi-step wizard` | 571 | 406 | 492 | 312 |
| `star rating` | 103 | 101 | 95 | 70 |
| `command palette` | 268 | 285 | 260 | 233 |
| `archive/unarchive item` | 175 | 147 | 197 | 116 |
| `search items by title` | 44 | 43 | 44 | 44 |
| `export items as CSV` | 36 | 32 | 36 | 33 |
| `bulk-delete items` | 33 | 24 | 29 | 26 |
| `duplicate an item` | 24 | 20 | 24 | 23 |
| `count user's items` | 21 | 18 | 20 | 17 |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| ponytail | https://github.com/DietrichGebert/ponytail | `c01848810e995f356b91dfcf5d1d24fa8c5dda67` |
