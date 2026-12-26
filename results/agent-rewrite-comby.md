# The same change in many places, with and without comby

**The idea.** Ask the same agent for the same change three times at the same moment: with nothing added, with a note about a program that does not help, and with comby and a note that it is there. A program then compares every place with the right result.

**Question.** An agent has to change one thing in 6 to 1607 places. Does comby make the whole job cheaper, and do as many jobs come out right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 13 changes with 6 to 1607 places, each in another repository |
| **Runs** | 9 to 10 per job and side, 384 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when every place is changed, nothing else is, and the code still builds and passes its tests. Spaces, line breaks and comments are not judged. |
| **Who judges** | a program: it compares each place with the result of the parser of the language, looks for changes anywhere else, and builds and tests the finished code. Where it cannot know whether a change is right, two AI models decide, and a third one where they differ |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen jobs in thirteen repositories, seven in Go and six in JavaScript or TypeScript, each asked in five wordings, with one agent, one model and one effort. All are changes that one rule can describe, which is the job the tool is made for: other work can turn out differently. The agent knows of the tool from one short note, not from a skill. In JavaScript the packages of the project are not installed, so the agent cannot run every test there. Version tested: comby 1.9.0. The computer was busy at times: all times of 39 of 128 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 31 of 128 rounds, because the processors were at work right before. Everything else of these rounds counts. In some sessions the check found a change that it does not know, and readers who did not see the side decided whether it is right: no-tool 22, other-note 18, comby 15. Rounds left out on every side, because a side loaded the library of its job from the internet: 2. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | places that were forgotten in percent | places that were forgotten in percent, typical change | changes in other places | changes in other places, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | reasoning calls | reasoning calls, typical change | requests | requests, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right: 125 of 128 (97.7%, interval 93.3% to 99.2%) | 2.0378 | the reference | 0 | the reference | 11.8667 | the reference | 1,267,107 | the reference | 245,213 | the reference | 176,857 | the reference | 55.6778 | the reference | 73.6222 | the reference | 60.8222 | the reference | 7.7333 | the reference | 387,638 | the reference | 1,544,981 | the reference | 33,300 | the reference | 9,467 | the reference |
| other-note | right: 127 of 128 (99.2%, interval 95.7% to 99.9%) | 2.0771 | +1.5% (-1.1% to +5.4%) | 0 | none in most jobs | 7.3 | none in most jobs | 1,023,413 | -14.7% (-24.8% to -1.5%) | 267,058 | +9.1% (+4.0% to +18.6%) | 193,534 | +10.0% (+4.2% to +20.3%) | 58.9556 | +6.8% (+1.3% to +13.3%) | 75.5667 | +3.5% (-1.2% to +8.6%) | 62.9667 | +4.8% (-1.1% to +11.6%) | 5.9111 | -20.7% (-56.3% to -5.0%) | 390,986 | +0.5% (-2.3% to +3.3%) | 1,593,679 | +5.5% (-2.6% to +14.6%) | 35,411 | +5.4% (+1.2% to +14.3%) | 10,697 | +12.7% (+5.1% to +19.3%) |
| comby | right: 128 of 128 (100.0%, interval 97.1% to 100.0%) | 2.3962 | +14.5% (+6.0% to +26.2%) | 0 | none in most jobs | 3.4 | none in most jobs | 1,102,034 | -11.6% (-31.8% to +7.2%) | 339,460 | +31.9% (+15.5% to +57.5%) | 251,138 | +35.1% (+16.5% to +59.4%) | 79.1444 | +33.6% (+17.6% to +68.7%) | 96.2333 | +25.8% (+12.7% to +58.4%) | 84.0444 | +31.7% (+15.7% to +69.4%) | 6.4889 | -18.7% (-58.8% to +4.3%) | 425,533 | +8.5% (+2.6% to +15.8%) | 2,368,456 | +40.8% (+19.2% to +81.9%) | 45,764 | +27.9% (+12.3% to +56.6%) | 16,500 | +58.6% (+33.6% to +101.4%) |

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

### comby vs no-tool

**Main question**, named before the recording.

**Thesis.** comby makes a change in many places cheaper than no tool.

**Verdict: increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5.**

**Use of the tool.** 119 of 128 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: comby ran in 127 sessions, and in 119 of them for more than its help or its version.

**Quality first**

- right: 128 of 128 (100.0%, interval 97.1% to 100.0%), against 125 of 128 (97.7%, interval 93.3% to 99.2%); difference +2.3 points, 95% interval -0.6 to +6.7: held on these jobs; no project has fewer right answers than before

**Evidence for the thesis**

- quality, right: held on these jobs
- cost in dollars: typically +14.5%; 95% interval: +6.0% to +26.2%

**Evidence against it, or that weakens it**

- better in 2 items, worse in 10, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0386
- time waiting for the model in ms: +31.9% (+15.5% to +57.5%), slower
- requests: +25.8% (+12.7% to +58.4%), more requests
- tool calls: +31.7% (+15.7% to +69.4%), more tool calls
- fresh input tokens: +8.5% (+2.6% to +15.8%), not proven
- cached input tokens: +40.8% (+19.2% to +81.9%), more cached input tokens
- output tokens: +27.9% (+12.3% to +56.6%), more output tokens
- thinking tokens: +58.6% (+33.6% to +101.4%), more thinking tokens

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 3 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0039 over every combination, which agrees

**What would change the answer on cost in dollars:** a coin test below 0.025 (now 0.0386).

**What this test could have seen on cost in dollars:** a real change of -21.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### comby vs other-note

**Second question.**

**Thesis.** comby makes a change in many places cheaper than a note of the same length that does not help.

**Verdict: saving not proven.**

**Use of the tool.** 119 of 128 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: comby ran in 127 sessions, and in 119 of them for more than its help or its version.

**Quality first**

- right: 128 of 128 (100.0%, interval 97.1% to 100.0%), against 127 of 128 (99.2%, interval 95.7% to 99.9%); difference +0.8 points, 95% interval -2.2 to +4.3: held on these jobs; no project has fewer right answers than before

**Evidence for the thesis**

- quality, right: held on these jobs
- cost in dollars: typically +12.8%; 95% interval: +4.1% to +24.0%

**Evidence against it, or that weakens it**

- better in 3 items, worse in 10, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0923
- time waiting for the model in ms: +21.0% (+5.4% to +44.7%), not proven
- requests: +21.5% (+6.5% to +50.4%), not proven
- tool calls: +25.5% (+7.4% to +59.9%), not proven
- fresh input tokens: +7.9% (+1.4% to +15.2%), not proven
- cached input tokens: +33.3% (+9.7% to +75.4%), not proven
- output tokens: +21.5% (+7.9% to +44.0%), not proven
- thinking tokens: +41.2% (+20.4% to +75.1%), more thinking tokens

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 10 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0107 over every combination, which **disagrees**
- ask all 2 second questions of this test at once: the coin test becomes 0.1846

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -16.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### other-note vs no-tool

**Second question.**

**Thesis.** A note that does not help changes nothing by itself.

**Verdict: saving not proven.**

**Quality first**

- right: 127 of 128 (99.2%, interval 95.7% to 99.9%), against 125 of 128 (97.7%, interval 93.3% to 99.2%); difference +1.6 points, 95% interval -2.2 to +6.0: held on these jobs; no project has fewer right answers than before

**Evidence for the thesis**

- quality, right: held on these jobs
- cost in dollars: typically +1.5%; 95% interval: -1.1% to +5.4%

**Evidence against it, or that weakens it**

- better in 3 items, worse in 6, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.5078
- 4 of 13 items changed by less than that; the median change is +0.9%
- time waiting for the model in ms: +9.1% (+4.0% to +18.6%), not proven
- requests: +3.5% (-1.2% to +8.6%), not proven
- tool calls: +4.8% (-1.1% to +11.6%), not proven
- fresh input tokens: +0.5% (-2.3% to +3.3%), not proven
- cached input tokens: +5.5% (-2.6% to +14.6%), not proven
- output tokens: +5.4% (+1.2% to +14.3%), not proven
- thinking tokens: +12.7% (+5.1% to +19.3%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.3000 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.5078

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -9.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| comby vs no-tool | right | 125 of 128 (97.7%, interval 93.3% to 99.2%) | 128 of 128 (100.0%, interval 97.1% to 100.0%) | +2.3 points, 95% interval -0.6 to +6.7 | 3 / 0 / 10 | 0.2500 | **held on these jobs** |
| comby vs other-note | right | 127 of 128 (99.2%, interval 95.7% to 99.9%) | 128 of 128 (100.0%, interval 97.1% to 100.0%) | +0.8 points, 95% interval -2.2 to +4.3 | 1 / 0 / 12 | 1.0000 | **held on these jobs** |
| other-note vs no-tool | right | 125 of 128 (97.7%, interval 93.3% to 99.2%) | 127 of 128 (99.2%, interval 95.7% to 99.9%) | +1.6 points, 95% interval -2.2 to +6.0 | 2 / 0 / 11 | 0.6250 | **held on these jobs** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| comby vs no-tool | cost | 0.1604 | 0.1838 | **+14.6%** | +4.6% to +25.5% | 0 | more per right result |
| comby vs no-tool | time | 99,570 | 84,661 | **-15.0%** | -29.5% to +2.6% | 0 | not proven |
| comby vs other-note | cost | 0.1609 | 0.1838 | **+14.2%** | +3.8% to +25.7% | 0 | more per right result |
| comby vs other-note | time | 79,225 | 84,661 | **+6.9%** | -9.0% to +25.5% | 0 | not proven |
| other-note vs no-tool | cost | 0.1604 | 0.1609 | **+0.4%** | -4.4% to +5.3% | 0 | not proven |
| other-note vs no-tool | time | 99,570 | 79,225 | **-20.4%** | -31.4% to -7.6% | 0 | less per right result |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, comby vs no-tool: only comby: none; only no-tool: none.

Jobs that only one side ever got right, comby vs other-note: only comby: none; only other-note: none.

Jobs that only one side ever got right, other-note vs no-tool: only other-note: none; only no-tool: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| comby vs no-tool | -2.4% | +14.6% | +32.5% | **+8.9%** | +3.9% to +14.6% | 13 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| comby vs no-tool | cost in dollars | 2.0378 | 2.3962 | +17.6% | +10.7% | +14.5% | +6.0% to +26.2% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| comby vs no-tool | places that were forgotten in percent | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| comby vs no-tool | changes in other places | 11.8667 | 3.4 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| comby vs no-tool | total time in ms | 1,267,107 | 1,102,034 | -13.0% | -1.7% | -11.6% | -31.8% to +7.2% | 7 / 5 / 1 | 0.7744 | 0 | not asked |
| comby vs no-tool | time waiting for the model in ms | 245,213 | 339,460 | +38.4% | +24.9% | +31.9% | +15.5% to +57.5% | 1 / 12 / 0 | 0.0034 | 0 | slower |
| comby vs no-tool | time of the model at work in ms | 176,857 | 251,138 | +42.0% | +34.6% | +35.1% | +16.5% to +59.4% | 1 / 12 / 0 | 0.0034 | 0 | not asked |
| comby vs no-tool | reasoning calls | 55.6778 | 79.1444 | +42.1% | +27.3% | +33.6% | +17.6% to +68.7% | 1 / 12 / 0 | 0.0034 | 0 | not asked |
| comby vs no-tool | requests | 73.6222 | 96.2333 | +30.7% | +17.1% | +25.8% | +12.7% to +58.4% | 1 / 12 / 0 | 0.0034 | 0 | more requests |
| comby vs no-tool | tool calls | 60.8222 | 84.0444 | +38.2% | +22.6% | +31.7% | +15.7% to +69.4% | 1 / 12 / 0 | 0.0034 | 0 | more tool calls |
| comby vs no-tool | commands that asked the internet | 7.7333 | 6.4889 | -16.1% | 0.0% | -18.7% | -58.8% to +4.3% | 6 / 2 / 5 | 0.2891 | 0 | not asked |
| comby vs no-tool | fresh input tokens | 387,638 | 425,533 | +9.8% | +7.7% | +8.5% | +2.6% to +15.8% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| comby vs no-tool | cached input tokens | 1,544,981 | 2,368,456 | +53.3% | +32.3% | +40.8% | +19.2% to +81.9% | 1 / 11 / 1 | 0.0063 | 0 | more cached input tokens |
| comby vs no-tool | output tokens | 33,300 | 45,764 | +37.4% | +19.8% | +27.9% | +12.3% to +56.6% | 1 / 12 / 0 | 0.0034 | 0 | more output tokens |
| comby vs no-tool | thinking tokens | 9,467 | 16,500 | +74.3% | +47.1% | +58.6% | +33.6% to +101.4% | 0 / 12 / 1 | 0.0005 | 0 | more thinking tokens |
| comby vs other-note | cost in dollars | 2.0771 | 2.3962 | +15.4% | +8.6% | +12.8% | +4.1% to +24.0% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| comby vs other-note | places that were forgotten in percent | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| comby vs other-note | changes in other places | 7.3 | 3.4 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| comby vs other-note | total time in ms | 1,023,413 | 1,102,034 | +7.7% | +3.0% | +3.2% | -14.2% to +21.9% | 5 / 8 / 0 | 0.5811 | 0 | not asked |
| comby vs other-note | time waiting for the model in ms | 267,058 | 339,460 | +27.1% | +15.5% | +21.0% | +5.4% to +44.7% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| comby vs other-note | time of the model at work in ms | 193,534 | 251,138 | +29.8% | +12.3% | +22.9% | +6.4% to +46.4% | 2 / 11 / 0 | 0.0225 | 0 | not asked |
| comby vs other-note | reasoning calls | 58.9556 | 79.1444 | +34.2% | +10.8% | +25.0% | +8.0% to +59.3% | 2 / 11 / 0 | 0.0225 | 0 | not asked |
| comby vs other-note | requests | 75.5667 | 96.2333 | +27.3% | +13.2% | +21.5% | +6.5% to +50.4% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| comby vs other-note | tool calls | 62.9667 | 84.0444 | +33.5% | +18.2% | +25.5% | +7.4% to +59.9% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| comby vs other-note | commands that asked the internet | 5.9111 | 6.4889 | +9.8% | 0.0% | -9.0% | -53.1% to +20.5% | 3 / 3 / 7 | 1.0000 | 0 | not asked |
| comby vs other-note | fresh input tokens | 390,986 | 425,533 | +8.8% | +8.4% | +7.9% | +1.4% to +15.2% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| comby vs other-note | cached input tokens | 1,593,679 | 2,368,456 | +48.6% | +16.5% | +33.3% | +9.7% to +75.4% | 2 / 9 / 2 | 0.0654 | 0 | not proven |
| comby vs other-note | output tokens | 35,411 | 45,764 | +29.2% | +9.4% | +21.5% | +7.9% to +44.0% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| comby vs other-note | thinking tokens | 10,697 | 16,500 | +54.3% | +31.4% | +41.2% | +20.4% to +75.1% | 1 / 12 / 0 | 0.0034 | 0 | more thinking tokens |
| other-note vs no-tool | cost in dollars | 2.0378 | 2.0771 | +1.9% | +0.9% | +1.5% | -1.1% to +5.4% | 3 / 6 / 4 | 0.5078 | 0 | not proven |
| other-note vs no-tool | places that were forgotten in percent | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| other-note vs no-tool | changes in other places | 11.8667 | 7.3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| other-note vs no-tool | total time in ms | 1,267,107 | 1,023,413 | -19.2% | -11.0% | -14.7% | -24.8% to -1.5% | 10 / 2 / 1 | 0.0386 | 0 | not asked |
| other-note vs no-tool | time waiting for the model in ms | 245,213 | 267,058 | +8.9% | +6.5% | +9.1% | +4.0% to +18.6% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| other-note vs no-tool | time of the model at work in ms | 176,857 | 193,534 | +9.4% | +6.1% | +10.0% | +4.2% to +20.3% | 2 / 11 / 0 | 0.0225 | 0 | not asked |
| other-note vs no-tool | reasoning calls | 55.6778 | 58.9556 | +5.9% | +5.1% | +6.8% | +1.3% to +13.3% | 3 / 10 / 0 | 0.0923 | 0 | not asked |
| other-note vs no-tool | requests | 73.6222 | 75.5667 | +2.6% | +2.4% | +3.5% | -1.2% to +8.6% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| other-note vs no-tool | tool calls | 60.8222 | 62.9667 | +3.5% | +3.2% | +4.8% | -1.1% to +11.6% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| other-note vs no-tool | commands that asked the internet | 7.7333 | 5.9111 | -23.6% | 0.0% | -20.7% | -56.3% to -5.0% | 6 / 1 / 6 | 0.1250 | 0 | not asked |
| other-note vs no-tool | fresh input tokens | 387,638 | 390,986 | +0.9% | +0.5% | +0.5% | -2.3% to +3.3% | 6 / 5 / 2 | 1.0000 | 0 | not proven |
| other-note vs no-tool | cached input tokens | 1,544,981 | 1,593,679 | +3.2% | +4.1% | +5.5% | -2.6% to +14.6% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| other-note vs no-tool | output tokens | 33,300 | 35,411 | +6.3% | +2.4% | +5.4% | +1.2% to +14.3% | 2 / 9 / 2 | 0.0654 | 0 | not proven |
| other-note vs no-tool | thinking tokens | 9,467 | 10,697 | +13.0% | +11.9% | +12.7% | +5.1% to +19.3% | 1 / 11 / 1 | 0.0063 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: comby vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.8107 | 0.9351 | +15.3% | +15.2% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 4 | 3.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-many | total time in ms | 4 | 4 | 647,683 | 551,217 | -14.9% | -16.9% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 125,268 | 157,861 | +26.0% | +26.4% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 94,860 | 122,112 | +28.7% | +29.4% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 25.8 | 33 | +27.9% | +27.3% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 32.6 | 38.6 | +18.4% | +18.0% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 28.6 | 34.8 | +21.7% | +21.2% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 2.8 | 1.6 | -42.9% | -48.2% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 139,868 | 153,869 | +10.0% | +10.1% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 800,517 | 1,037,870 | +29.6% | +28.4% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 17,128 | 21,598 | +26.1% | +25.7% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 4,824 | 7,211 | +49.5% | +50.8% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.751 | 0.9374 | +24.8% | +18.8% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 7.4667 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 392,621 | 409,421 | +4.3% | +8.1% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 72,075 | 118,293 | +64.1% | +46.5% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 51,240 | 86,653 | +69.1% | +47.8% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 17.3778 | 29.9444 | +72.3% | +47.8% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 23.5222 | 36.0333 | +53.2% | +39.1% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 18.7222 | 31.1444 | +66.4% | +47.2% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 2.1333 | 2.1889 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 150,954 | 170,313 | +12.8% | +10.3% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 469,129 | 934,040 | +99.1% | +62.4% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 10,041 | 16,290 | +62.2% | +38.6% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 2,917 | 6,454 | +121.2% | +77.4% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.476 | 0.5237 | +10.0% | +8.6% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.4 | 0.3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 226,803 | 141,396 | -37.7% | -27.0% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 47,871 | 63,307 | +32.2% | +21.1% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 30,757 | 42,373 | +37.8% | +26.2% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 12.5 | 16.2 | +29.6% | +23.7% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 17.5 | 21.6 | +23.4% | +18.5% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 13.5 | 18.1 | +34.1% | +24.6% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 2.8 | 2.7 | -3.6% | -5.5% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 96,816 | 101,351 | +4.7% | +4.5% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 275,334 | 396,546 | +44.0% | +29.8% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 6,131 | 7,876 | +28.5% | +17.8% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,727 | 2,836 | +64.2% | +45.4% | too few items | too few to tell | not measured |

## By group: comby vs other-note

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.827 | 0.9351 | +13.1% | +13.8% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 4.1 | 3.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-many | total time in ms | 4 | 4 | 499,403 | 551,217 | +10.4% | +5.3% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 133,855 | 157,861 | +17.9% | +19.0% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 101,015 | 122,112 | +20.9% | +21.9% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 27.2 | 33 | +21.3% | +20.7% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 33 | 38.6 | +17.0% | +16.8% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 29.2 | 34.8 | +19.2% | +19.2% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 1.5 | 1.6 | +6.7% | -35.3% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 141,592 | 153,869 | +8.7% | +9.6% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 809,620 | 1,037,870 | +28.2% | +28.2% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 17,982 | 21,598 | +20.1% | +20.5% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 5,378 | 7,211 | +34.1% | +36.8% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.7759 | 0.9374 | +20.8% | +15.3% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 2.8 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 341,639 | 409,421 | +19.8% | +20.3% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 83,413 | 118,293 | +41.8% | +26.0% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 60,026 | 86,653 | +44.4% | +25.9% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 18.9556 | 29.9444 | +58.0% | +33.2% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 24.8667 | 36.0333 | +44.9% | +29.4% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 20.0667 | 31.1444 | +55.2% | +33.5% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 1.6111 | 2.1889 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 153,221 | 170,313 | +11.2% | +9.0% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 502,668 | 934,040 | +85.8% | +43.6% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 11,285 | 16,290 | +44.3% | +25.5% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 3,435 | 6,454 | +87.9% | +49.6% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.4742 | 0.5237 | +10.4% | +8.7% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.4 | 0.3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 182,371 | 141,396 | -22.5% | -16.4% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 49,789 | 63,307 | +27.1% | +17.0% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 32,493 | 42,373 | +30.4% | +20.2% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 12.8 | 16.2 | +26.6% | +19.7% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 17.7 | 21.6 | +22.0% | +17.0% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 13.7 | 18.1 | +32.1% | +22.5% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 2.8 | 2.7 | -3.6% | -4.5% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 96,173 | 101,351 | +5.4% | +4.9% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 281,391 | 396,546 | +40.9% | +26.3% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 6,144 | 7,876 | +28.2% | +17.9% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,884 | 2,836 | +50.5% | +35.8% | too few items | too few to tell | not measured |

## By group: other-note vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-many | cost in dollars | 4 | 4 | 0.8107 | 0.827 | +2.0% | +1.3% | too few items | too few to tell | not measured |
| rewrite-many | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-many | changes in other places | 4 | 4 | 4 | 4.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-many | total time in ms | 4 | 4 | 647,683 | 499,403 | -22.9% | -21.5% | too few items | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 4 | 4 | 125,268 | 133,855 | +6.9% | +6.2% | too few items | too few to tell | not measured |
| rewrite-many | time of the model at work in ms | 4 | 4 | 94,860 | 101,015 | +6.5% | +6.1% | too few items | not asked | not measured |
| rewrite-many | reasoning calls | 4 | 4 | 25.8 | 27.2 | +5.4% | +5.4% | too few items | not asked | not measured |
| rewrite-many | requests | 4 | 4 | 32.6 | 33 | +1.2% | +1.0% | too few items | too few to tell | not measured |
| rewrite-many | tool calls | 4 | 4 | 28.6 | 29.2 | +2.1% | +1.7% | too few items | too few to tell | not measured |
| rewrite-many | commands that asked the internet | 4 | 4 | 2.8 | 1.5 | -46.4% | -44.9% | too few items | not asked | not measured |
| rewrite-many | fresh input tokens | 4 | 4 | 139,868 | 141,592 | +1.2% | +0.5% | too few items | too few to tell | not measured |
| rewrite-many | cached input tokens | 4 | 4 | 800,517 | 809,620 | +1.1% | 0.0% | too few items | too few to tell | not measured |
| rewrite-many | output tokens | 4 | 4 | 17,128 | 17,982 | +5.0% | +4.3% | too few items | too few to tell | not measured |
| rewrite-many | thinking tokens | 4 | 4 | 4,824 | 5,378 | +11.5% | +10.1% | too few items | too few to tell | not measured |
| rewrite-some | cost in dollars | 5 | 5 | 0.751 | 0.7759 | +3.3% | +3.1% | too few items | too few to tell | not measured |
| rewrite-some | places that were forgotten in percent | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| rewrite-some | changes in other places | 5 | 5 | 7.4667 | 2.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | total time in ms | 5 | 5 | 392,621 | 341,639 | -13.0% | -10.2% | too few items | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 5 | 5 | 72,075 | 83,413 | +15.7% | +16.3% | too few items | too few to tell | not measured |
| rewrite-some | time of the model at work in ms | 5 | 5 | 51,240 | 60,026 | +17.1% | +17.4% | too few items | not asked | not measured |
| rewrite-some | reasoning calls | 5 | 5 | 17.3778 | 18.9556 | +9.1% | +11.0% | too few items | not asked | not measured |
| rewrite-some | requests | 5 | 5 | 23.5222 | 24.8667 | +5.7% | +7.4% | too few items | too few to tell | not measured |
| rewrite-some | tool calls | 5 | 5 | 18.7222 | 20.0667 | +7.2% | +10.0% | too few items | too few to tell | not measured |
| rewrite-some | commands that asked the internet | 5 | 5 | 2.1333 | 1.6111 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 5 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 5 | 5 | 150,954 | 153,221 | +1.5% | +1.3% | too few items | too few to tell | not measured |
| rewrite-some | cached input tokens | 5 | 5 | 469,129 | 502,668 | +7.1% | +12.6% | too few items | too few to tell | not measured |
| rewrite-some | output tokens | 5 | 5 | 10,041 | 11,285 | +12.4% | +10.8% | too few items | too few to tell | not measured |
| rewrite-some | thinking tokens | 5 | 5 | 2,917 | 3,435 | +17.8% | +19.0% | too few items | too few to tell | not measured |
| rewrite-few | cost in dollars | 4 | 4 | 0.476 | 0.4742 | -0.4% | -0.1% | too few items | too few to tell | not measured |
| rewrite-few | places that were forgotten in percent | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| rewrite-few | changes in other places | 4 | 4 | 0.4 | 0.4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| rewrite-few | total time in ms | 4 | 4 | 226,803 | 182,371 | -19.6% | -13.2% | too few items | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 4 | 4 | 47,871 | 49,789 | +4.0% | +3.6% | too few items | too few to tell | not measured |
| rewrite-few | time of the model at work in ms | 4 | 4 | 30,757 | 32,493 | +5.6% | +5.2% | too few items | not asked | not measured |
| rewrite-few | reasoning calls | 4 | 4 | 12.5 | 12.8 | +2.4% | +3.2% | too few items | not asked | not measured |
| rewrite-few | requests | 4 | 4 | 17.5 | 17.7 | +1.1% | +1.2% | too few items | too few to tell | not measured |
| rewrite-few | tool calls | 4 | 4 | 13.5 | 13.7 | +1.5% | +1.6% | too few items | too few to tell | not measured |
| rewrite-few | commands that asked the internet | 4 | 4 | 2.8 | 2.8 | 0.0% | -0.9% | too few items | not asked | not measured |
| rewrite-few | fresh input tokens | 4 | 4 | 96,816 | 96,173 | -0.7% | -0.4% | too few items | too few to tell | not measured |
| rewrite-few | cached input tokens | 4 | 4 | 275,334 | 281,391 | +2.2% | +2.6% | too few items | too few to tell | not measured |
| rewrite-few | output tokens | 4 | 4 | 6,131 | 6,144 | +0.2% | 0.0% | too few items | too few to tell | not measured |
| rewrite-few | thinking tokens | 4 | 4 | 1,727 | 1,884 | +9.1% | +7.9% | too few items | too few to tell | not measured |

## Every item: cost in dollars

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 0.221614 | 0.230015 | 0.216063 |
| `go-expected-first` | 0.177799 | 0.166506 | 0.206781 |
| `go-insert-route` | 0.11608 | 0.115699 | 0.120414 |
| `go-ioutil` | 0.107386 | 0.106514 | 0.115622 |
| `go-new-request` | 0.131449 | 0.133827 | 0.130267 |
| `go-replace-all` | 0.0982899 | 0.101191 | 0.105344 |
| `go-test-first` | 0.162466 | 0.180246 | 0.233328 |
| `js-has-own` | 0.125814 | 0.126989 | 0.119711 |
| `js-includes` | 0.144545 | 0.139501 | 0.183053 |
| `js-on-error` | 0.215066 | 0.216866 | 0.313989 |
| `js-strict-equal` | 0.193264 | 0.187524 | 0.248333 |
| `js-test-fail` | 0.217999 | 0.242975 | 0.263915 |
| `js-throw-error` | 0.125987 | 0.129265 | 0.139414 |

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
| `go-any` | 4 | 4.1 | 3.1 |
| `go-expected-first` | 0 | 0 | 0 |
| `go-insert-route` | 4.66667 | 0 | 0 |
| `go-ioutil` | 0.4 | 0.4 | 0.3 |
| `go-new-request` | 0 | 0 | 0 |
| `go-replace-all` | 0 | 0 | 0 |
| `go-test-first` | 2.8 | 2.8 | 0 |
| `js-has-own` | 0 | 0 | 0 |
| `js-includes` | 0 | 0 | 0 |
| `js-on-error` | 0 | 0 | 0 |
| `js-strict-equal` | 0 | 0 | 0 |
| `js-test-fail` | 0 | 0 | 0 |
| `js-throw-error` | 0 | 0 | 0 |

## Every item: total time in ms

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 195,089 | 175,306 | 170,718 |
| `go-expected-first` | 63,178 | 57,990 | 77,683 |
| `go-insert-route` | 69,712 | 62,050 | 69,861 |
| `go-ioutil` | 22,186 | 22,151 | 23,967 |
| `go-new-request` | 23,443 | 26,972 | 26,077 |
| `go-replace-all` | 27,605 | 26,355 | 27,148 |
| `go-test-first` | 79,678 | 101,903 | 124,701 |
| `js-has-own` | 65,682 | 55,579 | 32,658 |
| `js-includes` | 111,330 | 78,286 | 57,624 |
| `js-on-error` | 155,132 | 110,567 | 113,890 |
| `js-strict-equal` | 282,408 | 195,230 | 250,845 |
| `js-test-fail` | 107,008 | 70,877 | 51,971 |
| `js-throw-error` | 64,655 | 40,147 | 74,892 |

## Every item: time waiting for the model in ms

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 27,442 | 29,221 | 32,378 |
| `go-expected-first` | 25,872 | 27,015 | 37,101 |
| `go-insert-route` | 8,744 | 8,593 | 10,145 |
| `go-ioutil` | 10,959 | 11,188 | 12,012 |
| `go-new-request` | 8,205 | 10,224 | 10,948 |
| `go-replace-all` | 8,873 | 8,918 | 10,302 |
| `go-test-first` | 22,224 | 24,378 | 43,211 |
| `js-has-own` | 13,858 | 15,006 | 11,620 |
| `js-includes` | 14,180 | 14,677 | 29,374 |
| `js-on-error` | 23,628 | 27,611 | 42,097 |
| `js-strict-equal` | 33,966 | 33,574 | 42,437 |
| `js-test-fail` | 37,988 | 44,046 | 45,944 |
| `js-throw-error` | 9,274 | 12,608 | 11,891 |

## Every item: time of the model at work in ms

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 20,516 | 22,313 | 24,335 |
| `go-expected-first` | 18,254 | 19,373 | 27,924 |
| `go-insert-route` | 5,559 | 5,412 | 6,076 |
| `go-ioutil` | 7,045 | 7,244 | 7,515 |
| `go-new-request` | 5,300 | 6,594 | 7,222 |
| `go-replace-all` | 3,868 | 4,020 | 5,301 |
| `go-test-first` | 16,675 | 17,636 | 32,228 |
| `js-has-own` | 9,716 | 10,595 | 8,266 |
| `js-includes` | 10,128 | 10,634 | 21,290 |
| `js-on-error` | 17,790 | 22,027 | 33,165 |
| `js-strict-equal` | 26,672 | 25,388 | 32,778 |
| `js-test-fail` | 29,418 | 33,941 | 37,075 |
| `js-throw-error` | 5,917 | 8,356 | 7,962 |

## Every item: reasoning calls

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 6.3 | 6.5 | 7.2 |
| `go-expected-first` | 5.9 | 6.2 | 7.9 |
| `go-insert-route` | 2.22222 | 2.33333 | 2.44444 |
| `go-ioutil` | 2.9 | 3.1 | 3.3 |
| `go-new-request` | 2.4 | 2.9 | 2.7 |
| `go-replace-all` | 2.2 | 2.4 | 2.8 |
| `go-test-first` | 4.3 | 4.9 | 11 |
| `js-has-own` | 3.6 | 3.7 | 3.3 |
| `js-includes` | 3.8 | 3.6 | 6.8 |
| `js-on-error` | 5.55556 | 5.22222 | 10 |
| `js-strict-equal` | 7.2 | 6.9 | 9.9 |
| `js-test-fail` | 6.4 | 7.6 | 8 |
| `js-throw-error` | 2.9 | 3.6 | 3.8 |

## Every item: requests

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 7.6 | 7.6 | 8.6 |
| `go-expected-first` | 7.9 | 7.6 | 9.5 |
| `go-insert-route` | 3.22222 | 3.44444 | 4 |
| `go-ioutil` | 4.1 | 4.2 | 4.5 |
| `go-new-request` | 3.6 | 4.1 | 3.8 |
| `go-replace-all` | 4 | 4.1 | 4.5 |
| `go-test-first` | 5.6 | 6.2 | 12.1 |
| `js-has-own` | 4.6 | 4.7 | 4.3 |
| `js-includes` | 4.8 | 4.7 | 8.3 |
| `js-on-error` | 7 | 6.22222 | 11.3333 |
| `js-strict-equal` | 8.5 | 8.4 | 11.2 |
| `js-test-fail` | 8.6 | 9.4 | 9.3 |
| `js-throw-error` | 4.1 | 4.9 | 4.8 |

## Every item: tool calls

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 6.6 | 6.6 | 7.8 |
| `go-expected-first` | 6.9 | 6.6 | 8.5 |
| `go-insert-route` | 2.22222 | 2.44444 | 3 |
| `go-ioutil` | 3.1 | 3.2 | 3.5 |
| `go-new-request` | 2.6 | 3.1 | 2.8 |
| `go-replace-all` | 3 | 3.1 | 3.5 |
| `go-test-first` | 4.8 | 5.4 | 11.1 |
| `js-has-own` | 3.6 | 3.7 | 3.3 |
| `js-includes` | 3.8 | 3.7 | 7.8 |
| `js-on-error` | 6 | 5.22222 | 10.4444 |
| `js-strict-equal` | 7.5 | 7.4 | 10.2 |
| `js-test-fail` | 7.6 | 8.6 | 8.3 |
| `js-throw-error` | 3.1 | 3.9 | 3.8 |

## Every item: commands that asked the internet

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 1 | 0.6 | 0.8 |
| `go-expected-first` | 0 | 0 | 0 |
| `go-insert-route` | 0 | 0 | 0 |
| `go-ioutil` | 0 | 0 | 0 |
| `go-new-request` | 0 | 0 | 0 |
| `go-replace-all` | 1 | 1 | 1.3 |
| `go-test-first` | 0 | 0 | 0 |
| `js-has-own` | 0.8 | 0.7 | 0.7 |
| `js-includes` | 1 | 1.1 | 0.7 |
| `js-on-error` | 1.33333 | 1.11111 | 0.888889 |
| `js-strict-equal` | 1.1 | 0.8 | 0.8 |
| `js-test-fail` | 0.7 | 0.1 | 0 |
| `js-throw-error` | 0.8 | 0.5 | 1.3 |

## Every item: fresh input tokens

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 40,455 | 42,072 | 37,766 |
| `go-expected-first` | 30,770 | 28,170 | 33,153 |
| `go-insert-route` | 25,400 | 25,124 | 25,560 |
| `go-ioutil` | 22,048 | 21,808 | 23,576 |
| `go-new-request` | 28,186 | 28,338 | 27,732 |
| `go-replace-all` | 20,438 | 21,100 | 21,680 |
| `go-test-first` | 30,888 | 33,095 | 36,238 |
| `js-has-own` | 25,136 | 25,333 | 24,273 |
| `js-includes` | 29,194 | 27,931 | 31,822 |
| `js-on-error` | 39,938 | 40,502 | 52,107 |
| `js-strict-equal` | 31,927 | 31,338 | 39,562 |
| `js-test-fail` | 36,717 | 40,013 | 43,388 |
| `js-throw-error` | 26,541 | 26,162 | 28,677 |

## Every item: cached input tokens

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 215,034 | 216,218 | 216,801 |
| `go-expected-first` | 171,766 | 153,824 | 227,324 |
| `go-insert-route` | 45,740 | 50,004 | 63,706 |
| `go-ioutil` | 59,013 | 61,436 | 69,469 |
| `go-new-request` | 59,356 | 73,933 | 63,890 |
| `go-replace-all` | 55,769 | 59,067 | 68,839 |
| `go-test-first` | 114,306 | 136,709 | 319,999 |
| `js-has-own` | 76,054 | 78,716 | 68,649 |
| `js-includes` | 84,498 | 82,172 | 189,590 |
| `js-on-error` | 182,243 | 151,465 | 396,058 |
| `js-strict-equal` | 198,052 | 189,514 | 322,216 |
| `js-test-fail` | 215,664 | 250,063 | 271,529 |
| `js-throw-error` | 67,485 | 90,556 | 90,387 |

## Every item: output tokens

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 3,832 | 4,014 | 4,335 |
| `go-expected-first` | 3,757 | 3,848 | 5,148 |
| `go-insert-route` | 991.889 | 1,022 | 1,182 |
| `go-ioutil` | 1,331 | 1,316 | 1,439 |
| `go-new-request` | 1,278 | 1,310 | 1,297 |
| `go-replace-all` | 1,098 | 1,090 | 1,176 |
| `go-test-first` | 2,750 | 3,422 | 5,643 |
| `js-has-own` | 1,768 | 1,780 | 1,577 |
| `js-includes` | 1,934 | 1,958 | 3,684 |
| `js-on-error` | 3,712 | 3,974 | 6,600 |
| `js-strict-equal` | 4,579 | 4,325 | 5,791 |
| `js-test-fail` | 4,960 | 5,796 | 6,325 |
| `js-throw-error` | 1,309 | 1,558 | 1,569 |

## Every item: thinking tokens

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 1,333 | 1,508 | 1,605 |
| `go-expected-first` | 777.4 | 785.7 | 1,398 |
| `go-insert-route` | 310.889 | 343.778 | 380.667 |
| `go-ioutil` | 415.1 | 380.1 | 499.9 |
| `go-new-request` | 353 | 439.6 | 516.3 |
| `go-replace-all` | 253.8 | 284.1 | 373.3 |
| `go-test-first` | 755.9 | 946 | 2,134 |
| `js-has-own` | 527.1 | 568 | 522.3 |
| `js-includes` | 530.6 | 651.5 | 1,440 |
| `js-on-error` | 1,150 | 1,270 | 2,906 |
| `js-strict-equal` | 1,420 | 1,429 | 2,052 |
| `js-test-fail` | 1,294 | 1,655 | 2,155 |
| `js-throw-error` | 347.1 | 436 | 517 |

## Every item: right

| Item | no-tool | other-note | comby |
|---|---|---|---|
| `go-any` | 10 of 10 | 10 of 10 | 10 of 10 |
| `go-expected-first` | 10 of 10 | 10 of 10 | 10 of 10 |
| `go-insert-route` | 8 of 9 | 9 of 9 | 9 of 9 |
| `go-ioutil` | 10 of 10 | 10 of 10 | 10 of 10 |
| `go-new-request` | 10 of 10 | 10 of 10 | 10 of 10 |
| `go-replace-all` | 10 of 10 | 10 of 10 | 10 of 10 |
| `go-test-first` | 9 of 10 | 9 of 10 | 10 of 10 |
| `js-has-own` | 10 of 10 | 10 of 10 | 10 of 10 |
| `js-includes` | 9 of 10 | 10 of 10 | 10 of 10 |
| `js-on-error` | 9 of 9 | 9 of 9 | 9 of 9 |
| `js-strict-equal` | 10 of 10 | 10 of 10 | 10 of 10 |
| `js-test-fail` | 10 of 10 | 10 of 10 | 10 of 10 |
| `js-throw-error` | 10 of 10 | 10 of 10 | 10 of 10 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
