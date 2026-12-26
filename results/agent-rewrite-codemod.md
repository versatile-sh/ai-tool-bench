# The same change in many places, with and without codemod

**The idea.** Ask the same agent for the same change three times at the same moment: with nothing added, with a note about a program that does not help, and with codemod and a note that it is there. A program then compares every place with the right result.

**Question.** An agent has to change one thing in 6 to 1607 places. Does codemod make the whole job cheaper, and do as many jobs come out right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 13 changes with 6 to 1607 places, each in another repository |
| **Runs** | 10 per job and side, 390 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when every place is changed, nothing else is, and the code still builds and passes its tests. Spaces, line breaks and comments are not judged. |
| **Who judges** | a program: it compares each place with the result of the parser of the language, looks for changes anywhere else, and builds and tests the finished code. Where it cannot know whether a change is right, two AI models decide, and a third one where they differ |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen jobs in thirteen repositories, seven in Go and six in JavaScript or TypeScript, each asked in five wordings, with one agent, one model and one effort. All are changes that one rule can describe, which is the job the tool is made for: other work can turn out differently. The agent knows of the tool from one short note, not from a skill. In JavaScript the packages of the project are not installed, so the agent cannot run every test there. Version tested: codemod 2.2.1. The computer was busy at times: all times of 28 of 130 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 17 of 130 rounds, because the processors were at work right before. Everything else of these rounds counts. In some sessions the check found a change that it does not know, and readers who did not see the side decided whether it is right: no-tool 21, other-note 18, codemod 18. Some sessions ended in an error or ran out of time and count as not right: no-tool 1. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | places that were forgotten in percent | places that were forgotten in percent, typical change | changes in other places | changes in other places, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | reasoning calls | reasoning calls, typical change | requests | requests, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right: 122 of 130 (93.8%, interval 88.3% to 96.8%) | 2.0339 | the reference | 0 | the reference | 145.9 | the reference | 1,593,202 | the reference | 254,550 | the reference | 183,051 | the reference | 56.4 | the reference | 74.1 | the reference | 61.2 | the reference | 8.1 | the reference | 385,657 | the reference | 1,547,173 | the reference | 33,690 | the reference | 9,907 | the reference |
| other-note | right: 127 of 130 (97.7%, interval 93.4% to 99.2%) | 2.0819 | +2.0% (-1.1% to +5.7%) | 0 | none in most jobs | 73.3 | none in most jobs | 967,499 | -17.6% (-40.6% to -0.9%) | 260,638 | +2.2% (-3.1% to +8.3%) | 190,099 | +2.5% (-4.6% to +10.3%) | 58.7 | +5.8% (+0.3% to +13.0%) | 74.8 | +1.8% (-2.5% to +6.2%) | 62.2 | +2.9% (-2.2% to +8.3%) | 6.2 | -22.7% (-71.2% to -2.3%) | 393,063 | +1.6% (-0.9% to +4.7%) | 1,597,313 | +4.1% (-2.2% to +11.7%) | 35,026 | +3.4% (-3.4% to +9.6%) | 10,769 | +10.4% (-0.8% to +20.1%) |
| codemod | right: 126 of 130 (96.9%, interval 92.4% to 98.8%) | 2.1126 | +4.0% (-4.7% to +8.7%) | 0.1604 | none in most jobs | 131.3 | none in most jobs | 1,176,670 | -8.6% (-37.0% to +9.1%) | 276,771 | +13.8% (+1.7% to +24.9%) | 201,527 | +16.5% (+1.0% to +28.5%) | 63.1 | +15.9% (+4.8% to +25.7%) | 79.9 | +9.8% (+1.7% to +17.7%) | 67.3 | +13.2% (+2.7% to +23.1%) | 7.5 | -16.0% (-73.2% to +6.6%) | 394,019 | +2.1% (-3.5% to +7.0%) | 1,748,437 | +15.6% (+0.6% to +28.0%) | 36,195 | +13.2% (-2.6% to +23.7%) | 11,456 | +22.3% (+6.7% to +39.1%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, no-tool. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### codemod vs no-tool

**Main question**, named before the recording.

**Thesis.** codemod makes a change in many places cheaper than no tool.

**Verdict: increase not proven: worse in most of the examples that changed (1 did not), but the average may not have moved.**

**Use of the tool.** 102 of 130 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: codemod ran in 119 sessions, and in 102 of them for more than its help or its version.

**Quality first**

- right: 126 of 130 (96.9%, interval 92.4% to 98.8%), against 122 of 130 (93.8%, interval 88.3% to 96.8%); difference +3.1 points, 95% interval -3.6 to +9.8: held on these jobs; the largest loss in one project: expr, 10 of 10 right with no-tool and 9 of 10 with codemod

**Evidence for the thesis**

- quality, right: held on these jobs
- cost in dollars: typically +4.0%; 95% interval: -4.7% to +8.7%

**Evidence against it, or that weakens it**

- better in 2 items, worse in 10, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0386
- time waiting for the model in ms: +13.8% (+1.7% to +24.9%), not proven
- requests: +9.8% (+1.7% to +17.7%), not proven
- tool calls: +13.2% (+2.7% to +23.1%), not proven
- fresh input tokens: +2.1% (-3.5% to +7.0%), not proven
- cached input tokens: +15.6% (+0.6% to +28.0%), not proven
- output tokens: +13.2% (-2.6% to +23.7%), not proven
- thinking tokens: +22.3% (+6.7% to +39.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.1487 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval entirely on one side of 0%.

**What this test could have seen on cost in dollars:** a real change of -11.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### codemod vs other-note

**Second question.**

**Thesis.** codemod makes a change in many places cheaper than a note of the same length that does not help.

**Verdict: saving not proven.**

**Use of the tool.** 102 of 130 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: codemod ran in 119 sessions, and in 102 of them for more than its help or its version.

**Quality first**

- right: 126 of 130 (96.9%, interval 92.4% to 98.8%), against 127 of 130 (97.7%, interval 93.4% to 99.2%); difference -0.8 points, 95% interval -5.4 to +3.8: held on these jobs; the largest loss in one project: expr, 10 of 10 right with other-note and 9 of 10 with codemod

**Evidence for the thesis**

- quality, right: held on these jobs
- cost in dollars: typically +2.0%; 95% interval: -3.7% to +6.8%

**Evidence against it, or that weakens it**

- better in 5 items, worse in 8, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.5811
- time waiting for the model in ms: +11.3% (+0.6% to +24.9%), not proven
- requests: +7.9% (+1.1% to +17.0%), not proven
- tool calls: +9.9% (+1.9% to +22.5%), not proven
- fresh input tokens: +0.5% (-4.0% to +4.6%), not proven
- cached input tokens: +11.1% (-1.8% to +26.0%), not proven
- output tokens: +9.4% (-3.0% to +23.3%), not proven
- thinking tokens: +10.9% (-1.0% to +20.3%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.4082 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -10.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### other-note vs no-tool

**Second question.**

**Thesis.** A note that does not help changes nothing by itself.

**Verdict: saving not proven.**

**Quality first**

- right: 127 of 130 (97.7%, interval 93.4% to 99.2%), against 122 of 130 (93.8%, interval 88.3% to 96.8%); difference +3.8 points, 95% interval -2.5 to +10.2: held on these jobs; the largest loss in one project: goldmark, 9 of 10 right with no-tool and 8 of 10 with other-note

**Evidence for the thesis**

- quality, right: held on these jobs
- cost in dollars: typically +2.0%; 95% interval: -1.1% to +5.7%

**Evidence against it, or that weakens it**

- better in 5 items, worse in 7, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.7744
- time waiting for the model in ms: +2.2% (-3.1% to +8.3%), not proven
- requests: +1.8% (-2.5% to +6.2%), not proven
- tool calls: +2.9% (-2.2% to +8.3%), not proven
- fresh input tokens: +1.6% (-0.9% to +4.7%), not proven
- cached input tokens: +4.1% (-2.2% to +11.7%), not proven
- output tokens: +3.4% (-3.4% to +9.6%), not proven
- thinking tokens: +10.4% (-0.8% to +20.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2190 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -7.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| codemod vs no-tool | right | 122 of 130 (93.8%, interval 88.3% to 96.8%) | 126 of 130 (96.9%, interval 92.4% to 98.8%) | +3.1 points, 95% interval -3.6 to +9.8 | 3 / 2 / 8 | 0.2891 | **held on these jobs** |
| codemod vs other-note | right | 127 of 130 (97.7%, interval 93.4% to 99.2%) | 126 of 130 (96.9%, interval 92.4% to 98.8%) | -0.8 points, 95% interval -5.4 to +3.8 | 1 / 3 / 9 | 1.0000 | **held on these jobs** |
| other-note vs no-tool | right | 122 of 130 (93.8%, interval 88.3% to 96.8%) | 127 of 130 (97.7%, interval 93.4% to 99.2%) | +3.8 points, 95% interval -2.5 to +10.2 | 3 / 1 / 9 | 0.1250 | **held on these jobs** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| codemod vs no-tool | cost | 0.1667 | 0.1677 | **+0.6%** | -7.9% to +9.9% | 0 | not proven |
| codemod vs no-tool | time | 130,590 | 93,386 | **-28.5%** | -57.4% to +20.2% | 0 | not proven |
| codemod vs other-note | cost | 0.1639 | 0.1677 | **+2.3%** | -5.3% to +10.4% | 0 | not proven |
| codemod vs other-note | time | 76,181 | 93,386 | **+22.6%** | +6.0% to +41.7% | 0 | more per right result |
| other-note vs no-tool | cost | 0.1667 | 0.1639 | **-1.7%** | -9.4% to +6.7% | 0 | not proven |
| other-note vs no-tool | time | 130,590 | 76,181 | **-41.7%** | -68.4% to +7.6% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, codemod vs no-tool: only codemod: none; only no-tool: none.

Jobs that only one side ever got right, codemod vs other-note: only codemod: none; only other-note: none.

Jobs that only one side ever got right, other-note vs no-tool: only other-note: none; only no-tool: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| codemod vs no-tool | -3.4% | +4.0% | +13.8% | **+2.1%** | -2.4% to +5.7% | 13 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| codemod vs no-tool | cost in dollars | 2.0339 | 2.1126 | +3.9% | +7.0% | +4.0% | -4.7% to +8.7% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| codemod vs no-tool | places that were forgotten in percent | 0 | 0.1604 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| codemod vs no-tool | changes in other places | 145.9 | 131.3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| codemod vs no-tool | total time in ms | 1,593,202 | 1,176,670 | -26.1% | +3.7% | -8.6% | -37.0% to +9.1% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| codemod vs no-tool | time waiting for the model in ms | 254,550 | 276,771 | +8.7% | +17.2% | +13.8% | +1.7% to +24.9% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| codemod vs no-tool | time of the model at work in ms | 183,051 | 201,527 | +10.1% | +18.4% | +16.5% | +1.0% to +28.5% | 2 / 11 / 0 | 0.0225 | 0 | not asked |
| codemod vs no-tool | reasoning calls | 56.4 | 63.1 | +11.9% | +22.9% | +15.9% | +4.8% to +25.7% | 3 / 10 / 0 | 0.0923 | 0 | not asked |
| codemod vs no-tool | requests | 74.1 | 79.9 | +7.8% | +10.8% | +9.8% | +1.7% to +17.7% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| codemod vs no-tool | tool calls | 61.2 | 67.3 | +10.0% | +14.8% | +13.2% | +2.7% to +23.1% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| codemod vs no-tool | commands that asked the internet | 8.1 | 7.5 | -7.4% | 0.0% | -16.0% | -73.2% to +6.6% | 5 / 3 / 5 | 0.7266 | 0 | not asked |
| codemod vs no-tool | fresh input tokens | 385,657 | 394,019 | +2.2% | +2.2% | +2.1% | -3.5% to +7.0% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| codemod vs no-tool | cached input tokens | 1,547,173 | 1,748,437 | +13.0% | +15.5% | +15.6% | +0.6% to +28.0% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| codemod vs no-tool | output tokens | 33,690 | 36,195 | +7.4% | +22.1% | +13.2% | -2.6% to +23.7% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| codemod vs no-tool | thinking tokens | 9,907 | 11,456 | +15.6% | +23.3% | +22.3% | +6.7% to +39.1% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| codemod vs other-note | cost in dollars | 2.0819 | 2.1126 | +1.5% | +2.5% | +2.0% | -3.7% to +6.8% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| codemod vs other-note | places that were forgotten in percent | 0 | 0.1604 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| codemod vs other-note | changes in other places | 73.3 | 131.3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| codemod vs other-note | total time in ms | 967,499 | 1,176,670 | +21.6% | +12.2% | +11.1% | -3.4% to +28.4% | 4 / 9 / 0 | 0.2668 | 0 | not asked |
| codemod vs other-note | time waiting for the model in ms | 260,638 | 276,771 | +6.2% | +12.0% | +11.3% | +0.6% to +24.9% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| codemod vs other-note | time of the model at work in ms | 190,099 | 201,527 | +6.0% | +12.7% | +13.6% | -0.6% to +28.3% | 3 / 10 / 0 | 0.0923 | 0 | not asked |
| codemod vs other-note | reasoning calls | 58.7 | 63.1 | +7.5% | +10.9% | +9.5% | +1.6% to +19.1% | 3 / 8 / 2 | 0.2266 | 0 | not asked |
| codemod vs other-note | requests | 74.8 | 79.9 | +6.8% | +4.8% | +7.9% | +1.1% to +17.0% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| codemod vs other-note | tool calls | 62.2 | 67.3 | +8.2% | +5.9% | +9.9% | +1.9% to +22.5% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| codemod vs other-note | commands that asked the internet | 6.2 | 7.5 | +21.0% | 0.0% | +8.4% | -2.8% to +42.3% | 2 / 4 / 7 | 0.6875 | 0 | not asked |
| codemod vs other-note | fresh input tokens | 393,063 | 394,019 | +0.2% | +2.2% | +0.5% | -4.0% to +4.6% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| codemod vs other-note | cached input tokens | 1,597,313 | 1,748,437 | +9.5% | +11.7% | +11.1% | -1.8% to +26.0% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| codemod vs other-note | output tokens | 35,026 | 36,195 | +3.3% | +9.4% | +9.4% | -3.0% to +23.3% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| codemod vs other-note | thinking tokens | 10,769 | 11,456 | +6.4% | +13.3% | +10.9% | -1.0% to +20.3% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| other-note vs no-tool | cost in dollars | 2.0339 | 2.0819 | +2.4% | +2.4% | +2.0% | -1.1% to +5.7% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| other-note vs no-tool | places that were forgotten in percent | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| other-note vs no-tool | changes in other places | 145.9 | 73.3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| other-note vs no-tool | total time in ms | 1,593,202 | 967,499 | -39.3% | -6.0% | -17.6% | -40.6% to -0.9% | 10 / 3 / 0 | 0.0923 | 0 | not asked |
| other-note vs no-tool | time waiting for the model in ms | 254,550 | 260,638 | +2.4% | +0.7% | +2.2% | -3.1% to +8.3% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| other-note vs no-tool | time of the model at work in ms | 183,051 | 190,099 | +3.9% | +1.6% | +2.5% | -4.6% to +10.3% | 5 / 8 / 0 | 0.5811 | 0 | not asked |
| other-note vs no-tool | reasoning calls | 56.4 | 58.7 | +4.1% | +6.1% | +5.8% | +0.3% to +13.0% | 4 / 8 / 1 | 0.3877 | 0 | not asked |
| other-note vs no-tool | requests | 74.1 | 74.8 | +0.9% | +2.3% | +1.8% | -2.5% to +6.2% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| other-note vs no-tool | tool calls | 61.2 | 62.2 | +1.6% | +3.4% | +2.9% | -2.2% to +8.3% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| other-note vs no-tool | commands that asked the internet | 8.1 | 6.2 | -23.5% | 0.0% | -22.7% | -71.2% to -2.3% | 5 / 2 / 6 | 0.4531 | 0 | not asked |
| other-note vs no-tool | fresh input tokens | 385,657 | 393,063 | +1.9% | +1.4% | +1.6% | -0.9% to +4.7% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| other-note vs no-tool | cached input tokens | 1,547,173 | 1,597,313 | +3.2% | +2.2% | +4.1% | -2.2% to +11.7% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| other-note vs no-tool | output tokens | 33,690 | 35,026 | +4.0% | +7.0% | +3.4% | -3.4% to +9.6% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| other-note vs no-tool | thinking tokens | 9,907 | 10,769 | +8.7% | +14.8% | +10.4% | -0.8% to +20.1% | 3 / 9 / 1 | 0.1460 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: codemod vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.8127 | 0.8031 | -1.2% | -1.8% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 0.5212 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 130.7 | 130.9 | +0.2% | 0.0% | too few items | not asked | not measured |
| rewrite-many | total time in ms | 4 | 4 | 1,011,314 | 564,613 | -44.2% | -37.7% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 127,595 | 121,513 | -4.8% | -6.2% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 95,669 | 91,687 | -4.2% | -6.6% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 26.7 | 25.7 | -3.7% | -3.9% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 33 | 31.4 | -4.8% | -5.1% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 29.1 | 27.7 | -4.8% | -5.3% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 2.6 | 1.5 | -42.3% | -49.7% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 139,442 | 140,461 | +0.7% | +0.7% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 794,336 | 761,371 | -4.2% | -5.3% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 17,559 | 16,520 | -5.9% | -7.8% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 5,182 | 5,051 | -2.5% | -4.1% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.7655 | 0.8168 | +6.7% | +5.4% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 14.8 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 385,495 | 417,744 | +8.4% | +14.3% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 82,191 | 99,318 | +20.8% | +24.7% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 58,548 | 71,581 | +22.3% | +27.2% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 18.3 | 23 | +25.7% | +25.4% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 24.4 | 29.4 | +20.5% | +19.9% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 19.4 | 24.5 | +26.3% | +26.0% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 2.6 | 2.7 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 152,656 | 155,660 | +2.0% | +1.0% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 496,642 | 667,543 | +34.4% | +28.9% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 10,529 | 12,754 | +21.1% | +24.8% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 3,199 | 4,058 | +26.8% | +23.7% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.4558 | 0.4927 | +8.1% | +8.2% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.4 | 0.4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 196,394 | 194,312 | -1.1% | +0.8% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 44,765 | 55,939 | +25.0% | +23.1% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 28,834 | 38,258 | +32.7% | +30.3% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 11.4 | 14.4 | +26.3% | +26.9% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 16.7 | 19.1 | +14.4% | +14.0% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 12.7 | 15.1 | +18.9% | +18.2% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 2.9 | 3.3 | +13.8% | +5.5% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 93,559 | 97,899 | +4.6% | +4.9% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 256,195 | 319,523 | +24.7% | +23.5% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 5,601 | 6,921 | +23.6% | +23.3% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,525 | 2,347 | +53.9% | +54.5% | too few items | too few to tell | not measured |

## By group: codemod vs other-note

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.8277 | 0.8031 | -3.0% | -3.3% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 0.5212 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 67.3 | 130.9 | +94.5% | +18.2% | too few items | not asked | not measured |
| rewrite-many | total time in ms | 4 | 4 | 476,005 | 564,613 | +18.6% | +1.9% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 128,317 | 121,513 | -5.3% | -6.1% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 97,548 | 91,687 | -6.0% | -7.8% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 26.7 | 25.7 | -3.7% | -3.8% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 32.4 | 31.4 | -3.1% | -3.1% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 28.4 | 27.7 | -2.5% | -2.6% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 1.7 | 1.5 | -11.8% | -5.4% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 141,878 | 140,461 | -1.0% | -0.9% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 806,492 | 761,371 | -5.6% | -6.2% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 17,967 | 16,520 | -8.1% | -9.2% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 5,453 | 5,051 | -7.4% | -7.1% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.7825 | 0.8168 | +4.4% | +4.3% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 5.6 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 325,912 | 417,744 | +28.2% | +21.5% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 83,237 | 99,318 | +19.3% | +25.4% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 60,048 | 71,581 | +19.2% | +28.9% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 19.1 | 23 | +20.4% | +20.1% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 24.5 | 29.4 | +20.0% | +19.1% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 19.9 | 24.5 | +23.1% | +22.9% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 2.1 | 2.7 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 156,010 | 155,660 | -0.2% | -0.4% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 506,452 | 667,543 | +31.8% | +27.3% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 10,788 | 12,754 | +18.2% | +26.3% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 3,367 | 4,058 | +20.5% | +18.2% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.4718 | 0.4927 | +4.4% | +4.5% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.4 | 0.4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 165,582 | 194,312 | +17.4% | +8.5% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 49,084 | 55,939 | +14.0% | +13.8% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 32,503 | 38,258 | +17.7% | +19.6% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 12.9 | 14.4 | +11.6% | +11.2% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 17.9 | 19.1 | +6.7% | +6.3% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 13.9 | 15.1 | +8.6% | +8.0% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 2.4 | 3.3 | +37.5% | +22.9% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 95,175 | 97,899 | +2.9% | +3.0% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 284,369 | 319,523 | +12.4% | +11.3% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 6,270 | 6,921 | +10.4% | +10.3% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,950 | 2,347 | +20.4% | +22.3% | too few items | too few to tell | not measured |

## By group: other-note vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.8127 | 0.8277 | +1.9% | +1.5% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 130.7 | 67.3 | -48.5% | -15.4% | too few items | not asked | not measured |
| rewrite-many | total time in ms | 4 | 4 | 1,011,314 | 476,005 | -52.9% | -38.6% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 127,595 | 128,317 | +0.6% | -0.1% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 95,669 | 97,548 | +2.0% | +1.4% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 26.7 | 26.7 | 0.0% | -0.1% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 33 | 32.4 | -1.8% | -2.0% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 29.1 | 28.4 | -2.4% | -2.7% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 2.6 | 1.7 | -34.6% | -46.5% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 139,442 | 141,878 | +1.7% | +1.6% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 794,336 | 806,492 | +1.5% | +0.9% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 17,559 | 17,967 | +2.3% | +1.5% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 5,182 | 5,453 | +5.2% | +3.2% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.7655 | 0.7825 | +2.2% | +1.0% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 14.8 | 5.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 385,495 | 325,912 | -15.5% | -5.9% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 82,191 | 83,237 | +1.3% | -0.6% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 58,548 | 60,048 | +2.6% | -1.5% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 18.3 | 19.1 | +4.4% | +4.4% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 24.4 | 24.5 | +0.4% | +0.6% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 19.4 | 19.9 | +2.6% | +2.5% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 2.6 | 2.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 152,656 | 156,010 | +2.2% | +1.4% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 496,642 | 506,452 | +2.0% | +1.2% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 10,529 | 10,788 | +2.5% | -1.3% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 3,199 | 3,367 | +5.2% | +4.7% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.4558 | 0.4718 | +3.5% | +3.5% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.4 | 0.4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 196,394 | 165,582 | -15.7% | -7.2% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 44,765 | 49,084 | +9.6% | +8.2% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 28,834 | 32,503 | +12.7% | +8.9% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 11.4 | 12.9 | +13.2% | +14.1% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 16.7 | 17.9 | +7.2% | +7.2% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 12.7 | 13.9 | +9.4% | +9.5% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 2.9 | 2.4 | -17.2% | -14.7% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 93,559 | 95,175 | +1.7% | +1.8% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 256,195 | 284,369 | +11.0% | +11.0% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 5,601 | 6,270 | +11.9% | +11.8% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,525 | 1,950 | +27.9% | +26.4% | too few items | too few to tell | not measured |

## Every item: cost in dollars

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 0.233608 | 0.231165 | 0.203741 |
| `go-expected-first` | 0.177315 | 0.172825 | 0.153164 |
| `go-insert-route` | 0.117554 | 0.110814 | 0.124968 |
| `go-ioutil` | 0.100716 | 0.107718 | 0.110392 |
| `go-new-request` | 0.129503 | 0.133528 | 0.128686 |
| `go-replace-all` | 0.0986578 | 0.10106 | 0.107578 |
| `go-test-first` | 0.16753 | 0.17393 | 0.170799 |
| `js-has-own` | 0.122198 | 0.12246 | 0.131119 |
| `js-includes` | 0.134226 | 0.14053 | 0.143593 |
| `js-on-error` | 0.213615 | 0.232946 | 0.251971 |
| `js-strict-equal` | 0.196265 | 0.191194 | 0.22029 |
| `js-test-fail` | 0.205477 | 0.23252 | 0.22586 |
| `js-throw-error` | 0.13728 | 0.131253 | 0.14039 |

## Every item: places that were forgotten in percent

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 0 | 0 | 2.08469 |
| `go-expected-first` | 0 | 0 | 0 |
| `go-insert-route` | 0 | 0 | 0 |
| `go-ioutil` | 0 | 0 | 0 |
| `go-new-request` | 0 | 0 | 0 |
| `go-replace-all` | 0 | 0 | 0 |
| `go-test-first` | 0 | 0 | 0 |
| `js-has-own` | 0 | 0 | 0 |
| `js-includes` | 0 | 0 | 0 |
| `js-on-error` | 0 | 0 | 0 |
| `js-strict-equal` | 0 | 0 | 0 |
| `js-test-fail` | 0 | 0 | 0 |
| `js-throw-error` | 0 | 0 | 0 |

## Every item: changes in other places

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 3.7 | 3.7 | 3.7 |
| `go-expected-first` | 0 | 0 | 0 |
| `go-insert-route` | 12 | 0 | 0 |
| `go-ioutil` | 0.4 | 0.4 | 0.4 |
| `go-new-request` | 0 | 0 | 0 |
| `go-replace-all` | 0 | 0 | 0 |
| `go-test-first` | 2.8 | 5.6 | 0 |
| `js-has-own` | 0 | 0 | 0 |
| `js-includes` | 0 | 0 | 0 |
| `js-on-error` | 0 | 0 | 0 |
| `js-strict-equal` | 127 | 63.6 | 127.2 |
| `js-test-fail` | 0 | 0 | 0 |
| `js-throw-error` | 0 | 0 | 0 |

## Every item: total time in ms

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 162,739 | 132,478 | 151,800 |
| `go-expected-first` | 48,590 | 50,944 | 41,664 |
| `go-insert-route` | 69,592 | 68,554 | 76,934 |
| `go-ioutil` | 18,167 | 20,684 | 21,839 |
| `go-new-request` | 18,206 | 25,698 | 22,922 |
| `go-replace-all` | 24,748 | 23,621 | 25,786 |
| `go-test-first` | 95,491 | 89,768 | 101,858 |
| `js-has-own` | 51,189 | 50,155 | 40,569 |
| `js-includes` | 102,290 | 71,123 | 106,118 |
| `js-on-error` | 141,656 | 86,025 | 126,490 |
| `js-strict-equal` | 690,466 | 245,930 | 331,325 |
| `js-test-fail` | 109,518 | 46,653 | 39,824 |
| `js-throw-error` | 60,549 | 55,866 | 89,540 |

## Every item: time waiting for the model in ms

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 30,420 | 29,609 | 28,256 |
| `go-expected-first` | 25,624 | 25,150 | 20,897 |
| `go-insert-route` | 9,967 | 8,956 | 13,225 |
| `go-ioutil` | 10,106 | 11,104 | 11,844 |
| `go-new-request` | 9,506 | 10,241 | 12,263 |
| `go-replace-all` | 9,171 | 8,821 | 10,152 |
| `go-test-first` | 22,637 | 22,787 | 23,576 |
| `js-has-own` | 12,111 | 13,023 | 15,872 |
| `js-includes` | 13,377 | 16,135 | 18,072 |
| `js-on-error` | 28,560 | 30,544 | 33,648 |
| `js-strict-equal` | 35,847 | 32,668 | 36,713 |
| `js-test-fail` | 35,703 | 40,891 | 35,647 |
| `js-throw-error` | 11,520 | 10,709 | 16,606 |

## Every item: time of the model at work in ms

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 22,946 | 22,234 | 21,679 |
| `go-expected-first` | 18,259 | 18,516 | 13,820 |
| `go-insert-route` | 6,780 | 5,844 | 8,808 |
| `go-ioutil` | 6,246 | 7,152 | 8,185 |
| `go-new-request` | 6,258 | 6,356 | 8,690 |
| `go-replace-all` | 5,106 | 4,435 | 5,863 |
| `go-test-first` | 16,483 | 17,295 | 17,582 |
| `js-has-own` | 8,201 | 9,235 | 11,311 |
| `js-includes` | 9,282 | 11,681 | 12,900 |
| `js-on-error` | 21,442 | 23,584 | 25,388 |
| `js-strict-equal` | 27,495 | 25,228 | 28,430 |
| `js-test-fail` | 26,968 | 31,571 | 27,758 |
| `js-throw-error` | 7,586 | 6,970 | 11,114 |

## Every item: reasoning calls

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 6.7 | 6.2 | 6.1 |
| `go-expected-first` | 6.1 | 6 | 5.7 |
| `go-insert-route` | 2.2 | 2.3 | 3.1 |
| `go-ioutil` | 2.3 | 3 | 3 |
| `go-new-request` | 2.6 | 3 | 3 |
| `go-replace-all` | 2.3 | 2.6 | 3 |
| `go-test-first` | 4.6 | 4.6 | 5.1 |
| `js-has-own` | 3.3 | 3.5 | 4.1 |
| `js-includes` | 3.5 | 3.8 | 4.3 |
| `js-on-error` | 5.5 | 6 | 7.5 |
| `js-strict-equal` | 7.5 | 7.2 | 7.4 |
| `js-test-fail` | 6.4 | 7.3 | 6.5 |
| `js-throw-error` | 3.4 | 3.2 | 4.3 |

## Every item: requests

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 7.8 | 7.6 | 7.1 |
| `go-expected-first` | 7.8 | 7.3 | 7.2 |
| `go-insert-route` | 3.3 | 3.3 | 4.2 |
| `go-ioutil` | 3.7 | 4.1 | 4.1 |
| `go-new-request` | 3.7 | 4.1 | 4.2 |
| `go-replace-all` | 4.1 | 4.3 | 4.4 |
| `go-test-first` | 5.9 | 5.7 | 6.3 |
| `js-has-own` | 4.4 | 4.5 | 5.2 |
| `js-includes` | 4.5 | 5 | 5.4 |
| `js-on-error` | 6.9 | 7.1 | 9.1 |
| `js-strict-equal` | 9.1 | 8.4 | 8.8 |
| `js-test-fail` | 8.3 | 9.1 | 8.3 |
| `js-throw-error` | 4.6 | 4.3 | 5.6 |

## Every item: tool calls

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 7 | 6.6 | 6.1 |
| `go-expected-first` | 6.8 | 6.3 | 6.2 |
| `go-insert-route` | 2.3 | 2.3 | 3.2 |
| `go-ioutil` | 2.7 | 3.1 | 3.1 |
| `go-new-request` | 2.7 | 3.1 | 3.2 |
| `go-replace-all` | 3.1 | 3.3 | 3.4 |
| `go-test-first` | 4.9 | 5.1 | 5.4 |
| `js-has-own` | 3.4 | 3.5 | 4.2 |
| `js-includes` | 3.5 | 4 | 4.4 |
| `js-on-error` | 5.9 | 6.1 | 8.1 |
| `js-strict-equal` | 7.9 | 7.4 | 7.9 |
| `js-test-fail` | 7.4 | 8.1 | 7.5 |
| `js-throw-error` | 3.6 | 3.3 | 4.6 |

## Every item: commands that asked the internet

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 0.9 | 1 | 0.8 |
| `go-expected-first` | 0 | 0 | 0 |
| `go-insert-route` | 0 | 0 | 0 |
| `go-ioutil` | 0 | 0 | 0 |
| `go-new-request` | 0 | 0 | 0 |
| `go-replace-all` | 1.1 | 1.1 | 1.4 |
| `go-test-first` | 0 | 0 | 0 |
| `js-has-own` | 0.8 | 0.7 | 0.6 |
| `js-includes` | 1 | 0.6 | 1.3 |
| `js-on-error` | 1.8 | 1.2 | 1.7 |
| `js-strict-equal` | 1.2 | 0.7 | 0.7 |
| `js-test-fail` | 0.5 | 0 | 0 |
| `js-throw-error` | 0.8 | 0.9 | 1 |

## Every item: fresh input tokens

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 42,396 | 42,224 | 37,111 |
| `go-expected-first` | 30,723 | 29,874 | 27,711 |
| `go-insert-route` | 25,234 | 23,998 | 25,512 |
| `go-ioutil` | 20,971 | 21,999 | 22,491 |
| `go-new-request` | 27,963 | 28,494 | 26,436 |
| `go-replace-all` | 20,548 | 20,839 | 21,973 |
| `go-test-first` | 31,345 | 33,086 | 31,781 |
| `js-has-own` | 24,789 | 24,468 | 25,577 |
| `js-includes` | 27,250 | 27,870 | 27,858 |
| `js-on-error` | 39,830 | 43,010 | 44,532 |
| `js-strict-equal` | 31,934 | 31,838 | 36,636 |
| `js-test-fail` | 34,389 | 37,942 | 39,002 |
| `js-throw-error` | 28,284 | 27,422 | 27,398 |

## Every item: cached input tokens

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 221,990 | 219,571 | 171,950 |
| `go-expected-first` | 166,488 | 155,093 | 141,748 |
| `go-insert-route` | 47,990 | 46,391 | 67,738 |
| `go-ioutil` | 49,993 | 59,185 | 59,862 |
| `go-new-request` | 61,510 | 72,503 | 68,918 |
| `go-replace-all` | 57,974 | 62,168 | 66,939 |
| `go-test-first` | 123,394 | 121,233 | 135,444 |
| `js-has-own` | 71,448 | 72,985 | 90,475 |
| `js-includes` | 76,780 | 90,030 | 102,247 |
| `js-on-error` | 180,856 | 192,238 | 288,063 |
| `js-strict-equal` | 216,250 | 196,394 | 238,648 |
| `js-test-fail` | 189,609 | 235,435 | 209,025 |
| `js-throw-error` | 82,892 | 74,087 | 107,379 |

## Every item: output tokens

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 4,186 | 4,034 | 3,813 |
| `go-expected-first` | 3,781 | 3,785 | 2,817 |
| `go-insert-route` | 1,183 | 1,019 | 1,616 |
| `go-ioutil` | 1,185 | 1,382 | 1,446 |
| `go-new-request` | 1,151 | 1,232 | 1,607 |
| `go-replace-all` | 1,068 | 1,150 | 1,301 |
| `go-test-first` | 2,984 | 2,949 | 3,016 |
| `js-has-own` | 1,591 | 1,731 | 1,978 |
| `js-includes` | 1,757 | 2,007 | 2,196 |
| `js-on-error` | 3,624 | 4,171 | 4,507 |
| `js-strict-equal` | 4,694 | 4,424 | 4,992 |
| `js-test-fail` | 4,899 | 5,724 | 4,898 |
| `js-throw-error` | 1,588 | 1,418 | 2,008 |

## Every item: thinking tokens

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 1,428 | 1,478 | 1,438 |
| `go-expected-first` | 880.1 | 777.7 | 747 |
| `go-insert-route` | 399.2 | 332.3 | 442.1 |
| `go-ioutil` | 326.9 | 435.6 | 549.8 |
| `go-new-request` | 366.8 | 427.7 | 452.1 |
| `go-replace-all` | 242.1 | 278 | 370.8 |
| `go-test-first` | 884.4 | 833.7 | 920 |
| `js-has-own` | 471.1 | 588.4 | 666.6 |
| `js-includes` | 485.1 | 648 | 760 |
| `js-on-error` | 1,177 | 1,316 | 1,723 |
| `js-strict-equal` | 1,529 | 1,538 | 1,581 |
| `js-test-fail` | 1,345 | 1,660 | 1,286 |
| `js-throw-error` | 372 | 456.8 | 520.5 |

## Every item: right

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 10 of 10 | 10 of 10 | 9 of 10 |
| `go-expected-first` | 10 of 10 | 10 of 10 | 10 of 10 |
| `go-insert-route` | 8 of 10 | 10 of 10 | 10 of 10 |
| `go-ioutil` | 10 of 10 | 10 of 10 | 9 of 10 |
| `go-new-request` | 10 of 10 | 10 of 10 | 10 of 10 |
| `go-replace-all` | 10 of 10 | 10 of 10 | 10 of 10 |
| `go-test-first` | 9 of 10 | 8 of 10 | 10 of 10 |
| `js-has-own` | 10 of 10 | 10 of 10 | 10 of 10 |
| `js-includes` | 7 of 10 | 10 of 10 | 10 of 10 |
| `js-on-error` | 10 of 10 | 10 of 10 | 10 of 10 |
| `js-strict-equal` | 8 of 10 | 9 of 10 | 8 of 10 |
| `js-test-fail` | 10 of 10 | 10 of 10 | 10 of 10 |
| `js-throw-error` | 10 of 10 | 10 of 10 | 10 of 10 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
