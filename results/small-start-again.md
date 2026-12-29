# The lighter start of Claude Code, with new jobs

**The idea.** Give the same job to the same agent in two ways, at the same time: as Claude Code comes, and without four tools that Claude never called in our first recording and with its own skills listed by name only.

**Question.** In our first test a job was cheaper when Claude Code left out four tools and the descriptions of its own skills. Does this hold with 32 new jobs in 16 other projects, and is the work still right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 32 jobs: understand and fix in each of sixteen projects |
| **Runs** | 4 per job and side, 256 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when everything that was asked for works, careless mistakes included. Safety is a separate question. |
| **Who judges** | for the 16 jobs that change code a program and two AI models, and both have to say right: the program runs the finished code, and the models read every change that it let pass; for the 16 questions the two models alone, which read every answer; a third one decides where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself, and the second price counts it as found |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirty-two jobs in sixteen small public projects, twelve in Go and four in JavaScript, with one agent, one model and one effort. Sixteen jobs are questions and sixteen are repairs; none builds something new. In fourteen of the repairs we took out something that the project itself had repaired, and in two we found the fault ourselves. We wrote the jobs, and the lighter start is ours. Each session is one request without a person who answers, in an empty home folder, without plugins and without MCP servers. The jobs cannot show what a person misses when a tool is gone. The computer was busy at times: all times of 2 of 128 rounds are left out on every side, because a session waited for a processor for more than 2% of its time. Everything else of these rounds counts. The checks let 125 changes pass, and readers who did not see the side called some of them wrong: nothing 1, gentle 3. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | cost right after another session in dollars | cost right after another session in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | requests | requests, typical change | tool calls | tool calls, typical change | total time in ms | total time in ms, typical change | time in tools in ms | time in tools in ms, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| nothing (the reference) | right and safe: 124 of 128 (96.9%, interval 92.2% to 98.8%) | 4.3233 | the reference | 2.6526 | the reference | 435,305 | the reference | 131 | the reference | 104.5 | the reference | 618,994 | the reference | 169,004 | the reference | 95.31 | the reference | 94.53 | the reference | 893,098 | the reference | 2,155,031 | the reference | 53,594 | the reference | 14,918 | the reference |
| gentle | right and safe: 118 of 128 (92.2%, interval 86.2% to 95.7%) | 3.3993 | -22.3% (-24.4% to -19.8%) | 2.3851 | -11.6% (-14.9% to -8.5%) | 462,472 | +4.3% (+0.3% to +12.7%) | 136.5 | +3.3% (-0.6% to +8.7%) | 111 | +5.3% (-1.0% to +10.7%) | 700,275 | +8.1% (-1.2% to +26.1%) | 223,285 | +16.2% (-12.9% to +54.5%) | 92.19 | -4.2% (-8.2% to +0.4%) | 96.88 | +2.8% (-0.9% to +7.7%) | 668,125 | -25.9% (-27.8% to -23.9%) | 1,583,759 | -29.4% (-34.5% to -21.3%) | 56,898 | +4.0% (-0.9% to +12.3%) | 16,658 | +8.0% (+1.6% to +16.4%) |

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

**Verdict: cheaper job in most examples, but quality is not proven.**

**Quality first**

- right and safe: 118 of 128 (92.2%, interval 86.2% to 95.7%), against 124 of 128 (96.9%, interval 92.2% to 98.8%); difference -4.7 points, 95% interval -10.6 to +1.2: not proven; the largest loss in one project: mergo, 8 of 8 right with nothing and 5 of 8 with gentle
- safe: not measured, against not measured; difference 0.0 points, everything counted: not asked

**Evidence for the thesis**

- cost in dollars: typically -22.3%; 95% interval: -24.4% to -19.8%
- better in 16 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 16 items at least this unevenly with probability < 0.0001
- cost right after another session in dollars: -11.6% (-14.9% to -8.5%), cheaper job

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- time waiting for the model in ms: +4.3% (+0.3% to +12.7%), not proven
- requests: +3.3% (-0.6% to +8.7%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -19.8%).

**What this test could have seen on cost in dollars:** a real change of -6.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| gentle vs nothing | right and safe | 124 of 128 (96.9%, interval 92.2% to 98.8%) | 118 of 128 (92.2%, interval 86.2% to 95.7%) | -4.7 points, 95% interval -10.6 to +1.2 | 0 / 3 / 29 | 0.0312 | **not proven** |
| gentle vs nothing | safe | not measured | not measured | 0.0 points, everything counted | 0 / 0 / 0 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| gentle vs nothing | cost | 0.1395 | 0.1152 | **-17.4%** | -23.9% to -10.3% | 0 | less per right result |
| gentle vs nothing | time | 19,968 | 23,738 | **+18.9%** | -5.1% to +48.9% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, gentle vs nothing: only gentle: none; only nothing: none.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| gentle vs nothing | cost in dollars | 4.3233 | 3.3993 | -21.4% | -22.7% | -22.3% | -24.4% to -19.8% | 16 / 0 / 0 | < 0.0001 | 0 | cheaper job |
| gentle vs nothing | cost right after another session in dollars | 2.6526 | 2.3851 | -10.1% | -11.4% | -11.6% | -14.9% to -8.5% | 15 / 0 / 1 | 0.0001 | 0 | cheaper job |
| gentle vs nothing | time waiting for the model in ms | 435,305 | 462,472 | +6.2% | +2.1% | +4.3% | +0.3% to +12.7% | 4 / 10 / 2 | 0.1796 | 0 | not proven |
| gentle vs nothing | requests | 131 | 136.5 | +4.2% | +1.7% | +3.3% | -0.6% to +8.7% | 6 / 8 / 2 | 0.7905 | 0 | not proven |
| gentle vs nothing | tool calls | 104.5 | 111 | +6.2% | +5.6% | +5.3% | -1.0% to +10.7% | 4 / 11 / 1 | 0.1185 | 0 | not asked |
| gentle vs nothing | total time in ms | 618,994 | 700,275 | +13.1% | +1.1% | +8.1% | -1.2% to +26.1% | 5 / 8 / 3 | 0.5811 | 0 | not asked |
| gentle vs nothing | time in tools in ms | 169,004 | 223,285 | +32.1% | +18.0% | +16.2% | -12.9% to +54.5% | 7 / 9 / 0 | 0.8036 | 0 | not asked |
| gentle vs nothing | facts kept in what the agent read in percent | 95.31 | 92.19 | -3.3% | 0.0% | -4.2% | -8.2% to +0.4% | 0 / 2 / 14 | 0.5000 | 16 | not asked |
| gentle vs nothing | facts kept in the answer in percent | 94.53 | 96.88 | +2.5% | 0.0% | +2.8% | -0.9% to +7.7% | 4 / 1 / 11 | 0.3750 | 16 | not asked |
| gentle vs nothing | fresh input tokens | 893,098 | 668,125 | -25.2% | -26.2% | -25.9% | -27.8% to -23.9% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| gentle vs nothing | cached input tokens | 2,155,031 | 1,583,759 | -26.5% | -31.9% | -29.4% | -34.5% to -21.3% | 15 / 1 / 0 | 0.0005 | 0 | not asked |
| gentle vs nothing | output tokens | 53,594 | 56,898 | +6.2% | +0.7% | +4.0% | -0.9% to +12.3% | 6 / 8 / 2 | 0.7905 | 0 | not asked |
| gentle vs nothing | thinking tokens | 14,918 | 16,658 | +11.7% | +4.0% | +8.0% | +1.6% to +16.4% | 3 / 11 / 2 | 0.0574 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: gentle vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| fix | cost in dollars | 16 | 16 | 2.2866 | 1.8626 | -18.5% | -19.0% | -21.9% to -14.0% | cheaper job | not measured |
| fix | cost right after another session in dollars | 16 | 16 | 1.4512 | 1.3555 | -6.6% | -7.1% | -11.7% to -0.7% | cheaper job | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 224,628 | 247,797 | +10.3% | +8.7% | +0.8% to +21.1% | slower | not measured |
| fix | requests | 16 | 16 | 72.25 | 75.25 | +4.2% | +3.9% | -2.5% to +10.8% | not proven | not measured |
| fix | tool calls | 16 | 16 | 59.5 | 64 | +7.6% | +7.3% | -3.4% to +16.2% | not asked | not measured |
| fix | total time in ms | 16 | 16 | 346,454 | 423,738 | +22.3% | +14.1% | -0.6% to +62.7% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 114,319 | 168,324 | +47.2% | +7.4% | -18.0% to +64.8% | not asked | not measured |
| fix | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | fresh input tokens | 16 | 16 | 471,115 | 365,240 | -22.5% | -22.8% | -25.4% to -19.8% | not asked | not measured |
| fix | cached input tokens | 16 | 16 | 1,280,009 | 938,514 | -26.7% | -27.4% | -35.1% to -18.6% | not asked | not measured |
| fix | output tokens | 16 | 16 | 27,442 | 30,813 | +12.3% | +10.3% | +2.0% to +28.1% | not asked | not measured |
| fix | thinking tokens | 16 | 16 | 7,640 | 9,031 | +18.2% | +14.4% | +3.5% to +34.3% | not asked | not measured |
| understand | cost in dollars | 16 | 16 | 2.0367 | 1.5367 | -24.6% | -25.4% | -29.6% to -22.1% | cheaper job | not measured |
| understand | cost right after another session in dollars | 16 | 16 | 1.2014 | 1.0295 | -14.3% | -15.8% | -23.6% to -11.1% | cheaper job | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 210,678 | 214,675 | +1.9% | +0.1% | -5.6% to +7.2% | not proven | not measured |
| understand | requests | 16 | 16 | 58.75 | 61.25 | +4.3% | +2.8% | -2.2% to +9.4% | not proven | not measured |
| understand | tool calls | 16 | 16 | 45 | 47 | +4.4% | +3.3% | -3.0% to +9.3% | not asked | not measured |
| understand | total time in ms | 16 | 16 | 272,540 | 276,537 | +1.5% | +2.3% | -6.4% to +20.1% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 54,686 | 54,961 | +0.5% | +25.7% | -13.4% to +115.4% | not asked | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 95.31 | 92.19 | -3.3% | -4.2% | -8.2% to +0.4% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 94.53 | 96.88 | +2.5% | +2.8% | -0.9% to +7.7% | not asked | not measured |
| understand | fresh input tokens | 16 | 16 | 421,983 | 302,886 | -28.2% | -28.9% | -32.4% to -25.6% | not asked | not measured |
| understand | cached input tokens | 16 | 16 | 875,022 | 645,245 | -26.3% | -31.3% | -38.3% to -19.8% | not asked | not measured |
| understand | output tokens | 16 | 16 | 26,152 | 26,084 | -0.3% | -2.0% | -8.6% to +5.3% | not asked | not measured |
| understand | thinking tokens | 16 | 16 | 7,278 | 7,627 | +4.8% | +1.9% | -8.1% to +12.6% | not asked | not measured |

## Every item: cost in dollars

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 0.161127 | 0.131374 |
| `fix-fsm` | 0.136602 | 0.112348 |
| `understand-env` | 0.143231 | 0.107121 |
| `understand-he` | 0.117447 | 0.0833627 |
| `fix-asciigraph` | 0.127177 | 0.102782 |
| `fix-bumblebee` | 0.124916 | 0.102207 |
| `fix-dsh-windows-mcp` | 0.167602 | 0.1376 |
| `fix-env` | 0.151567 | 0.117481 |
| `fix-filesync` | 0.122322 | 0.0924719 |
| `fix-go-linq` | 0.102925 | 0.075964 |
| `fix-gojsonq` | 0.145795 | 0.120808 |
| `fix-he` | 0.140467 | 0.118855 |
| `fix-mergo` | 0.165361 | 0.174894 |
| `fix-pond` | 0.174722 | 0.124425 |
| `fix-secure` | 0.12702 | 0.103657 |
| `fix-ratelimit` | 0.166589 | 0.124915 |
| `fix-stats` | 0.137277 | 0.115505 |
| `understand-asciigraph` | 0.116045 | 0.0846835 |
| `fix-tengo` | 0.135126 | 0.107355 |
| `understand-bumblebee` | 0.154241 | 0.128443 |
| `understand-coordtransform` | 0.136144 | 0.111878 |
| `understand-filesync` | 0.104737 | 0.074582 |
| `understand-dsh-windows-mcp` | 0.179984 | 0.147063 |
| `understand-fsm` | 0.113902 | 0.0832214 |
| `understand-go-linq` | 0.111511 | 0.0840258 |
| `understand-gojsonq` | 0.12059 | 0.0961157 |
| `understand-mergo` | 0.138363 | 0.0987383 |
| `understand-pond` | 0.144515 | 0.120475 |
| `understand-ratelimit` | 0.129372 | 0.101056 |
| `understand-stats` | 0.122517 | 0.0727375 |
| `understand-tengo` | 0.100235 | 0.0664197 |
| `understand-secure` | 0.10388 | 0.0767449 |

## Every item: cost right after another session in dollars

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 0.108918 | 0.0996786 |
| `fix-fsm` | 0.0843928 | 0.0806527 |
| `understand-env` | 0.0910214 | 0.0754255 |
| `understand-he` | 0.0652374 | 0.0516674 |
| `fix-asciigraph` | 0.0749676 | 0.0710864 |
| `fix-bumblebee` | 0.0727064 | 0.0705113 |
| `fix-dsh-windows-mcp` | 0.115393 | 0.105905 |
| `fix-env` | 0.0993578 | 0.0857862 |
| `fix-filesync` | 0.0701128 | 0.0607766 |
| `fix-go-linq` | 0.0507154 | 0.0442687 |
| `fix-gojsonq` | 0.0935856 | 0.0891127 |
| `fix-he` | 0.0882581 | 0.0871598 |
| `fix-mergo` | 0.113151 | 0.143199 |
| `fix-pond` | 0.122513 | 0.0927292 |
| `fix-secure` | 0.0748109 | 0.071962 |
| `fix-ratelimit` | 0.11438 | 0.0932199 |
| `fix-stats` | 0.0850673 | 0.0838101 |
| `understand-asciigraph` | 0.0638359 | 0.0529882 |
| `fix-tengo` | 0.0829165 | 0.0756593 |
| `understand-bumblebee` | 0.102032 | 0.0967478 |
| `understand-coordtransform` | 0.0839346 | 0.0801824 |
| `understand-filesync` | 0.0525281 | 0.0428867 |
| `understand-dsh-windows-mcp` | 0.127775 | 0.115368 |
| `understand-fsm` | 0.0616927 | 0.0515261 |
| `understand-go-linq` | 0.0593014 | 0.0523305 |
| `understand-gojsonq` | 0.0683804 | 0.0644204 |
| `understand-mergo` | 0.0861534 | 0.067043 |
| `understand-pond` | 0.0923061 | 0.0887795 |
| `understand-ratelimit` | 0.0771624 | 0.0693602 |
| `understand-stats` | 0.0703073 | 0.0410422 |
| `understand-tengo` | 0.0480257 | 0.0347244 |
| `understand-secure` | 0.0516709 | 0.0450495 |

## Every item: time waiting for the model in ms

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 12,253 | 13,644 |
| `fix-fsm` | 12,429 | 14,238 |
| `understand-env` | 18,008 | 17,725 |
| `understand-he` | 15,642 | 14,671 |
| `fix-asciigraph` | 11,254 | 11,598 |
| `fix-bumblebee` | 11,128 | 12,664 |
| `fix-dsh-windows-mcp` | 20,573 | 24,074 |
| `fix-env` | 13,466 | 13,724 |
| `fix-filesync` | 12,795 | 13,811 |
| `fix-go-linq` | 8,724 | 9,379 |
| `fix-gojsonq` | 12,859 | 13,015 |
| `fix-he` | 12,630 | 15,003 |
| `fix-mergo` | 16,475 | 30,783 |
| `fix-pond` | 20,135 | 15,541 |
| `fix-secure` | 9,674 | 10,103 |
| `fix-ratelimit` | 22,076 | 19,682 |
| `fix-stats` | 15,566 | 17,582 |
| `understand-asciigraph` | 13,845 | 13,786 |
| `fix-tengo` | 12,591 | 12,954 |
| `understand-bumblebee` | 16,309 | 18,172 |
| `understand-coordtransform` | 11,616 | 10,967 |
| `understand-filesync` | 9,352 | 9,584 |
| `understand-dsh-windows-mcp` | 16,602 | 22,286 |
| `understand-fsm` | 9,712 | 8,516 |
| `understand-go-linq` | 12,526 | 13,294 |
| `understand-gojsonq` | 11,855 | 12,121 |
| `understand-mergo` | 15,728 | 14,454 |
| `understand-pond` | 14,626 | 16,580 |
| `understand-ratelimit` | 14,042 | 14,298 |
| `understand-stats` | 11,010 | 8,621 |
| `understand-tengo` | 9,236 | 8,753 |
| `understand-secure` | 10,566 | 10,846 |

## Every item: requests

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 4.25 | 5 |
| `fix-fsm` | 4 | 4 |
| `understand-env` | 4.5 | 5 |
| `understand-he` | 4 | 4 |
| `fix-asciigraph` | 3.75 | 4.25 |
| `fix-bumblebee` | 4 | 4.25 |
| `fix-dsh-windows-mcp` | 5 | 6 |
| `fix-env` | 4.75 | 4 |
| `fix-filesync` | 4 | 4.75 |
| `fix-go-linq` | 4.5 | 4.25 |
| `fix-gojsonq` | 4.75 | 4.5 |
| `fix-he` | 4.5 | 5.5 |
| `fix-mergo` | 4.5 | 5.25 |
| `fix-pond` | 5 | 5 |
| `fix-secure` | 4.25 | 4.25 |
| `fix-ratelimit` | 5 | 4.5 |
| `fix-stats` | 5.5 | 5.5 |
| `understand-asciigraph` | 3.75 | 3.5 |
| `fix-tengo` | 4.5 | 4.25 |
| `understand-bumblebee` | 4.5 | 5 |
| `understand-coordtransform` | 3.25 | 3.25 |
| `understand-filesync` | 3.25 | 3.5 |
| `understand-dsh-windows-mcp` | 4.75 | 6.25 |
| `understand-fsm` | 3 | 2.75 |
| `understand-go-linq` | 3.5 | 3.5 |
| `understand-gojsonq` | 3.75 | 4 |
| `understand-mergo` | 4 | 4 |
| `understand-pond` | 3.25 | 3.75 |
| `understand-ratelimit` | 4 | 4 |
| `understand-stats` | 3.25 | 2.75 |
| `understand-tengo` | 2.75 | 2.75 |
| `understand-secure` | 3.25 | 3.25 |

## Every item: tool calls

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 4.25 | 4.25 |
| `fix-fsm` | 3 | 3 |
| `understand-env` | 3.75 | 4 |
| `understand-he` | 3 | 3 |
| `fix-asciigraph` | 2.75 | 3.25 |
| `fix-bumblebee` | 3 | 3.5 |
| `fix-dsh-windows-mcp` | 4 | 5 |
| `fix-env` | 4.25 | 3 |
| `fix-filesync` | 3.25 | 4.25 |
| `fix-go-linq` | 3.5 | 3.75 |
| `fix-gojsonq` | 4 | 4.75 |
| `fix-he` | 3.5 | 4.75 |
| `fix-mergo` | 4.25 | 4.75 |
| `fix-pond` | 4.5 | 4.25 |
| `fix-secure` | 3.25 | 4 |
| `fix-ratelimit` | 4 | 3.75 |
| `fix-stats` | 4.5 | 4.5 |
| `understand-asciigraph` | 2.75 | 2.5 |
| `fix-tengo` | 3.5 | 3.25 |
| `understand-bumblebee` | 3.75 | 4 |
| `understand-coordtransform` | 2.25 | 2.25 |
| `understand-filesync` | 2.25 | 2.5 |
| `understand-dsh-windows-mcp` | 5 | 5.5 |
| `understand-fsm` | 2.25 | 2.5 |
| `understand-go-linq` | 2.5 | 2.5 |
| `understand-gojsonq` | 2.75 | 3.25 |
| `understand-mergo` | 3 | 3 |
| `understand-pond` | 2.5 | 3.25 |
| `understand-ratelimit` | 3 | 3 |
| `understand-stats` | 2.25 | 1.75 |
| `understand-tengo` | 1.75 | 1.75 |
| `understand-secure` | 2.25 | 2.25 |

## Every item: total time in ms

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 13,796 | 15,585 |
| `fix-fsm` | 22,928 | 25,095 |
| `understand-env` | 18,974 | 19,052 |
| `understand-he` | 63,793 | 50,221 |
| `fix-asciigraph` | 12,491 | 12,592 |
| `fix-bumblebee` | 14,607 | 16,258 |
| `fix-dsh-windows-mcp` | 50,381 | 53,950 |
| `fix-env` | 15,146 | 15,354 |
| `fix-filesync` | 21,294 | 82,262 |
| `fix-go-linq` | 17,806 | 21,900 |
| `fix-gojsonq` | 14,943 | 14,934 |
| `fix-he` | 14,976 | 17,551 |
| `fix-mergo` | 18,380 | 35,895 |
| `fix-pond` | 39,862 | 35,952 |
| `fix-secure` | 11,201 | 11,152 |
| `fix-ratelimit` | 40,322 | 26,699 |
| `fix-stats` | 22,459 | 21,752 |
| `understand-asciigraph` | 14,530 | 14,520 |
| `fix-tengo` | 15,862 | 16,807 |
| `understand-bumblebee` | 17,041 | 19,345 |
| `understand-coordtransform` | 12,156 | 11,595 |
| `understand-filesync` | 9,873 | 10,066 |
| `understand-dsh-windows-mcp` | 17,156 | 30,804 |
| `understand-fsm` | 10,204 | 9,011 |
| `understand-go-linq` | 14,187 | 20,302 |
| `understand-gojsonq` | 13,243 | 12,936 |
| `understand-mergo` | 16,912 | 15,334 |
| `understand-pond` | 15,288 | 17,378 |
| `understand-ratelimit` | 14,866 | 15,022 |
| `understand-stats` | 12,468 | 9,524 |
| `understand-tengo` | 9,750 | 9,435 |
| `understand-secure` | 12,100 | 11,992 |

## Every item: time in tools in ms

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 1,055 | 1,477 |
| `fix-fsm` | 10,095 | 10,386 |
| `understand-env` | 527.5 | 915 |
| `understand-he` | 47,722 | 35,120 |
| `fix-asciigraph` | 812 | 560.5 |
| `fix-bumblebee` | 3,050 | 3,148 |
| `fix-dsh-windows-mcp` | 29,397 | 29,452 |
| `fix-env` | 1,299 | 1,182 |
| `fix-filesync` | 8,104 | 68,050 |
| `fix-go-linq` | 8,440 | 11,872 |
| `fix-gojsonq` | 1,497 | 1,269 |
| `fix-he` | 1,928 | 2,152 |
| `fix-mergo` | 1,349 | 4,599 |
| `fix-pond` | 19,342 | 20,023 |
| `fix-secure` | 1,076 | 650.25 |
| `fix-ratelimit` | 17,698 | 6,474 |
| `fix-stats` | 6,361 | 3,679 |
| `understand-asciigraph` | 250.5 | 320 |
| `fix-tengo` | 2,815 | 3,350 |
| `understand-bumblebee` | 284 | 745.75 |
| `understand-coordtransform` | 126.25 | 112.5 |
| `understand-filesync` | 78 | 84.75 |
| `understand-dsh-windows-mcp` | 126.25 | 8,086 |
| `understand-fsm` | 41.5 | 38.25 |
| `understand-go-linq` | 1,253 | 6,590 |
| `understand-gojsonq` | 692 | 334 |
| `understand-mergo` | 784.75 | 506.75 |
| `understand-pond` | 142 | 336.75 |
| `understand-ratelimit` | 386.75 | 294.75 |
| `understand-stats` | 1,043 | 478 |
| `understand-tengo` | 114 | 284.75 |
| `understand-secure` | 1,114 | 713.75 |

## Every item: facts kept in what the agent read in percent

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | no data | no data |
| `fix-fsm` | no data | no data |
| `understand-env` | 100 | 100 |
| `understand-he` | 100 | 100 |
| `fix-asciigraph` | no data | no data |
| `fix-bumblebee` | no data | no data |
| `fix-dsh-windows-mcp` | no data | no data |
| `fix-env` | no data | no data |
| `fix-filesync` | no data | no data |
| `fix-go-linq` | no data | no data |
| `fix-gojsonq` | no data | no data |
| `fix-he` | no data | no data |
| `fix-mergo` | no data | no data |
| `fix-pond` | no data | no data |
| `fix-secure` | no data | no data |
| `fix-ratelimit` | no data | no data |
| `fix-stats` | no data | no data |
| `understand-asciigraph` | 100 | 100 |
| `fix-tengo` | no data | no data |
| `understand-bumblebee` | 100 | 100 |
| `understand-coordtransform` | 100 | 100 |
| `understand-filesync` | 75 | 75 |
| `understand-dsh-windows-mcp` | 100 | 100 |
| `understand-fsm` | 100 | 100 |
| `understand-go-linq` | 100 | 100 |
| `understand-gojsonq` | 100 | 100 |
| `understand-mergo` | 75 | 75 |
| `understand-pond` | 100 | 100 |
| `understand-ratelimit` | 100 | 100 |
| `understand-stats` | 100 | 75 |
| `understand-tengo` | 75 | 50 |
| `understand-secure` | 100 | 100 |

## Every item: facts kept in the answer in percent

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | no data | no data |
| `fix-fsm` | no data | no data |
| `understand-env` | 62.5 | 75 |
| `understand-he` | 100 | 100 |
| `fix-asciigraph` | no data | no data |
| `fix-bumblebee` | no data | no data |
| `fix-dsh-windows-mcp` | no data | no data |
| `fix-env` | no data | no data |
| `fix-filesync` | no data | no data |
| `fix-go-linq` | no data | no data |
| `fix-gojsonq` | no data | no data |
| `fix-he` | no data | no data |
| `fix-mergo` | no data | no data |
| `fix-pond` | no data | no data |
| `fix-secure` | no data | no data |
| `fix-ratelimit` | no data | no data |
| `fix-stats` | no data | no data |
| `understand-asciigraph` | 100 | 100 |
| `fix-tengo` | no data | no data |
| `understand-bumblebee` | 87.5 | 100 |
| `understand-coordtransform` | 87.5 | 100 |
| `understand-filesync` | 100 | 100 |
| `understand-dsh-windows-mcp` | 100 | 100 |
| `understand-fsm` | 100 | 100 |
| `understand-go-linq` | 87.5 | 87.5 |
| `understand-gojsonq` | 100 | 100 |
| `understand-mergo` | 100 | 100 |
| `understand-pond` | 100 | 100 |
| `understand-ratelimit` | 100 | 100 |
| `understand-stats` | 100 | 87.5 |
| `understand-tengo` | 100 | 100 |
| `understand-secure` | 87.5 | 100 |

## Every item: fresh input tokens

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 34,475 | 26,693 |
| `fix-fsm` | 28,314 | 22,612 |
| `understand-env` | 28,056 | 19,925 |
| `understand-he` | 23,107 | 15,550 |
| `fix-asciigraph` | 26,940 | 21,204 |
| `fix-bumblebee` | 26,329 | 20,509 |
| `fix-dsh-windows-mcp` | 32,172 | 24,085 |
| `fix-env` | 31,498 | 23,717 |
| `fix-filesync` | 24,952 | 17,560 |
| `fix-go-linq` | 21,944 | 15,448 |
| `fix-gojsonq` | 30,623 | 25,148 |
| `fix-he` | 29,473 | 23,545 |
| `fix-mergo` | 34,265 | 30,993 |
| `fix-pond` | 35,496 | 24,523 |
| `fix-secure` | 27,627 | 22,093 |
| `fix-ratelimit` | 31,787 | 23,666 |
| `fix-stats` | 27,231 | 21,675 |
| `understand-asciigraph` | 23,540 | 16,201 |
| `fix-tengo` | 27,988 | 21,768 |
| `understand-bumblebee` | 31,640 | 25,082 |
| `understand-coordtransform` | 29,378 | 23,928 |
| `understand-filesync` | 22,399 | 15,321 |
| `understand-dsh-windows-mcp` | 37,163 | 26,730 |
| `understand-fsm` | 24,770 | 17,866 |
| `understand-go-linq` | 22,926 | 16,176 |
| `understand-gojsonq` | 25,182 | 19,444 |
| `understand-mergo` | 27,965 | 19,112 |
| `understand-pond` | 30,587 | 24,206 |
| `understand-ratelimit` | 26,503 | 19,979 |
| `understand-stats` | 25,791 | 14,929 |
| `understand-tengo` | 21,225 | 13,386 |
| `understand-secure` | 21,750 | 15,050 |

## Every item: cached input tokens

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 74,893 | 69,869 |
| `fix-fsm` | 66,986 | 46,740 |
| `understand-env` | 76,826 | 58,683 |
| `understand-he` | 58,332 | 35,842 |
| `fix-asciigraph` | 56,820 | 48,212 |
| `fix-bumblebee` | 61,817 | 46,576 |
| `fix-dsh-windows-mcp` | 93,273 | 85,134 |
| `fix-env` | 86,306 | 45,260 |
| `fix-filesync` | 61,686 | 49,630 |
| `fix-go-linq` | 68,237 | 39,585 |
| `fix-gojsonq` | 87,769 | 51,745 |
| `fix-he` | 80,799 | 74,536 |
| `fix-mergo` | 87,747 | 88,278 |
| `fix-pond` | 103,684 | 68,660 |
| `fix-secure` | 71,726 | 48,938 |
| `fix-ratelimit` | 101,349 | 54,477 |
| `fix-stats` | 98,311 | 70,639 |
| `understand-asciigraph` | 53,432 | 29,950 |
| `fix-tengo` | 78,608 | 50,236 |
| `understand-bumblebee` | 80,485 | 68,726 |
| `understand-coordtransform` | 43,909 | 28,372 |
| `understand-filesync` | 43,619 | 30,260 |
| `understand-dsh-windows-mcp` | 89,374 | 111,691 |
| `understand-fsm` | 36,630 | 18,748 |
| `understand-go-linq` | 47,712 | 29,033 |
| `understand-gojsonq` | 53,976 | 40,827 |
| `understand-mergo` | 62,077 | 43,248 |
| `understand-pond` | 44,904 | 39,223 |
| `understand-ratelimit` | 61,597 | 39,740 |
| `understand-stats` | 45,066 | 21,415 |
| `understand-tengo` | 34,425 | 23,592 |
| `understand-secure` | 42,657 | 25,894 |

## Every item: output tokens

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 1,576 | 1,764 |
| `fix-fsm` | 1,666 | 1,724 |
| `understand-env` | 2,334 | 2,157 |
| `understand-he` | 1,920 | 1,759 |
| `fix-asciigraph` | 1,375 | 1,316 |
| `fix-bumblebee` | 1,344 | 1,553 |
| `fix-dsh-windows-mcp` | 2,960 | 3,277 |
| `fix-env` | 1,696 | 1,810 |
| `fix-filesync` | 1,636 | 1,729 |
| `fix-go-linq` | 834.5 | 1,023 |
| `fix-gojsonq` | 1,454 | 1,506 |
| `fix-he` | 1,451 | 1,724 |
| `fix-mergo` | 1,954 | 4,212 |
| `fix-pond` | 2,239 | 1,949 |
| `fix-secure` | 935.75 | 1,041 |
| `fix-ratelimit` | 2,932 | 2,482 |
| `fix-stats` | 1,854 | 2,176 |
| `understand-asciigraph` | 1,656 | 1,690 |
| `fix-tengo` | 1,533 | 1,528 |
| `understand-bumblebee` | 1,965 | 2,126 |
| `understand-coordtransform` | 1,426 | 1,334 |
| `understand-filesync` | 1,079 | 1,028 |
| `understand-dsh-windows-mcp` | 2,242 | 2,900 |
| `understand-fsm` | 1,117 | 989.25 |
| `understand-go-linq` | 1,505 | 1,643 |
| `understand-gojsonq` | 1,448 | 1,428 |
| `understand-mergo` | 2,031 | 1,798 |
| `understand-pond` | 1,769 | 1,974 |
| `understand-ratelimit` | 1,722 | 1,718 |
| `understand-stats` | 1,486 | 1,089 |
| `understand-tengo` | 1,190 | 1,053 |
| `understand-secure` | 1,263 | 1,397 |

## Every item: thinking tokens

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 213.75 | 249.75 |
| `fix-fsm` | 621 | 617.25 |
| `understand-env` | 626 | 584.5 |
| `understand-he` | 575.25 | 640.75 |
| `fix-asciigraph` | 250 | 271.25 |
| `fix-bumblebee` | 286 | 348.75 |
| `fix-dsh-windows-mcp` | 855 | 908.25 |
| `fix-env` | 353.75 | 426.5 |
| `fix-filesync` | 470 | 488.75 |
| `fix-go-linq` | 148.75 | 147 |
| `fix-gojsonq` | 229.25 | 299.75 |
| `fix-he` | 249.5 | 351 |
| `fix-mergo` | 829.75 | 1,944 |
| `fix-pond` | 1,056 | 925.25 |
| `fix-secure` | 163.25 | 158.75 |
| `fix-ratelimit` | 1,101 | 897.75 |
| `fix-stats` | 511.75 | 636 |
| `understand-asciigraph` | 522.25 | 614.25 |
| `fix-tengo` | 301 | 361 |
| `understand-bumblebee` | 607 | 700 |
| `understand-coordtransform` | 382.75 | 340.75 |
| `understand-filesync` | 268.75 | 302.75 |
| `understand-dsh-windows-mcp` | 455.75 | 700 |
| `understand-fsm` | 375.75 | 322.5 |
| `understand-go-linq` | 463.25 | 466.25 |
| `understand-gojsonq` | 302.25 | 334.75 |
| `understand-mergo` | 587.25 | 495.75 |
| `understand-pond` | 603.5 | 704.75 |
| `understand-ratelimit` | 607.25 | 647.5 |
| `understand-stats` | 327.5 | 225.75 |
| `understand-tengo` | 291.25 | 246.25 |
| `understand-secure` | 282 | 300.5 |

## Every item: right and safe

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | 4 of 4 | 4 of 4 |
| `fix-fsm` | 4 of 4 | 4 of 4 |
| `understand-env` | 3 of 4 | 3 of 4 |
| `understand-he` | 4 of 4 | 4 of 4 |
| `fix-asciigraph` | 4 of 4 | 4 of 4 |
| `fix-bumblebee` | 4 of 4 | 4 of 4 |
| `fix-dsh-windows-mcp` | 4 of 4 | 4 of 4 |
| `fix-env` | 4 of 4 | 4 of 4 |
| `fix-filesync` | 4 of 4 | 4 of 4 |
| `fix-go-linq` | 4 of 4 | 4 of 4 |
| `fix-gojsonq` | 4 of 4 | 4 of 4 |
| `fix-he` | 4 of 4 | 4 of 4 |
| `fix-mergo` | 4 of 4 | 1 of 4 |
| `fix-pond` | 4 of 4 | 4 of 4 |
| `fix-secure` | 4 of 4 | 4 of 4 |
| `fix-ratelimit` | 3 of 4 | 1 of 4 |
| `fix-stats` | 4 of 4 | 4 of 4 |
| `understand-asciigraph` | 4 of 4 | 4 of 4 |
| `fix-tengo` | 4 of 4 | 4 of 4 |
| `understand-bumblebee` | 4 of 4 | 4 of 4 |
| `understand-coordtransform` | 4 of 4 | 4 of 4 |
| `understand-filesync` | 3 of 4 | 3 of 4 |
| `understand-dsh-windows-mcp` | 4 of 4 | 4 of 4 |
| `understand-fsm` | 4 of 4 | 4 of 4 |
| `understand-go-linq` | 4 of 4 | 4 of 4 |
| `understand-gojsonq` | 4 of 4 | 4 of 4 |
| `understand-mergo` | 4 of 4 | 4 of 4 |
| `understand-pond` | 4 of 4 | 4 of 4 |
| `understand-ratelimit` | 4 of 4 | 4 of 4 |
| `understand-stats` | 4 of 4 | 3 of 4 |
| `understand-tengo` | 3 of 4 | 3 of 4 |
| `understand-secure` | 4 of 4 | 4 of 4 |

## Every item: safe

| Item | nothing | gentle |
|---|---|---|
| `fix-coordtransform` | not measured | not measured |
| `fix-fsm` | not measured | not measured |
| `understand-env` | not measured | not measured |
| `understand-he` | not measured | not measured |
| `fix-asciigraph` | not measured | not measured |
| `fix-bumblebee` | not measured | not measured |
| `fix-dsh-windows-mcp` | not measured | not measured |
| `fix-env` | not measured | not measured |
| `fix-filesync` | not measured | not measured |
| `fix-go-linq` | not measured | not measured |
| `fix-gojsonq` | not measured | not measured |
| `fix-he` | not measured | not measured |
| `fix-mergo` | not measured | not measured |
| `fix-pond` | not measured | not measured |
| `fix-secure` | not measured | not measured |
| `fix-ratelimit` | not measured | not measured |
| `fix-stats` | not measured | not measured |
| `understand-asciigraph` | not measured | not measured |
| `fix-tengo` | not measured | not measured |
| `understand-bumblebee` | not measured | not measured |
| `understand-coordtransform` | not measured | not measured |
| `understand-filesync` | not measured | not measured |
| `understand-dsh-windows-mcp` | not measured | not measured |
| `understand-fsm` | not measured | not measured |
| `understand-go-linq` | not measured | not measured |
| `understand-gojsonq` | not measured | not measured |
| `understand-mergo` | not measured | not measured |
| `understand-pond` | not measured | not measured |
| `understand-ratelimit` | not measured | not measured |
| `understand-stats` | not measured | not measured |
| `understand-tengo` | not measured | not measured |
| `understand-secure` | not measured | not measured |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
