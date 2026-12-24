# The same change in many places, with and without codemod

**The idea.** Ask the same agent for the same change three times at the same moment: with nothing added, with a note about a program that does not help, and with codemod and a note that it is there. A program then compares every place with the right result.

**Question.** An agent has to change one thing in 6 to 1607 places. Does codemod make the whole job cheaper, and do as many jobs come out right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 13 changes with 6 to 1607 places, each in another repository |
| **Runs** | 4 per job and side, 156 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when every place is changed, nothing else is, and the code still builds and passes its tests. Spaces, line breaks and comments are not judged. |
| **Who judges** | a program: it compares each place with the result of the parser of the language, looks for changes anywhere else, and builds and tests the finished code. Where it cannot know whether a change is right, two AI models decide, and a third one where they differ |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen jobs in thirteen repositories, seven in Go and six in JavaScript or TypeScript, each asked in five wordings, with one agent, one model and one effort. All are changes that one rule can describe, which is the job the tool is made for: other work can turn out differently. The agent knows of the tool from one short note, not from a skill. In JavaScript the packages of the project are not installed, so the agent cannot run every test there. Version tested: codemod 2.2.1. In some sessions the check found a change that it does not know, and readers who did not see the side decided whether it is right: no-tool 12, other-note 8, codemod 7. Some sessions ended in an error or ran out of time and count as not right: no-tool 1. |
| **Provisional** | first part, 52 of 130 pairs |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | places that were forgotten in percent | places that were forgotten in percent, typical change | changes in other places | changes in other places, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | reasoning calls | reasoning calls, typical change | requests | requests, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right: 46 of 52 (88.5%, interval 77.0% to 94.6%) | 1.9978 | the reference | 0 | the reference | 181.5 | the reference | 1,535,904 | the reference | 245,058 | the reference | 174,144 | the reference | 56 | the reference | 74.5 | the reference | 61.25 | the reference | 8 | the reference | 380,629 | the reference | 1,529,282 | the reference | 32,270 | the reference | 9,265 | the reference |
| other-note | right: 49 of 52 (94.2%, interval 84.4% to 98.0%) | 2.0507 | +1.9% (-2.4% to +5.8%) | 0 | none in most jobs | 170 | none in most jobs | 886,773 | -19.2% (-43.6% to -2.1%) | 247,602 | -0.3% (-7.2% to +7.4%) | 180,560 | +1.8% (-6.0% to +11.2%) | 56 | +1.5% (-7.7% to +10.9%) | 71.75 | -3.4% (-12.5% to +4.7%) | 59.25 | -3.2% (-14.5% to +6.2%) | 6 | -24.0% (-62.8% to +3.5%) | 392,069 | +2.4% (-1.0% to +7.2%) | 1,550,167 | -1.5% (-14.6% to +9.6%) | 32,774 | -0.3% (-7.7% to +7.9%) | 10,030 | +5.3% (-8.2% to +16.1%) |
| codemod | right: 49 of 52 (94.2%, interval 84.4% to 98.0%) | 2.0607 | +3.8% (-7.1% to +9.3%) | 5.2117 | none in most jobs | 162.75 | none in most jobs | 1,247,456 | -7.2% (-27.4% to +12.9%) | 261,794 | +12.5% (-3.8% to +24.9%) | 189,293 | +17.0% (-3.6% to +32.2%) | 61 | +14.7% (+1.2% to +29.2%) | 77.75 | +6.9% (-3.6% to +17.0%) | 65 | +9.8% (-3.0% to +22.4%) | 7.25 | -17.8% (-54.4% to +13.5%) | 388,729 | +2.3% (-3.3% to +7.1%) | 1,642,844 | +11.7% (-6.9% to +27.5%) | 34,176 | +12.6% (-5.8% to +26.7%) | 10,564 | +21.5% (+5.3% to +37.2%) |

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

### codemod vs no-tool

**Main question**, named before the recording.

**Thesis.** codemod makes a change in many places cheaper than no tool.

**Verdict: increase not proven: worse in most of the examples that changed (1 did not), but the average may not have moved.**

**Quality first**

- right: 49 of 52 (94.2%, interval 84.4% to 98.0%), against 46 of 52 (88.5%, interval 77.0% to 94.6%); difference +5.8 points, 95% interval -5.2 to +16.7: not proven; the largest loss in one project: expr, 4 of 4 right with no-tool and 3 of 4 with codemod

**Evidence for the thesis**

- cost in dollars: typically +3.8%; 95% interval: -7.1% to +9.3%

**Evidence against it, or that weakens it**

- quality, right: not proven
- better in 2 items, worse in 10, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0386
- time waiting for the model in ms: +12.5% (-3.8% to +24.9%), not proven
- requests: +6.9% (-3.6% to +17.0%), not proven
- tool calls: +9.8% (-3.0% to +22.4%), not proven
- fresh input tokens: +2.3% (-3.3% to +7.1%), not proven
- cached input tokens: +11.7% (-6.9% to +27.5%), not proven
- output tokens: +12.6% (-5.8% to +26.7%), not proven
- thinking tokens: +21.5% (+5.3% to +37.2%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2322 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.0386

**What would change the answer on cost in dollars:** an interval entirely on one side of 0%.

**What this test could have seen on cost in dollars:** a real change of -12.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### codemod vs other-note

**Second question.**

**Thesis.** codemod makes a change in many places cheaper than a note of the same length that does not help.

**Verdict: saving not proven.**

**Quality first**

- right: 49 of 52 (94.2%, interval 84.4% to 98.0%), against 49 of 52 (94.2%, interval 84.4% to 98.0%); difference 0.0 points, 95% interval -8.5 to +8.5: not proven; the largest loss in one project: expr, 4 of 4 right with other-note and 3 of 4 with codemod

**Evidence for the thesis**

- cost in dollars: typically +1.9%; 95% interval: -7.8% to +7.4%

**Evidence against it, or that weakens it**

- quality, right: not proven
- better in 3 items, worse in 8, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.2266
- time waiting for the model in ms: +12.6% (+0.1% to +34.0%), not proven
- requests: +10.6% (+2.1% to +25.6%), not proven
- tool calls: +13.3% (+3.1% to +36.5%), not proven
- fresh input tokens: -0.1% (-11.5% to +4.2%), not proven
- cached input tokens: +13.2% (-4.3% to +34.0%), not proven
- output tokens: +12.7% (-2.3% to +37.2%), not proven
- thinking tokens: +15.4% (-1.0% to +31.6%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.6001 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.4531

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### other-note vs no-tool

**Second question.**

**Thesis.** A note that does not help changes nothing by itself.

**Verdict: saving not proven.**

**Quality first**

- right: 49 of 52 (94.2%, interval 84.4% to 98.0%), against 46 of 52 (88.5%, interval 77.0% to 94.6%); difference +5.8 points, 95% interval -3.3 to +15.6: not proven; no project has fewer right answers than before

**Evidence for the thesis**

- cost in dollars: typically +1.9%; 95% interval: -2.4% to +5.8%

**Evidence against it, or that weakens it**

- quality, right: not proven
- better in 4 items, worse in 7, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.5488
- time waiting for the model in ms: -0.3% (-7.2% to +7.4%), not proven
- requests: -3.4% (-12.5% to +4.7%), not proven
- tool calls: -3.2% (-14.5% to +6.2%), not proven
- fresh input tokens: +2.4% (-1.0% to +7.2%), not proven
- cached input tokens: -1.5% (-14.6% to +9.6%), not proven
- output tokens: -0.3% (-7.7% to +7.9%), not proven
- thinking tokens: +5.3% (-8.2% to +16.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.3381 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.5488

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| codemod vs no-tool | right | 46 of 52 (88.5%, interval 77.0% to 94.6%) | 49 of 52 (94.2%, interval 84.4% to 98.0%) | +5.8 points, 95% interval -5.2 to +16.7 | 3 / 1 / 9 | 0.3750 | **not proven** |
| codemod vs other-note | right | 49 of 52 (94.2%, interval 84.4% to 98.0%) | 49 of 52 (94.2%, interval 84.4% to 98.0%) | 0.0 points, 95% interval -8.5 to +8.5 | 1 / 1 / 11 | 1.0000 | **not proven** |
| other-note vs no-tool | right | 46 of 52 (88.5%, interval 77.0% to 94.6%) | 49 of 52 (94.2%, interval 84.4% to 98.0%) | +5.8 points, 95% interval -3.3 to +15.6 | 2 / 0 / 11 | 0.2500 | **not proven** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| codemod vs no-tool | cost | 0.1737 | 0.1682 | **-3.2%** | -14.4% to +9.5% | 0 | not proven |
| codemod vs no-tool | time | 133,557 | 101,833 | **-23.8%** | -45.9% to +7.5% | 0 | not proven |
| codemod vs other-note | cost | 0.1674 | 0.1682 | **+0.5%** | -6.4% to +7.9% | 0 | not proven |
| codemod vs other-note | time | 72,390 | 101,833 | **+40.7%** | -13.8% to +129.7% | 0 | not proven |
| other-note vs no-tool | cost | 0.1737 | 0.1674 | **-3.6%** | -13.9% to +7.9% | 0 | not proven |
| other-note vs no-tool | time | 133,557 | 72,390 | **-45.8%** | -75.5% to +19.8% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, codemod vs no-tool: only codemod: none; only no-tool: none.

Jobs that only one side ever got right, codemod vs other-note: only codemod: none; only other-note: none.

Jobs that only one side ever got right, other-note vs no-tool: only other-note: none; only no-tool: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| codemod vs no-tool | -6.3% | +3.8% | +12.5% | **+0.2%** | -8.0% to +5.1% | 13 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| codemod vs no-tool | cost in dollars | 1.9978 | 2.0607 | +3.1% | +6.5% | +3.8% | -7.1% to +9.3% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| codemod vs no-tool | places that were forgotten in percent | 0 | 5.2117 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| codemod vs no-tool | changes in other places | 181.5 | 162.75 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| codemod vs no-tool | total time in ms | 1,535,904 | 1,247,456 | -18.8% | +1.6% | -7.2% | -27.4% to +12.9% | 5 / 8 / 0 | 0.5811 | 0 | not asked |
| codemod vs no-tool | time waiting for the model in ms | 245,058 | 261,794 | +6.8% | +16.2% | +12.5% | -3.8% to +24.9% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| codemod vs no-tool | time of the model at work in ms | 174,144 | 189,293 | +8.7% | +24.5% | +17.0% | -3.6% to +32.2% | 2 / 11 / 0 | 0.0225 | 0 | not asked |
| codemod vs no-tool | reasoning calls | 56 | 61 | +8.9% | +20.0% | +14.7% | +1.2% to +29.2% | 2 / 10 / 1 | 0.0386 | 0 | not asked |
| codemod vs no-tool | requests | 74.5 | 77.75 | +4.4% | +5.9% | +6.9% | -3.6% to +17.0% | 2 / 9 / 2 | 0.0654 | 0 | not proven |
| codemod vs no-tool | tool calls | 61.25 | 65 | +6.1% | +7.7% | +9.8% | -3.0% to +22.4% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| codemod vs no-tool | commands that asked the internet | 8 | 7.25 | -9.4% | 0.0% | -17.8% | -54.4% to +13.5% | 5 / 3 / 5 | 0.7266 | 0 | not asked |
| codemod vs no-tool | fresh input tokens | 380,629 | 388,729 | +2.1% | +1.1% | +2.3% | -3.3% to +7.1% | 3 / 7 / 3 | 0.3438 | 0 | not proven |
| codemod vs no-tool | cached input tokens | 1,529,282 | 1,642,844 | +7.4% | +12.4% | +11.7% | -6.9% to +27.5% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| codemod vs no-tool | output tokens | 32,270 | 34,176 | +5.9% | +15.1% | +12.6% | -5.8% to +26.7% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| codemod vs no-tool | thinking tokens | 9,265 | 10,564 | +14.0% | +23.4% | +21.5% | +5.3% to +37.2% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| codemod vs other-note | cost in dollars | 2.0507 | 2.0607 | +0.5% | +4.5% | +1.9% | -7.8% to +7.4% | 3 / 8 / 2 | 0.2266 | 0 | not proven |
| codemod vs other-note | places that were forgotten in percent | 0 | 5.2117 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| codemod vs other-note | changes in other places | 170 | 162.75 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| codemod vs other-note | total time in ms | 886,773 | 1,247,456 | +40.7% | +5.4% | +15.5% | +0.2% to +45.1% | 5 / 8 / 0 | 0.5811 | 0 | not asked |
| codemod vs other-note | time waiting for the model in ms | 247,602 | 261,794 | +5.7% | +11.1% | +12.6% | +0.1% to +34.0% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| codemod vs other-note | time of the model at work in ms | 180,560 | 189,293 | +4.8% | +10.6% | +14.8% | -1.5% to +37.6% | 3 / 10 / 0 | 0.0923 | 0 | not asked |
| codemod vs other-note | reasoning calls | 56 | 61 | +8.9% | +9.1% | +13.0% | +3.3% to +33.1% | 2 / 10 / 1 | 0.0386 | 0 | not asked |
| codemod vs other-note | requests | 71.75 | 77.75 | +8.4% | +7.4% | +10.6% | +2.1% to +25.6% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| codemod vs other-note | tool calls | 59.25 | 65 | +9.7% | +8.7% | +13.3% | +3.1% to +36.5% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| codemod vs other-note | commands that asked the internet | 6 | 7.25 | +20.8% | 0.0% | +8.7% | -10.2% to +29.3% | 1 / 4 / 8 | 0.3750 | 0 | not asked |
| codemod vs other-note | fresh input tokens | 392,069 | 388,729 | -0.9% | +4.0% | -0.1% | -11.5% to +4.2% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| codemod vs other-note | cached input tokens | 1,550,167 | 1,642,844 | +6.0% | +13.0% | +13.2% | -4.3% to +34.0% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| codemod vs other-note | output tokens | 32,774 | 34,176 | +4.3% | +9.7% | +12.7% | -2.3% to +37.2% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| codemod vs other-note | thinking tokens | 10,030 | 10,564 | +5.3% | +18.3% | +15.4% | -1.0% to +31.6% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| other-note vs no-tool | cost in dollars | 1.9978 | 2.0507 | +2.6% | +1.8% | +1.9% | -2.4% to +5.8% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| other-note vs no-tool | places that were forgotten in percent | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| other-note vs no-tool | changes in other places | 181.5 | 170 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| other-note vs no-tool | total time in ms | 1,535,904 | 886,773 | -42.3% | -11.5% | -19.2% | -43.6% to -2.1% | 8 / 5 / 0 | 0.5811 | 0 | not asked |
| other-note vs no-tool | time waiting for the model in ms | 245,058 | 247,602 | +1.0% | -1.5% | -0.3% | -7.2% to +7.4% | 7 / 5 / 1 | 0.7744 | 0 | not proven |
| other-note vs no-tool | time of the model at work in ms | 174,144 | 180,560 | +3.7% | +0.9% | +1.8% | -6.0% to +11.2% | 5 / 6 / 2 | 1.0000 | 0 | not asked |
| other-note vs no-tool | reasoning calls | 56 | 56 | 0.0% | 0.0% | +1.5% | -7.7% to +10.9% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| other-note vs no-tool | requests | 74.5 | 71.75 | -3.7% | -5.7% | -3.4% | -12.5% to +4.7% | 7 / 4 / 2 | 0.5488 | 0 | not proven |
| other-note vs no-tool | tool calls | 61.25 | 59.25 | -3.3% | 0.0% | -3.2% | -14.5% to +6.2% | 6 / 4 / 3 | 0.7539 | 0 | not proven |
| other-note vs no-tool | commands that asked the internet | 8 | 6 | -25.0% | 0.0% | -24.0% | -62.8% to +3.5% | 4 / 2 / 7 | 0.6875 | 0 | not asked |
| other-note vs no-tool | fresh input tokens | 380,629 | 392,069 | +3.0% | +1.9% | +2.4% | -1.0% to +7.2% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| other-note vs no-tool | cached input tokens | 1,529,282 | 1,550,167 | +1.4% | -0.6% | -1.5% | -14.6% to +9.6% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| other-note vs no-tool | output tokens | 32,270 | 32,774 | +1.6% | -2.3% | -0.3% | -7.7% to +7.9% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| other-note vs no-tool | thinking tokens | 9,265 | 10,030 | +8.3% | +11.6% | +5.3% | -8.2% to +16.1% | 4 / 9 / 0 | 0.2668 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: codemod vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.8043 | 0.7828 | -2.7% | -3.4% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 5.2117 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 163.25 | 162 | -0.8% | -10.6% | too few items | not asked | not measured |
| rewrite-many | total time in ms | 4 | 4 | 1,019,783 | 682,271 | -33.1% | -35.6% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 125,074 | 114,391 | -8.5% | -10.0% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 93,184 | 84,837 | -9.0% | -11.4% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 27.5 | 25.5 | -7.3% | -7.4% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 34 | 31 | -8.8% | -9.0% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 29.75 | 27.25 | -8.4% | -8.7% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 2.5 | 1.25 | -50.0% | -55.4% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 138,528 | 139,073 | +0.4% | +0.1% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 810,311 | 740,944 | -8.6% | -9.7% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 16,929 | 15,250 | -9.9% | -12.2% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 4,749 | 4,490 | -5.5% | -6.1% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.7416 | 0.7946 | +7.1% | +7.0% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 17.5 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 319,572 | 394,809 | +23.5% | +24.0% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 76,687 | 94,809 | +23.6% | +27.4% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 54,015 | 68,653 | +27.1% | +33.3% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 17.25 | 22 | +27.5% | +30.7% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 23.75 | 28.75 | +21.1% | +21.6% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 18.75 | 23.75 | +26.7% | +28.0% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 2.5 | 2.25 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 148,885 | 152,504 | +2.4% | +2.1% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 461,613 | 610,821 | +32.3% | +32.1% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 10,003 | 12,365 | +23.6% | +29.2% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 3,053 | 3,882 | +27.2% | +28.3% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.4519 | 0.4833 | +6.9% | +7.3% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.75 | 0.75 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 196,548 | 170,376 | -13.3% | -7.3% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 43,296 | 52,595 | +21.5% | +20.4% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 26,944 | 35,803 | +32.9% | +31.9% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 11.25 | 13.5 | +20.0% | +20.8% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 16.75 | 18 | +7.5% | +7.0% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 12.75 | 14 | +9.8% | +9.1% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 3 | 3.75 | +25.0% | +15.2% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 93,215 | 97,152 | +4.2% | +4.7% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 257,358 | 291,078 | +13.1% | +12.2% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 5,337 | 6,561 | +22.9% | +21.7% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,463 | 2,192 | +49.9% | +47.5% | too few items | too few to tell | not measured |

## By group: codemod vs other-note

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.8456 | 0.7828 | -7.4% | -7.0% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 5.2117 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 162.5 | 162 | -0.3% | -3.8% | too few items | not asked | not measured |
| rewrite-many | total time in ms | 4 | 4 | 433,537 | 682,271 | +57.4% | +9.3% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 125,619 | 114,391 | -8.9% | -9.4% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 95,835 | 84,837 | -11.5% | -13.3% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 26.25 | 25.5 | -2.9% | -2.6% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 31.5 | 31 | -1.6% | -1.0% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 27.5 | 27.25 | -0.9% | -0.1% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 1.75 | 1.25 | -28.6% | -15.4% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 147,687 | 139,073 | -5.8% | -4.9% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 830,816 | 740,944 | -10.8% | -8.8% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 17,192 | 15,250 | -11.3% | -12.7% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 5,182 | 4,490 | -13.4% | -10.6% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.7407 | 0.7946 | +7.3% | +7.5% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 7 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 292,488 | 394,809 | +35.0% | +27.5% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 75,660 | 94,809 | +25.3% | +33.1% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 54,288 | 68,653 | +26.5% | +38.1% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 17.75 | 22 | +23.9% | +26.9% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 23.5 | 28.75 | +22.3% | +23.7% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 19 | 23.75 | +25.0% | +28.3% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 2 | 2.25 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 149,218 | 152,504 | +2.2% | +1.8% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 460,508 | 610,821 | +32.6% | +35.2% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 9,787 | 12,365 | +26.3% | +37.3% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 3,191 | 3,882 | +21.7% | +23.9% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.4644 | 0.4833 | +4.1% | +4.4% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.5 | 0.75 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 160,748 | 170,376 | +6.0% | +7.9% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 46,322 | 52,595 | +13.5% | +13.9% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 30,437 | 35,803 | +17.6% | +20.9% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 12 | 13.5 | +12.5% | +13.4% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 16.75 | 18 | +7.5% | +7.6% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 12.75 | 14 | +9.8% | +10.0% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 2.25 | 3.75 | +66.7% | +44.9% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 95,164 | 97,152 | +2.1% | +2.4% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 258,842 | 291,078 | +12.5% | +12.9% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 5,794 | 6,561 | +13.2% | +13.9% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,657 | 2,192 | +32.3% | +36.4% | too few items | too few to tell | not measured |

## By group: other-note vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.8043 | 0.8456 | +5.1% | +3.9% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 163.25 | 162.5 | -0.5% | -7.2% | too few items | not asked | not measured |
| rewrite-many | total time in ms | 4 | 4 | 1,019,783 | 433,537 | -57.5% | -40.5% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 125,074 | 125,619 | +0.4% | -0.8% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 93,184 | 95,835 | +2.8% | +2.1% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 27.5 | 26.25 | -4.5% | -4.9% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 34 | 31.5 | -7.4% | -8.1% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 29.75 | 27.5 | -7.6% | -8.5% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 2.5 | 1.75 | -30.0% | -45.9% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 138,528 | 147,687 | +6.6% | +5.3% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 810,311 | 830,816 | +2.5% | -0.7% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 16,929 | 17,192 | +1.6% | +0.4% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 4,749 | 5,182 | +9.1% | +5.0% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.7416 | 0.7407 | -0.1% | -0.5% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 17.5 | 7 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 319,572 | 292,488 | -8.5% | -2.7% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 76,687 | 75,660 | -1.3% | -4.5% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 54,015 | 54,288 | +0.5% | -3.8% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 17.25 | 17.75 | +2.9% | +2.9% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 23.75 | 23.5 | -1.1% | -1.9% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 18.75 | 19 | +1.3% | -0.6% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 2.5 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 148,885 | 149,218 | +0.2% | +0.3% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 461,613 | 460,508 | -0.2% | -2.7% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 10,003 | 9,787 | -2.2% | -6.3% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 3,053 | 3,191 | +4.5% | +3.5% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.4519 | 0.4644 | +2.8% | +2.8% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.75 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 196,548 | 160,748 | -18.2% | -13.8% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 43,296 | 46,322 | +7.0% | +5.7% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 26,944 | 30,437 | +13.0% | +9.0% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 11.25 | 12 | +6.7% | +6.5% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 16.75 | 16.75 | 0.0% | -0.5% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 12.75 | 12.75 | 0.0% | -0.8% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 3 | 2.25 | -25.0% | -19.4% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 93,215 | 95,164 | +2.1% | +2.3% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 257,358 | 258,842 | +0.6% | -0.6% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 5,337 | 5,794 | +8.6% | +6.8% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,463 | 1,657 | +13.3% | +8.0% | too few items | too few to tell | not measured |

## Every item: cost in dollars

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 0.228871 | 0.262828 | 0.193321 |
| `go-expected-first` | 0.181792 | 0.160134 | 0.150469 |
| `go-insert-route` | 0.117804 | 0.112805 | 0.125488 |
| `go-ioutil` | 0.098481 | 0.105967 | 0.110744 |
| `go-new-request` | 0.129364 | 0.132162 | 0.129009 |
| `go-replace-all` | 0.0974739 | 0.098124 | 0.105576 |
| `go-test-first` | 0.165874 | 0.165446 | 0.167826 |
| `js-has-own` | 0.122699 | 0.120392 | 0.127764 |
| `js-includes` | 0.133249 | 0.139936 | 0.139171 |
| `js-on-error` | 0.20468 | 0.208408 | 0.225671 |
| `js-strict-equal` | 0.191202 | 0.201063 | 0.218888 |
| `js-test-fail` | 0.202437 | 0.221598 | 0.220085 |
| `js-throw-error` | 0.123917 | 0.121879 | 0.146639 |

## Every item: places that were forgotten in percent

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 0 | 0 | 5.21173 |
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
| `go-any` | 4.75 | 3.5 | 3 |
| `go-expected-first` | 0 | 0 | 0 |
| `go-insert-route` | 10.5 | 0 | 0 |
| `go-ioutil` | 0.75 | 0.5 | 0.75 |
| `go-new-request` | 0 | 0 | 0 |
| `go-replace-all` | 0 | 0 | 0 |
| `go-test-first` | 7 | 7 | 0 |
| `js-has-own` | 0 | 0 | 0 |
| `js-includes` | 0 | 0 | 0 |
| `js-on-error` | 0 | 0 | 0 |
| `js-strict-equal` | 158.5 | 159 | 159 |
| `js-test-fail` | 0 | 0 | 0 |
| `js-throw-error` | 0 | 0 | 0 |

## Every item: total time in ms

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 147,455 | 130,489 | 114,529 |
| `go-expected-first` | 48,617 | 42,917 | 36,934 |
| `go-insert-route` | 57,981 | 47,422 | 64,921 |
| `go-ioutil` | 18,494 | 18,296 | 18,798 |
| `go-new-request` | 20,230 | 25,679 | 25,014 |
| `go-replace-all` | 21,538 | 22,498 | 24,635 |
| `go-test-first` | 69,944 | 73,199 | 77,159 |
| `js-has-own` | 80,615 | 39,762 | 50,095 |
| `js-includes` | 75,901 | 80,192 | 76,848 |
| `js-on-error` | 112,113 | 78,012 | 121,319 |
| `js-strict-equal` | 736,328 | 217,868 | 494,058 |
| `js-test-fail` | 87,383 | 42,264 | 36,750 |
| `js-throw-error` | 59,303 | 68,176 | 106,396 |

## Every item: time waiting for the model in ms

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 34,712 | 33,533 | 27,166 |
| `go-expected-first` | 26,236 | 22,689 | 19,891 |
| `go-insert-route` | 9,300 | 7,996 | 12,912 |
| `go-ioutil` | 9,780 | 10,567 | 11,377 |
| `go-new-request` | 9,402 | 9,808 | 11,900 |
| `go-replace-all` | 8,925 | 8,508 | 10,236 |
| `go-test-first` | 22,074 | 20,980 | 23,744 |
| `js-has-own` | 12,012 | 12,060 | 14,104 |
| `js-includes` | 12,580 | 15,188 | 16,878 |
| `js-on-error` | 23,868 | 26,956 | 27,742 |
| `js-strict-equal` | 32,028 | 31,547 | 34,194 |
| `js-test-fail` | 32,098 | 37,850 | 33,140 |
| `js-throw-error` | 12,044 | 9,921 | 18,511 |

## Every item: time of the model at work in ms

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 25,708 | 25,124 | 20,364 |
| `go-expected-first` | 18,073 | 17,255 | 12,778 |
| `go-insert-route` | 6,007 | 5,209 | 8,561 |
| `go-ioutil` | 5,647 | 7,083 | 7,686 |
| `go-new-request` | 5,861 | 5,900 | 8,218 |
| `go-replace-all` | 4,679 | 3,908 | 5,824 |
| `go-test-first` | 15,532 | 15,701 | 17,517 |
| `js-has-own` | 8,074 | 8,480 | 10,165 |
| `js-includes` | 8,544 | 10,966 | 12,128 |
| `js-on-error` | 18,813 | 20,921 | 21,588 |
| `js-strict-equal` | 24,314 | 24,538 | 25,477 |
| `js-test-fail` | 25,089 | 28,918 | 26,218 |
| `js-throw-error` | 7,803 | 6,557 | 12,769 |

## Every item: reasoning calls

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 7.5 | 7 | 6.25 |
| `go-expected-first` | 6.75 | 5.25 | 5.5 |
| `go-insert-route` | 2 | 2.25 | 3.25 |
| `go-ioutil` | 2.25 | 2.75 | 3 |
| `go-new-request` | 2.5 | 2.75 | 3 |
| `go-replace-all` | 2.25 | 2.25 | 2.75 |
| `go-test-first` | 5 | 4.5 | 5.25 |
| `js-has-own` | 3.25 | 3 | 3.5 |
| `js-includes` | 3.5 | 4 | 4.25 |
| `js-on-error` | 4.5 | 5.5 | 5.5 |
| `js-strict-equal` | 7.25 | 6.75 | 7.25 |
| `js-test-fail` | 6 | 7.25 | 6.5 |
| `js-throw-error` | 3.25 | 2.75 | 5 |

## Every item: requests

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 8.75 | 8.25 | 7.25 |
| `go-expected-first` | 8.75 | 6.25 | 7 |
| `go-insert-route` | 3.25 | 3.25 | 4.25 |
| `go-ioutil` | 4 | 3.75 | 4 |
| `go-new-request` | 3.75 | 4 | 4.25 |
| `go-replace-all` | 4 | 4 | 4.25 |
| `go-test-first` | 6.25 | 5.75 | 6.5 |
| `js-has-own` | 4.25 | 4 | 4.5 |
| `js-includes` | 4.5 | 5 | 5.25 |
| `js-on-error` | 5.75 | 6.75 | 7.25 |
| `js-strict-equal` | 8.75 | 7.75 | 8.75 |
| `js-test-fail` | 7.75 | 9.25 | 8 |
| `js-throw-error` | 4.75 | 3.75 | 6.5 |

## Every item: tool calls

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 7.75 | 7.25 | 6.25 |
| `go-expected-first` | 7.75 | 5.25 | 6 |
| `go-insert-route` | 2.25 | 2.25 | 3.25 |
| `go-ioutil` | 3 | 2.75 | 3 |
| `go-new-request` | 2.75 | 3 | 3.25 |
| `go-replace-all` | 3 | 3 | 3.25 |
| `go-test-first` | 5.25 | 5.25 | 5.5 |
| `js-has-own` | 3.25 | 3 | 3.5 |
| `js-includes` | 3.5 | 4 | 4.25 |
| `js-on-error` | 4.75 | 5.75 | 6.25 |
| `js-strict-equal` | 7.5 | 6.75 | 7.75 |
| `js-test-fail` | 6.75 | 8.25 | 7.25 |
| `js-throw-error` | 3.75 | 2.75 | 5.5 |

## Every item: commands that asked the internet

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 0.75 | 1 | 0.5 |
| `go-expected-first` | 0 | 0 | 0 |
| `go-insert-route` | 0 | 0 | 0 |
| `go-ioutil` | 0 | 0 | 0 |
| `go-new-request` | 0 | 0 | 0 |
| `go-replace-all` | 1 | 1 | 1.5 |
| `go-test-first` | 0 | 0 | 0 |
| `js-has-own` | 1.25 | 0.5 | 0.75 |
| `js-includes` | 0.75 | 0.75 | 1.5 |
| `js-on-error` | 1.75 | 0.75 | 1 |
| `js-strict-equal` | 1.5 | 0.75 | 0.75 |
| `js-test-fail` | 0.25 | 0 | 0 |
| `js-throw-error` | 0.75 | 1.25 | 1.25 |

## Every item: fresh input tokens

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 39,884 | 47,834 | 35,464 |
| `go-expected-first` | 31,628 | 28,791 | 27,974 |
| `go-insert-route` | 25,508 | 24,709 | 25,696 |
| `go-ioutil` | 20,363 | 21,932 | 22,842 |
| `go-new-request` | 27,837 | 28,291 | 26,745 |
| `go-replace-all` | 20,366 | 20,690 | 21,796 |
| `go-test-first` | 30,776 | 31,432 | 30,638 |
| `js-has-own` | 25,225 | 24,770 | 25,496 |
| `js-includes` | 27,262 | 27,772 | 27,018 |
| `js-on-error` | 39,334 | 38,620 | 41,854 |
| `js-strict-equal` | 32,020 | 34,840 | 37,170 |
| `js-test-fail` | 34,997 | 36,222 | 38,466 |
| `js-throw-error` | 25,429 | 26,166 | 27,570 |

## Every item: cached input tokens

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 240,841 | 274,211 | 166,065 |
| `go-expected-first` | 194,683 | 125,388 | 138,608 |
| `go-insert-route` | 45,724 | 45,440 | 69,078 |
| `go-ioutil` | 55,900 | 52,058 | 58,030 |
| `go-new-request` | 63,378 | 71,242 | 69,725 |
| `go-replace-all` | 55,554 | 56,205 | 63,498 |
| `go-test-first` | 129,955 | 116,496 | 135,211 |
| `js-has-own` | 68,592 | 61,939 | 74,197 |
| `js-includes` | 77,311 | 88,640 | 95,352 |
| `js-on-error` | 140,928 | 167,746 | 204,623 |
| `js-strict-equal` | 200,331 | 196,110 | 240,141 |
| `js-test-fail` | 174,456 | 235,107 | 196,130 |
| `js-throw-error` | 81,629 | 59,584 | 132,184 |

## Every item: output tokens

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 4,529 | 4,410 | 3,489 |
| `go-expected-first` | 3,584 | 3,246 | 2,474 |
| `go-insert-route` | 1,121 | 943.75 | 1,581 |
| `go-ioutil` | 1,146 | 1,305 | 1,359 |
| `go-new-request` | 1,169 | 1,189 | 1,507 |
| `go-replace-all` | 1,047 | 975.75 | 1,206 |
| `go-test-first` | 2,980 | 2,809 | 3,178 |
| `js-has-own` | 1,496 | 1,513 | 1,838 |
| `js-includes` | 1,649 | 2,000 | 2,158 |
| `js-on-error` | 3,327 | 3,718 | 3,782 |
| `js-strict-equal` | 4,312 | 4,212 | 4,623 |
| `js-test-fail` | 4,504 | 5,324 | 4,664 |
| `js-throw-error` | 1,406 | 1,127 | 2,316 |

## Every item: thinking tokens

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 1,463 | 1,538 | 1,265 |
| `go-expected-first` | 848.75 | 653 | 735 |
| `go-insert-route` | 372.75 | 306 | 430.5 |
| `go-ioutil` | 334.75 | 433 | 512.25 |
| `go-new-request` | 346.5 | 426.5 | 427.5 |
| `go-replace-all` | 223.5 | 178 | 308.5 |
| `go-test-first` | 826.25 | 774.75 | 1,060 |
| `js-has-own` | 443 | 465 | 584.5 |
| `js-includes` | 461.5 | 580.75 | 786.75 |
| `js-on-error` | 1,149 | 1,282 | 1,406 |
| `js-strict-equal` | 1,216 | 1,512 | 1,349 |
| `js-test-fail` | 1,221 | 1,479 | 1,140 |
| `js-throw-error` | 358.5 | 402.25 | 559 |

## Every item: right

| Item | no-tool | other-note | codemod |
|---|---|---|---|
| `go-any` | 4 of 4 | 4 of 4 | 3 of 4 |
| `go-expected-first` | 4 of 4 | 4 of 4 | 4 of 4 |
| `go-insert-route` | 3 of 4 | 4 of 4 | 4 of 4 |
| `go-ioutil` | 3 of 4 | 3 of 4 | 3 of 4 |
| `go-new-request` | 4 of 4 | 4 of 4 | 4 of 4 |
| `go-replace-all` | 4 of 4 | 4 of 4 | 4 of 4 |
| `go-test-first` | 3 of 4 | 3 of 4 | 4 of 4 |
| `js-has-own` | 4 of 4 | 4 of 4 | 4 of 4 |
| `js-includes` | 2 of 4 | 4 of 4 | 4 of 4 |
| `js-on-error` | 4 of 4 | 4 of 4 | 4 of 4 |
| `js-strict-equal` | 3 of 4 | 3 of 4 | 3 of 4 |
| `js-test-fail` | 4 of 4 | 4 of 4 | 4 of 4 |
| `js-throw-error` | 4 of 4 | 4 of 4 | 4 of 4 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
