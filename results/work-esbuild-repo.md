# Working with esbuild in a repository

**The idea.** Tell the agent to read files through esbuild, and give it jobs that need the comments or change the file.

**Question.** When an agent reads code through esbuild and may still open the original file, is the whole job cheaper?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 jobs: 6 questions whose answer is in a comment, 7 small changes to the code; each in five wordings |
| **Runs** | 10 per job and side, 390 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A question is right when the reason in the comment is named. A change is right when it works, nothing else broke and the file was not replaced by a short copy, and when the program and the readers both say so. |
| **Who judges** | for the 7 jobs that change code a program and two AI models, and both have to say right: the program runs the finished code, and the models read every change that it let pass; for the 6 questions the two models alone, which read every answer; a third one decides where they differ; they see neither the side nor the verdict of our program, and they compare the work with a text of ours about the right one |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen JavaScript projects, one job in each, with one agent, one model and one effort. In other languages, or in much smaller files, the numbers can be different. The instruction to use esbuild is ours, because esbuild was not made for this and has no guide for agents. The agent decides by itself how often it follows it. After the first part we repaired six hidden checks and judged the saved work again: one verdict changed, and the side without indentation has 63 right answers in place of 64 in that part. The repaired checks still let 10 of 21 wrong changes from outside pass. So two AI models read every change that a check let pass, on every side and in both parts. We decided this before any of them had seen a recorded change. Version tested: esbuild 0.28.2. The computer was busy at times: all times of 10 of 130 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 23 of 130 rounds, because the processors were at work right before. Everything else of these rounds counts. The checks let 206 changes pass, and readers who did not see the side called some of them wrong: no-tool 6, esbuild-command 3, no-indent-command 4. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right answer: 122 of 130 (93.8%, interval 88.3% to 96.8%); change passes the check: 68 of 70 (97.1%, interval 90.2% to 99.2%); answer names the fact: 60 of 60 (100.0%, interval 94.0% to 100.0%); nothing false beside the answer: 58 of 60 (96.7%, interval 88.6% to 99.1%) | 1.6483 | the reference | 311,487 | the reference | 175,629 | the reference | 54,767 | the reference | 121,843 | the reference | 6,895 | the reference | 55.6 | the reference | 33.3 | the reference | 68.07 | the reference | 88.88 | the reference | 0 | the reference | 98.46 | the reference | 100 | the reference | no data | no data | 220,147 | the reference | 137,731 | the reference | 55.6 | the reference | 42.9 | the reference | 2.2 | the reference | 333,833 | the reference | 948,762 | the reference | 21,832 | the reference | 5,428 | the reference |
| esbuild-command | right answer: 123 of 130 (94.6%, interval 89.3% to 97.4%); change passes the check: 70 of 70 (100.0%, interval 94.8% to 100.0%); answer names the fact: 56 of 60 (93.3%, interval 84.1% to 97.4%); nothing false beside the answer: 56 of 60 (93.3%, interval 84.1% to 97.4%) | 1.6472 | +0.3% (-3.3% to +4.7%) | 278,961 | +2.5% (-17.8% to +25.0%) | 179,082 | +3.5% (-1.3% to +14.0%) | 58,426 | +8.0% (+3.0% to +17.6%) | 121,486 | +1.0% (-4.7% to +10.2%) | 7,232 | +4.7% (-2.9% to +14.4%) | 61.1 | +10.9% (+4.4% to +19.0%) | 36.8 | +12.5% (+1.0% to +24.2%) | 72.76 | +7.2% (+3.6% to +13.6%) | 90.57 | +1.9% (+0.1% to +3.0%) | 0 | none in most jobs | 96.92 | -2.1% (-12.9% to +4.7%) | 93.33 | -8.0% (-15.4% to +4.2%) | no data | no data | 221,004 | +5.3% (-3.1% to +20.4%) | 95,803 | +7.6% (-41.4% to +85.1%) | 61.1 | +10.9% (+4.4% to +19.0%) | 55.1 | +27.5% (+14.4% to +41.5%) | 1.5 | none in most jobs | 330,077 | -0.9% (-4.6% to +3.1%) | 1,051,417 | +14.4% (+4.6% to +29.0%) | 22,200 | +3.2% (-2.0% to +11.9%) | 5,766 | +10.4% (-0.3% to +26.8%) |
| no-indent-command | right answer: 124 of 130 (95.4%, interval 90.3% to 97.9%); change passes the check: 68 of 70 (97.1%, interval 90.2% to 99.2%); answer names the fact: 60 of 60 (100.0%, interval 94.0% to 100.0%); nothing false beside the answer: 59 of 60 (98.3%, interval 91.1% to 99.7%) | 1.6745 | +2.0% (-2.2% to +6.0%) | 329,787 | +5.4% (-16.7% to +34.1%) | 178,502 | +2.0% (-4.6% to +5.6%) | 59,473 | +8.2% (+5.5% to +11.9%) | 119,646 | -1.7% (-13.7% to +3.5%) | 7,021 | +1.7% (-2.4% to +6.1%) | 64 | +14.0% (+10.7% to +19.2%) | 38.8 | +14.7% (+4.1% to +25.0%) | 71.91 | +5.6% (+3.4% to +8.8%) | 90.03 | +1.3% (-0.7% to +2.6%) | 0 | none in most jobs | 99.23 | +0.9% (-0.2% to +1.8%) | 100 | 0.0% (0.0% to 0.0%) | no data | no data | 230,281 | +6.4% (-12.4% to +24.9%) | 129,710 | -15.3% (-50.7% to +47.5%) | 64 | +14.0% (+10.7% to +19.2%) | 60.2 | +34.8% (+24.1% to +50.6%) | 3.3 | none in most jobs | 334,598 | +0.6% (-3.2% to +4.6%) | 1,127,342 | +17.8% (+12.5% to +26.1%) | 22,363 | +2.7% (-5.5% to +8.4%) | 5,533 | +4.4% (-6.0% to +13.5%) |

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

### esbuild-command vs no-tool

**Main question**, named before the recording.

**Thesis.** A whole job costs less when the agent reads code through esbuild.

**Verdict: saving not proven.**

**Use of the tool.** 79 of 130 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: esbuild ran in 79 sessions, and in 79 of them for more than its help or its version.

**Quality first**

- right answer: 123 of 130 (94.6%, interval 89.3% to 97.4%), against 122 of 130 (93.8%, interval 88.3% to 96.8%); difference +0.8 points, 95% interval -7.6 to +9.1: held on these jobs; the largest loss in one project: multer, 10 of 10 right with no-tool and 6 of 10 with esbuild-command
- change passes the check: 70 of 70 (100.0%, interval 94.8% to 100.0%), against 68 of 70 (97.1%, interval 90.2% to 99.2%); difference +2.9 points, 95% interval -4.1 to +9.8: not asked
- answer names the fact: 56 of 60 (93.3%, interval 84.1% to 97.4%), against 60 of 60 (100.0%, interval 94.0% to 100.0%); difference -6.7 points, 95% interval -23.8 to +10.5: not asked
- nothing false beside the answer: 56 of 60 (93.3%, interval 84.1% to 97.4%), against 58 of 60 (96.7%, interval 88.6% to 99.1%); difference -3.3 points, 95% interval -13.2 to +5.9: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically +0.3%; 95% interval: -3.3% to +4.7%
- better in 7 items, worse in 6, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 1.0000

**Evidence against it, or that weakens it**

- total time in ms: +2.5% (-17.8% to +25.0%), not proven
- time waiting for the model in ms: +3.5% (-1.3% to +14.0%), not proven
- time waiting for the first token in ms: +8.0% (+3.0% to +17.6%), not proven
- time of the model at work in ms: +1.0% (-4.7% to +10.2%), not proven
- rest of the time in ms: +4.7% (-2.9% to +14.4%), not proven
- requests: +10.9% (+4.4% to +19.0%), not proven
- reasoning calls: +12.5% (+1.0% to +24.2%), not proven
- tokens from the cache in percent: +7.2% (+3.6% to +13.6%), not proven
- tokens from the cache after the first request in percent: +1.9% (+0.1% to +3.0%), not proven
- facts kept in what the agent read in percent: -2.1% (-12.9% to +4.7%), not proven
- facts kept in the answer in percent: -8.0% (-15.4% to +4.2%), not proven
- time to the first answer in ms: +5.3% (-3.1% to +20.4%), not proven
- time in tools in ms: +7.6% (-41.4% to +85.1%), not proven
- steps: +10.9% (+4.4% to +19.0%), not proven
- tool calls: +27.5% (+14.4% to +41.5%), not proven
- fresh input tokens: -0.9% (-4.6% to +3.1%), not proven
- cached input tokens: +14.4% (+4.6% to +29.0%), not proven
- output tokens: +3.2% (-2.0% to +11.9%), not proven
- thinking tokens: +10.4% (-0.3% to +26.8%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.8555 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -11.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### no-indent-command vs no-tool

**Second question.**

**Thesis.** A whole job costs less when the agent reads code without indentation.

**Verdict: saving not proven.**

**Quality first**

- right answer: 124 of 130 (95.4%, interval 90.3% to 97.9%), against 122 of 130 (93.8%, interval 88.3% to 96.8%); difference +1.5 points, 95% interval -3.7 to +7.1: held on these jobs; the largest loss in one project: ejs, 10 of 10 right with no-tool and 9 of 10 with no-indent-command
- change passes the check: 68 of 70 (97.1%, interval 90.2% to 99.2%), against 68 of 70 (97.1%, interval 90.2% to 99.2%); difference 0.0 points, 95% interval -6.4 to +6.4: not asked
- answer names the fact: 60 of 60 (100.0%, interval 94.0% to 100.0%), against 60 of 60 (100.0%, interval 94.0% to 100.0%); difference 0.0 points, 95% interval -6.0 to +6.0: not asked
- nothing false beside the answer: 59 of 60 (98.3%, interval 91.1% to 99.7%), against 58 of 60 (96.7%, interval 88.6% to 99.1%); difference +1.7 points, 95% interval -4.5 to +8.9: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically +2.0%; 95% interval: -2.2% to +6.0%

**Evidence against it, or that weakens it**

- better in 4 items, worse in 8, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.3877
- total time in ms: +5.4% (-16.7% to +34.1%), not proven
- time waiting for the model in ms: +2.0% (-4.6% to +5.6%), not proven
- time waiting for the first token in ms: +8.2% (+5.5% to +11.9%), slower
- time of the model at work in ms: -1.7% (-13.7% to +3.5%), not proven
- rest of the time in ms: +1.7% (-2.4% to +6.1%), not proven
- requests: +14.0% (+10.7% to +19.2%), more requests
- reasoning calls: +14.7% (+4.1% to +25.0%), not proven
- tokens from the cache in percent: +5.6% (+3.4% to +8.8%), not proven
- tokens from the cache after the first request in percent: +1.3% (-0.7% to +2.6%), not proven
- facts kept in what the agent read in percent: +0.9% (-0.2% to +1.8%), not proven
- facts kept in the answer in percent: 0.0% (0.0% to 0.0%), no change
- time to the first answer in ms: +6.4% (-12.4% to +24.9%), not proven
- time in tools in ms: -15.3% (-50.7% to +47.5%), not proven
- steps: +14.0% (+10.7% to +19.2%), more steps
- tool calls: +34.8% (+24.1% to +50.6%), more tool calls
- fresh input tokens: +0.6% (-3.2% to +4.6%), not proven
- cached input tokens: +17.8% (+12.5% to +26.1%), more cached input tokens
- output tokens: +2.7% (-5.5% to +8.4%), not proven
- thinking tokens: +4.4% (-6.0% to +13.5%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.3032 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.7754

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -10.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### esbuild-command vs no-indent-command

**Second question.**

**Thesis.** A whole job costs less through esbuild than without indentation.

**Verdict: saving not proven.**

**Use of the tool.** 79 of 130 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: esbuild ran in 79 sessions, and in 79 of them for more than its help or its version.

**Quality first**

- right answer: 123 of 130 (94.6%, interval 89.3% to 97.4%), against 124 of 130 (95.4%, interval 90.3% to 97.9%); difference -0.8 points, 95% interval -8.4 to +6.8: held on these jobs; the largest loss in one project: multer, 10 of 10 right with no-indent-command and 6 of 10 with esbuild-command
- change passes the check: 70 of 70 (100.0%, interval 94.8% to 100.0%), against 68 of 70 (97.1%, interval 90.2% to 99.2%); difference +2.9 points, 95% interval -2.5 to +9.8: not asked
- answer names the fact: 56 of 60 (93.3%, interval 84.1% to 97.4%), against 60 of 60 (100.0%, interval 94.0% to 100.0%); difference -6.7 points, 95% interval -23.8 to +10.5: not asked
- nothing false beside the answer: 56 of 60 (93.3%, interval 84.1% to 97.4%), against 59 of 60 (98.3%, interval 91.1% to 99.7%); difference -5.0 points, 95% interval -14.6 to +3.2: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -1.6%; 95% interval: -4.3% to +1.6%
- better in 8 items, worse in 4, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.3877

**Evidence against it, or that weakens it**

- total time in ms: -2.8% (-24.9% to +18.0%), not proven
- time waiting for the model in ms: +1.5% (-2.9% to +10.2%), not proven
- time waiting for the first token in ms: -0.2% (-6.5% to +9.5%), not proven
- time of the model at work in ms: +2.7% (-2.1% to +11.4%), not proven
- rest of the time in ms: +2.9% (-4.7% to +12.6%), not proven
- requests: -2.7% (-8.2% to +5.4%), not proven
- reasoning calls: -1.9% (-12.4% to +9.9%), not proven
- tokens from the cache in percent: +1.5% (-1.6% to +6.3%), not proven
- tokens from the cache after the first request in percent: +0.6% (-0.6% to +2.9%), not proven
- facts kept in what the agent read in percent: -3.0% (-19.8% to +2.6%), not proven
- facts kept in the answer in percent: -8.0% (-15.4% to +4.2%), not proven
- time to the first answer in ms: -1.0% (-18.0% to +16.7%), not proven
- time in tools in ms: +23.3% (-11.3% to +89.9%), not proven
- steps: -2.7% (-8.2% to +5.4%), not proven
- tool calls: -5.4% (-14.4% to +7.7%), not proven
- fresh input tokens: -1.4% (-4.2% to +1.4%), not proven
- cached input tokens: -2.9% (-11.1% to +10.0%), not proven
- output tokens: +0.5% (-4.8% to +9.6%), not proven
- thinking tokens: +5.8% (-2.1% to +20.6%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2581 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.7754

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -7.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| esbuild-command vs no-tool | right answer | 122 of 130 (93.8%, interval 88.3% to 96.8%) | 123 of 130 (94.6%, interval 89.3% to 97.4%) | +0.8 points, 95% interval -7.6 to +9.1 | 4 / 1 / 8 | 1.0000 | **held on these jobs** |
| esbuild-command vs no-tool | change passes the check | 68 of 70 (97.1%, interval 90.2% to 99.2%) | 70 of 70 (100.0%, interval 94.8% to 100.0%) | +2.9 points, 95% interval -4.1 to +9.8 | 1 / 0 / 6 | 0.5000 | **not asked** |
| esbuild-command vs no-tool | answer names the fact | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 56 of 60 (93.3%, interval 84.1% to 97.4%) | -6.7 points, 95% interval -23.8 to +10.5 | 0 / 1 / 5 | 0.1250 | **not asked** |
| esbuild-command vs no-tool | nothing false beside the answer | 58 of 60 (96.7%, interval 88.6% to 99.1%) | 56 of 60 (93.3%, interval 84.1% to 97.4%) | -3.3 points, 95% interval -13.2 to +5.9 | 0 / 2 / 4 | 0.6875 | **not asked** |
| no-indent-command vs no-tool | right answer | 122 of 130 (93.8%, interval 88.3% to 96.8%) | 124 of 130 (95.4%, interval 90.3% to 97.9%) | +1.5 points, 95% interval -3.7 to +7.1 | 3 / 1 / 9 | 0.7539 | **held on these jobs** |
| no-indent-command vs no-tool | change passes the check | 68 of 70 (97.1%, interval 90.2% to 99.2%) | 68 of 70 (97.1%, interval 90.2% to 99.2%) | 0.0 points, 95% interval -6.4 to +6.4 | 1 / 1 / 5 | 1.0000 | **not asked** |
| no-indent-command vs no-tool | answer names the fact | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 0.0 points, 95% interval -6.0 to +6.0 | 0 / 0 / 6 | 1.0000 | **not asked** |
| no-indent-command vs no-tool | nothing false beside the answer | 58 of 60 (96.7%, interval 88.6% to 99.1%) | 59 of 60 (98.3%, interval 91.1% to 99.7%) | +1.7 points, 95% interval -4.5 to +8.9 | 1 / 0 / 5 | 1.0000 | **not asked** |
| esbuild-command vs no-indent-command | right answer | 124 of 130 (95.4%, interval 90.3% to 97.9%) | 123 of 130 (94.6%, interval 89.3% to 97.4%) | -0.8 points, 95% interval -8.4 to +6.8 | 3 / 1 / 9 | 1.0000 | **held on these jobs** |
| esbuild-command vs no-indent-command | change passes the check | 68 of 70 (97.1%, interval 90.2% to 99.2%) | 70 of 70 (100.0%, interval 94.8% to 100.0%) | +2.9 points, 95% interval -2.5 to +9.8 | 2 / 0 / 5 | 0.5000 | **not asked** |
| esbuild-command vs no-indent-command | answer names the fact | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 56 of 60 (93.3%, interval 84.1% to 97.4%) | -6.7 points, 95% interval -23.8 to +10.5 | 0 / 1 / 5 | 0.1250 | **not asked** |
| esbuild-command vs no-indent-command | nothing false beside the answer | 59 of 60 (98.3%, interval 91.1% to 99.7%) | 56 of 60 (93.3%, interval 84.1% to 97.4%) | -5.0 points, 95% interval -14.6 to +3.2 | 0 / 3 / 3 | 0.3750 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-command vs no-tool | cost in dollars | 1.6483 | 1.6472 | -0.1% | -2.0% | +0.3% | -3.3% to +4.7% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| esbuild-command vs no-tool | total time in ms | 311,487 | 278,961 | -10.4% | +1.8% | +2.5% | -17.8% to +25.0% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| esbuild-command vs no-tool | time waiting for the model in ms | 175,629 | 179,082 | +2.0% | +2.6% | +3.5% | -1.3% to +14.0% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| esbuild-command vs no-tool | time waiting for the first token in ms | 54,767 | 58,426 | +6.7% | +6.1% | +8.0% | +3.0% to +17.6% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| esbuild-command vs no-tool | time of the model at work in ms | 121,843 | 121,486 | -0.3% | +3.0% | +1.0% | -4.7% to +10.2% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| esbuild-command vs no-tool | rest of the time in ms | 6,895 | 7,232 | +4.9% | +4.6% | +4.7% | -2.9% to +14.4% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-tool | requests | 55.6 | 61.1 | +9.9% | +10.0% | +10.9% | +4.4% to +19.0% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| esbuild-command vs no-tool | reasoning calls | 33.3 | 36.8 | +10.5% | +20.0% | +12.5% | +1.0% to +24.2% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-tool | tokens from the cache in percent | 68.07 | 72.76 | +6.9% | +6.7% | +7.2% | +3.6% to +13.6% | 10 / 1 / 2 | 0.0117 | 0 | not proven |
| esbuild-command vs no-tool | tokens from the cache after the first request in percent | 88.88 | 90.57 | +1.9% | +2.2% | +1.9% | +0.1% to +3.0% | 10 / 1 / 2 | 0.0117 | 0 | not proven |
| esbuild-command vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild-command vs no-tool | facts kept in what the agent read in percent | 98.46 | 96.92 | -1.6% | 0.0% | -2.1% | -12.9% to +4.7% | 1 / 1 / 11 | 1.0000 | 0 | not proven |
| esbuild-command vs no-tool | facts kept in the answer in percent | 100 | 93.33 | -6.7% | 0.0% | -8.0% | -15.4% to +4.2% | 0 / 1 / 5 | 1.0000 | 7 | not proven |
| esbuild-command vs no-tool | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| esbuild-command vs no-tool | time to the first answer in ms | 220,147 | 221,004 | +0.4% | +1.9% | +5.3% | -3.1% to +20.4% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| esbuild-command vs no-tool | time in tools in ms | 137,731 | 95,803 | -30.4% | +19.6% | +7.6% | -41.4% to +85.1% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| esbuild-command vs no-tool | steps | 55.6 | 61.1 | +9.9% | +10.0% | +10.9% | +4.4% to +19.0% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| esbuild-command vs no-tool | tool calls | 42.9 | 55.1 | +28.4% | +29.4% | +27.5% | +14.4% to +41.5% | 1 / 12 / 0 | 0.0034 | 0 | not proven |
| esbuild-command vs no-tool | commands that asked the internet | 2.2 | 1.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| esbuild-command vs no-tool | fresh input tokens | 333,833 | 330,077 | -1.1% | -1.5% | -0.9% | -4.6% to +3.1% | 8 / 4 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-tool | cached input tokens | 948,762 | 1,051,417 | +10.8% | +9.5% | +14.4% | +4.6% to +29.0% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| esbuild-command vs no-tool | output tokens | 21,832 | 22,200 | +1.7% | +1.2% | +3.2% | -2.0% to +11.9% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| esbuild-command vs no-tool | thinking tokens | 5,428 | 5,766 | +6.2% | +7.8% | +10.4% | -0.3% to +26.8% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| no-indent-command vs no-tool | cost in dollars | 1.6483 | 1.6745 | +1.6% | +2.2% | +2.0% | -2.2% to +6.0% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| no-indent-command vs no-tool | total time in ms | 311,487 | 329,787 | +5.9% | +4.3% | +5.4% | -16.7% to +34.1% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| no-indent-command vs no-tool | time waiting for the model in ms | 175,629 | 178,502 | +1.6% | +3.9% | +2.0% | -4.6% to +5.6% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| no-indent-command vs no-tool | time waiting for the first token in ms | 54,767 | 59,473 | +8.6% | +8.3% | +8.2% | +5.5% to +11.9% | 0 / 12 / 1 | 0.0005 | 0 | slower |
| no-indent-command vs no-tool | time of the model at work in ms | 121,843 | 119,646 | -1.8% | +3.1% | -1.7% | -13.7% to +3.5% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| no-indent-command vs no-tool | rest of the time in ms | 6,895 | 7,021 | +1.8% | +2.0% | +1.7% | -2.4% to +6.1% | 3 / 8 / 2 | 0.2266 | 0 | not proven |
| no-indent-command vs no-tool | requests | 55.6 | 64 | +15.1% | +12.1% | +14.0% | +10.7% to +19.2% | 0 / 13 / 0 | 0.0002 | 0 | more requests |
| no-indent-command vs no-tool | reasoning calls | 33.3 | 38.8 | +16.5% | +16.7% | +14.7% | +4.1% to +25.0% | 2 / 9 / 2 | 0.0654 | 0 | not proven |
| no-indent-command vs no-tool | tokens from the cache in percent | 68.07 | 71.91 | +5.6% | +4.5% | +5.6% | +3.4% to +8.8% | 12 / 1 / 0 | 0.0034 | 0 | not proven |
| no-indent-command vs no-tool | tokens from the cache after the first request in percent | 88.88 | 90.03 | +1.3% | +1.8% | +1.3% | -0.7% to +2.6% | 7 / 3 / 3 | 0.3438 | 0 | not proven |
| no-indent-command vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| no-indent-command vs no-tool | facts kept in what the agent read in percent | 98.46 | 99.23 | +0.8% | 0.0% | +0.9% | -0.2% to +1.8% | 1 / 0 / 12 | 1.0000 | 0 | not proven |
| no-indent-command vs no-tool | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 6 | 1.0000 | 7 | no change |
| no-indent-command vs no-tool | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| no-indent-command vs no-tool | time to the first answer in ms | 220,147 | 230,281 | +4.6% | +7.4% | +6.4% | -12.4% to +24.9% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| no-indent-command vs no-tool | time in tools in ms | 137,731 | 129,710 | -5.8% | -8.1% | -15.3% | -50.7% to +47.5% | 8 / 5 / 0 | 0.5811 | 0 | not proven |
| no-indent-command vs no-tool | steps | 55.6 | 64 | +15.1% | +12.1% | +14.0% | +10.7% to +19.2% | 0 / 13 / 0 | 0.0002 | 0 | more steps |
| no-indent-command vs no-tool | tool calls | 42.9 | 60.2 | +40.3% | +28.6% | +34.8% | +24.1% to +50.6% | 0 / 13 / 0 | 0.0002 | 0 | more tool calls |
| no-indent-command vs no-tool | commands that asked the internet | 2.2 | 3.3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (6 of 13 jobs have any) |
| no-indent-command vs no-tool | fresh input tokens | 333,833 | 334,598 | +0.2% | -0.1% | +0.6% | -3.2% to +4.6% | 5 / 6 / 2 | 1.0000 | 0 | not proven |
| no-indent-command vs no-tool | cached input tokens | 948,762 | 1,127,342 | +18.8% | +14.0% | +17.8% | +12.5% to +26.1% | 0 / 13 / 0 | 0.0002 | 0 | more cached input tokens |
| no-indent-command vs no-tool | output tokens | 21,832 | 22,363 | +2.4% | +5.3% | +2.7% | -5.5% to +8.4% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| no-indent-command vs no-tool | thinking tokens | 5,428 | 5,533 | +1.9% | +10.3% | +4.4% | -6.0% to +13.5% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| esbuild-command vs no-indent-command | cost in dollars | 1.6745 | 1.6472 | -1.6% | -2.2% | -1.6% | -4.3% to +1.6% | 8 / 4 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-indent-command | total time in ms | 329,787 | 278,961 | -15.4% | +1.2% | -2.8% | -24.9% to +18.0% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| esbuild-command vs no-indent-command | time waiting for the model in ms | 178,502 | 179,082 | +0.3% | -0.8% | +1.5% | -2.9% to +10.2% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | time waiting for the first token in ms | 59,473 | 58,426 | -1.8% | -3.0% | -0.2% | -6.5% to +9.5% | 7 / 5 / 1 | 0.7744 | 0 | not proven |
| esbuild-command vs no-indent-command | time of the model at work in ms | 119,646 | 121,486 | +1.5% | -0.2% | +2.7% | -2.1% to +11.4% | 6 / 5 / 2 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | rest of the time in ms | 7,021 | 7,232 | +3.0% | +3.4% | +2.9% | -4.7% to +12.6% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| esbuild-command vs no-indent-command | requests | 64 | 61.1 | -4.5% | -5.4% | -2.7% | -8.2% to +5.4% | 8 / 4 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-indent-command | reasoning calls | 38.8 | 36.8 | -5.2% | 0.0% | -1.9% | -12.4% to +9.9% | 6 / 5 / 2 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | tokens from the cache in percent | 71.91 | 72.76 | +1.2% | -0.9% | +1.5% | -1.6% to +6.3% | 4 / 6 / 3 | 0.7539 | 0 | not proven |
| esbuild-command vs no-indent-command | tokens from the cache after the first request in percent | 90.03 | 90.57 | +0.6% | 0.0% | +0.6% | -0.6% to +2.9% | 5 / 5 / 3 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild-command vs no-indent-command | facts kept in what the agent read in percent | 99.23 | 96.92 | -2.3% | 0.0% | -3.0% | -19.8% to +2.6% | 1 / 1 / 11 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | facts kept in the answer in percent | 100 | 93.33 | -6.7% | 0.0% | -8.0% | -15.4% to +4.2% | 0 / 1 / 5 | 1.0000 | 7 | not proven |
| esbuild-command vs no-indent-command | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| esbuild-command vs no-indent-command | time to the first answer in ms | 230,281 | 221,004 | -4.0% | +1.1% | -1.0% | -18.0% to +16.7% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| esbuild-command vs no-indent-command | time in tools in ms | 129,710 | 95,803 | -26.1% | +15.1% | +23.3% | -11.3% to +89.9% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-indent-command | steps | 64 | 61.1 | -4.5% | -5.4% | -2.7% | -8.2% to +5.4% | 8 / 4 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-indent-command | tool calls | 60.2 | 55.1 | -8.5% | -7.1% | -5.4% | -14.4% to +7.7% | 8 / 5 / 0 | 0.5811 | 0 | not proven |
| esbuild-command vs no-indent-command | commands that asked the internet | 3.3 | 1.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (6 of 13 jobs have any) |
| esbuild-command vs no-indent-command | fresh input tokens | 334,598 | 330,077 | -1.4% | -2.4% | -1.4% | -4.2% to +1.4% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | cached input tokens | 1,127,342 | 1,051,417 | -6.7% | -3.8% | -2.9% | -11.1% to +10.0% | 8 / 5 / 0 | 0.5811 | 0 | not proven |
| esbuild-command vs no-indent-command | output tokens | 22,363 | 22,200 | -0.7% | -0.7% | +0.5% | -4.8% to +9.6% | 5 / 4 / 4 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | thinking tokens | 5,533 | 5,766 | +4.2% | +5.7% | +5.8% | -2.1% to +20.6% | 5 / 8 / 0 | 0.5811 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: esbuild-command vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-repo | cost in dollars | 13 | 13 | 1.6483 | 1.6472 | -0.1% | +0.3% | -3.3% to +4.7% | not proven | not measured |
| esbuild-repo | total time in ms | 13 | 13 | 311,487 | 278,961 | -10.4% | +2.5% | -17.8% to +25.0% | not proven | not measured |
| esbuild-repo | time waiting for the model in ms | 13 | 13 | 175,629 | 179,082 | +2.0% | +3.5% | -1.3% to +14.0% | not proven | not measured |
| esbuild-repo | time waiting for the first token in ms | 13 | 13 | 54,767 | 58,426 | +6.7% | +8.0% | +3.0% to +17.6% | slower | not measured |
| esbuild-repo | time of the model at work in ms | 13 | 13 | 121,843 | 121,486 | -0.3% | +1.0% | -4.7% to +10.2% | not proven | not measured |
| esbuild-repo | rest of the time in ms | 13 | 13 | 6,895 | 7,232 | +4.9% | +4.7% | -2.9% to +14.4% | not proven | not measured |
| esbuild-repo | requests | 13 | 13 | 55.6 | 61.1 | +9.9% | +10.9% | +4.4% to +19.0% | more requests | not measured |
| esbuild-repo | reasoning calls | 13 | 13 | 33.3 | 36.8 | +10.5% | +12.5% | +1.0% to +24.2% | not proven | not measured |
| esbuild-repo | tokens from the cache in percent | 13 | 13 | 68.07 | 72.76 | +6.9% | +7.2% | +3.6% to +13.6% | more tokens from the cache in percent | not measured |
| esbuild-repo | tokens from the cache after the first request in percent | 13 | 13 | 88.88 | 90.57 | +1.9% | +1.9% | +0.1% to +3.0% | more tokens from the cache after the first request in percent | not measured |
| esbuild-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-repo | facts kept in what the agent read in percent | 13 | 13 | 98.46 | 96.92 | -1.6% | -2.1% | -12.9% to +4.7% | not proven | not measured |
| esbuild-repo | facts kept in the answer in percent | 6 | 6 | 100 | 93.33 | -6.7% | -8.0% | -15.4% to +4.2% | not proven | not measured |
| esbuild-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-repo | time to the first answer in ms | 13 | 13 | 220,147 | 221,004 | +0.4% | +5.3% | -3.1% to +20.4% | not proven | not measured |
| esbuild-repo | time in tools in ms | 13 | 13 | 137,731 | 95,803 | -30.4% | +7.6% | -41.4% to +85.1% | not proven | not measured |
| esbuild-repo | steps | 13 | 13 | 55.6 | 61.1 | +9.9% | +10.9% | +4.4% to +19.0% | more steps | not measured |
| esbuild-repo | tool calls | 13 | 13 | 42.9 | 55.1 | +28.4% | +27.5% | +14.4% to +41.5% | more tool calls | not measured |
| esbuild-repo | commands that asked the internet | 13 | 13 | 2.2 | 1.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| esbuild-repo | fresh input tokens | 13 | 13 | 333,833 | 330,077 | -1.1% | -0.9% | -4.6% to +3.1% | not proven | not measured |
| esbuild-repo | cached input tokens | 13 | 13 | 948,762 | 1,051,417 | +10.8% | +14.4% | +4.6% to +29.0% | not proven | not measured |
| esbuild-repo | output tokens | 13 | 13 | 21,832 | 22,200 | +1.7% | +3.2% | -2.0% to +11.9% | not proven | not measured |
| esbuild-repo | thinking tokens | 13 | 13 | 5,428 | 5,766 | +6.2% | +10.4% | -0.3% to +26.8% | not proven | not measured |

## By group: no-indent-command vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-repo | cost in dollars | 13 | 13 | 1.6483 | 1.6745 | +1.6% | +2.0% | -2.2% to +6.0% | not proven | not measured |
| esbuild-repo | total time in ms | 13 | 13 | 311,487 | 329,787 | +5.9% | +5.4% | -16.7% to +34.1% | not proven | not measured |
| esbuild-repo | time waiting for the model in ms | 13 | 13 | 175,629 | 178,502 | +1.6% | +2.0% | -4.6% to +5.6% | not proven | not measured |
| esbuild-repo | time waiting for the first token in ms | 13 | 13 | 54,767 | 59,473 | +8.6% | +8.2% | +5.5% to +11.9% | slower | not measured |
| esbuild-repo | time of the model at work in ms | 13 | 13 | 121,843 | 119,646 | -1.8% | -1.7% | -13.7% to +3.5% | not proven | not measured |
| esbuild-repo | rest of the time in ms | 13 | 13 | 6,895 | 7,021 | +1.8% | +1.7% | -2.4% to +6.1% | not proven | not measured |
| esbuild-repo | requests | 13 | 13 | 55.6 | 64 | +15.1% | +14.0% | +10.7% to +19.2% | more requests | not measured |
| esbuild-repo | reasoning calls | 13 | 13 | 33.3 | 38.8 | +16.5% | +14.7% | +4.1% to +25.0% | not proven | not measured |
| esbuild-repo | tokens from the cache in percent | 13 | 13 | 68.07 | 71.91 | +5.6% | +5.6% | +3.4% to +8.8% | more tokens from the cache in percent | not measured |
| esbuild-repo | tokens from the cache after the first request in percent | 13 | 13 | 88.88 | 90.03 | +1.3% | +1.3% | -0.7% to +2.6% | not proven | not measured |
| esbuild-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-repo | facts kept in what the agent read in percent | 13 | 13 | 98.46 | 99.23 | +0.8% | +0.9% | -0.2% to +1.8% | not proven | not measured |
| esbuild-repo | facts kept in the answer in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| esbuild-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-repo | time to the first answer in ms | 13 | 13 | 220,147 | 230,281 | +4.6% | +6.4% | -12.4% to +24.9% | not proven | not measured |
| esbuild-repo | time in tools in ms | 13 | 13 | 137,731 | 129,710 | -5.8% | -15.3% | -50.7% to +47.5% | not proven | not measured |
| esbuild-repo | steps | 13 | 13 | 55.6 | 64 | +15.1% | +14.0% | +10.7% to +19.2% | more steps | not measured |
| esbuild-repo | tool calls | 13 | 13 | 42.9 | 60.2 | +40.3% | +34.8% | +24.1% to +50.6% | more tool calls | not measured |
| esbuild-repo | commands that asked the internet | 13 | 13 | 2.2 | 3.3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (6 of 13 jobs have any) | not measured |
| esbuild-repo | fresh input tokens | 13 | 13 | 333,833 | 334,598 | +0.2% | +0.6% | -3.2% to +4.6% | not proven | not measured |
| esbuild-repo | cached input tokens | 13 | 13 | 948,762 | 1,127,342 | +18.8% | +17.8% | +12.5% to +26.1% | more cached input tokens | not measured |
| esbuild-repo | output tokens | 13 | 13 | 21,832 | 22,363 | +2.4% | +2.7% | -5.5% to +8.4% | not proven | not measured |
| esbuild-repo | thinking tokens | 13 | 13 | 5,428 | 5,533 | +1.9% | +4.4% | -6.0% to +13.5% | not proven | not measured |

## By group: esbuild-command vs no-indent-command

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-repo | cost in dollars | 13 | 13 | 1.6745 | 1.6472 | -1.6% | -1.6% | -4.3% to +1.6% | not proven | not measured |
| esbuild-repo | total time in ms | 13 | 13 | 329,787 | 278,961 | -15.4% | -2.8% | -24.9% to +18.0% | not proven | not measured |
| esbuild-repo | time waiting for the model in ms | 13 | 13 | 178,502 | 179,082 | +0.3% | +1.5% | -2.9% to +10.2% | not proven | not measured |
| esbuild-repo | time waiting for the first token in ms | 13 | 13 | 59,473 | 58,426 | -1.8% | -0.2% | -6.5% to +9.5% | not proven | not measured |
| esbuild-repo | time of the model at work in ms | 13 | 13 | 119,646 | 121,486 | +1.5% | +2.7% | -2.1% to +11.4% | not proven | not measured |
| esbuild-repo | rest of the time in ms | 13 | 13 | 7,021 | 7,232 | +3.0% | +2.9% | -4.7% to +12.6% | not proven | not measured |
| esbuild-repo | requests | 13 | 13 | 64 | 61.1 | -4.5% | -2.7% | -8.2% to +5.4% | not proven | not measured |
| esbuild-repo | reasoning calls | 13 | 13 | 38.8 | 36.8 | -5.2% | -1.9% | -12.4% to +9.9% | not proven | not measured |
| esbuild-repo | tokens from the cache in percent | 13 | 13 | 71.91 | 72.76 | +1.2% | +1.5% | -1.6% to +6.3% | not proven | not measured |
| esbuild-repo | tokens from the cache after the first request in percent | 13 | 13 | 90.03 | 90.57 | +0.6% | +0.6% | -0.6% to +2.9% | not proven | not measured |
| esbuild-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-repo | facts kept in what the agent read in percent | 13 | 13 | 99.23 | 96.92 | -2.3% | -3.0% | -19.8% to +2.6% | not proven | not measured |
| esbuild-repo | facts kept in the answer in percent | 6 | 6 | 100 | 93.33 | -6.7% | -8.0% | -15.4% to +4.2% | not proven | not measured |
| esbuild-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-repo | time to the first answer in ms | 13 | 13 | 230,281 | 221,004 | -4.0% | -1.0% | -18.0% to +16.7% | not proven | not measured |
| esbuild-repo | time in tools in ms | 13 | 13 | 129,710 | 95,803 | -26.1% | +23.3% | -11.3% to +89.9% | not proven | not measured |
| esbuild-repo | steps | 13 | 13 | 64 | 61.1 | -4.5% | -2.7% | -8.2% to +5.4% | not proven | not measured |
| esbuild-repo | tool calls | 13 | 13 | 60.2 | 55.1 | -8.5% | -5.4% | -14.4% to +7.7% | not proven | not measured |
| esbuild-repo | commands that asked the internet | 13 | 13 | 3.3 | 1.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (6 of 13 jobs have any) | not measured |
| esbuild-repo | fresh input tokens | 13 | 13 | 334,598 | 330,077 | -1.4% | -1.4% | -4.2% to +1.4% | not proven | not measured |
| esbuild-repo | cached input tokens | 13 | 13 | 1,127,342 | 1,051,417 | -6.7% | -2.9% | -11.1% to +10.0% | not proven | not measured |
| esbuild-repo | output tokens | 13 | 13 | 22,363 | 22,200 | -0.7% | +0.5% | -4.8% to +9.6% | not proven | not measured |
| esbuild-repo | thinking tokens | 13 | 13 | 5,533 | 5,766 | +4.2% | +5.8% | -2.1% to +20.6% | not proven | not measured |

## Every item: cost in dollars

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 0.135473 | 0.126952 | 0.124583 |
| `minify-repo-busboy` | 0.148703 | 0.132402 | 0.145881 |
| `minify-repo-commander` | 0.179467 | 0.175902 | 0.181416 |
| `minify-repo-ejs` | 0.149749 | 0.145469 | 0.135741 |
| `minify-repo-express` | 0.0921914 | 0.0937078 | 0.0978007 |
| `minify-repo-koa` | 0.117663 | 0.115162 | 0.12026 |
| `minify-repo-multer` | 0.103159 | 0.11512 | 0.109207 |
| `minify-repo-mustache` | 0.115602 | 0.129517 | 0.12913 |
| `minify-repo-qs` | 0.112778 | 0.119457 | 0.127952 |
| `minify-repo-router` | 0.106872 | 0.103222 | 0.105441 |
| `minify-repo-semver` | 0.14381 | 0.140716 | 0.149725 |
| `minify-repo-session` | 0.106832 | 0.109943 | 0.112398 |
| `minify-repo-ws` | 0.13601 | 0.139633 | 0.134961 |

## Every item: total time in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 18,056 | 17,402 | 16,604 |
| `minify-repo-busboy` | 17,639 | 21,359 | 20,815 |
| `minify-repo-commander` | 102,253 | 64,204 | 124,933 |
| `minify-repo-ejs` | 44,354 | 21,175 | 20,345 |
| `minify-repo-express` | 9,260 | 9,962 | 9,520 |
| `minify-repo-koa` | 15,033 | 14,725 | 31,362 |
| `minify-repo-multer` | 8,690 | 11,547 | 9,082 |
| `minify-repo-mustache` | 15,826 | 15,356 | 16,031 |
| `minify-repo-qs` | 12,111 | 12,333 | 12,629 |
| `minify-repo-router` | 11,314 | 10,447 | 10,471 |
| `minify-repo-semver` | 15,025 | 15,643 | 16,902 |
| `minify-repo-session` | 9,606 | 21,321 | 21,069 |
| `minify-repo-ws` | 32,320 | 43,488 | 20,024 |

## Every item: time waiting for the model in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 14,121 | 13,791 | 12,936 |
| `minify-repo-busboy` | 13,789 | 13,192 | 13,840 |
| `minify-repo-commander` | 28,197 | 27,312 | 29,618 |
| `minify-repo-ejs` | 20,090 | 18,441 | 17,388 |
| `minify-repo-express` | 8,231 | 8,746 | 8,505 |
| `minify-repo-koa` | 11,730 | 12,307 | 12,983 |
| `minify-repo-multer` | 8,015 | 10,823 | 8,403 |
| `minify-repo-mustache` | 14,080 | 13,751 | 14,538 |
| `minify-repo-qs` | 11,125 | 11,495 | 11,816 |
| `minify-repo-router` | 10,072 | 9,697 | 9,780 |
| `minify-repo-semver` | 13,671 | 14,029 | 15,293 |
| `minify-repo-session` | 8,509 | 9,154 | 8,842 |
| `minify-repo-ws` | 14,000 | 16,344 | 14,558 |

## Every item: time waiting for the first token in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 6,128 | 6,493 | 6,771 |
| `minify-repo-busboy` | 4,548 | 4,567 | 4,924 |
| `minify-repo-commander` | 7,106 | 6,665 | 7,832 |
| `minify-repo-ejs` | 4,960 | 5,290 | 5,130 |
| `minify-repo-express` | 2,404 | 2,690 | 2,773 |
| `minify-repo-koa` | 3,201 | 3,329 | 3,458 |
| `minify-repo-multer` | 2,174 | 3,049 | 2,315 |
| `minify-repo-mustache` | 4,791 | 5,372 | 5,206 |
| `minify-repo-qs` | 3,528 | 3,471 | 3,831 |
| `minify-repo-router` | 2,941 | 3,120 | 3,113 |
| `minify-repo-semver` | 4,996 | 5,055 | 5,992 |
| `minify-repo-session` | 2,815 | 3,139 | 2,842 |
| `minify-repo-ws` | 5,174 | 6,186 | 5,287 |

## Every item: time of the model at work in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 7,959 | 7,235 | 6,106 |
| `minify-repo-busboy` | 9,282 | 8,708 | 8,953 |
| `minify-repo-commander` | 21,158 | 20,707 | 21,813 |
| `minify-repo-ejs` | 15,235 | 13,277 | 12,306 |
| `minify-repo-express` | 6,102 | 6,285 | 6,002 |
| `minify-repo-koa` | 8,757 | 9,207 | 9,593 |
| `minify-repo-multer` | 5,915 | 7,831 | 6,159 |
| `minify-repo-mustache` | 9,347 | 8,447 | 9,412 |
| `minify-repo-qs` | 7,636 | 7,944 | 7,960 |
| `minify-repo-router` | 7,175 | 6,599 | 6,674 |
| `minify-repo-semver` | 8,758 | 9,082 | 9,412 |
| `minify-repo-session` | 5,703 | 6,019 | 6,014 |
| `minify-repo-ws` | 8,817 | 10,145 | 9,241 |

## Every item: rest of the time in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 475.286 | 550.714 | 488 |
| `minify-repo-busboy` | 512.5 | 479.375 | 522.875 |
| `minify-repo-commander` | 530 | 524.875 | 476.625 |
| `minify-repo-ejs` | 554.571 | 802.286 | 580.143 |
| `minify-repo-express` | 452 | 482.167 | 496.333 |
| `minify-repo-koa` | 751.167 | 603 | 752.667 |
| `minify-repo-multer` | 441.571 | 461.857 | 440.286 |
| `minify-repo-mustache` | 573.286 | 547.857 | 530 |
| `minify-repo-qs` | 547.25 | 627.875 | 524.875 |
| `minify-repo-router` | 470.25 | 486 | 478.875 |
| `minify-repo-semver` | 492.875 | 550.25 | 523.75 |
| `minify-repo-session` | 561.889 | 605.667 | 660.111 |
| `minify-repo-ws` | 532.75 | 510.125 | 546.375 |

## Every item: requests

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 5.9 | 6 | 6.6 |
| `minify-repo-busboy` | 5 | 5.5 | 5.9 |
| `minify-repo-commander` | 7.3 | 6.9 | 8.4 |
| `minify-repo-ejs` | 5.1 | 5.3 | 5.6 |
| `minify-repo-express` | 2.7 | 3.1 | 2.9 |
| `minify-repo-koa` | 3.3 | 3.4 | 3.7 |
| `minify-repo-multer` | 2.7 | 3.6 | 2.9 |
| `minify-repo-mustache` | 4.7 | 5.9 | 6 |
| `minify-repo-qs` | 3.7 | 3.6 | 4.2 |
| `minify-repo-router` | 3 | 3.3 | 3.3 |
| `minify-repo-semver` | 4.7 | 5.2 | 5.7 |
| `minify-repo-session` | 2.9 | 3.4 | 3.1 |
| `minify-repo-ws` | 4.6 | 5.9 | 5.7 |

## Every item: reasoning calls

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 3.2 | 2.7 | 3.1 |
| `minify-repo-busboy` | 2.9 | 3.5 | 3.8 |
| `minify-repo-commander` | 5.1 | 4.7 | 6.1 |
| `minify-repo-ejs` | 2.5 | 3 | 2.8 |
| `minify-repo-express` | 1.7 | 2.1 | 1.7 |
| `minify-repo-koa` | 2.5 | 2.4 | 2.5 |
| `minify-repo-multer` | 1.5 | 1.8 | 1.3 |
| `minify-repo-mustache` | 3.2 | 4.1 | 4 |
| `minify-repo-qs` | 2 | 2 | 2.9 |
| `minify-repo-router` | 1.8 | 2.1 | 2.1 |
| `minify-repo-semver` | 3 | 2.9 | 3.3 |
| `minify-repo-session` | 1.5 | 2.2 | 1.9 |
| `minify-repo-ws` | 2.4 | 3.3 | 3.3 |

## Every item: tokens from the cache in percent

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 80.0718 | 80.7974 | 82.6296 |
| `minify-repo-busboy` | 75.3217 | 78.7623 | 79.4654 |
| `minify-repo-commander` | 82.3117 | 82.0468 | 84.6858 |
| `minify-repo-ejs` | 75.0241 | 76.7545 | 78.3715 |
| `minify-repo-express` | 59.2769 | 65.5873 | 60.1884 |
| `minify-repo-koa` | 60.2193 | 63.3796 | 66.028 |
| `minify-repo-multer` | 55.9111 | 66.1392 | 58.4525 |
| `minify-repo-mustache` | 63.8399 | 80.305 | 74.1873 |
| `minify-repo-qs` | 68.1248 | 67.0396 | 71.1602 |
| `minify-repo-router` | 60.1467 | 64.1752 | 63.5964 |
| `minify-repo-semver` | 72.0653 | 77.1997 | 78.2678 |
| `minify-repo-session` | 59.1542 | 63.9186 | 58.4627 |
| `minify-repo-ws` | 73.3846 | 79.8227 | 79.2711 |

## Every item: tokens from the cache after the first request in percent

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 92.1132 | 93.4315 | 94.4779 |
| `minify-repo-busboy` | 87.8923 | 92.0257 | 90.8844 |
| `minify-repo-commander` | 91.4246 | 91.4598 | 93.0615 |
| `minify-repo-ejs` | 88.8841 | 90.2128 | 92.0265 |
| `minify-repo-express` | 92.3371 | 94.3914 | 89.9946 |
| `minify-repo-koa` | 85.1229 | 88.2493 | 87.6668 |
| `minify-repo-multer` | 85.7968 | 87.4562 | 86.3494 |
| `minify-repo-mustache` | 93.2944 | 92.5366 | 93.7493 |
| `minify-repo-qs` | 89.9772 | 87.0783 | 88.5408 |
| `minify-repo-router` | 88.0471 | 90.7885 | 88.7999 |
| `minify-repo-semver` | 87.2862 | 90.6928 | 90.8812 |
| `minify-repo-session` | 84.7191 | 86.8429 | 81.701 |
| `minify-repo-ws` | 88.5858 | 92.3068 | 92.2785 |

## Every item: cache breaks

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 0 | 0 | 0 |
| `minify-repo-busboy` | 0 | 0 | 0 |
| `minify-repo-commander` | 0 | 0 | 0 |
| `minify-repo-ejs` | 0 | 0 | 0 |
| `minify-repo-express` | 0 | 0 | 0 |
| `minify-repo-koa` | 0 | 0 | 0 |
| `minify-repo-multer` | 0 | 0 | 0 |
| `minify-repo-mustache` | 0 | 0 | 0 |
| `minify-repo-qs` | 0 | 0 | 0 |
| `minify-repo-router` | 0 | 0 | 0 |
| `minify-repo-semver` | 0 | 0 | 0 |
| `minify-repo-session` | 0 | 0 | 0 |
| `minify-repo-ws` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 100 | 100 | 100 |
| `minify-repo-busboy` | 100 | 100 | 100 |
| `minify-repo-commander` | 100 | 100 | 100 |
| `minify-repo-ejs` | 100 | 100 | 100 |
| `minify-repo-express` | 100 | 100 | 100 |
| `minify-repo-koa` | 100 | 100 | 100 |
| `minify-repo-multer` | 100 | 60 | 100 |
| `minify-repo-mustache` | 80 | 100 | 90 |
| `minify-repo-qs` | 100 | 100 | 100 |
| `minify-repo-router` | 100 | 100 | 100 |
| `minify-repo-semver` | 100 | 100 | 100 |
| `minify-repo-session` | 100 | 100 | 100 |
| `minify-repo-ws` | 100 | 100 | 100 |

## Every item: facts kept in the answer in percent

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | no data | no data | no data |
| `minify-repo-busboy` | no data | no data | no data |
| `minify-repo-commander` | no data | no data | no data |
| `minify-repo-ejs` | no data | no data | no data |
| `minify-repo-express` | 100 | 100 | 100 |
| `minify-repo-koa` | 100 | 100 | 100 |
| `minify-repo-multer` | 100 | 60 | 100 |
| `minify-repo-mustache` | no data | no data | no data |
| `minify-repo-qs` | 100 | 100 | 100 |
| `minify-repo-router` | 100 | 100 | 100 |
| `minify-repo-semver` | no data | no data | no data |
| `minify-repo-session` | 100 | 100 | 100 |
| `minify-repo-ws` | no data | no data | no data |

## Every item: wrong statements in the answer

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | no data | no data | no data |
| `minify-repo-busboy` | no data | no data | no data |
| `minify-repo-commander` | no data | no data | no data |
| `minify-repo-ejs` | no data | no data | no data |
| `minify-repo-express` | no data | no data | no data |
| `minify-repo-koa` | no data | no data | no data |
| `minify-repo-multer` | no data | no data | no data |
| `minify-repo-mustache` | no data | no data | no data |
| `minify-repo-qs` | no data | no data | no data |
| `minify-repo-router` | no data | no data | no data |
| `minify-repo-semver` | no data | no data | no data |
| `minify-repo-session` | no data | no data | no data |
| `minify-repo-ws` | no data | no data | no data |

## Every item: time to the first answer in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 17,035 | 16,944 | 13,455 |
| `minify-repo-busboy` | 15,412 | 21,334 | 18,431 |
| `minify-repo-commander` | 55,311 | 46,506 | 59,406 |
| `minify-repo-ejs` | 15,264 | 16,587 | 18,030 |
| `minify-repo-express` | 9,231 | 9,933 | 9,494 |
| `minify-repo-koa` | 12,944 | 12,393 | 25,316 |
| `minify-repo-multer` | 8,663 | 10,960 | 9,055 |
| `minify-repo-mustache` | 15,085 | 13,720 | 13,573 |
| `minify-repo-qs` | 11,364 | 10,390 | 12,606 |
| `minify-repo-router` | 7,322 | 10,423 | 10,442 |
| `minify-repo-semver` | 12,711 | 12,951 | 15,275 |
| `minify-repo-session` | 9,057 | 9,407 | 9,073 |
| `minify-repo-ws` | 30,748 | 29,455 | 16,126 |

## Every item: time in tools in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 3,401 | 3,023 | 3,126 |
| `minify-repo-busboy` | 3,297 | 7,605 | 6,414 |
| `minify-repo-commander` | 73,644 | 36,934 | 97,602 |
| `minify-repo-ejs` | 32,579 | 1,545 | 2,302 |
| `minify-repo-express` | 166.333 | 523.333 | 162.167 |
| `minify-repo-koa` | 1,635 | 2,415 | 1,102 |
| `minify-repo-multer` | 109.857 | 131.429 | 114.143 |
| `minify-repo-mustache` | 784 | 828.857 | 564.143 |
| `minify-repo-qs` | 325.125 | 245.25 | 282 |
| `minify-repo-router` | 821.5 | 245.375 | 204.125 |
| `minify-repo-semver` | 742.625 | 934.625 | 826 |
| `minify-repo-session` | 526.222 | 11,557 | 11,554 |
| `minify-repo-ws` | 19,700 | 29,816 | 5,458 |

## Every item: steps

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 5.9 | 6 | 6.6 |
| `minify-repo-busboy` | 5 | 5.5 | 5.9 |
| `minify-repo-commander` | 7.3 | 6.9 | 8.4 |
| `minify-repo-ejs` | 5.1 | 5.3 | 5.6 |
| `minify-repo-express` | 2.7 | 3.1 | 2.9 |
| `minify-repo-koa` | 3.3 | 3.4 | 3.7 |
| `minify-repo-multer` | 2.7 | 3.6 | 2.9 |
| `minify-repo-mustache` | 4.7 | 5.9 | 6 |
| `minify-repo-qs` | 3.7 | 3.6 | 4.2 |
| `minify-repo-router` | 3 | 3.3 | 3.3 |
| `minify-repo-semver` | 4.7 | 5.2 | 5.7 |
| `minify-repo-session` | 2.9 | 3.4 | 3.1 |
| `minify-repo-ws` | 4.6 | 5.9 | 5.7 |

## Every item: tool calls

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 4.9 | 5.9 | 6.3 |
| `minify-repo-busboy` | 4 | 6.3 | 5.5 |
| `minify-repo-commander` | 6.3 | 6.6 | 8.9 |
| `minify-repo-ejs` | 4.2 | 4.6 | 5.4 |
| `minify-repo-express` | 1.7 | 2.2 | 1.9 |
| `minify-repo-koa` | 2.3 | 2.4 | 2.9 |
| `minify-repo-multer` | 1.7 | 2.6 | 1.9 |
| `minify-repo-mustache` | 3.7 | 5.5 | 6.5 |
| `minify-repo-qs` | 2.7 | 2.6 | 3.3 |
| `minify-repo-router` | 2 | 2.6 | 2.8 |
| `minify-repo-semver` | 3.7 | 5.1 | 6.5 |
| `minify-repo-session` | 1.9 | 2.4 | 2.2 |
| `minify-repo-ws` | 3.8 | 6.3 | 6.1 |

## Every item: commands that asked the internet

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 0 | 0 | 0 |
| `minify-repo-busboy` | 0 | 0.2 | 0.1 |
| `minify-repo-commander` | 1 | 0.3 | 1.9 |
| `minify-repo-ejs` | 0.6 | 0.3 | 0.3 |
| `minify-repo-express` | 0 | 0 | 0 |
| `minify-repo-koa` | 0 | 0 | 0.1 |
| `minify-repo-multer` | 0 | 0 | 0 |
| `minify-repo-mustache` | 0 | 0 | 0 |
| `minify-repo-qs` | 0 | 0 | 0 |
| `minify-repo-router` | 0 | 0 | 0 |
| `minify-repo-semver` | 0 | 0 | 0 |
| `minify-repo-session` | 0 | 0.1 | 0.1 |
| `minify-repo-ws` | 0.6 | 0.6 | 0.8 |

## Every item: fresh input tokens

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 27,000 | 25,088 | 24,578 |
| `minify-repo-busboy` | 30,259 | 26,224 | 29,149 |
| `minify-repo-commander` | 31,488 | 31,045 | 30,527 |
| `minify-repo-ejs` | 28,390 | 27,953 | 25,899 |
| `minify-repo-express` | 19,956 | 19,979 | 21,078 |
| `minify-repo-koa` | 24,762 | 23,920 | 24,738 |
| `minify-repo-multer` | 22,648 | 24,331 | 23,943 |
| `minify-repo-mustache` | 23,023 | 25,473 | 24,941 |
| `minify-repo-qs` | 23,643 | 25,323 | 26,659 |
| `minify-repo-router` | 22,741 | 21,977 | 22,527 |
| `minify-repo-semver` | 29,180 | 28,137 | 29,526 |
| `minify-repo-session` | 23,581 | 23,962 | 24,762 |
| `minify-repo-ws` | 27,163 | 26,664 | 26,271 |

## Every item: cached input tokens

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 109,804 | 106,360 | 118,284 |
| `minify-repo-busboy` | 94,992 | 98,532 | 115,130 |
| `minify-repo-commander` | 156,717 | 144,132 | 178,906 |
| `minify-repo-ejs` | 92,655 | 97,032 | 98,296 |
| `minify-repo-express` | 30,762 | 38,488 | 35,055 |
| `minify-repo-koa` | 48,758 | 49,949 | 55,576 |
| `minify-repo-multer` | 31,421 | 50,049 | 35,411 |
| `minify-repo-mustache` | 79,187 | 107,354 | 111,565 |
| `minify-repo-qs` | 56,124 | 54,973 | 71,793 |
| `minify-repo-router` | 40,531 | 44,649 | 44,050 |
| `minify-repo-semver` | 91,632 | 100,354 | 117,787 |
| `minify-repo-session` | 36,317 | 47,801 | 40,080 |
| `minify-repo-ws` | 79,861 | 111,745 | 105,408 |

## Every item: output tokens

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 1,652 | 1,599 | 1,447 |
| `minify-repo-busboy` | 1,819 | 1,767 | 1,780 |
| `minify-repo-commander` | 3,787 | 3,734 | 4,145 |
| `minify-repo-ejs` | 2,695 | 2,397 | 2,234 |
| `minify-repo-express` | 930.4 | 995.5 | 999.4 |
| `minify-repo-koa` | 1,375 | 1,450 | 1,577 |
| `minify-repo-multer` | 943.7 | 1,281 | 990.4 |
| `minify-repo-mustache` | 1,561 | 1,691 | 1,823 |
| `minify-repo-qs` | 1,261 | 1,268 | 1,416 |
| `minify-repo-router` | 1,187 | 1,086 | 1,094 |
| `minify-repo-semver` | 1,794 | 1,815 | 1,986 |
| `minify-repo-session` | 888.7 | 932.8 | 935.6 |
| `minify-repo-ws` | 1,939 | 2,182 | 1,936 |

## Every item: thinking tokens

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 285.6 | 232.5 | 238.6 |
| `minify-repo-busboy` | 248 | 267.3 | 283.6 |
| `minify-repo-commander` | 950 | 985.1 | 1,055 |
| `minify-repo-ejs` | 1,004 | 829.5 | 782.4 |
| `minify-repo-express` | 250.3 | 266.8 | 306.8 |
| `minify-repo-koa` | 501.5 | 577.2 | 553.4 |
| `minify-repo-multer` | 196.9 | 372.8 | 241.5 |
| `minify-repo-mustache` | 402.1 | 399.8 | 378.1 |
| `minify-repo-qs` | 329.5 | 374.8 | 423.6 |
| `minify-repo-router` | 370.5 | 399.3 | 350.6 |
| `minify-repo-semver` | 387 | 437.7 | 395.9 |
| `minify-repo-session` | 230.8 | 278.2 | 259.5 |
| `minify-repo-ws` | 271.7 | 345.3 | 263.7 |

## Every item: right answer

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-busboy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-commander` | 7 of 10 | 8 of 10 | 7 of 10 |
| `minify-repo-ejs` | 10 of 10 | 10 of 10 | 9 of 10 |
| `minify-repo-express` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-koa` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-multer` | 10 of 10 | 6 of 10 | 10 of 10 |
| `minify-repo-mustache` | 8 of 10 | 10 of 10 | 9 of 10 |
| `minify-repo-qs` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-router` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-semver` | 8 of 10 | 9 of 10 | 9 of 10 |
| `minify-repo-session` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-ws` | 9 of 10 | 10 of 10 | 10 of 10 |

## Every item: change passes the check

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-busboy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-commander` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-ejs` | 10 of 10 | 10 of 10 | 9 of 10 |
| `minify-repo-express` | not measured | not measured | not measured |
| `minify-repo-koa` | not measured | not measured | not measured |
| `minify-repo-multer` | not measured | not measured | not measured |
| `minify-repo-mustache` | 8 of 10 | 10 of 10 | 9 of 10 |
| `minify-repo-qs` | not measured | not measured | not measured |
| `minify-repo-router` | not measured | not measured | not measured |
| `minify-repo-semver` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-session` | not measured | not measured | not measured |
| `minify-repo-ws` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: answer names the fact

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | not measured | not measured | not measured |
| `minify-repo-busboy` | not measured | not measured | not measured |
| `minify-repo-commander` | not measured | not measured | not measured |
| `minify-repo-ejs` | not measured | not measured | not measured |
| `minify-repo-express` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-koa` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-multer` | 10 of 10 | 6 of 10 | 10 of 10 |
| `minify-repo-mustache` | not measured | not measured | not measured |
| `minify-repo-qs` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-router` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-semver` | not measured | not measured | not measured |
| `minify-repo-session` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-ws` | not measured | not measured | not measured |

## Every item: nothing false beside the answer

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | not measured | not measured | not measured |
| `minify-repo-busboy` | not measured | not measured | not measured |
| `minify-repo-commander` | not measured | not measured | not measured |
| `minify-repo-ejs` | not measured | not measured | not measured |
| `minify-repo-express` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-koa` | 8 of 10 | 8 of 10 | 9 of 10 |
| `minify-repo-multer` | 10 of 10 | 9 of 10 | 10 of 10 |
| `minify-repo-mustache` | not measured | not measured | not measured |
| `minify-repo-qs` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-router` | 10 of 10 | 9 of 10 | 10 of 10 |
| `minify-repo-semver` | not measured | not measured | not measured |
| `minify-repo-session` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-repo-ws` | not measured | not measured | not measured |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
