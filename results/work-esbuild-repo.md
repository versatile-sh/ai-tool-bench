# Working with esbuild in a repository

**The idea.** Tell the agent to read files through esbuild, and give it jobs that need the comments or change the file.

**Question.** When an agent reads code through esbuild and may still open the original file, is the whole job cheaper?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 jobs: 6 questions whose answer is in a comment, 7 small changes to the code; each in five wordings |
| **Runs** | 5 per job and side, 195 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A question is right when the reason in the comment is named. A change is right when it works, nothing else broke and the file was not replaced by a short copy. |
| **Who judges** | for the 7 jobs that change code a program, which runs the finished code; for the 6 questions two AI models, which read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen JavaScript projects, one job in each, with one agent, one model and one effort. In other languages, or in much smaller files, the numbers can be different. The instruction to use esbuild is ours, because esbuild was not made for this and has no guide for agents. The agent decides by itself how often it follows it. After the recording we repaired six hidden checks and judged the saved work again: one verdict changed, and the side without indentation has 63 right answers in place of 64. Version tested: esbuild 0.28.2. |
| **Provisional** | first part, 65 of 130 pairs |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right answer: 64 of 65 (98.5%, interval 91.8% to 99.7%); answer names the fact: 30 of 30 (100.0%, interval 88.6% to 100.0%); nothing false beside the answer: 28 of 30 (93.3%, interval 78.7% to 98.2%) | 1.6415 | the reference | 250,117 | the reference | 167,342 | the reference | 51,689 | the reference | 115,568 | the reference | 6,073 | the reference | 54.2 | the reference | 32.2 | the reference | 878.444 | the reference | 1,152 | the reference | 0 | the reference | 1,280 | the reference | 600 | the reference | no data | no data | 173,783 | the reference | 76,787 | the reference | 54.2 | the reference | 41.4 | the reference | 1.2 | the reference | 334,231 | the reference | 908,647 | the reference | 21,395 | the reference | 5,464 | the reference |
| esbuild-command | right answer: 63 of 65 (96.9%, interval 89.5% to 99.2%); answer names the fact: 28 of 30 (93.3%, interval 78.7% to 98.2%); nothing false beside the answer: 29 of 30 (96.7%, interval 83.3% to 99.4%) | 1.6436 | +0.5% (-4.5% to +6.7%) | 261,562 | +13.7% (-0.7% to +52.2%) | 171,928 | +4.0% (-3.4% to +11.7%) | 56,155 | +9.1% (+2.0% to +19.0%) | 115,651 | +1.7% (-6.3% to +9.9%) | 6,143 | +1.2% (-4.2% to +6.3%) | 60 | +11.4% (+4.7% to +19.5%) | 35.8 | +11.3% (+0.2% to +28.9%) | 942.295 | +7.5% (+4.0% to +14.6%) | 1,176 | +2.0% (+0.3% to +4.3%) | 0 | none in most jobs | 1,260 | -2.1% (-12.9% to +4.7%) | 560 | -8.0% (-15.4% to +4.2%) | no data | no data | 204,631 | +14.6% (+7.3% to +27.7%) | 83,613 | +37.0% (-9.0% to +163.5%) | 60 | +11.4% (+4.7% to +19.5%) | 51.6 | +23.9% (+15.1% to +37.6%) | 1.8 | none in most jobs | 330,935 | -0.7% (-5.2% to +4.9%) | 1,033,570 | +16.2% (+3.8% to +29.6%) | 21,679 | +3.0% (-4.6% to +11.9%) | 5,539 | +5.8% (-6.8% to +23.2%) |
| no-indent-command | right answer: 63 of 65 (96.9%, interval 89.5% to 99.2%); answer names the fact: 30 of 30 (100.0%, interval 88.6% to 100.0%); nothing false beside the answer: 29 of 30 (96.7%, interval 83.3% to 99.4%) | 1.6562 | +1.3% (-2.8% to +6.5%) | 301,195 | +14.6% (+1.7% to +74.5%) | 174,761 | +4.2% (-1.7% to +9.8%) | 56,247 | +9.2% (-0.3% to +17.5%) | 118,346 | +1.4% (-5.4% to +7.8%) | 6,067 | -0.3% (-4.5% to +2.9%) | 62.2 | +13.8% (+7.1% to +19.5%) | 37.8 | +16.4% (+5.7% to +28.2%) | 923.948 | +5.1% (+1.4% to +7.9%) | 1,173 | +1.8% (-1.4% to +3.8%) | 0 | none in most jobs | 1,280 | 0.0% (0.0% to 0.0%) | 600 | 0.0% (0.0% to 0.0%) | no data | no data | 219,123 | +11.0% (-3.5% to +37.0%) | 120,535 | +8.5% (-24.8% to +103.1%) | 62.2 | +13.8% (+7.1% to +19.5%) | 58 | +35.1% (+19.7% to +53.1%) | 2.4 | none in most jobs | 331,841 | -0.4% (-4.4% to +5.4%) | 1,080,746 | +18.6% (+8.6% to +27.6%) | 22,096 | +3.1% (-3.8% to +9.5%) | 5,510 | +2.1% (-7.7% to +14.4%) |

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

### esbuild-command vs no-tool

**Main question**, named before the recording.

**Thesis.** A whole job costs less when the agent reads code through esbuild.

**Verdict: saving not proven.**

**Quality first**

- right answer: 63 of 65 (96.9%, interval 89.5% to 99.2%), against 64 of 65 (98.5%, interval 91.8% to 99.7%); difference -1.5 points, 95% interval -9.3 to +6.2: not proven; the largest loss in one project: multer, 5 of 5 right with no-tool and 3 of 5 with esbuild-command
- answer names the fact: 28 of 30 (93.3%, interval 78.7% to 98.2%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference -6.7 points, 95% interval -23.8 to +10.5: not asked
- nothing false beside the answer: 29 of 30 (96.7%, interval 83.3% to 99.4%), against 28 of 30 (93.3%, interval 78.7% to 98.2%); difference +3.3 points, 95% interval -17.3 to +24.0: not asked

**Evidence for the thesis**

- cost in dollars: typically +0.5%; 95% interval: -4.5% to +6.7%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 6 items, worse in 6, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 1.0000
- total time in ms: +13.7% (-0.7% to +52.2%), not proven
- time waiting for the model in ms: +4.0% (-3.4% to +11.7%), not proven
- time waiting for the first token in ms: +9.1% (+2.0% to +19.0%), not proven
- time of the model at work in ms: +1.7% (-6.3% to +9.9%), not proven
- rest of the time in ms: +1.2% (-4.2% to +6.3%), not proven
- requests: +11.4% (+4.7% to +19.5%), not proven
- reasoning calls: +11.3% (+0.2% to +28.9%), not proven
- tokens from the cache in percent: +7.5% (+4.0% to +14.6%), not proven
- tokens from the cache after the first request in percent: +2.0% (+0.3% to +4.3%), not proven
- facts kept in what the agent read in percent: -2.1% (-12.9% to +4.7%), not proven
- facts kept in the answer in percent: -8.0% (-15.4% to +4.2%), not proven
- time to the first answer in ms: +14.6% (+7.3% to +27.7%), not proven
- time in tools in ms: +37.0% (-9.0% to +163.5%), not proven
- steps: +11.4% (+4.7% to +19.5%), not proven
- tool calls: +23.9% (+15.1% to +37.6%), not proven
- fresh input tokens: -0.7% (-5.2% to +4.9%), not proven
- cached input tokens: +16.2% (+3.8% to +29.6%), not proven
- output tokens: +3.0% (-4.6% to +11.9%), not proven
- thinking tokens: +5.8% (-6.8% to +23.2%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.8472 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -15.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### no-indent-command vs no-tool

**Second question.**

**Thesis.** A whole job costs less when the agent reads code without indentation.

**Verdict: saving not proven.**

**Quality first**

- right answer: 63 of 65 (96.9%, interval 89.5% to 99.2%), against 64 of 65 (98.5%, interval 91.8% to 99.7%); difference -1.5 points, 95% interval -8.2 to +4.1: not proven; the largest loss in one project: ejs, 5 of 5 right with no-tool and 4 of 5 with no-indent-command
- answer names the fact: 30 of 30 (100.0%, interval 88.6% to 100.0%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference 0.0 points, 95% interval -11.4 to +11.4: not asked
- nothing false beside the answer: 29 of 30 (96.7%, interval 83.3% to 99.4%), against 28 of 30 (93.3%, interval 78.7% to 98.2%); difference +3.3 points, 95% interval -8.4 to +16.7: not asked

**Evidence for the thesis**

- cost in dollars: typically +1.3%; 95% interval: -2.8% to +6.5%
- better in 6 items, worse in 5, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 1.0000

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- total time in ms: +14.6% (+1.7% to +74.5%), not proven
- time waiting for the model in ms: +4.2% (-1.7% to +9.8%), not proven
- time waiting for the first token in ms: +9.2% (-0.3% to +17.5%), not proven
- time of the model at work in ms: +1.4% (-5.4% to +7.8%), not proven
- rest of the time in ms: -0.3% (-4.5% to +2.9%), not proven
- requests: +13.8% (+7.1% to +19.5%), not proven
- reasoning calls: +16.4% (+5.7% to +28.2%), not proven
- tokens from the cache in percent: +5.1% (+1.4% to +7.9%), not proven
- tokens from the cache after the first request in percent: +1.8% (-1.4% to +3.8%), not proven
- facts kept in what the agent read in percent: 0.0% (0.0% to 0.0%), no change
- facts kept in the answer in percent: 0.0% (0.0% to 0.0%), no change
- time to the first answer in ms: +11.0% (-3.5% to +37.0%), not proven
- time in tools in ms: +8.5% (-24.8% to +103.1%), not proven
- steps: +13.8% (+7.1% to +19.5%), not proven
- tool calls: +35.1% (+19.7% to +53.1%), not proven
- fresh input tokens: -0.4% (-4.4% to +5.4%), not proven
- cached input tokens: +18.6% (+8.6% to +27.6%), not proven
- output tokens: +3.1% (-3.8% to +9.5%), not proven
- thinking tokens: +2.1% (-7.7% to +14.4%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.5361 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### esbuild-command vs no-indent-command

**Second question.**

**Thesis.** A whole job costs less through esbuild than without indentation.

**Verdict: saving not proven.**

**Quality first**

- right answer: 63 of 65 (96.9%, interval 89.5% to 99.2%), against 63 of 65 (96.9%, interval 89.5% to 99.2%); difference 0.0 points, 95% interval -8.5 to +8.5: not proven; the largest loss in one project: multer, 5 of 5 right with no-indent-command and 3 of 5 with esbuild-command
- answer names the fact: 28 of 30 (93.3%, interval 78.7% to 98.2%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference -6.7 points, 95% interval -23.8 to +10.5: not asked
- nothing false beside the answer: 29 of 30 (96.7%, interval 83.3% to 99.4%), against 29 of 30 (96.7%, interval 83.3% to 99.4%); difference 0.0 points, 95% interval -14.0 to +14.0: not asked

**Evidence for the thesis**

- cost in dollars: typically -0.8%; 95% interval: -5.6% to +3.0%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 6 items, worse in 6, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 1.0000
- total time in ms: -0.6% (-18.2% to +8.4%), not proven
- time waiting for the model in ms: -0.1% (-6.4% to +6.1%), not proven
- time waiting for the first token in ms: 0.0% (-10.1% to +9.5%), not proven
- time of the model at work in ms: +0.3% (-5.8% to +9.9%), not proven
- rest of the time in ms: +1.5% (-2.0% to +6.2%), not proven
- requests: -2.2% (-9.0% to +5.4%), not proven
- reasoning calls: -4.3% (-14.0% to +10.5%), not proven
- tokens from the cache in percent: +2.3% (-1.3% to +10.1%), not proven
- tokens from the cache after the first request in percent: +0.2% (-1.0% to +2.5%), not proven
- facts kept in what the agent read in percent: -2.1% (-12.9% to +4.7%), not proven
- facts kept in the answer in percent: -8.0% (-15.4% to +4.2%), not proven
- time to the first answer in ms: +3.0% (-13.6% to +13.7%), not proven
- time in tools in ms: +26.7% (-5.8% to +78.3%), not proven
- steps: -2.2% (-9.0% to +5.4%), not proven
- tool calls: -8.4% (-19.3% to +1.3%), not proven
- fresh input tokens: -0.3% (-4.8% to +3.8%), not proven
- cached input tokens: -1.9% (-12.8% to +10.6%), not proven
- output tokens: -0.1% (-7.5% to +5.4%), not proven
- thinking tokens: +3.7% (-5.9% to +14.7%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.6743 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| esbuild-command vs no-tool | right answer | 64 of 65 (98.5%, interval 91.8% to 99.7%) | 63 of 65 (96.9%, interval 89.5% to 99.2%) | -1.5 points, 95% interval -9.3 to +6.2 | 1 / 1 / 11 | 1.0000 | **not proven** |
| esbuild-command vs no-tool | answer names the fact | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 28 of 30 (93.3%, interval 78.7% to 98.2%) | -6.7 points, 95% interval -23.8 to +10.5 | 0 / 1 / 5 | 0.5000 | **not asked** |
| esbuild-command vs no-tool | nothing false beside the answer | 28 of 30 (93.3%, interval 78.7% to 98.2%) | 29 of 30 (96.7%, interval 83.3% to 99.4%) | +3.3 points, 95% interval -17.3 to +24.0 | 1 / 1 / 4 | 1.0000 | **not asked** |
| no-indent-command vs no-tool | right answer | 64 of 65 (98.5%, interval 91.8% to 99.7%) | 63 of 65 (96.9%, interval 89.5% to 99.2%) | -1.5 points, 95% interval -8.2 to +4.1 | 0 / 1 / 12 | 1.0000 | **not proven** |
| no-indent-command vs no-tool | answer names the fact | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 0.0 points, 95% interval -11.4 to +11.4 | 0 / 0 / 6 | 1.0000 | **not asked** |
| no-indent-command vs no-tool | nothing false beside the answer | 28 of 30 (93.3%, interval 78.7% to 98.2%) | 29 of 30 (96.7%, interval 83.3% to 99.4%) | +3.3 points, 95% interval -8.4 to +16.7 | 1 / 0 / 5 | 1.0000 | **not asked** |
| esbuild-command vs no-indent-command | right answer | 63 of 65 (96.9%, interval 89.5% to 99.2%) | 63 of 65 (96.9%, interval 89.5% to 99.2%) | 0.0 points, 95% interval -8.5 to +8.5 | 2 / 1 / 10 | 1.0000 | **not proven** |
| esbuild-command vs no-indent-command | answer names the fact | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 28 of 30 (93.3%, interval 78.7% to 98.2%) | -6.7 points, 95% interval -23.8 to +10.5 | 0 / 1 / 5 | 0.5000 | **not asked** |
| esbuild-command vs no-indent-command | nothing false beside the answer | 29 of 30 (96.7%, interval 83.3% to 99.4%) | 29 of 30 (96.7%, interval 83.3% to 99.4%) | 0.0 points, 95% interval -14.0 to +14.0 | 1 / 1 / 4 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-command vs no-tool | cost in dollars | 1.6415 | 1.6436 | +0.1% | +0.1% | +0.5% | -4.5% to +6.7% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| esbuild-command vs no-tool | total time in ms | 250,117 | 261,562 | +4.6% | +13.1% | +13.7% | -0.7% to +52.2% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| esbuild-command vs no-tool | time waiting for the model in ms | 167,342 | 171,928 | +2.7% | +4.4% | +4.0% | -3.4% to +11.7% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-tool | time waiting for the first token in ms | 51,689 | 56,155 | +8.6% | +5.9% | +9.1% | +2.0% to +19.0% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| esbuild-command vs no-tool | time of the model at work in ms | 115,568 | 115,651 | +0.1% | +2.2% | +1.7% | -6.3% to +9.9% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-tool | rest of the time in ms | 6,073 | 6,143 | +1.1% | +1.5% | +1.2% | -4.2% to +6.3% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| esbuild-command vs no-tool | requests | 54.2 | 60 | +10.7% | +12.1% | +11.4% | +4.7% to +19.5% | 1 / 10 / 2 | 0.0117 | 0 | not proven |
| esbuild-command vs no-tool | reasoning calls | 32.2 | 35.8 | +11.2% | +9.1% | +11.3% | +0.2% to +28.9% | 3 / 8 / 2 | 0.2266 | 0 | not proven |
| esbuild-command vs no-tool | tokens from the cache in percent | 878.444 | 942.295 | +7.3% | +6.0% | +7.5% | +4.0% to +14.6% | 10 / 0 / 3 | 0.0020 | 0 | not proven |
| esbuild-command vs no-tool | tokens from the cache after the first request in percent | 1,152 | 1,176 | +2.0% | +1.7% | +2.0% | +0.3% to +4.3% | 8 / 1 / 4 | 0.0391 | 0 | not proven |
| esbuild-command vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild-command vs no-tool | facts kept in what the agent read in percent | 1,280 | 1,260 | -1.6% | 0.0% | -2.1% | -12.9% to +4.7% | 1 / 1 / 11 | 1.0000 | 0 | not proven |
| esbuild-command vs no-tool | facts kept in the answer in percent | 600 | 560 | -6.7% | 0.0% | -8.0% | -15.4% to +4.2% | 0 / 1 / 5 | 1.0000 | 7 | not proven |
| esbuild-command vs no-tool | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| esbuild-command vs no-tool | time to the first answer in ms | 173,783 | 204,631 | +17.8% | +9.8% | +14.6% | +7.3% to +27.7% | 1 / 11 / 1 | 0.0063 | 0 | not proven |
| esbuild-command vs no-tool | time in tools in ms | 76,787 | 83,613 | +8.9% | +19.5% | +37.0% | -9.0% to +163.5% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| esbuild-command vs no-tool | steps | 54.2 | 60 | +10.7% | +12.1% | +11.4% | +4.7% to +19.5% | 1 / 10 / 2 | 0.0117 | 0 | not proven |
| esbuild-command vs no-tool | tool calls | 41.4 | 51.6 | +24.6% | +25.0% | +23.9% | +15.1% to +37.6% | 0 / 13 / 0 | 0.0002 | 0 | not proven |
| esbuild-command vs no-tool | commands that asked the internet | 1.2 | 1.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| esbuild-command vs no-tool | fresh input tokens | 334,231 | 330,935 | -1.0% | -0.9% | -0.7% | -5.2% to +4.9% | 6 / 5 / 2 | 1.0000 | 0 | not proven |
| esbuild-command vs no-tool | cached input tokens | 908,647 | 1,033,570 | +13.7% | +21.4% | +16.2% | +3.8% to +29.6% | 2 / 9 / 2 | 0.0654 | 0 | not proven |
| esbuild-command vs no-tool | output tokens | 21,395 | 21,679 | +1.3% | +3.8% | +3.0% | -4.6% to +11.9% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| esbuild-command vs no-tool | thinking tokens | 5,464 | 5,539 | +1.4% | +1.0% | +5.8% | -6.8% to +23.2% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| no-indent-command vs no-tool | cost in dollars | 1.6415 | 1.6562 | +0.9% | -0.2% | +1.3% | -2.8% to +6.5% | 6 / 5 / 2 | 1.0000 | 0 | not proven |
| no-indent-command vs no-tool | total time in ms | 250,117 | 301,195 | +20.4% | +7.3% | +14.6% | +1.7% to +74.5% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| no-indent-command vs no-tool | time waiting for the model in ms | 167,342 | 174,761 | +4.4% | +1.8% | +4.2% | -1.7% to +9.8% | 2 / 9 / 2 | 0.0654 | 0 | not proven |
| no-indent-command vs no-tool | time waiting for the first token in ms | 51,689 | 56,247 | +8.8% | +13.9% | +9.2% | -0.3% to +17.5% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| no-indent-command vs no-tool | time of the model at work in ms | 115,568 | 118,346 | +2.4% | +4.0% | +1.4% | -5.4% to +7.8% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| no-indent-command vs no-tool | rest of the time in ms | 6,073 | 6,067 | -0.1% | +0.8% | -0.3% | -4.5% to +2.9% | 4 / 6 / 3 | 0.7539 | 0 | not proven |
| no-indent-command vs no-tool | requests | 54.2 | 62.2 | +14.8% | +15.4% | +13.8% | +7.1% to +19.5% | 1 / 11 / 1 | 0.0063 | 0 | not proven |
| no-indent-command vs no-tool | reasoning calls | 32.2 | 37.8 | +17.4% | +18.8% | +16.4% | +5.7% to +28.2% | 2 / 9 / 2 | 0.0654 | 0 | not proven |
| no-indent-command vs no-tool | tokens from the cache in percent | 878.444 | 923.948 | +5.2% | +5.3% | +5.1% | +1.4% to +7.9% | 11 / 1 / 1 | 0.0063 | 0 | not proven |
| no-indent-command vs no-tool | tokens from the cache after the first request in percent | 1,152 | 1,173 | +1.8% | +2.6% | +1.8% | -1.4% to +3.8% | 9 / 3 / 1 | 0.1460 | 0 | not proven |
| no-indent-command vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| no-indent-command vs no-tool | facts kept in what the agent read in percent | 1,280 | 1,280 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| no-indent-command vs no-tool | facts kept in the answer in percent | 600 | 600 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 6 | 1.0000 | 7 | no change |
| no-indent-command vs no-tool | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| no-indent-command vs no-tool | time to the first answer in ms | 173,783 | 219,123 | +26.1% | +2.9% | +11.0% | -3.5% to +37.0% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| no-indent-command vs no-tool | time in tools in ms | 76,787 | 120,535 | +57.0% | +1.1% | +8.5% | -24.8% to +103.1% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| no-indent-command vs no-tool | steps | 54.2 | 62.2 | +14.8% | +15.4% | +13.8% | +7.1% to +19.5% | 1 / 11 / 1 | 0.0063 | 0 | not proven |
| no-indent-command vs no-tool | tool calls | 41.4 | 58 | +40.1% | +33.3% | +35.1% | +19.7% to +53.1% | 1 / 12 / 0 | 0.0034 | 0 | not proven |
| no-indent-command vs no-tool | commands that asked the internet | 1.2 | 2.4 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| no-indent-command vs no-tool | fresh input tokens | 334,231 | 331,841 | -0.7% | -3.0% | -0.4% | -4.4% to +5.4% | 7 / 5 / 1 | 0.7744 | 0 | not proven |
| no-indent-command vs no-tool | cached input tokens | 908,647 | 1,080,746 | +18.9% | +17.9% | +18.6% | +8.6% to +27.6% | 1 / 11 / 1 | 0.0063 | 0 | not proven |
| no-indent-command vs no-tool | output tokens | 21,395 | 22,096 | +3.3% | +2.3% | +3.1% | -3.8% to +9.5% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| no-indent-command vs no-tool | thinking tokens | 5,464 | 5,510 | +0.8% | +1.9% | +2.1% | -7.7% to +14.4% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| esbuild-command vs no-indent-command | cost in dollars | 1.6562 | 1.6436 | -0.8% | +0.8% | -0.8% | -5.6% to +3.0% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | total time in ms | 301,195 | 261,562 | -13.2% | +1.4% | -0.6% | -18.2% to +8.4% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| esbuild-command vs no-indent-command | time waiting for the model in ms | 174,761 | 171,928 | -1.6% | -0.9% | -0.1% | -6.4% to +6.1% | 6 / 5 / 2 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | time waiting for the first token in ms | 56,247 | 56,155 | -0.2% | +5.1% | 0.0% | -10.1% to +9.5% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| esbuild-command vs no-indent-command | time of the model at work in ms | 118,346 | 115,651 | -2.3% | -0.1% | +0.3% | -5.8% to +9.9% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | rest of the time in ms | 6,067 | 6,143 | +1.2% | -0.3% | +1.5% | -2.0% to +6.2% | 6 / 5 / 2 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | requests | 62.2 | 60 | -3.5% | -3.6% | -2.2% | -9.0% to +5.4% | 8 / 5 / 0 | 0.5811 | 0 | not proven |
| esbuild-command vs no-indent-command | reasoning calls | 37.8 | 35.8 | -5.3% | -11.1% | -4.3% | -14.0% to +10.5% | 8 / 4 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-indent-command | tokens from the cache in percent | 923.948 | 942.295 | +2.0% | +0.4% | +2.3% | -1.3% to +10.1% | 5 / 5 / 3 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | tokens from the cache after the first request in percent | 1,173 | 1,176 | +0.2% | -0.2% | +0.2% | -1.0% to +2.5% | 3 / 4 / 6 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild-command vs no-indent-command | facts kept in what the agent read in percent | 1,280 | 1,260 | -1.6% | 0.0% | -2.1% | -12.9% to +4.7% | 1 / 1 / 11 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | facts kept in the answer in percent | 600 | 560 | -6.7% | 0.0% | -8.0% | -15.4% to +4.2% | 0 / 1 / 5 | 1.0000 | 7 | not proven |
| esbuild-command vs no-indent-command | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| esbuild-command vs no-indent-command | time to the first answer in ms | 219,123 | 204,631 | -6.6% | +10.5% | +3.0% | -13.6% to +13.7% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| esbuild-command vs no-indent-command | time in tools in ms | 120,535 | 83,613 | -30.6% | +7.3% | +26.7% | -5.8% to +78.3% | 3 / 8 / 2 | 0.2266 | 0 | not proven |
| esbuild-command vs no-indent-command | steps | 62.2 | 60 | -3.5% | -3.6% | -2.2% | -9.0% to +5.4% | 8 / 5 / 0 | 0.5811 | 0 | not proven |
| esbuild-command vs no-indent-command | tool calls | 58 | 51.6 | -11.0% | -6.7% | -8.4% | -19.3% to +1.3% | 8 / 4 / 1 | 0.3877 | 0 | not proven |
| esbuild-command vs no-indent-command | commands that asked the internet | 2.4 | 1.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| esbuild-command vs no-indent-command | fresh input tokens | 331,841 | 330,935 | -0.3% | -0.3% | -0.3% | -4.8% to +3.8% | 5 / 6 / 2 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | cached input tokens | 1,080,746 | 1,033,570 | -4.4% | -0.7% | -1.9% | -12.8% to +10.6% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| esbuild-command vs no-indent-command | output tokens | 22,096 | 21,679 | -1.9% | +0.6% | -0.1% | -7.5% to +5.4% | 3 / 6 / 4 | 0.5078 | 0 | not proven |
| esbuild-command vs no-indent-command | thinking tokens | 5,510 | 5,539 | +0.5% | +5.6% | +3.7% | -5.9% to +14.7% | 6 / 7 / 0 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: esbuild-command vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-repo | cost in dollars | 13 | 13 | 1.6415 | 1.6436 | +0.1% | +0.5% | -4.5% to +6.7% | not proven | not measured |
| esbuild-repo | total time in ms | 13 | 13 | 250,117 | 261,562 | +4.6% | +13.7% | -0.7% to +52.2% | not proven | not measured |
| esbuild-repo | time waiting for the model in ms | 13 | 13 | 167,342 | 171,928 | +2.7% | +4.0% | -3.4% to +11.7% | not proven | not measured |
| esbuild-repo | time waiting for the first token in ms | 13 | 13 | 51,689 | 56,155 | +8.6% | +9.1% | +2.0% to +19.0% | slower | not measured |
| esbuild-repo | time of the model at work in ms | 13 | 13 | 115,568 | 115,651 | +0.1% | +1.7% | -6.3% to +9.9% | not proven | not measured |
| esbuild-repo | rest of the time in ms | 13 | 13 | 6,073 | 6,143 | +1.1% | +1.2% | -4.2% to +6.3% | not proven | not measured |
| esbuild-repo | requests | 13 | 13 | 54.2 | 60 | +10.7% | +11.4% | +4.7% to +19.5% | more requests | not measured |
| esbuild-repo | reasoning calls | 13 | 13 | 32.2 | 35.8 | +11.2% | +11.3% | +0.2% to +28.9% | not proven | not measured |
| esbuild-repo | tokens from the cache in percent | 13 | 13 | 878.444 | 942.295 | +7.3% | +7.5% | +4.0% to +14.6% | more tokens from the cache in percent | not measured |
| esbuild-repo | tokens from the cache after the first request in percent | 13 | 13 | 1,152 | 1,176 | +2.0% | +2.0% | +0.3% to +4.3% | more tokens from the cache after the first request in percent | not measured |
| esbuild-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-repo | facts kept in what the agent read in percent | 13 | 13 | 1,280 | 1,260 | -1.6% | -2.1% | -12.9% to +4.7% | not proven | not measured |
| esbuild-repo | facts kept in the answer in percent | 6 | 6 | 600 | 560 | -6.7% | -8.0% | -15.4% to +4.2% | not proven | not measured |
| esbuild-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-repo | time to the first answer in ms | 13 | 13 | 173,783 | 204,631 | +17.8% | +14.6% | +7.3% to +27.7% | slower | not measured |
| esbuild-repo | time in tools in ms | 13 | 13 | 76,787 | 83,613 | +8.9% | +37.0% | -9.0% to +163.5% | not proven | not measured |
| esbuild-repo | steps | 13 | 13 | 54.2 | 60 | +10.7% | +11.4% | +4.7% to +19.5% | more steps | not measured |
| esbuild-repo | tool calls | 13 | 13 | 41.4 | 51.6 | +24.6% | +23.9% | +15.1% to +37.6% | more tool calls | not measured |
| esbuild-repo | commands that asked the internet | 13 | 13 | 1.2 | 1.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| esbuild-repo | fresh input tokens | 13 | 13 | 334,231 | 330,935 | -1.0% | -0.7% | -5.2% to +4.9% | not proven | not measured |
| esbuild-repo | cached input tokens | 13 | 13 | 908,647 | 1,033,570 | +13.7% | +16.2% | +3.8% to +29.6% | not proven | not measured |
| esbuild-repo | output tokens | 13 | 13 | 21,395 | 21,679 | +1.3% | +3.0% | -4.6% to +11.9% | not proven | not measured |
| esbuild-repo | thinking tokens | 13 | 13 | 5,464 | 5,539 | +1.4% | +5.8% | -6.8% to +23.2% | not proven | not measured |

## By group: no-indent-command vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-repo | cost in dollars | 13 | 13 | 1.6415 | 1.6562 | +0.9% | +1.3% | -2.8% to +6.5% | not proven | not measured |
| esbuild-repo | total time in ms | 13 | 13 | 250,117 | 301,195 | +20.4% | +14.6% | +1.7% to +74.5% | not proven | not measured |
| esbuild-repo | time waiting for the model in ms | 13 | 13 | 167,342 | 174,761 | +4.4% | +4.2% | -1.7% to +9.8% | not proven | not measured |
| esbuild-repo | time waiting for the first token in ms | 13 | 13 | 51,689 | 56,247 | +8.8% | +9.2% | -0.3% to +17.5% | not proven | not measured |
| esbuild-repo | time of the model at work in ms | 13 | 13 | 115,568 | 118,346 | +2.4% | +1.4% | -5.4% to +7.8% | not proven | not measured |
| esbuild-repo | rest of the time in ms | 13 | 13 | 6,073 | 6,067 | -0.1% | -0.3% | -4.5% to +2.9% | not proven | not measured |
| esbuild-repo | requests | 13 | 13 | 54.2 | 62.2 | +14.8% | +13.8% | +7.1% to +19.5% | more requests | not measured |
| esbuild-repo | reasoning calls | 13 | 13 | 32.2 | 37.8 | +17.4% | +16.4% | +5.7% to +28.2% | not proven | not measured |
| esbuild-repo | tokens from the cache in percent | 13 | 13 | 878.444 | 923.948 | +5.2% | +5.1% | +1.4% to +7.9% | more tokens from the cache in percent | not measured |
| esbuild-repo | tokens from the cache after the first request in percent | 13 | 13 | 1,152 | 1,173 | +1.8% | +1.8% | -1.4% to +3.8% | not proven | not measured |
| esbuild-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-repo | facts kept in what the agent read in percent | 13 | 13 | 1,280 | 1,280 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| esbuild-repo | facts kept in the answer in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| esbuild-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-repo | time to the first answer in ms | 13 | 13 | 173,783 | 219,123 | +26.1% | +11.0% | -3.5% to +37.0% | not proven | not measured |
| esbuild-repo | time in tools in ms | 13 | 13 | 76,787 | 120,535 | +57.0% | +8.5% | -24.8% to +103.1% | not proven | not measured |
| esbuild-repo | steps | 13 | 13 | 54.2 | 62.2 | +14.8% | +13.8% | +7.1% to +19.5% | more steps | not measured |
| esbuild-repo | tool calls | 13 | 13 | 41.4 | 58 | +40.1% | +35.1% | +19.7% to +53.1% | more tool calls | not measured |
| esbuild-repo | commands that asked the internet | 13 | 13 | 1.2 | 2.4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| esbuild-repo | fresh input tokens | 13 | 13 | 334,231 | 331,841 | -0.7% | -0.4% | -4.4% to +5.4% | not proven | not measured |
| esbuild-repo | cached input tokens | 13 | 13 | 908,647 | 1,080,746 | +18.9% | +18.6% | +8.6% to +27.6% | more cached input tokens | not measured |
| esbuild-repo | output tokens | 13 | 13 | 21,395 | 22,096 | +3.3% | +3.1% | -3.8% to +9.5% | not proven | not measured |
| esbuild-repo | thinking tokens | 13 | 13 | 5,464 | 5,510 | +0.8% | +2.1% | -7.7% to +14.4% | not proven | not measured |

## By group: esbuild-command vs no-indent-command

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-repo | cost in dollars | 13 | 13 | 1.6562 | 1.6436 | -0.8% | -0.8% | -5.6% to +3.0% | not proven | not measured |
| esbuild-repo | total time in ms | 13 | 13 | 301,195 | 261,562 | -13.2% | -0.6% | -18.2% to +8.4% | not proven | not measured |
| esbuild-repo | time waiting for the model in ms | 13 | 13 | 174,761 | 171,928 | -1.6% | -0.1% | -6.4% to +6.1% | not proven | not measured |
| esbuild-repo | time waiting for the first token in ms | 13 | 13 | 56,247 | 56,155 | -0.2% | 0.0% | -10.1% to +9.5% | not proven | not measured |
| esbuild-repo | time of the model at work in ms | 13 | 13 | 118,346 | 115,651 | -2.3% | +0.3% | -5.8% to +9.9% | not proven | not measured |
| esbuild-repo | rest of the time in ms | 13 | 13 | 6,067 | 6,143 | +1.2% | +1.5% | -2.0% to +6.2% | not proven | not measured |
| esbuild-repo | requests | 13 | 13 | 62.2 | 60 | -3.5% | -2.2% | -9.0% to +5.4% | not proven | not measured |
| esbuild-repo | reasoning calls | 13 | 13 | 37.8 | 35.8 | -5.3% | -4.3% | -14.0% to +10.5% | not proven | not measured |
| esbuild-repo | tokens from the cache in percent | 13 | 13 | 923.948 | 942.295 | +2.0% | +2.3% | -1.3% to +10.1% | not proven | not measured |
| esbuild-repo | tokens from the cache after the first request in percent | 13 | 13 | 1,173 | 1,176 | +0.2% | +0.2% | -1.0% to +2.5% | not proven | not measured |
| esbuild-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-repo | facts kept in what the agent read in percent | 13 | 13 | 1,280 | 1,260 | -1.6% | -2.1% | -12.9% to +4.7% | not proven | not measured |
| esbuild-repo | facts kept in the answer in percent | 6 | 6 | 600 | 560 | -6.7% | -8.0% | -15.4% to +4.2% | not proven | not measured |
| esbuild-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-repo | time to the first answer in ms | 13 | 13 | 219,123 | 204,631 | -6.6% | +3.0% | -13.6% to +13.7% | not proven | not measured |
| esbuild-repo | time in tools in ms | 13 | 13 | 120,535 | 83,613 | -30.6% | +26.7% | -5.8% to +78.3% | not proven | not measured |
| esbuild-repo | steps | 13 | 13 | 62.2 | 60 | -3.5% | -2.2% | -9.0% to +5.4% | not proven | not measured |
| esbuild-repo | tool calls | 13 | 13 | 58 | 51.6 | -11.0% | -8.4% | -19.3% to +1.3% | not proven | not measured |
| esbuild-repo | commands that asked the internet | 13 | 13 | 2.4 | 1.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| esbuild-repo | fresh input tokens | 13 | 13 | 331,841 | 330,935 | -0.3% | -0.3% | -4.8% to +3.8% | not proven | not measured |
| esbuild-repo | cached input tokens | 13 | 13 | 1,080,746 | 1,033,570 | -4.4% | -1.9% | -12.8% to +10.6% | not proven | not measured |
| esbuild-repo | output tokens | 13 | 13 | 22,096 | 21,679 | -1.9% | -0.1% | -7.5% to +5.4% | not proven | not measured |
| esbuild-repo | thinking tokens | 13 | 13 | 5,510 | 5,539 | +0.5% | +3.7% | -5.9% to +14.7% | not proven | not measured |

## Every item: cost in dollars

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 0.134569 | 0.125574 | 0.127461 |
| `minify-repo-busboy` | 0.154607 | 0.134424 | 0.144223 |
| `minify-repo-commander` | 0.175839 | 0.183991 | 0.175565 |
| `minify-repo-ejs` | 0.146105 | 0.14217 | 0.136138 |
| `minify-repo-express` | 0.0924042 | 0.0940322 | 0.0933196 |
| `minify-repo-koa` | 0.121346 | 0.121494 | 0.113479 |
| `minify-repo-multer` | 0.097342 | 0.113488 | 0.107685 |
| `minify-repo-mustache` | 0.111712 | 0.131045 | 0.121828 |
| `minify-repo-qs` | 0.110867 | 0.115899 | 0.128463 |
| `minify-repo-router` | 0.107818 | 0.0974092 | 0.106473 |
| `minify-repo-semver` | 0.144355 | 0.135416 | 0.154721 |
| `minify-repo-session` | 0.105437 | 0.111933 | 0.113358 |
| `minify-repo-ws` | 0.139124 | 0.136773 | 0.133443 |

## Every item: total time in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 16,154 | 15,750 | 16,413 |
| `minify-repo-busboy` | 18,296 | 22,927 | 20,758 |
| `minify-repo-commander` | 86,199 | 64,639 | 111,387 |
| `minify-repo-ejs` | 20,159 | 18,486 | 18,340 |
| `minify-repo-express` | 8,367 | 9,756 | 8,466 |
| `minify-repo-koa` | 13,853 | 15,667 | 13,265 |
| `minify-repo-multer` | 8,300 | 10,489 | 8,906 |
| `minify-repo-mustache` | 13,037 | 15,493 | 14,187 |
| `minify-repo-qs` | 10,288 | 11,741 | 11,813 |
| `minify-repo-router` | 10,770 | 9,550 | 11,041 |
| `minify-repo-semver` | 14,558 | 14,780 | 17,809 |
| `minify-repo-session` | 8,997 | 29,685 | 29,274 |
| `minify-repo-ws` | 21,141 | 22,598 | 19,536 |

## Every item: time waiting for the model in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 13,040 | 12,586 | 13,271 |
| `minify-repo-busboy` | 14,935 | 12,649 | 12,954 |
| `minify-repo-commander` | 25,784 | 26,921 | 29,001 |
| `minify-repo-ejs` | 18,850 | 16,897 | 17,417 |
| `minify-repo-express` | 7,814 | 8,932 | 7,943 |
| `minify-repo-koa` | 11,771 | 12,749 | 11,807 |
| `minify-repo-multer` | 7,814 | 9,970 | 8,396 |
| `minify-repo-mustache` | 11,907 | 14,339 | 13,286 |
| `minify-repo-qs` | 9,635 | 11,050 | 11,152 |
| `minify-repo-router` | 9,836 | 8,987 | 10,467 |
| `minify-repo-semver` | 13,574 | 13,654 | 16,557 |
| `minify-repo-session` | 8,195 | 8,776 | 8,175 |
| `minify-repo-ws` | 14,186 | 14,418 | 14,336 |

## Every item: time waiting for the first token in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 5,878 | 5,965 | 6,913 |
| `minify-repo-busboy` | 5,083 | 4,454 | 4,329 |
| `minify-repo-commander` | 6,307 | 7,419 | 6,810 |
| `minify-repo-ejs` | 4,413 | 4,794 | 4,561 |
| `minify-repo-express` | 2,407 | 2,691 | 3,113 |
| `minify-repo-koa` | 3,035 | 3,689 | 3,098 |
| `minify-repo-multer` | 2,064 | 2,618 | 2,352 |
| `minify-repo-mustache` | 4,012 | 5,689 | 4,579 |
| `minify-repo-qs` | 2,747 | 2,898 | 3,315 |
| `minify-repo-router` | 2,717 | 2,773 | 3,260 |
| `minify-repo-semver` | 4,600 | 4,506 | 6,010 |
| `minify-repo-session` | 2,976 | 3,152 | 2,690 |
| `minify-repo-ws` | 5,450 | 5,507 | 5,217 |

## Every item: time of the model at work in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 7,125 | 6,539 | 6,295 |
| `minify-repo-busboy` | 9,914 | 8,263 | 8,685 |
| `minify-repo-commander` | 19,425 | 19,440 | 22,144 |
| `minify-repo-ejs` | 14,437 | 12,125 | 12,861 |
| `minify-repo-express` | 5,450 | 6,231 | 4,843 |
| `minify-repo-koa` | 8,712 | 9,048 | 8,689 |
| `minify-repo-multer` | 5,744 | 7,340 | 6,045 |
| `minify-repo-mustache` | 7,907 | 8,662 | 8,674 |
| `minify-repo-qs` | 6,891 | 8,164 | 7,849 |
| `minify-repo-router` | 7,105 | 6,199 | 7,191 |
| `minify-repo-semver` | 8,954 | 9,147 | 10,562 |
| `minify-repo-session` | 5,212 | 5,609 | 5,466 |
| `minify-repo-ws` | 8,694 | 8,883 | 9,043 |

## Every item: rest of the time in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 453 | 459.6 | 478.8 |
| `minify-repo-busboy` | 453.8 | 452 | 458.4 |
| `minify-repo-commander` | 437.8 | 441.6 | 443 |
| `minify-repo-ejs` | 421.4 | 467.4 | 430.2 |
| `minify-repo-express` | 429.2 | 470.8 | 419.6 |
| `minify-repo-koa` | 496.8 | 429.8 | 429 |
| `minify-repo-multer` | 415.2 | 432 | 416.4 |
| `minify-repo-mustache` | 541.2 | 509 | 516.4 |
| `minify-repo-qs` | 464.4 | 496.4 | 461 |
| `minify-repo-router` | 433.6 | 423 | 437 |
| `minify-repo-semver` | 426.8 | 501.2 | 445.2 |
| `minify-repo-session` | 590.4 | 605.6 | 652.6 |
| `minify-repo-ws` | 509.8 | 454.2 | 479.8 |

## Every item: requests

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 5.8 | 5.8 | 6.8 |
| `minify-repo-busboy` | 5.4 | 5 | 5.2 |
| `minify-repo-commander` | 6.6 | 7.4 | 7.6 |
| `minify-repo-ejs` | 4.8 | 4.8 | 5.6 |
| `minify-repo-express` | 2.8 | 3.2 | 3 |
| `minify-repo-koa` | 3.2 | 3.8 | 3.4 |
| `minify-repo-multer` | 2.6 | 3.2 | 3 |
| `minify-repo-mustache` | 4.4 | 6.2 | 5.6 |
| `minify-repo-qs` | 3.4 | 3.6 | 3.8 |
| `minify-repo-router` | 2.8 | 3 | 3.4 |
| `minify-repo-semver` | 4.8 | 5 | 6.2 |
| `minify-repo-session` | 3 | 3.6 | 3 |
| `minify-repo-ws` | 4.6 | 5.4 | 5.6 |

## Every item: reasoning calls

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 3.2 | 2.6 | 3 |
| `minify-repo-busboy` | 3.2 | 3.4 | 3.6 |
| `minify-repo-commander` | 4.4 | 4.8 | 5.4 |
| `minify-repo-ejs` | 2.4 | 2.2 | 2.8 |
| `minify-repo-express` | 1.8 | 2.2 | 1.8 |
| `minify-repo-koa` | 2.4 | 2.8 | 2.2 |
| `minify-repo-multer` | 1.4 | 1.4 | 1.4 |
| `minify-repo-mustache` | 3 | 4.4 | 3.8 |
| `minify-repo-qs` | 1.8 | 2 | 2.6 |
| `minify-repo-router` | 1.8 | 1.8 | 2.2 |
| `minify-repo-semver` | 3.2 | 3 | 3.8 |
| `minify-repo-session` | 1.4 | 2.4 | 1.8 |
| `minify-repo-ws` | 2.2 | 2.8 | 3.4 |

## Every item: tokens from the cache in percent

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 79.6296 | 80.0984 | 82.9058 |
| `minify-repo-busboy` | 77.1767 | 76.7605 | 77.0848 |
| `minify-repo-commander` | 80.0325 | 83.3421 | 83.0511 |
| `minify-repo-ejs` | 74.6884 | 74.8201 | 78.6386 |
| `minify-repo-express` | 60.9925 | 66.5503 | 62.9618 |
| `minify-repo-koa` | 58.9725 | 67.9208 | 64.8822 |
| `minify-repo-multer` | 56.2837 | 62.378 | 59.8842 |
| `minify-repo-mustache` | 62.5795 | 81.5263 | 66.2684 |
| `minify-repo-qs` | 65.8526 | 67.4125 | 68.7284 |
| `minify-repo-router` | 56.7718 | 62.3869 | 64.3702 |
| `minify-repo-semver` | 72.0069 | 76.3491 | 80.4259 |
| `minify-repo-session` | 60.4507 | 63.8085 | 56.1347 |
| `minify-repo-ws` | 73.0069 | 78.9416 | 78.6117 |

## Every item: tokens from the cache after the first request in percent

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 91.8276 | 93.1862 | 94.2434 |
| `minify-repo-busboy` | 88.489 | 90.481 | 89.6886 |
| `minify-repo-commander` | 90.122 | 91.6685 | 92.5869 |
| `minify-repo-ejs` | 88.8618 | 89.0983 | 92.2857 |
| `minify-repo-express` | 93.2136 | 94.79 | 94.0589 |
| `minify-repo-koa` | 83.2308 | 88.2226 | 88.0488 |
| `minify-repo-multer` | 88.6498 | 85.754 | 87.6013 |
| `minify-repo-mustache` | 93.0035 | 93.063 | 93.9339 |
| `minify-repo-qs` | 88.9403 | 88.6011 | 86.8473 |
| `minify-repo-router` | 84.2544 | 91.7616 | 90.0742 |
| `minify-repo-semver` | 87.0642 | 90.7519 | 91.7781 |
| `minify-repo-session` | 86.6267 | 86.188 | 79.9527 |
| `minify-repo-ws` | 88.0808 | 92.0197 | 92.167 |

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
| `minify-repo-mustache` | 80 | 100 | 80 |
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
| `minify-repo-argparse` | 16,130 | 15,724 | 12,558 |
| `minify-repo-busboy` | 14,751 | 22,904 | 20,734 |
| `minify-repo-commander` | 33,040 | 44,794 | 71,519 |
| `minify-repo-ejs` | 15,005 | 15,969 | 15,439 |
| `minify-repo-express` | 8,340 | 9,730 | 8,441 |
| `minify-repo-koa` | 10,977 | 11,032 | 9,386 |
| `minify-repo-multer` | 8,277 | 10,318 | 8,884 |
| `minify-repo-mustache` | 11,723 | 12,568 | 11,123 |
| `minify-repo-qs` | 9,008 | 10,375 | 11,791 |
| `minify-repo-router` | 7,580 | 9,527 | 11,012 |
| `minify-repo-semver` | 11,769 | 12,366 | 14,583 |
| `minify-repo-session` | 8,052 | 8,321 | 7,709 |
| `minify-repo-ws` | 19,131 | 21,002 | 15,946 |

## Every item: time in tools in ms

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 2,698 | 2,786 | 2,726 |
| `minify-repo-busboy` | 2,845 | 9,757 | 7,286 |
| `minify-repo-commander` | 60,029 | 37,339 | 81,990 |
| `minify-repo-ejs` | 888 | 1,100 | 487.8 |
| `minify-repo-express` | 80.6 | 363 | 89.4 |
| `minify-repo-koa` | 1,609 | 2,500 | 1,049 |
| `minify-repo-multer` | 77.2 | 100 | 93.2 |
| `minify-repo-mustache` | 577.8 | 632 | 416.6 |
| `minify-repo-qs` | 185.6 | 183.6 | 187.6 |
| `minify-repo-router` | 513.8 | 154.4 | 153.2 |
| `minify-repo-semver` | 577.2 | 626 | 792.6 |
| `minify-repo-session` | 218.4 | 20,318 | 20,467 |
| `minify-repo-ws` | 6,487 | 7,754 | 4,796 |

## Every item: steps

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 5.8 | 5.8 | 6.8 |
| `minify-repo-busboy` | 5.4 | 5 | 5.2 |
| `minify-repo-commander` | 6.6 | 7.4 | 7.6 |
| `minify-repo-ejs` | 4.8 | 4.8 | 5.6 |
| `minify-repo-express` | 2.8 | 3.2 | 3 |
| `minify-repo-koa` | 3.2 | 3.8 | 3.4 |
| `minify-repo-multer` | 2.6 | 3.2 | 3 |
| `minify-repo-mustache` | 4.4 | 6.2 | 5.6 |
| `minify-repo-qs` | 3.4 | 3.6 | 3.8 |
| `minify-repo-router` | 2.8 | 3 | 3.4 |
| `minify-repo-semver` | 4.8 | 5 | 6.2 |
| `minify-repo-session` | 3 | 3.6 | 3 |
| `minify-repo-ws` | 4.6 | 5.4 | 5.6 |

## Every item: tool calls

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 4.8 | 5.4 | 6.4 |
| `minify-repo-busboy` | 4.4 | 4.6 | 4.2 |
| `minify-repo-commander` | 5.6 | 7 | 8 |
| `minify-repo-ejs` | 3.8 | 4 | 5.4 |
| `minify-repo-express` | 1.8 | 2.2 | 2 |
| `minify-repo-koa` | 2.2 | 2.8 | 2.8 |
| `minify-repo-multer` | 1.6 | 2.2 | 2 |
| `minify-repo-mustache` | 3.4 | 5.8 | 6.2 |
| `minify-repo-qs` | 2.4 | 2.6 | 2.8 |
| `minify-repo-router` | 1.8 | 2 | 3 |
| `minify-repo-semver` | 3.8 | 4.8 | 7 |
| `minify-repo-session` | 2 | 2.6 | 2.2 |
| `minify-repo-ws` | 3.8 | 5.6 | 6 |

## Every item: commands that asked the internet

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 0 | 0 | 0 |
| `minify-repo-busboy` | 0 | 0.4 | 0.2 |
| `minify-repo-commander` | 0.8 | 0.4 | 1.4 |
| `minify-repo-ejs` | 0.2 | 0.2 | 0 |
| `minify-repo-express` | 0 | 0 | 0 |
| `minify-repo-koa` | 0 | 0 | 0 |
| `minify-repo-multer` | 0 | 0 | 0 |
| `minify-repo-mustache` | 0 | 0 | 0 |
| `minify-repo-qs` | 0 | 0 | 0 |
| `minify-repo-router` | 0 | 0 | 0 |
| `minify-repo-semver` | 0 | 0 | 0 |
| `minify-repo-session` | 0 | 0.2 | 0.2 |
| `minify-repo-ws` | 0.2 | 0.6 | 0.6 |

## Every item: fresh input tokens

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 27,014 | 25,019 | 25,105 |
| `minify-repo-busboy` | 31,127 | 27,290 | 29,462 |
| `minify-repo-commander` | 31,451 | 32,426 | 29,718 |
| `minify-repo-ejs` | 28,083 | 27,823 | 25,887 |
| `minify-repo-express` | 20,000 | 19,892 | 20,055 |
| `minify-repo-koa` | 25,629 | 25,127 | 23,575 |
| `minify-repo-multer` | 21,316 | 24,351 | 23,498 |
| `minify-repo-mustache` | 22,598 | 25,629 | 23,831 |
| `minify-repo-qs` | 23,634 | 24,267 | 27,214 |
| `minify-repo-router` | 23,218 | 20,898 | 22,528 |
| `minify-repo-semver` | 29,206 | 27,145 | 29,918 |
| `minify-repo-session` | 23,197 | 24,328 | 25,129 |
| `minify-repo-ws` | 27,758 | 26,741 | 25,921 |

## Every item: cached input tokens

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 106,582 | 101,421 | 123,261 |
| `minify-repo-busboy` | 107,159 | 89,938 | 99,775 |
| `minify-repo-commander` | 134,537 | 163,349 | 154,234 |
| `minify-repo-ejs` | 83,839 | 83,120 | 98,857 |
| `minify-repo-express` | 32,562 | 40,370 | 36,660 |
| `minify-repo-koa` | 46,650 | 59,686 | 46,848 |
| `minify-repo-multer` | 29,240 | 41,517 | 37,555 |
| `minify-repo-mustache` | 71,179 | 114,741 | 100,158 |
| `minify-repo-qs` | 49,010 | 54,027 | 62,592 |
| `minify-repo-router` | 34,775 | 37,296 | 46,333 |
| `minify-repo-semver` | 93,562 | 93,452 | 133,171 |
| `minify-repo-session` | 38,162 | 52,870 | 38,817 |
| `minify-repo-ws` | 81,392 | 101,782 | 102,485 |

## Every item: output tokens

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 1,588 | 1,538 | 1,474 |
| `minify-repo-busboy` | 1,940 | 1,629 | 1,642 |
| `minify-repo-commander` | 3,661 | 3,798 | 4,130 |
| `minify-repo-ejs` | 2,541 | 2,258 | 2,273 |
| `minify-repo-express` | 916 | 1,044 | 944.4 |
| `minify-repo-koa` | 1,418 | 1,503 | 1,451 |
| `minify-repo-multer` | 916.6 | 1,195 | 995 |
| `minify-repo-mustache` | 1,422 | 1,708 | 1,651 |
| `minify-repo-qs` | 1,144 | 1,344 | 1,336 |
| `minify-repo-router` | 1,148 | 1,010 | 1,174 |
| `minify-repo-semver` | 1,819 | 1,751 | 2,176 |
| `minify-repo-session` | 884.6 | 934.8 | 897.2 |
| `minify-repo-ws` | 1,997 | 1,965 | 1,953 |

## Every item: thinking tokens

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 302.8 | 232.6 | 257.4 |
| `minify-repo-busboy` | 280.8 | 249.8 | 300.2 |
| `minify-repo-commander` | 939.8 | 915.2 | 1,087 |
| `minify-repo-ejs` | 975.8 | 759.6 | 788.8 |
| `minify-repo-express` | 233.8 | 293.6 | 243.2 |
| `minify-repo-koa` | 566.4 | 558.6 | 509.4 |
| `minify-repo-multer` | 197.4 | 326.8 | 243.6 |
| `minify-repo-mustache` | 406 | 410.2 | 316 |
| `minify-repo-qs` | 297.4 | 421.6 | 441.4 |
| `minify-repo-router` | 393.2 | 347.8 | 400.6 |
| `minify-repo-semver` | 373.8 | 465 | 422.2 |
| `minify-repo-session` | 234.2 | 278 | 234 |
| `minify-repo-ws` | 263 | 280.6 | 265.6 |

## Every item: right answer

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-busboy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-commander` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-ejs` | 5 of 5 | 5 of 5 | 4 of 5 |
| `minify-repo-express` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-koa` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-multer` | 5 of 5 | 3 of 5 | 5 of 5 |
| `minify-repo-mustache` | 4 of 5 | 5 of 5 | 4 of 5 |
| `minify-repo-qs` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-router` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-semver` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-session` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-ws` | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: answer names the fact

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | not measured | not measured | not measured |
| `minify-repo-busboy` | not measured | not measured | not measured |
| `minify-repo-commander` | not measured | not measured | not measured |
| `minify-repo-ejs` | not measured | not measured | not measured |
| `minify-repo-express` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-koa` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-multer` | 5 of 5 | 3 of 5 | 5 of 5 |
| `minify-repo-mustache` | not measured | not measured | not measured |
| `minify-repo-qs` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-router` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-semver` | not measured | not measured | not measured |
| `minify-repo-session` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-ws` | not measured | not measured | not measured |

## Every item: nothing false beside the answer

| Item | no-tool | esbuild-command | no-indent-command |
|---|---|---|---|
| `minify-repo-argparse` | not measured | not measured | not measured |
| `minify-repo-busboy` | not measured | not measured | not measured |
| `minify-repo-commander` | not measured | not measured | not measured |
| `minify-repo-ejs` | not measured | not measured | not measured |
| `minify-repo-express` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-koa` | 3 of 5 | 5 of 5 | 4 of 5 |
| `minify-repo-multer` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-mustache` | not measured | not measured | not measured |
| `minify-repo-qs` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-router` | 5 of 5 | 4 of 5 | 5 of 5 |
| `minify-repo-semver` | not measured | not measured | not measured |
| `minify-repo-session` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-repo-ws` | not measured | not measured | not measured |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
