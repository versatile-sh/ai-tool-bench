# The same change in many places, with and without comby, in 24 new projects

**The idea.** Ask the same agent for the same change twice at the same moment: with nothing added, and with comby and a note that it is there. A program then compares every place with the right result.

**Question.** An agent has to change one thing in 6 to 383 places. Does the whole job cost more or less with comby, and do as many jobs come out right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 24 changes with 6 to 383 places, each in another repository and in three wordings |
| **Runs** | 3 per job and side, 144 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when every place is changed as the list says, no file is printed again in another layout, and the code still builds and passes its tests. Other changes are counted beside it. Spaces, line breaks and comments are not judged. |
| **Who judges** | a program: it compares each place with the result of the parser of the language, counts the changes anywhere else, and builds the finished code and tests it where the project can be tested without its packages |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twenty-four jobs in twenty-four repositories, twelve in Go and twelve in JavaScript or TypeScript, each asked in three wordings, with one agent, one model and one effort. All are changes that one rule can describe, which is the job the tool is made for: other work can turn out differently. In 18 of them the arguments of one function change their order. The agent knows of the tool from one short note, not from a skill. In JavaScript the packages of the project are not installed, so only one project could run its own tests there. No reader looked at the changes: a place with a text that our list does not have is not right, and a change beside the places is only counted. Version tested: comby 1.9.0. The computer was busy at times: all times of 13 of 72 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 9 of 72 rounds, because the processors were at work right before. Everything else of these rounds counts. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | places that were forgotten in percent | places that were forgotten in percent, typical change | changes in other places | changes in other places, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | reasoning calls | reasoning calls, typical change | requests | requests, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right: 64 of 72 (88.9%, interval 79.6% to 94.3%) | 3.4122 | the reference | 2.189 | the reference | 9 | the reference | 865,989 | the reference | 338,522 | the reference | 217,844 | the reference | 79.3333 | the reference | 116.667 | the reference | 94.3333 | the reference | 9.3333 | the reference | 687,427 | the reference | 2,301,326 | the reference | 43,283 | the reference | 13,253 | the reference |
| comby | right: 66 of 72 (91.7%, interval 83.0% to 96.1%) | 3.8043 | +10.2% (+3.7% to +19.6%) | 2.138 | none in most jobs | 11.6667 | none in most jobs | 855,820 | +14.4% (-6.4% to +33.0%) | 457,260 | +29.0% (+16.5% to +51.7%) | 313,840 | +38.8% (+23.2% to +66.3%) | 94.6667 | +18.5% (+4.1% to +41.1%) | 130 | +9.0% (0.0% to +23.4%) | 107 | +10.6% (0.0% to +27.3%) | 6.6667 | none in most jobs | 738,634 | +7.2% (+2.2% to +13.5%) | 2,863,874 | +16.2% (+1.6% to +39.0%) | 56,386 | +23.8% (+10.2% to +46.7%) | 21,238 | +60.6% (+36.3% to +100.4%) |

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

### comby vs no-tool

**Thesis.** A change in many places costs another amount with comby than with no tool.

**Verdict: saving not proven.**

**Use of the tool.** 69 of 72 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: comby ran in 72 sessions, and in 69 of them for more than its help or its version.

**Quality first**

- right: 66 of 72 (91.7%, interval 83.0% to 96.1%), against 64 of 72 (88.9%, interval 79.6% to 94.3%); difference +2.8 points, 95% interval -3.9 to +10.4: held on these jobs; no project has fewer right answers than before

**Evidence for the thesis**

- quality, right: held on these jobs
- cost in dollars: typically +10.2%; 95% interval: +3.7% to +19.6%

**Evidence against it, or that weakens it**

- better in 6 items, worse in 16, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 22 items at least this unevenly with probability 0.0525

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 18 of 24 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0055 in 10,000 random draws, which **disagrees**

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -13.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| comby vs no-tool | right | 64 of 72 (88.9%, interval 79.6% to 94.3%) | 66 of 72 (91.7%, interval 83.0% to 96.1%) | +2.8 points, 95% interval -3.9 to +10.4 | 2 / 0 / 22 | 0.6250 | **held on these jobs** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| comby vs no-tool | cost | 0.1599 | 0.1729 | **+8.1%** | -1.7% to +19.0% | 0 | not proven |
| comby vs no-tool | time | 40,593 | 38,901 | **-4.2%** | -29.1% to +29.6% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, comby vs no-tool: only comby: none; only no-tool: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| comby vs no-tool | -3.5% | +10.3% | +30.0% | **+6.6%** | +2.1% to +13.3% | 24 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| comby vs no-tool | cost in dollars | 3.4122 | 3.8043 | +11.5% | +8.2% | +10.2% | +3.7% to +19.6% | 6 / 16 / 2 | 0.0525 | 0 | not proven |
| comby vs no-tool | places that were forgotten in percent | 2.189 | 2.138 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 24 jobs have any) |
| comby vs no-tool | changes in other places | 9 | 11.6667 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 24 jobs have any) |
| comby vs no-tool | total time in ms | 865,989 | 855,820 | -1.2% | +14.4% | +14.4% | -6.4% to +33.0% | 3 / 20 / 1 | 0.0005 | 0 | not asked |
| comby vs no-tool | time waiting for the model in ms | 338,522 | 457,260 | +35.1% | +17.0% | +29.0% | +16.5% to +51.7% | 2 / 21 / 1 | 0.0001 | 0 | not asked |
| comby vs no-tool | time of the model at work in ms | 217,844 | 313,840 | +44.1% | +26.0% | +38.8% | +23.2% to +66.3% | 2 / 21 / 1 | 0.0001 | 0 | not asked |
| comby vs no-tool | reasoning calls | 79.3333 | 94.6667 | +19.3% | +15.5% | +18.5% | +4.1% to +41.1% | 7 / 13 / 4 | 0.2632 | 0 | not asked |
| comby vs no-tool | requests | 116.667 | 130 | +11.4% | +3.3% | +9.0% | 0.0% to +23.4% | 8 / 12 / 4 | 0.5034 | 0 | not asked |
| comby vs no-tool | tool calls | 94.3333 | 107 | +13.4% | +6.9% | +10.6% | 0.0% to +27.3% | 9 / 12 / 3 | 0.6636 | 0 | not asked |
| comby vs no-tool | commands that asked the internet | 9.3333 | 6.6667 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (10 of 24 jobs have any) |
| comby vs no-tool | fresh input tokens | 687,427 | 738,634 | +7.4% | +6.4% | +7.2% | +2.2% to +13.5% | 6 / 17 / 1 | 0.0347 | 0 | not asked |
| comby vs no-tool | cached input tokens | 2,301,326 | 2,863,874 | +24.4% | +7.9% | +16.2% | +1.6% to +39.0% | 9 / 15 / 0 | 0.3075 | 0 | not asked |
| comby vs no-tool | output tokens | 43,283 | 56,386 | +30.3% | +19.6% | +23.8% | +10.2% to +46.7% | 8 / 16 / 0 | 0.1516 | 0 | not asked |
| comby vs no-tool | thinking tokens | 13,253 | 21,238 | +60.2% | +42.4% | +60.6% | +36.3% to +100.4% | 3 / 21 / 0 | 0.0003 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: comby vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| rewrite-some | cost in dollars | 9 | 9 | 1.24 | 1.3149 | +6.0% | +6.6% | -12.7% to +18.4% | not proven | not measured |
| rewrite-some | places that were forgotten in percent | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| rewrite-some | changes in other places | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| rewrite-some | total time in ms | 9 | 9 | 230,361 | 276,735 | +20.1% | +17.5% | +7.5% to +68.2% | not asked | not measured |
| rewrite-some | time waiting for the model in ms | 9 | 9 | 113,486 | 139,024 | +22.5% | +19.6% | +6.4% to +98.3% | not asked | not measured |
| rewrite-some | time of the model at work in ms | 9 | 9 | 68,682 | 89,232 | +29.9% | +24.0% | +5.4% to +75.8% | not asked | not measured |
| rewrite-some | reasoning calls | 9 | 9 | 31.6667 | 30.3333 | -4.2% | +0.9% | -17.8% to +27.9% | not asked | not measured |
| rewrite-some | requests | 9 | 9 | 44 | 43.3333 | -1.5% | +0.8% | -11.2% to +17.0% | not asked | not measured |
| rewrite-some | tool calls | 9 | 9 | 35.3333 | 35 | -0.9% | +2.4% | -12.7% to +23.9% | not asked | not measured |
| rewrite-some | commands that asked the internet | 9 | 9 | 4 | 4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 9 jobs have any) | not measured |
| rewrite-some | fresh input tokens | 9 | 9 | 256,166 | 269,328 | +5.1% | +5.8% | -6.9% to +17.3% | not asked | not measured |
| rewrite-some | cached input tokens | 9 | 9 | 796,300 | 809,583 | +1.7% | +6.6% | -14.9% to +37.9% | not asked | not measured |
| rewrite-some | output tokens | 9 | 9 | 13,588 | 15,677 | +15.4% | +12.1% | -6.6% to +54.0% | not asked | not measured |
| rewrite-some | thinking tokens | 9 | 9 | 4,091 | 5,803 | +41.9% | +41.2% | +9.8% to +103.7% | not asked | not measured |
| rewrite-many | cost in dollars | 6 | 6 | 1.1685 | 1.3718 | +17.4% | +17.0% | -3.2% to +86.5% | not proven | not measured |
| rewrite-many | places that were forgotten in percent | 6 | 6 | 7.67 | 7.76 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| rewrite-many | changes in other places | 6 | 6 | 3 | 5.3333 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 6 jobs have any) | not measured |
| rewrite-many | total time in ms | 6 | 6 | 395,702 | 291,406 | -26.4% | -8.6% | -65.0% to +72.3% | not asked | not measured |
| rewrite-many | time waiting for the model in ms | 6 | 6 | 141,324 | 197,132 | +39.5% | +40.2% | -3.8% to +180.2% | not asked | not measured |
| rewrite-many | time of the model at work in ms | 6 | 6 | 101,811 | 146,857 | +44.2% | +47.9% | +2.5% to +194.8% | not asked | not measured |
| rewrite-many | reasoning calls | 6 | 6 | 28 | 36 | +28.6% | +28.7% | -12.4% to +138.1% | not asked | not measured |
| rewrite-many | requests | 6 | 6 | 38 | 45.6667 | +20.2% | +18.7% | -5.6% to +86.8% | not asked | not measured |
| rewrite-many | tool calls | 6 | 6 | 33 | 40 | +21.2% | +20.6% | -7.7% to +81.4% | not asked | not measured |
| rewrite-many | commands that asked the internet | 6 | 6 | 4 | 1.6667 | -58.3% | -53.7% | -100.0% to -2.7% | not asked | not measured |
| rewrite-many | fresh input tokens | 6 | 6 | 220,175 | 244,271 | +10.9% | +11.4% | -3.5% to +43.9% | not asked | not measured |
| rewrite-many | cached input tokens | 6 | 6 | 983,269 | 1,342,760 | +36.6% | +30.5% | -7.9% to +277.4% | not asked | not measured |
| rewrite-many | output tokens | 6 | 6 | 18,963 | 26,067 | +37.5% | +39.1% | -3.6% to +190.4% | not asked | not measured |
| rewrite-many | thinking tokens | 6 | 6 | 5,931 | 10,146 | +71.1% | +73.8% | +25.8% to +784.9% | not asked | not measured |
| rewrite-few | cost in dollars | 9 | 9 | 1.0037 | 1.1176 | +11.3% | +9.3% | +2.2% to +36.6% | not proven | not measured |
| rewrite-few | places that were forgotten in percent | 9 | 9 | 0.724 | 0.5291 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 9 jobs have any) | not measured |
| rewrite-few | changes in other places | 9 | 9 | 6 | 6.3333 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 9 jobs have any) | not measured |
| rewrite-few | total time in ms | 9 | 9 | 239,925 | 287,679 | +19.9% | +29.7% | +10.1% to +160.8% | not asked | not measured |
| rewrite-few | time waiting for the model in ms | 9 | 9 | 83,713 | 121,103 | +44.7% | +31.8% | +11.3% to +157.7% | not asked | not measured |
| rewrite-few | time of the model at work in ms | 9 | 9 | 47,351 | 77,751 | +64.2% | +49.0% | +22.5% to +224.5% | not asked | not measured |
| rewrite-few | reasoning calls | 9 | 9 | 19.6667 | 28.3333 | +44.1% | +31.9% | +6.9% to +127.8% | not asked | not measured |
| rewrite-few | requests | 9 | 9 | 34.6667 | 41 | +18.3% | +11.3% | -5.8% to +53.5% | not asked | not measured |
| rewrite-few | tool calls | 9 | 9 | 26 | 32 | +23.1% | +12.9% | -8.5% to +68.9% | not asked | not measured |
| rewrite-few | commands that asked the internet | 9 | 9 | 1.3333 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 9 jobs have any) | not measured |
| rewrite-few | fresh input tokens | 9 | 9 | 211,086 | 225,035 | +6.6% | +6.0% | +1.9% to +16.4% | not asked | not measured |
| rewrite-few | cached input tokens | 9 | 9 | 521,756 | 711,531 | +36.4% | +17.4% | -7.7% to +77.8% | not asked | not measured |
| rewrite-few | output tokens | 9 | 9 | 10,733 | 14,642 | +36.4% | +26.7% | +6.6% to +81.5% | not asked | not measured |
| rewrite-few | thinking tokens | 9 | 9 | 3,231 | 5,288 | +63.7% | +73.7% | +20.6% to +219.6% | not asked | not measured |

## Every item: cost in dollars

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 0.114873 | 0.134772 |
| `go-keys-early` | 0.129661 | 0.125921 |
| `go-expected-second` | 0.11385 | 0.124097 |
| `go-line-first` | 0.145517 | 0.125827 |
| `go-replace-cmp` | 0.0896426 | 0.0952328 |
| `go-path-first` | 0.105623 | 0.174415 |
| `go-replace-hjson` | 0.124097 | 0.123962 |
| `go-result-first` | 0.093254 | 0.104139 |
| `go-t-first-copier` | 0.100642 | 0.108163 |
| `go-t-first-stats` | 0.152229 | 0.136264 |
| `go-want-first` | 0.11432 | 0.144013 |
| `js-actual-first` | 0.242411 | 0.277579 |
| `go-size-first` | 0.0935468 | 0.0940249 |
| `js-container-first` | 0.176122 | 0.15439 |
| `js-includes-validator` | 0.152859 | 0.150579 |
| `js-marker-last` | 0.171379 | 0.179842 |
| `js-message-first` | 0.138277 | 0.214393 |
| `js-name-first` | 0.108026 | 0.119894 |
| `js-node-second` | 0.0975405 | 0.102961 |
| `js-offset-first` | 0.262307 | 0.247318 |
| `js-own-showdown` | 0.158726 | 0.174715 |
| `js-patch-first` | 0.257122 | 0.366773 |
| `js-strict-express` | 0.121047 | 0.153225 |
| `js-value-first` | 0.149133 | 0.171764 |

## Every item: places that were forgotten in percent

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 0 | 0 |
| `go-keys-early` | 0 | 0 |
| `go-expected-second` | 0 | 0 |
| `go-line-first` | 0 | 0 |
| `go-replace-cmp` | 0 | 0 |
| `go-path-first` | 0 | 0 |
| `go-replace-hjson` | 0 | 0 |
| `go-result-first` | 0 | 0 |
| `go-t-first-copier` | 1.75439 | 0 |
| `go-t-first-stats` | 0 | 0 |
| `go-want-first` | 0 | 0 |
| `js-actual-first` | 46.0189 | 46.5587 |
| `go-size-first` | 0 | 0 |
| `js-container-first` | 0 | 0 |
| `js-includes-validator` | 4.7619 | 4.7619 |
| `js-marker-last` | 0 | 0 |
| `js-message-first` | 0 | 0 |
| `js-name-first` | 0 | 0 |
| `js-node-second` | 0 | 0 |
| `js-offset-first` | 0 | 0 |
| `js-own-showdown` | 0 | 0 |
| `js-patch-first` | 0 | 0 |
| `js-strict-express` | 0 | 0 |
| `js-value-first` | 0 | 0 |

## Every item: changes in other places

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 0 | 0 |
| `go-keys-early` | 0 | 0 |
| `go-expected-second` | 0 | 0 |
| `go-line-first` | 0 | 0 |
| `go-replace-cmp` | 0 | 0 |
| `go-path-first` | 0 | 0 |
| `go-replace-hjson` | 0 | 0 |
| `go-result-first` | 0 | 0 |
| `go-t-first-copier` | 0 | 0 |
| `go-t-first-stats` | 0 | 0 |
| `go-want-first` | 0 | 0 |
| `js-actual-first` | 0 | 0.666667 |
| `go-size-first` | 0 | 0 |
| `js-container-first` | 0 | 0 |
| `js-includes-validator` | 6 | 6.33333 |
| `js-marker-last` | 0 | 0 |
| `js-message-first` | 0 | 0 |
| `js-name-first` | 0 | 0 |
| `js-node-second` | 0 | 0 |
| `js-offset-first` | 0 | 0 |
| `js-own-showdown` | 0 | 0 |
| `js-patch-first` | 3 | 4.66667 |
| `js-strict-express` | 0 | 0 |
| `js-value-first` | 0 | 0 |

## Every item: total time in ms

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 16,081 | 16,902 |
| `go-keys-early` | 7,913 | 10,069 |
| `go-expected-second` | 8,435 | 10,044 |
| `go-line-first` | 21,044 | 22,880 |
| `go-replace-cmp` | 6,221 | 7,576 |
| `go-path-first` | 13,556 | 30,856 |
| `go-replace-hjson` | 10,920 | 11,559 |
| `go-result-first` | 7,832 | 9,088 |
| `go-t-first-copier` | 7,180 | 12,738 |
| `go-t-first-stats` | 11,332 | 13,331 |
| `go-want-first` | 13,642 | 14,071 |
| `js-actual-first` | 70,626 | 51,450 |
| `go-size-first` | 108,836 | 117,641 |
| `js-container-first` | 65,077 | 85,566 |
| `js-includes-validator` | 66,972 | 66,327 |
| `js-marker-last` | 129,940 | 28,190 |
| `js-message-first` | 15,976 | 43,475 |
| `js-name-first` | 7,619 | 7,996 |
| `js-node-second` | 7,553 | 9,230 |
| `js-offset-first` | 110,135 | 83,739 |
| `js-own-showdown` | 37,544 | 42,363 |
| `js-patch-first` | 63,532 | 87,102 |
| `js-strict-express` | 45,133 | 50,646 |
| `js-value-first` | 12,891 | 22,982 |

## Every item: time waiting for the model in ms

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 11,788 | 12,580 |
| `go-keys-early` | 6,526 | 8,239 |
| `go-expected-second` | 7,477 | 8,713 |
| `go-line-first` | 9,808 | 10,326 |
| `go-replace-cmp` | 4,909 | 5,232 |
| `go-path-first` | 10,459 | 26,818 |
| `go-replace-hjson` | 7,895 | 8,260 |
| `go-result-first` | 6,282 | 7,618 |
| `go-t-first-copier` | 6,204 | 10,846 |
| `go-t-first-stats` | 8,126 | 9,142 |
| `go-want-first` | 11,068 | 11,857 |
| `js-actual-first` | 31,986 | 43,912 |
| `go-size-first` | 5,803 | 6,814 |
| `js-container-first` | 25,192 | 27,086 |
| `js-includes-validator` | 24,949 | 25,410 |
| `js-marker-last` | 26,146 | 24,153 |
| `js-message-first` | 14,133 | 39,620 |
| `js-name-first` | 6,949 | 6,952 |
| `js-node-second` | 6,061 | 8,591 |
| `js-offset-first` | 38,607 | 37,787 |
| `js-own-showdown` | 16,132 | 19,656 |
| `js-patch-first` | 27,601 | 56,223 |
| `js-strict-express` | 12,649 | 19,871 |
| `js-value-first` | 11,773 | 21,555 |

## Every item: time of the model at work in ms

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 6,763 | 8,060 |
| `go-keys-early` | 3,377 | 4,659 |
| `go-expected-second` | 3,562 | 4,564 |
| `go-line-first` | 5,320 | 6,082 |
| `go-replace-cmp` | 1,567 | 1,902 |
| `go-path-first` | 6,164 | 19,214 |
| `go-replace-hjson` | 3,764 | 4,216 |
| `go-result-first` | 3,025 | 4,132 |
| `go-t-first-copier` | 2,502 | 5,799 |
| `go-t-first-stats` | 4,424 | 4,951 |
| `go-want-first` | 7,091 | 8,332 |
| `js-actual-first` | 24,854 | 35,582 |
| `go-size-first` | 2,748 | 3,740 |
| `js-container-first` | 14,796 | 14,934 |
| `js-includes-validator` | 19,394 | 21,372 |
| `js-marker-last` | 19,324 | 17,942 |
| `js-message-first` | 7,956 | 27,901 |
| `js-name-first` | 3,628 | 3,141 |
| `js-node-second` | 2,833 | 4,125 |
| `js-offset-first` | 26,939 | 28,361 |
| `js-own-showdown` | 11,282 | 13,976 |
| `js-patch-first` | 21,153 | 41,098 |
| `js-strict-express` | 7,536 | 13,671 |
| `js-value-first` | 7,843 | 16,085 |

## Every item: reasoning calls

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 3.66667 | 3.33333 |
| `go-keys-early` | 1.33333 | 1.66667 |
| `go-expected-second` | 1.33333 | 2.33333 |
| `go-line-first` | 2.66667 | 2.66667 |
| `go-replace-cmp` | 1.33333 | 1.66667 |
| `go-path-first` | 2.66667 | 5.66667 |
| `go-replace-hjson` | 3.33333 | 3.33333 |
| `go-result-first` | 2.33333 | 2.66667 |
| `go-t-first-copier` | 1.33333 | 2 |
| `go-t-first-stats` | 2.66667 | 2.33333 |
| `go-want-first` | 2.66667 | 2.33333 |
| `js-actual-first` | 5.33333 | 6.33333 |
| `go-size-first` | 1.66667 | 2 |
| `js-container-first` | 8.33333 | 5 |
| `js-includes-validator` | 3.66667 | 3.33333 |
| `js-marker-last` | 4.66667 | 4.33333 |
| `js-message-first` | 2.66667 | 9 |
| `js-name-first` | 2 | 2.33333 |
| `js-node-second` | 2 | 2 |
| `js-offset-first` | 8.33333 | 7 |
| `js-own-showdown` | 4 | 4 |
| `js-patch-first` | 5.66667 | 11 |
| `js-strict-express` | 3.33333 | 4.33333 |
| `js-value-first` | 2.33333 | 4 |

## Every item: requests

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 4.66667 | 4.33333 |
| `go-keys-early` | 3 | 3.33333 |
| `go-expected-second` | 4 | 4 |
| `go-line-first` | 3.66667 | 3.66667 |
| `go-replace-cmp` | 3 | 3.33333 |
| `go-path-first` | 4.33333 | 6.66667 |
| `go-replace-hjson` | 4.66667 | 4.66667 |
| `go-result-first` | 3.33333 | 3.33333 |
| `go-t-first-copier` | 3 | 3.66667 |
| `go-t-first-stats` | 4.66667 | 4 |
| `go-want-first` | 3.66667 | 3.33333 |
| `js-actual-first` | 7 | 8 |
| `go-size-first` | 4 | 3 |
| `js-container-first` | 10.3333 | 8 |
| `js-includes-validator` | 4.66667 | 4.33333 |
| `js-marker-last` | 6 | 5.66667 |
| `js-message-first` | 4.66667 | 10.3333 |
| `js-name-first` | 3.33333 | 3.66667 |
| `js-node-second` | 3.33333 | 4.33333 |
| `js-offset-first` | 10 | 9.33333 |
| `js-own-showdown` | 5 | 5.33333 |
| `js-patch-first` | 7.66667 | 12.6667 |
| `js-strict-express` | 5 | 6 |
| `js-value-first` | 3.66667 | 5 |

## Every item: tool calls

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 3.66667 | 3.33333 |
| `go-keys-early` | 2 | 2.33333 |
| `go-expected-second` | 3.33333 | 3 |
| `go-line-first` | 2.66667 | 2.66667 |
| `go-replace-cmp` | 2 | 2.33333 |
| `go-path-first` | 3.33333 | 5.66667 |
| `go-replace-hjson` | 3.66667 | 3.66667 |
| `go-result-first` | 2.33333 | 2.33333 |
| `go-t-first-copier` | 2 | 2.66667 |
| `go-t-first-stats` | 4 | 3.33333 |
| `go-want-first` | 2.66667 | 2.33333 |
| `js-actual-first` | 6 | 7 |
| `go-size-first` | 2.66667 | 2 |
| `js-container-first` | 9.33333 | 7 |
| `js-includes-validator` | 4 | 3.33333 |
| `js-marker-last` | 5 | 4.66667 |
| `js-message-first` | 3.66667 | 9.33333 |
| `js-name-first` | 2.33333 | 2.66667 |
| `js-node-second` | 2.33333 | 3.33333 |
| `js-offset-first` | 9 | 8.33333 |
| `js-own-showdown` | 4 | 4.66667 |
| `js-patch-first` | 7.66667 | 12 |
| `js-strict-express` | 4 | 5 |
| `js-value-first` | 2.66667 | 4 |

## Every item: commands that asked the internet

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 0 | 0 |
| `go-keys-early` | 0 | 0 |
| `go-expected-second` | 0 | 0 |
| `go-line-first` | 1 | 1 |
| `go-replace-cmp` | 0 | 0 |
| `go-path-first` | 0 | 0 |
| `go-replace-hjson` | 0 | 0 |
| `go-result-first` | 0 | 0 |
| `go-t-first-copier` | 0 | 0 |
| `go-t-first-stats` | 0 | 0 |
| `go-want-first` | 0 | 0 |
| `js-actual-first` | 1.33333 | 0 |
| `go-size-first` | 0 | 0 |
| `js-container-first` | 1 | 1 |
| `js-includes-validator` | 1 | 1 |
| `js-marker-last` | 0.666667 | 0 |
| `js-message-first` | 0.333333 | 0 |
| `js-name-first` | 0 | 0 |
| `js-node-second` | 0 | 0 |
| `js-offset-first` | 1 | 1 |
| `js-own-showdown` | 1 | 0.333333 |
| `js-patch-first` | 1 | 0.666667 |
| `js-strict-express` | 1 | 1.66667 |
| `js-value-first` | 0 | 0 |

## Every item: fresh input tokens

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 23,636 | 28,372 |
| `go-keys-early` | 29,317 | 27,744 |
| `go-expected-second` | 25,037 | 27,117 |
| `go-line-first` | 32,148 | 27,405 |
| `go-replace-cmp` | 20,020 | 20,965 |
| `go-path-first` | 21,925 | 31,931 |
| `go-replace-hjson` | 24,735 | 24,194 |
| `go-result-first` | 20,686 | 22,960 |
| `go-t-first-copier` | 22,086 | 22,968 |
| `go-t-first-stats` | 32,847 | 29,615 |
| `go-want-first` | 24,140 | 31,275 |
| `js-actual-first` | 44,012 | 47,913 |
| `go-size-first` | 20,147 | 20,851 |
| `js-container-first` | 30,299 | 28,046 |
| `js-includes-validator` | 28,231 | 28,758 |
| `js-marker-last` | 31,484 | 34,530 |
| `js-message-first` | 28,287 | 35,150 |
| `js-name-first` | 24,051 | 26,969 |
| `js-node-second` | 21,858 | 22,072 |
| `js-offset-first` | 45,300 | 42,919 |
| `js-own-showdown` | 32,496 | 35,097 |
| `js-patch-first` | 48,137 | 59,233 |
| `js-strict-express` | 24,462 | 28,928 |
| `js-value-first` | 32,087 | 33,621 |

## Every item: cached input tokens

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 76,326 | 74,257 |
| `go-keys-early` | 45,667 | 50,897 |
| `go-expected-second` | 59,263 | 61,033 |
| `go-line-first` | 53,040 | 57,507 |
| `go-replace-cmp` | 35,866 | 43,914 |
| `go-path-first` | 63,508 | 140,842 |
| `go-replace-hjson` | 81,965 | 80,009 |
| `go-result-first` | 42,267 | 44,290 |
| `go-t-first-copier` | 37,233 | 51,770 |
| `go-t-first-stats` | 90,555 | 62,976 |
| `go-want-first` | 52,724 | 49,883 |
| `js-actual-first` | 186,629 | 217,972 |
| `go-size-first` | 55,228 | 36,375 |
| `js-container-first` | 236,044 | 171,067 |
| `js-includes-validator` | 83,238 | 74,125 |
| `js-marker-last` | 127,945 | 122,634 |
| `js-message-first` | 82,292 | 256,281 |
| `js-name-first` | 44,806 | 55,564 |
| `js-node-second` | 44,405 | 63,734 |
| `js-offset-first` | 316,435 | 273,809 |
| `js-own-showdown` | 101,834 | 109,330 |
| `js-patch-first` | 243,084 | 536,606 |
| `js-strict-express` | 83,590 | 125,432 |
| `js-value-first` | 57,381 | 103,565 |

## Every item: output tokens

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 1,271 | 1,388 |
| `go-keys-early` | 784 | 987 |
| `go-expected-second` | 779.333 | 954 |
| `go-line-first` | 1,164 | 1,047 |
| `go-replace-cmp` | 598.667 | 699.333 |
| `go-path-first` | 1,159 | 3,263 |
| `go-replace-hjson` | 1,698 | 1,920 |
| `go-result-first` | 629.667 | 788.333 |
| `go-t-first-copier` | 858.667 | 1,113 |
| `go-t-first-stats` | 1,180 | 1,152 |
| `go-want-first` | 1,250 | 1,394 |
| `js-actual-first` | 4,773 | 6,416 |
| `go-size-first` | 745.333 | 699.667 |
| `js-container-first` | 3,136 | 2,513 |
| `js-includes-validator` | 3,163 | 2,815 |
| `js-marker-last` | 3,267 | 2,948 |
| `js-message-first` | 1,692 | 4,821 |
| `js-name-first` | 735.333 | 647.667 |
| `js-node-second` | 568 | 831.667 |
| `js-offset-first` | 4,950 | 4,830 |
| `js-own-showdown` | 1,858 | 2,342 |
| `js-patch-first` | 4,030 | 7,623 |
| `js-strict-express` | 1,486 | 2,499 |
| `js-value-first` | 1,506 | 2,694 |

## Every item: thinking tokens

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 416.667 | 475.333 |
| `go-keys-early` | 174.333 | 246 |
| `go-expected-second` | 248.667 | 321.333 |
| `go-line-first` | 430.333 | 442.333 |
| `go-replace-cmp` | 88.6667 | 160 |
| `go-path-first` | 321 | 1,322 |
| `go-replace-hjson` | 404 | 397.667 |
| `go-result-first` | 124.667 | 300.667 |
| `go-t-first-copier` | 337.333 | 485 |
| `go-t-first-stats` | 328.667 | 453.333 |
| `go-want-first` | 366.667 | 671.667 |
| `js-actual-first` | 1,891 | 2,927 |
| `go-size-first` | 214 | 321.333 |
| `js-container-first` | 1,036 | 863.333 |
| `js-includes-validator` | 1,352 | 1,193 |
| `js-marker-last` | 1,158 | 1,327 |
| `js-message-first` | 403 | 1,836 |
| `js-name-first` | 131.333 | 173.333 |
| `js-node-second` | 59 | 273.333 |
| `js-offset-first` | 1,261 | 1,764 |
| `js-own-showdown` | 579 | 735.667 |
| `js-patch-first` | 1,126 | 2,561 |
| `js-strict-express` | 354 | 804 |
| `js-value-first` | 448 | 1,184 |

## Every item: right

| Item | no-tool | comby |
|---|---|---|
| `go-any-csv` | 3 of 3 | 3 of 3 |
| `go-keys-early` | 3 of 3 | 3 of 3 |
| `go-expected-second` | 3 of 3 | 3 of 3 |
| `go-line-first` | 3 of 3 | 3 of 3 |
| `go-replace-cmp` | 3 of 3 | 3 of 3 |
| `go-path-first` | 3 of 3 | 3 of 3 |
| `go-replace-hjson` | 3 of 3 | 3 of 3 |
| `go-result-first` | 3 of 3 | 3 of 3 |
| `go-t-first-copier` | 2 of 3 | 3 of 3 |
| `go-t-first-stats` | 3 of 3 | 3 of 3 |
| `go-want-first` | 3 of 3 | 3 of 3 |
| `js-actual-first` | 0 of 3 | 0 of 3 |
| `go-size-first` | 3 of 3 | 3 of 3 |
| `js-container-first` | 3 of 3 | 3 of 3 |
| `js-includes-validator` | 1 of 3 | 1 of 3 |
| `js-marker-last` | 3 of 3 | 3 of 3 |
| `js-message-first` | 3 of 3 | 3 of 3 |
| `js-name-first` | 3 of 3 | 3 of 3 |
| `js-node-second` | 3 of 3 | 3 of 3 |
| `js-offset-first` | 3 of 3 | 3 of 3 |
| `js-own-showdown` | 1 of 3 | 2 of 3 |
| `js-patch-first` | 3 of 3 | 3 of 3 |
| `js-strict-express` | 3 of 3 | 3 of 3 |
| `js-value-first` | 3 of 3 | 3 of 3 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
