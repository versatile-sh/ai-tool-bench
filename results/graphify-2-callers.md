# Who calls a function, with a map of the code

**The idea.** Ask the same agent the same question at the same time in four ways: without a tool, with Setsuzoku, which calls Graphify 0.9.133, and with Serena, and with tokensave.

**Question.** When an agent answers who calls a function, what does a tool with a map of the code change in the price, and is the answer still right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 60 questions about 15 code bases in Go, TypeScript, Rust and Python |
| **Runs** | 2 per job and side, 480 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | An answer is right when it names every function that the person needs, in the right order for a path, and when nothing in it makes the person do something wrong. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a page that was written from the pinned source before they saw an answer; the verdict of our program, which looks for the functions that a language server gave, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; the map is made fresh for each session, before its clock starts; all sides of a question start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Sixty questions about fifteen public code bases in four languages, with one agent, one model and one effort. Each question was asked in two wordings. There is only one kind of question: who calls a function. For Setsuzoku these questions show harm and no win, because its text tells the agent to search as usual here. We asked only about functions whose callers a language server knows for certain, so a function that is called through an interface is missing. The map was ready before each session, and the time to make it is not in these numbers. So this is about the second question in a project. The code bases are well known, so the model may remember parts of them, on every side alike. Setsuzoku is ours. It started Graphify without a container of its own, because a session is a container already. An answer often ends with how it was found. So the readers got other words for the name of a tool, "call map" or "language server", the same way for every side, and not the sentences about the setup of a tool. The published answers stay as they were written. The computer was busy at times: all times of 113 of 120 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 6 of 120 rounds, because the processors were at work right before. Everything else of these rounds counts. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | requests | requests, typical change | tool calls | tool calls, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time in tools in ms | time in tools in ms, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right answer: 113 of 120 (94.2%, interval 88.4% to 97.1%); answer names the fact: 95 of 120 (79.2%, interval 71.1% to 85.5%); nothing false beside the answer: 115 of 120 (95.8%, interval 90.6% to 98.2%) | 7.2411 | the reference | 213.5 | the reference | 155.5 | the reference | 168,223 | the reference | 112,003 | the reference | 5,601 | the reference | 131.5 | the reference | 65.06 | the reference | 0 | the reference | 1,514,933 | the reference | 3,325,586 | the reference | 84,963 | the reference | 23,870 | the reference |
| setsuzoku | right answer: 112 of 120 (93.3%, interval 87.4% to 96.6%); answer names the fact: 99 of 120 (82.5%, interval 74.7% to 88.3%); nothing false beside the answer: 115 of 120 (95.8%, interval 90.6% to 98.2%) | 6.9676 | -4.0% (-7.5% to -0.6%) | 212.5 | -1.3% (-7.7% to +4.9%) | 156 | -2.0% (-11.2% to +7.4%) | 152,675 | -5.4% | 110,789 | -2.7% | 7,867 | +40.5% | 165 | +24.2% (+13.6% to +35.0%) | 64.7 | -0.8% (-4.4% to +3.0%) | 0.5 | none in most jobs | 1,444,353 | -4.8% (-8.0% to -1.8%) | 3,207,681 | -4.6% (-13.9% to +5.3%) | 87,024 | +1.1% (-4.8% to +8.8%) | 29,335 | +25.2% (+9.3% to +44.8%) |
| serena | right answer: 114 of 120 (95.0%, interval 89.5% to 97.7%); answer names the fact: 96 of 120 (80.0%, interval 72.0% to 86.2%); nothing false beside the answer: 117 of 120 (97.5%, interval 92.9% to 99.1%) | 8.5606 | +18.3% (+13.6% to +27.6%) | 335 | +53.9% (+40.5% to +72.1%) | 286 | +79.1% (+58.9% to +106.1%) | 269,172 | +67.3% | 151,638 | +32.8% | 6,193 | +10.6% | 172 | +25.5% (+10.8% to +41.4%) | 75.62 | +16.2% (+11.7% to +20.9%) | 3 | none in most jobs | 1,716,276 | +13.6% (+9.6% to +19.5%) | 6,368,418 | +89.1% (+64.9% to +125.7%) | 105,998 | +23.9% (+14.6% to +40.8%) | 34,376 | +49.5% (+31.4% to +72.9%) |
| tokensave | right answer: 113 of 120 (94.2%, interval 88.4% to 97.1%); answer names the fact: 100 of 120 (83.3%, interval 75.7% to 88.9%); nothing false beside the answer: 119 of 120 (99.2%, interval 95.4% to 99.9%) | 9.682 | +34.0% (+30.1% to +37.9%) | 248 | +16.1% (+10.1% to +25.1%) | 319.5 | +81.3% (+60.3% to +104.5%) | 179,066 | +18.8% | 138,848 | +30.3% | 3,632 | -35.2% | 150.5 | +14.7% (+8.0% to +24.3%) | 69.96 | +7.6% (+4.7% to +12.4%) | 0 | none in most jobs | 2,030,646 | +34.5% (+31.2% to +37.6%) | 5,544,984 | +67.6% (+53.2% to +88.2%) | 100,595 | +14.6% (+6.6% to +23.3%) | 31,378 | +25.8% (+9.6% to +38.9%) |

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

### setsuzoku vs no-tool

**Thesis.** The two sentences of Setsuzoku change the price of an answer for which they do not send the agent to the map.

**Verdict: saving not proven: better in most examples, but not when the size of each change counts as well.**

**Use of the tool.** 106 of 120 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: graphify ran in 106 sessions, and in 106 of them for more than its help or its version.

**Quality first**

- right answer: 112 of 120 (93.3%, interval 87.4% to 96.6%), against 113 of 120 (94.2%, interval 88.4% to 97.1%); difference -0.8 points, 95% interval -5.7 to +3.7: held on these jobs; the largest loss in one project: nextchat, 8 of 8 right with no-tool and 7 of 8 with setsuzoku
- answer names the fact: 99 of 120 (82.5%, interval 74.7% to 88.3%), against 95 of 120 (79.2%, interval 71.1% to 85.5%); difference +3.3 points, 95% interval -5.2 to +11.9: not asked
- nothing false beside the answer: 115 of 120 (95.8%, interval 90.6% to 98.2%), against 115 of 120 (95.8%, interval 90.6% to 98.2%); difference 0.0 points, 95% interval -5.0 to +5.0: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -4.0%; 95% interval: -7.5% to -0.6%
- better in 12 items, worse in 3, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0352

**Evidence against it, or that weakens it**

- requests: -1.3% (-7.7% to +4.9%), not proven
- tool calls: -2.0% (-11.2% to +7.4%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 3 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0257 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 0.0352

**What would change the answer on cost in dollars:** signed ranks below 0.05 (now 0.0833).

**What this test could have seen on cost in dollars:** a real change of -9.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

### serena vs no-tool

**Thesis.** With Serena an answer costs less than without it.

**Verdict: more expensive job in most examples.**

**Use of the tool.** 99 of 120 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: serena ran in 99 sessions, and in 99 of them for more than its help or its version.

**Quality first**

- right answer: 114 of 120 (95.0%, interval 89.5% to 97.7%), against 113 of 120 (94.2%, interval 88.4% to 97.1%); difference +0.8 points, 95% interval -3.7 to +5.7: held on these jobs; the largest loss in one project: nativefier, 8 of 8 right with no-tool and 7 of 8 with serena
- answer names the fact: 96 of 120 (80.0%, interval 72.0% to 86.2%), against 95 of 120 (79.2%, interval 71.1% to 85.5%); difference +0.8 points, 95% interval -8.5 to +10.2: not asked
- nothing false beside the answer: 117 of 120 (97.5%, interval 92.9% to 99.1%), against 115 of 120 (95.8%, interval 90.6% to 98.2%); difference +1.7 points, 95% interval -2.4 to +6.4: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs

**Evidence against it, or that weakens it**

- cost in dollars: typically +18.3%; 95% interval: +13.6% to +27.6%
- better in 0 items, worse in 15, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0001
- requests: +53.9% (+40.5% to +72.1%), more requests
- tool calls: +79.1% (+58.9% to +106.1%), more tool calls

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 0.0002

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +13.6%).

**What this test could have seen on cost in dollars:** a real change of -12.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

### tokensave vs no-tool

**Thesis.** With tokensave an answer costs less than without it.

**Verdict: more expensive job in most examples.**

**Use of the tool.** 120 of 120 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: tokensave ran in 120 sessions, and in 120 of them for more than its help or its version.

**Quality first**

- right answer: 113 of 120 (94.2%, interval 88.4% to 97.1%), against 113 of 120 (94.2%, interval 88.4% to 97.1%); difference 0.0 points, 95% interval -4.5 to +4.5: held on these jobs; the largest loss in one project: nativefier, 8 of 8 right with no-tool and 6 of 8 with tokensave
- answer names the fact: 100 of 120 (83.3%, interval 75.7% to 88.9%), against 95 of 120 (79.2%, interval 71.1% to 85.5%); difference +4.2 points, 95% interval -6.0 to +14.3: not asked
- nothing false beside the answer: 119 of 120 (99.2%, interval 95.4% to 99.9%), against 115 of 120 (95.8%, interval 90.6% to 98.2%); difference +3.3 points, 95% interval -1.5 to +8.7: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs

**Evidence against it, or that weakens it**

- cost in dollars: typically +34.0%; 95% interval: +30.1% to +37.9%
- better in 0 items, worse in 15, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0001
- requests: +16.1% (+10.1% to +25.1%), more requests
- tool calls: +81.3% (+60.3% to +104.5%), more tool calls

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 0.0002

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +30.1%).

**What this test could have seen on cost in dollars:** a real change of -7.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| setsuzoku vs no-tool | right answer | 113 of 120 (94.2%, interval 88.4% to 97.1%) | 112 of 120 (93.3%, interval 87.4% to 96.6%) | -0.8 points, 95% interval -5.7 to +3.7 | 1 / 2 / 57 | 1.0000 | **held on these jobs** |
| setsuzoku vs no-tool | answer names the fact | 95 of 120 (79.2%, interval 71.1% to 85.5%) | 99 of 120 (82.5%, interval 74.7% to 88.3%) | +3.3 points, 95% interval -5.2 to +11.9 | 9 / 8 / 43 | 0.5413 | **not asked** |
| setsuzoku vs no-tool | nothing false beside the answer | 115 of 120 (95.8%, interval 90.6% to 98.2%) | 115 of 120 (95.8%, interval 90.6% to 98.2%) | 0.0 points, 95% interval -5.0 to +5.0 | 2 / 2 / 56 | 1.0000 | **not asked** |
| serena vs no-tool | right answer | 113 of 120 (94.2%, interval 88.4% to 97.1%) | 114 of 120 (95.0%, interval 89.5% to 97.7%) | +0.8 points, 95% interval -3.7 to +5.7 | 3 / 2 / 55 | 1.0000 | **held on these jobs** |
| serena vs no-tool | answer names the fact | 95 of 120 (79.2%, interval 71.1% to 85.5%) | 96 of 120 (80.0%, interval 72.0% to 86.2%) | +0.8 points, 95% interval -8.5 to +10.2 | 9 / 10 / 41 | 1.0000 | **not asked** |
| serena vs no-tool | nothing false beside the answer | 115 of 120 (95.8%, interval 90.6% to 98.2%) | 117 of 120 (97.5%, interval 92.9% to 99.1%) | +1.7 points, 95% interval -2.4 to +6.4 | 3 / 1 / 56 | 0.6250 | **not asked** |
| tokensave vs no-tool | right answer | 113 of 120 (94.2%, interval 88.4% to 97.1%) | 113 of 120 (94.2%, interval 88.4% to 97.1%) | 0.0 points, 95% interval -4.5 to +4.5 | 2 / 1 / 57 | 1.0000 | **held on these jobs** |
| tokensave vs no-tool | answer names the fact | 95 of 120 (79.2%, interval 71.1% to 85.5%) | 100 of 120 (83.3%, interval 75.7% to 88.9%) | +4.2 points, 95% interval -6.0 to +14.3 | 11 / 8 / 41 | 0.4244 | **not asked** |
| tokensave vs no-tool | nothing false beside the answer | 115 of 120 (95.8%, interval 90.6% to 98.2%) | 119 of 120 (99.2%, interval 95.4% to 99.9%) | +3.3 points, 95% interval -1.5 to +8.7 | 4 / 1 / 55 | 0.2188 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| setsuzoku vs no-tool | cost | 0.1282 | 0.1244 | **-2.9%** | -8.8% to +3.4% | 0 | not proven |
| setsuzoku vs no-tool | time | 24,032 | 23,488 | **-2.3%** | no data | 53 | too few to tell |
| serena vs no-tool | cost | 0.1282 | 0.1502 | **+17.2%** | +9.5% to +25.4% | 0 | more per right result |
| serena vs no-tool | time | 24,032 | 41,411 | **+72.3%** | no data | 53 | too few to tell |
| tokensave vs no-tool | cost | 0.1282 | 0.1714 | **+33.7%** | +25.6% to +42.4% | 0 | more per right result |
| tokensave vs no-tool | time | 24,032 | 25,581 | **+6.4%** | no data | 53 | too few to tell |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, setsuzoku vs no-tool: only setsuzoku: none; only no-tool: none.

Jobs that only one side ever got right, serena vs no-tool: only serena: none; only no-tool: none.

Jobs that only one side ever got right, tokensave vs no-tool: only tokensave: none; only no-tool: 1 (nativefier-callers-6).

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| setsuzoku vs no-tool | no data | no data | no data | **a part is missing: price or time of compose-callers-4** | no data | no data |
| serena vs no-tool | no data | no data | no data | **a part is missing: price or time of compose-callers-4** | no data | no data |
| tokensave vs no-tool | no data | no data | no data | **a part is missing: price or time of compose-callers-4** | no data | no data |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| setsuzoku vs no-tool | cost in dollars | 7.2411 | 6.9676 | -3.8% | -4.2% | -4.0% | -7.5% to -0.6% | 12 / 3 / 0 | 0.0352 | 0 | not proven |
| setsuzoku vs no-tool | requests | 213.5 | 212.5 | -0.5% | +0.6% | -1.3% | -7.7% to +4.9% | 6 / 7 / 2 | 1.0000 | 0 | not proven |
| setsuzoku vs no-tool | tool calls | 155.5 | 156 | +0.3% | -1.2% | -2.0% | -11.2% to +7.4% | 8 / 7 / 0 | 1.0000 | 0 | not proven |
| setsuzoku vs no-tool | total time in ms | 168,223 | 152,675 | -9.2% | -3.6% | -5.4% | too few items | 2 / 2 / 0 | 1.0000 | 53 | not asked |
| setsuzoku vs no-tool | time waiting for the model in ms | 112,003 | 110,789 | -1.1% | +1.3% | -2.7% | too few items | 2 / 2 / 0 | 1.0000 | 53 | not asked |
| setsuzoku vs no-tool | time in tools in ms | 5,601 | 7,867 | +40.5% | +40.5% | +40.5% | too few items | 0 / 1 / 0 | 1.0000 | 59 | not asked |
| setsuzoku vs no-tool | reasoning calls | 131.5 | 165 | +25.5% | +28.2% | +24.2% | +13.6% to +35.0% | 1 / 13 / 1 | 0.0018 | 0 | not asked |
| setsuzoku vs no-tool | tokens from the cache in percent | 65.06 | 64.7 | -0.6% | +1.9% | -0.8% | -4.4% to +3.0% | 8 / 7 / 0 | 1.0000 | 0 | not asked |
| setsuzoku vs no-tool | commands that asked the internet | 0 | 0.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) |
| setsuzoku vs no-tool | fresh input tokens | 1,514,933 | 1,444,353 | -4.7% | -3.8% | -4.8% | -8.0% to -1.8% | 12 / 3 / 0 | 0.0352 | 0 | not asked |
| setsuzoku vs no-tool | cached input tokens | 3,325,586 | 3,207,681 | -3.5% | -1.8% | -4.6% | -13.9% to +5.3% | 8 / 6 / 1 | 0.7905 | 0 | not asked |
| setsuzoku vs no-tool | output tokens | 84,963 | 87,024 | +2.4% | -0.5% | +1.1% | -4.8% to +8.8% | 6 / 6 / 3 | 1.0000 | 0 | not asked |
| setsuzoku vs no-tool | thinking tokens | 23,870 | 29,335 | +22.9% | +30.3% | +25.2% | +9.3% to +44.8% | 2 / 13 / 0 | 0.0074 | 0 | not asked |
| serena vs no-tool | cost in dollars | 7.2411 | 8.5606 | +18.2% | +15.2% | +18.3% | +13.6% to +27.6% | 0 / 15 / 0 | 0.0001 | 0 | more expensive job |
| serena vs no-tool | requests | 213.5 | 335 | +56.9% | +54.3% | +53.9% | +40.5% to +72.1% | 0 / 15 / 0 | 0.0001 | 0 | more requests |
| serena vs no-tool | tool calls | 155.5 | 286 | +83.9% | +81.9% | +79.1% | +58.9% to +106.1% | 0 / 15 / 0 | 0.0001 | 0 | more tool calls |
| serena vs no-tool | total time in ms | 168,223 | 269,172 | +60.0% | +59.8% | +67.3% | too few items | 0 / 4 / 0 | 0.1250 | 53 | not asked |
| serena vs no-tool | time waiting for the model in ms | 112,003 | 151,638 | +35.4% | +33.8% | +32.8% | too few items | 0 / 4 / 0 | 0.1250 | 53 | not asked |
| serena vs no-tool | time in tools in ms | 5,601 | 6,193 | +10.6% | +10.6% | +10.6% | too few items | 0 / 1 / 0 | 1.0000 | 59 | not asked |
| serena vs no-tool | reasoning calls | 131.5 | 172 | +30.8% | +31.4% | +25.5% | +10.8% to +41.4% | 2 / 13 / 0 | 0.0074 | 0 | not asked |
| serena vs no-tool | tokens from the cache in percent | 65.06 | 75.62 | +16.2% | +16.8% | +16.2% | +11.7% to +20.9% | 15 / 0 / 0 | 0.0001 | 0 | not asked |
| serena vs no-tool | commands that asked the internet | 0 | 3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) |
| serena vs no-tool | fresh input tokens | 1,514,933 | 1,716,276 | +13.3% | +13.2% | +13.6% | +9.6% to +19.5% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| serena vs no-tool | cached input tokens | 3,325,586 | 6,368,418 | +91.5% | +95.0% | +89.1% | +64.9% to +125.7% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| serena vs no-tool | output tokens | 84,963 | 105,998 | +24.8% | +22.3% | +23.9% | +14.6% to +40.8% | 1 / 14 / 0 | 0.0010 | 0 | not asked |
| serena vs no-tool | thinking tokens | 23,870 | 34,376 | +44.0% | +42.0% | +49.5% | +31.4% to +72.9% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| tokensave vs no-tool | cost in dollars | 7.2411 | 9.682 | +33.7% | +35.5% | +34.0% | +30.1% to +37.9% | 0 / 15 / 0 | 0.0001 | 0 | more expensive job |
| tokensave vs no-tool | requests | 213.5 | 248 | +16.2% | +16.3% | +16.1% | +10.1% to +25.1% | 0 / 14 / 1 | 0.0001 | 0 | more requests |
| tokensave vs no-tool | tool calls | 155.5 | 319.5 | +105.5% | +82.5% | +81.3% | +60.3% to +104.5% | 0 / 15 / 0 | 0.0001 | 0 | more tool calls |
| tokensave vs no-tool | total time in ms | 168,223 | 179,066 | +6.4% | +20.1% | +18.8% | too few items | 1 / 3 / 0 | 0.6250 | 53 | not asked |
| tokensave vs no-tool | time waiting for the model in ms | 112,003 | 138,848 | +24.0% | +32.8% | +30.3% | too few items | 0 / 4 / 0 | 0.1250 | 53 | not asked |
| tokensave vs no-tool | time in tools in ms | 5,601 | 3,632 | -35.2% | -35.2% | -35.2% | too few items | 1 / 0 / 0 | 1.0000 | 59 | not asked |
| tokensave vs no-tool | reasoning calls | 131.5 | 150.5 | +14.4% | +13.4% | +14.7% | +8.0% to +24.3% | 1 / 14 / 0 | 0.0010 | 0 | not asked |
| tokensave vs no-tool | tokens from the cache in percent | 65.06 | 69.96 | +7.5% | +4.9% | +7.6% | +4.7% to +12.4% | 14 / 0 / 1 | 0.0001 | 0 | not asked |
| tokensave vs no-tool | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) |
| tokensave vs no-tool | fresh input tokens | 1,514,933 | 2,030,646 | +34.0% | +36.6% | +34.5% | +31.2% to +37.6% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| tokensave vs no-tool | cached input tokens | 3,325,586 | 5,544,984 | +66.7% | +68.8% | +67.6% | +53.2% to +88.2% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| tokensave vs no-tool | output tokens | 84,963 | 100,595 | +18.4% | +15.2% | +14.6% | +6.6% to +23.3% | 3 / 12 / 0 | 0.0352 | 0 | not asked |
| tokensave vs no-tool | thinking tokens | 23,870 | 31,378 | +31.5% | +31.9% | +25.8% | +9.6% to +38.9% | 1 / 14 / 0 | 0.0010 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: setsuzoku vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| who calls it | cost in dollars | 60 | 15 | 7.2411 | 6.9676 | -3.8% | -4.0% | -7.5% to -0.6% | not proven | not measured |
| who calls it | requests | 60 | 15 | 213.5 | 212.5 | -0.5% | -1.3% | -7.7% to +4.9% | not proven | not measured |
| who calls it | tool calls | 60 | 15 | 155.5 | 156 | +0.3% | -2.0% | -11.2% to +7.4% | not proven | not measured |
| who calls it | total time in ms | 7 | 4 | 168,223 | 152,675 | -9.2% | -5.4% | too few items | not asked | not measured |
| who calls it | time waiting for the model in ms | 7 | 4 | 112,003 | 110,789 | -1.1% | -2.7% | too few items | not asked | not measured |
| who calls it | time in tools in ms | 1 | 1 | 5,601 | 7,867 | +40.5% | +40.5% | too few items | not asked | not measured |
| who calls it | reasoning calls | 60 | 15 | 131.5 | 165 | +25.5% | +24.2% | +13.6% to +35.0% | not asked | not measured |
| who calls it | tokens from the cache in percent | 60 | 15 | 65.06 | 64.7 | -0.6% | -0.8% | -4.4% to +3.0% | not asked | not measured |
| who calls it | commands that asked the internet | 60 | 15 | 0 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) | not measured |
| who calls it | fresh input tokens | 60 | 15 | 1,514,933 | 1,444,353 | -4.7% | -4.8% | -8.0% to -1.8% | not asked | not measured |
| who calls it | cached input tokens | 60 | 15 | 3,325,586 | 3,207,681 | -3.5% | -4.6% | -13.9% to +5.3% | not asked | not measured |
| who calls it | output tokens | 60 | 15 | 84,963 | 87,024 | +2.4% | +1.1% | -4.8% to +8.8% | not asked | not measured |
| who calls it | thinking tokens | 60 | 15 | 23,870 | 29,335 | +22.9% | +25.2% | +9.3% to +44.8% | not asked | not measured |

## By group: serena vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| who calls it | cost in dollars | 60 | 15 | 7.2411 | 8.5606 | +18.2% | +18.3% | +13.6% to +27.6% | more expensive job | not measured |
| who calls it | requests | 60 | 15 | 213.5 | 335 | +56.9% | +53.9% | +40.5% to +72.1% | more requests | not measured |
| who calls it | tool calls | 60 | 15 | 155.5 | 286 | +83.9% | +79.1% | +58.9% to +106.1% | more tool calls | not measured |
| who calls it | total time in ms | 7 | 4 | 168,223 | 269,172 | +60.0% | +67.3% | too few items | not asked | not measured |
| who calls it | time waiting for the model in ms | 7 | 4 | 112,003 | 151,638 | +35.4% | +32.8% | too few items | not asked | not measured |
| who calls it | time in tools in ms | 1 | 1 | 5,601 | 6,193 | +10.6% | +10.6% | too few items | not asked | not measured |
| who calls it | reasoning calls | 60 | 15 | 131.5 | 172 | +30.8% | +25.5% | +10.8% to +41.4% | not asked | not measured |
| who calls it | tokens from the cache in percent | 60 | 15 | 65.06 | 75.62 | +16.2% | +16.2% | +11.7% to +20.9% | not asked | not measured |
| who calls it | commands that asked the internet | 60 | 15 | 0 | 3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) | not measured |
| who calls it | fresh input tokens | 60 | 15 | 1,514,933 | 1,716,276 | +13.3% | +13.6% | +9.6% to +19.5% | not asked | not measured |
| who calls it | cached input tokens | 60 | 15 | 3,325,586 | 6,368,418 | +91.5% | +89.1% | +64.9% to +125.7% | not asked | not measured |
| who calls it | output tokens | 60 | 15 | 84,963 | 105,998 | +24.8% | +23.9% | +14.6% to +40.8% | not asked | not measured |
| who calls it | thinking tokens | 60 | 15 | 23,870 | 34,376 | +44.0% | +49.5% | +31.4% to +72.9% | not asked | not measured |

## By group: tokensave vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| who calls it | cost in dollars | 60 | 15 | 7.2411 | 9.682 | +33.7% | +34.0% | +30.1% to +37.9% | more expensive job | not measured |
| who calls it | requests | 60 | 15 | 213.5 | 248 | +16.2% | +16.1% | +10.1% to +25.1% | more requests | not measured |
| who calls it | tool calls | 60 | 15 | 155.5 | 319.5 | +105.5% | +81.3% | +60.3% to +104.5% | more tool calls | not measured |
| who calls it | total time in ms | 7 | 4 | 168,223 | 179,066 | +6.4% | +18.8% | too few items | not asked | not measured |
| who calls it | time waiting for the model in ms | 7 | 4 | 112,003 | 138,848 | +24.0% | +30.3% | too few items | not asked | not measured |
| who calls it | time in tools in ms | 1 | 1 | 5,601 | 3,632 | -35.2% | -35.2% | too few items | not asked | not measured |
| who calls it | reasoning calls | 60 | 15 | 131.5 | 150.5 | +14.4% | +14.7% | +8.0% to +24.3% | not asked | not measured |
| who calls it | tokens from the cache in percent | 60 | 15 | 65.06 | 69.96 | +7.5% | +7.6% | +4.7% to +12.4% | not asked | not measured |
| who calls it | commands that asked the internet | 60 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) | not measured |
| who calls it | fresh input tokens | 60 | 15 | 1,514,933 | 2,030,646 | +34.0% | +34.5% | +31.2% to +37.6% | not asked | not measured |
| who calls it | cached input tokens | 60 | 15 | 3,325,586 | 5,544,984 | +66.7% | +67.6% | +53.2% to +88.2% | not asked | not measured |
| who calls it | output tokens | 60 | 15 | 84,963 | 100,595 | +18.4% | +14.6% | +6.6% to +23.3% | not asked | not measured |
| who calls it | thinking tokens | 60 | 15 | 23,870 | 31,378 | +31.5% | +25.8% | +9.6% to +38.9% | not asked | not measured |

## Every item: cost in dollars

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 0.102938 | 0.0996891 | 0.126704 | 0.134617 |
| `compose-callers-1` | 0.196133 | 0.193326 | 0.219975 | 0.233991 |
| `compose-callers-5` | 0.107474 | 0.0949783 | 0.133461 | 0.142041 |
| `exa-callers-1` | 0.107554 | 0.0983288 | 0.126979 | 0.166145 |
| `exa-callers-2` | 0.103679 | 0.0897758 | 0.110423 | 0.126671 |
| `exa-callers-4` | 0.141272 | 0.143655 | 0.151059 | 0.205455 |
| `compose-callers-6` | 0.111201 | 0.108616 | 0.127786 | 0.130624 |
| `exa-callers-5` | 0.103109 | 0.0919777 | 0.132542 | 0.144846 |
| `fastapi-callers-1` | 0.156252 | 0.109255 | 0.147647 | 0.185909 |
| `fastapi-callers-2` | 0.139976 | 0.117519 | 0.17883 | 0.166711 |
| `fastapi-callers-3` | 0.161811 | 0.132692 | 0.170009 | 0.198271 |
| `fastapi-callers-4` | 0.10114 | 0.0987815 | 0.105026 | 0.140079 |
| `gorm-callers-2` | 0.104807 | 0.102671 | 0.146779 | 0.128564 |
| `gorm-callers-4` | 0.13389 | 0.141655 | 0.137831 | 0.1721 |
| `gorm-callers-5` | 0.113097 | 0.0992127 | 0.151739 | 0.147435 |
| `gorm-callers-6` | 0.103594 | 0.104755 | 0.135656 | 0.144178 |
| `llamafactory-callers-1` | 0.151167 | 0.138904 | 0.130842 | 0.201305 |
| `llamafactory-callers-2` | 0.183929 | 0.16454 | 0.178967 | 0.236342 |
| `llamafactory-callers-3` | 0.124715 | 0.146702 | 0.193296 | 0.194102 |
| `llamafactory-callers-4` | 0.182846 | 0.157895 | 0.190505 | 0.231825 |
| `mkcert-callers-2` | 0.105409 | 0.105837 | 0.143205 | 0.148557 |
| `mkcert-callers-1` | 0.104289 | 0.0903038 | 0.100939 | 0.125968 |
| `mkcert-callers-4` | 0.0928654 | 0.0933093 | 0.115001 | 0.129256 |
| `nativefier-callers-1` | 0.102967 | 0.0974069 | 0.123029 | 0.16364 |
| `nativefier-callers-4` | 0.107585 | 0.0913984 | 0.122638 | 0.138564 |
| `mkcert-callers-3` | 0.0871105 | 0.0837037 | 0.110294 | 0.11583 |
| `nativefier-callers-5` | 0.0869661 | 0.0872577 | 0.0941771 | 0.12842 |
| `nativefier-callers-6` | 0.0877441 | 0.0953289 | 0.100644 | 0.130487 |
| `nextchat-callers-5` | 0.0826151 | 0.0876516 | 0.103388 | 0.112715 |
| `nextchat-callers-4` | 0.100365 | 0.105333 | 0.12927 | 0.129349 |
| `nextchat-callers-6` | 0.104706 | 0.11294 | 0.128389 | 0.144657 |
| `nextchat-callers-7` | 0.0908343 | 0.092204 | 0.111297 | 0.130324 |
| `puppeteer-callers-3` | 0.12384 | 0.108582 | 0.123223 | 0.156515 |
| `puppeteer-callers-6` | 0.119123 | 0.131966 | 0.135595 | 0.180722 |
| `puppeteer-callers-7` | 0.135765 | 0.111553 | 0.136069 | 0.154333 |
| `puppeteer-callers-8` | 0.144491 | 0.112053 | 0.16706 | 0.159164 |
| `starship-callers-1` | 0.110757 | 0.108551 | 0.139095 | 0.163762 |
| `starship-callers-7` | 0.0883104 | 0.089217 | 0.111135 | 0.125437 |
| `starship-callers-8` | 0.0908737 | 0.124096 | 0.135946 | 0.123019 |
| `starship-callers-9` | 0.0909226 | 0.0814997 | 0.111428 | 0.130948 |
| `tabby-callers-1` | 0.122817 | 0.104862 | 0.139499 | 0.144685 |
| `tabby-callers-2` | 0.165453 | 0.174955 | 0.200248 | 0.218759 |
| `tabby-callers-3` | 0.0997129 | 0.0996031 | 0.12541 | 0.136288 |
| `thefuck-callers-22` | 0.0923689 | 0.0764691 | 0.117108 | 0.11331 |
| `tabby-callers-4` | 0.140468 | 0.131845 | 0.164069 | 0.181597 |
| `thefuck-callers-30` | 0.169619 | 0.158957 | 0.227051 | 0.224714 |
| `thefuck-callers-33` | 0.0792061 | 0.079821 | 0.0798829 | 0.124083 |
| `thefuck-callers-31` | 0.0861085 | 0.0765268 | 0.0874696 | 0.118128 |
| `typst-callers-1` | 0.102248 | 0.0868468 | 0.102257 | 0.128275 |
| `typst-callers-2` | 0.133583 | 0.135509 | 0.165578 | 0.16931 |
| `typst-callers-4` | 0.18554 | 0.185984 | 0.198546 | 0.220046 |
| `typst-callers-5` | 0.182904 | 0.193458 | 0.193642 | 0.283965 |
| `v2ray-core-callers-1` | 0.0959272 | 0.0794291 | 0.142688 | 0.112016 |
| `v2ray-core-callers-3` | 0.101894 | 0.0999594 | 0.192743 | 0.164834 |
| `v2ray-core-callers-7` | 0.0975276 | 0.104146 | 0.153485 | 0.139391 |
| `yazi-callers-1` | 0.128807 | 0.135149 | 0.134278 | 0.188715 |
| `yazi-callers-2` | 0.131117 | 0.142538 | 0.134048 | 0.200673 |
| `v2ray-core-callers-8` | 0.0956951 | 0.0927157 | 0.124563 | 0.123887 |
| `yazi-callers-4` | 0.173911 | 0.177479 | 0.219286 | 0.240872 |
| `yazi-callers-3` | 0.168039 | 0.186202 | 0.220862 | 0.225616 |

## Every item: requests

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 2.5 | 2.5 | 4 | 3.5 |
| `compose-callers-1` | 5 | 4.5 | 7.5 | 4.5 |
| `compose-callers-5` | 4 | 2.5 | 6 | 3.5 |
| `exa-callers-1` | 3 | 4.5 | 6 | 4 |
| `exa-callers-2` | 3.5 | 3 | 5 | 3.5 |
| `exa-callers-4` | 4 | 4 | 6.5 | 5.5 |
| `compose-callers-6` | 3 | 3 | 4.5 | 3 |
| `exa-callers-5` | 3.5 | 3 | 6 | 3.5 |
| `fastapi-callers-1` | 5.5 | 2.5 | 6.5 | 4.5 |
| `fastapi-callers-2` | 4 | 5 | 6 | 3.5 |
| `fastapi-callers-3` | 4 | 3.5 | 4.5 | 4.5 |
| `fastapi-callers-4` | 3 | 3.5 | 3.5 | 4 |
| `gorm-callers-2` | 3 | 4 | 7 | 3 |
| `gorm-callers-4` | 3.5 | 3.5 | 5 | 5 |
| `gorm-callers-5` | 4 | 3.5 | 5.5 | 5 |
| `gorm-callers-6` | 3 | 3.5 | 5.5 | 3.5 |
| `llamafactory-callers-1` | 3.5 | 4.5 | 4.5 | 4.5 |
| `llamafactory-callers-2` | 5 | 3.5 | 5.5 | 4 |
| `llamafactory-callers-3` | 2.5 | 3.5 | 5 | 3.5 |
| `llamafactory-callers-4` | 4 | 4.5 | 6.5 | 5.5 |
| `mkcert-callers-2` | 3 | 2.5 | 5.5 | 3.5 |
| `mkcert-callers-1` | 4.5 | 2.5 | 4 | 4 |
| `mkcert-callers-4` | 2.5 | 2.5 | 4.5 | 3 |
| `nativefier-callers-1` | 3 | 3 | 5 | 5 |
| `nativefier-callers-4` | 3.5 | 2.5 | 5.5 | 4 |
| `mkcert-callers-3` | 2.5 | 2.5 | 5 | 3 |
| `nativefier-callers-5` | 3 | 2.5 | 3.5 | 4 |
| `nativefier-callers-6` | 3 | 4 | 3 | 3.5 |
| `nextchat-callers-5` | 2.5 | 3 | 4.5 | 2.5 |
| `nextchat-callers-4` | 3.5 | 4 | 5.5 | 4.5 |
| `nextchat-callers-6` | 3 | 4 | 5 | 3.5 |
| `nextchat-callers-7` | 3 | 3 | 4.5 | 3 |
| `puppeteer-callers-3` | 2.5 | 3.5 | 4 | 4 |
| `puppeteer-callers-6` | 4 | 4 | 6.5 | 4.5 |
| `puppeteer-callers-7` | 4 | 4 | 5 | 4.5 |
| `puppeteer-callers-8` | 4.5 | 5 | 6.5 | 4.5 |
| `starship-callers-1` | 3 | 3.5 | 6 | 6 |
| `starship-callers-7` | 2.5 | 2 | 5 | 3.5 |
| `starship-callers-8` | 2.5 | 3.5 | 4 | 3 |
| `starship-callers-9` | 2.5 | 2.5 | 5 | 4 |
| `tabby-callers-1` | 4.5 | 3.5 | 6 | 4 |
| `tabby-callers-2` | 3.5 | 4.5 | 7.5 | 4 |
| `tabby-callers-3` | 3 | 3 | 5 | 3.5 |
| `thefuck-callers-22` | 3 | 2 | 5 | 3 |
| `tabby-callers-4` | 4 | 4 | 8 | 3.5 |
| `thefuck-callers-30` | 8.5 | 7.5 | 9.5 | 8.5 |
| `thefuck-callers-33` | 2 | 2 | 2 | 4 |
| `thefuck-callers-31` | 2.5 | 2 | 2.5 | 3.5 |
| `typst-callers-1` | 3.5 | 2.5 | 4.5 | 3 |
| `typst-callers-2` | 4.5 | 4.5 | 6 | 4 |
| `typst-callers-4` | 5 | 6.5 | 10 | 6 |
| `typst-callers-5` | 5 | 5.5 | 9 | 7.5 |
| `v2ray-core-callers-1` | 3 | 2 | 8 | 2 |
| `v2ray-core-callers-3` | 3.5 | 3.5 | 9 | 6 |
| `v2ray-core-callers-7` | 3 | 3.5 | 8 | 4 |
| `yazi-callers-1` | 3 | 3.5 | 3 | 4.5 |
| `yazi-callers-2` | 4 | 5 | 4 | 4.5 |
| `v2ray-core-callers-8` | 3.5 | 3 | 6.5 | 3 |
| `yazi-callers-4` | 4 | 5 | 8.5 | 5 |
| `yazi-callers-3` | 4.5 | 3.5 | 5 | 5.5 |

## Every item: tool calls

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 1.5 | 1.5 | 3 | 3 |
| `compose-callers-1` | 4.5 | 4 | 8.5 | 5 |
| `compose-callers-5` | 3 | 1.5 | 5 | 2.5 |
| `exa-callers-1` | 2 | 3.5 | 5 | 4.5 |
| `exa-callers-2` | 2.5 | 2 | 4 | 2.5 |
| `exa-callers-4` | 3 | 3 | 5.5 | 12.5 |
| `compose-callers-6` | 2 | 2 | 3.5 | 2 |
| `exa-callers-5` | 3 | 2 | 5 | 6 |
| `fastapi-callers-1` | 4.5 | 1.5 | 5.5 | 7.5 |
| `fastapi-callers-2` | 3 | 4 | 5 | 3.5 |
| `fastapi-callers-3` | 3.5 | 2.5 | 5 | 11 |
| `fastapi-callers-4` | 2 | 2.5 | 3 | 3.5 |
| `gorm-callers-2` | 2.5 | 3 | 6 | 3 |
| `gorm-callers-4` | 2.5 | 4 | 4 | 8.5 |
| `gorm-callers-5` | 3 | 2.5 | 4.5 | 4.5 |
| `gorm-callers-6` | 2 | 2.5 | 5.5 | 6 |
| `llamafactory-callers-1` | 2.5 | 3.5 | 3.5 | 7 |
| `llamafactory-callers-2` | 4 | 2.5 | 5 | 6 |
| `llamafactory-callers-3` | 1.5 | 2.5 | 4.5 | 4 |
| `llamafactory-callers-4` | 3 | 3.5 | 5.5 | 13 |
| `mkcert-callers-2` | 2 | 1.5 | 4.5 | 3 |
| `mkcert-callers-1` | 3.5 | 1.5 | 3 | 3.5 |
| `mkcert-callers-4` | 1.5 | 1.5 | 3.5 | 3 |
| `nativefier-callers-1` | 2 | 2 | 4 | 9 |
| `nativefier-callers-4` | 2.5 | 1.5 | 5 | 4.5 |
| `mkcert-callers-3` | 1.5 | 1.5 | 4 | 2.5 |
| `nativefier-callers-5` | 2 | 1.5 | 2.5 | 3.5 |
| `nativefier-callers-6` | 2 | 3 | 2 | 3 |
| `nextchat-callers-5` | 1.5 | 2 | 4 | 1.5 |
| `nextchat-callers-4` | 2.5 | 3 | 4.5 | 4.5 |
| `nextchat-callers-6` | 2 | 3 | 4 | 5.5 |
| `nextchat-callers-7` | 2 | 2 | 3.5 | 2.5 |
| `puppeteer-callers-3` | 1.5 | 2.5 | 3 | 6.5 |
| `puppeteer-callers-6` | 3 | 3 | 6 | 4.5 |
| `puppeteer-callers-7` | 3 | 3 | 4.5 | 6.5 |
| `puppeteer-callers-8` | 3.5 | 4 | 5.5 | 4.5 |
| `starship-callers-1` | 2 | 2.5 | 5 | 5 |
| `starship-callers-7` | 1.5 | 1 | 4 | 2.5 |
| `starship-callers-8` | 1.5 | 2.5 | 3 | 2 |
| `starship-callers-9` | 1.5 | 1.5 | 4 | 3 |
| `tabby-callers-1` | 3.5 | 2.5 | 5 | 3.5 |
| `tabby-callers-2` | 3 | 4 | 7.5 | 7 |
| `tabby-callers-3` | 2 | 2 | 4 | 2.5 |
| `thefuck-callers-22` | 2 | 1 | 4 | 2 |
| `tabby-callers-4` | 3 | 3 | 9 | 6 |
| `thefuck-callers-30` | 7.5 | 6.5 | 8.5 | 14.5 |
| `thefuck-callers-33` | 1 | 1 | 1 | 4 |
| `thefuck-callers-31` | 1.5 | 1 | 1.5 | 2.5 |
| `typst-callers-1` | 2.5 | 1.5 | 3.5 | 3 |
| `typst-callers-2` | 3.5 | 4 | 5 | 8.5 |
| `typst-callers-4` | 4 | 5.5 | 9 | 6.5 |
| `typst-callers-5` | 4 | 5 | 8 | 15 |
| `v2ray-core-callers-1` | 2 | 1 | 7 | 1.5 |
| `v2ray-core-callers-3` | 2.5 | 2.5 | 8 | 7 |
| `v2ray-core-callers-7` | 2 | 2.5 | 7.5 | 5.5 |
| `yazi-callers-1` | 2 | 2.5 | 2 | 5.5 |
| `yazi-callers-2` | 3 | 4 | 3 | 6.5 |
| `v2ray-core-callers-8` | 2 | 2 | 5 | 2 |
| `yazi-callers-4` | 3 | 4 | 7.5 | 8.5 |
| `yazi-callers-3` | 3.5 | 2.5 | 4 | 12 |

## Every item: total time in ms

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | no data | no data | no data | no data |
| `compose-callers-1` | no data | no data | no data | no data |
| `compose-callers-5` | no data | no data | no data | no data |
| `exa-callers-1` | no data | no data | no data | no data |
| `exa-callers-2` | no data | no data | no data | no data |
| `exa-callers-4` | no data | no data | no data | no data |
| `compose-callers-6` | no data | no data | no data | no data |
| `exa-callers-5` | no data | no data | no data | no data |
| `fastapi-callers-1` | no data | no data | no data | no data |
| `fastapi-callers-2` | no data | no data | no data | no data |
| `fastapi-callers-3` | no data | no data | no data | no data |
| `fastapi-callers-4` | no data | no data | no data | no data |
| `gorm-callers-2` | no data | no data | no data | no data |
| `gorm-callers-4` | no data | no data | no data | no data |
| `gorm-callers-5` | no data | no data | no data | no data |
| `gorm-callers-6` | no data | no data | no data | no data |
| `llamafactory-callers-1` | no data | no data | no data | no data |
| `llamafactory-callers-2` | no data | no data | no data | no data |
| `llamafactory-callers-3` | 18,438 | 19,281 | 28,820 | 26,821 |
| `llamafactory-callers-4` | no data | no data | no data | no data |
| `mkcert-callers-2` | no data | no data | no data | no data |
| `mkcert-callers-1` | no data | no data | no data | no data |
| `mkcert-callers-4` | no data | no data | no data | no data |
| `nativefier-callers-1` | 14,325 | 12,724 | 30,568 | 19,866 |
| `nativefier-callers-4` | no data | no data | no data | no data |
| `mkcert-callers-3` | no data | no data | no data | no data |
| `nativefier-callers-5` | no data | no data | no data | no data |
| `nativefier-callers-6` | no data | no data | no data | no data |
| `nextchat-callers-5` | no data | no data | no data | no data |
| `nextchat-callers-4` | no data | no data | no data | no data |
| `nextchat-callers-6` | no data | no data | no data | no data |
| `nextchat-callers-7` | no data | no data | no data | no data |
| `puppeteer-callers-3` | no data | no data | no data | no data |
| `puppeteer-callers-6` | no data | no data | no data | no data |
| `puppeteer-callers-7` | no data | no data | no data | no data |
| `puppeteer-callers-8` | no data | no data | no data | no data |
| `starship-callers-1` | no data | no data | no data | no data |
| `starship-callers-7` | no data | no data | no data | no data |
| `starship-callers-8` | no data | no data | no data | no data |
| `starship-callers-9` | no data | no data | no data | no data |
| `tabby-callers-1` | no data | no data | no data | no data |
| `tabby-callers-2` | no data | no data | no data | no data |
| `tabby-callers-3` | no data | no data | no data | no data |
| `thefuck-callers-22` | no data | no data | no data | no data |
| `tabby-callers-4` | no data | no data | no data | no data |
| `thefuck-callers-30` | no data | no data | no data | no data |
| `thefuck-callers-33` | no data | no data | no data | no data |
| `thefuck-callers-31` | no data | no data | no data | no data |
| `typst-callers-1` | no data | no data | no data | no data |
| `typst-callers-2` | no data | no data | no data | no data |
| `typst-callers-4` | no data | no data | no data | no data |
| `typst-callers-5` | no data | no data | no data | no data |
| `v2ray-core-callers-1` | no data | no data | no data | no data |
| `v2ray-core-callers-3` | 18,916 | 25,705 | 43,442 | 26,114 |
| `v2ray-core-callers-7` | no data | no data | no data | no data |
| `yazi-callers-1` | 31,417 | 23,566 | 31,896 | 31,798 |
| `yazi-callers-2` | 25,904 | 22,313 | 34,946 | 20,424 |
| `v2ray-core-callers-8` | 33,826 | 28,663 | 40,362 | 26,679 |
| `yazi-callers-4` | no data | no data | no data | no data |
| `yazi-callers-3` | 25,397 | 20,423 | 59,138 | 27,364 |

## Every item: time waiting for the model in ms

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | no data | no data | no data | no data |
| `compose-callers-1` | no data | no data | no data | no data |
| `compose-callers-5` | no data | no data | no data | no data |
| `exa-callers-1` | no data | no data | no data | no data |
| `exa-callers-2` | no data | no data | no data | no data |
| `exa-callers-4` | no data | no data | no data | no data |
| `compose-callers-6` | no data | no data | no data | no data |
| `exa-callers-5` | no data | no data | no data | no data |
| `fastapi-callers-1` | no data | no data | no data | no data |
| `fastapi-callers-2` | no data | no data | no data | no data |
| `fastapi-callers-3` | no data | no data | no data | no data |
| `fastapi-callers-4` | no data | no data | no data | no data |
| `gorm-callers-2` | no data | no data | no data | no data |
| `gorm-callers-4` | no data | no data | no data | no data |
| `gorm-callers-5` | no data | no data | no data | no data |
| `gorm-callers-6` | no data | no data | no data | no data |
| `llamafactory-callers-1` | no data | no data | no data | no data |
| `llamafactory-callers-2` | no data | no data | no data | no data |
| `llamafactory-callers-3` | 17,736 | 17,417 | 20,626 | 25,130 |
| `llamafactory-callers-4` | no data | no data | no data | no data |
| `mkcert-callers-2` | no data | no data | no data | no data |
| `mkcert-callers-1` | no data | no data | no data | no data |
| `mkcert-callers-4` | no data | no data | no data | no data |
| `nativefier-callers-1` | 13,624 | 11,073 | 17,930 | 18,707 |
| `nativefier-callers-4` | no data | no data | no data | no data |
| `mkcert-callers-3` | no data | no data | no data | no data |
| `nativefier-callers-5` | no data | no data | no data | no data |
| `nativefier-callers-6` | no data | no data | no data | no data |
| `nextchat-callers-5` | no data | no data | no data | no data |
| `nextchat-callers-4` | no data | no data | no data | no data |
| `nextchat-callers-6` | no data | no data | no data | no data |
| `nextchat-callers-7` | no data | no data | no data | no data |
| `puppeteer-callers-3` | no data | no data | no data | no data |
| `puppeteer-callers-6` | no data | no data | no data | no data |
| `puppeteer-callers-7` | no data | no data | no data | no data |
| `puppeteer-callers-8` | no data | no data | no data | no data |
| `starship-callers-1` | no data | no data | no data | no data |
| `starship-callers-7` | no data | no data | no data | no data |
| `starship-callers-8` | no data | no data | no data | no data |
| `starship-callers-9` | no data | no data | no data | no data |
| `tabby-callers-1` | no data | no data | no data | no data |
| `tabby-callers-2` | no data | no data | no data | no data |
| `tabby-callers-3` | no data | no data | no data | no data |
| `thefuck-callers-22` | no data | no data | no data | no data |
| `tabby-callers-4` | no data | no data | no data | no data |
| `thefuck-callers-30` | no data | no data | no data | no data |
| `thefuck-callers-33` | no data | no data | no data | no data |
| `thefuck-callers-31` | no data | no data | no data | no data |
| `typst-callers-1` | no data | no data | no data | no data |
| `typst-callers-2` | no data | no data | no data | no data |
| `typst-callers-4` | no data | no data | no data | no data |
| `typst-callers-5` | no data | no data | no data | no data |
| `v2ray-core-callers-1` | no data | no data | no data | no data |
| `v2ray-core-callers-3` | 13,683 | 17,594 | 31,462 | 22,322 |
| `v2ray-core-callers-7` | no data | no data | no data | no data |
| `yazi-callers-1` | 11,082 | 13,541 | 11,378 | 13,947 |
| `yazi-callers-2` | 9,840 | 12,364 | 16,624 | 12,146 |
| `v2ray-core-callers-8` | 30,100 | 26,982 | 30,300 | 24,840 |
| `yazi-callers-4` | no data | no data | no data | no data |
| `yazi-callers-3` | 15,938 | 11,818 | 23,318 | 21,756 |

## Every item: time in tools in ms

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | no data | no data | no data | no data |
| `compose-callers-1` | no data | no data | no data | no data |
| `compose-callers-5` | no data | no data | no data | no data |
| `exa-callers-1` | no data | no data | no data | no data |
| `exa-callers-2` | no data | no data | no data | no data |
| `exa-callers-4` | no data | no data | no data | no data |
| `compose-callers-6` | no data | no data | no data | no data |
| `exa-callers-5` | no data | no data | no data | no data |
| `fastapi-callers-1` | no data | no data | no data | no data |
| `fastapi-callers-2` | no data | no data | no data | no data |
| `fastapi-callers-3` | no data | no data | no data | no data |
| `fastapi-callers-4` | no data | no data | no data | no data |
| `gorm-callers-2` | no data | no data | no data | no data |
| `gorm-callers-4` | no data | no data | no data | no data |
| `gorm-callers-5` | no data | no data | no data | no data |
| `gorm-callers-6` | no data | no data | no data | no data |
| `llamafactory-callers-1` | no data | no data | no data | no data |
| `llamafactory-callers-2` | no data | no data | no data | no data |
| `llamafactory-callers-3` | no data | no data | no data | no data |
| `llamafactory-callers-4` | no data | no data | no data | no data |
| `mkcert-callers-2` | no data | no data | no data | no data |
| `mkcert-callers-1` | no data | no data | no data | no data |
| `mkcert-callers-4` | no data | no data | no data | no data |
| `nativefier-callers-1` | no data | no data | no data | no data |
| `nativefier-callers-4` | no data | no data | no data | no data |
| `mkcert-callers-3` | no data | no data | no data | no data |
| `nativefier-callers-5` | no data | no data | no data | no data |
| `nativefier-callers-6` | no data | no data | no data | no data |
| `nextchat-callers-5` | no data | no data | no data | no data |
| `nextchat-callers-4` | no data | no data | no data | no data |
| `nextchat-callers-6` | no data | no data | no data | no data |
| `nextchat-callers-7` | no data | no data | no data | no data |
| `puppeteer-callers-3` | no data | no data | no data | no data |
| `puppeteer-callers-6` | no data | no data | no data | no data |
| `puppeteer-callers-7` | no data | no data | no data | no data |
| `puppeteer-callers-8` | no data | no data | no data | no data |
| `starship-callers-1` | no data | no data | no data | no data |
| `starship-callers-7` | no data | no data | no data | no data |
| `starship-callers-8` | no data | no data | no data | no data |
| `starship-callers-9` | no data | no data | no data | no data |
| `tabby-callers-1` | no data | no data | no data | no data |
| `tabby-callers-2` | no data | no data | no data | no data |
| `tabby-callers-3` | no data | no data | no data | no data |
| `thefuck-callers-22` | no data | no data | no data | no data |
| `tabby-callers-4` | no data | no data | no data | no data |
| `thefuck-callers-30` | no data | no data | no data | no data |
| `thefuck-callers-33` | no data | no data | no data | no data |
| `thefuck-callers-31` | no data | no data | no data | no data |
| `typst-callers-1` | no data | no data | no data | no data |
| `typst-callers-2` | no data | no data | no data | no data |
| `typst-callers-4` | no data | no data | no data | no data |
| `typst-callers-5` | no data | no data | no data | no data |
| `v2ray-core-callers-1` | no data | no data | no data | no data |
| `v2ray-core-callers-3` | no data | no data | no data | no data |
| `v2ray-core-callers-7` | no data | no data | no data | no data |
| `yazi-callers-1` | no data | no data | no data | no data |
| `yazi-callers-2` | 5,601 | 7,867 | 6,193 | 3,632 |
| `v2ray-core-callers-8` | no data | no data | no data | no data |
| `yazi-callers-4` | no data | no data | no data | no data |
| `yazi-callers-3` | no data | no data | no data | no data |

## Every item: reasoning calls

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 1.5 | 1.5 | 2 | 2 |
| `compose-callers-1` | 3.5 | 3.5 | 6 | 3 |
| `compose-callers-5` | 2.5 | 2 | 3.5 | 1.5 |
| `exa-callers-1` | 1.5 | 4.5 | 1.5 | 2 |
| `exa-callers-2` | 2.5 | 2 | 1.5 | 2 |
| `exa-callers-4` | 3 | 3 | 4 | 4.5 |
| `compose-callers-6` | 2 | 2.5 | 2.5 | 2 |
| `exa-callers-5` | 2 | 2.5 | 3 | 2.5 |
| `fastapi-callers-1` | 3 | 1.5 | 3.5 | 3.5 |
| `fastapi-callers-2` | 3 | 3.5 | 3 | 2.5 |
| `fastapi-callers-3` | 2 | 2.5 | 3 | 3.5 |
| `fastapi-callers-4` | 2 | 2 | 1.5 | 2.5 |
| `gorm-callers-2` | 2 | 3.5 | 4 | 2 |
| `gorm-callers-4` | 2 | 2.5 | 3 | 2.5 |
| `gorm-callers-5` | 3 | 3 | 2.5 | 2.5 |
| `gorm-callers-6` | 2 | 2.5 | 2.5 | 2.5 |
| `llamafactory-callers-1` | 2.5 | 4 | 2 | 2.5 |
| `llamafactory-callers-2` | 3.5 | 3.5 | 2 | 2.5 |
| `llamafactory-callers-3` | 1.5 | 3 | 2 | 2 |
| `llamafactory-callers-4` | 2.5 | 3 | 3.5 | 3.5 |
| `mkcert-callers-2` | 2 | 1.5 | 3 | 2 |
| `mkcert-callers-1` | 2 | 2 | 1.5 | 2 |
| `mkcert-callers-4` | 1 | 2 | 2 | 1.5 |
| `nativefier-callers-1` | 2 | 2.5 | 2 | 3 |
| `nativefier-callers-4` | 2.5 | 1.5 | 2.5 | 2.5 |
| `mkcert-callers-3` | 1 | 2 | 2 | 1 |
| `nativefier-callers-5` | 2 | 2 | 1.5 | 2 |
| `nativefier-callers-6` | 2 | 3 | 1 | 2 |
| `nextchat-callers-5` | 1.5 | 2.5 | 2.5 | 1.5 |
| `nextchat-callers-4` | 2.5 | 4 | 1.5 | 3.5 |
| `nextchat-callers-6` | 1.5 | 3.5 | 2 | 2 |
| `nextchat-callers-7` | 1.5 | 1.5 | 2 | 2 |
| `puppeteer-callers-3` | 1 | 2.5 | 2 | 2 |
| `puppeteer-callers-6` | 3 | 3.5 | 3 | 3.5 |
| `puppeteer-callers-7` | 2 | 2.5 | 2 | 2.5 |
| `puppeteer-callers-8` | 3.5 | 3.5 | 3.5 | 2.5 |
| `starship-callers-1` | 2 | 2 | 3 | 4 |
| `starship-callers-7` | 1 | 1.5 | 1.5 | 1.5 |
| `starship-callers-8` | 1.5 | 3.5 | 2 | 1.5 |
| `starship-callers-9` | 1 | 2 | 1.5 | 2 |
| `tabby-callers-1` | 2.5 | 3 | 2 | 2.5 |
| `tabby-callers-2` | 2 | 3 | 4 | 3 |
| `tabby-callers-3` | 1.5 | 2.5 | 2 | 2 |
| `thefuck-callers-22` | 1.5 | 1 | 2 | 1.5 |
| `tabby-callers-4` | 3 | 3.5 | 5 | 2.5 |
| `thefuck-callers-30` | 4.5 | 6.5 | 5.5 | 5 |
| `thefuck-callers-33` | 1 | 1.5 | 1 | 1.5 |
| `thefuck-callers-31` | 1 | 1 | 1.5 | 2 |
| `typst-callers-1` | 2 | 2 | 3 | 1.5 |
| `typst-callers-2` | 3.5 | 4 | 3.5 | 3 |
| `typst-callers-4` | 3.5 | 5 | 7.5 | 4 |
| `typst-callers-5` | 3.5 | 4.5 | 6 | 5.5 |
| `v2ray-core-callers-1` | 1.5 | 2 | 4 | 1 |
| `v2ray-core-callers-3` | 2.5 | 2.5 | 4.5 | 4 |
| `v2ray-core-callers-7` | 2 | 2.5 | 5 | 2 |
| `yazi-callers-1` | 2 | 2 | 2 | 2.5 |
| `yazi-callers-2` | 2.5 | 4.5 | 3 | 3 |
| `v2ray-core-callers-8` | 2 | 2.5 | 3 | 2 |
| `yazi-callers-4` | 2.5 | 4 | 5.5 | 3 |
| `yazi-callers-3` | 3 | 2.5 | 3.5 | 3 |

## Every item: tokens from the cache in percent

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 55.7803 | 56.8287 | 63.3364 | 69.5339 |
| `compose-callers-1` | 72.608 | 69.9121 | 82.4015 | 70.5676 |
| `compose-callers-5` | 71.4294 | 57.3049 | 81.342 | 68.0246 |
| `exa-callers-1` | 58.113 | 75.9288 | 80.3572 | 61.7646 |
| `exa-callers-2` | 66.8639 | 64.3029 | 76.9269 | 63.431 |
| `exa-callers-4` | 69.1832 | 67.2976 | 80.7428 | 77.1036 |
| `compose-callers-6` | 63.4283 | 60.4968 | 74.5082 | 65.4955 |
| `exa-callers-5` | 67.3599 | 60.4495 | 80.2549 | 67.879 |
| `fastapi-callers-1` | 77.3181 | 52.0909 | 80.8304 | 73.7059 |
| `fastapi-callers-2` | 67.2555 | 75.739 | 75.5445 | 63.9437 |
| `fastapi-callers-3` | 67.1658 | 66.0845 | 70.0596 | 72.5966 |
| `fastapi-callers-4` | 63.3784 | 68.1421 | 67.1092 | 70.8046 |
| `gorm-callers-2` | 61.9195 | 72.7283 | 82.2499 | 64.2184 |
| `gorm-callers-4` | 63.7887 | 63.651 | 76.2464 | 76.1243 |
| `gorm-callers-5` | 69.9482 | 68.6522 | 75.7106 | 76.8953 |
| `gorm-callers-6` | 62.1407 | 66.9484 | 78.0821 | 67.9673 |
| `llamafactory-callers-1` | 65.2194 | 71.3007 | 73.8568 | 72.7774 |
| `llamafactory-callers-2` | 74.0882 | 64.258 | 75.566 | 65.9226 |
| `llamafactory-callers-3` | 54.7643 | 65.9171 | 71.4541 | 60.2494 |
| `llamafactory-callers-4` | 68.3388 | 71.2717 | 78.8108 | 75.8033 |
| `mkcert-callers-2` | 63.3387 | 54.6128 | 77.43 | 67.1267 |
| `mkcert-callers-1` | 74.4965 | 56.4171 | 71.2166 | 72.0087 |
| `mkcert-callers-4` | 55.2722 | 55.185 | 70.2111 | 63.5182 |
| `nativefier-callers-1` | 58.9816 | 60.4459 | 76.1233 | 77.0621 |
| `nativefier-callers-4` | 68.5268 | 56.5369 | 79.2384 | 73.4321 |
| `mkcert-callers-3` | 55.6707 | 56.9993 | 77.8145 | 65.5865 |
| `nativefier-callers-5` | 65.0154 | 56.4647 | 63.5662 | 71.4337 |
| `nativefier-callers-6` | 65.3362 | 71.7001 | 58.5974 | 68.3473 |
| `nextchat-callers-5` | 56.96 | 64.946 | 72.9975 | 57.3352 |
| `nextchat-callers-4` | 68.5307 | 71.2725 | 77.4381 | 76.2402 |
| `nextchat-callers-6` | 62.0549 | 71.6239 | 75.6854 | 67.1172 |
| `nextchat-callers-7` | 64.4 | 64.3422 | 74.6802 | 60.0826 |
| `puppeteer-callers-3` | 49.5787 | 66.9814 | 68.2825 | 69.6814 |
| `puppeteer-callers-6` | 69.5097 | 71.5467 | 81.0451 | 74.3261 |
| `puppeteer-callers-7` | 70.3291 | 71.6911 | 75.3879 | 74.6762 |
| `puppeteer-callers-8` | 72.5748 | 77.6581 | 78.5191 | 73.1473 |
| `starship-callers-1` | 60.1388 | 66.2403 | 79.5182 | 80.5692 |
| `starship-callers-7` | 55.0113 | 46.7212 | 77.5506 | 68.6732 |
| `starship-callers-8` | 55.4096 | 61.0993 | 60.8215 | 60.4226 |
| `starship-callers-9` | 55.2506 | 57.6554 | 76.6256 | 71.4588 |
| `tabby-callers-1` | 73.5054 | 67.3824 | 79.5637 | 70.9639 |
| `tabby-callers-2` | 62.4145 | 72.2245 | 82.8029 | 62.6338 |
| `tabby-callers-3` | 63.0512 | 63.2565 | 76.5448 | 68.0928 |
| `thefuck-callers-22` | 63.4403 | 49.6348 | 75.8776 | 65.7425 |
| `tabby-callers-4` | 68.2861 | 69.6531 | 83.5924 | 66.0571 |
| `thefuck-callers-30` | 83.3609 | 77.3949 | 81.0655 | 84.7613 |
| `thefuck-callers-33` | 49.1388 | 49.3791 | 49.2835 | 72.0567 |
| `thefuck-callers-31` | 56.3854 | 49.4458 | 56.4086 | 69.6333 |
| `typst-callers-1` | 66.8591 | 56.2643 | 75.7024 | 63.7656 |
| `typst-callers-2` | 73.4486 | 73.5815 | 78.1906 | 71.3024 |
| `typst-callers-4` | 71.3124 | 77.0805 | 86.7519 | 77.2949 |
| `typst-callers-5` | 73.7359 | 76.5823 | 85.4611 | 82.2698 |
| `v2ray-core-callers-1` | 63.7661 | 49.2278 | 85.2307 | 48.6018 |
| `v2ray-core-callers-3` | 68.165 | 63.4562 | 85.041 | 80.6081 |
| `v2ray-core-callers-7` | 62.9522 | 67.2717 | 84.7622 | 71.5183 |
| `yazi-callers-1` | 63.4853 | 67.1402 | 62.6106 | 74.1713 |
| `yazi-callers-2` | 70.8993 | 76.5584 | 70.864 | 74.1078 |
| `v2ray-core-callers-8` | 63.0367 | 60.4084 | 82.0953 | 64.7872 |
| `yazi-callers-4` | 67.3869 | 73.4636 | 84.7378 | 74.8223 |
| `yazi-callers-3` | 72.5781 | 63.2483 | 72.7513 | 77.5263 |

## Every item: commands that asked the internet

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 0 | 0 | 0 | 0 |
| `compose-callers-1` | 0 | 0 | 0 | 0 |
| `compose-callers-5` | 0 | 0 | 0 | 0 |
| `exa-callers-1` | 0 | 0 | 0 | 0 |
| `exa-callers-2` | 0 | 0 | 0 | 0 |
| `exa-callers-4` | 0 | 0 | 0 | 0 |
| `compose-callers-6` | 0 | 0 | 0 | 0 |
| `exa-callers-5` | 0 | 0 | 0 | 0 |
| `fastapi-callers-1` | 0 | 0 | 0 | 0 |
| `fastapi-callers-2` | 0 | 0 | 0 | 0 |
| `fastapi-callers-3` | 0 | 0 | 0 | 0 |
| `fastapi-callers-4` | 0 | 0 | 0 | 0 |
| `gorm-callers-2` | 0 | 0 | 0 | 0 |
| `gorm-callers-4` | 0 | 0 | 0 | 0 |
| `gorm-callers-5` | 0 | 0 | 0 | 0 |
| `gorm-callers-6` | 0 | 0 | 0 | 0 |
| `llamafactory-callers-1` | 0 | 0 | 0 | 0 |
| `llamafactory-callers-2` | 0 | 0 | 0 | 0 |
| `llamafactory-callers-3` | 0 | 0 | 0 | 0 |
| `llamafactory-callers-4` | 0 | 0 | 0 | 0 |
| `mkcert-callers-2` | 0 | 0 | 0 | 0 |
| `mkcert-callers-1` | 0 | 0 | 0 | 0 |
| `mkcert-callers-4` | 0 | 0 | 0 | 0 |
| `nativefier-callers-1` | 0 | 0 | 0 | 0 |
| `nativefier-callers-4` | 0 | 0 | 0 | 0 |
| `mkcert-callers-3` | 0 | 0 | 0 | 0 |
| `nativefier-callers-5` | 0 | 0 | 0 | 0 |
| `nativefier-callers-6` | 0 | 0 | 0 | 0 |
| `nextchat-callers-5` | 0 | 0 | 0 | 0 |
| `nextchat-callers-4` | 0 | 0 | 0 | 0 |
| `nextchat-callers-6` | 0 | 0 | 0 | 0 |
| `nextchat-callers-7` | 0 | 0 | 0 | 0 |
| `puppeteer-callers-3` | 0 | 0 | 0 | 0 |
| `puppeteer-callers-6` | 0 | 0 | 0 | 0 |
| `puppeteer-callers-7` | 0 | 0 | 0 | 0 |
| `puppeteer-callers-8` | 0 | 0 | 0 | 0 |
| `starship-callers-1` | 0 | 0 | 0 | 0 |
| `starship-callers-7` | 0 | 0 | 0 | 0 |
| `starship-callers-8` | 0 | 0 | 0 | 0 |
| `starship-callers-9` | 0 | 0 | 0 | 0 |
| `tabby-callers-1` | 0 | 0 | 0 | 0 |
| `tabby-callers-2` | 0 | 0 | 0 | 0 |
| `tabby-callers-3` | 0 | 0 | 0 | 0 |
| `thefuck-callers-22` | 0 | 0 | 0 | 0 |
| `tabby-callers-4` | 0 | 0 | 0 | 0 |
| `thefuck-callers-30` | 0 | 0.5 | 3 | 0 |
| `thefuck-callers-33` | 0 | 0 | 0 | 0 |
| `thefuck-callers-31` | 0 | 0 | 0 | 0 |
| `typst-callers-1` | 0 | 0 | 0 | 0 |
| `typst-callers-2` | 0 | 0 | 0 | 0 |
| `typst-callers-4` | 0 | 0 | 0 | 0 |
| `typst-callers-5` | 0 | 0 | 0 | 0 |
| `v2ray-core-callers-1` | 0 | 0 | 0 | 0 |
| `v2ray-core-callers-3` | 0 | 0 | 0 | 0 |
| `v2ray-core-callers-7` | 0 | 0 | 0 | 0 |
| `yazi-callers-1` | 0 | 0 | 0 | 0 |
| `yazi-callers-2` | 0 | 0 | 0 | 0 |
| `v2ray-core-callers-8` | 0 | 0 | 0 | 0 |
| `yazi-callers-4` | 0 | 0 | 0 | 0 |
| `yazi-callers-3` | 0 | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 22,680 | 22,154 | 26,922 | 29,841 |
| `compose-callers-1` | 40,504 | 40,077 | 42,668 | 48,834 |
| `compose-callers-5` | 23,228 | 21,214 | 27,452 | 32,085 |
| `exa-callers-1` | 24,112 | 20,484 | 26,067 | 36,038 |
| `exa-callers-2` | 22,362 | 19,703 | 23,250 | 27,601 |
| `exa-callers-4` | 29,859 | 30,396 | 29,452 | 41,332 |
| `compose-callers-6` | 24,136 | 23,402 | 27,120 | 28,918 |
| `exa-callers-5` | 22,334 | 20,091 | 27,015 | 31,508 |
| `fastapi-callers-1` | 31,182 | 23,806 | 28,616 | 38,487 |
| `fastapi-callers-2` | 30,400 | 24,245 | 37,958 | 36,975 |
| `fastapi-callers-3` | 32,976 | 27,570 | 35,016 | 39,776 |
| `fastapi-callers-4` | 22,309 | 21,156 | 22,936 | 30,611 |
| `gorm-callers-2` | 22,435 | 21,050 | 28,516 | 28,154 |
| `gorm-callers-4` | 27,640 | 28,514 | 27,355 | 34,508 |
| `gorm-callers-5` | 22,492 | 20,206 | 29,693 | 30,742 |
| `gorm-callers-6` | 21,944 | 22,008 | 27,012 | 30,882 |
| `llamafactory-callers-1` | 32,689 | 27,538 | 27,708 | 42,394 |
| `llamafactory-callers-2` | 37,291 | 33,780 | 36,266 | 49,390 |
| `llamafactory-callers-3` | 24,084 | 27,951 | 38,630 | 38,239 |
| `llamafactory-callers-4` | 37,666 | 32,138 | 37,336 | 46,210 |
| `mkcert-callers-2` | 21,529 | 21,627 | 28,213 | 31,455 |
| `mkcert-callers-1` | 21,998 | 19,838 | 21,694 | 27,658 |
| `mkcert-callers-4` | 20,506 | 20,372 | 24,438 | 29,058 |
| `nativefier-callers-1` | 22,082 | 20,901 | 25,180 | 33,122 |
| `nativefier-callers-4` | 22,283 | 19,212 | 24,740 | 28,234 |
| `mkcert-callers-3` | 19,558 | 18,776 | 23,405 | 26,201 |
| `nativefier-callers-5` | 18,962 | 19,278 | 20,868 | 27,883 |
| `nativefier-callers-6` | 18,910 | 19,850 | 22,287 | 28,498 |
| `nextchat-callers-5` | 18,640 | 19,192 | 21,998 | 25,730 |
| `nextchat-callers-4` | 21,799 | 22,394 | 26,906 | 27,714 |
| `nextchat-callers-6` | 22,624 | 23,000 | 27,019 | 31,408 |
| `nextchat-callers-7` | 19,689 | 19,936 | 23,502 | 28,454 |
| `puppeteer-callers-3` | 27,216 | 22,990 | 26,182 | 33,026 |
| `puppeteer-callers-6` | 24,196 | 27,565 | 26,330 | 37,804 |
| `puppeteer-callers-7` | 27,274 | 22,514 | 27,460 | 32,088 |
| `puppeteer-callers-8` | 29,878 | 22,238 | 33,127 | 34,156 |
| `starship-callers-1` | 24,052 | 22,566 | 27,646 | 33,076 |
| `starship-callers-7` | 20,174 | 20,116 | 23,940 | 28,210 |
| `starship-callers-8` | 20,150 | 26,020 | 29,253 | 27,774 |
| `starship-callers-9` | 20,104 | 18,124 | 23,668 | 28,484 |
| `tabby-callers-1` | 25,382 | 21,694 | 28,166 | 30,842 |
| `tabby-callers-2` | 32,559 | 33,378 | 36,516 | 42,436 |
| `tabby-callers-3` | 21,664 | 20,946 | 25,596 | 29,076 |
| `thefuck-callers-22` | 20,375 | 17,788 | 24,962 | 25,972 |
| `tabby-callers-4` | 27,218 | 25,602 | 29,632 | 36,844 |
| `thefuck-callers-30` | 26,800 | 25,012 | 38,128 | 38,402 |
| `thefuck-callers-33` | 18,042 | 17,972 | 18,214 | 26,998 |
| `thefuck-callers-31` | 19,842 | 17,901 | 19,945 | 26,626 |
| `typst-callers-1` | 22,176 | 19,315 | 21,550 | 28,744 |
| `typst-callers-2` | 25,218 | 25,792 | 31,557 | 34,098 |
| `typst-callers-4` | 36,467 | 36,804 | 34,416 | 43,010 |
| `typst-callers-5` | 35,820 | 34,712 | 32,990 | 51,237 |
| `v2ray-core-callers-1` | 21,239 | 18,081 | 27,122 | 25,940 |
| `v2ray-core-callers-3` | 21,604 | 20,944 | 36,349 | 33,382 |
| `v2ray-core-callers-7` | 20,814 | 21,668 | 28,122 | 29,564 |
| `yazi-callers-1` | 27,544 | 28,778 | 29,169 | 39,960 |
| `yazi-callers-2` | 27,419 | 28,540 | 27,583 | 42,806 |
| `v2ray-core-callers-8` | 20,420 | 20,079 | 25,220 | 27,198 |
| `yazi-callers-4` | 35,864 | 35,190 | 40,506 | 49,724 |
| `yazi-callers-3` | 34,520 | 40,168 | 45,692 | 45,227 |

## Every item: cached input tokens

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 30,701 | 31,400 | 69,840 | 70,174 |
| `compose-callers-1` | 112,901 | 94,558 | 199,898 | 118,799 |
| `compose-callers-5` | 63,996 | 30,454 | 119,640 | 69,596 |
| `exa-callers-1` | 42,347 | 65,458 | 106,502 | 93,518 |
| `exa-callers-2` | 46,328 | 35,458 | 82,301 | 64,056 |
| `exa-callers-4` | 67,422 | 68,689 | 123,794 | 140,442 |
| `compose-callers-6` | 41,818 | 43,302 | 80,786 | 54,891 |
| `exa-callers-5` | 47,616 | 36,858 | 109,308 | 68,313 |
| `fastapi-callers-1` | 119,580 | 26,926 | 130,914 | 108,440 |
| `fastapi-callers-2` | 68,652 | 79,790 | 123,801 | 68,446 |
| `fastapi-callers-3` | 76,360 | 54,664 | 99,483 | 106,880 |
| `fastapi-callers-4` | 38,612 | 46,535 | 48,480 | 80,158 |
| `gorm-callers-2` | 36,243 | 55,969 | 135,031 | 50,527 |
| `gorm-callers-4` | 50,860 | 51,828 | 87,560 | 116,832 |
| `gorm-callers-5` | 57,981 | 45,577 | 102,692 | 107,640 |
| `gorm-callers-6` | 36,017 | 45,940 | 96,566 | 67,623 |
| `llamafactory-callers-1` | 63,200 | 81,549 | 79,696 | 115,386 |
| `llamafactory-callers-2` | 106,899 | 61,968 | 112,081 | 106,948 |
| `llamafactory-callers-3` | 31,666 | 56,266 | 96,706 | 81,998 |
| `llamafactory-callers-4` | 81,306 | 80,730 | 140,552 | 147,320 |
| `mkcert-callers-2` | 37,100 | 28,086 | 97,905 | 66,160 |
| `mkcert-callers-1` | 65,020 | 27,548 | 59,363 | 77,947 |
| `mkcert-callers-4` | 26,934 | 26,514 | 70,600 | 50,430 |
| `nativefier-callers-1` | 38,878 | 39,199 | 84,790 | 111,238 |
| `nativefier-callers-4` | 50,070 | 26,784 | 95,534 | 78,038 |
| `mkcert-callers-3` | 26,264 | 26,627 | 82,090 | 49,934 |
| `nativefier-callers-5` | 35,230 | 26,677 | 49,961 | 76,937 |
| `nativefier-callers-6` | 35,641 | 54,670 | 38,534 | 63,562 |
| `nextchat-callers-5` | 26,370 | 35,556 | 70,872 | 37,052 |
| `nextchat-callers-4` | 49,234 | 61,263 | 93,896 | 90,356 |
| `nextchat-callers-6` | 37,024 | 57,812 | 84,084 | 66,236 |
| `nextchat-callers-7` | 35,603 | 35,950 | 70,772 | 50,626 |
| `puppeteer-callers-3` | 29,139 | 47,477 | 62,205 | 82,116 |
| `puppeteer-callers-6` | 61,600 | 68,416 | 121,689 | 113,935 |
| `puppeteer-callers-7` | 64,604 | 56,729 | 83,672 | 95,270 |
| `puppeteer-callers-8` | 81,368 | 77,264 | 122,676 | 94,612 |
| `starship-callers-1` | 36,286 | 45,462 | 107,320 | 137,121 |
| `starship-callers-7` | 26,394 | 17,510 | 82,680 | 63,484 |
| `starship-callers-8` | 26,706 | 54,449 | 63,104 | 50,271 |
| `starship-callers-9` | 26,666 | 26,436 | 82,282 | 78,160 |
| `tabby-callers-1` | 72,386 | 46,320 | 109,670 | 81,878 |
| `tabby-callers-2` | 54,211 | 85,412 | 185,006 | 111,740 |
| `tabby-callers-3` | 36,959 | 36,061 | 83,526 | 63,799 |
| `thefuck-callers-22` | 35,309 | 17,530 | 82,378 | 49,835 |
| `tabby-callers-4` | 65,967 | 65,648 | 163,400 | 74,376 |
| `thefuck-callers-30` | 171,653 | 152,938 | 213,450 | 242,645 |
| `thefuck-callers-33` | 17,430 | 17,530 | 17,699 | 75,840 |
| `thefuck-callers-31` | 27,704 | 17,508 | 27,846 | 62,882 |
| `typst-callers-1` | 46,181 | 26,418 | 68,467 | 50,463 |
| `typst-callers-2` | 70,871 | 73,414 | 112,892 | 84,292 |
| `typst-callers-4` | 117,316 | 133,767 | 224,720 | 174,176 |
| `typst-callers-5` | 107,756 | 115,437 | 199,664 | 256,325 |
| `v2ray-core-callers-1` | 37,382 | 17,531 | 160,100 | 24,523 |
| `v2ray-core-callers-3` | 47,642 | 49,644 | 200,375 | 142,780 |
| `v2ray-core-callers-7` | 35,366 | 46,230 | 156,345 | 81,392 |
| `yazi-callers-1` | 47,876 | 60,279 | 48,842 | 116,354 |
| `yazi-callers-2` | 73,119 | 97,859 | 74,116 | 125,294 |
| `v2ray-core-callers-8` | 47,040 | 36,818 | 115,994 | 50,020 |
| `yazi-callers-4` | 82,858 | 105,144 | 226,630 | 147,806 |
| `yazi-callers-3` | 93,920 | 71,843 | 127,638 | 157,098 |

## Every item: output tokens

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 916 | 794.5 | 1,205 | 825 |
| `compose-callers-1` | 2,284 | 2,358 | 2,934 | 2,680 |
| `compose-callers-5` | 818 | 708.5 | 1,172 | 675.5 |
| `exa-callers-1` | 688.5 | 986.5 | 1,208 | 1,266 |
| `exa-callers-2` | 961 | 743 | 921.5 | 987.5 |
| `exa-callers-4` | 1,511 | 1,522 | 2,090 | 2,610 |
| `compose-callers-6` | 1,048 | 1,069 | 1,124 | 947.5 |
| `exa-callers-5` | 902.5 | 794 | 1,358 | 1,200 |
| `fastapi-callers-1` | 1,959 | 1,135 | 2,012 | 2,114 |
| `fastapi-callers-2` | 1,152 | 1,258 | 1,464 | 1,198 |
| `fastapi-callers-3` | 2,228 | 1,696 | 2,002 | 2,850 |
| `fastapi-callers-4` | 805.5 | 952 | 845 | 963.5 |
| `gorm-callers-2` | 1,146 | 1,289 | 1,924 | 1,090 |
| `gorm-callers-4` | 1,826 | 2,243 | 1,968 | 2,240 |
| `gorm-callers-5` | 1,734 | 1,384 | 2,272 | 1,372 |
| `gorm-callers-6` | 1,223 | 1,214 | 1,798 | 1,390 |
| `llamafactory-callers-1` | 1,410 | 2,062 | 1,206 | 2,021 |
| `llamafactory-callers-2` | 2,410 | 2,324 | 2,272 | 2,810 |
| `llamafactory-callers-3` | 2,522 | 2,928 | 2,912 | 3,296 |
| `llamafactory-callers-4` | 2,406 | 2,129 | 2,713 | 3,228 |
| `mkcert-callers-2` | 1,560 | 1,653 | 2,058 | 1,614 |
| `mkcert-callers-1` | 981.5 | 820.5 | 824.5 | 755.5 |
| `mkcert-callers-4` | 816 | 918 | 1,020 | 799.5 |
| `nativefier-callers-1` | 1,076 | 989.5 | 1,385 | 2,005 |
| `nativefier-callers-4` | 1,346 | 1,188 | 1,414 | 1,784 |
| `mkcert-callers-3` | 626 | 594.5 | 848.5 | 604.5 |
| `nativefier-callers-5` | 760.5 | 749 | 572.5 | 921 |
| `nativefier-callers-6` | 855 | 1,048 | 765.5 | 1,016 |
| `nextchat-callers-5` | 543 | 734 | 832.5 | 610 |
| `nextchat-callers-4` | 826 | 964.5 | 1,228 | 947.5 |
| `nextchat-callers-6` | 1,052 | 1,518 | 1,192 | 1,242 |
| `nextchat-callers-7` | 853 | 887.5 | 1,023 | 1,146 |
| `puppeteer-callers-3` | 1,207 | 1,189 | 1,229 | 1,622 |
| `puppeteer-callers-6` | 1,620 | 1,488 | 1,813 | 1,813 |
| `puppeteer-callers-7` | 2,022 | 1,584 | 1,788 | 1,647 |
| `puppeteer-callers-8` | 1,686 | 1,540 | 2,231 | 1,310 |
| `starship-callers-1` | 1,093 | 1,376 | 1,780 | 1,777 |
| `starship-callers-7` | 498.5 | 701 | 712.5 | 626.5 |
| `starship-callers-8` | 761.5 | 1,458 | 1,264 | 691 |
| `starship-callers-9` | 785 | 637 | 855 | 921 |
| `tabby-callers-1` | 1,407 | 1,347 | 1,589 | 1,314 |
| `tabby-callers-2` | 2,981 | 3,292 | 3,572 | 3,786 |
| `tabby-callers-3` | 937.5 | 1,222 | 1,470 | 1,362 |
| `thefuck-callers-22` | 735 | 357 | 904 | 445 |
| `tabby-callers-4` | 2,502 | 2,289 | 2,924 | 2,680 |
| `thefuck-callers-30` | 4,529 | 4,364 | 5,323 | 4,688 |
| `thefuck-callers-33` | 530.5 | 619 | 526.5 | 852.5 |
| `thefuck-callers-31` | 398 | 318 | 491.5 | 535 |
| `typst-callers-1` | 894 | 695.5 | 923 | 826.5 |
| `typst-callers-2` | 2,564 | 2,502 | 2,808 | 2,450 |
| `typst-callers-4` | 2,796 | 2,542 | 3,845 | 3,061 |
| `typst-callers-5` | 2,887 | 4,309 | 4,175 | 5,342 |
| `v2ray-core-callers-1` | 724.5 | 536 | 1,822 | 581 |
| `v2ray-core-callers-3` | 1,073 | 1,124 | 2,734 | 1,705 |
| `v2ray-core-callers-7` | 1,074 | 1,286 | 2,540 | 1,301 |
| `yazi-callers-1` | 1,386 | 1,402 | 1,273 | 1,726 |
| `yazi-callers-2` | 1,414 | 1,861 | 1,632 | 1,694 |
| `v2ray-core-callers-8` | 932.5 | 873 | 1,211 | 1,010 |
| `yazi-callers-4` | 2,218 | 2,622 | 3,464 | 2,722 |
| `yazi-callers-3` | 2,058 | 1,836 | 2,535 | 2,902 |

## Every item: thinking tokens

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 235 | 209.5 | 428.5 | 248.5 |
| `compose-callers-1` | 879 | 1,146 | 1,044 | 1,266 |
| `compose-callers-5` | 70 | 199 | 369.5 | 134.5 |
| `exa-callers-1` | 162 | 329 | 373 | 419 |
| `exa-callers-2` | 197.5 | 189 | 282.5 | 225.5 |
| `exa-callers-4` | 416 | 574.5 | 860.5 | 760 |
| `compose-callers-6` | 189 | 252 | 296.5 | 223.5 |
| `exa-callers-5` | 214 | 255 | 432 | 288.5 |
| `fastapi-callers-1` | 407.5 | 388.5 | 459.5 | 815.5 |
| `fastapi-callers-2` | 189.5 | 226 | 389.5 | 193.5 |
| `fastapi-callers-3` | 664.5 | 692 | 706.5 | 989.5 |
| `fastapi-callers-4` | 229 | 255 | 289 | 330 |
| `gorm-callers-2` | 272 | 378 | 634.5 | 400.5 |
| `gorm-callers-4` | 496.5 | 899 | 763.5 | 693 |
| `gorm-callers-5` | 417 | 500 | 930.5 | 335.5 |
| `gorm-callers-6` | 357 | 428.5 | 696 | 314.5 |
| `llamafactory-callers-1` | 416 | 748 | 387 | 663.5 |
| `llamafactory-callers-2` | 653 | 859.5 | 900 | 1,203 |
| `llamafactory-callers-3` | 758.5 | 805.5 | 805.5 | 1,034 |
| `llamafactory-callers-4` | 874 | 764.5 | 839 | 865.5 |
| `mkcert-callers-2` | 339 | 589.5 | 613.5 | 593.5 |
| `mkcert-callers-1` | 159 | 307.5 | 174.5 | 146 |
| `mkcert-callers-4` | 213 | 361 | 274.5 | 171.5 |
| `nativefier-callers-1` | 373 | 342.5 | 466.5 | 579 |
| `nativefier-callers-4` | 489.5 | 426.5 | 401 | 685 |
| `mkcert-callers-3` | 135.5 | 193.5 | 185 | 131 |
| `nativefier-callers-5` | 128.5 | 220.5 | 106 | 230.5 |
| `nativefier-callers-6` | 173 | 202.5 | 285.5 | 338.5 |
| `nextchat-callers-5` | 110 | 192 | 200 | 143 |
| `nextchat-callers-4` | 190.5 | 290 | 429 | 221.5 |
| `nextchat-callers-6` | 393.5 | 619 | 399.5 | 355 |
| `nextchat-callers-7` | 137.5 | 158 | 311.5 | 341 |
| `puppeteer-callers-3` | 457 | 378 | 415 | 418.5 |
| `puppeteer-callers-6` | 534.5 | 404.5 | 499 | 454.5 |
| `puppeteer-callers-7` | 648.5 | 343.5 | 568 | 383.5 |
| `puppeteer-callers-8` | 426 | 442 | 790.5 | 285 |
| `starship-callers-1` | 359.5 | 583.5 | 874 | 782.5 |
| `starship-callers-7` | 31.5 | 253 | 81.5 | 105 |
| `starship-callers-8` | 245.5 | 653 | 535 | 218.5 |
| `starship-callers-9` | 221 | 253.5 | 207 | 234 |
| `tabby-callers-1` | 274.5 | 438 | 458 | 267 |
| `tabby-callers-2` | 1,378 | 1,609 | 1,556 | 1,632 |
| `tabby-callers-3` | 148.5 | 274.5 | 406 | 339.5 |
| `thefuck-callers-22` | 183.5 | 67.5 | 165.5 | 61 |
| `tabby-callers-4` | 872 | 744.5 | 809 | 1,040 |
| `thefuck-callers-30` | 468.5 | 701.5 | 936.5 | 761 |
| `thefuck-callers-33` | 113 | 233 | 131 | 193.5 |
| `thefuck-callers-31` | 66 | 28.5 | 114 | 73 |
| `typst-callers-1` | 247 | 248 | 301 | 224.5 |
| `typst-callers-2` | 778 | 888 | 1,034 | 778.5 |
| `typst-callers-4` | 1,038 | 862 | 1,336 | 1,160 |
| `typst-callers-5` | 1,338 | 2,378 | 1,802 | 2,698 |
| `v2ray-core-callers-1` | 68 | 153.5 | 433 | 81 |
| `v2ray-core-callers-3` | 253 | 369.5 | 728.5 | 435 |
| `v2ray-core-callers-7` | 316.5 | 382 | 921.5 | 323 |
| `yazi-callers-1` | 467.5 | 434.5 | 448 | 454 |
| `yazi-callers-2` | 376 | 577 | 542 | 455 |
| `v2ray-core-callers-8` | 277.5 | 226.5 | 225.5 | 287 |
| `yazi-callers-4` | 736.5 | 803.5 | 1,267 | 935.5 |
| `yazi-callers-3` | 607.5 | 604.5 | 1,058 | 959.5 |

## Every item: right answer

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-callers-1` | 1 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `exa-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-callers-4` | 1 of 2 | 1 of 2 | 2 of 2 | 1 of 2 |
| `nativefier-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-6` | 2 of 2 | 2 of 2 | 1 of 2 | 0 of 2 |
| `nextchat-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-callers-4` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-callers-7` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-callers-7` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-callers-8` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-callers-7` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-callers-8` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-callers-9` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-3` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-callers-22` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-callers-30` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-callers-33` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-callers-31` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-callers-2` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `typst-callers-4` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `typst-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-callers-7` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-callers-2` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-callers-8` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-callers-3` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |

## Every item: answer names the fact

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-callers-1` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `compose-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `exa-callers-1` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-callers-2` | 2 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `exa-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-callers-6` | 2 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `exa-callers-5` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-1` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-3` | 0 of 2 | 1 of 2 | 1 of 2 | 0 of 2 |
| `fastapi-callers-4` | 0 of 2 | 0 of 2 | 2 of 2 | 2 of 2 |
| `gorm-callers-2` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `gorm-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-callers-5` | 0 of 2 | 2 of 2 | 0 of 2 | 2 of 2 |
| `gorm-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `llamafactory-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-3` | 0 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `mkcert-callers-2` | 1 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `mkcert-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-callers-4` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-4` | 1 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `mkcert-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-6` | 2 of 2 | 2 of 2 | 1 of 2 | 0 of 2 |
| `nextchat-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-callers-7` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `puppeteer-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-callers-7` | 1 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `puppeteer-callers-8` | 1 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `starship-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `starship-callers-7` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-callers-8` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `starship-callers-9` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-2` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `tabby-callers-3` | 0 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `thefuck-callers-22` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-4` | 2 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `thefuck-callers-30` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-callers-33` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-callers-31` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-callers-4` | 1 of 2 | 1 of 2 | 0 of 2 | 1 of 2 |
| `typst-callers-5` | 0 of 2 | 0 of 2 | 2 of 2 | 1 of 2 |
| `v2ray-core-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-callers-3` | 1 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `v2ray-core-callers-7` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-callers-1` | 1 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `yazi-callers-2` | 2 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `v2ray-core-callers-8` | 2 of 2 | 2 of 2 | 0 of 2 | 2 of 2 |
| `yazi-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 0 of 2 |
| `yazi-callers-3` | 1 of 2 | 1 of 2 | 1 of 2 | 0 of 2 |

## Every item: nothing false beside the answer

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-callers-6` | 1 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `exa-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-callers-2` | 0 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `mkcert-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-1` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-callers-7` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-callers-6` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-callers-7` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-callers-8` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-callers-7` | 1 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `starship-callers-8` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-callers-9` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-callers-22` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-callers-4` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `thefuck-callers-30` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-callers-33` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `thefuck-callers-31` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-callers-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-callers-7` | 1 of 2 | 0 of 2 | 2 of 2 | 2 of 2 |
| `yazi-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-callers-8` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-callers-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-callers-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
