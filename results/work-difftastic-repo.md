# Reviewing a change that difftastic shows by structure

**The idea.** Let the agent review a change that is not committed yet, and show it with git diff, with difftastic, or without the lines around the change.

**Question.** When git shows a change through difftastic, does finding a slip in it get cheaper, and is the slip still found?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 reviews of a real change with one slip in it, each in five wordings |
| **Runs** | 5 per job and side, 195 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | We put one slip into each change for this test, so an answer from memory is wrong. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the slip that we put in, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen real changes in Python, Go, JavaScript, TypeScript and Rust, one in each project, with one agent, one model and one effort. difftastic was made for people who read a change on a screen, not for agents, and it often writes more text than git diff. We chose changes that move code to another indentation, because that is where a structural diff can leave out lines and git diff cannot; in other changes it has less to offer. Every request asks for one slip that we put in, and says roughly where it is. An agent sees difftastic only when somebody sets it as the diff of git, and it can open the changed files on every side. Version tested: difftastic 0.72.0. |
| **Provisional** | first part, 65 of 130 pairs |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| git-diff (the reference) | right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%); answer names the fact: 60 of 65 (92.3%, interval 83.2% to 96.7%); nothing false beside the answer: 60 of 65 (92.3%, interval 83.2% to 96.7%) | 1.2725 | the reference | 104,032 | the reference | 93,785 | the reference | 31,672 | the reference | 62,500 | the reference | 8,360 | the reference | 34.8 | the reference | 19.8 | the reference | 707.971 | the reference | 1,138 | the reference | 0 | the reference | 1,280 | the reference | 1,300 | the reference | no data | no data | 96,032 | the reference | 1,500 | the reference | 34.8 | the reference | 22.4 | the reference | 0 | the reference | 280,342 | the reference | 419,217 | the reference | 10,930 | the reference | 3,462 | the reference |
| difftastic | right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%); answer names the fact: 58 of 65 (89.2%, interval 79.4% to 94.7%); nothing false beside the answer: 61 of 65 (93.8%, interval 85.2% to 97.6%) | 1.2978 | +1.9% (-1.2% to +5.5%) | 119,561 | +15.4% (+4.3% to +31.4%) | 103,138 | +10.1% (-4.4% to +27.4%) | 35,300 | +11.4% (+2.4% to +26.6%) | 68,103 | +9.1% (-9.4% to +29.1%) | 7,893 | -5.5% (-15.1% to +2.6%) | 37.8 | +8.6% (+1.1% to +20.0%) | 23.2 | +18.1% (+6.2% to +37.9%) | 756.599 | +7.0% (+1.5% to +15.1%) | 1,151 | +1.1% (-1.2% to +3.5%) | 0 | none in most jobs | 1,280 | 0.0% (-4.7% to +4.9%) | 1,300 | 0.0% (0.0% to 0.0%) | no data | no data | 104,472 | +9.3% (-1.1% to +21.4%) | 8,265 | +291.0% (+155.7% to +475.1%) | 37.8 | +8.6% (+1.1% to +20.0%) | 25.2 | +13.1% (+0.5% to +34.9%) | 0.2 | none in most jobs | 282,663 | +0.7% (-2.4% to +3.2%) | 479,572 | +15.6% (+1.0% to +40.5%) | 11,932 | +9.2% (-6.4% to +26.8%) | 4,028 | +23.1% (-7.8% to +69.5%) |
| git-diff-no-context | right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%); answer names the fact: 61 of 65 (93.8%, interval 85.2% to 97.6%); nothing false beside the answer: 59 of 65 (90.8%, interval 81.3% to 95.7%) | 1.2723 | -0.3% (-3.7% to +2.8%) | 112,243 | +6.7% (-4.0% to +14.7%) | 101,844 | +7.2% (-2.6% to +15.9%) | 33,791 | +6.2% (-3.6% to +17.4%) | 68,576 | +7.9% (-2.6% to +18.2%) | 7,752 | -7.3% (-20.2% to +3.1%) | 37 | +5.3% (-3.2% to +15.9%) | 22.8 | +13.6% (-0.7% to +31.5%) | 745.264 | +5.1% (+0.6% to +11.7%) | 1,165 | +2.5% (+0.5% to +5.4%) | 0 | none in most jobs | 1,300 | +1.7% (-0.5% to +3.5%) | 1,300 | 0.0% (0.0% to 0.0%) | no data | no data | 101,886 | +4.4% (-5.5% to +15.7%) | 2,123 | +21.4% (-15.4% to +77.5%) | 37 | +5.3% (-3.2% to +15.9%) | 24.4 | +6.3% (-6.8% to +24.1%) | 0.2 | none in most jobs | 276,476 | -1.5% (-4.3% to +1.3%) | 468,044 | +8.4% (-6.7% to +28.5%) | 11,978 | +7.3% (-3.4% to +16.2%) | 3,724 | +7.4% (-5.2% to +23.3%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, git-diff. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### difftastic vs git-diff

**Main question**, named before the recording.

**Thesis.** The review of a change costs less when git shows it through difftastic.

**Verdict: saving not proven.**

**Quality first**

- right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not proven; no project has fewer right answers than before
- answer names the fact: 58 of 65 (89.2%, interval 79.4% to 94.7%), against 60 of 65 (92.3%, interval 83.2% to 96.7%); difference -3.1 points, 95% interval -12.8 to +6.6: not asked
- nothing false beside the answer: 61 of 65 (93.8%, interval 85.2% to 97.6%), against 60 of 65 (92.3%, interval 83.2% to 96.7%); difference +1.5 points, 95% interval -5.6 to +9.3: not asked

**Evidence for the thesis**

- cost in dollars: typically +1.9%; 95% interval: -1.2% to +5.5%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 4 items, worse in 6, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 10 items at least this unevenly with probability 0.7539
- time waiting for the model in ms: +10.1% (-4.4% to +27.4%), not proven
- requests: +8.6% (+1.1% to +20.0%), not proven
- time in tools in ms: +291.0% (+155.7% to +475.1%), not proven
- tool calls: +13.1% (+0.5% to +34.9%), not proven
- fresh input tokens: +0.7% (-2.4% to +3.2%), not proven
- cached input tokens: +15.6% (+1.0% to +40.5%), not proven
- output tokens: +9.2% (-6.4% to +26.8%), not proven
- thinking tokens: +23.1% (-7.8% to +69.5%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2358 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.7539

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -7.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### git-diff-no-context vs git-diff

**Second question.**

**Thesis.** The review of a change costs less when git diff leaves out the lines around it.

**Verdict: saving not proven.**

**Quality first**

- right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not proven; no project has fewer right answers than before
- answer names the fact: 61 of 65 (93.8%, interval 85.2% to 97.6%), against 60 of 65 (92.3%, interval 83.2% to 96.7%); difference +1.5 points, 95% interval -11.9 to +15.0: not asked
- nothing false beside the answer: 59 of 65 (90.8%, interval 81.3% to 95.7%), against 60 of 65 (92.3%, interval 83.2% to 96.7%); difference -1.5 points, 95% interval -10.2 to +6.7: not asked

**Evidence for the thesis**

- cost in dollars: typically -0.3%; 95% interval: -3.7% to +2.8%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 6 items, worse in 6, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 1.0000
- time waiting for the model in ms: +7.2% (-2.6% to +15.9%), not proven
- requests: +5.3% (-3.2% to +15.9%), not proven
- time in tools in ms: +21.4% (-15.4% to +77.5%), not proven
- tool calls: +6.3% (-6.8% to +24.1%), not proven
- fresh input tokens: -1.5% (-4.3% to +1.3%), not proven
- cached input tokens: +8.4% (-6.7% to +28.5%), not proven
- output tokens: +7.3% (-3.4% to +16.2%), not proven
- thinking tokens: +7.4% (-5.2% to +23.3%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.8396 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### difftastic vs git-diff-no-context

**Second question.**

**Thesis.** The review through difftastic costs less than the one without the lines around the change.

**Verdict: saving not proven.**

**Quality first**

- right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not proven; no project has fewer right answers than before
- answer names the fact: 58 of 65 (89.2%, interval 79.4% to 94.7%), against 61 of 65 (93.8%, interval 85.2% to 97.6%); difference -4.6 points, 95% interval -13.5 to +4.1: not asked
- nothing false beside the answer: 61 of 65 (93.8%, interval 85.2% to 97.6%), against 59 of 65 (90.8%, interval 81.3% to 95.7%); difference +3.1 points, 95% interval -4.3 to +11.4: not asked

**Evidence for the thesis**

- cost in dollars: typically +2.2%; 95% interval: -1.8% to +8.4%
- better in 7 items, worse in 5, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.7744

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- time waiting for the model in ms: +2.8% (-10.0% to +16.8%), not proven
- requests: +3.1% (-7.6% to +17.4%), not proven
- time in tools in ms: +184.4% (+65.8% to +392.1%), not proven
- tool calls: +6.4% (-9.7% to +28.1%), not proven
- fresh input tokens: +2.2% (-1.3% to +7.4%), not proven
- cached input tokens: +6.7% (-12.0% to +31.9%), not proven
- output tokens: +1.9% (-11.9% to +16.6%), not proven
- thinking tokens: +15.3% (-8.8% to +51.2%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.3206 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| difftastic vs git-diff | right answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not proven** |
| difftastic vs git-diff | answer names the fact | 60 of 65 (92.3%, interval 83.2% to 96.7%) | 58 of 65 (89.2%, interval 79.4% to 94.7%) | -3.1 points, 95% interval -12.8 to +6.6 | 2 / 3 / 8 | 0.6875 | **not asked** |
| difftastic vs git-diff | nothing false beside the answer | 60 of 65 (92.3%, interval 83.2% to 96.7%) | 61 of 65 (93.8%, interval 85.2% to 97.6%) | +1.5 points, 95% interval -5.6 to +9.3 | 1 / 0 / 12 | 1.0000 | **not asked** |
| git-diff-no-context vs git-diff | right answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not proven** |
| git-diff-no-context vs git-diff | answer names the fact | 60 of 65 (92.3%, interval 83.2% to 96.7%) | 61 of 65 (93.8%, interval 85.2% to 97.6%) | +1.5 points, 95% interval -11.9 to +15.0 | 2 / 2 / 9 | 1.0000 | **not asked** |
| git-diff-no-context vs git-diff | nothing false beside the answer | 60 of 65 (92.3%, interval 83.2% to 96.7%) | 59 of 65 (90.8%, interval 81.3% to 95.7%) | -1.5 points, 95% interval -10.2 to +6.7 | 1 / 2 / 10 | 1.0000 | **not asked** |
| difftastic vs git-diff-no-context | right answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not proven** |
| difftastic vs git-diff-no-context | answer names the fact | 61 of 65 (93.8%, interval 85.2% to 97.6%) | 58 of 65 (89.2%, interval 79.4% to 94.7%) | -4.6 points, 95% interval -13.5 to +4.1 | 1 / 3 / 9 | 0.3750 | **not asked** |
| difftastic vs git-diff-no-context | nothing false beside the answer | 59 of 65 (90.8%, interval 81.3% to 95.7%) | 61 of 65 (93.8%, interval 85.2% to 97.6%) | +3.1 points, 95% interval -4.3 to +11.4 | 2 / 0 / 11 | 0.6250 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| difftastic vs git-diff | cost in dollars | 1.2725 | 1.2978 | +2.0% | -0.1% | +1.9% | -1.2% to +5.5% | 4 / 6 / 3 | 0.7539 | 0 | not proven |
| difftastic vs git-diff | total time in ms | 104,032 | 119,561 | +14.9% | +11.4% | +15.4% | +4.3% to +31.4% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| difftastic vs git-diff | time waiting for the model in ms | 93,785 | 103,138 | +10.0% | +11.5% | +10.1% | -4.4% to +27.4% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| difftastic vs git-diff | time waiting for the first token in ms | 31,672 | 35,300 | +11.5% | +4.3% | +11.4% | +2.4% to +26.6% | 2 / 9 / 2 | 0.0654 | 0 | not asked |
| difftastic vs git-diff | time of the model at work in ms | 62,500 | 68,103 | +9.0% | +14.9% | +9.1% | -9.4% to +29.1% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| difftastic vs git-diff | rest of the time in ms | 8,360 | 7,893 | -5.6% | -4.9% | -5.5% | -15.1% to +2.6% | 9 / 3 / 1 | 0.1460 | 0 | not asked |
| difftastic vs git-diff | requests | 34.8 | 37.8 | +8.6% | 0.0% | +8.6% | +1.1% to +20.0% | 2 / 6 / 5 | 0.2891 | 0 | not proven |
| difftastic vs git-diff | reasoning calls | 19.8 | 23.2 | +17.2% | +14.3% | +18.1% | +6.2% to +37.9% | 1 / 8 / 4 | 0.0391 | 0 | not asked |
| difftastic vs git-diff | tokens from the cache in percent | 707.971 | 756.599 | +6.9% | +4.1% | +7.0% | +1.5% to +15.1% | 9 / 2 / 2 | 0.0654 | 0 | not asked |
| difftastic vs git-diff | tokens from the cache after the first request in percent | 1,138 | 1,151 | +1.1% | +1.5% | +1.1% | -1.2% to +3.5% | 7 / 3 / 3 | 0.3438 | 0 | not asked |
| difftastic vs git-diff | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| difftastic vs git-diff | facts kept in what the agent read in percent | 1,280 | 1,280 | 0.0% | 0.0% | 0.0% | -4.7% to +4.9% | 1 / 1 / 11 | 1.0000 | 0 | not asked |
| difftastic vs git-diff | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| difftastic vs git-diff | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| difftastic vs git-diff | time to the first answer in ms | 96,032 | 104,472 | +8.8% | +11.0% | +9.3% | -1.1% to +21.4% | 5 / 8 / 0 | 0.5811 | 0 | not asked |
| difftastic vs git-diff | time in tools in ms | 1,500 | 8,265 | +450.9% | +334.6% | +291.0% | +155.7% to +475.1% | 0 / 13 / 0 | 0.0002 | 0 | not proven |
| difftastic vs git-diff | steps | 34.8 | 37.8 | +8.6% | 0.0% | +8.6% | +1.1% to +20.0% | 2 / 6 / 5 | 0.2891 | 0 | not asked |
| difftastic vs git-diff | tool calls | 22.4 | 25.2 | +12.5% | 0.0% | +13.1% | +0.5% to +34.9% | 3 / 6 / 4 | 0.5078 | 0 | not proven |
| difftastic vs git-diff | commands that asked the internet | 0 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| difftastic vs git-diff | fresh input tokens | 280,342 | 282,663 | +0.8% | +1.3% | +0.7% | -2.4% to +3.2% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| difftastic vs git-diff | cached input tokens | 419,217 | 479,572 | +14.4% | +0.2% | +15.6% | +1.0% to +40.5% | 3 / 6 / 4 | 0.5078 | 0 | not proven |
| difftastic vs git-diff | output tokens | 10,930 | 11,932 | +9.2% | +12.9% | +9.2% | -6.4% to +26.8% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| difftastic vs git-diff | thinking tokens | 3,462 | 4,028 | +16.4% | +26.1% | +23.1% | -7.8% to +69.5% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| git-diff-no-context vs git-diff | cost in dollars | 1.2725 | 1.2723 | 0.0% | +0.9% | -0.3% | -3.7% to +2.8% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| git-diff-no-context vs git-diff | total time in ms | 104,032 | 112,243 | +7.9% | +10.6% | +6.7% | -4.0% to +14.7% | 3 / 9 / 1 | 0.1460 | 0 | not asked |
| git-diff-no-context vs git-diff | time waiting for the model in ms | 93,785 | 101,844 | +8.6% | +12.9% | +7.2% | -2.6% to +15.9% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| git-diff-no-context vs git-diff | time waiting for the first token in ms | 31,672 | 33,791 | +6.7% | +6.9% | +6.2% | -3.6% to +17.4% | 4 / 8 / 1 | 0.3877 | 0 | not asked |
| git-diff-no-context vs git-diff | time of the model at work in ms | 62,500 | 68,576 | +9.7% | +12.6% | +7.9% | -2.6% to +18.2% | 4 / 9 / 0 | 0.2668 | 0 | not asked |
| git-diff-no-context vs git-diff | rest of the time in ms | 8,360 | 7,752 | -7.3% | -3.6% | -7.3% | -20.2% to +3.1% | 8 / 4 / 1 | 0.3877 | 0 | not asked |
| git-diff-no-context vs git-diff | requests | 34.8 | 37 | +6.3% | +7.1% | +5.3% | -3.2% to +15.9% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| git-diff-no-context vs git-diff | reasoning calls | 19.8 | 22.8 | +15.2% | +12.5% | +13.6% | -0.7% to +31.5% | 3 / 8 / 2 | 0.2266 | 0 | not asked |
| git-diff-no-context vs git-diff | tokens from the cache in percent | 707.971 | 745.264 | +5.3% | +6.2% | +5.1% | +0.6% to +11.7% | 9 / 4 / 0 | 0.2668 | 0 | not asked |
| git-diff-no-context vs git-diff | tokens from the cache after the first request in percent | 1,138 | 1,165 | +2.4% | +1.2% | +2.5% | +0.5% to +5.4% | 7 / 2 / 4 | 0.1797 | 0 | not asked |
| git-diff-no-context vs git-diff | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| git-diff-no-context vs git-diff | facts kept in what the agent read in percent | 1,280 | 1,300 | +1.6% | 0.0% | +1.7% | -0.5% to +3.5% | 1 / 0 / 12 | 1.0000 | 0 | not asked |
| git-diff-no-context vs git-diff | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| git-diff-no-context vs git-diff | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| git-diff-no-context vs git-diff | time to the first answer in ms | 96,032 | 101,886 | +6.1% | +7.1% | +4.4% | -5.5% to +15.7% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| git-diff-no-context vs git-diff | time in tools in ms | 1,500 | 2,123 | +41.5% | +18.5% | +21.4% | -15.4% to +77.5% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| git-diff-no-context vs git-diff | steps | 34.8 | 37 | +6.3% | +7.1% | +5.3% | -3.2% to +15.9% | 4 / 7 / 2 | 0.5488 | 0 | not asked |
| git-diff-no-context vs git-diff | tool calls | 22.4 | 24.4 | +8.9% | 0.0% | +6.3% | -6.8% to +24.1% | 3 / 6 / 4 | 0.5078 | 0 | not proven |
| git-diff-no-context vs git-diff | commands that asked the internet | 0 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| git-diff-no-context vs git-diff | fresh input tokens | 280,342 | 276,476 | -1.4% | -1.6% | -1.5% | -4.3% to +1.3% | 7 / 4 / 2 | 0.5488 | 0 | not proven |
| git-diff-no-context vs git-diff | cached input tokens | 419,217 | 468,044 | +11.6% | +10.8% | +8.4% | -6.7% to +28.5% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| git-diff-no-context vs git-diff | output tokens | 10,930 | 11,978 | +9.6% | +13.6% | +7.3% | -3.4% to +16.2% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| git-diff-no-context vs git-diff | thinking tokens | 3,462 | 3,724 | +7.6% | +7.4% | +7.4% | -5.2% to +23.3% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| difftastic vs git-diff-no-context | cost in dollars | 1.2723 | 1.2978 | +2.0% | -1.2% | +2.2% | -1.8% to +8.4% | 7 / 5 / 1 | 0.7744 | 0 | not proven |
| difftastic vs git-diff-no-context | total time in ms | 112,243 | 119,561 | +6.5% | +4.5% | +8.2% | -3.9% to +21.0% | 4 / 8 / 1 | 0.3877 | 0 | not asked |
| difftastic vs git-diff-no-context | time waiting for the model in ms | 101,844 | 103,138 | +1.3% | +4.9% | +2.8% | -10.0% to +16.8% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | time waiting for the first token in ms | 33,791 | 35,300 | +4.5% | +3.3% | +4.9% | -8.4% to +22.5% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | time of the model at work in ms | 68,576 | 68,103 | -0.7% | +2.4% | +1.2% | -12.7% to +16.5% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | rest of the time in ms | 7,752 | 7,893 | +1.8% | -2.4% | +2.0% | -6.6% to +14.5% | 7 / 6 / 0 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | requests | 37 | 37.8 | +2.2% | 0.0% | +3.1% | -7.6% to +17.4% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | reasoning calls | 22.8 | 23.2 | +1.8% | 0.0% | +3.9% | -9.9% to +24.6% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | tokens from the cache in percent | 745.264 | 756.599 | +1.5% | -0.3% | +1.8% | -5.0% to +10.0% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | tokens from the cache after the first request in percent | 1,165 | 1,151 | -1.2% | -1.7% | -1.3% | -3.0% to +2.6% | 2 / 8 / 3 | 0.1094 | 0 | not asked |
| difftastic vs git-diff-no-context | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| difftastic vs git-diff-no-context | facts kept in what the agent read in percent | 1,300 | 1,280 | -1.5% | 0.0% | -1.7% | -3.4% to +0.5% | 0 / 1 / 12 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| difftastic vs git-diff-no-context | time to the first answer in ms | 101,886 | 104,472 | +2.5% | +6.2% | +4.7% | -10.1% to +18.4% | 4 / 8 / 1 | 0.3877 | 0 | not asked |
| difftastic vs git-diff-no-context | time in tools in ms | 2,123 | 8,265 | +289.3% | +240.7% | +184.4% | +65.8% to +392.1% | 1 / 12 / 0 | 0.0034 | 0 | not proven |
| difftastic vs git-diff-no-context | steps | 37 | 37.8 | +2.2% | 0.0% | +3.1% | -7.6% to +17.4% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | tool calls | 24.4 | 25.2 | +3.3% | 0.0% | +6.4% | -9.7% to +28.1% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | commands that asked the internet | 0.2 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| difftastic vs git-diff-no-context | fresh input tokens | 276,476 | 282,663 | +2.2% | +0.5% | +2.2% | -1.3% to +7.4% | 4 / 5 / 4 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | cached input tokens | 468,044 | 479,572 | +2.5% | 0.0% | +6.7% | -12.0% to +31.9% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | output tokens | 11,978 | 11,932 | -0.4% | +4.2% | +1.9% | -11.9% to +16.6% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | thinking tokens | 3,724 | 4,028 | +8.2% | +34.0% | +15.3% | -8.8% to +51.2% | 5 / 8 / 0 | 0.5811 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: difftastic vs git-diff

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| difftastic-repo | cost in dollars | 13 | 13 | 1.2725 | 1.2978 | +2.0% | +1.9% | -1.2% to +5.5% | not proven | not measured |
| difftastic-repo | total time in ms | 13 | 13 | 104,032 | 119,561 | +14.9% | +15.4% | +4.3% to +31.4% | not asked | not measured |
| difftastic-repo | time waiting for the model in ms | 13 | 13 | 93,785 | 103,138 | +10.0% | +10.1% | -4.4% to +27.4% | not proven | not measured |
| difftastic-repo | time waiting for the first token in ms | 13 | 13 | 31,672 | 35,300 | +11.5% | +11.4% | +2.4% to +26.6% | not asked | not measured |
| difftastic-repo | time of the model at work in ms | 13 | 13 | 62,500 | 68,103 | +9.0% | +9.1% | -9.4% to +29.1% | not asked | not measured |
| difftastic-repo | rest of the time in ms | 13 | 13 | 8,360 | 7,893 | -5.6% | -5.5% | -15.1% to +2.6% | not asked | not measured |
| difftastic-repo | requests | 13 | 13 | 34.8 | 37.8 | +8.6% | +8.6% | +1.1% to +20.0% | not proven | not measured |
| difftastic-repo | reasoning calls | 13 | 13 | 19.8 | 23.2 | +17.2% | +18.1% | +6.2% to +37.9% | not asked | not measured |
| difftastic-repo | tokens from the cache in percent | 13 | 13 | 707.971 | 756.599 | +6.9% | +7.0% | +1.5% to +15.1% | not asked | not measured |
| difftastic-repo | tokens from the cache after the first request in percent | 13 | 13 | 1,138 | 1,151 | +1.1% | +1.1% | -1.2% to +3.5% | not asked | not measured |
| difftastic-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| difftastic-repo | facts kept in what the agent read in percent | 13 | 13 | 1,280 | 1,280 | 0.0% | 0.0% | -4.7% to +4.9% | not asked | not measured |
| difftastic-repo | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| difftastic-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| difftastic-repo | time to the first answer in ms | 13 | 13 | 96,032 | 104,472 | +8.8% | +9.3% | -1.1% to +21.4% | not asked | not measured |
| difftastic-repo | time in tools in ms | 13 | 13 | 1,500 | 8,265 | +450.9% | +291.0% | +155.7% to +475.1% | slower | not measured |
| difftastic-repo | steps | 13 | 13 | 34.8 | 37.8 | +8.6% | +8.6% | +1.1% to +20.0% | not asked | not measured |
| difftastic-repo | tool calls | 13 | 13 | 22.4 | 25.2 | +12.5% | +13.1% | +0.5% to +34.9% | not proven | not measured |
| difftastic-repo | commands that asked the internet | 13 | 13 | 0 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| difftastic-repo | fresh input tokens | 13 | 13 | 280,342 | 282,663 | +0.8% | +0.7% | -2.4% to +3.2% | not proven | not measured |
| difftastic-repo | cached input tokens | 13 | 13 | 419,217 | 479,572 | +14.4% | +15.6% | +1.0% to +40.5% | not proven | not measured |
| difftastic-repo | output tokens | 13 | 13 | 10,930 | 11,932 | +9.2% | +9.2% | -6.4% to +26.8% | not proven | not measured |
| difftastic-repo | thinking tokens | 13 | 13 | 3,462 | 4,028 | +16.4% | +23.1% | -7.8% to +69.5% | not proven | not measured |

## By group: git-diff-no-context vs git-diff

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| difftastic-repo | cost in dollars | 13 | 13 | 1.2725 | 1.2723 | 0.0% | -0.3% | -3.7% to +2.8% | not proven | not measured |
| difftastic-repo | total time in ms | 13 | 13 | 104,032 | 112,243 | +7.9% | +6.7% | -4.0% to +14.7% | not asked | not measured |
| difftastic-repo | time waiting for the model in ms | 13 | 13 | 93,785 | 101,844 | +8.6% | +7.2% | -2.6% to +15.9% | not proven | not measured |
| difftastic-repo | time waiting for the first token in ms | 13 | 13 | 31,672 | 33,791 | +6.7% | +6.2% | -3.6% to +17.4% | not asked | not measured |
| difftastic-repo | time of the model at work in ms | 13 | 13 | 62,500 | 68,576 | +9.7% | +7.9% | -2.6% to +18.2% | not asked | not measured |
| difftastic-repo | rest of the time in ms | 13 | 13 | 8,360 | 7,752 | -7.3% | -7.3% | -20.2% to +3.1% | not asked | not measured |
| difftastic-repo | requests | 13 | 13 | 34.8 | 37 | +6.3% | +5.3% | -3.2% to +15.9% | not proven | not measured |
| difftastic-repo | reasoning calls | 13 | 13 | 19.8 | 22.8 | +15.2% | +13.6% | -0.7% to +31.5% | not asked | not measured |
| difftastic-repo | tokens from the cache in percent | 13 | 13 | 707.971 | 745.264 | +5.3% | +5.1% | +0.6% to +11.7% | not asked | not measured |
| difftastic-repo | tokens from the cache after the first request in percent | 13 | 13 | 1,138 | 1,165 | +2.4% | +2.5% | +0.5% to +5.4% | not asked | not measured |
| difftastic-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| difftastic-repo | facts kept in what the agent read in percent | 13 | 13 | 1,280 | 1,300 | +1.6% | +1.7% | -0.5% to +3.5% | not asked | not measured |
| difftastic-repo | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| difftastic-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| difftastic-repo | time to the first answer in ms | 13 | 13 | 96,032 | 101,886 | +6.1% | +4.4% | -5.5% to +15.7% | not asked | not measured |
| difftastic-repo | time in tools in ms | 13 | 13 | 1,500 | 2,123 | +41.5% | +21.4% | -15.4% to +77.5% | not proven | not measured |
| difftastic-repo | steps | 13 | 13 | 34.8 | 37 | +6.3% | +5.3% | -3.2% to +15.9% | not asked | not measured |
| difftastic-repo | tool calls | 13 | 13 | 22.4 | 24.4 | +8.9% | +6.3% | -6.8% to +24.1% | not proven | not measured |
| difftastic-repo | commands that asked the internet | 13 | 13 | 0 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| difftastic-repo | fresh input tokens | 13 | 13 | 280,342 | 276,476 | -1.4% | -1.5% | -4.3% to +1.3% | not proven | not measured |
| difftastic-repo | cached input tokens | 13 | 13 | 419,217 | 468,044 | +11.6% | +8.4% | -6.7% to +28.5% | not proven | not measured |
| difftastic-repo | output tokens | 13 | 13 | 10,930 | 11,978 | +9.6% | +7.3% | -3.4% to +16.2% | not proven | not measured |
| difftastic-repo | thinking tokens | 13 | 13 | 3,462 | 3,724 | +7.6% | +7.4% | -5.2% to +23.3% | not proven | not measured |

## By group: difftastic vs git-diff-no-context

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| difftastic-repo | cost in dollars | 13 | 13 | 1.2723 | 1.2978 | +2.0% | +2.2% | -1.8% to +8.4% | not proven | not measured |
| difftastic-repo | total time in ms | 13 | 13 | 112,243 | 119,561 | +6.5% | +8.2% | -3.9% to +21.0% | not asked | not measured |
| difftastic-repo | time waiting for the model in ms | 13 | 13 | 101,844 | 103,138 | +1.3% | +2.8% | -10.0% to +16.8% | not proven | not measured |
| difftastic-repo | time waiting for the first token in ms | 13 | 13 | 33,791 | 35,300 | +4.5% | +4.9% | -8.4% to +22.5% | not asked | not measured |
| difftastic-repo | time of the model at work in ms | 13 | 13 | 68,576 | 68,103 | -0.7% | +1.2% | -12.7% to +16.5% | not asked | not measured |
| difftastic-repo | rest of the time in ms | 13 | 13 | 7,752 | 7,893 | +1.8% | +2.0% | -6.6% to +14.5% | not asked | not measured |
| difftastic-repo | requests | 13 | 13 | 37 | 37.8 | +2.2% | +3.1% | -7.6% to +17.4% | not proven | not measured |
| difftastic-repo | reasoning calls | 13 | 13 | 22.8 | 23.2 | +1.8% | +3.9% | -9.9% to +24.6% | not asked | not measured |
| difftastic-repo | tokens from the cache in percent | 13 | 13 | 745.264 | 756.599 | +1.5% | +1.8% | -5.0% to +10.0% | not asked | not measured |
| difftastic-repo | tokens from the cache after the first request in percent | 13 | 13 | 1,165 | 1,151 | -1.2% | -1.3% | -3.0% to +2.6% | not asked | not measured |
| difftastic-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| difftastic-repo | facts kept in what the agent read in percent | 13 | 13 | 1,300 | 1,280 | -1.5% | -1.7% | -3.4% to +0.5% | not asked | not measured |
| difftastic-repo | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| difftastic-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| difftastic-repo | time to the first answer in ms | 13 | 13 | 101,886 | 104,472 | +2.5% | +4.7% | -10.1% to +18.4% | not asked | not measured |
| difftastic-repo | time in tools in ms | 13 | 13 | 2,123 | 8,265 | +289.3% | +184.4% | +65.8% to +392.1% | slower | not measured |
| difftastic-repo | steps | 13 | 13 | 37 | 37.8 | +2.2% | +3.1% | -7.6% to +17.4% | not asked | not measured |
| difftastic-repo | tool calls | 13 | 13 | 24.4 | 25.2 | +3.3% | +6.4% | -9.7% to +28.1% | not proven | not measured |
| difftastic-repo | commands that asked the internet | 13 | 13 | 0.2 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| difftastic-repo | fresh input tokens | 13 | 13 | 276,476 | 282,663 | +2.2% | +2.2% | -1.3% to +7.4% | not proven | not measured |
| difftastic-repo | cached input tokens | 13 | 13 | 468,044 | 479,572 | +2.5% | +6.7% | -12.0% to +31.9% | not proven | not measured |
| difftastic-repo | output tokens | 13 | 13 | 11,978 | 11,932 | -0.4% | +1.9% | -11.9% to +16.6% | not proven | not measured |
| difftastic-repo | thinking tokens | 13 | 13 | 3,724 | 4,028 | +8.2% | +15.3% | -8.8% to +51.2% | not proven | not measured |

## Every item: cost in dollars

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 0.1076 | 0.107455 | 0.111746 |
| `diff-click` | 0.0879305 | 0.0819577 | 0.0816221 |
| `diff-fd` | 0.0955924 | 0.0927272 | 0.0991194 |
| `diff-flask` | 0.0922783 | 0.0903848 | 0.0881565 |
| `diff-gjson` | 0.106664 | 0.103433 | 0.108331 |
| `diff-ky` | 0.0959772 | 0.101639 | 0.103692 |
| `diff-logrus` | 0.1011 | 0.100735 | 0.101963 |
| `diff-pluggy` | 0.112697 | 0.117744 | 0.119925 |
| `diff-requests` | 0.0979931 | 0.0973345 | 0.101151 |
| `diff-rich` | 0.0836366 | 0.0909955 | 0.0820346 |
| `diff-ripgrep` | 0.086858 | 0.0924055 | 0.083772 |
| `diff-starlette` | 0.106281 | 0.110578 | 0.0961689 |
| `diff-ws` | 0.0978434 | 0.110386 | 0.0946585 |

## Every item: total time in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 9,617 | 13,698 | 10,734 |
| `diff-click` | 4,571 | 4,484 | 4,326 |
| `diff-fd` | 9,950 | 9,812 | 9,876 |
| `diff-flask` | 8,561 | 8,260 | 6,792 |
| `diff-gjson` | 11,663 | 11,708 | 13,274 |
| `diff-ky` | 8,707 | 9,697 | 10,745 |
| `diff-logrus` | 7,488 | 7,263 | 8,284 |
| `diff-pluggy` | 12,266 | 14,104 | 13,496 |
| `diff-requests` | 8,300 | 7,905 | 9,889 |
| `diff-rich` | 4,864 | 7,291 | 5,928 |
| `diff-ripgrep` | 5,531 | 7,653 | 5,635 |
| `diff-starlette` | 6,574 | 8,261 | 5,793 |
| `diff-ws` | 5,941 | 9,424 | 7,472 |

## Every item: time waiting for the model in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 8,884 | 12,420 | 10,034 |
| `diff-click` | 3,966 | 3,554 | 3,689 |
| `diff-fd` | 9,355 | 6,632 | 9,214 |
| `diff-flask` | 7,319 | 6,776 | 6,119 |
| `diff-gjson` | 11,064 | 10,827 | 12,661 |
| `diff-ky` | 7,789 | 8,683 | 9,408 |
| `diff-logrus` | 6,646 | 6,294 | 7,502 |
| `diff-pluggy` | 11,474 | 13,321 | 12,699 |
| `diff-requests` | 7,610 | 7,139 | 9,133 |
| `diff-rich` | 4,179 | 6,271 | 5,262 |
| `diff-ripgrep` | 4,662 | 6,610 | 4,469 |
| `diff-starlette` | 5,752 | 6,557 | 5,098 |
| `diff-ws` | 5,084 | 8,056 | 6,558 |

## Every item: time waiting for the first token in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 3,185 | 4,587 | 2,830 |
| `diff-click` | 1,630 | 1,672 | 1,618 |
| `diff-fd` | 2,697 | 2,548 | 2,876 |
| `diff-flask` | 2,648 | 2,776 | 2,207 |
| `diff-gjson` | 2,655 | 2,768 | 3,126 |
| `diff-ky` | 3,038 | 3,013 | 3,557 |
| `diff-logrus` | 2,224 | 2,056 | 2,841 |
| `diff-pluggy` | 3,860 | 3,870 | 4,137 |
| `diff-requests` | 2,262 | 2,302 | 2,759 |
| `diff-rich` | 1,643 | 2,302 | 1,757 |
| `diff-ripgrep` | 2,293 | 2,887 | 2,080 |
| `diff-starlette` | 1,903 | 2,116 | 1,678 |
| `diff-ws` | 1,634 | 2,403 | 2,327 |

## Every item: time of the model at work in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 5,667 | 7,810 | 7,255 |
| `diff-click` | 2,349 | 1,896 | 2,101 |
| `diff-fd` | 6,669 | 4,091 | 6,359 |
| `diff-flask` | 4,717 | 4,023 | 3,927 |
| `diff-gjson` | 8,413 | 8,050 | 9,544 |
| `diff-ky` | 4,798 | 5,729 | 5,963 |
| `diff-logrus` | 4,420 | 4,214 | 4,657 |
| `diff-pluggy` | 7,676 | 9,482 | 8,645 |
| `diff-requests` | 5,361 | 4,837 | 6,417 |
| `diff-rich` | 2,599 | 4,036 | 3,555 |
| `diff-ripgrep` | 2,461 | 3,772 | 2,489 |
| `diff-starlette` | 3,904 | 4,485 | 3,432 |
| `diff-ws` | 3,466 | 5,679 | 4,234 |

## Every item: rest of the time in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 583.4 | 465.8 | 454.2 |
| `diff-click` | 524 | 641.2 | 526 |
| `diff-fd` | 509.4 | 484.2 | 568.2 |
| `diff-flask` | 915 | 771.4 | 536.2 |
| `diff-gjson` | 499 | 468.6 | 480.2 |
| `diff-ky` | 778.4 | 512.6 | 556.8 |
| `diff-logrus` | 782.8 | 785.6 | 663.6 |
| `diff-pluggy` | 514.6 | 484.6 | 528 |
| `diff-requests` | 563 | 535.6 | 518.8 |
| `diff-rich` | 546.6 | 629.2 | 535.2 |
| `diff-ripgrep` | 715 | 746.4 | 952.2 |
| `diff-starlette` | 664.8 | 625.6 | 641 |
| `diff-ws` | 764.2 | 741.8 | 791.8 |

## Every item: requests

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 3.4 | 4.4 | 3 |
| `diff-click` | 2 | 2 | 2 |
| `diff-fd` | 2.8 | 2.6 | 3 |
| `diff-flask` | 2.8 | 2.8 | 2.4 |
| `diff-gjson` | 2.8 | 2.8 | 3.2 |
| `diff-ky` | 2.8 | 3.2 | 3.8 |
| `diff-logrus` | 2.6 | 2.4 | 2.8 |
| `diff-pluggy` | 4.4 | 4.4 | 4.8 |
| `diff-requests` | 2.6 | 2.6 | 3.2 |
| `diff-rich` | 2 | 2.6 | 2 |
| `diff-ripgrep` | 2.4 | 2.8 | 2.2 |
| `diff-starlette` | 2.2 | 2.4 | 2 |
| `diff-ws` | 2 | 2.8 | 2.6 |

## Every item: reasoning calls

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 2.4 | 3.2 | 2 |
| `diff-click` | 1 | 1 | 1 |
| `diff-fd` | 1.8 | 1.6 | 2 |
| `diff-flask` | 1.6 | 1.6 | 1.4 |
| `diff-gjson` | 1.6 | 1.8 | 2.2 |
| `diff-ky` | 1.6 | 2 | 2.6 |
| `diff-logrus` | 1.6 | 1.6 | 1.8 |
| `diff-pluggy` | 2.6 | 2.6 | 3 |
| `diff-requests` | 1.4 | 1.6 | 2 |
| `diff-rich` | 1 | 1.6 | 1 |
| `diff-ripgrep` | 1 | 1.4 | 1.2 |
| `diff-starlette` | 1.2 | 1.4 | 1 |
| `diff-ws` | 1 | 1.8 | 1.6 |

## Every item: tokens from the cache in percent

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 63.5609 | 74.676 | 60.7432 |
| `diff-click` | 46.141 | 47.7591 | 47.9166 |
| `diff-fd` | 56.8473 | 56.6427 | 60.3789 |
| `diff-flask` | 57.0565 | 61.3242 | 54.2937 |
| `diff-gjson` | 57.2233 | 57.9491 | 61.5549 |
| `diff-ky` | 59.4255 | 61.8726 | 68.3551 |
| `diff-logrus` | 54.586 | 49.8799 | 58 |
| `diff-pluggy` | 68.3948 | 67.533 | 74.7176 |
| `diff-requests` | 54.5463 | 54.4525 | 58.935 |
| `diff-rich` | 47.4225 | 57.3389 | 48.3595 |
| `diff-ripgrep` | 52.6126 | 59.0047 | 51.1267 |
| `diff-starlette` | 46.1467 | 50.0545 | 44.4245 |
| `diff-ws` | 44.0076 | 58.1112 | 56.4589 |

## Every item: tokens from the cache after the first request in percent

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 87.8318 | 94.181 | 85.2354 |
| `diff-click` | 86.0098 | 91.482 | 92.0339 |
| `diff-fd` | 92.2723 | 89.4682 | 90.712 |
| `diff-flask` | 91.4399 | 93.4909 | 91.4306 |
| `diff-gjson` | 85.3162 | 87.4638 | 88.3456 |
| `diff-ky` | 92.6068 | 92.1148 | 93.739 |
| `diff-logrus` | 86.7389 | 81.7533 | 87.3301 |
| `diff-pluggy` | 93.7733 | 91.0021 | 93.6199 |
| `diff-requests` | 86.6522 | 86.506 | 89.018 |
| `diff-rich` | 90.2286 | 91.5403 | 93.6632 |
| `diff-ripgrep` | 90.8833 | 90.8875 | 91.7033 |
| `diff-starlette` | 75.2172 | 76.8476 | 80.0495 |
| `diff-ws` | 79.0426 | 83.9497 | 87.9336 |

## Every item: cache breaks

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 0 | 0 | 0 |
| `diff-click` | 0 | 0 | 0 |
| `diff-fd` | 0 | 0 | 0 |
| `diff-flask` | 0 | 0 | 0 |
| `diff-gjson` | 0 | 0 | 0 |
| `diff-ky` | 0 | 0 | 0 |
| `diff-logrus` | 0 | 0 | 0 |
| `diff-pluggy` | 0 | 0 | 0 |
| `diff-requests` | 0 | 0 | 0 |
| `diff-rich` | 0 | 0 | 0 |
| `diff-ripgrep` | 0 | 0 | 0 |
| `diff-starlette` | 0 | 0 | 0 |
| `diff-ws` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 100 | 100 | 100 |
| `diff-click` | 100 | 100 | 100 |
| `diff-fd` | 100 | 100 | 100 |
| `diff-flask` | 100 | 80 | 100 |
| `diff-gjson` | 100 | 100 | 100 |
| `diff-ky` | 80 | 100 | 100 |
| `diff-logrus` | 100 | 100 | 100 |
| `diff-pluggy` | 100 | 100 | 100 |
| `diff-requests` | 100 | 100 | 100 |
| `diff-rich` | 100 | 100 | 100 |
| `diff-ripgrep` | 100 | 100 | 100 |
| `diff-starlette` | 100 | 100 | 100 |
| `diff-ws` | 100 | 100 | 100 |

## Every item: facts kept in the answer in percent

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 100 | 100 | 100 |
| `diff-click` | 100 | 100 | 100 |
| `diff-fd` | 100 | 100 | 100 |
| `diff-flask` | 100 | 100 | 100 |
| `diff-gjson` | 100 | 100 | 100 |
| `diff-ky` | 100 | 100 | 100 |
| `diff-logrus` | 100 | 100 | 100 |
| `diff-pluggy` | 100 | 100 | 100 |
| `diff-requests` | 100 | 100 | 100 |
| `diff-rich` | 100 | 100 | 100 |
| `diff-ripgrep` | 100 | 100 | 100 |
| `diff-starlette` | 100 | 100 | 100 |
| `diff-ws` | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | no data | no data | no data |
| `diff-click` | no data | no data | no data |
| `diff-fd` | no data | no data | no data |
| `diff-flask` | no data | no data | no data |
| `diff-gjson` | no data | no data | no data |
| `diff-ky` | no data | no data | no data |
| `diff-logrus` | no data | no data | no data |
| `diff-pluggy` | no data | no data | no data |
| `diff-requests` | no data | no data | no data |
| `diff-rich` | no data | no data | no data |
| `diff-ripgrep` | no data | no data | no data |
| `diff-starlette` | no data | no data | no data |
| `diff-ws` | no data | no data | no data |

## Every item: time to the first answer in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 7,686 | 8,863 | 8,347 |
| `diff-click` | 4,548 | 4,461 | 4,305 |
| `diff-fd` | 9,921 | 9,782 | 9,851 |
| `diff-flask` | 8,476 | 8,237 | 6,769 |
| `diff-gjson` | 9,467 | 10,026 | 13,250 |
| `diff-ky` | 7,888 | 8,855 | 6,899 |
| `diff-logrus` | 7,467 | 5,843 | 8,260 |
| `diff-pluggy` | 9,514 | 11,120 | 10,192 |
| `diff-requests` | 8,274 | 7,878 | 9,861 |
| `diff-rich` | 4,836 | 7,257 | 5,903 |
| `diff-ripgrep` | 5,495 | 7,600 | 5,038 |
| `diff-starlette` | 6,546 | 7,267 | 5,765 |
| `diff-ws` | 5,914 | 7,285 | 7,448 |

## Every item: time in tools in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 180.6 | 835.2 | 195 |
| `diff-click` | 68 | 274.6 | 80.6 |
| `diff-fd` | 75.2 | 2,689 | 73.6 |
| `diff-flask` | 281 | 690 | 122.2 |
| `diff-gjson` | 96.8 | 420.8 | 123.6 |
| `diff-ky` | 92.8 | 443.2 | 668 |
| `diff-logrus` | 61.8 | 207.4 | 122.6 |
| `diff-pluggy` | 215.4 | 267.4 | 187.2 |
| `diff-requests` | 113.2 | 230.6 | 194.6 |
| `diff-rich` | 74.6 | 324.2 | 81.2 |
| `diff-ripgrep` | 61.4 | 247.6 | 113.6 |
| `diff-starlette` | 102 | 1,034 | 42 |
| `diff-ws` | 77.4 | 601.2 | 119 |

## Every item: steps

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 3.4 | 4.4 | 3 |
| `diff-click` | 2 | 2 | 2 |
| `diff-fd` | 2.8 | 2.6 | 3 |
| `diff-flask` | 2.8 | 2.8 | 2.4 |
| `diff-gjson` | 2.8 | 2.8 | 3.2 |
| `diff-ky` | 2.8 | 3.2 | 3.8 |
| `diff-logrus` | 2.6 | 2.4 | 2.8 |
| `diff-pluggy` | 4.4 | 4.4 | 4.8 |
| `diff-requests` | 2.6 | 2.6 | 3.2 |
| `diff-rich` | 2 | 2.6 | 2 |
| `diff-ripgrep` | 2.4 | 2.8 | 2.2 |
| `diff-starlette` | 2.2 | 2.4 | 2 |
| `diff-ws` | 2 | 2.8 | 2.6 |

## Every item: tool calls

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 2.4 | 3.4 | 2.4 |
| `diff-click` | 1 | 1 | 1 |
| `diff-fd` | 1.8 | 1.6 | 2 |
| `diff-flask` | 1.8 | 1.8 | 1.4 |
| `diff-gjson` | 1.8 | 1.8 | 2.2 |
| `diff-ky` | 1.8 | 2.2 | 2.8 |
| `diff-logrus` | 1.8 | 1.6 | 1.8 |
| `diff-pluggy` | 3.4 | 3.4 | 3.8 |
| `diff-requests` | 1.8 | 1.6 | 2.2 |
| `diff-rich` | 1 | 1.6 | 1 |
| `diff-ripgrep` | 1.6 | 2 | 1.2 |
| `diff-starlette` | 1.2 | 1.4 | 1 |
| `diff-ws` | 1 | 1.8 | 1.6 |

## Every item: commands that asked the internet

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 0 | 0 | 0 |
| `diff-click` | 0 | 0 | 0 |
| `diff-fd` | 0 | 0 | 0 |
| `diff-flask` | 0 | 0 | 0 |
| `diff-gjson` | 0 | 0.2 | 0 |
| `diff-ky` | 0 | 0 | 0.2 |
| `diff-logrus` | 0 | 0 | 0 |
| `diff-pluggy` | 0 | 0 | 0 |
| `diff-requests` | 0 | 0 | 0 |
| `diff-rich` | 0 | 0 | 0 |
| `diff-ripgrep` | 0 | 0 | 0 |
| `diff-starlette` | 0 | 0 | 0 |
| `diff-ws` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 23,176 | 21,557 | 23,686 |
| `diff-click` | 20,464 | 19,098 | 18,972 |
| `diff-fd` | 20,423 | 20,689 | 21,280 |
| `diff-flask` | 20,126 | 19,815 | 19,714 |
| `diff-gjson` | 22,382 | 21,760 | 22,030 |
| `diff-ky` | 20,972 | 21,851 | 21,924 |
| `diff-logrus` | 22,500 | 22,675 | 22,421 |
| `diff-pluggy` | 22,827 | 23,470 | 23,936 |
| `diff-requests` | 21,503 | 21,549 | 21,466 |
| `diff-rich` | 19,357 | 20,267 | 18,640 |
| `diff-ripgrep` | 19,864 | 20,514 | 19,252 |
| `diff-starlette` | 24,317 | 25,035 | 22,102 |
| `diff-ws` | 22,431 | 24,385 | 21,053 |

## Every item: cached input tokens

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 44,674 | 64,552 | 39,925 |
| `diff-click` | 17,449 | 17,449 | 17,449 |
| `diff-fd` | 33,680 | 28,872 | 37,518 |
| `diff-flask` | 34,023 | 32,776 | 25,237 |
| `diff-gjson` | 34,089 | 34,146 | 42,619 |
| `diff-ky` | 35,008 | 44,961 | 56,914 |
| `diff-logrus` | 32,083 | 27,037 | 35,552 |
| `diff-pluggy` | 74,873 | 74,176 | 83,959 |
| `diff-requests` | 30,239 | 30,145 | 43,326 |
| `diff-rich` | 17,454 | 29,119 | 17,454 |
| `diff-ripgrep` | 25,972 | 33,375 | 21,216 |
| `diff-starlette` | 22,170 | 27,639 | 17,641 |
| `diff-ws` | 17,502 | 35,323 | 29,233 |

## Every item: output tokens

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 1,044 | 1,479 | 1,302 |
| `diff-click` | 433.6 | 382.8 | 399.8 |
| `diff-fd` | 1,054 | 709.6 | 1,026 |
| `diff-flask` | 838.4 | 786 | 678.8 |
| `diff-gjson` | 1,374 | 1,299 | 1,596 |
| `diff-ky` | 859.8 | 975.2 | 1,032 |
| `diff-logrus` | 790.4 | 734.2 | 873.6 |
| `diff-pluggy` | 1,392 | 1,647 | 1,580 |
| `diff-requests` | 896.6 | 813.6 | 1,097 |
| `diff-rich` | 447.2 | 702.6 | 573.8 |
| `diff-ripgrep` | 481.6 | 702.4 | 465.2 |
| `diff-starlette` | 680.4 | 768.4 | 600.4 |
| `diff-ws` | 637.8 | 932.6 | 753.2 |

## Every item: thinking tokens

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 251.8 | 363 | 270.4 |
| `diff-click` | 105.2 | 85 | 77.4 |
| `diff-fd` | 551.8 | 265 | 490 |
| `diff-flask` | 240.4 | 196.6 | 227 |
| `diff-gjson` | 490 | 507.8 | 611.2 |
| `diff-ky` | 287.8 | 363 | 260.8 |
| `diff-logrus` | 252.4 | 258.6 | 305 |
| `diff-pluggy` | 373.6 | 595.2 | 439.4 |
| `diff-requests` | 355.6 | 296.6 | 376.6 |
| `diff-rich` | 107.6 | 236.6 | 176.6 |
| `diff-ripgrep` | 63.4 | 229.4 | 70.4 |
| `diff-starlette` | 224.2 | 289.2 | 198.2 |
| `diff-ws` | 157.8 | 342.4 | 221.2 |

## Every item: right answer

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-click` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-fd` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-flask` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-gjson` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-ky` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-logrus` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-pluggy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-requests` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-rich` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-ripgrep` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-starlette` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-ws` | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: answer names the fact

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 4 of 5 | 2 of 5 | 2 of 5 |
| `diff-click` | 2 of 5 | 3 of 5 | 5 of 5 |
| `diff-fd` | 5 of 5 | 5 of 5 | 4 of 5 |
| `diff-flask` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-gjson` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-ky` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-logrus` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-pluggy` | 4 of 5 | 5 of 5 | 5 of 5 |
| `diff-requests` | 5 of 5 | 4 of 5 | 5 of 5 |
| `diff-rich` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-ripgrep` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-starlette` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-ws` | 5 of 5 | 4 of 5 | 5 of 5 |

## Every item: nothing false beside the answer

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-click` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-fd` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-flask` | 4 of 5 | 5 of 5 | 5 of 5 |
| `diff-gjson` | 1 of 5 | 1 of 5 | 1 of 5 |
| `diff-ky` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-logrus` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-pluggy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-requests` | 5 of 5 | 5 of 5 | 4 of 5 |
| `diff-rich` | 5 of 5 | 5 of 5 | 4 of 5 |
| `diff-ripgrep` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-starlette` | 5 of 5 | 5 of 5 | 5 of 5 |
| `diff-ws` | 5 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
