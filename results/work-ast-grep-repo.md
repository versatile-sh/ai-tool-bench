# Working with the ast-grep outline in a repository

**The idea.** Tell the agent to look at the outline of a big file before it opens it, in the words of the guide of ast-grep, and ask a question whose answer is somewhere in that file.

**Question.** When an agent looks at the outline of a big file before it opens it, does finding something get cheaper, and is the answer still right?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 questions about code, each in five wordings |
| **Runs** | 10 per job and side, 390 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | One value in the code was changed for this test, so an answer from memory is wrong. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the changed value, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen projects in Python, Go, JavaScript and Rust, one question in each, with one agent, one model and one effort. Every question is about one place in a big file. A job that changes code, or a question about a whole project, can end differently. The agent decides by itself how often it follows the instruction. The agent alone already searches with its own tools and may never open a whole file. Version tested: ast-grep 0.51.4. The computer was busy at times: all times of 2 of 130 rounds are left out on every side, because a session waited for a processor for more than 2% of its time. Everything else of these rounds counts. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| agent-alone (the reference) | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 127 of 130 (97.7%, interval 93.4% to 99.2%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | 1.3191 | the reference | 117,392 | the reference | 107,780 | the reference | 40,301 | the reference | 67,554 | the reference | 6,807 | the reference | 43 | the reference | 19.6 | the reference | 65.52 | the reference | 90.71 | the reference | 0 | the reference | 100 | the reference | 100 | the reference | 0 | the reference | 112,434 | the reference | 2,730 | the reference | 43 | the reference | 30.3 | the reference | 0 | the reference | 286,046 | the reference | 572,842 | the reference | 11,780 | the reference | 2,994 | the reference |
| ast-grep-outline | right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%); answer names the fact: 129 of 130 (99.2%, interval 95.8% to 99.9%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | 1.3239 | +0.3% (-1.3% to +1.9%) | 118,253 | +0.6% (-3.2% to +4.2%) | 108,185 | +0.2% (-4.0% to +3.9%) | 41,280 | +2.2% (-2.6% to +6.1%) | 67,042 | -0.7% (-6.2% to +5.9%) | 6,614 | -2.5% (-5.9% to +2.7%) | 43.9 | +1.9% (-1.2% to +4.0%) | 22.2 | +12.0% (+3.3% to +23.6%) | 66.08 | +0.8% (-0.5% to +2.0%) | 91.38 | +0.7% (-0.2% to +1.5%) | 0 | none in most jobs | 100 | 0.0% (0.0% to 0.0%) | 100 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 113,261 | +0.5% (-3.4% to +7.1%) | 3,317 | +35.3% (+4.9% to +69.8%) | 43.9 | +1.9% (-1.2% to +4.0%) | 31.9 | +4.4% (-0.2% to +10.9%) | 0 | none in most jobs | 286,479 | +0.1% (-1.3% to +1.7%) | 597,932 | +3.8% (-0.7% to +7.4%) | 11,833 | +0.3% (-5.1% to +5.0%) | 2,911 | -2.8% (-10.6% to +6.1%) |
| grep-definitions | right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%); answer names the fact: 129 of 130 (99.2%, interval 95.8% to 99.9%); nothing false beside the answer: 126 of 130 (96.9%, interval 92.4% to 98.8%) | 1.3008 | -1.3% (-3.9% to +0.3%) | 116,126 | -0.9% (-4.1% to +6.2%) | 107,298 | -0.2% (-3.8% to +7.8%) | 41,733 | +3.4% (-1.2% to +9.6%) | 65,687 | -2.1% (-7.1% to +6.2%) | 6,573 | -3.1% (-8.1% to -0.4%) | 44.4 | +3.3% (-0.4% to +8.8%) | 21.9 | +11.9% (+2.2% to +22.2%) | 66.99 | +2.2% (+0.3% to +4.5%) | 92.11 | +1.5% (+0.7% to +2.2%) | 0 | none in most jobs | 100 | 0.0% (0.0% to 0.0%) | 100 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 114,106 | +1.5% (-1.9% to +7.3%) | 2,133 | -13.8% (-25.1% to +0.6%) | 44.4 | +3.3% (-0.4% to +8.8%) | 32.8 | +7.9% (+1.2% to +19.6%) | 0 | none in most jobs | 281,203 | -1.7% (-4.5% to 0.0%) | 598,986 | +4.8% (-1.1% to +13.6%) | 11,630 | -0.7% (-5.8% to +7.5%) | 2,894 | -1.2% (-11.4% to +19.2%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, agent-alone. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### ast-grep-outline vs agent-alone

**Main question**, named before the recording.

**Thesis.** A question about a big file costs less when the agent has the outline of ast-grep.

**Verdict: saving not proven.**

**Use of the tool.** 21 of 130 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: ast-grep ran in 21 sessions, and in 21 of them for more than its help or its version.

**Quality first**

- right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference -0.8 points, 95% interval -4.2 to +2.1: held on these jobs; the largest loss in one project: jinja, 10 of 10 right with agent-alone and 9 of 10 with ast-grep-outline
- answer names the fact: 129 of 130 (99.2%, interval 95.8% to 99.9%), against 127 of 130 (97.7%, interval 93.4% to 99.2%); difference +1.5 points, 95% interval -2.2 to +5.9: not asked
- nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%), against 128 of 130 (98.5%, interval 94.6% to 99.6%); difference 0.0 points, 95% interval -4.1 to +4.1: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically +0.3%; 95% interval: -1.3% to +1.9%

**Evidence against it, or that weakens it**

- better in 5 items, worse in 6, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 1.0000
- time waiting for the model in ms: +0.2% (-4.0% to +3.9%), not proven
- requests: +1.9% (-1.2% to +4.0%), not proven
- time in tools in ms: +35.3% (+4.9% to +69.8%), not proven
- tool calls: +4.4% (-0.2% to +10.9%), not proven
- fresh input tokens: +0.1% (-1.3% to +1.7%), not proven
- cached input tokens: +3.8% (-0.7% to +7.4%), not proven
- output tokens: +0.3% (-5.1% to +5.0%), not proven
- thinking tokens: -2.8% (-10.6% to +6.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.7041 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -4.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### grep-definitions vs agent-alone

**Second question.**

**Thesis.** A question about a big file costs less when the agent has a list of definitions from grep.

**Verdict: saving not proven.**

**Quality first**

- right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference -0.8 points, 95% interval -4.2 to +2.1: held on these jobs; the largest loss in one project: rich, 10 of 10 right with agent-alone and 9 of 10 with grep-definitions
- answer names the fact: 129 of 130 (99.2%, interval 95.8% to 99.9%), against 127 of 130 (97.7%, interval 93.4% to 99.2%); difference +1.5 points, 95% interval -1.4 to +5.4: not asked
- nothing false beside the answer: 126 of 130 (96.9%, interval 92.4% to 98.8%), against 128 of 130 (98.5%, interval 94.6% to 99.6%); difference -1.5 points, 95% interval -5.9 to +2.6: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -1.3%; 95% interval: -3.9% to +0.3%
- better in 6 items, worse in 3, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.5078

**Evidence against it, or that weakens it**

- 4 of 13 items changed by less than that; the median change is -0.6%
- time waiting for the model in ms: -0.2% (-3.8% to +7.8%), not proven
- requests: +3.3% (-0.4% to +8.8%), not proven
- time in tools in ms: -13.8% (-25.1% to +0.6%), not proven
- tool calls: +7.9% (+1.2% to +19.6%), not proven
- fresh input tokens: -1.7% (-4.5% to 0.0%), not proven
- cached input tokens: +4.8% (-1.1% to +13.6%), not proven
- output tokens: -0.7% (-5.8% to +7.5%), not proven
- thinking tokens: -1.2% (-11.4% to +19.2%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.1758 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.5781

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -4.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### ast-grep-outline vs grep-definitions

**Second question.**

**Thesis.** The outline of ast-grep costs less than a list of definitions from grep.

**Verdict: saving not proven.**

**Use of the tool.** 21 of 130 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls: ast-grep ran in 21 sessions, and in 21 of them for more than its help or its version.

**Quality first**

- right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%), against 129 of 130 (99.2%, interval 95.8% to 99.9%); difference 0.0 points, 95% interval -3.5 to +3.5: held on these jobs; the largest loss in one project: jinja, 10 of 10 right with grep-definitions and 9 of 10 with ast-grep-outline
- answer names the fact: 129 of 130 (99.2%, interval 95.8% to 99.9%), against 129 of 130 (99.2%, interval 95.8% to 99.9%); difference 0.0 points, 95% interval -3.5 to +3.5: not asked
- nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%), against 126 of 130 (96.9%, interval 92.4% to 98.8%); difference +1.5 points, 95% interval -2.8 to +6.3: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically +1.6%; 95% interval: -0.4% to +5.4%

**Evidence against it, or that weakens it**

- better in 2 items, worse in 6, equal in 5 (a change of less than 1% counts as equal); a fair coin would split 8 items at least this unevenly with probability 0.2891
- 5 of 13 items changed by less than that; the median change is +0.5%
- time waiting for the model in ms: +0.4% (-3.7% to +7.9%), not proven
- requests: -1.4% (-7.3% to +2.8%), not proven
- time in tools in ms: +55.9% (+24.8% to +104.0%), not proven
- tool calls: -3.2% (-15.1% to +3.1%), not proven
- fresh input tokens: +1.8% (0.0% to +5.0%), not proven
- cached input tokens: -0.9% (-10.2% to +6.4%), not proven
- output tokens: +1.0% (-3.6% to +9.6%), not proven
- thinking tokens: -1.7% (-12.2% to +10.8%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.1912 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.5781

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -8.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| ast-grep-outline vs agent-alone | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 129 of 130 (99.2%, interval 95.8% to 99.9%) | -0.8 points, 95% interval -4.2 to +2.1 | 0 / 1 / 12 | 1.0000 | **held on these jobs** |
| ast-grep-outline vs agent-alone | answer names the fact | 127 of 130 (97.7%, interval 93.4% to 99.2%) | 129 of 130 (99.2%, interval 95.8% to 99.9%) | +1.5 points, 95% interval -2.2 to +5.9 | 3 / 1 / 9 | 0.6250 | **not asked** |
| ast-grep-outline vs agent-alone | nothing false beside the answer | 128 of 130 (98.5%, interval 94.6% to 99.6%) | 128 of 130 (98.5%, interval 94.6% to 99.6%) | 0.0 points, 95% interval -4.1 to +4.1 | 2 / 2 / 9 | 1.0000 | **not asked** |
| grep-definitions vs agent-alone | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 129 of 130 (99.2%, interval 95.8% to 99.9%) | -0.8 points, 95% interval -4.2 to +2.1 | 0 / 1 / 12 | 1.0000 | **held on these jobs** |
| grep-definitions vs agent-alone | answer names the fact | 127 of 130 (97.7%, interval 93.4% to 99.2%) | 129 of 130 (99.2%, interval 95.8% to 99.9%) | +1.5 points, 95% interval -1.4 to +5.4 | 2 / 0 / 11 | 0.5000 | **not asked** |
| grep-definitions vs agent-alone | nothing false beside the answer | 128 of 130 (98.5%, interval 94.6% to 99.6%) | 126 of 130 (96.9%, interval 92.4% to 98.8%) | -1.5 points, 95% interval -5.9 to +2.6 | 1 / 2 / 10 | 0.6250 | **not asked** |
| ast-grep-outline vs grep-definitions | right answer | 129 of 130 (99.2%, interval 95.8% to 99.9%) | 129 of 130 (99.2%, interval 95.8% to 99.9%) | 0.0 points, 95% interval -3.5 to +3.5 | 1 / 1 / 11 | 1.0000 | **held on these jobs** |
| ast-grep-outline vs grep-definitions | answer names the fact | 129 of 130 (99.2%, interval 95.8% to 99.9%) | 129 of 130 (99.2%, interval 95.8% to 99.9%) | 0.0 points, 95% interval -3.5 to +3.5 | 1 / 1 / 11 | 1.0000 | **not asked** |
| ast-grep-outline vs grep-definitions | nothing false beside the answer | 126 of 130 (96.9%, interval 92.4% to 98.8%) | 128 of 130 (98.5%, interval 94.6% to 99.6%) | +1.5 points, 95% interval -2.8 to +6.3 | 3 / 1 / 9 | 0.6875 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| ast-grep-outline vs agent-alone | cost in dollars | 1.3191 | 1.3239 | +0.4% | +0.9% | +0.3% | -1.3% to +1.9% | 5 / 6 / 2 | 1.0000 | 0 | not proven |
| ast-grep-outline vs agent-alone | total time in ms | 117,392 | 118,253 | +0.7% | +1.4% | +0.6% | -3.2% to +4.2% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| ast-grep-outline vs agent-alone | time waiting for the model in ms | 107,780 | 108,185 | +0.4% | +2.0% | +0.2% | -4.0% to +3.9% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| ast-grep-outline vs agent-alone | time waiting for the first token in ms | 40,301 | 41,280 | +2.4% | +3.2% | +2.2% | -2.6% to +6.1% | 4 / 8 / 1 | 0.3877 | 0 | not asked |
| ast-grep-outline vs agent-alone | time of the model at work in ms | 67,554 | 67,042 | -0.8% | -3.0% | -0.7% | -6.2% to +5.9% | 7 / 5 / 1 | 0.7744 | 0 | not asked |
| ast-grep-outline vs agent-alone | rest of the time in ms | 6,807 | 6,614 | -2.8% | -4.6% | -2.5% | -5.9% to +2.7% | 9 / 4 / 0 | 0.2668 | 0 | not asked |
| ast-grep-outline vs agent-alone | requests | 43 | 43.9 | +2.1% | +2.9% | +1.9% | -1.2% to +4.0% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| ast-grep-outline vs agent-alone | reasoning calls | 19.6 | 22.2 | +13.3% | +13.3% | +12.0% | +3.3% to +23.6% | 2 / 8 / 3 | 0.1094 | 0 | not asked |
| ast-grep-outline vs agent-alone | tokens from the cache in percent | 65.52 | 66.08 | +0.9% | +1.0% | +0.8% | -0.5% to +2.0% | 6 / 3 / 4 | 0.5078 | 0 | not asked |
| ast-grep-outline vs agent-alone | tokens from the cache after the first request in percent | 90.71 | 91.38 | +0.7% | +0.6% | +0.7% | -0.2% to +1.5% | 4 / 1 / 8 | 0.3750 | 0 | not asked |
| ast-grep-outline vs agent-alone | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| ast-grep-outline vs agent-alone | facts kept in what the agent read in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| ast-grep-outline vs agent-alone | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| ast-grep-outline vs agent-alone | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| ast-grep-outline vs agent-alone | time to the first answer in ms | 112,434 | 113,261 | +0.7% | -2.0% | +0.5% | -3.4% to +7.1% | 7 / 5 / 1 | 0.7744 | 0 | not asked |
| ast-grep-outline vs agent-alone | time in tools in ms | 2,730 | 3,317 | +21.5% | +43.5% | +35.3% | +4.9% to +69.8% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| ast-grep-outline vs agent-alone | steps | 43 | 43.9 | +2.1% | +2.9% | +1.9% | -1.2% to +4.0% | 3 / 9 / 1 | 0.1460 | 0 | not asked |
| ast-grep-outline vs agent-alone | tool calls | 30.3 | 31.9 | +5.3% | +4.3% | +4.4% | -0.2% to +10.9% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| ast-grep-outline vs agent-alone | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| ast-grep-outline vs agent-alone | fresh input tokens | 286,046 | 286,479 | +0.2% | 0.0% | +0.1% | -1.3% to +1.7% | 5 / 5 / 3 | 1.0000 | 0 | not proven |
| ast-grep-outline vs agent-alone | cached input tokens | 572,842 | 597,932 | +4.4% | +5.4% | +3.8% | -0.7% to +7.4% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| ast-grep-outline vs agent-alone | output tokens | 11,780 | 11,833 | +0.4% | +1.4% | +0.3% | -5.1% to +5.0% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| ast-grep-outline vs agent-alone | thinking tokens | 2,994 | 2,911 | -2.7% | -3.3% | -2.8% | -10.6% to +6.1% | 7 / 5 / 1 | 0.7744 | 0 | not proven |
| grep-definitions vs agent-alone | cost in dollars | 1.3191 | 1.3008 | -1.4% | -0.6% | -1.3% | -3.9% to +0.3% | 6 / 3 / 4 | 0.5078 | 0 | not proven |
| grep-definitions vs agent-alone | total time in ms | 117,392 | 116,126 | -1.1% | -1.2% | -0.9% | -4.1% to +6.2% | 8 / 3 / 2 | 0.2266 | 0 | not asked |
| grep-definitions vs agent-alone | time waiting for the model in ms | 107,780 | 107,298 | -0.4% | -1.4% | -0.2% | -3.8% to +7.8% | 7 / 3 / 3 | 0.3438 | 0 | not proven |
| grep-definitions vs agent-alone | time waiting for the first token in ms | 40,301 | 41,733 | +3.6% | +2.2% | +3.4% | -1.2% to +9.6% | 4 / 7 / 2 | 0.5488 | 0 | not asked |
| grep-definitions vs agent-alone | time of the model at work in ms | 67,554 | 65,687 | -2.8% | -6.4% | -2.1% | -7.1% to +6.2% | 8 / 4 / 1 | 0.3877 | 0 | not asked |
| grep-definitions vs agent-alone | rest of the time in ms | 6,807 | 6,573 | -3.4% | -1.6% | -3.1% | -8.1% to -0.4% | 7 / 3 / 3 | 0.3438 | 0 | not asked |
| grep-definitions vs agent-alone | requests | 43 | 44.4 | +3.3% | 0.0% | +3.3% | -0.4% to +8.8% | 5 / 6 / 2 | 1.0000 | 0 | not proven |
| grep-definitions vs agent-alone | reasoning calls | 19.6 | 21.9 | +11.7% | +11.1% | +11.9% | +2.2% to +22.2% | 3 / 9 / 1 | 0.1460 | 0 | not asked |
| grep-definitions vs agent-alone | tokens from the cache in percent | 65.52 | 66.99 | +2.2% | +0.6% | +2.2% | +0.3% to +4.5% | 6 / 2 / 5 | 0.2891 | 0 | not asked |
| grep-definitions vs agent-alone | tokens from the cache after the first request in percent | 90.71 | 92.11 | +1.5% | +1.9% | +1.5% | +0.7% to +2.2% | 9 / 1 / 3 | 0.0215 | 0 | not asked |
| grep-definitions vs agent-alone | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| grep-definitions vs agent-alone | facts kept in what the agent read in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| grep-definitions vs agent-alone | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| grep-definitions vs agent-alone | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| grep-definitions vs agent-alone | time to the first answer in ms | 112,434 | 114,106 | +1.5% | -0.2% | +1.5% | -1.9% to +7.3% | 6 / 5 / 2 | 1.0000 | 0 | not asked |
| grep-definitions vs agent-alone | time in tools in ms | 2,730 | 2,133 | -21.9% | -14.8% | -13.8% | -25.1% to +0.6% | 10 / 3 / 0 | 0.0923 | 0 | not proven |
| grep-definitions vs agent-alone | steps | 43 | 44.4 | +3.3% | 0.0% | +3.3% | -0.4% to +8.8% | 5 / 6 / 2 | 1.0000 | 0 | not asked |
| grep-definitions vs agent-alone | tool calls | 30.3 | 32.8 | +8.3% | +5.3% | +7.9% | +1.2% to +19.6% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| grep-definitions vs agent-alone | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| grep-definitions vs agent-alone | fresh input tokens | 286,046 | 281,203 | -1.7% | -0.4% | -1.7% | -4.5% to 0.0% | 5 / 2 / 6 | 0.4531 | 0 | not proven |
| grep-definitions vs agent-alone | cached input tokens | 572,842 | 598,986 | +4.6% | +1.1% | +4.8% | -1.1% to +13.6% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| grep-definitions vs agent-alone | output tokens | 11,780 | 11,630 | -1.3% | -2.0% | -0.7% | -5.8% to +7.5% | 8 / 4 / 1 | 0.3877 | 0 | not proven |
| grep-definitions vs agent-alone | thinking tokens | 2,994 | 2,894 | -3.3% | -5.4% | -1.2% | -11.4% to +19.2% | 8 / 5 / 0 | 0.5811 | 0 | not proven |
| ast-grep-outline vs grep-definitions | cost in dollars | 1.3008 | 1.3239 | +1.8% | +0.5% | +1.6% | -0.4% to +5.4% | 2 / 6 / 5 | 0.2891 | 0 | not proven |
| ast-grep-outline vs grep-definitions | total time in ms | 116,126 | 118,253 | +1.8% | -0.7% | +1.5% | -2.6% to +8.7% | 6 / 4 / 3 | 0.7539 | 0 | not asked |
| ast-grep-outline vs grep-definitions | time waiting for the model in ms | 107,298 | 108,185 | +0.8% | -2.6% | +0.4% | -3.7% to +7.9% | 8 / 4 / 1 | 0.3877 | 0 | not proven |
| ast-grep-outline vs grep-definitions | time waiting for the first token in ms | 41,733 | 41,280 | -1.1% | +3.5% | -1.1% | -11.6% to +5.2% | 4 / 8 / 1 | 0.3877 | 0 | not asked |
| ast-grep-outline vs grep-definitions | time of the model at work in ms | 65,687 | 67,042 | +2.1% | +1.2% | +1.5% | -4.1% to +8.6% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| ast-grep-outline vs grep-definitions | rest of the time in ms | 6,573 | 6,614 | +0.6% | -0.1% | +0.6% | -3.1% to +4.6% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| ast-grep-outline vs grep-definitions | requests | 44.4 | 43.9 | -1.1% | 0.0% | -1.4% | -7.3% to +2.8% | 5 / 5 / 3 | 1.0000 | 0 | not proven |
| ast-grep-outline vs grep-definitions | reasoning calls | 21.9 | 22.2 | +1.4% | -5.0% | +0.1% | -13.3% to +12.8% | 7 / 6 / 0 | 1.0000 | 0 | not asked |
| ast-grep-outline vs grep-definitions | tokens from the cache in percent | 66.99 | 66.08 | -1.4% | -0.6% | -1.4% | -3.7% to +0.4% | 4 / 6 / 3 | 0.7539 | 0 | not asked |
| ast-grep-outline vs grep-definitions | tokens from the cache after the first request in percent | 92.11 | 91.38 | -0.8% | -0.4% | -0.8% | -1.7% to -0.3% | 0 / 4 / 9 | 0.1250 | 0 | not asked |
| ast-grep-outline vs grep-definitions | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| ast-grep-outline vs grep-definitions | facts kept in what the agent read in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| ast-grep-outline vs grep-definitions | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| ast-grep-outline vs grep-definitions | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| ast-grep-outline vs grep-definitions | time to the first answer in ms | 114,106 | 113,261 | -0.7% | -2.0% | -1.0% | -4.6% to +4.8% | 8 / 3 / 2 | 0.2266 | 0 | not asked |
| ast-grep-outline vs grep-definitions | time in tools in ms | 2,133 | 3,317 | +55.5% | +60.6% | +55.9% | +24.8% to +104.0% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| ast-grep-outline vs grep-definitions | steps | 44.4 | 43.9 | -1.1% | 0.0% | -1.4% | -7.3% to +2.8% | 5 / 5 / 3 | 1.0000 | 0 | not asked |
| ast-grep-outline vs grep-definitions | tool calls | 32.8 | 31.9 | -2.7% | 0.0% | -3.2% | -15.1% to +3.1% | 5 / 5 / 3 | 1.0000 | 0 | not proven |
| ast-grep-outline vs grep-definitions | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| ast-grep-outline vs grep-definitions | fresh input tokens | 281,203 | 286,479 | +1.9% | +1.4% | +1.8% | 0.0% to +5.0% | 1 / 7 / 5 | 0.0703 | 0 | not proven |
| ast-grep-outline vs grep-definitions | cached input tokens | 598,986 | 597,932 | -0.2% | +0.3% | -0.9% | -10.2% to +6.4% | 5 / 6 / 2 | 1.0000 | 0 | not proven |
| ast-grep-outline vs grep-definitions | output tokens | 11,630 | 11,833 | +1.7% | -1.4% | +1.0% | -3.6% to +9.6% | 8 / 4 / 1 | 0.3877 | 0 | not proven |
| ast-grep-outline vs grep-definitions | thinking tokens | 2,894 | 2,911 | +0.6% | -4.7% | -1.7% | -12.2% to +10.8% | 7 / 6 / 0 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: ast-grep-outline vs agent-alone

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| ast-grep-repo | cost in dollars | 13 | 13 | 1.3191 | 1.3239 | +0.4% | +0.3% | -1.3% to +1.9% | not proven | not measured |
| ast-grep-repo | total time in ms | 13 | 13 | 117,392 | 118,253 | +0.7% | +0.6% | -3.2% to +4.2% | not asked | not measured |
| ast-grep-repo | time waiting for the model in ms | 13 | 13 | 107,780 | 108,185 | +0.4% | +0.2% | -4.0% to +3.9% | not proven | not measured |
| ast-grep-repo | time waiting for the first token in ms | 13 | 13 | 40,301 | 41,280 | +2.4% | +2.2% | -2.6% to +6.1% | not asked | not measured |
| ast-grep-repo | time of the model at work in ms | 13 | 13 | 67,554 | 67,042 | -0.8% | -0.7% | -6.2% to +5.9% | not asked | not measured |
| ast-grep-repo | rest of the time in ms | 13 | 13 | 6,807 | 6,614 | -2.8% | -2.5% | -5.9% to +2.7% | not asked | not measured |
| ast-grep-repo | requests | 13 | 13 | 43 | 43.9 | +2.1% | +1.9% | -1.2% to +4.0% | not proven | not measured |
| ast-grep-repo | reasoning calls | 13 | 13 | 19.6 | 22.2 | +13.3% | +12.0% | +3.3% to +23.6% | not asked | not measured |
| ast-grep-repo | tokens from the cache in percent | 13 | 13 | 65.52 | 66.08 | +0.9% | +0.8% | -0.5% to +2.0% | not asked | not measured |
| ast-grep-repo | tokens from the cache after the first request in percent | 13 | 13 | 90.71 | 91.38 | +0.7% | +0.7% | -0.2% to +1.5% | not asked | not measured |
| ast-grep-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| ast-grep-repo | facts kept in what the agent read in percent | 13 | 13 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| ast-grep-repo | facts kept in the answer in percent | 13 | 13 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| ast-grep-repo | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| ast-grep-repo | time to the first answer in ms | 13 | 13 | 112,434 | 113,261 | +0.7% | +0.5% | -3.4% to +7.1% | not asked | not measured |
| ast-grep-repo | time in tools in ms | 13 | 13 | 2,730 | 3,317 | +21.5% | +35.3% | +4.9% to +69.8% | not proven | not measured |
| ast-grep-repo | steps | 13 | 13 | 43 | 43.9 | +2.1% | +1.9% | -1.2% to +4.0% | not asked | not measured |
| ast-grep-repo | tool calls | 13 | 13 | 30.3 | 31.9 | +5.3% | +4.4% | -0.2% to +10.9% | not proven | not measured |
| ast-grep-repo | commands that asked the internet | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| ast-grep-repo | fresh input tokens | 13 | 13 | 286,046 | 286,479 | +0.2% | +0.1% | -1.3% to +1.7% | not proven | not measured |
| ast-grep-repo | cached input tokens | 13 | 13 | 572,842 | 597,932 | +4.4% | +3.8% | -0.7% to +7.4% | not proven | not measured |
| ast-grep-repo | output tokens | 13 | 13 | 11,780 | 11,833 | +0.4% | +0.3% | -5.1% to +5.0% | not proven | not measured |
| ast-grep-repo | thinking tokens | 13 | 13 | 2,994 | 2,911 | -2.7% | -2.8% | -10.6% to +6.1% | not proven | not measured |

## By group: grep-definitions vs agent-alone

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| ast-grep-repo | cost in dollars | 13 | 13 | 1.3191 | 1.3008 | -1.4% | -1.3% | -3.9% to +0.3% | not proven | not measured |
| ast-grep-repo | total time in ms | 13 | 13 | 117,392 | 116,126 | -1.1% | -0.9% | -4.1% to +6.2% | not asked | not measured |
| ast-grep-repo | time waiting for the model in ms | 13 | 13 | 107,780 | 107,298 | -0.4% | -0.2% | -3.8% to +7.8% | not proven | not measured |
| ast-grep-repo | time waiting for the first token in ms | 13 | 13 | 40,301 | 41,733 | +3.6% | +3.4% | -1.2% to +9.6% | not asked | not measured |
| ast-grep-repo | time of the model at work in ms | 13 | 13 | 67,554 | 65,687 | -2.8% | -2.1% | -7.1% to +6.2% | not asked | not measured |
| ast-grep-repo | rest of the time in ms | 13 | 13 | 6,807 | 6,573 | -3.4% | -3.1% | -8.1% to -0.4% | not asked | not measured |
| ast-grep-repo | requests | 13 | 13 | 43 | 44.4 | +3.3% | +3.3% | -0.4% to +8.8% | not proven | not measured |
| ast-grep-repo | reasoning calls | 13 | 13 | 19.6 | 21.9 | +11.7% | +11.9% | +2.2% to +22.2% | not asked | not measured |
| ast-grep-repo | tokens from the cache in percent | 13 | 13 | 65.52 | 66.99 | +2.2% | +2.2% | +0.3% to +4.5% | not asked | not measured |
| ast-grep-repo | tokens from the cache after the first request in percent | 13 | 13 | 90.71 | 92.11 | +1.5% | +1.5% | +0.7% to +2.2% | not asked | not measured |
| ast-grep-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| ast-grep-repo | facts kept in what the agent read in percent | 13 | 13 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| ast-grep-repo | facts kept in the answer in percent | 13 | 13 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| ast-grep-repo | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| ast-grep-repo | time to the first answer in ms | 13 | 13 | 112,434 | 114,106 | +1.5% | +1.5% | -1.9% to +7.3% | not asked | not measured |
| ast-grep-repo | time in tools in ms | 13 | 13 | 2,730 | 2,133 | -21.9% | -13.8% | -25.1% to +0.6% | not proven | not measured |
| ast-grep-repo | steps | 13 | 13 | 43 | 44.4 | +3.3% | +3.3% | -0.4% to +8.8% | not asked | not measured |
| ast-grep-repo | tool calls | 13 | 13 | 30.3 | 32.8 | +8.3% | +7.9% | +1.2% to +19.6% | not proven | not measured |
| ast-grep-repo | commands that asked the internet | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| ast-grep-repo | fresh input tokens | 13 | 13 | 286,046 | 281,203 | -1.7% | -1.7% | -4.5% to 0.0% | not proven | not measured |
| ast-grep-repo | cached input tokens | 13 | 13 | 572,842 | 598,986 | +4.6% | +4.8% | -1.1% to +13.6% | not proven | not measured |
| ast-grep-repo | output tokens | 13 | 13 | 11,780 | 11,630 | -1.3% | -0.7% | -5.8% to +7.5% | not proven | not measured |
| ast-grep-repo | thinking tokens | 13 | 13 | 2,994 | 2,894 | -3.3% | -1.2% | -11.4% to +19.2% | not proven | not measured |

## By group: ast-grep-outline vs grep-definitions

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| ast-grep-repo | cost in dollars | 13 | 13 | 1.3008 | 1.3239 | +1.8% | +1.6% | -0.4% to +5.4% | not proven | not measured |
| ast-grep-repo | total time in ms | 13 | 13 | 116,126 | 118,253 | +1.8% | +1.5% | -2.6% to +8.7% | not asked | not measured |
| ast-grep-repo | time waiting for the model in ms | 13 | 13 | 107,298 | 108,185 | +0.8% | +0.4% | -3.7% to +7.9% | not proven | not measured |
| ast-grep-repo | time waiting for the first token in ms | 13 | 13 | 41,733 | 41,280 | -1.1% | -1.1% | -11.6% to +5.2% | not asked | not measured |
| ast-grep-repo | time of the model at work in ms | 13 | 13 | 65,687 | 67,042 | +2.1% | +1.5% | -4.1% to +8.6% | not asked | not measured |
| ast-grep-repo | rest of the time in ms | 13 | 13 | 6,573 | 6,614 | +0.6% | +0.6% | -3.1% to +4.6% | not asked | not measured |
| ast-grep-repo | requests | 13 | 13 | 44.4 | 43.9 | -1.1% | -1.4% | -7.3% to +2.8% | not proven | not measured |
| ast-grep-repo | reasoning calls | 13 | 13 | 21.9 | 22.2 | +1.4% | +0.1% | -13.3% to +12.8% | not asked | not measured |
| ast-grep-repo | tokens from the cache in percent | 13 | 13 | 66.99 | 66.08 | -1.4% | -1.4% | -3.7% to +0.4% | not asked | not measured |
| ast-grep-repo | tokens from the cache after the first request in percent | 13 | 13 | 92.11 | 91.38 | -0.8% | -0.8% | -1.7% to -0.3% | not asked | not measured |
| ast-grep-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| ast-grep-repo | facts kept in what the agent read in percent | 13 | 13 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| ast-grep-repo | facts kept in the answer in percent | 13 | 13 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| ast-grep-repo | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| ast-grep-repo | time to the first answer in ms | 13 | 13 | 114,106 | 113,261 | -0.7% | -1.0% | -4.6% to +4.8% | not asked | not measured |
| ast-grep-repo | time in tools in ms | 13 | 13 | 2,133 | 3,317 | +55.5% | +55.9% | +24.8% to +104.0% | slower | not measured |
| ast-grep-repo | steps | 13 | 13 | 44.4 | 43.9 | -1.1% | -1.4% | -7.3% to +2.8% | not asked | not measured |
| ast-grep-repo | tool calls | 13 | 13 | 32.8 | 31.9 | -2.7% | -3.2% | -15.1% to +3.1% | not proven | not measured |
| ast-grep-repo | commands that asked the internet | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| ast-grep-repo | fresh input tokens | 13 | 13 | 281,203 | 286,479 | +1.9% | +1.8% | 0.0% to +5.0% | not proven | not measured |
| ast-grep-repo | cached input tokens | 13 | 13 | 598,986 | 597,932 | -0.2% | -0.9% | -10.2% to +6.4% | not proven | not measured |
| ast-grep-repo | output tokens | 13 | 13 | 11,630 | 11,833 | +1.7% | +1.0% | -3.6% to +9.6% | not proven | not measured |
| ast-grep-repo | thinking tokens | 13 | 13 | 2,894 | 2,911 | +0.6% | -1.7% | -12.2% to +10.8% | not proven | not measured |

## Every item: cost in dollars

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 0.0921488 | 0.0898838 | 0.0894706 |
| `outline-attrs` | 0.0949031 | 0.0971642 | 0.0980446 |
| `outline-click` | 0.112988 | 0.109717 | 0.105516 |
| `outline-cobra` | 0.0965708 | 0.0948331 | 0.096653 |
| `outline-commander` | 0.103222 | 0.102508 | 0.102554 |
| `outline-gjson` | 0.0940782 | 0.0908521 | 0.0947349 |
| `outline-httpx` | 0.0934188 | 0.095532 | 0.0930813 |
| `outline-jinja` | 0.0989853 | 0.0975748 | 0.0979333 |
| `outline-marshmallow` | 0.104236 | 0.107254 | 0.106051 |
| `outline-rich` | 0.106286 | 0.107246 | 0.107942 |
| `outline-ripgrep` | 0.103341 | 0.104553 | 0.102246 |
| `outline-viper` | 0.104061 | 0.106364 | 0.0962544 |
| `outline-ws` | 0.114855 | 0.120377 | 0.110348 |

## Every item: total time in ms

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 7,163 | 7,264 | 7,305 |
| `outline-attrs` | 7,589 | 8,113 | 9,065 |
| `outline-click` | 10,347 | 9,861 | 9,995 |
| `outline-cobra` | 8,932 | 8,417 | 8,827 |
| `outline-commander` | 8,986 | 9,249 | 8,876 |
| `outline-gjson` | 8,679 | 8,085 | 8,317 |
| `outline-httpx` | 7,593 | 8,094 | 7,144 |
| `outline-jinja` | 9,754 | 8,915 | 9,154 |
| `outline-marshmallow` | 8,342 | 8,159 | 8,330 |
| `outline-rich` | 9,761 | 10,498 | 10,576 |
| `outline-ripgrep` | 8,620 | 8,603 | 8,651 |
| `outline-viper` | 9,093 | 9,929 | 8,419 |
| `outline-ws` | 12,534 | 13,064 | 11,468 |

## Every item: time waiting for the model in ms

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 6,224 | 6,386 | 6,593 |
| `outline-attrs` | 6,944 | 7,414 | 8,439 |
| `outline-click` | 9,695 | 9,147 | 9,384 |
| `outline-cobra` | 8,275 | 7,757 | 8,155 |
| `outline-commander` | 8,400 | 8,571 | 8,328 |
| `outline-gjson` | 8,105 | 7,556 | 7,764 |
| `outline-httpx` | 6,928 | 7,257 | 6,552 |
| `outline-jinja` | 9,091 | 8,099 | 8,464 |
| `outline-marshmallow` | 7,566 | 7,366 | 7,601 |
| `outline-rich` | 8,945 | 9,531 | 9,783 |
| `outline-ripgrep` | 7,909 | 7,874 | 7,929 |
| `outline-viper` | 8,499 | 9,180 | 7,811 |
| `outline-ws` | 11,201 | 12,047 | 10,495 |

## Every item: time waiting for the first token in ms

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 3,173 | 3,403 | 3,156 |
| `outline-attrs` | 3,328 | 2,962 | 4,029 |
| `outline-click` | 3,421 | 3,321 | 3,209 |
| `outline-cobra` | 2,419 | 2,454 | 2,803 |
| `outline-commander` | 3,307 | 3,627 | 3,559 |
| `outline-gjson` | 2,993 | 2,878 | 3,383 |
| `outline-httpx` | 2,548 | 2,630 | 2,530 |
| `outline-jinja` | 3,491 | 3,499 | 3,348 |
| `outline-marshmallow` | 3,133 | 2,932 | 3,213 |
| `outline-rich` | 3,044 | 3,338 | 3,306 |
| `outline-ripgrep` | 2,608 | 2,749 | 2,509 |
| `outline-viper` | 3,162 | 3,369 | 2,933 |
| `outline-ws` | 3,673 | 4,119 | 3,755 |

## Every item: time of the model at work in ms

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 3,094 | 2,997 | 3,446 |
| `outline-attrs` | 3,623 | 4,458 | 4,405 |
| `outline-click` | 6,248 | 5,830 | 6,168 |
| `outline-cobra` | 5,897 | 5,340 | 5,380 |
| `outline-commander` | 5,076 | 4,913 | 4,750 |
| `outline-gjson` | 5,095 | 4,665 | 4,367 |
| `outline-httpx` | 4,387 | 4,629 | 4,013 |
| `outline-jinja` | 5,601 | 4,611 | 5,126 |
| `outline-marshmallow` | 4,423 | 4,459 | 4,384 |
| `outline-rich` | 5,903 | 6,181 | 6,499 |
| `outline-ripgrep` | 5,373 | 5,212 | 5,542 |
| `outline-viper` | 5,306 | 5,808 | 4,883 |
| `outline-ws` | 7,527 | 7,938 | 6,726 |

## Every item: rest of the time in ms

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 744.333 | 655.778 | 611.556 |
| `outline-attrs` | 506.7 | 499.4 | 505.9 |
| `outline-click` | 458.7 | 463.3 | 463.8 |
| `outline-cobra` | 541.4 | 516.5 | 548.5 |
| `outline-commander` | 477.5 | 496.7 | 459.9 |
| `outline-gjson` | 510.5 | 468 | 482.2 |
| `outline-httpx` | 551.2 | 508.3 | 519.3 |
| `outline-jinja` | 517.5 | 503.9 | 498.8 |
| `outline-marshmallow` | 477.444 | 523.222 | 481.222 |
| `outline-rich` | 558.6 | 524.4 | 584.5 |
| `outline-ripgrep` | 532.4 | 503.3 | 496 |
| `outline-viper` | 459 | 504.9 | 456.5 |
| `outline-ws` | 471.9 | 445.8 | 464.4 |

## Every item: requests

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 3.5 | 3.6 | 3.8 |
| `outline-attrs` | 3.2 | 3.3 | 3.5 |
| `outline-click` | 3.7 | 3.8 | 3.6 |
| `outline-cobra` | 2.8 | 2.7 | 3.1 |
| `outline-commander` | 3.5 | 3.6 | 3.5 |
| `outline-gjson` | 3 | 3 | 3.6 |
| `outline-httpx` | 2.9 | 3 | 3 |
| `outline-jinja` | 3.3 | 3.2 | 3.2 |
| `outline-marshmallow` | 3.3 | 3.1 | 3.2 |
| `outline-rich` | 3.6 | 3.9 | 3.9 |
| `outline-ripgrep` | 3.1 | 3.2 | 3 |
| `outline-viper` | 3.3 | 3.5 | 3.2 |
| `outline-ws` | 3.8 | 4 | 3.8 |

## Every item: reasoning calls

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 1.6 | 1.6 | 2 |
| `outline-attrs` | 1.2 | 1.4 | 1.5 |
| `outline-click` | 1.9 | 2.1 | 1.7 |
| `outline-cobra` | 1.1 | 1 | 1.6 |
| `outline-commander` | 1.5 | 1.9 | 1.5 |
| `outline-gjson` | 1.4 | 1.6 | 1.8 |
| `outline-httpx` | 1.2 | 1.2 | 1.1 |
| `outline-jinja` | 1.9 | 1.9 | 1.8 |
| `outline-marshmallow` | 1.6 | 1.9 | 2 |
| `outline-rich` | 1.7 | 1.6 | 1.8 |
| `outline-ripgrep` | 1.2 | 1.7 | 1.3 |
| `outline-viper` | 1.5 | 1.7 | 1.8 |
| `outline-ws` | 1.8 | 2.6 | 2 |

## Every item: tokens from the cache in percent

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 68.3973 | 69.5175 | 72.1254 |
| `outline-attrs` | 64.7682 | 65.7307 | 68.0481 |
| `outline-click` | 68.1485 | 70.1043 | 68.0445 |
| `outline-cobra` | 59.1686 | 58.5068 | 63.1154 |
| `outline-commander` | 67.7702 | 68.6028 | 67.5159 |
| `outline-gjson` | 63.4476 | 64.0612 | 68.6035 |
| `outline-httpx` | 61.786 | 62.3882 | 64.4286 |
| `outline-jinja` | 66.1138 | 65.0734 | 65.8128 |
| `outline-marshmallow` | 65.6915 | 63.5512 | 63.943 |
| `outline-rich` | 68.0591 | 71.448 | 71.0537 |
| `outline-ripgrep` | 63.6089 | 63.739 | 62.8431 |
| `outline-viper` | 65.3439 | 67.0214 | 65.704 |
| `outline-ws` | 69.4442 | 69.282 | 69.6116 |

## Every item: tokens from the cache after the first request in percent

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 93.9372 | 95.6442 | 96.6899 |
| `outline-attrs` | 91.9171 | 92.1079 | 92.8975 |
| `outline-click` | 88.8168 | 90.9254 | 91.1474 |
| `outline-cobra` | 90.6546 | 91.1225 | 92.75 |
| `outline-commander` | 90.9064 | 91.6966 | 91.2896 |
| `outline-gjson` | 92.742 | 94.8563 | 94.5011 |
| `outline-httpx` | 92.0046 | 92.3835 | 92.7663 |
| `outline-jinja` | 91.8328 | 92.1504 | 92.2894 |
| `outline-marshmallow` | 89.0468 | 87.1253 | 87.9359 |
| `outline-rich` | 89.9997 | 92.2337 | 92.0391 |
| `outline-ripgrep` | 88.5691 | 89.1102 | 89.4826 |
| `outline-viper` | 89.4246 | 89.9953 | 92.546 |
| `outline-ws` | 89.3624 | 88.5766 | 91.0351 |

## Every item: cache breaks

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 0 | 0 | 0 |
| `outline-attrs` | 0 | 0 | 0 |
| `outline-click` | 0 | 0 | 0 |
| `outline-cobra` | 0 | 0 | 0 |
| `outline-commander` | 0 | 0 | 0 |
| `outline-gjson` | 0 | 0 | 0 |
| `outline-httpx` | 0 | 0 | 0 |
| `outline-jinja` | 0 | 0 | 0 |
| `outline-marshmallow` | 0 | 0 | 0 |
| `outline-rich` | 0 | 0 | 0 |
| `outline-ripgrep` | 0 | 0 | 0 |
| `outline-viper` | 0 | 0 | 0 |
| `outline-ws` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 100 | 100 | 100 |
| `outline-attrs` | 100 | 100 | 100 |
| `outline-click` | 100 | 100 | 100 |
| `outline-cobra` | 100 | 100 | 100 |
| `outline-commander` | 100 | 100 | 100 |
| `outline-gjson` | 100 | 100 | 100 |
| `outline-httpx` | 100 | 100 | 100 |
| `outline-jinja` | 100 | 100 | 100 |
| `outline-marshmallow` | 100 | 100 | 100 |
| `outline-rich` | 100 | 100 | 100 |
| `outline-ripgrep` | 100 | 100 | 100 |
| `outline-viper` | 100 | 100 | 100 |
| `outline-ws` | 100 | 100 | 100 |

## Every item: facts kept in the answer in percent

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 100 | 100 | 100 |
| `outline-attrs` | 100 | 100 | 100 |
| `outline-click` | 100 | 100 | 100 |
| `outline-cobra` | 100 | 100 | 100 |
| `outline-commander` | 100 | 100 | 100 |
| `outline-gjson` | 100 | 100 | 100 |
| `outline-httpx` | 100 | 100 | 100 |
| `outline-jinja` | 100 | 100 | 100 |
| `outline-marshmallow` | 100 | 100 | 100 |
| `outline-rich` | 100 | 100 | 100 |
| `outline-ripgrep` | 100 | 100 | 100 |
| `outline-viper` | 100 | 100 | 100 |
| `outline-ws` | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 0 | 0 | 0 |
| `outline-attrs` | 0 | 0 | 0 |
| `outline-click` | 0 | 0 | 0 |
| `outline-cobra` | 0 | 0 | 0 |
| `outline-commander` | 0 | 0 | 0 |
| `outline-gjson` | 0 | 0 | 0 |
| `outline-httpx` | 0 | 0 | 0 |
| `outline-jinja` | 0 | 0 | 0 |
| `outline-marshmallow` | 0 | 0 | 0 |
| `outline-rich` | 0 | 0 | 0 |
| `outline-ripgrep` | 0 | 0 | 0 |
| `outline-viper` | 0 | 0 | 0 |
| `outline-ws` | 0 | 0 | 0 |

## Every item: time to the first answer in ms

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 7,138 | 6,994 | 7,269 |
| `outline-attrs` | 7,562 | 8,089 | 9,039 |
| `outline-click` | 10,322 | 9,837 | 9,971 |
| `outline-cobra` | 8,899 | 8,387 | 8,802 |
| `outline-commander` | 8,960 | 9,220 | 8,846 |
| `outline-gjson` | 8,651 | 8,060 | 8,288 |
| `outline-httpx` | 7,570 | 8,070 | 7,119 |
| `outline-jinja` | 9,725 | 8,888 | 9,129 |
| `outline-marshmallow` | 8,316 | 8,133 | 8,297 |
| `outline-rich` | 9,731 | 10,472 | 10,550 |
| `outline-ripgrep` | 8,592 | 8,576 | 8,625 |
| `outline-viper` | 7,861 | 7,449 | 8,321 |
| `outline-ws` | 9,108 | 11,087 | 9,848 |

## Every item: time in tools in ms

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 151.556 | 207.889 | 91.4444 |
| `outline-attrs` | 130.6 | 194 | 125.4 |
| `outline-click` | 219.7 | 246.8 | 153.7 |
| `outline-cobra` | 74.3 | 106.6 | 95.4 |
| `outline-commander` | 125.4 | 211.7 | 106.9 |
| `outline-gjson` | 80 | 74.5 | 84.9 |
| `outline-httpx` | 106.7 | 327.3 | 82.1 |
| `outline-jinja` | 145.1 | 300.8 | 181.6 |
| `outline-marshmallow` | 308.111 | 245.222 | 251.778 |
| `outline-rich` | 255.3 | 454.6 | 187 |
| `outline-ripgrep` | 106.7 | 138.5 | 104.1 |
| `outline-viper` | 165.6 | 247.1 | 146 |
| `outline-ws` | 861.2 | 561.6 | 522.8 |

## Every item: steps

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 3.5 | 3.6 | 3.8 |
| `outline-attrs` | 3.2 | 3.3 | 3.5 |
| `outline-click` | 3.7 | 3.8 | 3.6 |
| `outline-cobra` | 2.8 | 2.7 | 3.1 |
| `outline-commander` | 3.5 | 3.6 | 3.5 |
| `outline-gjson` | 3 | 3 | 3.6 |
| `outline-httpx` | 2.9 | 3 | 3 |
| `outline-jinja` | 3.3 | 3.2 | 3.2 |
| `outline-marshmallow` | 3.3 | 3.1 | 3.2 |
| `outline-rich` | 3.6 | 3.9 | 3.9 |
| `outline-ripgrep` | 3.1 | 3.2 | 3 |
| `outline-viper` | 3.3 | 3.5 | 3.2 |
| `outline-ws` | 3.8 | 4 | 3.8 |

## Every item: tool calls

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 2.5 | 2.6 | 2.8 |
| `outline-attrs` | 2.3 | 2.4 | 2.6 |
| `outline-click` | 2.7 | 2.8 | 2.6 |
| `outline-cobra` | 1.8 | 1.7 | 2.2 |
| `outline-commander` | 2.7 | 2.9 | 2.9 |
| `outline-gjson` | 2 | 2 | 2.8 |
| `outline-httpx` | 1.9 | 2.1 | 2 |
| `outline-jinja` | 2.3 | 2.2 | 2.2 |
| `outline-marshmallow` | 2.3 | 2.1 | 2.2 |
| `outline-rich` | 2.6 | 3.4 | 3.4 |
| `outline-ripgrep` | 2.1 | 2.2 | 2.1 |
| `outline-viper` | 2.3 | 2.5 | 2.2 |
| `outline-ws` | 2.8 | 3 | 2.8 |

## Every item: commands that asked the internet

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 0 | 0 | 0 |
| `outline-attrs` | 0 | 0 | 0 |
| `outline-click` | 0 | 0 | 0 |
| `outline-cobra` | 0 | 0 | 0 |
| `outline-commander` | 0 | 0 | 0 |
| `outline-gjson` | 0 | 0 | 0 |
| `outline-httpx` | 0 | 0 | 0 |
| `outline-jinja` | 0 | 0 | 0 |
| `outline-marshmallow` | 0 | 0 | 0 |
| `outline-rich` | 0 | 0 | 0 |
| `outline-ripgrep` | 0 | 0 | 0 |
| `outline-viper` | 0 | 0 | 0 |
| `outline-ws` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 20,503 | 19,861 | 19,486 |
| `outline-attrs` | 20,956 | 21,268 | 21,257 |
| `outline-click` | 24,277 | 23,484 | 22,480 |
| `outline-cobra` | 20,873 | 20,729 | 20,888 |
| `outline-commander` | 22,322 | 22,086 | 22,221 |
| `outline-gjson` | 20,292 | 19,708 | 20,361 |
| `outline-httpx` | 20,585 | 20,898 | 20,605 |
| `outline-jinja` | 21,228 | 21,234 | 21,288 |
| `outline-marshmallow` | 23,049 | 23,929 | 23,567 |
| `outline-rich` | 22,803 | 22,573 | 22,706 |
| `outline-ripgrep` | 22,603 | 22,820 | 22,295 |
| `outline-viper` | 22,525 | 22,795 | 20,859 |
| `outline-ws` | 24,029 | 25,093 | 23,190 |

## Every item: cached input tokens

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 46,454 | 48,376 | 51,328 |
| `outline-attrs` | 40,973 | 43,724 | 47,782 |
| `outline-click` | 53,128 | 55,982 | 50,105 |
| `outline-cobra` | 32,718 | 30,839 | 38,962 |
| `outline-commander` | 48,491 | 49,532 | 47,678 |
| `outline-gjson` | 36,596 | 36,500 | 48,103 |
| `outline-httpx` | 35,432 | 38,238 | 37,281 |
| `outline-jinja` | 43,321 | 42,080 | 41,953 |
| `outline-marshmallow` | 45,305 | 42,034 | 43,954 |
| `outline-rich` | 50,556 | 57,068 | 57,266 |
| `outline-ripgrep` | 39,796 | 42,660 | 37,480 |
| `outline-viper` | 44,378 | 49,344 | 40,812 |
| `outline-ws` | 55,694 | 61,555 | 56,282 |

## Every item: output tokens

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 550.5 | 561.5 | 640.9 |
| `outline-attrs` | 699.5 | 773.1 | 825.2 |
| `outline-click` | 1,058 | 1,020 | 1,060 |
| `outline-cobra` | 981.9 | 884.4 | 921.8 |
| `outline-commander` | 909.9 | 922.7 | 891.5 |
| `outline-gjson` | 926.1 | 838 | 849.5 |
| `outline-httpx` | 754.8 | 812.9 | 694.6 |
| `outline-jinja` | 975.4 | 844.4 | 860 |
| `outline-marshmallow` | 752.4 | 734.6 | 740.1 |
| `outline-rich` | 1,003 | 1,126 | 1,141 |
| `outline-ripgrep` | 896.1 | 901.9 | 933.1 |
| `outline-viper` | 953.6 | 1,026 | 875 |
| `outline-ws` | 1,319 | 1,387 | 1,197 |

## Every item: thinking tokens

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 94.9 | 95.7 | 131.6 |
| `outline-attrs` | 142 | 166.1 | 226.8 |
| `outline-click` | 261.7 | 224.3 | 248 |
| `outline-cobra` | 263.3 | 234.5 | 224 |
| `outline-commander` | 253.8 | 235.7 | 221.4 |
| `outline-gjson` | 270.4 | 200.6 | 210.4 |
| `outline-httpx` | 242.3 | 255 | 229.2 |
| `outline-jinja` | 244.1 | 211.7 | 191.7 |
| `outline-marshmallow` | 172.4 | 181.8 | 202.4 |
| `outline-rich` | 297.8 | 268.5 | 317.9 |
| `outline-ripgrep` | 217.5 | 210.3 | 224.3 |
| `outline-viper` | 217 | 229.8 | 175 |
| `outline-ws` | 316.3 | 397.2 | 291.1 |

## Every item: right answer

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-attrs` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-click` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-cobra` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-commander` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-gjson` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-httpx` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-jinja` | 10 of 10 | 9 of 10 | 10 of 10 |
| `outline-marshmallow` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-rich` | 10 of 10 | 10 of 10 | 9 of 10 |
| `outline-ripgrep` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-viper` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-ws` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: answer names the fact

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-attrs` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-click` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-cobra` | 10 of 10 | 9 of 10 | 10 of 10 |
| `outline-commander` | 9 of 10 | 10 of 10 | 9 of 10 |
| `outline-gjson` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-httpx` | 9 of 10 | 10 of 10 | 10 of 10 |
| `outline-jinja` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-marshmallow` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-rich` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-ripgrep` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-viper` | 9 of 10 | 10 of 10 | 10 of 10 |
| `outline-ws` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: nothing false beside the answer

| Item | agent-alone | ast-grep-outline | grep-definitions |
|---|---|---|---|
| `outline-argparse` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-attrs` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-click` | 10 of 10 | 10 of 10 | 9 of 10 |
| `outline-cobra` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-commander` | 9 of 10 | 10 of 10 | 9 of 10 |
| `outline-gjson` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-httpx` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-jinja` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-marshmallow` | 10 of 10 | 9 of 10 | 8 of 10 |
| `outline-rich` | 10 of 10 | 9 of 10 | 10 of 10 |
| `outline-ripgrep` | 9 of 10 | 10 of 10 | 10 of 10 |
| `outline-viper` | 10 of 10 | 10 of 10 | 10 of 10 |
| `outline-ws` | 10 of 10 | 10 of 10 | 10 of 10 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
