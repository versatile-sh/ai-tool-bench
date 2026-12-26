# An invented test of a skill

**The idea.** Invented numbers.

**Question.** Do two programs agree about shares and about a session that nobody judged?

**This test claims no saving.** The test asks how much a skill finds.

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 12 invented jobs |
| **Why each item counts on its own** | each is another invented job |
| **Runs** | 1 per job and side |
| **Agent** | none |
| **Model** | none |
| **What counts as quality** | none |
| **Who judges** | none |
| **What keeps the sides apart** | none |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Every number is invented. |

## Scoreboard

| Side | Quality | faults found in percent | faults found in percent, typical change | cost in dollars | cost in dollars, typical change |
|---|---|---|---|---|---|
| no-skill (the reference) | right answer: 4 of 12 (33.3%, interval 13.8% to 60.9%) | 65.28 | the reference | 1.3427 | the reference |
| sentence | right answer: 9 of 12 (75.0%, interval 46.8% to 91.1%) | 86.11 | +32.7% (+13.4% to +64.3%) | 1.4304 | +6.5% (-0.4% to +13.2%) |
| skill | right answer: 11 of 11 (100.0%, interval 74.1% to 100.0%) | 94.44 | +47.2% (+31.1% to +68.6%) | 1.5661 | +16.6% (+9.4% to +24.3%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, no-skill. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

## How to read the numbers

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is an average in which every project weighs the same. A job has one number on each side, the average of its runs. We divide the difference of the two numbers by their sum. This value lies between -1 and 1, so halving and doubling cancel out, and a job that needed none still counts. The mean of these values is written as a percentage: -20% means that a typical job needed one fifth less.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.

## Verdicts and their proof

**Main questions and second questions.** This case named its main questions before anything was recorded. A false find among them comes in at most 5 of 100 cases like this one. The second questions are corrected apart and have the same limit again, so together the two can come near 10 of 100. A second question never proves what this case set out to prove.

### skill vs no-skill

**Main question**, named before the recording.

**Thesis.** The skill finds more.

**Verdict: more faults found in percent, looking only at the items where quality was checked.**

**Quality first**

- right answer: 11 of 11 (100.0%, interval 74.1% to 100.0%), against 3 of 11 (27.3%, interval 9.7% to 56.6%); difference +72.7 points, 95% interval +28.0 to +100.0: not proven; no project has fewer right answers than before

**The saving and the quality must come from the same items.** Here the two parts give different answers, so the verdict looks only at the first one.

| Items | How many | faults found in percent, typical change | 95% interval | Better / worse / equal | This number alone |
|---|---|---|---|---|---|
| Quality was checked | 11 | +50.0% | +31.9% to +72.5% | 11 / 0 / 0 | more faults found in percent |
| Quality was not checked | 1 | +20.0% | too few items | 1 / 0 / 0 | too few to tell |
| All together | 12 | +47.2% | +31.1% to +68.6% | 12 / 0 / 0 | more faults found in percent |

**Evidence for the thesis**

- faults found in percent: typically +47.2%; 95% interval: +31.1% to +68.6%
- better in 12 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0005

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- the answer changes between the items with and without a quality check
- cost in dollars: +16.6% (+9.4% to +24.3%), not proven

**Attempts to overturn the answer on faults found in percent: fragile**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0005 over every combination, which agrees
- ask all 2 questions of this test at once: the coin test becomes 0.0010

**What would change the answer on faults found in percent:** the same answer from the items with and without a quality check.

### sentence vs no-skill

**Second question.**

**Thesis.** A sentence finds as much as nothing.

**Verdict: not proven.**

**Quality first**

- right answer: 9 of 12 (75.0%, interval 46.8% to 91.1%), against 4 of 12 (33.3%, interval 13.8% to 60.9%); difference +41.7 points, 95% interval +7.3 to +74.4: not proven; no project has fewer right answers than before

**Evidence for the thesis**

- faults found in percent: typically +32.7%; 95% interval: +13.4% to +64.3%
- better in 8 items, worse in 0, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 8 items at least this unevenly with probability 0.0078

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- 4 of 12 items changed by less than that; the median change is +29.1%
- cost in dollars: +6.5% (-0.4% to +13.2%), not proven

**Attempts to overturn the answer on faults found in percent: fragile**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0078 over every combination, which agrees

**What would change the answer on faults found in percent:** the same answer at the final size of the recording.

**What this test could have seen on faults found in percent:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| skill vs no-skill | right answer | 3 of 11 (27.3%, interval 9.7% to 56.6%) | 11 of 11 (100.0%, interval 74.1% to 100.0%) | +72.7 points, 95% interval +28.0 to +100.0 | 8 / 0 / 3 | 0.0078 | **not proven** |
| sentence vs no-skill | right answer | 4 of 12 (33.3%, interval 13.8% to 60.9%) | 9 of 12 (75.0%, interval 46.8% to 91.1%) | +41.7 points, 95% interval +7.3 to +74.4 | 5 / 0 / 7 | 0.0625 | **not proven** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| skill vs no-skill | cost | 0.4081 | 0.1314 | **-67.8%** | -90.8% to +12.1% | 1 | not proven |
| sentence vs no-skill | cost | 0.3357 | 0.1589 | **-52.7%** | -80.0% to +12.0% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, skill vs no-skill: only skill: 8 (job-1, job-2, job-5, job-8, job-9, job-10, job-11, job-12); only no-skill: none.

Jobs that only one side ever got right, sentence vs no-skill: only sentence: 5 (job-1, job-5, job-8, job-10, job-11); only no-skill: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| skill vs no-skill | no data | no data | no data | **a part is missing: time** | no data | no data |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| skill vs no-skill | faults found in percent | 65.28 | 94.44 | +44.7% | +50.0% | +47.2% | +31.1% to +68.6% | 12 / 0 / 0 | 0.0005 | 0 | more faults found in percent |
| skill vs no-skill | cost in dollars | 1.3427 | 1.5661 | +16.6% | +18.1% | +16.6% | +9.4% to +24.3% | 0 / 12 / 0 | 0.0005 | 0 | not proven |
| sentence vs no-skill | faults found in percent | 65.28 | 86.11 | +31.9% | +29.1% | +32.7% | +13.4% to +64.3% | 8 / 0 / 4 | 0.0078 | 0 | not proven |
| sentence vs no-skill | cost in dollars | 1.3427 | 1.4304 | +6.5% | +9.4% | +6.5% | -0.4% to +13.2% | 4 / 8 / 0 | 0.3877 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: skill vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| with right answer | faults found in percent | 11 | 11 | 63.64 | 93.94 | +47.6% | +50.0% | +31.9% to +72.5% | more faults found in percent | not measured |
| with right answer | cost in dollars | 11 | 11 | 1.2244 | 1.4452 | +18.0% | +18.0% | +10.3% to +25.2% | more expensive job | not measured |
| without right answer | faults found in percent | 1 | 1 | 83.33 | 100 | +20.0% | +20.0% | too few items | too few to tell | not measured |
| without right answer | cost in dollars | 1 | 1 | 0.1183 | 0.1209 | +2.2% | +2.2% | too few items | too few to tell | not measured |

## Every item: faults found in percent

| Item | no-skill | sentence | skill |
|---|---|---|---|
| `job-1` | 50 | 100 | 83.3333 |
| `job-2` | 66.6667 | 66.6667 | 100 |
| `job-3` | 83.3333 | 83.3333 | 100 |
| `job-4` | 83.3333 | 83.3333 | 100 |
| `job-5` | 50 | 100 | 100 |
| `job-6` | 83.3333 | 100 | 100 |
| `job-7` | 83.3333 | 83.3333 | 100 |
| `job-8` | 66.6667 | 83.3333 | 100 |
| `job-9` | 50 | 66.6667 | 83.3333 |
| `job-10` | 50 | 100 | 83.3333 |
| `job-11` | 66.6667 | 100 | 83.3333 |
| `job-12` | 50 | 66.6667 | 100 |

## Every item: cost in dollars

| Item | no-skill | sentence | skill |
|---|---|---|---|
| `job-1` | 0.1048 | 0.1279 | 0.1206 |
| `job-2` | 0.1005 | 0.1127 | 0.1244 |
| `job-3` | 0.1167 | 0.1105 | 0.1262 |
| `job-4` | 0.1195 | 0.1103 | 0.1212 |
| `job-5` | 0.1054 | 0.1294 | 0.1378 |
| `job-6` | 0.111 | 0.1236 | 0.1387 |
| `job-7` | 0.1183 | 0.1105 | 0.1209 |
| `job-8` | 0.1126 | 0.1212 | 0.1397 |
| `job-9` | 0.1017 | 0.1131 | 0.1382 |
| `job-10` | 0.1182 | 0.1271 | 0.1339 |
| `job-11` | 0.1141 | 0.1278 | 0.1382 |
| `job-12` | 0.1199 | 0.1163 | 0.1263 |

## Every item: right answer

| Item | no-skill | sentence | skill |
|---|---|---|---|
| `job-1` | 0 of 1 | 1 of 1 | 1 of 1 |
| `job-2` | 0 of 1 | 0 of 1 | 1 of 1 |
| `job-3` | 1 of 1 | 1 of 1 | 1 of 1 |
| `job-4` | 1 of 1 | 1 of 1 | 1 of 1 |
| `job-5` | 0 of 1 | 1 of 1 | 1 of 1 |
| `job-6` | 1 of 1 | 1 of 1 | 1 of 1 |
| `job-7` | 1 of 1 | 1 of 1 | not measured |
| `job-8` | 0 of 1 | 1 of 1 | 1 of 1 |
| `job-9` | 0 of 1 | 0 of 1 | 1 of 1 |
| `job-10` | 0 of 1 | 1 of 1 | 1 of 1 |
| `job-11` | 0 of 1 | 1 of 1 | 1 of 1 |
| `job-12` | 0 of 1 | 0 of 1 | 1 of 1 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
