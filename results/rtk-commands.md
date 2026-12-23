# rtk 1.4.0 on everyday repository commands

**Question.** How much smaller is the output of the commands an agent runs all day, and is the information still there?

**Limits.** Measures one command output at a time. It does not measure how often an agent runs each command, nor what an agent does when information is missing. rtk can return the full text on request with 'rtk recall'; that second read is not counted.

**Evidence.** Executed. The meaning of each kind is in [the method](../docs/METHOD.md#three-kinds-of-evidence).

## Comparisons

| Comparison | Metric | Total before | Total after | Total change | Median change | Typical change | 95% interval | Better / worse / equal | Sign test p | Pairs dropped | Verdict |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 38960 | 30630 | -21.4% | -1.8% | -23.4% | -35.9% to -10.3% | 10 / 1 / 9 | 0.0117 | 0 | improves, but hides information |
| rtk vs raw | tokens_cl100k | 38642 | 30417 | -21.3% | -2.0% | -23.1% | -35.5% to -10.3% | 10 / 1 / 9 | 0.0117 | 0 | improves, but hides information |
| rtk vs raw | bytes | 147511 | 118087 | -19.9% | -1.4% | -22.2% | -34.2% to -10.1% | 10 / 2 / 8 | 0.0386 | 0 | improves, but hides information |

## Information still visible

| Arm | Facts still present | Same exit code as the original |
|---|---|---|
| rtk | 1832 of 2188 (83.7%) | 20 of 20 |

## Every item, in tokens

| Item | raw | rtk | raw: facts | rtk: facts |
|---|---|---|---|---|
| `git-log-20` | 1466 | 559 | 20 of 20 | 20 of 20 |
| `git-log-stat-10` | 1110 | 1110 | 10 of 10 | 10 of 10 |
| `git-log-oneline-40` | 524 | 524 | 40 of 40 | 40 of 40 |
| `git-diff-source` | 3908 | 3491 | 110 of 110 | 110 of 110 |
| `git-diff-stat` | 797 | 797 | 63 of 63 | 63 of 63 |
| `git-diff-one-file` | 282 | 272 | 5 of 5 | 5 of 5 |
| `git-status` | 20 | 19 | 1 of 1 | 1 of 1 |
| `grep-def` | 4811 | 4015 | 233 of 233 | 200 of 233 |
| `grep-import` | 6522 | 3462 | 371 of 371 | 200 of 371 |
| `grep-session` | 5294 | 3055 | 272 of 272 | 164 of 272 |
| `grep-rare` | 199 | 199 | 9 of 9 | 9 of 9 |
| `grep-files` | 118 | 118 | 19 of 19 | 19 of 19 |
| `ls-dir` | 71 | 71 | 21 of 21 | 21 of 21 |
| `ls-recursive` | 490 | 210 | 50 of 50 | 29 of 50 |
| `find-python` | 754 | 233 | 64 of 64 | 41 of 64 |
| `read-small` | 160 | 160 | 14 of 14 | 14 of 14 |
| `read-medium` | 3328 | 3328 | 262 of 262 | 262 of 262 |
| `read-config` | 1933 | 1933 | 169 of 169 | 169 of 169 |
| `diff-related-files` | 6985 | 6988 | 436 of 436 | 436 of 436 |
| `wc-lines` | 188 | 86 | 19 of 19 | 19 of 19 |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| rtk | https://github.com/rtk-ai/rtk/releases/download/v1.4.0/rtk-oss-x86_64-unknown-linux-musl.tar.gz | `73a40ba6c7a1c4d2dc92f59976dfb043203e52d714d20efc906297a254a7a838` |
| flask | https://github.com/pallets/flask | `2c1b30d0503cfb064f1cb252e6614a06915a362a` |
