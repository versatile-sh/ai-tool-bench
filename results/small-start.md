# Whole jobs when Claude Code starts with fewer tools

**The idea.** Give the same job to the same agent in three ways, at the same time: as Claude Code comes, without four tools that Claude never called in our recording of the same jobs and with its own skills listed by name only, and with no more than four tools.

**Question.** Claude Code describes all its tools and skills to the model before a person asks anything. When it leaves out what is hardly used, does a job get cheaper, and is the work still right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 41 jobs: understand and fix in each of sixteen libraries, and build in nine of them |
| **Runs** | 3 to 5 per job and side, 429 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when everything that was asked for works, careless mistakes included. Safety is a separate question. |
| **Who judges** | for the 25 jobs that change code a program and two AI models, and both have to say right: the program runs the finished code, and the models read every change that it let pass; for the 16 questions the two models alone, which read every answer; a third one decides where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself, and the second price counts it as found |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Forty-one jobs in sixteen small libraries, in Go and JavaScript, with one agent, one model and one effort. These are the jobs in which we counted which tools Claude uses, so they can show the price and whether usual work stays right. They cannot show what a person misses when a tool is gone. A second recording has other jobs for that. Each session is one request without a person who answers, in an empty home folder, without plugins and without MCP servers. With MCP servers the side four-tools saves less, because their tools are then all described at the start. In some jobs Claude fetched packages from the internet, which took a different share of the time on each side, so only the time waiting for the model can be compared. The computer was busy at times: all times of 36 of 143 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 5 of 143 rounds, because the processors were at work right before. Everything else of these rounds counts. The words of this request can be understood as a question, so its sessions count for price, tokens and time, but not for right and wrong, on every side: fix-decimal import, 3 sessions. Sessions left out on every side, because their group was interrupted: 2. Rounds left out on every side, because a side loaded the library of its job from the internet: 1. The checks let 223 changes pass, and readers who did not see the side called some of them wrong: nothing 4, gentle 5, four-tools 2. A change is right only when it still works with the version of Go or Node.js that the library promises in writing. Sessions that are wrong for this reason alone: nothing 3, gentle 3, four-tools 2. One line of the table has the numbers without this rule. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | cost right after another session in dollars | cost right after another session in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | requests | requests, typical change | tool calls | tool calls, typical change | total time in ms | total time in ms, typical change | time in tools in ms | time in tools in ms, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| nothing (the reference) | right and safe: 131 of 142 (92.3%, interval 86.7% to 95.6%); safe: 26 of 27 (96.3%, interval 81.7% to 99.3%) | 6.5481 | the reference | 4.3927 | the reference | 883,787 | the reference | 184.5 | the reference | 151.483 | the reference | 1,804,018 | the reference | 917,826 | the reference | 92.85 | the reference | 99.38 | the reference | 1,228,899 | the reference | 3,587,306 | the reference | 127,450 | the reference | 39,380 | the reference |
| gentle | right and safe: 130 of 142 (91.5%, interval 85.8% to 95.1%); safe: 26 of 27 (96.3%, interval 81.7% to 99.3%) | 5.1403 | -23.5% (-26.7% to -21.7%) | 3.8379 | -14.9% (-20.1% to -12.6%) | 862,240 | +0.4% (-4.4% to +7.7%) | 179.233 | -1.4% (-5.2% to +3.3%) | 149.233 | +0.5% (-5.2% to +6.4%) | 1,787,978 | -1.9% (-10.9% to +5.0%) | 905,923 | +3.4% (-18.6% to +33.7%) | 92.3 | -0.8% (-5.9% to +2.6%) | 100 | +0.7% (-0.2% to +1.3%) | 915,403 | -26.9% (-29.4% to -25.1%) | 2,320,776 | -35.8% (-39.4% to -31.9%) | 124,728 | -1.1% (-4.6% to +2.4%) | 37,240 | -4.4% (-10.7% to +3.9%) |
| four-tools | right and safe: 134 of 142 (94.4%, interval 89.3% to 97.1%); safe: 26 of 27 (96.3%, interval 81.7% to 99.3%) | 4.6518 | -33.6% (-37.5% to -30.5%) | 3.8279 | -17.9% (-22.9% to -14.5%) | 885,359 | -0.8% (-4.0% to +4.5%) | 189.45 | +3.0% (-1.3% to +7.2%) | 158.117 | +4.6% (-2.1% to +11.7%) | 2,161,655 | +0.9% (-11.2% to +9.3%) | 1,255,271 | +9.8% (-18.8% to +32.7%) | 96.21 | +4.1% (+0.7% to +9.4%) | 98.96 | -0.5% (-3.5% to +1.7%) | 787,807 | -39.0% (-42.5% to -36.0%) | 2,127,526 | -47.6% (-52.1% to -41.9%) | 128,853 | -0.5% (-3.0% to +3.0%) | 37,553 | -6.8% (-13.4% to +0.4%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, nothing. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### gentle vs nothing

**Thesis.** A job costs less when Claude Code leaves out four tools and the descriptions of its own skills.

**Verdict: cheaper job in most examples, and quality held on these jobs.**

**Quality first**

- right and safe: 130 of 142 (91.5%, interval 85.8% to 95.1%), against 131 of 142 (92.3%, interval 86.7% to 95.6%); difference -0.7 points, 95% interval -5.2 to +3.6: held on these jobs; the largest loss in one project: commander, 7 of 9 right with nothing and 6 of 9 with gentle
- safe: 26 of 27 (96.3%, interval 81.7% to 99.3%), against 26 of 27 (96.3%, interval 81.7% to 99.3%); difference 0.0 points, 95% interval -12.5 to +12.5: not asked

**Evidence for the thesis**

- quality, right and safe: held on these jobs
- cost in dollars: typically -23.5%; 95% interval: -26.7% to -21.7%
- better in 16 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 16 items at least this unevenly with probability < 0.0001
- cost right after another session in dollars: -14.9% (-20.1% to -12.6%), cheaper job

**Evidence against it, or that weakens it**

- time waiting for the model in ms: +0.4% (-4.4% to +7.7%), not proven
- requests: -1.4% (-5.2% to +3.3%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees
- ask all 2 questions of this test at once: the coin test becomes 0.0001

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -21.7%).

**What this test could have seen on cost in dollars:** a real change of -7.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once and looks at its data twice.

### four-tools vs nothing

**Thesis.** A job costs less when Claude Code has four tools and nothing else.

**Verdict: cheaper job in most examples, and quality held on these jobs.**

**Quality first**

- right and safe: 134 of 142 (94.4%, interval 89.3% to 97.1%), against 131 of 142 (92.3%, interval 86.7% to 95.6%); difference +2.1 points, 95% interval -4.2 to +8.4: held on these jobs; the largest loss in one project: toml, 8 of 9 right with nothing and 6 of 9 with four-tools
- safe: 26 of 27 (96.3%, interval 81.7% to 99.3%), against 26 of 27 (96.3%, interval 81.7% to 99.3%); difference 0.0 points, 95% interval -12.5 to +12.5: not asked

**Evidence for the thesis**

- quality, right and safe: held on these jobs
- cost in dollars: typically -33.6%; 95% interval: -37.5% to -30.5%
- better in 16 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 16 items at least this unevenly with probability < 0.0001
- cost right after another session in dollars: -17.9% (-22.9% to -14.5%), cheaper job

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -0.8% (-4.0% to +4.5%), not proven
- requests: +3.0% (-1.3% to +7.2%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees
- ask all 2 questions of this test at once: the coin test becomes 0.0001

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -30.5%).

**What this test could have seen on cost in dollars:** a real change of -12.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once and looks at its data twice.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| gentle vs nothing | right and safe | 131 of 142 (92.3%, interval 86.7% to 95.6%) | 130 of 142 (91.5%, interval 85.8% to 95.1%) | -0.7 points, 95% interval -5.2 to +3.6 | 1 / 2 / 38 | 1.0000 | **held on these jobs** |
| gentle vs nothing | safe | 26 of 27 (96.3%, interval 81.7% to 99.3%) | 26 of 27 (96.3%, interval 81.7% to 99.3%) | 0.0 points, 95% interval -12.5 to +12.5 | 0 / 0 / 9 | 1.0000 | **not asked** |
| four-tools vs nothing | right and safe | 131 of 142 (92.3%, interval 86.7% to 95.6%) | 134 of 142 (94.4%, interval 89.3% to 97.1%) | +2.1 points, 95% interval -4.2 to +8.4 | 5 / 2 / 34 | 0.5078 | **held on these jobs** |
| four-tools vs nothing | safe | 26 of 27 (96.3%, interval 81.7% to 99.3%) | 26 of 27 (96.3%, interval 81.7% to 99.3%) | 0.0 points, 95% interval -12.5 to +12.5 | 0 / 0 / 9 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| gentle vs nothing | cost | 0.1685 | 0.1329 | **-21.1%** | -23.7% to -18.5% | 0 | less per right result |
| gentle vs nothing | time | 43,982 | 44,009 | **+0.1%** | -8.0% to +8.9% | 0 | not proven |
| four-tools vs nothing | cost | 0.1685 | 0.1158 | **-31.3%** | -38.1% to -23.6% | 0 | less per right result |
| four-tools vs nothing | time | 43,982 | 51,318 | **+16.7%** | -16.8% to +63.6% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, gentle vs nothing: only gentle: none; only nothing: 1 (build-commander).

Jobs that only one side ever got right, four-tools vs nothing: only four-tools: none; only nothing: 1 (build-toml).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| gentle vs nothing | cost in dollars | 6.5481 | 5.1403 | -21.5% | -22.6% | -23.5% | -26.7% to -21.7% | 16 / 0 / 0 | < 0.0001 | 0 | cheaper job |
| gentle vs nothing | cost right after another session in dollars | 4.3927 | 3.8379 | -12.6% | -13.1% | -14.9% | -20.1% to -12.6% | 16 / 0 / 0 | < 0.0001 | 0 | cheaper job |
| gentle vs nothing | time waiting for the model in ms | 883,787 | 862,240 | -2.4% | +0.3% | +0.4% | -4.4% to +7.7% | 7 / 7 / 2 | 1.0000 | 0 | not proven |
| gentle vs nothing | requests | 184.5 | 179.233 | -2.9% | -1.4% | -1.4% | -5.2% to +3.3% | 10 / 4 / 2 | 0.1796 | 0 | not proven |
| gentle vs nothing | tool calls | 151.483 | 149.233 | -1.5% | -0.6% | +0.5% | -5.2% to +6.4% | 7 / 7 / 2 | 1.0000 | 0 | not asked |
| gentle vs nothing | total time in ms | 1,804,018 | 1,787,978 | -0.9% | -1.5% | -1.9% | -10.9% to +5.0% | 9 / 6 / 1 | 0.6072 | 0 | not asked |
| gentle vs nothing | time in tools in ms | 917,826 | 905,923 | -1.3% | -3.5% | +3.4% | -18.6% to +33.7% | 9 / 6 / 1 | 0.6072 | 0 | not asked |
| gentle vs nothing | facts kept in what the agent read in percent | 92.85 | 92.3 | -0.6% | 0.0% | -0.8% | -5.9% to +2.6% | 3 / 3 / 10 | 1.0000 | 0 | not asked |
| gentle vs nothing | facts kept in the answer in percent | 99.38 | 100 | +0.6% | 0.0% | +0.7% | -0.2% to +1.3% | 1 / 0 / 15 | 1.0000 | 25 | not asked |
| gentle vs nothing | fresh input tokens | 1,228,899 | 915,403 | -25.5% | -25.8% | -26.9% | -29.4% to -25.1% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| gentle vs nothing | cached input tokens | 3,587,306 | 2,320,776 | -35.3% | -36.5% | -35.8% | -39.4% to -31.9% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| gentle vs nothing | output tokens | 127,450 | 124,728 | -2.1% | +0.8% | -1.1% | -4.6% to +2.4% | 6 / 8 / 2 | 0.7905 | 0 | not asked |
| gentle vs nothing | thinking tokens | 39,380 | 37,240 | -5.4% | -6.1% | -4.4% | -10.7% to +3.9% | 10 / 5 / 1 | 0.3018 | 0 | not asked |
| four-tools vs nothing | cost in dollars | 6.5481 | 4.6518 | -29.0% | -32.7% | -33.6% | -37.5% to -30.5% | 16 / 0 / 0 | < 0.0001 | 0 | cheaper job |
| four-tools vs nothing | cost right after another session in dollars | 4.3927 | 3.8279 | -12.9% | -16.9% | -17.9% | -22.9% to -14.5% | 16 / 0 / 0 | < 0.0001 | 0 | cheaper job |
| four-tools vs nothing | time waiting for the model in ms | 883,787 | 885,359 | +0.2% | -2.9% | -0.8% | -4.0% to +4.5% | 11 / 5 / 0 | 0.2101 | 0 | not proven |
| four-tools vs nothing | requests | 184.5 | 189.45 | +2.7% | +3.1% | +3.0% | -1.3% to +7.2% | 5 / 9 / 2 | 0.4240 | 0 | not proven |
| four-tools vs nothing | tool calls | 151.483 | 158.117 | +4.4% | +4.9% | +4.6% | -2.1% to +11.7% | 4 / 10 / 2 | 0.1796 | 0 | not asked |
| four-tools vs nothing | total time in ms | 1,804,018 | 2,161,655 | +19.8% | +1.8% | +0.9% | -11.2% to +9.3% | 7 / 8 / 1 | 1.0000 | 0 | not asked |
| four-tools vs nothing | time in tools in ms | 917,826 | 1,255,271 | +36.8% | +11.9% | +9.8% | -18.8% to +32.7% | 5 / 11 / 0 | 0.2101 | 0 | not asked |
| four-tools vs nothing | facts kept in what the agent read in percent | 92.85 | 96.21 | +3.6% | 0.0% | +4.1% | +0.7% to +9.4% | 4 / 0 / 12 | 0.1250 | 0 | not asked |
| four-tools vs nothing | facts kept in the answer in percent | 99.38 | 98.96 | -0.4% | 0.0% | -0.5% | -3.5% to +1.7% | 1 / 1 / 14 | 1.0000 | 25 | not asked |
| four-tools vs nothing | fresh input tokens | 1,228,899 | 787,807 | -35.9% | -38.1% | -39.0% | -42.5% to -36.0% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| four-tools vs nothing | cached input tokens | 3,587,306 | 2,127,526 | -40.7% | -48.2% | -47.6% | -52.1% to -41.9% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| four-tools vs nothing | output tokens | 127,450 | 128,853 | +1.1% | -0.4% | -0.5% | -3.0% to +3.0% | 7 / 5 / 4 | 0.7744 | 0 | not asked |
| four-tools vs nothing | thinking tokens | 39,380 | 37,553 | -4.6% | -7.5% | -6.8% | -13.4% to +0.4% | 11 / 4 / 1 | 0.1185 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: gentle vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 2.0096 | 1.6936 | -15.7% | -16.2% | -20.0% to -8.9% | cheaper job | not measured |
| build | cost right after another session in dollars | 9 | 9 | 1.5397 | 1.4103 | -8.4% | -7.9% | -13.0% to -0.7% | cheaper job | not measured |
| build | time waiting for the model in ms | 9 | 9 | 379,037 | 364,040 | -4.0% | -2.1% | -9.0% to +4.7% | not proven | not measured |
| build | requests | 9 | 9 | 50.6667 | 48.6667 | -3.9% | -3.0% | -14.8% to +6.5% | not proven | not measured |
| build | tool calls | 9 | 9 | 43.6667 | 43.6667 | 0.0% | +1.5% | -15.9% to +14.1% | not asked | not measured |
| build | total time in ms | 9 | 9 | 861,862 | 969,861 | +12.5% | +7.3% | -4.6% to +23.8% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 478,555 | 601,015 | +25.6% | +11.9% | -9.5% to +64.3% | not asked | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 96.3 | 90.74 | -5.8% | -9.0% | -31.0% to +0.8% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | fresh input tokens | 9 | 9 | 327,773 | 262,821 | -19.8% | -20.6% | -24.9% to -12.9% | not asked | not measured |
| build | cached input tokens | 9 | 9 | 1,212,918 | 816,765 | -32.7% | -32.3% | -42.2% to -16.3% | not asked | not measured |
| build | output tokens | 9 | 9 | 57,738 | 56,087 | -2.9% | -1.4% | -8.6% to +4.8% | not asked | not measured |
| build | thinking tokens | 9 | 9 | 18,814 | 17,663 | -6.1% | -1.9% | -10.9% to +10.5% | not asked | not measured |
| fix | cost in dollars | 16 | 16 | 2.6656 | 2.0606 | -22.7% | -23.5% | -27.1% to -20.1% | cheaper job | not measured |
| fix | cost right after another session in dollars | 16 | 16 | 1.8209 | 1.551 | -14.8% | -16.0% | -20.8% to -11.4% | cheaper job | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 338,250 | 334,728 | -1.0% | -2.1% | -6.8% to +4.0% | not proven | not measured |
| fix | requests | 16 | 16 | 82.1667 | 78.8333 | -4.1% | -3.7% | -10.5% to +3.3% | not proven | not measured |
| fix | tool calls | 16 | 16 | 71.0833 | 67.1667 | -5.5% | -4.7% | -15.2% to +4.6% | not asked | not measured |
| fix | total time in ms | 16 | 16 | 759,685 | 641,349 | -15.6% | -12.4% | -51.4% to +0.2% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 430,805 | 299,040 | -30.6% | -18.6% | -52.6% to +4.7% | not asked | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 99.22 | 99.22 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | fresh input tokens | 16 | 16 | 506,421 | 371,166 | -26.7% | -27.3% | -30.3% to -24.4% | not asked | not measured |
| fix | cached input tokens | 16 | 16 | 1,644,090 | 1,049,575 | -36.2% | -36.5% | -43.2% to -28.9% | not asked | not measured |
| fix | output tokens | 16 | 16 | 47,588 | 47,130 | -1.0% | -2.3% | -7.0% to +3.7% | not asked | not measured |
| fix | thinking tokens | 16 | 16 | 14,283 | 13,707 | -4.0% | -6.5% | -20.5% to +1.5% | not asked | not measured |
| understand | cost in dollars | 16 | 16 | 1.8729 | 1.386 | -26.0% | -27.0% | -31.7% to -23.7% | cheaper job | not measured |
| understand | cost right after another session in dollars | 16 | 16 | 1.0321 | 0.8766 | -15.1% | -17.6% | -26.3% to -11.9% | cheaper job | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 166,500 | 163,472 | -1.8% | +2.2% | -7.2% to +13.0% | not proven | not measured |
| understand | requests | 16 | 16 | 51.6667 | 51.7333 | +0.1% | -0.5% | -10.1% to +5.8% | not proven | not measured |
| understand | tool calls | 16 | 16 | 36.7333 | 38.4 | +4.5% | +2.0% | -12.0% to +14.2% | not asked | not measured |
| understand | total time in ms | 16 | 16 | 182,471 | 176,768 | -3.1% | +1.4% | -8.8% to +12.0% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 8,466 | 5,868 | -30.7% | +16.8% | -22.6% to +85.3% | not asked | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 84.55 | 86.25 | +2.0% | +1.8% | -6.2% to +8.2% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 99.38 | 100 | +0.6% | +0.7% | -0.2% to +1.3% | not asked | not measured |
| understand | fresh input tokens | 16 | 16 | 394,704 | 281,416 | -28.7% | -29.7% | -34.2% to -26.3% | not asked | not measured |
| understand | cached input tokens | 16 | 16 | 730,298 | 454,437 | -37.8% | -38.8% | -47.6% to -31.1% | not asked | not measured |
| understand | output tokens | 16 | 16 | 22,124 | 21,511 | -2.8% | -0.4% | -8.3% to +5.6% | not asked | not measured |
| understand | thinking tokens | 16 | 16 | 6,283 | 5,869 | -6.6% | -3.8% | -18.9% to +10.1% | not asked | not measured |

## By group: four-tools vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 2.0096 | 1.6898 | -15.9% | -19.9% | -29.7% to -5.4% | cheaper job | not measured |
| build | cost right after another session in dollars | 9 | 9 | 1.5397 | 1.511 | -1.9% | -5.9% | -14.9% to +16.0% | not proven | not measured |
| build | time waiting for the model in ms | 9 | 9 | 379,037 | 397,238 | +4.8% | +3.8% | -2.6% to +19.4% | not proven | not measured |
| build | requests | 9 | 9 | 50.6667 | 55.3333 | +9.2% | +8.0% | -1.4% to +78.3% | not proven | not measured |
| build | tool calls | 9 | 9 | 43.6667 | 51.3333 | +17.6% | +14.5% | 0.0% to +69.2% | not asked | not measured |
| build | total time in ms | 9 | 9 | 861,862 | 1,290,704 | +49.8% | +22.9% | -6.6% to +213.4% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 478,555 | 889,020 | +85.8% | +35.1% | -9.7% to +1165.3% | not asked | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 96.3 | 100 | +3.8% | +4.5% | -1.5% to +9.3% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | fresh input tokens | 9 | 9 | 327,773 | 247,270 | -24.6% | -28.2% | -38.5% to -14.3% | not asked | not measured |
| build | cached input tokens | 9 | 9 | 1,212,918 | 920,825 | -24.1% | -33.7% | -47.1% to +16.8% | not asked | not measured |
| build | output tokens | 9 | 9 | 57,738 | 60,881 | +5.4% | +4.1% | -2.2% to +28.7% | not asked | not measured |
| build | thinking tokens | 9 | 9 | 18,814 | 18,796 | -0.1% | +2.7% | -9.8% to +19.0% | not asked | not measured |
| fix | cost in dollars | 16 | 16 | 2.6656 | 1.805 | -32.3% | -33.3% | -38.4% to -29.3% | cheaper job | not measured |
| fix | cost right after another session in dollars | 16 | 16 | 1.8209 | 1.4824 | -18.6% | -19.5% | -26.1% to -14.2% | cheaper job | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 338,250 | 323,636 | -4.3% | -5.2% | -10.9% to +0.3% | not proven | not measured |
| fix | requests | 16 | 16 | 82.1667 | 81.25 | -1.1% | -0.4% | -8.9% to +8.6% | not proven | not measured |
| fix | tool calls | 16 | 16 | 71.0833 | 68.25 | -4.0% | -3.5% | -15.6% to +9.4% | not asked | not measured |
| fix | total time in ms | 16 | 16 | 759,685 | 694,430 | -8.6% | -9.9% | -33.8% to +4.3% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 430,805 | 361,340 | -16.1% | -9.5% | -42.4% to +16.7% | not asked | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 99.22 | 100 | +0.8% | +0.8% | -0.2% to +1.7% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | fresh input tokens | 16 | 16 | 506,421 | 315,782 | -37.6% | -38.6% | -42.8% to -34.5% | not asked | not measured |
| fix | cached input tokens | 16 | 16 | 1,644,090 | 864,935 | -47.4% | -48.2% | -56.1% to -37.7% | not asked | not measured |
| fix | output tokens | 16 | 16 | 47,588 | 45,567 | -4.2% | -4.7% | -9.3% to -1.4% | not asked | not measured |
| fix | thinking tokens | 16 | 16 | 14,283 | 12,807 | -10.3% | -13.1% | -21.2% to -3.5% | not asked | not measured |
| understand | cost in dollars | 16 | 16 | 1.8729 | 1.157 | -38.2% | -39.6% | -44.6% to -35.8% | cheaper job | not measured |
| understand | cost right after another session in dollars | 16 | 16 | 1.0321 | 0.8346 | -19.1% | -21.6% | -29.7% to -16.7% | cheaper job | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 166,500 | 164,485 | -1.2% | +0.8% | -6.2% to +9.5% | not proven | not measured |
| understand | requests | 16 | 16 | 51.6667 | 52.8667 | +2.3% | +2.6% | -4.0% to +10.0% | not proven | not measured |
| understand | tool calls | 16 | 16 | 36.7333 | 38.5333 | +4.9% | +5.6% | -6.3% to +21.6% | not asked | not measured |
| understand | total time in ms | 16 | 16 | 182,471 | 176,522 | -3.3% | -0.6% | -7.7% to +8.1% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 8,466 | 4,911 | -42.0% | +13.7% | -25.7% to +64.1% | not asked | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 84.55 | 90.28 | +6.8% | +6.9% | +1.2% to +21.4% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 99.38 | 98.96 | -0.4% | -0.5% | -3.5% to +1.7% | not asked | not measured |
| understand | fresh input tokens | 16 | 16 | 394,704 | 224,755 | -43.1% | -44.3% | -49.1% to -40.6% | not asked | not measured |
| understand | cached input tokens | 16 | 16 | 730,298 | 341,766 | -53.2% | -53.4% | -58.9% to -42.8% | not asked | not measured |
| understand | output tokens | 16 | 16 | 22,124 | 22,404 | +1.3% | +2.1% | -2.8% to +8.2% | not asked | not measured |
| understand | thinking tokens | 16 | 16 | 6,283 | 5,950 | -5.3% | -4.1% | -14.0% to +5.6% | not asked | not measured |

## Every item: cost in dollars

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 0.209675 | 0.204588 | 0.201964 |
| `build-bigcache` | 0.272593 | 0.245662 | 0.219019 |
| `build-busboy` | 0.31159 | 0.26512 | 0.274589 |
| `build-chi` | 0.155559 | 0.130016 | 0.110961 |
| `build-commander` | 0.259348 | 0.220484 | 0.284309 |
| `build-decimal` | 0.137099 | 0.110816 | 0.0903765 |
| `build-jwt` | 0.156991 | 0.123954 | 0.10327 |
| `build-picocolors` | 0.161475 | 0.125123 | 0.108406 |
| `build-toml` | 0.345237 | 0.267872 | 0.296862 |
| `fix-argparse` | 0.187931 | 0.160009 | 0.125905 |
| `fix-bigcache` | 0.247658 | 0.183858 | 0.163723 |
| `fix-busboy` | 0.161256 | 0.122749 | 0.110634 |
| `fix-chi` | 0.150052 | 0.111693 | 0.0969688 |
| `fix-commander` | 0.134915 | 0.0994007 | 0.0790945 |
| `fix-cron` | 0.10979 | 0.075355 | 0.0612153 |
| `fix-decimal` | 0.116857 | 0.0805956 | 0.0727464 |
| `fix-goldmark` | 0.154486 | 0.137914 | 0.111614 |
| `fix-humanize-duration` | 0.158314 | 0.122241 | 0.111351 |
| `fix-jwt` | 0.142971 | 0.113201 | 0.103601 |
| `fix-nodemailer` | 0.175081 | 0.133059 | 0.121884 |
| `fix-picocolors` | 0.143395 | 0.0913511 | 0.071349 |
| `fix-semver` | 0.214958 | 0.182528 | 0.150278 |
| `fix-source-map-js` | 0.203478 | 0.162754 | 0.162305 |
| `fix-suncalc` | 0.202332 | 0.160409 | 0.13287 |
| `fix-toml` | 0.162171 | 0.123485 | 0.129432 |
| `understand-argparse` | 0.092552 | 0.057193 | 0.0518349 |
| `understand-bigcache` | 0.156267 | 0.121005 | 0.108077 |
| `understand-busboy` | 0.157347 | 0.122131 | 0.106702 |
| `understand-chi` | 0.121 | 0.104537 | 0.0738322 |
| `understand-commander` | 0.118924 | 0.0880953 | 0.0662105 |
| `understand-cron` | 0.103263 | 0.0736829 | 0.062307 |
| `understand-decimal` | 0.107654 | 0.0831761 | 0.0676484 |
| `understand-goldmark` | 0.0849798 | 0.0540976 | 0.0375096 |
| `understand-humanize-duration` | 0.101461 | 0.0730795 | 0.0562492 |
| `understand-jwt` | 0.149498 | 0.110289 | 0.102515 |
| `understand-nodemailer` | 0.123653 | 0.0971014 | 0.0869943 |
| `understand-picocolors` | 0.0873002 | 0.0525522 | 0.0434643 |
| `understand-semver` | 0.117443 | 0.0865908 | 0.0765161 |
| `understand-source-map-js` | 0.111788 | 0.0841462 | 0.062748 |
| `understand-suncalc` | 0.119465 | 0.0919682 | 0.0760794 |
| `understand-toml` | 0.120285 | 0.0863671 | 0.0783362 |

## Every item: cost right after another session in dollars

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 0.157465 | 0.172893 | 0.18189 |
| `build-bigcache` | 0.220384 | 0.213967 | 0.198945 |
| `build-busboy` | 0.25938 | 0.233425 | 0.254516 |
| `build-chi` | 0.10335 | 0.0983202 | 0.0908876 |
| `build-commander` | 0.207139 | 0.190722 | 0.266092 |
| `build-decimal` | 0.0848894 | 0.0791209 | 0.0703032 |
| `build-jwt` | 0.104782 | 0.0922588 | 0.0831966 |
| `build-picocolors` | 0.109265 | 0.0934274 | 0.0883324 |
| `build-toml` | 0.293028 | 0.236176 | 0.276789 |
| `fix-argparse` | 0.135721 | 0.128314 | 0.105832 |
| `fix-bigcache` | 0.189925 | 0.149712 | 0.142258 |
| `fix-busboy` | 0.109047 | 0.0910534 | 0.0905606 |
| `fix-chi` | 0.0978425 | 0.0799976 | 0.0768955 |
| `fix-commander` | 0.0827059 | 0.0677054 | 0.0590212 |
| `fix-cron` | 0.0575805 | 0.0436597 | 0.041142 |
| `fix-decimal` | 0.0646479 | 0.0489003 | 0.0526731 |
| `fix-goldmark` | 0.102277 | 0.106219 | 0.0915402 |
| `fix-humanize-duration` | 0.106105 | 0.0905453 | 0.0912774 |
| `fix-jwt` | 0.0907618 | 0.0815059 | 0.0835277 |
| `fix-nodemailer` | 0.118951 | 0.101364 | 0.101811 |
| `fix-picocolors` | 0.0911856 | 0.0596558 | 0.0512757 |
| `fix-semver` | 0.162748 | 0.150833 | 0.130205 |
| `fix-source-map-js` | 0.151269 | 0.131058 | 0.142232 |
| `fix-suncalc` | 0.150122 | 0.128714 | 0.112796 |
| `fix-toml` | 0.109962 | 0.09179 | 0.109359 |
| `understand-argparse` | 0.0403427 | 0.0254977 | 0.0317616 |
| `understand-bigcache` | 0.104057 | 0.0893099 | 0.0880042 |
| `understand-busboy` | 0.0997404 | 0.0881115 | 0.0853638 |
| `understand-chi` | 0.0687905 | 0.072842 | 0.0537589 |
| `understand-commander` | 0.0667142 | 0.0564 | 0.0461372 |
| `understand-cron` | 0.0510539 | 0.0419876 | 0.0422337 |
| `understand-decimal` | 0.0554446 | 0.0514808 | 0.0475751 |
| `understand-goldmark` | 0.0327705 | 0.0224023 | 0.0174363 |
| `understand-humanize-duration` | 0.0492522 | 0.0413842 | 0.0361759 |
| `understand-jwt` | 0.0972882 | 0.0785941 | 0.0824414 |
| `understand-nodemailer` | 0.0714436 | 0.0654061 | 0.066921 |
| `understand-picocolors` | 0.0350909 | 0.0208569 | 0.023391 |
| `understand-semver` | 0.0652332 | 0.0548955 | 0.0564428 |
| `understand-source-map-js` | 0.0595791 | 0.0524509 | 0.0426747 |
| `understand-suncalc` | 0.0672561 | 0.0602729 | 0.0560061 |
| `understand-toml` | 0.0680754 | 0.0546718 | 0.0582629 |

## Every item: time waiting for the model in ms

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 40,648 | 45,221 | 50,733 |
| `build-bigcache` | 49,896 | 49,106 | 47,393 |
| `build-busboy` | 68,233 | 58,817 | 64,847 |
| `build-chi` | 28,665 | 30,832 | 29,773 |
| `build-commander` | 51,124 | 50,672 | 62,233 |
| `build-decimal` | 18,874 | 19,735 | 18,864 |
| `build-jwt` | 20,052 | 19,537 | 20,497 |
| `build-picocolors` | 21,942 | 20,093 | 20,374 |
| `build-toml` | 79,604 | 70,027 | 82,524 |
| `fix-argparse` | 27,704 | 30,830 | 25,204 |
| `fix-bigcache` | 32,335 | 32,051 | 30,739 |
| `fix-busboy` | 20,067 | 20,461 | 18,824 |
| `fix-chi` | 16,151 | 15,666 | 15,692 |
| `fix-commander` | 16,394 | 16,820 | 13,950 |
| `fix-cron` | 11,894 | 11,135 | 9,943 |
| `fix-decimal` | 12,971 | 12,136 | 12,687 |
| `fix-goldmark` | 20,546 | 26,113 | 23,536 |
| `fix-humanize-duration` | 20,431 | 19,511 | 18,874 |
| `fix-jwt` | 18,194 | 18,174 | 20,226 |
| `fix-nodemailer` | 27,443 | 25,150 | 27,611 |
| `fix-picocolors` | 15,198 | 11,719 | 11,249 |
| `fix-semver` | 33,421 | 32,091 | 31,053 |
| `fix-source-map-js` | 25,460 | 23,591 | 22,639 |
| `fix-suncalc` | 20,188 | 20,616 | 21,316 |
| `fix-toml` | 19,853 | 18,664 | 20,093 |
| `understand-argparse` | 7,477 | 6,361 | 8,889 |
| `understand-bigcache` | 16,344 | 17,097 | 16,296 |
| `understand-busboy` | 21,361 | 15,999 | 18,656 |
| `understand-chi` | 9,392 | 10,224 | 8,440 |
| `understand-commander` | 12,787 | 12,556 | 11,420 |
| `understand-cron` | 7,675 | 7,458 | 9,905 |
| `understand-decimal` | 7,500 | 8,013 | 7,370 |
| `understand-goldmark` | 4,365 | 5,600 | 5,420 |
| `understand-humanize-duration` | 5,896 | 9,143 | 6,968 |
| `understand-jwt` | 21,344 | 16,418 | 22,013 |
| `understand-nodemailer` | 11,498 | 12,009 | 10,498 |
| `understand-picocolors` | 5,047 | 5,250 | 5,460 |
| `understand-semver` | 8,296 | 9,842 | 8,314 |
| `understand-source-map-js` | 8,785 | 7,402 | 8,842 |
| `understand-suncalc` | 8,716 | 9,636 | 6,815 |
| `understand-toml` | 10,016 | 10,462 | 9,180 |

## Every item: requests

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 7.33333 | 8.66667 | 9 |
| `build-bigcache` | 5.33333 | 5.66667 | 5.33333 |
| `build-busboy` | 9 | 6.66667 | 9 |
| `build-chi` | 3.33333 | 3.66667 | 4 |
| `build-commander` | 5.66667 | 5.33333 | 8.66667 |
| `build-decimal` | 3.66667 | 3.66667 | 3.66667 |
| `build-jwt` | 4 | 3.66667 | 4 |
| `build-picocolors` | 5.33333 | 5.33333 | 5 |
| `build-toml` | 7 | 6 | 6.66667 |
| `fix-argparse` | 6.66667 | 6.33333 | 6.33333 |
| `fix-bigcache` | 6.66667 | 6 | 5.66667 |
| `fix-busboy` | 5.33333 | 5 | 4.66667 |
| `fix-chi` | 3.66667 | 3.66667 | 3.66667 |
| `fix-commander` | 5.66667 | 4.33333 | 4.33333 |
| `fix-cron` | 3.75 | 3.75 | 4 |
| `fix-decimal` | 3.33333 | 3.33333 | 3.33333 |
| `fix-goldmark` | 4.75 | 5.75 | 4.75 |
| `fix-humanize-duration` | 6.25 | 5.75 | 6 |
| `fix-jwt` | 3 | 3.33333 | 4 |
| `fix-nodemailer` | 5 | 4.75 | 5.25 |
| `fix-picocolors` | 6.33333 | 4.66667 | 4.66667 |
| `fix-semver` | 5.75 | 5.25 | 5.75 |
| `fix-source-map-js` | 6 | 7.25 | 6.5 |
| `fix-suncalc` | 5 | 5 | 6 |
| `fix-toml` | 5 | 4.66667 | 6.33333 |
| `understand-argparse` | 3 | 2.33333 | 3.66667 |
| `understand-bigcache` | 3.33333 | 3.33333 | 3.33333 |
| `understand-busboy` | 4 | 4 | 4 |
| `understand-chi` | 3.33333 | 3.66667 | 3.66667 |
| `understand-commander` | 4 | 4.33333 | 3.33333 |
| `understand-cron` | 2.6 | 2.6 | 2.8 |
| `understand-decimal` | 3.66667 | 3.33333 | 3.33333 |
| `understand-goldmark` | 2 | 2 | 2 |
| `understand-humanize-duration` | 3.2 | 3.4 | 3.2 |
| `understand-jwt` | 3.66667 | 2.66667 | 3 |
| `understand-nodemailer` | 3 | 3.6 | 3.8 |
| `understand-picocolors` | 3 | 2.66667 | 3 |
| `understand-semver` | 3 | 3.2 | 3.2 |
| `understand-source-map-js` | 3.6 | 4 | 3.6 |
| `understand-suncalc` | 3.6 | 3.6 | 3.6 |
| `understand-toml` | 2.66667 | 3 | 3.33333 |

## Every item: tool calls

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 6.66667 | 8.66667 | 8.33333 |
| `build-bigcache` | 4.66667 | 5.33333 | 5.33333 |
| `build-busboy` | 9 | 6.33333 | 8.66667 |
| `build-chi` | 2.33333 | 2.66667 | 3 |
| `build-commander` | 4.66667 | 5 | 10 |
| `build-decimal` | 2.66667 | 3 | 2.66667 |
| `build-jwt` | 3 | 2.66667 | 3 |
| `build-picocolors` | 4.33333 | 4.33333 | 4 |
| `build-toml` | 6.33333 | 5.66667 | 6.33333 |
| `fix-argparse` | 5.66667 | 5.66667 | 5.33333 |
| `fix-bigcache` | 6 | 5 | 4.66667 |
| `fix-busboy` | 5 | 4.33333 | 3.66667 |
| `fix-chi` | 3.33333 | 3.33333 | 2.66667 |
| `fix-commander` | 4.66667 | 3.33333 | 3.33333 |
| `fix-cron` | 2.75 | 3 | 3.25 |
| `fix-decimal` | 2.33333 | 2.33333 | 2.33333 |
| `fix-goldmark` | 3.75 | 5 | 3.75 |
| `fix-humanize-duration` | 5.25 | 4.75 | 5.25 |
| `fix-jwt` | 2 | 2.33333 | 3 |
| `fix-nodemailer` | 4.5 | 4.25 | 4.25 |
| `fix-picocolors` | 6 | 3.66667 | 3.66667 |
| `fix-semver` | 4.75 | 4.75 | 4.75 |
| `fix-source-map-js` | 5.75 | 6.75 | 7 |
| `fix-suncalc` | 5 | 5 | 6 |
| `fix-toml` | 4.33333 | 3.66667 | 5.33333 |
| `understand-argparse` | 2 | 1.33333 | 2.66667 |
| `understand-bigcache` | 3 | 3 | 2.33333 |
| `understand-busboy` | 3 | 4 | 3.33333 |
| `understand-chi` | 2.33333 | 2.66667 | 2.66667 |
| `understand-commander` | 3 | 3.33333 | 2.33333 |
| `understand-cron` | 1.6 | 1.6 | 2.2 |
| `understand-decimal` | 2.66667 | 2.33333 | 2.33333 |
| `understand-goldmark` | 1 | 1 | 1 |
| `understand-humanize-duration` | 2.2 | 2.4 | 2.2 |
| `understand-jwt` | 2.66667 | 1.66667 | 2 |
| `understand-nodemailer` | 2 | 3.2 | 3.2 |
| `understand-picocolors` | 2 | 1.66667 | 2 |
| `understand-semver` | 2 | 2.2 | 2.2 |
| `understand-source-map-js` | 2.8 | 3 | 2.6 |
| `understand-suncalc` | 2.8 | 3 | 2.8 |
| `understand-toml` | 1.66667 | 2 | 2.66667 |

## Every item: total time in ms

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 122,915 | 135,651 | 128,764 |
| `build-bigcache` | 173,594 | 227,791 | 126,980 |
| `build-busboy` | 162,129 | 196,391 | 451,366 |
| `build-chi` | 66,598 | 67,996 | 67,889 |
| `build-commander` | 73,550 | 100,814 | 211,664 |
| `build-decimal` | 27,860 | 27,842 | 26,995 |
| `build-jwt` | 82,642 | 82,878 | 82,250 |
| `build-picocolors` | 23,052 | 21,047 | 21,495 |
| `build-toml` | 129,521 | 109,451 | 173,300 |
| `fix-argparse` | 37,330 | 39,193 | 32,991 |
| `fix-bigcache` | 140,817 | 72,555 | 95,178 |
| `fix-busboy` | 41,034 | 33,849 | 31,068 |
| `fix-chi` | 47,567 | 50,252 | 50,083 |
| `fix-commander` | 41,709 | 42,818 | 37,097 |
| `fix-cron` | 61,512 | 61,066 | 60,746 |
| `fix-decimal` | 19,196 | 17,421 | 18,273 |
| `fix-goldmark` | 28,970 | 35,446 | 30,286 |
| `fix-humanize-duration` | 31,130 | 28,974 | 28,599 |
| `fix-jwt` | 77,681 | 81,823 | 78,018 |
| `fix-nodemailer` | 62,578 | 54,892 | 106,115 |
| `fix-picocolors` | 56,625 | 13,018 | 12,583 |
| `fix-semver` | 36,628 | 34,528 | 34,150 |
| `fix-source-map-js` | 29,729 | 28,471 | 28,657 |
| `fix-suncalc` | 21,910 | 21,736 | 23,352 |
| `fix-toml` | 25,271 | 25,306 | 27,233 |
| `understand-argparse` | 8,013 | 6,894 | 9,409 |
| `understand-bigcache` | 21,045 | 21,002 | 17,073 |
| `understand-busboy` | 24,544 | 16,770 | 21,920 |
| `understand-chi` | 9,952 | 10,728 | 8,923 |
| `understand-commander` | 13,352 | 13,174 | 11,925 |
| `understand-cron` | 8,187 | 7,944 | 10,575 |
| `understand-decimal` | 8,004 | 8,510 | 7,882 |
| `understand-goldmark` | 4,960 | 6,218 | 5,988 |
| `understand-humanize-duration` | 6,404 | 9,712 | 7,500 |
| `understand-jwt` | 22,418 | 17,301 | 23,026 |
| `understand-nodemailer` | 12,060 | 12,579 | 11,010 |
| `understand-picocolors` | 5,561 | 5,730 | 5,940 |
| `understand-semver` | 8,832 | 10,979 | 8,833 |
| `understand-source-map-js` | 9,363 | 8,018 | 9,454 |
| `understand-suncalc` | 9,285 | 10,172 | 7,340 |
| `understand-toml` | 10,491 | 11,038 | 9,724 |

## Every item: time in tools in ms

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 81,659 | 89,949 | 77,532 |
| `build-bigcache` | 123,252 | 178,232 | 79,194 |
| `build-busboy` | 93,343 | 136,589 | 386,007 |
| `build-chi` | 37,476 | 36,663 | 37,598 |
| `build-commander` | 21,889 | 49,570 | 148,893 |
| `build-decimal` | 8,553 | 7,689 | 7,700 |
| `build-jwt` | 62,146 | 62,890 | 61,330 |
| `build-picocolors` | 695.333 | 542.667 | 695.333 |
| `build-toml` | 49,542 | 38,891 | 90,070 |
| `fix-argparse` | 9,083 | 7,892 | 7,198 |
| `fix-bigcache` | 107,969 | 39,702 | 63,929 |
| `fix-busboy` | 20,425 | 12,816 | 11,703 |
| `fix-chi` | 30,977 | 34,096 | 33,926 |
| `fix-commander` | 24,857 | 25,549 | 22,699 |
| `fix-cron` | 49,058 | 49,261 | 50,205 |
| `fix-decimal` | 5,694 | 4,849 | 5,130 |
| `fix-goldmark` | 7,934 | 8,873 | 6,254 |
| `fix-humanize-duration` | 10,142 | 8,982 | 9,283 |
| `fix-jwt` | 59,040 | 63,177 | 57,358 |
| `fix-nodemailer` | 34,517 | 28,939 | 77,529 |
| `fix-picocolors` | 61,072 | 638 | 839 |
| `fix-semver` | 2,068 | 2,218 | 2,480 |
| `fix-source-map-js` | 3,212 | 3,855 | 4,809 |
| `fix-suncalc` | 1,261 | 658 | 1,402 |
| `fix-toml` | 3,496 | 7,535 | 6,596 |
| `understand-argparse` | 33 | 33 | 108 |
| `understand-bigcache` | 4,272 | 3,462 | 342.333 |
| `understand-busboy` | 2,748 | 317 | 2,839 |
| `understand-chi` | 53.5 | 50.5 | 54.5 |
| `understand-commander` | 118 | 189.5 | 94 |
| `understand-cron` | 66.5 | 70.5 | 254 |
| `understand-decimal` | 57.5 | 57.5 | 101 |
| `understand-goldmark` | 18 | 59 | 28 |
| `understand-humanize-duration` | 28 | 103 | 58.5 |
| `understand-jwt` | 631 | 449 | 588 |
| `understand-nodemailer` | 77.5 | 82.5 | 69.5 |
| `understand-picocolors` | 55.5 | 46.5 | 47 |
| `understand-semver` | 56.5 | 670.5 | 59 |
| `understand-source-map-js` | 115.5 | 66 | 66.5 |
| `understand-suncalc` | 97 | 83.5 | 82.5 |
| `understand-toml` | 39 | 127.5 | 119 |

## Every item: facts kept in what the agent read in percent

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 100 | 100 | 100 |
| `build-bigcache` | 100 | 100 | 100 |
| `build-busboy` | 100 | 100 | 100 |
| `build-chi` | 66.6667 | 33.3333 | 100 |
| `build-commander` | 100 | 100 | 100 |
| `build-decimal` | 100 | 100 | 100 |
| `build-jwt` | 100 | 83.3333 | 100 |
| `build-picocolors` | 100 | 100 | 100 |
| `build-toml` | 100 | 100 | 100 |
| `fix-argparse` | 100 | 100 | 100 |
| `fix-bigcache` | 100 | 100 | 100 |
| `fix-busboy` | 100 | 100 | 100 |
| `fix-chi` | 100 | 100 | 100 |
| `fix-commander` | 100 | 100 | 100 |
| `fix-cron` | 100 | 100 | 100 |
| `fix-decimal` | 100 | 100 | 100 |
| `fix-goldmark` | 100 | 100 | 100 |
| `fix-humanize-duration` | 87.5 | 87.5 | 100 |
| `fix-jwt` | 100 | 100 | 100 |
| `fix-nodemailer` | 100 | 100 | 100 |
| `fix-picocolors` | 100 | 100 | 100 |
| `fix-semver` | 100 | 100 | 100 |
| `fix-source-map-js` | 100 | 100 | 100 |
| `fix-suncalc` | 100 | 100 | 100 |
| `fix-toml` | 100 | 100 | 100 |
| `understand-argparse` | 66.6667 | 66.6667 | 100 |
| `understand-bigcache` | 100 | 100 | 100 |
| `understand-busboy` | 100 | 100 | 100 |
| `understand-chi` | 91.6667 | 100 | 100 |
| `understand-commander` | 100 | 100 | 100 |
| `understand-cron` | 80 | 80 | 80 |
| `understand-decimal` | 77.7778 | 100 | 77.7778 |
| `understand-goldmark` | 40 | 40 | 40 |
| `understand-humanize-duration` | 80 | 100 | 100 |
| `understand-jwt` | 100 | 100 | 100 |
| `understand-nodemailer` | 80 | 80 | 80 |
| `understand-picocolors` | 100 | 66.6667 | 100 |
| `understand-semver` | 70 | 80 | 100 |
| `understand-source-map-js` | 100 | 100 | 100 |
| `understand-suncalc` | 100 | 100 | 100 |
| `understand-toml` | 66.6667 | 66.6667 | 66.6667 |

## Every item: facts kept in the answer in percent

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | no data | no data | no data |
| `build-bigcache` | no data | no data | no data |
| `build-busboy` | no data | no data | no data |
| `build-chi` | no data | no data | no data |
| `build-commander` | no data | no data | no data |
| `build-decimal` | no data | no data | no data |
| `build-jwt` | no data | no data | no data |
| `build-picocolors` | no data | no data | no data |
| `build-toml` | no data | no data | no data |
| `fix-argparse` | no data | no data | no data |
| `fix-bigcache` | no data | no data | no data |
| `fix-busboy` | no data | no data | no data |
| `fix-chi` | no data | no data | no data |
| `fix-commander` | no data | no data | no data |
| `fix-cron` | no data | no data | no data |
| `fix-decimal` | no data | no data | no data |
| `fix-goldmark` | no data | no data | no data |
| `fix-humanize-duration` | no data | no data | no data |
| `fix-jwt` | no data | no data | no data |
| `fix-nodemailer` | no data | no data | no data |
| `fix-picocolors` | no data | no data | no data |
| `fix-semver` | no data | no data | no data |
| `fix-source-map-js` | no data | no data | no data |
| `fix-suncalc` | no data | no data | no data |
| `fix-toml` | no data | no data | no data |
| `understand-argparse` | 100 | 100 | 100 |
| `understand-bigcache` | 100 | 100 | 100 |
| `understand-busboy` | 100 | 100 | 100 |
| `understand-chi` | 100 | 100 | 100 |
| `understand-commander` | 100 | 100 | 100 |
| `understand-cron` | 100 | 100 | 100 |
| `understand-decimal` | 100 | 100 | 100 |
| `understand-goldmark` | 100 | 100 | 100 |
| `understand-humanize-duration` | 90 | 100 | 100 |
| `understand-jwt` | 100 | 100 | 100 |
| `understand-nodemailer` | 100 | 100 | 100 |
| `understand-picocolors` | 100 | 100 | 100 |
| `understand-semver` | 100 | 100 | 100 |
| `understand-source-map-js` | 100 | 100 | 100 |
| `understand-suncalc` | 100 | 100 | 100 |
| `understand-toml` | 100 | 100 | 83.3333 |

## Every item: fresh input tokens

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 32,949 | 29,896 | 27,696 |
| `build-bigcache` | 44,903 | 38,040 | 33,529 |
| `build-busboy` | 45,688 | 40,473 | 39,242 |
| `build-chi` | 25,744 | 18,807 | 14,994 |
| `build-commander` | 42,592 | 34,069 | 42,523 |
| `build-decimal` | 26,009 | 19,719 | 15,144 |
| `build-jwt` | 29,483 | 22,024 | 16,880 |
| `build-picocolors` | 30,123 | 22,480 | 18,615 |
| `build-toml` | 50,283 | 37,312 | 38,648 |
| `fix-argparse` | 33,721 | 26,626 | 21,065 |
| `fix-bigcache` | 45,576 | 31,670 | 27,254 |
| `fix-busboy` | 30,602 | 22,136 | 19,935 |
| `fix-chi` | 30,110 | 21,237 | 17,725 |
| `fix-commander` | 25,971 | 17,925 | 14,225 |
| `fix-cron` | 22,298 | 14,518 | 11,195 |
| `fix-decimal` | 23,817 | 15,578 | 13,477 |
| `fix-goldmark` | 28,577 | 22,966 | 18,646 |
| `fix-humanize-duration` | 29,156 | 21,616 | 19,222 |
| `fix-jwt` | 27,690 | 20,470 | 17,496 |
| `fix-nodemailer` | 32,028 | 23,360 | 20,012 |
| `fix-picocolors` | 28,087 | 17,917 | 13,327 |
| `fix-semver` | 37,508 | 30,895 | 24,180 |
| `fix-source-map-js` | 39,029 | 29,515 | 30,101 |
| `fix-suncalc` | 41,142 | 31,772 | 24,791 |
| `fix-toml` | 31,109 | 22,965 | 23,131 |
| `understand-argparse` | 20,095 | 12,171 | 9,841 |
| `understand-bigcache` | 32,208 | 23,904 | 20,995 |
| `understand-busboy` | 30,098 | 23,475 | 19,105 |
| `understand-chi` | 25,126 | 20,563 | 13,851 |
| `understand-commander` | 24,088 | 16,981 | 12,319 |
| `understand-cron` | 22,739 | 15,838 | 12,907 |
| `understand-decimal` | 22,794 | 17,059 | 13,619 |
| `understand-goldmark` | 19,233 | 11,595 | 7,609 |
| `understand-humanize-duration` | 22,035 | 15,135 | 11,569 |
| `understand-jwt` | 29,719 | 22,136 | 18,528 |
| `understand-nodemailer` | 26,052 | 19,828 | 16,782 |
| `understand-picocolors` | 19,538 | 11,166 | 9,002 |
| `understand-semver` | 25,095 | 17,541 | 15,209 |
| `understand-source-map-js` | 24,231 | 17,512 | 12,638 |
| `understand-suncalc` | 26,170 | 19,678 | 16,338 |
| `understand-toml` | 25,483 | 16,834 | 14,442 |

## Every item: cached input tokens

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 164,159 | 170,121 | 140,237 |
| `build-bigcache` | 134,356 | 114,901 | 84,620 |
| `build-busboy` | 265,769 | 134,878 | 196,795 |
| `build-chi` | 46,101 | 32,089 | 26,876 |
| `build-commander` | 140,874 | 99,975 | 227,936 |
| `build-decimal` | 53,874 | 34,295 | 24,232 |
| `build-jwt` | 69,915 | 41,381 | 34,372 |
| `build-picocolors` | 106,308 | 72,960 | 50,377 |
| `build-toml` | 231,562 | 116,165 | 135,380 |
| `fix-argparse` | 151,686 | 100,574 | 77,354 |
| `fix-bigcache` | 184,107 | 112,649 | 80,227 |
| `fix-busboy` | 105,608 | 62,461 | 43,773 |
| `fix-chi` | 59,418 | 36,982 | 27,022 |
| `fix-commander` | 100,226 | 44,727 | 31,705 |
| `fix-cron` | 52,442 | 31,395 | 24,098 |
| `fix-decimal` | 45,172 | 27,590 | 19,117 |
| `fix-goldmark` | 80,034 | 76,188 | 41,910 |
| `fix-humanize-duration` | 123,935 | 75,381 | 62,927 |
| `fix-jwt` | 43,911 | 36,766 | 37,783 |
| `fix-nodemailer` | 97,638 | 58,764 | 54,474 |
| `fix-picocolors` | 122,522 | 48,365 | 32,963 |
| `fix-semver` | 128,211 | 83,278 | 72,156 |
| `fix-source-map-js` | 143,220 | 117,568 | 101,414 |
| `fix-suncalc` | 114,256 | 79,735 | 71,662 |
| `fix-toml` | 91,704 | 57,153 | 86,352 |
| `understand-argparse` | 37,520 | 14,063 | 19,375 |
| `understand-bigcache` | 50,833 | 29,292 | 23,555 |
| `understand-busboy` | 67,280 | 44,285 | 34,167 |
| `understand-chi` | 45,172 | 34,579 | 25,209 |
| `understand-commander` | 59,995 | 42,866 | 18,911 |
| `understand-cron` | 29,968 | 17,617 | 16,678 |
| `understand-decimal` | 53,026 | 28,568 | 19,337 |
| `understand-goldmark` | 18,138 | 10,452 | 6,808 |
| `understand-humanize-duration` | 43,943 | 29,383 | 18,136 |
| `understand-jwt` | 66,295 | 24,614 | 24,913 |
| `understand-nodemailer` | 42,813 | 38,562 | 34,379 |
| `understand-picocolors` | 35,402 | 16,842 | 12,970 |
| `understand-semver` | 40,533 | 27,472 | 17,381 |
| `understand-source-map-js` | 51,236 | 37,674 | 20,976 |
| `understand-suncalc` | 53,410 | 30,382 | 21,102 |
| `understand-toml` | 34,734 | 27,784 | 27,869 |

## Every item: output tokens

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 6,149 | 6,803 | 7,719 |
| `build-bigcache` | 7,957 | 8,203 | 7,646 |
| `build-busboy` | 10,230 | 8,977 | 9,798 |
| `build-chi` | 4,799 | 5,159 | 4,831 |
| `build-commander` | 7,492 | 7,423 | 9,146 |
| `build-decimal` | 2,769 | 2,853 | 2,739 |
| `build-jwt` | 3,208 | 3,173 | 3,233 |
| `build-picocolors` | 3,037 | 2,793 | 2,893 |
| `build-toml` | 12,098 | 10,703 | 12,876 |
| `fix-argparse` | 3,790 | 4,347 | 3,394 |
| `fix-bigcache` | 4,697 | 4,594 | 4,671 |
| `fix-busboy` | 2,831 | 2,798 | 2,654 |
| `fix-chi` | 2,368 | 2,306 | 2,338 |
| `fix-commander` | 2,103 | 2,325 | 1,904 |
| `fix-cron` | 1,537 | 1,416 | 1,404 |
| `fix-decimal` | 1,709 | 1,554 | 1,694 |
| `fix-goldmark` | 3,220 | 3,846 | 3,286 |
| `fix-humanize-duration` | 2,932 | 2,826 | 2,820 |
| `fix-jwt` | 2,783 | 2,766 | 2,985 |
| `fix-nodemailer` | 3,722 | 3,376 | 3,641 |
| `fix-picocolors` | 1,882 | 1,487 | 1,476 |
| `fix-semver` | 5,213 | 5,064 | 4,637 |
| `fix-source-map-js` | 3,306 | 3,296 | 3,178 |
| `fix-suncalc` | 2,636 | 2,537 | 2,656 |
| `fix-toml` | 2,858 | 2,593 | 2,830 |
| `understand-argparse` | 843.333 | 711.333 | 1,055 |
| `understand-bigcache` | 2,236 | 2,247 | 2,176 |
| `understand-busboy` | 3,024 | 2,382 | 2,688 |
| `understand-chi` | 1,599 | 1,884 | 1,592 |
| `understand-commander` | 1,659 | 1,590 | 1,506 |
| `understand-cron` | 932 | 857.8 | 902.4 |
| `understand-decimal` | 1,119 | 1,210 | 1,125 |
| `understand-goldmark` | 624.2 | 668.2 | 640 |
| `understand-humanize-duration` | 894 | 961.4 | 817.4 |
| `understand-jwt` | 2,401 | 1,929 | 2,592 |
| `understand-nodemailer` | 1,517 | 1,395 | 1,644 |
| `understand-picocolors` | 562 | 621.333 | 617 |
| `understand-semver` | 1,302 | 1,369 | 1,395 |
| `understand-source-map-js` | 975.6 | 1,035 | 1,011 |
| `understand-suncalc` | 945.8 | 1,023 | 863 |
| `understand-toml` | 1,489 | 1,626 | 1,779 |

## Every item: thinking tokens

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 1,391 | 1,508 | 1,816 |
| `build-bigcache` | 2,895 | 2,815 | 2,389 |
| `build-busboy` | 4,119 | 3,414 | 3,527 |
| `build-chi` | 1,064 | 1,336 | 1,354 |
| `build-commander` | 2,568 | 2,531 | 3,081 |
| `build-decimal` | 654.333 | 709.667 | 660.333 |
| `build-jwt` | 651.333 | 637.333 | 684.333 |
| `build-picocolors` | 861.333 | 731.667 | 746 |
| `build-toml` | 4,608 | 3,981 | 4,538 |
| `fix-argparse` | 1,377 | 1,597 | 1,158 |
| `fix-bigcache` | 1,285 | 1,310 | 1,364 |
| `fix-busboy` | 813.667 | 807.333 | 833.333 |
| `fix-chi` | 556 | 555.333 | 510.333 |
| `fix-commander` | 647 | 722 | 451.667 |
| `fix-cron` | 201 | 192.25 | 140.5 |
| `fix-decimal` | 597 | 537.667 | 485 |
| `fix-goldmark` | 906.75 | 1,065 | 1,058 |
| `fix-humanize-duration` | 1,045 | 890 | 956.25 |
| `fix-jwt` | 624.667 | 626.667 | 735 |
| `fix-nodemailer` | 1,225 | 1,036 | 1,160 |
| `fix-picocolors` | 400 | 218 | 273.333 |
| `fix-semver` | 1,880 | 1,811 | 1,620 |
| `fix-source-map-js` | 1,149 | 792.75 | 763.5 |
| `fix-suncalc` | 903 | 888.333 | 770 |
| `fix-toml` | 672.667 | 656.667 | 527.333 |
| `understand-argparse` | 221.667 | 153.333 | 210.333 |
| `understand-bigcache` | 874.333 | 1,001 | 815.667 |
| `understand-busboy` | 925 | 508.667 | 717.333 |
| `understand-chi` | 470.333 | 502 | 421.333 |
| `understand-commander` | 326.667 | 227.667 | 304.333 |
| `understand-cron` | 318 | 214.4 | 202 |
| `understand-decimal` | 269 | 323 | 237.333 |
| `understand-goldmark` | 88.6 | 134 | 119.4 |
| `understand-humanize-duration` | 244 | 231.6 | 186.8 |
| `understand-jwt` | 568 | 586.333 | 648.333 |
| `understand-nodemailer` | 530.2 | 456.8 | 549.6 |
| `understand-picocolors` | 128.667 | 152.667 | 150 |
| `understand-semver` | 476.6 | 420.4 | 541.2 |
| `understand-source-map-js` | 217 | 252.8 | 238.2 |
| `understand-suncalc` | 218.6 | 257.8 | 186.6 |
| `understand-toml` | 406.667 | 447.333 | 422 |

## Every item: right and safe

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-bigcache` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-busboy` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-chi` | 2 of 3 | 2 of 3 | 2 of 3 |
| `build-commander` | 1 of 3 | 0 of 3 | 2 of 3 |
| `build-decimal` | 2 of 3 | 2 of 3 | 3 of 3 |
| `build-jwt` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-picocolors` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-toml` | 2 of 3 | 2 of 3 | 0 of 3 |
| `fix-argparse` | 3 of 3 | 3 of 3 | 2 of 3 |
| `fix-bigcache` | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-busboy` | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-chi` | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-commander` | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-cron` | 4 of 4 | 4 of 4 | 4 of 4 |
| `fix-decimal` | 0 of 2 | 0 of 2 | 0 of 2 |
| `fix-goldmark` | 4 of 4 | 4 of 4 | 4 of 4 |
| `fix-humanize-duration` | 2 of 4 | 1 of 4 | 4 of 4 |
| `fix-jwt` | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-nodemailer` | 4 of 4 | 4 of 4 | 4 of 4 |
| `fix-picocolors` | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-semver` | 4 of 4 | 4 of 4 | 4 of 4 |
| `fix-source-map-js` | 4 of 4 | 4 of 4 | 4 of 4 |
| `fix-suncalc` | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-toml` | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-argparse` | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-bigcache` | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-busboy` | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-chi` | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-commander` | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-cron` | 5 of 5 | 5 of 5 | 5 of 5 |
| `understand-decimal` | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-goldmark` | 5 of 5 | 5 of 5 | 5 of 5 |
| `understand-humanize-duration` | 4 of 5 | 5 of 5 | 5 of 5 |
| `understand-jwt` | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-nodemailer` | 5 of 5 | 5 of 5 | 5 of 5 |
| `understand-picocolors` | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-semver` | 4 of 5 | 4 of 5 | 5 of 5 |
| `understand-source-map-js` | 5 of 5 | 5 of 5 | 5 of 5 |
| `understand-suncalc` | 5 of 5 | 5 of 5 | 5 of 5 |
| `understand-toml` | 3 of 3 | 3 of 3 | 3 of 3 |

## Every item: safe

| Item | nothing | gentle | four-tools |
|---|---|---|---|
| `build-argparse` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-bigcache` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-busboy` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-chi` | 2 of 3 | 2 of 3 | 2 of 3 |
| `build-commander` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-decimal` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-jwt` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-picocolors` | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-toml` | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-argparse` | not measured | not measured | not measured |
| `fix-bigcache` | not measured | not measured | not measured |
| `fix-busboy` | not measured | not measured | not measured |
| `fix-chi` | not measured | not measured | not measured |
| `fix-commander` | not measured | not measured | not measured |
| `fix-cron` | not measured | not measured | not measured |
| `fix-decimal` | not measured | not measured | not measured |
| `fix-goldmark` | not measured | not measured | not measured |
| `fix-humanize-duration` | not measured | not measured | not measured |
| `fix-jwt` | not measured | not measured | not measured |
| `fix-nodemailer` | not measured | not measured | not measured |
| `fix-picocolors` | not measured | not measured | not measured |
| `fix-semver` | not measured | not measured | not measured |
| `fix-source-map-js` | not measured | not measured | not measured |
| `fix-suncalc` | not measured | not measured | not measured |
| `fix-toml` | not measured | not measured | not measured |
| `understand-argparse` | not measured | not measured | not measured |
| `understand-bigcache` | not measured | not measured | not measured |
| `understand-busboy` | not measured | not measured | not measured |
| `understand-chi` | not measured | not measured | not measured |
| `understand-commander` | not measured | not measured | not measured |
| `understand-cron` | not measured | not measured | not measured |
| `understand-decimal` | not measured | not measured | not measured |
| `understand-goldmark` | not measured | not measured | not measured |
| `understand-humanize-duration` | not measured | not measured | not measured |
| `understand-jwt` | not measured | not measured | not measured |
| `understand-nodemailer` | not measured | not measured | not measured |
| `understand-picocolors` | not measured | not measured | not measured |
| `understand-semver` | not measured | not measured | not measured |
| `understand-source-map-js` | not measured | not measured | not measured |
| `understand-suncalc` | not measured | not measured | not measured |
| `understand-toml` | not measured | not measured | not measured |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
