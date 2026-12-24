# Verdicts that lose

**Question.** Which rule takes the proof away?

## How this test is built

|  |  |
|---|---|
| **Test** | Rules |
| **Measured without an interest in the result** | **no** |
| **Kind of evidence** | Published, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |

## Scoreboard

| Side | Quality | tokens | tokens, typical change |
|---|---|---|---|
| plain (the reference) | not measured | 3,800 | the reference |
| tool | not measured | 2,816 | -25.9% (-36.0% to -16.0%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, plain. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

**Thesis.** It saves where nobody looked.

**Verdict: saving not proven, looking only at the items where quality was checked.**

**Quality first**

- checks passed: 87 of 90 (96.7%, interval 90.7% to 98.9%), against 86 of 90 (95.6%, interval 89.1% to 98.3%); difference +1.1 points, 95% interval -5.5 to +7.9: held

**The saving and the quality must come from the same items.** Here the two parts give different answers, so the verdict looks only at the first one.

| Items | How many | tokens, typical change | 95% interval | Better / worse / equal | This number alone |
|---|---|---|---|---|---|
| Quality was checked | 18 | -1.0% | -6.7% to +5.1% | 10 / 8 / 0 | not proven |
| Quality was not checked | 20 | -42.9% | -52.0% to -33.0% | 20 / 0 / 0 | improves |
| All together | 38 | -25.9% | -36.0% to -16.0% | 30 / 8 / 0 | improves |

**Evidence for the thesis**

- quality, checks passed: held
- tokens: typically -25.9%; 95% interval: -36.0% to -16.0%
- better in 30 items, worse in 8, equal in 0; a fair coin would split 38 items at least this unevenly with probability 0.0005

**Evidence against it, or that weakens it**

- the answer changes between the items with and without a quality check

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 38 of 38 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 in 10,000 random draws, which agrees
- ask all 5 questions of this test at once: the coin test becomes 0.0019

**What would change the answer on tokens:** the same answer from the items with and without a quality check.

### counter vs plain

**Thesis.** One counter likes it.

**Verdict: saving not proven: it depends on the token counter.**

**Quality first.** Nobody checked whether the job was still done, so no saving here can be called good.

**Evidence for the thesis**

- tokens: typically -15.4%; 95% interval: -24.5% to -6.0%
- better in 10 items, worse in 0, equal in 0; a fair coin would split 10 items at least this unevenly with probability 0.0020

**Evidence against it, or that weakens it**

- quality was not measured
- tokens_cl100k: +3.4% (-8.8% to +15.6%), not proven

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 over every combination, which agrees
- count tokens with a second counter: not proven
- ask all 5 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on tokens:** the same answer with both token counters.

**What this test could have seen on tokens:** a real change of -20.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 5 questions at once.

### lucky vs plain

**Thesis.** One of many.

**Verdict: saving not proven: could be luck among 5 questions.**

**Quality first.** Nobody checked whether the job was still done, so no saving here can be called good.

**Evidence for the thesis**

- tokens: typically -5.0%; 95% interval: -9.0% to -2.0%
- better in 6 items, worse in 0, equal in 0; a fair coin would split 6 items at least this unevenly with probability 0.0312

**Evidence against it, or that weakens it**

- quality was not measured

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 6 of 6 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 over every combination, which agrees
- ask all 5 questions of this test at once: the coin test becomes 0.0938

**What would change the answer on tokens:** a coin test below 0.05 after correction for the questions of this test (now 0.0938).

**What this test could have seen on tokens:** no change, however large. A test that asks 5 questions at once needs at least 8 independent items that all agree, and there are 6.

### short vs plain

**Thesis.** Three jobs.

**Verdict: too few to tell: at least 3 more independent items needed.**

**Quality first.** Nobody checked whether the job was still done, so no saving here can be called good.

**Evidence for the thesis**

- tokens: typically -50.0%; 95% interval: too few items
- better in 3 items, worse in 0, equal in 0; a fair coin would split 3 items at least this unevenly with probability 0.2500

**Evidence against it, or that weakens it**

- quality was not measured

**What would give an answer on tokens:** at least 6 independent items; there are 3.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| tool vs plain | checks passed | 86 of 90 (95.6%, interval 89.1% to 98.3%) | 87 of 90 (96.7%, interval 90.7% to 98.9%) | +1.1 points, 95% interval -5.5 to +7.9 | 4 / 3 / 11 | 1.0000 | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| tool vs plain | tokens | 3,800 | 2,816 | -25.9% | -25.9% | -25.9% | -36.0% to -16.0% | 30 / 8 / 0 | 0.0005 | 0 | improves |
| counter vs plain | tokens | 1,000 | 846 | -15.4% | -15.4% | -15.4% | -24.5% to -6.0% | 10 / 0 / 0 | 0.0020 | 0 | not proven |
| counter vs plain | tokens_cl100k | 1,000 | 1,034 | +3.4% | +3.4% | +3.4% | -8.8% to +15.6% | 6 / 4 / 0 | 0.7539 | 0 | not proven |
| lucky vs plain | tokens | 600 | 570 | -5.0% | -5.0% | -5.0% | -9.0% to -2.0% | 6 / 0 / 0 | 0.0312 | 0 | not proven |
| short vs plain | tokens | 300 | 150 | -50.0% | -50.0% | -50.0% | too few items | 3 / 0 / 0 | 0.2500 | 0 | too few to tell |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: tool vs plain

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| with checks passed | tokens | 18 | 18 | 1,800 | 1,782 | -1.0% | -1.0% | -6.7% to +5.1% | not proven | not measured |
| without checks passed | tokens | 20 | 20 | 2,000 | 1,142 | -42.9% | -42.9% | -52.0% to -33.0% | improves | not measured |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
