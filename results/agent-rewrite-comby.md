# The same change in many places, with and without comby

**The idea.** Ask the same agent for the same change three times at the same moment: with nothing added, with a note about a program that does not help, and with comby and a note that it is there. A program then compares every place with the right result.

**Question.** An agent has to change one thing in 6 to 1607 places. Does comby make the whole job cheaper, and do as many jobs come out right?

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
| **Limits** | Thirteen jobs in thirteen repositories, seven in Go and six in JavaScript or TypeScript, each asked in five wordings, with one agent, one model and one effort. All are changes that one rule can describe, which is the job the tool is made for: other work can turn out differently. The agent knows of the tool from one short note, not from a skill. In JavaScript the packages of the project are not installed, so the agent cannot run every test there. Version tested: comby 1.9.0. In some sessions the check found a change that it does not know, and readers who did not see the side decided whether it is right: no-tool 10, other-note 8, comby 7. |
| **Provisional** | first part, 52 of 130 pairs |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | places that were forgotten in percent | places that were forgotten in percent, typical change | changes in other places | changes in other places, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | reasoning calls | reasoning calls, typical change | requests | requests, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right: 49 of 52 (94.2%, interval 84.4% to 98.0%) | 2.0068 | the reference | 0 | the reference | 15.25 | the reference | 1,053,876 | the reference | 236,434 | the reference | 167,418 | the reference | 54.5 | the reference | 73.5 | the reference | 60.5 | the reference | 7.75 | the reference | 385,464 | the reference | 1,545,604 | the reference | 31,065 | the reference | 8,536 | the reference |
| other-note | right: 50 of 52 (96.2%, interval 87.0% to 98.9%) | 2.0469 | +1.7% (-2.5% to +6.5%) | 0 | none in most jobs | 11.5 | none in most jobs | 717,446 | -22.5% (-42.7% to -7.5%) | 258,602 | +9.3% (+2.2% to +20.9%) | 185,940 | +10.7% (+2.7% to +24.5%) | 60.25 | +12.6% (+5.5% to +34.6%) | 77.25 | +7.0% (+0.5% to +16.9%) | 65 | +10.1% (+1.8% to +26.4%) | 5 | -28.4% (-52.5% to -8.0%) | 386,368 | -0.2% (-4.4% to +3.5%) | 1,616,243 | +10.1% (-1.3% to +28.0%) | 34,009 | +9.2% (+1.7% to +23.8%) | 10,144 | +16.5% (+4.8% to +25.9%) |
| comby | right: 51 of 52 (98.1%, interval 89.9% to 99.7%) | 2.3942 | +15.5% (+5.2% to +29.3%) | 0 | none in most jobs | 4.25 | none in most jobs | 1,123,190 | -4.0% (-29.5% to +20.3%) | 339,213 | +32.8% (+13.3% to +60.8%) | 249,862 | +36.7% (+15.2% to +64.1%) | 77.5 | +32.1% (+10.6% to +67.2%) | 94 | +23.1% (+5.5% to +53.6%) | 81.5 | +28.2% (+6.9% to +66.1%) | 6.5 | -16.6% (-61.0% to +9.2%) | 430,477 | +9.8% (+2.3% to +18.7%) | 2,341,224 | +38.0% (+10.2% to +87.5%) | 43,856 | +30.3% (+11.7% to +56.5%) | 15,952 | +66.3% (+26.5% to +109.5%) |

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

### comby vs no-tool

**Main question**, named before the recording.

**Thesis.** comby makes a change in many places cheaper than no tool.

**Verdict: more expensive job in most examples.**

**Quality first**

- right: 51 of 52 (98.1%, interval 89.9% to 99.7%), against 49 of 52 (94.2%, interval 84.4% to 98.0%); difference +3.8 points, 95% interval -3.3 to +13.0: not proven; no project has fewer right answers than before

**Evidence for the thesis**

- none found

**Evidence against it, or that weakens it**

- quality, right: not proven
- cost in dollars: typically +15.5%; 95% interval: +5.2% to +29.3%
- better in 2 items, worse in 11, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0225
- time waiting for the model in ms: +32.8% (+13.3% to +60.8%), not proven
- requests: +23.1% (+5.5% to +53.6%), not proven
- tool calls: +28.2% (+6.9% to +66.1%), not proven
- fresh input tokens: +9.8% (+2.3% to +18.7%), not proven
- cached input tokens: +38.0% (+10.2% to +87.5%), not proven
- output tokens: +30.3% (+11.7% to +56.5%), not proven
- thinking tokens: +66.3% (+26.5% to +109.5%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0088 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.0225

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +5.2%).

**What this test could have seen on cost in dollars:** a real change of -25.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### comby vs other-note

**Second question.**

**Thesis.** comby makes a change in many places cheaper than a note of the same length that does not help.

**Verdict: saving not proven.**

**Quality first**

- right: 51 of 52 (98.1%, interval 89.9% to 99.7%), against 50 of 52 (96.2%, interval 87.0% to 98.9%); difference +1.9 points, 95% interval -5.1 to +10.1: not proven; no project has fewer right answers than before

**Evidence for the thesis**

- cost in dollars: typically +13.5%; 95% interval: +3.2% to +27.0%

**Evidence against it, or that weakens it**

- quality, right: not proven
- better in 2 items, worse in 9, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.0654
- time waiting for the model in ms: +21.7% (+2.8% to +44.7%), not proven
- requests: +15.2% (-2.3% to +39.4%), not proven
- tool calls: +16.8% (-4.1% to +45.4%), not proven
- fresh input tokens: +10.0% (+2.6% to +21.5%), not proven
- cached input tokens: +26.0% (-2.6% to +66.1%), not proven
- output tokens: +19.4% (+1.7% to +40.8%), not proven
- thinking tokens: +43.7% (+16.8% to +77.0%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 11 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0210 over every combination, which **disagrees**
- ask all 2 second questions of this test at once: the coin test becomes 0.1309

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### other-note vs no-tool

**Second question.**

**Thesis.** A note that does not help changes nothing by itself.

**Verdict: saving not proven.**

**Quality first**

- right: 50 of 52 (96.2%, interval 87.0% to 98.9%), against 49 of 52 (94.2%, interval 84.4% to 98.0%); difference +1.9 points, 95% interval -6.9 to +11.4: not proven; the largest loss in one project: goldmark, 4 of 4 right with no-tool and 3 of 4 with other-note

**Evidence for the thesis**

- cost in dollars: typically +1.7%; 95% interval: -2.5% to +6.5%

**Evidence against it, or that weakens it**

- quality, right: not proven
- better in 4 items, worse in 8, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.3877
- time waiting for the model in ms: +9.3% (+2.2% to +20.9%), not proven
- requests: +7.0% (+0.5% to +16.9%), not proven
- tool calls: +10.1% (+1.8% to +26.4%), not proven
- fresh input tokens: -0.2% (-4.4% to +3.5%), not proven
- cached input tokens: +10.1% (-1.3% to +28.0%), not proven
- output tokens: +9.2% (+1.7% to +23.8%), not proven
- thinking tokens: +16.5% (+4.8% to +25.9%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.4067 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.3877

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| comby vs no-tool | right | 49 of 52 (94.2%, interval 84.4% to 98.0%) | 51 of 52 (98.1%, interval 89.9% to 99.7%) | +3.8 points, 95% interval -3.3 to +13.0 | 2 / 0 / 11 | 0.5000 | **not proven** |
| comby vs other-note | right | 50 of 52 (96.2%, interval 87.0% to 98.9%) | 51 of 52 (98.1%, interval 89.9% to 99.7%) | +1.9 points, 95% interval -5.1 to +10.1 | 1 / 0 / 12 | 1.0000 | **not proven** |
| other-note vs no-tool | right | 49 of 52 (94.2%, interval 84.4% to 98.0%) | 50 of 52 (96.2%, interval 87.0% to 98.9%) | +1.9 points, 95% interval -6.9 to +11.4 | 2 / 1 / 10 | 1.0000 | **not proven** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| comby vs no-tool | cost | 0.1638 | 0.1878 | **+14.6%** | +0.8% to +30.3% | 0 | more per right result |
| comby vs no-tool | time | 86,031 | 88,093 | **+2.4%** | -42.7% to +82.9% | 0 | not proven |
| comby vs other-note | cost | 0.1638 | 0.1878 | **+14.7%** | +3.6% to +27.0% | 0 | more per right result |
| comby vs other-note | time | 57,396 | 88,093 | **+53.5%** | -30.8% to +240.3% | 0 | not proven |
| other-note vs no-tool | cost | 0.1638 | 0.1638 | **0.0%** | -10.4% to +11.5% | 0 | not proven |
| other-note vs no-tool | time | 86,031 | 57,396 | **-33.3%** | -51.8% to -7.6% | 0 | less per right result |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, comby vs no-tool: only comby: none; only no-tool: none.

Jobs that only one side ever got right, comby vs other-note: only comby: none; only other-note: none.

Jobs that only one side ever got right, other-note vs no-tool: only other-note: none; only no-tool: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| comby vs no-tool | -3.8% | +15.6% | +33.6% | **+8.6%** | +1.5% to +16.8% | 13 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| comby vs no-tool | cost in dollars | 2.0068 | 2.3942 | +19.3% | +12.0% | +15.5% | +5.2% to +29.3% | 2 / 11 / 0 | 0.0225 | 0 | more expensive job |
| comby vs no-tool | places that were forgotten in percent | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| comby vs no-tool | changes in other places | 15.25 | 4.25 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| comby vs no-tool | total time in ms | 1,053,876 | 1,123,190 | +6.6% | -0.6% | -4.0% | -29.5% to +20.3% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| comby vs no-tool | time waiting for the model in ms | 236,434 | 339,213 | +43.5% | +27.1% | +32.8% | +13.3% to +60.8% | 1 / 12 / 0 | 0.0034 | 0 | not proven |
| comby vs no-tool | time of the model at work in ms | 167,418 | 249,862 | +49.2% | +32.3% | +36.7% | +15.2% to +64.1% | 2 / 11 / 0 | 0.0225 | 0 | not asked |
| comby vs no-tool | reasoning calls | 54.5 | 77.5 | +42.2% | +21.7% | +32.1% | +10.6% to +67.2% | 2 / 10 / 1 | 0.0386 | 0 | not asked |
| comby vs no-tool | requests | 73.5 | 94 | +27.9% | +13.8% | +23.1% | +5.5% to +53.6% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| comby vs no-tool | tool calls | 60.5 | 81.5 | +34.7% | +16.0% | +28.2% | +6.9% to +66.1% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| comby vs no-tool | commands that asked the internet | 7.75 | 6.5 | -16.1% | 0.0% | -16.6% | -61.0% to +9.2% | 4 / 2 / 7 | 0.6875 | 0 | not asked |
| comby vs no-tool | fresh input tokens | 385,464 | 430,477 | +11.7% | +7.9% | +9.8% | +2.3% to +18.7% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| comby vs no-tool | cached input tokens | 1,545,604 | 2,341,224 | +51.5% | +16.1% | +38.0% | +10.2% to +87.5% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| comby vs no-tool | output tokens | 31,065 | 43,856 | +41.2% | +24.0% | +30.3% | +11.7% to +56.5% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| comby vs no-tool | thinking tokens | 8,536 | 15,952 | +86.9% | +67.3% | +66.3% | +26.5% to +109.5% | 1 / 12 / 0 | 0.0034 | 0 | not proven |
| comby vs other-note | cost in dollars | 2.0469 | 2.3942 | +17.0% | +3.3% | +13.5% | +3.2% to +27.0% | 2 / 9 / 2 | 0.0654 | 0 | not proven |
| comby vs other-note | places that were forgotten in percent | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| comby vs other-note | changes in other places | 11.5 | 4.25 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| comby vs other-note | total time in ms | 717,446 | 1,123,190 | +56.6% | +4.8% | +20.9% | -6.7% to +84.5% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| comby vs other-note | time waiting for the model in ms | 258,602 | 339,213 | +31.2% | +16.0% | +21.7% | +2.8% to +44.7% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| comby vs other-note | time of the model at work in ms | 185,940 | 249,862 | +34.4% | +23.8% | +23.6% | +4.0% to +48.0% | 3 / 10 / 0 | 0.0923 | 0 | not asked |
| comby vs other-note | reasoning calls | 60.25 | 77.5 | +28.6% | +11.1% | +17.6% | -2.8% to +49.0% | 4 / 7 / 2 | 0.5488 | 0 | not asked |
| comby vs other-note | requests | 77.25 | 94 | +21.7% | +7.7% | +15.2% | -2.3% to +39.4% | 3 / 8 / 2 | 0.2266 | 0 | not proven |
| comby vs other-note | tool calls | 65 | 81.5 | +25.4% | +11.1% | +16.8% | -4.1% to +45.4% | 3 / 8 / 2 | 0.2266 | 0 | not proven |
| comby vs other-note | commands that asked the internet | 5 | 6.5 | +30.0% | 0.0% | +5.4% | -41.5% to +56.7% | 3 / 5 / 5 | 0.7266 | 0 | not asked |
| comby vs other-note | fresh input tokens | 386,368 | 430,477 | +11.4% | +7.5% | +10.0% | +2.6% to +21.5% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| comby vs other-note | cached input tokens | 1,616,243 | 2,341,224 | +44.9% | +10.2% | +26.0% | -2.6% to +66.1% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| comby vs other-note | output tokens | 34,009 | 43,856 | +29.0% | +14.7% | +19.4% | +1.7% to +40.8% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| comby vs other-note | thinking tokens | 10,144 | 15,952 | +57.2% | +28.6% | +43.7% | +16.8% to +77.0% | 1 / 12 / 0 | 0.0034 | 0 | not proven |
| other-note vs no-tool | cost in dollars | 2.0068 | 2.0469 | +2.0% | +1.3% | +1.7% | -2.5% to +6.5% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| other-note vs no-tool | places that were forgotten in percent | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| other-note vs no-tool | changes in other places | 15.25 | 11.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| other-note vs no-tool | total time in ms | 1,053,876 | 717,446 | -31.9% | -11.4% | -22.5% | -42.7% to -7.5% | 10 / 3 / 0 | 0.0923 | 0 | not asked |
| other-note vs no-tool | time waiting for the model in ms | 236,434 | 258,602 | +9.4% | +6.5% | +9.3% | +2.2% to +20.9% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| other-note vs no-tool | time of the model at work in ms | 167,418 | 185,940 | +11.1% | +7.8% | +10.7% | +2.7% to +24.5% | 3 / 9 / 1 | 0.1460 | 0 | not asked |
| other-note vs no-tool | reasoning calls | 54.5 | 60.25 | +10.6% | +8.7% | +12.6% | +5.5% to +34.6% | 1 / 10 / 2 | 0.0117 | 0 | not asked |
| other-note vs no-tool | requests | 73.5 | 77.25 | +5.1% | +5.6% | +7.0% | +0.5% to +16.9% | 2 / 9 / 2 | 0.0654 | 0 | not proven |
| other-note vs no-tool | tool calls | 60.5 | 65 | +7.4% | +7.1% | +10.1% | +1.8% to +26.4% | 2 / 9 / 2 | 0.0654 | 0 | not proven |
| other-note vs no-tool | commands that asked the internet | 7.75 | 5 | -35.5% | 0.0% | -28.4% | -52.5% to -8.0% | 6 / 1 / 6 | 0.1250 | 0 | not asked |
| other-note vs no-tool | fresh input tokens | 385,464 | 386,368 | +0.2% | +0.1% | -0.2% | -4.4% to +3.5% | 4 / 6 / 3 | 0.7539 | 0 | not proven |
| other-note vs no-tool | cached input tokens | 1,545,604 | 1,616,243 | +4.6% | +7.5% | +10.1% | -1.3% to +28.0% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| other-note vs no-tool | output tokens | 31,065 | 34,009 | +9.5% | +5.1% | +9.2% | +1.7% to +23.8% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| other-note vs no-tool | thinking tokens | 8,536 | 10,144 | +18.9% | +16.9% | +16.5% | +4.8% to +25.9% | 1 / 11 / 1 | 0.0063 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: comby vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.8074 | 0.964 | +19.4% | +20.1% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 4 | 4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-many | total time in ms | 4 | 4 | 527,434 | 632,265 | +19.9% | -3.5% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 118,734 | 159,286 | +34.2% | +35.4% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 87,148 | 122,692 | +40.8% | +42.5% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 26.25 | 33 | +25.7% | +26.0% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 34.25 | 38.5 | +12.4% | +13.0% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 30.25 | 34.5 | +14.0% | +14.8% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 3.25 | 2.25 | -30.8% | -40.0% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 140,272 | 161,245 | +15.0% | +15.6% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 865,753 | 1,073,267 | +24.0% | +25.5% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 15,992 | 21,185 | +32.5% | +33.3% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 4,111 | 7,242 | +76.2% | +80.5% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.7188 | 0.9172 | +27.6% | +20.8% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 10.5 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 313,441 | 345,487 | +10.2% | +13.4% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 69,649 | 118,872 | +70.7% | +45.1% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 49,132 | 86,632 | +76.3% | +47.2% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 16 | 29.25 | +82.8% | +52.2% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 22 | 34.75 | +58.0% | +39.9% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 17 | 29.75 | +75.0% | +49.0% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 1.5 | 1.75 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 146,834 | 169,336 | +15.3% | +12.5% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 410,984 | 887,502 | +115.9% | +64.4% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 9,047 | 15,126 | +67.2% | +41.3% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 2,696 | 6,090 | +125.9% | +82.4% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.4805 | 0.513 | +6.8% | +5.0% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.75 | 0.25 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 213,002 | 145,438 | -31.7% | -22.5% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 48,052 | 61,056 | +27.1% | +16.8% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 31,138 | 40,538 | +30.2% | +19.7% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 12.25 | 15.25 | +24.5% | +16.3% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 17.25 | 20.75 | +20.3% | +14.4% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 13.25 | 17.25 | +30.2% | +19.0% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 3 | 2.5 | -16.7% | -16.7% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 98,358 | 99,896 | +1.6% | +1.3% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 268,866 | 380,455 | +41.5% | +22.6% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 6,026 | 7,545 | +25.2% | +15.2% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,728 | 2,620 | +51.6% | +37.4% | too few items | too few to tell | not measured |

## By group: comby vs other-note

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.7883 | 0.964 | +22.3% | +24.0% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 4 | 4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-many | total time in ms | 4 | 4 | 306,462 | 632,265 | +106.3% | +39.0% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 123,436 | 159,286 | +29.0% | +31.0% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 92,059 | 122,692 | +33.3% | +36.1% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 27.25 | 33 | +21.1% | +20.9% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 33.25 | 38.5 | +15.8% | +15.8% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 29.5 | 34.5 | +16.9% | +17.2% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 1.5 | 2.25 | +50.0% | -18.9% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 135,879 | 161,245 | +18.7% | +20.5% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 790,948 | 1,073,267 | +35.7% | +37.1% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 16,586 | 21,185 | +27.7% | +29.6% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 4,892 | 7,242 | +48.0% | +53.2% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.7788 | 0.9172 | +17.8% | +12.7% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 7 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 227,098 | 345,487 | +52.1% | +44.9% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 85,022 | 118,872 | +39.8% | +21.7% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 61,044 | 86,632 | +41.9% | +21.2% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 19.75 | 29.25 | +48.1% | +22.5% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 25.75 | 34.75 | +35.0% | +20.3% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 21.25 | 29.75 | +40.0% | +21.0% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 0.5 | 1.75 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 153,546 | 169,336 | +10.3% | +8.3% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 526,738 | 887,502 | +68.5% | +29.5% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 11,202 | 15,126 | +35.0% | +17.2% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 3,424 | 6,090 | +77.8% | +45.4% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.4798 | 0.513 | +6.9% | +5.0% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.5 | 0.25 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 183,887 | 145,438 | -20.9% | -15.6% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 50,143 | 61,056 | +21.8% | +13.0% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 32,838 | 40,538 | +23.4% | +15.3% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 13.25 | 15.25 | +15.1% | +8.7% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 18.25 | 20.75 | +13.7% | +8.6% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 14.25 | 17.25 | +21.1% | +11.4% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 3 | 2.5 | -16.7% | -15.6% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 96,942 | 99,896 | +3.0% | +2.4% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 298,558 | 380,455 | +27.4% | +11.9% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 6,222 | 7,545 | +21.3% | +12.7% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,828 | 2,620 | +43.3% | +33.0% | too few items | too few to tell | not measured |

## By group: other-note vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.8074 | 0.7883 | -2.4% | -3.3% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 4 | 4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-many | total time in ms | 4 | 4 | 527,434 | 306,462 | -41.9% | -35.9% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 118,734 | 123,436 | +4.0% | +3.3% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 87,148 | 92,059 | +5.6% | +4.7% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 26.25 | 27.25 | +3.8% | +4.3% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 34.25 | 33.25 | -2.9% | -2.4% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 30.25 | 29.5 | -2.5% | -2.1% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 3.25 | 1.5 | -53.8% | -45.7% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 140,272 | 135,879 | -3.1% | -4.2% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 865,753 | 790,948 | -8.6% | -8.7% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 15,992 | 16,586 | +3.7% | +2.8% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 4,111 | 4,892 | +19.0% | +17.9% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.7188 | 0.7788 | +8.3% | +7.4% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 10.5 | 7 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 313,441 | 227,098 | -27.5% | -21.6% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 69,649 | 85,022 | +22.1% | +19.6% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 49,132 | 61,044 | +24.2% | +21.8% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 16 | 19.75 | +23.4% | +24.5% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 22 | 25.75 | +17.0% | +16.6% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 17 | 21.25 | +25.0% | +23.7% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 1.5 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 146,834 | 153,546 | +4.6% | +3.9% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 410,984 | 526,738 | +28.2% | +27.8% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 9,047 | 11,202 | +23.8% | +20.8% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 2,696 | 3,424 | +27.0% | +26.2% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.4805 | 0.4798 | -0.2% | 0.0% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.75 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 213,002 | 183,887 | -13.7% | -8.3% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 48,052 | 50,143 | +4.4% | +3.5% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 31,138 | 32,838 | +5.5% | +4.0% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 12.25 | 13.25 | +8.2% | +7.3% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 17.25 | 18.25 | +5.8% | +5.5% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 13.25 | 14.25 | +7.5% | +7.1% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 3 | 3 | 0.0% | -1.6% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 98,358 | 96,942 | -1.4% | -1.1% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 268,866 | 298,558 | +11.0% | +10.2% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 6,026 | 6,222 | +3.2% | +2.4% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,728 | 1,828 | +5.8% | +4.4% | too few items | too few to tell | not measured |

## Every item: cost in dollars

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 0.220262 | 0.222616 | 0.224706 |
| `go-expected-first` | 0.170836 | 0.155075 | 0.227516 |
| `go-insert-route` | 0.119284 | 0.114035 | 0.117333 |
| `go-ioutil` | 0.108007 | 0.108551 | 0.112161 |
| `go-new-request` | 0.127069 | 0.132892 | 0.130797 |
| `go-replace-all` | 0.0973076 | 0.0985681 | 0.101741 |
| `go-test-first` | 0.157376 | 0.181747 | 0.238458 |
| `js-has-own` | 0.129149 | 0.131396 | 0.11488 |
| `js-includes` | 0.14605 | 0.141255 | 0.184215 |
| `js-on-error` | 0.198072 | 0.219917 | 0.299598 |
| `js-strict-equal` | 0.179847 | 0.165446 | 0.238917 |
| `js-test-fail` | 0.236501 | 0.2452 | 0.272864 |
| `js-throw-error` | 0.117011 | 0.13018 | 0.131027 |

## Every item: places that were forgotten in percent

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 0 | 0 | 0 |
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

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 4 | 4 | 4 |
| `go-expected-first` | 0 | 0 | 0 |
| `go-insert-route` | 10.5 | 0 | 0 |
| `go-ioutil` | 0.75 | 0.5 | 0.25 |
| `go-new-request` | 0 | 0 | 0 |
| `go-replace-all` | 0 | 0 | 0 |
| `go-test-first` | 0 | 7 | 0 |
| `js-has-own` | 0 | 0 | 0 |
| `js-includes` | 0 | 0 | 0 |
| `js-on-error` | 0 | 0 | 0 |
| `js-strict-equal` | 0 | 0 | 0 |
| `js-test-fail` | 0 | 0 | 0 |
| `js-throw-error` | 0 | 0 | 0 |

## Every item: total time in ms

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 114,832 | 107,747 | 100,154 |
| `go-expected-first` | 47,102 | 41,720 | 66,631 |
| `go-insert-route` | 58,215 | 51,176 | 59,818 |
| `go-ioutil` | 18,940 | 19,418 | 18,824 |
| `go-new-request` | 18,561 | 19,946 | 20,902 |
| `go-replace-all` | 24,493 | 23,513 | 22,908 |
| `go-test-first` | 62,232 | 71,398 | 93,488 |
| `js-has-own` | 63,796 | 59,195 | 41,678 |
| `js-includes` | 105,773 | 81,760 | 62,027 |
| `js-on-error` | 128,224 | 57,757 | 115,976 |
| `js-strict-equal` | 210,551 | 72,892 | 414,036 |
| `js-test-fail` | 154,949 | 84,104 | 51,444 |
| `js-throw-error` | 46,209 | 26,822 | 55,303 |

## Every item: time waiting for the model in ms

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 27,120 | 28,878 | 34,466 |
| `go-expected-first` | 23,972 | 23,328 | 40,645 |
| `go-insert-route` | 8,878 | 7,981 | 9,058 |
| `go-ioutil` | 10,734 | 11,310 | 11,339 |
| `go-new-request` | 8,161 | 9,897 | 10,630 |
| `go-replace-all` | 8,964 | 8,552 | 9,924 |
| `go-test-first` | 20,240 | 25,237 | 43,932 |
| `js-has-own` | 14,018 | 15,155 | 11,621 |
| `js-includes` | 14,336 | 15,126 | 28,172 |
| `js-on-error` | 22,930 | 27,824 | 43,808 |
| `js-strict-equal` | 28,978 | 29,593 | 38,664 |
| `js-test-fail` | 38,664 | 41,637 | 45,511 |
| `js-throw-error` | 9,440 | 14,083 | 11,442 |

## Every item: time of the model at work in ms

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 20,018 | 21,575 | 26,706 |
| `go-expected-first` | 15,898 | 16,019 | 30,716 |
| `go-insert-route` | 5,806 | 5,140 | 5,604 |
| `go-ioutil` | 6,940 | 7,391 | 7,209 |
| `go-new-request` | 5,124 | 6,350 | 6,817 |
| `go-replace-all` | 4,040 | 3,861 | 5,036 |
| `go-test-first` | 14,962 | 17,892 | 32,267 |
| `js-has-own` | 9,753 | 10,558 | 8,170 |
| `js-includes` | 10,405 | 11,029 | 20,123 |
| `js-on-error` | 17,428 | 22,306 | 34,254 |
| `js-strict-equal` | 22,120 | 21,836 | 28,064 |
| `js-test-fail` | 29,112 | 32,629 | 37,207 |
| `js-throw-error` | 5,812 | 9,355 | 7,690 |

## Every item: reasoning calls

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 5.75 | 6.25 | 7 |
| `go-expected-first` | 5.5 | 5.75 | 8.25 |
| `go-insert-route` | 2.25 | 2.25 | 2.25 |
| `go-ioutil` | 2.75 | 3 | 3 |
| `go-new-request` | 2 | 3 | 2.75 |
| `go-replace-all` | 2.25 | 2.25 | 2.5 |
| `go-test-first` | 4.25 | 5 | 11.5 |
| `js-has-own` | 3.75 | 4.25 | 3 |
| `js-includes` | 3.5 | 3.75 | 6.75 |
| `js-on-error` | 4.75 | 5.25 | 9.5 |
| `js-strict-equal` | 6.75 | 7.25 | 10 |
| `js-test-fail` | 8.25 | 8 | 7.75 |
| `js-throw-error` | 2.75 | 4.25 | 3.25 |

## Every item: requests

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 7.25 | 7.5 | 8.25 |
| `go-expected-first` | 8 | 7.25 | 10 |
| `go-insert-route` | 3.25 | 3.25 | 3.5 |
| `go-ioutil` | 4 | 4.25 | 4.25 |
| `go-new-request` | 3.25 | 4 | 4 |
| `go-replace-all` | 4 | 4 | 4.25 |
| `go-test-first` | 5.5 | 6.75 | 12.5 |
| `js-has-own` | 4.75 | 5.25 | 4 |
| `js-includes` | 4.5 | 4.75 | 8.25 |
| `js-on-error` | 6 | 6.25 | 10.5 |
| `js-strict-equal` | 8 | 8.5 | 11.25 |
| `js-test-fail` | 11 | 10 | 9 |
| `js-throw-error` | 4 | 5.5 | 4.25 |

## Every item: tool calls

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 6.25 | 6.5 | 7.25 |
| `go-expected-first` | 7 | 6.25 | 9 |
| `go-insert-route` | 2.25 | 2.25 | 2.5 |
| `go-ioutil` | 3 | 3.25 | 3.25 |
| `go-new-request` | 2.25 | 3 | 3 |
| `go-replace-all` | 3 | 3 | 3.25 |
| `go-test-first` | 4.5 | 6.25 | 11.5 |
| `js-has-own` | 3.75 | 4.25 | 3 |
| `js-includes` | 3.5 | 3.75 | 7.75 |
| `js-on-error` | 5 | 5.25 | 9.5 |
| `js-strict-equal` | 7 | 7.5 | 10.25 |
| `js-test-fail` | 10 | 9.25 | 8 |
| `js-throw-error` | 3 | 4.5 | 3.25 |

## Every item: commands that asked the internet

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 1 | 0.5 | 1 |
| `go-expected-first` | 0 | 0 | 0 |
| `go-insert-route` | 0 | 0 | 0 |
| `go-ioutil` | 0 | 0 | 0 |
| `go-new-request` | 0 | 0 | 0 |
| `go-replace-all` | 1 | 1 | 1.25 |
| `go-test-first` | 0 | 0 | 0 |
| `js-has-own` | 1 | 0.75 | 0.5 |
| `js-includes` | 1 | 1.25 | 0.75 |
| `js-on-error` | 1 | 0.25 | 0.75 |
| `js-strict-equal` | 1.25 | 0.75 | 1.25 |
| `js-test-fail` | 1 | 0.25 | 0 |
| `js-throw-error` | 0.5 | 0.25 | 1 |

## Every item: fresh input tokens

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 41,122 | 41,180 | 39,786 |
| `go-expected-first` | 30,193 | 27,171 | 36,370 |
| `go-insert-route` | 26,036 | 25,055 | 25,470 |
| `go-ioutil` | 22,347 | 22,246 | 23,068 |
| `go-new-request` | 27,986 | 28,474 | 27,852 |
| `go-replace-all` | 20,371 | 20,753 | 21,038 |
| `go-test-first` | 29,762 | 33,121 | 36,862 |
| `js-has-own` | 25,698 | 25,704 | 23,478 |
| `js-includes` | 29,942 | 28,239 | 32,313 |
| `js-on-error` | 38,019 | 41,227 | 51,545 |
| `js-strict-equal` | 30,674 | 27,376 | 39,317 |
| `js-test-fail` | 38,284 | 40,152 | 45,771 |
| `js-throw-error` | 25,030 | 25,669 | 27,606 |

## Every item: cached input tokens

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 207,697 | 214,567 | 221,478 |
| `go-expected-first` | 172,376 | 140,485 | 260,074 |
| `go-insert-route` | 47,648 | 45,558 | 51,882 |
| `go-ioutil` | 56,904 | 63,532 | 63,860 |
| `go-new-request` | 50,334 | 71,308 | 68,846 |
| `go-replace-all` | 55,586 | 56,436 | 62,204 |
| `go-test-first` | 106,465 | 149,068 | 339,754 |
| `js-has-own` | 80,743 | 93,646 | 59,992 |
| `js-includes` | 75,634 | 84,943 | 194,399 |
| `js-on-error` | 143,736 | 154,553 | 354,114 |
| `js-strict-equal` | 182,135 | 175,272 | 323,431 |
| `js-test-fail` | 303,545 | 260,624 | 268,284 |
| `js-throw-error` | 62,800 | 106,251 | 72,906 |

## Every item: output tokens

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 3,504 | 3,647 | 4,344 |
| `go-expected-first` | 3,286 | 3,237 | 5,607 |
| `go-insert-route` | 1,039 | 927.25 | 1,028 |
| `go-ioutil` | 1,294 | 1,323 | 1,352 |
| `go-new-request` | 1,010 | 1,188 | 1,252 |
| `go-replace-all` | 1,028 | 992.75 | 1,138 |
| `go-test-first` | 2,770 | 3,438 | 5,708 |
| `js-has-own` | 1,830 | 1,924 | 1,498 |
| `js-includes` | 1,874 | 1,982 | 3,556 |
| `js-on-error` | 3,165 | 3,958 | 5,805 |
| `js-strict-equal` | 3,897 | 3,845 | 4,935 |
| `js-test-fail` | 5,306 | 5,857 | 6,299 |
| `js-throw-error` | 1,063 | 1,690 | 1,333 |

## Every item: thinking tokens

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 1,292 | 1,460 | 1,721 |
| `go-expected-first` | 619.25 | 697.25 | 1,773 |
| `go-insert-route` | 330.25 | 340.25 | 378.5 |
| `go-ioutil` | 435.5 | 365 | 468.25 |
| `go-new-request` | 300.75 | 396.75 | 497.25 |
| `go-replace-all` | 196 | 216.5 | 362.75 |
| `go-test-first` | 811.75 | 1,014 | 2,164 |
| `js-has-own` | 571 | 566 | 423 |
| `js-includes` | 526 | 680.5 | 1,366 |
| `js-on-error` | 930.25 | 1,198 | 2,536 |
| `js-strict-equal` | 950 | 1,110 | 1,658 |
| `js-test-fail` | 1,250 | 1,625 | 2,090 |
| `js-throw-error` | 323.25 | 475.25 | 513.5 |

## Every item: right

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 4 of 4 | 4 of 4 | 4 of 4 |
| `go-expected-first` | 4 of 4 | 4 of 4 | 4 of 4 |
| `go-insert-route` | 3 of 4 | 4 of 4 | 4 of 4 |
| `go-ioutil` | 3 of 4 | 3 of 4 | 3 of 4 |
| `go-new-request` | 4 of 4 | 4 of 4 | 4 of 4 |
| `go-replace-all` | 4 of 4 | 4 of 4 | 4 of 4 |
| `go-test-first` | 4 of 4 | 3 of 4 | 4 of 4 |
| `js-has-own` | 4 of 4 | 4 of 4 | 4 of 4 |
| `js-includes` | 3 of 4 | 4 of 4 | 4 of 4 |
| `js-on-error` | 4 of 4 | 4 of 4 | 4 of 4 |
| `js-strict-equal` | 4 of 4 | 4 of 4 | 4 of 4 |
| `js-test-fail` | 4 of 4 | 4 of 4 | 4 of 4 |
| `js-throw-error` | 4 of 4 | 4 of 4 | 4 of 4 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
