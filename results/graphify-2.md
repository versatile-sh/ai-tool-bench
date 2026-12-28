# What breaks when a function changes, and how one function reaches another, with a map of the code

**The idea.** Ask the same agent the same question at the same time in four ways: without a tool, with Setsuzoku, which calls Graphify 0.9.133, and with Serena, and with tokensave.

**Question.** When an agent answers a question that needs several steps through the calls of a code base, does a tool with a map of the code make the answer cheaper, and is the answer still right?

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
| **Limits** | Sixty questions about fifteen public code bases in four languages, with one agent, one model and one effort. Each question was asked in two wordings. There are only two kinds of question: what breaks when a function changes, and how one function reaches another. Who calls a function stands in a test of its own. We asked only about functions whose callers a language server knows for certain, so a function that is called through an interface is missing. The map was ready before each session, and the time to make it is not in these numbers. So this is about the second question in a project. The code bases are well known, so the model may remember parts of them, on every side alike. Setsuzoku is ours. It started Graphify without a container of its own, because a session is a container already. An answer often ends with how it was found. So the readers got other words for the name of a tool, "call map" or "language server", the same way for every side, and not the sentences about the setup of a tool. The published answers stay as they were written. The computer was busy at times: all times of 83 of 120 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 4 of 120 rounds, because the processors were at work right before. Everything else of these rounds counts. Sessions left out on every side, because their group was interrupted: 3. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | requests | requests, typical change | tool calls | tool calls, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time in tools in ms | time in tools in ms, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right answer: 96 of 120 (80.0%, interval 72.0% to 86.2%); answer names the fact: 77 of 120 (64.2%, interval 55.3% to 72.2%); nothing false beside the answer: 113 of 120 (94.2%, interval 88.4% to 97.1%) | 9.1192 | the reference | 254.5 | the reference | 219 | the reference | 634,038 | the reference | 576,894 | the reference | 34,893 | the reference | 139 | the reference | 68.55 | the reference | 3.5 | the reference | 1,841,388 | the reference | 4,611,828 | the reference | 129,346 | the reference | 44,561 | the reference |
| setsuzoku | right answer: 109 of 120 (90.8%, interval 84.3% to 94.8%); answer names the fact: 90 of 120 (75.0%, interval 66.6% to 81.9%); nothing false beside the answer: 115 of 120 (95.8%, interval 90.6% to 98.2%) | 7.8523 | -14.7% (-18.6% to -11.5%) | 244 | -4.4% (-11.9% to +4.2%) | 195 | -11.9% (-21.2% to +0.5%) | 529,605 | -10.8% (-23.0% to +0.6%) | 476,038 | -16.0% (-26.8% to -4.8%) | 33,609 | +407.1% (+125.0% to +723.6%) | 152.5 | +10.1% (-4.2% to +26.8%) | 68.23 | -0.7% (-4.4% to +3.4%) | 2 | none in most jobs | 1,590,015 | -14.1% (-18.1% to -11.6%) | 4,100,330 | -12.0% (-23.0% to +0.4%) | 108,316 | -19.2% (-25.1% to -13.4%) | 37,412 | -20.8% (-28.7% to -14.0%) |
| serena | right answer: 98 of 120 (81.7%, interval 73.8% to 87.6%); answer names the fact: 79 of 120 (65.8%, interval 57.0% to 73.7%); nothing false beside the answer: 119 of 120 (99.2%, interval 95.4% to 99.9%) | 11.0114 | +20.8% (+14.9% to +25.8%) | 392 | +53.0% (+37.4% to +64.1%) | 365.5 | +68.2% (+53.2% to +85.6%) | 969,550 | +67.5% (+48.6% to +120.5%) | 715,397 | +29.4% (+19.7% to +51.4%) | 138,530 | +1035.6% (+464.4% to +2319.3%) | 205 | +43.5% (+30.0% to +69.1%) | 78.19 | +14.2% (+10.7% to +18.0%) | 6 | none in most jobs | 2,122,130 | +15.5% (+10.6% to +20.1%) | 8,718,762 | +88.8% (+63.3% to +111.7%) | 165,258 | +27.5% (+20.2% to +35.0%) | 57,924 | +33.3% (+23.7% to +45.4%) |
| tokensave | right answer: 103 of 120 (85.8%, interval 78.5% to 91.0%); answer names the fact: 84 of 120 (70.0%, interval 61.3% to 77.5%); nothing false beside the answer: 115 of 120 (95.8%, interval 90.6% to 98.2%) | 11.5116 | +26.8% (+21.9% to +31.5%) | 309 | +21.3% (+14.3% to +29.8%) | 483.5 | +107.0% (+81.5% to +139.4%) | 663,053 | +16.2% (+3.4% to +34.7%) | 629,308 | +14.7% (+3.0% to +23.7%) | 5,698 | -10.7% (-44.9% to +1.3%) | 180.5 | +31.1% (+19.1% to +42.9%) | 74.75 | +9.2% (+7.0% to +11.6%) | 1 | none in most jobs | 2,305,524 | +25.8% (+21.0% to +29.7%) | 7,720,564 | +69.4% (+55.1% to +87.9%) | 151,865 | +18.0% (+11.1% to +24.4%) | 50,523 | +14.1% (+4.9% to +25.5%) |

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

**Thesis.** With the two sentences of Setsuzoku and its map an answer costs less than without them.

**Verdict: cheaper job in most examples, and quality held on these jobs.**

**Use of the tool.** 119 of 120 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: graphify ran in 119 sessions, and in 119 of them for more than its help or its version.

**Quality first**

- right answer: 109 of 120 (90.8%, interval 84.3% to 94.8%), against 96 of 120 (80.0%, interval 72.0% to 86.2%); difference +10.8 points, 95% interval +3.7 to +18.2: better; the largest loss in one project: nativefier, 8 of 8 right with no-tool and 7 of 8 with setsuzoku
- answer names the fact: 90 of 120 (75.0%, interval 66.6% to 81.9%), against 77 of 120 (64.2%, interval 55.3% to 72.2%); difference +10.8 points, 95% interval +1.3 to +20.4: not asked
- nothing false beside the answer: 115 of 120 (95.8%, interval 90.6% to 98.2%), against 113 of 120 (94.2%, interval 88.4% to 97.1%); difference +1.7 points, 95% interval -4.7 to +8.0: not asked

**Evidence for the thesis**

- quality, right answer: better
- cost in dollars: typically -14.7%; 95% interval: -18.6% to -11.5%
- better in 15 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0001

**Evidence against it, or that weakens it**

- requests: -4.4% (-11.9% to +4.2%), not proven
- tool calls: -11.9% (-21.2% to +0.5%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 0.0002

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -11.5%).

**What this test could have seen on cost in dollars:** a real change of -9.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

### serena vs no-tool

**Thesis.** With Serena an answer costs less than without it.

**Verdict: more expensive job in most examples.**

**Use of the tool.** 100 of 120 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: serena ran in 100 sessions, and in 100 of them for more than its help or its version.

**Quality first**

- right answer: 98 of 120 (81.7%, interval 73.8% to 87.6%), against 96 of 120 (80.0%, interval 72.0% to 86.2%); difference +1.7 points, 95% interval -3.0 to +6.8: held on these jobs; the largest loss in one project: mkcert, 7 of 8 right with no-tool and 6 of 8 with serena
- answer names the fact: 79 of 120 (65.8%, interval 57.0% to 73.7%), against 77 of 120 (64.2%, interval 55.3% to 72.2%); difference +1.7 points, 95% interval -4.7 to +8.1: not asked
- nothing false beside the answer: 119 of 120 (99.2%, interval 95.4% to 99.9%), against 113 of 120 (94.2%, interval 88.4% to 97.1%); difference +5.0 points, 95% interval -0.1 to +10.9: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs

**Evidence against it, or that weakens it**

- cost in dollars: typically +20.8%; 95% interval: +14.9% to +25.8%
- better in 0 items, worse in 15, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0001
- requests: +53.0% (+37.4% to +64.1%), more requests
- tool calls: +68.2% (+53.2% to +85.6%), more tool calls

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 0.0002

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +14.9%).

**What this test could have seen on cost in dollars:** a real change of -10.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

### tokensave vs no-tool

**Thesis.** With tokensave an answer costs less than without it.

**Verdict: more expensive job in most examples.**

**Use of the tool.** 120 of 120 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: tokensave ran in 120 sessions, and in 120 of them for more than its help or its version.

**Quality first**

- right answer: 103 of 120 (85.8%, interval 78.5% to 91.0%), against 96 of 120 (80.0%, interval 72.0% to 86.2%); difference +5.8 points, 95% interval -0.5 to +12.2: held on these jobs; the largest loss in one project: nativefier, 8 of 8 right with no-tool and 7 of 8 with tokensave
- answer names the fact: 84 of 120 (70.0%, interval 61.3% to 77.5%), against 77 of 120 (64.2%, interval 55.3% to 72.2%); difference +5.8 points, 95% interval -2.8 to +14.4: not asked
- nothing false beside the answer: 115 of 120 (95.8%, interval 90.6% to 98.2%), against 113 of 120 (94.2%, interval 88.4% to 97.1%); difference +1.7 points, 95% interval -4.1 to +7.7: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs

**Evidence against it, or that weakens it**

- cost in dollars: typically +26.8%; 95% interval: +21.9% to +31.5%
- better in 0 items, worse in 15, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0001
- requests: +21.3% (+14.3% to +29.8%), more requests
- tool calls: +107.0% (+81.5% to +139.4%), more tool calls

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 0.0002

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +21.9%).

**What this test could have seen on cost in dollars:** a real change of -9.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| setsuzoku vs no-tool | right answer | 96 of 120 (80.0%, interval 72.0% to 86.2%) | 109 of 120 (90.8%, interval 84.3% to 94.8%) | +10.8 points, 95% interval +3.7 to +18.2 | 13 / 2 / 45 | 0.0023 | **better** |
| setsuzoku vs no-tool | answer names the fact | 77 of 120 (64.2%, interval 55.3% to 72.2%) | 90 of 120 (75.0%, interval 66.6% to 81.9%) | +10.8 points, 95% interval +1.3 to +20.4 | 17 / 6 / 37 | 0.0192 | **not asked** |
| setsuzoku vs no-tool | nothing false beside the answer | 113 of 120 (94.2%, interval 88.4% to 97.1%) | 115 of 120 (95.8%, interval 90.6% to 98.2%) | +1.7 points, 95% interval -4.7 to +8.0 | 6 / 4 / 50 | 0.7539 | **not asked** |
| serena vs no-tool | right answer | 96 of 120 (80.0%, interval 72.0% to 86.2%) | 98 of 120 (81.7%, interval 73.8% to 87.6%) | +1.7 points, 95% interval -3.0 to +6.8 | 4 / 2 / 54 | 0.6875 | **held on these jobs** |
| serena vs no-tool | answer names the fact | 77 of 120 (64.2%, interval 55.3% to 72.2%) | 79 of 120 (65.8%, interval 57.0% to 73.7%) | +1.7 points, 95% interval -4.7 to +8.1 | 7 / 5 / 48 | 0.7744 | **not asked** |
| serena vs no-tool | nothing false beside the answer | 113 of 120 (94.2%, interval 88.4% to 97.1%) | 119 of 120 (99.2%, interval 95.4% to 99.9%) | +5.0 points, 95% interval -0.1 to +10.9 | 7 / 1 / 52 | 0.0703 | **not asked** |
| tokensave vs no-tool | right answer | 96 of 120 (80.0%, interval 72.0% to 86.2%) | 103 of 120 (85.8%, interval 78.5% to 91.0%) | +5.8 points, 95% interval -0.5 to +12.2 | 7 / 1 / 52 | 0.0391 | **held on these jobs** |
| tokensave vs no-tool | answer names the fact | 77 of 120 (64.2%, interval 55.3% to 72.2%) | 84 of 120 (70.0%, interval 61.3% to 77.5%) | +5.8 points, 95% interval -2.8 to +14.4 | 13 / 8 / 39 | 0.2295 | **not asked** |
| tokensave vs no-tool | nothing false beside the answer | 113 of 120 (94.2%, interval 88.4% to 97.1%) | 115 of 120 (95.8%, interval 90.6% to 98.2%) | +1.7 points, 95% interval -4.1 to +7.7 | 6 / 4 / 50 | 0.7539 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| setsuzoku vs no-tool | cost | 0.19 | 0.1441 | **-24.2%** | -30.4% to -17.4% | 0 | less per right result |
| setsuzoku vs no-tool | time | 23,483 | 17,084 | **-27.2%** | -45.0% to -3.8% | 27 | less per right result |
| serena vs no-tool | cost | 0.19 | 0.2247 | **+18.3%** | +10.5% to +26.6% | 0 | more per right result |
| serena vs no-tool | time | 23,483 | 35,909 | **+52.9%** | +17.2% to +99.6% | 27 | more per right result |
| tokensave vs no-tool | cost | 0.19 | 0.2235 | **+17.7%** | +10.4% to +25.4% | 0 | more per right result |
| tokensave vs no-tool | time | 23,483 | 23,265 | **-0.9%** | -22.1% to +26.0% | 27 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, setsuzoku vs no-tool: only setsuzoku: 5 (compose-breaks-2, gorm-breaks-1, llamafactory-breaks-1, starship-breaks-2, v2ray-core-breaks-3); only no-tool: none.

Jobs that only one side ever got right, serena vs no-tool: only serena: 1 (starship-breaks-2); only no-tool: none.

Jobs that only one side ever got right, tokensave vs no-tool: only tokensave: 3 (gorm-breaks-1, starship-breaks-2, v2ray-core-breaks-3); only no-tool: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| setsuzoku vs no-tool | no data | no data | no data | **a part is missing: price or time of puppeteer-breaks-4** | no data | no data |
| serena vs no-tool | no data | no data | no data | **a part is missing: price or time of puppeteer-breaks-4** | no data | no data |
| tokensave vs no-tool | no data | no data | no data | **a part is missing: price or time of puppeteer-breaks-4** | no data | no data |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| setsuzoku vs no-tool | cost in dollars | 9.1192 | 7.8523 | -13.9% | -12.9% | -14.7% | -18.6% to -11.5% | 15 / 0 / 0 | 0.0001 | 0 | cheaper job |
| setsuzoku vs no-tool | requests | 254.5 | 244 | -4.1% | -4.4% | -4.4% | -11.9% to +4.2% | 10 / 5 / 0 | 0.3018 | 0 | not proven |
| setsuzoku vs no-tool | tool calls | 219 | 195 | -11.0% | -12.0% | -11.9% | -21.2% to +0.5% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| setsuzoku vs no-tool | total time in ms | 634,038 | 529,605 | -16.5% | -8.3% | -10.8% | -23.0% to +0.6% | 7 / 2 / 0 | 0.1797 | 27 | not asked |
| setsuzoku vs no-tool | time waiting for the model in ms | 576,894 | 476,038 | -17.5% | -14.2% | -16.0% | -26.8% to -4.8% | 8 / 1 / 0 | 0.0391 | 27 | not asked |
| setsuzoku vs no-tool | time in tools in ms | 34,893 | 33,609 | -3.7% | +485.2% | +407.1% | +125.0% to +723.6% | 0 / 8 / 0 | 0.0078 | 28 | not asked |
| setsuzoku vs no-tool | reasoning calls | 139 | 152.5 | +9.7% | +10.7% | +10.1% | -4.2% to +26.8% | 5 / 10 / 0 | 0.3018 | 0 | not asked |
| setsuzoku vs no-tool | tokens from the cache in percent | 68.55 | 68.23 | -0.5% | -1.8% | -0.7% | -4.4% to +3.4% | 6 / 9 / 0 | 0.6072 | 0 | not asked |
| setsuzoku vs no-tool | commands that asked the internet | 3.5 | 2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) |
| setsuzoku vs no-tool | fresh input tokens | 1,841,388 | 1,590,015 | -13.7% | -13.1% | -14.1% | -18.1% to -11.6% | 15 / 0 / 0 | 0.0001 | 0 | not asked |
| setsuzoku vs no-tool | cached input tokens | 4,611,828 | 4,100,330 | -11.1% | -11.0% | -12.0% | -23.0% to +0.4% | 11 / 4 / 0 | 0.1185 | 0 | not asked |
| setsuzoku vs no-tool | output tokens | 129,346 | 108,316 | -16.3% | -17.8% | -19.2% | -25.1% to -13.4% | 15 / 0 / 0 | 0.0001 | 0 | not asked |
| setsuzoku vs no-tool | thinking tokens | 44,561 | 37,412 | -16.0% | -18.4% | -20.8% | -28.7% to -14.0% | 14 / 1 / 0 | 0.0010 | 0 | not asked |
| serena vs no-tool | cost in dollars | 9.1192 | 11.0114 | +20.8% | +21.4% | +20.8% | +14.9% to +25.8% | 0 / 15 / 0 | 0.0001 | 0 | more expensive job |
| serena vs no-tool | requests | 254.5 | 392 | +54.0% | +55.6% | +53.0% | +37.4% to +64.1% | 0 / 15 / 0 | 0.0001 | 0 | more requests |
| serena vs no-tool | tool calls | 219 | 365.5 | +66.9% | +64.9% | +68.2% | +53.2% to +85.6% | 0 / 15 / 0 | 0.0001 | 0 | more tool calls |
| serena vs no-tool | total time in ms | 634,038 | 969,550 | +52.9% | +49.9% | +67.5% | +48.6% to +120.5% | 0 / 9 / 0 | 0.0039 | 27 | not asked |
| serena vs no-tool | time waiting for the model in ms | 576,894 | 715,397 | +24.0% | +24.9% | +29.4% | +19.7% to +51.4% | 0 / 9 / 0 | 0.0039 | 27 | not asked |
| serena vs no-tool | time in tools in ms | 34,893 | 138,530 | +297.0% | +1014.4% | +1035.6% | +464.4% to +2319.3% | 0 / 8 / 0 | 0.0078 | 28 | not asked |
| serena vs no-tool | reasoning calls | 139 | 205 | +47.5% | +37.0% | +43.5% | +30.0% to +69.1% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| serena vs no-tool | tokens from the cache in percent | 68.55 | 78.19 | +14.1% | +12.0% | +14.2% | +10.7% to +18.0% | 15 / 0 / 0 | 0.0001 | 0 | not asked |
| serena vs no-tool | commands that asked the internet | 3.5 | 6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 60 jobs have any) |
| serena vs no-tool | fresh input tokens | 1,841,388 | 2,122,130 | +15.2% | +16.0% | +15.5% | +10.6% to +20.1% | 0 / 14 / 1 | 0.0001 | 0 | not asked |
| serena vs no-tool | cached input tokens | 4,611,828 | 8,718,762 | +89.1% | +85.9% | +88.8% | +63.3% to +111.7% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| serena vs no-tool | output tokens | 129,346 | 165,258 | +27.8% | +26.9% | +27.5% | +20.2% to +35.0% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| serena vs no-tool | thinking tokens | 44,561 | 57,924 | +30.0% | +28.3% | +33.3% | +23.7% to +45.4% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| tokensave vs no-tool | cost in dollars | 9.1192 | 11.5116 | +26.2% | +30.6% | +26.8% | +21.9% to +31.5% | 0 / 15 / 0 | 0.0001 | 0 | more expensive job |
| tokensave vs no-tool | requests | 254.5 | 309 | +21.4% | +19.4% | +21.3% | +14.3% to +29.8% | 0 / 14 / 1 | 0.0001 | 0 | more requests |
| tokensave vs no-tool | tool calls | 219 | 483.5 | +120.8% | +101.7% | +107.0% | +81.5% to +139.4% | 0 / 15 / 0 | 0.0001 | 0 | more tool calls |
| tokensave vs no-tool | total time in ms | 634,038 | 663,053 | +4.6% | +13.8% | +16.2% | +3.4% to +34.7% | 1 / 8 / 0 | 0.0391 | 27 | not asked |
| tokensave vs no-tool | time waiting for the model in ms | 576,894 | 629,308 | +9.1% | +13.8% | +14.7% | +3.0% to +23.7% | 1 / 8 / 0 | 0.0391 | 27 | not asked |
| tokensave vs no-tool | time in tools in ms | 34,893 | 5,698 | -83.7% | -4.3% | -10.7% | -44.9% to +1.3% | 5 / 2 / 1 | 0.4531 | 28 | not asked |
| tokensave vs no-tool | reasoning calls | 139 | 180.5 | +29.9% | +39.5% | +31.1% | +19.1% to +42.9% | 0 / 14 / 1 | 0.0001 | 0 | not asked |
| tokensave vs no-tool | tokens from the cache in percent | 68.55 | 74.75 | +9.1% | +8.6% | +9.2% | +7.0% to +11.6% | 15 / 0 / 0 | 0.0001 | 0 | not asked |
| tokensave vs no-tool | commands that asked the internet | 3.5 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) |
| tokensave vs no-tool | fresh input tokens | 1,841,388 | 2,305,524 | +25.2% | +28.4% | +25.8% | +21.0% to +29.7% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| tokensave vs no-tool | cached input tokens | 4,611,828 | 7,720,564 | +67.4% | +70.2% | +69.4% | +55.1% to +87.9% | 0 / 15 / 0 | 0.0001 | 0 | not asked |
| tokensave vs no-tool | output tokens | 129,346 | 151,865 | +17.4% | +17.3% | +18.0% | +11.1% to +24.4% | 1 / 14 / 0 | 0.0010 | 0 | not asked |
| tokensave vs no-tool | thinking tokens | 44,561 | 50,523 | +13.4% | +16.7% | +14.1% | +4.9% to +25.5% | 3 / 12 / 0 | 0.0352 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: setsuzoku vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 30 | 15 | 4.7356 | 4.2753 | -9.7% | -9.9% | -15.9% to -5.6% | cheaper job | not measured |
| what breaks when it changes | requests | 30 | 15 | 133 | 126 | -5.3% | -4.5% | -15.4% to +5.2% | not proven | not measured |
| what breaks when it changes | tool calls | 30 | 15 | 110 | 100 | -9.1% | -9.2% | -21.9% to +2.0% | not proven | not measured |
| what breaks when it changes | total time in ms | 16 | 8 | 375,178 | 301,398 | -19.7% | -7.7% | -32.6% to +8.3% | not asked | not measured |
| what breaks when it changes | time waiting for the model in ms | 16 | 8 | 333,272 | 273,328 | -18.0% | -11.3% | -28.1% to +3.2% | not asked | not measured |
| what breaks when it changes | time in tools in ms | 16 | 8 | 32,484 | 19,376 | -40.4% | +342.2% | -50.5% to +849.0% | not asked | not measured |
| what breaks when it changes | reasoning calls | 30 | 15 | 76.5 | 81.5 | +6.5% | +8.2% | -11.3% to +29.5% | not asked | not measured |
| what breaks when it changes | tokens from the cache in percent | 30 | 15 | 69.5 | 69.23 | -0.4% | -0.6% | -5.4% to +3.6% | not asked | not measured |
| what breaks when it changes | commands that asked the internet | 30 | 15 | 3.5 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 30 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 30 | 15 | 939,184 | 852,252 | -9.3% | -9.5% | -14.5% to -5.8% | not asked | not measured |
| what breaks when it changes | cached input tokens | 30 | 15 | 2,484,234 | 2,200,618 | -11.4% | -10.6% | -26.0% to +4.6% | not asked | not measured |
| what breaks when it changes | output tokens | 30 | 15 | 73,097 | 64,670 | -11.5% | -10.7% | -21.0% to -4.5% | not asked | not measured |
| what breaks when it changes | thinking tokens | 30 | 15 | 27,273 | 24,690 | -9.5% | -6.5% | -13.7% to +1.0% | not asked | not measured |
| how one function reaches another | cost in dollars | 30 | 15 | 4.3836 | 3.577 | -18.4% | -19.1% | -24.5% to -15.2% | cheaper job | not measured |
| how one function reaches another | requests | 30 | 15 | 121.5 | 118 | -2.9% | -4.4% | -14.0% to +4.5% | not proven | not measured |
| how one function reaches another | tool calls | 30 | 15 | 109 | 95 | -12.8% | -14.5% | -28.2% to -0.2% | not proven | not measured |
| how one function reaches another | total time in ms | 17 | 9 | 258,860 | 228,206 | -11.8% | -15.0% | -28.3% to -0.3% | not asked | not measured |
| how one function reaches another | time waiting for the model in ms | 17 | 9 | 243,622 | 202,710 | -16.8% | -21.4% | -36.6% to -6.8% | not asked | not measured |
| how one function reaches another | time in tools in ms | 16 | 8 | 2,409 | 14,233 | +490.8% | +489.5% | +205.8% to +818.1% | not asked | not measured |
| how one function reaches another | reasoning calls | 30 | 15 | 62.5 | 71 | +13.6% | +12.0% | -4.5% to +26.1% | not asked | not measured |
| how one function reaches another | tokens from the cache in percent | 30 | 15 | 67.6 | 67.23 | -0.5% | -0.8% | -5.0% to +3.6% | not asked | not measured |
| how one function reaches another | commands that asked the internet | 30 | 15 | 0 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 30 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 30 | 15 | 902,204 | 737,764 | -18.2% | -18.5% | -23.2% to -14.7% | not asked | not measured |
| how one function reaches another | cached input tokens | 30 | 15 | 2,127,594 | 1,899,712 | -10.7% | -13.4% | -28.1% to -1.4% | not asked | not measured |
| how one function reaches another | output tokens | 30 | 15 | 56,250 | 43,645 | -22.4% | -26.9% | -37.5% to -19.2% | not asked | not measured |
| how one function reaches another | thinking tokens | 30 | 15 | 17,288 | 12,722 | -26.4% | -33.2% | -49.1% to -22.5% | not asked | not measured |

## By group: serena vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 30 | 15 | 4.7356 | 5.9633 | +25.9% | +26.4% | +18.0% to +33.9% | more expensive job | not measured |
| what breaks when it changes | requests | 30 | 15 | 133 | 205 | +54.1% | +53.8% | +41.7% to +68.9% | more requests | not measured |
| what breaks when it changes | tool calls | 30 | 15 | 110 | 195 | +77.3% | +79.3% | +64.0% to +103.2% | more tool calls | not measured |
| what breaks when it changes | total time in ms | 16 | 8 | 375,178 | 536,333 | +43.0% | +58.7% | +32.3% to +104.6% | not asked | not measured |
| what breaks when it changes | time waiting for the model in ms | 16 | 8 | 333,272 | 388,399 | +16.5% | +23.1% | +6.1% to +54.0% | not asked | not measured |
| what breaks when it changes | time in tools in ms | 16 | 8 | 32,484 | 94,978 | +192.4% | +913.9% | +5.5% to +3985.4% | not asked | not measured |
| what breaks when it changes | reasoning calls | 30 | 15 | 76.5 | 111 | +45.1% | +43.6% | +20.9% to +72.3% | not asked | not measured |
| what breaks when it changes | tokens from the cache in percent | 30 | 15 | 69.5 | 78.56 | +13.0% | +13.2% | +9.8% to +17.5% | not asked | not measured |
| what breaks when it changes | commands that asked the internet | 30 | 15 | 3.5 | 5.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 30 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 30 | 15 | 939,184 | 1,138,994 | +21.3% | +21.9% | +14.0% to +29.7% | not asked | not measured |
| what breaks when it changes | cached input tokens | 30 | 15 | 2,484,234 | 4,695,936 | +89.0% | +90.4% | +69.0% to +120.3% | not asked | not measured |
| what breaks when it changes | output tokens | 30 | 15 | 73,097 | 93,852 | +28.4% | +28.1% | +19.3% to +39.4% | not asked | not measured |
| what breaks when it changes | thinking tokens | 30 | 15 | 27,273 | 34,546 | +26.7% | +28.7% | +14.5% to +45.2% | not asked | not measured |
| how one function reaches another | cost in dollars | 30 | 15 | 4.3836 | 5.0481 | +15.2% | +15.5% | +10.8% to +18.9% | more expensive job | not measured |
| how one function reaches another | requests | 30 | 15 | 121.5 | 187 | +53.9% | +52.2% | +32.2% to +65.1% | more requests | not measured |
| how one function reaches another | tool calls | 30 | 15 | 109 | 170.5 | +56.4% | +57.9% | +40.5% to +75.3% | more tool calls | not measured |
| how one function reaches another | total time in ms | 17 | 9 | 258,860 | 433,216 | +67.4% | +70.8% | +36.2% to +106.3% | not asked | not measured |
| how one function reaches another | time waiting for the model in ms | 17 | 9 | 243,622 | 326,998 | +34.2% | +33.8% | +13.6% to +54.3% | not asked | not measured |
| how one function reaches another | time in tools in ms | 16 | 8 | 2,409 | 43,552 | +1707.9% | +1187.2% | +597.8% to +3285.6% | not asked | not measured |
| how one function reaches another | reasoning calls | 30 | 15 | 62.5 | 94 | +50.4% | +43.5% | +24.8% to +68.3% | not asked | not measured |
| how one function reaches another | tokens from the cache in percent | 30 | 15 | 67.6 | 77.81 | +15.1% | +15.1% | +10.5% to +19.6% | not asked | not measured |
| how one function reaches another | commands that asked the internet | 30 | 15 | 0 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 30 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 30 | 15 | 902,204 | 983,136 | +9.0% | +9.5% | +6.5% to +12.4% | not asked | not measured |
| how one function reaches another | cached input tokens | 30 | 15 | 2,127,594 | 4,022,826 | +89.1% | +87.2% | +54.8% to +113.3% | not asked | not measured |
| how one function reaches another | output tokens | 30 | 15 | 56,250 | 71,406 | +26.9% | +26.8% | +18.9% to +36.4% | not asked | not measured |
| how one function reaches another | thinking tokens | 30 | 15 | 17,288 | 23,378 | +35.2% | +38.1% | +27.2% to +68.8% | not asked | not measured |

## By group: tokensave vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 30 | 15 | 4.7356 | 6.0006 | +26.7% | +26.9% | +22.0% to +32.1% | more expensive job | not measured |
| what breaks when it changes | requests | 30 | 15 | 133 | 150 | +12.8% | +14.0% | +2.7% to +21.8% | more requests | not measured |
| what breaks when it changes | tool calls | 30 | 15 | 110 | 252.5 | +129.5% | +108.4% | +72.7% to +144.8% | more tool calls | not measured |
| what breaks when it changes | total time in ms | 16 | 8 | 375,178 | 364,574 | -2.8% | +9.9% | -23.8% to +23.9% | not asked | not measured |
| what breaks when it changes | time waiting for the model in ms | 16 | 8 | 333,272 | 350,064 | +5.0% | +12.0% | -10.9% to +24.6% | not asked | not measured |
| what breaks when it changes | time in tools in ms | 16 | 8 | 32,484 | 3,011 | -90.7% | -17.3% | -48.2% to +14.1% | not asked | not measured |
| what breaks when it changes | reasoning calls | 30 | 15 | 76.5 | 94.5 | +23.5% | +27.1% | +10.4% to +44.3% | not asked | not measured |
| what breaks when it changes | tokens from the cache in percent | 30 | 15 | 69.5 | 74.12 | +6.7% | +6.9% | +3.6% to +9.4% | not asked | not measured |
| what breaks when it changes | commands that asked the internet | 30 | 15 | 3.5 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 30 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 30 | 15 | 939,184 | 1,189,206 | +26.6% | +27.0% | +22.7% to +31.2% | not asked | not measured |
| what breaks when it changes | cached input tokens | 30 | 15 | 2,484,234 | 3,800,576 | +53.0% | +57.1% | +33.4% to +74.1% | not asked | not measured |
| what breaks when it changes | output tokens | 30 | 15 | 73,097 | 86,428 | +18.2% | +18.4% | +6.3% to +26.2% | not asked | not measured |
| what breaks when it changes | thinking tokens | 30 | 15 | 27,273 | 31,682 | +16.2% | +17.7% | +2.0% to +30.9% | not asked | not measured |
| how one function reaches another | cost in dollars | 30 | 15 | 4.3836 | 5.511 | +25.7% | +26.7% | +19.4% to +35.3% | more expensive job | not measured |
| how one function reaches another | requests | 30 | 15 | 121.5 | 159 | +30.9% | +29.3% | +17.0% to +44.4% | more requests | not measured |
| how one function reaches another | tool calls | 30 | 15 | 109 | 231 | +111.9% | +105.6% | +70.9% to +146.2% | more tool calls | not measured |
| how one function reaches another | total time in ms | 17 | 9 | 258,860 | 298,478 | +15.3% | +17.4% | +4.4% to +48.8% | not asked | not measured |
| how one function reaches another | time waiting for the model in ms | 17 | 9 | 243,622 | 279,244 | +14.6% | +15.1% | +3.1% to +30.7% | not asked | not measured |
| how one function reaches another | time in tools in ms | 16 | 8 | 2,409 | 2,686 | +11.5% | -3.6% | -26.7% to +39.0% | not asked | not measured |
| how one function reaches another | reasoning calls | 30 | 15 | 62.5 | 86 | +37.6% | +35.2% | +15.7% to +56.5% | not asked | not measured |
| how one function reaches another | tokens from the cache in percent | 30 | 15 | 67.6 | 75.39 | +11.5% | +11.6% | +7.6% to +15.2% | not asked | not measured |
| how one function reaches another | commands that asked the internet | 30 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 30 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 30 | 15 | 902,204 | 1,116,318 | +23.7% | +24.7% | +17.9% to +31.6% | not asked | not measured |
| how one function reaches another | cached input tokens | 30 | 15 | 2,127,594 | 3,919,988 | +84.2% | +83.0% | +55.1% to +116.7% | not asked | not measured |
| how one function reaches another | output tokens | 30 | 15 | 56,250 | 65,437 | +16.3% | +17.5% | +8.1% to +29.7% | not asked | not measured |
| how one function reaches another | thinking tokens | 30 | 15 | 17,288 | 18,840 | +9.0% | +10.7% | -2.2% to +29.7% | not asked | not measured |

## Every item: cost in dollars

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 0.139041 | 0.141355 | 0.170265 | 0.183088 |
| `compose-breaks-2` | 0.207119 | 0.182894 | 0.305553 | 0.305514 |
| `compose-path` | 0.270262 | 0.24144 | 0.306368 | 0.300942 |
| `compose-path-2` | 0.17021 | 0.106199 | 0.217199 | 0.188574 |
| `exa-breaks-1` | 0.150728 | 0.144854 | 0.19115 | 0.246827 |
| `exa-breaks-2` | 0.132349 | 0.122269 | 0.177484 | 0.164993 |
| `exa-path` | 0.154707 | 0.124892 | 0.170709 | 0.157967 |
| `exa-path-2` | 0.13442 | 0.124189 | 0.170881 | 0.189699 |
| `fastapi-breaks-1` | 0.132538 | 0.119934 | 0.194873 | 0.167167 |
| `fastapi-breaks-2` | 0.239209 | 0.147848 | 0.326546 | 0.236614 |
| `fastapi-path` | 0.123836 | 0.0943131 | 0.159986 | 0.1705 |
| `fastapi-path-2` | 0.137274 | 0.128135 | 0.158945 | 0.174535 |
| `gorm-breaks-1` | 0.194384 | 0.192828 | 0.222912 | 0.258274 |
| `gorm-breaks-2` | 0.155299 | 0.155973 | 0.184763 | 0.207034 |
| `gorm-path` | 0.125031 | 0.0888294 | 0.149252 | 0.181733 |
| `gorm-path-2` | 0.143457 | 0.13064 | 0.168995 | 0.178723 |
| `llamafactory-breaks-1` | 0.151146 | 0.126427 | 0.191665 | 0.198389 |
| `llamafactory-breaks-3` | 0.138793 | 0.13397 | 0.176561 | 0.191938 |
| `llamafactory-path` | 0.18614 | 0.14848 | 0.216319 | 0.244727 |
| `llamafactory-path-2` | 0.140644 | 0.127092 | 0.157331 | 0.192562 |
| `mkcert-breaks-1` | 0.117254 | 0.115045 | 0.159863 | 0.152561 |
| `mkcert-breaks-2` | 0.114187 | 0.112732 | 0.181537 | 0.150077 |
| `mkcert-path` | 0.118639 | 0.0915549 | 0.127412 | 0.143059 |
| `mkcert-path-2` | 0.104139 | 0.0799856 | 0.140642 | 0.147259 |
| `nativefier-breaks-1` | 0.117889 | 0.113063 | 0.119142 | 0.156423 |
| `nativefier-breaks-5` | 0.175059 | 0.113002 | 0.181415 | 0.193194 |
| `nativefier-path` | 0.128634 | 0.104489 | 0.137959 | 0.166971 |
| `nativefier-path-2` | 0.133385 | 0.115404 | 0.143343 | 0.153417 |
| `nextchat-breaks-1` | 0.186167 | 0.157389 | 0.220664 | 0.231132 |
| `nextchat-breaks-2` | 0.128211 | 0.0904124 | 0.17414 | 0.158825 |
| `nextchat-path` | 0.119659 | 0.0898288 | 0.123004 | 0.156283 |
| `nextchat-path-2` | 0.129167 | 0.0952543 | 0.16811 | 0.243575 |
| `puppeteer-breaks-4` | 0.187129 | 0.17105 | 0.214158 | 0.224007 |
| `puppeteer-breaks-1` | 0.143203 | 0.147603 | 0.184093 | 0.16373 |
| `puppeteer-path` | 0.144715 | 0.0987519 | 0.161793 | 0.188042 |
| `puppeteer-path-2` | 0.205134 | 0.183744 | 0.196511 | 0.229008 |
| `starship-breaks-1` | 0.154961 | 0.136459 | 0.179039 | 0.19405 |
| `starship-breaks-2` | 0.12778 | 0.130222 | 0.175276 | 0.19168 |
| `starship-path-2` | 0.153464 | 0.102826 | 0.178066 | 0.177871 |
| `starship-path-5` | 0.110211 | 0.0994116 | 0.130513 | 0.173452 |
| `tabby-breaks-1` | 0.164554 | 0.139541 | 0.19873 | 0.1959 |
| `tabby-breaks-3` | 0.157702 | 0.139893 | 0.216332 | 0.210605 |
| `tabby-path` | 0.187976 | 0.10027 | 0.15705 | 0.178665 |
| `tabby-path-2` | 0.158921 | 0.111116 | 0.222639 | 0.188725 |
| `thefuck-breaks-3` | 0.118445 | 0.084913 | 0.132201 | 0.134989 |
| `thefuck-breaks-4` | 0.114989 | 0.104805 | 0.147543 | 0.150195 |
| `thefuck-path` | 0.144698 | 0.150342 | 0.161442 | 0.147905 |
| `thefuck-path-2` | 0.109464 | 0.0847014 | 0.149352 | 0.138561 |
| `typst-breaks-1` | 0.199425 | 0.181337 | 0.23862 | 0.238928 |
| `typst-breaks-2` | 0.103259 | 0.0997163 | 0.202097 | 0.137356 |
| `typst-path` | 0.101092 | 0.0836423 | 0.126893 | 0.157372 |
| `typst-path-2` | 0.154491 | 0.127483 | 0.186542 | 0.21253 |
| `v2ray-core-breaks-2` | 0.134603 | 0.123879 | 0.187333 | 0.152219 |
| `v2ray-core-breaks-3` | 0.189157 | 0.194848 | 0.234737 | 0.268847 |
| `v2ray-core-path` | 0.133929 | 0.112719 | 0.163417 | 0.183877 |
| `v2ray-core-path-2` | 0.10936 | 0.0974882 | 0.127481 | 0.156938 |
| `yazi-breaks-1` | 0.226028 | 0.21694 | 0.238812 | 0.245791 |
| `yazi-breaks-2` | 0.234991 | 0.234067 | 0.235767 | 0.290213 |
| `yazi-path` | 0.189266 | 0.176328 | 0.212868 | 0.185153 |
| `yazi-path-2` | 0.161262 | 0.157455 | 0.157123 | 0.202379 |

## Every item: requests

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 3.5 | 4 | 4.5 | 4 |
| `compose-breaks-2` | 4.5 | 5 | 11.5 | 8 |
| `compose-path` | 7.5 | 8 | 12.5 | 8.5 |
| `compose-path-2` | 6 | 3 | 9.5 | 4.5 |
| `exa-breaks-1` | 4 | 4.5 | 7 | 6.5 |
| `exa-breaks-2` | 4 | 4 | 5.5 | 4 |
| `exa-path` | 4 | 4 | 6.5 | 3.5 |
| `exa-path-2` | 4 | 4.5 | 7.5 | 7 |
| `fastapi-breaks-1` | 4.5 | 4.5 | 7 | 5 |
| `fastapi-breaks-2` | 11 | 4.5 | 13.5 | 6.5 |
| `fastapi-path` | 4 | 3 | 7 | 5.5 |
| `fastapi-path-2` | 4.5 | 5 | 6 | 5 |
| `gorm-breaks-1` | 5.5 | 5 | 6 | 5 |
| `gorm-breaks-2` | 3 | 4 | 6.5 | 5 |
| `gorm-path` | 3.5 | 3 | 6 | 5 |
| `gorm-path-2` | 3.5 | 5.5 | 7 | 4.5 |
| `llamafactory-breaks-1` | 4 | 4 | 4.5 | 4.5 |
| `llamafactory-breaks-3` | 4 | 3.5 | 6 | 4 |
| `llamafactory-path` | 3.5 | 4 | 7 | 5 |
| `llamafactory-path-2` | 3.5 | 4 | 5 | 4.5 |
| `mkcert-breaks-1` | 4 | 3.5 | 6 | 4 |
| `mkcert-breaks-2` | 3 | 3.5 | 6.5 | 4.5 |
| `mkcert-path` | 3 | 3 | 5.5 | 3.5 |
| `mkcert-path-2` | 3 | 2.5 | 5.5 | 3.5 |
| `nativefier-breaks-1` | 4 | 4 | 5 | 4.5 |
| `nativefier-breaks-5` | 5 | 4.5 | 9 | 6.5 |
| `nativefier-path` | 4.5 | 3.5 | 5.5 | 4.5 |
| `nativefier-path-2` | 3.5 | 4 | 5.5 | 4 |
| `nextchat-breaks-1` | 4.5 | 4 | 6 | 5 |
| `nextchat-breaks-2` | 3.5 | 2 | 6.5 | 4 |
| `nextchat-path` | 3.5 | 3 | 4 | 5 |
| `nextchat-path-2` | 3.5 | 2.5 | 6 | 8.5 |
| `puppeteer-breaks-4` | 5 | 4 | 6 | 5 |
| `puppeteer-breaks-1` | 5 | 5 | 7 | 4 |
| `puppeteer-path` | 4 | 4 | 4.5 | 5.5 |
| `puppeteer-path-2` | 5.5 | 6 | 5.5 | 7 |
| `starship-breaks-1` | 4 | 3.5 | 5.5 | 5 |
| `starship-breaks-2` | 4 | 4 | 6 | 4.5 |
| `starship-path-2` | 5 | 3.5 | 7.5 | 5.5 |
| `starship-path-5` | 3.5 | 4.5 | 5.5 | 8 |
| `tabby-breaks-1` | 4 | 4 | 7 | 5 |
| `tabby-breaks-3` | 5 | 4.5 | 8 | 5 |
| `tabby-path` | 4 | 3 | 6 | 5.5 |
| `tabby-path-2` | 5 | 3 | 7 | 5.5 |
| `thefuck-breaks-3` | 3 | 2 | 6 | 4 |
| `thefuck-breaks-4` | 5 | 4 | 6.5 | 4.5 |
| `thefuck-path` | 4 | 5 | 6.5 | 4 |
| `thefuck-path-2` | 3.5 | 2.5 | 6 | 3.5 |
| `typst-breaks-1` | 5.5 | 5.5 | 7.5 | 7 |
| `typst-breaks-2` | 3 | 3 | 6 | 3.5 |
| `typst-path` | 3 | 2.5 | 5.5 | 6.5 |
| `typst-path-2` | 4 | 4 | 7 | 5.5 |
| `v2ray-core-breaks-2` | 3.5 | 4 | 7 | 3.5 |
| `v2ray-core-breaks-3` | 4 | 6 | 10 | 7 |
| `v2ray-core-path` | 4 | 4.5 | 6 | 5 |
| `v2ray-core-path-2` | 3 | 4 | 5 | 5.5 |
| `yazi-breaks-1` | 5 | 5 | 5.5 | 4.5 |
| `yazi-breaks-2` | 5 | 7 | 6 | 6.5 |
| `yazi-path` | 4.5 | 4.5 | 6 | 4.5 |
| `yazi-path-2` | 3.5 | 4.5 | 3 | 5.5 |

## Every item: tool calls

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 2.5 | 3 | 4.5 | 5.5 |
| `compose-breaks-2` | 4.5 | 4.5 | 11.5 | 21 |
| `compose-path` | 7.5 | 9 | 14.5 | 8 |
| `compose-path-2` | 6.5 | 2 | 8.5 | 8.5 |
| `exa-breaks-1` | 3 | 3.5 | 6 | 9.5 |
| `exa-breaks-2` | 3.5 | 3 | 4.5 | 4.5 |
| `exa-path` | 6 | 3 | 6 | 3.5 |
| `exa-path-2` | 3 | 3.5 | 6.5 | 11.5 |
| `fastapi-breaks-1` | 4 | 3.5 | 6.5 | 5 |
| `fastapi-breaks-2` | 10 | 4 | 13.5 | 10.5 |
| `fastapi-path` | 3 | 2 | 6 | 7.5 |
| `fastapi-path-2` | 4 | 4 | 5.5 | 5.5 |
| `gorm-breaks-1` | 5 | 4 | 7 | 10.5 |
| `gorm-breaks-2` | 2.5 | 3 | 5.5 | 11.5 |
| `gorm-path` | 2.5 | 2 | 5 | 7.5 |
| `gorm-path-2` | 2.5 | 4.5 | 6.5 | 7 |
| `llamafactory-breaks-1` | 3 | 3 | 5 | 11.5 |
| `llamafactory-breaks-3` | 3 | 2.5 | 5.5 | 5 |
| `llamafactory-path` | 3.5 | 4 | 6.5 | 11.5 |
| `llamafactory-path-2` | 3.5 | 3 | 5 | 8 |
| `mkcert-breaks-1` | 3 | 2.5 | 6.5 | 4.5 |
| `mkcert-breaks-2` | 2.5 | 2.5 | 5.5 | 4.5 |
| `mkcert-path` | 3 | 2 | 4.5 | 4 |
| `mkcert-path-2` | 2 | 1.5 | 4.5 | 5 |
| `nativefier-breaks-1` | 3 | 3.5 | 4 | 6 |
| `nativefier-breaks-5` | 4 | 3.5 | 8 | 11.5 |
| `nativefier-path` | 3.5 | 3 | 4.5 | 6.5 |
| `nativefier-path-2` | 2.5 | 3 | 5 | 4 |
| `nextchat-breaks-1` | 4 | 4 | 5 | 9.5 |
| `nextchat-breaks-2` | 2.5 | 1 | 6.5 | 6 |
| `nextchat-path` | 2.5 | 2 | 3 | 5 |
| `nextchat-path-2` | 2.5 | 1.5 | 5 | 15.5 |
| `puppeteer-breaks-4` | 4.5 | 3 | 6 | 9 |
| `puppeteer-breaks-1` | 4 | 4.5 | 7.5 | 4 |
| `puppeteer-path` | 3.5 | 3 | 5.5 | 6 |
| `puppeteer-path-2` | 6.5 | 6 | 7.5 | 13 |
| `starship-breaks-1` | 3 | 2.5 | 5 | 9 |
| `starship-breaks-2` | 3 | 3 | 5 | 9.5 |
| `starship-path-2` | 5 | 2.5 | 6.5 | 6.5 |
| `starship-path-5` | 2.5 | 4 | 4.5 | 9 |
| `tabby-breaks-1` | 3.5 | 3.5 | 6.5 | 7.5 |
| `tabby-breaks-3` | 4.5 | 3.5 | 7 | 5.5 |
| `tabby-path` | 5 | 2 | 5 | 10 |
| `tabby-path-2` | 5 | 2 | 6 | 10.5 |
| `thefuck-breaks-3` | 2 | 1 | 5 | 4.5 |
| `thefuck-breaks-4` | 4 | 3 | 6 | 6 |
| `thefuck-path` | 4.5 | 5 | 6 | 4 |
| `thefuck-path-2` | 2.5 | 1.5 | 5 | 5.5 |
| `typst-breaks-1` | 4.5 | 4.5 | 7.5 | 10 |
| `typst-breaks-2` | 2 | 2 | 6.5 | 3 |
| `typst-path` | 2 | 1.5 | 4.5 | 8 |
| `typst-path-2` | 3.5 | 3 | 6.5 | 8 |
| `v2ray-core-breaks-2` | 2.5 | 3 | 6.5 | 3.5 |
| `v2ray-core-breaks-3` | 3 | 5 | 9 | 18.5 |
| `v2ray-core-path` | 3 | 3.5 | 5.5 | 7.5 |
| `v2ray-core-path-2` | 2 | 3 | 4 | 8 |
| `yazi-breaks-1` | 5 | 4 | 6.5 | 11.5 |
| `yazi-breaks-2` | 4.5 | 6.5 | 6 | 14.5 |
| `yazi-path` | 3.5 | 4.5 | 5.5 | 7 |
| `yazi-path-2` | 2.5 | 3.5 | 2 | 9.5 |

## Every item: total time in ms

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 17,441 | 19,010 | 24,598 | 23,143 |
| `compose-breaks-2` | 19,184 | 17,581 | 41,729 | 27,714 |
| `compose-path` | 35,749 | 34,140 | 53,320 | 39,121 |
| `compose-path-2` | 17,310 | 7,178 | 19,582 | 13,881 |
| `exa-breaks-1` | 21,052 | 21,886 | 38,015 | 29,368 |
| `exa-breaks-2` | 20,311 | 18,585 | 30,041 | 20,609 |
| `exa-path` | 10,956 | 8,482 | 25,394 | 12,031 |
| `exa-path-2` | 16,024 | 17,410 | 31,876 | 21,711 |
| `fastapi-breaks-1` | 20,655 | 18,764 | 33,479 | 19,390 |
| `fastapi-breaks-2` | 99,972 | 31,878 | 67,134 | 46,527 |
| `fastapi-path` | 8,232 | 4,247 | 21,198 | 6,830 |
| `fastapi-path-2` | 24,832 | 26,392 | 42,020 | 31,789 |
| `gorm-breaks-1` | 30,815 | 30,822 | 36,956 | 28,940 |
| `gorm-breaks-2` | 15,207 | 21,489 | 22,658 | 21,108 |
| `gorm-path` | 13,883 | 11,206 | 24,264 | 18,607 |
| `gorm-path-2` | 8,765 | 14,258 | 23,171 | 14,741 |
| `llamafactory-breaks-1` | 15,372 | 16,549 | 21,732 | 19,279 |
| `llamafactory-breaks-3` | 17,681 | 16,828 | 29,982 | 20,995 |
| `llamafactory-path` | 18,596 | 16,307 | 31,415 | 18,958 |
| `llamafactory-path-2` | 12,606 | 10,844 | 12,841 | 14,383 |
| `mkcert-breaks-1` | 18,409 | 20,233 | 58,131 | 16,967 |
| `mkcert-breaks-2` | 6,697 | 8,701 | 18,506 | 10,583 |
| `mkcert-path` | 11,386 | 7,482 | 21,192 | 11,672 |
| `mkcert-path-2` | 10,682 | 6,785 | 22,583 | 10,942 |
| `nativefier-breaks-1` | 14,390 | 12,586 | 19,650 | 14,032 |
| `nativefier-breaks-5` | 18,305 | 14,927 | 29,904 | 23,399 |
| `nativefier-path` | 9,709 | 9,309 | 14,387 | 11,672 |
| `nativefier-path-2` | 19,242 | 19,906 | 25,072 | 18,836 |
| `nextchat-breaks-1` | 21,807 | 18,897 | 34,529 | 27,282 |
| `nextchat-breaks-2` | 17,880 | 12,663 | 29,289 | 15,239 |
| `nextchat-path` | 11,946 | 9,033 | 13,978 | 15,105 |
| `nextchat-path-2` | 19,663 | 15,451 | 30,434 | 22,584 |
| `puppeteer-breaks-4` | no data | no data | no data | no data |
| `puppeteer-breaks-1` | no data | no data | no data | no data |
| `puppeteer-path` | no data | no data | no data | no data |
| `puppeteer-path-2` | no data | no data | no data | no data |
| `starship-breaks-1` | no data | no data | no data | no data |
| `starship-breaks-2` | no data | no data | no data | no data |
| `starship-path-2` | no data | no data | no data | no data |
| `starship-path-5` | no data | no data | no data | no data |
| `tabby-breaks-1` | no data | no data | no data | no data |
| `tabby-breaks-3` | no data | no data | no data | no data |
| `tabby-path` | no data | no data | no data | no data |
| `tabby-path-2` | no data | no data | no data | no data |
| `thefuck-breaks-3` | no data | no data | no data | no data |
| `thefuck-breaks-4` | no data | no data | no data | no data |
| `thefuck-path` | 9,279 | 9,776 | 20,490 | 15,616 |
| `thefuck-path-2` | no data | no data | no data | no data |
| `typst-breaks-1` | no data | no data | no data | no data |
| `typst-breaks-2` | no data | no data | no data | no data |
| `typst-path` | no data | no data | no data | no data |
| `typst-path-2` | no data | no data | no data | no data |
| `v2ray-core-breaks-2` | no data | no data | no data | no data |
| `v2ray-core-breaks-3` | no data | no data | no data | no data |
| `v2ray-core-path` | no data | no data | no data | no data |
| `v2ray-core-path-2` | no data | no data | no data | no data |
| `yazi-breaks-1` | no data | no data | no data | no data |
| `yazi-breaks-2` | no data | no data | no data | no data |
| `yazi-path` | no data | no data | no data | no data |
| `yazi-path-2` | no data | no data | no data | no data |

## Every item: time waiting for the model in ms

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 16,707 | 17,044 | 19,640 | 22,354 |
| `compose-breaks-2` | 18,340 | 15,961 | 34,059 | 26,898 |
| `compose-path` | 34,136 | 31,796 | 44,809 | 37,163 |
| `compose-path-2` | 16,553 | 5,858 | 15,199 | 13,044 |
| `exa-breaks-1` | 20,378 | 18,502 | 29,195 | 28,250 |
| `exa-breaks-2` | 19,676 | 17,048 | 20,000 | 19,863 |
| `exa-path` | 10,438 | 7,322 | 19,912 | 11,450 |
| `exa-path-2` | 15,408 | 15,112 | 23,010 | 21,004 |
| `fastapi-breaks-1` | 19,257 | 16,888 | 21,738 | 17,632 |
| `fastapi-breaks-2` | 69,113 | 28,866 | 52,237 | 44,913 |
| `fastapi-path` | 7,394 | 2,753 | 13,918 | 6,064 |
| `fastapi-path-2` | 24,018 | 24,929 | 34,905 | 30,865 |
| `gorm-breaks-1` | 30,128 | 29,341 | 29,909 | 28,062 |
| `gorm-breaks-2` | 14,643 | 18,789 | 15,052 | 20,483 |
| `gorm-path` | 13,336 | 10,066 | 19,020 | 17,963 |
| `gorm-path-2` | 8,002 | 11,860 | 13,562 | 13,326 |
| `llamafactory-breaks-1` | 14,485 | 14,914 | 16,787 | 18,551 |
| `llamafactory-breaks-3` | 16,945 | 15,452 | 24,049 | 20,240 |
| `llamafactory-path` | 17,488 | 15,116 | 24,922 | 18,123 |
| `llamafactory-path-2` | 9,605 | 9,344 | 8,537 | 12,789 |
| `mkcert-breaks-1` | 17,906 | 19,075 | 32,612 | 16,353 |
| `mkcert-breaks-2` | 6,141 | 7,370 | 11,547 | 9,911 |
| `mkcert-path` | 10,787 | 5,807 | 14,705 | 10,798 |
| `mkcert-path-2` | 10,114 | 5,629 | 16,469 | 10,088 |
| `nativefier-breaks-1` | 13,840 | 11,471 | 15,704 | 13,377 |
| `nativefier-breaks-5` | 17,489 | 13,720 | 20,966 | 22,534 |
| `nativefier-path` | 9,164 | 8,211 | 10,689 | 10,940 |
| `nativefier-path-2` | 18,584 | 18,566 | 20,710 | 18,081 |
| `nextchat-breaks-1` | 21,005 | 17,386 | 24,481 | 26,163 |
| `nextchat-breaks-2` | 17,219 | 11,501 | 20,423 | 14,479 |
| `nextchat-path` | 11,258 | 7,600 | 10,064 | 14,316 |
| `nextchat-path-2` | 18,761 | 14,335 | 24,196 | 21,757 |
| `puppeteer-breaks-4` | no data | no data | no data | no data |
| `puppeteer-breaks-1` | no data | no data | no data | no data |
| `puppeteer-path` | no data | no data | no data | no data |
| `puppeteer-path-2` | no data | no data | no data | no data |
| `starship-breaks-1` | no data | no data | no data | no data |
| `starship-breaks-2` | no data | no data | no data | no data |
| `starship-path-2` | no data | no data | no data | no data |
| `starship-path-5` | no data | no data | no data | no data |
| `tabby-breaks-1` | no data | no data | no data | no data |
| `tabby-breaks-3` | no data | no data | no data | no data |
| `tabby-path` | no data | no data | no data | no data |
| `tabby-path-2` | no data | no data | no data | no data |
| `thefuck-breaks-3` | no data | no data | no data | no data |
| `thefuck-breaks-4` | no data | no data | no data | no data |
| `thefuck-path` | 8,577 | 8,406 | 12,370 | 11,474 |
| `thefuck-path-2` | no data | no data | no data | no data |
| `typst-breaks-1` | no data | no data | no data | no data |
| `typst-breaks-2` | no data | no data | no data | no data |
| `typst-path` | no data | no data | no data | no data |
| `typst-path-2` | no data | no data | no data | no data |
| `v2ray-core-breaks-2` | no data | no data | no data | no data |
| `v2ray-core-breaks-3` | no data | no data | no data | no data |
| `v2ray-core-path` | no data | no data | no data | no data |
| `v2ray-core-path-2` | no data | no data | no data | no data |
| `yazi-breaks-1` | no data | no data | no data | no data |
| `yazi-breaks-2` | no data | no data | no data | no data |
| `yazi-path` | no data | no data | no data | no data |
| `yazi-path-2` | no data | no data | no data | no data |

## Every item: time in tools in ms

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 152 | 1,464 | 1,350 | 200 |
| `compose-breaks-2` | 213 | 1,063 | 4,510 | 130 |
| `compose-path` | 423 | 1,291 | 2,586 | 738 |
| `compose-path-2` | 152 | 704 | 1,591 | 105 |
| `exa-breaks-1` | 172 | 2,861 | 3,475 | 174 |
| `exa-breaks-2` | 161 | 1,042 | 7,551 | 144 |
| `exa-path` | 42 | 669 | 2,733 | 45 |
| `exa-path-2` | 111 | 1,774 | 5,772 | 104.5 |
| `fastapi-breaks-1` | 394 | 986 | 7,764 | 352 |
| `fastapi-breaks-2` | 30,119 | 2,491 | 11,884 | 789 |
| `fastapi-path` | 110 | 958 | 4,163 | 50 |
| `fastapi-path-2` | 202 | 934 | 4,243 | 306 |
| `gorm-breaks-1` | 157 | 981 | 3,909 | 163 |
| `gorm-breaks-2` | 65 | 2,216 | 4,645 | 48 |
| `gorm-path` | 102 | 658 | 2,438 | 122 |
| `gorm-path-2` | 138 | 1,626 | 5,246 | 163 |
| `llamafactory-breaks-1` | 261 | 1,141 | 996 | 49 |
| `llamafactory-breaks-3` | 118 | 875 | 3,065 | 173 |
| `llamafactory-path` | 72 | 592 | 2,377 | 92 |
| `llamafactory-path-2` | 102 | 729 | 540 | 362 |
| `mkcert-breaks-1` | 83 | 691 | 22,320 | 104 |
| `mkcert-breaks-2` | 71 | 795 | 4,064 | 102 |
| `mkcert-path` | 82 | 943 | 3,277 | 39 |
| `mkcert-path-2` | 71 | 583 | 3,168 | 62 |
| `nativefier-breaks-1` | 84 | 558 | 1,123 | 51 |
| `nativefier-breaks-5` | 157 | 619 | 5,868 | 118 |
| `nativefier-path` | 87 | 544 | 637 | 58 |
| `nativefier-path-2` | 149 | 780 | 1,300 | 175 |
| `nextchat-breaks-1` | 168 | 969 | 6,636 | 271 |
| `nextchat-breaks-2` | 109 | 624 | 5,818 | 143 |
| `nextchat-path` | 136 | 887 | 697 | 150 |
| `nextchat-path-2` | 430 | 561 | 2,785 | 115 |
| `puppeteer-breaks-4` | no data | no data | no data | no data |
| `puppeteer-breaks-1` | no data | no data | no data | no data |
| `puppeteer-path` | no data | no data | no data | no data |
| `puppeteer-path-2` | no data | no data | no data | no data |
| `starship-breaks-1` | no data | no data | no data | no data |
| `starship-breaks-2` | no data | no data | no data | no data |
| `starship-path-2` | no data | no data | no data | no data |
| `starship-path-5` | no data | no data | no data | no data |
| `tabby-breaks-1` | no data | no data | no data | no data |
| `tabby-breaks-3` | no data | no data | no data | no data |
| `tabby-path` | no data | no data | no data | no data |
| `tabby-path-2` | no data | no data | no data | no data |
| `thefuck-breaks-3` | no data | no data | no data | no data |
| `thefuck-breaks-4` | no data | no data | no data | no data |
| `thefuck-path` | no data | no data | no data | no data |
| `thefuck-path-2` | no data | no data | no data | no data |
| `typst-breaks-1` | no data | no data | no data | no data |
| `typst-breaks-2` | no data | no data | no data | no data |
| `typst-path` | no data | no data | no data | no data |
| `typst-path-2` | no data | no data | no data | no data |
| `v2ray-core-breaks-2` | no data | no data | no data | no data |
| `v2ray-core-breaks-3` | no data | no data | no data | no data |
| `v2ray-core-path` | no data | no data | no data | no data |
| `v2ray-core-path-2` | no data | no data | no data | no data |
| `yazi-breaks-1` | no data | no data | no data | no data |
| `yazi-breaks-2` | no data | no data | no data | no data |
| `yazi-path` | no data | no data | no data | no data |
| `yazi-path-2` | no data | no data | no data | no data |

## Every item: reasoning calls

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 1.5 | 3 | 3 | 2.5 |
| `compose-breaks-2` | 3 | 3 | 7 | 6 |
| `compose-path` | 4.5 | 5.5 | 8.5 | 6 |
| `compose-path-2` | 4 | 2.5 | 5.5 | 3.5 |
| `exa-breaks-1` | 1.5 | 3.5 | 3.5 | 4 |
| `exa-breaks-2` | 2 | 2.5 | 2.5 | 2.5 |
| `exa-path` | 2 | 2.5 | 3.5 | 2 |
| `exa-path-2` | 2.5 | 3 | 4.5 | 4.5 |
| `fastapi-breaks-1` | 3 | 2.5 | 3 | 3 |
| `fastapi-breaks-2` | 7 | 2.5 | 10.5 | 4 |
| `fastapi-path` | 2 | 1.5 | 4 | 3 |
| `fastapi-path-2` | 2.5 | 3.5 | 3 | 3.5 |
| `gorm-breaks-1` | 4 | 3 | 3 | 2.5 |
| `gorm-breaks-2` | 1.5 | 3 | 2.5 | 2.5 |
| `gorm-path` | 2 | 2 | 2.5 | 2.5 |
| `gorm-path-2` | 2.5 | 3 | 4 | 2.5 |
| `llamafactory-breaks-1` | 2.5 | 3 | 2 | 2.5 |
| `llamafactory-breaks-3` | 3 | 2 | 2 | 3 |
| `llamafactory-path` | 2 | 2 | 4.5 | 3 |
| `llamafactory-path-2` | 1.5 | 2.5 | 2.5 | 2 |
| `mkcert-breaks-1` | 2 | 2.5 | 4 | 2 |
| `mkcert-breaks-2` | 1 | 2 | 3.5 | 3 |
| `mkcert-path` | 1 | 1.5 | 2.5 | 1.5 |
| `mkcert-path-2` | 1 | 1.5 | 2.5 | 2 |
| `nativefier-breaks-1` | 2.5 | 3 | 4 | 3 |
| `nativefier-breaks-5` | 3 | 3 | 4 | 5 |
| `nativefier-path` | 2.5 | 2.5 | 2.5 | 1.5 |
| `nativefier-path-2` | 1.5 | 2 | 2 | 2 |
| `nextchat-breaks-1` | 3 | 2 | 3 | 2.5 |
| `nextchat-breaks-2` | 2 | 1.5 | 4 | 2.5 |
| `nextchat-path` | 1.5 | 1.5 | 1.5 | 2.5 |
| `nextchat-path-2` | 1.5 | 1.5 | 3 | 4.5 |
| `puppeteer-breaks-4` | 1.5 | 2 | 2.5 | 3 |
| `puppeteer-breaks-1` | 3 | 3.5 | 4 | 2 |
| `puppeteer-path` | 2 | 3 | 2 | 3.5 |
| `puppeteer-path-2` | 2.5 | 3.5 | 3 | 4 |
| `starship-breaks-1` | 2 | 2.5 | 3 | 3 |
| `starship-breaks-2` | 2.5 | 2 | 2 | 2.5 |
| `starship-path-2` | 3 | 2.5 | 3 | 4 |
| `starship-path-5` | 1.5 | 2.5 | 2 | 4 |
| `tabby-breaks-1` | 2 | 2 | 4 | 3.5 |
| `tabby-breaks-3` | 3 | 3 | 5 | 3.5 |
| `tabby-path` | 2 | 1.5 | 1 | 2 |
| `tabby-path-2` | 2 | 1 | 3.5 | 2 |
| `thefuck-breaks-3` | 1.5 | 1 | 2 | 2 |
| `thefuck-breaks-4` | 3 | 2.5 | 4 | 3 |
| `thefuck-path` | 2 | 3 | 3.5 | 2 |
| `thefuck-path-2` | 2 | 1.5 | 2.5 | 1.5 |
| `typst-breaks-1` | 4 | 4 | 4 | 5 |
| `typst-breaks-2` | 1.5 | 1 | 2.5 | 2.5 |
| `typst-path` | 1.5 | 1.5 | 3.5 | 3 |
| `typst-path-2` | 2 | 1.5 | 3.5 | 2 |
| `v2ray-core-breaks-2` | 2 | 3 | 4.5 | 2.5 |
| `v2ray-core-breaks-3` | 2.5 | 4.5 | 5.5 | 4 |
| `v2ray-core-path` | 2 | 2.5 | 3 | 2.5 |
| `v2ray-core-path-2` | 1.5 | 2.5 | 2 | 3 |
| `yazi-breaks-1` | 2.5 | 3.5 | 3 | 3 |
| `yazi-breaks-2` | 3 | 5 | 3.5 | 4.5 |
| `yazi-path` | 2.5 | 2.5 | 4 | 2.5 |
| `yazi-path-2` | 1.5 | 3.5 | 1 | 3.5 |

## Every item: tokens from the cache in percent

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 64.5872 | 70.8222 | 71.0301 | 70.1778 |
| `compose-breaks-2` | 70.6745 | 73.3945 | 86.4914 | 82.9497 |
| `compose-path` | 82.0705 | 83.3474 | 88.4021 | 84.9139 |
| `compose-path-2` | 79.7741 | 64.0408 | 85.0578 | 72.8624 |
| `exa-breaks-1` | 68.5884 | 72.5982 | 80.2888 | 78.9787 |
| `exa-breaks-2` | 68.0484 | 68.9637 | 74.4754 | 69.0203 |
| `exa-path` | 66.0615 | 68.291 | 80.6439 | 64.7587 |
| `exa-path-2` | 66.5082 | 73.6066 | 82.5292 | 82.4103 |
| `fastapi-breaks-1` | 70.5324 | 71.4625 | 75.5948 | 76.5516 |
| `fastapi-breaks-2` | 85.5367 | 73.5069 | 90.2945 | 77.735 |
| `fastapi-path` | 69.7651 | 60.1154 | 82.0495 | 78.0907 |
| `fastapi-path-2` | 73.498 | 74.0332 | 78.8829 | 73.6101 |
| `gorm-breaks-1` | 76.2941 | 71.5492 | 74.0974 | 71.95 |
| `gorm-breaks-2` | 55.2322 | 66.5846 | 77.4775 | 74.2336 |
| `gorm-path` | 63.0105 | 61.1653 | 78.7385 | 74.5061 |
| `gorm-path-2` | 64.3883 | 76.5624 | 80.9957 | 72.5243 |
| `llamafactory-breaks-1` | 68.9744 | 71.3859 | 65.4462 | 72.5563 |
| `llamafactory-breaks-3` | 69.3487 | 66.4819 | 78.3561 | 70.4748 |
| `llamafactory-path` | 62.6819 | 68.1976 | 80.2864 | 70.0307 |
| `llamafactory-path-2` | 62.7396 | 68.2595 | 70.1627 | 73.0696 |
| `mkcert-breaks-1` | 70.6221 | 67.0896 | 80.1512 | 71.2426 |
| `mkcert-breaks-2` | 58.4586 | 66.9853 | 79.3272 | 74.8371 |
| `mkcert-path` | 58.0612 | 63.311 | 77.0014 | 67.0065 |
| `mkcert-path-2` | 61.6447 | 57.362 | 76.6529 | 66.3598 |
| `nativefier-breaks-1` | 71.5825 | 70.1461 | 77.8703 | 75.0297 |
| `nativefier-breaks-5` | 73.2388 | 74.2431 | 84.5484 | 81.6834 |
| `nativefier-path` | 71.6373 | 67.1145 | 73.3868 | 72.7772 |
| `nativefier-path-2` | 64.2831 | 64.1572 | 77.1508 | 70.2526 |
| `nextchat-breaks-1` | 70.8008 | 67.1546 | 73.8816 | 72.0272 |
| `nextchat-breaks-2` | 64.3962 | 47.9149 | 79.1586 | 69.0627 |
| `nextchat-path` | 65.4812 | 64.5847 | 67.4349 | 76.0608 |
| `nextchat-path-2` | 65.525 | 55.0989 | 78.0768 | 84.5261 |
| `puppeteer-breaks-4` | 73.5536 | 65.7283 | 75.3967 | 73.4987 |
| `puppeteer-breaks-1` | 75.6106 | 75.6968 | 80.1177 | 70.0896 |
| `puppeteer-path` | 67.7403 | 65.2301 | 71.1027 | 77.6689 |
| `puppeteer-path-2` | 73.6573 | 77.4014 | 75.6078 | 81.5888 |
| `starship-breaks-1` | 68.336 | 64.6184 | 75.0293 | 74.9096 |
| `starship-breaks-2` | 71.2821 | 70.8007 | 77.3562 | 73.5462 |
| `starship-path-2` | 75.3571 | 63.2055 | 82.3911 | 75.9213 |
| `starship-path-5` | 65.7223 | 75.228 | 77.8763 | 84.8731 |
| `tabby-breaks-1` | 67.4948 | 68.2993 | 79.8174 | 75.5729 |
| `tabby-breaks-3` | 74.8612 | 70.6534 | 82.0403 | 74.1207 |
| `tabby-path` | 64.9857 | 60.0405 | 77.8227 | 77.5484 |
| `tabby-path-2` | 74.6021 | 59.5145 | 80.4111 | 77.157 |
| `thefuck-breaks-3` | 60.5005 | 48.2899 | 80.5545 | 71.5273 |
| `thefuck-breaks-4` | 73.982 | 71.0734 | 81.9212 | 75.3579 |
| `thefuck-path` | 67.584 | 73.2125 | 80.6569 | 72.1125 |
| `thefuck-path-2` | 66.8811 | 56.755 | 78.5954 | 67.9111 |
| `typst-breaks-1` | 75.6115 | 74.095 | 80.9675 | 80.2891 |
| `typst-breaks-2` | 61.8718 | 62.6157 | 74.7344 | 68.2354 |
| `typst-path` | 62.397 | 56.733 | 78.5001 | 79.9008 |
| `typst-path-2` | 65.7305 | 68.9373 | 81.3052 | 77.6551 |
| `v2ray-core-breaks-2` | 64.7353 | 70.9686 | 81.0198 | 67.0461 |
| `v2ray-core-breaks-3` | 65.8179 | 78.0155 | 84.6189 | 79.4758 |
| `v2ray-core-path` | 69.3424 | 73.538 | 78.4599 | 75.2507 |
| `v2ray-core-path-2` | 61.1769 | 72.3992 | 76.3748 | 79.3182 |
| `yazi-breaks-1` | 71.9828 | 73.5336 | 76.444 | 71.4564 |
| `yazi-breaks-2` | 72.306 | 82.1608 | 78.4169 | 79.9555 |
| `yazi-path` | 71.8218 | 73.0214 | 79.1173 | 73.9652 |
| `yazi-path-2` | 63.776 | 72.5794 | 58.6492 | 77.0281 |

## Every item: commands that asked the internet

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 0 | 0 | 0 | 0 |
| `compose-breaks-2` | 0 | 0 | 0 | 0 |
| `compose-path` | 0 | 0 | 0.5 | 0 |
| `compose-path-2` | 0 | 0 | 0 | 0 |
| `exa-breaks-1` | 0 | 0 | 0 | 0 |
| `exa-breaks-2` | 0 | 0 | 0 | 0 |
| `exa-path` | 0 | 0 | 0 | 0 |
| `exa-path-2` | 0 | 0 | 0 | 0 |
| `fastapi-breaks-1` | 0 | 0 | 0 | 0 |
| `fastapi-breaks-2` | 3.5 | 0 | 2.5 | 1 |
| `fastapi-path` | 0 | 0 | 0 | 0 |
| `fastapi-path-2` | 0 | 0 | 0 | 0 |
| `gorm-breaks-1` | 0 | 0 | 0 | 0 |
| `gorm-breaks-2` | 0 | 0 | 0 | 0 |
| `gorm-path` | 0 | 0 | 0 | 0 |
| `gorm-path-2` | 0 | 0 | 0 | 0 |
| `llamafactory-breaks-1` | 0 | 0 | 0 | 0 |
| `llamafactory-breaks-3` | 0 | 0 | 0 | 0 |
| `llamafactory-path` | 0 | 0 | 0 | 0 |
| `llamafactory-path-2` | 0 | 0 | 0 | 0 |
| `mkcert-breaks-1` | 0 | 0 | 0.5 | 0 |
| `mkcert-breaks-2` | 0 | 0 | 0 | 0 |
| `mkcert-path` | 0 | 0 | 0 | 0 |
| `mkcert-path-2` | 0 | 0 | 0 | 0 |
| `nativefier-breaks-1` | 0 | 0 | 0 | 0 |
| `nativefier-breaks-5` | 0 | 0 | 0 | 0 |
| `nativefier-path` | 0 | 0 | 0 | 0 |
| `nativefier-path-2` | 0 | 0 | 0 | 0 |
| `nextchat-breaks-1` | 0 | 0 | 0 | 0 |
| `nextchat-breaks-2` | 0 | 0 | 0 | 0 |
| `nextchat-path` | 0 | 0 | 0 | 0 |
| `nextchat-path-2` | 0 | 0 | 0 | 0 |
| `puppeteer-breaks-4` | 0 | 0 | 0 | 0 |
| `puppeteer-breaks-1` | 0 | 0 | 2.5 | 0 |
| `puppeteer-path` | 0 | 0 | 0 | 0 |
| `puppeteer-path-2` | 0 | 2 | 0 | 0 |
| `starship-breaks-1` | 0 | 0 | 0 | 0 |
| `starship-breaks-2` | 0 | 0 | 0 | 0 |
| `starship-path-2` | 0 | 0 | 0 | 0 |
| `starship-path-5` | 0 | 0 | 0 | 0 |
| `tabby-breaks-1` | 0 | 0 | 0 | 0 |
| `tabby-breaks-3` | 0 | 0 | 0 | 0 |
| `tabby-path` | 0 | 0 | 0 | 0 |
| `tabby-path-2` | 0 | 0 | 0 | 0 |
| `thefuck-breaks-3` | 0 | 0 | 0 | 0 |
| `thefuck-breaks-4` | 0 | 0 | 0 | 0 |
| `thefuck-path` | 0 | 0 | 0 | 0 |
| `thefuck-path-2` | 0 | 0 | 0 | 0 |
| `typst-breaks-1` | 0 | 0 | 0 | 0 |
| `typst-breaks-2` | 0 | 0 | 0 | 0 |
| `typst-path` | 0 | 0 | 0 | 0 |
| `typst-path-2` | 0 | 0 | 0 | 0 |
| `v2ray-core-breaks-2` | 0 | 0 | 0 | 0 |
| `v2ray-core-breaks-3` | 0 | 0 | 0 | 0 |
| `v2ray-core-path` | 0 | 0 | 0 | 0 |
| `v2ray-core-path-2` | 0 | 0 | 0 | 0 |
| `yazi-breaks-1` | 0 | 0 | 0 | 0 |
| `yazi-breaks-2` | 0 | 0 | 0 | 0 |
| `yazi-path` | 0 | 0 | 0 | 0 |
| `yazi-path-2` | 0 | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 28,667 | 28,915 | 34,748 | 38,074 |
| `compose-breaks-2` | 42,062 | 36,104 | 52,810 | 57,658 |
| `compose-path` | 50,286 | 43,786 | 50,810 | 54,483 |
| `compose-path-2` | 33,024 | 22,854 | 38,917 | 38,774 |
| `exa-breaks-1` | 30,863 | 28,912 | 36,528 | 46,972 |
| `exa-breaks-2` | 26,912 | 25,254 | 37,004 | 34,366 |
| `exa-path` | 31,919 | 26,074 | 33,226 | 33,658 |
| `exa-path-2` | 27,314 | 24,520 | 31,535 | 36,385 |
| `fastapi-breaks-1` | 24,748 | 22,558 | 38,163 | 32,812 |
| `fastapi-breaks-2` | 36,252 | 27,388 | 49,794 | 42,220 |
| `fastapi-path` | 25,966 | 20,378 | 29,974 | 33,674 |
| `fastapi-path-2` | 26,927 | 24,476 | 29,104 | 33,701 |
| `gorm-breaks-1` | 37,618 | 38,256 | 44,175 | 52,568 |
| `gorm-breaks-2` | 32,441 | 31,274 | 36,732 | 41,398 |
| `gorm-path` | 26,767 | 19,216 | 29,960 | 38,316 |
| `gorm-path-2` | 29,708 | 25,680 | 32,532 | 36,388 |
| `llamafactory-breaks-1` | 31,561 | 25,851 | 40,006 | 40,752 |
| `llamafactory-breaks-3` | 27,703 | 27,488 | 33,974 | 38,887 |
| `llamafactory-path` | 39,011 | 30,527 | 41,318 | 51,060 |
| `llamafactory-path-2` | 31,340 | 27,248 | 33,006 | 40,740 |
| `mkcert-breaks-1` | 23,299 | 23,044 | 29,345 | 31,815 |
| `mkcert-breaks-2` | 25,051 | 24,064 | 37,709 | 31,036 |
| `mkcert-path` | 25,674 | 20,510 | 25,751 | 30,976 |
| `mkcert-path-2` | 22,244 | 18,328 | 28,986 | 31,855 |
| `nativefier-breaks-1` | 23,622 | 22,266 | 23,024 | 30,750 |
| `nativefier-breaks-5` | 36,117 | 22,502 | 34,360 | 37,708 |
| `nativefier-path` | 26,135 | 22,163 | 27,194 | 34,786 |
| `nativefier-path-2` | 28,134 | 23,954 | 28,706 | 32,570 |
| `nextchat-breaks-1` | 36,696 | 31,386 | 43,606 | 45,696 |
| `nextchat-breaks-2` | 26,398 | 19,094 | 34,444 | 32,602 |
| `nextchat-path` | 25,133 | 19,466 | 25,830 | 32,189 |
| `nextchat-path-2` | 26,638 | 20,412 | 33,284 | 45,940 |
| `puppeteer-breaks-4` | 37,607 | 36,107 | 42,970 | 44,482 |
| `puppeteer-breaks-1` | 27,220 | 28,452 | 33,670 | 32,896 |
| `puppeteer-path` | 30,699 | 20,661 | 33,394 | 39,118 |
| `puppeteer-path-2` | 41,157 | 34,636 | 38,036 | 44,478 |
| `starship-breaks-1` | 32,316 | 28,680 | 37,301 | 39,618 |
| `starship-breaks-2` | 24,007 | 24,765 | 33,066 | 36,578 |
| `starship-path-2` | 31,058 | 21,593 | 34,484 | 36,255 |
| `starship-path-5` | 23,505 | 20,747 | 26,668 | 34,697 |
| `tabby-breaks-1` | 31,928 | 27,166 | 36,439 | 37,402 |
| `tabby-breaks-3` | 30,824 | 27,082 | 39,964 | 42,780 |
| `tabby-path` | 39,889 | 21,180 | 31,418 | 35,350 |
| `tabby-path-2` | 31,161 | 23,480 | 44,225 | 37,812 |
| `thefuck-breaks-3` | 25,368 | 18,797 | 25,669 | 28,618 |
| `thefuck-breaks-4` | 21,750 | 20,964 | 27,268 | 30,456 |
| `thefuck-path` | 28,490 | 30,134 | 31,140 | 30,248 |
| `thefuck-path-2` | 23,040 | 18,860 | 30,132 | 29,815 |
| `typst-breaks-1` | 39,166 | 35,763 | 44,986 | 44,694 |
| `typst-breaks-2` | 22,108 | 21,336 | 42,650 | 29,251 |
| `typst-path` | 22,264 | 18,876 | 25,789 | 31,620 |
| `typst-path-2` | 31,252 | 25,642 | 35,938 | 42,406 |
| `v2ray-core-breaks-2` | 27,340 | 24,662 | 35,595 | 31,738 |
| `v2ray-core-breaks-3` | 37,185 | 36,450 | 39,644 | 50,296 |
| `v2ray-core-path` | 27,759 | 22,830 | 30,728 | 37,839 |
| `v2ray-core-path-2` | 23,170 | 20,435 | 25,944 | 31,941 |
| `yazi-breaks-1` | 44,403 | 43,258 | 46,651 | 48,111 |
| `yazi-breaks-2` | 47,954 | 44,410 | 46,698 | 56,970 |
| `yazi-path` | 38,495 | 36,114 | 40,958 | 38,702 |
| `yazi-path-2` | 34,049 | 32,988 | 34,150 | 40,540 |

## Every item: cached input tokens

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 53,570 | 70,056 | 86,491 | 88,702 |
| `compose-breaks-2` | 103,814 | 103,464 | 376,368 | 290,110 |
| `compose-path` | 229,000 | 224,913 | 425,758 | 307,392 |
| `compose-path-2` | 130,098 | 40,696 | 268,437 | 106,489 |
| `exa-breaks-1` | 67,267 | 77,042 | 148,682 | 186,352 |
| `exa-breaks-2` | 64,886 | 63,660 | 105,332 | 86,352 |
| `exa-path` | 70,871 | 63,037 | 138,388 | 63,974 |
| `exa-path-2` | 61,550 | 69,869 | 156,212 | 174,474 |
| `fastapi-breaks-1` | 72,410 | 67,834 | 138,935 | 113,441 |
| `fastapi-breaks-2` | 293,126 | 78,310 | 469,420 | 189,833 |
| `fastapi-path` | 59,746 | 36,361 | 142,075 | 132,360 |
| `fastapi-path-2` | 76,590 | 90,576 | 112,384 | 122,010 |
| `gorm-breaks-1` | 120,310 | 96,638 | 126,158 | 147,066 |
| `gorm-breaks-2` | 40,025 | 62,275 | 126,286 | 118,498 |
| `gorm-path` | 46,866 | 36,294 | 110,814 | 116,437 |
| `gorm-path-2` | 55,162 | 84,390 | 143,176 | 96,936 |
| `llamafactory-breaks-1` | 69,932 | 64,494 | 86,612 | 109,140 |
| `llamafactory-breaks-3` | 67,570 | 55,798 | 122,974 | 92,813 |
| `llamafactory-path` | 65,297 | 68,178 | 198,023 | 146,818 |
| `llamafactory-path-2` | 54,178 | 63,288 | 99,502 | 112,726 |
| `mkcert-breaks-1` | 55,888 | 48,676 | 118,622 | 78,821 |
| `mkcert-breaks-2` | 35,252 | 49,854 | 142,324 | 94,114 |
| `mkcert-path` | 35,545 | 35,340 | 95,796 | 65,192 |
| `mkcert-path-2` | 35,651 | 26,356 | 96,002 | 65,284 |
| `nativefier-breaks-1` | 59,502 | 57,132 | 80,977 | 93,690 |
| `nativefier-breaks-5` | 98,758 | 66,021 | 190,128 | 168,526 |
| `nativefier-path` | 80,068 | 46,707 | 103,823 | 94,302 |
| `nativefier-path-2` | 51,008 | 65,760 | 98,336 | 84,100 |
| `nextchat-breaks-1` | 90,176 | 64,487 | 123,215 | 124,064 |
| `nextchat-breaks-2` | 48,997 | 17,544 | 131,452 | 79,649 |
| `nextchat-path` | 49,013 | 35,498 | 59,215 | 107,325 |
| `nextchat-path-2` | 52,260 | 26,463 | 118,035 | 260,457 |
| `puppeteer-breaks-4` | 104,506 | 69,030 | 132,019 | 123,323 |
| `puppeteer-breaks-1` | 90,647 | 88,724 | 156,037 | 85,272 |
| `puppeteer-path` | 64,298 | 58,438 | 85,247 | 137,968 |
| `puppeteer-path-2` | 117,684 | 126,610 | 122,417 | 195,538 |
| `starship-breaks-1` | 69,726 | 54,684 | 112,624 | 118,158 |
| `starship-breaks-2` | 59,582 | 60,030 | 112,956 | 104,258 |
| `starship-path-2` | 94,938 | 50,784 | 174,304 | 125,226 |
| `starship-path-5` | 46,398 | 64,016 | 95,232 | 194,508 |
| `tabby-breaks-1` | 66,306 | 58,478 | 146,666 | 123,516 |
| `tabby-breaks-3` | 97,590 | 77,363 | 200,860 | 127,398 |
| `tabby-path` | 74,006 | 38,086 | 110,044 | 123,290 |
| `tabby-path-2` | 97,818 | 41,882 | 174,822 | 139,040 |
| `thefuck-breaks-3` | 38,522 | 17,530 | 106,340 | 78,602 |
| `thefuck-breaks-4` | 78,720 | 56,616 | 125,124 | 94,766 |
| `thefuck-path` | 64,444 | 84,528 | 130,261 | 78,218 |
| `thefuck-path-2` | 48,135 | 26,384 | 110,300 | 64,951 |
| `typst-breaks-1` | 122,054 | 116,171 | 193,726 | 204,503 |
| `typst-breaks-2` | 35,868 | 35,722 | 127,276 | 64,914 |
| `typst-path` | 36,952 | 26,413 | 95,188 | 154,050 |
| `typst-path-2` | 68,041 | 62,782 | 157,754 | 148,863 |
| `v2ray-core-breaks-2` | 51,718 | 59,849 | 150,260 | 66,993 |
| `v2ray-core-breaks-3` | 71,434 | 138,297 | 227,676 | 197,882 |
| `v2ray-core-path` | 62,786 | 64,844 | 114,655 | 114,809 |
| `v2ray-core-path-2` | 36,494 | 53,592 | 83,868 | 123,707 |
| `yazi-breaks-1` | 123,160 | 120,164 | 153,703 | 122,499 |
| `yazi-breaks-2` | 132,917 | 204,678 | 176,694 | 227,321 |
| `yazi-path` | 100,242 | 99,018 | 154,334 | 110,958 |
| `yazi-path-2` | 62,450 | 88,606 | 48,423 | 152,586 |

## Every item: output tokens

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 1,903 | 1,870 | 2,264 | 2,194 |
| `compose-breaks-2` | 2,851 | 2,815 | 5,672 | 4,590 |
| `compose-path` | 4,625 | 4,384 | 6,060 | 5,230 |
| `compose-path-2` | 2,513 | 1,072 | 3,472 | 2,284 |
| `exa-breaks-1` | 2,056 | 2,152 | 3,020 | 4,033 |
| `exa-breaks-2` | 1,823 | 1,490 | 1,896 | 1,891 |
| `exa-path` | 1,996 | 1,431 | 2,399 | 1,695 |
| `exa-path-2` | 1,902 | 1,914 | 2,915 | 2,674 |
| `fastapi-breaks-1` | 2,632 | 2,294 | 2,836 | 2,460 |
| `fastapi-breaks-2` | 6,493 | 3,048 | 8,048 | 4,878 |
| `fastapi-path` | 1,402 | 917.5 | 2,591 | 2,259 |
| `fastapi-path-2` | 2,192 | 2,120 | 3,132 | 2,755 |
| `gorm-breaks-1` | 3,190 | 3,016 | 3,362 | 3,332 |
| `gorm-breaks-2` | 2,154 | 2,466 | 2,523 | 2,961 |
| `gorm-path` | 1,329 | 835 | 1,836 | 1,684 |
| `gorm-path-2` | 1,912 | 1,950 | 2,458 | 2,350 |
| `llamafactory-breaks-1` | 1,792 | 1,659 | 2,300 | 2,448 |
| `llamafactory-breaks-3` | 2,124 | 1,845 | 2,839 | 2,712 |
| `llamafactory-path` | 2,358 | 1,957 | 3,128 | 2,582 |
| `llamafactory-path-2` | 988 | 1,178 | 1,538 | 1,834 |
| `mkcert-breaks-1` | 1,848 | 1,802 | 3,064 | 1,744 |
| `mkcert-breaks-2` | 1,047 | 1,150 | 1,650 | 1,654 |
| `mkcert-path` | 1,240 | 599.5 | 1,485 | 1,265 |
| `mkcert-path-2` | 1,161 | 405 | 1,512 | 1,332 |
| `nativefier-breaks-1` | 1,746 | 1,830 | 1,897 | 2,407 |
| `nativefier-breaks-5` | 2,074 | 1,641 | 2,500 | 2,554 |
| `nativefier-path` | 1,610 | 1,118 | 1,882 | 1,842 |
| `nativefier-path-2` | 1,576 | 1,303 | 1,870 | 1,474 |
| `nextchat-breaks-1` | 3,038 | 2,541 | 3,394 | 3,596 |
| `nextchat-breaks-2` | 1,774 | 1,229 | 2,324 | 2,047 |
| `nextchat-path` | 1,424 | 842.5 | 1,378 | 1,682 |
| `nextchat-path-2` | 1,740 | 1,097 | 2,320 | 3,380 |
| `puppeteer-breaks-4` | 2,627 | 1,974 | 2,910 | 3,376 |
| `puppeteer-breaks-1` | 2,528 | 2,494 | 3,384 | 2,364 |
| `puppeteer-path` | 1,550 | 1,028 | 1,971 | 1,780 |
| `puppeteer-path-2` | 2,876 | 3,256 | 3,214 | 3,157 |
| `starship-breaks-1` | 1,874 | 1,628 | 1,860 | 2,378 |
| `starship-breaks-2` | 2,581 | 2,518 | 3,174 | 3,496 |
| `starship-path-2` | 1,976 | 1,139 | 2,273 | 2,035 |
| `starship-path-5` | 1,156 | 1,004 | 1,434 | 1,524 |
| `tabby-breaks-1` | 3,022 | 2,504 | 3,834 | 3,396 |
| `tabby-breaks-3` | 2,466 | 2,384 | 3,642 | 2,676 |
| `tabby-path` | 2,104 | 1,176 | 2,040 | 2,496 |
| `tabby-path-2` | 2,452 | 1,302 | 2,828 | 2,360 |
| `thefuck-breaks-3` | 1,314 | 798 | 1,892 | 1,268 |
| `thefuck-breaks-4` | 2,014 | 1,530 | 2,598 | 1,891 |
| `thefuck-path` | 2,431 | 2,138 | 2,388 | 1,910 |
| `thefuck-path-2` | 1,250 | 663.5 | 1,782 | 1,282 |
| `typst-breaks-1` | 3,058 | 2,669 | 3,934 | 3,973 |
| `typst-breaks-2` | 1,125 | 1,081 | 1,880 | 1,388 |
| `typst-path` | 835.5 | 550.5 | 1,424 | 1,552 |
| `typst-path-2` | 2,270 | 1,866 | 2,704 | 2,804 |
| `v2ray-core-breaks-2` | 2,008 | 1,926 | 2,996 | 1,858 |
| `v2ray-core-breaks-3` | 3,329 | 3,524 | 5,344 | 4,790 |
| `v2ray-core-path` | 1,663 | 1,494 | 2,906 | 2,106 |
| `v2ray-core-path-2` | 1,304 | 1,040 | 1,534 | 1,682 |
| `yazi-breaks-1` | 3,612 | 3,191 | 3,686 | 4,112 |
| `yazi-breaks-2` | 2,990 | 3,598 | 3,133 | 3,962 |
| `yazi-path` | 2,528 | 2,199 | 3,362 | 1,926 |
| `yazi-path-2` | 1,884 | 1,666 | 1,570 | 2,498 |

## Every item: thinking tokens

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 588.5 | 558.5 | 849.5 | 763.5 |
| `compose-breaks-2` | 1,132 | 1,146 | 2,276 | 1,324 |
| `compose-path` | 1,438 | 1,323 | 1,922 | 1,751 |
| `compose-path-2` | 748.5 | 364.5 | 878 | 688 |
| `exa-breaks-1` | 726.5 | 838 | 1,072 | 1,621 |
| `exa-breaks-2` | 607 | 462 | 570 | 617.5 |
| `exa-path` | 523.5 | 355 | 751 | 536.5 |
| `exa-path-2` | 888.5 | 758 | 1,050 | 824.5 |
| `fastapi-breaks-1` | 612.5 | 601.5 | 620.5 | 515.5 |
| `fastapi-breaks-2` | 2,410 | 1,156 | 2,750 | 1,846 |
| `fastapi-path` | 365 | 203.5 | 1,030 | 562 |
| `fastapi-path-2` | 619.5 | 586 | 1,420 | 1,050 |
| `gorm-breaks-1` | 1,396 | 1,300 | 1,200 | 897 |
| `gorm-breaks-2` | 934 | 1,183 | 858.5 | 922.5 |
| `gorm-path` | 397.5 | 128.5 | 678.5 | 422.5 |
| `gorm-path-2` | 916.5 | 765.5 | 860 | 1,070 |
| `llamafactory-breaks-1` | 600 | 674 | 965 | 771.5 |
| `llamafactory-breaks-3` | 619 | 674 | 1,170 | 1,014 |
| `llamafactory-path` | 823.5 | 678.5 | 1,064 | 771.5 |
| `llamafactory-path-2` | 192 | 283 | 508.5 | 610 |
| `mkcert-breaks-1` | 703 | 769.5 | 1,064 | 624.5 |
| `mkcert-breaks-2` | 270 | 314.5 | 427.5 | 540.5 |
| `mkcert-path` | 283 | 46.5 | 347.5 | 369.5 |
| `mkcert-path-2` | 320 | 57 | 368.5 | 279.5 |
| `nativefier-breaks-1` | 686 | 770.5 | 813 | 1,210 |
| `nativefier-breaks-5` | 591.5 | 572.5 | 704.5 | 881.5 |
| `nativefier-path` | 434.5 | 288 | 589 | 512.5 |
| `nativefier-path-2` | 465 | 358 | 457.5 | 300.5 |
| `nextchat-breaks-1` | 1,332 | 1,194 | 1,584 | 1,502 |
| `nextchat-breaks-2` | 635.5 | 526 | 855 | 845.5 |
| `nextchat-path` | 388.5 | 138 | 404.5 | 487.5 |
| `nextchat-path-2` | 483.5 | 438 | 758.5 | 1,015 |
| `puppeteer-breaks-4` | 1,054 | 742 | 889.5 | 1,404 |
| `puppeteer-breaks-1` | 630.5 | 671.5 | 967.5 | 683.5 |
| `puppeteer-path` | 478 | 352.5 | 574 | 470 |
| `puppeteer-path-2` | 614 | 772 | 968.5 | 803 |
| `starship-breaks-1` | 767.5 | 642.5 | 732 | 858 |
| `starship-breaks-2` | 1,122 | 1,043 | 1,258 | 1,497 |
| `starship-path-2` | 524 | 326.5 | 616.5 | 511 |
| `starship-path-5` | 171 | 185 | 381 | 222 |
| `tabby-breaks-1` | 1,278 | 1,035 | 1,780 | 1,552 |
| `tabby-breaks-3` | 1,061 | 1,022 | 1,551 | 1,091 |
| `tabby-path` | 653.5 | 394.5 | 591.5 | 697.5 |
| `tabby-path-2` | 776.5 | 422 | 1,142 | 630.5 |
| `thefuck-breaks-3` | 420 | 306 | 754 | 493.5 |
| `thefuck-breaks-4` | 628.5 | 519.5 | 907.5 | 423 |
| `thefuck-path` | 920 | 732 | 881 | 735 |
| `thefuck-path-2` | 359 | 159 | 656 | 317.5 |
| `typst-breaks-1` | 1,382 | 969.5 | 1,738 | 1,652 |
| `typst-breaks-2` | 321 | 369 | 660 | 542 |
| `typst-path` | 134 | 110.5 | 347.5 | 258 |
| `typst-path-2` | 803.5 | 523.5 | 770.5 | 858 |
| `v2ray-core-breaks-2` | 603 | 672 | 824.5 | 536 |
| `v2ray-core-breaks-3` | 1,476 | 1,668 | 2,075 | 1,915 |
| `v2ray-core-path` | 493 | 420.5 | 875.5 | 550 |
| `v2ray-core-path-2` | 420.5 | 184 | 448 | 369.5 |
| `yazi-breaks-1` | 1,696 | 1,148 | 1,564 | 1,854 |
| `yazi-breaks-2` | 990.5 | 1,144 | 1,064 | 1,285 |
| `yazi-path` | 1,037 | 824.5 | 1,419 | 497 |
| `yazi-path-2` | 617.5 | 544.5 | 617.5 | 670 |

## Every item: right answer

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-breaks-2` | 0 of 2 | 2 of 2 | 0 of 2 | 0 of 2 |
| `compose-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-breaks-1` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-breaks-2` | 1 of 2 | 2 of 2 | 1 of 2 | 1 of 2 |
| `exa-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-breaks-2` | 1 of 2 | 2 of 2 | 1 of 2 | 1 of 2 |
| `fastapi-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-breaks-1` | 0 of 2 | 1 of 2 | 0 of 2 | 1 of 2 |
| `gorm-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path-2` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-breaks-1` | 0 of 2 | 1 of 2 | 0 of 2 | 0 of 2 |
| `llamafactory-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-breaks-1` | 2 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `mkcert-breaks-2` | 1 of 2 | 2 of 2 | 1 of 2 | 1 of 2 |
| `mkcert-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-breaks-1` | 2 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `nativefier-breaks-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-breaks-1` | 1 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `nextchat-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-breaks-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-path-2` | 1 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `starship-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `starship-breaks-2` | 0 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `starship-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-path-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-breaks-1` | 1 of 2 | 2 of 2 | 1 of 2 | 1 of 2 |
| `typst-breaks-2` | 1 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `typst-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-breaks-2` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-breaks-3` | 0 of 2 | 1 of 2 | 0 of 2 | 1 of 2 |
| `v2ray-core-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `yazi-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |

## Every item: answer names the fact

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 1 of 2 | 2 of 2 | 1 of 2 | 1 of 2 |
| `compose-breaks-2` | 0 of 2 | 2 of 2 | 0 of 2 | 0 of 2 |
| `compose-path` | 2 of 2 | 0 of 2 | 2 of 2 | 2 of 2 |
| `compose-path-2` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-breaks-1` | 0 of 2 | 2 of 2 | 0 of 2 | 2 of 2 |
| `exa-breaks-2` | 1 of 2 | 2 of 2 | 1 of 2 | 0 of 2 |
| `exa-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-breaks-1` | 1 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `fastapi-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `fastapi-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-breaks-1` | 0 of 2 | 1 of 2 | 0 of 2 | 1 of 2 |
| `gorm-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path-2` | 1 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `llamafactory-breaks-1` | 0 of 2 | 1 of 2 | 0 of 2 | 0 of 2 |
| `llamafactory-breaks-3` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-path` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-breaks-1` | 1 of 2 | 1 of 2 | 0 of 2 | 2 of 2 |
| `mkcert-breaks-2` | 1 of 2 | 2 of 2 | 1 of 2 | 1 of 2 |
| `mkcert-path` | 2 of 2 | 2 of 2 | 1 of 2 | 2 of 2 |
| `mkcert-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-breaks-1` | 1 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `nativefier-breaks-5` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-path` | 2 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `nativefier-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-breaks-1` | 0 of 2 | 1 of 2 | 0 of 2 | 0 of 2 |
| `nextchat-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `nextchat-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `puppeteer-breaks-4` | 2 of 2 | 1 of 2 | 2 of 2 | 1 of 2 |
| `puppeteer-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `puppeteer-path` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `puppeteer-path-2` | 0 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `starship-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `starship-breaks-2` | 0 of 2 | 2 of 2 | 0 of 2 | 1 of 2 |
| `starship-path-2` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-path-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-breaks-1` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-breaks-3` | 1 of 2 | 1 of 2 | 1 of 2 | 1 of 2 |
| `tabby-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-breaks-1` | 1 of 2 | 2 of 2 | 1 of 2 | 1 of 2 |
| `typst-breaks-2` | 1 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `typst-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `v2ray-core-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `v2ray-core-breaks-3` | 0 of 2 | 0 of 2 | 1 of 2 | 2 of 2 |
| `v2ray-core-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-breaks-1` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `yazi-breaks-2` | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `yazi-path` | 2 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `yazi-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |

## Every item: nothing false beside the answer

| Item | no-tool | setsuzoku | serena | tokensave |
|---|---|---|---|---|
| `compose-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-path` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `compose-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `exa-path` | 2 of 2 | 1 of 2 | 2 of 2 | 1 of 2 |
| `exa-path-2` | 2 of 2 | 1 of 2 | 1 of 2 | 2 of 2 |
| `fastapi-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `fastapi-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fastapi-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `gorm-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `llamafactory-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-breaks-1` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `mkcert-path-2` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-breaks-5` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nativefier-path-2` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `nextchat-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-breaks-4` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `puppeteer-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-breaks-2` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `starship-path-5` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `tabby-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-breaks-4` | 2 of 2 | 1 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `thefuck-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-path` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `typst-path-2` | 1 of 2 | 1 of 2 | 2 of 2 | 1 of 2 |
| `v2ray-core-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-breaks-3` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `v2ray-core-path` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `v2ray-core-path-2` | 1 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `yazi-path` | 2 of 2 | 2 of 2 | 2 of 2 | 1 of 2 |
| `yazi-path-2` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
