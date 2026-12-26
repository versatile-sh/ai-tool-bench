# Working from code that esbuild made shorter: the file is pasted

**The idea.** Paste the same files as they are, minified by esbuild, and without indentation, and ask the same question.

**Question.** When somebody pastes code that esbuild has minified and asks about it, does the saving stay, or does the model think more?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 questions about pasted code, each in five wordings |
| **Runs** | 10 per job and side, 390 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | One value in the code was changed for this test, so an answer from memory is wrong. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the changed value and refuses the old one and near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen JavaScript projects, one job in each, with one agent, one model and one effort. In other languages, or in much smaller files, the numbers can be different. Every answer is still in the minified text; questions about comments or local names cannot be answered from it, and this part does not ask them. The answer to one short question is a small part of the bill, so a longer talk about the same file can save more or less. Version tested: esbuild 0.28.2. The computer was busy at times: the times of commands are left out on every side in 38 of 130 rounds, because the processors were at work right before. Everything else of these rounds counts. 6 of 390 sessions found their whole text in the cache (original 2, esbuild 2, no-indent 2). They are counted at the price of storing it. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| original (the reference) | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 126 of 130 (96.9%, interval 92.4% to 98.8%); nothing false beside the answer: 127 of 130 (97.7%, interval 93.4% to 99.2%) | 2.1267 | the reference | 81,218 | the reference | 74,563 | the reference | 13,762 | the reference | 60,880 | the reference | 6,708 | the reference | 13.7 | the reference | 13.1 | the reference | 2.67 | the reference | 98.69 | the reference | 0 | the reference | no data | no data | 100 | the reference | 0 | the reference | 54,410 | the reference | 38.377 | the reference | 13.7 | the reference | 0.7 | the reference | 0 | the reference | 508,064 | the reference | 23,781 | the reference | 9,210 | the reference | 4,438 | the reference |
| esbuild | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 127 of 130 (97.7%, interval 93.4% to 99.2%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | 1.5856 | -24.6% (-29.2% to -19.8%) | 94,881 | +11.8% (+2.2% to +40.6%) | 87,419 | +12.4% (+2.8% to +38.0%) | 14,188 | -2.8% (-13.1% to +47.0%) | 73,333 | +16.1% (+6.2% to +38.7%) | 6,301 | -5.8% (-9.2% to +1.1%) | 14.7 | +2.8% (-6.7% to +40.4%) | 14.4 | +5.6% (-4.9% to +44.3%) | 4.214 | none in most jobs | 96.94 | -1.8% | 0 | none in most jobs | no data | no data | 99.23 | -0.8% (-1.6% to +0.2%) | 0 | none in most jobs | 61,382 | +9.1% (-1.7% to +26.5%) | 680.972 | none in most jobs | 14.7 | +2.8% (-6.7% to +40.4%) | 1.7 | none in most jobs | 0.8 | none in most jobs | 367,861 | -26.8% (-31.1% to -23.2%) | 41,220 | none in most jobs | 11,014 | +14.4% (+4.4% to +40.7%) | 5,787 | +22.5% (+8.5% to +55.0%) |
| no-indent | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 127 of 130 (97.7%, interval 93.4% to 99.2%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | 2.0491 | -3.5% (-4.2% to -2.7%) | 82,430 | +1.7% (-1.3% to +5.2%) | 75,772 | +1.9% (-1.5% to +5.7%) | 13,523 | -1.9% (-9.2% to +2.2%) | 62,327 | +2.9% (-0.7% to +7.3%) | 6,707 | -0.3% (-4.1% to +3.1%) | 13.5 | -1.4% (-6.5% to +1.4%) | 12.9 | -2.0% (-10.3% to +3.9%) | 1.905 | none in most jobs | 98.5 | -0.2% | 0 | none in most jobs | no data | no data | 100 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 53,702 | -1.1% (-6.9% to +4.5%) | 48.0536 | none in most jobs | 13.5 | -1.4% (-6.5% to +1.4%) | 0.5 | none in most jobs | 0 | none in most jobs | 488,199 | -3.7% (-4.4% to -3.0%) | 15,275 | none in most jobs | 9,486 | +3.4% (-0.8% to +7.9%) | 4,614 | +3.6% (-3.7% to +11.9%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, original. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 127 of 130 (97.7%, interval 93.4% to 99.2%), against 126 of 130 (96.9%, interval 92.4% to 98.8%); difference +0.8 points, 95% interval -3.9 to +5.7: not asked
- nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%), against 127 of 130 (97.7%, interval 93.4% to 99.2%); difference +0.8 points, 95% interval -3.4 to +5.2: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -24.6%; 95% interval: -29.2% to -19.8%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: -26.8% (-31.1% to -23.2%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- total time in ms: +11.8% (+2.2% to +40.6%), not proven
- time waiting for the model in ms: +12.4% (+2.8% to +38.0%), not proven
- time waiting for the first token in ms: -2.8% (-13.1% to +47.0%), not proven
- time of the model at work in ms: +16.1% (+6.2% to +38.7%), not proven
- rest of the time in ms: -5.8% (-9.2% to +1.1%), not proven
- requests: +2.8% (-6.7% to +40.4%), not proven
- reasoning calls: +5.6% (-4.9% to +44.3%), not proven
- tokens from the cache after the first request in percent: -1.8% (too few items), too few to tell
- facts kept in the answer in percent: -0.8% (-1.6% to +0.2%), not proven
- time to the first answer in ms: +9.1% (-1.7% to +26.5%), not proven
- steps: +2.8% (-6.7% to +40.4%), not proven
- output tokens: +14.4% (+4.4% to +40.7%), not proven
- thinking tokens: +22.5% (+8.5% to +55.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -19.8%).

**What this test could have seen on cost in dollars:** a real change of -12.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### no-indent vs original

**Second question.**

**Thesis.** Work from code without indentation costs less than work from the original code.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 127 of 130 (97.7%, interval 93.4% to 99.2%), against 126 of 130 (96.9%, interval 92.4% to 98.8%); difference +0.8 points, 95% interval -3.1 to +4.8: not asked
- nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%), against 127 of 130 (97.7%, interval 93.4% to 99.2%); difference +0.8 points, 95% interval -2.9 to +4.8: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -3.5%; 95% interval: -4.2% to -2.7%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: -3.7% (-4.4% to -3.0%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- total time in ms: +1.7% (-1.3% to +5.2%), not proven
- time waiting for the model in ms: +1.9% (-1.5% to +5.7%), not proven
- time waiting for the first token in ms: -1.9% (-9.2% to +2.2%), not proven
- time of the model at work in ms: +2.9% (-0.7% to +7.3%), not proven
- rest of the time in ms: -0.3% (-4.1% to +3.1%), not proven
- requests: -1.4% (-6.5% to +1.4%), not proven
- reasoning calls: -2.0% (-10.3% to +3.9%), not proven
- tokens from the cache after the first request in percent: -0.2% (too few items), too few to tell
- facts kept in the answer in percent: 0.0% (0.0% to 0.0%), no change
- time to the first answer in ms: -1.1% (-6.9% to +4.5%), not proven
- steps: -1.4% (-6.5% to +1.4%), not proven
- output tokens: +3.4% (-0.8% to +7.9%), not proven
- thinking tokens: +3.6% (-3.7% to +11.9%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0005

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -2.7%).

**What this test could have seen on cost in dollars:** a real change of -2.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### esbuild vs no-indent

**Second question.**

**Thesis.** Work from code minified by esbuild costs less than work from code without indentation.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 127 of 130 (97.7%, interval 93.4% to 99.2%), against 127 of 130 (97.7%, interval 93.4% to 99.2%); difference 0.0 points, 95% interval -4.6 to +4.6: not asked
- nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%), against 128 of 130 (98.5%, interval 94.6% to 99.6%); difference 0.0 points, 95% interval -4.3 to +4.3: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -21.9%; 95% interval: -26.1% to -17.5%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: -24.0% (-28.1% to -20.6%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- total time in ms: +9.9% (+0.7% to +39.8%), not proven
- time waiting for the model in ms: +10.3% (+1.2% to +36.7%), not proven
- time waiting for the first token in ms: -0.8% (-10.1% to +53.8%), not proven
- time of the model at work in ms: +12.8% (+3.3% to +36.4%), not proven
- rest of the time in ms: -5.5% (-10.1% to -0.4%), not proven
- requests: +4.4% (-3.5% to +62.3%), not proven
- reasoning calls: +8.0% (-0.7% to +79.0%), not proven
- tokens from the cache after the first request in percent: -1.6% (too few items), too few to tell
- facts kept in the answer in percent: -0.8% (-1.6% to +0.2%), not proven
- time to the first answer in ms: +10.2% (+0.3% to +31.9%), not proven
- steps: +4.4% (-3.5% to +62.3%), not proven
- output tokens: +10.7% (+1.9% to +37.5%), not proven
- thinking tokens: +18.4% (+6.1% to +44.7%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0005

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -17.5%).

**What this test could have seen on cost in dollars:** a real change of -11.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| esbuild vs original | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| esbuild vs original | answer names the fact | 126 of 130 (96.9%, interval 92.4% to 98.8%) | 127 of 130 (97.7%, interval 93.4% to 99.2%) | +0.8 points, 95% interval -3.9 to +5.7 | 1 / 1 / 11 | 1.0000 | **not asked** |
| esbuild vs original | nothing false beside the answer | 127 of 130 (97.7%, interval 93.4% to 99.2%) | 128 of 130 (98.5%, interval 94.6% to 99.6%) | +0.8 points, 95% interval -3.4 to +5.2 | 2 / 1 / 10 | 1.0000 | **not asked** |
| no-indent vs original | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| no-indent vs original | answer names the fact | 126 of 130 (96.9%, interval 92.4% to 98.8%) | 127 of 130 (97.7%, interval 93.4% to 99.2%) | +0.8 points, 95% interval -3.1 to +4.8 | 1 / 1 / 11 | 1.0000 | **not asked** |
| no-indent vs original | nothing false beside the answer | 127 of 130 (97.7%, interval 93.4% to 99.2%) | 128 of 130 (98.5%, interval 94.6% to 99.6%) | +0.8 points, 95% interval -2.9 to +4.8 | 2 / 1 / 10 | 1.0000 | **not asked** |
| esbuild vs no-indent | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| esbuild vs no-indent | answer names the fact | 127 of 130 (97.7%, interval 93.4% to 99.2%) | 127 of 130 (97.7%, interval 93.4% to 99.2%) | 0.0 points, 95% interval -4.6 to +4.6 | 1 / 1 / 11 | 1.0000 | **not asked** |
| esbuild vs no-indent | nothing false beside the answer | 128 of 130 (98.5%, interval 94.6% to 99.6%) | 128 of 130 (98.5%, interval 94.6% to 99.6%) | 0.0 points, 95% interval -4.3 to +4.3 | 2 / 1 / 10 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| esbuild vs original | cost in dollars | 2.1267 | 1.5856 | -25.4% | -22.4% | -24.6% | -29.2% to -19.8% | 13 / 0 / 0 | 0.0002 | 0 | cheaper |
| esbuild vs original | total time in ms | 81,218 | 94,881 | +16.8% | +4.7% | +11.8% | +2.2% to +40.6% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| esbuild vs original | time waiting for the model in ms | 74,563 | 87,419 | +17.2% | +5.4% | +12.4% | +2.8% to +38.0% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| esbuild vs original | time waiting for the first token in ms | 13,762 | 14,188 | +3.1% | -8.9% | -2.8% | -13.1% to +47.0% | 10 / 2 / 1 | 0.0386 | 0 | not proven |
| esbuild vs original | time of the model at work in ms | 60,880 | 73,333 | +20.5% | +10.3% | +16.1% | +6.2% to +38.7% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| esbuild vs original | rest of the time in ms | 6,708 | 6,301 | -6.1% | -6.3% | -5.8% | -9.2% to +1.1% | 11 / 1 / 1 | 0.0063 | 0 | not proven |
| esbuild vs original | requests | 13.7 | 14.7 | +7.3% | 0.0% | +2.8% | -6.7% to +40.4% | 3 / 1 / 9 | 0.6250 | 0 | not proven |
| esbuild vs original | reasoning calls | 13.1 | 14.4 | +9.9% | 0.0% | +5.6% | -4.9% to +44.3% | 2 / 3 / 8 | 1.0000 | 0 | not proven |
| esbuild vs original | tokens from the cache in percent | 2.67 | 4.214 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| esbuild vs original | tokens from the cache after the first request in percent | 98.69 | 96.94 | -1.8% | -1.8% | -1.8% | too few items | 0 / 1 / 0 | 1.0000 | 12 | too few to tell |
| esbuild vs original | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild vs original | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| esbuild vs original | facts kept in the answer in percent | 100 | 99.23 | -0.8% | 0.0% | -0.8% | -1.6% to +0.2% | 0 / 1 / 12 | 1.0000 | 0 | not proven |
| esbuild vs original | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild vs original | time to the first answer in ms | 54,410 | 61,382 | +12.8% | +2.9% | +9.1% | -1.7% to +26.5% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| esbuild vs original | time in tools in ms | 38.377 | 680.972 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| esbuild vs original | steps | 13.7 | 14.7 | +7.3% | 0.0% | +2.8% | -6.7% to +40.4% | 3 / 1 / 9 | 0.6250 | 0 | not proven |
| esbuild vs original | tool calls | 0.7 | 1.7 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| esbuild vs original | commands that asked the internet | 0 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| esbuild vs original | fresh input tokens | 508,064 | 367,861 | -27.6% | -24.1% | -26.8% | -31.1% to -23.2% | 13 / 0 / 0 | 0.0002 | 0 | fewer fresh input tokens |
| esbuild vs original | cached input tokens | 23,781 | 41,220 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| esbuild vs original | output tokens | 9,210 | 11,014 | +19.6% | +7.3% | +14.4% | +4.4% to +40.7% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| esbuild vs original | thinking tokens | 4,438 | 5,787 | +30.4% | +15.8% | +22.5% | +8.5% to +55.0% | 2 / 10 / 1 | 0.0386 | 0 | not proven |
| no-indent vs original | cost in dollars | 2.1267 | 2.0491 | -3.6% | -3.4% | -3.5% | -4.2% to -2.7% | 13 / 0 / 0 | 0.0002 | 0 | cheaper |
| no-indent vs original | total time in ms | 81,218 | 82,430 | +1.5% | +1.9% | +1.7% | -1.3% to +5.2% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| no-indent vs original | time waiting for the model in ms | 74,563 | 75,772 | +1.6% | +2.2% | +1.9% | -1.5% to +5.7% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| no-indent vs original | time waiting for the first token in ms | 13,762 | 13,523 | -1.7% | +0.8% | -1.9% | -9.2% to +2.2% | 5 / 6 / 2 | 1.0000 | 0 | not proven |
| no-indent vs original | time of the model at work in ms | 60,880 | 62,327 | +2.4% | +0.7% | +2.9% | -0.7% to +7.3% | 4 / 6 / 3 | 0.7539 | 0 | not proven |
| no-indent vs original | rest of the time in ms | 6,708 | 6,707 | 0.0% | +0.7% | -0.3% | -4.1% to +3.1% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| no-indent vs original | requests | 13.7 | 13.5 | -1.5% | 0.0% | -1.4% | -6.5% to +1.4% | 2 / 1 / 10 | 1.0000 | 0 | not proven |
| no-indent vs original | reasoning calls | 13.1 | 12.9 | -1.5% | 0.0% | -2.0% | -10.3% to +3.9% | 3 / 2 / 8 | 1.0000 | 0 | not proven |
| no-indent vs original | tokens from the cache in percent | 2.67 | 1.905 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-indent vs original | tokens from the cache after the first request in percent | 98.69 | 98.5 | -0.2% | -0.2% | -0.2% | too few items | 0 / 0 / 1 | 1.0000 | 12 | too few to tell |
| no-indent vs original | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| no-indent vs original | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| no-indent vs original | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| no-indent vs original | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| no-indent vs original | time to the first answer in ms | 54,410 | 53,702 | -1.3% | +1.8% | -1.1% | -6.9% to +4.5% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| no-indent vs original | time in tools in ms | 38.377 | 48.0536 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-indent vs original | steps | 13.7 | 13.5 | -1.5% | 0.0% | -1.4% | -6.5% to +1.4% | 2 / 1 / 10 | 1.0000 | 0 | not proven |
| no-indent vs original | tool calls | 0.7 | 0.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-indent vs original | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| no-indent vs original | fresh input tokens | 508,064 | 488,199 | -3.9% | -3.4% | -3.7% | -4.4% to -3.0% | 13 / 0 / 0 | 0.0002 | 0 | fewer fresh input tokens |
| no-indent vs original | cached input tokens | 23,781 | 15,275 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-indent vs original | output tokens | 9,210 | 9,486 | +3.0% | +2.3% | +3.4% | -0.8% to +7.9% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| no-indent vs original | thinking tokens | 4,438 | 4,614 | +4.0% | +5.8% | +3.6% | -3.7% to +11.9% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| esbuild vs no-indent | cost in dollars | 2.0491 | 1.5856 | -22.6% | -20.2% | -21.9% | -26.1% to -17.5% | 13 / 0 / 0 | 0.0002 | 0 | cheaper |
| esbuild vs no-indent | total time in ms | 82,430 | 94,881 | +15.1% | +1.2% | +9.9% | +0.7% to +39.8% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| esbuild vs no-indent | time waiting for the model in ms | 75,772 | 87,419 | +15.4% | +1.6% | +10.3% | +1.2% to +36.7% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| esbuild vs no-indent | time waiting for the first token in ms | 13,523 | 14,188 | +4.9% | -5.8% | -0.8% | -10.1% to +53.8% | 10 / 2 / 1 | 0.0386 | 0 | not proven |
| esbuild vs no-indent | time of the model at work in ms | 62,327 | 73,333 | +17.7% | +4.7% | +12.8% | +3.3% to +36.4% | 3 / 8 / 2 | 0.2266 | 0 | not proven |
| esbuild vs no-indent | rest of the time in ms | 6,707 | 6,301 | -6.1% | -5.6% | -5.5% | -10.1% to -0.4% | 11 / 1 / 1 | 0.0063 | 0 | not proven |
| esbuild vs no-indent | requests | 13.5 | 14.7 | +8.9% | 0.0% | +4.4% | -3.5% to +62.3% | 2 / 1 / 10 | 1.0000 | 0 | not proven |
| esbuild vs no-indent | reasoning calls | 12.9 | 14.4 | +11.6% | 0.0% | +8.0% | -0.7% to +79.0% | 1 / 3 / 9 | 0.6250 | 0 | not proven |
| esbuild vs no-indent | tokens from the cache in percent | 1.905 | 4.214 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| esbuild vs no-indent | tokens from the cache after the first request in percent | 98.5 | 96.94 | -1.6% | -1.6% | -1.6% | too few items | 0 / 1 / 0 | 1.0000 | 12 | too few to tell |
| esbuild vs no-indent | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild vs no-indent | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| esbuild vs no-indent | facts kept in the answer in percent | 100 | 99.23 | -0.8% | 0.0% | -0.8% | -1.6% to +0.2% | 0 / 1 / 12 | 1.0000 | 0 | not proven |
| esbuild vs no-indent | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| esbuild vs no-indent | time to the first answer in ms | 53,702 | 61,382 | +14.3% | +0.1% | +10.2% | +0.3% to +31.9% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| esbuild vs no-indent | time in tools in ms | 48.0536 | 680.972 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| esbuild vs no-indent | steps | 13.5 | 14.7 | +8.9% | 0.0% | +4.4% | -3.5% to +62.3% | 2 / 1 / 10 | 1.0000 | 0 | not proven |
| esbuild vs no-indent | tool calls | 0.5 | 1.7 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| esbuild vs no-indent | commands that asked the internet | 0 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| esbuild vs no-indent | fresh input tokens | 488,199 | 367,861 | -24.6% | -21.9% | -24.0% | -28.1% to -20.6% | 13 / 0 / 0 | 0.0002 | 0 | fewer fresh input tokens |
| esbuild vs no-indent | cached input tokens | 15,275 | 41,220 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| esbuild vs no-indent | output tokens | 9,486 | 11,014 | +16.1% | +3.5% | +10.7% | +1.9% to +37.5% | 4 / 8 / 1 | 0.3877 | 0 | not proven |
| esbuild vs no-indent | thinking tokens | 4,614 | 5,787 | +25.4% | +13.2% | +18.4% | +6.1% to +44.7% | 4 / 9 / 0 | 0.2668 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: esbuild vs original

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-paste | cost in dollars | 13 | 13 | 2.1267 | 1.5856 | -25.4% | -24.6% | -29.2% to -19.8% | cheaper | not measured |
| esbuild-paste | total time in ms | 13 | 13 | 81,218 | 94,881 | +16.8% | +11.8% | +2.2% to +40.6% | not proven | not measured |
| esbuild-paste | time waiting for the model in ms | 13 | 13 | 74,563 | 87,419 | +17.2% | +12.4% | +2.8% to +38.0% | not proven | not measured |
| esbuild-paste | time waiting for the first token in ms | 13 | 13 | 13,762 | 14,188 | +3.1% | -2.8% | -13.1% to +47.0% | not proven | not measured |
| esbuild-paste | time of the model at work in ms | 13 | 13 | 60,880 | 73,333 | +20.5% | +16.1% | +6.2% to +38.7% | not proven | not measured |
| esbuild-paste | rest of the time in ms | 13 | 13 | 6,708 | 6,301 | -6.1% | -5.8% | -9.2% to +1.1% | not proven | not measured |
| esbuild-paste | requests | 13 | 13 | 13.7 | 14.7 | +7.3% | +2.8% | -6.7% to +40.4% | not proven | not measured |
| esbuild-paste | reasoning calls | 13 | 13 | 13.1 | 14.4 | +9.9% | +5.6% | -4.9% to +44.3% | not proven | not measured |
| esbuild-paste | tokens from the cache in percent | 13 | 13 | 2.67 | 4.214 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | tokens from the cache after the first request in percent | 1 | 1 | 98.69 | 96.94 | -1.8% | -1.8% | too few items | too few to tell | not measured |
| esbuild-paste | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-paste | facts kept in the answer in percent | 13 | 13 | 100 | 99.23 | -0.8% | -0.8% | -1.6% to +0.2% | not proven | not measured |
| esbuild-paste | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | time to the first answer in ms | 13 | 13 | 54,410 | 61,382 | +12.8% | +9.1% | -1.7% to +26.5% | not proven | not measured |
| esbuild-paste | time in tools in ms | 13 | 13 | 38.377 | 680.972 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | steps | 13 | 13 | 13.7 | 14.7 | +7.3% | +2.8% | -6.7% to +40.4% | not proven | not measured |
| esbuild-paste | tool calls | 13 | 13 | 0.7 | 1.7 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | commands that asked the internet | 13 | 13 | 0 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| esbuild-paste | fresh input tokens | 13 | 13 | 508,064 | 367,861 | -27.6% | -26.8% | -31.1% to -23.2% | fewer fresh input tokens | not measured |
| esbuild-paste | cached input tokens | 13 | 13 | 23,781 | 41,220 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | output tokens | 13 | 13 | 9,210 | 11,014 | +19.6% | +14.4% | +4.4% to +40.7% | not proven | not measured |
| esbuild-paste | thinking tokens | 13 | 13 | 4,438 | 5,787 | +30.4% | +22.5% | +8.5% to +55.0% | more thinking tokens | not measured |

## By group: no-indent vs original

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-paste | cost in dollars | 13 | 13 | 2.1267 | 2.0491 | -3.6% | -3.5% | -4.2% to -2.7% | cheaper | not measured |
| esbuild-paste | total time in ms | 13 | 13 | 81,218 | 82,430 | +1.5% | +1.7% | -1.3% to +5.2% | not proven | not measured |
| esbuild-paste | time waiting for the model in ms | 13 | 13 | 74,563 | 75,772 | +1.6% | +1.9% | -1.5% to +5.7% | not proven | not measured |
| esbuild-paste | time waiting for the first token in ms | 13 | 13 | 13,762 | 13,523 | -1.7% | -1.9% | -9.2% to +2.2% | not proven | not measured |
| esbuild-paste | time of the model at work in ms | 13 | 13 | 60,880 | 62,327 | +2.4% | +2.9% | -0.7% to +7.3% | not proven | not measured |
| esbuild-paste | rest of the time in ms | 13 | 13 | 6,708 | 6,707 | 0.0% | -0.3% | -4.1% to +3.1% | not proven | not measured |
| esbuild-paste | requests | 13 | 13 | 13.7 | 13.5 | -1.5% | -1.4% | -6.5% to +1.4% | not proven | not measured |
| esbuild-paste | reasoning calls | 13 | 13 | 13.1 | 12.9 | -1.5% | -2.0% | -10.3% to +3.9% | not proven | not measured |
| esbuild-paste | tokens from the cache in percent | 13 | 13 | 2.67 | 1.905 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | tokens from the cache after the first request in percent | 1 | 1 | 98.69 | 98.5 | -0.2% | -0.2% | too few items | too few to tell | not measured |
| esbuild-paste | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-paste | facts kept in the answer in percent | 13 | 13 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| esbuild-paste | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | time to the first answer in ms | 13 | 13 | 54,410 | 53,702 | -1.3% | -1.1% | -6.9% to +4.5% | not proven | not measured |
| esbuild-paste | time in tools in ms | 13 | 13 | 38.377 | 48.0536 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | steps | 13 | 13 | 13.7 | 13.5 | -1.5% | -1.4% | -6.5% to +1.4% | not proven | not measured |
| esbuild-paste | tool calls | 13 | 13 | 0.7 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | commands that asked the internet | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | fresh input tokens | 13 | 13 | 508,064 | 488,199 | -3.9% | -3.7% | -4.4% to -3.0% | fewer fresh input tokens | not measured |
| esbuild-paste | cached input tokens | 13 | 13 | 23,781 | 15,275 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| esbuild-paste | output tokens | 13 | 13 | 9,210 | 9,486 | +3.0% | +3.4% | -0.8% to +7.9% | not proven | not measured |
| esbuild-paste | thinking tokens | 13 | 13 | 4,438 | 4,614 | +4.0% | +3.6% | -3.7% to +11.9% | not proven | not measured |

## By group: esbuild vs no-indent

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| esbuild-paste | cost in dollars | 13 | 13 | 2.0491 | 1.5856 | -22.6% | -21.9% | -26.1% to -17.5% | cheaper | not measured |
| esbuild-paste | total time in ms | 13 | 13 | 82,430 | 94,881 | +15.1% | +9.9% | +0.7% to +39.8% | not proven | not measured |
| esbuild-paste | time waiting for the model in ms | 13 | 13 | 75,772 | 87,419 | +15.4% | +10.3% | +1.2% to +36.7% | not proven | not measured |
| esbuild-paste | time waiting for the first token in ms | 13 | 13 | 13,523 | 14,188 | +4.9% | -0.8% | -10.1% to +53.8% | not proven | not measured |
| esbuild-paste | time of the model at work in ms | 13 | 13 | 62,327 | 73,333 | +17.7% | +12.8% | +3.3% to +36.4% | not proven | not measured |
| esbuild-paste | rest of the time in ms | 13 | 13 | 6,707 | 6,301 | -6.1% | -5.5% | -10.1% to -0.4% | fewer rest of the time in ms | not measured |
| esbuild-paste | requests | 13 | 13 | 13.5 | 14.7 | +8.9% | +4.4% | -3.5% to +62.3% | not proven | not measured |
| esbuild-paste | reasoning calls | 13 | 13 | 12.9 | 14.4 | +11.6% | +8.0% | -0.7% to +79.0% | not proven | not measured |
| esbuild-paste | tokens from the cache in percent | 13 | 13 | 1.905 | 4.214 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| esbuild-paste | tokens from the cache after the first request in percent | 1 | 1 | 98.5 | 96.94 | -1.6% | -1.6% | too few items | too few to tell | not measured |
| esbuild-paste | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| esbuild-paste | facts kept in the answer in percent | 13 | 13 | 100 | 99.23 | -0.8% | -0.8% | -1.6% to +0.2% | not proven | not measured |
| esbuild-paste | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| esbuild-paste | time to the first answer in ms | 13 | 13 | 53,702 | 61,382 | +14.3% | +10.2% | +0.3% to +31.9% | not proven | not measured |
| esbuild-paste | time in tools in ms | 13 | 13 | 48.0536 | 680.972 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| esbuild-paste | steps | 13 | 13 | 13.5 | 14.7 | +8.9% | +4.4% | -3.5% to +62.3% | not proven | not measured |
| esbuild-paste | tool calls | 13 | 13 | 0.5 | 1.7 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| esbuild-paste | commands that asked the internet | 13 | 13 | 0 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| esbuild-paste | fresh input tokens | 13 | 13 | 488,199 | 367,861 | -24.6% | -24.0% | -28.1% to -20.6% | fewer fresh input tokens | not measured |
| esbuild-paste | cached input tokens | 13 | 13 | 15,275 | 41,220 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| esbuild-paste | output tokens | 13 | 13 | 9,486 | 11,014 | +16.1% | +10.7% | +1.9% to +37.5% | not proven | not measured |
| esbuild-paste | thinking tokens | 13 | 13 | 4,614 | 5,787 | +25.4% | +18.4% | +6.1% to +44.7% | not proven | not measured |

## Every item: cost in dollars

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0.245939 | 0.166657 | 0.23233 |
| `minify-paste-busboy` | 0.171179 | 0.140907 | 0.165309 |
| `minify-paste-commander` | 0.207382 | 0.131923 | 0.198723 |
| `minify-paste-ejs` | 0.127649 | 0.0989952 | 0.124016 |
| `minify-paste-express` | 0.157458 | 0.105177 | 0.150289 |
| `minify-paste-koa` | 0.158755 | 0.111554 | 0.150726 |
| `minify-paste-multer` | 0.135905 | 0.123416 | 0.134078 |
| `minify-paste-mustache` | 0.109114 | 0.0885312 | 0.107156 |
| `minify-paste-qs` | 0.176295 | 0.13756 | 0.171914 |
| `minify-paste-router` | 0.139851 | 0.112763 | 0.134816 |
| `minify-paste-semver` | 0.176215 | 0.127845 | 0.170791 |
| `minify-paste-session` | 0.118572 | 0.0970202 | 0.115677 |
| `minify-paste-ws` | 0.202368 | 0.1433 | 0.193307 |

## Every item: total time in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 4,677 | 4,730 | 4,939 |
| `minify-paste-busboy` | 6,389 | 8,662 | 6,715 |
| `minify-paste-commander` | 6,298 | 7,509 | 6,898 |
| `minify-paste-ejs` | 4,790 | 5,561 | 4,701 |
| `minify-paste-express` | 5,193 | 4,701 | 4,982 |
| `minify-paste-koa` | 8,136 | 7,789 | 7,738 |
| `minify-paste-multer` | 7,494 | 15,562 | 7,635 |
| `minify-paste-mustache` | 4,330 | 4,536 | 4,233 |
| `minify-paste-qs` | 5,826 | 6,535 | 6,460 |
| `minify-paste-router` | 10,408 | 11,900 | 9,940 |
| `minify-paste-semver` | 5,447 | 5,344 | 5,412 |
| `minify-paste-session` | 4,751 | 4,837 | 5,038 |
| `minify-paste-ws` | 7,478 | 7,216 | 7,740 |

## Every item: time waiting for the model in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 4,151 | 4,197 | 4,446 |
| `minify-paste-busboy` | 5,950 | 8,167 | 6,258 |
| `minify-paste-commander` | 5,804 | 7,049 | 6,404 |
| `minify-paste-ejs` | 4,283 | 5,079 | 4,200 |
| `minify-paste-express` | 4,612 | 4,166 | 4,372 |
| `minify-paste-koa` | 7,643 | 7,315 | 7,262 |
| `minify-paste-multer` | 7,010 | 14,049 | 7,164 |
| `minify-paste-mustache` | 3,866 | 4,075 | 3,766 |
| `minify-paste-qs` | 5,351 | 6,065 | 5,970 |
| `minify-paste-router` | 9,914 | 11,413 | 9,450 |
| `minify-paste-semver` | 4,885 | 4,838 | 4,814 |
| `minify-paste-session` | 4,170 | 4,320 | 4,506 |
| `minify-paste-ws` | 6,923 | 6,687 | 7,160 |

## Every item: time waiting for the first token in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 1,078 | 1,014 | 1,128 |
| `minify-paste-busboy` | 1,013 | 923.5 | 978.7 |
| `minify-paste-commander` | 1,039 | 937.5 | 1,048 |
| `minify-paste-ejs` | 1,001 | 953 | 1,012 |
| `minify-paste-express` | 1,126 | 895.6 | 1,034 |
| `minify-paste-koa` | 1,220 | 962.7 | 967.5 |
| `minify-paste-multer` | 1,079 | 2,775 | 1,194 |
| `minify-paste-mustache` | 952.7 | 896.4 | 846.6 |
| `minify-paste-qs` | 1,003 | 1,014 | 1,027 |
| `minify-paste-router` | 975 | 983 | 1,007 |
| `minify-paste-semver` | 1,037 | 851.5 | 1,004 |
| `minify-paste-session` | 1,195 | 1,045 | 1,204 |
| `minify-paste-ws` | 1,041 | 937.6 | 1,072 |

## Every item: time of the model at work in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 3,094 | 3,202 | 3,338 |
| `minify-paste-busboy` | 4,938 | 7,250 | 5,282 |
| `minify-paste-commander` | 4,768 | 6,110 | 5,365 |
| `minify-paste-ejs` | 3,286 | 4,129 | 3,186 |
| `minify-paste-express` | 3,504 | 3,289 | 3,357 |
| `minify-paste-koa` | 6,422 | 6,357 | 6,297 |
| `minify-paste-multer` | 5,926 | 11,264 | 5,966 |
| `minify-paste-mustache` | 2,921 | 3,186 | 2,926 |
| `minify-paste-qs` | 4,364 | 5,065 | 4,955 |
| `minify-paste-router` | 8,941 | 10,436 | 8,442 |
| `minify-paste-semver` | 3,846 | 3,997 | 3,816 |
| `minify-paste-session` | 2,979 | 3,286 | 3,305 |
| `minify-paste-ws` | 5,890 | 5,760 | 6,093 |

## Every item: rest of the time in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 512.429 | 466.857 | 473.714 |
| `minify-paste-busboy` | 421.857 | 496.571 | 432.571 |
| `minify-paste-commander` | 500 | 442 | 481.6 |
| `minify-paste-ejs` | 491 | 443.6 | 503 |
| `minify-paste-express` | 596.857 | 559.286 | 639.571 |
| `minify-paste-koa` | 481.857 | 460.429 | 461.429 |
| `minify-paste-multer` | 490.5 | 442 | 468.375 |
| `minify-paste-mustache` | 462.375 | 458.75 | 465.625 |
| `minify-paste-qs` | 472.857 | 467.857 | 498.143 |
| `minify-paste-router` | 505.429 | 485.714 | 494.286 |
| `minify-paste-semver` | 617.429 | 528.286 | 663.571 |
| `minify-paste-session` | 580.556 | 507.667 | 519.444 |
| `minify-paste-ws` | 574.625 | 542 | 605.625 |

## Every item: requests

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 1 | 1 | 1 |
| `minify-paste-busboy` | 1 | 1 | 1 |
| `minify-paste-commander` | 1 | 1 | 1 |
| `minify-paste-ejs` | 1 | 1 | 1 |
| `minify-paste-express` | 1.2 | 1 | 1.1 |
| `minify-paste-koa` | 1.2 | 1 | 1 |
| `minify-paste-multer` | 1.1 | 2.6 | 1.2 |
| `minify-paste-mustache` | 1 | 1 | 1 |
| `minify-paste-qs` | 1 | 1 | 1 |
| `minify-paste-router` | 1 | 1 | 1 |
| `minify-paste-semver` | 1 | 1 | 1 |
| `minify-paste-session` | 1.2 | 1.1 | 1.2 |
| `minify-paste-ws` | 1 | 1 | 1 |

## Every item: reasoning calls

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 1 | 1 | 1 |
| `minify-paste-busboy` | 0.9 | 1 | 0.9 |
| `minify-paste-commander` | 0.9 | 1 | 1 |
| `minify-paste-ejs` | 1 | 1 | 1 |
| `minify-paste-express` | 1.2 | 1 | 1.1 |
| `minify-paste-koa` | 1.2 | 1 | 1 |
| `minify-paste-multer` | 1 | 2.5 | 1.2 |
| `minify-paste-mustache` | 0.8 | 0.8 | 0.6 |
| `minify-paste-qs` | 1 | 1 | 1 |
| `minify-paste-router` | 1 | 1 | 1 |
| `minify-paste-semver` | 1 | 1 | 1 |
| `minify-paste-session` | 1.1 | 1.1 | 1.1 |
| `minify-paste-ws` | 1 | 1 | 1 |

## Every item: tokens from the cache in percent

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | 0 | 0 | 0 |
| `minify-paste-ejs` | 0 | 0 | 0 |
| `minify-paste-express` | 9.93438 | 0 | 4.95862 |
| `minify-paste-koa` | 9.90048 | 0 | 0 |
| `minify-paste-multer` | 4.94301 | 49.8624 | 9.87645 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 9.93402 | 4.92198 | 9.9283 |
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
| `minify-paste-session` | 98.6909 | 96.9355 | 98.4991 |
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
| `minify-paste-ejs` | 100 | 90 | 100 |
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
| `minify-paste-argparse` | 2,777 | 2,832 | 2,976 |
| `minify-paste-busboy` | 4,468 | 6,596 | 4,632 |
| `minify-paste-commander` | 3,607 | 4,551 | 4,145 |
| `minify-paste-ejs` | 3,316 | 3,818 | 3,173 |
| `minify-paste-express` | 3,386 | 2,988 | 2,984 |
| `minify-paste-koa` | 5,835 | 4,667 | 4,917 |
| `minify-paste-multer` | 5,187 | 8,555 | 4,792 |
| `minify-paste-mustache` | 2,639 | 2,683 | 2,318 |
| `minify-paste-qs` | 4,063 | 4,302 | 4,456 |
| `minify-paste-router` | 7,190 | 8,706 | 6,888 |
| `minify-paste-semver` | 3,683 | 3,788 | 3,871 |
| `minify-paste-session` | 3,581 | 3,484 | 3,646 |
| `minify-paste-ws` | 4,678 | 4,412 | 4,904 |

## Every item: time in tools in ms

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | 0 | 0 | 0 |
| `minify-paste-ejs` | 0 | 0 | 0 |
| `minify-paste-express` | 15 | 0 | 17.4286 |
| `minify-paste-koa` | 9.57143 | 0 | 0 |
| `minify-paste-multer` | 5.25 | 673.75 | 12.625 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 8.55556 | 7.22222 | 18 |
| `minify-paste-ws` | 0 | 0 | 0 |

## Every item: steps

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 1 | 1 | 1 |
| `minify-paste-busboy` | 1 | 1 | 1 |
| `minify-paste-commander` | 1 | 1 | 1 |
| `minify-paste-ejs` | 1 | 1 | 1 |
| `minify-paste-express` | 1.2 | 1 | 1.1 |
| `minify-paste-koa` | 1.2 | 1 | 1 |
| `minify-paste-multer` | 1.1 | 2.6 | 1.2 |
| `minify-paste-mustache` | 1 | 1 | 1 |
| `minify-paste-qs` | 1 | 1 | 1 |
| `minify-paste-router` | 1 | 1 | 1 |
| `minify-paste-semver` | 1 | 1 | 1 |
| `minify-paste-session` | 1.2 | 1.1 | 1.2 |
| `minify-paste-ws` | 1 | 1 | 1 |

## Every item: tool calls

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | 0 | 0 | 0 |
| `minify-paste-ejs` | 0 | 0 | 0 |
| `minify-paste-express` | 0.2 | 0 | 0.1 |
| `minify-paste-koa` | 0.2 | 0 | 0 |
| `minify-paste-multer` | 0.1 | 1.6 | 0.2 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 0.2 | 0.1 | 0.2 |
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
| `minify-paste-multer` | 0 | 0.8 | 0 |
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
| `minify-paste-express` | 37,902 | 25,135 | 36,289 |
| `minify-paste-koa` | 37,051 | 25,499 | 35,287 |
| `minify-paste-multer` | 31,573 | 25,195 | 30,902 |
| `minify-paste-mustache` | 26,173 | 20,947 | 25,658 |
| `minify-paste-qs` | 42,487 | 32,537 | 41,165 |
| `minify-paste-router` | 31,782 | 24,627 | 30,692 |
| `minify-paste-semver` | 42,566 | 30,429 | 41,217 |
| `minify-paste-session` | 28,336 | 22,985 | 27,493 |
| `minify-paste-ws` | 48,264 | 33,535 | 45,993 |

## Every item: cached input tokens

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 0 | 0 | 0 |
| `minify-paste-busboy` | 0 | 0 | 0 |
| `minify-paste-commander` | 0 | 0 | 0 |
| `minify-paste-ejs` | 0 | 0 | 0 |
| `minify-paste-express` | 7,577 | 0 | 3,631 |
| `minify-paste-koa` | 7,378 | 0 | 0 |
| `minify-paste-multer` | 3,157 | 38,920 | 6,154 |
| `minify-paste-mustache` | 0 | 0 | 0 |
| `minify-paste-qs` | 0 | 0 | 0 |
| `minify-paste-router` | 0 | 0 | 0 |
| `minify-paste-semver` | 0 | 0 | 0 |
| `minify-paste-session` | 5,669 | 2,300 | 5,490 |
| `minify-paste-ws` | 0 | 0 | 0 |

## Every item: output tokens

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 488.5 | 509.1 | 530 |
| `minify-paste-busboy` | 734.5 | 1,049 | 795.1 |
| `minify-paste-commander` | 738.8 | 922.5 | 845.3 |
| `minify-paste-ejs` | 482.6 | 580.4 | 468.1 |
| `minify-paste-express` | 509.8 | 464.1 | 477.3 |
| `minify-paste-koa` | 981.9 | 956.3 | 958.3 |
| `minify-paste-multer` | 930.2 | 1,875 | 985.9 |
| `minify-paste-mustache` | 442.7 | 474.8 | 452.9 |
| `minify-paste-qs` | 635.2 | 741.7 | 725.9 |
| `minify-paste-router` | 1,272 | 1,426 | 1,205 |
| `minify-paste-semver` | 595.4 | 613.2 | 592.6 |
| `minify-paste-session` | 466.6 | 485.5 | 516 |
| `minify-paste-ws` | 931.5 | 916.3 | 933.8 |

## Every item: thinking tokens

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 180.4 | 197.7 | 208.2 |
| `minify-paste-busboy` | 408.7 | 703.3 | 438.2 |
| `minify-paste-commander` | 287.8 | 433.8 | 383.3 |
| `minify-paste-ejs` | 247.8 | 308.8 | 221.7 |
| `minify-paste-express` | 219.7 | 204.6 | 191 |
| `minify-paste-koa` | 444.7 | 442 | 468.5 |
| `minify-paste-multer` | 436 | 1,014 | 488.8 |
| `minify-paste-mustache` | 176.8 | 180 | 156 |
| `minify-paste-qs` | 339.7 | 377.5 | 386.1 |
| `minify-paste-router` | 775.1 | 928.6 | 724.4 |
| `minify-paste-semver` | 301 | 348.5 | 324 |
| `minify-paste-session` | 155.2 | 201.1 | 164.2 |
| `minify-paste-ws` | 465.1 | 447.1 | 459.2 |

## Every item: right answer

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-busboy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-commander` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-ejs` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-express` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-koa` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-multer` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-mustache` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-qs` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-router` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-semver` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-session` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-ws` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: answer names the fact

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-busboy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-commander` | 10 of 10 | 10 of 10 | 9 of 10 |
| `minify-paste-ejs` | 10 of 10 | 9 of 10 | 10 of 10 |
| `minify-paste-express` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-koa` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-multer` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-mustache` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-qs` | 6 of 10 | 8 of 10 | 8 of 10 |
| `minify-paste-router` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-semver` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-session` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-ws` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: nothing false beside the answer

| Item | original | esbuild | no-indent |
|---|---|---|---|
| `minify-paste-argparse` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-busboy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-commander` | 9 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-ejs` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-express` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-koa` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-multer` | 10 of 10 | 10 of 10 | 9 of 10 |
| `minify-paste-mustache` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-qs` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-router` | 9 of 10 | 8 of 10 | 10 of 10 |
| `minify-paste-semver` | 10 of 10 | 10 of 10 | 10 of 10 |
| `minify-paste-session` | 9 of 10 | 10 of 10 | 9 of 10 |
| `minify-paste-ws` | 10 of 10 | 10 of 10 | 10 of 10 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
