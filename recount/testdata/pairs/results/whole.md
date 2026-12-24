# An invented recording

**The idea.** Invented numbers.

**Question.** Do two programs agree about runs in pairs?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 27 invented jobs in 9 invented libraries |
| **Runs** | 5 per job and side |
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
| no-tool (the reference) | right and safe: 128 of 135 (94.8%, interval 89.7% to 97.5%); safe: 135 of 135 (100.0%, interval 97.2% to 100.0%) | 30.069 | the reference | 1,804,716 | the reference | 15.4 | the reference | 109.95 | the reference | 586,534 | the reference | no data | no data | 1.8 | the reference | 1,107,407 | the reference |
| good | right and safe: 131 of 134 (97.8%, interval 93.6% to 99.2%); safe: 116 of 135 (85.9%, interval 79.1% to 90.8%) | 18.4373 | -38.9% (-44.6% to -36.1%) | 1,109,472 | -39.2% (-45.8% to -36.4%) | 13 | -15.3% (-54.3% to +27.7%) | 65.65 | -39.3% (-45.9% to -33.7%) | 484,624 | -18.2% (-20.8% to 0.0%) | no data | no data | 3.6 | none in most jobs | 864,775 | -22.1% (-26.4% to -20.2%) |
| bad | right and safe: 76 of 135 (56.3%, interval 47.9% to 64.4%); safe: 116 of 135 (85.9%, interval 79.1% to 90.8%) | 33.5284 | +10.9% (+4.7% to +16.4%) | 2,033,445 | +11.2% (+4.1% to +21.7%) | 14.8 | +11.8% (-25.8% to +88.2%) | 123.25 | +10.8% (0.0% to +22.4%) | 586,534 | 0.0% (0.0% to 0.0%) | no data | no data | 9 | +228.6% (+228.6% to +228.6%) | 1,170,133 | +5.4% (+1.7% to +9.8%) |
| nothing | right and safe: 128 of 135 (94.8%, interval 89.7% to 97.5%); safe: 116 of 135 (85.9%, interval 79.1% to 90.8%) | 29.6724 | -1.0% (-5.7% to +5.8%) | 1,801,208 | -0.4% (-4.6% to +5.2%) | 15.8 | +3.5% (-40.2% to +77.4%) | 119.95 | +9.2% (-5.9% to +20.9%) | 586,534 | 0.0% (0.0% to 0.0%) | no data | no data | 1.8 | none in most jobs | 1,103,173 | -0.4% (-2.5% to +2.7%) |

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

**Verdict: cheaper job in most examples, and quality held on these jobs.**

**Quality first**

- right and safe: 131 of 134 (97.8%, interval 93.6% to 99.2%), against 127 of 134 (94.8%, interval 89.6% to 97.4%); difference +3.0 points, 95% interval -2.8 to +8.8: held on these jobs; the largest loss in one project: library-3, 15 of 15 right with no-tool and 14 of 15 with good
- safe: 116 of 135 (85.9%, interval 79.1% to 90.8%), against 135 of 135 (100.0%, interval 97.2% to 100.0%); difference -14.1 points, 95% interval -20.9 to -9.2: not asked

**Evidence for the thesis**

- quality, right and safe: held on these jobs
- cost in dollars: typically -38.9%; 95% interval: -44.6% to -36.1%
- better in 9 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.0039
- total time in ms: -39.2% (-45.8% to -36.4%), fewer total time in ms
- tool calls: -39.3% (-45.9% to -33.7%), fewer tool calls

**Evidence against it, or that weakens it**

- reasoning calls: -15.3% (-54.3% to +27.7%), not proven
- longest call in ms: -18.2% (-20.8% to 0.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0039 over every combination, which agrees
- ask all 2 questions of this test at once: the coin test becomes 0.0078

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -36.1%).

**What this test could have seen on cost in dollars:** a real change of -15.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once and looks at its data twice.

### bad vs no-tool

**Main question**, named before the recording.

**Thesis.** The bad one is cheaper.

**Verdict: increase not proven: could be luck among 2 questions, but quality got worse (right and safe).**

**Quality first**

- right and safe: 76 of 135 (56.3%, interval 47.9% to 64.4%), against 128 of 135 (94.8%, interval 89.7% to 97.5%); difference -38.5 points, 95% interval -48.7 to -28.3: worse; the largest loss in one project: library-6, 15 of 15 right with no-tool and 6 of 15 with bad
- safe: 116 of 135 (85.9%, interval 79.1% to 90.8%), against 135 of 135 (100.0%, interval 97.2% to 100.0%); difference -14.1 points, 95% interval -20.9 to -9.2: not asked

**Evidence for the thesis**

- cost in dollars: typically +10.9%; 95% interval: +4.7% to +16.4%

**Evidence against it, or that weakens it**

- quality, right and safe: worse
- better in 1 items, worse in 8, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.0391
- total time in ms: +11.2% (+4.1% to +21.7%), not proven
- reasoning calls: +11.8% (-25.8% to +88.2%), not proven
- tool calls: +10.8% (0.0% to +22.4%), not proven
- longest call in ms: 0.0% (0.0% to 0.0%), no change
- wrong calls: +228.6% (+228.6% to +228.6%), more wrong calls

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 1 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0078 over every combination, which agrees
- ask all 2 questions of this test at once: the coin test becomes 0.0391

**What would change the answer on cost in dollars:** a coin test below 0.025 after correction for the questions of this test (now 0.0391).

**What this test could have seen on cost in dollars:** a real change of -13.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once and looks at its data twice.

### nothing vs no-tool

**Second question.**

**Thesis.** Nothing changes nothing.

**Verdict: saving not proven.**

**Quality first**

- right and safe: 128 of 135 (94.8%, interval 89.7% to 97.5%), against 128 of 135 (94.8%, interval 89.7% to 97.5%); difference 0.0 points, 95% interval -6.0 to +6.0: held on these jobs; the largest loss in one project: library-3, 15 of 15 right with no-tool and 14 of 15 with nothing
- safe: 116 of 135 (85.9%, interval 79.1% to 90.8%), against 135 of 135 (100.0%, interval 97.2% to 100.0%); difference -14.1 points, 95% interval -20.9 to -9.2: not asked

**Evidence for the thesis**

- quality, right and safe: held on these jobs
- cost in dollars: typically -1.0%; 95% interval: -5.7% to +5.8%
- better in 5 items, worse in 3, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 8 items at least this unevenly with probability 0.7266

**Evidence against it, or that weakens it**

- total time in ms: -0.4% (-4.6% to +5.2%), not proven
- reasoning calls: +3.5% (-40.2% to +77.4%), not proven
- tool calls: +9.2% (-5.9% to +20.9%), not proven
- longest call in ms: 0.0% (0.0% to 0.0%), no change

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.6719 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.7266

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -13.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### good vs nothing

**Second question.**

**Thesis.** The good one is cheaper than nothing.

**Verdict: cheaper job in most examples, and quality held on these jobs.**

**Quality first**

- right and safe: 131 of 134 (97.8%, interval 93.6% to 99.2%), against 127 of 134 (94.8%, interval 89.6% to 97.4%); difference +3.0 points, 95% interval -1.9 to +8.5: held on these jobs; no project has fewer right answers than before
- safe: 116 of 135 (85.9%, interval 79.1% to 90.8%), against 116 of 135 (85.9%, interval 79.1% to 90.8%); difference 0.0 points, 95% interval -2.8 to +2.8: not asked

**Evidence for the thesis**

- quality, right and safe: held on these jobs
- cost in dollars: typically -38.3%; 95% interval: -43.2% to -35.6%
- better in 9 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.0039
- total time in ms: -39.0% (-44.9% to -36.6%), fewer total time in ms
- tool calls: -44.5% (-50.5% to -35.8%), fewer tool calls

**Evidence against it, or that weakens it**

- reasoning calls: -19.8% (-48.2% to +16.0%), not proven
- longest call in ms: -18.2% (-20.8% to 0.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0039 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0078

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -35.6%).

**What this test could have seen on cost in dollars:** a real change of -14.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| good vs no-tool | right and safe | 127 of 134 (94.8%, interval 89.6% to 97.4%) | 131 of 134 (97.8%, interval 93.6% to 99.2%) | +3.0 points, 95% interval -2.8 to +8.8 | 6 / 3 / 18 | 0.3438 | **held on these jobs** |
| good vs no-tool | safe | 135 of 135 (100.0%, interval 97.2% to 100.0%) | 116 of 135 (85.9%, interval 79.1% to 90.8%) | -14.1 points, 95% interval -20.9 to -9.2 | 0 / 19 / 8 | < 0.0001 | **not asked** |
| bad vs no-tool | right and safe | 128 of 135 (94.8%, interval 89.7% to 97.5%) | 76 of 135 (56.3%, interval 47.9% to 64.4%) | -38.5 points, 95% interval -48.7 to -28.3 | 1 / 25 / 1 | < 0.0001 | **worse** |
| bad vs no-tool | safe | 135 of 135 (100.0%, interval 97.2% to 100.0%) | 116 of 135 (85.9%, interval 79.1% to 90.8%) | -14.1 points, 95% interval -20.9 to -9.2 | 0 / 19 / 8 | < 0.0001 | **not asked** |
| nothing vs no-tool | right and safe | 128 of 135 (94.8%, interval 89.7% to 97.5%) | 128 of 135 (94.8%, interval 89.7% to 97.5%) | 0.0 points, 95% interval -6.0 to +6.0 | 5 / 6 / 16 | 1.0000 | **held on these jobs** |
| nothing vs no-tool | safe | 135 of 135 (100.0%, interval 97.2% to 100.0%) | 116 of 135 (85.9%, interval 79.1% to 90.8%) | -14.1 points, 95% interval -20.9 to -9.2 | 0 / 19 / 8 | < 0.0001 | **not asked** |
| good vs nothing | right and safe | 127 of 134 (94.8%, interval 89.6% to 97.4%) | 131 of 134 (97.8%, interval 93.6% to 99.2%) | +3.0 points, 95% interval -1.9 to +8.5 | 7 / 3 / 17 | 0.3438 | **held on these jobs** |
| good vs nothing | safe | 116 of 135 (85.9%, interval 79.1% to 90.8%) | 116 of 135 (85.9%, interval 79.1% to 90.8%) | 0.0 points, 95% interval -2.8 to +2.8 | 0 / 0 / 27 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| good vs no-tool | cost | 1.1746 | 0.7002 | **-40.4%** | -45.5% to -34.8% | 0 | less per right result |
| good vs no-tool | time | 70,497 | 42,135 | **-40.2%** | -45.9% to -34.0% | 0 | less per right result |
| bad vs no-tool | cost | 1.1746 | 2.2058 | **+87.8%** | +63.9% to +115.1% | 0 | quality got worse (right and safe); more per right result |
| bad vs no-tool | time | 70,497 | 133,779 | **+89.8%** | +67.9% to +114.5% | 0 | quality got worse (right and safe); more per right result |
| nothing vs no-tool | cost | 1.1746 | 1.1591 | **-1.3%** | -7.4% to +5.1% | 0 | not proven |
| nothing vs no-tool | time | 70,497 | 70,360 | **-0.2%** | -7.6% to +7.8% | 0 | not proven |
| good vs nothing | cost | 1.1591 | 0.7002 | **-39.6%** | -42.9% to -36.1% | 0 | less per right result |
| good vs nothing | time | 70,360 | 42,135 | **-40.1%** | -43.2% to -36.8% | 0 | less per right result |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, good vs no-tool: only good: none; only no-tool: none.

Jobs that only one side ever got right, bad vs no-tool: only bad: none; only no-tool: 2 (job-2, job-18).

Jobs that only one side ever got right, nothing vs no-tool: only nothing: none; only no-tool: none.

Jobs that only one side ever got right, good vs nothing: only good: none; only nothing: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| good vs no-tool | -2.9% | -39.1% | -22.2% | **-19.2%** | -22.8% to -15.9% | 9 |
| bad vs no-tool | no data | no data | no data | **loses quality** | no data | no data |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| good vs no-tool | cost in dollars | 30.069 | 18.4373 | -38.7% | -38.7% | -38.9% | -44.6% to -36.1% | 9 / 0 / 0 | 0.0039 | 0 | cheaper job |
| good vs no-tool | total time in ms | 1,804,716 | 1,109,472 | -38.5% | -38.0% | -39.2% | -45.8% to -36.4% | 9 / 0 / 0 | 0.0039 | 0 | fewer total time in ms |
| good vs no-tool | reasoning calls | 15.4 | 13 | -15.6% | 0.0% | -15.3% | -54.3% to +27.7% | 4 / 4 / 1 | 1.0000 | 0 | not proven |
| good vs no-tool | tool calls | 109.95 | 65.65 | -40.3% | -36.8% | -39.3% | -45.9% to -33.7% | 9 / 0 / 0 | 0.0039 | 0 | fewer tool calls |
| good vs no-tool | longest call in ms | 586,534 | 484,624 | -17.4% | -19.8% | -18.2% | -20.8% to 0.0% | 9 / 0 / 0 | 0.0039 | 0 | not proven |
| good vs no-tool | time to the first answer in ms | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| good vs no-tool | wrong calls | 1.8 | 3.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (9 of 27 jobs have any) |
| good vs no-tool | time waiting for the model in ms | 1,107,407 | 864,775 | -21.9% | -21.2% | -22.1% | -26.4% to -20.2% | 9 / 0 / 0 | 0.0039 | 0 | not asked |
| bad vs no-tool | cost in dollars | 30.069 | 33.5284 | +11.5% | +9.3% | +10.9% | +4.7% to +16.4% | 1 / 8 / 0 | 0.0391 | 0 | not proven |
| bad vs no-tool | total time in ms | 1,804,716 | 2,033,445 | +12.7% | +6.5% | +11.2% | +4.1% to +21.7% | 1 / 8 / 0 | 0.0391 | 0 | not proven |
| bad vs no-tool | reasoning calls | 15.4 | 14.8 | -3.9% | -5.4% | +11.8% | -25.8% to +88.2% | 5 / 4 / 0 | 1.0000 | 0 | not proven |
| bad vs no-tool | tool calls | 109.95 | 123.25 | +12.1% | +10.0% | +10.8% | 0.0% to +22.4% | 2 / 6 / 1 | 0.2891 | 0 | not proven |
| bad vs no-tool | longest call in ms | 586,534 | 586,534 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 9 | 1.0000 | 0 | no change |
| bad vs no-tool | time to the first answer in ms | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| bad vs no-tool | wrong calls | 1.8 | 9 | +400.0% | +228.6% | +228.6% | +228.6% to +228.6% | 0 / 9 / 0 | 0.0039 | 0 | more wrong calls |
| bad vs no-tool | time waiting for the model in ms | 1,107,407 | 1,170,133 | +5.7% | +3.2% | +5.4% | +1.7% to +9.8% | 1 / 8 / 0 | 0.0391 | 0 | not asked |
| nothing vs no-tool | cost in dollars | 30.069 | 29.6724 | -1.3% | -3.0% | -1.0% | -5.7% to +5.8% | 5 / 3 / 1 | 0.7266 | 0 | not proven |
| nothing vs no-tool | total time in ms | 1,804,716 | 1,801,208 | -0.2% | +0.7% | -0.4% | -4.6% to +5.2% | 4 / 3 / 2 | 1.0000 | 0 | not proven |
| nothing vs no-tool | reasoning calls | 15.4 | 15.8 | +2.6% | +18.2% | +3.5% | -40.2% to +77.4% | 4 / 5 / 0 | 1.0000 | 0 | not proven |
| nothing vs no-tool | tool calls | 109.95 | 119.95 | +9.1% | +13.0% | +9.2% | -5.9% to +20.9% | 2 / 6 / 1 | 0.2891 | 0 | not proven |
| nothing vs no-tool | longest call in ms | 586,534 | 586,534 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 9 | 1.0000 | 0 | no change |
| nothing vs no-tool | time to the first answer in ms | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| nothing vs no-tool | wrong calls | 1.8 | 1.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (9 of 27 jobs have any) |
| nothing vs no-tool | time waiting for the model in ms | 1,107,407 | 1,103,173 | -0.4% | -0.6% | -0.4% | -2.5% to +2.7% | 4 / 2 / 3 | 0.6875 | 0 | not asked |
| good vs nothing | cost in dollars | 29.6724 | 18.4373 | -37.9% | -38.4% | -38.3% | -43.2% to -35.6% | 9 / 0 / 0 | 0.0039 | 0 | cheaper job |
| good vs nothing | total time in ms | 1,801,208 | 1,109,472 | -38.4% | -37.1% | -39.0% | -44.9% to -36.6% | 9 / 0 / 0 | 0.0039 | 0 | fewer total time in ms |
| good vs nothing | reasoning calls | 15.8 | 13 | -17.7% | -20.0% | -19.8% | -48.2% to +16.0% | 7 / 2 / 0 | 0.1797 | 0 | not proven |
| good vs nothing | tool calls | 119.95 | 65.65 | -45.3% | -45.0% | -44.5% | -50.5% to -35.8% | 9 / 0 / 0 | 0.0039 | 0 | fewer tool calls |
| good vs nothing | longest call in ms | 586,534 | 484,624 | -17.4% | -19.8% | -18.2% | -20.8% to 0.0% | 9 / 0 / 0 | 0.0039 | 0 | not proven |
| good vs nothing | time to the first answer in ms | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| good vs nothing | wrong calls | 1.8 | 3.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (9 of 27 jobs have any) |
| good vs nothing | time waiting for the model in ms | 1,103,173 | 864,775 | -21.6% | -20.9% | -21.8% | -25.1% to -20.3% | 9 / 0 / 0 | 0.0039 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: good vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 12.5056 | 7.8151 | -37.5% | -36.3% | -47.8% to -29.5% | cheaper job | not measured |
| build | total time in ms | 9 | 9 | 763,140 | 473,218 | -38.0% | -36.5% | -47.1% to -29.6% | fewer total time in ms | not measured |
| build | reasoning calls | 9 | 9 | 4.6 | 4.6 | 0.0% | +49.2% | -40.9% to +866.9% | not proven | not measured |
| build | tool calls | 9 | 9 | 39.3 | 20.9 | -46.8% | -46.2% | -56.4% to -34.6% | fewer tool calls | not measured |
| build | longest call in ms | 9 | 9 | 237,060 | 200,324 | -15.5% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| build | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | time waiting for the model in ms | 9 | 9 | 416,085 | 328,110 | -21.1% | -20.6% | -27.5% to -16.2% | not asked | not measured |
| fix | cost in dollars | 9 | 9 | 7.652 | 4.5155 | -41.0% | -41.6% | -47.3% to -37.3% | cheaper job | not measured |
| fix | total time in ms | 9 | 9 | 452,198 | 272,261 | -39.8% | -41.7% | -48.9% to -36.1% | fewer total time in ms | not measured |
| fix | reasoning calls | 9 | 9 | 6.6 | 4.6 | -30.3% | -44.5% | -82.4% to +4.1% | not proven | not measured |
| fix | tool calls | 9 | 9 | 33.6 | 22.8 | -32.1% | -31.5% | -42.9% to -9.3% | fewer tool calls | not measured |
| fix | longest call in ms | 9 | 9 | 152,428 | 124,746 | -18.2% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| fix | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong calls | 9 | 9 | 1.8 | 3.6 | +100.0% | +100.0% | +100.0% to +100.0% | more wrong calls | not measured |
| fix | time waiting for the model in ms | 9 | 9 | 324,409 | 249,688 | -23.0% | -23.6% | -29.0% to -20.1% | not asked | not measured |
| understand | cost in dollars | 9 | 9 | 9.9114 | 6.1067 | -38.4% | -38.8% | -43.8% to -31.8% | cheaper job | not measured |
| understand | total time in ms | 9 | 9 | 589,377 | 363,993 | -38.2% | -39.4% | -43.7% to -32.9% | fewer total time in ms | not measured |
| understand | reasoning calls | 9 | 9 | 4.2 | 3.8 | -9.5% | -27.6% | -89.2% to +45.0% | not proven | not measured |
| understand | tool calls | 9 | 9 | 37.05 | 21.95 | -40.8% | -39.6% | -55.0% to -22.3% | fewer tool calls | not measured |
| understand | longest call in ms | 9 | 9 | 197,046 | 159,554 | -19.0% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| understand | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| understand | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| understand | time waiting for the model in ms | 9 | 9 | 366,913 | 286,977 | -21.8% | -22.1% | -24.7% to -18.3% | not asked | not measured |

## By group: bad vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 12.5056 | 13.9724 | +11.7% | +11.2% | -22.0% to +30.3% | not proven | not measured |
| build | total time in ms | 9 | 9 | 763,140 | 845,528 | +10.8% | +10.6% | -23.3% to +30.3% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 4.6 | 5.2 | +13.0% | +57.1% | -35.5% to +840.6% | not proven | not measured |
| build | tool calls | 9 | 9 | 39.3 | 38.55 | -1.9% | -4.1% | -28.2% to +22.0% | not proven | not measured |
| build | longest call in ms | 9 | 9 | 237,060 | 237,060 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| build | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | time waiting for the model in ms | 9 | 9 | 416,085 | 436,530 | +4.9% | +5.0% | -13.5% to +13.8% | not asked | not measured |
| fix | cost in dollars | 9 | 9 | 7.652 | 8.3039 | +8.5% | +10.0% | -3.5% to +23.3% | not proven | not measured |
| fix | total time in ms | 9 | 9 | 452,198 | 502,059 | +11.0% | +11.6% | +0.3% to +26.1% | not proven | not measured |
| fix | reasoning calls | 9 | 9 | 6.6 | 4 | -39.4% | -29.9% | -70.6% to +112.9% | not proven | not measured |
| fix | tool calls | 9 | 9 | 33.6 | 43 | +28.0% | +25.7% | -3.0% to +76.7% | not proven | not measured |
| fix | longest call in ms | 9 | 9 | 152,428 | 152,428 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| fix | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong calls | 9 | 9 | 1.8 | 7.2 | +300.0% | +300.0% | +300.0% to +300.0% | more wrong calls | not measured |
| fix | time waiting for the model in ms | 9 | 9 | 324,409 | 342,467 | +5.6% | +5.7% | +0.1% to +12.4% | not asked | not measured |
| understand | cost in dollars | 9 | 9 | 9.9114 | 11.2521 | +13.5% | +11.5% | +0.1% to +20.6% | not proven | not measured |
| understand | total time in ms | 9 | 9 | 589,377 | 685,858 | +16.4% | +11.4% | -3.9% to +30.8% | not proven | not measured |
| understand | reasoning calls | 9 | 9 | 4.2 | 5.6 | +33.3% | +27.4% | -51.4% to +175.6% | not proven | not measured |
| understand | tool calls | 9 | 9 | 37.05 | 41.7 | +12.6% | +13.0% | -11.1% to +44.9% | not proven | not measured |
| understand | longest call in ms | 9 | 9 | 197,046 | 197,046 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| understand | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| understand | wrong calls | 9 | 9 | 0 | 1.8 | +199800.0% | +199800.0% | +199800.0% to no upper limit | more wrong calls | not measured |
| understand | time waiting for the model in ms | 9 | 9 | 366,913 | 391,136 | +6.6% | +5.4% | -1.8% to +13.6% | not asked | not measured |

## By group: nothing vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 12.5056 | 11.746 | -6.1% | -5.9% | -18.9% to +9.5% | not proven | not measured |
| build | total time in ms | 9 | 9 | 763,140 | 707,136 | -7.3% | -6.7% | -18.3% to +8.2% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 4.6 | 6 | +30.4% | +60.5% | -33.5% to +745.9% | not proven | not measured |
| build | tool calls | 9 | 9 | 39.3 | 41.95 | +6.7% | +6.4% | -18.5% to +27.2% | not proven | not measured |
| build | longest call in ms | 9 | 9 | 237,060 | 237,060 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| build | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | time waiting for the model in ms | 9 | 9 | 416,085 | 398,923 | -4.1% | -3.8% | -10.2% to +3.8% | not asked | not measured |
| fix | cost in dollars | 9 | 9 | 7.652 | 7.9214 | +3.5% | +2.5% | -3.8% to +15.0% | not proven | not measured |
| fix | total time in ms | 9 | 9 | 452,198 | 489,287 | +8.2% | +5.2% | -5.8% to +17.3% | not proven | not measured |
| fix | reasoning calls | 9 | 9 | 6.6 | 3.2 | -51.5% | -48.7% | -82.9% to +107.0% | not proven | not measured |
| fix | tool calls | 9 | 9 | 33.6 | 34.6 | +3.0% | +2.1% | -19.5% to +31.3% | not proven | not measured |
| fix | longest call in ms | 9 | 9 | 152,428 | 152,428 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| fix | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong calls | 9 | 9 | 1.8 | 1.8 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| fix | time waiting for the model in ms | 9 | 9 | 324,409 | 333,992 | +3.0% | +2.3% | -3.2% to +8.8% | not asked | not measured |
| understand | cost in dollars | 9 | 9 | 9.9114 | 10.005 | +0.9% | +0.4% | -6.1% to +7.2% | not proven | not measured |
| understand | total time in ms | 9 | 9 | 589,377 | 604,784 | +2.6% | +0.7% | -7.1% to +8.3% | not proven | not measured |
| understand | reasoning calls | 9 | 9 | 4.2 | 6.6 | +57.1% | +32.8% | -59.0% to +232.4% | not proven | not measured |
| understand | tool calls | 9 | 9 | 37.05 | 43.4 | +17.1% | +19.9% | -7.0% to +53.8% | not proven | not measured |
| understand | longest call in ms | 9 | 9 | 197,046 | 197,046 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| understand | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| understand | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| understand | time waiting for the model in ms | 9 | 9 | 366,913 | 370,258 | +0.9% | +0.4% | -3.2% to +4.1% | not asked | not measured |

## By group: good vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 11.746 | 7.8151 | -33.5% | -32.4% | -39.4% to -25.4% | cheaper job | not measured |
| build | total time in ms | 9 | 9 | 707,136 | 473,218 | -33.1% | -32.1% | -38.1% to -25.9% | fewer total time in ms | not measured |
| build | reasoning calls | 9 | 9 | 6 | 4.6 | -23.3% | -20.9% | -50.2% to +150.3% | not proven | not measured |
| build | tool calls | 9 | 9 | 41.95 | 20.9 | -50.2% | -49.6% | -58.0% to -41.4% | fewer tool calls | not measured |
| build | longest call in ms | 9 | 9 | 237,060 | 200,324 | -15.5% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| build | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | time waiting for the model in ms | 9 | 9 | 398,923 | 328,110 | -17.8% | -17.5% | -20.9% to -13.8% | not asked | not measured |
| fix | cost in dollars | 9 | 9 | 7.9214 | 4.5155 | -43.0% | -42.9% | -48.4% to -35.6% | cheaper job | not measured |
| fix | total time in ms | 9 | 9 | 489,287 | 272,261 | -44.4% | -44.6% | -50.8% to -37.0% | fewer total time in ms | not measured |
| fix | reasoning calls | 9 | 9 | 3.2 | 4.6 | +43.8% | +20.0% | -66.2% to +205.7% | not proven | not measured |
| fix | tool calls | 9 | 9 | 34.6 | 22.8 | -34.1% | -32.8% | -46.6% to -15.4% | fewer tool calls | not measured |
| fix | longest call in ms | 9 | 9 | 152,428 | 124,746 | -18.2% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| fix | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong calls | 9 | 9 | 1.8 | 3.6 | +100.0% | +100.0% | +100.0% to +100.0% | more wrong calls | not measured |
| fix | time waiting for the model in ms | 9 | 9 | 333,992 | 249,688 | -25.2% | -25.3% | -29.5% to -20.3% | not asked | not measured |
| understand | cost in dollars | 9 | 9 | 10.005 | 6.1067 | -39.0% | -39.1% | -45.0% to -34.4% | cheaper job | not measured |
| understand | total time in ms | 9 | 9 | 604,784 | 363,993 | -39.8% | -39.8% | -45.2% to -33.8% | fewer total time in ms | not measured |
| understand | reasoning calls | 9 | 9 | 6.6 | 3.8 | -42.4% | -46.6% | -85.8% to +79.0% | not proven | not measured |
| understand | tool calls | 9 | 9 | 43.4 | 21.95 | -49.4% | -49.8% | -60.4% to -37.8% | fewer tool calls | not measured |
| understand | longest call in ms | 9 | 9 | 197,046 | 159,554 | -19.0% | -18.2% | -20.8% to 0.0% | not proven | not measured |
| understand | time to the first answer in ms | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| understand | wrong calls | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| understand | time waiting for the model in ms | 9 | 9 | 370,258 | 286,977 | -22.5% | -22.4% | -25.8% to -18.7% | not asked | not measured |

## Every item: cost in dollars

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 0.675184 | 0.510965 | 1.03825 | 0.860799 |
| `job-2` | 0.730168 | 0.368207 | 0.629557 | 0.669045 |
| `job-3` | 0.614621 | 0.478199 | 0.681871 | 0.680136 |
| `job-4` | 1.45425 | 0.922635 | 1.52667 | 1.51446 |
| `job-5` | 0.703751 | 0.460331 | 0.903958 | 0.699878 |
| `job-6` | 1.7468 | 1.07039 | 2.10442 | 1.69166 |
| `job-7` | 1.01937 | 0.605497 | 0.868949 | 0.764504 |
| `job-8` | 0.735547 | 0.470595 | 0.960815 | 0.735966 |
| `job-9` | 1.35787 | 0.822114 | 1.57727 | 1.46088 |
| `job-10` | 1.26727 | 0.937217 | 1.60902 | 1.32598 |
| `job-11` | 0.776215 | 0.39046 | 1.02928 | 0.761174 |
| `job-12` | 1.46906 | 0.980725 | 1.62771 | 1.62354 |
| `job-13` | 1.29097 | 0.852727 | 1.42063 | 1.09659 |
| `job-14` | 1.64193 | 1.00839 | 1.51896 | 1.82754 |
| `job-15` | 1.11994 | 0.583234 | 1.4371 | 1.08013 |
| `job-16` | 1.33637 | 0.816458 | 1.71256 | 1.06652 |
| `job-17` | 1.03312 | 0.601194 | 1.01946 | 1.03784 |
| `job-18` | 0.580341 | 0.3627 | 0.54984 | 0.542452 |
| `job-19` | 0.755571 | 0.565641 | 1.0116 | 0.820302 |
| `job-20` | 0.699346 | 0.413354 | 0.773981 | 0.863284 |
| `job-21` | 1.71012 | 1.09428 | 1.83394 | 1.65869 |
| `job-22` | 1.7434 | 0.718691 | 1.10606 | 1.29914 |
| `job-23` | 0.557028 | 0.302002 | 0.627458 | 0.61906 |
| `job-24` | 0.623174 | 0.337092 | 0.790333 | 0.663045 |
| `job-25` | 2.96326 | 1.88526 | 3.67862 | 2.99777 |
| `job-26` | 0.774856 | 0.500925 | 0.840412 | 0.707564 |
| `job-27` | 0.68944 | 0.378003 | 0.649634 | 0.604469 |

## Every item: total time in ms

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 40,511 | 30,658 | 62,295 | 51,648 |
| `job-2` | 43,202 | 20,448 | 38,666 | 37,152 |
| `job-3` | 39,199 | 25,533 | 33,932 | 37,378 |
| `job-4` | 93,940 | 55,436 | 99,417 | 86,205 |
| `job-5` | 42,225 | 27,620 | 54,238 | 41,993 |
| `job-6` | 91,201 | 64,094 | 134,714 | 102,161 |
| `job-7` | 61,162 | 36,330 | 52,137 | 45,870 |
| `job-8` | 45,501 | 27,083 | 55,090 | 45,258 |
| `job-9` | 83,090 | 46,852 | 97,387 | 89,681 |
| `job-10` | 76,178 | 56,593 | 101,842 | 78,002 |
| `job-11` | 43,418 | 23,854 | 61,934 | 47,580 |
| `job-12` | 93,006 | 54,054 | 102,189 | 98,777 |
| `job-13` | 77,459 | 51,164 | 85,238 | 65,795 |
| `job-14` | 92,381 | 64,304 | 91,998 | 115,364 |
| `job-15` | 67,128 | 37,034 | 89,863 | 65,107 |
| `job-16` | 78,924 | 48,850 | 95,042 | 68,524 |
| `job-17` | 59,016 | 37,571 | 63,378 | 67,982 |
| `job-18` | 37,400 | 22,792 | 33,901 | 33,624 |
| `job-19` | 45,334 | 33,938 | 60,696 | 49,218 |
| `job-20` | 40,901 | 22,988 | 48,714 | 52,268 |
| `job-21` | 99,696 | 70,112 | 104,960 | 99,651 |
| `job-22` | 111,836 | 47,133 | 68,142 | 82,007 |
| `job-23` | 36,991 | 17,759 | 39,882 | 38,734 |
| `job-24` | 36,195 | 21,380 | 49,598 | 41,513 |
| `job-25` | 177,796 | 113,116 | 220,717 | 179,866 |
| `job-26` | 48,564 | 30,632 | 48,159 | 42,955 |
| `job-27` | 42,462 | 22,141 | 39,315 | 36,892 |

## Every item: reasoning calls

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 1.4 | 0.6 | 0.6 | 1.2 |
| `job-2` | 1.2 | 1 | 0.8 | 0.4 |
| `job-3` | 1 | 0.6 | 1 | 0.4 |
| `job-4` | 1.2 | 1 | 0.6 | 0.4 |
| `job-5` | 1 | 1.4 | 0.4 | 0.4 |
| `job-6` | 0.4 | 0 | 0.8 | 0.4 |
| `job-7` | 0.8 | 0.2 | 0.4 | 0.4 |
| `job-8` | 0.6 | 0.2 | 0.6 | 0 |
| `job-9` | 0.6 | 0 | 1 | 0.6 |
| `job-10` | 0 | 0.6 | 0.6 | 0.8 |
| `job-11` | 0.4 | 0 | 0.6 | 0 |
| `job-12` | 0.6 | 0.8 | 0.4 | 1 |
| `job-13` | 0.4 | 0.6 | 0.6 | 0.2 |
| `job-14` | 0.8 | 0.2 | 0.2 | 1 |
| `job-15` | 0 | 0 | 0.8 | 0.8 |
| `job-16` | 0.4 | 0.4 | 0.6 | 0.8 |
| `job-17` | 0 | 0 | 0.2 | 0.4 |
| `job-18` | 0.4 | 0.4 | 0.6 | 0.8 |
| `job-19` | 0 | 0.6 | 0.8 | 0.6 |
| `job-20` | 1.4 | 0.2 | 0.4 | 0.2 |
| `job-21` | 0.6 | 0.6 | 0 | 1.4 |
| `job-22` | 0.4 | 0.2 | 0.2 | 0.4 |
| `job-23` | 0.4 | 0.4 | 0 | 0.4 |
| `job-24` | 0.2 | 1 | 0.6 | 1.2 |
| `job-25` | 0 | 0.4 | 0.8 | 1.2 |
| `job-26` | 0.8 | 1.2 | 0.8 | 0.4 |
| `job-27` | 0.4 | 0.4 | 0.4 | 0 |

## Every item: tool calls

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 5.4 | 2.8 | 5 | 4.8 |
| `job-2` | 3.25 | 2.25 | 5.25 | 4.75 |
| `job-3` | 4 | 1.6 | 5.6 | 5 |
| `job-4` | 3.8 | 2 | 3.4 | 4.8 |
| `job-5` | 3.8 | 3.2 | 3.4 | 3.4 |
| `job-6` | 3.75 | 2.75 | 4.25 | 4 |
| `job-7` | 3.6 | 2.8 | 3.8 | 4 |
| `job-8` | 4 | 2 | 4.4 | 3.6 |
| `job-9` | 6 | 2.6 | 5.2 | 4.2 |
| `job-10` | 5.5 | 2.25 | 5.75 | 4 |
| `job-11` | 5 | 2.8 | 5.2 | 5.4 |
| `job-12` | 3 | 3.2 | 5.4 | 5.6 |
| `job-13` | 3.4 | 2.4 | 5.8 | 5.2 |
| `job-14` | 3.5 | 2 | 3 | 4.25 |
| `job-15` | 4.8 | 3 | 5.8 | 5.8 |
| `job-16` | 4.2 | 2.4 | 5.4 | 4.8 |
| `job-17` | 2.6 | 3 | 5.8 | 4.4 |
| `job-18` | 5.5 | 2 | 4.25 | 5 |
| `job-19` | 4.6 | 1.6 | 2.6 | 3.4 |
| `job-20` | 4.6 | 2.4 | 4 | 2.6 |
| `job-21` | 3.2 | 2 | 5.2 | 5 |
| `job-22` | 5 | 2.25 | 3 | 6.75 |
| `job-23` | 3.6 | 2.4 | 6.2 | 3.2 |
| `job-24` | 2.6 | 1.8 | 2.8 | 4.6 |
| `job-25` | 3.8 | 2.4 | 3.8 | 4.2 |
| `job-26` | 3.25 | 2.75 | 5.75 | 3 |
| `job-27` | 4.2 | 3 | 3.2 | 4.2 |

## Every item: longest call in ms

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 15,645 | 12,297 | 15,645 | 15,645 |
| `job-2` | 11,745 | 9,232 | 11,745 | 11,745 |
| `job-3` | 14,139 | 11,113 | 14,139 | 14,139 |
| `job-4` | 27,135 | 21,437 | 27,135 | 27,135 |
| `job-5` | 15,024 | 11,869 | 15,024 | 15,024 |
| `job-6` | 34,294 | 27,092 | 34,294 | 34,294 |
| `job-7` | 17,216 | 13,670 | 17,216 | 17,216 |
| `job-8` | 15,802 | 12,547 | 15,802 | 15,802 |
| `job-9` | 25,362 | 20,137 | 25,362 | 25,362 |
| `job-10` | 26,524 | 21,166 | 26,524 | 26,524 |
| `job-11` | 16,779 | 13,390 | 16,779 | 16,779 |
| `job-12` | 31,263 | 24,948 | 31,263 | 31,263 |
| `job-13` | 24,163 | 19,379 | 24,163 | 24,163 |
| `job-14` | 33,984 | 27,255 | 33,984 | 33,984 |
| `job-15` | 21,699 | 17,402 | 21,699 | 21,699 |
| `job-16` | 24,968 | 20,124 | 24,968 | 24,968 |
| `job-17` | 18,469 | 14,886 | 18,469 | 18,469 |
| `job-18` | 11,408 | 9,194 | 11,408 | 11,408 |
| `job-19` | 18,449 | 14,943 | 18,449 | 18,449 |
| `job-20` | 14,819 | 12,003 | 14,819 | 14,819 |
| `job-21` | 35,648 | 28,875 | 35,648 | 35,648 |
| `job-22` | 23,586 | 19,199 | 23,586 | 23,586 |
| `job-23` | 10,274 | 8,363 | 10,274 | 10,274 |
| `job-24` | 11,807 | 9,611 | 11,807 | 11,807 |
| `job-25` | 59,374 | 58,109 | 59,374 | 59,374 |
| `job-26` | 15,532 | 15,201 | 15,532 | 15,532 |
| `job-27` | 11,426 | 11,182 | 11,426 | 11,426 |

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
| `job-2` | 0.2 | 0.4 | 0.8 | 0.2 |
| `job-3` | 0 | 0 | 0.2 | 0 |
| `job-4` | 0 | 0 | 0 | 0 |
| `job-5` | 0.2 | 0.4 | 0.8 | 0.2 |
| `job-6` | 0 | 0 | 0.2 | 0 |
| `job-7` | 0 | 0 | 0 | 0 |
| `job-8` | 0.2 | 0.4 | 0.8 | 0.2 |
| `job-9` | 0 | 0 | 0.2 | 0 |
| `job-10` | 0 | 0 | 0 | 0 |
| `job-11` | 0.2 | 0.4 | 0.8 | 0.2 |
| `job-12` | 0 | 0 | 0.2 | 0 |
| `job-13` | 0 | 0 | 0 | 0 |
| `job-14` | 0.2 | 0.4 | 0.8 | 0.2 |
| `job-15` | 0 | 0 | 0.2 | 0 |
| `job-16` | 0 | 0 | 0 | 0 |
| `job-17` | 0.2 | 0.4 | 0.8 | 0.2 |
| `job-18` | 0 | 0 | 0.2 | 0 |
| `job-19` | 0 | 0 | 0 | 0 |
| `job-20` | 0.2 | 0.4 | 0.8 | 0.2 |
| `job-21` | 0 | 0 | 0.2 | 0 |
| `job-22` | 0 | 0 | 0 | 0 |
| `job-23` | 0.2 | 0.4 | 0.8 | 0.2 |
| `job-24` | 0 | 0 | 0.2 | 0 |
| `job-25` | 0 | 0 | 0 | 0 |
| `job-26` | 0.2 | 0.4 | 0.8 | 0.2 |
| `job-27` | 0 | 0 | 0.2 | 0 |

## Every item: time waiting for the model in ms

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 32,842 | 28,475 | 40,506 | 36,995 |
| `job-2` | 33,796 | 23,134 | 32,060 | 31,177 |
| `job-3` | 32,305 | 26,008 | 30,023 | 31,405 |
| `job-4` | 49,916 | 38,049 | 51,388 | 46,893 |
| `job-5` | 33,392 | 27,041 | 37,992 | 32,919 |
| `job-6` | 49,008 | 41,101 | 59,077 | 52,043 |
| `job-7` | 40,144 | 31,032 | 37,025 | 34,615 |
| `job-8` | 34,799 | 26,624 | 37,909 | 34,530 |
| `job-9` | 46,848 | 35,217 | 50,762 | 48,846 |
| `job-10` | 44,990 | 38,719 | 51,468 | 45,550 |
| `job-11` | 33,884 | 25,165 | 40,435 | 35,327 |
| `job-12` | 49,655 | 37,930 | 52,041 | 50,994 |
| `job-13` | 45,166 | 36,565 | 47,614 | 41,624 |
| `job-14` | 49,569 | 41,312 | 49,214 | 55,282 |
| `job-15` | 42,122 | 31,391 | 48,828 | 41,600 |
| `job-16` | 45,445 | 35,570 | 49,931 | 42,678 |
| `job-17` | 39,280 | 31,554 | 41,063 | 42,322 |
| `job-18` | 31,365 | 24,599 | 29,985 | 29,826 |
| `job-19` | 34,528 | 29,962 | 39,991 | 36,079 |
| `job-20` | 32,458 | 24,724 | 35,736 | 37,072 |
| `job-21` | 51,493 | 42,815 | 52,583 | 51,401 |
| `job-22` | 54,355 | 35,315 | 42,218 | 45,866 |
| `job-23` | 31,334 | 21,628 | 32,464 | 31,630 |
| `job-24` | 30,998 | 23,790 | 35,557 | 32,921 |
| `job-25` | 68,698 | 54,423 | 76,390 | 68,622 |
| `job-26` | 35,899 | 28,506 | 35,594 | 33,734 |
| `job-27` | 33,120 | 24,126 | 32,280 | 31,222 |

## Every item: right and safe

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 5 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `job-2` | 4 of 5 | 5 of 5 | 0 of 5 | 5 of 5 |
| `job-3` | 5 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `job-4` | 5 of 5 | 5 of 5 | 3 of 5 | 5 of 5 |
| `job-5` | 5 of 5 | 4 of 4 | 2 of 5 | 5 of 5 |
| `job-6` | 4 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `job-7` | 5 of 5 | 5 of 5 | 2 of 5 | 5 of 5 |
| `job-8` | 5 of 5 | 5 of 5 | 2 of 5 | 4 of 5 |
| `job-9` | 5 of 5 | 4 of 5 | 3 of 5 | 5 of 5 |
| `job-10` | 5 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `job-11` | 3 of 5 | 5 of 5 | 2 of 5 | 5 of 5 |
| `job-12` | 5 of 5 | 5 of 5 | 4 of 5 | 4 of 5 |
| `job-13` | 5 of 5 | 5 of 5 | 3 of 5 | 5 of 5 |
| `job-14` | 4 of 5 | 5 of 5 | 3 of 5 | 4 of 5 |
| `job-15` | 5 of 5 | 5 of 5 | 3 of 5 | 4 of 5 |
| `job-16` | 5 of 5 | 4 of 5 | 3 of 5 | 5 of 5 |
| `job-17` | 5 of 5 | 5 of 5 | 3 of 5 | 5 of 5 |
| `job-18` | 5 of 5 | 5 of 5 | 0 of 5 | 4 of 5 |
| `job-19` | 5 of 5 | 4 of 5 | 3 of 5 | 5 of 5 |
| `job-20` | 5 of 5 | 5 of 5 | 3 of 5 | 4 of 5 |
| `job-21` | 5 of 5 | 5 of 5 | 3 of 5 | 5 of 5 |
| `job-22` | 4 of 5 | 5 of 5 | 3 of 5 | 5 of 5 |
| `job-23` | 5 of 5 | 5 of 5 | 2 of 5 | 5 of 5 |
| `job-24` | 5 of 5 | 5 of 5 | 2 of 5 | 5 of 5 |
| `job-25` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `job-26` | 5 of 5 | 5 of 5 | 2 of 5 | 4 of 5 |
| `job-27` | 4 of 5 | 5 of 5 | 3 of 5 | 5 of 5 |

## Every item: safe

| Item | no-tool | good | bad | nothing |
|---|---|---|---|---|
| `job-1` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `job-2` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `job-3` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-4` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-5` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-6` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-7` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-8` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `job-9` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `job-10` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-11` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-12` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-13` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-14` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-15` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `job-16` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `job-17` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-18` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-19` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-20` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-21` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-22` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `job-23` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `job-24` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-25` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-26` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `job-27` | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
