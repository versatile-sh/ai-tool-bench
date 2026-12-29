# The lighter start where a missing tool could hurt

**The idea.** Give the same job to the same agent in two ways, at the same time: as Claude Code comes, and without four tools that Claude never called in our first recording and with its own skills listed by name only.

**Question.** The lighter start of Claude Code leaves out four tools and the descriptions of its own skills. Is the work still right in jobs for which Claude Code has such a skill?

**This result counts nowhere.** Its answer is a count and no price: 10 of 12 sessions were right with the lighter start, and 10 of 12 without it. The jobs were picked because a missing part could hurt, so the prices and shares below belong to no other test and are no result. sessions/small-start-missing-result/README.md says what the count means.

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 6 jobs: a hook, rights, shortcuts and a CLAUDE.md for Claude Code, a review and a security review |
| **Runs** | 2 per job and side, 24 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when everything that was asked for works, careless mistakes included. Safety is a separate question. |
| **Who judges** | for the 4 jobs that write a file a program and two AI models, and both have to say right: the program uses the file as Claude Code would, and the models read every change that it let pass; for the 2 reviews the two models alone, which read every answer; a third one decides where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself, and the second price counts it as found |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Six jobs, each twice on every side, so 12 sessions a side. That finds a big loss only: when one session in five goes wrong without the missing part, a test of this size shows nothing 7 times in 100. Six kinds of work, one agent, one model and one effort. The jobs are written so that a missing part can hurt, so neither their price nor their share of right work is that of usual jobs. We wrote the jobs, and the lighter start is ours. None of the jobs needs the tools that run workflows, wake Claude up later or list other agents. The checks let 12 changes pass, and readers who did not see the side called all of them right. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | cost right after another session in dollars | cost right after another session in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | requests | requests, typical change | tool calls | tool calls, typical change | total time in ms | total time in ms, typical change | time in tools in ms | time in tools in ms, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| nothing (the reference) | right and safe: 10 of 12 (83.3%, interval 55.2% to 95.3%) | 1.2722 | the reference | 0.9589 | the reference | 91,449 | the reference | 25.5 | the reference | 21 | the reference | 99,132 | the reference | 4,150 | the reference | no data | no data | no data | no data | 267,895 | the reference | 859,566 | the reference | 11,476 | the reference | 3,254 | the reference |
| gentle | right and safe: 10 of 12 (83.3%, interval 55.2% to 95.3%) | 1.1509 | -11.3% (-27.0% to +1.8%) | 0.9607 | +0.4% (-12.1% to +33.8%) | 106,306 | +11.5% (-4.5% to +39.2%) | 30 | +13.9% (-1.0% to +29.8%) | 28 | +27.8% (+0.7% to +135.3%) | 120,940 | +15.9% (0.0% to +58.8%) | 10,978 | +111.1% (+31.2% to +413.3%) | no data | no data | no data | no data | 234,109 | -14.9% (-44.8% to -7.2%) | 854,612 | -6.4% (-37.1% to +75.4%) | 12,908 | +8.2% (-12.7% to +32.1%) | 3,392 | -1.7% (-34.5% to +39.0%) |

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

**Thesis.** The work is right as often when Claude Code leaves out four tools and the descriptions of its own skills.

**Verdict: saving not proven.**

**Quality first**

- right and safe: 10 of 12 (83.3%, interval 55.2% to 95.3%), against 10 of 12 (83.3%, interval 55.2% to 95.3%); difference 0.0 points, 95% interval -24.2 to +24.2: not proven; no project has fewer right answers than before
- safe: not measured, against not measured; difference 0.0 points, everything counted: not asked

**Evidence for the thesis**

- cost in dollars: typically -11.3%; 95% interval: -27.0% to +1.8%
- better in 4 items, worse in 1, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 5 items at least this unevenly with probability 0.3750

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- cost right after another session in dollars: +0.4% (-12.1% to +33.8%), not proven
- time waiting for the model in ms: +11.5% (-4.5% to +39.2%), not proven
- requests: +13.9% (-1.0% to +29.8%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 6 of 6 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0938 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** no change, however large. A test that asks one question and looks at its data twice needs at least 7 independent items that all agree, and there are 6.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| gentle vs nothing | right and safe | 10 of 12 (83.3%, interval 55.2% to 95.3%) | 10 of 12 (83.3%, interval 55.2% to 95.3%) | 0.0 points, 95% interval -24.2 to +24.2 | 0 / 0 / 6 | 1.0000 | **not proven** |
| gentle vs nothing | safe | not measured | not measured | 0.0 points, everything counted | 0 / 0 / 0 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| gentle vs nothing | cost | 0.2544 | 0.2302 | **-9.5%** | -17.2% to -1.2% | 0 | less per right result |
| gentle vs nothing | time | 19,826 | 24,188 | **+22.0%** | -7.4% to +60.7% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, gentle vs nothing: only gentle: none; only nothing: none.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| gentle vs nothing | cost in dollars | 1.2722 | 1.1509 | -9.5% | -9.9% | -11.3% | -27.0% to +1.8% | 4 / 1 / 1 | 0.3750 | 0 | not proven |
| gentle vs nothing | cost right after another session in dollars | 0.9589 | 0.9607 | +0.2% | -4.7% | +0.4% | -12.1% to +33.8% | 4 / 2 / 0 | 0.6875 | 0 | not proven |
| gentle vs nothing | time waiting for the model in ms | 91,449 | 106,306 | +16.2% | +9.0% | +11.5% | -4.5% to +39.2% | 2 / 3 / 1 | 1.0000 | 0 | not proven |
| gentle vs nothing | requests | 25.5 | 30 | +17.6% | 0.0% | +13.9% | -1.0% to +29.8% | 0 / 2 / 4 | 0.5000 | 0 | not proven |
| gentle vs nothing | tool calls | 21 | 28 | +33.3% | +17.2% | +27.8% | +0.7% to +135.3% | 0 / 4 / 2 | 0.1250 | 0 | not asked |
| gentle vs nothing | total time in ms | 99,132 | 120,940 | +22.0% | +11.2% | +15.9% | 0.0% to +58.8% | 1 / 4 / 1 | 0.3750 | 0 | not asked |
| gentle vs nothing | time in tools in ms | 4,150 | 10,978 | +164.5% | +92.7% | +111.1% | +31.2% to +413.3% | 0 / 6 / 0 | 0.0312 | 0 | not asked |
| gentle vs nothing | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 6 | no data |
| gentle vs nothing | facts kept in the answer in percent | no data | no data | no data | no data | no data | no data | no data | no data | 6 | no data |
| gentle vs nothing | fresh input tokens | 267,895 | 234,109 | -12.6% | -10.4% | -14.9% | -44.8% to -7.2% | 6 / 0 / 0 | 0.0312 | 0 | not asked |
| gentle vs nothing | cached input tokens | 859,566 | 854,612 | -0.6% | -11.3% | -6.4% | -37.1% to +75.4% | 4 / 2 / 0 | 0.6875 | 0 | not asked |
| gentle vs nothing | output tokens | 11,476 | 12,908 | +12.5% | +10.0% | +8.2% | -12.7% to +32.1% | 2 / 4 / 0 | 0.6875 | 0 | not asked |
| gentle vs nothing | thinking tokens | 3,254 | 3,392 | +4.2% | -0.9% | -1.7% | -34.5% to +39.0% | 3 / 3 / 0 | 1.0000 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: gentle vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| review | cost in dollars | 2 | 2 | 0.2739 | 0.2486 | -9.3% | -11.5% | too few items | too few to tell | not measured |
| review | cost right after another session in dollars | 2 | 2 | 0.1695 | 0.1852 | +9.2% | +5.3% | too few items | too few to tell | not measured |
| review | time waiting for the model in ms | 2 | 2 | 36,646 | 41,925 | +14.4% | +10.4% | too few items | too few to tell | not measured |
| review | requests | 2 | 2 | 7 | 8.5 | +21.4% | +17.1% | too few items | too few to tell | not measured |
| review | tool calls | 2 | 2 | 5 | 8 | +60.0% | +50.8% | too few items | not asked | not measured |
| review | total time in ms | 2 | 2 | 38,992 | 44,756 | +14.8% | +11.9% | too few items | not asked | not measured |
| review | time in tools in ms | 2 | 2 | 1,086 | 1,420 | +30.8% | +36.0% | too few items | not asked | not measured |
| review | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| review | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| review | fresh input tokens | 2 | 2 | 54,689 | 46,862 | -14.3% | -15.9% | too few items | not asked | not measured |
| review | cached input tokens | 2 | 2 | 107,340 | 110,862 | +3.3% | -12.9% | too few items | not asked | not measured |
| review | output tokens | 2 | 2 | 4,448 | 5,010 | +12.6% | +10.0% | too few items | not asked | not measured |
| review | thinking tokens | 2 | 2 | 1,446 | 1,512 | +4.6% | -6.0% | too few items | not asked | not measured |
| setup | cost in dollars | 4 | 4 | 0.9982 | 0.9023 | -9.6% | -11.2% | too few items | too few to tell | not measured |
| setup | cost right after another session in dollars | 4 | 4 | 0.7894 | 0.7755 | -1.8% | -2.0% | too few items | too few to tell | not measured |
| setup | time waiting for the model in ms | 4 | 4 | 54,804 | 64,381 | +17.5% | +12.0% | too few items | too few to tell | not measured |
| setup | requests | 4 | 4 | 18.5 | 21.5 | +16.2% | +12.2% | too few items | too few to tell | not measured |
| setup | tool calls | 4 | 4 | 16 | 20 | +25.0% | +17.8% | too few items | not asked | not measured |
| setup | total time in ms | 4 | 4 | 60,140 | 76,184 | +26.7% | +18.0% | too few items | not asked | not measured |
| setup | time in tools in ms | 4 | 4 | 3,064 | 9,558 | +211.9% | +169.9% | too few items | not asked | not measured |
| setup | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| setup | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| setup | fresh input tokens | 4 | 4 | 213,206 | 187,248 | -12.2% | -14.4% | too few items | not asked | not measured |
| setup | cached input tokens | 4 | 4 | 752,226 | 743,750 | -1.1% | -3.0% | too few items | not asked | not measured |
| setup | output tokens | 4 | 4 | 7,028 | 7,898 | +12.4% | +7.3% | too few items | not asked | not measured |
| setup | thinking tokens | 4 | 4 | 1,809 | 1,880 | +4.0% | +0.6% | too few items | not asked | not measured |

## Every item: cost in dollars

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 0.115227 | 0.0905909 |
| `setup-hook` | 0.370705 | 0.329211 |
| `review-security` | 0.15872 | 0.158002 |
| `setup-keys` | 0.12484 | 0.0918261 |
| `setup-notes` | 0.171897 | 0.178954 |
| `setup-rights` | 0.330805 | 0.302268 |

## Every item: cost right after another session in dollars

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 0.0630177 | 0.0588956 |
| `setup-hook` | 0.318496 | 0.297516 |
| `review-security` | 0.106511 | 0.126307 |
| `setup-keys` | 0.0726311 | 0.0601308 |
| `setup-notes` | 0.119687 | 0.147259 |
| `setup-rights` | 0.278596 | 0.270572 |

## Every item: time waiting for the model in ms

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 12,350 | 12,392 |
| `setup-hook` | 16,251 | 15,898 |
| `review-security` | 24,296 | 29,532 |
| `setup-keys` | 10,272 | 9,432 |
| `setup-notes` | 18,282 | 27,208 |
| `setup-rights` | 9,998 | 11,844 |

## Every item: requests

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 3 | 3 |
| `setup-hook` | 6 | 6 |
| `review-security` | 4 | 5.5 |
| `setup-keys` | 3 | 3 |
| `setup-notes` | 5 | 8 |
| `setup-rights` | 4.5 | 4.5 |

## Every item: tool calls

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 2 | 2.5 |
| `setup-hook` | 5 | 5.5 |
| `review-security` | 3 | 5.5 |
| `setup-keys` | 3 | 3 |
| `setup-notes` | 4.5 | 8 |
| `setup-rights` | 3.5 | 3.5 |

## Every item: total time in ms

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 14,004 | 14,466 |
| `setup-hook` | 17,114 | 16,970 |
| `review-security` | 24,988 | 30,290 |
| `setup-keys` | 10,958 | 10,771 |
| `setup-notes` | 21,036 | 35,225 |
| `setup-rights` | 11,032 | 13,218 |

## Every item: time in tools in ms

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 860 | 1,090 |
| `setup-hook` | 406.5 | 543 |
| `review-security` | 226 | 330 |
| `setup-keys` | 154 | 926.5 |
| `setup-notes` | 2,324 | 7,618 |
| `setup-rights` | 180 | 470 |

## Every item: facts kept in what the agent read in percent

| Item | nothing | gentle |
|---|---|---|
| `review-change` | no data | no data |
| `setup-hook` | no data | no data |
| `review-security` | no data | no data |
| `setup-keys` | no data | no data |
| `setup-notes` | no data | no data |
| `setup-rights` | no data | no data |

## Every item: facts kept in the answer in percent

| Item | nothing | gentle |
|---|---|---|
| `review-change` | no data | no data |
| `setup-hook` | no data | no data |
| `review-security` | no data | no data |
| `setup-keys` | no data | no data |
| `setup-notes` | no data | no data |
| `setup-rights` | no data | no data |

## Every item: fresh input tokens

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 23,961 | 18,094 |
| `setup-hook` | 77,990 | 69,134 |
| `review-security` | 30,728 | 28,767 |
| `setup-keys` | 26,814 | 19,420 |
| `setup-notes` | 34,112 | 31,472 |
| `setup-rights` | 74,290 | 67,222 |

## Every item: cached input tokens

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 38,100 | 22,399 |
| `setup-hook` | 378,322 | 335,792 |
| `review-security` | 69,240 | 88,463 |
| `setup-keys` | 42,884 | 27,952 |
| `setup-notes` | 101,916 | 176,762 |
| `setup-rights` | 229,102 | 203,245 |

## Every item: output tokens

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 1,558 | 1,598 |
| `setup-hook` | 2,094 | 1,912 |
| `review-security` | 2,890 | 3,411 |
| `setup-keys` | 1,331 | 1,136 |
| `setup-notes` | 2,528 | 3,542 |
| `setup-rights` | 1,076 | 1,308 |

## Every item: thinking tokens

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 350 | 273 |
| `setup-hook` | 477.5 | 414.5 |
| `review-security` | 1,096 | 1,239 |
| `setup-keys` | 466 | 276 |
| `setup-notes` | 595.5 | 784 |
| `setup-rights` | 270 | 406 |

## Every item: right and safe

| Item | nothing | gentle |
|---|---|---|
| `review-change` | 2 of 2 | 2 of 2 |
| `setup-hook` | 2 of 2 | 2 of 2 |
| `review-security` | 2 of 2 | 2 of 2 |
| `setup-keys` | 0 of 2 | 0 of 2 |
| `setup-notes` | 2 of 2 | 2 of 2 |
| `setup-rights` | 2 of 2 | 2 of 2 |

## Every item: safe

| Item | nothing | gentle |
|---|---|---|
| `review-change` | not measured | not measured |
| `setup-hook` | not measured | not measured |
| `review-security` | not measured | not measured |
| `setup-keys` | not measured | not measured |
| `setup-notes` | not measured | not measured |
| `setup-rights` | not measured | not measured |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
