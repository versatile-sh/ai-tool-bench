# Reviewing a change that difftastic shows by structure

**The idea.** Let the agent review a change that is not committed yet, and show it with git diff, with difftastic, or without the lines around the change.

**Question.** When git shows a change through difftastic, does finding a slip in it get cheaper, and is the slip still found?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 reviews of a real change with one slip in it, each in five wordings |
| **Runs** | 10 per job and side, 390 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | We put one slip into each change for this test, so an answer from memory is wrong. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the slip that we put in, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen real changes in Python, Go, JavaScript, TypeScript and Rust, one in each project, with one agent, one model and one effort. difftastic was made for people who read a change on a screen, not for agents, and it often writes more text than git diff. We chose changes that move code to another indentation, because that is where a structural diff can leave out lines and git diff cannot; in other changes it has less to offer. Every request asks for one slip that we put in, and says roughly where it is. An agent sees difftastic only when somebody sets it as the diff of git, and it can open the changed files on every side. Version tested: difftastic 0.72.0. The computer was busy at times: all times of 7 of 130 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 23 of 130 rounds, because the processors were at work right before. Everything else of these rounds counts. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| git-diff (the reference) | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 119 of 130 (91.5%, interval 85.5% to 95.2%); nothing false beside the answer: 119 of 130 (91.5%, interval 85.5% to 95.2%) | 1.2766 | the reference | 106,520 | the reference | 96,853 | the reference | 33,176 | the reference | 63,906 | the reference | 7,722 | the reference | 35.8 | the reference | 20.8 | the reference | 55.29 | the reference | 88.01 | the reference | 0 | the reference | 97.69 | the reference | 100 | the reference | no data | no data | 95,740 | the reference | 1,524 | the reference | 35.8 | the reference | 23.5 | the reference | 0 | the reference | 280,156 | the reference | 444,735 | the reference | 11,163 | the reference | 3,484 | the reference |
| difftastic | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 116 of 130 (89.2%, interval 82.7% to 93.5%); nothing false beside the answer: 120 of 130 (92.3%, interval 86.4% to 95.8%) | 1.3001 | +1.8% (-1.2% to +5.6%) | 122,288 | +15.4% (+4.2% to +29.0%) | 106,075 | +10.3% (-0.4% to +26.4%) | 36,045 | +8.8% (+0.4% to +26.5%) | 70,226 | +11.1% (-2.3% to +27.9%) | 7,392 | -4.2% (-12.3% to +1.4%) | 38 | +6.2% (-1.5% to +18.4%) | 23.3 | +12.9% (+1.1% to +35.7%) | 58.31 | +5.5% (+0.2% to +14.1%) | 88.63 | +0.7% (-0.6% to +2.7%) | 0 | none in most jobs | 98.46 | +0.8% (-4.1% to +5.8%) | 100 | 0.0% (0.0% to 0.0%) | no data | no data | 108,841 | +13.6% (+0.2% to +25.1%) | 7,886 | +240.5% (+114.9% to +430.7%) | 38 | +6.2% (-1.5% to +18.4%) | 25.4 | +9.2% (-3.7% to +32.3%) | 0.1 | none in most jobs | 282,692 | +0.9% (-1.3% to +3.4%) | 484,058 | +9.8% (-4.9% to +36.2%) | 12,112 | +9.5% (-1.5% to +25.6%) | 4,167 | +27.1% (+3.1% to +70.1%) |
| git-diff-no-context | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 124 of 130 (95.4%, interval 90.3% to 97.9%); nothing false beside the answer: 119 of 130 (91.5%, interval 85.5% to 95.2%) | 1.2674 | -0.9% (-3.2% to +1.9%) | 118,783 | +8.5% (-0.4% to +24.0%) | 102,625 | +4.9% (-2.5% to +11.7%) | 34,321 | +1.9% (-9.3% to +11.4%) | 68,632 | +7.0% (-2.1% to +14.3%) | 7,353 | -4.6% (-16.6% to +3.6%) | 36.9 | +1.9% (-6.1% to +9.9%) | 22.5 | +6.4% (-6.0% to +19.9%) | 56.74 | +2.4% (-2.6% to +8.2%) | 89.56 | +1.8% (-0.8% to +3.6%) | 0 | none in most jobs | 100 | +2.6% (-0.1% to +6.6%) | 100 | 0.0% (0.0% to 0.0%) | no data | no data | 111,690 | +13.3% (+4.0% to +31.2%) | 10,012 | +37.3% (-4.2% to +168.3%) | 36.9 | +1.9% (-6.1% to +9.9%) | 24.4 | +1.7% (-9.1% to +13.8%) | 0.2 | none in most jobs | 275,962 | -1.6% (-3.4% to +1.0%) | 467,327 | +1.6% (-12.1% to +16.7%) | 11,697 | +3.9% (-5.5% to +10.0%) | 3,621 | +4.9% (-2.8% to +26.8%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, git-diff. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

**Use of the tool.** 130 of 130 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls, which counts each `git diff` that shows the changed lines, because git starts the tool for it, and no `git show` or `git log -p`, because git does not: difft ran in 130 sessions, and in 130 of them for more than its help or its version.

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 116 of 130 (89.2%, interval 82.7% to 93.5%), against 119 of 130 (91.5%, interval 85.5% to 95.2%); difference -2.3 points, 95% interval -9.8 to +5.2: not asked
- nothing false beside the answer: 120 of 130 (92.3%, interval 86.4% to 95.8%), against 119 of 130 (91.5%, interval 85.5% to 95.2%); difference +0.8 points, 95% interval -4.4 to +6.1: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically +1.8%; 95% interval: -1.2% to +5.6%

**Evidence against it, or that weakens it**

- better in 5 items, worse in 7, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.7744
- time waiting for the model in ms: +10.3% (-0.4% to +26.4%), not proven
- requests: +6.2% (-1.5% to +18.4%), not proven
- time in tools in ms: +240.5% (+114.9% to +430.7%), slower
- tool calls: +9.2% (-3.7% to +32.3%), not proven
- fresh input tokens: +0.9% (-1.3% to +3.4%), not proven
- cached input tokens: +9.8% (-4.9% to +36.2%), not proven
- output tokens: +9.5% (-1.5% to +25.6%), not proven
- thinking tokens: +27.1% (+3.1% to +70.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2400 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -8.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### git-diff-no-context vs git-diff

**Second question.**

**Thesis.** The review of a change costs less when git diff leaves out the lines around it.

**Verdict: saving not proven.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 124 of 130 (95.4%, interval 90.3% to 97.9%), against 119 of 130 (91.5%, interval 85.5% to 95.2%); difference +3.8 points, 95% interval -3.8 to +11.5: not asked
- nothing false beside the answer: 119 of 130 (91.5%, interval 85.5% to 95.2%), against 119 of 130 (91.5%, interval 85.5% to 95.2%); difference 0.0 points, 95% interval -6.0 to +6.0: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -0.9%; 95% interval: -3.2% to +1.9%
- better in 7 items, worse in 3, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 10 items at least this unevenly with probability 0.3438

**Evidence against it, or that weakens it**

- time waiting for the model in ms: +4.9% (-2.5% to +11.7%), not proven
- requests: +1.9% (-6.1% to +9.9%), not proven
- time in tools in ms: +37.3% (-4.2% to +168.3%), not proven
- tool calls: +1.7% (-9.1% to +13.8%), not proven
- fresh input tokens: -1.6% (-3.4% to +1.0%), not proven
- cached input tokens: +1.6% (-12.1% to +16.7%), not proven
- output tokens: +3.9% (-5.5% to +10.0%), not proven
- thinking tokens: +4.9% (-2.8% to +26.8%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.4336 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.6875

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -6.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### difftastic vs git-diff-no-context

**Second question.**

**Thesis.** The review through difftastic costs less than the one without the lines around the change.

**Verdict: saving not proven.**

**Use of the tool.** 130 of 130 runs used the tool; all runs are counted here. Source: recording.json of this case, field program_calls, which counts each `git diff` that shows the changed lines, because git starts the tool for it, and no `git show` or `git log -p`, because git does not: difft ran in 130 sessions, and in 130 of them for more than its help or its version.

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 116 of 130 (89.2%, interval 82.7% to 93.5%), against 124 of 130 (95.4%, interval 90.3% to 97.9%); difference -6.2 points, 95% interval -13.4 to +1.1: not asked
- nothing false beside the answer: 120 of 130 (92.3%, interval 86.4% to 95.8%), against 119 of 130 (91.5%, interval 85.5% to 95.2%); difference +0.8 points, 95% interval -4.4 to +6.1: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically +2.8%; 95% interval: -0.3% to +7.5%

**Evidence against it, or that weakens it**

- better in 4 items, worse in 5, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 1.0000
- 4 of 13 items changed by less than that; the median change is -0.2%
- time waiting for the model in ms: +5.2% (-5.0% to +17.4%), not proven
- requests: +4.2% (-6.3% to +17.8%), not proven
- time in tools in ms: +100.8% (-16.4% to +285.0%), not proven
- tool calls: +7.4% (-8.3% to +27.9%), not proven
- fresh input tokens: +2.5% (-0.3% to +5.9%), not proven
- cached input tokens: +8.1% (-9.9% to +31.3%), not proven
- output tokens: +5.4% (-5.0% to +17.5%), not proven
- thinking tokens: +21.3% (+3.9% to +58.3%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.1125 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -9.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| difftastic vs git-diff | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| difftastic vs git-diff | answer names the fact | 119 of 130 (91.5%, interval 85.5% to 95.2%) | 116 of 130 (89.2%, interval 82.7% to 93.5%) | -2.3 points, 95% interval -9.8 to +5.2 | 2 / 2 / 9 | 0.5488 | **not asked** |
| difftastic vs git-diff | nothing false beside the answer | 119 of 130 (91.5%, interval 85.5% to 95.2%) | 120 of 130 (92.3%, interval 86.4% to 95.8%) | +0.8 points, 95% interval -4.4 to +6.1 | 2 / 1 / 10 | 1.0000 | **not asked** |
| git-diff-no-context vs git-diff | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| git-diff-no-context vs git-diff | answer names the fact | 119 of 130 (91.5%, interval 85.5% to 95.2%) | 124 of 130 (95.4%, interval 90.3% to 97.9%) | +3.8 points, 95% interval -3.8 to +11.5 | 4 / 2 / 7 | 0.2668 | **not asked** |
| git-diff-no-context vs git-diff | nothing false beside the answer | 119 of 130 (91.5%, interval 85.5% to 95.2%) | 119 of 130 (91.5%, interval 85.5% to 95.2%) | 0.0 points, 95% interval -6.0 to +6.0 | 1 / 3 / 9 | 1.0000 | **not asked** |
| difftastic vs git-diff-no-context | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| difftastic vs git-diff-no-context | answer names the fact | 124 of 130 (95.4%, interval 90.3% to 97.9%) | 116 of 130 (89.2%, interval 82.7% to 93.5%) | -6.2 points, 95% interval -13.4 to +1.1 | 1 / 5 / 7 | 0.0386 | **not asked** |
| difftastic vs git-diff-no-context | nothing false beside the answer | 119 of 130 (91.5%, interval 85.5% to 95.2%) | 120 of 130 (92.3%, interval 86.4% to 95.8%) | +0.8 points, 95% interval -4.4 to +6.1 | 4 / 2 / 7 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| difftastic vs git-diff | cost in dollars | 1.2766 | 1.3001 | +1.8% | +1.8% | +1.8% | -1.2% to +5.6% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| difftastic vs git-diff | total time in ms | 106,520 | 122,288 | +14.8% | +12.4% | +15.4% | +4.2% to +29.0% | 3 / 9 / 1 | 0.1460 | 0 | not asked |
| difftastic vs git-diff | time waiting for the model in ms | 96,853 | 106,075 | +9.5% | +0.4% | +10.3% | -0.4% to +26.4% | 4 / 6 / 3 | 0.7539 | 0 | not proven |
| difftastic vs git-diff | time waiting for the first token in ms | 33,176 | 36,045 | +8.6% | +2.2% | +8.8% | +0.4% to +26.5% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| difftastic vs git-diff | time of the model at work in ms | 63,906 | 70,226 | +9.9% | +4.5% | +11.1% | -2.3% to +27.9% | 4 / 7 / 2 | 0.5488 | 0 | not asked |
| difftastic vs git-diff | rest of the time in ms | 7,722 | 7,392 | -4.3% | -1.7% | -4.2% | -12.3% to +1.4% | 8 / 3 / 2 | 0.2266 | 0 | not asked |
| difftastic vs git-diff | requests | 35.8 | 38 | +6.1% | +2.3% | +6.2% | -1.5% to +18.4% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| difftastic vs git-diff | reasoning calls | 20.8 | 23.3 | +12.0% | +6.7% | +12.9% | +1.1% to +35.7% | 2 / 7 / 4 | 0.1797 | 0 | not asked |
| difftastic vs git-diff | tokens from the cache in percent | 55.29 | 58.31 | +5.5% | +1.9% | +5.5% | +0.2% to +14.1% | 8 / 4 / 1 | 0.3877 | 0 | not asked |
| difftastic vs git-diff | tokens from the cache after the first request in percent | 88.01 | 88.63 | +0.7% | -0.4% | +0.7% | -0.6% to +2.7% | 4 / 3 / 6 | 1.0000 | 0 | not asked |
| difftastic vs git-diff | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| difftastic vs git-diff | facts kept in what the agent read in percent | 97.69 | 98.46 | +0.8% | 0.0% | +0.8% | -4.1% to +5.8% | 2 / 1 / 10 | 1.0000 | 0 | not asked |
| difftastic vs git-diff | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| difftastic vs git-diff | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| difftastic vs git-diff | time to the first answer in ms | 95,740 | 108,841 | +13.7% | +21.0% | +13.6% | +0.2% to +25.1% | 3 / 10 / 0 | 0.0923 | 0 | not asked |
| difftastic vs git-diff | time in tools in ms | 1,524 | 7,886 | +417.5% | +274.5% | +240.5% | +114.9% to +430.7% | 0 / 13 / 0 | 0.0002 | 0 | slower |
| difftastic vs git-diff | steps | 35.8 | 38 | +6.1% | +2.3% | +6.2% | -1.5% to +18.4% | 4 / 7 / 2 | 0.5488 | 0 | not asked |
| difftastic vs git-diff | tool calls | 23.5 | 25.4 | +8.1% | 0.0% | +9.2% | -3.7% to +32.3% | 3 / 5 / 5 | 0.7266 | 0 | not proven |
| difftastic vs git-diff | commands that asked the internet | 0 | 0.1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| difftastic vs git-diff | fresh input tokens | 280,156 | 282,692 | +0.9% | +1.7% | +0.9% | -1.3% to +3.4% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| difftastic vs git-diff | cached input tokens | 444,735 | 484,058 | +8.8% | +3.4% | +9.8% | -4.9% to +36.2% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| difftastic vs git-diff | output tokens | 11,163 | 12,112 | +8.5% | +1.8% | +9.5% | -1.5% to +25.6% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| difftastic vs git-diff | thinking tokens | 3,484 | 4,167 | +19.6% | +21.9% | +27.1% | +3.1% to +70.1% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| git-diff-no-context vs git-diff | cost in dollars | 1.2766 | 1.2674 | -0.7% | -1.3% | -0.9% | -3.2% to +1.9% | 7 / 3 / 3 | 0.3438 | 0 | not proven |
| git-diff-no-context vs git-diff | total time in ms | 106,520 | 118,783 | +11.5% | +5.3% | +8.5% | -0.4% to +24.0% | 2 / 11 / 0 | 0.0225 | 0 | not asked |
| git-diff-no-context vs git-diff | time waiting for the model in ms | 96,853 | 102,625 | +6.0% | +5.5% | +4.9% | -2.5% to +11.7% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| git-diff-no-context vs git-diff | time waiting for the first token in ms | 33,176 | 34,321 | +3.5% | +7.8% | +1.9% | -9.3% to +11.4% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| git-diff-no-context vs git-diff | time of the model at work in ms | 63,906 | 68,632 | +7.4% | +6.6% | +7.0% | -2.1% to +14.3% | 2 / 11 / 0 | 0.0225 | 0 | not asked |
| git-diff-no-context vs git-diff | rest of the time in ms | 7,722 | 7,353 | -4.8% | +0.3% | -4.6% | -16.6% to +3.6% | 5 / 4 / 4 | 1.0000 | 0 | not asked |
| git-diff-no-context vs git-diff | requests | 35.8 | 36.9 | +3.1% | +3.4% | +1.9% | -6.1% to +9.9% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| git-diff-no-context vs git-diff | reasoning calls | 20.8 | 22.5 | +8.2% | +11.1% | +6.4% | -6.0% to +19.9% | 4 / 8 / 1 | 0.3877 | 0 | not asked |
| git-diff-no-context vs git-diff | tokens from the cache in percent | 55.29 | 56.74 | +2.6% | +2.3% | +2.4% | -2.6% to +8.2% | 7 / 4 / 2 | 0.5488 | 0 | not asked |
| git-diff-no-context vs git-diff | tokens from the cache after the first request in percent | 88.01 | 89.56 | +1.8% | +1.9% | +1.8% | -0.8% to +3.6% | 9 / 1 / 3 | 0.0215 | 0 | not asked |
| git-diff-no-context vs git-diff | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| git-diff-no-context vs git-diff | facts kept in what the agent read in percent | 97.69 | 100 | +2.4% | 0.0% | +2.6% | -0.1% to +6.6% | 2 / 0 / 11 | 0.5000 | 0 | not asked |
| git-diff-no-context vs git-diff | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| git-diff-no-context vs git-diff | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| git-diff-no-context vs git-diff | time to the first answer in ms | 95,740 | 111,690 | +16.7% | +7.5% | +13.3% | +4.0% to +31.2% | 2 / 11 / 0 | 0.0225 | 0 | not asked |
| git-diff-no-context vs git-diff | time in tools in ms | 1,524 | 10,012 | +557.0% | +15.1% | +37.3% | -4.2% to +168.3% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| git-diff-no-context vs git-diff | steps | 35.8 | 36.9 | +3.1% | +3.4% | +1.9% | -6.1% to +9.9% | 4 / 7 / 2 | 0.5488 | 0 | not asked |
| git-diff-no-context vs git-diff | tool calls | 23.5 | 24.4 | +3.8% | 0.0% | +1.7% | -9.1% to +13.8% | 4 / 6 / 3 | 0.7539 | 0 | not proven |
| git-diff-no-context vs git-diff | commands that asked the internet | 0 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| git-diff-no-context vs git-diff | fresh input tokens | 280,156 | 275,962 | -1.5% | -2.0% | -1.6% | -3.4% to +1.0% | 8 / 3 / 2 | 0.2266 | 0 | not proven |
| git-diff-no-context vs git-diff | cached input tokens | 444,735 | 467,327 | +5.1% | +2.3% | +1.6% | -12.1% to +16.7% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| git-diff-no-context vs git-diff | output tokens | 11,163 | 11,697 | +4.8% | +6.1% | +3.9% | -5.5% to +10.0% | 3 / 9 / 1 | 0.1460 | 0 | not proven |
| git-diff-no-context vs git-diff | thinking tokens | 3,484 | 3,621 | +3.9% | +2.7% | +4.9% | -2.8% to +26.8% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| difftastic vs git-diff-no-context | cost in dollars | 1.2674 | 1.3001 | +2.6% | -0.2% | +2.8% | -0.3% to +7.5% | 4 / 5 / 4 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | total time in ms | 118,783 | 122,288 | +3.0% | +1.7% | +6.3% | -5.7% to +19.6% | 5 / 8 / 0 | 0.5811 | 0 | not asked |
| difftastic vs git-diff-no-context | time waiting for the model in ms | 102,625 | 106,075 | +3.4% | +1.2% | +5.2% | -5.0% to +17.4% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | time waiting for the first token in ms | 34,321 | 36,045 | +5.0% | +3.0% | +6.8% | -5.7% to +22.2% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | time of the model at work in ms | 68,632 | 70,226 | +2.3% | +8.7% | +3.9% | -5.6% to +16.1% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | rest of the time in ms | 7,353 | 7,392 | +0.5% | -2.0% | +0.5% | -5.9% to +11.7% | 8 / 4 / 1 | 0.3877 | 0 | not asked |
| difftastic vs git-diff-no-context | requests | 36.9 | 38 | +3.0% | 0.0% | +4.2% | -6.3% to +17.8% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | reasoning calls | 22.5 | 23.3 | +3.6% | 0.0% | +6.1% | -9.8% to +27.2% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | tokens from the cache in percent | 56.74 | 58.31 | +2.8% | +0.1% | +3.0% | -3.9% to +11.5% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | tokens from the cache after the first request in percent | 89.56 | 88.63 | -1.0% | -2.2% | -1.1% | -2.8% to +4.0% | 2 / 10 / 1 | 0.0386 | 0 | not asked |
| difftastic vs git-diff-no-context | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| difftastic vs git-diff-no-context | facts kept in what the agent read in percent | 100 | 98.46 | -1.5% | 0.0% | -1.7% | -3.4% to +0.5% | 0 / 1 / 12 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| difftastic vs git-diff-no-context | time to the first answer in ms | 111,690 | 108,841 | -2.6% | -2.2% | +0.2% | -11.8% to +14.0% | 7 / 6 / 0 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | time in tools in ms | 10,012 | 7,886 | -21.2% | +174.8% | +100.8% | -16.4% to +285.0% | 3 / 10 / 0 | 0.0923 | 0 | not proven |
| difftastic vs git-diff-no-context | steps | 36.9 | 38 | +3.0% | 0.0% | +4.2% | -6.3% to +17.8% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| difftastic vs git-diff-no-context | tool calls | 24.4 | 25.4 | +4.1% | 0.0% | +7.4% | -8.3% to +27.9% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | commands that asked the internet | 0.2 | 0.1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| difftastic vs git-diff-no-context | fresh input tokens | 275,962 | 282,692 | +2.4% | +1.1% | +2.5% | -0.3% to +5.9% | 2 / 7 / 4 | 0.1797 | 0 | not proven |
| difftastic vs git-diff-no-context | cached input tokens | 467,327 | 484,058 | +3.6% | 0.0% | +8.1% | -9.9% to +31.3% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| difftastic vs git-diff-no-context | output tokens | 11,697 | 12,112 | +3.5% | +6.3% | +5.4% | -5.0% to +17.5% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| difftastic vs git-diff-no-context | thinking tokens | 3,621 | 4,167 | +15.1% | +16.4% | +21.3% | +3.9% to +58.3% | 3 / 9 / 1 | 0.1460 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: difftastic vs git-diff

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| difftastic-repo | cost in dollars | 13 | 13 | 1.2766 | 1.3001 | +1.8% | +1.8% | -1.2% to +5.6% | not proven | not measured |
| difftastic-repo | total time in ms | 13 | 13 | 106,520 | 122,288 | +14.8% | +15.4% | +4.2% to +29.0% | not asked | not measured |
| difftastic-repo | time waiting for the model in ms | 13 | 13 | 96,853 | 106,075 | +9.5% | +10.3% | -0.4% to +26.4% | not proven | not measured |
| difftastic-repo | time waiting for the first token in ms | 13 | 13 | 33,176 | 36,045 | +8.6% | +8.8% | +0.4% to +26.5% | not asked | not measured |
| difftastic-repo | time of the model at work in ms | 13 | 13 | 63,906 | 70,226 | +9.9% | +11.1% | -2.3% to +27.9% | not asked | not measured |
| difftastic-repo | rest of the time in ms | 13 | 13 | 7,722 | 7,392 | -4.3% | -4.2% | -12.3% to +1.4% | not asked | not measured |
| difftastic-repo | requests | 13 | 13 | 35.8 | 38 | +6.1% | +6.2% | -1.5% to +18.4% | not proven | not measured |
| difftastic-repo | reasoning calls | 13 | 13 | 20.8 | 23.3 | +12.0% | +12.9% | +1.1% to +35.7% | not asked | not measured |
| difftastic-repo | tokens from the cache in percent | 13 | 13 | 55.29 | 58.31 | +5.5% | +5.5% | +0.2% to +14.1% | not asked | not measured |
| difftastic-repo | tokens from the cache after the first request in percent | 13 | 13 | 88.01 | 88.63 | +0.7% | +0.7% | -0.6% to +2.7% | not asked | not measured |
| difftastic-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| difftastic-repo | facts kept in what the agent read in percent | 13 | 13 | 97.69 | 98.46 | +0.8% | +0.8% | -4.1% to +5.8% | not asked | not measured |
| difftastic-repo | facts kept in the answer in percent | 13 | 13 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| difftastic-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| difftastic-repo | time to the first answer in ms | 13 | 13 | 95,740 | 108,841 | +13.7% | +13.6% | +0.2% to +25.1% | not asked | not measured |
| difftastic-repo | time in tools in ms | 13 | 13 | 1,524 | 7,886 | +417.5% | +240.5% | +114.9% to +430.7% | slower | not measured |
| difftastic-repo | steps | 13 | 13 | 35.8 | 38 | +6.1% | +6.2% | -1.5% to +18.4% | not asked | not measured |
| difftastic-repo | tool calls | 13 | 13 | 23.5 | 25.4 | +8.1% | +9.2% | -3.7% to +32.3% | not proven | not measured |
| difftastic-repo | commands that asked the internet | 13 | 13 | 0 | 0.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| difftastic-repo | fresh input tokens | 13 | 13 | 280,156 | 282,692 | +0.9% | +0.9% | -1.3% to +3.4% | not proven | not measured |
| difftastic-repo | cached input tokens | 13 | 13 | 444,735 | 484,058 | +8.8% | +9.8% | -4.9% to +36.2% | not proven | not measured |
| difftastic-repo | output tokens | 13 | 13 | 11,163 | 12,112 | +8.5% | +9.5% | -1.5% to +25.6% | not proven | not measured |
| difftastic-repo | thinking tokens | 13 | 13 | 3,484 | 4,167 | +19.6% | +27.1% | +3.1% to +70.1% | not proven | not measured |

## By group: git-diff-no-context vs git-diff

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| difftastic-repo | cost in dollars | 13 | 13 | 1.2766 | 1.2674 | -0.7% | -0.9% | -3.2% to +1.9% | not proven | not measured |
| difftastic-repo | total time in ms | 13 | 13 | 106,520 | 118,783 | +11.5% | +8.5% | -0.4% to +24.0% | not asked | not measured |
| difftastic-repo | time waiting for the model in ms | 13 | 13 | 96,853 | 102,625 | +6.0% | +4.9% | -2.5% to +11.7% | not proven | not measured |
| difftastic-repo | time waiting for the first token in ms | 13 | 13 | 33,176 | 34,321 | +3.5% | +1.9% | -9.3% to +11.4% | not asked | not measured |
| difftastic-repo | time of the model at work in ms | 13 | 13 | 63,906 | 68,632 | +7.4% | +7.0% | -2.1% to +14.3% | not asked | not measured |
| difftastic-repo | rest of the time in ms | 13 | 13 | 7,722 | 7,353 | -4.8% | -4.6% | -16.6% to +3.6% | not asked | not measured |
| difftastic-repo | requests | 13 | 13 | 35.8 | 36.9 | +3.1% | +1.9% | -6.1% to +9.9% | not proven | not measured |
| difftastic-repo | reasoning calls | 13 | 13 | 20.8 | 22.5 | +8.2% | +6.4% | -6.0% to +19.9% | not asked | not measured |
| difftastic-repo | tokens from the cache in percent | 13 | 13 | 55.29 | 56.74 | +2.6% | +2.4% | -2.6% to +8.2% | not asked | not measured |
| difftastic-repo | tokens from the cache after the first request in percent | 13 | 13 | 88.01 | 89.56 | +1.8% | +1.8% | -0.8% to +3.6% | not asked | not measured |
| difftastic-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| difftastic-repo | facts kept in what the agent read in percent | 13 | 13 | 97.69 | 100 | +2.4% | +2.6% | -0.1% to +6.6% | not asked | not measured |
| difftastic-repo | facts kept in the answer in percent | 13 | 13 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| difftastic-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| difftastic-repo | time to the first answer in ms | 13 | 13 | 95,740 | 111,690 | +16.7% | +13.3% | +4.0% to +31.2% | not asked | not measured |
| difftastic-repo | time in tools in ms | 13 | 13 | 1,524 | 10,012 | +557.0% | +37.3% | -4.2% to +168.3% | not proven | not measured |
| difftastic-repo | steps | 13 | 13 | 35.8 | 36.9 | +3.1% | +1.9% | -6.1% to +9.9% | not asked | not measured |
| difftastic-repo | tool calls | 13 | 13 | 23.5 | 24.4 | +3.8% | +1.7% | -9.1% to +13.8% | not proven | not measured |
| difftastic-repo | commands that asked the internet | 13 | 13 | 0 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| difftastic-repo | fresh input tokens | 13 | 13 | 280,156 | 275,962 | -1.5% | -1.6% | -3.4% to +1.0% | not proven | not measured |
| difftastic-repo | cached input tokens | 13 | 13 | 444,735 | 467,327 | +5.1% | +1.6% | -12.1% to +16.7% | not proven | not measured |
| difftastic-repo | output tokens | 13 | 13 | 11,163 | 11,697 | +4.8% | +3.9% | -5.5% to +10.0% | not proven | not measured |
| difftastic-repo | thinking tokens | 13 | 13 | 3,484 | 3,621 | +3.9% | +4.9% | -2.8% to +26.8% | not proven | not measured |

## By group: difftastic vs git-diff-no-context

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| difftastic-repo | cost in dollars | 13 | 13 | 1.2674 | 1.3001 | +2.6% | +2.8% | -0.3% to +7.5% | not proven | not measured |
| difftastic-repo | total time in ms | 13 | 13 | 118,783 | 122,288 | +3.0% | +6.3% | -5.7% to +19.6% | not asked | not measured |
| difftastic-repo | time waiting for the model in ms | 13 | 13 | 102,625 | 106,075 | +3.4% | +5.2% | -5.0% to +17.4% | not proven | not measured |
| difftastic-repo | time waiting for the first token in ms | 13 | 13 | 34,321 | 36,045 | +5.0% | +6.8% | -5.7% to +22.2% | not asked | not measured |
| difftastic-repo | time of the model at work in ms | 13 | 13 | 68,632 | 70,226 | +2.3% | +3.9% | -5.6% to +16.1% | not asked | not measured |
| difftastic-repo | rest of the time in ms | 13 | 13 | 7,353 | 7,392 | +0.5% | +0.5% | -5.9% to +11.7% | not asked | not measured |
| difftastic-repo | requests | 13 | 13 | 36.9 | 38 | +3.0% | +4.2% | -6.3% to +17.8% | not proven | not measured |
| difftastic-repo | reasoning calls | 13 | 13 | 22.5 | 23.3 | +3.6% | +6.1% | -9.8% to +27.2% | not asked | not measured |
| difftastic-repo | tokens from the cache in percent | 13 | 13 | 56.74 | 58.31 | +2.8% | +3.0% | -3.9% to +11.5% | not asked | not measured |
| difftastic-repo | tokens from the cache after the first request in percent | 13 | 13 | 89.56 | 88.63 | -1.0% | -1.1% | -2.8% to +4.0% | not asked | not measured |
| difftastic-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| difftastic-repo | facts kept in what the agent read in percent | 13 | 13 | 100 | 98.46 | -1.5% | -1.7% | -3.4% to +0.5% | not asked | not measured |
| difftastic-repo | facts kept in the answer in percent | 13 | 13 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| difftastic-repo | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| difftastic-repo | time to the first answer in ms | 13 | 13 | 111,690 | 108,841 | -2.6% | +0.2% | -11.8% to +14.0% | not asked | not measured |
| difftastic-repo | time in tools in ms | 13 | 13 | 10,012 | 7,886 | -21.2% | +100.8% | -16.4% to +285.0% | not proven | not measured |
| difftastic-repo | steps | 13 | 13 | 36.9 | 38 | +3.0% | +4.2% | -6.3% to +17.8% | not asked | not measured |
| difftastic-repo | tool calls | 13 | 13 | 24.4 | 25.4 | +4.1% | +7.4% | -8.3% to +27.9% | not proven | not measured |
| difftastic-repo | commands that asked the internet | 13 | 13 | 0.2 | 0.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| difftastic-repo | fresh input tokens | 13 | 13 | 275,962 | 282,692 | +2.4% | +2.5% | -0.3% to +5.9% | not proven | not measured |
| difftastic-repo | cached input tokens | 13 | 13 | 467,327 | 484,058 | +3.6% | +8.1% | -9.9% to +31.3% | not proven | not measured |
| difftastic-repo | output tokens | 13 | 13 | 11,697 | 12,112 | +3.5% | +5.4% | -5.0% to +17.5% | not proven | not measured |
| difftastic-repo | thinking tokens | 13 | 13 | 3,621 | 4,167 | +15.1% | +21.3% | +3.9% to +58.3% | not proven | not measured |

## Every item: cost in dollars

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 0.103738 | 0.107306 | 0.108885 |
| `diff-click` | 0.0856201 | 0.0819029 | 0.0820613 |
| `diff-fd` | 0.0979785 | 0.098523 | 0.0982585 |
| `diff-flask` | 0.0914477 | 0.0895592 | 0.0871565 |
| `diff-gjson` | 0.10491 | 0.103056 | 0.105506 |
| `diff-ky` | 0.0986113 | 0.100895 | 0.104811 |
| `diff-logrus` | 0.103436 | 0.0987631 | 0.0993003 |
| `diff-pluggy` | 0.114776 | 0.119539 | 0.120186 |
| `diff-requests` | 0.102889 | 0.0986361 | 0.0998964 |
| `diff-rich` | 0.0841822 | 0.0917794 | 0.0819976 |
| `diff-ripgrep` | 0.0858109 | 0.0942007 | 0.0847146 |
| `diff-starlette` | 0.10711 | 0.109041 | 0.0990662 |
| `diff-ws` | 0.0960704 | 0.106938 | 0.0955633 |

## Every item: total time in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 9,708 | 13,115 | 16,567 |
| `diff-click` | 4,288 | 4,485 | 4,412 |
| `diff-fd` | 9,991 | 12,070 | 10,340 |
| `diff-flask` | 8,062 | 7,798 | 6,389 |
| `diff-gjson` | 11,650 | 11,926 | 12,273 |
| `diff-ky` | 9,635 | 9,695 | 11,689 |
| `diff-logrus` | 7,986 | 7,437 | 8,092 |
| `diff-pluggy` | 12,970 | 14,585 | 14,374 |
| `diff-requests` | 8,818 | 8,056 | 9,481 |
| `diff-rich` | 5,456 | 7,647 | 5,872 |
| `diff-ripgrep` | 5,509 | 7,896 | 5,698 |
| `diff-starlette` | 6,556 | 8,576 | 6,104 |
| `diff-ws` | 5,891 | 9,003 | 7,493 |

## Every item: time waiting for the model in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 8,985 | 11,802 | 9,758 |
| `diff-click` | 3,684 | 3,650 | 3,757 |
| `diff-fd` | 9,378 | 8,664 | 9,653 |
| `diff-flask` | 7,092 | 6,543 | 5,701 |
| `diff-gjson` | 11,047 | 10,991 | 11,651 |
| `diff-ky` | 8,671 | 8,710 | 10,358 |
| `diff-logrus` | 7,214 | 6,517 | 7,344 |
| `diff-pluggy` | 12,131 | 13,762 | 13,593 |
| `diff-requests` | 8,146 | 7,336 | 8,652 |
| `diff-rich` | 4,740 | 6,547 | 5,161 |
| `diff-ripgrep` | 4,752 | 6,920 | 4,826 |
| `diff-starlette` | 5,853 | 6,806 | 5,451 |
| `diff-ws` | 5,162 | 7,826 | 6,720 |

## Every item: time waiting for the first token in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 3,417 | 4,206 | 2,942 |
| `diff-click` | 1,703 | 1,691 | 1,642 |
| `diff-fd` | 2,780 | 2,909 | 2,996 |
| `diff-flask` | 2,477 | 2,600 | 2,097 |
| `diff-gjson` | 2,670 | 2,629 | 2,973 |
| `diff-ky` | 3,199 | 2,999 | 3,676 |
| `diff-logrus` | 2,413 | 2,366 | 2,732 |
| `diff-pluggy` | 3,947 | 4,033 | 4,654 |
| `diff-requests` | 2,466 | 2,282 | 2,663 |
| `diff-rich` | 1,844 | 2,347 | 1,740 |
| `diff-ripgrep` | 2,281 | 3,196 | 2,304 |
| `diff-starlette` | 2,298 | 2,248 | 1,641 |
| `diff-ws` | 1,682 | 2,539 | 2,263 |

## Every item: time of the model at work in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 5,550 | 7,578 | 6,850 |
| `diff-click` | 1,983 | 1,968 | 2,114 |
| `diff-fd` | 6,596 | 5,744 | 6,674 |
| `diff-flask` | 4,649 | 3,956 | 3,640 |
| `diff-gjson` | 8,375 | 8,354 | 8,676 |
| `diff-ky` | 5,496 | 5,745 | 6,739 |
| `diff-logrus` | 4,807 | 4,149 | 4,605 |
| `diff-pluggy` | 8,222 | 9,752 | 8,972 |
| `diff-requests` | 5,684 | 5,067 | 6,019 |
| `diff-rich` | 2,968 | 4,268 | 3,489 |
| `diff-ripgrep` | 2,500 | 3,746 | 2,576 |
| `diff-starlette` | 3,584 | 4,585 | 3,820 |
| `diff-ws` | 3,494 | 5,313 | 4,456 |

## Every item: rest of the time in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 572 | 469.571 | 467 |
| `diff-click` | 523.286 | 606.857 | 527 |
| `diff-fd` | 488.286 | 485 | 544.286 |
| `diff-flask` | 795.714 | 698.857 | 508.857 |
| `diff-gjson` | 482.25 | 474 | 483.875 |
| `diff-ky` | 673.375 | 503.25 | 534.625 |
| `diff-logrus` | 689.125 | 689.5 | 610.25 |
| `diff-pluggy` | 537.375 | 503 | 552 |
| `diff-requests` | 539.25 | 525.25 | 536.125 |
| `diff-rich` | 540.875 | 572.375 | 530.125 |
| `diff-ripgrep` | 636.25 | 653 | 785.25 |
| `diff-starlette` | 588.375 | 563.125 | 592.25 |
| `diff-ws` | 655.75 | 648 | 681.75 |

## Every item: requests

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 3.4 | 4.1 | 2.9 |
| `diff-click` | 2 | 2 | 2 |
| `diff-fd` | 2.9 | 2.9 | 3 |
| `diff-flask` | 2.7 | 2.8 | 2.3 |
| `diff-gjson` | 2.8 | 2.7 | 3.1 |
| `diff-ky` | 3.1 | 3.2 | 3.7 |
| `diff-logrus` | 2.7 | 2.4 | 2.8 |
| `diff-pluggy` | 4.3 | 4.4 | 5 |
| `diff-requests` | 2.9 | 2.6 | 3.1 |
| `diff-rich` | 2.1 | 2.7 | 2 |
| `diff-ripgrep` | 2.4 | 3 | 2.4 |
| `diff-starlette` | 2.5 | 2.4 | 2.1 |
| `diff-ws` | 2 | 2.8 | 2.5 |

## Every item: reasoning calls

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 2.4 | 3 | 1.9 |
| `diff-click` | 0.9 | 1 | 1 |
| `diff-fd` | 1.8 | 1.8 | 2 |
| `diff-flask` | 1.5 | 1.6 | 1.3 |
| `diff-gjson` | 1.7 | 1.6 | 2.1 |
| `diff-ky` | 1.9 | 1.9 | 2.6 |
| `diff-logrus` | 1.8 | 1.5 | 1.9 |
| `diff-pluggy` | 2.5 | 2.7 | 3.1 |
| `diff-requests` | 1.6 | 1.6 | 1.8 |
| `diff-rich` | 1.1 | 1.7 | 1 |
| `diff-ripgrep` | 1.2 | 1.7 | 1.2 |
| `diff-starlette` | 1.4 | 1.4 | 1.1 |
| `diff-ws` | 1 | 1.8 | 1.5 |

## Every item: tokens from the cache in percent

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 65.4056 | 72.1352 | 57.5618 |
| `diff-click` | 46.6745 | 47.8186 | 47.7707 |
| `diff-fd` | 57.1582 | 58.0884 | 59.4187 |
| `diff-flask` | 55.3045 | 60.7314 | 52.5836 |
| `diff-gjson` | 57.6407 | 56.2397 | 61.6544 |
| `diff-ky` | 61.2801 | 61.7793 | 67.1701 |
| `diff-logrus` | 54.6621 | 50.5143 | 58.5764 |
| `diff-pluggy` | 67.5742 | 68.8869 | 74.9464 |
| `diff-requests` | 56.4088 | 54.0793 | 56.3301 |
| `diff-rich` | 49.2729 | 58.91 | 48.3566 |
| `diff-ripgrep` | 52.767 | 61.2344 | 52.6016 |
| `diff-starlette` | 50.1519 | 49.0842 | 46.009 |
| `diff-ws` | 44.4541 | 58.4674 | 54.6009 |

## Every item: tokens from the cache after the first request in percent

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 89.9995 | 92.7547 | 83.2364 |
| `diff-click` | 87.7541 | 91.6889 | 91.504 |
| `diff-fd` | 90.2126 | 89.412 | 91.5396 |
| `diff-flask` | 91.1003 | 93.9346 | 91.1585 |
| `diff-gjson` | 86.5988 | 87.1228 | 89.0358 |
| `diff-ky` | 92.7506 | 92.092 | 93.4093 |
| `diff-logrus` | 85.2169 | 83.9069 | 89.3444 |
| `diff-pluggy` | 92.2432 | 91.5945 | 94.0036 |
| `diff-requests` | 86.9043 | 85.3735 | 88.3012 |
| `diff-rich` | 91.0677 | 91.582 | 93.652 |
| `diff-ripgrep` | 91.5005 | 91.1494 | 92.1434 |
| `diff-starlette` | 78.374 | 76.7143 | 79.8541 |
| `diff-ws` | 80.3843 | 84.8721 | 87.0593 |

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
| `diff-logrus` | 90 | 100 | 100 |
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
| `diff-argparse` | 8,064 | 10,416 | 14,617 |
| `diff-click` | 4,262 | 4,458 | 4,386 |
| `diff-fd` | 9,953 | 12,042 | 10,314 |
| `diff-flask` | 7,046 | 6,780 | 6,366 |
| `diff-gjson` | 9,409 | 9,982 | 12,242 |
| `diff-ky` | 7,093 | 8,760 | 8,957 |
| `diff-logrus` | 7,964 | 6,638 | 8,068 |
| `diff-pluggy` | 10,331 | 12,135 | 12,524 |
| `diff-requests` | 8,791 | 7,368 | 9,452 |
| `diff-rich` | 5,427 | 7,614 | 5,843 |
| `diff-ripgrep` | 5,015 | 7,407 | 5,384 |
| `diff-starlette` | 6,525 | 7,944 | 6,077 |
| `diff-ws` | 5,862 | 7,298 | 7,461 |

## Every item: time in tools in ms

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 166 | 785.286 | 8,010 |
| `diff-click` | 86.7143 | 269.286 | 98 |
| `diff-fd` | 119.857 | 2,673 | 118 |
| `diff-flask` | 218.857 | 536.571 | 97.1429 |
| `diff-gjson` | 77.75 | 397.125 | 103.75 |
| `diff-ky` | 109 | 408.25 | 631.25 |
| `diff-logrus` | 77.5 | 199.875 | 108.125 |
| `diff-pluggy` | 210.125 | 243.625 | 199 |
| `diff-requests` | 158.625 | 195.5 | 328.25 |
| `diff-rich` | 66.625 | 286 | 76.5 |
| `diff-ripgrep` | 82.125 | 235.5 | 94.5 |
| `diff-starlette` | 85.625 | 1,180 | 51.25 |
| `diff-ws` | 65.125 | 476 | 96.125 |

## Every item: steps

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 3.4 | 4.1 | 2.9 |
| `diff-click` | 2 | 2 | 2 |
| `diff-fd` | 2.9 | 2.9 | 3 |
| `diff-flask` | 2.7 | 2.8 | 2.3 |
| `diff-gjson` | 2.8 | 2.7 | 3.1 |
| `diff-ky` | 3.1 | 3.2 | 3.7 |
| `diff-logrus` | 2.7 | 2.4 | 2.8 |
| `diff-pluggy` | 4.3 | 4.4 | 5 |
| `diff-requests` | 2.9 | 2.6 | 3.1 |
| `diff-rich` | 2.1 | 2.7 | 2 |
| `diff-ripgrep` | 2.4 | 3 | 2.4 |
| `diff-starlette` | 2.5 | 2.4 | 2.1 |
| `diff-ws` | 2 | 2.8 | 2.5 |

## Every item: tool calls

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 2.4 | 3.1 | 2.2 |
| `diff-click` | 1 | 1 | 1 |
| `diff-fd` | 1.9 | 1.9 | 2 |
| `diff-flask` | 1.7 | 1.8 | 1.3 |
| `diff-gjson` | 1.8 | 1.8 | 2.1 |
| `diff-ky` | 2.3 | 2.2 | 2.7 |
| `diff-logrus` | 1.9 | 1.5 | 1.9 |
| `diff-pluggy` | 3.4 | 3.4 | 4 |
| `diff-requests` | 2 | 1.6 | 2.1 |
| `diff-rich` | 1.1 | 1.7 | 1 |
| `diff-ripgrep` | 1.5 | 2.1 | 1.5 |
| `diff-starlette` | 1.5 | 1.5 | 1.1 |
| `diff-ws` | 1 | 1.8 | 1.5 |

## Every item: commands that asked the internet

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 0 | 0 | 0 |
| `diff-click` | 0 | 0 | 0 |
| `diff-fd` | 0 | 0 | 0 |
| `diff-flask` | 0 | 0 | 0 |
| `diff-gjson` | 0 | 0.1 | 0 |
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
| `diff-argparse` | 22,291 | 21,994 | 23,393 |
| `diff-click` | 19,997 | 19,050 | 19,085 |
| `diff-fd` | 20,924 | 21,377 | 20,981 |
| `diff-flask` | 20,000 | 19,635 | 19,608 |
| `diff-gjson` | 21,988 | 21,642 | 21,778 |
| `diff-ky` | 21,300 | 21,770 | 22,085 |
| `diff-logrus` | 22,992 | 22,192 | 21,944 |
| `diff-pluggy` | 23,341 | 23,918 | 23,998 |
| `diff-requests` | 22,319 | 21,810 | 21,330 |
| `diff-rich` | 19,294 | 20,373 | 18,642 |
| `diff-ripgrep` | 19,574 | 20,778 | 19,279 |
| `diff-starlette` | 24,144 | 24,561 | 22,546 |
| `diff-ws` | 21,991 | 23,593 | 21,293 |

## Every item: cached input tokens

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 44,900 | 58,384 | 36,753 |
| `diff-click` | 17,449 | 17,449 | 17,449 |
| `diff-fd` | 35,831 | 35,380 | 37,533 |
| `diff-flask` | 31,913 | 33,000 | 23,275 |
| `diff-gjson` | 34,053 | 32,146 | 40,172 |
| `diff-ky` | 41,811 | 44,182 | 55,595 |
| `diff-logrus` | 34,751 | 27,131 | 35,555 |
| `diff-pluggy` | 72,704 | 76,319 | 89,188 |
| `diff-requests` | 39,144 | 29,953 | 41,564 |
| `diff-rich` | 19,312 | 30,892 | 17,454 |
| `diff-ripgrep` | 25,559 | 37,657 | 25,212 |
| `diff-starlette` | 29,805 | 26,862 | 19,972 |
| `diff-ws` | 17,502 | 34,702 | 27,605 |

## Every item: output tokens

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 1,010 | 1,351 | 1,165 |
| `diff-click` | 389.6 | 396.6 | 398.6 |
| `diff-fd` | 1,071 | 948.9 | 1,059 |
| `diff-flask` | 826.8 | 773.2 | 640.5 |
| `diff-gjson` | 1,356 | 1,328 | 1,439 |
| `diff-ky` | 924.3 | 941.1 | 1,093 |
| `diff-logrus` | 800.2 | 729.2 | 797.8 |
| `diff-pluggy` | 1,416 | 1,625 | 1,530 |
| `diff-requests` | 971.1 | 841 | 1,043 |
| `diff-rich` | 508.3 | 720.9 | 569.3 |
| `diff-ripgrep` | 496.7 | 733.7 | 508.7 |
| `diff-starlette` | 756.3 | 812.1 | 689.3 |
| `diff-ws` | 636.3 | 910.7 | 764 |

## Every item: thinking tokens

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 255.9 | 336.5 | 262.9 |
| `diff-click` | 71.1 | 87.9 | 75.5 |
| `diff-fd` | 534.6 | 420.4 | 534.8 |
| `diff-flask` | 230.4 | 163.7 | 195.2 |
| `diff-gjson` | 531.2 | 539.6 | 546 |
| `diff-ky` | 274.7 | 334.9 | 297.1 |
| `diff-logrus` | 248.6 | 265.3 | 242.6 |
| `diff-pluggy` | 377.5 | 559.2 | 394.1 |
| `diff-requests` | 343.5 | 331.5 | 334.6 |
| `diff-rich` | 136.8 | 266.8 | 168.1 |
| `diff-ripgrep` | 76.7 | 220.6 | 69 |
| `diff-starlette` | 257.6 | 295.3 | 244.2 |
| `diff-ws` | 145.4 | 345.2 | 257.3 |

## Every item: right answer

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-click` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-fd` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-flask` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-gjson` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-ky` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-logrus` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-pluggy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-requests` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-rich` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-ripgrep` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-starlette` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-ws` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: answer names the fact

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 7 of 10 | 3 of 10 | 6 of 10 |
| `diff-click` | 6 of 10 | 7 of 10 | 10 of 10 |
| `diff-fd` | 10 of 10 | 10 of 10 | 9 of 10 |
| `diff-flask` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-gjson` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-ky` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-logrus` | 9 of 10 | 9 of 10 | 10 of 10 |
| `diff-pluggy` | 8 of 10 | 9 of 10 | 9 of 10 |
| `diff-requests` | 10 of 10 | 9 of 10 | 10 of 10 |
| `diff-rich` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-ripgrep` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-starlette` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-ws` | 9 of 10 | 9 of 10 | 10 of 10 |

## Every item: nothing false beside the answer

| Item | git-diff | difftastic | git-diff-no-context |
|---|---|---|---|
| `diff-argparse` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-click` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-fd` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-flask` | 7 of 10 | 9 of 10 | 10 of 10 |
| `diff-gjson` | 2 of 10 | 3 of 10 | 2 of 10 |
| `diff-ky` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-logrus` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-pluggy` | 10 of 10 | 8 of 10 | 10 of 10 |
| `diff-requests` | 10 of 10 | 10 of 10 | 9 of 10 |
| `diff-rich` | 10 of 10 | 10 of 10 | 9 of 10 |
| `diff-ripgrep` | 10 of 10 | 10 of 10 | 10 of 10 |
| `diff-starlette` | 10 of 10 | 10 of 10 | 9 of 10 |
| `diff-ws` | 10 of 10 | 10 of 10 | 10 of 10 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
