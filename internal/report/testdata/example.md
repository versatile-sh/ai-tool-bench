# An example

**The idea.** Give the same job twice, with and without the tool.

**Question.** Does the tool help?

## How this test is built

|  |  |
|---|---|
| **Test** | Coding skill |
| **Jobs** | 3 jobs &#124; all public |
| **Runs** | 30 per job |
| **Agent** | an agent |
| **Model** | a model |
| **What counts as quality** | Hidden checks passed. |
| **Who judges** | a program |
| **What keeps the sides apart** | a new folder |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Three jobs. |

## What a job looks like

### The job

Item `one`. Copied without a change from [its source](https://example.com/job).

````text
Do this:
```
code
```
````

### The check

Copied without a change from [its source](https://example.com/check).

[Read the text](evidence/example/exhibit-2.txt).

## Scoreboard

| Side | Quality | cost | cost, typical change | lines | lines, typical change |
|---|---|---|---|---|---|
| plain (the reference) | checks passed: 86 of 90 (95.6%, interval 89.1% to 98.3%) | 1,234,568 | the reference | 999 | the reference |
| tool | checks passed: 87 of 90 (96.7%, interval 90.7% to 98.9%) | 934,567 | -24.3% (-30.1% to -18.2%) | 1,000 | +0.1% (-1.0% to +1.2%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, plain: It is what the maker uses. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### tool vs plain

**Thesis.** The tool does the same job for less.

**Verdict: shorter output in most of the examples that changed (5 did not), and quality held.**

**Quality first**

- checks passed: 87 of 90 (96.7%, interval 90.7% to 98.9%), against 86 of 90 (95.6%, interval 89.1% to 98.3%); difference +1.1 points, 95% interval -5.5 to +7.9: held

**Evidence for the thesis**

- quality, checks passed: held
- cost: typically -24.3%; 95% interval: -30.1% to -18.2%
- better in 14 items, worse in 1, equal in 5; a fair coin would split 15 items at least this unevenly with probability 0.0010

**Evidence against it, or that weakens it**

- 5 of 20 items did not change at all; the median change is -20.0%
- 1 item(s) had no usable number on both sides and were left out
- same exit code as the original in 2 of 3
- lines: +0.1% (-1.0% to +1.2%), not proven

**Attempts to overturn the answer on cost: solid**

- remove any single item: same verdict in 20 of 20 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0004 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.0010

**What would change the answer on cost:** an interval that reaches 0% (it now ends at -18.2%).

**What this test could have seen on cost:** a real change of -12.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| tool vs plain | checks passed | 86 of 90 (95.6%, interval 89.1% to 98.3%) | 87 of 90 (96.7%, interval 90.7% to 98.9%) | +1.1 points, 95% interval -5.5 to +7.9 | 4 / 3 / 13 | 1.0000 | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| tool vs plain | cost | 1,234,568 | 934,567 | -24.3% | -20.0% | -24.3% | -30.1% to -18.2% | 14 / 1 / 5 | 0.0010 | 1 | shorter output |
| tool vs plain | lines | 999 | 1,000 | +0.1% | 0.0% | +0.1% | -1.0% to +1.2% | 10 / 10 / 0 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: tool vs plain

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| small | cost | 10 | 10 | 1,500 | 900 | -40.0% | -40.0% | -50.0% to -30.0% | improves | 1,200 of 1,300 (92.3%) |
| empty | cost | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |

## Published claims, recomputed

| Claim | Published | Recomputed | Matches | Published in |
|---|---|---|---|---|
| tool vs plain, cost, better | 1,500 | 14 | **no** | its page |

## Text the tool adds

| What | Added once per | Tokens |
|---|---|---|
| rules | session | 1,226 |

## Every item: cost

| Item | plain | tool |
|---|---|---|
| `one` | [1,500](evidence/example/one.plain.txt) | [900](evidence/example/one.tool.txt) |
| `two` | [0.25](evidence/example/two.plain.txt) | no data |
| `three` | [3](evidence/example/three.plain.txt) | [3](evidence/example/three.tool.txt) |

## Every item: lines

| Item | plain | tool |
|---|---|---|
| `one` | [12](evidence/example/one.plain.txt) | [13](evidence/example/one.tool.txt) |
| `two` | [1,000](evidence/example/two.plain.txt) | [999.5](evidence/example/two.tool.txt) |
| `three` | [3](evidence/example/three.plain.txt) | [3](evidence/example/three.tool.txt) |

## Every item: checks passed

| Item | plain | tool |
|---|---|---|
| `one` | 29 of 30 | 30 of 30 |
| `two` | 29 of 30 | not measured |
| `three` | 29 of 30 | 30 of 30 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | plain | tool |
|---|---|---|
| `one` | <code>cat a &#124; wc</code> | <code>tool a</code> |
| `two` | <code>cat a &#124; wc</code> | <code>tool a</code> |
| `three` | <code>cat a &#124; wc</code> | <code>tool a</code> |

## Questions

| Item | Question |
|---|---|
| `one` | Question &#42;one&#42; &lt;b&gt; |
| `two` | Question &#42;two&#42; &lt;b&gt; |
| `three` | Question &#42;three&#42; &lt;b&gt; |

## What the source says about an item

| Item | Note |
|---|---|
| `two` | It &#42;stopped&#42; early. |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| source | https://example.com/a | `c0ffee` |
| file | https://example.com/b | `beef` |
