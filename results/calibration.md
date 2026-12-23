# Calibration: tools whose result is known in advance

**Question.** Does the instrument report zero for a tool that does nothing, spot a lossless saving, and catch a tool that deletes information?

**Limits.** Proves the instrument, not any product. It says nothing about AI models.

**Evidence.** Executed. The meaning of each kind is in [the method](../docs/METHOD.md#three-kinds-of-evidence).

## Comparisons

| Comparison | Metric | Total before | Total after | Total change | Median change | Typical change | 95% interval | Better / worse / equal | Sign test p | Pairs dropped | Verdict |
|---|---|---|---|---|---|---|---|---|---|---|---|
| identity vs raw | tokens | 22382 | 22382 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| identity vs raw | tokens_cl100k | 22253 | 22253 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| identity vs raw | bytes | 73173 | 73173 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| jq-compact vs raw | tokens | 22382 | 15362 | -31.4% | -35.0% | -31.8% | -36.3% to -26.5% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| jq-compact vs raw | tokens_cl100k | 22253 | 14761 | -33.7% | -36.3% | -33.6% | -38.5% to -27.9% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| jq-compact vs raw | bytes | 73173 | 51365 | -29.8% | -32.5% | -30.6% | -36.1% to -24.1% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| cut-400 vs raw | tokens | 22382 | 1245 | -94.4% | -94.6% | -92.8% | -95.4% to -87.9% | 10 / 0 / 0 | 0.0020 | 0 | improves, but hides information |
| cut-400 vs raw | tokens_cl100k | 22253 | 1245 | -94.4% | -94.5% | -92.7% | -95.4% to -87.9% | 10 / 0 / 0 | 0.0020 | 0 | improves, but hides information |
| cut-400 vs raw | bytes | 73173 | 4000 | -94.5% | -94.9% | -92.9% | -95.6% to -88.0% | 10 / 0 / 0 | 0.0020 | 0 | improves, but hides information |

## Information still visible

| Arm | Facts still present | Same exit code as the original |
|---|---|---|
| identity | 614 of 614 (100.0%) | 10 of 10 |
| jq-compact | 614 of 614 (100.0%) | 10 of 10 |
| cut-400 | 94 of 614 (15.3%) | 10 of 10 |

## Every item, in tokens

| Item | raw | identity | jq-compact | cut-400 | raw: facts | identity: facts | jq-compact: facts | cut-400: facts |
|---|---|---|---|---|---|---|---|---|
| `ccusage_weekly_focused_v20_snapshot` | 553 | 553 | 358 | 124 | 13 of 13 | 13 of 13 | 13 of 13 | 9 of 13 |
| `glab_issue_list_raw` | 2106 | 2106 | 1728 | 137 | 45 of 45 | 45 of 45 | 45 of 45 | 12 of 45 |
| `glab_mr_list_raw` | 2934 | 2934 | 2341 | 138 | 71 of 71 | 71 of 71 | 71 of 71 | 10 of 71 |
| `oc_pods` | 2553 | 2553 | 1500 | 105 | 52 of 52 | 52 of 52 | 52 of 52 | 11 of 52 |
| `phpstan_raw` | 2646 | 2646 | 1771 | 111 | 30 of 30 | 30 of 30 | 30 of 30 | 8 of 30 |
| `playwright_test_reporter_json_raw` | 2005 | 2005 | 1619 | 122 | 59 of 59 | 59 of 59 | 59 of 59 | 15 of 59 |
| `ruff_analyze_graph_raw` | 5111 | 5111 | 3307 | 161 | 301 of 301 | 301 of 301 | 301 of 301 | 11 of 301 |
| `ruff_check_long_message_raw` | 510 | 510 | 333 | 115 | 10 of 10 | 10 of 10 | 10 of 10 | 6 of 10 |
| `ruff_check_repeated_raw` | 509 | 509 | 323 | 117 | 11 of 11 | 11 of 11 | 11 of 11 | 6 of 11 |
| `ruff_check_tied_raw` | 3455 | 3455 | 2082 | 115 | 22 of 22 | 22 of 22 | 22 of 22 | 6 of 22 |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| jq | https://github.com/jqlang/jq/releases/download/jq-1.8.1/jq-linux-amd64 | `020468de7539ce70ef1bceaf7cde2e8c4f2ca6c3afb84642aabc5c97d9fc2a0d` |
| fixtures | https://github.com/rtk-ai/rtk | `a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa` |
