# Working from code that esbuild made shorter: the file is pasted

**The idea.** Paste the same files as they are, minified by esbuild, and without indentation, and ask the same question.

**Question.** When somebody pastes code that esbuild has minified and asks about it, does the saving stay, or does the model think more?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 questions about pasted code, each in five wordings |
| **Runs** | 5 per job and side, 195 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | One value in the code was changed for this test, so an answer from memory is wrong. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the changed value and refuses the old one and near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen JavaScript projects, one job in each, with one agent, one model and one effort. In other languages, or in much smaller files, the numbers can be different. Every answer is still in the minified text; questions about comments or local names cannot be answered from it, and this part does not ask them. The answer to one short question is a small part of the bill, so a longer talk about the same file can save more or less. Version tested: esbuild 0.28.2. The computer was busy at times: the times of commands are left out on every side in 38 of 65 rounds, because the processors were at work right before. Everything else of these rounds counts. 6 of 195 sessions found their whole text in the cache (original 2, esbuild 2, no-indent 2). They are counted at the price of storing it. |
| **Provisional** | first part, 65 of 130 pairs |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| original (the reference) | right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%); answer names the fact: 63 of 65 (96.9%, interval 89.5% to 99.2%); nothing false beside the answer: 65 of 65 (100.0%, interval 94.4% to 100.0%) | 2.1262 | the reference | 79,261 | the reference | 73,268 | the reference | 13,539 | the reference | 59,790 | the reference | 4,809 | the reference | 13.8 | the reference | 13.4 | the reference | 39.6824 | the reference | no data | no data | 0 | the reference | no data | no data | 1,300 | the reference | 0 | the reference | 53,622 | the reference | 53.75 | the reference | 13.8 | the reference | 0.8 | the reference | 0 | the reference | 508,096 | the reference | 26,939 | the reference | 9,118 | the reference | 4,306 | the reference |
| esbuild | right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%); answer names the fact: 64 of 65 (98.5%, interval 91.8% to 99.7%); nothing false beside the answer: 64 of 65 (98.5%, interval 91.8% to 99.7%) | 1.5833 | -24.7% (-29.2% to -20.2%) | 93,626 | +12.4% (+2.6% to +41.4%) | 86,284 | +12.4% (+2.6% to +37.4%) | 13,516 | -4.8% (-13.9% to +28.7%) | 72,821 | +16.3% (+6.0% to +38.7%) | 4,799 | -0.6% (-5.2% to +7.8%) | 14.4 | +0.9% (-7.9% to +24.7%) | 14.2 | +2.2% (-8.1% to +35.9%) | 47.4254 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 1,300 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 62,139 | +8.6% (-6.7% to +30.7%) | 446 | none in most jobs | 14.4 | +0.9% (-7.9% to +24.7%) | 1.4 | none in most jobs | 0.6 | none in most jobs | 367,572 | -26.8% (-31.2% to -23.3%) | 33,924 | none in most jobs | 10,970 | +14.0% (+3.7% to +39.5%) | 5,797 | +23.8% (+7.2% to +57.4%) |
| no-indent | right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%); answer names the fact: 63 of 65 (96.9%, interval 89.5% to 99.2%); nothing false beside the answer: 65 of 65 (100.0%, interval 94.4% to 100.0%) | 2.0495 | -3.4% (-4.1% to -2.7%) | 82,245 | +2.9% (-1.3% to +7.5%) | 76,169 | +2.9% (-1.6% to +7.9%) | 13,311 | -1.8% (-12.0% to +3.6%) | 62,901 | +3.9% (-0.7% to +8.9%) | 4,986 | +2.7% (-1.6% to +12.6%) | 13.4 | -2.8% (-5.4% to +0.3%) | 13 | -3.5% (-10.4% to +2.6%) | 19.8016 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 1,300 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 52,955 | -2.9% (-14.7% to +5.6%) | 81.6667 | none in most jobs | 13.4 | -2.8% (-5.4% to +0.3%) | 0.4 | none in most jobs | 0 | none in most jobs | 488,170 | -3.7% (-4.4% to -3.1%) | 13,407 | none in most jobs | 9,551 | +3.2% (-1.1% to +8.6%) | 4,640 | +4.4% (-4.2% to +13.8%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, original. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### esbuild vs original

**Main question**, named before the recording.

**Thesis.** Work from code minified by esbuild costs less than work from the original code.

**Verdict: cheaper in most examples, but quality is not proven.**

**Quality first**

- right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not proven; no project has fewer right answers than before
- answer names the fact: 64 of 65 (98.5%, interval 91.8% to 99.7%), against 63 of 65 (96.9%, interval 89.5% to 99.2%); difference +1.5 points, 95% interval -5.6 to +9.3: not asked
- nothing false beside the answer: 64 of 65 (98.5%, interval 91.8% to 99.7%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference -1.5 points, 95% interval -8.2 to +4.1: not asked

**Evidence for the thesis**

- cost in dollars: typically -24.7%; 95% interval: -29.2% to -20.2%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- total time in ms: +12.4% (+2.6% to +41.4%), not proven
- time waiting for the model in ms: +12.4% (+2.6% to +37.4%), not proven
- time waiting for the first token in ms: -4.8% (-13.9% to +28.7%), not proven
- time of the model at work in ms: +16.3% (+6.0% to +38.7%), not proven
- rest of the time in ms: -0.6% (-5.2% to +7.8%), not proven
- requests: +0.9% (-7.9% to +24.7%), not proven
- reasoning calls: +2.2% (-8.1% to +35.9%), not proven
- facts kept in the answer in percent: 0.0% (0.0% to 0.0%), no change
- time to the first answer in ms: +8.6% (-6.7% to +30.7%), not proven
- steps: +0.9% (-7.9% to +24.7%), not proven
- fresh input tokens: -26.8% (-31.2% to -23.3%), not proven
- output tokens: +14.0% (+3.7% to +39.5%), not proven
- thinking tokens: +23.8% (+7.2% to +57.4%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.0002

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -20.2%).

**What this test could have seen on cost in dollars:** a real change of -11.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### no-indent vs original

**Second question.**

**Thesis.** Work from code without indentation costs less than work from the original code.

**Verdict: saving not proven: only the first part is recorded.**

**Quality first**

- right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not proven; no project has fewer right answers than before
- answer names the fact: 63 of 65 (96.9%, interval 89.5% to 99.2%), against 63 of 65 (96.9%, interval 89.5% to 99.2%); difference 0.0 points, 95% interval -6.9 to +6.9: not asked
- nothing false beside the answer: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not asked

**Evidence for the thesis**

- cost in dollars: typically -3.4%; 95% interval: -4.1% to -2.7%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- total time in ms: +2.9% (-1.3% to +7.5%), not proven
- time waiting for the model in ms: +2.9% (-1.6% to +7.9%), not proven
- time waiting for the first token in ms: -1.8% (-12.0% to +3.6%), not proven
- time of the model at work in ms: +3.9% (-0.7% to +8.9%), not proven
- rest of the time in ms: +2.7% (-1.6% to +12.6%), not proven
- requests: -2.8% (-5.4% to +0.3%), not proven
- reasoning calls: -3.5% (-10.4% to +2.6%), not proven
- facts kept in the answer in percent: 0.0% (0.0% to 0.0%), no change
- time to the first answer in ms: -2.9% (-14.7% to +5.6%), not proven
- steps: -2.8% (-5.4% to +0.3%), not proven
- fresh input tokens: -3.7% (-4.4% to -3.1%), not proven
- output tokens: +3.2% (-1.1% to +8.6%), not proven
- thinking tokens: +4.4% (-4.2% to +13.8%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0005

**What would change the answer on cost in dollars:** the same answer at the final size of the recording.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### esbuild vs no-indent

**Second question.**

**Thesis.** Work from code minified by esbuild costs less than work from code without indentation.

**Verdict: saving not proven: only the first part is recorded.**

**Quality first**

- right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not proven; no project has fewer right answers than before
- answer names the fact: 64 of 65 (98.5%, interval 91.8% to 99.7%), against 63 of 65 (96.9%, interval 89.5% to 99.2%); difference +1.5 points, 95% interval -5.6 to +9.3: not asked
- nothing false beside the answer: 64 of 65 (98.5%, interval 91.8% to 99.7%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference -1.5 points, 95% interval -8.2 to +4.1: not asked

**Evidence for the thesis**

- cost in dollars: typically -22.1%; 95% interval: -26.3% to -17.8%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- total time in ms: +9.3% (0.0% to +33.7%), not proven
- time waiting for the model in ms: +9.2% (-0.1% to +30.1%), not proven
- time waiting for the first token in ms: -3.1% (-12.4% to +33.0%), not proven
- time of the model at work in ms: +12.1% (+2.1% to +31.1%), not proven
- rest of the time in ms: -3.3% (-8.3% to +4.0%), not proven
- requests: +3.8% (-4.0% to +26.8%), not proven
- reasoning calls: +6.1% (-2.5% to +43.9%), not proven
- facts kept in the answer in percent: 0.0% (0.0% to 0.0%), no change
- time to the first answer in ms: +11.8% (+0.4% to +33.6%), not proven
- steps: +3.8% (-4.0% to +26.8%), not proven
- fresh input tokens: -24.0% (-28.2% to -20.7%), not proven
- output tokens: +10.5% (+2.0% to +33.6%), not proven
- thinking tokens: +18.9% (+5.0% to +41.7%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0005

**What would change the answer on cost in dollars:** the same answer at the final size of the recording.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| esbuild vs original | right answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not proven** |
| esbuild vs original | answer names the fact | 63 of 65 (96.9%, interval 89.5% to 99.2%) | 64 of 65 (98.5%, interval 91.8% to 99.7%) | +1.5 points, 95% interval -5.6 to +9.3 | 1 / 0 / 12 | 1.0000 | **not asked** |
| esbuild vs original | nothing false beside the answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 64 of 65 (98.5%, interval 91.8% to 99.7%) | -1.5 points, 95% interval -8.2 to +4.1 | 0 / 1 / 12 | 1.0000 | **not asked** |
| no-indent vs original | right answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not proven** |
| no-indent vs original | answer names the fact | 63 of 65 (96.9%, interval 89.5% to 99.2%) | 63 of 65 (96.9%, interval 89.5% to 99.2%) | 0.0 points, 95% interval -6.9 to +6.9 | 1 / 1 / 11 | 1.0000 | **not asked** |
| no-indent vs original | nothing false beside the answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not asked** |
| esbuild vs no-indent | right answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not proven** |
| esbuild vs no-indent | answer names the fact | 63 of 65 (96.9%, interval 89.5% to 99.2%) | 64 of 65 (98.5%, interval 91.8% to 99.7%) | +1.5 points, 95% interval -5.6 to +9.3 | 1 / 0 / 12 | 1.0000 | **not asked** |
| esbuild vs no-indent | nothing false beside the answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 64 of 65 (98.5%, interval 91.8% to 99.7%) | -1.5 points, 95% interval -8.2 to +4.1 | 0 / 1 / 12 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| esbuild vs original | cost in dollars | 2.1262 | 1.5833 | -25.5% | -22.6% | -24.7% | -29.2% to -20.2% | 13 / 0 / 0 | 0.0002 | 0 | cheaper |
| esbuild vs original | total time in ms | 79,261 | 93,626 | +18.1% | +3.1% | +12.4% | +2.6% to +41.4% | 2 / 8 / 3 | 0.1094 | 0 | not proven |
| esbuild vs original | time waiting for the model in ms | 73,268 | 86,284 | +17.8% | +3.9% | +12.4% | +2.6% to +37.4% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| esbuild vs original | time waiting for the first token in ms | 13,539 | 13,516 | -0.2% | -9.1% | -4.8% | -13.9% to +28.7% | 11 / 2 / 0 | 0.0225 | 0 | not proven |
| esbuild vs original | time of the model at work in ms | 59,790 | 72,821 | +21.8% | +10.4% | +16.3% | +6.0% to +38.7% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| esbuild vs original | rest of the time in ms | 4,809 | 4,799 | -0.2% | +0.2% | -0.6% | -5.2% to +7.8% | 5 / 5 / 1 | 1.0000 | 2 | not proven |
| esbuild vs original | requests | 13.8 | 14.4 | +4.3% | 0.0% | +0.9% | -7.9% to +24.7% | 3 / 1 / 9 | 0.6250 | 0 | not proven |
| esbuild vs original | reasoning calls | 13.4 | 14.2 | +6.0% | 0.0% | +2.2% | -8.1% to +35.9% | 3 / 1 / 9 | 0.6250 | 0 | not proven |
| esbuild vs original | tokens from the cache in percent | 39.6824 | 47.4254 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| esbuild vs original | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| esbuild vs original | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild vs original | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| esbuild vs original | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| esbuild vs original | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild vs original | time to the first answer in ms | 53,622 | 62,139 | +15.9% | +8.5% | +8.6% | -6.7% to +30.7% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| esbuild vs original | time in tools in ms | 53.75 | 446 | - | - | none in most jobs | - | - | - | 2 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| esbuild vs original | steps | 13.8 | 14.4 | +4.3% | 0.0% | +0.9% | -7.9% to +24.7% | 3 / 1 / 9 | 0.6250 | 0 | not proven |
| esbuild vs original | tool calls | 0.8 | 1.4 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| esbuild vs original | commands that asked the internet | 0 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| esbuild vs original | fresh input tokens | 508,096 | 367,572 | -27.7% | -24.1% | -26.8% | -31.2% to -23.3% | 13 / 0 / 0 | 0.0002 | 0 | not proven |
| esbuild vs original | cached input tokens | 26,939 | 33,924 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| esbuild vs original | output tokens | 9,118 | 10,970 | +20.3% | +7.5% | +14.0% | +3.7% to +39.5% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| esbuild vs original | thinking tokens | 4,306 | 5,797 | +34.6% | +22.5% | +23.8% | +7.2% to +57.4% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| no-indent vs original | cost in dollars | 2.1262 | 2.0495 | -3.6% | -3.7% | -3.4% | -4.1% to -2.7% | 13 / 0 / 0 | 0.0002 | 0 | not proven |
| no-indent vs original | total time in ms | 79,261 | 82,245 | +3.8% | +2.8% | +2.9% | -1.3% to +7.5% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| no-indent vs original | time waiting for the model in ms | 73,268 | 76,169 | +4.0% | +2.6% | +2.9% | -1.6% to +7.9% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| no-indent vs original | time waiting for the first token in ms | 13,539 | 13,311 | -1.7% | +0.6% | -1.8% | -12.0% to +3.6% | 4 / 6 / 3 | 0.7539 | 0 | not proven |
| no-indent vs original | time of the model at work in ms | 59,790 | 62,901 | +5.2% | +3.2% | +3.9% | -0.7% to +8.9% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| no-indent vs original | rest of the time in ms | 4,809 | 4,986 | +3.7% | +1.0% | +2.7% | -1.6% to +12.6% | 1 / 6 / 4 | 0.1250 | 2 | not proven |
| no-indent vs original | requests | 13.8 | 13.4 | -2.9% | 0.0% | -2.8% | -5.4% to +0.3% | 2 / 0 / 11 | 0.5000 | 0 | not proven |
| no-indent vs original | reasoning calls | 13.4 | 13 | -3.0% | 0.0% | -3.5% | -10.4% to +2.6% | 3 / 1 / 9 | 0.6250 | 0 | not proven |
| no-indent vs original | tokens from the cache in percent | 39.6824 | 19.8016 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-indent vs original | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| no-indent vs original | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| no-indent vs original | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| no-indent vs original | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| no-indent vs original | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| no-indent vs original | time to the first answer in ms | 53,622 | 52,955 | -1.2% | +4.2% | -2.9% | -14.7% to +5.6% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| no-indent vs original | time in tools in ms | 53.75 | 81.6667 | - | - | none in most jobs | - | - | - | 2 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| no-indent vs original | steps | 13.8 | 13.4 | -2.9% | 0.0% | -2.8% | -5.4% to +0.3% | 2 / 0 / 11 | 0.5000 | 0 | not proven |
| no-indent vs original | tool calls | 0.8 | 0.4 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-indent vs original | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| no-indent vs original | fresh input tokens | 508,096 | 488,170 | -3.9% | -3.4% | -3.7% | -4.4% to -3.1% | 13 / 0 / 0 | 0.0002 | 0 | not proven |
| no-indent vs original | cached input tokens | 26,939 | 13,407 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-indent vs original | output tokens | 9,118 | 9,551 | +4.7% | +2.5% | +3.2% | -1.1% to +8.6% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| no-indent vs original | thinking tokens | 4,306 | 4,640 | +7.7% | +6.5% | +4.4% | -4.2% to +13.8% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| esbuild vs no-indent | cost in dollars | 2.0495 | 1.5833 | -22.7% | -20.3% | -22.1% | -26.3% to -17.8% | 13 / 0 / 0 | 0.0002 | 0 | not proven |
| esbuild vs no-indent | total time in ms | 82,245 | 93,626 | +13.8% | +6.2% | +9.3% | 0.0% to +33.7% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| esbuild vs no-indent | time waiting for the model in ms | 76,169 | 86,284 | +13.3% | +6.9% | +9.2% | -0.1% to +30.1% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| esbuild vs no-indent | time waiting for the first token in ms | 13,311 | 13,516 | +1.5% | -7.5% | -3.1% | -12.4% to +33.0% | 10 / 3 / 0 | 0.0923 | 0 | not proven |
| esbuild vs no-indent | time of the model at work in ms | 62,901 | 72,821 | +15.8% | +11.0% | +12.1% | +2.1% to +31.1% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| esbuild vs no-indent | rest of the time in ms | 4,986 | 4,799 | -3.7% | -2.6% | -3.3% | -8.3% to +4.0% | 6 / 2 / 3 | 0.2891 | 2 | not proven |
| esbuild vs no-indent | requests | 13.4 | 14.4 | +7.5% | 0.0% | +3.8% | -4.0% to +26.8% | 1 / 1 / 11 | 1.0000 | 0 | not proven |
| esbuild vs no-indent | reasoning calls | 13 | 14.2 | +9.2% | 0.0% | +6.1% | -2.5% to +43.9% | 1 / 2 / 10 | 1.0000 | 0 | not proven |
| esbuild vs no-indent | tokens from the cache in percent | 19.8016 | 47.4254 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| esbuild vs no-indent | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| esbuild vs no-indent | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild vs no-indent | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| esbuild vs no-indent | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| esbuild vs no-indent | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild vs no-indent | time to the first answer in ms | 52,955 | 62,139 | +17.3% | +7.1% | +11.8% | +0.4% to +33.6% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| esbuild vs no-indent | time in tools in ms | 81.6667 | 446 | - | - | none in most jobs | - | - | - | 2 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 11 jobs have any) |
| esbuild vs no-indent | steps | 13.4 | 14.4 | +7.5% | 0.0% | +3.8% | -4.0% to +26.8% | 1 / 1 / 11 | 1.0000 | 0 | not proven |
| esbuild vs no-indent | tool calls | 0.4 | 1.4 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| esbuild vs no-indent | commands that asked the internet | 0 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| esbuild vs no-indent | fresh input tokens | 488,170 | 367,572 | -24.7% | -21.9% | -24.0% | -28.2% to -20.7% | 13 / 0 / 0 | 0.0002 | 0 | not proven |
| esbuild vs no-indent | cached input tokens | 13,407 | 33,924 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| esbuild vs no-indent | output tokens | 9,551 | 10,970 | +14.9% | +6.1% | +10.5% | +2.0% to +33.6% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| esbuild vs no-indent | thinking tokens | 4,640 | 5,797 | +24.9% | +14.2% | +18.9% | +5.0% to +41.7% | 3 / 9 / 1 | 0.1460 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: esbuild vs original

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-paste | cost in dollars | 13 | 13 | 2.1262 | 1.5833 | -25.5% | -24.7% | -29.2% to -20.2% | cheaper | not measured |
| esbuild-paste | total time in ms | 13 | 13 | 79,261 | 93,626 | +18.1% | +12.4% | +2.6% to +41.4% | not proven | not measured |
| esbuild-paste | time waiting for the model in ms | 13 | 13 | 73,268 | 86,284 | +17.8% | +12.4% | +2.6% to +37.4% | slower | not measured |
| esbuild-paste | time waiting for the first token in ms | 13 | 13 | 13,539 | 13,516 | -0.2% | -4.8% | -13.9% to +28.7% | not proven | not measured |
| esbuild-paste | time of the model at work in ms | 13 | 13 | 59,790 | 72,821 | +21.8% | +16.3% | +6.0% to +38.7% | slower | not measured |
| esbuild-paste | rest of the time in ms | 11 | 11 | 4,809 | 4,799 | -0.2% | -0.6% | -5.2% to +7.8% | not proven | not measured |
| esbuild-paste | requests | 13 | 13 | 13.8 | 14.4 | +4.3% | +0.9% | -7.9% to +24.7% | not proven | not measured |
| esbuild-paste | reasoning calls | 13 | 13 | 13.4 | 14.2 | +6.0% | +2.2% | -8.1% to +35.9% | not proven | not measured |
| esbuild-paste | tokens from the cache in percent | 13 | 13 | 39.6824 | 47.4254 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-paste | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-paste | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| esbuild-paste | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | time to the first answer in ms | 13 | 13 | 53,622 | 62,139 | +15.9% | +8.6% | -6.7% to +30.7% | not proven | not measured |
| esbuild-paste | time in tools in ms | 11 | 11 | 53.75 | 446 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| esbuild-paste | steps | 13 | 13 | 13.8 | 14.4 | +4.3% | +0.9% | -7.9% to +24.7% | not proven | not measured |
| esbuild-paste | tool calls | 13 | 13 | 0.8 | 1.4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | commands that asked the internet | 13 | 13 | 0 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| esbuild-paste | fresh input tokens | 13 | 13 | 508,096 | 367,572 | -27.7% | -26.8% | -31.2% to -23.3% | fewer fresh input tokens | not measured |
| esbuild-paste | cached input tokens | 13 | 13 | 26,939 | 33,924 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | output tokens | 13 | 13 | 9,118 | 10,970 | +20.3% | +14.0% | +3.7% to +39.5% | more output tokens | not measured |
| esbuild-paste | thinking tokens | 13 | 13 | 4,306 | 5,797 | +34.6% | +23.8% | +7.2% to +57.4% | not proven | not measured |

## By group: no-indent vs original

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-paste | cost in dollars | 13 | 13 | 2.1262 | 2.0495 | -3.6% | -3.4% | -4.1% to -2.7% | cheaper | not measured |
| esbuild-paste | total time in ms | 13 | 13 | 79,261 | 82,245 | +3.8% | +2.9% | -1.3% to +7.5% | not proven | not measured |
| esbuild-paste | time waiting for the model in ms | 13 | 13 | 73,268 | 76,169 | +4.0% | +2.9% | -1.6% to +7.9% | not proven | not measured |
| esbuild-paste | time waiting for the first token in ms | 13 | 13 | 13,539 | 13,311 | -1.7% | -1.8% | -12.0% to +3.6% | not proven | not measured |
| esbuild-paste | time of the model at work in ms | 13 | 13 | 59,790 | 62,901 | +5.2% | +3.9% | -0.7% to +8.9% | not proven | not measured |
| esbuild-paste | rest of the time in ms | 11 | 11 | 4,809 | 4,986 | +3.7% | +2.7% | -1.6% to +12.6% | not proven | not measured |
| esbuild-paste | requests | 13 | 13 | 13.8 | 13.4 | -2.9% | -2.8% | -5.4% to +0.3% | not proven | not measured |
| esbuild-paste | reasoning calls | 13 | 13 | 13.4 | 13 | -3.0% | -3.5% | -10.4% to +2.6% | not proven | not measured |
| esbuild-paste | tokens from the cache in percent | 13 | 13 | 39.6824 | 19.8016 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-paste | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-paste | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| esbuild-paste | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | time to the first answer in ms | 13 | 13 | 53,622 | 52,955 | -1.2% | -2.9% | -14.7% to +5.6% | not proven | not measured |
| esbuild-paste | time in tools in ms | 11 | 11 | 53.75 | 81.6667 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| esbuild-paste | steps | 13 | 13 | 13.8 | 13.4 | -2.9% | -2.8% | -5.4% to +0.3% | not proven | not measured |
| esbuild-paste | tool calls | 13 | 13 | 0.8 | 0.4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | commands that asked the internet | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | fresh input tokens | 13 | 13 | 508,096 | 488,170 | -3.9% | -3.7% | -4.4% to -3.1% | fewer fresh input tokens | not measured |
| esbuild-paste | cached input tokens | 13 | 13 | 26,939 | 13,407 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | output tokens | 13 | 13 | 9,118 | 9,551 | +4.7% | +3.2% | -1.1% to +8.6% | not proven | not measured |
| esbuild-paste | thinking tokens | 13 | 13 | 4,306 | 4,640 | +7.7% | +4.4% | -4.2% to +13.8% | not proven | not measured |

## By group: esbuild vs no-indent

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-paste | cost in dollars | 13 | 13 | 2.0495 | 1.5833 | -22.7% | -22.1% | -26.3% to -17.8% | cheaper | not measured |
| esbuild-paste | total time in ms | 13 | 13 | 82,245 | 93,626 | +13.8% | +9.3% | 0.0% to +33.7% | not proven | not measured |
| esbuild-paste | time waiting for the model in ms | 13 | 13 | 76,169 | 86,284 | +13.3% | +9.2% | -0.1% to +30.1% | not proven | not measured |
| esbuild-paste | time waiting for the first token in ms | 13 | 13 | 13,311 | 13,516 | +1.5% | -3.1% | -12.4% to +33.0% | not proven | not measured |
| esbuild-paste | time of the model at work in ms | 13 | 13 | 62,901 | 72,821 | +15.8% | +12.1% | +2.1% to +31.1% | not proven | not measured |
| esbuild-paste | rest of the time in ms | 11 | 11 | 4,986 | 4,799 | -3.7% | -3.3% | -8.3% to +4.0% | not proven | not measured |
| esbuild-paste | requests | 13 | 13 | 13.4 | 14.4 | +7.5% | +3.8% | -4.0% to +26.8% | not proven | not measured |
| esbuild-paste | reasoning calls | 13 | 13 | 13 | 14.2 | +9.2% | +6.1% | -2.5% to +43.9% | not proven | not measured |
| esbuild-paste | tokens from the cache in percent | 13 | 13 | 19.8016 | 47.4254 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| esbuild-paste | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-paste | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-paste | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| esbuild-paste | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | time to the first answer in ms | 13 | 13 | 52,955 | 62,139 | +17.3% | +11.8% | +0.4% to +33.6% | not proven | not measured |
| esbuild-paste | time in tools in ms | 11 | 11 | 81.6667 | 446 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 11 jobs have any) | not measured |
| esbuild-paste | steps | 13 | 13 | 13.4 | 14.4 | +7.5% | +3.8% | -4.0% to +26.8% | not proven | not measured |
| esbuild-paste | tool calls | 13 | 13 | 0.4 | 1.4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| esbuild-paste | commands that asked the internet | 13 | 13 | 0 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| esbuild-paste | fresh input tokens | 13 | 13 | 488,170 | 367,572 | -24.7% | -24.0% | -28.2% to -20.7% | fewer fresh input tokens | not measured |
| esbuild-paste | cached input tokens | 13 | 13 | 13,407 | 33,924 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| esbuild-paste | output tokens | 13 | 13 | 9,551 | 10,970 | +14.9% | +10.5% | +2.0% to +33.6% | not proven | not measured |
| esbuild-paste | thinking tokens | 13 | 13 | 4,640 | 5,797 | +24.9% | +18.9% | +5.0% to +41.7% | not proven | not measured |

## Every item: cost in dollars

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0.245846 | 0.166796 | 0.232142 |
| `minify-paste-busboy` | 0.171464 | 0.141486 | 0.165182 |
| `minify-paste-commander` | 0.207274 | 0.131848 | 0.198892 |
| `minify-paste-ejs` | 0.127735 | 0.0989132 | 0.124049 |
| `minify-paste-express` | 0.157325 | 0.104936 | 0.150851 |
| `minify-paste-koa` | 0.158464 | 0.111315 | 0.150817 |
| `minify-paste-multer` | 0.136447 | 0.12175 | 0.134769 |
| `minify-paste-mustache` | 0.109441 | 0.0886012 | 0.107155 |
| `minify-paste-qs` | 0.176811 | 0.137351 | 0.172077 |
| `minify-paste-router` | 0.138834 | 0.112762 | 0.135196 |
| `minify-paste-semver` | 0.176215 | 0.128113 | 0.170741 |
| `minify-paste-session` | 0.118661 | 0.0963848 | 0.114141 |
| `minify-paste-ws` | 0.201687 | 0.143071 | 0.193469 |

## Every item: total time in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 4,443 | 4,768 | 4,868 |
| `minify-paste-busboy` | 6,441 | 8,817 | 6,622 |
| `minify-paste-commander` | 6,218 | 7,533 | 7,094 |
| `minify-paste-ejs` | 4,909 | 5,523 | 4,700 |
| `minify-paste-express` | 5,082 | 4,567 | 5,041 |
| `minify-paste-koa` | 7,998 | 7,632 | 7,771 |
| `minify-paste-multer` | 7,457 | 15,407 | 7,987 |
| `minify-paste-mustache` | 4,447 | 4,475 | 4,207 |
| `minify-paste-qs` | 6,081 | 6,208 | 6,513 |
| `minify-paste-router` | 9,462 | 11,709 | 10,108 |
| `minify-paste-semver` | 5,285 | 5,451 | 5,205 |
| `minify-paste-session` | 4,584 | 4,626 | 4,277 |
| `minify-paste-ws` | 6,855 | 6,910 | 7,853 |

## Every item: time waiting for the model in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 3,994 | 4,219 | 4,410 |
| `minify-paste-busboy` | 5,998 | 8,371 | 6,154 |
| `minify-paste-commander` | 5,733 | 7,059 | 6,601 |
| `minify-paste-ejs` | 4,385 | 5,001 | 4,202 |
| `minify-paste-express` | 4,554 | 4,070 | 4,450 |
| `minify-paste-koa` | 7,495 | 7,150 | 7,284 |
| `minify-paste-multer` | 7,011 | 13,645 | 7,544 |
| `minify-paste-mustache` | 4,008 | 4,056 | 3,750 |
| `minify-paste-qs` | 5,644 | 5,773 | 6,077 |
| `minify-paste-router` | 9,020 | 11,269 | 9,653 |
| `minify-paste-semver` | 4,851 | 5,039 | 4,781 |
| `minify-paste-session` | 4,154 | 4,206 | 3,852 |
| `minify-paste-ws` | 6,420 | 6,427 | 7,412 |

## Every item: time waiting for the first token in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 1,028 | 934.2 | 1,148 |
| `minify-paste-busboy` | 976 | 887 | 972 |
| `minify-paste-commander` | 1,024 | 928.2 | 1,091 |
| `minify-paste-ejs` | 988.6 | 933.2 | 1,009 |
| `minify-paste-express` | 1,125 | 901.8 | 1,132 |
| `minify-paste-koa` | 1,192 | 975.6 | 930.6 |
| `minify-paste-multer` | 1,176 | 2,521 | 1,182 |
| `minify-paste-mustache` | 871.2 | 886.4 | 804.8 |
| `minify-paste-qs` | 991 | 972.8 | 1,028 |
| `minify-paste-router` | 955.6 | 924 | 980.6 |
| `minify-paste-semver` | 1,019 | 808 | 969.4 |
| `minify-paste-session` | 1,175 | 921.6 | 940.8 |
| `minify-paste-ws` | 1,017 | 922.8 | 1,122 |

## Every item: time of the model at work in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 2,968 | 3,303 | 3,279 |
| `minify-paste-busboy` | 5,022 | 7,489 | 5,184 |
| `minify-paste-commander` | 4,713 | 6,125 | 5,514 |
| `minify-paste-ejs` | 3,406 | 4,075 | 3,188 |
| `minify-paste-express` | 3,456 | 3,177 | 3,333 |
| `minify-paste-koa` | 6,302 | 6,180 | 6,358 |
| `minify-paste-multer` | 5,833 | 11,119 | 6,356 |
| `minify-paste-mustache` | 3,144 | 3,174 | 2,950 |
| `minify-paste-qs` | 4,660 | 4,805 | 5,052 |
| `minify-paste-router` | 8,065 | 10,349 | 8,673 |
| `minify-paste-semver` | 3,833 | 4,233 | 3,813 |
| `minify-paste-session` | 2,981 | 3,287 | 2,911 |
| `minify-paste-ws` | 5,408 | 5,505 | 6,292 |

## Every item: rest of the time in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 390.5 | 395.5 | 391.5 |
| `minify-paste-busboy` | 394 | 399 | 409.5 |
| `minify-paste-commander` | no data | no data | no data |
| `minify-paste-ejs` | no data | no data | no data |
| `minify-paste-express` | 550 | 596.5 | 719.5 |
| `minify-paste-koa` | 511.5 | 452.5 | 455.5 |
| `minify-paste-multer` | 425 | 400 | 429.667 |
| `minify-paste-mustache` | 430.667 | 403 | 459.333 |
| `minify-paste-qs` | 434.5 | 435.5 | 435 |
| `minify-paste-router` | 414.5 | 385 | 413 |
| `minify-paste-semver` | 423.5 | 396 | 424.5 |
| `minify-paste-session` | 409.25 | 414.5 | 417.75 |
| `minify-paste-ws` | 426 | 521.667 | 430.333 |

## Every item: requests

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 1 | 1 | 1 |
| `minify-paste-busboy` | 1 | 1 | 1 |
| `minify-paste-commander` | 1 | 1 | 1 |
| `minify-paste-ejs` | 1 | 1 | 1 |
| `minify-paste-express` | 1.2 | 1 | 1.2 |
| `minify-paste-koa` | 1.2 | 1 | 1 |
| `minify-paste-multer` | 1.2 | 2.4 | 1.2 |
| `minify-paste-mustache` | 1 | 1 | 1 |
| `minify-paste-qs` | 1 | 1 | 1 |
| `minify-paste-router` | 1 | 1 | 1 |
| `minify-paste-semver` | 1 | 1 | 1 |
| `minify-paste-session` | 1.2 | 1 | 1 |
| `minify-paste-ws` | 1 | 1 | 1 |

## Every item: reasoning calls

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 1 | 1 | 1 |
| `minify-paste-busboy` | 1 | 1 | 1 |
| `minify-paste-commander` | 1 | 1 | 1 |
| `minify-paste-ejs` | 1 | 1 | 1 |
| `minify-paste-express` | 1.2 | 1 | 1.2 |
| `minify-paste-koa` | 1.2 | 1 | 1 |
| `minify-paste-multer` | 1 | 2.4 | 1.2 |
| `minify-paste-mustache` | 0.8 | 0.8 | 0.6 |
| `minify-paste-qs` | 1 | 1 | 1 |
| `minify-paste-router` | 1 | 1 | 1 |
| `minify-paste-semver` | 1 | 1 | 1 |
| `minify-paste-session` | 1.2 | 1 | 1 |
| `minify-paste-ws` | 1 | 1 | 1 |

## Every item: tokens from the cache in percent

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | 0 | 0 | 0 |
| `minify-paste-ejs` | 0 | 0 | 0 |
| `minify-paste-express` | 9.94031 | 0 | 9.91725 |
| `minify-paste-koa` | 9.92174 | 0 | 0 |
| `minify-paste-multer` | 9.88603 | 47.4254 | 9.88433 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 9.93429 | 0 | 0 |
| `minify-paste-ws` | 0 | 0 | 0 |

## Every item: tokens from the cache after the first request in percent

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | no data | no data | no data |
| `minify-paste-busboy` | no data | no data | no data |
| `minify-paste-commander` | no data | no data | no data |
| `minify-paste-ejs` | no data | no data | no data |
| `minify-paste-express` | no data | no data | no data |
| `minify-paste-koa` | no data | no data | no data |
| `minify-paste-multer` | no data | no data | no data |
| `minify-paste-mustache` | no data | no data | no data |
| `minify-paste-qs` | no data | no data | no data |
| `minify-paste-router` | no data | no data | no data |
| `minify-paste-semver` | no data | no data | no data |
| `minify-paste-session` | no data | no data | no data |
| `minify-paste-ws` | no data | no data | no data |

## Every item: cache breaks

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | 0 | 0 | 0 |
| `minify-paste-ejs` | 0 | 0 | 0 |
| `minify-paste-express` | 0 | 0 | 0 |
| `minify-paste-koa` | 0 | 0 | 0 |
| `minify-paste-multer` | 0 | 0 | 0 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 0 | 0 | 0 |
| `minify-paste-ws` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | no data | no data | no data |
| `minify-paste-busboy` | no data | no data | no data |
| `minify-paste-commander` | no data | no data | no data |
| `minify-paste-ejs` | no data | no data | no data |
| `minify-paste-express` | no data | no data | no data |
| `minify-paste-koa` | no data | no data | no data |
| `minify-paste-multer` | no data | no data | no data |
| `minify-paste-mustache` | no data | no data | no data |
| `minify-paste-qs` | no data | no data | no data |
| `minify-paste-router` | no data | no data | no data |
| `minify-paste-semver` | no data | no data | no data |
| `minify-paste-session` | no data | no data | no data |
| `minify-paste-ws` | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 100 | 100 | 100 |
| `minify-paste-busboy` | 100 | 100 | 100 |
| `minify-paste-commander` | 100 | 100 | 100 |
| `minify-paste-ejs` | 100 | 100 | 100 |
| `minify-paste-express` | 100 | 100 | 100 |
| `minify-paste-koa` | 100 | 100 | 100 |
| `minify-paste-multer` | 100 | 100 | 100 |
| `minify-paste-mustache` | 100 | 100 | 100 |
| `minify-paste-qs` | 100 | 100 | 100 |
| `minify-paste-router` | 100 | 100 | 100 |
| `minify-paste-semver` | 100 | 100 | 100 |
| `minify-paste-session` | 100 | 100 | 100 |
| `minify-paste-ws` | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | 0 | 0 | 0 |
| `minify-paste-ejs` | 0 | 0 | 0 |
| `minify-paste-express` | 0 | 0 | 0 |
| `minify-paste-koa` | 0 | 0 | 0 |
| `minify-paste-multer` | 0 | 0 | 0 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 0 | 0 | 0 |
| `minify-paste-ws` | 0 | 0 | 0 |

## Every item: time to the first answer in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 2,557 | 2,773 | 2,813 |
| `minify-paste-busboy` | 4,298 | 6,621 | 4,491 |
| `minify-paste-commander` | 3,770 | 4,632 | 4,324 |
| `minify-paste-ejs` | 3,357 | 3,841 | 3,146 |
| `minify-paste-express` | 4,053 | 2,780 | 2,901 |
| `minify-paste-koa` | 5,775 | 4,573 | 4,889 |
| `minify-paste-multer` | 5,554 | 10,890 | 5,714 |
| `minify-paste-mustache` | 2,535 | 2,657 | 2,196 |
| `minify-paste-qs` | 4,120 | 3,805 | 4,331 |
| `minify-paste-router` | 6,473 | 8,640 | 7,123 |
| `minify-paste-semver` | 3,522 | 3,833 | 3,670 |
| `minify-paste-session` | 3,403 | 2,921 | 2,495 |
| `minify-paste-ws` | 4,206 | 4,172 | 4,861 |

## Every item: time in tools in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | no data | no data | no data |
| `minify-paste-ejs` | no data | no data | no data |
| `minify-paste-express` | 31 | 0 | 61 |
| `minify-paste-koa` | 0 | 0 | 0 |
| `minify-paste-multer` | 14 | 446 | 20.6667 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 8.75 | 0 | 0 |
| `minify-paste-ws` | 0 | 0 | 0 |

## Every item: steps

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 1 | 1 | 1 |
| `minify-paste-busboy` | 1 | 1 | 1 |
| `minify-paste-commander` | 1 | 1 | 1 |
| `minify-paste-ejs` | 1 | 1 | 1 |
| `minify-paste-express` | 1.2 | 1 | 1.2 |
| `minify-paste-koa` | 1.2 | 1 | 1 |
| `minify-paste-multer` | 1.2 | 2.4 | 1.2 |
| `minify-paste-mustache` | 1 | 1 | 1 |
| `minify-paste-qs` | 1 | 1 | 1 |
| `minify-paste-router` | 1 | 1 | 1 |
| `minify-paste-semver` | 1 | 1 | 1 |
| `minify-paste-session` | 1.2 | 1 | 1 |
| `minify-paste-ws` | 1 | 1 | 1 |

## Every item: tool calls

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | 0 | 0 | 0 |
| `minify-paste-ejs` | 0 | 0 | 0 |
| `minify-paste-express` | 0.2 | 0 | 0.2 |
| `minify-paste-koa` | 0.2 | 0 | 0 |
| `minify-paste-multer` | 0.2 | 1.4 | 0.2 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 0.2 | 0 | 0 |
| `minify-paste-ws` | 0 | 0 | 0 |

## Every item: commands that asked the internet

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | 0 | 0 | 0 |
| `minify-paste-ejs` | 0 | 0 | 0 |
| `minify-paste-express` | 0 | 0 | 0 |
| `minify-paste-koa` | 0 | 0 | 0 |
| `minify-paste-multer` | 0 | 0.6 | 0 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 0 | 0 | 0 |
| `minify-paste-ws` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 60,265 | 40,393 | 56,759 |
| `minify-paste-busboy` | 40,959 | 32,604 | 39,340 |
| `minify-paste-commander` | 50,000 | 30,676 | 47,569 |
| `minify-paste-ejs` | 30,707 | 23,299 | 29,835 |
| `minify-paste-express` | 37,893 | 25,135 | 36,350 |
| `minify-paste-koa` | 37,019 | 25,499 | 35,287 |
| `minify-paste-multer` | 31,646 | 24,979 | 30,892 |
| `minify-paste-mustache` | 26,173 | 20,947 | 25,658 |
| `minify-paste-qs` | 42,487 | 32,537 | 41,165 |
| `minify-paste-router` | 31,782 | 24,627 | 30,692 |
| `minify-paste-semver` | 42,566 | 30,429 | 41,217 |
| `minify-paste-session` | 28,336 | 22,912 | 27,414 |
| `minify-paste-ws` | 48,264 | 33,535 | 45,993 |

## Every item: cached input tokens

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | 0 | 0 | 0 |
| `minify-paste-ejs` | 0 | 0 | 0 |
| `minify-paste-express` | 7,577 | 0 | 7,262 |
| `minify-paste-koa` | 7,379 | 0 | 0 |
| `minify-paste-multer` | 6,315 | 33,924 | 6,144 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 5,669 | 0 | 0 |
| `minify-paste-ws` | 0 | 0 | 0 |

## Every item: output tokens

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 479.2 | 523 | 511.2 |
| `minify-paste-busboy` | 763 | 1,107 | 782.4 |
| `minify-paste-commander` | 728 | 915 | 862.2 |
| `minify-paste-ejs` | 491.2 | 572.2 | 471.4 |
| `minify-paste-express` | 500.2 | 440 | 473 |
| `minify-paste-koa` | 965.6 | 932.4 | 967.4 |
| `minify-paste-multer` | 923.8 | 1,845 | 1,059 |
| `minify-paste-mustache` | 475.4 | 481.8 | 452.8 |
| `minify-paste-qs` | 686.8 | 720.8 | 742.2 |
| `minify-paste-router` | 1,171 | 1,426 | 1,243 |
| `minify-paste-semver` | 595.4 | 640 | 587.6 |
| `minify-paste-session` | 475.6 | 474 | 448.8 |
| `minify-paste-ws` | 863.4 | 893.4 | 950 |

## Every item: thinking tokens

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 170.4 | 200.2 | 183.4 |
| `minify-paste-busboy` | 401 | 737.8 | 416.4 |
| `minify-paste-commander` | 318.2 | 442.2 | 395.4 |
| `minify-paste-ejs` | 244.8 | 309.2 | 212.6 |
| `minify-paste-express` | 218.4 | 184 | 184.6 |
| `minify-paste-koa` | 437.4 | 425.8 | 466 |
| `minify-paste-multer` | 394.8 | 1,031 | 550 |
| `minify-paste-mustache` | 178 | 184.2 | 153 |
| `minify-paste-qs` | 356 | 329.6 | 373.6 |
| `minify-paste-router` | 707.8 | 945.2 | 762 |
| `minify-paste-semver` | 300.8 | 368.4 | 322.6 |
| `minify-paste-session` | 154.6 | 208.6 | 159.2 |
| `minify-paste-ws` | 424.2 | 430.4 | 460.8 |

## Every item: right answer

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-busboy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-commander` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-ejs` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-express` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-koa` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-multer` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-mustache` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-qs` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-router` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-semver` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-session` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-ws` | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: answer names the fact

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-busboy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-commander` | 5 of 5 | 5 of 5 | 4 of 5 |
| `minify-paste-ejs` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-express` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-koa` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-multer` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-mustache` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-qs` | 3 of 5 | 4 of 5 | 4 of 5 |
| `minify-paste-router` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-semver` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-session` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-ws` | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: nothing false beside the answer

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-busboy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-commander` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-ejs` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-express` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-koa` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-multer` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-mustache` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-qs` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-router` | 5 of 5 | 4 of 5 | 5 of 5 |
| `minify-paste-semver` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-session` | 5 of 5 | 5 of 5 | 5 of 5 |
| `minify-paste-ws` | 5 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
