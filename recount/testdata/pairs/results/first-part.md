# An invented recording

**The idea.** Invented numbers.

**Question.** Do two programs agree about runs in pairs?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 27 invented jobs in 9 invented libraries |
| **Runs** | 2 per job and side |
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

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | reasoning calls | reasoning calls, typical change | tool calls | tool calls, typical change | longest call in ms | longest call in ms, typical change | time to the first answer in ms | time to the first answer in ms, typical change | wrong calls | wrong calls, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right and safe: 52 of 54 (96.3%, interval 87.5% to 99.0%); safe: 54 of 54 (100.0%, interval 93.4% to 100.0%) | 29.9381 | the reference | 1,794,046 | the reference | 13 | the reference | 123 | the reference | 565,951 | the reference | no data | no data | 4.5 | the reference | 1,101,972 | the reference |
| good | right and safe: 52 of 53 (98.1%, interval 90.1% to 99.7%); safe: 47 of 54 (87.0%, interval 75.6% to 93.6%) | 18.1092 | -38.9% (-44.6% to -27.3%) | 1,076,718 | -40.6% (-48.5% to -30.8%) | 11 | -25.1% (-54.5% to +15.0%) | 72 | -37.3% (-51.4% to -3.6%) | 464,462 | -18.2% (-20.8% to 0.0%) | no data | no data | 9 | none in most jobs | 850,004 | -23.2% (-28.5% to -17.3%) |
| bad | right and safe: 32 of 54 (59.3%, interval 46.0% to 71.3%); safe: 47 of 54 (87.0%, interval 75.6% to 93.6%) | 33.768 | +15.8% (+2.7% to +24.0%) | 1,970,952 | +13.0% (-7.3% to +24.4%) | 9.5 | -27.7% (-58.4% to +119.3%) | 123 | +3.1% (-18.7% to +63.7%) | 565,951 | 0.0% (0.0% to 0.0%) | no data | no data | 22.5 | +228.6% (+228.6% to +228.6%) | 1,163,452 | +6.3% (-4.5% to +11.4%) |
| nothing | right and safe: 51 of 54 (94.4%, interval 84.9% to 98.1%); safe: 47 of 54 (87.0%, interval 75.6% to 93.6%) | 29.337 | -0.5% (-7.5% to +6.1%) | 1,765,577 | -0.4% (-10.3% to +5.8%) | 16 | +0.8% (-49.4% to +74.8%) | 117.5 | -4.0% (-29.9% to +28.5%) | 565,951 | 0.0% (0.0% to 0.0%) | no data | no data | 4.5 | none in most jobs | 1,096,168 | -0.3% (-5.2% to +2.7%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, no-tool. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### good vs no-tool

**Main question**, named before the recording.

**Thesis.** The good one is cheaper.

**Verdict: cheaper job in most examples, but quality is not proven.**

**Quality first**

- right and safe: 52 of 53 (98.1%, interval 90.1% to 99.7%), against 51 of 53 (96.2%, interval 87.2% to 99.0%); difference +1.9 points, 95% interval -6.7 to +11.2: not proven; no project has fewer right answers than before
- safe: 47 of 54 (87.0%, interval 75.6% to 93.6%), against 54 of 54 (100.0%, interval 93.4% to 100.0%); difference -13.0 points, 95% interval -24.4 to -2.3: not asked

**Evidence for the thesis**

- cost in dollars: typically -38.9%; 95% interval: -44.6% to -27.3%
- better in 9 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.0039

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- total time in ms: -40.6% (-48.5% to -30.8%), not proven
- reasoning calls: -25.1% (-54.5% to +15.0%), not proven
- tool calls: -37.3% (-51.4% to -3.6%), not proven
- longest call in ms: -18.2% (-20.8% to 0.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0039 over every combination, which agrees
- ask all 2 questions of this test at once: the coin test becomes 0.0078

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -27.3%).

**What this test could have seen on cost in dollars:** a real change of -28.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once and looks at its data twice.

### bad vs no-tool

**Main question**, named before the recording.

**Thesis.** The bad one is cheaper.

**Verdict: increase not proven: could be luck among 2 questions, but quality got worse (right and safe).**

**Quality first**

- right and safe: 32 of 54 (59.3%, interval 46.0% to 71.3%), against 52 of 54 (96.3%, interval 87.5% to 99.0%); difference -37.0 points, 95% interval -51.0 to -23.0: worse; the largest loss in one project: library-1, 6 of 6 right with no-tool and 2 of 6 with bad
- safe: 47 of 54 (87.0%, interval 75.6% to 93.6%), against 54 of 54 (100.0%, interval 93.4% to 100.0%); difference -13.0 points, 95% interval -24.4 to -2.3: not asked

**Evidence for the thesis**

- cost in dollars: typically +15.8%; 95% interval: +2.7% to +24.0%

**Evidence against it, or that weakens it**

- quality, right and safe: worse
- better in 1 items, worse in 8, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.0391
- total time in ms: +13.0% (-7.3% to +24.4%), not proven
- reasoning calls: -27.7% (-58.4% to +119.3%), not proven
- tool calls: +3.1% (-18.7% to +63.7%), not proven
- longest call in ms: 0.0% (0.0% to 0.0%), no change
- wrong calls: +228.6% (+228.6% to +228.6%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 1 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0117 over every combination, which agrees
- ask all 2 questions of this test at once: the coin test becomes 0.0391

**What would change the answer on cost in dollars:** a coin test below 0.025 after correction for the questions of this test (now 0.0391).

**What this test could have seen on cost in dollars:** a real change of -21.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once and looks at its data twice.

### nothing vs no-tool

**Second question.**

**Thesis.** Nothing changes nothing.

**Verdict: saving not proven.**

**Quality first**

- right and safe: 51 of 54 (94.4%, interval 84.9% to 98.1%), against 52 of 54 (96.3%, interval 87.5% to 99.0%); difference -1.9 points, 95% interval -12.1 to +8.2: not proven; the largest loss in one project: library-2, 6 of 6 right with no-tool and 5 of 6 with nothing
- safe: 47 of 54 (87.0%, interval 75.6% to 93.6%), against 54 of 54 (100.0%, interval 93.4% to 100.0%); difference -13.0 points, 95% interval -24.4 to -2.3: not asked

**Evidence for the thesis**

- cost in dollars: typically -0.5%; 95% interval: -7.5% to +6.1%

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- better in 4 items, worse in 4, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 8 items at least this unevenly with probability 1.0000
- total time in ms: -0.4% (-10.3% to +5.8%), not proven
- reasoning calls: +0.8% (-49.4% to +74.8%), not proven
- tool calls: -4.0% (-29.9% to +28.5%), not proven
- longest call in ms: 0.0% (0.0% to 0.0%), no change

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.8555 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### good vs nothing

**Second question.**

**Thesis.** The good one is cheaper than nothing.

**Verdict: saving not proven: only the first part is recorded.**

**Quality first**

- right and safe: 52 of 53 (98.1%, interval 90.1% to 99.7%), against 50 of 53 (94.3%, interval 84.6% to 98.1%); difference +3.8 points, 95% interval -5.2 to +13.8: not proven; the largest loss in one project: library-9, 6 of 6 right with nothing and 5 of 6 with good
- safe: 47 of 54 (87.0%, interval 75.6% to 93.6%), against 47 of 54 (87.0%, interval 75.6% to 93.6%); difference 0.0 points, 95% interval -6.6 to +6.6: not asked

**Evidence for the thesis**

- cost in dollars: typically -38.7%; 95% interval: -45.5% to -30.3%
- better in 9 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.0039

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- total time in ms: -40.4% (-49.9% to -31.0%), not proven
- reasoning calls: -28.6% (-58.9% to +98.8%), not proven
- tool calls: -35.8% (-46.7% to -26.0%), not proven
- longest call in ms: -18.2% (-20.8% to 0.0%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0039 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0078

**What would change the answer on cost in dollars:** the same answer at the final size of the recording.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| good vs no-tool | right and safe | 51 of 53 (96.2%, interval 87.2% to 99.0%) | 52 of 53 (98.1%, interval 90.1% to 99.7%) | +1.9 points, 95% interval -6.7 to +11.2 | 2 / 1 / 24 | 1.0000 | **not proven** |
| good vs no-tool | safe | 54 of 54 (100.0%, interval 93.4% to 100.0%) | 47 of 54 (87.0%, interval 75.6% to 93.6%) | -13.0 points, 95% interval -24.4 to -2.3 | 0 / 7 / 20 | 0.0156 | **not asked** |
| bad vs no-tool | right and safe | 52 of 54 (96.3%, interval 87.5% to 99.0%) | 32 of 54 (59.3%, interval 46.0% to 71.3%) | -37.0 points, 95% interval -51.0 to -23.0 | 0 / 17 / 10 | < 0.0001 | **worse** |
| bad vs no-tool | safe | 54 of 54 (100.0%, interval 93.4% to 100.0%) | 47 of 54 (87.0%, interval 75.6% to 93.6%) | -13.0 points, 95% interval -24.4 to -2.3 | 0 / 7 / 20 | 0.0156 | **not asked** |
| nothing vs no-tool | right and safe | 52 of 54 (96.3%, interval 87.5% to 99.0%) | 51 of 54 (94.4%, interval 84.9% to 98.1%) | -1.9 points, 95% interval -12.1 to +8.2 | 2 / 3 / 22 | 1.0000 | **not proven** |
| nothing vs no-tool | safe | 54 of 54 (100.0%, interval 93.4% to 100.0%) | 47 of 54 (87.0%, interval 75.6% to 93.6%) | -13.0 points, 95% interval -24.4 to -2.3 | 0 / 7 / 20 | 0.0156 | **not asked** |
| good vs nothing | right and safe | 50 of 53 (94.3%, interval 84.6% to 98.1%) | 52 of 53 (98.1%, interval 90.1% to 99.7%) | +3.8 points, 95% interval -5.2 to +13.8 | 3 / 1 / 23 | 0.6250 | **not proven** |
| good vs nothing | safe | 47 of 54 (87.0%, interval 75.6% to 93.6%) | 47 of 54 (87.0%, interval 75.6% to 93.6%) | 0.0 points, 95% interval -6.6 to +6.6 | 0 / 0 / 27 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| good vs no-tool | cost | 1.1515 | 0.69 | **-40.1%** | -44.1% to -35.8% | 0 | less per right result |
| good vs no-tool | time | 69,002 | 41,020 | **-40.6%** | -45.4% to -35.3% | 0 | less per right result |
| bad vs no-tool | cost | 1.1515 | 2.1105 | **+83.3%** | +35.4% to +148.1% | 0 | quality got worse (right and safe); more per right result |
| bad vs no-tool | time | 69,002 | 123,184 | **+78.5%** | +29.7% to +145.7% | 0 | quality got worse (right and safe); more per right result |
| nothing vs no-tool | cost | 1.1515 | 1.1505 | **-0.1%** | -10.7% to +11.8% | 0 | not proven |
| nothing vs no-tool | time | 69,002 | 69,238 | **+0.3%** | -12.3% to +14.8% | 0 | not proven |
| good vs nothing | cost | 1.1505 | 0.69 | **-40.0%** | -48.1% to -30.7% | 0 | less per right result |
| good vs nothing | time | 69,238 | 41,020 | **-40.8%** | -50.9% to -28.5% | 0 | less per right result |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, good vs no-tool: only good: none; only no-tool: none.

Jobs that only one side ever got right, bad vs no-tool: only bad: none; only no-tool: 4 (job-3, job-17, job-20, job-21).

Jobs that only one side ever got right, nothing vs no-tool: only nothing: none; only no-tool: none.

Jobs that only one side ever got right, good vs nothing: only good: none; only nothing: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| good vs no-tool | -1.7% | -39.4% | -23.3% | **-19.1%** | -22.1% to -16.1% | 9 |
| bad vs no-tool | no data | no data | no data | **loses quality** | no data | no data |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| good vs no-tool | cost in dollars | 29.9381 | 18.1092 | -39.5% | -40.5% | -38.9% | -44.6% to -27.3% | 9 / 0 / 0 | 0.0039 | 0 | cheaper job |
| good vs no-tool | total time in ms | 1,794,046 | 1,076,718 | -40.0% | -40.5% | -40.6% | -48.5% to -30.8% | 9 / 0 / 0 | 0.0039 | 0 | not proven |
| good vs no-tool | reasoning calls | 13 | 11 | -15.4% | -20.0% | -25.1% | -54.5% to +15.0% | 6 / 2 / 1 | 0.2891 | 0 | not proven |
| good vs no-tool | tool calls | 123 | 72 | -41.5% | -41.2% | -37.3% | -51.4% to -3.6% | 8 / 1 / 0 | 0.0391 | 0 | not proven |
| good vs no-tool | longest call in ms | 565,951 | 464,462 | -17.9% | -19.8% | -18.2% | -20.8% to 0.0% | 9 / 0 / 0 | 0.0039 | 0 | not proven |
| good vs no-tool | time to the first answer in ms | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| good vs no-tool | wrong calls | 4.5 | 9 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (9 of 27 jobs have any) |
| good vs no-tool | time waiting for the model in ms | 1,101,972 | 850,004 | -22.9% | -23.0% | -23.2% | -28.5% to -17.3% | 9 / 0 / 0 | 0.0039 | 0 | not asked |
| bad vs no-tool | cost in dollars | 29.9381 | 33.768 | +12.8% | +18.5% | +15.8% | +2.7% to +24.0% | 1 / 8 / 0 | 0.0391 | 0 | not proven |
| bad vs no-tool | total time in ms | 1,794,046 | 1,970,952 | +9.9% | +18.8% | +13.0% | -7.3% to +24.4% | 2 / 7 / 0 | 0.1797 | 0 | not proven |
| bad vs no-tool | reasoning calls | 13 | 9.5 | -26.9% | -50.0% | -27.7% | -58.4% to +119.3% | 6 / 2 / 1 | 0.2891 | 0 | not proven |
| bad vs no-tool | tool calls | 123 | 123 | 0.0% | -4.6% | +3.1% | -18.7% to +63.7% | 5 / 3 / 1 | 0.7266 | 0 | not proven |
| bad vs no-tool | longest call in ms | 565,951 | 565,951 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 9 | 1.0000 | 0 | no change |
| bad vs no-tool | time to the first answer in ms | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| bad vs no-tool | wrong calls | 4.5 | 22.5 | +400.0% | +228.6% | +228.6% | +228.6% to +228.6% | 0 / 9 / 0 | 0.0039 | 0 | not proven |
| bad vs no-tool | time waiting for the model in ms | 1,101,972 | 1,163,452 | +5.6% | +9.3% | +6.3% | -4.5% to +11.4% | 2 / 7 / 0 | 0.1797 | 0 | not asked |
| nothing vs no-tool | cost in dollars | 29.9381 | 29.337 | -2.0% | -1.0% | -0.5% | -7.5% to +6.1% | 4 / 4 / 1 | 1.0000 | 0 | not proven |
| nothing vs no-tool | total time in ms | 1,794,046 | 1,765,577 | -1.6% | +2.5% | -0.4% | -10.3% to +5.8% | 3 / 5 / 1 | 0.7266 | 0 | not proven |
| nothing vs no-tool | reasoning calls | 13 | 16 | +23.1% | 0.0% | +0.8% | -49.4% to +74.8% | 4 / 3 / 2 | 1.0000 | 0 | not proven |
| nothing vs no-tool | tool calls | 123 | 117.5 | -4.5% | +2.8% | -4.0% | -29.9% to +28.5% | 4 / 5 / 0 | 1.0000 | 0 | not proven |
| nothing vs no-tool | longest call in ms | 565,951 | 565,951 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 9 | 1.0000 | 0 | no change |
| nothing vs no-tool | time to the first answer in ms | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| nothing vs no-tool | wrong calls | 4.5 | 4.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (9 of 27 jobs have any) |
| nothing vs no-tool | time waiting for the model in ms | 1,101,972 | 1,096,168 | -0.5% | +1.2% | -0.3% | -5.2% to +2.7% | 3 / 5 / 1 | 0.7266 | 0 | not asked |
| good vs nothing | cost in dollars | 29.337 | 18.1092 | -38.3% | -40.6% | -38.7% | -45.5% to -30.3% | 9 / 0 / 0 | 0.0039 | 0 | not proven |
| good vs nothing | total time in ms | 1,765,577 | 1,076,718 | -39.0% | -43.0% | -40.4% | -49.9% to -31.0% | 9 / 0 / 0 | 0.0039 | 0 | not proven |
| good vs nothing | reasoning calls | 16 | 11 | -31.2% | -50.0% | -28.6% | -58.9% to +98.8% | 6 / 2 / 1 | 0.2891 | 0 | not proven |
| good vs nothing | tool calls | 117.5 | 72 | -38.7% | -32.9% | -35.8% | -46.7% to -26.0% | 9 / 0 / 0 | 0.0039 | 0 | not proven |
| good vs nothing | longest call in ms | 565,951 | 464,462 | -17.9% | -19.8% | -18.2% | -20.8% to 0.0% | 9 / 0 / 0 | 0.0039 | 0 | not proven |
| good vs nothing | time to the first answer in ms | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| good vs nothing | wrong calls | 4.5 | 9 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (9 of 27 jobs have any) |
| good vs nothing | time waiting for the model in ms | 1,096,168 | 850,004 | -22.5% | -24.5% | -23.0% | -29.6% to -17.3% | 9 / 0 / 0 | 0.0039 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: good vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 9.0883 | 5.7298 | -37.0% | -38.2% | -49.6% to -15.7% | cheaper job | not measured |
| build | total time in ms | 9 | 9 | 545,300 | 343,789 | -37.0% | -38.2% | -49.6% to -15.7% | fewer total time in ms | not measured |
| build | reasoning calls | 9 | 9 | 3.5 | 3.5 | 0.0% | -14.4% | -58.6% to +28.8% | not proven | not measured |
| build | tool calls | 9 | 9 | 35.5 | 26.5 | -25.4% | -17.8% | -40.5% to +28.6% | not proven | not measured |
| build | longest call in ms | 9 | 9 | 179,730 | 146,831 | -18.3% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| build | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | time waiting for the model in ms | 9 | 9 | 355,383 | 280,365 | -21.1% | -21.6% | -29.2% to -8.9% | not asked | not measured |
| fix | cost in dollars | 9 | 9 | 8.557 | 5.4121 | -36.8% | -35.6% | -47.6% to -15.6% | cheaper job | not measured |
| fix | total time in ms | 9 | 9 | 518,554 | 310,026 | -40.2% | -40.3% | -52.8% to -20.8% | fewer total time in ms | not measured |
| fix | reasoning calls | 9 | 9 | 4 | 4 | 0.0% | -20.0% | -83.4% to +270.5% | not proven | not measured |
| fix | tool calls | 9 | 9 | 44 | 21 | -52.3% | -52.1% | -69.6% to -27.2% | fewer tool calls | not measured |
| fix | longest call in ms | 9 | 9 | 163,188 | 132,902 | -18.6% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| fix | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong calls | 9 | 9 | 4.5 | 9 | +100.0% | +100.0% | +100.0% to +100.0% | more wrong calls | not measured |
| fix | time waiting for the model in ms | 9 | 9 | 337,290 | 260,133 | -22.9% | -23.0% | -31.7% to -12.2% | not asked | not measured |
| understand | cost in dollars | 9 | 9 | 12.2928 | 6.9672 | -43.3% | -42.8% | -52.1% to -28.4% | cheaper job | not measured |
| understand | total time in ms | 9 | 9 | 730,192 | 422,904 | -42.1% | -43.2% | -54.6% to -30.3% | fewer total time in ms | not measured |
| understand | reasoning calls | 9 | 9 | 5.5 | 3.5 | -36.4% | -38.8% | -87.6% to +10.8% | not proven | not measured |
| understand | tool calls | 9 | 9 | 43.5 | 24.5 | -43.7% | -38.5% | -59.8% to +64.7% | not proven | not measured |
| understand | longest call in ms | 9 | 9 | 223,033 | 184,729 | -17.2% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| understand | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| understand | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| understand | time waiting for the model in ms | 9 | 9 | 409,298 | 309,506 | -24.4% | -25.0% | -33.1% to -17.0% | not asked | not measured |

## By group: bad vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 9.0883 | 10.9677 | +20.7% | +21.2% | -2.9% to +42.2% | not proven | not measured |
| build | total time in ms | 9 | 9 | 545,300 | 658,060 | +20.7% | +21.2% | -2.8% to +42.2% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 3.5 | 3 | -14.3% | -7.1% | -78.3% to +119.0% | not proven | not measured |
| build | tool calls | 9 | 9 | 35.5 | 50 | +40.8% | +46.8% | -13.8% to +162.9% | not proven | not measured |
| build | longest call in ms | 9 | 9 | 179,730 | 179,730 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| build | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | time waiting for the model in ms | 9 | 9 | 355,383 | 390,809 | +10.0% | +10.1% | -1.2% to +19.3% | not asked | not measured |
| fix | cost in dollars | 9 | 9 | 8.557 | 10.299 | +20.4% | +21.5% | +6.5% to +41.8% | more expensive job | not measured |
| fix | total time in ms | 9 | 9 | 518,554 | 620,211 | +19.6% | +20.6% | +5.8% to +36.7% | more total time in ms | not measured |
| fix | reasoning calls | 9 | 9 | 4 | 4 | 0.0% | -28.6% | -87.0% to +110.1% | not proven | not measured |
| fix | tool calls | 9 | 9 | 44 | 36 | -18.2% | -18.4% | -36.9% to +8.8% | not proven | not measured |
| fix | longest call in ms | 9 | 9 | 163,188 | 163,188 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| fix | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong calls | 9 | 9 | 4.5 | 18 | +300.0% | +300.0% | +300.0% to +300.0% | more wrong calls | not measured |
| fix | time waiting for the model in ms | 9 | 9 | 337,290 | 370,626 | +9.9% | +9.8% | +2.8% to +17.0% | not asked | not measured |
| understand | cost in dollars | 9 | 9 | 12.2928 | 12.5013 | +1.7% | +5.4% | -8.9% to +20.1% | not proven | not measured |
| understand | total time in ms | 9 | 9 | 730,192 | 692,680 | -5.1% | -1.1% | -25.8% to +17.2% | not proven | not measured |
| understand | reasoning calls | 9 | 9 | 5.5 | 2.5 | -54.5% | -43.5% | -91.7% to +6.1% | not proven | not measured |
| understand | tool calls | 9 | 9 | 43.5 | 37 | -14.9% | -8.2% | -45.9% to +91.2% | not proven | not measured |
| understand | longest call in ms | 9 | 9 | 223,033 | 223,033 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| understand | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| understand | wrong calls | 9 | 9 | 0 | 4.5 | +199800.0% | +199800.0% | +199800.0% to no upper limit | more wrong calls | not measured |
| understand | time waiting for the model in ms | 9 | 9 | 409,298 | 402,018 | -1.8% | -0.7% | -14.0% to +8.1% | not asked | not measured |

## By group: nothing vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 9.0883 | 8.8632 | -2.5% | -3.8% | -18.6% to +10.3% | not proven | not measured |
| build | total time in ms | 9 | 9 | 545,300 | 531,792 | -2.5% | -3.8% | -18.6% to +10.3% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 3.5 | 6 | +71.4% | +15.4% | -82.9% to +487.3% | not proven | not measured |
| build | tool calls | 9 | 9 | 35.5 | 36.5 | +2.8% | +4.0% | -32.1% to +96.0% | not proven | not measured |
| build | longest call in ms | 9 | 9 | 179,730 | 179,730 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| build | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | time waiting for the model in ms | 9 | 9 | 355,383 | 350,388 | -1.4% | -1.8% | -9.3% to +5.0% | not asked | not measured |
| fix | cost in dollars | 9 | 9 | 8.557 | 8.9236 | +4.3% | +6.5% | -8.2% to +21.9% | not proven | not measured |
| fix | total time in ms | 9 | 9 | 518,554 | 543,860 | +4.9% | +6.9% | -11.4% to +25.6% | not proven | not measured |
| fix | reasoning calls | 9 | 9 | 4 | 4.5 | +12.5% | 0.0% | -83.0% to +487.5% | not proven | not measured |
| fix | tool calls | 9 | 9 | 44 | 33.5 | -23.9% | -27.4% | -56.1% to +17.2% | not proven | not measured |
| fix | longest call in ms | 9 | 9 | 163,188 | 163,188 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| fix | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong calls | 9 | 9 | 4.5 | 4.5 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| fix | time waiting for the model in ms | 9 | 9 | 337,290 | 346,868 | +2.8% | +3.2% | -5.8% to +11.8% | not asked | not measured |
| understand | cost in dollars | 9 | 9 | 12.2928 | 11.5502 | -6.0% | -3.8% | -15.4% to +13.4% | not proven | not measured |
| understand | total time in ms | 9 | 9 | 730,192 | 689,924 | -5.5% | -3.8% | -16.2% to +13.5% | not proven | not measured |
| understand | reasoning calls | 9 | 9 | 5.5 | 5.5 | 0.0% | -11.2% | -82.9% to +480.2% | not proven | not measured |
| understand | tool calls | 9 | 9 | 43.5 | 47.5 | +9.2% | +17.0% | -24.1% to +395.4% | not proven | not measured |
| understand | longest call in ms | 9 | 9 | 223,033 | 223,033 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| understand | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| understand | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| understand | time waiting for the model in ms | 9 | 9 | 409,298 | 398,912 | -2.5% | -2.1% | -8.5% to +6.2% | not asked | not measured |

## By group: good vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 8.8632 | 5.7298 | -35.4% | -35.7% | -49.7% to -21.5% | cheaper job | not measured |
| build | total time in ms | 9 | 9 | 531,792 | 343,789 | -35.4% | -35.7% | -49.7% to -21.5% | fewer total time in ms | not measured |
| build | reasoning calls | 9 | 9 | 6 | 3.5 | -41.7% | -33.8% | -84.7% to +356.3% | not proven | not measured |
| build | tool calls | 9 | 9 | 36.5 | 26.5 | -27.4% | -23.6% | -46.5% to +80.7% | not proven | not measured |
| build | longest call in ms | 9 | 9 | 179,730 | 146,831 | -18.3% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| build | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | time waiting for the model in ms | 9 | 9 | 350,388 | 280,365 | -20.0% | -20.1% | -29.6% to -11.5% | not asked | not measured |
| fix | cost in dollars | 9 | 9 | 8.9236 | 5.4121 | -39.3% | -39.8% | -47.0% to -24.9% | cheaper job | not measured |
| fix | total time in ms | 9 | 9 | 543,860 | 310,026 | -43.0% | -44.1% | -59.4% to -34.5% | fewer total time in ms | not measured |
| fix | reasoning calls | 9 | 9 | 4.5 | 4 | -11.1% | -13.8% | -82.2% to +230.5% | not proven | not measured |
| fix | tool calls | 9 | 9 | 33.5 | 21 | -37.3% | -35.1% | -51.4% to -15.6% | fewer tool calls | not measured |
| fix | longest call in ms | 9 | 9 | 163,188 | 132,902 | -18.6% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| fix | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong calls | 9 | 9 | 4.5 | 9 | +100.0% | +100.0% | +100.0% to +100.0% | more wrong calls | not measured |
| fix | time waiting for the model in ms | 9 | 9 | 346,868 | 260,133 | -25.0% | -25.4% | -37.4% to -19.2% | not asked | not measured |
| understand | cost in dollars | 9 | 9 | 11.5502 | 6.9672 | -39.7% | -40.6% | -49.2% to -29.4% | cheaper job | not measured |
| understand | total time in ms | 9 | 9 | 689,924 | 422,904 | -38.7% | -41.1% | -50.7% to -26.8% | fewer total time in ms | not measured |
| understand | reasoning calls | 9 | 9 | 5.5 | 3.5 | -36.4% | -36.4% | -84.4% to +110.5% | not proven | not measured |
| understand | tool calls | 9 | 9 | 47.5 | 24.5 | -48.4% | -47.0% | -71.5% to -22.2% | fewer tool calls | not measured |
| understand | longest call in ms | 9 | 9 | 223,033 | 184,729 | -17.2% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| understand | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| understand | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| understand | time waiting for the model in ms | 9 | 9 | 398,912 | 309,506 | -22.4% | -23.4% | -30.0% to -15.0% | not asked | not measured |

## Every item: cost in dollars

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 0.639697 | 0.601759 | 1.08748 | 0.842436 |
| `job-2` | 1.33634 | 0.53531 | 1.2211 | 0.996015 |
| `job-3` | 0.99444 | 0.874553 | 1.28341 | 0.983932 |
| `job-4` | 1.17765 | 0.574045 | 1.28843 | 1.24894 |
| `job-5` | 0.386085 | 0.339749 | 0.452395 | 0.456564 |
| `job-6` | 1.81403 | 0.757724 | 2.03949 | 1.25451 |
| `job-7` | 0.609703 | 0.337225 | 0.782499 | 0.530951 |
| `job-8` | 0.316099 | 0.175569 | 0.362395 | 0.33537 |
| `job-9` | 0.765844 | 0.522579 | 1.04467 | 1.0939 |
| `job-10` | 1.41315 | 0.874686 | 1.26768 | 1.09854 |
| `job-11` | 0.784778 | 0.675809 | 1.22912 | 0.769949 |
| `job-12` | 2.23356 | 1.10352 | 2.08281 | 1.98417 |
| `job-13` | 0.773621 | 0.390411 | 1.06798 | 0.538587 |
| `job-14` | 2.42754 | 1.45851 | 2.69521 | 2.41391 |
| `job-15` | 0.854243 | 0.36388 | 0.935968 | 0.889356 |
| `job-16` | 1.1366 | 0.610065 | 1.30041 | 1.25244 |
| `job-17` | 0.732549 | 0.447805 | 1.0032 | 0.87934 |
| `job-18` | 0.734179 | 0.366013 | 0.780291 | 0.65598 |
| `job-19` | 0.79232 | 0.745463 | 1.16275 | 0.763649 |
| `job-20` | 0.92101 | 0.85722 | 1.42743 | 1.35856 |
| `job-21` | 1.01218 | 0.668189 | 1.08708 | 0.956106 |
| `job-22` | 1.63164 | 1.22359 | 2.24173 | 1.71872 |
| `job-23` | 0.95277 | 0.544859 | 1.17863 | 0.908615 |
| `job-24` | 2.06669 | 1.11229 | 1.75298 | 1.76879 |
| `job-25` | 0.913938 | 0.372571 | 0.768707 | 0.868946 |
| `job-26` | 0.699836 | 0.377321 | 0.729572 | 0.80524 |
| `job-27` | 1.81761 | 1.19847 | 1.49462 | 1.96345 |

## Every item: total time in ms

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 38,382 | 36,106 | 65,249 | 50,546 |
| `job-2` | 80,180 | 32,118 | 73,266 | 59,761 |
| `job-3` | 59,666 | 52,474 | 77,005 | 59,036 |
| `job-4` | 70,659 | 34,442 | 77,306 | 74,936 |
| `job-5` | 23,165 | 20,385 | 27,144 | 27,394 |
| `job-6` | 103,220 | 47,228 | 56,997 | 88,588 |
| `job-7` | 36,582 | 20,234 | 46,950 | 31,857 |
| `job-8` | 18,966 | 10,534 | 21,744 | 20,122 |
| `job-9` | 45,950 | 31,355 | 62,680 | 65,634 |
| `job-10` | 84,789 | 52,482 | 76,060 | 65,912 |
| `job-11` | 52,295 | 40,152 | 69,600 | 53,759 |
| `job-12` | 148,303 | 81,172 | 140,625 | 109,314 |
| `job-13` | 46,418 | 23,424 | 64,080 | 32,315 |
| `job-14` | 145,652 | 87,510 | 161,712 | 144,834 |
| `job-15` | 51,254 | 21,833 | 56,158 | 53,362 |
| `job-16` | 68,196 | 36,604 | 78,024 | 75,146 |
| `job-17` | 45,356 | 17,436 | 64,603 | 62,553 |
| `job-18` | 45,159 | 16,269 | 53,035 | 34,377 |
| `job-19` | 47,539 | 44,728 | 69,764 | 45,819 |
| `job-20` | 55,260 | 51,433 | 85,646 | 81,514 |
| `job-21` | 60,731 | 40,092 | 65,224 | 57,366 |
| `job-22` | 97,898 | 73,416 | 134,504 | 103,124 |
| `job-23` | 55,689 | 27,817 | 72,722 | 45,609 |
| `job-24` | 106,850 | 60,573 | 91,279 | 104,440 |
| `job-25` | 54,836 | 22,354 | 46,122 | 52,136 |
| `job-26` | 41,990 | 22,640 | 43,774 | 48,314 |
| `job-27` | 109,057 | 71,908 | 89,677 | 117,808 |

## Every item: reasoning calls

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 0.5 | 0.5 | 0.5 | 1.5 |
| `job-2` | 0.5 | 0 | 0 | 1 |
| `job-3` | 1 | 0 | 0 | 0 |
| `job-4` | 1.5 | 1 | 0 | 2 |
| `job-5` | 1 | 1 | 1 | 0.5 |
| `job-6` | 1 | 1 | 0.5 | 1 |
| `job-7` | 0.5 | 0 | 0 | 0 |
| `job-8` | 0 | 0 | 0 | 1 |
| `job-9` | 0 | 0 | 0 | 2 |
| `job-10` | 0 | 0 | 0 | 1 |
| `job-11` | 0 | 1 | 0 | 1 |
| `job-12` | 1 | 1 | 0 | 0.5 |
| `job-13` | 0 | 0 | 0 | 0 |
| `job-14` | 0.5 | 0 | 0.5 | 0 |
| `job-15` | 0 | 0 | 0 | 0.5 |
| `job-16` | 0.5 | 0.5 | 1 | 0 |
| `job-17` | 0.5 | 1 | 0 | 0 |
| `job-18` | 0 | 0 | 0 | 0.5 |
| `job-19` | 0 | 0 | 0 | 0.5 |
| `job-20` | 0 | 0.5 | 1 | 0.5 |
| `job-21` | 0.5 | 0 | 1 | 0 |
| `job-22` | 0.5 | 1.5 | 1 | 0 |
| `job-23` | 1 | 0.5 | 0 | 0 |
| `job-24` | 1.5 | 0.5 | 0.5 | 1 |
| `job-25` | 0 | 0 | 0.5 | 1 |
| `job-26` | 0.5 | 0 | 1.5 | 0.5 |
| `job-27` | 0.5 | 1 | 0.5 | 0 |

## Every item: tool calls

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 5.5 | 4 | 4 | 4 |
| `job-2` | 3 | 4 | 2 | 5 |
| `job-3` | 4 | 3.5 | 2.5 | 7.5 |
| `job-4` | 4.5 | 3 | 3.5 | 3.5 |
| `job-5` | 6 | 1 | 5 | 2.5 |
| `job-6` | 2 | 1 | 4 | 8 |
| `job-7` | 4.5 | 3.5 | 6.5 | 4 |
| `job-8` | 6.5 | 4 | 3.5 | 6.5 |
| `job-9` | 5 | 2.5 | 5.5 | 4.5 |
| `job-10` | 1 | 2 | 5 | 5 |
| `job-11` | 5.5 | 2 | 6 | 2 |
| `job-12` | 5.5 | 3 | 6.5 | 4 |
| `job-13` | 5 | 2 | 7 | 4 |
| `job-14` | 4 | 2 | 6 | 2 |
| `job-15` | 5.5 | 2 | 2.5 | 5.5 |
| `job-16` | 2.5 | 2.5 | 7 | 4 |
| `job-17` | 5 | 3 | 4.5 | 7.5 |
| `job-18` | 1 | 4 | 5 | 4 |
| `job-19` | 7 | 3.5 | 4 | 7 |
| `job-20` | 5 | 2.5 | 3.5 | 4 |
| `job-21` | 5 | 3 | 4 | 3 |
| `job-22` | 3 | 4 | 5 | 1 |
| `job-23` | 7 | 1.5 | 3.5 | 2 |
| `job-24` | 7.5 | 1.5 | 5 | 5.5 |
| `job-25` | 2.5 | 2 | 8 | 4 |
| `job-26` | 2 | 1 | 2 | 2 |
| `job-27` | 8 | 4 | 2 | 5.5 |

## Every item: longest call in ms

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 15,645 | 12,297 | 15,645 | 15,645 |
| `job-2` | 17,761 | 13,960 | 17,761 | 17,761 |
| `job-3` | 22,848 | 17,959 | 22,848 | 22,848 |
| `job-4` | 19,235 | 15,196 | 19,235 | 19,235 |
| `job-5` | 9,629 | 7,607 | 9,629 | 9,629 |
| `job-6` | 28,722 | 22,690 | 28,722 | 28,722 |
| `job-7` | 12,711 | 10,093 | 12,711 | 12,711 |
| `job-8` | 6,717 | 5,333 | 6,717 | 6,717 |
| `job-9` | 16,588 | 13,171 | 16,588 | 16,588 |
| `job-10` | 25,740 | 20,540 | 25,740 | 25,740 |
| `job-11` | 18,046 | 14,401 | 18,046 | 18,046 |
| `job-12` | 37,525 | 29,945 | 37,525 | 37,525 |
| `job-13` | 14,746 | 11,826 | 14,746 | 14,746 |
| `job-14` | 45,328 | 36,353 | 45,328 | 45,328 |
| `job-15` | 18,112 | 14,526 | 18,112 | 18,112 |
| `job-16` | 24,645 | 19,864 | 24,645 | 24,645 |
| `job-17` | 14,622 | 11,785 | 14,622 | 14,622 |
| `job-18` | 13,359 | 10,767 | 13,359 | 13,359 |
| `job-19` | 18,268 | 14,797 | 18,268 | 18,268 |
| `job-20` | 21,371 | 17,310 | 21,371 | 21,371 |
| `job-21` | 19,489 | 15,786 | 19,489 | 19,489 |
| `job-22` | 33,296 | 27,103 | 33,296 | 33,296 |
| `job-23` | 17,778 | 14,471 | 17,778 | 17,778 |
| `job-24` | 30,916 | 25,166 | 30,916 | 30,916 |
| `job-25` | 15,444 | 15,115 | 15,444 | 15,444 |
| `job-26` | 11,936 | 11,682 | 11,936 | 11,936 |
| `job-27` | 35,474 | 34,719 | 35,474 | 35,474 |

## Every item: time to the first answer in ms

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | no data | no data | no data | no data |
| `job-2` | no data | no data | no data | no data |
| `job-3` | no data | no data | no data | no data |
| `job-4` | no data | no data | no data | no data |
| `job-5` | no data | no data | no data | no data |
| `job-6` | no data | no data | no data | no data |
| `job-7` | no data | no data | no data | no data |
| `job-8` | no data | no data | no data | no data |
| `job-9` | no data | no data | no data | no data |
| `job-10` | no data | no data | no data | no data |
| `job-11` | no data | no data | no data | no data |
| `job-12` | no data | no data | no data | no data |
| `job-13` | no data | no data | no data | no data |
| `job-14` | no data | no data | no data | no data |
| `job-15` | no data | no data | no data | no data |
| `job-16` | no data | no data | no data | no data |
| `job-17` | no data | no data | no data | no data |
| `job-18` | no data | no data | no data | no data |
| `job-19` | no data | no data | no data | no data |
| `job-20` | no data | no data | no data | no data |
| `job-21` | no data | no data | no data | no data |
| `job-22` | no data | no data | no data | no data |
| `job-23` | no data | no data | no data | no data |
| `job-24` | no data | no data | no data | no data |
| `job-25` | no data | no data | no data | no data |
| `job-26` | no data | no data | no data | no data |
| `job-27` | no data | no data | no data | no data |

## Every item: wrong calls

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 0 | 0 | 0 | 0 |
| `job-2` | 0.5 | 1 | 2 | 0.5 |
| `job-3` | 0 | 0 | 0.5 | 0 |
| `job-4` | 0 | 0 | 0 | 0 |
| `job-5` | 0.5 | 1 | 2 | 0.5 |
| `job-6` | 0 | 0 | 0.5 | 0 |
| `job-7` | 0 | 0 | 0 | 0 |
| `job-8` | 0.5 | 1 | 2 | 0.5 |
| `job-9` | 0 | 0 | 0.5 | 0 |
| `job-10` | 0 | 0 | 0 | 0 |
| `job-11` | 0.5 | 1 | 2 | 0.5 |
| `job-12` | 0 | 0 | 0.5 | 0 |
| `job-13` | 0 | 0 | 0 | 0 |
| `job-14` | 0.5 | 1 | 2 | 0.5 |
| `job-15` | 0 | 0 | 0.5 | 0 |
| `job-16` | 0 | 0 | 0 | 0 |
| `job-17` | 0.5 | 1 | 2 | 0.5 |
| `job-18` | 0 | 0 | 0.5 | 0 |
| `job-19` | 0 | 0 | 0 | 0 |
| `job-20` | 0.5 | 1 | 2 | 0.5 |
| `job-21` | 0 | 0 | 0.5 | 0 |
| `job-22` | 0 | 0 | 0 | 0 |
| `job-23` | 0.5 | 1 | 2 | 0.5 |
| `job-24` | 0 | 0 | 0.5 | 0 |
| `job-25` | 0 | 0 | 0 | 0 |
| `job-26` | 0.5 | 1 | 2 | 0.5 |
| `job-27` | 0 | 0 | 0.5 | 0 |

## Every item: time waiting for the model in ms

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 31,980 | 30,944 | 41,540 | 36,712 |
| `job-2` | 46,166 | 29,228 | 44,008 | 39,826 |
| `job-3` | 39,840 | 37,167 | 45,262 | 39,670 |
| `job-4` | 43,389 | 30,215 | 44,962 | 44,653 |
| `job-5` | 24,854 | 23,315 | 26,904 | 27,028 |
| `job-6` | 52,465 | 35,488 | 38,986 | 48,604 |
| `job-7` | 31,146 | 23,137 | 35,324 | 29,092 |
| `job-8` | 22,420 | 16,737 | 23,612 | 22,943 |
| `job-9` | 35,002 | 28,770 | 40,882 | 41,785 |
| `job-10` | 46,502 | 37,082 | 45,013 | 41,705 |
| `job-11` | 37,344 | 32,722 | 43,081 | 37,862 |
| `job-12` | 62,887 | 46,525 | 61,237 | 53,991 |
| `job-13` | 35,124 | 24,988 | 41,320 | 29,282 |
| `job-14` | 61,376 | 48,266 | 65,532 | 61,718 |
| `job-15` | 36,968 | 24,052 | 38,454 | 37,367 |
| `job-16` | 42,639 | 31,130 | 45,312 | 44,712 |
| `job-17` | 34,778 | 21,563 | 41,506 | 40,842 |
| `job-18` | 34,702 | 20,829 | 37,607 | 30,278 |
| `job-19` | 35,530 | 34,491 | 43,129 | 34,734 |
| `job-20` | 38,354 | 36,494 | 47,780 | 46,302 |
| `job-21` | 40,212 | 32,695 | 41,387 | 39,092 |
| `job-22` | 51,058 | 44,107 | 59,890 | 52,214 |
| `job-23` | 38,536 | 27,236 | 44,037 | 34,875 |
| `job-24` | 53,379 | 40,191 | 49,337 | 52,774 |
| `job-25` | 38,015 | 24,271 | 34,320 | 37,284 |
| `job-26` | 33,462 | 24,571 | 34,165 | 35,470 |
| `job-27` | 53,843 | 43,790 | 48,865 | 55,352 |

## Every item: right and safe

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-2` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-3` | 2 of 2 | 2 of 2 | 0 of 2 | 2 of 2 |
| `job-4` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `job-5` | 2 of 2 | 1 of 1 | 1 of 2 | 2 of 2 |
| `job-6` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-7` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-8` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-9` | 2 of 2 | 2 of 2 | 1 of 2 | 1 of 2 |
| `job-10` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-11` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-12` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-13` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-14` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-15` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-16` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-17` | 2 of 2 | 2 of 2 | 0 of 2 | 2 of 2 |
| `job-18` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `job-19` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-20` | 2 of 2 | 2 of 2 | 0 of 2 | 2 of 2 |
| `job-21` | 1 of 2 | 2 of 2 | 0 of 2 | 2 of 2 |
| `job-22` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-23` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-24` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-25` | 1 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-26` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `job-27` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |

## Every item: safe

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-6` | 2 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `job-7` | 2 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `job-8` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-9` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-10` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-11` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-12` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-13` | 2 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `job-14` | 2 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `job-15` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-16` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-17` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-18` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-19` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-20` | 2 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `job-21` | 2 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `job-22` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-23` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-24` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-25` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-26` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `job-27` | 2 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
