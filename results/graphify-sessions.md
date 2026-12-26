# Questions about a larger code base, with and without a map from Graphify

**The idea.** Ask the same agent the same question in three ways, at the same time: without a map, with a map from Graphify 0.9.133, and with as many added tokens that hold no map.

**Question.** When an agent answers a question about a larger code base, does a map from Graphify make the answer cheaper, and is the answer still right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 67 questions about 15 code bases in Go, TypeScript, Rust and Python |
| **Runs** | 2 per job and side, 402 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | An answer is right when it names every function that the person needs, in the right order for a path, and when nothing in it makes the person do something wrong. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a page that was written from the pinned source before they saw an answer; the verdict of our program, which looks for the functions that a language server gave, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; the map is made fresh for each session, before its clock starts; all sides of a question start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Sixty-seven questions about fifteen public code bases in four languages, with one agent, one model and one effort. Each question was asked in two wordings. There are only three kinds of question: who calls a function, what breaks when it changes, and how one function reaches another. We asked only about functions whose callers a language server knows for certain, so a function that is called through an interface is missing. The map was made from the code alone. Graphify can also read documents with a model; that costs tokens, and it was not tested. The time to make the map is not in these numbers. The code bases are well known, so the model may remember parts of them, on every side alike. Version tested: Graphify 0.9.133. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right answer: 129 of 134 (96.3%, interval 91.6% to 98.4%); answer names the fact: 106 of 134 (79.1%, interval 71.5% to 85.1%); nothing false beside the answer: 128 of 134 (95.5%, interval 90.6% to 97.9%) | 8.2624 | the reference | 891,126 | the reference | 812,388 | the reference | 240,602 | the reference | 589,629 | the reference | 39,229 | the reference | 260.5 | the reference | 154 | the reference | 66.48 | the reference | 88.46 | the reference | 0 | the reference | 841,944 | the reference | 21,667 | the reference | 260.5 | the reference | 201 | the reference | 1 | the reference | 1,710,398 | the reference | 4,114,010 | the reference | 101,044 | the reference | 31,674 | the reference |
| same-length | right answer: 129 of 134 (96.3%, interval 91.6% to 98.4%); answer names the fact: 106 of 134 (79.1%, interval 71.5% to 85.1%); nothing false beside the answer: 129 of 134 (96.3%, interval 91.6% to 98.4%) | 8.4886 | +3.2% (-0.7% to +6.6%) | 902,024 | -1.2% (-8.3% to +8.2%) | 773,818 | -2.2% (-9.2% to +3.9%) | 232,510 | -2.2% (-7.6% to +3.5%) | 544,556 | -4.4% (-11.9% to +3.9%) | 40,344 | +1.8% (-1.7% to +5.6%) | 249 | -2.9% (-8.3% to +1.9%) | 173.5 | +19.5% (+7.6% to +29.3%) | 65.95 | -0.6% (-2.2% to +1.5%) | 88.37 | 0.0% (-1.3% to +1.0%) | 0 | none in most jobs | 849,798 | -2.0% (-9.0% to +7.3%) | 84,615 | +46.9% (+22.6% to +72.7%) | 249 | -2.9% (-8.3% to +1.9%) | 184.5 | -5.6% (-13.1% to +1.4%) | 0.5 | none in most jobs | 1,782,761 | +4.3% (+1.3% to +7.3%) | 3,988,553 | +1.5% (-7.3% to +9.8%) | 95,966 | -1.9% (-9.7% to +4.6%) | 32,624 | +14.7% (+1.5% to +28.0%) |
| graphify | right answer: 132 of 134 (98.5%, interval 94.7% to 99.6%); answer names the fact: 119 of 134 (88.8%, interval 82.4% to 93.1%); nothing false beside the answer: 132 of 134 (98.5%, interval 94.7% to 99.6%) | 7.0657 | -14.7% (-19.5% to -10.0%) | 880,633 | -4.8% (-15.1% to +8.0%) | 658,596 | -22.1% (-30.7% to -12.7%) | 215,407 | -11.8% (-22.8% to -0.1%) | 446,194 | -29.4% (-37.3% to -20.2%) | 38,226 | -1.9% (-6.9% to +7.2%) | 234.5 | -11.3% (-21.9% to +1.2%) | 150.5 | -4.6% (-22.3% to +18.2%) | 64.08 | -4.1% (-9.5% to +3.5%) | 95.35 | +8.1% (+6.4% to +10.4%) | 0 | none in most jobs | 799,964 | -7.1% (-15.9% to +7.0%) | 180,806 | +775.6% (+467.7% to +1095.5%) | 234.5 | -11.3% (-21.9% to +1.2%) | 171.5 | -18.0% (-31.1% to -1.6%) | 0 | none in most jobs | 1,482,946 | -13.4% (-17.4% to -9.4%) | 3,407,678 | -18.2% (-32.2% to -0.9%) | 79,409 | -25.4% (-33.4% to -15.8%) | 28,740 | -16.6% (-27.3% to -3.6%) |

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

### graphify vs no-tool

**Main question**, named before the recording.

**Thesis.** With a map from Graphify an answer costs less than without a map.

**Verdict: cheaper job in most examples, and quality held on these jobs.**

**Use of the tool.** 134 of 134 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: graphify ran in 134 sessions, and in 134 of them for more than its help or its version.

**Quality first**

- right answer: 132 of 134 (98.5%, interval 94.7% to 99.6%), against 129 of 134 (96.3%, interval 91.6% to 98.4%); difference +2.2 points, 95% interval -1.5 to +6.8: held on these jobs; the largest loss in one project: vue, 8 of 8 right with no-tool and 7 of 8 with graphify
- answer names the fact: 119 of 134 (88.8%, interval 82.4% to 93.1%), against 106 of 134 (79.1%, interval 71.5% to 85.1%); difference +9.7 points, 95% interval +2.2 to +17.8: not asked
- nothing false beside the answer: 132 of 134 (98.5%, interval 94.7% to 99.6%), against 128 of 134 (95.5%, interval 90.6% to 97.9%); difference +3.0 points, 95% interval -1.0 to +7.8: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -14.7%; 95% interval: -19.5% to -10.0%
- better in 14 items, worse in 1, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0010
- time of the model at work in ms: -29.4% (-37.3% to -20.2%), faster
- tokens from the cache after the first request in percent: +8.1% (+6.4% to +10.4%), more tokens from the cache after the first request in percent
- fresh input tokens: -13.4% (-17.4% to -9.4%), fewer fresh input tokens
- output tokens: -25.4% (-33.4% to -15.8%), fewer output tokens

**Evidence against it, or that weakens it**

- total time in ms: -4.8% (-15.1% to +8.0%), not proven
- time waiting for the model in ms: -22.1% (-30.7% to -12.7%), not proven
- time waiting for the first token in ms: -11.8% (-22.8% to -0.1%), not proven
- rest of the time in ms: -1.9% (-6.9% to +7.2%), not proven
- requests: -11.3% (-21.9% to +1.2%), not proven
- reasoning calls: -4.6% (-22.3% to +18.2%), not proven
- tokens from the cache in percent: -4.1% (-9.5% to +3.5%), not proven
- time to the first answer in ms: -7.1% (-15.9% to +7.0%), not proven
- time in tools in ms: +775.6% (+467.7% to +1095.5%), slower
- steps: -11.3% (-21.9% to +1.2%), not proven
- tool calls: -18.0% (-31.1% to -1.6%), not proven
- cached input tokens: -18.2% (-32.2% to -0.9%), not proven
- thinking tokens: -16.6% (-27.3% to -3.6%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -10.0%).

**What this test could have seen on cost in dollars:** a real change of -12.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### graphify vs same-length

**Second question.**

**Thesis.** With a map from Graphify an answer costs less than with as many added tokens that hold no map.

**Verdict: cheaper job in most examples, and quality held on these jobs.**

**Use of the tool.** 134 of 134 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: graphify ran in 134 sessions, and in 134 of them for more than its help or its version.

**Quality first**

- right answer: 132 of 134 (98.5%, interval 94.7% to 99.6%), against 129 of 134 (96.3%, interval 91.6% to 98.4%); difference +2.2 points, 95% interval -0.6 to +6.4: held on these jobs; no project has fewer right answers than before
- answer names the fact: 119 of 134 (88.8%, interval 82.4% to 93.1%), against 106 of 134 (79.1%, interval 71.5% to 85.1%); difference +9.7 points, 95% interval +1.8 to +17.4: not asked
- nothing false beside the answer: 132 of 134 (98.5%, interval 94.7% to 99.6%), against 129 of 134 (96.3%, interval 91.6% to 98.4%); difference +2.2 points, 95% interval -2.1 to +7.2: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -17.3%; 95% interval: -21.6% to -13.0%
- better in 15 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0001
- tokens from the cache after the first request in percent: +8.1% (+6.4% to +9.8%), more tokens from the cache after the first request in percent
- fresh input tokens: -17.0% (-20.6% to -13.6%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- total time in ms: -3.6% (-14.3% to +12.5%), not proven
- time waiting for the model in ms: -20.4% (-28.9% to -8.8%), not proven
- time waiting for the first token in ms: -9.8% (-18.8% to +2.9%), not proven
- time of the model at work in ms: -26.1% (-35.2% to -14.7%), not proven
- rest of the time in ms: -3.6% (-8.8% to +3.0%), not proven
- requests: -8.7% (-18.3% to +4.2%), not proven
- reasoning calls: -19.6% (-32.4% to -1.6%), not proven
- tokens from the cache in percent: -3.5% (-8.3% to +3.1%), not proven
- time to the first answer in ms: -4.8% (-16.0% to +9.0%), not proven
- time in tools in ms: +495.3% (+330.0% to +683.7%), slower
- steps: -8.7% (-18.3% to +4.2%), not proven
- tool calls: -13.4% (-26.2% to +4.3%), not proven
- cached input tokens: -19.4% (-32.2% to -2.8%), not proven
- output tokens: -23.9% (-32.5% to -12.7%), not proven
- thinking tokens: -26.2% (-37.3% to -11.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0001

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -13.0%).

**What this test could have seen on cost in dollars:** a real change of -12.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### same-length vs no-tool

**Second question.**

**Thesis.** As many added tokens that hold no map change nothing by themselves.

**Verdict: saving not proven.**

**Quality first**

- right answer: 129 of 134 (96.3%, interval 91.6% to 98.4%), against 129 of 134 (96.3%, interval 91.6% to 98.4%); difference 0.0 points, 95% interval -3.4 to +3.4: held on these jobs; the largest loss in one project: vue, 8 of 8 right with no-tool and 7 of 8 with same-length
- answer names the fact: 106 of 134 (79.1%, interval 71.5% to 85.1%), against 106 of 134 (79.1%, interval 71.5% to 85.1%); difference 0.0 points, 95% interval -8.0 to +8.1: not asked
- nothing false beside the answer: 129 of 134 (96.3%, interval 91.6% to 98.4%), against 128 of 134 (95.5%, interval 90.6% to 97.9%); difference +0.7 points, 95% interval -4.7 to +6.3: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically +3.2%; 95% interval: -0.7% to +6.6%

**Evidence against it, or that weakens it**

- better in 3 items, worse in 10, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0923
- total time in ms: -1.2% (-8.3% to +8.2%), not proven
- time waiting for the model in ms: -2.2% (-9.2% to +3.9%), not proven
- time waiting for the first token in ms: -2.2% (-7.6% to +3.5%), not proven
- time of the model at work in ms: -4.4% (-11.9% to +3.9%), not proven
- rest of the time in ms: +1.8% (-1.7% to +5.6%), not proven
- requests: -2.9% (-8.3% to +1.9%), not proven
- reasoning calls: +19.5% (+7.6% to +29.3%), not proven
- tokens from the cache in percent: -0.6% (-2.2% to +1.5%), not proven
- tokens from the cache after the first request in percent: 0.0% (-1.3% to +1.0%), not proven
- time to the first answer in ms: -2.0% (-9.0% to +7.3%), not proven
- time in tools in ms: +46.9% (+22.6% to +72.7%), slower
- steps: -2.9% (-8.3% to +1.9%), not proven
- tool calls: -5.6% (-13.1% to +1.4%), not proven
- fresh input tokens: +4.3% (+1.3% to +7.3%), not proven
- cached input tokens: +1.5% (-7.3% to +9.8%), not proven
- output tokens: -1.9% (-9.7% to +4.6%), not proven
- thinking tokens: +14.7% (+1.5% to +28.0%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 14 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0733 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0923

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -8.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| graphify vs no-tool | right answer | 129 of 134 (96.3%, interval 91.6% to 98.4%) | 132 of 134 (98.5%, interval 94.7% to 99.6%) | +2.2 points, 95% interval -1.5 to +6.8 | 4 / 1 / 62 | 0.3750 | **held on these jobs** |
| graphify vs no-tool | answer names the fact | 106 of 134 (79.1%, interval 71.5% to 85.1%) | 119 of 134 (88.8%, interval 82.4% to 93.1%) | +9.7 points, 95% interval +2.2 to +17.8 | 17 / 5 / 45 | 0.0106 | **not asked** |
| graphify vs no-tool | nothing false beside the answer | 128 of 134 (95.5%, interval 90.6% to 97.9%) | 132 of 134 (98.5%, interval 94.7% to 99.6%) | +3.0 points, 95% interval -1.0 to +7.8 | 5 / 1 / 61 | 0.2188 | **not asked** |
| graphify vs same-length | right answer | 129 of 134 (96.3%, interval 91.6% to 98.4%) | 132 of 134 (98.5%, interval 94.7% to 99.6%) | +2.2 points, 95% interval -0.6 to +6.4 | 3 / 0 / 64 | 0.2500 | **held on these jobs** |
| graphify vs same-length | answer names the fact | 106 of 134 (79.1%, interval 71.5% to 85.1%) | 119 of 134 (88.8%, interval 82.4% to 93.1%) | +9.7 points, 95% interval +1.8 to +17.4 | 18 / 5 / 44 | 0.0146 | **not asked** |
| graphify vs same-length | nothing false beside the answer | 129 of 134 (96.3%, interval 91.6% to 98.4%) | 132 of 134 (98.5%, interval 94.7% to 99.6%) | +2.2 points, 95% interval -2.1 to +7.2 | 5 / 2 / 60 | 0.4531 | **not asked** |
| same-length vs no-tool | right answer | 129 of 134 (96.3%, interval 91.6% to 98.4%) | 129 of 134 (96.3%, interval 91.6% to 98.4%) | 0.0 points, 95% interval -3.4 to +3.4 | 1 / 1 / 65 | 1.0000 | **held on these jobs** |
| same-length vs no-tool | answer names the fact | 106 of 134 (79.1%, interval 71.5% to 85.1%) | 106 of 134 (79.1%, interval 71.5% to 85.1%) | 0.0 points, 95% interval -8.0 to +8.1 | 11 / 12 / 44 | 1.0000 | **not asked** |
| same-length vs no-tool | nothing false beside the answer | 128 of 134 (95.5%, interval 90.6% to 97.9%) | 129 of 134 (96.3%, interval 91.6% to 98.4%) | +0.7 points, 95% interval -4.7 to +6.3 | 5 / 4 / 58 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| graphify vs no-tool | cost | 0.1281 | 0.1071 | **-16.4%** | -23.0% to -9.3% | 0 | less per right result |
| graphify vs no-tool | time | 13,816 | 13,343 | **-3.4%** | -16.5% to +11.7% | 0 | not proven |
| graphify vs same-length | cost | 0.1316 | 0.1071 | **-18.7%** | -24.3% to -12.6% | 0 | less per right result |
| graphify vs same-length | time | 13,985 | 13,343 | **-4.6%** | -22.4% to +17.3% | 0 | not proven |
| same-length vs no-tool | cost | 0.1281 | 0.1316 | **+2.7%** | -2.2% to +7.9% | 0 | not proven |
| same-length vs no-tool | time | 13,816 | 13,985 | **+1.2%** | -15.5% to +21.3% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, graphify vs no-tool: only graphify: none; only no-tool: none.

Jobs that only one side ever got right, graphify vs same-length: only graphify: none; only same-length: none.

Jobs that only one side ever got right, same-length vs no-tool: only same-length: none; only no-tool: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| graphify vs no-tool | -2.3% | -14.8% | -22.9% | **-10.6%** | -15.9% to -6.5% | 15 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| graphify vs no-tool | cost in dollars | 8.2624 | 7.0657 | -14.5% | -16.0% | -14.7% | -19.5% to -10.0% | 14 / 1 / 0 | 0.0010 | 0 | cheaper job |
| graphify vs no-tool | total time in ms | 891,126 | 880,633 | -1.2% | -7.2% | -4.8% | -15.1% to +8.0% | 10 / 5 / 0 | 0.3018 | 0 | not proven |
| graphify vs no-tool | time waiting for the model in ms | 812,388 | 658,596 | -18.9% | -23.0% | -22.1% | -30.7% to -12.7% | 13 / 2 / 0 | 0.0074 | 0 | not proven |
| graphify vs no-tool | time waiting for the first token in ms | 240,602 | 215,407 | -10.5% | -13.9% | -11.8% | -22.8% to -0.1% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs no-tool | time of the model at work in ms | 589,629 | 446,194 | -24.3% | -28.5% | -29.4% | -37.3% to -20.2% | 14 / 1 / 0 | 0.0010 | 0 | faster |
| graphify vs no-tool | rest of the time in ms | 39,229 | 38,226 | -2.6% | -3.5% | -1.9% | -6.9% to +7.2% | 10 / 4 / 1 | 0.1796 | 0 | not proven |
| graphify vs no-tool | requests | 260.5 | 234.5 | -10.0% | -12.0% | -11.3% | -21.9% to +1.2% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs no-tool | reasoning calls | 154 | 150.5 | -2.3% | -4.3% | -4.6% | -22.3% to +18.2% | 9 / 6 / 0 | 0.6072 | 0 | not proven |
| graphify vs no-tool | tokens from the cache in percent | 66.48 | 64.08 | -3.6% | -6.2% | -4.1% | -9.5% to +3.5% | 4 / 11 / 0 | 0.1185 | 0 | not proven |
| graphify vs no-tool | tokens from the cache after the first request in percent | 88.46 | 95.35 | +7.8% | +7.7% | +8.1% | +6.4% to +10.4% | 15 / 0 / 0 | 0.0001 | 0 | more tokens from the cache after the first request in percent |
| graphify vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 67 jobs have any) |
| graphify vs no-tool | time to the first answer in ms | 841,944 | 799,964 | -5.0% | -7.4% | -7.1% | -15.9% to +7.0% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs no-tool | time in tools in ms | 21,667 | 180,806 | +734.5% | +883.2% | +775.6% | +467.7% to +1095.5% | 0 / 15 / 0 | 0.0001 | 0 | slower |
| graphify vs no-tool | steps | 260.5 | 234.5 | -10.0% | -12.0% | -11.3% | -21.9% to +1.2% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs no-tool | tool calls | 201 | 171.5 | -14.7% | -18.0% | -18.0% | -31.1% to -1.6% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs no-tool | commands that asked the internet | 1 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 67 jobs have any) |
| graphify vs no-tool | fresh input tokens | 1,710,398 | 1,482,946 | -13.3% | -13.4% | -13.4% | -17.4% to -9.4% | 15 / 0 / 0 | 0.0001 | 0 | fewer fresh input tokens |
| graphify vs no-tool | cached input tokens | 4,114,010 | 3,407,678 | -17.2% | -19.5% | -18.2% | -32.2% to -0.9% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs no-tool | output tokens | 101,044 | 79,409 | -21.4% | -27.5% | -25.4% | -33.4% to -15.8% | 13 / 1 / 1 | 0.0018 | 0 | fewer output tokens |
| graphify vs no-tool | thinking tokens | 31,674 | 28,740 | -9.3% | -13.0% | -16.6% | -27.3% to -3.6% | 12 / 3 / 0 | 0.0352 | 0 | not proven |
| graphify vs same-length | cost in dollars | 8.4886 | 7.0657 | -16.8% | -17.2% | -17.3% | -21.6% to -13.0% | 15 / 0 / 0 | 0.0001 | 0 | cheaper job |
| graphify vs same-length | total time in ms | 902,024 | 880,633 | -2.4% | -5.3% | -3.6% | -14.3% to +12.5% | 9 / 6 / 0 | 0.6072 | 0 | not proven |
| graphify vs same-length | time waiting for the model in ms | 773,818 | 658,596 | -14.9% | -27.1% | -20.4% | -28.9% to -8.8% | 12 / 3 / 0 | 0.0352 | 0 | not proven |
| graphify vs same-length | time waiting for the first token in ms | 232,510 | 215,407 | -7.4% | -12.3% | -9.8% | -18.8% to +2.9% | 12 / 3 / 0 | 0.0352 | 0 | not proven |
| graphify vs same-length | time of the model at work in ms | 544,556 | 446,194 | -18.1% | -28.6% | -26.1% | -35.2% to -14.7% | 13 / 2 / 0 | 0.0074 | 0 | not proven |
| graphify vs same-length | rest of the time in ms | 40,344 | 38,226 | -5.3% | -2.8% | -3.6% | -8.8% to +3.0% | 9 / 6 / 0 | 0.6072 | 0 | not proven |
| graphify vs same-length | requests | 249 | 234.5 | -5.8% | -8.7% | -8.7% | -18.3% to +4.2% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs same-length | reasoning calls | 173.5 | 150.5 | -13.3% | -20.9% | -19.6% | -32.4% to -1.6% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs same-length | tokens from the cache in percent | 65.95 | 64.08 | -2.8% | -4.7% | -3.5% | -8.3% to +3.1% | 4 / 11 / 0 | 0.1185 | 0 | not proven |
| graphify vs same-length | tokens from the cache after the first request in percent | 88.37 | 95.35 | +7.9% | +8.2% | +8.1% | +6.4% to +9.8% | 15 / 0 / 0 | 0.0001 | 0 | more tokens from the cache after the first request in percent |
| graphify vs same-length | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 67 jobs have any) |
| graphify vs same-length | time to the first answer in ms | 849,798 | 799,964 | -5.9% | -6.2% | -4.8% | -16.0% to +9.0% | 8 / 7 / 0 | 1.0000 | 0 | not proven |
| graphify vs same-length | time in tools in ms | 84,615 | 180,806 | +113.7% | +477.4% | +495.3% | +330.0% to +683.7% | 0 / 15 / 0 | 0.0001 | 0 | slower |
| graphify vs same-length | steps | 249 | 234.5 | -5.8% | -8.7% | -8.7% | -18.3% to +4.2% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs same-length | tool calls | 184.5 | 171.5 | -7.0% | -14.0% | -13.4% | -26.2% to +4.3% | 10 / 5 / 0 | 0.3018 | 0 | not proven |
| graphify vs same-length | commands that asked the internet | 0.5 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 67 jobs have any) |
| graphify vs same-length | fresh input tokens | 1,782,761 | 1,482,946 | -16.8% | -15.9% | -17.0% | -20.6% to -13.6% | 15 / 0 / 0 | 0.0001 | 0 | fewer fresh input tokens |
| graphify vs same-length | cached input tokens | 3,988,553 | 3,407,678 | -14.6% | -22.9% | -19.4% | -32.2% to -2.8% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs same-length | output tokens | 95,966 | 79,409 | -17.3% | -31.1% | -23.9% | -32.5% to -12.7% | 13 / 2 / 0 | 0.0074 | 0 | not proven |
| graphify vs same-length | thinking tokens | 32,624 | 28,740 | -11.9% | -27.9% | -26.2% | -37.3% to -11.1% | 11 / 3 / 1 | 0.0574 | 0 | not proven |
| same-length vs no-tool | cost in dollars | 8.2624 | 8.4886 | +2.7% | +4.4% | +3.2% | -0.7% to +6.6% | 3 / 10 / 2 | 0.0923 | 0 | not proven |
| same-length vs no-tool | total time in ms | 891,126 | 902,024 | +1.2% | +2.6% | -1.2% | -8.3% to +8.2% | 6 / 9 / 0 | 0.6072 | 0 | not proven |
| same-length vs no-tool | time waiting for the model in ms | 812,388 | 773,818 | -4.7% | +3.3% | -2.2% | -9.2% to +3.9% | 6 / 8 / 1 | 0.7905 | 0 | not proven |
| same-length vs no-tool | time waiting for the first token in ms | 240,602 | 232,510 | -3.4% | -2.1% | -2.2% | -7.6% to +3.5% | 10 / 4 / 1 | 0.1796 | 0 | not proven |
| same-length vs no-tool | time of the model at work in ms | 589,629 | 544,556 | -7.6% | -1.6% | -4.4% | -11.9% to +3.9% | 8 / 6 / 1 | 0.7905 | 0 | not proven |
| same-length vs no-tool | rest of the time in ms | 39,229 | 40,344 | +2.8% | +2.9% | +1.8% | -1.7% to +5.6% | 5 / 10 / 0 | 0.3018 | 0 | not proven |
| same-length vs no-tool | requests | 260.5 | 249 | -4.4% | -3.0% | -2.9% | -8.3% to +1.9% | 9 / 3 / 3 | 0.1460 | 0 | not proven |
| same-length vs no-tool | reasoning calls | 154 | 173.5 | +12.7% | +19.8% | +19.5% | +7.6% to +29.3% | 2 / 13 / 0 | 0.0074 | 0 | not proven |
| same-length vs no-tool | tokens from the cache in percent | 66.48 | 65.95 | -0.8% | -1.1% | -0.6% | -2.2% to +1.5% | 4 / 8 / 3 | 0.3877 | 0 | not proven |
| same-length vs no-tool | tokens from the cache after the first request in percent | 88.46 | 88.37 | -0.1% | +0.2% | 0.0% | -1.3% to +1.0% | 5 / 3 / 7 | 0.7266 | 0 | not proven |
| same-length vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 67 jobs have any) |
| same-length vs no-tool | time to the first answer in ms | 841,944 | 849,798 | +0.9% | -2.3% | -2.0% | -9.0% to +7.3% | 8 / 7 / 0 | 1.0000 | 0 | not proven |
| same-length vs no-tool | time in tools in ms | 21,667 | 84,615 | +290.5% | +52.3% | +46.9% | +22.6% to +72.7% | 1 / 14 / 0 | 0.0010 | 0 | slower |
| same-length vs no-tool | steps | 260.5 | 249 | -4.4% | -3.0% | -2.9% | -8.3% to +1.9% | 9 / 3 / 3 | 0.1460 | 0 | not proven |
| same-length vs no-tool | tool calls | 201 | 184.5 | -8.2% | -3.6% | -5.6% | -13.1% to +1.4% | 12 / 3 / 0 | 0.0352 | 0 | not proven |
| same-length vs no-tool | commands that asked the internet | 1 | 0.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 67 jobs have any) |
| same-length vs no-tool | fresh input tokens | 1,710,398 | 1,782,761 | +4.2% | +5.1% | +4.3% | +1.3% to +7.3% | 3 / 11 / 1 | 0.0574 | 0 | not proven |
| same-length vs no-tool | cached input tokens | 4,114,010 | 3,988,553 | -3.0% | +2.8% | +1.5% | -7.3% to +9.8% | 6 / 8 / 1 | 0.7905 | 0 | not proven |
| same-length vs no-tool | output tokens | 101,044 | 95,966 | -5.0% | +2.2% | -1.9% | -9.7% to +4.6% | 6 / 9 / 0 | 0.6072 | 0 | not proven |
| same-length vs no-tool | thinking tokens | 31,674 | 32,624 | +3.0% | +24.0% | +14.7% | +1.5% to +28.0% | 5 / 10 / 0 | 0.3018 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: graphify vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 25 | 15 | 3.4761 | 2.9256 | -15.8% | -16.0% | -22.9% to -10.9% | cheaper job | not measured |
| what breaks when it changes | total time in ms | 25 | 15 | 448,406 | 443,409 | -1.1% | -6.1% | -21.0% to +11.5% | not proven | not measured |
| what breaks when it changes | time waiting for the model in ms | 25 | 15 | 411,922 | 342,624 | -16.8% | -20.0% | -32.6% to -6.9% | faster | not measured |
| what breaks when it changes | time waiting for the first token in ms | 25 | 15 | 111,573 | 96,143 | -13.8% | -16.9% | -32.7% to -0.8% | not proven | not measured |
| what breaks when it changes | time of the model at work in ms | 25 | 15 | 308,332 | 247,152 | -19.8% | -23.0% | -34.1% to -10.2% | faster | not measured |
| what breaks when it changes | rest of the time in ms | 25 | 15 | 15,815 | 15,383 | -2.7% | -3.8% | -11.0% to +7.3% | not proven | not measured |
| what breaks when it changes | requests | 25 | 15 | 119.5 | 104 | -13.0% | -15.0% | -31.7% to +2.0% | not proven | not measured |
| what breaks when it changes | reasoning calls | 25 | 15 | 80.5 | 71 | -11.8% | -17.6% | -37.6% to +16.5% | not proven | not measured |
| what breaks when it changes | tokens from the cache in percent | 25 | 15 | 71.79 | 68.49 | -4.6% | -5.6% | -13.1% to +2.6% | not proven | not measured |
| what breaks when it changes | tokens from the cache after the first request in percent | 25 | 15 | 88.57 | 94.69 | +6.9% | +6.6% | +4.5% to +9.5% | more tokens from the cache after the first request in percent | not measured |
| what breaks when it changes | cache breaks | 25 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 25 jobs have any) | not measured |
| what breaks when it changes | time to the first answer in ms | 25 | 15 | 413,593 | 364,560 | -11.9% | -15.7% | -31.4% to +0.8% | not proven | not measured |
| what breaks when it changes | time in tools in ms | 25 | 15 | 12,686 | 84,731 | +567.9% | +618.9% | +200.6% to +1059.1% | slower | not measured |
| what breaks when it changes | steps | 25 | 15 | 119.5 | 104 | -13.0% | -15.0% | -31.7% to +2.0% | not proven | not measured |
| what breaks when it changes | tool calls | 25 | 15 | 98.5 | 81 | -17.8% | -22.2% | -42.0% to -3.5% | not proven | not measured |
| what breaks when it changes | commands that asked the internet | 25 | 15 | 0.5 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 25 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 25 | 15 | 685,646 | 583,324 | -14.9% | -14.5% | -19.1% to -10.1% | fewer fresh input tokens | not measured |
| what breaks when it changes | cached input tokens | 25 | 15 | 2,104,314 | 1,650,582 | -21.6% | -23.0% | -43.6% to -0.5% | not proven | not measured |
| what breaks when it changes | output tokens | 25 | 15 | 52,360 | 42,770 | -18.3% | -21.2% | -32.9% to -8.1% | fewer output tokens | not measured |
| what breaks when it changes | thinking tokens | 25 | 15 | 17,950 | 18,043 | +0.5% | -2.2% | -16.5% to +20.1% | not proven | not measured |
| who calls it | cost in dollars | 21 | 13 | 2.2165 | 2.0053 | -9.5% | -11.1% | -22.7% to -4.4% | not proven | not measured |
| who calls it | total time in ms | 21 | 13 | 200,564 | 200,872 | +0.2% | -5.3% | -22.5% to +10.2% | not proven | not measured |
| who calls it | time waiting for the model in ms | 21 | 13 | 178,164 | 143,438 | -19.5% | -23.5% | -36.8% to -10.4% | faster | not measured |
| who calls it | time waiting for the first token in ms | 21 | 13 | 60,467 | 55,359 | -8.4% | -12.3% | -25.8% to +0.7% | not proven | not measured |
| who calls it | time of the model at work in ms | 21 | 13 | 123,375 | 89,053 | -27.8% | -33.0% | -46.0% to -19.7% | faster | not measured |
| who calls it | rest of the time in ms | 21 | 13 | 11,762 | 10,877 | -7.5% | -7.0% | -14.2% to +0.2% | not proven | not measured |
| who calls it | requests | 21 | 13 | 66.5 | 62.5 | -6.0% | -9.4% | -22.7% to +5.3% | not proven | not measured |
| who calls it | reasoning calls | 21 | 13 | 38.5 | 36 | -6.5% | -13.5% | -30.8% to +4.9% | not proven | not measured |
| who calls it | tokens from the cache in percent | 21 | 13 | 62.04 | 60.99 | -1.7% | -3.4% | -12.1% to +6.2% | not proven | not measured |
| who calls it | tokens from the cache after the first request in percent | 21 | 13 | 90.59 | 96.21 | +6.2% | +6.6% | +4.2% to +11.9% | more tokens from the cache after the first request in percent | not measured |
| who calls it | cache breaks | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | time to the first answer in ms | 21 | 13 | 195,946 | 200,200 | +2.2% | -3.0% | -22.2% to +12.6% | not proven | not measured |
| who calls it | time in tools in ms | 21 | 13 | 4,960 | 45,584 | +819.0% | +818.8% | +595.5% to +1138.5% | slower | not measured |
| who calls it | steps | 21 | 13 | 66.5 | 62.5 | -6.0% | -9.4% | -22.7% to +5.3% | not proven | not measured |
| who calls it | tool calls | 21 | 13 | 47.5 | 41.5 | -12.6% | -16.3% | -35.0% to +5.5% | not proven | not measured |
| who calls it | commands that asked the internet | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | fresh input tokens | 21 | 13 | 478,473 | 440,304 | -8.0% | -9.2% | -20.6% to -3.4% | fewer fresh input tokens | not measured |
| who calls it | cached input tokens | 21 | 13 | 907,074 | 816,104 | -10.0% | -15.5% | -35.0% to +9.3% | not proven | not measured |
| who calls it | output tokens | 21 | 13 | 21,221 | 16,272 | -23.3% | -28.1% | -43.0% to -14.8% | fewer output tokens | not measured |
| who calls it | thinking tokens | 21 | 13 | 5,505 | 4,876 | -11.4% | -15.4% | -39.1% to +9.5% | not proven | not measured |
| how one function reaches another | cost in dollars | 21 | 15 | 2.5697 | 2.1348 | -16.9% | -17.5% | -22.1% to -11.0% | cheaper job | not measured |
| how one function reaches another | total time in ms | 21 | 15 | 242,156 | 236,352 | -2.4% | -11.5% | -27.0% to +8.0% | not proven | not measured |
| how one function reaches another | time waiting for the model in ms | 21 | 15 | 222,302 | 172,533 | -22.4% | -30.1% | -44.3% to -14.9% | faster | not measured |
| how one function reaches another | time waiting for the first token in ms | 21 | 15 | 68,562 | 63,905 | -6.8% | -11.9% | -25.5% to +1.3% | not proven | not measured |
| how one function reaches another | time of the model at work in ms | 21 | 15 | 157,922 | 109,990 | -30.4% | -39.4% | -54.7% to -23.1% | faster | not measured |
| how one function reaches another | rest of the time in ms | 21 | 15 | 11,652 | 11,966 | +2.7% | -0.4% | -8.5% to +18.4% | not proven | not measured |
| how one function reaches another | requests | 21 | 15 | 74.5 | 68 | -8.7% | -14.7% | -27.1% to +1.2% | not proven | not measured |
| how one function reaches another | reasoning calls | 21 | 15 | 35 | 43.5 | +24.3% | +5.6% | -23.3% to +47.3% | not proven | not measured |
| how one function reaches another | tokens from the cache in percent | 21 | 15 | 64.59 | 61.93 | -4.1% | -6.8% | -14.1% to +1.3% | not proven | not measured |
| how one function reaches another | tokens from the cache after the first request in percent | 21 | 15 | 86.19 | 95.27 | +10.5% | +10.0% | +7.1% to +13.5% | more tokens from the cache after the first request in percent | not measured |
| how one function reaches another | cache breaks | 21 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| how one function reaches another | time to the first answer in ms | 21 | 15 | 232,404 | 235,204 | +1.2% | -7.9% | -25.6% to +13.7% | not proven | not measured |
| how one function reaches another | time in tools in ms | 21 | 15 | 4,021 | 50,492 | +1155.7% | +1040.1% | +761.5% to +1570.1% | slower | not measured |
| how one function reaches another | steps | 21 | 15 | 74.5 | 68 | -8.7% | -14.7% | -27.1% to +1.2% | not proven | not measured |
| how one function reaches another | tool calls | 21 | 15 | 55 | 49 | -10.9% | -22.0% | -38.3% to -0.5% | not proven | not measured |
| how one function reaches another | commands that asked the internet | 21 | 15 | 0.5 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 21 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 21 | 15 | 546,278 | 459,316 | -15.9% | -15.3% | -19.8% to -10.1% | fewer fresh input tokens | not measured |
| how one function reaches another | cached input tokens | 21 | 15 | 1,102,622 | 940,992 | -14.7% | -24.2% | -40.1% to -2.1% | not proven | not measured |
| how one function reaches another | output tokens | 21 | 15 | 27,464 | 20,366 | -25.8% | -34.0% | -48.3% to -19.2% | fewer output tokens | not measured |
| how one function reaches another | thinking tokens | 21 | 15 | 8,219 | 5,822 | -29.2% | -40.7% | -60.9% to -17.6% | not proven | not measured |

## By group: graphify vs same-length

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 25 | 15 | 3.5221 | 2.9256 | -16.9% | -18.0% | -24.9% to -12.1% | cheaper job | not measured |
| what breaks when it changes | total time in ms | 25 | 15 | 464,418 | 443,409 | -4.5% | -5.1% | -33.6% to +15.2% | not proven | not measured |
| what breaks when it changes | time waiting for the model in ms | 25 | 15 | 375,470 | 342,624 | -8.7% | -13.9% | -27.8% to -1.0% | not proven | not measured |
| what breaks when it changes | time waiting for the first token in ms | 25 | 15 | 104,018 | 96,143 | -7.6% | -12.1% | -27.8% to +2.5% | not proven | not measured |
| what breaks when it changes | time of the model at work in ms | 25 | 15 | 272,554 | 247,152 | -9.3% | -14.8% | -28.5% to -2.2% | not proven | not measured |
| what breaks when it changes | rest of the time in ms | 25 | 15 | 15,827 | 15,383 | -2.8% | -7.2% | -18.1% to +2.9% | not proven | not measured |
| what breaks when it changes | requests | 25 | 15 | 110.5 | 104 | -5.9% | -10.0% | -26.3% to +4.9% | not proven | not measured |
| what breaks when it changes | reasoning calls | 25 | 15 | 81.5 | 71 | -12.9% | -20.5% | -36.4% to -1.2% | not proven | not measured |
| what breaks when it changes | tokens from the cache in percent | 25 | 15 | 70.86 | 68.49 | -3.3% | -4.3% | -11.5% to +2.4% | not proven | not measured |
| what breaks when it changes | tokens from the cache after the first request in percent | 25 | 15 | 88.28 | 94.69 | +7.3% | +7.1% | +5.7% to +8.6% | more tokens from the cache after the first request in percent | not measured |
| what breaks when it changes | cache breaks | 25 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 25 jobs have any) | not measured |
| what breaks when it changes | time to the first answer in ms | 25 | 15 | 432,884 | 364,560 | -15.8% | -13.5% | -40.2% to +7.4% | not proven | not measured |
| what breaks when it changes | time in tools in ms | 25 | 15 | 72,019 | 84,731 | +17.7% | +312.3% | +6.9% to +667.8% | slower | not measured |
| what breaks when it changes | steps | 25 | 15 | 110.5 | 104 | -5.9% | -10.0% | -26.3% to +4.9% | not proven | not measured |
| what breaks when it changes | tool calls | 25 | 15 | 87.5 | 81 | -7.4% | -15.2% | -35.8% to +4.2% | not proven | not measured |
| what breaks when it changes | commands that asked the internet | 25 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 25 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 25 | 15 | 712,784 | 583,324 | -18.2% | -18.4% | -23.3% to -13.5% | fewer fresh input tokens | not measured |
| what breaks when it changes | cached input tokens | 25 | 15 | 1,937,792 | 1,650,582 | -14.8% | -21.3% | -41.9% to -1.9% | not proven | not measured |
| what breaks when it changes | output tokens | 25 | 15 | 47,764 | 42,770 | -10.5% | -15.6% | -28.9% to -3.0% | not proven | not measured |
| what breaks when it changes | thinking tokens | 25 | 15 | 17,368 | 18,043 | +3.9% | -1.8% | -17.5% to +15.8% | not proven | not measured |
| who calls it | cost in dollars | 21 | 13 | 2.2633 | 2.0053 | -11.4% | -12.1% | -18.9% to -5.7% | cheaper job | not measured |
| who calls it | total time in ms | 21 | 13 | 192,620 | 200,872 | +4.3% | -2.5% | -25.3% to +13.0% | not proven | not measured |
| who calls it | time waiting for the model in ms | 21 | 13 | 174,636 | 143,438 | -17.9% | -23.0% | -40.2% to -11.1% | not proven | not measured |
| who calls it | time waiting for the first token in ms | 21 | 13 | 56,888 | 55,359 | -2.7% | -6.1% | -18.8% to +7.9% | not proven | not measured |
| who calls it | time of the model at work in ms | 21 | 13 | 118,418 | 89,053 | -24.8% | -32.0% | -52.2% to -19.2% | faster | not measured |
| who calls it | rest of the time in ms | 21 | 13 | 11,621 | 10,877 | -6.4% | -4.6% | -17.2% to +1.8% | not proven | not measured |
| who calls it | requests | 21 | 13 | 63 | 62.5 | -0.8% | -4.3% | -17.1% to +10.1% | not proven | not measured |
| who calls it | reasoning calls | 21 | 13 | 41.5 | 36 | -13.3% | -18.7% | -34.9% to +2.5% | not proven | not measured |
| who calls it | tokens from the cache in percent | 21 | 13 | 61.26 | 60.99 | -0.4% | -2.1% | -9.8% to +6.6% | not proven | not measured |
| who calls it | tokens from the cache after the first request in percent | 21 | 13 | 90.61 | 96.21 | +6.2% | +6.3% | +3.6% to +9.1% | more tokens from the cache after the first request in percent | not measured |
| who calls it | cache breaks | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | time to the first answer in ms | 21 | 13 | 186,103 | 200,200 | +7.6% | +3.0% | -19.4% to +26.4% | not proven | not measured |
| who calls it | time in tools in ms | 21 | 13 | 5,692 | 45,584 | +700.8% | +660.4% | +528.8% to +870.3% | slower | not measured |
| who calls it | steps | 21 | 13 | 63 | 62.5 | -0.8% | -4.3% | -17.1% to +10.1% | not proven | not measured |
| who calls it | tool calls | 21 | 13 | 42.5 | 41.5 | -2.4% | -8.6% | -27.4% to +12.6% | not proven | not measured |
| who calls it | commands that asked the internet | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | fresh input tokens | 21 | 13 | 492,530 | 440,304 | -10.6% | -10.9% | -16.8% to -4.7% | fewer fresh input tokens | not measured |
| who calls it | cached input tokens | 21 | 13 | 850,484 | 816,104 | -4.0% | -10.9% | -30.6% to +10.8% | not proven | not measured |
| who calls it | output tokens | 21 | 13 | 20,834 | 16,272 | -21.9% | -28.0% | -47.9% to -15.7% | fewer output tokens | not measured |
| who calls it | thinking tokens | 21 | 13 | 6,728 | 4,876 | -27.5% | -38.2% | -61.7% to -20.9% | fewer thinking tokens | not measured |
| how one function reaches another | cost in dollars | 21 | 15 | 2.7032 | 2.1348 | -21.0% | -22.1% | -27.0% to -17.4% | cheaper job | not measured |
| how one function reaches another | total time in ms | 21 | 15 | 244,986 | 236,352 | -3.5% | -13.2% | -28.1% to +4.3% | not proven | not measured |
| how one function reaches another | time waiting for the model in ms | 21 | 15 | 223,711 | 172,533 | -22.9% | -31.2% | -45.8% to -17.5% | faster | not measured |
| how one function reaches another | time waiting for the first token in ms | 21 | 15 | 71,604 | 63,905 | -10.8% | -16.3% | -27.8% to -1.1% | not proven | not measured |
| how one function reaches another | time of the model at work in ms | 21 | 15 | 153,583 | 109,990 | -28.4% | -38.7% | -55.8% to -23.5% | faster | not measured |
| how one function reaches another | rest of the time in ms | 21 | 15 | 12,896 | 11,966 | -7.2% | -2.8% | -10.3% to +3.9% | not proven | not measured |
| how one function reaches another | requests | 21 | 15 | 75.5 | 68 | -9.9% | -16.7% | -29.1% to -1.0% | not proven | not measured |
| how one function reaches another | reasoning calls | 21 | 15 | 50.5 | 43.5 | -13.9% | -27.9% | -46.3% to -5.2% | not proven | not measured |
| how one function reaches another | tokens from the cache in percent | 21 | 15 | 64.81 | 61.93 | -4.4% | -7.2% | -15.3% to +0.6% | not proven | not measured |
| how one function reaches another | tokens from the cache after the first request in percent | 21 | 15 | 86.23 | 95.27 | +10.5% | +10.1% | +7.4% to +13.8% | more tokens from the cache after the first request in percent | not measured |
| how one function reaches another | cache breaks | 21 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| how one function reaches another | time to the first answer in ms | 21 | 15 | 230,812 | 235,204 | +1.9% | -7.1% | -23.3% to +16.0% | not proven | not measured |
| how one function reaches another | time in tools in ms | 21 | 15 | 6,904 | 50,492 | +631.4% | +578.8% | +376.5% to +849.0% | slower | not measured |
| how one function reaches another | steps | 21 | 15 | 75.5 | 68 | -9.9% | -16.7% | -29.1% to -1.0% | not proven | not measured |
| how one function reaches another | tool calls | 21 | 15 | 54.5 | 49 | -10.1% | -22.6% | -40.1% to -2.0% | fewer tool calls | not measured |
| how one function reaches another | commands that asked the internet | 21 | 15 | 0.5 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 21 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 21 | 15 | 577,447 | 459,316 | -20.5% | -20.5% | -25.1% to -16.7% | fewer fresh input tokens | not measured |
| how one function reaches another | cached input tokens | 21 | 15 | 1,200,278 | 940,992 | -21.6% | -32.1% | -46.9% to -12.8% | fewer cached input tokens | not measured |
| how one function reaches another | output tokens | 21 | 15 | 27,368 | 20,366 | -25.6% | -34.2% | -49.9% to -20.5% | fewer output tokens | not measured |
| how one function reaches another | thinking tokens | 21 | 15 | 8,528 | 5,822 | -31.7% | -42.9% | -63.3% to -21.4% | fewer thinking tokens | not measured |

## By group: same-length vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 25 | 15 | 3.4761 | 3.5221 | +1.3% | +2.4% | -3.9% to +6.5% | not proven | not measured |
| what breaks when it changes | total time in ms | 25 | 15 | 448,406 | 464,418 | +3.6% | -0.7% | -13.0% to +35.1% | not proven | not measured |
| what breaks when it changes | time waiting for the model in ms | 25 | 15 | 411,922 | 375,470 | -8.8% | -7.2% | -16.7% to -0.1% | not proven | not measured |
| what breaks when it changes | time waiting for the first token in ms | 25 | 15 | 111,573 | 104,018 | -6.8% | -5.5% | -16.4% to +3.1% | not proven | not measured |
| what breaks when it changes | time of the model at work in ms | 25 | 15 | 308,332 | 272,554 | -11.6% | -9.8% | -19.6% to -3.2% | faster | not measured |
| what breaks when it changes | rest of the time in ms | 25 | 15 | 15,815 | 15,827 | +0.1% | +3.8% | -3.5% to +18.1% | not proven | not measured |
| what breaks when it changes | requests | 25 | 15 | 119.5 | 110.5 | -7.5% | -5.7% | -16.7% to +2.3% | not proven | not measured |
| what breaks when it changes | reasoning calls | 25 | 15 | 80.5 | 81.5 | +1.2% | +3.8% | -10.6% to +23.6% | not proven | not measured |
| what breaks when it changes | tokens from the cache in percent | 25 | 15 | 71.79 | 70.86 | -1.3% | -1.4% | -4.9% to +1.8% | not proven | not measured |
| what breaks when it changes | tokens from the cache after the first request in percent | 25 | 15 | 88.57 | 88.28 | -0.3% | -0.5% | -2.0% to +1.5% | not proven | not measured |
| what breaks when it changes | cache breaks | 25 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 25 jobs have any) | not measured |
| what breaks when it changes | time to the first answer in ms | 25 | 15 | 413,593 | 432,884 | +4.7% | -0.8% | -13.8% to +27.4% | not proven | not measured |
| what breaks when it changes | time in tools in ms | 25 | 15 | 12,686 | 72,019 | +467.7% | +50.5% | +11.5% to +127.2% | not proven | not measured |
| what breaks when it changes | steps | 25 | 15 | 119.5 | 110.5 | -7.5% | -5.7% | -16.7% to +2.3% | not proven | not measured |
| what breaks when it changes | tool calls | 25 | 15 | 98.5 | 87.5 | -11.2% | -8.6% | -21.1% to +2.6% | not proven | not measured |
| what breaks when it changes | commands that asked the internet | 25 | 15 | 0.5 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 25 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 25 | 15 | 685,646 | 712,784 | +4.0% | +4.8% | -0.1% to +8.4% | not proven | not measured |
| what breaks when it changes | cached input tokens | 25 | 15 | 2,104,314 | 1,937,792 | -7.9% | -2.5% | -19.1% to +9.5% | not proven | not measured |
| what breaks when it changes | output tokens | 25 | 15 | 52,360 | 47,764 | -8.8% | -6.8% | -17.1% to +0.6% | not proven | not measured |
| what breaks when it changes | thinking tokens | 25 | 15 | 17,950 | 17,368 | -3.2% | 0.0% | -13.9% to +9.5% | not proven | not measured |
| who calls it | cost in dollars | 21 | 13 | 2.2165 | 2.2633 | +2.1% | +1.2% | -5.7% to +7.1% | not proven | not measured |
| who calls it | total time in ms | 21 | 13 | 200,564 | 192,620 | -4.0% | -2.7% | -17.4% to +7.8% | not proven | not measured |
| who calls it | time waiting for the model in ms | 21 | 13 | 178,164 | 174,636 | -2.0% | -0.5% | -18.2% to +10.2% | not proven | not measured |
| who calls it | time waiting for the first token in ms | 21 | 13 | 60,467 | 56,888 | -5.9% | -6.7% | -16.1% to -1.2% | not proven | not measured |
| who calls it | time of the model at work in ms | 21 | 13 | 123,375 | 118,418 | -4.0% | -0.9% | -18.6% to +17.3% | not proven | not measured |
| who calls it | rest of the time in ms | 21 | 13 | 11,762 | 11,621 | -1.2% | -2.6% | -9.4% to +7.6% | not proven | not measured |
| who calls it | requests | 21 | 13 | 66.5 | 63 | -5.3% | -5.3% | -19.1% to +0.7% | not proven | not measured |
| who calls it | reasoning calls | 21 | 13 | 38.5 | 41.5 | +7.8% | +7.1% | -6.9% to +20.8% | not proven | not measured |
| who calls it | tokens from the cache in percent | 21 | 13 | 62.04 | 61.26 | -1.3% | -1.3% | -3.5% to +0.8% | not proven | not measured |
| who calls it | tokens from the cache after the first request in percent | 21 | 13 | 90.59 | 90.61 | 0.0% | +0.3% | -1.8% to +2.3% | not proven | not measured |
| who calls it | cache breaks | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | time to the first answer in ms | 21 | 13 | 195,946 | 186,103 | -5.0% | -5.6% | -29.4% to +6.8% | not proven | not measured |
| who calls it | time in tools in ms | 21 | 13 | 4,960 | 5,692 | +14.8% | +24.0% | -1.8% to +59.9% | not proven | not measured |
| who calls it | steps | 21 | 13 | 66.5 | 63 | -5.3% | -5.3% | -19.1% to +0.7% | not proven | not measured |
| who calls it | tool calls | 21 | 13 | 47.5 | 42.5 | -10.5% | -8.8% | -25.8% to +0.7% | not proven | not measured |
| who calls it | commands that asked the internet | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | fresh input tokens | 21 | 13 | 478,473 | 492,530 | +2.9% | +1.8% | -4.0% to +7.2% | not proven | not measured |
| who calls it | cached input tokens | 21 | 13 | 907,074 | 850,484 | -6.2% | -5.0% | -27.3% to +6.6% | not proven | not measured |
| who calls it | output tokens | 21 | 13 | 21,221 | 20,834 | -1.8% | +0.2% | -16.8% to +12.8% | not proven | not measured |
| who calls it | thinking tokens | 21 | 13 | 5,505 | 6,728 | +22.2% | +40.5% | -9.2% to +78.9% | not proven | not measured |
| how one function reaches another | cost in dollars | 21 | 15 | 2.5697 | 2.7032 | +5.2% | +5.9% | +1.7% to +9.9% | more expensive job | not measured |
| how one function reaches another | total time in ms | 21 | 15 | 242,156 | 244,986 | +1.2% | +1.9% | -3.9% to +8.5% | not proven | not measured |
| how one function reaches another | time waiting for the model in ms | 21 | 15 | 222,302 | 223,711 | +0.6% | +1.6% | -5.0% to +8.7% | not proven | not measured |
| how one function reaches another | time waiting for the first token in ms | 21 | 15 | 68,562 | 71,604 | +4.4% | +5.3% | -3.6% to +15.0% | not proven | not measured |
| how one function reaches another | time of the model at work in ms | 21 | 15 | 157,922 | 153,583 | -2.7% | -1.1% | -8.4% to +10.8% | not proven | not measured |
| how one function reaches another | rest of the time in ms | 21 | 15 | 11,652 | 12,896 | +10.7% | +2.6% | -4.4% to +14.3% | not proven | not measured |
| how one function reaches another | requests | 21 | 15 | 74.5 | 75.5 | +1.3% | +2.5% | -2.2% to +8.1% | not proven | not measured |
| how one function reaches another | reasoning calls | 21 | 15 | 35 | 50.5 | +44.3% | +50.1% | +29.8% to +78.5% | more reasoning calls | not measured |
| how one function reaches another | tokens from the cache in percent | 21 | 15 | 64.59 | 64.81 | +0.3% | +0.4% | -2.6% to +3.5% | not proven | not measured |
| how one function reaches another | tokens from the cache after the first request in percent | 21 | 15 | 86.19 | 86.23 | 0.0% | -0.2% | -2.3% to +2.1% | not proven | not measured |
| how one function reaches another | cache breaks | 21 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| how one function reaches another | time to the first answer in ms | 21 | 15 | 232,404 | 230,812 | -0.7% | -1.1% | -11.6% to +6.7% | not proven | not measured |
| how one function reaches another | time in tools in ms | 21 | 15 | 4,021 | 6,904 | +71.7% | +74.8% | +52.4% to +105.0% | slower | not measured |
| how one function reaches another | steps | 21 | 15 | 74.5 | 75.5 | +1.3% | +2.5% | -2.2% to +8.1% | not proven | not measured |
| how one function reaches another | tool calls | 21 | 15 | 55 | 54.5 | -0.9% | +1.0% | -4.5% to +9.0% | not proven | not measured |
| how one function reaches another | commands that asked the internet | 21 | 15 | 0.5 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 21 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 21 | 15 | 546,278 | 577,447 | +5.7% | +6.6% | +2.1% to +10.5% | more fresh input tokens | not measured |
| how one function reaches another | cached input tokens | 21 | 15 | 1,102,622 | 1,200,278 | +8.9% | +12.2% | +2.8% to +23.4% | more cached input tokens | not measured |
| how one function reaches another | output tokens | 21 | 15 | 27,464 | 27,368 | -0.3% | +0.4% | -7.1% to +8.4% | not proven | not measured |
| how one function reaches another | thinking tokens | 21 | 15 | 8,219 | 8,528 | +3.8% | +5.1% | -8.0% to +18.5% | not proven | not measured |

## Every item: cost in dollars

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 0.154698 | 0.135638 | 0.131035 |
| `act-breaks-2` | 0.169812 | 0.151347 | 0.121333 |
| `act-callers-1` | 0.142197 | 0.127273 | 0.138512 |
| `act-path` | 0.134009 | 0.121689 | 0.108795 |
| `act-path-2` | 0.121819 | 0.117945 | 0.104928 |
| `alacritty-breaks-1` | 0.119904 | 0.148823 | 0.12624 |
| `alacritty-breaks-2` | 0.155456 | 0.149028 | 0.138221 |
| `alacritty-callers-1` | 0.082 | 0.0895471 | 0.0875333 |
| `alacritty-callers-2` | 0.0870993 | 0.116264 | 0.0869494 |
| `alacritty-path` | 0.110281 | 0.130724 | 0.116229 |
| `code-server-breaks-2` | 0.132551 | 0.146138 | 0.112891 |
| `code-server-callers-2` | 0.0897321 | 0.0960475 | 0.0791695 |
| `code-server-path` | 0.11443 | 0.12519 | 0.0967753 |
| `code-server-path-2` | 0.108399 | 0.119317 | 0.079462 |
| `dive-breaks-1` | 0.122373 | 0.131283 | 0.100653 |
| `dive-breaks-2` | 0.155648 | 0.158394 | 0.132048 |
| `dive-path` | 0.100856 | 0.100393 | 0.0792742 |
| `dive-path-2` | 0.132119 | 0.136616 | 0.107545 |
| `etcd-breaks-2` | 0.11859 | 0.119384 | 0.110116 |
| `etcd-callers-1` | 0.102027 | 0.114765 | 0.1034 |
| `etcd-callers-2` | 0.102081 | 0.112766 | 0.102371 |
| `etcd-path` | 0.11891 | 0.131781 | 0.115737 |
| `etcd-path-2` | 0.11138 | 0.113244 | 0.0948925 |
| `fd-breaks-1` | 0.138916 | 0.123087 | 0.134447 |
| `fd-breaks-2` | 0.119395 | 0.130595 | 0.111089 |
| `fd-callers-1` | 0.137162 | 0.115431 | 0.111641 |
| `fd-path` | 0.143177 | 0.145839 | 0.122794 |
| `frp-breaks-1` | 0.129533 | 0.140568 | 0.0843926 |
| `frp-breaks-2` | 0.160388 | 0.15695 | 0.0966444 |
| `frp-callers-1` | 0.12343 | 0.131197 | 0.0983205 |
| `frp-path` | 0.15896 | 0.148583 | 0.120933 |
| `hugo-breaks-2` | 0.154425 | 0.177852 | 0.135418 |
| `hugo-callers-1` | 0.0976793 | 0.106585 | 0.108504 |
| `hugo-callers-2` | 0.109291 | 0.102085 | 0.0966811 |
| `hugo-path` | 0.116294 | 0.135342 | 0.0862569 |
| `lazydocker-breaks-1` | 0.123407 | 0.132307 | 0.104574 |
| `lazydocker-breaks-2` | 0.119497 | 0.136833 | 0.119221 |
| `lazydocker-callers-1` | 0.0906586 | 0.0876323 | 0.0793445 |
| `lazydocker-callers-2` | 0.0818906 | 0.086872 | 0.0855818 |
| `lazydocker-path` | 0.11049 | 0.114352 | 0.0875138 |
| `manim-breaks-1` | 0.133333 | 0.128156 | 0.102007 |
| `manim-breaks-2` | 0.113955 | 0.126867 | 0.0859274 |
| `manim-callers-1` | 0.137839 | 0.12043 | 0.108627 |
| `manim-callers-2` | 0.114797 | 0.115504 | 0.080784 |
| `manim-path` | 0.139469 | 0.146788 | 0.10661 |
| `tailwindcss-breaks-2` | 0.163104 | 0.158066 | 0.154544 |
| `tailwindcss-callers-1` | 0.132775 | 0.116849 | 0.0803435 |
| `tailwindcss-path` | 0.162294 | 0.158104 | 0.104978 |
| `tailwindcss-path-2` | 0.130738 | 0.155111 | 0.109564 |
| `tauri-breaks-1` | 0.182379 | 0.128591 | 0.111567 |
| `tauri-breaks-2` | 0.175165 | 0.176051 | 0.187645 |
| `tauri-path` | 0.129864 | 0.13586 | 0.145636 |
| `tauri-path-2` | 0.108746 | 0.123146 | 0.091417 |
| `vue-breaks-2` | 0.13927 | 0.14866 | 0.0982101 |
| `vue-callers-1` | 0.095289 | 0.107064 | 0.0970933 |
| `vue-callers-2` | 0.103158 | 0.10635 | 0.0848085 |
| `vue-path` | 0.0972468 | 0.107125 | 0.081543 |
| `whisper-breaks-1` | 0.124478 | 0.128135 | 0.0906064 |
| `whisper-breaks-2` | 0.110742 | 0.111943 | 0.094793 |
| `whisper-callers-1` | 0.0939075 | 0.100254 | 0.0961746 |
| `whisper-callers-2` | 0.11403 | 0.125957 | 0.097951 |
| `whisper-path` | 0.119632 | 0.121187 | 0.0810422 |
| `youtube-dl-breaks-1` | 0.122124 | 0.134841 | 0.101987 |
| `youtube-dl-breaks-2` | 0.136992 | 0.142574 | 0.140036 |
| `youtube-dl-callers-1` | 0.0913839 | 0.0871046 | 0.0862045 |
| `youtube-dl-callers-2` | 0.0881145 | 0.0972828 | 0.0953089 |
| `youtube-dl-path` | 0.100603 | 0.114862 | 0.0928279 |

## Every item: total time in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 25,198 | 13,360 | 18,836 |
| `act-breaks-2` | 23,600 | 16,785 | 17,808 |
| `act-callers-1` | 12,429 | 11,040 | 11,197 |
| `act-path` | 9,832 | 9,822 | 10,472 |
| `act-path-2` | 9,834 | 9,500 | 10,835 |
| `alacritty-breaks-1` | 13,245 | 13,314 | 25,244 |
| `alacritty-breaks-2` | 21,703 | 20,305 | 21,305 |
| `alacritty-callers-1` | 5,386 | 5,620 | 8,555 |
| `alacritty-callers-2` | 7,938 | 8,347 | 7,030 |
| `alacritty-path` | 9,898 | 12,258 | 17,084 |
| `code-server-breaks-2` | 15,154 | 14,414 | 16,652 |
| `code-server-callers-2` | 6,284 | 7,941 | 4,517 |
| `code-server-path` | 8,866 | 11,084 | 10,213 |
| `code-server-path-2` | 9,644 | 9,139 | 4,398 |
| `dive-breaks-1` | 14,506 | 13,650 | 13,846 |
| `dive-breaks-2` | 18,786 | 19,126 | 20,355 |
| `dive-path` | 5,765 | 6,429 | 4,220 |
| `dive-path-2` | 10,574 | 10,984 | 12,610 |
| `etcd-breaks-2` | 17,162 | 15,366 | 15,540 |
| `etcd-callers-1` | 10,384 | 11,042 | 11,420 |
| `etcd-callers-2` | 9,517 | 10,383 | 12,552 |
| `etcd-path` | 16,748 | 16,150 | 19,130 |
| `etcd-path-2` | 12,537 | 13,200 | 11,064 |
| `fd-breaks-1` | 11,947 | 12,038 | 22,250 |
| `fd-breaks-2` | 10,838 | 11,434 | 18,050 |
| `fd-callers-1` | 15,133 | 9,647 | 13,367 |
| `fd-path` | 14,306 | 13,893 | 18,725 |
| `frp-breaks-1` | 11,433 | 9,471 | 5,577 |
| `frp-breaks-2` | 24,380 | 18,737 | 10,972 |
| `frp-callers-1` | 11,494 | 11,654 | 11,210 |
| `frp-path` | 19,325 | 17,648 | 15,928 |
| `hugo-breaks-2` | 23,644 | 82,947 | 20,155 |
| `hugo-callers-1` | 9,576 | 10,854 | 15,134 |
| `hugo-callers-2` | 9,583 | 8,764 | 11,020 |
| `hugo-path` | 10,982 | 12,320 | 6,716 |
| `lazydocker-breaks-1` | 17,324 | 17,228 | 14,702 |
| `lazydocker-breaks-2` | 15,858 | 15,970 | 22,498 |
| `lazydocker-callers-1` | 6,452 | 5,272 | 4,556 |
| `lazydocker-callers-2` | 8,688 | 6,296 | 9,050 |
| `lazydocker-path` | 15,730 | 14,082 | 7,044 |
| `manim-breaks-1` | 17,536 | 14,092 | 13,366 |
| `manim-breaks-2` | 13,881 | 14,082 | 8,760 |
| `manim-callers-1` | 19,339 | 12,454 | 14,560 |
| `manim-callers-2` | 12,368 | 10,376 | 6,608 |
| `manim-path` | 15,946 | 13,470 | 12,034 |
| `tailwindcss-breaks-2` | 27,677 | 24,148 | 27,658 |
| `tailwindcss-callers-1` | 8,604 | 9,006 | 4,554 |
| `tailwindcss-path` | 11,724 | 12,798 | 11,581 |
| `tailwindcss-path-2` | 10,530 | 12,745 | 14,706 |
| `tauri-breaks-1` | 23,052 | 12,848 | 14,916 |
| `tauri-breaks-2` | 28,288 | 27,752 | 43,386 |
| `tauri-path` | 12,344 | 10,334 | 19,528 |
| `tauri-path-2` | 8,650 | 9,094 | 9,076 |
| `vue-breaks-2` | 17,506 | 20,286 | 11,874 |
| `vue-callers-1` | 8,355 | 10,584 | 10,881 |
| `vue-callers-2` | 8,070 | 8,593 | 6,156 |
| `vue-path` | 7,493 | 8,627 | 5,536 |
| `whisper-breaks-1` | 12,470 | 11,291 | 9,124 |
| `whisper-breaks-2` | 12,450 | 12,966 | 11,760 |
| `whisper-callers-1` | 7,770 | 9,148 | 11,015 |
| `whisper-callers-2` | 10,148 | 12,307 | 10,012 |
| `whisper-path` | 9,662 | 9,239 | 5,294 |
| `youtube-dl-breaks-1` | 12,170 | 14,749 | 13,582 |
| `youtube-dl-breaks-2` | 18,596 | 18,061 | 25,195 |
| `youtube-dl-callers-1` | 6,137 | 5,744 | 7,390 |
| `youtube-dl-callers-2` | 6,908 | 7,549 | 10,088 |
| `youtube-dl-path` | 11,769 | 12,174 | 10,155 |

## Every item: time waiting for the model in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 20,378 | 12,170 | 14,538 |
| `act-breaks-2` | 20,995 | 14,595 | 13,822 |
| `act-callers-1` | 11,794 | 10,429 | 9,572 |
| `act-path` | 9,252 | 9,149 | 8,598 |
| `act-path-2` | 8,976 | 8,766 | 7,412 |
| `alacritty-breaks-1` | 12,524 | 12,490 | 18,122 |
| `alacritty-breaks-2` | 20,815 | 19,450 | 18,282 |
| `alacritty-callers-1` | 4,748 | 4,991 | 5,659 |
| `alacritty-callers-2` | 6,538 | 7,498 | 5,154 |
| `alacritty-path` | 9,276 | 11,598 | 12,000 |
| `code-server-breaks-2` | 14,309 | 13,688 | 13,674 |
| `code-server-callers-2` | 5,758 | 7,406 | 3,362 |
| `code-server-path` | 7,969 | 10,016 | 7,508 |
| `code-server-path-2` | 9,117 | 8,520 | 3,033 |
| `dive-breaks-1` | 13,844 | 12,942 | 11,417 |
| `dive-breaks-2` | 16,864 | 16,432 | 14,970 |
| `dive-path` | 5,146 | 5,660 | 2,926 |
| `dive-path-2` | 9,828 | 10,202 | 9,312 |
| `etcd-breaks-2` | 15,506 | 14,441 | 12,572 |
| `etcd-callers-1` | 8,696 | 10,350 | 7,984 |
| `etcd-callers-2` | 8,226 | 9,238 | 7,762 |
| `etcd-path` | 13,562 | 13,098 | 12,647 |
| `etcd-path-2` | 9,792 | 11,210 | 8,272 |
| `fd-breaks-1` | 11,177 | 11,128 | 16,270 |
| `fd-breaks-2` | 10,076 | 10,604 | 12,568 |
| `fd-callers-1` | 14,260 | 8,766 | 9,208 |
| `fd-path` | 13,732 | 13,101 | 13,307 |
| `frp-breaks-1` | 10,464 | 8,540 | 4,412 |
| `frp-breaks-2` | 21,942 | 17,016 | 7,959 |
| `frp-callers-1` | 9,250 | 9,852 | 6,250 |
| `frp-path` | 17,840 | 15,118 | 11,502 |
| `hugo-breaks-2` | 21,218 | 21,577 | 15,628 |
| `hugo-callers-1` | 8,248 | 9,566 | 10,486 |
| `hugo-callers-2` | 8,274 | 7,978 | 8,229 |
| `hugo-path` | 10,056 | 11,574 | 3,485 |
| `lazydocker-breaks-1` | 14,442 | 15,383 | 11,203 |
| `lazydocker-breaks-2` | 12,552 | 14,424 | 13,758 |
| `lazydocker-callers-1` | 5,842 | 4,599 | 2,931 |
| `lazydocker-callers-2` | 4,731 | 4,448 | 4,695 |
| `lazydocker-path` | 15,005 | 13,350 | 5,333 |
| `manim-breaks-1` | 16,904 | 13,283 | 10,504 |
| `manim-breaks-2` | 13,272 | 13,270 | 7,343 |
| `manim-callers-1` | 18,786 | 11,880 | 12,470 |
| `manim-callers-2` | 11,443 | 9,598 | 4,695 |
| `manim-path` | 15,307 | 12,748 | 10,022 |
| `tailwindcss-breaks-2` | 26,436 | 22,790 | 21,270 |
| `tailwindcss-callers-1` | 7,944 | 8,402 | 3,382 |
| `tailwindcss-path` | 11,083 | 11,535 | 8,613 |
| `tailwindcss-path-2` | 9,944 | 11,948 | 11,450 |
| `tauri-breaks-1` | 22,068 | 11,684 | 11,378 |
| `tauri-breaks-2` | 26,388 | 26,549 | 33,796 |
| `tauri-path` | 11,760 | 9,728 | 14,865 |
| `tauri-path-2` | 8,064 | 8,512 | 6,433 |
| `vue-breaks-2` | 16,652 | 19,038 | 9,957 |
| `vue-callers-1` | 7,838 | 9,770 | 8,188 |
| `vue-callers-2` | 7,568 | 7,916 | 4,688 |
| `vue-path` | 6,691 | 7,888 | 3,868 |
| `whisper-breaks-1` | 11,879 | 10,638 | 7,214 |
| `whisper-breaks-2` | 11,890 | 12,220 | 10,280 |
| `whisper-callers-1` | 7,000 | 8,338 | 8,430 |
| `whisper-callers-2` | 9,524 | 11,512 | 7,990 |
| `whisper-path` | 9,038 | 8,636 | 3,899 |
| `youtube-dl-breaks-1` | 11,644 | 14,035 | 11,222 |
| `youtube-dl-breaks-2` | 17,686 | 17,082 | 20,465 |
| `youtube-dl-callers-1` | 5,429 | 5,166 | 5,290 |
| `youtube-dl-callers-2` | 6,265 | 6,929 | 7,016 |
| `youtube-dl-path` | 10,864 | 11,352 | 8,048 |

## Every item: time waiting for the first token in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 5,586 | 3,056 | 3,392 |
| `act-breaks-2` | 6,360 | 3,686 | 2,966 |
| `act-callers-1` | 3,382 | 3,104 | 2,592 |
| `act-path` | 2,586 | 2,514 | 2,410 |
| `act-path-2` | 2,518 | 2,480 | 2,216 |
| `alacritty-breaks-1` | 3,977 | 3,898 | 5,881 |
| `alacritty-breaks-2` | 5,254 | 4,534 | 4,447 |
| `alacritty-callers-1` | 1,920 | 1,685 | 2,806 |
| `alacritty-callers-2` | 2,576 | 2,704 | 2,110 |
| `alacritty-path` | 4,032 | 3,511 | 5,024 |
| `code-server-breaks-2` | 4,480 | 4,149 | 4,254 |
| `code-server-callers-2` | 3,002 | 2,580 | 1,830 |
| `code-server-path` | 2,584 | 3,030 | 2,818 |
| `code-server-path-2` | 2,554 | 2,590 | 1,638 |
| `dive-breaks-1` | 4,885 | 4,027 | 3,416 |
| `dive-breaks-2` | 4,947 | 4,696 | 4,418 |
| `dive-path` | 2,576 | 2,953 | 1,760 |
| `dive-path-2` | 2,774 | 3,106 | 3,546 |
| `etcd-breaks-2` | 3,472 | 3,062 | 3,048 |
| `etcd-callers-1` | 2,860 | 2,663 | 2,666 |
| `etcd-callers-2` | 3,126 | 3,155 | 3,590 |
| `etcd-path` | 3,482 | 3,839 | 4,133 |
| `etcd-path-2` | 3,534 | 3,477 | 2,618 |
| `fd-breaks-1` | 3,463 | 3,295 | 5,995 |
| `fd-breaks-2` | 3,090 | 3,484 | 4,148 |
| `fd-callers-1` | 4,048 | 2,768 | 3,972 |
| `fd-path` | 4,123 | 4,531 | 4,652 |
| `frp-breaks-1` | 5,072 | 3,815 | 2,195 |
| `frp-breaks-2` | 6,936 | 5,719 | 2,206 |
| `frp-callers-1` | 3,141 | 3,082 | 2,752 |
| `frp-path` | 6,013 | 5,380 | 3,743 |
| `hugo-breaks-2` | 4,290 | 4,746 | 3,176 |
| `hugo-callers-1` | 2,681 | 3,056 | 3,698 |
| `hugo-callers-2` | 2,944 | 3,034 | 3,011 |
| `hugo-path` | 3,178 | 4,172 | 1,960 |
| `lazydocker-breaks-1` | 3,456 | 3,610 | 2,636 |
| `lazydocker-breaks-2` | 3,476 | 4,500 | 5,100 |
| `lazydocker-callers-1` | 2,475 | 1,942 | 1,758 |
| `lazydocker-callers-2` | 2,131 | 2,122 | 2,163 |
| `lazydocker-path` | 4,910 | 3,714 | 2,504 |
| `manim-breaks-1` | 4,435 | 3,984 | 3,666 |
| `manim-breaks-2` | 4,373 | 4,489 | 1,666 |
| `manim-callers-1` | 4,228 | 3,044 | 3,192 |
| `manim-callers-2` | 3,820 | 3,602 | 1,929 |
| `manim-path` | 3,731 | 4,054 | 3,230 |
| `tailwindcss-breaks-2` | 5,696 | 4,967 | 5,291 |
| `tailwindcss-callers-1` | 2,711 | 2,628 | 1,584 |
| `tailwindcss-path` | 3,828 | 3,722 | 3,602 |
| `tailwindcss-path-2` | 2,531 | 3,363 | 3,876 |
| `tauri-breaks-1` | 4,866 | 3,691 | 3,783 |
| `tauri-breaks-2` | 6,244 | 7,420 | 9,137 |
| `tauri-path` | 3,388 | 2,904 | 4,751 |
| `tauri-path-2` | 2,250 | 2,552 | 2,624 |
| `vue-breaks-2` | 3,962 | 4,690 | 2,531 |
| `vue-callers-1` | 3,080 | 3,066 | 2,580 |
| `vue-callers-2` | 2,526 | 2,535 | 2,162 |
| `vue-path` | 2,455 | 2,801 | 2,342 |
| `whisper-breaks-1` | 3,378 | 3,024 | 2,588 |
| `whisper-breaks-2` | 3,309 | 3,237 | 2,526 |
| `whisper-callers-1` | 2,076 | 2,110 | 2,346 |
| `whisper-callers-2` | 2,844 | 2,960 | 2,542 |
| `whisper-path` | 2,444 | 2,478 | 1,636 |
| `youtube-dl-breaks-1` | 3,567 | 5,244 | 3,452 |
| `youtube-dl-breaks-2` | 2,999 | 2,997 | 4,226 |
| `youtube-dl-callers-1` | 2,232 | 2,438 | 3,001 |
| `youtube-dl-callers-2` | 2,666 | 2,608 | 3,076 |
| `youtube-dl-path` | 3,068 | 4,433 | 2,819 |

## Every item: time of the model at work in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 14,814 | 9,169 | 11,178 |
| `act-breaks-2` | 15,636 | 11,025 | 10,942 |
| `act-callers-1` | 8,416 | 7,310 | 6,967 |
| `act-path` | 6,668 | 6,698 | 6,256 |
| `act-path-2` | 6,496 | 6,283 | 5,259 |
| `alacritty-breaks-1` | 8,644 | 8,586 | 12,204 |
| `alacritty-breaks-2` | 15,598 | 14,908 | 13,821 |
| `alacritty-callers-1` | 2,920 | 3,322 | 2,856 |
| `alacritty-callers-2` | 4,559 | 4,810 | 3,070 |
| `alacritty-path` | 5,316 | 8,063 | 6,970 |
| `code-server-breaks-2` | 10,044 | 9,530 | 9,420 |
| `code-server-callers-2` | 2,726 | 4,826 | 1,538 |
| `code-server-path` | 5,386 | 7,022 | 4,730 |
| `code-server-path-2` | 6,560 | 5,934 | 1,406 |
| `dive-breaks-1` | 8,944 | 8,921 | 8,014 |
| `dive-breaks-2` | 12,192 | 11,850 | 10,640 |
| `dive-path` | 2,577 | 2,724 | 1,179 |
| `dive-path-2` | 7,070 | 7,102 | 5,774 |
| `etcd-breaks-2` | 12,961 | 11,371 | 9,520 |
| `etcd-callers-1` | 6,540 | 7,684 | 5,308 |
| `etcd-callers-2` | 5,304 | 6,098 | 4,188 |
| `etcd-path` | 11,761 | 9,330 | 8,511 |
| `etcd-path-2` | 7,719 | 8,632 | 6,484 |
| `fd-breaks-1` | 7,694 | 7,897 | 10,264 |
| `fd-breaks-2` | 7,032 | 7,130 | 8,426 |
| `fd-callers-1` | 10,179 | 6,050 | 5,228 |
| `fd-path` | 9,596 | 8,573 | 8,654 |
| `frp-breaks-1` | 5,513 | 4,723 | 2,226 |
| `frp-breaks-2` | 15,260 | 11,331 | 5,844 |
| `frp-callers-1` | 6,638 | 7,080 | 3,568 |
| `frp-path` | 11,973 | 9,818 | 7,843 |
| `hugo-breaks-2` | 18,238 | 16,832 | 12,440 |
| `hugo-callers-1` | 6,008 | 6,502 | 6,768 |
| `hugo-callers-2` | 5,994 | 4,942 | 5,244 |
| `hugo-path` | 7,111 | 7,448 | 1,544 |
| `lazydocker-breaks-1` | 12,276 | 11,801 | 8,596 |
| `lazydocker-breaks-2` | 10,806 | 10,422 | 8,808 |
| `lazydocker-callers-1` | 3,443 | 2,668 | 1,172 |
| `lazydocker-callers-2` | 4,846 | 2,492 | 3,334 |
| `lazydocker-path` | 10,237 | 9,640 | 2,856 |
| `manim-breaks-1` | 12,448 | 9,290 | 6,849 |
| `manim-breaks-2` | 8,882 | 8,816 | 5,746 |
| `manim-callers-1` | 14,534 | 8,836 | 9,272 |
| `manim-callers-2` | 7,692 | 6,016 | 2,766 |
| `manim-path` | 11,607 | 8,742 | 6,772 |
| `tailwindcss-breaks-2` | 20,727 | 17,852 | 15,963 |
| `tailwindcss-callers-1` | 5,270 | 5,802 | 1,824 |
| `tailwindcss-path` | 7,228 | 7,913 | 5,070 |
| `tailwindcss-path-2` | 7,418 | 8,594 | 7,594 |
| `tauri-breaks-1` | 17,274 | 8,064 | 7,578 |
| `tauri-breaks-2` | 20,637 | 19,218 | 24,804 |
| `tauri-path` | 8,418 | 6,836 | 10,114 |
| `tauri-path-2` | 5,860 | 5,965 | 3,818 |
| `vue-breaks-2` | 12,725 | 14,342 | 7,435 |
| `vue-callers-1` | 4,766 | 6,734 | 5,633 |
| `vue-callers-2` | 5,034 | 5,381 | 2,530 |
| `vue-path` | 4,355 | 5,130 | 1,568 |
| `whisper-breaks-1` | 8,496 | 7,610 | 4,625 |
| `whisper-breaks-2` | 8,584 | 8,998 | 7,760 |
| `whisper-callers-1` | 4,992 | 6,255 | 6,104 |
| `whisper-callers-2` | 6,690 | 8,554 | 5,444 |
| `whisper-path` | 6,629 | 6,174 | 2,302 |
| `youtube-dl-breaks-1` | 8,090 | 8,781 | 7,765 |
| `youtube-dl-breaks-2` | 14,816 | 14,088 | 16,281 |
| `youtube-dl-callers-1` | 3,220 | 2,730 | 2,296 |
| `youtube-dl-callers-2` | 3,606 | 4,327 | 3,943 |
| `youtube-dl-path` | 7,938 | 6,962 | 5,285 |

## Every item: rest of the time in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 967.5 | 866.5 | 934.5 |
| `act-breaks-2` | 532.5 | 578.5 | 590 |
| `act-callers-1` | 431 | 424.5 | 447 |
| `act-path` | 464.5 | 470 | 468 |
| `act-path-2` | 654.5 | 552.5 | 546.5 |
| `alacritty-breaks-1` | 467 | 595 | 524.5 |
| `alacritty-breaks-2` | 524.5 | 513.5 | 993.5 |
| `alacritty-callers-1` | 447 | 442.5 | 557 |
| `alacritty-callers-2` | 720.5 | 624 | 605.5 |
| `alacritty-path` | 472 | 487 | 447 |
| `code-server-breaks-2` | 481.5 | 507.5 | 451 |
| `code-server-callers-2` | 460.5 | 417.5 | 419.5 |
| `code-server-path` | 469 | 555.5 | 542 |
| `code-server-path-2` | 452 | 447.5 | 458 |
| `dive-breaks-1` | 459.5 | 458.5 | 471 |
| `dive-breaks-2` | 830 | 757.5 | 1,102 |
| `dive-path` | 532.5 | 597 | 670.5 |
| `dive-path-2` | 547.5 | 640 | 648.5 |
| `etcd-breaks-2` | 456 | 672 | 491.5 |
| `etcd-callers-1` | 563 | 483 | 525 |
| `etcd-callers-2` | 664.5 | 602 | 612.5 |
| `etcd-path` | 875 | 1,900 | 768.5 |
| `etcd-path-2` | 886.5 | 471.5 | 543.5 |
| `fd-breaks-1` | 703 | 618.5 | 640.5 |
| `fd-breaks-2` | 605 | 583.5 | 626.5 |
| `fd-callers-1` | 709 | 638 | 691 |
| `fd-path` | 494 | 524 | 478 |
| `frp-breaks-1` | 550.5 | 711.5 | 429 |
| `frp-breaks-2` | 1,082 | 584.5 | 877 |
| `frp-callers-1` | 946.5 | 1,040 | 687.5 |
| `frp-path` | 820 | 1,100 | 909 |
| `hugo-breaks-2` | 627.5 | 630.5 | 523 |
| `hugo-callers-1` | 565.5 | 844.5 | 555.5 |
| `hugo-callers-2` | 475.5 | 492 | 487.5 |
| `hugo-path` | 538 | 440.5 | 472 |
| `lazydocker-breaks-1` | 1,332 | 1,195 | 968.5 |
| `lazydocker-breaks-2` | 652.5 | 672 | 567.5 |
| `lazydocker-callers-1` | 418.5 | 546.5 | 537 |
| `lazydocker-callers-2` | 769.5 | 771 | 582 |
| `lazydocker-path` | 435.5 | 464 | 439 |
| `manim-breaks-1` | 503.5 | 428.5 | 449.5 |
| `manim-breaks-2` | 437 | 438.5 | 487.5 |
| `manim-callers-1` | 441.5 | 416.5 | 411 |
| `manim-callers-2` | 683.5 | 558.5 | 493.5 |
| `manim-path` | 485 | 457 | 485 |
| `tailwindcss-breaks-2` | 1,011 | 886 | 822 |
| `tailwindcss-callers-1` | 516.5 | 429.5 | 435 |
| `tailwindcss-path` | 429.5 | 900.5 | 994.5 |
| `tailwindcss-path-2` | 509.5 | 507 | 763.5 |
| `tauri-breaks-1` | 636 | 790.5 | 554 |
| `tauri-breaks-2` | 531.5 | 548 | 608.5 |
| `tauri-path` | 463 | 453 | 445.5 |
| `tauri-path-2` | 460.5 | 425.5 | 416.5 |
| `vue-breaks-2` | 571.5 | 815.5 | 458.5 |
| `vue-callers-1` | 438 | 493 | 534.5 |
| `vue-callers-2` | 435.5 | 532 | 512.5 |
| `vue-path` | 531.5 | 495 | 498.5 |
| `whisper-breaks-1` | 454 | 425.5 | 448.5 |
| `whisper-breaks-2` | 475.5 | 461 | 456 |
| `whisper-callers-1` | 518 | 478 | 474 |
| `whisper-callers-2` | 478 | 494.5 | 430.5 |
| `whisper-path` | 525 | 464.5 | 449.5 |
| `youtube-dl-breaks-1` | 430 | 454 | 441 |
| `youtube-dl-breaks-2` | 495 | 635 | 467.5 |
| `youtube-dl-callers-1` | 590.5 | 440.5 | 448 |
| `youtube-dl-callers-2` | 489.5 | 452.5 | 431 |
| `youtube-dl-path` | 607 | 545 | 522 |

## Every item: requests

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 6.5 | 3.5 | 4 |
| `act-breaks-2` | 7.5 | 4.5 | 3.5 |
| `act-callers-1` | 4 | 3.5 | 3 |
| `act-path` | 3 | 3 | 3 |
| `act-path-2` | 3 | 3 | 2.5 |
| `alacritty-breaks-1` | 4 | 3.5 | 6 |
| `alacritty-breaks-2` | 5.5 | 5 | 5 |
| `alacritty-callers-1` | 2 | 2 | 3.5 |
| `alacritty-callers-2` | 3 | 3 | 2.5 |
| `alacritty-path` | 3.5 | 3.5 | 5 |
| `code-server-breaks-2` | 4.5 | 4.5 | 5 |
| `code-server-callers-2` | 3 | 3 | 2 |
| `code-server-path` | 3.5 | 3.5 | 3.5 |
| `code-server-path-2` | 3 | 3 | 2 |
| `dive-breaks-1` | 4.5 | 4 | 3.5 |
| `dive-breaks-2` | 5 | 4.5 | 4.5 |
| `dive-path` | 3 | 3 | 2 |
| `dive-path-2` | 3 | 3 | 4 |
| `etcd-breaks-2` | 3.5 | 3 | 3 |
| `etcd-callers-1` | 3 | 3 | 3 |
| `etcd-callers-2` | 3.5 | 3.5 | 4 |
| `etcd-path` | 3.5 | 3.5 | 4 |
| `etcd-path-2` | 3.5 | 3.5 | 2.5 |
| `fd-breaks-1` | 3.5 | 3.5 | 6.5 |
| `fd-breaks-2` | 3.5 | 4 | 4.5 |
| `fd-callers-1` | 4.5 | 3 | 4 |
| `fd-path` | 3.5 | 4 | 4.5 |
| `frp-breaks-1` | 5 | 4 | 2 |
| `frp-breaks-2` | 7 | 6 | 2.5 |
| `frp-callers-1` | 3 | 3 | 3 |
| `frp-path` | 5.5 | 5.5 | 4 |
| `hugo-breaks-2` | 4.5 | 5 | 3.5 |
| `hugo-callers-1` | 3 | 3.5 | 4 |
| `hugo-callers-2` | 3 | 3 | 3 |
| `hugo-path` | 3.5 | 4 | 2 |
| `lazydocker-breaks-1` | 4 | 4 | 3 |
| `lazydocker-breaks-2` | 4 | 5 | 6 |
| `lazydocker-callers-1` | 3 | 2.5 | 2 |
| `lazydocker-callers-2` | 2.5 | 2.5 | 2.5 |
| `lazydocker-path` | 5 | 4.5 | 2.5 |
| `manim-breaks-1` | 5.5 | 4.5 | 4 |
| `manim-breaks-2` | 5 | 5 | 2 |
| `manim-callers-1` | 5 | 3.5 | 3.5 |
| `manim-callers-2` | 4 | 3.5 | 2 |
| `manim-path` | 4.5 | 4 | 3.5 |
| `tailwindcss-breaks-2` | 6.5 | 5.5 | 6 |
| `tailwindcss-callers-1` | 3 | 3 | 2 |
| `tailwindcss-path` | 4.5 | 4 | 3.5 |
| `tailwindcss-path-2` | 3 | 4 | 4.5 |
| `tauri-breaks-1` | 6 | 4.5 | 4.5 |
| `tauri-breaks-2` | 6 | 7 | 8.5 |
| `tauri-path` | 4 | 3.5 | 5.5 |
| `tauri-path-2` | 3 | 3 | 3 |
| `vue-breaks-2` | 4.5 | 5 | 3 |
| `vue-callers-1` | 3 | 3.5 | 3 |
| `vue-callers-2` | 3 | 3 | 2.5 |
| `vue-path` | 3 | 3.5 | 2 |
| `whisper-breaks-1` | 3.5 | 3.5 | 3 |
| `whisper-breaks-2` | 3.5 | 3.5 | 2.5 |
| `whisper-callers-1` | 2.5 | 2.5 | 3 |
| `whisper-callers-2` | 3.5 | 3.5 | 3 |
| `whisper-path` | 3 | 3 | 2 |
| `youtube-dl-breaks-1` | 3.5 | 5 | 3.5 |
| `youtube-dl-breaks-2` | 3 | 3 | 4.5 |
| `youtube-dl-callers-1` | 2.5 | 2.5 | 3 |
| `youtube-dl-callers-2` | 2.5 | 2.5 | 4 |
| `youtube-dl-path` | 3 | 3.5 | 2.5 |

## Every item: reasoning calls

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 4.5 | 2.5 | 2.5 |
| `act-breaks-2` | 5 | 3 | 2.5 |
| `act-callers-1` | 3 | 2.5 | 2 |
| `act-path` | 1.5 | 2 | 2 |
| `act-path-2` | 1.5 | 2 | 1.5 |
| `alacritty-breaks-1` | 3 | 2.5 | 5 |
| `alacritty-breaks-2` | 3 | 3.5 | 4 |
| `alacritty-callers-1` | 1 | 1 | 1.5 |
| `alacritty-callers-2` | 2 | 2 | 1.5 |
| `alacritty-path` | 1 | 2.5 | 4 |
| `code-server-breaks-2` | 3 | 3 | 3 |
| `code-server-callers-2` | 1.5 | 2 | 1 |
| `code-server-path` | 2 | 2.5 | 2.5 |
| `code-server-path-2` | 1 | 2 | 1 |
| `dive-breaks-1` | 3.5 | 3 | 1.5 |
| `dive-breaks-2` | 3.5 | 3.5 | 3.5 |
| `dive-path` | 1 | 2 | 1 |
| `dive-path-2` | 1.5 | 2 | 3 |
| `etcd-breaks-2` | 2.5 | 2 | 1.5 |
| `etcd-callers-1` | 1.5 | 1.5 | 2 |
| `etcd-callers-2` | 2 | 2.5 | 2.5 |
| `etcd-path` | 1.5 | 2.5 | 2.5 |
| `etcd-path-2` | 2 | 2.5 | 1.5 |
| `fd-breaks-1` | 1.5 | 2.5 | 5 |
| `fd-breaks-2` | 1.5 | 3 | 3.5 |
| `fd-callers-1` | 3 | 2 | 3 |
| `fd-path` | 2 | 3 | 3.5 |
| `frp-breaks-1` | 4 | 3 | 1 |
| `frp-breaks-2` | 5.5 | 4.5 | 1.5 |
| `frp-callers-1` | 2 | 2 | 1.5 |
| `frp-path` | 3 | 3 | 2.5 |
| `hugo-breaks-2` | 3.5 | 3.5 | 2 |
| `hugo-callers-1` | 2 | 2.5 | 3 |
| `hugo-callers-2` | 2 | 2 | 1.5 |
| `hugo-path` | 1.5 | 2.5 | 1 |
| `lazydocker-breaks-1` | 2.5 | 3 | 2 |
| `lazydocker-breaks-2` | 3 | 4 | 4 |
| `lazydocker-callers-1` | 1 | 1.5 | 0.5 |
| `lazydocker-callers-2` | 1.5 | 1.5 | 1.5 |
| `lazydocker-path` | 3 | 3 | 1 |
| `manim-breaks-1` | 4 | 3.5 | 3 |
| `manim-breaks-2` | 3 | 4 | 1 |
| `manim-callers-1` | 3 | 2.5 | 2.5 |
| `manim-callers-2` | 2 | 2.5 | 0.5 |
| `manim-path` | 2.5 | 3 | 1.5 |
| `tailwindcss-breaks-2` | 5.5 | 4.5 | 4 |
| `tailwindcss-callers-1` | 2 | 2 | 1 |
| `tailwindcss-path` | 1.5 | 3 | 2.5 |
| `tailwindcss-path-2` | 1.5 | 2.5 | 3.5 |
| `tauri-breaks-1` | 3.5 | 3 | 2.5 |
| `tauri-breaks-2` | 4.5 | 6 | 7.5 |
| `tauri-path` | 2 | 2.5 | 4 |
| `tauri-path-2` | 1.5 | 1.5 | 2 |
| `vue-breaks-2` | 3.5 | 4 | 2 |
| `vue-callers-1` | 1 | 2.5 | 1.5 |
| `vue-callers-2` | 2 | 2 | 1.5 |
| `vue-path` | 1 | 2 | 0.5 |
| `whisper-breaks-1` | 2 | 2.5 | 2 |
| `whisper-breaks-2` | 2 | 2.5 | 1.5 |
| `whisper-callers-1` | 1 | 1.5 | 2 |
| `whisper-callers-2` | 2 | 2.5 | 1.5 |
| `whisper-path` | 1.5 | 2 | 1 |
| `youtube-dl-breaks-1` | 2 | 3 | 2.5 |
| `youtube-dl-breaks-2` | 1 | 2 | 2.5 |
| `youtube-dl-callers-1` | 1.5 | 1.5 | 2 |
| `youtube-dl-callers-2` | 1.5 | 1.5 | 2 |
| `youtube-dl-path` | 1 | 2.5 | 1.5 |

## Every item: tokens from the cache in percent

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 76.4633 | 61.806 | 64.9226 |
| `act-breaks-2` | 80.4786 | 73.2419 | 68.5139 |
| `act-callers-1` | 69.9256 | 67.4518 | 57.9642 |
| `act-path` | 57.9576 | 61.9794 | 64.3263 |
| `act-path-2` | 61.3891 | 63.0579 | 56.3932 |
| `alacritty-breaks-1` | 70.8497 | 63.52 | 80.4604 |
| `alacritty-breaks-2` | 76.733 | 74.8939 | 76.3399 |
| `alacritty-callers-1` | 48.2098 | 47.292 | 70.1276 |
| `alacritty-callers-2` | 60.902 | 61.761 | 56.8887 |
| `alacritty-path` | 65.4696 | 65.0327 | 75.3005 |
| `code-server-breaks-2` | 72.6275 | 72.2479 | 74.1215 |
| `code-server-callers-2` | 63.9511 | 60.6662 | 49.7241 |
| `code-server-path` | 64.7027 | 64.5973 | 63.6807 |
| `code-server-path-2` | 60.6921 | 60.4941 | 49.6571 |
| `dive-breaks-1` | 73.5974 | 70.534 | 68.9175 |
| `dive-breaks-2` | 75.4437 | 72.1009 | 71.4199 |
| `dive-path` | 61.6613 | 63.2504 | 49.619 |
| `dive-path-2` | 56.4798 | 57.4738 | 71.8606 |
| `etcd-breaks-2` | 67.4035 | 63.2301 | 60.2596 |
| `etcd-callers-1` | 62.571 | 61.7119 | 63.3588 |
| `etcd-callers-2` | 67.7936 | 67.166 | 65.7556 |
| `etcd-path` | 67.0872 | 65.3594 | 70.4688 |
| `etcd-path-2` | 67.4968 | 68.0043 | 56.8185 |
| `fd-breaks-1` | 61.168 | 64.7472 | 81.9442 |
| `fd-breaks-2` | 63.3895 | 69.0353 | 74.9729 |
| `fd-callers-1` | 64.1227 | 62.4029 | 70.0578 |
| `fd-path` | 63.0411 | 67.8291 | 72.9885 |
| `frp-breaks-1` | 72.2647 | 68.2379 | 49.7098 |
| `frp-breaks-2` | 82.0979 | 78.2685 | 56.6096 |
| `frp-callers-1` | 58.093 | 57.9969 | 60.8763 |
| `frp-path` | 72.2832 | 66.7005 | 64.5599 |
| `hugo-breaks-2` | 72.935 | 70.0934 | 60.5854 |
| `hugo-callers-1` | 64.4529 | 68.8885 | 73.0107 |
| `hugo-callers-2` | 62.8062 | 64.3122 | 61.4763 |
| `hugo-path` | 66.1141 | 70.1356 | 49.305 |
| `lazydocker-breaks-1` | 71.0966 | 70.3001 | 60.3235 |
| `lazydocker-breaks-2` | 69.7238 | 76.2658 | 80.8588 |
| `lazydocker-callers-1` | 63.9313 | 56.6734 | 49.7516 |
| `lazydocker-callers-2` | 57.3982 | 57.0534 | 57.2861 |
| `lazydocker-path` | 77.5149 | 75.3783 | 57.3382 |
| `manim-breaks-1` | 76.287 | 74.1046 | 73.0437 |
| `manim-breaks-2` | 76.1363 | 75.991 | 49.6603 |
| `manim-callers-1` | 74.5375 | 66.576 | 63.2311 |
| `manim-callers-2` | 68.72 | 66.754 | 49.7207 |
| `manim-path` | 71.4424 | 66.7505 | 62.5827 |
| `tailwindcss-breaks-2` | 80.3326 | 76.5874 | 78.4817 |
| `tailwindcss-callers-1` | 59.4612 | 61.2689 | 49.5626 |
| `tailwindcss-path` | 69.9638 | 65.5699 | 62.9764 |
| `tailwindcss-path-2` | 57.6877 | 64.823 | 74.837 |
| `tauri-breaks-1` | 72.5181 | 74.2581 | 72.6729 |
| `tauri-breaks-2` | 78.3066 | 82.5095 | 84.981 |
| `tauri-path` | 69.1563 | 64.3642 | 77.2577 |
| `tauri-path-2` | 61.0426 | 58.8362 | 65.0419 |
| `vue-breaks-2` | 71.8811 | 75.4221 | 64.4588 |
| `vue-callers-1` | 63.2554 | 67.5067 | 60.6866 |
| `vue-callers-2` | 61.2605 | 59.1872 | 57.376 |
| `vue-path` | 62.3834 | 67.5511 | 49.2996 |
| `whisper-breaks-1` | 64.5386 | 64.9863 | 61.5764 |
| `whisper-breaks-2` | 65.7575 | 67.3079 | 56.5693 |
| `whisper-callers-1` | 54.6431 | 54.6501 | 64.3762 |
| `whisper-callers-2` | 66.5546 | 65.1743 | 60.4669 |
| `whisper-path` | 59.884 | 56.5389 | 49.5866 |
| `youtube-dl-breaks-1` | 65.8965 | 74.9064 | 68.5817 |
| `youtube-dl-breaks-2` | 56.8136 | 56.824 | 72.3465 |
| `youtube-dl-callers-1` | 54.3582 | 56.8287 | 65.5278 |
| `youtube-dl-callers-2` | 55.9641 | 55.0805 | 73.6114 |
| `youtube-dl-path` | 62.9295 | 67.1796 | 56.5639 |

## Every item: tokens from the cache after the first request in percent

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 94.5848 | 90.4106 | 95.1815 |
| `act-breaks-2` | 94.2001 | 90.3865 | 94.3296 |
| `act-callers-1` | 90.537 | 91.6252 | 89.3466 |
| `act-path` | 81.1851 | 88.7864 | 94.3922 |
| `act-path-2` | 86.6602 | 90.5744 | 94.8943 |
| `alacritty-breaks-1` | 89.4117 | 80.8026 | 94.8713 |
| `alacritty-breaks-2` | 89.0425 | 89.4083 | 91.6672 |
| `alacritty-callers-1` | 93.0966 | 89.7333 | 98.2114 |
| `alacritty-callers-2` | 95.162 | 85.6622 | 96.4475 |
| `alacritty-path` | 87.4856 | 85.4118 | 93.0206 |
| `code-server-breaks-2` | 88.3388 | 87.0089 | 95.9442 |
| `code-server-callers-2` | 93.2866 | 94.9845 | 98.9132 |
| `code-server-path` | 85.6822 | 85.4758 | 96.6126 |
| `code-server-path-2` | 85.9323 | 83.7819 | 98.6482 |
| `dive-breaks-1` | 90.3772 | 88.2731 | 95.8634 |
| `dive-breaks-2` | 87.5014 | 85.6127 | 91.8805 |
| `dive-path` | 86.9187 | 90.0453 | 98.498 |
| `dive-path-2` | 76.4794 | 78.334 | 93.1625 |
| `etcd-breaks-2` | 90.8631 | 89.8615 | 93.7963 |
| `etcd-callers-1` | 90.7388 | 88.4754 | 92.4922 |
| `etcd-callers-2` | 92.6758 | 91.0629 | 97.2796 |
| `etcd-path` | 90.1057 | 86.4936 | 93.9055 |
| `etcd-path-2` | 91.3332 | 92.6998 | 96.0649 |
| `fd-breaks-1` | 78.7666 | 85.8053 | 94.2239 |
| `fd-breaks-2` | 83.7937 | 86.7285 | 94.7047 |
| `fd-callers-1` | 88.622 | 86.1365 | 93.5992 |
| `fd-path` | 80.1815 | 84.8366 | 90.983 |
| `frp-breaks-1` | 87.6998 | 84.8355 | 98.8561 |
| `frp-breaks-2` | 92.4214 | 90.6669 | 95.7255 |
| `frp-callers-1` | 89.4503 | 88.9457 | 95.9062 |
| `frp-path` | 88.2279 | 91.9233 | 94.8865 |
| `hugo-breaks-2` | 88.4144 | 84.822 | 89.5071 |
| `hugo-callers-1` | 94.5244 | 94.9265 | 95.4218 |
| `hugo-callers-2` | 88.8417 | 93.8929 | 97.5965 |
| `hugo-path` | 88.7152 | 88.1751 | 97.2689 |
| `lazydocker-breaks-1` | 90.5373 | 89.4494 | 94.8563 |
| `lazydocker-breaks-2` | 89.5618 | 91.3647 | 95.7184 |
| `lazydocker-callers-1` | 93.3539 | 95.5852 | 99.0219 |
| `lazydocker-callers-2` | 96.9141 | 95.8815 | 97.0634 |
| `lazydocker-path` | 95.8114 | 94.5941 | 97.2313 |
| `manim-breaks-1` | 91.1669 | 90.9372 | 95.491 |
| `manim-breaks-2` | 93.6997 | 92.3509 | 98.661 |
| `manim-callers-1` | 89.1832 | 88.8982 | 95.3571 |
| `manim-callers-2` | 89.2075 | 88.3745 | 98.8995 |
| `manim-path` | 90.7449 | 83.0607 | 94.9569 |
| `tailwindcss-breaks-2` | 91.8805 | 90.3914 | 94.1625 |
| `tailwindcss-callers-1` | 78.6075 | 84.7691 | 98.2761 |
| `tailwindcss-path` | 82.0708 | 80.1026 | 94.8017 |
| `tailwindcss-path-2` | 77.6563 | 80.4253 | 94.2039 |
| `tauri-breaks-1` | 88.1593 | 91.1884 | 95.4193 |
| `tauri-breaks-2` | 88.8352 | 91.8691 | 93.5248 |
| `tauri-path` | 86.4322 | 83.8382 | 90.617 |
| `tauri-path-2` | 85.7285 | 81.6398 | 95.8545 |
| `vue-breaks-2` | 87.4889 | 89.3832 | 94.7041 |
| `vue-callers-1` | 92.0669 | 92.0379 | 95.8205 |
| `vue-callers-2` | 87.5182 | 90.3153 | 97.1981 |
| `vue-path` | 89.7146 | 91.0588 | 97.2574 |
| `whisper-breaks-1` | 85.6842 | 86.1294 | 97.7382 |
| `whisper-breaks-2` | 88.2995 | 91.0672 | 95.6532 |
| `whisper-callers-1` | 90.5834 | 90.3654 | 94.4937 |
| `whisper-callers-2` | 89.1164 | 86.9739 | 95.1798 |
| `whisper-path` | 82.0209 | 80.3455 | 98.3706 |
| `youtube-dl-breaks-1` | 85.2145 | 90.0134 | 94.7019 |
| `youtube-dl-breaks-2` | 78.3365 | 78.2627 | 89.9892 |
| `youtube-dl-callers-1` | 86.4852 | 94.9291 | 97.2586 |
| `youtube-dl-callers-2` | 92.4762 | 89.1695 | 96.5806 |
| `youtube-dl-path` | 90.9989 | 89.3062 | 95.0982 |

## Every item: cache breaks

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 0 | 0 | 0 |
| `act-breaks-2` | 0 | 0 | 0 |
| `act-callers-1` | 0 | 0 | 0 |
| `act-path` | 0 | 0 | 0 |
| `act-path-2` | 0 | 0 | 0 |
| `alacritty-breaks-1` | 0 | 0 | 0 |
| `alacritty-breaks-2` | 0 | 0 | 0 |
| `alacritty-callers-1` | 0 | 0 | 0 |
| `alacritty-callers-2` | 0 | 0 | 0 |
| `alacritty-path` | 0 | 0 | 0 |
| `code-server-breaks-2` | 0 | 0 | 0 |
| `code-server-callers-2` | 0 | 0 | 0 |
| `code-server-path` | 0 | 0 | 0 |
| `code-server-path-2` | 0 | 0 | 0 |
| `dive-breaks-1` | 0 | 0 | 0 |
| `dive-breaks-2` | 0 | 0 | 0 |
| `dive-path` | 0 | 0 | 0 |
| `dive-path-2` | 0 | 0 | 0 |
| `etcd-breaks-2` | 0 | 0 | 0 |
| `etcd-callers-1` | 0 | 0 | 0 |
| `etcd-callers-2` | 0 | 0 | 0 |
| `etcd-path` | 0 | 0 | 0 |
| `etcd-path-2` | 0 | 0 | 0 |
| `fd-breaks-1` | 0 | 0 | 0 |
| `fd-breaks-2` | 0 | 0 | 0 |
| `fd-callers-1` | 0 | 0 | 0 |
| `fd-path` | 0 | 0 | 0 |
| `frp-breaks-1` | 0 | 0 | 0 |
| `frp-breaks-2` | 0 | 0 | 0 |
| `frp-callers-1` | 0 | 0 | 0 |
| `frp-path` | 0 | 0 | 0 |
| `hugo-breaks-2` | 0 | 0 | 0 |
| `hugo-callers-1` | 0 | 0 | 0 |
| `hugo-callers-2` | 0 | 0 | 0 |
| `hugo-path` | 0 | 0 | 0 |
| `lazydocker-breaks-1` | 0 | 0 | 0 |
| `lazydocker-breaks-2` | 0 | 0 | 0 |
| `lazydocker-callers-1` | 0 | 0 | 0 |
| `lazydocker-callers-2` | 0 | 0 | 0 |
| `lazydocker-path` | 0 | 0 | 0 |
| `manim-breaks-1` | 0 | 0 | 0 |
| `manim-breaks-2` | 0 | 0 | 0 |
| `manim-callers-1` | 0 | 0 | 0 |
| `manim-callers-2` | 0 | 0 | 0 |
| `manim-path` | 0 | 0 | 0 |
| `tailwindcss-breaks-2` | 0 | 0 | 0 |
| `tailwindcss-callers-1` | 0 | 0 | 0 |
| `tailwindcss-path` | 0 | 0 | 0 |
| `tailwindcss-path-2` | 0 | 0 | 0 |
| `tauri-breaks-1` | 0 | 0 | 0 |
| `tauri-breaks-2` | 0 | 0 | 0 |
| `tauri-path` | 0 | 0 | 0 |
| `tauri-path-2` | 0 | 0 | 0 |
| `vue-breaks-2` | 0 | 0 | 0 |
| `vue-callers-1` | 0 | 0 | 0 |
| `vue-callers-2` | 0 | 0 | 0 |
| `vue-path` | 0 | 0 | 0 |
| `whisper-breaks-1` | 0 | 0 | 0 |
| `whisper-breaks-2` | 0 | 0 | 0 |
| `whisper-callers-1` | 0 | 0 | 0 |
| `whisper-callers-2` | 0 | 0 | 0 |
| `whisper-path` | 0 | 0 | 0 |
| `youtube-dl-breaks-1` | 0 | 0 | 0 |
| `youtube-dl-breaks-2` | 0 | 0 | 0 |
| `youtube-dl-callers-1` | 0 | 0 | 0 |
| `youtube-dl-callers-2` | 0 | 0 | 0 |
| `youtube-dl-path` | 0 | 0 | 0 |

## Every item: time to the first answer in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 8,849 | 13,330 | 8,654 |
| `act-breaks-2` | 23,319 | 16,602 | 17,786 |
| `act-callers-1` | 12,406 | 5,193 | 11,174 |
| `act-path` | 9,802 | 9,796 | 10,438 |
| `act-path-2` | 9,806 | 9,472 | 10,812 |
| `alacritty-breaks-1` | 13,224 | 13,290 | 19,892 |
| `alacritty-breaks-2` | 21,214 | 19,812 | 20,716 |
| `alacritty-callers-1` | 5,363 | 5,596 | 8,528 |
| `alacritty-callers-2` | 7,914 | 8,318 | 7,007 |
| `alacritty-path` | 9,830 | 12,157 | 17,056 |
| `code-server-breaks-2` | 14,840 | 14,386 | 13,208 |
| `code-server-callers-2` | 6,237 | 7,921 | 4,497 |
| `code-server-path` | 8,840 | 11,058 | 10,188 |
| `code-server-path-2` | 9,618 | 9,105 | 4,372 |
| `dive-breaks-1` | 14,448 | 8,414 | 13,823 |
| `dive-breaks-2` | 18,706 | 19,104 | 20,314 |
| `dive-path` | 5,731 | 6,372 | 4,198 |
| `dive-path-2` | 10,548 | 10,960 | 12,582 |
| `etcd-breaks-2` | 17,142 | 9,997 | 15,518 |
| `etcd-callers-1` | 10,358 | 10,828 | 11,392 |
| `etcd-callers-2` | 9,488 | 10,361 | 12,527 |
| `etcd-path` | 16,722 | 15,748 | 19,109 |
| `etcd-path-2` | 12,516 | 13,174 | 11,032 |
| `fd-breaks-1` | 11,890 | 12,018 | 18,623 |
| `fd-breaks-2` | 10,806 | 11,407 | 18,027 |
| `fd-callers-1` | 11,050 | 9,622 | 13,333 |
| `fd-path` | 13,591 | 13,308 | 18,701 |
| `frp-breaks-1` | 11,404 | 9,450 | 5,555 |
| `frp-breaks-2` | 23,959 | 14,653 | 7,893 |
| `frp-callers-1` | 11,472 | 11,630 | 11,184 |
| `frp-path` | 10,825 | 8,290 | 15,628 |
| `hugo-breaks-2` | 23,280 | 74,726 | 10,988 |
| `hugo-callers-1` | 9,548 | 10,822 | 15,104 |
| `hugo-callers-2` | 9,550 | 8,733 | 10,989 |
| `hugo-path` | 10,956 | 12,292 | 6,690 |
| `lazydocker-breaks-1` | 17,156 | 16,936 | 14,131 |
| `lazydocker-breaks-2` | 15,835 | 15,950 | 17,120 |
| `lazydocker-callers-1` | 6,422 | 5,252 | 4,534 |
| `lazydocker-callers-2` | 8,666 | 6,277 | 9,029 |
| `lazydocker-path` | 15,706 | 10,808 | 7,022 |
| `manim-breaks-1` | 13,680 | 14,070 | 13,346 |
| `manim-breaks-2` | 13,858 | 14,056 | 8,732 |
| `manim-callers-1` | 19,316 | 12,432 | 14,444 |
| `manim-callers-2` | 12,340 | 10,354 | 6,589 |
| `manim-path` | 15,907 | 13,446 | 11,995 |
| `tailwindcss-breaks-2` | 18,882 | 18,082 | 18,692 |
| `tailwindcss-callers-1` | 8,571 | 8,980 | 4,529 |
| `tailwindcss-path` | 11,706 | 12,771 | 11,548 |
| `tailwindcss-path-2` | 10,502 | 12,723 | 14,682 |
| `tauri-breaks-1` | 22,352 | 12,828 | 14,893 |
| `tauri-breaks-2` | 27,376 | 27,339 | 23,904 |
| `tauri-path` | 12,317 | 10,313 | 19,182 |
| `tauri-path-2` | 8,628 | 9,068 | 9,051 |
| `vue-breaks-2` | 17,486 | 20,242 | 11,853 |
| `vue-callers-1` | 8,336 | 10,558 | 10,800 |
| `vue-callers-2` | 8,038 | 8,572 | 6,131 |
| `vue-path` | 7,470 | 8,592 | 5,515 |
| `whisper-breaks-1` | 12,217 | 11,262 | 9,096 |
| `whisper-breaks-2` | 11,768 | 12,706 | 6,100 |
| `whisper-callers-1` | 7,745 | 9,127 | 10,986 |
| `whisper-callers-2` | 10,124 | 12,282 | 9,992 |
| `whisper-path` | 9,632 | 9,206 | 5,274 |
| `youtube-dl-breaks-1` | 12,147 | 14,726 | 11,074 |
| `youtube-dl-breaks-2` | 17,753 | 17,496 | 24,624 |
| `youtube-dl-callers-1` | 6,116 | 5,722 | 7,364 |
| `youtube-dl-callers-2` | 6,884 | 7,524 | 10,066 |
| `youtube-dl-path` | 11,748 | 12,154 | 10,129 |

## Every item: time in tools in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 3,832 | 269 | 3,332 |
| `act-breaks-2` | 1,072 | 1,496 | 3,310 |
| `act-callers-1` | 200.5 | 201.5 | 1,191 |
| `act-path` | 113.5 | 139.5 | 1,338 |
| `act-path-2` | 165 | 184 | 2,814 |
| `alacritty-breaks-1` | 157 | 234 | 6,634 |
| `alacritty-breaks-2` | 326.5 | 348.5 | 2,044 |
| `alacritty-callers-1` | 99 | 170.5 | 2,336 |
| `alacritty-callers-2` | 82.5 | 209 | 1,246 |
| `alacritty-path` | 78 | 197 | 4,644 |
| `code-server-breaks-2` | 149 | 227 | 2,526 |
| `code-server-callers-2` | 95.5 | 118 | 729.5 |
| `code-server-path` | 426 | 476.5 | 2,122 |
| `code-server-path-2` | 77.5 | 168.5 | 895 |
| `dive-breaks-1` | 218 | 243.5 | 1,946 |
| `dive-breaks-2` | 817 | 1,822 | 4,195 |
| `dive-path` | 79 | 154.5 | 610.5 |
| `dive-path-2` | 184 | 135.5 | 2,641 |
| `etcd-breaks-2` | 274 | 260.5 | 2,480 |
| `etcd-callers-1` | 421.5 | 211.5 | 2,920 |
| `etcd-callers-2` | 422 | 528 | 4,162 |
| `etcd-path` | 630 | 1,081 | 5,718 |
| `etcd-path-2` | 397 | 619.5 | 1,419 |
| `fd-breaks-1` | 86.5 | 227.5 | 5,350 |
| `fd-breaks-2` | 110.5 | 237.5 | 4,850 |
| `fd-callers-1` | 197.5 | 191 | 3,476 |
| `fd-path` | 92 | 265 | 4,941 |
| `frp-breaks-1` | 297.5 | 221.5 | 726.5 |
| `frp-breaks-2` | 1,102 | 1,102 | 2,044 |
| `frp-callers-1` | 768.5 | 452.5 | 4,203 |
| `frp-path` | 519 | 1,350 | 3,434 |
| `hugo-breaks-2` | 488.5 | 60,739 | 4,015 |
| `hugo-callers-1` | 322.5 | 450.5 | 4,112 |
| `hugo-callers-2` | 169.5 | 296.5 | 2,278 |
| `hugo-path` | 154 | 259 | 2,740 |
| `lazydocker-breaks-1` | 259.5 | 622.5 | 2,500 |
| `lazydocker-breaks-2` | 923 | 377 | 8,023 |
| `lazydocker-callers-1` | 115.5 | 116.5 | 1,088 |
| `lazydocker-callers-2` | 941 | 910 | 2,972 |
| `lazydocker-path` | 147 | 263.5 | 1,244 |
| `manim-breaks-1` | 150.5 | 390 | 2,402 |
| `manim-breaks-2` | 189.5 | 337.5 | 860.5 |
| `manim-callers-1` | 135.5 | 157 | 1,686 |
| `manim-callers-2` | 172.5 | 199.5 | 1,420 |
| `manim-path` | 123.5 | 216 | 1,546 |
| `tailwindcss-breaks-2` | 243.5 | 444 | 5,582 |
| `tailwindcss-callers-1` | 106.5 | 145.5 | 711 |
| `tailwindcss-path` | 239 | 262.5 | 1,914 |
| `tailwindcss-path-2` | 70.5 | 280.5 | 2,474 |
| `tauri-breaks-1` | 276 | 301.5 | 3,000 |
| `tauri-breaks-2` | 875 | 566.5 | 8,836 |
| `tauri-path` | 75 | 142 | 4,218 |
| `tauri-path-2` | 80.5 | 151 | 2,218 |
| `vue-breaks-2` | 247 | 439 | 1,449 |
| `vue-callers-1` | 72 | 290.5 | 2,134 |
| `vue-callers-2` | 74.5 | 145 | 952 |
| `vue-path` | 151.5 | 201 | 1,128 |
| `whisper-breaks-1` | 141.5 | 231.5 | 1,462 |
| `whisper-breaks-2` | 81.5 | 269.5 | 1,018 |
| `whisper-callers-1` | 184.5 | 305 | 2,091 |
| `whisper-callers-2` | 137 | 298.5 | 1,596 |
| `whisper-path` | 63 | 123 | 906.5 |
| `youtube-dl-breaks-1` | 83 | 270 | 1,924 |
| `youtube-dl-breaks-2` | 285.5 | 341 | 4,221 |
| `youtube-dl-callers-1` | 95.5 | 135 | 1,646 |
| `youtube-dl-callers-2` | 146.5 | 161 | 2,637 |
| `youtube-dl-path` | 156 | 234 | 1,529 |

## Every item: steps

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 6.5 | 3.5 | 4 |
| `act-breaks-2` | 7.5 | 4.5 | 3.5 |
| `act-callers-1` | 4 | 3.5 | 3 |
| `act-path` | 3 | 3 | 3 |
| `act-path-2` | 3 | 3 | 2.5 |
| `alacritty-breaks-1` | 4 | 3.5 | 6 |
| `alacritty-breaks-2` | 5.5 | 5 | 5 |
| `alacritty-callers-1` | 2 | 2 | 3.5 |
| `alacritty-callers-2` | 3 | 3 | 2.5 |
| `alacritty-path` | 3.5 | 3.5 | 5 |
| `code-server-breaks-2` | 4.5 | 4.5 | 5 |
| `code-server-callers-2` | 3 | 3 | 2 |
| `code-server-path` | 3.5 | 3.5 | 3.5 |
| `code-server-path-2` | 3 | 3 | 2 |
| `dive-breaks-1` | 4.5 | 4 | 3.5 |
| `dive-breaks-2` | 5 | 4.5 | 4.5 |
| `dive-path` | 3 | 3 | 2 |
| `dive-path-2` | 3 | 3 | 4 |
| `etcd-breaks-2` | 3.5 | 3 | 3 |
| `etcd-callers-1` | 3 | 3 | 3 |
| `etcd-callers-2` | 3.5 | 3.5 | 4 |
| `etcd-path` | 3.5 | 3.5 | 4 |
| `etcd-path-2` | 3.5 | 3.5 | 2.5 |
| `fd-breaks-1` | 3.5 | 3.5 | 6.5 |
| `fd-breaks-2` | 3.5 | 4 | 4.5 |
| `fd-callers-1` | 4.5 | 3 | 4 |
| `fd-path` | 3.5 | 4 | 4.5 |
| `frp-breaks-1` | 5 | 4 | 2 |
| `frp-breaks-2` | 7 | 6 | 2.5 |
| `frp-callers-1` | 3 | 3 | 3 |
| `frp-path` | 5.5 | 5.5 | 4 |
| `hugo-breaks-2` | 4.5 | 5 | 3.5 |
| `hugo-callers-1` | 3 | 3.5 | 4 |
| `hugo-callers-2` | 3 | 3 | 3 |
| `hugo-path` | 3.5 | 4 | 2 |
| `lazydocker-breaks-1` | 4 | 4 | 3 |
| `lazydocker-breaks-2` | 4 | 5 | 6 |
| `lazydocker-callers-1` | 3 | 2.5 | 2 |
| `lazydocker-callers-2` | 2.5 | 2.5 | 2.5 |
| `lazydocker-path` | 5 | 4.5 | 2.5 |
| `manim-breaks-1` | 5.5 | 4.5 | 4 |
| `manim-breaks-2` | 5 | 5 | 2 |
| `manim-callers-1` | 5 | 3.5 | 3.5 |
| `manim-callers-2` | 4 | 3.5 | 2 |
| `manim-path` | 4.5 | 4 | 3.5 |
| `tailwindcss-breaks-2` | 6.5 | 5.5 | 6 |
| `tailwindcss-callers-1` | 3 | 3 | 2 |
| `tailwindcss-path` | 4.5 | 4 | 3.5 |
| `tailwindcss-path-2` | 3 | 4 | 4.5 |
| `tauri-breaks-1` | 6 | 4.5 | 4.5 |
| `tauri-breaks-2` | 6 | 7 | 8.5 |
| `tauri-path` | 4 | 3.5 | 5.5 |
| `tauri-path-2` | 3 | 3 | 3 |
| `vue-breaks-2` | 4.5 | 5 | 3 |
| `vue-callers-1` | 3 | 3.5 | 3 |
| `vue-callers-2` | 3 | 3 | 2.5 |
| `vue-path` | 3 | 3.5 | 2 |
| `whisper-breaks-1` | 3.5 | 3.5 | 3 |
| `whisper-breaks-2` | 3.5 | 3.5 | 2.5 |
| `whisper-callers-1` | 2.5 | 2.5 | 3 |
| `whisper-callers-2` | 3.5 | 3.5 | 3 |
| `whisper-path` | 3 | 3 | 2 |
| `youtube-dl-breaks-1` | 3.5 | 5 | 3.5 |
| `youtube-dl-breaks-2` | 3 | 3 | 4.5 |
| `youtube-dl-callers-1` | 2.5 | 2.5 | 3 |
| `youtube-dl-callers-2` | 2.5 | 2.5 | 4 |
| `youtube-dl-path` | 3 | 3.5 | 2.5 |

## Every item: tool calls

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 6 | 2.5 | 3 |
| `act-breaks-2` | 6.5 | 3.5 | 2.5 |
| `act-callers-1` | 3 | 2.5 | 2 |
| `act-path` | 2.5 | 2 | 2 |
| `act-path-2` | 2 | 2 | 1.5 |
| `alacritty-breaks-1` | 3 | 2.5 | 5 |
| `alacritty-breaks-2` | 5 | 4 | 4 |
| `alacritty-callers-1` | 1 | 1 | 2.5 |
| `alacritty-callers-2` | 2 | 2.5 | 1.5 |
| `alacritty-path` | 2.5 | 2.5 | 4 |
| `code-server-breaks-2` | 4 | 3.5 | 4 |
| `code-server-callers-2` | 2 | 2 | 1 |
| `code-server-path` | 2.5 | 2.5 | 2.5 |
| `code-server-path-2` | 2 | 2 | 1 |
| `dive-breaks-1` | 3.5 | 3.5 | 2.5 |
| `dive-breaks-2` | 4 | 3.5 | 3.5 |
| `dive-path` | 2 | 2 | 1 |
| `dive-path-2` | 2 | 2 | 3 |
| `etcd-breaks-2` | 2.5 | 2 | 2 |
| `etcd-callers-1` | 2.5 | 2 | 2 |
| `etcd-callers-2` | 2.5 | 2.5 | 3 |
| `etcd-path` | 2.5 | 2.5 | 4 |
| `etcd-path-2` | 2.5 | 2.5 | 1.5 |
| `fd-breaks-1` | 3.5 | 3 | 6 |
| `fd-breaks-2` | 3 | 3 | 3.5 |
| `fd-callers-1` | 3.5 | 2 | 3 |
| `fd-path` | 2.5 | 3 | 3.5 |
| `frp-breaks-1` | 4 | 3 | 1 |
| `frp-breaks-2` | 6 | 5 | 1.5 |
| `frp-callers-1` | 2 | 2 | 2 |
| `frp-path` | 4.5 | 4.5 | 3 |
| `hugo-breaks-2` | 3.5 | 4.5 | 2.5 |
| `hugo-callers-1` | 2 | 2.5 | 3 |
| `hugo-callers-2` | 2 | 2 | 2 |
| `hugo-path` | 2.5 | 3 | 1 |
| `lazydocker-breaks-1` | 3 | 3 | 2 |
| `lazydocker-breaks-2` | 3 | 4 | 5 |
| `lazydocker-callers-1` | 2 | 1.5 | 1 |
| `lazydocker-callers-2` | 1.5 | 1.5 | 1.5 |
| `lazydocker-path` | 4 | 3.5 | 1.5 |
| `manim-breaks-1` | 4.5 | 3.5 | 3 |
| `manim-breaks-2` | 4 | 4 | 1 |
| `manim-callers-1` | 4 | 2.5 | 2.5 |
| `manim-callers-2` | 4 | 2.5 | 1 |
| `manim-path` | 3.5 | 3 | 2.5 |
| `tailwindcss-breaks-2` | 5.5 | 4.5 | 5 |
| `tailwindcss-callers-1` | 2 | 2 | 1 |
| `tailwindcss-path` | 4 | 3 | 2.5 |
| `tailwindcss-path-2` | 2 | 3 | 3.5 |
| `tauri-breaks-1` | 5.5 | 3.5 | 3.5 |
| `tauri-breaks-2` | 5 | 6 | 8 |
| `tauri-path` | 3 | 2.5 | 5 |
| `tauri-path-2` | 2 | 2 | 2 |
| `vue-breaks-2` | 3.5 | 4 | 2 |
| `vue-callers-1` | 2 | 2.5 | 2 |
| `vue-callers-2` | 2 | 2 | 1.5 |
| `vue-path` | 2 | 2.5 | 1 |
| `whisper-breaks-1` | 2.5 | 2.5 | 2 |
| `whisper-breaks-2` | 2.5 | 2.5 | 1.5 |
| `whisper-callers-1` | 1.5 | 1.5 | 2 |
| `whisper-callers-2` | 3 | 2.5 | 2 |
| `whisper-path` | 2 | 2 | 1 |
| `youtube-dl-breaks-1` | 2.5 | 4 | 2.5 |
| `youtube-dl-breaks-2` | 2.5 | 2.5 | 4.5 |
| `youtube-dl-callers-1` | 1.5 | 1.5 | 2 |
| `youtube-dl-callers-2` | 1.5 | 1.5 | 3 |
| `youtube-dl-path` | 2.5 | 2.5 | 2 |

## Every item: commands that asked the internet

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 0.5 | 0 | 0 |
| `act-breaks-2` | 0 | 0 | 0 |
| `act-callers-1` | 0 | 0 | 0 |
| `act-path` | 0 | 0 | 0 |
| `act-path-2` | 0 | 0 | 0 |
| `alacritty-breaks-1` | 0 | 0 | 0 |
| `alacritty-breaks-2` | 0 | 0 | 0 |
| `alacritty-callers-1` | 0 | 0 | 0 |
| `alacritty-callers-2` | 0 | 0 | 0 |
| `alacritty-path` | 0 | 0 | 0 |
| `code-server-breaks-2` | 0 | 0 | 0 |
| `code-server-callers-2` | 0 | 0 | 0 |
| `code-server-path` | 0 | 0 | 0 |
| `code-server-path-2` | 0 | 0 | 0 |
| `dive-breaks-1` | 0 | 0 | 0 |
| `dive-breaks-2` | 0 | 0 | 0 |
| `dive-path` | 0 | 0 | 0 |
| `dive-path-2` | 0 | 0 | 0 |
| `etcd-breaks-2` | 0 | 0 | 0 |
| `etcd-callers-1` | 0 | 0 | 0 |
| `etcd-callers-2` | 0 | 0 | 0 |
| `etcd-path` | 0 | 0 | 0 |
| `etcd-path-2` | 0 | 0 | 0 |
| `fd-breaks-1` | 0 | 0 | 0 |
| `fd-breaks-2` | 0 | 0 | 0 |
| `fd-callers-1` | 0 | 0 | 0 |
| `fd-path` | 0 | 0 | 0 |
| `frp-breaks-1` | 0 | 0 | 0 |
| `frp-breaks-2` | 0 | 0 | 0 |
| `frp-callers-1` | 0 | 0 | 0 |
| `frp-path` | 0.5 | 0.5 | 0 |
| `hugo-breaks-2` | 0 | 0 | 0 |
| `hugo-callers-1` | 0 | 0 | 0 |
| `hugo-callers-2` | 0 | 0 | 0 |
| `hugo-path` | 0 | 0 | 0 |
| `lazydocker-breaks-1` | 0 | 0 | 0 |
| `lazydocker-breaks-2` | 0 | 0 | 0 |
| `lazydocker-callers-1` | 0 | 0 | 0 |
| `lazydocker-callers-2` | 0 | 0 | 0 |
| `lazydocker-path` | 0 | 0 | 0 |
| `manim-breaks-1` | 0 | 0 | 0 |
| `manim-breaks-2` | 0 | 0 | 0 |
| `manim-callers-1` | 0 | 0 | 0 |
| `manim-callers-2` | 0 | 0 | 0 |
| `manim-path` | 0 | 0 | 0 |
| `tailwindcss-breaks-2` | 0 | 0 | 0 |
| `tailwindcss-callers-1` | 0 | 0 | 0 |
| `tailwindcss-path` | 0 | 0 | 0 |
| `tailwindcss-path-2` | 0 | 0 | 0 |
| `tauri-breaks-1` | 0 | 0 | 0 |
| `tauri-breaks-2` | 0 | 0 | 0 |
| `tauri-path` | 0 | 0 | 0 |
| `tauri-path-2` | 0 | 0 | 0 |
| `vue-breaks-2` | 0 | 0 | 0 |
| `vue-callers-1` | 0 | 0 | 0 |
| `vue-callers-2` | 0 | 0 | 0 |
| `vue-path` | 0 | 0 | 0 |
| `whisper-breaks-1` | 0 | 0 | 0 |
| `whisper-breaks-2` | 0 | 0 | 0 |
| `whisper-callers-1` | 0 | 0 | 0 |
| `whisper-callers-2` | 0 | 0 | 0 |
| `whisper-path` | 0 | 0 | 0 |
| `youtube-dl-breaks-1` | 0 | 0 | 0 |
| `youtube-dl-breaks-2` | 0 | 0 | 0 |
| `youtube-dl-callers-1` | 0 | 0 | 0 |
| `youtube-dl-callers-2` | 0 | 0 | 0 |
| `youtube-dl-path` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 28,142 | 28,398 | 26,046 |
| `act-breaks-2` | 31,450 | 30,860 | 24,545 |
| `act-callers-1` | 29,674 | 27,016 | 30,230 |
| `act-path` | 29,517 | 26,476 | 23,528 |
| `act-path-2` | 26,542 | 25,544 | 23,126 |
| `alacritty-breaks-1` | 24,716 | 31,966 | 23,762 |
| `alacritty-breaks-2` | 29,911 | 28,770 | 26,643 |
| `alacritty-callers-1` | 18,703 | 20,442 | 19,229 |
| `alacritty-callers-2` | 19,016 | 25,798 | 19,669 |
| `alacritty-path` | 23,628 | 27,817 | 23,717 |
| `code-server-breaks-2` | 26,848 | 30,209 | 22,138 |
| `code-server-callers-2` | 20,018 | 20,905 | 18,588 |
| `code-server-path` | 25,014 | 26,802 | 20,777 |
| `code-server-path-2` | 23,322 | 26,164 | 18,644 |
| `dive-breaks-1` | 24,894 | 27,150 | 20,647 |
| `dive-breaks-2` | 31,264 | 32,458 | 26,528 |
| `dive-path` | 23,028 | 22,708 | 18,705 |
| `dive-path-2` | 29,028 | 30,178 | 22,786 |
| `etcd-breaks-2` | 23,028 | 23,857 | 22,210 |
| `etcd-callers-1` | 22,028 | 24,484 | 22,356 |
| `etcd-callers-2` | 21,948 | 24,078 | 21,739 |
| `etcd-path` | 24,011 | 27,386 | 23,406 |
| `etcd-path-2` | 23,745 | 23,585 | 20,674 |
| `fd-breaks-1` | 29,946 | 25,906 | 25,733 |
| `fd-breaks-2` | 25,660 | 27,908 | 22,304 |
| `fd-callers-1` | 27,884 | 25,250 | 23,888 |
| `fd-path` | 30,410 | 30,874 | 25,172 |
| `frp-breaks-1` | 27,626 | 31,044 | 19,491 |
| `frp-breaks-2` | 29,910 | 31,102 | 20,858 |
| `frp-callers-1` | 27,013 | 28,612 | 21,696 |
| `frp-path` | 31,340 | 29,638 | 24,831 |
| `hugo-breaks-2` | 29,160 | 34,505 | 27,132 |
| `hugo-callers-1` | 20,913 | 22,420 | 22,594 |
| `hugo-callers-2` | 23,882 | 22,272 | 21,008 |
| `hugo-path` | 24,736 | 28,763 | 20,214 |
| `lazydocker-breaks-1` | 24,477 | 26,360 | 21,530 |
| `lazydocker-breaks-2` | 24,588 | 27,394 | 23,238 |
| `lazydocker-callers-1` | 20,175 | 19,986 | 18,660 |
| `lazydocker-callers-2` | 18,524 | 19,762 | 19,446 |
| `lazydocker-path` | 21,053 | 22,384 | 19,401 |
| `manim-breaks-1` | 25,568 | 26,130 | 21,122 |
| `manim-breaks-2` | 22,503 | 25,468 | 18,636 |
| `manim-callers-1` | 26,480 | 25,232 | 22,254 |
| `manim-callers-2` | 24,004 | 24,954 | 18,628 |
| `manim-path` | 27,764 | 31,062 | 22,368 |
| `tailwindcss-breaks-2` | 28,825 | 29,444 | 28,634 |
| `tailwindcss-callers-1` | 29,612 | 25,636 | 18,710 |
| `tailwindcss-path` | 35,186 | 34,246 | 22,560 |
| `tailwindcss-path-2` | 28,624 | 33,296 | 22,414 |
| `tauri-breaks-1` | 34,788 | 26,640 | 22,868 |
| `tauri-breaks-2` | 32,086 | 31,618 | 31,607 |
| `tauri-path` | 27,315 | 29,418 | 29,138 |
| `tauri-path-2` | 23,652 | 27,078 | 20,020 |
| `vue-breaks-2` | 27,636 | 28,876 | 20,464 |
| `vue-callers-1` | 20,612 | 22,685 | 20,836 |
| `vue-callers-2` | 22,522 | 23,151 | 19,245 |
| `vue-path` | 21,508 | 23,201 | 18,904 |
| `whisper-breaks-1` | 26,210 | 27,271 | 19,526 |
| `whisper-breaks-2` | 22,964 | 22,914 | 20,020 |
| `whisper-callers-1` | 20,770 | 21,900 | 20,566 |
| `whisper-callers-2` | 24,345 | 26,568 | 21,130 |
| `whisper-path` | 25,913 | 26,523 | 18,688 |
| `youtube-dl-breaks-1` | 25,984 | 27,530 | 21,049 |
| `youtube-dl-breaks-2` | 27,462 | 29,007 | 26,592 |
| `youtube-dl-callers-1` | 20,701 | 19,665 | 19,426 |
| `youtube-dl-callers-2` | 19,648 | 21,714 | 20,406 |
| `youtube-dl-path` | 20,942 | 24,306 | 20,244 |

## Every item: cached input tokens

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 147,834 | 63,584 | 73,570 |
| `act-breaks-2` | 177,903 | 85,104 | 55,074 |
| `act-callers-1` | 76,000 | 57,310 | 49,258 |
| `act-path` | 40,630 | 43,070 | 42,426 |
| `act-path-2` | 42,202 | 43,564 | 31,909 |
| `alacritty-breaks-1` | 60,063 | 60,214 | 101,760 |
| `alacritty-breaks-2` | 99,294 | 91,502 | 85,036 |
| `alacritty-callers-1` | 17,410 | 18,341 | 46,464 |
| `alacritty-callers-2` | 35,554 | 41,315 | 27,684 |
| `alacritty-path` | 46,349 | 53,348 | 76,715 |
| `code-server-breaks-2` | 72,447 | 79,996 | 78,024 |
| `code-server-callers-2` | 35,450 | 38,745 | 18,384 |
| `code-server-path` | 47,684 | 50,780 | 49,164 |
| `code-server-path-2` | 36,010 | 40,046 | 18,390 |
| `dive-breaks-1` | 70,655 | 64,836 | 46,937 |
| `dive-breaks-2` | 96,199 | 85,296 | 77,668 |
| `dive-path` | 37,085 | 39,098 | 18,422 |
| `dive-path-2` | 37,773 | 40,381 | 58,098 |
| `etcd-breaks-2` | 48,990 | 41,026 | 40,426 |
| `etcd-callers-1` | 36,804 | 39,256 | 38,658 |
| `etcd-callers-2` | 47,884 | 51,000 | 63,664 |
| `etcd-path` | 50,448 | 54,243 | 60,689 |
| `etcd-path-2` | 50,638 | 51,579 | 29,044 |
| `fd-breaks-1` | 49,510 | 49,490 | 117,463 |
| `fd-breaks-2` | 45,974 | 62,260 | 67,936 |
| `fd-callers-1` | 87,963 | 41,776 | 59,518 |
| `fd-path` | 53,532 | 72,214 | 69,894 |
| `frp-breaks-1` | 89,612 | 72,775 | 19,266 |
| `frp-breaks-2` | 141,729 | 116,211 | 29,004 |
| `frp-callers-1` | 44,454 | 47,064 | 40,465 |
| `frp-path` | 118,498 | 123,503 | 68,201 |
| `hugo-breaks-2` | 79,955 | 99,666 | 54,970 |
| `hugo-callers-1` | 37,894 | 51,014 | 61,118 |
| `hugo-callers-2` | 40,328 | 40,136 | 40,111 |
| `hugo-path` | 49,488 | 67,410 | 19,659 |
| `lazydocker-breaks-1` | 59,446 | 61,502 | 39,030 |
| `lazydocker-breaks-2` | 62,375 | 93,116 | 101,358 |
| `lazydocker-callers-1` | 35,756 | 27,914 | 18,476 |
| `lazydocker-callers-2` | 26,776 | 28,170 | 27,908 |
| `lazydocker-path` | 76,627 | 69,759 | 27,898 |
| `manim-breaks-1` | 91,182 | 76,310 | 57,177 |
| `manim-breaks-2` | 75,378 | 85,496 | 18,384 |
| `manim-callers-1` | 82,592 | 52,026 | 52,005 |
| `manim-callers-2` | 59,218 | 51,373 | 18,420 |
| `manim-path` | 84,376 | 69,741 | 49,436 |
| `tailwindcss-breaks-2` | 126,697 | 107,722 | 118,915 |
| `tailwindcss-callers-1` | 43,160 | 40,555 | 18,385 |
| `tailwindcss-path` | 84,332 | 72,636 | 51,968 |
| `tailwindcss-path-2` | 39,157 | 71,226 | 67,978 |
| `tauri-breaks-1` | 139,388 | 78,306 | 69,565 |
| `tauri-breaks-2` | 115,668 | 149,248 | 178,660 |
| `tauri-path` | 60,752 | 54,472 | 98,911 |
| `tauri-path-2` | 37,050 | 38,686 | 37,240 |
| `vue-breaks-2` | 71,839 | 88,608 | 37,110 |
| `vue-callers-1` | 35,350 | 48,432 | 38,363 |
| `vue-callers-2` | 35,572 | 40,634 | 27,734 |
| `vue-path` | 35,668 | 49,952 | 18,380 |
| `whisper-breaks-1` | 49,319 | 52,300 | 37,464 |
| `whisper-breaks-2` | 45,678 | 48,760 | 27,800 |
| `whisper-callers-1` | 26,525 | 28,020 | 37,126 |
| `whisper-callers-2` | 49,340 | 50,970 | 38,530 |
| `whisper-path` | 38,774 | 43,124 | 18,382 |
| `youtube-dl-breaks-1` | 51,044 | 86,286 | 47,402 |
| `youtube-dl-breaks-2` | 36,136 | 38,180 | 70,582 |
| `youtube-dl-callers-1` | 26,249 | 27,746 | 36,925 |
| `youtube-dl-callers-2` | 26,796 | 28,688 | 56,908 |
| `youtube-dl-path` | 35,546 | 51,444 | 28,188 |

## Every item: output tokens

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 2,738 | 1,570 | 1,951 |
| `act-breaks-2` | 2,625 | 1,942 | 1,766 |
| `act-callers-1` | 1,592 | 1,349 | 1,268 |
| `act-path` | 1,189 | 1,149 | 1,045 |
| `act-path-2` | 1,144 | 1,142 | 924.5 |
| `alacritty-breaks-1` | 1,505 | 1,495 | 2,104 |
| `alacritty-breaks-2` | 2,590 | 2,482 | 2,316 |
| `alacritty-callers-1` | 545.5 | 595.5 | 598.5 |
| `alacritty-callers-2` | 749 | 895.5 | 551.5 |
| `alacritty-path` | 1,115 | 1,414 | 1,371 |
| `code-server-breaks-2` | 1,793 | 1,732 | 1,656 |
| `code-server-callers-2` | 612.5 | 856.5 | 298.5 |
| `code-server-path` | 962 | 1,292 | 876.5 |
| `code-server-path-2` | 1,152 | 1,067 | 305.5 |
| `dive-breaks-1` | 1,575 | 1,622 | 1,338 |
| `dive-breaks-2` | 2,099 | 2,005 | 1,818 |
| `dive-path` | 504.5 | 566.5 | 262 |
| `dive-path-2` | 1,224 | 1,188 | 1,060 |
| `etcd-breaks-2` | 2,160 | 1,986 | 1,724 |
| `etcd-callers-1` | 1,024 | 1,292 | 1,012 |
| `etcd-callers-2` | 951.5 | 1,137 | 906.5 |
| `etcd-path` | 1,784 | 1,682 | 1,606 |
| `etcd-path-2` | 1,135 | 1,376 | 930 |
| `fd-breaks-1` | 1,420 | 1,453 | 1,980 |
| `fd-breaks-2` | 1,217 | 1,276 | 1,510 |
| `fd-callers-1` | 1,685 | 1,026 | 1,016 |
| `fd-path` | 1,620 | 1,514 | 1,514 |
| `frp-breaks-1` | 1,009 | 913 | 451 |
| `frp-breaks-2` | 2,660 | 2,094 | 1,032 |
| `frp-callers-1` | 1,094 | 1,206 | 750 |
| `frp-path` | 2,177 | 1,770 | 1,480 |
| `hugo-breaks-2` | 2,980 | 2,988 | 2,140 |
| `hugo-callers-1` | 1,025 | 1,182 | 1,203 |
| `hugo-callers-2` | 974 | 899.5 | 865 |
| `hugo-path` | 1,242 | 1,356 | 344.5 |
| `lazydocker-breaks-1` | 1,957 | 2,074 | 1,456 |
| `lazydocker-breaks-2` | 1,492 | 1,796 | 1,616 |
| `lazydocker-callers-1` | 639.5 | 490.5 | 286.5 |
| `lazydocker-callers-2` | 512.5 | 501.5 | 501.5 |
| `lazydocker-path` | 1,864 | 1,786 | 713 |
| `manim-breaks-1` | 2,196 | 1,602 | 1,182 |
| `manim-breaks-2` | 1,642 | 1,646 | 955.5 |
| `manim-callers-1` | 2,368 | 1,432 | 1,442 |
| `manim-callers-2` | 1,288 | 1,056 | 444 |
| `manim-path` | 2,000 | 1,558 | 1,221 |
| `tailwindcss-breaks-2` | 3,516 | 2,954 | 2,814 |
| `tailwindcss-callers-1` | 1,002 | 1,026 | 367.5 |
| `tailwindcss-path` | 1,314 | 1,387 | 955.5 |
| `tailwindcss-path-2` | 1,234 | 1,482 | 1,313 |
| `tauri-breaks-1` | 2,931 | 1,422 | 1,316 |
| `tauri-breaks-2` | 3,528 | 3,468 | 4,338 |
| `tauri-path` | 1,454 | 1,276 | 1,922 |
| `tauri-path-2` | 1,044 | 1,098 | 762.5 |
| `vue-breaks-2` | 2,156 | 2,432 | 1,266 |
| `vue-callers-1` | 932 | 1,150 | 992.5 |
| `vue-callers-2` | 952.5 | 969.5 | 506.5 |
| `vue-path` | 766 | 934 | 409.5 |
| `whisper-breaks-1` | 1,472 | 1,384 | 877 |
| `whisper-breaks-2` | 1,433 | 1,542 | 1,194 |
| `whisper-callers-1` | 818.5 | 986 | 1,021 |
| `whisper-callers-2` | 1,173 | 1,460 | 959 |
| `whisper-path` | 1,212 | 1,080 | 446 |
| `youtube-dl-breaks-1` | 1,310 | 1,611 | 1,306 |
| `youtube-dl-breaks-2` | 2,354 | 2,274 | 2,663 |
| `youtube-dl-callers-1` | 596.5 | 568 | 482 |
| `youtube-dl-callers-2` | 685.5 | 757 | 801 |
| `youtube-dl-path` | 1,329 | 1,251 | 904.5 |

## Every item: thinking tokens

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 805 | 592.5 | 693.5 |
| `act-breaks-2` | 953 | 640 | 904 |
| `act-callers-1` | 396.5 | 370.5 | 360 |
| `act-path` | 383 | 414.5 | 382.5 |
| `act-path-2` | 244 | 345 | 242 |
| `alacritty-breaks-1` | 523 | 579.5 | 876.5 |
| `alacritty-breaks-2` | 931 | 885.5 | 1,040 |
| `alacritty-callers-1` | 102 | 179.5 | 140.5 |
| `alacritty-callers-2` | 134 | 207.5 | 188 |
| `alacritty-path` | 356.5 | 458.5 | 385 |
| `code-server-breaks-2` | 441 | 582 | 736 |
| `code-server-callers-2` | 135.5 | 343.5 | 87.5 |
| `code-server-path` | 239 | 416 | 173 |
| `code-server-path-2` | 263.5 | 299.5 | 54.5 |
| `dive-breaks-1` | 483 | 458.5 | 466 |
| `dive-breaks-2` | 781.5 | 845 | 778 |
| `dive-path` | 87 | 139 | 18 |
| `dive-path-2` | 470.5 | 449 | 212.5 |
| `etcd-breaks-2` | 682 | 710.5 | 711 |
| `etcd-callers-1` | 300.5 | 439.5 | 270.5 |
| `etcd-callers-2` | 187.5 | 345.5 | 236 |
| `etcd-path` | 662.5 | 415.5 | 400.5 |
| `etcd-path-2` | 265 | 475 | 331 |
| `fd-breaks-1` | 365.5 | 473.5 | 677 |
| `fd-breaks-2` | 354.5 | 405 | 642 |
| `fd-callers-1` | 750 | 310 | 246.5 |
| `fd-path` | 396.5 | 352.5 | 628.5 |
| `frp-breaks-1` | 318 | 375 | 190 |
| `frp-breaks-2` | 739 | 598.5 | 393 |
| `frp-callers-1` | 275 | 384.5 | 99.5 |
| `frp-path` | 789.5 | 550 | 489 |
| `hugo-breaks-2` | 1,128 | 1,163 | 902.5 |
| `hugo-callers-1` | 214.5 | 357 | 402 |
| `hugo-callers-2` | 237.5 | 289.5 | 405 |
| `hugo-path` | 339 | 394.5 | 57 |
| `lazydocker-breaks-1` | 710 | 836 | 554.5 |
| `lazydocker-breaks-2` | 584.5 | 760 | 537.5 |
| `lazydocker-callers-1` | 91 | 145.5 | 40.5 |
| `lazydocker-callers-2` | 42 | 69 | 126 |
| `lazydocker-path` | 578.5 | 604 | 44.5 |
| `manim-breaks-1` | 745.5 | 516.5 | 493 |
| `manim-breaks-2` | 438 | 591 | 572 |
| `manim-callers-1` | 1,022 | 682 | 775 |
| `manim-callers-2` | 387.5 | 402.5 | 215.5 |
| `manim-path` | 891.5 | 668 | 467.5 |
| `tailwindcss-breaks-2` | 1,492 | 1,253 | 1,012 |
| `tailwindcss-callers-1` | 101.5 | 304.5 | 64.5 |
| `tailwindcss-path` | 336.5 | 553.5 | 359 |
| `tailwindcss-path-2` | 350.5 | 479.5 | 509.5 |
| `tauri-breaks-1` | 919 | 360 | 502 |
| `tauri-breaks-2` | 1,352 | 1,363 | 2,019 |
| `tauri-path` | 327.5 | 289.5 | 425 |
| `tauri-path-2` | 281.5 | 341 | 114 |
| `vue-breaks-2` | 804.5 | 875.5 | 563.5 |
| `vue-callers-1` | 219.5 | 334 | 304 |
| `vue-callers-2` | 186.5 | 294.5 | 97 |
| `vue-path` | 199.5 | 228 | 104.5 |
| `whisper-breaks-1` | 454.5 | 423 | 294 |
| `whisper-breaks-2` | 363 | 471.5 | 560.5 |
| `whisper-callers-1` | 232 | 396 | 273 |
| `whisper-callers-2` | 252 | 445 | 264 |
| `whisper-path` | 311.5 | 256.5 | 117.5 |
| `youtube-dl-breaks-1` | 485 | 526 | 598.5 |
| `youtube-dl-breaks-2` | 1,096 | 1,084 | 1,326 |
| `youtube-dl-callers-1` | 120 | 135.5 | 119.5 |
| `youtube-dl-callers-2` | 117.5 | 292 | 161.5 |
| `youtube-dl-path` | 446 | 399.5 | 306.5 |

## Every item: right answer

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 1 of 2 | 1 of 2 | 1 of 2 |
| `act-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `act-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `act-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `act-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `code-server-breaks-2` | 1 of 2 | 1 of 2 | 2 of 2 |
| `code-server-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `code-server-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `code-server-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `etcd-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `etcd-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `etcd-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `etcd-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `etcd-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fd-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fd-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fd-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fd-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `frp-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `frp-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `frp-callers-1` | 1 of 2 | 1 of 2 | 2 of 2 |
| `frp-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `hugo-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `hugo-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `hugo-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `hugo-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-callers-1` | 1 of 2 | 2 of 2 | 2 of 2 |
| `manim-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tailwindcss-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tailwindcss-callers-1` | 1 of 2 | 1 of 2 | 2 of 2 |
| `tailwindcss-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tailwindcss-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tauri-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tauri-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tauri-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tauri-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `vue-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `vue-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `vue-callers-2` | 2 of 2 | 1 of 2 | 1 of 2 |
| `vue-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-path` | 2 of 2 | 2 of 2 | 2 of 2 |

## Every item: answer names the fact

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 1 of 2 | 1 of 2 | 1 of 2 |
| `act-breaks-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `act-callers-1` | 1 of 2 | 1 of 2 | 1 of 2 |
| `act-path` | 2 of 2 | 2 of 2 | 1 of 2 |
| `act-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-callers-1` | 1 of 2 | 1 of 2 | 2 of 2 |
| `alacritty-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-path` | 2 of 2 | 1 of 2 | 2 of 2 |
| `code-server-breaks-2` | 1 of 2 | 2 of 2 | 2 of 2 |
| `code-server-callers-2` | 1 of 2 | 1 of 2 | 2 of 2 |
| `code-server-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `code-server-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-path` | 1 of 2 | 2 of 2 | 2 of 2 |
| `dive-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `etcd-breaks-2` | 0 of 2 | 2 of 2 | 2 of 2 |
| `etcd-callers-1` | 1 of 2 | 2 of 2 | 2 of 2 |
| `etcd-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `etcd-path` | 2 of 2 | 1 of 2 | 2 of 2 |
| `etcd-path-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `fd-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fd-breaks-2` | 2 of 2 | 2 of 2 | 1 of 2 |
| `fd-callers-1` | 1 of 2 | 1 of 2 | 2 of 2 |
| `fd-path` | 1 of 2 | 2 of 2 | 2 of 2 |
| `frp-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `frp-breaks-2` | 1 of 2 | 2 of 2 | 2 of 2 |
| `frp-callers-1` | 2 of 2 | 1 of 2 | 1 of 2 |
| `frp-path` | 1 of 2 | 1 of 2 | 1 of 2 |
| `hugo-breaks-2` | 0 of 2 | 1 of 2 | 1 of 2 |
| `hugo-callers-1` | 1 of 2 | 1 of 2 | 2 of 2 |
| `hugo-callers-2` | 1 of 2 | 2 of 2 | 2 of 2 |
| `hugo-path` | 2 of 2 | 1 of 2 | 2 of 2 |
| `lazydocker-breaks-1` | 1 of 2 | 1 of 2 | 1 of 2 |
| `lazydocker-breaks-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `lazydocker-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-breaks-2` | 1 of 2 | 2 of 2 | 2 of 2 |
| `manim-callers-1` | 1 of 2 | 2 of 2 | 2 of 2 |
| `manim-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tailwindcss-breaks-2` | 1 of 2 | 1 of 2 | 1 of 2 |
| `tailwindcss-callers-1` | 1 of 2 | 1 of 2 | 2 of 2 |
| `tailwindcss-path` | 0 of 2 | 0 of 2 | 1 of 2 |
| `tailwindcss-path-2` | 2 of 2 | 2 of 2 | 1 of 2 |
| `tauri-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tauri-breaks-2` | 0 of 2 | 1 of 2 | 0 of 2 |
| `tauri-path` | 2 of 2 | 2 of 2 | 1 of 2 |
| `tauri-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `vue-breaks-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `vue-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `vue-callers-2` | 0 of 2 | 0 of 2 | 1 of 2 |
| `vue-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-breaks-1` | 2 of 2 | 1 of 2 | 2 of 2 |
| `whisper-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-callers-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `whisper-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-breaks-1` | 2 of 2 | 1 of 2 | 2 of 2 |
| `youtube-dl-breaks-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `youtube-dl-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-path` | 2 of 2 | 2 of 2 | 2 of 2 |

## Every item: nothing false beside the answer

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `act-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `act-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `act-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `act-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-breaks-1` | 1 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `alacritty-callers-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `alacritty-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `code-server-breaks-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `code-server-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `code-server-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `code-server-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `dive-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `etcd-breaks-2` | 1 of 2 | 2 of 2 | 2 of 2 |
| `etcd-callers-1` | 1 of 2 | 2 of 2 | 1 of 2 |
| `etcd-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `etcd-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `etcd-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fd-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fd-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fd-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `fd-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `frp-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `frp-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `frp-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `frp-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `hugo-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `hugo-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `hugo-callers-2` | 2 of 2 | 2 of 2 | 1 of 2 |
| `hugo-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `lazydocker-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-breaks-1` | 1 of 2 | 1 of 2 | 2 of 2 |
| `manim-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `manim-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tailwindcss-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tailwindcss-callers-1` | 1 of 2 | 2 of 2 | 2 of 2 |
| `tailwindcss-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tailwindcss-path-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `tauri-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tauri-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tauri-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `tauri-path-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `vue-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `vue-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `vue-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `vue-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-breaks-1` | 1 of 2 | 2 of 2 | 2 of 2 |
| `whisper-breaks-2` | 2 of 2 | 1 of 2 | 2 of 2 |
| `whisper-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `whisper-path` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-breaks-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-breaks-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-callers-1` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-callers-2` | 2 of 2 | 2 of 2 | 2 of 2 |
| `youtube-dl-path` | 2 of 2 | 2 of 2 | 2 of 2 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
