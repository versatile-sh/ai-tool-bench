# Calibration: tools whose result is known in advance

**The idea.** Check the scale with known weights: three tools whose right answer is known before the test.

**Question.** Does the instrument report zero for a tool that does nothing, spot a lossless saving, and catch a tool that deletes information?

## How this test is built

|  |  |
|---|---|
| **Test** | Calibration |
| **Jobs** | 10 public JSON files |
| **Why each item counts on its own** | each item is another file; the tools of this case have a known answer on any file, so it does not matter that some files come from the same program |
| **Runs** | 2 per file and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none |
| **Model** | none |
| **What counts as quality** | Information still visible. The right answers are 614 of 614 for a copy and for a change of spacing, and far less for a cut. |
| **Who judges** | a program: it looks for every quoted name and message of the original in the output |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Proves the instrument, not any product. It says nothing about AI models. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 614 of 614 (100.0%) | 22,382 | the reference | 22,253 | the reference | 73,173 | the reference |
| identity | information still visible: 614 of 614 (100.0%) | 22,382 | 0.0% (0.0% to 0.0%) | 22,253 | 0.0% (0.0% to 0.0%) | 73,173 | 0.0% (0.0% to 0.0%) |
| jq-compact | information still visible: 614 of 614 (100.0%) | 15,362 | -31.8% (-36.8% to -18.8%) | 14,761 | -33.6% (-39.1% to -22.6%) | 51,365 | -30.6% (-36.6% to -19.7%) |
| cut-400 | information still visible: 94 of 614 (15.3%) | 1,245 | -92.8% (-95.6% to -76.4%) | 1,245 | -92.7% (-95.6% to -76.2%) | 4,000 | -92.9% (-95.8% to -77.2%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, raw. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

## How to read the numbers

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became one fifth smaller.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.

## Verdicts and their proof

### identity vs raw

**Thesis.** A tool that copies its input changes nothing, so the instrument must report exactly zero.

**Verdict: no change.**

**Quality first**

- information still visible: 614 of 614 (100.0%), against 614 of 614 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically 0.0%; 95% interval: 0.0% to 0.0%
- same exit code as the original in 10 of 10

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 10; a fair coin would split 0 items at least this unevenly with probability 1.0000
- 10 of 10 items did not change at all; the median change is 0.0%
- tokens_cl100k: 0.0% (0.0% to 0.0%), no change
- bytes: 0.0% (0.0% to 0.0%), no change

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- count tokens with a second counter: no change
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** any change at all, because all items gave the same change. The number holds for a test that asks 3 questions at once.

### jq-compact vs raw

**Thesis.** Removing only the spacing of JSON makes it smaller and keeps every value.

**Verdict: shorter text in most examples, and quality held.**

**Quality first**

- information still visible: 614 of 614 (100.0%), against 614 of 614 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -31.8%; 95% interval: -36.8% to -18.8%
- better in 10 items, worse in 0, equal in 0; a fair coin would split 10 items at least this unevenly with probability 0.0020
- same exit code as the original in 10 of 10
- tokens_cl100k: -33.6% (-39.1% to -22.6%), shorter text
- bytes: -30.6% (-36.6% to -19.7%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0020 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0059

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -18.8%).

**What this test could have seen on tokens:** a real change of -21.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### cut-400 vs raw

**Thesis.** Throwing text away makes it much smaller, and the instrument must show what went missing.

**Verdict: shorter text in most examples, but information is missing.**

**Quality first**

- information still visible: 94 of 614 (15.3%), against 614 of 614 (100.0%); difference -84.7 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -92.8%; 95% interval: -95.6% to -76.4%
- better in 10 items, worse in 0, equal in 0; a fair coin would split 10 items at least this unevenly with probability 0.0020
- same exit code as the original in 10 of 10
- tokens_cl100k: -92.7% (-95.6% to -76.2%), shorter text
- bytes: -92.9% (-95.8% to -77.2%), shorter text

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0020 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0059

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -76.4%).

**What this test could have seen on tokens:** a real change of -80.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| identity vs raw | information still visible | 614 of 614 (100.0%) | 614 of 614 (100.0%) | 0.0 points, everything counted | 0 / 0 / 614 | everything counted | **held** |
| jq-compact vs raw | information still visible | 614 of 614 (100.0%) | 614 of 614 (100.0%) | 0.0 points, everything counted | 0 / 0 / 614 | everything counted | **held** |
| cut-400 vs raw | information still visible | 614 of 614 (100.0%) | 94 of 614 (15.3%) | -84.7 points, everything counted | 0 / 520 / 94 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| identity vs raw | tokens | 22,382 | 22,382 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| identity vs raw | tokens_cl100k | 22,253 | 22,253 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| identity vs raw | bytes | 73,173 | 73,173 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| jq-compact vs raw | tokens | 22,382 | 15,362 | -31.4% | -35.0% | -31.8% | -36.8% to -18.8% | 10 / 0 / 0 | 0.0020 | 0 | shorter text |
| jq-compact vs raw | tokens_cl100k | 22,253 | 14,761 | -33.7% | -36.3% | -33.6% | -39.1% to -22.6% | 10 / 0 / 0 | 0.0020 | 0 | shorter text |
| jq-compact vs raw | bytes | 73,173 | 51,365 | -29.8% | -32.5% | -30.6% | -36.6% to -19.7% | 10 / 0 / 0 | 0.0020 | 0 | shorter text |
| cut-400 vs raw | tokens | 22,382 | 1,245 | -94.4% | -94.6% | -92.8% | -95.6% to -76.4% | 10 / 0 / 0 | 0.0020 | 0 | shorter text |
| cut-400 vs raw | tokens_cl100k | 22,253 | 1,245 | -94.4% | -94.5% | -92.7% | -95.6% to -76.2% | 10 / 0 / 0 | 0.0020 | 0 | shorter text |
| cut-400 vs raw | bytes | 73,173 | 4,000 | -94.5% | -94.9% | -92.9% | -95.8% to -77.2% | 10 / 0 / 0 | 0.0020 | 0 | shorter text |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | identity | jq-compact | cut-400 | raw: facts | identity: facts | jq-compact: facts | cut-400: facts |
|---|---|---|---|---|---|---|---|---|
| `ccusage_weekly_focused_v20_snapshot` | [553](evidence/calibration/ccusage_weekly_focused_v20_snapshot.raw.txt) | [553](evidence/calibration/ccusage_weekly_focused_v20_snapshot.identity.txt) | [358](evidence/calibration/ccusage_weekly_focused_v20_snapshot.jq-compact.txt) | [124](evidence/calibration/ccusage_weekly_focused_v20_snapshot.cut-400.txt) | 13 of 13 | 13 of 13 | 13 of 13 | 9 of 13 |
| `glab_issue_list_raw` | [2,106](evidence/calibration/glab_issue_list_raw.raw.txt) | [2,106](evidence/calibration/glab_issue_list_raw.identity.txt) | [1,728](evidence/calibration/glab_issue_list_raw.jq-compact.txt) | [137](evidence/calibration/glab_issue_list_raw.cut-400.txt) | 45 of 45 | 45 of 45 | 45 of 45 | 12 of 45 |
| `glab_mr_list_raw` | [2,934](evidence/calibration/glab_mr_list_raw.raw.txt) | [2,934](evidence/calibration/glab_mr_list_raw.identity.txt) | [2,341](evidence/calibration/glab_mr_list_raw.jq-compact.txt) | [138](evidence/calibration/glab_mr_list_raw.cut-400.txt) | 71 of 71 | 71 of 71 | 71 of 71 | 10 of 71 |
| `oc_pods` | [2,553](evidence/calibration/oc_pods.raw.txt) | [2,553](evidence/calibration/oc_pods.identity.txt) | [1,500](evidence/calibration/oc_pods.jq-compact.txt) | [105](evidence/calibration/oc_pods.cut-400.txt) | 52 of 52 | 52 of 52 | 52 of 52 | 11 of 52 |
| `phpstan_raw` | [2,646](evidence/calibration/phpstan_raw.raw.txt) | [2,646](evidence/calibration/phpstan_raw.identity.txt) | [1,771](evidence/calibration/phpstan_raw.jq-compact.txt) | [111](evidence/calibration/phpstan_raw.cut-400.txt) | 30 of 30 | 30 of 30 | 30 of 30 | 8 of 30 |
| `playwright_test_reporter_json_raw` | [2,005](evidence/calibration/playwright_test_reporter_json_raw.raw.txt) | [2,005](evidence/calibration/playwright_test_reporter_json_raw.identity.txt) | [1,619](evidence/calibration/playwright_test_reporter_json_raw.jq-compact.txt) | [122](evidence/calibration/playwright_test_reporter_json_raw.cut-400.txt) | 59 of 59 | 59 of 59 | 59 of 59 | 15 of 59 |
| `ruff_analyze_graph_raw` | [5,111](evidence/calibration/ruff_analyze_graph_raw.raw.txt) | [5,111](evidence/calibration/ruff_analyze_graph_raw.identity.txt) | [3,307](evidence/calibration/ruff_analyze_graph_raw.jq-compact.txt) | [161](evidence/calibration/ruff_analyze_graph_raw.cut-400.txt) | 301 of 301 | 301 of 301 | 301 of 301 | 11 of 301 |
| `ruff_check_long_message_raw` | [510](evidence/calibration/ruff_check_long_message_raw.raw.txt) | [510](evidence/calibration/ruff_check_long_message_raw.identity.txt) | [333](evidence/calibration/ruff_check_long_message_raw.jq-compact.txt) | [115](evidence/calibration/ruff_check_long_message_raw.cut-400.txt) | 10 of 10 | 10 of 10 | 10 of 10 | 6 of 10 |
| `ruff_check_repeated_raw` | [509](evidence/calibration/ruff_check_repeated_raw.raw.txt) | [509](evidence/calibration/ruff_check_repeated_raw.identity.txt) | [323](evidence/calibration/ruff_check_repeated_raw.jq-compact.txt) | [117](evidence/calibration/ruff_check_repeated_raw.cut-400.txt) | 11 of 11 | 11 of 11 | 11 of 11 | 6 of 11 |
| `ruff_check_tied_raw` | [3,455](evidence/calibration/ruff_check_tied_raw.raw.txt) | [3,455](evidence/calibration/ruff_check_tied_raw.identity.txt) | [2,082](evidence/calibration/ruff_check_tied_raw.jq-compact.txt) | [115](evidence/calibration/ruff_check_tied_raw.cut-400.txt) | 22 of 22 | 22 of 22 | 22 of 22 | 6 of 22 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | identity | jq-compact | cut-400 |
|---|---|---|---|---|
| `ccusage_weekly_focused_v20_snapshot` | <code>cat tests/fixtures/ccusage_weekly_focused_v20_snapshot.json</code> | <code>cat tests/fixtures/ccusage_weekly_focused_v20_snapshot.json &#124; cat</code> | <code>jq -c . tests/fixtures/ccusage_weekly_focused_v20_snapshot.json</code> | <code>head -c 400 tests/fixtures/ccusage_weekly_focused_v20_snapshot.json</code> |
| `glab_issue_list_raw` | <code>cat tests/fixtures/glab_issue_list_raw.json</code> | <code>cat tests/fixtures/glab_issue_list_raw.json &#124; cat</code> | <code>jq -c . tests/fixtures/glab_issue_list_raw.json</code> | <code>head -c 400 tests/fixtures/glab_issue_list_raw.json</code> |
| `glab_mr_list_raw` | <code>cat tests/fixtures/glab_mr_list_raw.json</code> | <code>cat tests/fixtures/glab_mr_list_raw.json &#124; cat</code> | <code>jq -c . tests/fixtures/glab_mr_list_raw.json</code> | <code>head -c 400 tests/fixtures/glab_mr_list_raw.json</code> |
| `oc_pods` | <code>cat tests/fixtures/oc_pods.json</code> | <code>cat tests/fixtures/oc_pods.json &#124; cat</code> | <code>jq -c . tests/fixtures/oc_pods.json</code> | <code>head -c 400 tests/fixtures/oc_pods.json</code> |
| `phpstan_raw` | <code>cat tests/fixtures/phpstan_raw.json</code> | <code>cat tests/fixtures/phpstan_raw.json &#124; cat</code> | <code>jq -c . tests/fixtures/phpstan_raw.json</code> | <code>head -c 400 tests/fixtures/phpstan_raw.json</code> |
| `playwright_test_reporter_json_raw` | <code>cat tests/fixtures/playwright_test_reporter_json_raw.json</code> | <code>cat tests/fixtures/playwright_test_reporter_json_raw.json &#124; cat</code> | <code>jq -c . tests/fixtures/playwright_test_reporter_json_raw.json</code> | <code>head -c 400 tests/fixtures/playwright_test_reporter_json_raw.json</code> |
| `ruff_analyze_graph_raw` | <code>cat tests/fixtures/ruff_analyze_graph_raw.json</code> | <code>cat tests/fixtures/ruff_analyze_graph_raw.json &#124; cat</code> | <code>jq -c . tests/fixtures/ruff_analyze_graph_raw.json</code> | <code>head -c 400 tests/fixtures/ruff_analyze_graph_raw.json</code> |
| `ruff_check_long_message_raw` | <code>cat tests/fixtures/ruff_check_long_message_raw.json</code> | <code>cat tests/fixtures/ruff_check_long_message_raw.json &#124; cat</code> | <code>jq -c . tests/fixtures/ruff_check_long_message_raw.json</code> | <code>head -c 400 tests/fixtures/ruff_check_long_message_raw.json</code> |
| `ruff_check_repeated_raw` | <code>cat tests/fixtures/ruff_check_repeated_raw.json</code> | <code>cat tests/fixtures/ruff_check_repeated_raw.json &#124; cat</code> | <code>jq -c . tests/fixtures/ruff_check_repeated_raw.json</code> | <code>head -c 400 tests/fixtures/ruff_check_repeated_raw.json</code> |
| `ruff_check_tied_raw` | <code>cat tests/fixtures/ruff_check_tied_raw.json</code> | <code>cat tests/fixtures/ruff_check_tied_raw.json &#124; cat</code> | <code>jq -c . tests/fixtures/ruff_check_tied_raw.json</code> | <code>head -c 400 tests/fixtures/ruff_check_tied_raw.json</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| jq | https://github.com/jqlang/jq/releases/download/jq-1.8.1/jq-linux-amd64 | `020468de7539ce70ef1bceaf7cde2e8c4f2ca6c3afb84642aabc5c97d9fc2a0d` |
| fixtures | https://github.com/rtk-ai/rtk | `a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa` |
