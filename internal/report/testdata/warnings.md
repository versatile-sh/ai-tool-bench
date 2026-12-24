# Warnings

**The idea.** Show every warning.

**Question.** Is every warning shown?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | 3 jobs &#124; all public |
| **Runs** | 30 per job |
| **Agent** | an agent |
| **Model** | a model |
| **What counts as quality** | Hidden checks passed. |
| **Who judges** | a program |
| **What keeps the sides apart** | a new folder |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | **no** |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | None. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change |
|---|---|---|---|
| raw (the reference) | information still visible: 614 of 614 (100.0%) | 100 | the reference |
| cut | information still visible: 94 of 614 (15.3%) | 10 | -90.0% (-95.0% to -80.0%) |
| other | not measured | no data | no data |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### cut vs raw

**Thesis.** It hides.

**Verdict: saves in most examples, but information is missing.**

**Quality first**

- information still visible: 94 of 614 (15.3%), against 614 of 614 (100.0%); difference -84.7 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -90.0%; 95% interval: -95.0% to -80.0%
- better in 10 items, worse in 0, equal in 0; a fair coin would split 10 items at least this unevenly with probability 0.0020

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 7 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0004 over every combination, which agrees
- ask all 5 questions of this test at once: the coin test becomes 0.0059

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -80.0%).

**What this test could have seen on tokens:** a real change of -30.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 5 questions at once.

### few vs raw

**Thesis.** Too few runs.

**Verdict: saves in most examples, but quality is not proven.**

**Quality first**

- right answer: 32 of 32 (100.0%, interval 89.3% to 100.0%), against 32 of 32 (100.0%, interval 89.3% to 100.0%); difference 0.0 points, 95% interval -10.7 to +10.7: not proven

**Evidence for the thesis**

- tokens: typically -50.0%; 95% interval: -60.0% to -40.0%
- better in 27 items, worse in 11, equal in 0; a fair coin would split 38 items at least this unevenly with probability 0.0139

**Evidence against it, or that weakens it**

- quality, right answer: not proven

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 38 of 38 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0004 in 10,000 random draws, which **disagrees**
- ask all 5 questions of this test at once: the coin test becomes 0.0277

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -40.0%).

**What this test could have seen on tokens:** a real change of -6.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 5 questions at once.

### blind vs raw

**Thesis.** Nobody checked.

**Verdict: saves in most of the examples that changed (5 did not), but quality was not measured.**

**Quality first.** Nobody checked whether the job was still done, so no saving here can be called good.

**Evidence for the thesis**

- tokens: typically -50.0%; 95% interval: -60.0% to -40.0%
- better in 31 items, worse in 2, equal in 5; a fair coin would split 33 items at least this unevenly with probability < 0.0001

**Evidence against it, or that weakens it**

- quality was not measured

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 38 of 38 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0004 in 10,000 random draws, which agrees
- ask all 5 questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -40.0%).

**What this test could have seen on tokens:** a real change of -5.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 5 questions at once.

### bigger vs raw

**Thesis.** It grows.

**Verdict: costs more in most examples.**

**Quality first.** Nobody checked whether the job was still done, so no saving here can be called good.

**Evidence for the thesis**

- none found

**Evidence against it, or that weakens it**

- quality was not measured
- tokens: typically +30.0%; 95% interval: +20.0% to +40.0%
- better in 0 items, worse in 12, equal in 0; a fair coin would split 12 items at least this unevenly with probability 0.0005

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 3 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0004 over every combination, which agrees
- ask all 5 questions of this test at once: the coin test becomes 0.0020

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at +20.0%).

**What this test could have seen on tokens:** a real change of -8.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 5 questions at once.

### same vs raw

**Thesis.** A copy.

**Verdict: no change.**

**Quality first.** Nobody checked whether the job was still done, so no saving here can be called good.

**Evidence for the thesis**

- tokens: typically 0.0%; 95% interval: 0.0% to 0.0%

**Evidence against it, or that weakens it**

- quality was not measured
- better in 0 items, worse in 0, equal in 6; a fair coin would split 0 items at least this unevenly with probability 1.0000
- 6 of 6 items did not change at all; the median change is 0.0%

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 6 of 6 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0004 over every combination, which agrees
- ask all 5 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** no change, however large. A test that asks 5 questions at once needs at least 8 independent items that all agree, and there are 6.

### absent vs raw

**Thesis.** No number.

**Verdict: no data.**

**Quality first.** Nobody checked whether the job was still done, so no saving here can be called good.

No item has a usable number on both sides, so there is no saving to report.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| cut vs raw | information still visible | 614 of 614 (100.0%) | 94 of 614 (15.3%) | -84.7 points, everything counted | 0 / 520 / 94 | everything counted | **worse** |
| few vs raw | right answer | 32 of 32 (100.0%, interval 89.3% to 100.0%) | 32 of 32 (100.0%, interval 89.3% to 100.0%) | 0.0 points, 95% interval -10.7 to +10.7 | 0 / 0 / 32 | 1.0000 | **not proven** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| cut vs raw | tokens | 100 | 10 | -90.0% | -90.0% | -90.0% | -95.0% to -80.0% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| few vs raw | tokens | 100 | 50 | -50.0% | -50.0% | -50.0% | -60.0% to -40.0% | 27 / 11 / 0 | 0.0139 | 0 | improves |
| blind vs raw | tokens | 100 | 50 | -50.0% | -50.0% | -50.0% | -60.0% to -40.0% | 31 / 2 / 5 | < 0.0001 | 0 | improves |
| bigger vs raw | tokens | 100 | 130 | +30.0% | +30.0% | +30.0% | +20.0% to +40.0% | 0 / 12 / 0 | 0.0005 | 0 | worsens |
| same vs raw | tokens | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 6 | 1.0000 | 0 | no change |
| absent vs raw | tokens | no data | no data | no data | no data | no data | no data | no data | no data | 6 | no data |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
