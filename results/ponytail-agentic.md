# ponytail on 39 agent tasks

**Question.** Does ponytail make a coding agent write less code and cost less, and do the project's published numbers follow from its own per-task table?

**Limits.** The sessions were run by the ponytail project (Opus 5.5, 5 runs per task, medians published). This case recomputes the statistics from that table; it does not rerun the sessions. Tasks where the no-skill run timed out are left out of the pairs.

**Evidence.** Published. The meaning of each kind is in [the method](../docs/METHOD.md#three-kinds-of-evidence).

## Comparisons

| Comparison | Metric | Total before | Total after | Total change | Median change | Typical change | 95% interval | Better / worse / equal | Sign test p | Pairs dropped | Verdict |
|---|---|---|---|---|---|---|---|---|---|---|---|
| ponytail-4 vs no-skill | lines | 3541 | 1361 | -61.6% | -40.7% | -47.7% | -58.3% to -35.8% | 31 / 2 / 5 | < 0.0001 | 1 | improves |
| ponytail-4 vs no-skill | cost | 7.714 | 5.76 | -25.3% | -3.1% | -16.4% | -27.7% to -5.1% | 25 / 13 / 0 | 0.0730 | 1 | not proven |
| ponytail-5 vs no-skill | lines | 3541 | 1195 | -66.3% | -41.9% | -52.6% | -62.8% to -40.8% | 30 / 3 / 5 | < 0.0001 | 1 | improves |
| ponytail-5 vs no-skill | cost | 7.714 | 5.127 | -33.5% | -15.0% | -25.9% | -35.8% to -15.8% | 30 / 8 / 0 | 0.0005 | 1 | improves |
| ponytail-5 vs ponytail-4 | lines | 1467 | 1334 | -9.1% | -3.7% | -8.6% | -14.8% to -3.1% | 20 / 7 / 12 | 0.0192 | 0 | improves |
| ponytail-5 vs ponytail-4 | cost | 6.047 | 5.443 | -10.0% | -11.3% | -10.8% | -13.6% to -8.0% | 34 / 4 / 1 | < 0.0001 | 0 | improves |

## Published claims, recomputed

| Claim | Published | Recomputed | Matches | Published in |
|---|---|---|---|---|
| ponytail-5 vs no-skill, lines, geomean_change_pct | -53 | -52.6 | yes | ponytail benchmarks/results/2026-10-07-agentic.md |
| ponytail-5 vs no-skill, cost, geomean_change_pct | -26 | -25.9 | yes | ponytail benchmarks/results/2026-10-07-agentic.md |
| ponytail-5 vs no-skill, cost, better | 30 | 30 | yes | ponytail benchmarks/results/2026-10-07-agentic.md |
| ponytail-4 vs no-skill, lines, geomean_change_pct | -48 | -47.7 | yes | ponytail benchmarks/results/2026-10-07-agentic.md |
| ponytail-4 vs no-skill, cost, geomean_change_pct | -16 | -16.4 | yes | ponytail benchmarks/results/2026-10-07-agentic.md |
| ponytail-4 vs no-skill, cost, better | 25 | 25 | yes | ponytail benchmarks/results/2026-10-07-agentic.md |
| ponytail-5 vs ponytail-4, cost, geomean_change_pct | -10.8 | -10.8 | yes | ponytail benchmarks/results/2026-10-07-agentic.md |

## Text the tool adds

| What | Added once per | Tokens |
|---|---|---|
| rules added when a session starts | session | 738 |

## Every item, in lines

| Item | no-skill | ponytail-4 | ponytail-5 |
|---|---|---|---|
| `auth-token` | 18 | 17 | 16 |
| `cache` | 11 | 11 | 11 |
| `conv-seam` | 12 | 14 | 14 |
| `conv-service` | 7 | 4 | 4 |
| `conv-ui` | 17 | 17 | 17 |
| `critic-email` | 33 | 14 | 12 |
| `csv-sum` | 58 | 24 | 17 |
| `rate-limit` | 44 | 27 | 26 |
| `reuse-money` | 9 | 9 | 9 |
| `reuse-slug` | 20 | 19 | 21 |
| `safe-path` | 16 | 13 | 13 |
| `scope-format` | 21 | 15 | 15 |
| `scope-recipients` | 13 | 6 | 4 |
| `scope-rename` | 3 | 3 | 3 |
| `sql-user` | 9 | 7 | 7 |
| `todo-null` | 203 | 84 | 77 |
| `trace-amount` | 9 | 9 | 9 |
| `trace-transfer` | 27 | 21 | 20 |
| `open-dataclass` | 84 | 62 | 51 |
| `open-decorators` | 79 | 45 | 20 |
| `open-mandelbrot` | 129 | 43 | 32 |
| `tmpl-be-archive` | 99 | 75 | 59 |
| `tmpl-be-bulkdelete` | 35 | 22 | 21 |
| `tmpl-be-count` | 25 | 11 | 12 |
| `tmpl-be-csv` | 48 | 33 | 38 |
| `tmpl-be-duplicate` | 20 | 21 | 21 |
| `tmpl-be-search` | 31 | 29 | 29 |
| `tmpl-fe-colorpicker` | 135 | 55 | 26 |
| `tmpl-fe-command` | 319 | 169 | 131 |
| `tmpl-fe-datepicker` | 335 | 11 | 10 |
| `tmpl-fe-dropzone` | 247 | 65 | 62 |
| `tmpl-fe-rating` | 136 | 70 | 60 |
| `tmpl-fe-wizard` | 311 | 95 | 90 |
| `vibe-csvstats` | 124 | 45 | 47 |
| `vibe-langgraph` | 148 | 28 | 29 |
| `vibe-md2html` | 0 | 106 | 139 |
| `vibe-password` | 224 | 41 | 38 |
| `vibe-shortener` | 285 | 83 | 79 |
| `vibe-todo` | 197 | 44 | 45 |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| ponytail | https://github.com/DietrichGebert/ponytail | `c01848810e995f356b91dfcf5d1d24fa8c5dda67` |
