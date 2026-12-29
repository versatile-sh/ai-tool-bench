# Questions about a code base, with three sentences that ask for short replies

**The idea.** Ask the same agent the same question at the same time in three ways: without a tool, with caveman, and with three sentences that Setsuzoku gives it at the start.

**Question.** When Claude is asked to reply briefly and to leave nothing out, does an answer about a code base get cheaper than without a tool and than with caveman, and is it still right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 60 questions about 15 code bases in Go, TypeScript, Rust and Python |
| **Runs** | 2 per job and side, 360 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | An answer is right when it names every function that the person needs, in the right order for a path, and when nothing in it makes the person do something wrong. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a page that was written from the pinned source before they saw an answer; the verdict of our program, which looks for the functions that a language server gave, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Sixty questions about fifteen public code bases in four languages, with one agent, one model and one effort. Each question was asked in two wordings. There are only two kinds of question: what breaks when a function changes, and how one function reaches another. Each session is one request, so a long conversation, in which short replies add up, is not measured. Each session starts in an empty home folder, so caveman meets a new user every time. The readers do not know the side, but a very short answer can hint at it. The code bases are well known, so the model may remember parts of them, on every side alike. This is one of two parts: sessions/short-replies/README.md decides over both together. Setsuzoku and the three sentences are ours. Whoever wrote them had read the recording in which caveman was tested first, but none of its jobs is here. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | requests | requests, typical change | tool calls | tool calls, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time in tools in ms | time in tools in ms, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right answer: 94 of 120 (78.3%, interval 70.1% to 84.8%); answer names the fact: 79 of 120 (65.8%, interval 57.0% to 73.7%); nothing false beside the answer: 117 of 120 (97.5%, interval 92.9% to 99.1%) | 9.0843 | the reference | 254 | the reference | 213 | the reference | 1,066,698 | the reference | 1,023,488 | the reference | 14,158 | the reference | 139.5 | the reference | 68.45 | the reference | 2 | the reference | 1,832,096 | the reference | 4,679,952 | the reference | 128,892 | the reference | 44,114 | the reference |
| caveman | right answer: 92 of 120 (76.7%, interval 68.3% to 83.3%); answer names the fact: 67 of 120 (55.8%, interval 46.9% to 64.4%); nothing false beside the answer: 117 of 120 (97.5%, interval 92.9% to 99.1%) | 9.0239 | +0.4% (-2.8% to +3.5%) | 235 | -6.2% (-11.2% to -2.3%) | 181 | -12.8% (-18.1% to -7.0%) | 829,125 | -21.9% (-24.4% to -19.0%) | 788,034 | -22.9% (-25.3% to -19.8%) | 8,645 | -18.8% (-27.0% to -12.9%) | 125 | -10.6% (-18.0% to -2.8%) | 68.11 | -0.4% (-2.0% to +1.4%) | 2 | none in most jobs | 1,904,495 | +4.9% (+1.7% to +7.8%) | 4,593,246 | +2.5% (-5.8% to +11.2%) | 94,750 | -27.1% (-29.3% to -23.2%) | 34,876 | -22.4% (-29.6% to -16.0%) |
| short-replies | right answer: 91 of 120 (75.8%, interval 67.4% to 82.6%); answer names the fact: 72 of 120 (60.0%, interval 51.1% to 68.3%); nothing false beside the answer: 118 of 120 (98.3%, interval 94.1% to 99.5%) | 8.9543 | -1.7% (-3.7% to +0.8%) | 258 | +1.2% (-3.0% to +6.5%) | 212.5 | -1.0% (-5.8% to +7.8%) | 982,699 | -10.2% (-13.0% to -4.9%) | 923,244 | -11.3% (-13.9% to -7.8%) | 30,316 | +14.8% (+5.3% to +31.2%) | 134.5 | -4.2% (-12.0% to +4.7%) | 68.71 | +0.4% (-1.5% to +2.7%) | 4.5 | none in most jobs | 1,832,648 | -0.1% (-2.0% to +1.9%) | 4,862,098 | +1.6% (-5.1% to +10.9%) | 113,848 | -13.8% (-16.6% to -9.9%) | 38,030 | -15.6% (-23.0% to -3.7%) |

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

### short-replies vs no-tool

**Main question**, named before the recording.

**Thesis.** With our three sentences a job costs less than without them.

**Verdict: saving not proven.**

**Quality first**

- right answer: 91 of 120 (75.8%, interval 67.4% to 82.6%), against 94 of 120 (78.3%, interval 70.1% to 84.8%); difference -2.5 points, 95% interval -7.6 to +2.2: held on these jobs; the largest loss in one project: nativefier, 7 of 8 right with no-tool and 5 of 8 with short-replies
- answer names the fact: 72 of 120 (60.0%, interval 51.1% to 68.3%), against 79 of 120 (65.8%, interval 57.0% to 73.7%); difference -5.8 points, 95% interval -13.2 to +1.5: not asked
- nothing false beside the answer: 118 of 120 (98.3%, interval 94.1% to 99.5%), against 117 of 120 (97.5%, interval 92.9% to 99.1%); difference +0.8 points, 95% interval -3.7 to +5.7: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -1.7%; 95% interval: -3.7% to +0.8%
- better in 8 items, worse in 3, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.2266

**Evidence against it, or that weakens it**

- requests: +1.2% (-3.0% to +6.5%), not proven
- tool calls: -1.0% (-5.8% to +7.8%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.1151 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -7.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### short-replies vs caveman

**Second question.**

**Thesis.** With our three sentences a job costs less than with caveman.

**Verdict: saving not proven.**

**Quality first**

- right answer: 91 of 120 (75.8%, interval 67.4% to 82.6%), against 92 of 120 (76.7%, interval 68.3% to 83.3%); difference -0.8 points, 95% interval -5.7 to +4.0: held on these jobs; the largest loss in one project: nativefier, 7 of 8 right with caveman and 5 of 8 with short-replies
- answer names the fact: 72 of 120 (60.0%, interval 51.1% to 68.3%), against 67 of 120 (55.8%, interval 46.9% to 64.4%); difference +4.2 points, 95% interval -6.2 to +14.5: not asked
- nothing false beside the answer: 118 of 120 (98.3%, interval 94.1% to 99.5%), against 117 of 120 (97.5%, interval 92.9% to 99.1%); difference +0.8 points, 95% interval -4.0 to +5.7: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -2.1%; 95% interval: -5.4% to +1.8%
- better in 9 items, worse in 5, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 0.4240

**Evidence against it, or that weakens it**

- requests: +7.9% (+2.4% to +13.6%), more requests
- tool calls: +13.4% (+5.5% to +21.8%), more tool calls

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2197 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.8479

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -8.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### caveman vs no-tool

**Second question.**

**Thesis.** With caveman a job costs less than without it.

**Verdict: saving not proven.**

**Quality first**

- right answer: 92 of 120 (76.7%, interval 68.3% to 83.3%), against 94 of 120 (78.3%, interval 70.1% to 84.8%); difference -1.7 points, 95% interval -6.4 to +2.4: held on these jobs; the largest loss in one project: compose, 6 of 8 right with no-tool and 5 of 8 with caveman
- answer names the fact: 67 of 120 (55.8%, interval 46.9% to 64.4%), against 79 of 120 (65.8%, interval 57.0% to 73.7%); difference -10.0 points, 95% interval -17.8 to -2.2: not asked
- nothing false beside the answer: 117 of 120 (97.5%, interval 92.9% to 99.1%), against 117 of 120 (97.5%, interval 92.9% to 99.1%); difference 0.0 points, 95% interval -3.8 to +3.8: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically +0.4%; 95% interval: -2.8% to +3.5%
- tool calls: -12.8% (-18.1% to -7.0%), fewer tool calls

**Evidence against it, or that weakens it**

- better in 6 items, worse in 7, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 1.0000
- requests: -6.2% (-11.2% to -2.3%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.7823 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -8.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| short-replies vs no-tool | right answer | 94 of 120 (78.3%, interval 70.1% to 84.8%) | 91 of 120 (75.8%, interval 67.4% to 82.6%) | -2.5 points, 95% interval -7.6 to +2.2 | 1 / 4 / 55 | 0.3750 | **held on these jobs** |
| short-replies vs no-tool | answer names the fact | 79 of 120 (65.8%, interval 57.0% to 73.7%) | 72 of 120 (60.0%, interval 51.1% to 68.3%) | -5.8 points, 95% interval -13.2 to +1.5 | 3 / 10 / 47 | 0.0923 | **not asked** |
| short-replies vs no-tool | nothing false beside the answer | 117 of 120 (97.5%, interval 92.9% to 99.1%) | 118 of 120 (98.3%, interval 94.1% to 99.5%) | +0.8 points, 95% interval -3.7 to +5.7 | 2 / 1 / 57 | 1.0000 | **not asked** |
| short-replies vs caveman | right answer | 92 of 120 (76.7%, interval 68.3% to 83.3%) | 91 of 120 (75.8%, interval 67.4% to 82.6%) | -0.8 points, 95% interval -5.7 to +4.0 | 2 / 3 / 55 | 1.0000 | **held on these jobs** |
| short-replies vs caveman | answer names the fact | 67 of 120 (55.8%, interval 46.9% to 64.4%) | 72 of 120 (60.0%, interval 51.1% to 68.3%) | +4.2 points, 95% interval -6.2 to +14.5 | 11 / 6 / 43 | 0.3833 | **not asked** |
| short-replies vs caveman | nothing false beside the answer | 117 of 120 (97.5%, interval 92.9% to 99.1%) | 118 of 120 (98.3%, interval 94.1% to 99.5%) | +0.8 points, 95% interval -4.0 to +5.7 | 3 / 2 / 55 | 1.0000 | **not asked** |
| caveman vs no-tool | right answer | 94 of 120 (78.3%, interval 70.1% to 84.8%) | 92 of 120 (76.7%, interval 68.3% to 83.3%) | -1.7 points, 95% interval -6.4 to +2.4 | 1 / 3 / 56 | 0.6250 | **held on these jobs** |
| caveman vs no-tool | answer names the fact | 79 of 120 (65.8%, interval 57.0% to 73.7%) | 67 of 120 (55.8%, interval 46.9% to 64.4%) | -10.0 points, 95% interval -17.8 to -2.2 | 3 / 15 / 42 | 0.0118 | **not asked** |
| caveman vs no-tool | nothing false beside the answer | 117 of 120 (97.5%, interval 92.9% to 99.1%) | 117 of 120 (97.5%, interval 92.9% to 99.1%) | 0.0 points, 95% interval -3.8 to +3.8 | 1 / 1 / 58 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| short-replies vs no-tool | cost | 0.1933 | 0.1968 | **+1.8%** | -5.4% to +9.6% | 0 | not proven |
| short-replies vs no-tool | time | 22,696 | 21,598 | **-4.8%** | -12.9% to +4.0% | 0 | not proven |
| short-replies vs caveman | cost | 0.1962 | 0.1968 | **+0.3%** | -6.7% to +7.9% | 0 | not proven |
| short-replies vs caveman | time | 18,024 | 21,598 | **+19.8%** | +9.2% to +31.4% | 0 | more per right result |
| caveman vs no-tool | cost | 0.1933 | 0.1962 | **+1.5%** | -4.3% to +7.6% | 0 | not proven |
| caveman vs no-tool | time | 22,696 | 18,024 | **-20.6%** | -25.9% to -14.8% | 0 | less per right result |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, short-replies vs no-tool: only short-replies: none; only no-tool: none.

Jobs that only one side ever got right, short-replies vs caveman: only short-replies: 2 (exa-breaks-1, typst-breaks-2); only caveman: none.

Jobs that only one side ever got right, caveman vs no-tool: only caveman: none; only no-tool: 2 (exa-breaks-1, typst-breaks-2).

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| short-replies vs no-tool | +3.5% | -1.7% | -11.3% | **-1.2%** | -3.9% to +4.4% | 15 |
| caveman vs no-tool | +2.5% | +0.4% | -23.0% | **-3.8%** | -6.5% to -1.2% | 15 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| short-replies vs no-tool | cost in dollars | 9.0843 | 8.9543 | -1.4% | -1.1% | -1.7% | -3.7% to +0.8% | 8 / 3 / 4 | 0.2266 | 0 | not proven |
| short-replies vs no-tool | requests | 254 | 258 | +1.6% | 0.0% | +1.2% | -3.0% to +6.5% | 6 / 7 / 2 | 1.0000 | 0 | not proven |
| short-replies vs no-tool | tool calls | 213 | 212.5 | -0.2% | -3.3% | -1.0% | -5.8% to +7.8% | 9 / 4 / 2 | 0.2668 | 0 | not proven |
| short-replies vs no-tool | total time in ms | 1,066,698 | 982,699 | -7.9% | -12.0% | -10.2% | -13.0% to -4.9% | 13 / 1 / 1 | 0.0018 | 0 | not asked |
| short-replies vs no-tool | time waiting for the model in ms | 1,023,488 | 923,244 | -9.8% | -12.4% | -11.3% | -13.9% to -7.8% | 14 / 0 / 1 | 0.0001 | 0 | not asked |
| short-replies vs no-tool | time in tools in ms | 14,158 | 30,316 | +114.1% | +12.8% | +14.8% | +5.3% to +31.2% | 3 / 12 / 0 | 0.0352 | 0 | not asked |
| short-replies vs no-tool | reasoning calls | 139.5 | 134.5 | -3.6% | -2.7% | -4.2% | -12.0% to +4.7% | 8 / 6 / 1 | 0.7905 | 0 | not asked |
| short-replies vs no-tool | tokens from the cache in percent | 68.45 | 68.71 | +0.4% | -1.2% | +0.4% | -1.5% to +2.7% | 7 / 8 / 0 | 1.0000 | 0 | not asked |
| short-replies vs no-tool | commands that asked the internet | 2 | 4.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 60 jobs have any) |
| short-replies vs no-tool | fresh input tokens | 1,832,096 | 1,832,648 | 0.0% | +0.8% | -0.1% | -2.0% to +1.9% | 6 / 7 / 2 | 1.0000 | 0 | not asked |
| short-replies vs no-tool | cached input tokens | 4,679,952 | 4,862,098 | +3.9% | +0.6% | +1.6% | -5.1% to +10.9% | 6 / 7 / 2 | 1.0000 | 0 | not asked |
| short-replies vs no-tool | output tokens | 128,892 | 113,848 | -11.7% | -14.7% | -13.8% | -16.6% to -9.9% | 14 / 0 / 1 | 0.0001 | 0 | not asked |
| short-replies vs no-tool | thinking tokens | 44,114 | 38,030 | -13.8% | -20.4% | -15.6% | -23.0% to -3.7% | 11 / 3 / 1 | 0.0574 | 0 | not asked |
| short-replies vs caveman | cost in dollars | 9.0239 | 8.9543 | -0.8% | -2.5% | -2.1% | -5.4% to +1.8% | 9 / 5 / 1 | 0.4240 | 0 | not proven |
| short-replies vs caveman | requests | 235 | 258 | +9.8% | +9.6% | +7.9% | +2.4% to +13.6% | 2 / 12 / 1 | 0.0129 | 0 | more requests |
| short-replies vs caveman | tool calls | 181 | 212.5 | +17.4% | +14.6% | +13.4% | +5.5% to +21.8% | 2 / 12 / 1 | 0.0129 | 0 | more tool calls |
| short-replies vs caveman | total time in ms | 829,125 | 982,699 | +18.5% | +14.9% | +15.0% | +9.8% to +21.8% | 1 / 14 / 0 | 0.0010 | 0 | not asked |
| short-replies vs caveman | time waiting for the model in ms | 788,034 | 923,244 | +17.2% | +16.6% | +15.1% | +10.2% to +20.2% | 1 / 14 / 0 | 0.0010 | 0 | not asked |
| short-replies vs caveman | time in tools in ms | 8,645 | 30,316 | +250.7% | +35.6% | +41.3% | +31.6% to +63.7% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| short-replies vs caveman | reasoning calls | 125 | 134.5 | +7.6% | +10.0% | +6.8% | -4.0% to +18.5% | 4 / 10 / 1 | 0.1796 | 0 | not asked |
| short-replies vs caveman | tokens from the cache in percent | 68.11 | 68.71 | +0.9% | +1.0% | +0.7% | -1.0% to +2.8% | 7 / 4 / 4 | 0.5488 | 0 | not asked |
| short-replies vs caveman | commands that asked the internet | 2 | 4.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 60 jobs have any) |
| short-replies vs caveman | fresh input tokens | 1,904,495 | 1,832,648 | -3.8% | -4.2% | -4.7% | -7.5% to -1.4% | 12 / 2 / 1 | 0.0129 | 0 | not asked |
| short-replies vs caveman | cached input tokens | 4,593,246 | 4,862,098 | +5.9% | +0.9% | -1.0% | -9.9% to +8.9% | 6 / 7 / 2 | 1.0000 | 0 | not asked |
| short-replies vs caveman | output tokens | 94,750 | 113,848 | +20.2% | +20.0% | +18.3% | +13.3% to +23.1% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| short-replies vs caveman | thinking tokens | 34,876 | 38,030 | +9.0% | +10.9% | +8.5% | -3.0% to +23.1% | 5 / 10 / 0 | 0.3018 | 0 | not asked |
| caveman vs no-tool | cost in dollars | 9.0843 | 9.0239 | -0.7% | +0.7% | +0.4% | -2.8% to +3.5% | 6 / 7 / 2 | 1.0000 | 0 | not proven |
| caveman vs no-tool | requests | 254 | 235 | -7.5% | -6.5% | -6.2% | -11.2% to -2.3% | 10 / 2 / 3 | 0.0386 | 0 | not proven |
| caveman vs no-tool | tool calls | 213 | 181 | -15.0% | -12.1% | -12.8% | -18.1% to -7.0% | 13 / 2 / 0 | 0.0074 | 0 | fewer tool calls |
| caveman vs no-tool | total time in ms | 1,066,698 | 829,125 | -22.3% | -21.5% | -21.9% | -24.4% to -19.0% | 15 / 0 / 0 | 0.0001 | 0 | not asked |
| caveman vs no-tool | time waiting for the model in ms | 1,023,488 | 788,034 | -23.0% | -22.6% | -22.9% | -25.3% to -19.8% | 15 / 0 / 0 | 0.0001 | 0 | not asked |
| caveman vs no-tool | time in tools in ms | 14,158 | 8,645 | -38.9% | -15.1% | -18.8% | -27.0% to -12.9% | 14 / 0 / 1 | 0.0001 | 0 | not asked |
| caveman vs no-tool | reasoning calls | 139.5 | 125 | -10.4% | -11.0% | -10.6% | -18.0% to -2.8% | 10 / 3 / 2 | 0.0923 | 0 | not asked |
| caveman vs no-tool | tokens from the cache in percent | 68.45 | 68.11 | -0.5% | +0.2% | -0.4% | -2.0% to +1.4% | 4 / 6 / 5 | 0.7539 | 0 | not asked |
| caveman vs no-tool | commands that asked the internet | 2 | 2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) |
| caveman vs no-tool | fresh input tokens | 1,832,096 | 1,904,495 | +4.0% | +5.2% | +4.9% | +1.7% to +7.8% | 3 / 11 / 1 | 0.0574 | 0 | not asked |
| caveman vs no-tool | cached input tokens | 4,679,952 | 4,593,246 | -1.9% | -0.2% | +2.5% | -5.8% to +11.2% | 7 / 7 / 1 | 1.0000 | 0 | not asked |
| caveman vs no-tool | output tokens | 128,892 | 94,750 | -26.5% | -27.8% | -27.1% | -29.3% to -23.2% | 15 / 0 / 0 | 0.0001 | 0 | not asked |
| caveman vs no-tool | thinking tokens | 44,114 | 34,876 | -20.9% | -18.1% | -22.4% | -29.6% to -16.0% | 15 / 0 / 0 | 0.0001 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: short-replies vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 30 | 15 | 4.7176 | 4.6527 | -1.4% | -1.6% | -5.8% to +2.4% | not proven | not measured |
| what breaks when it changes | requests | 30 | 15 | 131 | 132.5 | +1.1% | +0.7% | -6.2% to +8.5% | not proven | not measured |
| what breaks when it changes | tool calls | 30 | 15 | 108 | 108.5 | +0.5% | -0.6% | -9.1% to +9.7% | not proven | not measured |
| what breaks when it changes | total time in ms | 30 | 15 | 592,458 | 542,336 | -8.5% | -9.1% | -14.2% to -3.6% | not asked | not measured |
| what breaks when it changes | time waiting for the model in ms | 30 | 15 | 566,646 | 516,540 | -8.8% | -9.4% | -14.6% to -3.8% | not asked | not measured |
| what breaks when it changes | time in tools in ms | 30 | 15 | 11,386 | 11,324 | -0.5% | +4.9% | -4.5% to +21.2% | not asked | not measured |
| what breaks when it changes | reasoning calls | 30 | 15 | 78.5 | 72 | -8.3% | -8.0% | -17.5% to +2.3% | not asked | not measured |
| what breaks when it changes | tokens from the cache in percent | 30 | 15 | 68.99 | 68.83 | -0.2% | -0.2% | -3.0% to +3.4% | not asked | not measured |
| what breaks when it changes | commands that asked the internet | 30 | 15 | 2 | 4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 30 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 30 | 15 | 939,300 | 939,149 | 0.0% | -0.1% | -4.0% to +3.4% | not asked | not measured |
| what breaks when it changes | cached input tokens | 30 | 15 | 2,481,674 | 2,550,032 | +2.8% | +0.5% | -11.1% to +15.4% | not asked | not measured |
| what breaks when it changes | output tokens | 30 | 15 | 71,278 | 64,162 | -10.0% | -10.8% | -15.5% to -4.5% | not asked | not measured |
| what breaks when it changes | thinking tokens | 30 | 15 | 25,779 | 23,028 | -10.7% | -10.3% | -15.0% to -4.6% | not asked | not measured |
| how one function reaches another | cost in dollars | 30 | 15 | 4.3667 | 4.3016 | -1.5% | -1.9% | -6.1% to +2.2% | not proven | not measured |
| how one function reaches another | requests | 30 | 15 | 123 | 125.5 | +2.0% | +1.8% | -10.4% to +7.5% | not proven | not measured |
| how one function reaches another | tool calls | 30 | 15 | 105 | 104 | -1.0% | -1.4% | -12.8% to +6.9% | not proven | not measured |
| how one function reaches another | total time in ms | 30 | 15 | 474,240 | 440,362 | -7.1% | -11.2% | -16.7% to -3.4% | not asked | not measured |
| how one function reaches another | time waiting for the model in ms | 30 | 15 | 456,842 | 406,704 | -11.0% | -13.1% | -19.2% to -8.5% | not asked | not measured |
| how one function reaches another | time in tools in ms | 30 | 15 | 2,773 | 18,993 | +584.9% | +25.6% | +7.0% to +60.9% | not asked | not measured |
| how one function reaches another | reasoning calls | 30 | 15 | 61 | 62.5 | +2.5% | -0.2% | -20.1% to +14.8% | not asked | not measured |
| how one function reaches another | tokens from the cache in percent | 30 | 15 | 67.91 | 68.59 | +1.0% | +1.0% | -3.1% to +3.2% | not asked | not measured |
| how one function reaches another | commands that asked the internet | 30 | 15 | 0 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 30 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 30 | 15 | 892,796 | 893,499 | +0.1% | 0.0% | -3.8% to +4.2% | not asked | not measured |
| how one function reaches another | cached input tokens | 30 | 15 | 2,198,278 | 2,312,066 | +5.2% | +2.8% | -14.5% to +13.8% | not asked | not measured |
| how one function reaches another | output tokens | 30 | 15 | 57,614 | 49,686 | -13.8% | -16.7% | -22.3% to -11.3% | not asked | not measured |
| how one function reaches another | thinking tokens | 30 | 15 | 18,335 | 15,001 | -18.2% | -20.5% | -33.5% to +0.5% | not asked | not measured |

## By group: short-replies vs caveman

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 30 | 15 | 4.6397 | 4.6527 | +0.3% | -1.0% | -5.5% to +5.0% | not proven | not measured |
| what breaks when it changes | requests | 30 | 15 | 117.5 | 132.5 | +12.8% | +10.0% | +0.5% to +19.9% | not proven | not measured |
| what breaks when it changes | tool calls | 30 | 15 | 90 | 108.5 | +20.6% | +15.6% | +1.6% to +29.5% | not proven | not measured |
| what breaks when it changes | total time in ms | 30 | 15 | 465,438 | 542,336 | +16.5% | +14.8% | +7.7% to +23.9% | not asked | not measured |
| what breaks when it changes | time waiting for the model in ms | 30 | 15 | 443,048 | 516,540 | +16.6% | +15.5% | +8.4% to +24.5% | not asked | not measured |
| what breaks when it changes | time in tools in ms | 30 | 15 | 6,267 | 11,324 | +80.7% | +42.8% | +30.3% to +65.2% | not asked | not measured |
| what breaks when it changes | reasoning calls | 30 | 15 | 68.5 | 72 | +5.1% | +1.8% | -8.4% to +14.7% | not asked | not measured |
| what breaks when it changes | tokens from the cache in percent | 30 | 15 | 67.53 | 68.83 | +1.9% | +1.7% | -1.5% to +5.0% | not asked | not measured |
| what breaks when it changes | commands that asked the internet | 30 | 15 | 2 | 4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 30 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 30 | 15 | 968,946 | 939,149 | -3.1% | -4.0% | -8.0% to +0.8% | not asked | not measured |
| what breaks when it changes | cached input tokens | 30 | 15 | 2,288,042 | 2,550,032 | +11.5% | +2.0% | -12.6% to +18.8% | not asked | not measured |
| what breaks when it changes | output tokens | 30 | 15 | 53,554 | 64,162 | +19.8% | +18.9% | +11.1% to +29.8% | not asked | not measured |
| what breaks when it changes | thinking tokens | 30 | 15 | 21,405 | 23,028 | +7.6% | +9.1% | -1.6% to +22.0% | not asked | not measured |
| how one function reaches another | cost in dollars | 30 | 15 | 4.3842 | 4.3016 | -1.9% | -3.2% | -7.4% to +1.7% | not proven | not measured |
| how one function reaches another | requests | 30 | 15 | 117.5 | 125.5 | +6.8% | +5.8% | -0.6% to +11.4% | not proven | not measured |
| how one function reaches another | tool calls | 30 | 15 | 91 | 104 | +14.3% | +11.2% | -0.4% to +20.0% | not proven | not measured |
| how one function reaches another | total time in ms | 30 | 15 | 363,688 | 440,362 | +21.1% | +15.1% | +5.5% to +26.7% | not asked | not measured |
| how one function reaches another | time waiting for the model in ms | 30 | 15 | 344,985 | 406,704 | +17.9% | +14.7% | +5.1% to +23.9% | not asked | not measured |
| how one function reaches another | time in tools in ms | 30 | 15 | 2,378 | 18,993 | +698.7% | +39.9% | +20.9% to +75.5% | not asked | not measured |
| how one function reaches another | reasoning calls | 30 | 15 | 56.5 | 62.5 | +10.6% | +12.2% | -7.9% to +33.9% | not asked | not measured |
| how one function reaches another | tokens from the cache in percent | 30 | 15 | 68.7 | 68.59 | -0.2% | -0.3% | -2.5% to +1.6% | not asked | not measured |
| how one function reaches another | commands that asked the internet | 30 | 15 | 0 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 30 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 30 | 15 | 935,550 | 893,499 | -4.5% | -5.5% | -8.9% to -0.6% | not asked | not measured |
| how one function reaches another | cached input tokens | 30 | 15 | 2,305,204 | 2,312,066 | +0.3% | -4.0% | -14.6% to +6.7% | not asked | not measured |
| how one function reaches another | output tokens | 30 | 15 | 41,196 | 49,686 | +20.6% | +17.7% | +7.0% to +28.4% | not asked | not measured |
| how one function reaches another | thinking tokens | 30 | 15 | 13,472 | 15,001 | +11.4% | +7.9% | -10.2% to +39.5% | not asked | not measured |

## By group: caveman vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 30 | 15 | 4.7176 | 4.6397 | -1.7% | -0.6% | -3.5% to +3.0% | not proven | not measured |
| what breaks when it changes | requests | 30 | 15 | 131 | 117.5 | -10.3% | -8.5% | -12.7% to -1.7% | fewer requests | not measured |
| what breaks when it changes | tool calls | 30 | 15 | 108 | 90 | -16.7% | -14.2% | -19.5% to -7.3% | fewer tool calls | not measured |
| what breaks when it changes | total time in ms | 30 | 15 | 592,458 | 465,438 | -21.4% | -20.8% | -23.7% to -17.0% | not asked | not measured |
| what breaks when it changes | time waiting for the model in ms | 30 | 15 | 566,646 | 443,048 | -21.8% | -21.6% | -24.5% to -17.7% | not asked | not measured |
| what breaks when it changes | time in tools in ms | 30 | 15 | 11,386 | 6,267 | -45.0% | -26.6% | -33.3% to -19.7% | not asked | not measured |
| what breaks when it changes | reasoning calls | 30 | 15 | 78.5 | 68.5 | -12.7% | -10.0% | -17.0% to +1.4% | not asked | not measured |
| what breaks when it changes | tokens from the cache in percent | 30 | 15 | 68.99 | 67.53 | -2.1% | -2.0% | -3.9% to +2.0% | not asked | not measured |
| what breaks when it changes | commands that asked the internet | 30 | 15 | 2 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 30 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 30 | 15 | 939,300 | 968,946 | +3.2% | +4.1% | +1.5% to +7.5% | not asked | not measured |
| what breaks when it changes | cached input tokens | 30 | 15 | 2,481,674 | 2,288,042 | -7.8% | -1.6% | -9.7% to +10.5% | not asked | not measured |
| what breaks when it changes | output tokens | 30 | 15 | 71,278 | 53,554 | -24.9% | -25.0% | -29.1% to -20.7% | not asked | not measured |
| what breaks when it changes | thinking tokens | 30 | 15 | 25,779 | 21,405 | -17.0% | -17.6% | -26.5% to -10.0% | not asked | not measured |
| how one function reaches another | cost in dollars | 30 | 15 | 4.3667 | 4.3842 | +0.4% | +1.4% | -3.6% to +6.3% | not proven | not measured |
| how one function reaches another | requests | 30 | 15 | 123 | 117.5 | -4.5% | -3.9% | -10.5% to +1.9% | not proven | not measured |
| how one function reaches another | tool calls | 30 | 15 | 105 | 91 | -13.3% | -11.4% | -19.5% to -1.7% | not proven | not measured |
| how one function reaches another | total time in ms | 30 | 15 | 474,240 | 363,688 | -23.3% | -23.0% | -26.5% to -17.8% | not asked | not measured |
| how one function reaches another | time waiting for the model in ms | 30 | 15 | 456,842 | 344,985 | -24.5% | -24.2% | -27.9% to -19.0% | not asked | not measured |
| how one function reaches another | time in tools in ms | 30 | 15 | 2,773 | 2,378 | -14.2% | -10.2% | -20.8% to -2.6% | not asked | not measured |
| how one function reaches another | reasoning calls | 30 | 15 | 61 | 56.5 | -7.4% | -11.2% | -25.1% to +4.9% | not asked | not measured |
| how one function reaches another | tokens from the cache in percent | 30 | 15 | 67.91 | 68.7 | +1.2% | +1.3% | -1.0% to +3.4% | not asked | not measured |
| how one function reaches another | commands that asked the internet | 30 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 30 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 30 | 15 | 892,796 | 935,550 | +4.8% | +5.7% | +0.1% to +10.5% | not asked | not measured |
| how one function reaches another | cached input tokens | 30 | 15 | 2,198,278 | 2,305,204 | +4.9% | +6.8% | -5.2% to +20.1% | not asked | not measured |
| how one function reaches another | output tokens | 30 | 15 | 57,614 | 41,196 | -28.5% | -29.2% | -33.7% to -22.8% | not asked | not measured |
| how one function reaches another | thinking tokens | 30 | 15 | 18,335 | 13,472 | -26.5% | -27.0% | -37.2% to -17.4% | not asked | not measured |

## Every item: cost in dollars

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 0.129268 | 0.137863 | 0.152276 |
| `compose-breaks-2` | 0.22113 | 0.201934 | 0.225148 |
| `compose-path` | 0.261866 | 0.241666 | 0.296049 |
| `compose-path-2` | 0.155568 | 0.140059 | 0.141836 |
| `exa-breaks-1` | 0.174448 | 0.176311 | 0.159572 |
| `exa-breaks-2` | 0.134201 | 0.132549 | 0.121763 |
| `exa-path` | 0.156149 | 0.127829 | 0.147225 |
| `exa-path-2` | 0.140944 | 0.135427 | 0.138431 |
| `fastapi-breaks-1` | 0.13036 | 0.127762 | 0.14297 |
| `fastapi-breaks-2` | 0.227761 | 0.191626 | 0.238766 |
| `fastapi-path` | 0.141089 | 0.129596 | 0.120917 |
| `fastapi-path-2` | 0.156611 | 0.147417 | 0.127178 |
| `gorm-breaks-1` | 0.181986 | 0.163214 | 0.14748 |
| `gorm-breaks-2` | 0.142778 | 0.139625 | 0.13585 |
| `gorm-path` | 0.128181 | 0.139259 | 0.148776 |
| `gorm-path-2` | 0.139247 | 0.150211 | 0.151093 |
| `llamafactory-breaks-1` | 0.141863 | 0.151705 | 0.129019 |
| `llamafactory-breaks-3` | 0.143151 | 0.152167 | 0.139672 |
| `llamafactory-path` | 0.202714 | 0.182025 | 0.177555 |
| `llamafactory-path-2` | 0.126436 | 0.140838 | 0.129817 |
| `mkcert-breaks-1` | 0.119305 | 0.119295 | 0.113955 |
| `mkcert-breaks-2` | 0.12228 | 0.130681 | 0.111508 |
| `mkcert-path` | 0.121244 | 0.124976 | 0.111684 |
| `mkcert-path-2` | 0.110448 | 0.116982 | 0.11034 |
| `nativefier-breaks-1` | 0.120677 | 0.12645 | 0.108904 |
| `nativefier-breaks-5` | 0.163599 | 0.146341 | 0.13583 |
| `nativefier-path` | 0.108312 | 0.134718 | 0.11517 |
| `nativefier-path-2` | 0.115695 | 0.130531 | 0.117773 |
| `nextchat-breaks-1` | 0.18975 | 0.184337 | 0.176185 |
| `nextchat-breaks-2` | 0.121529 | 0.135525 | 0.114258 |
| `nextchat-path` | 0.115971 | 0.121817 | 0.125592 |
| `nextchat-path-2` | 0.133815 | 0.125861 | 0.135538 |
| `puppeteer-breaks-1` | 0.145727 | 0.148832 | 0.172835 |
| `puppeteer-breaks-4` | 0.198157 | 0.17141 | 0.185356 |
| `puppeteer-path` | 0.135369 | 0.153522 | 0.142637 |
| `puppeteer-path-2` | 0.214615 | 0.205122 | 0.219373 |
| `starship-breaks-1` | 0.149924 | 0.141008 | 0.15099 |
| `starship-breaks-2` | 0.132754 | 0.139943 | 0.136075 |
| `starship-path-2` | 0.14976 | 0.157024 | 0.150981 |
| `starship-path-5` | 0.102466 | 0.116143 | 0.0981519 |
| `tabby-breaks-1` | 0.163437 | 0.168624 | 0.157238 |
| `tabby-breaks-3` | 0.170164 | 0.151995 | 0.178311 |
| `tabby-path` | 0.187452 | 0.129033 | 0.144328 |
| `tabby-path-2` | 0.170151 | 0.18841 | 0.169195 |
| `thefuck-breaks-3` | 0.103056 | 0.110133 | 0.111747 |
| `thefuck-breaks-4` | 0.102584 | 0.105772 | 0.101909 |
| `thefuck-path` | 0.138462 | 0.154626 | 0.132883 |
| `thefuck-path-2` | 0.109549 | 0.124733 | 0.103801 |
| `typst-breaks-1` | 0.181151 | 0.195494 | 0.193392 |
| `typst-breaks-2` | 0.0985933 | 0.114248 | 0.104218 |
| `typst-path` | 0.107022 | 0.115539 | 0.100444 |
| `typst-path-2` | 0.164245 | 0.166236 | 0.159171 |
| `v2ray-core-breaks-2` | 0.13383 | 0.132579 | 0.134734 |
| `v2ray-core-breaks-3` | 0.196674 | 0.198617 | 0.198606 |
| `v2ray-core-path` | 0.14707 | 0.137747 | 0.139016 |
| `v2ray-core-path-2` | 0.0992408 | 0.108684 | 0.0955747 |
| `yazi-breaks-1` | 0.214849 | 0.210387 | 0.207323 |
| `yazi-breaks-2` | 0.262638 | 0.233229 | 0.266801 |
| `yazi-path` | 0.176938 | 0.175736 | 0.194112 |
| `yazi-path-2` | 0.150027 | 0.162445 | 0.156925 |

## Every item: requests

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 3 | 3 | 4 |
| `compose-breaks-2` | 5 | 4.5 | 6.5 |
| `compose-path` | 7 | 7 | 8 |
| `compose-path-2` | 4 | 3.5 | 4.5 |
| `exa-breaks-1` | 4.5 | 5 | 4 |
| `exa-breaks-2` | 4 | 3.5 | 3 |
| `exa-path` | 4 | 3.5 | 3.5 |
| `exa-path-2` | 4 | 3.5 | 5 |
| `fastapi-breaks-1` | 4.5 | 4.5 | 5.5 |
| `fastapi-breaks-2` | 11 | 7 | 11 |
| `fastapi-path` | 5 | 3.5 | 3 |
| `fastapi-path-2` | 6.5 | 4.5 | 5 |
| `gorm-breaks-1` | 4 | 3.5 | 3.5 |
| `gorm-breaks-2` | 3.5 | 3 | 3 |
| `gorm-path` | 4 | 3.5 | 4 |
| `gorm-path-2` | 3 | 3.5 | 4 |
| `llamafactory-breaks-1` | 3.5 | 4 | 3.5 |
| `llamafactory-breaks-3` | 3.5 | 3.5 | 3.5 |
| `llamafactory-path` | 4.5 | 4 | 4 |
| `llamafactory-path-2` | 4 | 4 | 3.5 |
| `mkcert-breaks-1` | 3.5 | 3 | 3.5 |
| `mkcert-breaks-2` | 3.5 | 3 | 3.5 |
| `mkcert-path` | 3 | 3 | 3 |
| `mkcert-path-2` | 3.5 | 3 | 3.5 |
| `nativefier-breaks-1` | 5 | 4 | 3.5 |
| `nativefier-breaks-5` | 4 | 4.5 | 4 |
| `nativefier-path` | 3 | 4 | 3.5 |
| `nativefier-path-2` | 3.5 | 3.5 | 3.5 |
| `nextchat-breaks-1` | 5 | 3.5 | 4 |
| `nextchat-breaks-2` | 3 | 3 | 3 |
| `nextchat-path` | 3.5 | 3 | 4 |
| `nextchat-path-2` | 3.5 | 3.5 | 3.5 |
| `puppeteer-breaks-1` | 4.5 | 4 | 5.5 |
| `puppeteer-breaks-4` | 5.5 | 4.5 | 4.5 |
| `puppeteer-path` | 5 | 4.5 | 4.5 |
| `puppeteer-path-2` | 6 | 6 | 7 |
| `starship-breaks-1` | 4 | 3 | 3.5 |
| `starship-breaks-2` | 3.5 | 3.5 | 4.5 |
| `starship-path-2` | 5 | 5 | 5.5 |
| `starship-path-5` | 3 | 4 | 3.5 |
| `tabby-breaks-1` | 4 | 4 | 4 |
| `tabby-breaks-3` | 5 | 4 | 5.5 |
| `tabby-path` | 4 | 3.5 | 4.5 |
| `tabby-path-2` | 5 | 5 | 5 |
| `thefuck-breaks-3` | 3 | 3 | 4 |
| `thefuck-breaks-4` | 4 | 3.5 | 4 |
| `thefuck-path` | 4 | 4 | 3.5 |
| `thefuck-path-2` | 3 | 3.5 | 3 |
| `typst-breaks-1` | 5 | 5.5 | 5.5 |
| `typst-breaks-2` | 2.5 | 3 | 3 |
| `typst-path` | 3.5 | 3 | 3 |
| `typst-path-2` | 4 | 4.5 | 5 |
| `v2ray-core-breaks-2` | 3.5 | 3.5 | 3.5 |
| `v2ray-core-breaks-3` | 5 | 4.5 | 4.5 |
| `v2ray-core-path` | 4.5 | 4 | 4.5 |
| `v2ray-core-path-2` | 3 | 3 | 3 |
| `yazi-breaks-1` | 5 | 4.5 | 4.5 |
| `yazi-breaks-2` | 6 | 4.5 | 7 |
| `yazi-path` | 4 | 4 | 4.5 |
| `yazi-path-2` | 3 | 3 | 3.5 |

## Every item: tool calls

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 2 | 2 | 3 |
| `compose-breaks-2` | 5 | 4 | 5.5 |
| `compose-path` | 8 | 7 | 9 |
| `compose-path-2` | 3 | 2.5 | 3.5 |
| `exa-breaks-1` | 3.5 | 4 | 3 |
| `exa-breaks-2` | 3 | 2.5 | 2 |
| `exa-path` | 3 | 2.5 | 2.5 |
| `exa-path-2` | 3 | 2.5 | 4 |
| `fastapi-breaks-1` | 3.5 | 3.5 | 4.5 |
| `fastapi-breaks-2` | 10 | 6 | 10.5 |
| `fastapi-path` | 4 | 2.5 | 2 |
| `fastapi-path-2` | 5.5 | 3.5 | 4 |
| `gorm-breaks-1` | 3.5 | 2.5 | 3 |
| `gorm-breaks-2` | 2.5 | 2 | 2 |
| `gorm-path` | 3 | 2.5 | 3 |
| `gorm-path-2` | 2 | 2.5 | 3 |
| `llamafactory-breaks-1` | 2.5 | 3 | 2.5 |
| `llamafactory-breaks-3` | 2.5 | 2.5 | 2.5 |
| `llamafactory-path` | 4.5 | 3 | 5 |
| `llamafactory-path-2` | 3.5 | 3 | 2.5 |
| `mkcert-breaks-1` | 2.5 | 2 | 2.5 |
| `mkcert-breaks-2` | 3 | 2 | 2.5 |
| `mkcert-path` | 2.5 | 2.5 | 2 |
| `mkcert-path-2` | 2.5 | 2 | 2.5 |
| `nativefier-breaks-1` | 4 | 3 | 2.5 |
| `nativefier-breaks-5` | 3 | 3.5 | 3 |
| `nativefier-path` | 2 | 3 | 2.5 |
| `nativefier-path-2` | 2.5 | 2.5 | 2.5 |
| `nextchat-breaks-1` | 4.5 | 3 | 4 |
| `nextchat-breaks-2` | 2 | 2 | 2 |
| `nextchat-path` | 3.5 | 2 | 3 |
| `nextchat-path-2` | 2.5 | 2.5 | 3 |
| `puppeteer-breaks-1` | 4 | 3 | 4.5 |
| `puppeteer-breaks-4` | 5 | 3.5 | 3.5 |
| `puppeteer-path` | 5 | 3.5 | 3.5 |
| `puppeteer-path-2` | 6 | 6 | 7 |
| `starship-breaks-1` | 3 | 2 | 3.5 |
| `starship-breaks-2` | 2.5 | 2.5 | 3.5 |
| `starship-path-2` | 5 | 4 | 5 |
| `starship-path-5` | 2 | 3 | 3 |
| `tabby-breaks-1` | 3.5 | 3.5 | 3.5 |
| `tabby-breaks-3` | 5 | 3.5 | 5 |
| `tabby-path` | 4 | 2.5 | 3.5 |
| `tabby-path-2` | 5 | 4 | 5 |
| `thefuck-breaks-3` | 2 | 2 | 3 |
| `thefuck-breaks-4` | 3 | 2.5 | 3 |
| `thefuck-path` | 3.5 | 3.5 | 2.5 |
| `thefuck-path-2` | 2 | 2.5 | 2 |
| `typst-breaks-1` | 4.5 | 4.5 | 4.5 |
| `typst-breaks-2` | 2 | 2 | 2 |
| `typst-path` | 2.5 | 2 | 2 |
| `typst-path-2` | 3.5 | 4 | 4.5 |
| `v2ray-core-breaks-2` | 2.5 | 2.5 | 2.5 |
| `v2ray-core-breaks-3` | 4 | 3.5 | 3.5 |
| `v2ray-core-path` | 4 | 3 | 4 |
| `v2ray-core-path-2` | 2 | 2 | 2 |
| `yazi-breaks-1` | 4.5 | 3.5 | 4 |
| `yazi-breaks-2` | 5.5 | 4 | 7.5 |
| `yazi-path` | 3.5 | 3 | 3.5 |
| `yazi-path-2` | 2 | 2 | 2.5 |

## Every item: total time in ms

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 13,338 | 11,010 | 15,112 |
| `compose-breaks-2` | 24,536 | 22,026 | 26,792 |
| `compose-path` | 36,238 | 28,330 | 36,210 |
| `compose-path-2` | 17,877 | 12,410 | 14,768 |
| `exa-breaks-1` | 22,557 | 18,710 | 17,988 |
| `exa-breaks-2` | 15,730 | 10,959 | 11,539 |
| `exa-path` | 15,730 | 11,038 | 11,782 |
| `exa-path-2` | 16,506 | 13,486 | 16,025 |
| `fastapi-breaks-1` | 18,628 | 15,298 | 19,876 |
| `fastapi-breaks-2` | 51,588 | 33,436 | 51,541 |
| `fastapi-path` | 17,446 | 10,640 | 11,213 |
| `fastapi-path-2` | 21,266 | 15,204 | 15,138 |
| `gorm-breaks-1` | 20,390 | 16,350 | 16,268 |
| `gorm-breaks-2` | 17,184 | 13,096 | 12,721 |
| `gorm-path` | 13,237 | 8,910 | 11,990 |
| `gorm-path-2` | 16,018 | 11,684 | 16,694 |
| `llamafactory-breaks-1` | 14,296 | 13,244 | 13,456 |
| `llamafactory-breaks-3` | 16,482 | 13,526 | 14,264 |
| `llamafactory-path` | 18,210 | 14,484 | 16,692 |
| `llamafactory-path-2` | 9,724 | 8,992 | 8,856 |
| `mkcert-breaks-1` | 18,718 | 13,351 | 16,654 |
| `mkcert-breaks-2` | 10,024 | 9,326 | 9,672 |
| `mkcert-path` | 12,117 | 9,198 | 9,077 |
| `mkcert-path-2` | 10,693 | 8,811 | 9,102 |
| `nativefier-breaks-1` | 19,844 | 15,220 | 15,612 |
| `nativefier-breaks-5` | 15,298 | 12,544 | 13,478 |
| `nativefier-path` | 10,348 | 10,536 | 9,483 |
| `nativefier-path-2` | 12,529 | 11,046 | 10,264 |
| `nextchat-breaks-1` | 27,096 | 19,591 | 20,038 |
| `nextchat-breaks-2` | 13,509 | 12,414 | 12,213 |
| `nextchat-path` | 10,848 | 8,822 | 11,260 |
| `nextchat-path-2` | 14,624 | 8,760 | 11,840 |
| `puppeteer-breaks-1` | 18,914 | 15,931 | 20,239 |
| `puppeteer-breaks-4` | 23,609 | 14,778 | 17,226 |
| `puppeteer-path` | 12,898 | 10,400 | 12,785 |
| `puppeteer-path-2` | 25,743 | 20,021 | 44,184 |
| `starship-breaks-1` | 15,756 | 9,827 | 12,611 |
| `starship-breaks-2` | 18,095 | 15,729 | 20,434 |
| `starship-path-2` | 16,696 | 12,802 | 14,776 |
| `starship-path-5` | 8,599 | 7,800 | 7,071 |
| `tabby-breaks-1` | 26,458 | 20,350 | 20,324 |
| `tabby-breaks-3` | 21,242 | 15,147 | 21,246 |
| `tabby-path` | 17,743 | 10,752 | 14,430 |
| `tabby-path-2` | 19,790 | 17,126 | 18,928 |
| `thefuck-breaks-3` | 10,344 | 8,252 | 12,104 |
| `thefuck-breaks-4` | 11,534 | 7,655 | 9,631 |
| `thefuck-path` | 18,772 | 16,374 | 15,419 |
| `thefuck-path-2` | 10,903 | 9,510 | 7,670 |
| `typst-breaks-1` | 22,538 | 21,210 | 21,318 |
| `typst-breaks-2` | 9,553 | 7,988 | 9,022 |
| `typst-path` | 9,540 | 6,368 | 7,558 |
| `typst-path-2` | 18,705 | 14,976 | 19,895 |
| `v2ray-core-breaks-2` | 15,484 | 13,146 | 14,152 |
| `v2ray-core-breaks-3` | 26,279 | 24,471 | 23,989 |
| `v2ray-core-path` | 18,885 | 13,788 | 18,605 |
| `v2ray-core-path-2` | 9,994 | 8,122 | 8,098 |
| `yazi-breaks-1` | 25,164 | 21,762 | 24,042 |
| `yazi-breaks-2` | 28,272 | 19,092 | 28,772 |
| `yazi-path` | 19,756 | 13,540 | 19,260 |
| `yazi-path-2` | 12,804 | 9,754 | 11,290 |

## Every item: time waiting for the model in ms

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 12,668 | 10,293 | 14,371 |
| `compose-breaks-2` | 23,706 | 21,224 | 25,932 |
| `compose-path` | 35,225 | 27,347 | 34,810 |
| `compose-path-2` | 17,290 | 11,733 | 14,090 |
| `exa-breaks-1` | 22,064 | 18,055 | 17,402 |
| `exa-breaks-2` | 15,186 | 10,350 | 11,020 |
| `exa-path` | 15,244 | 10,434 | 11,295 |
| `exa-path-2` | 15,994 | 12,900 | 15,473 |
| `fastapi-breaks-1` | 17,736 | 14,504 | 18,602 |
| `fastapi-breaks-2` | 43,136 | 29,113 | 43,579 |
| `fastapi-path` | 16,784 | 10,012 | 10,592 |
| `fastapi-path-2` | 20,533 | 14,529 | 14,472 |
| `gorm-breaks-1` | 19,906 | 15,780 | 15,752 |
| `gorm-breaks-2` | 16,718 | 12,550 | 12,263 |
| `gorm-path` | 12,616 | 8,275 | 11,370 |
| `gorm-path-2` | 15,538 | 11,108 | 16,132 |
| `llamafactory-breaks-1` | 13,708 | 12,620 | 12,850 |
| `llamafactory-breaks-3` | 15,875 | 12,919 | 13,682 |
| `llamafactory-path` | 17,596 | 13,929 | 16,094 |
| `llamafactory-path-2` | 9,170 | 8,409 | 8,308 |
| `mkcert-breaks-1` | 18,111 | 12,705 | 15,970 |
| `mkcert-breaks-2` | 9,594 | 8,822 | 9,254 |
| `mkcert-path` | 11,588 | 8,646 | 8,547 |
| `mkcert-path-2` | 10,234 | 8,225 | 8,636 |
| `nativefier-breaks-1` | 19,341 | 14,696 | 15,161 |
| `nativefier-breaks-5` | 14,814 | 12,004 | 13,002 |
| `nativefier-path` | 9,854 | 9,965 | 9,017 |
| `nativefier-path-2` | 12,087 | 10,504 | 9,808 |
| `nextchat-breaks-1` | 26,570 | 19,040 | 19,518 |
| `nextchat-breaks-2` | 12,991 | 11,847 | 11,732 |
| `nextchat-path` | 10,386 | 8,264 | 10,781 |
| `nextchat-path-2` | 14,139 | 8,111 | 11,360 |
| `puppeteer-breaks-1` | 18,266 | 15,340 | 19,641 |
| `puppeteer-breaks-4` | 23,040 | 14,156 | 16,684 |
| `puppeteer-path` | 12,372 | 9,802 | 12,270 |
| `puppeteer-path-2` | 25,046 | 19,236 | 28,128 |
| `starship-breaks-1` | 15,112 | 9,229 | 12,008 |
| `starship-breaks-2` | 17,564 | 15,153 | 19,804 |
| `starship-path-2` | 16,130 | 12,174 | 14,200 |
| `starship-path-5` | 8,096 | 7,254 | 6,576 |
| `tabby-breaks-1` | 25,779 | 19,722 | 19,699 |
| `tabby-breaks-3` | 20,547 | 14,432 | 20,609 |
| `tabby-path` | 17,182 | 10,131 | 13,842 |
| `tabby-path-2` | 18,662 | 16,294 | 17,743 |
| `thefuck-breaks-3` | 9,840 | 7,692 | 11,589 |
| `thefuck-breaks-4` | 11,056 | 7,088 | 9,126 |
| `thefuck-path` | 18,275 | 15,790 | 14,948 |
| `thefuck-path-2` | 10,448 | 8,944 | 7,209 |
| `typst-breaks-1` | 21,844 | 20,532 | 20,603 |
| `typst-breaks-2` | 8,938 | 7,341 | 8,422 |
| `typst-path` | 8,964 | 5,770 | 6,976 |
| `typst-path-2` | 18,077 | 14,294 | 19,223 |
| `v2ray-core-breaks-2` | 14,862 | 12,540 | 13,553 |
| `v2ray-core-breaks-3` | 25,680 | 23,856 | 23,405 |
| `v2ray-core-path` | 18,304 | 13,202 | 17,875 |
| `v2ray-core-path-2` | 9,491 | 7,564 | 7,586 |
| `yazi-breaks-1` | 24,528 | 21,088 | 23,450 |
| `yazi-breaks-2` | 27,466 | 18,358 | 27,856 |
| `yazi-path` | 19,257 | 12,967 | 18,582 |
| `yazi-path-2` | 12,262 | 9,169 | 10,758 |

## Every item: time in tools in ms

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 98 | 79 | 134.5 |
| `compose-breaks-2` | 137.5 | 128 | 217 |
| `compose-path` | 249.5 | 245 | 761.5 |
| `compose-path-2` | 81.5 | 82 | 150.5 |
| `exa-breaks-1` | 105.5 | 100 | 200 |
| `exa-breaks-2` | 128.5 | 66 | 65.5 |
| `exa-path` | 72.5 | 65 | 66 |
| `exa-path-2` | 88 | 68 | 138.5 |
| `fastapi-breaks-1` | 279 | 163 | 486.5 |
| `fastapi-breaks-2` | 7,929 | 3,768 | 7,443 |
| `fastapi-path` | 123 | 73 | 87.5 |
| `fastapi-path-2` | 205 | 117 | 125 |
| `gorm-breaks-1` | 82 | 64 | 88 |
| `gorm-breaks-2` | 64 | 47 | 56.5 |
| `gorm-path` | 84 | 65.5 | 94.5 |
| `gorm-path-2` | 63.5 | 73.5 | 142 |
| `llamafactory-breaks-1` | 76.5 | 80.5 | 85 |
| `llamafactory-breaks-3` | 82.5 | 62 | 87 |
| `llamafactory-path` | 71 | 56.5 | 76 |
| `llamafactory-path-2` | 48 | 58.5 | 58.5 |
| `mkcert-breaks-1` | 57 | 38 | 63 |
| `mkcert-breaks-2` | 47.5 | 39 | 51 |
| `mkcert-path` | 34 | 31 | 45.5 |
| `mkcert-path-2` | 44.5 | 32 | 45.5 |
| `nativefier-breaks-1` | 99.5 | 64.5 | 70 |
| `nativefier-breaks-5` | 76 | 58.5 | 79 |
| `nativefier-path` | 45 | 55 | 55.5 |
| `nativefier-path-2` | 50.5 | 49.5 | 60 |
| `nextchat-breaks-1` | 98.5 | 64 | 88.5 |
| `nextchat-breaks-2` | 95.5 | 53.5 | 76.5 |
| `nextchat-path` | 53.5 | 54 | 71.5 |
| `nextchat-path-2` | 59.5 | 45.5 | 54.5 |
| `puppeteer-breaks-1` | 177.5 | 90 | 168.5 |
| `puppeteer-breaks-4` | 144.5 | 104.5 | 115 |
| `puppeteer-path` | 78.5 | 70.5 | 79.5 |
| `puppeteer-path-2` | 283.5 | 266.5 | 15,652 |
| `starship-breaks-1` | 154.5 | 75.5 | 110.5 |
| `starship-breaks-2` | 95.5 | 85.5 | 140.5 |
| `starship-path-2` | 89 | 86.5 | 108.5 |
| `starship-path-5` | 45.5 | 54 | 45 |
| `tabby-breaks-1` | 109 | 87 | 93 |
| `tabby-breaks-3` | 181 | 93 | 134 |
| `tabby-path` | 66.5 | 75.5 | 94 |
| `tabby-path-2` | 243 | 94 | 152 |
| `thefuck-breaks-3` | 55.5 | 52 | 133.5 |
| `thefuck-breaks-4` | 74.5 | 60 | 86 |
| `thefuck-path` | 73 | 69 | 61 |
| `thefuck-path-2` | 42.5 | 57.5 | 46 |
| `typst-breaks-1` | 201.5 | 147 | 195 |
| `typst-breaks-2` | 54 | 57 | 69 |
| `typst-path` | 54.5 | 45 | 63 |
| `typst-path-2` | 108 | 103 | 138 |
| `v2ray-core-breaks-2` | 78 | 72 | 71 |
| `v2ray-core-breaks-3` | 123.5 | 115 | 125 |
| `v2ray-core-path` | 102.5 | 86.5 | 260 |
| `v2ray-core-path-2` | 50 | 47 | 54 |
| `yazi-breaks-1` | 214 | 159 | 155.5 |
| `yazi-breaks-2` | 266 | 194 | 436 |
| `yazi-path` | 87.5 | 78 | 133.5 |
| `yazi-path-2` | 76 | 74 | 74.5 |

## Every item: reasoning calls

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 1.5 | 1 | 2 |
| `compose-breaks-2` | 3 | 3 | 3.5 |
| `compose-path` | 4 | 5.5 | 4.5 |
| `compose-path-2` | 2.5 | 2 | 4 |
| `exa-breaks-1` | 2 | 3 | 2 |
| `exa-breaks-2` | 2 | 2 | 1.5 |
| `exa-path` | 2 | 1 | 1.5 |
| `exa-path-2` | 2.5 | 2 | 4 |
| `fastapi-breaks-1` | 2.5 | 2.5 | 3 |
| `fastapi-breaks-2` | 8 | 5 | 7 |
| `fastapi-path` | 3 | 2.5 | 1 |
| `fastapi-path-2` | 4 | 3 | 2.5 |
| `gorm-breaks-1` | 3 | 2 | 1.5 |
| `gorm-breaks-2` | 2 | 2 | 2 |
| `gorm-path` | 2 | 1.5 | 2 |
| `gorm-path-2` | 2 | 2.5 | 3 |
| `llamafactory-breaks-1` | 2 | 3 | 2.5 |
| `llamafactory-breaks-3` | 2.5 | 2 | 2 |
| `llamafactory-path` | 2.5 | 2 | 1.5 |
| `llamafactory-path-2` | 2 | 1.5 | 1.5 |
| `mkcert-breaks-1` | 2 | 1.5 | 2 |
| `mkcert-breaks-2` | 1.5 | 1.5 | 1.5 |
| `mkcert-path` | 1 | 1 | 1 |
| `mkcert-path-2` | 1.5 | 1 | 1.5 |
| `nativefier-breaks-1` | 4 | 3 | 2 |
| `nativefier-breaks-5` | 2.5 | 2 | 2 |
| `nativefier-path` | 1 | 2 | 1.5 |
| `nativefier-path-2` | 1.5 | 2 | 1.5 |
| `nextchat-breaks-1` | 3.5 | 2 | 2.5 |
| `nextchat-breaks-2` | 2 | 2 | 1.5 |
| `nextchat-path` | 1 | 1 | 1.5 |
| `nextchat-path-2` | 1.5 | 0.5 | 1 |
| `puppeteer-breaks-1` | 2.5 | 2.5 | 3 |
| `puppeteer-breaks-4` | 3 | 2.5 | 2 |
| `puppeteer-path` | 1.5 | 1.5 | 2 |
| `puppeteer-path-2` | 3 | 3.5 | 4.5 |
| `starship-breaks-1` | 3 | 2 | 1 |
| `starship-breaks-2` | 1.5 | 1.5 | 2.5 |
| `starship-path-2` | 2.5 | 2.5 | 3 |
| `starship-path-5` | 1 | 1.5 | 1.5 |
| `tabby-breaks-1` | 2 | 2 | 2 |
| `tabby-breaks-3` | 2.5 | 2.5 | 3.5 |
| `tabby-path` | 2 | 0.5 | 2 |
| `tabby-path-2` | 2.5 | 2 | 2 |
| `thefuck-breaks-3` | 1 | 1.5 | 1.5 |
| `thefuck-breaks-4` | 2.5 | 2 | 1.5 |
| `thefuck-path` | 1.5 | 2 | 2 |
| `thefuck-path-2` | 2 | 2 | 1 |
| `typst-breaks-1` | 2.5 | 3.5 | 3.5 |
| `typst-breaks-2` | 1 | 1 | 1 |
| `typst-path` | 1.5 | 1 | 1.5 |
| `typst-path-2` | 2 | 2.5 | 2.5 |
| `v2ray-core-breaks-2` | 2 | 1.5 | 2 |
| `v2ray-core-breaks-3` | 3.5 | 3 | 3 |
| `v2ray-core-path` | 2.5 | 2 | 2.5 |
| `v2ray-core-path-2` | 2 | 1.5 | 1 |
| `yazi-breaks-1` | 3.5 | 3 | 2.5 |
| `yazi-breaks-2` | 4 | 2.5 | 4.5 |
| `yazi-path` | 2 | 2 | 2 |
| `yazi-path-2` | 1 | 1 | 1.5 |

## Every item: tokens from the cache in percent

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 60.7431 | 62.2932 | 69.3731 |
| `compose-breaks-2` | 73.3214 | 71.6427 | 79.1625 |
| `compose-path` | 80.7445 | 81.4893 | 83.021 |
| `compose-path-2` | 68.0703 | 67.4079 | 73.4891 |
| `exa-breaks-1` | 70.5653 | 71.0179 | 69.0864 |
| `exa-breaks-2` | 67.9216 | 67.4157 | 59.945 |
| `exa-path` | 66.6717 | 67.246 | 62.0847 |
| `exa-path-2` | 66.6481 | 67.1511 | 72.051 |
| `fastapi-breaks-1` | 70.9657 | 73.177 | 73.8369 |
| `fastapi-breaks-2` | 86.8527 | 77.8043 | 86.4069 |
| `fastapi-path` | 75.1695 | 66.4114 | 58.0408 |
| `fastapi-path-2` | 78.5269 | 74.2747 | 76.1462 |
| `gorm-breaks-1` | 66.5778 | 62.6992 | 62.2548 |
| `gorm-breaks-2` | 63.233 | 60.7459 | 57.7079 |
| `gorm-path` | 70.0548 | 65.9221 | 66.9528 |
| `gorm-path-2` | 58.2342 | 65.1215 | 67.2839 |
| `llamafactory-breaks-1` | 65.1549 | 69.0802 | 65.3439 |
| `llamafactory-breaks-3` | 65.2206 | 66.6813 | 64.8299 |
| `llamafactory-path` | 67.0785 | 67.5353 | 67.263 |
| `llamafactory-path-2` | 68.5943 | 69.4936 | 64.439 |
| `mkcert-breaks-1` | 67.1613 | 63.8797 | 67.8212 |
| `mkcert-breaks-2` | 63.8033 | 60.0856 | 65.2492 |
| `mkcert-path` | 58.4808 | 61.1989 | 59.0528 |
| `mkcert-path-2` | 66.5438 | 62.5876 | 66.4845 |
| `nativefier-breaks-1` | 77.6726 | 64.5369 | 67.4711 |
| `nativefier-breaks-5` | 65.1066 | 72.6224 | 67.8845 |
| `nativefier-path` | 62.2307 | 70.4572 | 65.7264 |
| `nativefier-path-2` | 67.109 | 67.6443 | 66.5631 |
| `nextchat-breaks-1` | 73.2714 | 61.4323 | 66.424 |
| `nextchat-breaks-2` | 59.7518 | 61.7265 | 61.3136 |
| `nextchat-path` | 66.0519 | 62.3634 | 68.2636 |
| `nextchat-path-2` | 65.871 | 68.0268 | 65.0706 |
| `puppeteer-breaks-1` | 73.7232 | 71.6268 | 77.6851 |
| `puppeteer-breaks-4` | 75.2355 | 72.4043 | 68.8754 |
| `puppeteer-path` | 75.1673 | 72.2917 | 71.672 |
| `puppeteer-path-2` | 77.5814 | 78.474 | 80.2041 |
| `starship-breaks-1` | 68.6297 | 59.9512 | 61.2066 |
| `starship-breaks-2` | 65.2509 | 66.1724 | 73.8968 |
| `starship-path-2` | 75.1737 | 74.9597 | 77.9158 |
| `starship-path-5` | 61.0873 | 72.7608 | 66.6444 |
| `tabby-breaks-1` | 67.6977 | 69.0295 | 65.4198 |
| `tabby-breaks-3` | 72.5 | 69.5364 | 76.5266 |
| `tabby-path` | 63.9151 | 66.0613 | 72.1072 |
| `tabby-path-2` | 73.4151 | 74.3724 | 73.1572 |
| `thefuck-breaks-3` | 62.0006 | 64.4589 | 69.356 |
| `thefuck-breaks-4` | 70.964 | 64.016 | 71.5281 |
| `thefuck-path` | 68.0014 | 68.1615 | 64.3166 |
| `thefuck-path-2` | 61.2687 | 67.2625 | 61.5859 |
| `typst-breaks-1` | 72.13 | 76.4569 | 75.2554 |
| `typst-breaks-2` | 53.9664 | 63.1537 | 61.6262 |
| `typst-path` | 66.7245 | 62.8391 | 62.2892 |
| `typst-path-2` | 65.537 | 72.9945 | 73.693 |
| `v2ray-core-breaks-2` | 63.9347 | 66.5508 | 63.3428 |
| `v2ray-core-breaks-3` | 74.3271 | 71.858 | 65.1135 |
| `v2ray-core-path` | 72.1044 | 71.1449 | 73.0846 |
| `v2ray-core-path-2` | 63.0574 | 64.0332 | 63.1709 |
| `yazi-breaks-1` | 73.5524 | 72.3547 | 69.7788 |
| `yazi-breaks-2` | 78.6105 | 71.3702 | 81.2617 |
| `yazi-path` | 68.2757 | 70.8131 | 71.2795 |
| `yazi-path-2` | 59.9033 | 60.5088 | 64.5496 |

## Every item: commands that asked the internet

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 0 | 0 | 0 |
| `compose-breaks-2` | 0 | 0 | 0 |
| `compose-path` | 0 | 0 | 0 |
| `compose-path-2` | 0 | 0 | 0 |
| `exa-breaks-1` | 0 | 0 | 0 |
| `exa-breaks-2` | 0 | 0 | 0 |
| `exa-path` | 0 | 0 | 0 |
| `exa-path-2` | 0 | 0 | 0 |
| `fastapi-breaks-1` | 0 | 0 | 1 |
| `fastapi-breaks-2` | 2 | 2 | 3 |
| `fastapi-path` | 0 | 0 | 0 |
| `fastapi-path-2` | 0 | 0 | 0 |
| `gorm-breaks-1` | 0 | 0 | 0 |
| `gorm-breaks-2` | 0 | 0 | 0 |
| `gorm-path` | 0 | 0 | 0 |
| `gorm-path-2` | 0 | 0 | 0 |
| `llamafactory-breaks-1` | 0 | 0 | 0 |
| `llamafactory-breaks-3` | 0 | 0 | 0 |
| `llamafactory-path` | 0 | 0 | 0 |
| `llamafactory-path-2` | 0 | 0 | 0 |
| `mkcert-breaks-1` | 0 | 0 | 0 |
| `mkcert-breaks-2` | 0 | 0 | 0 |
| `mkcert-path` | 0 | 0 | 0 |
| `mkcert-path-2` | 0 | 0 | 0 |
| `nativefier-breaks-1` | 0 | 0 | 0 |
| `nativefier-breaks-5` | 0 | 0 | 0 |
| `nativefier-path` | 0 | 0 | 0 |
| `nativefier-path-2` | 0 | 0 | 0 |
| `nextchat-breaks-1` | 0 | 0 | 0 |
| `nextchat-breaks-2` | 0 | 0 | 0 |
| `nextchat-path` | 0 | 0 | 0 |
| `nextchat-path-2` | 0 | 0 | 0 |
| `puppeteer-breaks-1` | 0 | 0 | 0 |
| `puppeteer-breaks-4` | 0 | 0 | 0 |
| `puppeteer-path` | 0 | 0 | 0 |
| `puppeteer-path-2` | 0 | 0 | 0.5 |
| `starship-breaks-1` | 0 | 0 | 0 |
| `starship-breaks-2` | 0 | 0 | 0 |
| `starship-path-2` | 0 | 0 | 0 |
| `starship-path-5` | 0 | 0 | 0 |
| `tabby-breaks-1` | 0 | 0 | 0 |
| `tabby-breaks-3` | 0 | 0 | 0 |
| `tabby-path` | 0 | 0 | 0 |
| `tabby-path-2` | 0 | 0 | 0 |
| `thefuck-breaks-3` | 0 | 0 | 0 |
| `thefuck-breaks-4` | 0 | 0 | 0 |
| `thefuck-path` | 0 | 0 | 0 |
| `thefuck-path-2` | 0 | 0 | 0 |
| `typst-breaks-1` | 0 | 0 | 0 |
| `typst-breaks-2` | 0 | 0 | 0 |
| `typst-path` | 0 | 0 | 0 |
| `typst-path-2` | 0 | 0 | 0 |
| `v2ray-core-breaks-2` | 0 | 0 | 0 |
| `v2ray-core-breaks-3` | 0 | 0 | 0 |
| `v2ray-core-path` | 0 | 0 | 0 |
| `v2ray-core-path-2` | 0 | 0 | 0 |
| `yazi-breaks-1` | 0 | 0 | 0 |
| `yazi-breaks-2` | 0 | 0 | 0 |
| `yazi-path` | 0 | 0 | 0 |
| `yazi-path-2` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 27,406 | 30,138 | 31,744 |
| `compose-breaks-2` | 44,730 | 41,009 | 43,699 |
| `compose-path` | 48,416 | 45,463 | 55,350 |
| `compose-path-2` | 31,520 | 29,730 | 28,975 |
| `exa-breaks-1` | 34,552 | 35,974 | 32,922 |
| `exa-breaks-2` | 27,496 | 28,740 | 26,096 |
| `exa-path` | 32,336 | 27,305 | 32,078 |
| `exa-path-2` | 28,580 | 28,367 | 27,708 |
| `fastapi-breaks-1` | 25,118 | 25,503 | 26,942 |
| `fastapi-breaks-2` | 35,818 | 34,571 | 37,982 |
| `fastapi-path` | 27,703 | 28,160 | 26,090 |
| `fastapi-path-2` | 29,248 | 30,031 | 25,250 |
| `gorm-breaks-1` | 37,285 | 34,338 | 30,608 |
| `gorm-breaks-2` | 29,372 | 30,011 | 29,304 |
| `gorm-path` | 26,266 | 31,047 | 31,847 |
| `gorm-path-2` | 29,037 | 32,999 | 31,578 |
| `llamafactory-breaks-1` | 30,041 | 32,416 | 27,138 |
| `llamafactory-breaks-3` | 29,176 | 32,120 | 29,062 |
| `llamafactory-path` | 42,812 | 39,010 | 37,300 |
| `llamafactory-path-2` | 27,410 | 31,036 | 28,660 |
| `mkcert-breaks-1` | 23,084 | 25,101 | 22,496 |
| `mkcert-breaks-2` | 26,636 | 29,084 | 24,217 |
| `mkcert-path` | 25,976 | 27,734 | 24,708 |
| `mkcert-path-2` | 23,406 | 26,056 | 24,104 |
| `nativefier-breaks-1` | 22,752 | 25,826 | 21,500 |
| `nativefier-breaks-5` | 34,492 | 30,988 | 28,449 |
| `nativefier-path` | 23,030 | 28,858 | 24,882 |
| `nativefier-path-2` | 24,128 | 27,990 | 25,200 |
| `nextchat-breaks-1` | 36,664 | 38,571 | 36,174 |
| `nextchat-breaks-2` | 25,290 | 29,128 | 23,856 |
| `nextchat-path` | 24,559 | 26,942 | 26,592 |
| `nextchat-path-2` | 27,277 | 27,496 | 28,816 |
| `puppeteer-breaks-1` | 28,363 | 30,570 | 33,860 |
| `puppeteer-breaks-4` | 39,002 | 36,196 | 38,946 |
| `puppeteer-path` | 28,050 | 33,384 | 30,116 |
| `puppeteer-path-2` | 41,742 | 41,020 | 40,541 |
| `starship-breaks-1` | 31,146 | 31,404 | 32,801 |
| `starship-breaks-2` | 25,919 | 28,568 | 25,778 |
| `starship-path-2` | 30,120 | 33,016 | 30,810 |
| `starship-path-5` | 22,392 | 25,413 | 21,610 |
| `tabby-breaks-1` | 31,013 | 34,198 | 31,389 |
| `tabby-breaks-3` | 33,739 | 31,743 | 35,363 |
| `tabby-path` | 39,048 | 27,852 | 29,740 |
| `tabby-path-2` | 34,234 | 39,024 | 34,256 |
| `thefuck-breaks-3` | 21,926 | 24,463 | 22,956 |
| `thefuck-breaks-4` | 21,010 | 23,228 | 21,512 |
| `thefuck-path` | 27,384 | 31,800 | 27,391 |
| `thefuck-path-2` | 23,330 | 27,189 | 22,919 |
| `typst-breaks-1` | 36,309 | 39,845 | 39,227 |
| `typst-breaks-2` | 21,377 | 25,394 | 22,788 |
| `typst-path` | 22,978 | 26,488 | 22,494 |
| `typst-path-2` | 33,484 | 34,762 | 31,655 |
| `v2ray-core-breaks-2` | 27,504 | 27,914 | 28,496 |
| `v2ray-core-breaks-3` | 37,930 | 39,570 | 40,030 |
| `v2ray-core-path` | 29,240 | 28,988 | 27,355 |
| `v2ray-core-path-2` | 21,307 | 24,427 | 21,073 |
| `yazi-breaks-1` | 42,622 | 43,142 | 41,913 |
| `yazi-breaks-2` | 51,529 | 49,190 | 51,904 |
| `yazi-path` | 35,573 | 37,656 | 40,121 |
| `yazi-path-2` | 32,211 | 36,303 | 34,280 |

## Every item: cached input tokens

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 42,028 | 49,685 | 71,880 |
| `compose-breaks-2` | 122,516 | 104,859 | 182,982 |
| `compose-path` | 202,918 | 226,067 | 270,706 |
| `compose-path-2` | 67,186 | 63,448 | 82,594 |
| `exa-breaks-1` | 83,734 | 113,370 | 73,600 |
| `exa-breaks-2` | 65,396 | 61,413 | 38,906 |
| `exa-path` | 75,182 | 58,135 | 54,290 |
| `exa-path-2` | 64,402 | 60,378 | 96,414 |
| `fastapi-breaks-1` | 75,792 | 82,981 | 111,808 |
| `fastapi-breaks-2` | 279,428 | 166,845 | 293,836 |
| `fastapi-path` | 90,473 | 57,703 | 36,071 |
| `fastapi-path-2` | 138,934 | 88,864 | 86,680 |
| `gorm-breaks-1` | 74,268 | 60,763 | 52,668 |
| `gorm-breaks-2` | 52,118 | 46,332 | 39,364 |
| `gorm-path` | 70,278 | 61,547 | 74,992 |
| `gorm-path-2` | 40,508 | 63,435 | 73,298 |
| `llamafactory-breaks-1` | 58,076 | 79,174 | 52,906 |
| `llamafactory-breaks-3` | 55,528 | 65,708 | 54,377 |
| `llamafactory-path` | 97,923 | 86,663 | 82,875 |
| `llamafactory-path-2` | 65,902 | 78,124 | 53,444 |
| `mkcert-breaks-1` | 49,031 | 44,376 | 49,566 |
| `mkcert-breaks-2` | 48,519 | 43,450 | 47,190 |
| `mkcert-path` | 36,619 | 43,754 | 35,622 |
| `mkcert-path-2` | 47,913 | 43,504 | 49,359 |
| `nativefier-breaks-1` | 79,140 | 71,872 | 46,032 |
| `nativefier-breaks-5` | 64,292 | 83,402 | 59,848 |
| `nativefier-path` | 37,756 | 76,898 | 48,732 |
| `nativefier-path-2` | 50,974 | 60,649 | 51,938 |
| `nextchat-breaks-1` | 108,487 | 65,523 | 71,467 |
| `nextchat-breaks-2` | 37,277 | 46,780 | 37,738 |
| `nextchat-path` | 49,187 | 44,644 | 63,279 |
| `nextchat-path-2` | 54,763 | 60,592 | 55,010 |
| `puppeteer-breaks-1` | 80,927 | 77,058 | 120,340 |
| `puppeteer-breaks-4` | 119,895 | 97,291 | 87,284 |
| `puppeteer-path` | 84,665 | 88,320 | 79,112 |
| `puppeteer-path-2` | 144,578 | 155,311 | 187,567 |
| `starship-breaks-1` | 68,132 | 46,956 | 52,901 |
| `starship-breaks-2` | 50,822 | 57,731 | 74,362 |
| `starship-path-2` | 91,066 | 106,126 | 110,762 |
| `starship-path-5` | 35,152 | 67,820 | 44,629 |
| `tabby-breaks-1` | 65,056 | 75,876 | 66,679 |
| `tabby-breaks-3` | 90,976 | 71,590 | 113,258 |
| `tabby-path` | 83,408 | 56,389 | 79,277 |
| `tabby-path-2` | 101,527 | 122,172 | 99,461 |
| `thefuck-breaks-3` | 35,775 | 44,376 | 58,110 |
| `thefuck-breaks-4` | 56,830 | 56,338 | 59,894 |
| `thefuck-path` | 63,150 | 75,354 | 51,280 |
| `thefuck-path-2` | 36,888 | 57,306 | 36,666 |
| `typst-breaks-1` | 100,599 | 130,160 | 120,764 |
| `typst-breaks-2` | 26,853 | 43,523 | 36,599 |
| `typst-path` | 47,986 | 44,756 | 37,122 |
| `typst-path-2` | 73,518 | 95,744 | 93,657 |
| `v2ray-core-breaks-2` | 50,602 | 57,472 | 51,516 |
| `v2ray-core-breaks-3` | 110,020 | 102,466 | 90,908 |
| `v2ray-core-path` | 77,048 | 71,462 | 75,938 |
| `v2ray-core-path-2` | 36,348 | 43,482 | 36,148 |
| `yazi-breaks-1` | 128,694 | 115,524 | 97,743 |
| `yazi-breaks-2` | 200,864 | 125,150 | 235,507 |
| `yazi-path` | 84,073 | 91,008 | 100,309 |
| `yazi-path-2` | 47,950 | 55,548 | 64,836 |

## Every item: output tokens

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 1,546 | 1,236 | 1,813 |
| `compose-breaks-2` | 2,998 | 2,743 | 3,208 |
| `compose-path` | 4,794 | 3,724 | 4,761 |
| `compose-path-2` | 2,278 | 1,481 | 1,770 |
| `exa-breaks-1` | 2,788 | 2,110 | 2,054 |
| `exa-breaks-2` | 1,770 | 1,146 | 1,350 |
| `exa-path` | 1,930 | 1,281 | 1,350 |
| `exa-path-2` | 2,020 | 1,594 | 1,798 |
| `fastapi-breaks-1` | 2,232 | 1,747 | 2,404 |
| `fastapi-breaks-2` | 5,659 | 3,668 | 5,750 |
| `fastapi-path` | 2,125 | 1,120 | 1,296 |
| `fastapi-path-2` | 2,575 | 1,842 | 1,753 |
| `gorm-breaks-1` | 2,544 | 1,980 | 1,980 |
| `gorm-breaks-2` | 2,009 | 1,496 | 1,471 |
| `gorm-path` | 1,610 | 893 | 1,390 |
| `gorm-path-2` | 1,906 | 1,188 | 1,746 |
| `llamafactory-breaks-1` | 1,590 | 1,414 | 1,519 |
| `llamafactory-breaks-3` | 2,091 | 1,713 | 1,800 |
| `llamafactory-path` | 2,169 | 1,734 | 2,008 |
| `llamafactory-path-2` | 1,022 | 890 | 984.5 |
| `mkcert-breaks-1` | 2,208 | 1,446 | 1,903 |
| `mkcert-breaks-2` | 1,090 | 1,001 | 993.5 |
| `mkcert-path` | 1,369 | 967.5 | 930 |
| `mkcert-path-2` | 1,204 | 842 | 900 |
| `nativefier-breaks-1` | 2,178 | 1,598 | 1,832 |
| `nativefier-breaks-5` | 1,922 | 1,406 | 1,606 |
| `nativefier-path` | 1,243 | 1,161 | 1,078 |
| `nativefier-path-2` | 1,410 | 1,252 | 1,180 |
| `nextchat-breaks-1` | 3,226 | 2,352 | 2,436 |
| `nextchat-breaks-2` | 1,666 | 1,434 | 1,507 |
| `nextchat-path` | 1,283 | 959.5 | 1,291 |
| `nextchat-path-2` | 1,924 | 983 | 1,478 |
| `puppeteer-breaks-1` | 2,420 | 1,886 | 2,538 |
| `puppeteer-breaks-4` | 3,018 | 1,692 | 2,086 |
| `puppeteer-path` | 1,472 | 1,117 | 1,428 |
| `puppeteer-path-2` | 3,322 | 2,554 | 3,848 |
| `starship-breaks-1` | 1,854 | 1,071 | 1,451 |
| `starship-breaks-2` | 2,401 | 1,991 | 2,554 |
| `starship-path-2` | 2,020 | 1,436 | 1,668 |
| `starship-path-5` | 939.5 | 772.5 | 726.5 |
| `tabby-breaks-1` | 3,290 | 2,426 | 2,503 |
| `tabby-breaks-3` | 2,613 | 1,788 | 2,556 |
| `tabby-path` | 2,294 | 1,200 | 1,746 |
| `tabby-path-2` | 2,308 | 2,012 | 2,224 |
| `thefuck-breaks-3` | 1,178 | 785.5 | 1,413 |
| `thefuck-breaks-4` | 1,288 | 724 | 989 |
| `thefuck-path` | 2,262 | 1,990 | 1,820 |
| `thefuck-path-2` | 1,255 | 1,026 | 847 |
| `typst-breaks-1` | 2,588 | 2,312 | 2,443 |
| `typst-breaks-2` | 1,041 | 833 | 942 |
| `typst-path` | 1,032 | 512.5 | 677 |
| `typst-path-2` | 2,298 | 1,763 | 2,320 |
| `v2ray-core-breaks-2` | 1,877 | 1,519 | 1,561 |
| `v2ray-core-breaks-3` | 3,397 | 3,011 | 2,942 |
| `v2ray-core-path` | 2,242 | 1,466 | 2,202 |
| `v2ray-core-path-2` | 1,039 | 664 | 768 |
| `yazi-breaks-1` | 3,151 | 2,628 | 2,992 |
| `yazi-breaks-2` | 3,646 | 2,397 | 3,566 |
| `yazi-path` | 2,626 | 1,602 | 2,362 |
| `yazi-path-2` | 1,640 | 1,169 | 1,334 |

## Every item: thinking tokens

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 430.5 | 431.5 | 492.5 |
| `compose-breaks-2` | 1,158 | 1,212 | 1,212 |
| `compose-path` | 1,525 | 1,325 | 1,474 |
| `compose-path-2` | 800 | 613 | 435 |
| `exa-breaks-1` | 1,035 | 936.5 | 908 |
| `exa-breaks-2` | 605.5 | 409 | 483.5 |
| `exa-path` | 524 | 526.5 | 348.5 |
| `exa-path-2` | 935 | 682.5 | 616.5 |
| `fastapi-breaks-1` | 461 | 313 | 465 |
| `fastapi-breaks-2` | 1,808 | 1,530 | 1,746 |
| `fastapi-path` | 726.5 | 390.5 | 514.5 |
| `fastapi-path-2` | 808 | 681.5 | 455 |
| `gorm-breaks-1` | 821.5 | 805 | 658.5 |
| `gorm-breaks-2` | 786 | 652.5 | 541.5 |
| `gorm-path` | 419.5 | 220.5 | 366.5 |
| `gorm-path-2` | 1,021 | 552.5 | 774 |
| `llamafactory-breaks-1` | 517 | 548 | 569 |
| `llamafactory-breaks-3` | 742.5 | 540.5 | 499 |
| `llamafactory-path` | 618 | 594.5 | 658 |
| `llamafactory-path-2` | 228.5 | 229.5 | 347.5 |
| `mkcert-breaks-1` | 889.5 | 644.5 | 664 |
| `mkcert-breaks-2` | 271 | 319 | 238.5 |
| `mkcert-path` | 391 | 267.5 | 188 |
| `mkcert-path-2` | 212 | 259 | 167 |
| `nativefier-breaks-1` | 1,009 | 851 | 870 |
| `nativefier-breaks-5` | 581.5 | 431.5 | 522.5 |
| `nativefier-path` | 341.5 | 279.5 | 247.5 |
| `nativefier-path-2` | 351.5 | 433 | 250.5 |
| `nextchat-breaks-1` | 1,565 | 1,232 | 1,038 |
| `nextchat-breaks-2` | 601.5 | 668.5 | 623 |
| `nextchat-path` | 158.5 | 323 | 326.5 |
| `nextchat-path-2` | 645 | 168 | 449 |
| `puppeteer-breaks-1` | 437.5 | 594 | 690.5 |
| `puppeteer-breaks-4` | 1,253 | 538 | 831.5 |
| `puppeteer-path` | 350.5 | 318 | 406 |
| `puppeteer-path-2` | 830.5 | 714 | 1,062 |
| `starship-breaks-1` | 736 | 451 | 471 |
| `starship-breaks-2` | 932.5 | 817.5 | 1,154 |
| `starship-path-2` | 498.5 | 264.5 | 330 |
| `starship-path-5` | 194 | 76 | 56.5 |
| `tabby-breaks-1` | 1,513 | 1,176 | 1,068 |
| `tabby-breaks-3` | 905 | 741 | 1,050 |
| `tabby-path` | 969.5 | 408 | 550.5 |
| `tabby-path-2` | 668 | 860.5 | 755 |
| `thefuck-breaks-3` | 482.5 | 278 | 390.5 |
| `thefuck-breaks-4` | 319.5 | 149 | 258.5 |
| `thefuck-path` | 991.5 | 852.5 | 757 |
| `thefuck-path-2` | 403.5 | 297 | 210 |
| `typst-breaks-1` | 943 | 931 | 1,002 |
| `typst-breaks-2` | 282.5 | 242 | 261 |
| `typst-path` | 71.5 | 32.5 | 178 |
| `typst-path-2` | 761.5 | 484 | 829 |
| `v2ray-core-breaks-2` | 473.5 | 552.5 | 454 |
| `v2ray-core-breaks-3` | 1,469 | 1,528 | 1,311 |
| `v2ray-core-path` | 788 | 494 | 615 |
| `v2ray-core-path-2` | 228.5 | 158.5 | 61 |
| `yazi-breaks-1` | 1,348 | 1,137 | 1,373 |
| `yazi-breaks-2` | 1,402 | 744.5 | 1,182 |
| `yazi-path` | 1,264 | 599.5 | 1,128 |
| `yazi-path-2` | 611 | 366.5 | 444.5 |

## Every item: right answer

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 2 of 2 | 1 of 2 | 1 of 2 |
| `compose-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 |
| `compose-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-breaks-1` | 1 of 2 | 0 of 2 | 1 of 2 |
| `exa-breaks-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `exa-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-breaks-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `fastapi-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `gorm-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `llamafactory-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `llamafactory-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `mkcert-breaks-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `mkcert-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-breaks-1` | 1 of 2 | 1 of 2 | 1 of 2 |
| `nativefier-breaks-5` | 2 of 2 | 2 of 2 | 1 of 2 |
| `nativefier-path` | 2 of 2 | 2 of 2 | 1 of 2 |
| `nativefier-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-breaks-1` | 1 of 2 | 1 of 2 | 1 of 2 |
| `nextchat-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-breaks-4` | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-path-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `starship-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `starship-breaks-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `starship-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-path-5` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-breaks-1` | 1 of 2 | 2 of 2 | 2 of 2 |
| `tabby-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-4` | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-breaks-1` | 1 of 2 | 1 of 2 | 1 of 2 |
| `typst-breaks-2` | 1 of 2 | 0 of 2 | 1 of 2 |
| `typst-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-breaks-3` | 0 of 2 | 0 of 2 | 0 of 2 |
| `v2ray-core-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 |
| `yazi-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-path-2` | 2 of 2 | 2 of 2 | 1 of 2 |

## Every item: answer names the fact

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 1 of 2 | 1 of 2 | 1 of 2 |
| `compose-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 |
| `compose-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-path-2` | 2 of 2 | 1 of 2 | 1 of 2 |
| `exa-breaks-1` | 1 of 2 | 0 of 2 | 0 of 2 |
| `exa-breaks-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `exa-path` | 2 of 2 | 2 of 2 | 1 of 2 |
| `exa-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 |
| `fastapi-path` | 2 of 2 | 1 of 2 | 2 of 2 |
| `fastapi-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `gorm-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `llamafactory-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `llamafactory-breaks-3` | 2 of 2 | 1 of 2 | 2 of 2 |
| `llamafactory-path` | 2 of 2 | 2 of 2 | 1 of 2 |
| `llamafactory-path-2` | 1 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `mkcert-breaks-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `mkcert-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-breaks-1` | 1 of 2 | 1 of 2 | 0 of 2 |
| `nativefier-breaks-5` | 2 of 2 | 1 of 2 | 1 of 2 |
| `nativefier-path` | 0 of 2 | 2 of 2 | 0 of 2 |
| `nativefier-path-2` | 2 of 2 | 2 of 2 | 1 of 2 |
| `nextchat-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `nextchat-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 |
| `nextchat-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-path-2` | 2 of 2 | 0 of 2 | 2 of 2 |
| `puppeteer-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `puppeteer-breaks-4` | 1 of 2 | 1 of 2 | 2 of 2 |
| `puppeteer-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-path-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `starship-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `starship-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 |
| `starship-path-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `starship-path-5` | 2 of 2 | 1 of 2 | 2 of 2 |
| `tabby-breaks-1` | 1 of 2 | 1 of 2 | 1 of 2 |
| `tabby-breaks-3` | 1 of 2 | 1 of 2 | 1 of 2 |
| `tabby-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-3` | 1 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-4` | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path` | 2 of 2 | 1 of 2 | 2 of 2 |
| `thefuck-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-breaks-1` | 1 of 2 | 0 of 2 | 1 of 2 |
| `typst-breaks-2` | 1 of 2 | 0 of 2 | 1 of 2 |
| `typst-path` | 2 of 2 | 2 of 2 | 1 of 2 |
| `typst-path-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `v2ray-core-breaks-2` | 2 of 2 | 1 of 2 | 1 of 2 |
| `v2ray-core-breaks-3` | 1 of 2 | 0 of 2 | 1 of 2 |
| `v2ray-core-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 |
| `yazi-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 |
| `yazi-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-path-2` | 2 of 2 | 1 of 2 | 1 of 2 |

## Every item: nothing false beside the answer

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `compose-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-path` | 1 of 2 | 2 of 2 | 1 of 2 |
| `exa-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-breaks-1` | 2 of 2 | 1 of 2 | 2 of 2 |
| `fastapi-breaks-2` | 1 of 2 | 1 of 2 | 2 of 2 |
| `fastapi-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-path` | 2 of 2 | 2 of 2 | 1 of 2 |
| `llamafactory-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-breaks-5` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-breaks-4` | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-path-5` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-4` | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-path` | 1 of 2 | 1 of 2 | 2 of 2 |
| `yazi-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
