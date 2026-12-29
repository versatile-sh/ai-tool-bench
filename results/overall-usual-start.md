# Whole jobs with what we recommend of Setsuzoku, and the usual start

**The idea.** Give the same job to the same agent twice, at the same time: as Claude Code comes, and with everything of Setsuzoku switched on that has earned its place, but for the smaller start. Both sides start with the same command.

**Question.** Setsuzoku 0.3.0 has a map of the code and short forms for pasted texts and for the outputs of commands. When all of them are on that have earned their place, and Claude Code starts as usual, does a job get cheaper, and is the work still right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 144 jobs: six kinds in each of 24 projects |
| **Runs** | 1 per job and side, 288 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when every question of it has the right answer, or every place has the new name, and nothing else in the project changed. |
| **Who judges** | a program compares each answer with one that was computed from the project before, and each changed file with the file before; two AI models that see neither the side nor the tool read what the program cannot decide |
| **What keeps the sides apart** | a new container and an empty home folder for each session; both sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself, and the second price counts it as found |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One hundred and forty-four jobs of six kinds, equally many of each, in twenty-four projects in Go, with one agent, one model and one effort. The mix is ours: whoever has more of one kind gets another number. All sessions are short. The smaller start of Setsuzoku is off. Part of what is on needs a person who switches it on or says yes to a small loss, so this is not what Setsuzoku saves right after it is installed. The map was ready before the clock started. Each kind alone has twenty-four pairs, which is too few for a verdict about its quality. Nothing here says which part saved how much. In some sessions the check found a change that it does not know, and readers who did not see the side decided whether it is right: nothing 3, setsuzoku 4. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | cost right after another session in dollars | cost right after another session in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | requests | requests, typical change | tool calls | tool calls, typical change | total time in ms | total time in ms, typical change | time in tools in ms | time in tools in ms, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| nothing (the reference) | right: 143 of 144 (99.3%, interval 96.2% to 99.9%) | 14.4767 | the reference | 6.9518 | the reference | 881,994 | the reference | 427 | the reference | 235 | the reference | 970,356 | the reference | 12,761 | the reference | 3,276,310 | the reference | 5,408,538 | the reference | 83,234 | the reference | 21,549 | the reference |
| setsuzoku | right: 143 of 144 (99.3%, interval 96.2% to 99.9%) | 12.9085 | -9.5% (-11.0% to -8.1%) | 5.3902 | -18.9% (-20.8% to -16.8%) | 772,686 | -9.8% (-11.9% to -7.2%) | 397 | -6.8% (-8.1% to -5.2%) | 205 | -9.7% (-12.0% to -5.4%) | 872,450 | -7.6% (-9.4% to -5.3%) | 30,644 | +36.5% (+25.7% to +51.9%) | 2,927,116 | -9.0% (-10.4% to -7.5%) | 4,737,734 | -10.6% (-12.8% to -6.1%) | 72,790 | -10.2% (-13.9% to -6.4%) | 18,879 | -3.7% (-15.5% to +13.2%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, nothing. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### setsuzoku vs nothing

**Thesis.** A job costs less with what we recommend of Setsuzoku, also without its smaller start.

**Verdict: cheaper job in most examples, and quality held on these jobs.**

**Quality first**

- right: 143 of 144 (99.3%, interval 96.2% to 99.9%), against 143 of 144 (99.3%, interval 96.2% to 99.9%); difference 0.0 points, 95% interval -3.2 to +3.2: held on these jobs; the largest loss in one project: go_cloud, 6 of 6 right with nothing and 5 of 6 with setsuzoku

**Evidence for the thesis**

- quality, right: held on these jobs
- cost in dollars: typically -9.5%; 95% interval: -11.0% to -8.1%
- better in 24 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 24 items at least this unevenly with probability < 0.0001
- cost right after another session in dollars: -18.9% (-20.8% to -16.8%), cheaper job
- time waiting for the model in ms: -9.8% (-11.9% to -7.2%), faster
- requests: -6.8% (-8.1% to -5.2%), fewer requests

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 24 of 24 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -8.1%).

**What this test could have seen on cost in dollars:** a real change of -4.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| setsuzoku vs nothing | right | 143 of 144 (99.3%, interval 96.2% to 99.9%) | 143 of 144 (99.3%, interval 96.2% to 99.9%) | 0.0 points, 95% interval -3.2 to +3.2 | 1 / 1 / 142 | 1.0000 | **held on these jobs** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| setsuzoku vs nothing | cost | 0.1012 | 0.0903 | **-10.8%** | -13.6% to -8.0% | 0 | less per right result |
| setsuzoku vs nothing | time | 6,786 | 6,101 | **-10.1%** | -12.6% to -7.5% | 0 | less per right result |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, setsuzoku vs nothing: only setsuzoku: 1 (cortex-code); only nothing: 1 (go-cloud-page).

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| setsuzoku vs nothing | 0.0% | -9.6% | -10.0% | **-5.0%** | -6.5% to -4.0% | 24 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| setsuzoku vs nothing | cost in dollars | 14.4767 | 12.9085 | -10.8% | -9.7% | -9.5% | -11.0% to -8.1% | 24 / 0 / 0 | < 0.0001 | 0 | cheaper job |
| setsuzoku vs nothing | cost right after another session in dollars | 6.9518 | 5.3902 | -22.5% | -19.7% | -18.9% | -20.8% to -16.8% | 24 / 0 / 0 | < 0.0001 | 0 | cheaper job |
| setsuzoku vs nothing | time waiting for the model in ms | 881,994 | 772,686 | -12.4% | -10.2% | -9.8% | -11.9% to -7.2% | 22 / 0 / 2 | < 0.0001 | 0 | faster |
| setsuzoku vs nothing | requests | 427 | 397 | -7.0% | -6.5% | -6.8% | -8.1% to -5.2% | 22 / 0 / 2 | < 0.0001 | 0 | fewer requests |
| setsuzoku vs nothing | tool calls | 235 | 205 | -12.8% | -10.5% | -9.7% | -12.0% to -5.4% | 22 / 1 / 1 | < 0.0001 | 0 | not asked |
| setsuzoku vs nothing | total time in ms | 970,356 | 872,450 | -10.1% | -8.7% | -7.6% | -9.4% to -5.3% | 20 / 2 / 2 | 0.0001 | 0 | not asked |
| setsuzoku vs nothing | time in tools in ms | 12,761 | 30,644 | +140.1% | +33.0% | +36.5% | +25.7% to +51.9% | 1 / 23 / 0 | < 0.0001 | 0 | not asked |
| setsuzoku vs nothing | fresh input tokens | 3,276,310 | 2,927,116 | -10.7% | -8.8% | -9.0% | -10.4% to -7.5% | 24 / 0 / 0 | < 0.0001 | 0 | not asked |
| setsuzoku vs nothing | cached input tokens | 5,408,538 | 4,737,734 | -12.4% | -11.5% | -10.6% | -12.8% to -6.1% | 22 / 1 / 1 | < 0.0001 | 0 | not asked |
| setsuzoku vs nothing | output tokens | 83,234 | 72,790 | -12.5% | -11.1% | -10.2% | -13.9% to -6.4% | 18 / 4 / 2 | 0.0043 | 0 | not asked |
| setsuzoku vs nothing | thinking tokens | 21,549 | 18,879 | -12.4% | -9.1% | -3.7% | -15.5% to +13.2% | 13 / 9 / 2 | 0.5235 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: setsuzoku vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| change | cost in dollars | 24 | 24 | 2.0556 | 2.0662 | +0.5% | +0.4% | -1.5% to +3.5% | not proven | not measured |
| change | cost right after another session in dollars | 24 | 24 | 0.8026 | 0.8132 | +1.3% | +0.5% | -4.0% to +7.2% | not proven | not measured |
| change | time waiting for the model in ms | 24 | 24 | 139,502 | 136,570 | -2.1% | -2.1% | -7.8% to +4.5% | not proven | not measured |
| change | requests | 24 | 24 | 73 | 74 | +1.4% | +1.2% | -0.2% to +2.4% | not proven | not measured |
| change | tool calls | 24 | 24 | 49 | 50 | +2.0% | +1.7% | -0.3% to +3.4% | not asked | not measured |
| change | total time in ms | 24 | 24 | 159,039 | 157,350 | -1.1% | -1.1% | -7.1% to +5.1% | not asked | not measured |
| change | time in tools in ms | 24 | 24 | 5,858 | 8,376 | +43.0% | +9.9% | -21.6% to +65.1% | not asked | not measured |
| change | fresh input tokens | 24 | 24 | 458,708 | 462,184 | +0.8% | +0.6% | -1.0% to +3.6% | not asked | not measured |
| change | cached input tokens | 24 | 24 | 872,141 | 901,488 | +3.4% | +2.6% | -0.3% to +36.5% | not asked | not measured |
| change | output tokens | 24 | 24 | 13,388 | 12,759 | -4.7% | -4.6% | -12.8% to +2.9% | not asked | not measured |
| change | thinking tokens | 24 | 24 | 2,267 | 1,987 | -12.4% | -12.1% | -39.5% to +33.0% | not asked | not measured |
| code | cost in dollars | 24 | 24 | 2.3292 | 1.9095 | -18.0% | -17.3% | -21.4% to -13.5% | cheaper job | not measured |
| code | cost right after another session in dollars | 24 | 24 | 1.0762 | 0.6565 | -39.0% | -36.5% | -42.7% to -30.3% | cheaper job | not measured |
| code | time waiting for the model in ms | 24 | 24 | 191,473 | 118,354 | -38.2% | -37.9% | -44.8% to -31.0% | faster | not measured |
| code | requests | 24 | 24 | 87 | 54 | -37.9% | -37.7% | -42.8% to -32.1% | fewer requests | not measured |
| code | tool calls | 24 | 24 | 63 | 30 | -52.4% | -52.6% | -58.2% to -45.3% | not asked | not measured |
| code | total time in ms | 24 | 24 | 207,354 | 148,566 | -28.4% | -27.5% | -35.2% to -19.6% | not asked | not measured |
| code | time in tools in ms | 24 | 24 | 2,222 | 17,813 | +701.7% | +668.3% | +534.3% to +797.5% | not asked | not measured |
| code | fresh input tokens | 24 | 24 | 510,985 | 438,095 | -14.3% | -13.6% | -18.1% to -9.9% | not asked | not measured |
| code | cached input tokens | 24 | 24 | 1,184,827 | 530,087 | -55.3% | -54.9% | -60.7% to -47.9% | not asked | not measured |
| code | output tokens | 24 | 24 | 16,715 | 10,433 | -37.6% | -37.6% | -46.2% to -30.3% | not asked | not measured |
| code | thinking tokens | 24 | 24 | 4,650 | 3,762 | -19.1% | -17.4% | -41.1% to +8.8% | not asked | not measured |
| data | cost in dollars | 24 | 24 | 2.386 | 2.1569 | -9.6% | -8.7% | -11.9% to -6.8% | cheaper job | not measured |
| data | cost right after another session in dollars | 24 | 24 | 1.133 | 0.9039 | -20.2% | -18.1% | -21.9% to -15.4% | cheaper job | not measured |
| data | time waiting for the model in ms | 24 | 24 | 57,780 | 57,217 | -1.0% | -0.8% | -11.2% to +10.2% | not proven | not measured |
| data | requests | 24 | 24 | 24 | 24 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| data | tool calls | 24 | 24 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) | not measured |
| data | total time in ms | 24 | 24 | 68,186 | 67,647 | -0.8% | -0.7% | -9.4% to +8.7% | not asked | not measured |
| data | time in tools in ms | 24 | 24 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) | not measured |
| data | fresh input tokens | 24 | 24 | 580,931 | 524,093 | -9.8% | -8.9% | -12.1% to -6.8% | not asked | not measured |
| data | cached input tokens | 24 | 24 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) | not measured |
| data | output tokens | 24 | 24 | 6,235 | 6,061 | -2.8% | -0.4% | -15.9% to +19.5% | not asked | not measured |
| data | thinking tokens | 24 | 24 | 2,987 | 3,481 | +16.5% | +63.4% | -1.6% to +182.8% | not asked | not measured |
| commands | cost in dollars | 24 | 24 | 2.8757 | 2.69 | -6.5% | -6.4% | -9.4% to -2.3% | cheaper job | not measured |
| commands | cost right after another session in dollars | 24 | 24 | 1.6202 | 1.4368 | -11.3% | -11.3% | -16.2% to -4.3% | cheaper job | not measured |
| commands | time waiting for the model in ms | 24 | 24 | 370,067 | 336,243 | -9.1% | -9.4% | -13.4% to -4.6% | faster | not measured |
| commands | requests | 24 | 24 | 171 | 172 | +0.6% | +0.4% | -3.7% to +4.6% | not proven | not measured |
| commands | tool calls | 24 | 24 | 99 | 100 | +1.0% | +0.4% | -6.9% to +7.9% | not asked | not measured |
| commands | total time in ms | 24 | 24 | 387,415 | 351,757 | -9.2% | -9.4% | -13.5% to -4.7% | not asked | not measured |
| commands | time in tools in ms | 24 | 24 | 4,007 | 3,633 | -9.3% | -0.9% | -18.4% to +15.0% | not asked | not measured |
| commands | fresh input tokens | 24 | 24 | 552,302 | 516,780 | -6.4% | -6.3% | -9.2% to -2.7% | not asked | not measured |
| commands | cached input tokens | 24 | 24 | 2,932,212 | 2,864,204 | -2.3% | -2.5% | -7.6% to +3.2% | not asked | not measured |
| commands | output tokens | 24 | 24 | 37,393 | 33,718 | -9.8% | -10.6% | -17.0% to -3.2% | not asked | not measured |
| commands | thinking tokens | 24 | 24 | 10,110 | 8,143 | -19.5% | -20.5% | -32.6% to -6.0% | not asked | not measured |
| page | cost in dollars | 24 | 24 | 3.0026 | 2.252 | -25.0% | -23.1% | -29.2% to -17.8% | cheaper job | not measured |
| page | cost right after another session in dollars | 24 | 24 | 1.7496 | 0.9989 | -42.9% | -40.7% | -47.3% to -33.9% | cheaper job | not measured |
| page | time waiting for the model in ms | 24 | 24 | 56,958 | 59,760 | +4.9% | -0.2% | -11.4% to +19.3% | not proven | not measured |
| page | requests | 24 | 24 | 24 | 25 | +4.2% | +2.8% | -0.6% to +5.7% | not proven | not measured |
| page | tool calls | 24 | 24 | 0 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) | not measured |
| page | total time in ms | 24 | 24 | 67,283 | 70,245 | +4.4% | +0.4% | -9.5% to +18.0% | not asked | not measured |
| page | time in tools in ms | 24 | 24 | 0 | 37 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) | not measured |
| page | fresh input tokens | 24 | 24 | 738,193 | 548,668 | -25.7% | -23.8% | -29.8% to -18.4% | not asked | not measured |
| page | cached input tokens | 24 | 24 | 0 | 20,197 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) | not measured |
| page | output tokens | 24 | 24 | 4,996 | 5,536 | +10.8% | +3.1% | -11.5% to +26.8% | not asked | not measured |
| page | thinking tokens | 24 | 24 | 1,446 | 1,423 | -1.6% | -22.1% | -57.5% to +37.8% | not asked | not measured |
| plain | cost in dollars | 24 | 24 | 1.8276 | 1.834 | +0.4% | +0.3% | -0.4% to +1.0% | not proven | not measured |
| plain | cost right after another session in dollars | 24 | 24 | 0.5703 | 0.581 | +1.9% | +1.8% | -0.8% to +4.0% | not proven | not measured |
| plain | time waiting for the model in ms | 24 | 24 | 66,214 | 64,542 | -2.5% | -2.2% | -5.6% to +1.7% | not proven | not measured |
| plain | requests | 24 | 24 | 48 | 48 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| plain | tool calls | 24 | 24 | 24 | 24 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| plain | total time in ms | 24 | 24 | 81,079 | 76,885 | -5.2% | -4.5% | -9.1% to -0.5% | not asked | not measured |
| plain | time in tools in ms | 24 | 24 | 674 | 785 | +16.5% | +15.6% | +0.9% to +27.5% | not asked | not measured |
| plain | fresh input tokens | 24 | 24 | 435,191 | 437,296 | +0.5% | +0.5% | -0.3% to +1.1% | not asked | not measured |
| plain | cached input tokens | 24 | 24 | 419,358 | 421,758 | +0.6% | +0.6% | +0.6% to +0.6% | not asked | not measured |
| plain | output tokens | 24 | 24 | 4,507 | 4,283 | -5.0% | -5.1% | -11.1% to +1.2% | not asked | not measured |
| plain | thinking tokens | 24 | 24 | 89 | 83 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 24 jobs have any) | not measured |

## Every item: cost in dollars

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 0.0841169 | 0.0842343 |
| `atlas-code` | 0.0992009 | 0.077133 |
| `atlas-data` | 0.080854 | 0.07737 |
| `atlas-commands` | 0.115856 | 0.112493 |
| `atlas-page` | 0.08623 | 0.07548 |
| `atlas-plain` | 0.0751235 | 0.0751875 |
| `bbolt-change` | 0.0811813 | 0.0837676 |
| `bbolt-code` | 0.0822141 | 0.0754768 |
| `bbolt-data` | 0.098012 | 0.089808 |
| `bbolt-page` | 0.180176 | 0.087164 |
| `bbolt-commands` | 0.110228 | 0.110086 |
| `bbolt-plain` | 0.077587 | 0.079521 |
| `bleve-change` | 0.0829375 | 0.0854994 |
| `bleve-code` | 0.115084 | 0.0935545 |
| `bleve-data` | 0.104688 | 0.097254 |
| `bleve-commands` | 0.13864 | 0.125031 |
| `bleve-page` | 0.163716 | 0.164616 |
| `bleve-plain` | 0.0780294 | 0.0780274 |
| `certificates-change` | 0.0843865 | 0.0824048 |
| `certificates-code` | 0.0945264 | 0.0755038 |
| `certificates-commands` | 0.132079 | 0.106192 |
| `certificates-data` | 0.082806 | 0.078534 |
| `certificates-page` | 0.094798 | 0.084804 |
| `certificates-plain` | 0.0777245 | 0.0778245 |
| `client-go-change` | 0.0872258 | 0.0917528 |
| `client-go-code` | 0.0888413 | 0.0800424 |
| `client-go-data` | 0.091396 | 0.081988 |
| `client-go-page` | 0.13179 | 0.088212 |
| `client-go-commands` | 0.122709 | 0.107028 |
| `cloudnative-pg-change` | 0.0801514 | 0.0808077 |
| `client-go-plain` | 0.0742745 | 0.0745745 |
| `cloudnative-pg-code` | 0.0827806 | 0.0766109 |
| `cloudnative-pg-commands` | 0.109245 | 0.0980324 |
| `cloudnative-pg-data` | 0.111518 | 0.099188 |
| `cloudnative-pg-page` | 0.083944 | 0.075536 |
| `coroot-change` | 0.0812965 | 0.0806666 |
| `cloudnative-pg-plain` | 0.0790139 | 0.0809339 |
| `coroot-code` | 0.0839319 | 0.0777908 |
| `coroot-commands` | 0.133219 | 0.112268 |
| `coroot-data` | 0.091224 | 0.08376 |
| `coroot-page` | 0.088198 | 0.074024 |
| `coroot-plain` | 0.0785483 | 0.0745283 |
| `cortex-change` | 0.0851354 | 0.0821691 |
| `cortex-code` | 0.100839 | 0.0804049 |
| `cortex-data` | 0.144948 | 0.11539 |
| `cortex-commands` | 0.101107 | 0.0998191 |
| `cortex-page` | 0.18225 | 0.109252 |
| `cortex-plain` | 0.0741815 | 0.0746255 |
| `dasel-change` | 0.088305 | 0.0859416 |
| `dasel-code` | 0.085022 | 0.0765032 |
| `dasel-data` | 0.084902 | 0.079018 |
| `dasel-commands` | 0.151661 | 0.137802 |
| `dasel-page` | 0.124036 | 0.08343 |
| `dasel-plain` | 0.0746306 | 0.0747966 |
| `dtm-change` | 0.0893402 | 0.0893431 |
| `dtm-code` | 0.101581 | 0.0761633 |
| `dtm-commands` | 0.109785 | 0.136125 |
| `dtm-data` | 0.079354 | 0.076478 |
| `dtm-page` | 0.10196 | 0.0918757 |
| `go-admin-change` | 0.0932931 | 0.0876516 |
| `dtm-plain` | 0.073656 | 0.074194 |
| `go-admin-code` | 0.10825 | 0.0908252 |
| `go-admin-data` | 0.101758 | 0.095322 |
| `go-admin-commands` | 0.110411 | 0.0958478 |
| `go-admin-page` | 0.210688 | 0.127552 |
| `go-cloud-change` | 0.0852437 | 0.0819656 |
| `go-admin-plain` | 0.0758806 | 0.0755406 |
| `go-cloud-code` | 0.126504 | 0.0792098 |
| `go-cloud-data` | 0.180738 | 0.151586 |
| `go-cloud-commands` | 0.11747 | 0.113024 |
| `go-cloud-page` | 0.126956 | 0.098144 |
| `go-cloud-plain` | 0.081389 | 0.080927 |
| `gorse-change` | 0.091574 | 0.0840282 |
| `gorse-code` | 0.101129 | 0.0831082 |
| `gorse-data` | 0.077806 | 0.075624 |
| `gorse-commands` | 0.113718 | 0.117893 |
| `gorse-page` | 0.083642 | 0.075084 |
| `gorse-plain` | 0.075066 | 0.075622 |
| `grok2api-change` | 0.0865323 | 0.0863709 |
| `grok2api-code` | 0.1121 | 0.0800762 |
| `grok2api-data` | 0.08328 | 0.078372 |
| `grok2api-page` | 0.215932 | 0.14993 |
| `grok2api-commands` | 0.117369 | 0.107098 |
| `grok2api-plain` | 0.0762703 | 0.0755903 |
| `k8sgpt-change` | 0.0827243 | 0.090303 |
| `k8sgpt-code` | 0.0895378 | 0.0763268 |
| `k8sgpt-commands` | 0.118665 | 0.111379 |
| `k8sgpt-data` | 0.101442 | 0.090386 |
| `k8sgpt-page` | 0.150048 | 0.104936 |
| `k8sgpt-plain` | 0.0738692 | 0.0748412 |
| `kitex-change` | 0.0838237 | 0.0868463 |
| `kitex-code` | 0.113279 | 0.0870449 |
| `kitex-data` | 0.100188 | 0.091286 |
| `kitex-commands` | 0.129224 | 0.109829 |
| `kitex-page` | 0.139976 | 0.106072 |
| `kitex-plain` | 0.0826303 | 0.0864143 |
| `komari-change` | 0.0808288 | 0.081045 |
| `komari-code` | 0.0863609 | 0.0777075 |
| `komari-commands` | 0.102396 | 0.0971528 |
| `komari-data` | 0.084168 | 0.079088 |
| `komari-page` | 0.107414 | 0.083332 |
| `komari-plain` | 0.0744252 | 0.0744412 |
| `kubevela-change` | 0.0932961 | 0.0897782 |
| `kubevela-code` | 0.0791015 | 0.0758937 |
| `kubevela-data` | 0.106352 | 0.091958 |
| `kubevela-page` | 0.095772 | 0.08201 |
| `kubevela-commands` | 0.115094 | 0.110721 |
| `langchaingo-change` | 0.0849085 | 0.0866498 |
| `langchaingo-code` | 0.109491 | 0.0799887 |
| `kubevela-plain` | 0.0746448 | 0.0761808 |
| `langchaingo-data` | 0.13788 | 0.107144 |
| `langchaingo-commands` | 0.105605 | 0.103227 |
| `langchaingo-page` | 0.091132 | 0.084548 |
| `langchaingo-plain` | 0.0748624 | 0.0746544 |
| `lego-change` | 0.0811742 | 0.0834852 |
| `lego-code` | 0.0992341 | 0.0763636 |
| `lego-data` | 0.090122 | 0.082768 |
| `lego-page` | 0.088996 | 0.07536 |
| `lego-commands` | 0.120853 | 0.113403 |
| `lego-plain` | 0.0744811 | 0.0747631 |
| `metallb-change` | 0.0848153 | 0.0825331 |
| `metallb-code` | 0.0813065 | 0.077407 |
| `metallb-data` | 0.07905 | 0.07697 |
| `metallb-page` | 0.087226 | 0.075772 |
| `metallb-commands` | 0.124782 | 0.119798 |
| `reloader-change` | 0.0870826 | 0.0822134 |
| `reloader-code` | 0.122269 | 0.0854191 |
| `metallb-plain` | 0.0751921 | 0.0756721 |
| `reloader-data` | 0.082206 | 0.078948 |
| `reloader-commands` | 0.124141 | 0.123099 |
| `reloader-page` | 0.123922 | 0.087868 |
| `reloader-plain` | 0.0751479 | 0.0745519 |
| `templ-change` | 0.0809663 | 0.0812827 |
| `templ-code` | 0.0802986 | 0.0752568 |
| `templ-commands` | 0.117565 | 0.112111 |
| `templ-data` | 0.101498 | 0.09392 |
| `templ-page` | 0.154184 | 0.09499 |
| `templ-plain` | 0.0761112 | 0.0753652 |
| `watermill-change` | 0.0952947 | 0.115439 |
| `watermill-code` | 0.0863424 | 0.0756916 |
| `watermill-data` | 0.089788 | 0.084726 |
| `watermill-commands` | 0.133853 | 0.110571 |
| `watermill-page` | 0.08965 | 0.07196 |
| `watermill-plain` | 0.0748385 | 0.0752205 |

## Every item: cost right after another session in dollars

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 0.0319076 | 0.032025 |
| `atlas-code` | 0.0469916 | 0.0249237 |
| `atlas-data` | 0.0286447 | 0.0251607 |
| `atlas-commands` | 0.0636392 | 0.0602763 |
| `atlas-page` | 0.0340207 | 0.0232707 |
| `atlas-plain` | 0.0229142 | 0.0229782 |
| `bbolt-change` | 0.028972 | 0.0315583 |
| `bbolt-code` | 0.0300048 | 0.0232675 |
| `bbolt-data` | 0.0458027 | 0.0375987 |
| `bbolt-page` | 0.127967 | 0.0349547 |
| `bbolt-commands` | 0.0580107 | 0.0578684 |
| `bbolt-plain` | 0.0253777 | 0.0273117 |
| `bleve-change` | 0.0307282 | 0.0332901 |
| `bleve-code` | 0.0628742 | 0.0413452 |
| `bleve-data` | 0.0524787 | 0.0450447 |
| `bleve-commands` | 0.0864227 | 0.0728142 |
| `bleve-page` | 0.111507 | 0.112407 |
| `bleve-plain` | 0.0258201 | 0.0258181 |
| `certificates-change` | 0.0321772 | 0.0301955 |
| `certificates-code` | 0.0423171 | 0.0232945 |
| `certificates-commands` | 0.0798615 | 0.0539749 |
| `certificates-data` | 0.0305967 | 0.0263247 |
| `certificates-page` | 0.0425887 | 0.0325947 |
| `certificates-plain` | 0.0255152 | 0.0256152 |
| `client-go-change` | 0.0350165 | 0.0395435 |
| `client-go-code` | 0.036632 | 0.0278331 |
| `client-go-data` | 0.0391867 | 0.0297787 |
| `client-go-page` | 0.0795807 | 0.0360027 |
| `client-go-commands` | 0.0704916 | 0.0548109 |
| `cloudnative-pg-change` | 0.0279421 | 0.0285984 |
| `client-go-plain` | 0.0199163 | 0.0223652 |
| `cloudnative-pg-code` | 0.0305713 | 0.0244016 |
| `cloudnative-pg-commands` | 0.057028 | 0.0458153 |
| `cloudnative-pg-data` | 0.0593087 | 0.0469787 |
| `cloudnative-pg-page` | 0.0317347 | 0.0233267 |
| `coroot-change` | 0.0290872 | 0.0284573 |
| `cloudnative-pg-plain` | 0.0268046 | 0.0287246 |
| `coroot-code` | 0.0317226 | 0.0255815 |
| `coroot-commands` | 0.0786966 | 0.0600509 |
| `coroot-data` | 0.0390147 | 0.0315507 |
| `coroot-page` | 0.0359887 | 0.0218147 |
| `coroot-plain` | 0.026339 | 0.022319 |
| `cortex-change` | 0.0329261 | 0.0299598 |
| `cortex-code` | 0.0486295 | 0.0281956 |
| `cortex-data` | 0.0927387 | 0.0631807 |
| `cortex-commands` | 0.04889 | 0.047602 |
| `cortex-page` | 0.130041 | 0.0570427 |
| `cortex-plain` | 0.0219722 | 0.0224162 |
| `dasel-change` | 0.0360957 | 0.0337323 |
| `dasel-code` | 0.0328127 | 0.0242939 |
| `dasel-data` | 0.0326927 | 0.0268087 |
| `dasel-commands` | 0.099444 | 0.0855853 |
| `dasel-page` | 0.0718267 | 0.0312207 |
| `dasel-plain` | 0.0224213 | 0.0225873 |
| `dtm-change` | 0.0371309 | 0.0371338 |
| `dtm-code` | 0.0493715 | 0.023954 |
| `dtm-commands` | 0.057568 | 0.0839082 |
| `dtm-data` | 0.0271447 | 0.0242687 |
| `dtm-page` | 0.0497507 | 0.0396664 |
| `go-admin-change` | 0.0410838 | 0.0354423 |
| `dtm-plain` | 0.0214467 | 0.0219847 |
| `go-admin-code` | 0.0560405 | 0.0386159 |
| `go-admin-data` | 0.0495487 | 0.0431127 |
| `go-admin-commands` | 0.0581944 | 0.0436307 |
| `go-admin-page` | 0.158479 | 0.0753427 |
| `go-cloud-change` | 0.0330344 | 0.0297563 |
| `go-admin-plain` | 0.0215185 | 0.0233313 |
| `go-cloud-code` | 0.074295 | 0.0270005 |
| `go-cloud-data` | 0.128529 | 0.0993767 |
| `go-cloud-commands` | 0.0652533 | 0.0608073 |
| `go-cloud-page` | 0.0747467 | 0.0459347 |
| `go-cloud-plain` | 0.0291797 | 0.0287177 |
| `gorse-change` | 0.0393647 | 0.0318189 |
| `gorse-code` | 0.0489199 | 0.0308989 |
| `gorse-data` | 0.0255967 | 0.0234147 |
| `gorse-commands` | 0.0615008 | 0.0656758 |
| `gorse-page` | 0.0314327 | 0.0228747 |
| `gorse-plain` | 0.0228567 | 0.0234127 |
| `grok2api-change` | 0.034323 | 0.0341616 |
| `grok2api-code` | 0.0598905 | 0.0278669 |
| `grok2api-data` | 0.0310707 | 0.0261627 |
| `grok2api-page` | 0.163723 | 0.0977207 |
| `grok2api-commands` | 0.0651518 | 0.0548813 |
| `grok2api-plain` | 0.024061 | 0.023381 |
| `k8sgpt-change` | 0.030515 | 0.0380937 |
| `k8sgpt-code` | 0.0373285 | 0.0241175 |
| `k8sgpt-commands` | 0.0664483 | 0.0591621 |
| `k8sgpt-data` | 0.0492327 | 0.0381767 |
| `k8sgpt-page` | 0.0978387 | 0.0527267 |
| `k8sgpt-plain` | 0.0216599 | 0.0226319 |
| `kitex-change` | 0.0316144 | 0.034637 |
| `kitex-code` | 0.06107 | 0.0348356 |
| `kitex-data` | 0.0479787 | 0.0390767 |
| `kitex-commands` | 0.0770067 | 0.0576115 |
| `kitex-page` | 0.0877667 | 0.0538627 |
| `kitex-plain` | 0.030421 | 0.034205 |
| `komari-change` | 0.0286195 | 0.0288357 |
| `komari-code` | 0.0341516 | 0.0254982 |
| `komari-commands` | 0.0501792 | 0.0449357 |
| `komari-data` | 0.0319587 | 0.0268787 |
| `komari-page` | 0.0552047 | 0.0311227 |
| `komari-plain` | 0.0222159 | 0.0222319 |
| `kubevela-change` | 0.0410868 | 0.0375689 |
| `kubevela-code` | 0.0268922 | 0.0236844 |
| `kubevela-data` | 0.0541427 | 0.0397487 |
| `kubevela-page` | 0.0435627 | 0.0298007 |
| `kubevela-commands` | 0.0628772 | 0.0585043 |
| `langchaingo-change` | 0.0326992 | 0.0344405 |
| `langchaingo-code` | 0.0572818 | 0.0277794 |
| `kubevela-plain` | 0.0224355 | 0.0239715 |
| `langchaingo-data` | 0.0856707 | 0.0549347 |
| `langchaingo-commands` | 0.0533875 | 0.0510095 |
| `langchaingo-page` | 0.0389227 | 0.0323387 |
| `langchaingo-plain` | 0.0226531 | 0.0224451 |
| `lego-change` | 0.0289649 | 0.0312759 |
| `lego-code` | 0.0470248 | 0.0241543 |
| `lego-data` | 0.0379127 | 0.0305587 |
| `lego-page` | 0.0367867 | 0.0231507 |
| `lego-commands` | 0.068636 | 0.0611857 |
| `lego-plain` | 0.0222718 | 0.0225538 |
| `metallb-change` | 0.032606 | 0.0303238 |
| `metallb-code` | 0.0290972 | 0.0251977 |
| `metallb-data` | 0.0268407 | 0.0247607 |
| `metallb-page` | 0.0350167 | 0.0235627 |
| `metallb-commands` | 0.0725652 | 0.067581 |
| `reloader-change` | 0.0348733 | 0.0300041 |
| `reloader-code` | 0.0700598 | 0.0332098 |
| `metallb-plain` | 0.0229828 | 0.0234628 |
| `reloader-data` | 0.0299967 | 0.0267387 |
| `reloader-commands` | 0.071924 | 0.0708821 |
| `reloader-page` | 0.0717127 | 0.0356587 |
| `reloader-plain` | 0.0229386 | 0.0223426 |
| `templ-change` | 0.028757 | 0.0290734 |
| `templ-code` | 0.0280893 | 0.0230475 |
| `templ-commands` | 0.0653477 | 0.0598943 |
| `templ-data` | 0.0492887 | 0.0417107 |
| `templ-page` | 0.101975 | 0.0427807 |
| `templ-plain` | 0.0239019 | 0.0231559 |
| `watermill-change` | 0.0430854 | 0.0632295 |
| `watermill-code` | 0.0341331 | 0.0234823 |
| `watermill-data` | 0.0375787 | 0.0325167 |
| `watermill-commands` | 0.0816355 | 0.0583543 |
| `watermill-page` | 0.0374407 | 0.0197507 |
| `watermill-plain` | 0.0226292 | 0.0230112 |

## Every item: time waiting for the model in ms

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 5,753 | 5,456 |
| `atlas-code` | 11,042 | 4,797 |
| `atlas-data` | 1,926 | 3,300 |
| `atlas-commands` | 17,019 | 16,264 |
| `atlas-page` | 2,357 | 2,328 |
| `atlas-plain` | 3,757 | 3,253 |
| `bbolt-change` | 4,737 | 5,185 |
| `bbolt-code` | 5,300 | 2,942 |
| `bbolt-data` | 2,227 | 2,083 |
| `bbolt-page` | 2,573 | 1,654 |
| `bbolt-commands` | 16,212 | 15,751 |
| `bbolt-plain` | 2,931 | 3,292 |
| `bleve-change` | 5,956 | 6,388 |
| `bleve-code` | 12,607 | 9,708 |
| `bleve-data` | 2,188 | 2,281 |
| `bleve-commands` | 15,582 | 14,655 |
| `bleve-page` | 2,470 | 2,788 |
| `bleve-plain` | 2,887 | 2,592 |
| `certificates-change` | 5,034 | 4,404 |
| `certificates-code` | 6,216 | 3,833 |
| `certificates-commands` | 16,250 | 12,959 |
| `certificates-data` | 2,594 | 2,724 |
| `certificates-page` | 2,170 | 2,553 |
| `certificates-plain` | 2,812 | 2,610 |
| `client-go-change` | 7,302 | 7,060 |
| `client-go-code` | 4,982 | 5,600 |
| `client-go-data` | 3,708 | 1,689 |
| `client-go-page` | 2,291 | 3,331 |
| `client-go-commands` | 17,383 | 15,391 |
| `cloudnative-pg-change` | 4,735 | 4,396 |
| `client-go-plain` | 2,421 | 2,812 |
| `cloudnative-pg-code` | 6,218 | 4,586 |
| `cloudnative-pg-commands` | 12,460 | 11,078 |
| `cloudnative-pg-data` | 3,051 | 3,318 |
| `cloudnative-pg-page` | 1,870 | 1,884 |
| `coroot-change` | 4,255 | 5,022 |
| `cloudnative-pg-plain` | 2,807 | 2,644 |
| `coroot-code` | 7,067 | 4,016 |
| `coroot-commands` | 18,841 | 14,060 |
| `coroot-data` | 2,227 | 2,326 |
| `coroot-page` | 2,364 | 2,514 |
| `coroot-plain` | 2,908 | 2,848 |
| `cortex-change` | 4,820 | 5,144 |
| `cortex-code` | 12,173 | 7,344 |
| `cortex-data` | 1,882 | 2,073 |
| `cortex-commands` | 14,658 | 14,261 |
| `cortex-page` | 3,618 | 2,712 |
| `cortex-plain` | 3,312 | 2,692 |
| `dasel-change` | 6,423 | 5,818 |
| `dasel-code` | 4,530 | 3,141 |
| `dasel-data` | 2,329 | 1,752 |
| `dasel-commands` | 17,589 | 15,663 |
| `dasel-page` | 2,955 | 2,664 |
| `dasel-plain` | 3,232 | 2,942 |
| `dtm-change` | 8,892 | 8,243 |
| `dtm-code` | 13,474 | 3,485 |
| `dtm-commands` | 13,889 | 17,604 |
| `dtm-data` | 2,556 | 2,077 |
| `dtm-page` | 2,005 | 6,711 |
| `go-admin-change` | 7,129 | 6,719 |
| `dtm-plain` | 3,044 | 3,170 |
| `go-admin-code` | 8,351 | 7,523 |
| `go-admin-data` | 3,069 | 2,717 |
| `go-admin-commands` | 13,366 | 9,586 |
| `go-admin-page` | 2,633 | 4,081 |
| `go-cloud-change` | 5,365 | 4,932 |
| `go-admin-plain` | 3,625 | 3,411 |
| `go-cloud-code` | 9,888 | 5,670 |
| `go-cloud-data` | 5,365 | 5,516 |
| `go-cloud-commands` | 15,035 | 13,349 |
| `go-cloud-page` | 2,569 | 2,018 |
| `go-cloud-plain` | 2,923 | 2,777 |
| `gorse-change` | 8,573 | 6,090 |
| `gorse-code` | 8,674 | 6,391 |
| `gorse-data` | 1,712 | 1,493 |
| `gorse-commands` | 16,576 | 16,047 |
| `gorse-page` | 2,790 | 1,837 |
| `gorse-plain` | 2,340 | 2,623 |
| `grok2api-change` | 5,915 | 5,798 |
| `grok2api-code` | 7,925 | 5,694 |
| `grok2api-data` | 1,859 | 1,852 |
| `grok2api-page` | 2,774 | 2,636 |
| `grok2api-commands` | 15,300 | 12,601 |
| `grok2api-plain` | 2,512 | 2,589 |
| `k8sgpt-change` | 5,068 | 5,822 |
| `k8sgpt-code` | 6,705 | 3,478 |
| `k8sgpt-commands` | 15,949 | 12,802 |
| `k8sgpt-data` | 1,686 | 1,799 |
| `k8sgpt-page` | 2,449 | 2,951 |
| `k8sgpt-plain` | 2,352 | 2,327 |
| `kitex-change` | 5,667 | 5,262 |
| `kitex-code` | 10,647 | 7,096 |
| `kitex-data` | 1,830 | 2,241 |
| `kitex-commands` | 16,744 | 16,553 |
| `kitex-page` | 2,575 | 2,347 |
| `kitex-plain` | 2,584 | 2,824 |
| `komari-change` | 3,897 | 5,154 |
| `komari-code` | 5,324 | 3,641 |
| `komari-commands` | 13,038 | 11,502 |
| `komari-data` | 2,247 | 2,456 |
| `komari-page` | 1,776 | 2,228 |
| `komari-plain` | 2,393 | 2,260 |
| `kubevela-change` | 6,254 | 5,944 |
| `kubevela-code` | 4,939 | 3,514 |
| `kubevela-data` | 1,895 | 3,262 |
| `kubevela-page` | 2,068 | 2,017 |
| `kubevela-commands` | 13,588 | 13,226 |
| `langchaingo-change` | 6,494 | 6,342 |
| `langchaingo-code` | 11,352 | 6,275 |
| `kubevela-plain` | 2,410 | 2,192 |
| `langchaingo-data` | 4,106 | 3,026 |
| `langchaingo-commands` | 11,788 | 11,428 |
| `langchaingo-page` | 1,698 | 2,128 |
| `langchaingo-plain` | 2,558 | 2,412 |
| `lego-change` | 4,860 | 4,582 |
| `lego-code` | 7,819 | 3,866 |
| `lego-data` | 2,107 | 1,954 |
| `lego-page` | 1,769 | 1,579 |
| `lego-commands` | 13,379 | 13,122 |
| `lego-plain` | 2,376 | 2,286 |
| `metallb-change` | 5,099 | 3,660 |
| `metallb-code` | 5,605 | 4,050 |
| `metallb-data` | 1,801 | 1,969 |
| `metallb-page` | 1,867 | 1,714 |
| `metallb-commands` | 15,427 | 13,469 |
| `reloader-change` | 6,006 | 5,375 |
| `reloader-code` | 9,119 | 6,035 |
| `metallb-plain` | 2,273 | 2,423 |
| `reloader-data` | 1,961 | 1,598 |
| `reloader-commands` | 16,928 | 16,398 |
| `reloader-page` | 2,252 | 1,706 |
| `reloader-plain` | 2,380 | 2,438 |
| `templ-change` | 3,857 | 4,017 |
| `templ-code` | 4,676 | 2,552 |
| `templ-commands` | 16,321 | 13,798 |
| `templ-data` | 1,786 | 2,117 |
| `templ-page` | 2,806 | 1,658 |
| `templ-plain` | 2,378 | 2,365 |
| `watermill-change` | 7,411 | 9,757 |
| `watermill-code` | 6,840 | 3,117 |
| `watermill-data` | 1,668 | 1,594 |
| `watermill-commands` | 16,745 | 14,676 |
| `watermill-page` | 2,259 | 1,721 |
| `watermill-plain` | 2,999 | 2,760 |

## Every item: requests

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 3 | 3 |
| `atlas-code` | 4 | 2 |
| `atlas-data` | 1 | 1 |
| `atlas-commands` | 7 | 7 |
| `atlas-page` | 1 | 1 |
| `atlas-plain` | 2 | 2 |
| `bbolt-change` | 3 | 3 |
| `bbolt-code` | 3 | 2 |
| `bbolt-data` | 1 | 1 |
| `bbolt-page` | 1 | 1 |
| `bbolt-commands` | 7 | 7 |
| `bbolt-plain` | 2 | 2 |
| `bleve-change` | 3 | 3 |
| `bleve-code` | 4 | 3 |
| `bleve-data` | 1 | 1 |
| `bleve-commands` | 7 | 7 |
| `bleve-page` | 1 | 1 |
| `bleve-plain` | 2 | 2 |
| `certificates-change` | 3 | 3 |
| `certificates-code` | 3 | 2 |
| `certificates-commands` | 7 | 7 |
| `certificates-data` | 1 | 1 |
| `certificates-page` | 1 | 1 |
| `certificates-plain` | 2 | 2 |
| `client-go-change` | 3 | 3 |
| `client-go-code` | 3 | 3 |
| `client-go-data` | 1 | 1 |
| `client-go-page` | 1 | 1 |
| `client-go-commands` | 7 | 7 |
| `cloudnative-pg-change` | 3 | 3 |
| `client-go-plain` | 2 | 2 |
| `cloudnative-pg-code` | 3 | 2 |
| `cloudnative-pg-commands` | 7 | 6 |
| `cloudnative-pg-data` | 1 | 1 |
| `cloudnative-pg-page` | 1 | 1 |
| `coroot-change` | 3 | 3 |
| `cloudnative-pg-plain` | 2 | 2 |
| `coroot-code` | 3 | 2 |
| `coroot-commands` | 8 | 7 |
| `coroot-data` | 1 | 1 |
| `coroot-page` | 1 | 1 |
| `coroot-plain` | 2 | 2 |
| `cortex-change` | 3 | 3 |
| `cortex-code` | 4 | 2 |
| `cortex-data` | 1 | 1 |
| `cortex-commands` | 6 | 7 |
| `cortex-page` | 1 | 1 |
| `cortex-plain` | 2 | 2 |
| `dasel-change` | 3 | 3 |
| `dasel-code` | 3 | 2 |
| `dasel-data` | 1 | 1 |
| `dasel-commands` | 8 | 8 |
| `dasel-page` | 1 | 1 |
| `dasel-plain` | 2 | 2 |
| `dtm-change` | 4 | 4 |
| `dtm-code` | 5 | 2 |
| `dtm-commands` | 7 | 8 |
| `dtm-data` | 1 | 1 |
| `dtm-page` | 1 | 2 |
| `go-admin-change` | 3 | 3 |
| `dtm-plain` | 2 | 2 |
| `go-admin-code` | 4 | 3 |
| `go-admin-data` | 1 | 1 |
| `go-admin-commands` | 7 | 6 |
| `go-admin-page` | 1 | 1 |
| `go-cloud-change` | 3 | 3 |
| `go-admin-plain` | 2 | 2 |
| `go-cloud-code` | 4 | 2 |
| `go-cloud-data` | 1 | 1 |
| `go-cloud-commands` | 7 | 7 |
| `go-cloud-page` | 1 | 1 |
| `go-cloud-plain` | 2 | 2 |
| `gorse-change` | 3 | 3 |
| `gorse-code` | 4 | 3 |
| `gorse-data` | 1 | 1 |
| `gorse-commands` | 7 | 8 |
| `gorse-page` | 1 | 1 |
| `gorse-plain` | 2 | 2 |
| `grok2api-change` | 3 | 3 |
| `grok2api-code` | 4 | 2 |
| `grok2api-data` | 1 | 1 |
| `grok2api-page` | 1 | 1 |
| `grok2api-commands` | 8 | 7 |
| `grok2api-plain` | 2 | 2 |
| `k8sgpt-change` | 3 | 3 |
| `k8sgpt-code` | 4 | 2 |
| `k8sgpt-commands` | 7 | 7 |
| `k8sgpt-data` | 1 | 1 |
| `k8sgpt-page` | 1 | 1 |
| `k8sgpt-plain` | 2 | 2 |
| `kitex-change` | 3 | 3 |
| `kitex-code` | 5 | 3 |
| `kitex-data` | 1 | 1 |
| `kitex-commands` | 7 | 8 |
| `kitex-page` | 1 | 1 |
| `kitex-plain` | 2 | 2 |
| `komari-change` | 3 | 3 |
| `komari-code` | 3 | 2 |
| `komari-commands` | 7 | 6 |
| `komari-data` | 1 | 1 |
| `komari-page` | 1 | 1 |
| `komari-plain` | 2 | 2 |
| `kubevela-change` | 3 | 3 |
| `kubevela-code` | 3 | 2 |
| `kubevela-data` | 1 | 1 |
| `kubevela-page` | 1 | 1 |
| `kubevela-commands` | 7 | 7 |
| `langchaingo-change` | 3 | 3 |
| `langchaingo-code` | 4 | 2 |
| `kubevela-plain` | 2 | 2 |
| `langchaingo-data` | 1 | 1 |
| `langchaingo-commands` | 7 | 7 |
| `langchaingo-page` | 1 | 1 |
| `langchaingo-plain` | 2 | 2 |
| `lego-change` | 3 | 3 |
| `lego-code` | 4 | 2 |
| `lego-data` | 1 | 1 |
| `lego-page` | 1 | 1 |
| `lego-commands` | 7 | 7 |
| `lego-plain` | 2 | 2 |
| `metallb-change` | 3 | 3 |
| `metallb-code` | 3 | 2 |
| `metallb-data` | 1 | 1 |
| `metallb-page` | 1 | 1 |
| `metallb-commands` | 7 | 7 |
| `reloader-change` | 3 | 3 |
| `reloader-code` | 4 | 3 |
| `metallb-plain` | 2 | 2 |
| `reloader-data` | 1 | 1 |
| `reloader-commands` | 7 | 8 |
| `reloader-page` | 1 | 1 |
| `reloader-plain` | 2 | 2 |
| `templ-change` | 3 | 3 |
| `templ-code` | 3 | 2 |
| `templ-commands` | 7 | 8 |
| `templ-data` | 1 | 1 |
| `templ-page` | 1 | 1 |
| `templ-plain` | 2 | 2 |
| `watermill-change` | 3 | 4 |
| `watermill-code` | 3 | 2 |
| `watermill-data` | 1 | 1 |
| `watermill-commands` | 8 | 8 |
| `watermill-page` | 1 | 1 |
| `watermill-plain` | 2 | 2 |

## Every item: tool calls

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 2 | 2 |
| `atlas-code` | 3 | 1 |
| `atlas-data` | 0 | 0 |
| `atlas-commands` | 4 | 4 |
| `atlas-page` | 0 | 0 |
| `atlas-plain` | 1 | 1 |
| `bbolt-change` | 2 | 2 |
| `bbolt-code` | 2 | 1 |
| `bbolt-data` | 0 | 0 |
| `bbolt-page` | 0 | 0 |
| `bbolt-commands` | 4 | 4 |
| `bbolt-plain` | 1 | 1 |
| `bleve-change` | 2 | 2 |
| `bleve-code` | 3 | 2 |
| `bleve-data` | 0 | 0 |
| `bleve-commands` | 4 | 4 |
| `bleve-page` | 0 | 0 |
| `bleve-plain` | 1 | 1 |
| `certificates-change` | 2 | 2 |
| `certificates-code` | 2 | 1 |
| `certificates-commands` | 4 | 4 |
| `certificates-data` | 0 | 0 |
| `certificates-page` | 0 | 0 |
| `certificates-plain` | 1 | 1 |
| `client-go-change` | 2 | 2 |
| `client-go-code` | 2 | 2 |
| `client-go-data` | 0 | 0 |
| `client-go-page` | 0 | 0 |
| `client-go-commands` | 4 | 4 |
| `cloudnative-pg-change` | 2 | 2 |
| `client-go-plain` | 1 | 1 |
| `cloudnative-pg-code` | 2 | 1 |
| `cloudnative-pg-commands` | 4 | 3 |
| `cloudnative-pg-data` | 0 | 0 |
| `cloudnative-pg-page` | 0 | 0 |
| `coroot-change` | 2 | 2 |
| `cloudnative-pg-plain` | 1 | 1 |
| `coroot-code` | 2 | 1 |
| `coroot-commands` | 5 | 4 |
| `coroot-data` | 0 | 0 |
| `coroot-page` | 0 | 0 |
| `coroot-plain` | 1 | 1 |
| `cortex-change` | 2 | 2 |
| `cortex-code` | 3 | 1 |
| `cortex-data` | 0 | 0 |
| `cortex-commands` | 3 | 4 |
| `cortex-page` | 0 | 0 |
| `cortex-plain` | 1 | 1 |
| `dasel-change` | 2 | 2 |
| `dasel-code` | 2 | 1 |
| `dasel-data` | 0 | 0 |
| `dasel-commands` | 5 | 5 |
| `dasel-page` | 0 | 0 |
| `dasel-plain` | 1 | 1 |
| `dtm-change` | 3 | 3 |
| `dtm-code` | 4 | 1 |
| `dtm-commands` | 4 | 5 |
| `dtm-data` | 0 | 0 |
| `dtm-page` | 0 | 1 |
| `go-admin-change` | 2 | 2 |
| `dtm-plain` | 1 | 1 |
| `go-admin-code` | 3 | 2 |
| `go-admin-data` | 0 | 0 |
| `go-admin-commands` | 4 | 3 |
| `go-admin-page` | 0 | 0 |
| `go-cloud-change` | 2 | 2 |
| `go-admin-plain` | 1 | 1 |
| `go-cloud-code` | 3 | 1 |
| `go-cloud-data` | 0 | 0 |
| `go-cloud-commands` | 4 | 4 |
| `go-cloud-page` | 0 | 0 |
| `go-cloud-plain` | 1 | 1 |
| `gorse-change` | 2 | 2 |
| `gorse-code` | 3 | 2 |
| `gorse-data` | 0 | 0 |
| `gorse-commands` | 4 | 5 |
| `gorse-page` | 0 | 0 |
| `gorse-plain` | 1 | 1 |
| `grok2api-change` | 2 | 2 |
| `grok2api-code` | 3 | 1 |
| `grok2api-data` | 0 | 0 |
| `grok2api-page` | 0 | 0 |
| `grok2api-commands` | 5 | 4 |
| `grok2api-plain` | 1 | 1 |
| `k8sgpt-change` | 2 | 2 |
| `k8sgpt-code` | 3 | 1 |
| `k8sgpt-commands` | 4 | 4 |
| `k8sgpt-data` | 0 | 0 |
| `k8sgpt-page` | 0 | 0 |
| `k8sgpt-plain` | 1 | 1 |
| `kitex-change` | 2 | 2 |
| `kitex-code` | 4 | 2 |
| `kitex-data` | 0 | 0 |
| `kitex-commands` | 4 | 5 |
| `kitex-page` | 0 | 0 |
| `kitex-plain` | 1 | 1 |
| `komari-change` | 2 | 2 |
| `komari-code` | 2 | 1 |
| `komari-commands` | 4 | 3 |
| `komari-data` | 0 | 0 |
| `komari-page` | 0 | 0 |
| `komari-plain` | 1 | 1 |
| `kubevela-change` | 2 | 2 |
| `kubevela-code` | 2 | 1 |
| `kubevela-data` | 0 | 0 |
| `kubevela-page` | 0 | 0 |
| `kubevela-commands` | 4 | 4 |
| `langchaingo-change` | 2 | 2 |
| `langchaingo-code` | 3 | 1 |
| `kubevela-plain` | 1 | 1 |
| `langchaingo-data` | 0 | 0 |
| `langchaingo-commands` | 4 | 4 |
| `langchaingo-page` | 0 | 0 |
| `langchaingo-plain` | 1 | 1 |
| `lego-change` | 2 | 2 |
| `lego-code` | 3 | 1 |
| `lego-data` | 0 | 0 |
| `lego-page` | 0 | 0 |
| `lego-commands` | 4 | 4 |
| `lego-plain` | 1 | 1 |
| `metallb-change` | 2 | 2 |
| `metallb-code` | 2 | 1 |
| `metallb-data` | 0 | 0 |
| `metallb-page` | 0 | 0 |
| `metallb-commands` | 4 | 4 |
| `reloader-change` | 2 | 2 |
| `reloader-code` | 3 | 2 |
| `metallb-plain` | 1 | 1 |
| `reloader-data` | 0 | 0 |
| `reloader-commands` | 4 | 5 |
| `reloader-page` | 0 | 0 |
| `reloader-plain` | 1 | 1 |
| `templ-change` | 2 | 2 |
| `templ-code` | 2 | 1 |
| `templ-commands` | 4 | 5 |
| `templ-data` | 0 | 0 |
| `templ-page` | 0 | 0 |
| `templ-plain` | 1 | 1 |
| `watermill-change` | 2 | 3 |
| `watermill-code` | 2 | 1 |
| `watermill-data` | 0 | 0 |
| `watermill-commands` | 5 | 5 |
| `watermill-page` | 0 | 0 |
| `watermill-plain` | 1 | 1 |

## Every item: total time in ms

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 6,282 | 5,993 |
| `atlas-code` | 11,625 | 5,864 |
| `atlas-data` | 2,373 | 3,686 |
| `atlas-commands` | 17,598 | 16,873 |
| `atlas-page` | 2,783 | 2,763 |
| `atlas-plain` | 4,227 | 3,785 |
| `bbolt-change` | 5,202 | 5,734 |
| `bbolt-code` | 5,780 | 3,927 |
| `bbolt-data` | 2,726 | 2,487 |
| `bbolt-page` | 2,974 | 2,035 |
| `bbolt-commands` | 16,778 | 16,393 |
| `bbolt-plain` | 3,430 | 3,795 |
| `bleve-change` | 6,562 | 7,526 |
| `bleve-code` | 13,140 | 10,782 |
| `bleve-data` | 2,574 | 2,673 |
| `bleve-commands` | 16,144 | 15,262 |
| `bleve-page` | 2,936 | 3,242 |
| `bleve-plain` | 3,334 | 3,102 |
| `certificates-change` | 5,617 | 5,624 |
| `certificates-code` | 6,756 | 4,979 |
| `certificates-commands` | 16,905 | 13,599 |
| `certificates-data` | 3,001 | 3,225 |
| `certificates-page` | 2,585 | 3,024 |
| `certificates-plain` | 3,288 | 3,156 |
| `client-go-change` | 8,191 | 7,753 |
| `client-go-code` | 5,568 | 7,267 |
| `client-go-data` | 4,115 | 2,144 |
| `client-go-page` | 2,691 | 3,725 |
| `client-go-commands` | 18,056 | 16,050 |
| `cloudnative-pg-change` | 6,550 | 5,793 |
| `client-go-plain` | 3,315 | 3,400 |
| `cloudnative-pg-code` | 7,578 | 6,730 |
| `cloudnative-pg-commands` | 13,401 | 11,699 |
| `cloudnative-pg-data` | 3,484 | 3,755 |
| `cloudnative-pg-page` | 2,322 | 2,396 |
| `coroot-change` | 5,579 | 5,653 |
| `cloudnative-pg-plain` | 3,609 | 3,133 |
| `coroot-code` | 7,799 | 5,228 |
| `coroot-commands` | 20,937 | 14,804 |
| `coroot-data` | 2,629 | 2,723 |
| `coroot-page` | 2,851 | 2,981 |
| `coroot-plain` | 3,860 | 3,363 |
| `cortex-change` | 5,799 | 6,647 |
| `cortex-code` | 12,814 | 8,620 |
| `cortex-data` | 2,320 | 2,506 |
| `cortex-commands` | 15,235 | 14,888 |
| `cortex-page` | 4,092 | 3,172 |
| `cortex-plain` | 3,865 | 3,232 |
| `dasel-change` | 7,445 | 7,202 |
| `dasel-code` | 5,906 | 4,953 |
| `dasel-data` | 2,723 | 2,248 |
| `dasel-commands` | 18,168 | 16,308 |
| `dasel-page` | 3,393 | 3,087 |
| `dasel-plain` | 3,731 | 3,467 |
| `dtm-change` | 9,425 | 9,362 |
| `dtm-code` | 14,042 | 4,529 |
| `dtm-commands` | 14,488 | 18,331 |
| `dtm-data` | 3,115 | 2,626 |
| `dtm-page` | 2,437 | 7,180 |
| `go-admin-change` | 7,780 | 7,339 |
| `dtm-plain` | 3,589 | 3,746 |
| `go-admin-code` | 8,904 | 9,167 |
| `go-admin-data` | 3,486 | 3,152 |
| `go-admin-commands` | 14,033 | 10,177 |
| `go-admin-page` | 3,131 | 4,667 |
| `go-cloud-change` | 6,632 | 6,476 |
| `go-admin-plain` | 5,467 | 3,919 |
| `go-cloud-code` | 10,480 | 6,668 |
| `go-cloud-data` | 5,772 | 5,932 |
| `go-cloud-commands` | 15,705 | 13,964 |
| `go-cloud-page` | 3,000 | 2,418 |
| `go-cloud-plain` | 3,464 | 3,264 |
| `gorse-change` | 9,104 | 6,600 |
| `gorse-code` | 9,158 | 7,421 |
| `gorse-data` | 2,106 | 1,885 |
| `gorse-commands` | 17,099 | 16,602 |
| `gorse-page` | 3,187 | 2,240 |
| `gorse-plain` | 2,777 | 3,112 |
| `grok2api-change` | 6,702 | 6,420 |
| `grok2api-code` | 8,456 | 6,808 |
| `grok2api-data` | 2,359 | 2,286 |
| `grok2api-page` | 3,165 | 3,038 |
| `grok2api-commands` | 15,968 | 13,282 |
| `grok2api-plain` | 2,958 | 3,060 |
| `k8sgpt-change` | 5,600 | 6,834 |
| `k8sgpt-code` | 7,249 | 4,461 |
| `k8sgpt-commands` | 16,495 | 13,409 |
| `k8sgpt-data` | 2,112 | 2,233 |
| `k8sgpt-page` | 2,876 | 3,371 |
| `k8sgpt-plain` | 2,844 | 2,824 |
| `kitex-change` | 6,252 | 5,847 |
| `kitex-code` | 11,229 | 8,294 |
| `kitex-data` | 2,256 | 2,664 |
| `kitex-commands` | 17,372 | 17,204 |
| `kitex-page` | 2,995 | 2,767 |
| `kitex-plain` | 3,079 | 3,328 |
| `komari-change` | 4,443 | 5,671 |
| `komari-code` | 5,834 | 4,663 |
| `komari-commands` | 13,570 | 12,054 |
| `komari-data` | 2,671 | 2,878 |
| `komari-page` | 2,174 | 2,634 |
| `komari-plain` | 2,865 | 2,751 |
| `kubevela-change` | 7,686 | 6,860 |
| `kubevela-code` | 5,700 | 5,494 |
| `kubevela-data` | 2,313 | 3,764 |
| `kubevela-page` | 2,450 | 2,405 |
| `kubevela-commands` | 14,790 | 13,916 |
| `langchaingo-change` | 7,190 | 6,961 |
| `langchaingo-code` | 12,172 | 7,437 |
| `kubevela-plain` | 3,360 | 2,711 |
| `langchaingo-data` | 4,491 | 3,428 |
| `langchaingo-commands` | 12,428 | 12,047 |
| `langchaingo-page` | 2,124 | 2,613 |
| `langchaingo-plain` | 3,082 | 2,940 |
| `lego-change` | 5,679 | 5,922 |
| `lego-code` | 8,667 | 5,152 |
| `lego-data` | 2,508 | 2,348 |
| `lego-page` | 2,150 | 1,964 |
| `lego-commands` | 14,082 | 13,749 |
| `lego-plain` | 2,945 | 2,825 |
| `metallb-change` | 6,162 | 4,311 |
| `metallb-code` | 6,268 | 5,300 |
| `metallb-data` | 2,252 | 2,413 |
| `metallb-page` | 2,285 | 2,161 |
| `metallb-commands` | 16,215 | 14,168 |
| `reloader-change` | 6,562 | 5,902 |
| `reloader-code` | 9,602 | 7,022 |
| `metallb-plain` | 2,794 | 2,888 |
| `reloader-data` | 2,369 | 1,998 |
| `reloader-commands` | 17,490 | 17,124 |
| `reloader-page` | 2,648 | 2,098 |
| `reloader-plain` | 2,829 | 2,991 |
| `templ-change` | 4,623 | 4,625 |
| `templ-code` | 5,246 | 3,606 |
| `templ-commands` | 17,068 | 14,436 |
| `templ-data` | 2,206 | 2,541 |
| `templ-page` | 3,344 | 2,124 |
| `templ-plain` | 2,892 | 2,852 |
| `watermill-change` | 7,972 | 10,295 |
| `watermill-code` | 7,381 | 4,194 |
| `watermill-data` | 2,225 | 2,052 |
| `watermill-commands` | 17,390 | 15,418 |
| `watermill-page` | 2,690 | 2,140 |
| `watermill-plain` | 3,475 | 3,241 |

## Every item: time in tools in ms

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 130 | 99 |
| `atlas-code` | 167 | 574 |
| `atlas-data` | 0 | 0 |
| `atlas-commands` | 145 | 158 |
| `atlas-page` | 0 | 0 |
| `atlas-plain` | 32 | 40 |
| `bbolt-change` | 62 | 83 |
| `bbolt-code` | 46 | 512 |
| `bbolt-data` | 0 | 0 |
| `bbolt-page` | 0 | 0 |
| `bbolt-commands` | 134 | 149 |
| `bbolt-plain` | 25 | 32 |
| `bleve-change` | 190 | 707 |
| `bleve-code` | 82 | 630 |
| `bleve-data` | 0 | 0 |
| `bleve-commands` | 111 | 140 |
| `bleve-page` | 0 | 0 |
| `bleve-plain` | 13 | 29 |
| `certificates-change` | 149 | 761 |
| `certificates-code` | 85 | 623 |
| `certificates-commands` | 176 | 156 |
| `certificates-data` | 0 | 0 |
| `certificates-page` | 0 | 0 |
| `certificates-plain` | 15 | 17 |
| `client-go-change` | 363 | 198 |
| `client-go-code` | 84 | 1,179 |
| `client-go-data` | 0 | 0 |
| `client-go-page` | 0 | 0 |
| `client-go-commands` | 141 | 144 |
| `cloudnative-pg-change` | 530 | 537 |
| `client-go-plain` | 26 | 29 |
| `cloudnative-pg-code` | 71 | 858 |
| `cloudnative-pg-commands` | 197 | 101 |
| `cloudnative-pg-data` | 0 | 0 |
| `cloudnative-pg-page` | 0 | 0 |
| `coroot-change` | 580 | 139 |
| `cloudnative-pg-plain` | 30 | 40 |
| `coroot-code` | 83 | 731 |
| `coroot-commands` | 558 | 163 |
| `coroot-data` | 0 | 0 |
| `coroot-page` | 0 | 0 |
| `coroot-plain` | 33 | 32 |
| `cortex-change` | 166 | 751 |
| `cortex-code` | 98 | 756 |
| `cortex-data` | 0 | 0 |
| `cortex-commands` | 90 | 128 |
| `cortex-page` | 0 | 0 |
| `cortex-plain` | 36 | 44 |
| `dasel-change` | 195 | 759 |
| `dasel-code` | 172 | 1,233 |
| `dasel-data` | 0 | 0 |
| `dasel-commands` | 124 | 168 |
| `dasel-page` | 0 | 0 |
| `dasel-plain` | 35 | 37 |
| `dtm-change` | 112 | 696 |
| `dtm-code` | 123 | 560 |
| `dtm-commands` | 119 | 200 |
| `dtm-data` | 0 | 0 |
| `dtm-page` | 0 | 37 |
| `go-admin-change` | 188 | 144 |
| `dtm-plain` | 35 | 38 |
| `go-admin-code` | 101 | 1,190 |
| `go-admin-data` | 0 | 0 |
| `go-admin-commands` | 116 | 130 |
| `go-admin-page` | 0 | 0 |
| `go-cloud-change` | 350 | 818 |
| `go-admin-plain` | 28 | 34 |
| `go-cloud-code` | 127 | 539 |
| `go-cloud-data` | 0 | 0 |
| `go-cloud-commands` | 168 | 133 |
| `go-cloud-page` | 0 | 0 |
| `go-cloud-plain` | 32 | 13 |
| `gorse-change` | 100 | 67 |
| `gorse-code` | 71 | 590 |
| `gorse-data` | 0 | 0 |
| `gorse-commands` | 100 | 111 |
| `gorse-page` | 0 | 0 |
| `gorse-plain` | 23 | 26 |
| `grok2api-change` | 195 | 73 |
| `grok2api-code` | 82 | 673 |
| `grok2api-data` | 0 | 0 |
| `grok2api-page` | 0 | 0 |
| `grok2api-commands` | 207 | 199 |
| `grok2api-plain` | 25 | 28 |
| `k8sgpt-change` | 112 | 550 |
| `k8sgpt-code` | 78 | 507 |
| `k8sgpt-commands` | 97 | 142 |
| `k8sgpt-data` | 0 | 0 |
| `k8sgpt-page` | 0 | 0 |
| `k8sgpt-plain` | 28 | 36 |
| `kitex-change` | 160 | 129 |
| `kitex-code` | 119 | 732 |
| `kitex-data` | 0 | 0 |
| `kitex-commands` | 148 | 168 |
| `kitex-page` | 0 | 0 |
| `kitex-plain` | 29 | 40 |
| `komari-change` | 106 | 71 |
| `komari-code` | 41 | 545 |
| `komari-commands` | 89 | 91 |
| `komari-data` | 0 | 0 |
| `komari-page` | 0 | 0 |
| `komari-plain` | 24 | 27 |
| `kubevela-change` | 575 | 220 |
| `kubevela-code` | 99 | 1,477 |
| `kubevela-data` | 0 | 0 |
| `kubevela-page` | 0 | 0 |
| `kubevela-commands` | 338 | 225 |
| `langchaingo-change` | 210 | 188 |
| `langchaingo-code` | 88 | 629 |
| `kubevela-plain` | 32 | 27 |
| `langchaingo-data` | 0 | 0 |
| `langchaingo-commands` | 90 | 115 |
| `langchaingo-page` | 0 | 0 |
| `langchaingo-plain` | 36 | 42 |
| `lego-change` | 328 | 863 |
| `lego-code` | 125 | 786 |
| `lego-data` | 0 | 0 |
| `lego-page` | 0 | 0 |
| `lego-commands` | 155 | 106 |
| `lego-plain` | 30 | 35 |
| `metallb-change` | 531 | 188 |
| `metallb-code` | 75 | 750 |
| `metallb-data` | 0 | 0 |
| `metallb-page` | 0 | 0 |
| `metallb-commands` | 214 | 159 |
| `reloader-change` | 106 | 69 |
| `reloader-code` | 83 | 552 |
| `metallb-plain` | 36 | 39 |
| `reloader-data` | 0 | 0 |
| `reloader-commands` | 113 | 219 |
| `reloader-page` | 0 | 0 |
| `reloader-plain` | 21 | 26 |
| `templ-change` | 269 | 136 |
| `templ-code` | 56 | 595 |
| `templ-commands` | 229 | 143 |
| `templ-data` | 0 | 0 |
| `templ-page` | 0 | 0 |
| `templ-plain` | 26 | 46 |
| `watermill-change` | 151 | 130 |
| `watermill-code` | 66 | 592 |
| `watermill-data` | 0 | 0 |
| `watermill-commands` | 148 | 185 |
| `watermill-page` | 0 | 0 |
| `watermill-plain` | 24 | 28 |

## Every item: fresh input tokens

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 18,869 | 18,998 |
| `atlas-code` | 21,050 | 17,886 |
| `atlas-data` | 19,897 | 18,541 |
| `atlas-commands` | 21,594 | 20,967 |
| `atlas-page` | 21,081 | 18,416 |
| `atlas-plain` | 17,796 | 17,822 |
| `bbolt-change` | 18,390 | 18,934 |
| `bbolt-code` | 18,927 | 17,882 |
| `bbolt-data` | 23,899 | 21,963 |
| `bbolt-page` | 44,445 | 21,442 |
| `bbolt-commands` | 20,918 | 20,747 |
| `bbolt-plain` | 18,342 | 18,798 |
| `bleve-change` | 18,313 | 18,965 |
| `bleve-code` | 24,235 | 20,266 |
| `bleve-data` | 25,688 | 23,827 |
| `bleve-commands` | 27,209 | 24,384 |
| `bleve-page` | 40,430 | 40,430 |
| `bleve-plain` | 18,690 | 18,647 |
| `certificates-change` | 19,039 | 18,770 |
| `certificates-code` | 21,406 | 17,803 |
| `certificates-commands` | 25,479 | 20,520 |
| `certificates-data` | 20,115 | 18,972 |
| `certificates-page` | 23,313 | 20,727 |
| `certificates-plain` | 18,579 | 18,679 |
| `client-go-change` | 19,267 | 20,035 |
| `client-go-code` | 20,223 | 18,217 |
| `client-go-data` | 21,645 | 20,073 |
| `client-go-page` | 32,366 | 21,169 |
| `client-go-commands` | 23,685 | 20,650 |
| `cloudnative-pg-change` | 18,182 | 18,523 |
| `client-go-plain` | 17,724 | 17,824 |
| `cloudnative-pg-code` | 18,765 | 17,818 |
| `cloudnative-pg-commands` | 21,396 | 19,646 |
| `cloudnative-pg-data` | 27,018 | 23,673 |
| `cloudnative-pg-page` | 20,642 | 18,530 |
| `coroot-change` | 18,647 | 18,262 |
| `cloudnative-pg-plain` | 18,886 | 19,306 |
| `coroot-code` | 18,599 | 18,078 |
| `coroot-commands` | 24,689 | 21,902 |
| `coroot-data` | 22,337 | 20,596 |
| `coroot-page` | 21,623 | 18,032 |
| `coroot-plain` | 18,715 | 17,795 |
| `cortex-change` | 19,384 | 18,604 |
| `cortex-code` | 20,987 | 17,911 |
| `cortex-data` | 35,893 | 28,296 |
| `cortex-commands` | 19,797 | 19,721 |
| `cortex-page` | 44,881 | 26,544 |
| `cortex-plain` | 17,733 | 17,809 |
| `dasel-change` | 19,647 | 19,099 |
| `dasel-code` | 19,414 | 18,041 |
| `dasel-data` | 20,594 | 19,363 |
| `dasel-commands` | 30,119 | 26,902 |
| `dasel-page` | 30,190 | 20,301 |
| `dasel-plain` | 17,738 | 17,842 |
| `dtm-change` | 19,247 | 19,460 |
| `dtm-code` | 20,586 | 17,911 |
| `dtm-commands` | 20,927 | 25,382 |
| `dtm-data` | 19,237 | 18,658 |
| `dtm-page` | 25,101 | 20,756 |
| `go-admin-change` | 20,564 | 19,463 |
| `dtm-plain` | 17,627 | 17,724 |
| `go-admin-code` | 23,832 | 19,984 |
| `go-admin-data` | 24,348 | 22,859 |
| `go-admin-commands` | 21,059 | 19,493 |
| `go-admin-page` | 52,088 | 30,854 |
| `go-cloud-change` | 19,080 | 18,499 |
| `go-admin-plain` | 17,928 | 18,028 |
| `go-cloud-code` | 27,582 | 17,885 |
| `go-cloud-data` | 43,033 | 35,900 |
| `go-cloud-commands` | 22,429 | 21,566 |
| `go-cloud-page` | 31,135 | 24,217 |
| `go-cloud-plain` | 19,400 | 19,427 |
| `gorse-change` | 19,581 | 18,755 |
| `gorse-code` | 22,040 | 18,664 |
| `gorse-data` | 19,160 | 18,577 |
| `gorse-commands` | 21,957 | 21,993 |
| `gorse-page` | 20,239 | 18,372 |
| `gorse-plain` | 17,879 | 18,028 |
| `grok2api-change` | 19,351 | 19,208 |
| `grok2api-code` | 24,750 | 17,999 |
| `grok2api-data` | 20,281 | 19,204 |
| `grok2api-page` | 53,384 | 36,881 |
| `grok2api-commands` | 21,621 | 20,557 |
| `grok2api-plain` | 18,057 | 17,902 |
| `k8sgpt-change` | 18,464 | 20,188 |
| `k8sgpt-code` | 19,912 | 17,919 |
| `k8sgpt-commands` | 22,259 | 21,514 |
| `k8sgpt-data` | 25,004 | 22,180 |
| `k8sgpt-page` | 37,033 | 25,485 |
| `k8sgpt-plain` | 17,650 | 17,798 |
| `kitex-change` | 18,874 | 19,497 |
| `kitex-code` | 23,936 | 19,036 |
| `kitex-data` | 24,668 | 22,290 |
| `kitex-commands` | 24,765 | 20,229 |
| `kitex-page` | 34,365 | 25,999 |
| `kitex-plain` | 19,745 | 20,576 |
| `komari-change` | 18,384 | 18,201 |
| `komari-code` | 19,607 | 18,327 |
| `komari-commands` | 20,195 | 19,579 |
| `komari-data` | 20,473 | 19,188 |
| `komari-page` | 26,452 | 20,279 |
| `komari-plain` | 17,694 | 17,768 |
| `kubevela-change` | 20,766 | 19,907 |
| `kubevela-code` | 18,031 | 17,921 |
| `kubevela-data` | 26,214 | 22,068 |
| `kubevela-page` | 23,449 | 20,101 |
| `kubevela-commands` | 22,327 | 21,379 |
| `langchaingo-change` | 18,685 | 19,192 |
| `langchaingo-code` | 23,029 | 17,915 |
| `kubevela-plain` | 17,784 | 18,238 |
| `langchaingo-data` | 33,156 | 25,722 |
| `langchaingo-commands` | 20,481 | 20,202 |
| `langchaingo-page` | 22,469 | 20,718 |
| `langchaingo-plain` | 17,768 | 17,791 |
| `lego-change` | 18,265 | 18,925 |
| `lego-code` | 21,827 | 17,823 |
| `lego-data` | 21,924 | 20,168 |
| `lego-page` | 21,940 | 18,581 |
| `lego-commands` | 23,928 | 22,151 |
| `lego-plain` | 17,743 | 17,846 |
| `metallb-change` | 19,111 | 18,913 |
| `metallb-code` | 18,216 | 18,002 |
| `metallb-data` | 19,351 | 18,731 |
| `metallb-page` | 21,355 | 18,459 |
| `metallb-commands` | 24,158 | 23,181 |
| `reloader-change` | 19,262 | 18,387 |
| `reloader-code` | 26,799 | 19,052 |
| `metallb-plain` | 17,881 | 17,981 |
| `reloader-data` | 19,930 | 19,418 |
| `reloader-commands` | 23,820 | 22,535 |
| `reloader-page` | 30,314 | 21,423 |
| `reloader-plain` | 17,857 | 17,778 |
| `templ-change` | 18,525 | 18,626 |
| `templ-code` | 18,059 | 17,887 |
| `templ-commands` | 22,295 | 20,956 |
| `templ-data` | 25,033 | 23,041 |
| `templ-page` | 37,927 | 23,311 |
| `templ-plain` | 18,133 | 17,944 |
| `watermill-change` | 20,811 | 24,773 |
| `watermill-code` | 19,173 | 17,868 |
| `watermill-data` | 22,033 | 20,785 |
| `watermill-commands` | 25,195 | 20,624 |
| `watermill-page` | 21,971 | 17,641 |
| `watermill-plain` | 17,842 | 17,945 |

## Every item: cached input tokens

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 35,129 | 35,343 |
| `atlas-code` | 56,469 | 17,570 |
| `atlas-data` | 0 | 0 |
| `atlas-commands` | 116,083 | 115,434 |
| `atlas-page` | 0 | 0 |
| `atlas-plain` | 17,475 | 17,575 |
| `bbolt-change` | 35,233 | 35,436 |
| `bbolt-code` | 35,181 | 17,568 |
| `bbolt-data` | 0 | 0 |
| `bbolt-page` | 0 | 0 |
| `bbolt-commands` | 115,838 | 115,455 |
| `bbolt-plain` | 17,470 | 17,570 |
| `bleve-change` | 35,275 | 35,614 |
| `bleve-code` | 58,795 | 35,425 |
| `bleve-data` | 0 | 0 |
| `bleve-commands` | 130,718 | 121,333 |
| `bleve-page` | 0 | 0 |
| `bleve-plain` | 17,474 | 17,574 |
| `certificates-change` | 35,225 | 35,468 |
| `certificates-code` | 35,244 | 17,598 |
| `certificates-commands` | 132,206 | 115,300 |
| `certificates-data` | 0 | 0 |
| `certificates-page` | 0 | 0 |
| `certificates-plain` | 17,465 | 17,565 |
| `client-go-change` | 35,298 | 36,048 |
| `client-go-code` | 36,613 | 35,564 |
| `client-go-data` | 0 | 0 |
| `client-go-page` | 0 | 0 |
| `client-go-commands` | 119,867 | 115,460 |
| `cloudnative-pg-change` | 35,254 | 35,377 |
| `client-go-plain` | 17,465 | 17,565 |
| `cloudnative-pg-code` | 35,226 | 17,569 |
| `cloudnative-pg-commands` | 118,491 | 93,324 |
| `cloudnative-pg-data` | 0 | 0 |
| `cloudnative-pg-page` | 0 | 0 |
| `coroot-change` | 35,105 | 35,306 |
| `cloudnative-pg-plain` | 17,479 | 17,579 |
| `coroot-code` | 35,279 | 17,568 |
| `coroot-commands` | 145,146 | 115,480 |
| `coroot-data` | 0 | 0 |
| `coroot-page` | 0 | 0 |
| `coroot-plain` | 17,463 | 17,563 |
| `cortex-change` | 35,214 | 35,551 |
| `cortex-code` | 55,468 | 17,589 |
| `cortex-data` | 0 | 0 |
| `cortex-commands` | 92,231 | 110,431 |
| `cortex-page` | 0 | 0 |
| `cortex-plain` | 17,475 | 17,575 |
| `dasel-change` | 36,290 | 35,876 |
| `dasel-code` | 36,380 | 17,572 |
| `dasel-data` | 0 | 0 |
| `dasel-commands` | 159,971 | 150,664 |
| `dasel-page` | 0 | 0 |
| `dasel-plain` | 17,466 | 17,566 |
| `dtm-change` | 53,982 | 54,691 |
| `dtm-code` | 73,068 | 17,573 |
| `dtm-commands` | 115,351 | 143,593 |
| `dtm-data` | 0 | 0 |
| `dtm-page` | 0 | 20,197 |
| `go-admin-change` | 36,491 | 36,016 |
| `dtm-plain` | 17,460 | 17,560 |
| `go-admin-code` | 55,878 | 36,212 |
| `go-admin-data` | 0 | 0 |
| `go-admin-commands` | 114,535 | 92,198 |
| `go-admin-page` | 0 | 0 |
| `go-cloud-change` | 35,257 | 35,416 |
| `go-admin-plain` | 17,466 | 17,566 |
| `go-cloud-code` | 65,223 | 17,578 |
| `go-cloud-data` | 0 | 0 |
| `go-cloud-commands` | 116,724 | 117,284 |
| `go-cloud-page` | 0 | 0 |
| `go-cloud-plain` | 17,470 | 17,570 |
| `gorse-change` | 35,320 | 35,502 |
| `gorse-code` | 56,652 | 35,542 |
| `gorse-data` | 0 | 0 |
| `gorse-commands` | 115,579 | 136,129 |
| `gorse-page` | 0 | 0 |
| `gorse-plain` | 17,480 | 17,580 |
| `grok2api-change` | 36,303 | 36,209 |
| `grok2api-code` | 60,358 | 17,582 |
| `grok2api-data` | 0 | 0 |
| `grok2api-page` | 0 | 0 |
| `grok2api-commands` | 135,169 | 112,884 |
| `grok2api-plain` | 17,503 | 17,603 |
| `k8sgpt-change` | 35,503 | 36,130 |
| `k8sgpt-code` | 54,258 | 17,588 |
| `k8sgpt-commands` | 114,974 | 114,012 |
| `k8sgpt-data` | 0 | 0 |
| `k8sgpt-page` | 0 | 0 |
| `k8sgpt-plain` | 17,472 | 17,572 |
| `kitex-change` | 35,197 | 35,803 |
| `kitex-code` | 79,953 | 35,529 |
| `kitex-data` | 0 | 0 |
| `kitex-commands` | 124,018 | 132,446 |
| `kitex-page` | 0 | 0 |
| `kitex-plain` | 17,483 | 17,583 |
| `komari-change` | 35,248 | 35,430 |
| `komari-code` | 35,349 | 17,575 |
| `komari-commands` | 112,043 | 92,708 |
| `komari-data` | 0 | 0 |
| `komari-page` | 0 | 0 |
| `komari-plain` | 17,472 | 17,572 |
| `kubevela-change` | 36,941 | 35,922 |
| `kubevela-code` | 35,195 | 17,577 |
| `kubevela-data` | 0 | 0 |
| `kubevela-page` | 0 | 0 |
| `kubevela-commands` | 117,243 | 116,234 |
| `langchaingo-change` | 35,305 | 35,438 |
| `langchaingo-code` | 58,811 | 17,567 |
| `kubevela-plain` | 17,468 | 17,568 |
| `langchaingo-data` | 0 | 0 |
| `langchaingo-commands` | 114,586 | 113,166 |
| `langchaingo-page` | 0 | 0 |
| `langchaingo-plain` | 17,484 | 17,584 |
| `lego-change` | 35,162 | 35,572 |
| `lego-code` | 57,221 | 17,596 |
| `lego-data` | 0 | 0 |
| `lego-page` | 0 | 0 |
| `lego-commands` | 115,491 | 112,568 |
| `lego-plain` | 17,471 | 17,571 |
| `metallb-change` | 36,033 | 35,931 |
| `metallb-code` | 35,345 | 17,570 |
| `metallb-data` | 0 | 0 |
| `metallb-page` | 0 | 0 |
| `metallb-commands` | 119,483 | 119,021 |
| `reloader-change` | 36,066 | 35,474 |
| `reloader-code` | 61,491 | 35,431 |
| `metallb-plain` | 17,461 | 17,561 |
| `reloader-data` | 0 | 0 |
| `reloader-commands` | 125,891 | 140,712 |
| `reloader-page` | 0 | 0 |
| `reloader-plain` | 17,479 | 17,579 |
| `templ-change` | 35,283 | 35,507 |
| `templ-code` | 35,246 | 17,568 |
| `templ-commands` | 117,528 | 134,794 |
| `templ-data` | 0 | 0 |
| `templ-page` | 0 | 0 |
| `templ-plain` | 17,472 | 17,572 |
| `watermill-change` | 36,027 | 62,428 |
| `watermill-code` | 36,124 | 17,576 |
| `watermill-data` | 0 | 0 |
| `watermill-commands` | 143,046 | 133,574 |
| `watermill-page` | 0 | 0 |
| `watermill-plain` | 17,485 | 17,585 |

## Every item: output tokens

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 514 | 472 |
| `atlas-code` | 937 | 384 |
| `atlas-data` | 127 | 321 |
| `atlas-commands` | 1,790 | 1,711 |
| `atlas-page` | 191 | 182 |
| `atlas-plain` | 220 | 215 |
| `bbolt-change` | 411 | 450 |
| `bbolt-code` | 300 | 220 |
| `bbolt-data` | 242 | 196 |
| `bbolt-page` | 240 | 140 |
| `bbolt-commands` | 1,500 | 1,558 |
| `bbolt-plain` | 248 | 258 |
| `bleve-change` | 617 | 609 |
| `bleve-code` | 1,228 | 896 |
| `bleve-data` | 194 | 195 |
| `bleve-commands` | 1,676 | 1,539 |
| `bleve-page` | 200 | 290 |
| `bleve-plain` | 153 | 169 |
| `certificates-change` | 472 | 379 |
| `certificates-code` | 539 | 254 |
| `certificates-commands` | 1,697 | 1,261 |
| `certificates-data` | 235 | 265 |
| `certificates-page` | 155 | 190 |
| `certificates-plain` | 167 | 136 |
| `client-go-change` | 664 | 802 |
| `client-go-code` | 430 | 363 |
| `client-go-data` | 482 | 170 |
| `client-go-page` | 233 | 354 |
| `client-go-commands` | 1,601 | 1,291 |
| `cloudnative-pg-change` | 391 | 319 |
| `client-go-plain` | 164 | 153 |
| `cloudnative-pg-code` | 421 | 359 |
| `cloudnative-pg-commands` | 1,184 | 1,014 |
| `cloudnative-pg-data` | 345 | 450 |
| `cloudnative-pg-page` | 138 | 142 |
| `coroot-change` | 321 | 410 |
| `cloudnative-pg-plain` | 173 | 196 |
| `coroot-code` | 602 | 373 |
| `coroot-commands` | 1,998 | 1,314 |
| `coroot-data` | 188 | 138 |
| `coroot-page` | 171 | 190 |
| `coroot-plain` | 195 | 160 |
| `cortex-change` | 409 | 421 |
| `cortex-code` | 1,136 | 701 |
| `cortex-data` | 138 | 221 |
| `cortex-commands` | 1,272 | 992 |
| `cortex-page` | 273 | 308 |
| `cortex-plain` | 151 | 164 |
| `dasel-change` | 610 | 597 |
| `dasel-code` | 374 | 259 |
| `dasel-data` | 253 | 157 |
| `dasel-commands` | 1,522 | 1,516 |
| `dasel-page` | 328 | 223 |
| `dasel-plain` | 194 | 168 |
| `dtm-change` | 697 | 605 |
| `dtm-code` | 1,195 | 277 |
| `dtm-commands` | 1,457 | 2,027 |
| `dtm-data` | 241 | 185 |
| `dtm-page` | 156 | 684 |
| `go-admin-change` | 740 | 621 |
| `dtm-plain` | 141 | 155 |
| `go-admin-code` | 735 | 728 |
| `go-admin-data` | 437 | 389 |
| `go-admin-commands` | 1,475 | 868 |
| `go-admin-page` | 234 | 414 |
| `go-cloud-change` | 541 | 444 |
| `go-admin-plain` | 243 | 168 |
| `go-cloud-code` | 967 | 592 |
| `go-cloud-data` | 861 | 799 |
| `go-cloud-commands` | 1,611 | 1,506 |
| `go-cloud-page` | 242 | 128 |
| `go-cloud-plain` | 205 | 147 |
| `gorse-change` | 973 | 547 |
| `gorse-code` | 732 | 491 |
| `gorse-data` | 117 | 132 |
| `gorse-commands` | 1,436 | 1,634 |
| `gorse-page` | 269 | 160 |
| `gorse-plain` | 181 | 176 |
| `grok2api-change` | 551 | 593 |
| `grok2api-code` | 708 | 633 |
| `grok2api-data` | 216 | 156 |
| `grok2api-page` | 240 | 241 |
| `grok2api-commands` | 1,740 | 1,361 |
| `grok2api-plain` | 230 | 223 |
| `k8sgpt-change` | 533 | 595 |
| `k8sgpt-code` | 448 | 290 |
| `k8sgpt-commands` | 1,816 | 1,395 |
| `k8sgpt-data` | 143 | 167 |
| `k8sgpt-page` | 192 | 300 |
| `k8sgpt-plain` | 153 | 190 |
| `kitex-change` | 482 | 529 |
| `kitex-code` | 956 | 736 |
| `kitex-data` | 152 | 213 |
| `kitex-commands` | 1,779 | 1,570 |
| `kitex-page` | 252 | 208 |
| `kitex-plain` | 191 | 236 |
| `komari-change` | 378 | 471 |
| `komari-code` | 441 | 265 |
| `komari-commands` | 1,044 | 959 |
| `komari-data` | 228 | 234 |
| `komari-page` | 161 | 222 |
| `komari-plain` | 191 | 162 |
| `kubevela-change` | 655 | 657 |
| `kubevela-code` | 347 | 246 |
| `kubevela-data` | 150 | 369 |
| `kubevela-page` | 198 | 161 |
| `kubevela-commands` | 1,409 | 1,361 |
| `langchaingo-change` | 665 | 635 |
| `langchaingo-code` | 1,151 | 658 |
| `kubevela-plain` | 177 | 148 |
| `langchaingo-data` | 526 | 426 |
| `langchaingo-commands` | 1,225 | 1,113 |
| `langchaingo-page` | 126 | 168 |
| `langchaingo-plain` | 205 | 174 |
| `lego-change` | 461 | 424 |
| `lego-code` | 622 | 332 |
| `lego-data` | 243 | 210 |
| `lego-page` | 124 | 104 |
| `lego-commands` | 1,362 | 1,357 |
| `lego-plain` | 177 | 163 |
| `metallb-change` | 478 | 330 |
| `metallb-code` | 492 | 365 |
| `metallb-data` | 165 | 205 |
| `metallb-page` | 181 | 194 |
| `metallb-commands` | 1,623 | 1,520 |
| `reloader-change` | 644 | 513 |
| `reloader-code` | 894 | 568 |
| `metallb-plain` | 193 | 200 |
| `reloader-data` | 249 | 128 |
| `reloader-commands` | 1,630 | 1,892 |
| `reloader-page` | 267 | 218 |
| `reloader-plain` | 198 | 169 |
| `templ-change` | 335 | 324 |
| `templ-code` | 455 | 196 |
| `templ-commands` | 1,666 | 1,484 |
| `templ-data` | 137 | 176 |
| `templ-page` | 248 | 175 |
| `templ-plain` | 184 | 184 |
| `watermill-change` | 846 | 1,012 |
| `watermill-code` | 605 | 247 |
| `watermill-data` | 166 | 159 |
| `watermill-commands` | 1,880 | 1,475 |
| `watermill-page` | 177 | 140 |
| `watermill-plain` | 173 | 169 |

## Every item: thinking tokens

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 55 | 73 |
| `atlas-code` | 397 | 213 |
| `atlas-data` | 0 | 165 |
| `atlas-commands` | 416 | 474 |
| `atlas-page` | 0 | 0 |
| `atlas-plain` | 37 | 42 |
| `bbolt-change` | 0 | 0 |
| `bbolt-code` | 28 | 49 |
| `bbolt-data` | 0 | 124 |
| `bbolt-page` | 101 | 0 |
| `bbolt-commands` | 399 | 347 |
| `bbolt-plain` | 0 | 0 |
| `bleve-change` | 85 | 63 |
| `bleve-code` | 637 | 422 |
| `bleve-data` | 61 | 65 |
| `bleve-commands` | 458 | 421 |
| `bleve-page` | 89 | 97 |
| `bleve-plain` | 0 | 0 |
| `certificates-change` | 23 | 0 |
| `certificates-code` | 146 | 63 |
| `certificates-commands` | 626 | 269 |
| `certificates-data` | 150 | 201 |
| `certificates-page` | 0 | 0 |
| `certificates-plain` | 0 | 0 |
| `client-go-change` | 148 | 197 |
| `client-go-code` | 110 | 55 |
| `client-go-data` | 393 | 0 |
| `client-go-page` | 86 | 186 |
| `client-go-commands` | 417 | 217 |
| `cloudnative-pg-change` | 39 | 0 |
| `client-go-plain` | 0 | 0 |
| `cloudnative-pg-code` | 32 | 106 |
| `cloudnative-pg-commands` | 198 | 221 |
| `cloudnative-pg-data` | 283 | 385 |
| `cloudnative-pg-page` | 0 | 0 |
| `coroot-change` | 0 | 90 |
| `cloudnative-pg-plain` | 0 | 0 |
| `coroot-code` | 43 | 26 |
| `coroot-commands` | 695 | 383 |
| `coroot-data` | 0 | 0 |
| `coroot-page` | 0 | 0 |
| `coroot-plain` | 0 | 0 |
| `cortex-change` | 0 | 0 |
| `cortex-code` | 539 | 534 |
| `cortex-data` | 50 | 110 |
| `cortex-commands` | 302 | 164 |
| `cortex-page` | 134 | 78 |
| `cortex-plain` | 0 | 6 |
| `dasel-change` | 109 | 86 |
| `dasel-code` | 44 | 70 |
| `dasel-data` | 126 | 59 |
| `dasel-commands` | 440 | 398 |
| `dasel-page` | 140 | 0 |
| `dasel-plain` | 0 | 0 |
| `dtm-change` | 96 | 44 |
| `dtm-code` | 450 | 77 |
| `dtm-commands` | 304 | 618 |
| `dtm-data` | 130 | 0 |
| `dtm-page` | 0 | 298 |
| `go-admin-change` | 136 | 115 |
| `dtm-plain` | 0 | 0 |
| `go-admin-code` | 122 | 154 |
| `go-admin-data` | 307 | 326 |
| `go-admin-commands` | 323 | 143 |
| `go-admin-page` | 93 | 244 |
| `go-cloud-change` | 64 | 78 |
| `go-admin-plain` | 52 | 0 |
| `go-cloud-code` | 256 | 342 |
| `go-cloud-data` | 728 | 692 |
| `go-cloud-commands` | 447 | 264 |
| `go-cloud-page` | 110 | 0 |
| `go-cloud-plain` | 0 | 0 |
| `gorse-change` | 385 | 175 |
| `gorse-code` | 202 | 152 |
| `gorse-data` | 0 | 0 |
| `gorse-commands` | 457 | 599 |
| `gorse-page` | 104 | 0 |
| `gorse-plain` | 0 | 0 |
| `grok2api-change` | 91 | 136 |
| `grok2api-code` | 225 | 284 |
| `grok2api-data` | 0 | 67 |
| `grok2api-page` | 120 | 156 |
| `grok2api-commands` | 346 | 224 |
| `grok2api-plain` | 0 | 0 |
| `k8sgpt-change` | 36 | 58 |
| `k8sgpt-code` | 80 | 69 |
| `k8sgpt-commands` | 749 | 256 |
| `k8sgpt-data` | 38 | 45 |
| `k8sgpt-page` | 89 | 149 |
| `k8sgpt-plain` | 0 | 0 |
| `kitex-change` | 104 | 76 |
| `kitex-code` | 242 | 240 |
| `kitex-data` | 48 | 101 |
| `kitex-commands` | 563 | 433 |
| `kitex-page` | 80 | 86 |
| `kitex-plain` | 0 | 35 |
| `komari-change` | 0 | 87 |
| `komari-code` | 35 | 43 |
| `komari-commands` | 168 | 136 |
| `komari-data` | 72 | 148 |
| `komari-page` | 0 | 68 |
| `komari-plain` | 0 | 0 |
| `kubevela-change` | 127 | 93 |
| `kubevela-code` | 35 | 44 |
| `kubevela-data` | 86 | 299 |
| `kubevela-page` | 75 | 0 |
| `kubevela-commands` | 389 | 345 |
| `langchaingo-change` | 216 | 200 |
| `langchaingo-code` | 405 | 378 |
| `kubevela-plain` | 0 | 0 |
| `langchaingo-data` | 396 | 349 |
| `langchaingo-commands` | 212 | 213 |
| `langchaingo-page` | 0 | 61 |
| `langchaingo-plain` | 0 | 0 |
| `lego-change` | 0 | 0 |
| `lego-code` | 123 | 103 |
| `lego-data` | 119 | 163 |
| `lego-page` | 0 | 0 |
| `lego-commands` | 442 | 401 |
| `lego-plain` | 0 | 0 |
| `metallb-change` | 97 | 33 |
| `metallb-code` | 57 | 142 |
| `metallb-data` | 0 | 57 |
| `metallb-page` | 0 | 0 |
| `metallb-commands` | 398 | 413 |
| `reloader-change` | 158 | 58 |
| `reloader-code` | 242 | 146 |
| `metallb-plain` | 0 | 0 |
| `reloader-data` | 0 | 43 |
| `reloader-commands` | 463 | 532 |
| `reloader-page` | 106 | 0 |
| `reloader-plain` | 0 | 0 |
| `templ-change` | 0 | 0 |
| `templ-code` | 26 | 0 |
| `templ-commands` | 384 | 348 |
| `templ-data` | 0 | 82 |
| `templ-page` | 119 | 0 |
| `templ-plain` | 0 | 0 |
| `watermill-change` | 298 | 325 |
| `watermill-code` | 174 | 50 |
| `watermill-data` | 0 | 0 |
| `watermill-commands` | 514 | 324 |
| `watermill-page` | 0 | 0 |
| `watermill-plain` | 0 | 0 |

## Every item: right

| Item | nothing | setsuzoku |
|---|---|---|
| `atlas-change` | 1 of 1 | 1 of 1 |
| `atlas-code` | 1 of 1 | 1 of 1 |
| `atlas-data` | 1 of 1 | 1 of 1 |
| `atlas-commands` | 1 of 1 | 1 of 1 |
| `atlas-page` | 1 of 1 | 1 of 1 |
| `atlas-plain` | 1 of 1 | 1 of 1 |
| `bbolt-change` | 1 of 1 | 1 of 1 |
| `bbolt-code` | 1 of 1 | 1 of 1 |
| `bbolt-data` | 1 of 1 | 1 of 1 |
| `bbolt-page` | 1 of 1 | 1 of 1 |
| `bbolt-commands` | 1 of 1 | 1 of 1 |
| `bbolt-plain` | 1 of 1 | 1 of 1 |
| `bleve-change` | 1 of 1 | 1 of 1 |
| `bleve-code` | 1 of 1 | 1 of 1 |
| `bleve-data` | 1 of 1 | 1 of 1 |
| `bleve-commands` | 1 of 1 | 1 of 1 |
| `bleve-page` | 1 of 1 | 1 of 1 |
| `bleve-plain` | 1 of 1 | 1 of 1 |
| `certificates-change` | 1 of 1 | 1 of 1 |
| `certificates-code` | 1 of 1 | 1 of 1 |
| `certificates-commands` | 1 of 1 | 1 of 1 |
| `certificates-data` | 1 of 1 | 1 of 1 |
| `certificates-page` | 1 of 1 | 1 of 1 |
| `certificates-plain` | 1 of 1 | 1 of 1 |
| `client-go-change` | 1 of 1 | 1 of 1 |
| `client-go-code` | 1 of 1 | 1 of 1 |
| `client-go-data` | 1 of 1 | 1 of 1 |
| `client-go-page` | 1 of 1 | 1 of 1 |
| `client-go-commands` | 1 of 1 | 1 of 1 |
| `cloudnative-pg-change` | 1 of 1 | 1 of 1 |
| `client-go-plain` | 1 of 1 | 1 of 1 |
| `cloudnative-pg-code` | 1 of 1 | 1 of 1 |
| `cloudnative-pg-commands` | 1 of 1 | 1 of 1 |
| `cloudnative-pg-data` | 1 of 1 | 1 of 1 |
| `cloudnative-pg-page` | 1 of 1 | 1 of 1 |
| `coroot-change` | 1 of 1 | 1 of 1 |
| `cloudnative-pg-plain` | 1 of 1 | 1 of 1 |
| `coroot-code` | 1 of 1 | 1 of 1 |
| `coroot-commands` | 1 of 1 | 1 of 1 |
| `coroot-data` | 1 of 1 | 1 of 1 |
| `coroot-page` | 1 of 1 | 1 of 1 |
| `coroot-plain` | 1 of 1 | 1 of 1 |
| `cortex-change` | 1 of 1 | 1 of 1 |
| `cortex-code` | 0 of 1 | 1 of 1 |
| `cortex-data` | 1 of 1 | 1 of 1 |
| `cortex-commands` | 1 of 1 | 1 of 1 |
| `cortex-page` | 1 of 1 | 1 of 1 |
| `cortex-plain` | 1 of 1 | 1 of 1 |
| `dasel-change` | 1 of 1 | 1 of 1 |
| `dasel-code` | 1 of 1 | 1 of 1 |
| `dasel-data` | 1 of 1 | 1 of 1 |
| `dasel-commands` | 1 of 1 | 1 of 1 |
| `dasel-page` | 1 of 1 | 1 of 1 |
| `dasel-plain` | 1 of 1 | 1 of 1 |
| `dtm-change` | 1 of 1 | 1 of 1 |
| `dtm-code` | 1 of 1 | 1 of 1 |
| `dtm-commands` | 1 of 1 | 1 of 1 |
| `dtm-data` | 1 of 1 | 1 of 1 |
| `dtm-page` | 1 of 1 | 1 of 1 |
| `go-admin-change` | 1 of 1 | 1 of 1 |
| `dtm-plain` | 1 of 1 | 1 of 1 |
| `go-admin-code` | 1 of 1 | 1 of 1 |
| `go-admin-data` | 1 of 1 | 1 of 1 |
| `go-admin-commands` | 1 of 1 | 1 of 1 |
| `go-admin-page` | 1 of 1 | 1 of 1 |
| `go-cloud-change` | 1 of 1 | 1 of 1 |
| `go-admin-plain` | 1 of 1 | 1 of 1 |
| `go-cloud-code` | 1 of 1 | 1 of 1 |
| `go-cloud-data` | 1 of 1 | 1 of 1 |
| `go-cloud-commands` | 1 of 1 | 1 of 1 |
| `go-cloud-page` | 1 of 1 | 0 of 1 |
| `go-cloud-plain` | 1 of 1 | 1 of 1 |
| `gorse-change` | 1 of 1 | 1 of 1 |
| `gorse-code` | 1 of 1 | 1 of 1 |
| `gorse-data` | 1 of 1 | 1 of 1 |
| `gorse-commands` | 1 of 1 | 1 of 1 |
| `gorse-page` | 1 of 1 | 1 of 1 |
| `gorse-plain` | 1 of 1 | 1 of 1 |
| `grok2api-change` | 1 of 1 | 1 of 1 |
| `grok2api-code` | 1 of 1 | 1 of 1 |
| `grok2api-data` | 1 of 1 | 1 of 1 |
| `grok2api-page` | 1 of 1 | 1 of 1 |
| `grok2api-commands` | 1 of 1 | 1 of 1 |
| `grok2api-plain` | 1 of 1 | 1 of 1 |
| `k8sgpt-change` | 1 of 1 | 1 of 1 |
| `k8sgpt-code` | 1 of 1 | 1 of 1 |
| `k8sgpt-commands` | 1 of 1 | 1 of 1 |
| `k8sgpt-data` | 1 of 1 | 1 of 1 |
| `k8sgpt-page` | 1 of 1 | 1 of 1 |
| `k8sgpt-plain` | 1 of 1 | 1 of 1 |
| `kitex-change` | 1 of 1 | 1 of 1 |
| `kitex-code` | 1 of 1 | 1 of 1 |
| `kitex-data` | 1 of 1 | 1 of 1 |
| `kitex-commands` | 1 of 1 | 1 of 1 |
| `kitex-page` | 1 of 1 | 1 of 1 |
| `kitex-plain` | 1 of 1 | 1 of 1 |
| `komari-change` | 1 of 1 | 1 of 1 |
| `komari-code` | 1 of 1 | 1 of 1 |
| `komari-commands` | 1 of 1 | 1 of 1 |
| `komari-data` | 1 of 1 | 1 of 1 |
| `komari-page` | 1 of 1 | 1 of 1 |
| `komari-plain` | 1 of 1 | 1 of 1 |
| `kubevela-change` | 1 of 1 | 1 of 1 |
| `kubevela-code` | 1 of 1 | 1 of 1 |
| `kubevela-data` | 1 of 1 | 1 of 1 |
| `kubevela-page` | 1 of 1 | 1 of 1 |
| `kubevela-commands` | 1 of 1 | 1 of 1 |
| `langchaingo-change` | 1 of 1 | 1 of 1 |
| `langchaingo-code` | 1 of 1 | 1 of 1 |
| `kubevela-plain` | 1 of 1 | 1 of 1 |
| `langchaingo-data` | 1 of 1 | 1 of 1 |
| `langchaingo-commands` | 1 of 1 | 1 of 1 |
| `langchaingo-page` | 1 of 1 | 1 of 1 |
| `langchaingo-plain` | 1 of 1 | 1 of 1 |
| `lego-change` | 1 of 1 | 1 of 1 |
| `lego-code` | 1 of 1 | 1 of 1 |
| `lego-data` | 1 of 1 | 1 of 1 |
| `lego-page` | 1 of 1 | 1 of 1 |
| `lego-commands` | 1 of 1 | 1 of 1 |
| `lego-plain` | 1 of 1 | 1 of 1 |
| `metallb-change` | 1 of 1 | 1 of 1 |
| `metallb-code` | 1 of 1 | 1 of 1 |
| `metallb-data` | 1 of 1 | 1 of 1 |
| `metallb-page` | 1 of 1 | 1 of 1 |
| `metallb-commands` | 1 of 1 | 1 of 1 |
| `reloader-change` | 1 of 1 | 1 of 1 |
| `reloader-code` | 1 of 1 | 1 of 1 |
| `metallb-plain` | 1 of 1 | 1 of 1 |
| `reloader-data` | 1 of 1 | 1 of 1 |
| `reloader-commands` | 1 of 1 | 1 of 1 |
| `reloader-page` | 1 of 1 | 1 of 1 |
| `reloader-plain` | 1 of 1 | 1 of 1 |
| `templ-change` | 1 of 1 | 1 of 1 |
| `templ-code` | 1 of 1 | 1 of 1 |
| `templ-commands` | 1 of 1 | 1 of 1 |
| `templ-data` | 1 of 1 | 1 of 1 |
| `templ-page` | 1 of 1 | 1 of 1 |
| `templ-plain` | 1 of 1 | 1 of 1 |
| `watermill-change` | 1 of 1 | 1 of 1 |
| `watermill-code` | 1 of 1 | 1 of 1 |
| `watermill-data` | 1 of 1 | 1 of 1 |
| `watermill-commands` | 1 of 1 | 1 of 1 |
| `watermill-page` | 1 of 1 | 1 of 1 |
| `watermill-plain` | 1 of 1 | 1 of 1 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
