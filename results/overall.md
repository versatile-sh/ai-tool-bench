# Whole jobs with everything of Setsuzoku on

**The idea.** Give the same job to the same agent twice, at the same time: as Claude Code comes, and with everything of Setsuzoku switched on that a person can switch on and that lost no answers in our tests. A pasted web page goes through html-to-markdown, and not through a form of our own.

**Question.** Setsuzoku 0.3.0 has a smaller start, a map of the code and short forms for pasted texts and for the outputs of commands. When all of them are on, does a job get cheaper, and is the work still right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 138 jobs: six kinds in each of 23 projects |
| **Runs** | 1 per job and side, 276 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when every question of it has the right answer, or every place has the new name, and nothing else in the project changed. |
| **Who judges** | a program compares each answer with one that was computed from the project before, and each changed file with the file before; two AI models that see neither the side nor the tool read what the program cannot decide |
| **What keeps the sides apart** | a new container and an empty home folder for each session; both sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself, and the second price counts it as found |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One hundred and thirty-eight jobs of six kinds, equally many of each, in twenty-three projects in Go, with one agent, one model and one effort. The mix is ours: whoever has more of one kind gets another number. All sessions are short, and the smaller start saves about the same amount in each, so it weighs less in a long session. The map was ready before the clock started. Each kind alone has twenty-three pairs, which is too few for a verdict about its quality. A twenty-fourth project left the test before any session of it, because its files could not be prepared. Nothing here says which part saved how much, and nobody has read whether Claude misses one of the four tools that the smaller start leaves out. In some sessions the check found a change that it does not know, and readers who did not see the side decided whether it is right: setsuzoku 1. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | cost right after another session in dollars | cost right after another session in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | requests | requests, typical change | tool calls | tool calls, typical change | total time in ms | total time in ms, typical change | time in tools in ms | time in tools in ms, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| nothing (the reference) | right: 138 of 138 (100.0%, interval 97.3% to 100.0%) | 13.8674 | the reference | 6.6623 | the reference | 821,963 | the reference | 404 | the reference | 220 | the reference | 933,765 | the reference | 13,761 | the reference | 3,147,641 | the reference | 5,029,345 | the reference | 77,549 | the reference | 19,314 | the reference |
| setsuzoku | right: 137 of 138 (99.3%, interval 96.0% to 99.9%) | 8.0699 | -42.1% (-43.4% to -41.0%) | 3.6958 | -46.3% (-48.3% to -44.3%) | 747,088 | -5.3% (-9.5% to -0.9%) | 375 | -6.7% (-8.2% to -4.5%) | 191 | -9.9% (-12.5% to -4.0%) | 854,364 | -4.8% (-9.3% to -0.2%) | 33,173 | +40.9% (+30.3% to +59.3%) | 1,785,628 | -43.4% (-44.6% to -42.3%) | 2,588,480 | -36.5% (-38.3% to -31.8%) | 67,008 | -10.0% (-15.3% to -4.9%) | 16,107 | -4.2% (-17.0% to +13.4%) |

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

**Thesis.** A job costs less when everything of Setsuzoku is on.

**Verdict: cheaper job in most examples, and quality held on these jobs.**

**Quality first**

- right: 137 of 138 (99.3%, interval 96.0% to 99.9%), against 138 of 138 (100.0%, interval 97.3% to 100.0%); difference -0.7 points, 95% interval -4.0 to +2.0: held on these jobs; the largest loss in one project: shiori, 6 of 6 right with nothing and 5 of 6 with setsuzoku

**Evidence for the thesis**

- quality, right: held on these jobs
- cost in dollars: typically -42.1%; 95% interval: -43.4% to -41.0%
- better in 23 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 23 items at least this unevenly with probability < 0.0001
- cost right after another session in dollars: -46.3% (-48.3% to -44.3%), cheaper job
- requests: -6.7% (-8.2% to -4.5%), fewer requests

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -5.3% (-9.5% to -0.9%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 23 of 23 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -41.0%).

**What this test could have seen on cost in dollars:** a real change of -4.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| setsuzoku vs nothing | right | 138 of 138 (100.0%, interval 97.3% to 100.0%) | 137 of 138 (99.3%, interval 96.0% to 99.9%) | -0.7 points, 95% interval -4.0 to +2.0 | 0 / 1 / 137 | 1.0000 | **held on these jobs** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| setsuzoku vs nothing | cost | 0.1005 | 0.0589 | **-41.4%** | -43.5% to -39.2% | 0 | less per right result |
| setsuzoku vs nothing | time | 6,766 | 6,236 | **-7.8%** | -12.7% to -2.7% | 0 | less per right result |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, setsuzoku vs nothing: only setsuzoku: none; only nothing: 1 (shiori-page).

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| setsuzoku vs nothing | +0.7% | -42.3% | -5.6% | **-15.9%** | -17.1% to -14.5% | 23 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| setsuzoku vs nothing | cost in dollars | 13.8674 | 8.0699 | -41.8% | -42.0% | -42.1% | -43.4% to -41.0% | 23 / 0 / 0 | < 0.0001 | 0 | cheaper job |
| setsuzoku vs nothing | cost right after another session in dollars | 6.6623 | 3.6958 | -44.5% | -44.9% | -46.3% | -48.3% to -44.3% | 23 / 0 / 0 | < 0.0001 | 0 | cheaper job |
| setsuzoku vs nothing | time waiting for the model in ms | 821,963 | 747,088 | -9.1% | -6.5% | -5.3% | -9.5% to -0.9% | 16 / 7 / 0 | 0.0931 | 0 | not proven |
| setsuzoku vs nothing | requests | 404 | 375 | -7.2% | -6.5% | -6.7% | -8.2% to -4.5% | 20 / 1 / 2 | < 0.0001 | 0 | fewer requests |
| setsuzoku vs nothing | tool calls | 220 | 191 | -13.2% | -10.5% | -9.9% | -12.5% to -4.0% | 20 / 1 / 2 | < 0.0001 | 0 | not asked |
| setsuzoku vs nothing | total time in ms | 933,765 | 854,364 | -8.5% | -4.0% | -4.8% | -9.3% to -0.2% | 16 / 6 / 1 | 0.0525 | 0 | not asked |
| setsuzoku vs nothing | time in tools in ms | 13,761 | 33,173 | +141.1% | +37.3% | +40.9% | +30.3% to +59.3% | 0 / 23 / 0 | < 0.0001 | 0 | not asked |
| setsuzoku vs nothing | fresh input tokens | 3,147,641 | 1,785,628 | -43.3% | -43.1% | -43.4% | -44.6% to -42.3% | 23 / 0 / 0 | < 0.0001 | 0 | not asked |
| setsuzoku vs nothing | cached input tokens | 5,029,345 | 2,588,480 | -48.5% | -37.5% | -36.5% | -38.3% to -31.8% | 23 / 0 / 0 | < 0.0001 | 0 | not asked |
| setsuzoku vs nothing | output tokens | 77,549 | 67,008 | -13.6% | -8.6% | -10.0% | -15.3% to -4.9% | 16 / 6 / 1 | 0.0525 | 0 | not asked |
| setsuzoku vs nothing | thinking tokens | 19,314 | 16,107 | -16.6% | -4.0% | -4.2% | -17.0% to +13.4% | 14 / 9 / 0 | 0.4049 | 0 | not asked |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: setsuzoku vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| change | cost in dollars | 23 | 23 | 1.9579 | 1.2327 | -37.0% | -37.1% | -38.4% to -35.7% | cheaper job | not measured |
| change | cost right after another session in dollars | 23 | 23 | 0.7571 | 0.5037 | -33.5% | -33.7% | -37.1% to -30.2% | cheaper job | not measured |
| change | time waiting for the model in ms | 23 | 23 | 122,067 | 135,871 | +11.3% | +11.7% | +4.2% to +19.5% | not proven | not measured |
| change | requests | 23 | 23 | 69 | 70 | +1.4% | +1.2% | -0.3% to +2.5% | not proven | not measured |
| change | tool calls | 23 | 23 | 46 | 47 | +2.2% | +1.8% | -0.4% to +3.5% | not asked | not measured |
| change | total time in ms | 23 | 23 | 144,723 | 157,023 | +8.5% | +8.6% | +0.4% to +15.7% | not asked | not measured |
| change | time in tools in ms | 23 | 23 | 6,089 | 9,100 | +49.4% | +8.6% | -16.4% to +50.0% | not asked | not measured |
| change | fresh input tokens | 23 | 23 | 439,924 | 263,975 | -40.0% | -40.0% | -41.3% to -38.8% | not asked | not measured |
| change | cached input tokens | 23 | 23 | 814,889 | 479,857 | -41.1% | -41.3% | -42.9% to -28.3% | not asked | not measured |
| change | output tokens | 23 | 23 | 11,704 | 12,913 | +10.3% | +11.0% | +1.1% to +22.2% | not asked | not measured |
| change | thinking tokens | 23 | 23 | 1,381 | 2,394 | +73.4% | +114.3% | +43.1% to +262.5% | not asked | not measured |
| code | cost in dollars | 23 | 23 | 2.1246 | 1.0818 | -49.1% | -48.9% | -51.8% to -45.5% | cheaper job | not measured |
| code | cost right after another session in dollars | 23 | 23 | 0.9238 | 0.3528 | -61.8% | -61.2% | -66.2% to -53.9% | cheaper job | not measured |
| code | time waiting for the model in ms | 23 | 23 | 153,618 | 102,466 | -33.3% | -33.3% | -41.8% to -24.3% | faster | not measured |
| code | requests | 23 | 23 | 77 | 50 | -35.1% | -35.4% | -40.1% to -29.1% | fewer requests | not measured |
| code | tool calls | 23 | 23 | 54 | 27 | -50.0% | -51.0% | -56.3% to -42.2% | not asked | not measured |
| code | total time in ms | 23 | 23 | 180,136 | 134,966 | -25.1% | -23.9% | -33.0% to -13.9% | not asked | not measured |
| code | time in tools in ms | 23 | 23 | 2,195 | 18,686 | +751.3% | +724.3% | +523.1% to +907.8% | not asked | not measured |
| code | fresh input tokens | 23 | 23 | 476,055 | 243,245 | -48.9% | -48.7% | -51.4% to -45.5% | not asked | not measured |
| code | cached input tokens | 23 | 23 | 990,079 | 270,930 | -72.6% | -72.7% | -76.0% to -67.2% | not asked | not measured |
| code | output tokens | 23 | 23 | 12,166 | 8,190 | -32.7% | -32.3% | -41.2% to -21.9% | not asked | not measured |
| code | thinking tokens | 23 | 23 | 2,719 | 2,476 | -8.9% | +2.7% | -21.9% to +37.7% | not asked | not measured |
| data | cost in dollars | 23 | 23 | 2.6276 | 1.6261 | -38.1% | -39.4% | -41.9% to -35.7% | cheaper job | not measured |
| data | cost right after another session in dollars | 23 | 23 | 1.4268 | 0.8971 | -37.1% | -41.1% | -45.4% to -35.4% | cheaper job | not measured |
| data | time waiting for the model in ms | 23 | 23 | 54,919 | 55,583 | +1.2% | +2.6% | -8.9% to +13.1% | not proven | not measured |
| data | requests | 23 | 23 | 23 | 23 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| data | tool calls | 23 | 23 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 23 jobs have any) | not measured |
| data | total time in ms | 23 | 23 | 65,504 | 65,423 | -0.1% | +0.9% | -8.6% to +9.7% | not asked | not measured |
| data | time in tools in ms | 23 | 23 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 23 jobs have any) | not measured |
| data | fresh input tokens | 23 | 23 | 641,693 | 392,519 | -38.8% | -40.3% | -42.7% to -36.5% | not asked | not measured |
| data | cached input tokens | 23 | 23 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 23 jobs have any) | not measured |
| data | output tokens | 23 | 23 | 6,095 | 5,615 | -7.9% | -5.2% | -21.3% to +8.0% | not asked | not measured |
| data | thinking tokens | 23 | 23 | 3,619 | 3,074 | -15.1% | -6.6% | -39.7% to +42.2% | not asked | not measured |
| commands | cost in dollars | 23 | 23 | 2.7346 | 1.6992 | -37.9% | -37.8% | -40.9% to -34.8% | cheaper job | not measured |
| commands | cost right after another session in dollars | 23 | 23 | 1.5336 | 0.97 | -36.8% | -36.6% | -42.1% to -31.0% | cheaper job | not measured |
| commands | time waiting for the model in ms | 23 | 23 | 374,834 | 332,495 | -11.3% | -11.2% | -18.7% to -4.0% | faster | not measured |
| commands | requests | 23 | 23 | 166 | 162 | -2.4% | -2.6% | -6.4% to +0.3% | not proven | not measured |
| commands | tool calls | 23 | 23 | 97 | 93 | -4.1% | -4.6% | -11.2% to +0.2% | not asked | not measured |
| commands | total time in ms | 23 | 23 | 395,521 | 349,508 | -11.6% | -11.4% | -18.6% to -4.7% | not asked | not measured |
| commands | time in tools in ms | 23 | 23 | 4,667 | 4,092 | -12.3% | -9.6% | -24.6% to +4.3% | not asked | not measured |
| commands | fresh input tokens | 23 | 23 | 517,245 | 306,551 | -40.7% | -40.7% | -43.2% to -38.3% | not asked | not measured |
| commands | cached input tokens | 23 | 23 | 2,822,516 | 1,592,266 | -43.6% | -43.7% | -46.6% to -40.9% | not asked | not measured |
| commands | output tokens | 23 | 23 | 38,403 | 31,439 | -18.1% | -17.8% | -26.4% to -9.2% | not asked | not measured |
| commands | thinking tokens | 23 | 23 | 10,035 | 7,168 | -28.6% | -25.7% | -42.0% to -6.6% | not asked | not measured |
| page | cost in dollars | 23 | 23 | 2.6908 | 1.4187 | -47.3% | -47.0% | -53.2% to -41.8% | cheaper job | not measured |
| page | cost right after another session in dollars | 23 | 23 | 1.49 | 0.6897 | -53.7% | -54.8% | -63.3% to -45.8% | cheaper job | not measured |
| page | time waiting for the model in ms | 23 | 23 | 53,244 | 57,525 | +8.0% | +6.0% | -3.9% to +19.0% | not proven | not measured |
| page | requests | 23 | 23 | 23 | 24 | +4.3% | +2.9% | -0.6% to +6.0% | not proven | not measured |
| page | tool calls | 23 | 23 | 0 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 23 jobs have any) | not measured |
| page | total time in ms | 23 | 23 | 63,707 | 68,491 | +7.5% | +5.8% | -3.1% to +17.9% | not asked | not measured |
| page | time in tools in ms | 23 | 23 | 0 | 62 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 23 jobs have any) | not measured |
| page | fresh input tokens | 23 | 23 | 660,132 | 341,959 | -48.2% | -47.9% | -54.1% to -42.7% | not asked | not measured |
| page | cached input tokens | 23 | 23 | 0 | 16,618 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 23 jobs have any) | not measured |
| page | output tokens | 23 | 23 | 5,039 | 4,933 | -2.1% | -4.3% | -17.1% to +11.9% | not asked | not measured |
| page | thinking tokens | 23 | 23 | 1,528 | 989 | -35.3% | -49.1% | -73.5% to -10.7% | not asked | not measured |
| plain | cost in dollars | 23 | 23 | 1.7318 | 1.0114 | -41.6% | -41.6% | -42.6% to -40.9% | cheaper job | not measured |
| plain | cost right after another session in dollars | 23 | 23 | 0.531 | 0.2824 | -46.8% | -46.7% | -49.3% to -44.5% | cheaper job | not measured |
| plain | time waiting for the model in ms | 23 | 23 | 63,281 | 63,148 | -0.2% | -0.4% | -6.9% to +6.5% | not proven | not measured |
| plain | requests | 23 | 23 | 46 | 46 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| plain | tool calls | 23 | 23 | 23 | 23 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| plain | total time in ms | 23 | 23 | 84,174 | 78,953 | -6.2% | -5.0% | -12.5% to +2.4% | not asked | not measured |
| plain | time in tools in ms | 23 | 23 | 810 | 1,233 | +52.2% | +50.4% | +18.9% to +86.8% | not asked | not measured |
| plain | fresh input tokens | 23 | 23 | 412,592 | 237,379 | -42.5% | -42.5% | -43.4% to -41.7% | not asked | not measured |
| plain | cached input tokens | 23 | 23 | 401,861 | 228,809 | -43.1% | -43.1% | -43.1% to -43.0% | not asked | not measured |
| plain | output tokens | 23 | 23 | 4,142 | 3,918 | -5.4% | -5.4% | -10.7% to +0.9% | not asked | not measured |
| plain | thinking tokens | 23 | 23 | 32 | 6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 23 jobs have any) | not measured |

## Every item: cost in dollars

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 0.0791855 | 0.0499733 |
| `bubbletea-code` | 0.0959002 | 0.055765 |
| `bubbletea-data` | 0.083058 | 0.045528 |
| `bubbletea-commands` | 0.1113 | 0.0756968 |
| `bubbletea-page` | 0.08434 | 0.04928 |
| `bubbletea-plain` | 0.0740466 | 0.0432282 |
| `casbin-change` | 0.0808588 | 0.0510474 |
| `casbin-code` | 0.0822151 | 0.0449078 |
| `casbin-data` | 0.214042 | 0.175664 |
| `casbin-commands` | 0.118644 | 0.0797908 |
| `casbin-page` | 0.107018 | 0.050576 |
| `casbin-plain` | 0.0744619 | 0.0438135 |
| `chezmoi-change` | 0.0820534 | 0.0519357 |
| `chezmoi-code` | 0.09442 | 0.0441889 |
| `chezmoi-data` | 0.092632 | 0.054302 |
| `chezmoi-commands` | 0.111777 | 0.0733319 |
| `chezmoi-page` | 0.098126 | 0.049212 |
| `chezmoi-plain` | 0.0770985 | 0.0437201 |
| `colima-change` | 0.0820151 | 0.0547608 |
| `colima-code` | 0.099009 | 0.0456564 |
| `colima-data` | 0.081002 | 0.049896 |
| `colima-commands` | 0.113382 | 0.0664556 |
| `colima-page` | 0.12672 | 0.083282 |
| `colima-plain` | 0.0741433 | 0.0442509 |
| `dex-change` | 0.0828217 | 0.0513599 |
| `dex-code` | 0.0894154 | 0.0472953 |
| `dex-commands` | 0.108846 | 0.0670903 |
| `dex-data` | 0.08069 | 0.045362 |
| `dex-page` | 0.081212 | 0.04388 |
| `dex-plain` | 0.0742705 | 0.0430281 |
| `ent-change` | 0.0862462 | 0.053767 |
| `ent-code` | 0.10901 | 0.045018 |
| `ent-data` | 0.137418 | 0.097826 |
| `ent-commands` | 0.112103 | 0.0711519 |
| `ent-page` | 0.142464 | 0.072616 |
| `gh-dash-change` | 0.0861301 | 0.0536732 |
| `gh-dash-code` | 0.0898014 | 0.0452053 |
| `ent-plain` | 0.0747236 | 0.0467992 |
| `gh-dash-data` | 0.129444 | 0.072574 |
| `gh-dash-commands` | 0.118866 | 0.0786508 |
| `gh-dash-page` | 0.151824 | 0.121518 |
| `gh-dash-plain` | 0.0835091 | 0.0433267 |
| `github-mcp-server-change` | 0.0875501 | 0.0547079 |
| `github-mcp-server-code` | 0.111402 | 0.0452584 |
| `github-mcp-server-commands` | 0.120899 | 0.0690807 |
| `github-mcp-server-data` | 0.130236 | 0.074162 |
| `github-mcp-server-page` | 0.082424 | 0.04393 |
| `github-mcp-server-plain` | 0.0746992 | 0.0439248 |
| `go-zero-change` | 0.0820371 | 0.0489267 |
| `go-zero-code` | 0.0826626 | 0.0446839 |
| `go-zero-commands` | 0.125771 | 0.0724748 |
| `go-zero-data` | 0.089126 | 0.051594 |
| `go-zero-page` | 0.08675 | 0.050074 |
| `go-zero-plain` | 0.0740623 | 0.0448139 |
| `gofr-change` | 0.0850233 | 0.0529635 |
| `gofr-code` | 0.0979187 | 0.044957 |
| `gofr-data` | 0.077508 | 0.044188 |
| `gofr-page` | 0.08672 | 0.04968 |
| `gofr-commands` | 0.108014 | 0.0849732 |
| `gofr-plain` | 0.0748012 | 0.0439528 |
| `kind-code` | 0.106428 | 0.0458404 |
| `kind-change` | 0.0852648 | 0.0553756 |
| `kind-data` | 0.101524 | 0.068688 |
| `kind-commands` | 0.119934 | 0.0667665 |
| `kind-plain` | 0.0757573 | 0.0452609 |
| `kind-page` | 0.081116 | 0.042302 |
| `kratos-code` | 0.111702 | 0.0456876 |
| `kratos-change` | 0.0856157 | 0.0531516 |
| `kratos-data` | 0.152356 | 0.090688 |
| `kratos-page` | 0.101572 | 0.040788 |
| `kratos-commands` | 0.107666 | 0.0766011 |
| `kratos-plain` | 0.0744083 | 0.0433319 |
| `livekit-change` | 0.0889928 | 0.0577663 |
| `livekit-code` | 0.0961684 | 0.0675743 |
| `livekit-commands` | 0.128038 | 0.0684545 |
| `livekit-data` | 0.135292 | 0.0747 |
| `livekit-page` | 0.083286 | 0.044514 |
| `livekit-plain` | 0.0768731 | 0.0447307 |
| `mediamtx-change` | 0.0900135 | 0.0579722 |
| `mediamtx-code` | 0.088671 | 0.0449595 |
| `mediamtx-data` | 0.083474 | 0.04759 |
| `mediamtx-commands` | 0.105774 | 0.073874 |
| `mediamtx-page` | 0.11652 | 0.0766178 |
| `mediamtx-plain` | 0.0753269 | 0.0431745 |
| `neko-code` | 0.0823022 | 0.0445262 |
| `neko-change` | 0.0830973 | 0.0481092 |
| `neko-data` | 0.13845 | 0.078786 |
| `neko-commands` | 0.138056 | 0.0958702 |
| `neko-page` | 0.088526 | 0.05725 |
| `neko-plain` | 0.0750628 | 0.0437784 |
| `nsq-change` | 0.0811786 | 0.0504494 |
| `nsq-code` | 0.0793317 | 0.0450065 |
| `nsq-commands` | 0.12025 | 0.0678173 |
| `nsq-data` | 0.084906 | 0.050282 |
| `nsq-page` | 0.197304 | 0.049398 |
| `nsq-plain` | 0.0744893 | 0.0449549 |
| `ntfy-change` | 0.0863796 | 0.0608399 |
| `ntfy-code` | 0.0865175 | 0.0458579 |
| `ntfy-commands` | 0.127953 | 0.0599953 |
| `ntfy-data` | 0.143794 | 0.098762 |
| `ntfy-page` | 0.146534 | 0.081926 |
| `ntfy-plain` | 0.0764794 | 0.043423 |
| `oauth2-proxy-change` | 0.0813931 | 0.0498166 |
| `oauth2-proxy-code` | 0.086424 | 0.0441116 |
| `oauth2-proxy-commands` | 0.153056 | 0.0873568 |
| `oauth2-proxy-data` | 0.142408 | 0.069328 |
| `oauth2-proxy-page` | 0.177512 | 0.078142 |
| `oauth2-proxy-plain` | 0.0740659 | 0.0438135 |
| `picoclaw-change` | 0.0933977 | 0.0525734 |
| `picoclaw-code` | 0.0884304 | 0.0453445 |
| `picoclaw-commands` | 0.105924 | 0.0645638 |
| `picoclaw-data` | 0.11745 | 0.071264 |
| `picoclaw-page` | 0.094418 | 0.05051 |
| `picoclaw-plain` | 0.0743414 | 0.043477 |
| `plandex-change` | 0.0908021 | 0.0536935 |
| `plandex-commands` | 0.118468 | 0.0751469 |
| `plandex-code` | 0.0800288 | 0.0479033 |
| `plandex-data` | 0.137584 | 0.095456 |
| `plandex-page` | 0.095 | 0.065284 |
| `plandex-plain` | 0.0744646 | 0.0432342 |
| `posting-change` | 0.0838121 | 0.0569547 |
| `posting-code` | 0.087041 | 0.044898 |
| `posting-commands` | 0.140056 | 0.0784449 |
| `posting-data` | 0.10001 | 0.064216 |
| `posting-page` | 0.104394 | 0.04328 |
| `posting-plain` | 0.0741741 | 0.0433957 |
| `shiori-change` | 0.0824766 | 0.0535927 |
| `shiori-code` | 0.0977342 | 0.0448252 |
| `shiori-data` | 0.077112 | 0.045824 |
| `shiori-commands` | 0.114696 | 0.0761724 |
| `shiori-page` | 0.158214 | 0.108244 |
| `shiori-plain` | 0.0743643 | 0.0434759 |
| `witr-change` | 0.0916037 | 0.0593252 |
| `witr-code` | 0.0820467 | 0.052302 |
| `witr-data` | 0.098114 | 0.059454 |
| `witr-commands` | 0.105125 | 0.0694121 |
| `witr-page` | 0.198832 | 0.066428 |
| `witr-plain` | 0.0761665 | 0.0444841 |

## Every item: cost right after another session in dollars

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 0.0269762 | 0.018278 |
| `bubbletea-code` | 0.0436909 | 0.0240697 |
| `bubbletea-data` | 0.0308487 | 0.0138327 |
| `bubbletea-commands` | 0.0590832 | 0.0439937 |
| `bubbletea-page` | 0.0321307 | 0.0175847 |
| `bubbletea-plain` | 0.0218373 | 0.0115329 |
| `casbin-change` | 0.0286495 | 0.0193521 |
| `casbin-code` | 0.0300058 | 0.0132125 |
| `casbin-data` | 0.161833 | 0.143969 |
| `casbin-commands` | 0.0664271 | 0.0480877 |
| `casbin-page` | 0.0548087 | 0.0188807 |
| `casbin-plain` | 0.0222526 | 0.0121182 |
| `chezmoi-change` | 0.0298441 | 0.0202404 |
| `chezmoi-code` | 0.0422107 | 0.0124936 |
| `chezmoi-data` | 0.0404227 | 0.0226067 |
| `chezmoi-commands` | 0.0595595 | 0.0416288 |
| `chezmoi-page` | 0.0459167 | 0.0175167 |
| `chezmoi-plain` | 0.0248892 | 0.0120248 |
| `colima-change` | 0.0298058 | 0.0230655 |
| `colima-code` | 0.0467997 | 0.0139611 |
| `colima-data` | 0.0287927 | 0.0182007 |
| `colima-commands` | 0.0611649 | 0.0347525 |
| `colima-page` | 0.0745107 | 0.0515867 |
| `colima-plain` | 0.021934 | 0.0125556 |
| `dex-change` | 0.0306124 | 0.0196646 |
| `dex-code` | 0.0372061 | 0.0156 |
| `dex-commands` | 0.0566286 | 0.0353872 |
| `dex-data` | 0.0284807 | 0.0136667 |
| `dex-page` | 0.0290027 | 0.0121847 |
| `dex-plain` | 0.0220612 | 0.0113328 |
| `ent-change` | 0.0340369 | 0.0220717 |
| `ent-code` | 0.0568006 | 0.0133227 |
| `ent-data` | 0.0852087 | 0.0661307 |
| `ent-commands` | 0.0598857 | 0.0394488 |
| `ent-page` | 0.0902547 | 0.0409207 |
| `gh-dash-change` | 0.0339208 | 0.0219779 |
| `gh-dash-code` | 0.0375921 | 0.01351 |
| `ent-plain` | 0.0225143 | 0.0151039 |
| `gh-dash-data` | 0.0772347 | 0.0408787 |
| `gh-dash-commands` | 0.0666488 | 0.0469477 |
| `gh-dash-page` | 0.0996147 | 0.0898227 |
| `gh-dash-plain` | 0.0312998 | 0.0116314 |
| `github-mcp-server-change` | 0.0353408 | 0.0230126 |
| `github-mcp-server-code` | 0.0591924 | 0.0135631 |
| `github-mcp-server-commands` | 0.0686823 | 0.0373776 |
| `github-mcp-server-data` | 0.0780267 | 0.0424667 |
| `github-mcp-server-page` | 0.0302147 | 0.0122347 |
| `github-mcp-server-plain` | 0.0224899 | 0.0122295 |
| `go-zero-change` | 0.0298278 | 0.0172314 |
| `go-zero-code` | 0.0304533 | 0.0129886 |
| `go-zero-commands` | 0.0735542 | 0.0407717 |
| `go-zero-data` | 0.0369167 | 0.0198987 |
| `go-zero-page` | 0.0345407 | 0.0183787 |
| `go-zero-plain` | 0.021853 | 0.0131186 |
| `gofr-change` | 0.032814 | 0.0212682 |
| `gofr-code` | 0.0457094 | 0.0132617 |
| `gofr-data` | 0.0252987 | 0.0124927 |
| `gofr-page` | 0.0345107 | 0.0179847 |
| `gofr-commands` | 0.0557973 | 0.0532701 |
| `gofr-plain` | 0.0225919 | 0.0122575 |
| `kind-code` | 0.0542188 | 0.0141451 |
| `kind-change` | 0.0330555 | 0.0236803 |
| `kind-data` | 0.0493147 | 0.0369927 |
| `kind-commands` | 0.0677167 | 0.0350634 |
| `kind-plain` | 0.023548 | 0.0135656 |
| `kind-page` | 0.0289067 | 0.0106067 |
| `kratos-code` | 0.0594926 | 0.0139923 |
| `kratos-change` | 0.0334064 | 0.0214563 |
| `kratos-data` | 0.100147 | 0.0589927 |
| `kratos-page` | 0.0493627 | 0.0090927 |
| `kratos-commands` | 0.0554485 | 0.044898 |
| `kratos-plain` | 0.022199 | 0.0116366 |
| `livekit-change` | 0.0367835 | 0.026071 |
| `livekit-code` | 0.0439591 | 0.035879 |
| `livekit-commands` | 0.075821 | 0.0367514 |
| `livekit-data` | 0.0830827 | 0.0430047 |
| `livekit-page` | 0.0310767 | 0.0128187 |
| `livekit-plain` | 0.0246638 | 0.0130354 |
| `mediamtx-change` | 0.0378042 | 0.0262769 |
| `mediamtx-code` | 0.0364617 | 0.0132642 |
| `mediamtx-data` | 0.0312647 | 0.0158947 |
| `mediamtx-commands` | 0.053557 | 0.0421709 |
| `mediamtx-page` | 0.0643107 | 0.0449225 |
| `mediamtx-plain` | 0.0231176 | 0.0114792 |
| `neko-code` | 0.0300929 | 0.0128309 |
| `neko-change` | 0.030888 | 0.0164139 |
| `neko-data` | 0.0862407 | 0.0470907 |
| `neko-commands` | 0.0858385 | 0.0641671 |
| `neko-page` | 0.0363167 | 0.0255547 |
| `neko-plain` | 0.0228535 | 0.0120831 |
| `nsq-change` | 0.0289693 | 0.0187541 |
| `nsq-code` | 0.0271224 | 0.0133112 |
| `nsq-commands` | 0.0680332 | 0.0361142 |
| `nsq-data` | 0.0326967 | 0.0185867 |
| `nsq-page` | 0.145095 | 0.0177027 |
| `nsq-plain` | 0.02228 | 0.0132596 |
| `ntfy-change` | 0.0341703 | 0.0291446 |
| `ntfy-code` | 0.0343082 | 0.0141626 |
| `ntfy-commands` | 0.0757355 | 0.0282922 |
| `ntfy-data` | 0.0915847 | 0.0670667 |
| `ntfy-page` | 0.0943247 | 0.0502307 |
| `ntfy-plain` | 0.0242701 | 0.0117277 |
| `oauth2-proxy-change` | 0.0291838 | 0.0181213 |
| `oauth2-proxy-code` | 0.0342147 | 0.0124163 |
| `oauth2-proxy-commands` | 0.100839 | 0.0556537 |
| `oauth2-proxy-data` | 0.0901987 | 0.0376327 |
| `oauth2-proxy-page` | 0.125303 | 0.0464467 |
| `oauth2-proxy-plain` | 0.0218566 | 0.0121182 |
| `picoclaw-change` | 0.0411884 | 0.0208781 |
| `picoclaw-code` | 0.0362211 | 0.0136492 |
| `picoclaw-commands` | 0.0537071 | 0.0328607 |
| `picoclaw-data` | 0.0652407 | 0.0395687 |
| `picoclaw-page` | 0.0422087 | 0.0188147 |
| `picoclaw-plain` | 0.0221321 | 0.0117817 |
| `plandex-change` | 0.0385928 | 0.0219982 |
| `plandex-commands` | 0.0662505 | 0.0434438 |
| `plandex-code` | 0.0278195 | 0.016208 |
| `plandex-data` | 0.0853747 | 0.0637607 |
| `plandex-page` | 0.0427907 | 0.0335887 |
| `plandex-plain` | 0.0222553 | 0.0115389 |
| `posting-change` | 0.0316028 | 0.0252594 |
| `posting-code` | 0.0348317 | 0.0132027 |
| `posting-commands` | 0.0878388 | 0.0467418 |
| `posting-data` | 0.0478007 | 0.0325207 |
| `posting-page` | 0.0521847 | 0.0115847 |
| `posting-plain` | 0.0219648 | 0.0117004 |
| `shiori-change` | 0.0302673 | 0.0218974 |
| `shiori-code` | 0.0455249 | 0.0131299 |
| `shiori-data` | 0.0249027 | 0.0141287 |
| `shiori-commands` | 0.0624785 | 0.0444693 |
| `shiori-page` | 0.106005 | 0.0765487 |
| `shiori-plain` | 0.022155 | 0.0117806 |
| `witr-change` | 0.0393944 | 0.0276299 |
| `witr-code` | 0.0298374 | 0.0206067 |
| `witr-data` | 0.0459047 | 0.0277587 |
| `witr-commands` | 0.0529084 | 0.037709 |
| `witr-page` | 0.146623 | 0.0347327 |
| `witr-plain` | 0.0239572 | 0.0127888 |

## Every item: time waiting for the model in ms

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 4,304 | 5,127 |
| `bubbletea-code` | 8,451 | 9,307 |
| `bubbletea-data` | 1,799 | 1,700 |
| `bubbletea-commands` | 14,967 | 14,120 |
| `bubbletea-page` | 1,788 | 2,076 |
| `bubbletea-plain` | 2,327 | 2,868 |
| `casbin-change` | 4,152 | 5,183 |
| `casbin-code` | 4,192 | 3,955 |
| `casbin-data` | 1,911 | 2,226 |
| `casbin-commands` | 17,283 | 16,698 |
| `casbin-page` | 2,316 | 2,216 |
| `casbin-plain` | 2,606 | 2,674 |
| `chezmoi-change` | 4,415 | 5,911 |
| `chezmoi-code` | 7,067 | 3,127 |
| `chezmoi-data` | 1,426 | 2,534 |
| `chezmoi-commands` | 15,285 | 14,719 |
| `chezmoi-page` | 1,494 | 2,011 |
| `chezmoi-plain` | 2,617 | 2,574 |
| `colima-change` | 3,873 | 5,863 |
| `colima-code` | 5,796 | 4,733 |
| `colima-data` | 1,374 | 1,846 |
| `colima-commands` | 15,114 | 12,368 |
| `colima-page` | 2,241 | 2,950 |
| `colima-plain` | 2,656 | 3,672 |
| `dex-change` | 4,123 | 4,896 |
| `dex-code` | 5,005 | 4,035 |
| `dex-commands` | 14,584 | 14,042 |
| `dex-data` | 1,811 | 1,858 |
| `dex-page` | 1,940 | 2,302 |
| `dex-plain` | 2,606 | 3,007 |
| `ent-change` | 6,524 | 6,506 |
| `ent-code` | 7,868 | 4,529 |
| `ent-data` | 3,554 | 4,041 |
| `ent-commands` | 13,262 | 13,825 |
| `ent-page` | 2,991 | 2,506 |
| `gh-dash-change` | 5,813 | 4,793 |
| `gh-dash-code` | 8,931 | 4,556 |
| `ent-plain` | 2,557 | 2,411 |
| `gh-dash-data` | 1,833 | 2,366 |
| `gh-dash-commands` | 16,841 | 19,311 |
| `gh-dash-page` | 2,304 | 2,862 |
| `gh-dash-plain` | 2,763 | 2,809 |
| `github-mcp-server-change` | 7,012 | 6,501 |
| `github-mcp-server-code` | 8,744 | 3,733 |
| `github-mcp-server-commands` | 21,031 | 15,948 |
| `github-mcp-server-data` | 2,528 | 2,829 |
| `github-mcp-server-page` | 2,019 | 1,834 |
| `github-mcp-server-plain` | 2,484 | 2,662 |
| `go-zero-change` | 4,641 | 4,490 |
| `go-zero-code` | 5,444 | 3,916 |
| `go-zero-commands` | 15,122 | 13,544 |
| `go-zero-data` | 2,429 | 2,555 |
| `go-zero-page` | 1,790 | 2,203 |
| `go-zero-plain` | 3,172 | 2,605 |
| `gofr-change` | 5,767 | 6,845 |
| `gofr-code` | 6,922 | 4,446 |
| `gofr-data` | 2,021 | 1,966 |
| `gofr-page` | 2,238 | 2,474 |
| `gofr-commands` | 14,926 | 18,350 |
| `gofr-plain` | 3,099 | 2,811 |
| `kind-code` | 8,456 | 3,895 |
| `kind-change` | 5,518 | 6,948 |
| `kind-data` | 2,096 | 1,693 |
| `kind-commands` | 16,759 | 13,586 |
| `kind-plain` | 2,737 | 2,808 |
| `kind-page` | 2,466 | 1,660 |
| `kratos-code` | 8,253 | 3,260 |
| `kratos-change` | 5,520 | 6,836 |
| `kratos-data` | 3,263 | 2,045 |
| `kratos-page` | 1,912 | 2,144 |
| `kratos-commands` | 13,991 | 14,873 |
| `kratos-plain` | 3,080 | 3,347 |
| `livekit-change` | 6,067 | 6,635 |
| `livekit-code` | 10,711 | 8,161 |
| `livekit-commands` | 16,490 | 11,095 |
| `livekit-data` | 4,062 | 2,247 |
| `livekit-page` | 1,592 | 1,752 |
| `livekit-plain` | 2,458 | 2,924 |
| `mediamtx-change` | 6,697 | 6,041 |
| `mediamtx-code` | 5,544 | 3,847 |
| `mediamtx-data` | 2,580 | 2,409 |
| `mediamtx-commands` | 13,721 | 14,372 |
| `mediamtx-page` | 2,743 | 6,100 |
| `mediamtx-plain` | 2,402 | 2,592 |
| `neko-code` | 4,569 | 3,740 |
| `neko-change` | 4,177 | 4,357 |
| `neko-data` | 2,489 | 1,897 |
| `neko-commands` | 18,984 | 17,957 |
| `neko-page` | 2,837 | 2,498 |
| `neko-plain` | 3,237 | 2,539 |
| `nsq-change` | 3,778 | 4,685 |
| `nsq-code` | 4,924 | 3,624 |
| `nsq-commands` | 17,432 | 12,284 |
| `nsq-data` | 2,403 | 2,873 |
| `nsq-page` | 2,662 | 1,985 |
| `nsq-plain` | 3,385 | 3,202 |
| `ntfy-change` | 5,696 | 7,198 |
| `ntfy-code` | 6,332 | 4,809 |
| `ntfy-commands` | 16,296 | 9,997 |
| `ntfy-data` | 2,786 | 2,680 |
| `ntfy-page` | 2,291 | 2,851 |
| `ntfy-plain` | 3,192 | 2,331 |
| `oauth2-proxy-change` | 4,783 | 4,580 |
| `oauth2-proxy-code` | 6,447 | 3,104 |
| `oauth2-proxy-commands` | 24,629 | 15,124 |
| `oauth2-proxy-data` | 2,304 | 2,179 |
| `oauth2-proxy-page` | 2,461 | 1,980 |
| `oauth2-proxy-plain` | 2,519 | 2,402 |
| `picoclaw-change` | 6,408 | 6,774 |
| `picoclaw-code` | 5,434 | 4,320 |
| `picoclaw-commands` | 12,393 | 11,129 |
| `picoclaw-data` | 3,536 | 3,619 |
| `picoclaw-page` | 2,573 | 2,088 |
| `picoclaw-plain` | 2,787 | 2,278 |
| `plandex-change` | 6,386 | 5,751 |
| `plandex-commands` | 18,262 | 14,447 |
| `plandex-code` | 5,768 | 4,804 |
| `plandex-data` | 2,330 | 2,542 |
| `plandex-page` | 1,829 | 2,144 |
| `plandex-plain` | 2,942 | 3,307 |
| `posting-change` | 5,487 | 7,487 |
| `posting-code` | 4,951 | 3,123 |
| `posting-commands` | 19,250 | 16,416 |
| `posting-data` | 2,729 | 3,212 |
| `posting-page` | 1,960 | 2,253 |
| `posting-plain` | 2,913 | 2,473 |
| `shiori-change` | 4,684 | 5,646 |
| `shiori-code` | 8,380 | 3,630 |
| `shiori-data` | 1,561 | 1,913 |
| `shiori-commands` | 13,500 | 12,696 |
| `shiori-page` | 2,545 | 2,721 |
| `shiori-plain` | 2,339 | 2,318 |
| `witr-change` | 6,242 | 6,818 |
| `witr-code` | 5,429 | 5,812 |
| `witr-data` | 2,094 | 2,353 |
| `witr-commands` | 14,712 | 15,594 |
| `witr-page` | 4,252 | 3,915 |
| `witr-plain` | 2,403 | 2,534 |

## Every item: requests

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 3 | 3 |
| `bubbletea-code` | 4 | 4 |
| `bubbletea-data` | 1 | 1 |
| `bubbletea-commands` | 7 | 7 |
| `bubbletea-page` | 1 | 1 |
| `bubbletea-plain` | 2 | 2 |
| `casbin-change` | 3 | 3 |
| `casbin-code` | 3 | 2 |
| `casbin-data` | 1 | 1 |
| `casbin-commands` | 7 | 7 |
| `casbin-page` | 1 | 1 |
| `casbin-plain` | 2 | 2 |
| `chezmoi-change` | 3 | 3 |
| `chezmoi-code` | 4 | 2 |
| `chezmoi-data` | 1 | 1 |
| `chezmoi-commands` | 7 | 7 |
| `chezmoi-page` | 1 | 1 |
| `chezmoi-plain` | 2 | 2 |
| `colima-change` | 3 | 3 |
| `colima-code` | 3 | 2 |
| `colima-data` | 1 | 1 |
| `colima-commands` | 7 | 7 |
| `colima-page` | 1 | 1 |
| `colima-plain` | 2 | 2 |
| `dex-change` | 3 | 3 |
| `dex-code` | 3 | 2 |
| `dex-commands` | 7 | 7 |
| `dex-data` | 1 | 1 |
| `dex-page` | 1 | 1 |
| `dex-plain` | 2 | 2 |
| `ent-change` | 3 | 3 |
| `ent-code` | 3 | 2 |
| `ent-data` | 1 | 1 |
| `ent-commands` | 7 | 7 |
| `ent-page` | 1 | 1 |
| `gh-dash-change` | 3 | 3 |
| `gh-dash-code` | 4 | 2 |
| `ent-plain` | 2 | 2 |
| `gh-dash-data` | 1 | 1 |
| `gh-dash-commands` | 7 | 7 |
| `gh-dash-page` | 1 | 1 |
| `gh-dash-plain` | 2 | 2 |
| `github-mcp-server-change` | 3 | 3 |
| `github-mcp-server-code` | 4 | 2 |
| `github-mcp-server-commands` | 8 | 7 |
| `github-mcp-server-data` | 1 | 1 |
| `github-mcp-server-page` | 1 | 1 |
| `github-mcp-server-plain` | 2 | 2 |
| `go-zero-change` | 3 | 3 |
| `go-zero-code` | 3 | 2 |
| `go-zero-commands` | 7 | 7 |
| `go-zero-data` | 1 | 1 |
| `go-zero-page` | 1 | 1 |
| `go-zero-plain` | 2 | 2 |
| `gofr-change` | 3 | 3 |
| `gofr-code` | 3 | 2 |
| `gofr-data` | 1 | 1 |
| `gofr-page` | 1 | 1 |
| `gofr-commands` | 7 | 8 |
| `gofr-plain` | 2 | 2 |
| `kind-code` | 4 | 2 |
| `kind-change` | 3 | 3 |
| `kind-data` | 1 | 1 |
| `kind-commands` | 7 | 6 |
| `kind-plain` | 2 | 2 |
| `kind-page` | 1 | 1 |
| `kratos-code` | 4 | 2 |
| `kratos-change` | 3 | 3 |
| `kratos-data` | 1 | 1 |
| `kratos-page` | 1 | 1 |
| `kratos-commands` | 7 | 7 |
| `kratos-plain` | 2 | 2 |
| `livekit-change` | 3 | 3 |
| `livekit-code` | 4 | 3 |
| `livekit-commands` | 7 | 6 |
| `livekit-data` | 1 | 1 |
| `livekit-page` | 1 | 1 |
| `livekit-plain` | 2 | 2 |
| `mediamtx-change` | 3 | 3 |
| `mediamtx-code` | 3 | 2 |
| `mediamtx-data` | 1 | 1 |
| `mediamtx-commands` | 7 | 7 |
| `mediamtx-page` | 1 | 2 |
| `mediamtx-plain` | 2 | 2 |
| `neko-code` | 3 | 2 |
| `neko-change` | 3 | 3 |
| `neko-data` | 1 | 1 |
| `neko-commands` | 8 | 8 |
| `neko-page` | 1 | 1 |
| `neko-plain` | 2 | 2 |
| `nsq-change` | 3 | 3 |
| `nsq-code` | 3 | 2 |
| `nsq-commands` | 7 | 7 |
| `nsq-data` | 1 | 1 |
| `nsq-page` | 1 | 1 |
| `nsq-plain` | 2 | 2 |
| `ntfy-change` | 3 | 3 |
| `ntfy-code` | 3 | 2 |
| `ntfy-commands` | 7 | 6 |
| `ntfy-data` | 1 | 1 |
| `ntfy-page` | 1 | 1 |
| `ntfy-plain` | 2 | 2 |
| `oauth2-proxy-change` | 3 | 3 |
| `oauth2-proxy-code` | 3 | 2 |
| `oauth2-proxy-commands` | 8 | 8 |
| `oauth2-proxy-data` | 1 | 1 |
| `oauth2-proxy-page` | 1 | 1 |
| `oauth2-proxy-plain` | 2 | 2 |
| `picoclaw-change` | 3 | 3 |
| `picoclaw-code` | 3 | 2 |
| `picoclaw-commands` | 7 | 7 |
| `picoclaw-data` | 1 | 1 |
| `picoclaw-page` | 1 | 1 |
| `picoclaw-plain` | 2 | 2 |
| `plandex-change` | 3 | 3 |
| `plandex-commands` | 8 | 7 |
| `plandex-code` | 3 | 2 |
| `plandex-data` | 1 | 1 |
| `plandex-page` | 1 | 1 |
| `plandex-plain` | 2 | 2 |
| `posting-change` | 3 | 4 |
| `posting-code` | 3 | 2 |
| `posting-commands` | 8 | 8 |
| `posting-data` | 1 | 1 |
| `posting-page` | 1 | 1 |
| `posting-plain` | 2 | 2 |
| `shiori-change` | 3 | 3 |
| `shiori-code` | 4 | 2 |
| `shiori-data` | 1 | 1 |
| `shiori-commands` | 7 | 7 |
| `shiori-page` | 1 | 1 |
| `shiori-plain` | 2 | 2 |
| `witr-change` | 3 | 3 |
| `witr-code` | 3 | 3 |
| `witr-data` | 1 | 1 |
| `witr-commands` | 7 | 7 |
| `witr-page` | 1 | 1 |
| `witr-plain` | 2 | 2 |

## Every item: tool calls

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 2 | 2 |
| `bubbletea-code` | 3 | 3 |
| `bubbletea-data` | 0 | 0 |
| `bubbletea-commands` | 4 | 4 |
| `bubbletea-page` | 0 | 0 |
| `bubbletea-plain` | 1 | 1 |
| `casbin-change` | 2 | 2 |
| `casbin-code` | 2 | 1 |
| `casbin-data` | 0 | 0 |
| `casbin-commands` | 4 | 4 |
| `casbin-page` | 0 | 0 |
| `casbin-plain` | 1 | 1 |
| `chezmoi-change` | 2 | 2 |
| `chezmoi-code` | 3 | 1 |
| `chezmoi-data` | 0 | 0 |
| `chezmoi-commands` | 4 | 4 |
| `chezmoi-page` | 0 | 0 |
| `chezmoi-plain` | 1 | 1 |
| `colima-change` | 2 | 2 |
| `colima-code` | 2 | 1 |
| `colima-data` | 0 | 0 |
| `colima-commands` | 4 | 4 |
| `colima-page` | 0 | 0 |
| `colima-plain` | 1 | 1 |
| `dex-change` | 2 | 2 |
| `dex-code` | 2 | 1 |
| `dex-commands` | 4 | 4 |
| `dex-data` | 0 | 0 |
| `dex-page` | 0 | 0 |
| `dex-plain` | 1 | 1 |
| `ent-change` | 2 | 2 |
| `ent-code` | 2 | 1 |
| `ent-data` | 0 | 0 |
| `ent-commands` | 4 | 4 |
| `ent-page` | 0 | 0 |
| `gh-dash-change` | 2 | 2 |
| `gh-dash-code` | 3 | 1 |
| `ent-plain` | 1 | 1 |
| `gh-dash-data` | 0 | 0 |
| `gh-dash-commands` | 4 | 4 |
| `gh-dash-page` | 0 | 0 |
| `gh-dash-plain` | 1 | 1 |
| `github-mcp-server-change` | 2 | 2 |
| `github-mcp-server-code` | 3 | 1 |
| `github-mcp-server-commands` | 5 | 4 |
| `github-mcp-server-data` | 0 | 0 |
| `github-mcp-server-page` | 0 | 0 |
| `github-mcp-server-plain` | 1 | 1 |
| `go-zero-change` | 2 | 2 |
| `go-zero-code` | 2 | 1 |
| `go-zero-commands` | 4 | 4 |
| `go-zero-data` | 0 | 0 |
| `go-zero-page` | 0 | 0 |
| `go-zero-plain` | 1 | 1 |
| `gofr-change` | 2 | 2 |
| `gofr-code` | 2 | 1 |
| `gofr-data` | 0 | 0 |
| `gofr-page` | 0 | 0 |
| `gofr-commands` | 4 | 5 |
| `gofr-plain` | 1 | 1 |
| `kind-code` | 3 | 1 |
| `kind-change` | 2 | 2 |
| `kind-data` | 0 | 0 |
| `kind-commands` | 4 | 3 |
| `kind-plain` | 1 | 1 |
| `kind-page` | 0 | 0 |
| `kratos-code` | 3 | 1 |
| `kratos-change` | 2 | 2 |
| `kratos-data` | 0 | 0 |
| `kratos-page` | 0 | 0 |
| `kratos-commands` | 4 | 4 |
| `kratos-plain` | 1 | 1 |
| `livekit-change` | 2 | 2 |
| `livekit-code` | 3 | 2 |
| `livekit-commands` | 4 | 3 |
| `livekit-data` | 0 | 0 |
| `livekit-page` | 0 | 0 |
| `livekit-plain` | 1 | 1 |
| `mediamtx-change` | 2 | 2 |
| `mediamtx-code` | 2 | 1 |
| `mediamtx-data` | 0 | 0 |
| `mediamtx-commands` | 4 | 4 |
| `mediamtx-page` | 0 | 1 |
| `mediamtx-plain` | 1 | 1 |
| `neko-code` | 2 | 1 |
| `neko-change` | 2 | 2 |
| `neko-data` | 0 | 0 |
| `neko-commands` | 5 | 5 |
| `neko-page` | 0 | 0 |
| `neko-plain` | 1 | 1 |
| `nsq-change` | 2 | 2 |
| `nsq-code` | 2 | 1 |
| `nsq-commands` | 4 | 4 |
| `nsq-data` | 0 | 0 |
| `nsq-page` | 0 | 0 |
| `nsq-plain` | 1 | 1 |
| `ntfy-change` | 2 | 2 |
| `ntfy-code` | 2 | 1 |
| `ntfy-commands` | 4 | 3 |
| `ntfy-data` | 0 | 0 |
| `ntfy-page` | 0 | 0 |
| `ntfy-plain` | 1 | 1 |
| `oauth2-proxy-change` | 2 | 2 |
| `oauth2-proxy-code` | 2 | 1 |
| `oauth2-proxy-commands` | 5 | 5 |
| `oauth2-proxy-data` | 0 | 0 |
| `oauth2-proxy-page` | 0 | 0 |
| `oauth2-proxy-plain` | 1 | 1 |
| `picoclaw-change` | 2 | 2 |
| `picoclaw-code` | 2 | 1 |
| `picoclaw-commands` | 4 | 4 |
| `picoclaw-data` | 0 | 0 |
| `picoclaw-page` | 0 | 0 |
| `picoclaw-plain` | 1 | 1 |
| `plandex-change` | 2 | 2 |
| `plandex-commands` | 5 | 4 |
| `plandex-code` | 2 | 1 |
| `plandex-data` | 0 | 0 |
| `plandex-page` | 0 | 0 |
| `plandex-plain` | 1 | 1 |
| `posting-change` | 2 | 3 |
| `posting-code` | 2 | 1 |
| `posting-commands` | 5 | 5 |
| `posting-data` | 0 | 0 |
| `posting-page` | 0 | 0 |
| `posting-plain` | 1 | 1 |
| `shiori-change` | 2 | 2 |
| `shiori-code` | 3 | 1 |
| `shiori-data` | 0 | 0 |
| `shiori-commands` | 4 | 4 |
| `shiori-page` | 0 | 0 |
| `shiori-plain` | 1 | 1 |
| `witr-change` | 2 | 2 |
| `witr-code` | 2 | 2 |
| `witr-data` | 0 | 0 |
| `witr-commands` | 4 | 4 |
| `witr-page` | 0 | 0 |
| `witr-plain` | 1 | 1 |

## Every item: total time in ms

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 4,817 | 5,625 |
| `bubbletea-code` | 8,922 | 10,206 |
| `bubbletea-data` | 2,192 | 2,098 |
| `bubbletea-commands` | 15,494 | 14,724 |
| `bubbletea-page` | 2,182 | 2,525 |
| `bubbletea-plain` | 2,869 | 3,343 |
| `casbin-change` | 4,616 | 5,715 |
| `casbin-code` | 4,649 | 5,077 |
| `casbin-data` | 2,302 | 2,608 |
| `casbin-commands` | 17,815 | 17,248 |
| `casbin-page` | 2,720 | 2,596 |
| `casbin-plain` | 3,030 | 3,157 |
| `chezmoi-change` | 5,023 | 6,429 |
| `chezmoi-code` | 7,631 | 4,328 |
| `chezmoi-data` | 1,791 | 2,898 |
| `chezmoi-commands` | 15,807 | 15,265 |
| `chezmoi-page` | 1,914 | 2,430 |
| `chezmoi-plain` | 3,128 | 3,118 |
| `colima-change` | 4,366 | 6,376 |
| `colima-code` | 6,286 | 5,609 |
| `colima-data` | 1,770 | 2,231 |
| `colima-commands` | 15,652 | 12,948 |
| `colima-page` | 2,637 | 3,394 |
| `colima-plain` | 3,111 | 4,160 |
| `dex-change` | 4,910 | 5,566 |
| `dex-code` | 5,554 | 5,187 |
| `dex-commands` | 15,503 | 14,737 |
| `dex-data` | 2,511 | 2,273 |
| `dex-page` | 2,349 | 2,878 |
| `dex-plain` | 5,547 | 5,075 |
| `ent-change` | 7,350 | 8,747 |
| `ent-code` | 8,532 | 6,632 |
| `ent-data` | 3,999 | 4,465 |
| `ent-commands` | 13,931 | 14,474 |
| `ent-page` | 3,470 | 3,038 |
| `gh-dash-change` | 7,147 | 6,051 |
| `gh-dash-code` | 10,341 | 5,915 |
| `ent-plain` | 3,572 | 3,173 |
| `gh-dash-data` | 2,241 | 2,763 |
| `gh-dash-commands` | 18,307 | 20,107 |
| `gh-dash-page` | 2,767 | 3,293 |
| `gh-dash-plain` | 3,355 | 3,314 |
| `github-mcp-server-change` | 7,613 | 7,142 |
| `github-mcp-server-code` | 10,271 | 4,958 |
| `github-mcp-server-commands` | 22,147 | 16,585 |
| `github-mcp-server-data` | 3,020 | 3,242 |
| `github-mcp-server-page` | 2,696 | 2,301 |
| `github-mcp-server-plain` | 4,034 | 3,242 |
| `go-zero-change` | 6,149 | 5,243 |
| `go-zero-code` | 7,677 | 6,359 |
| `go-zero-commands` | 16,630 | 14,184 |
| `go-zero-data` | 2,893 | 3,002 |
| `go-zero-page` | 2,216 | 2,650 |
| `go-zero-plain` | 3,715 | 3,084 |
| `gofr-change` | 6,570 | 7,439 |
| `gofr-code` | 12,433 | 5,592 |
| `gofr-data` | 2,472 | 2,380 |
| `gofr-page` | 2,658 | 2,907 |
| `gofr-commands` | 15,865 | 19,072 |
| `gofr-plain` | 5,439 | 3,269 |
| `kind-code` | 9,127 | 4,915 |
| `kind-change` | 6,035 | 7,527 |
| `kind-data` | 2,572 | 2,206 |
| `kind-commands` | 17,395 | 14,307 |
| `kind-plain` | 3,444 | 3,343 |
| `kind-page` | 2,910 | 2,096 |
| `kratos-code` | 9,702 | 6,217 |
| `kratos-change` | 6,983 | 8,006 |
| `kratos-data` | 3,964 | 2,658 |
| `kratos-page` | 2,324 | 2,587 |
| `kratos-commands` | 14,915 | 15,602 |
| `kratos-plain` | 3,563 | 3,875 |
| `livekit-change` | 6,793 | 7,306 |
| `livekit-code` | 11,310 | 9,631 |
| `livekit-commands` | 17,412 | 11,835 |
| `livekit-data` | 4,457 | 2,662 |
| `livekit-page` | 2,106 | 2,216 |
| `livekit-plain` | 2,934 | 3,442 |
| `mediamtx-change` | 7,490 | 7,419 |
| `mediamtx-code` | 6,020 | 5,051 |
| `mediamtx-data` | 3,013 | 2,813 |
| `mediamtx-commands` | 14,352 | 14,953 |
| `mediamtx-page` | 3,116 | 6,625 |
| `mediamtx-plain` | 2,828 | 3,333 |
| `neko-code` | 5,099 | 4,712 |
| `neko-change` | 4,853 | 4,924 |
| `neko-data` | 2,878 | 2,297 |
| `neko-commands` | 19,625 | 18,598 |
| `neko-page` | 3,287 | 3,212 |
| `neko-plain` | 6,153 | 4,589 |
| `nsq-change` | 4,900 | 5,274 |
| `nsq-code` | 5,825 | 5,337 |
| `nsq-commands` | 18,301 | 13,511 |
| `nsq-data` | 2,814 | 3,276 |
| `nsq-page` | 3,110 | 2,400 |
| `nsq-plain` | 4,085 | 3,976 |
| `ntfy-change` | 7,451 | 8,479 |
| `ntfy-code` | 9,639 | 5,974 |
| `ntfy-commands` | 17,050 | 10,605 |
| `ntfy-data` | 3,164 | 3,074 |
| `ntfy-page` | 2,724 | 3,309 |
| `ntfy-plain` | 3,646 | 2,863 |
| `oauth2-proxy-change` | 7,156 | 5,214 |
| `oauth2-proxy-code` | 7,204 | 4,491 |
| `oauth2-proxy-commands` | 25,145 | 15,676 |
| `oauth2-proxy-data` | 2,816 | 2,588 |
| `oauth2-proxy-page` | 3,009 | 2,404 |
| `oauth2-proxy-plain` | 3,409 | 2,983 |
| `picoclaw-change` | 7,202 | 7,424 |
| `picoclaw-code` | 6,028 | 5,585 |
| `picoclaw-commands` | 13,145 | 11,909 |
| `picoclaw-data` | 4,024 | 4,066 |
| `picoclaw-page` | 2,989 | 2,591 |
| `picoclaw-plain` | 3,319 | 2,803 |
| `plandex-change` | 7,350 | 6,967 |
| `plandex-commands` | 21,374 | 16,399 |
| `plandex-code` | 7,036 | 6,211 |
| `plandex-data` | 2,826 | 2,992 |
| `plandex-page` | 2,269 | 2,586 |
| `plandex-plain` | 3,463 | 3,814 |
| `posting-change` | 7,007 | 8,822 |
| `posting-code` | 5,823 | 4,671 |
| `posting-commands` | 20,070 | 17,128 |
| `posting-data` | 3,168 | 3,654 |
| `posting-page` | 2,510 | 2,755 |
| `posting-plain` | 3,691 | 3,005 |
| `shiori-change` | 5,743 | 7,038 |
| `shiori-code` | 8,963 | 4,676 |
| `shiori-data` | 2,028 | 2,336 |
| `shiori-commands` | 14,156 | 13,350 |
| `shiori-page` | 3,005 | 3,337 |
| `shiori-plain` | 2,889 | 2,959 |
| `witr-change` | 7,199 | 8,290 |
| `witr-code` | 6,064 | 7,632 |
| `witr-data` | 2,589 | 2,841 |
| `witr-commands` | 15,430 | 16,291 |
| `witr-page` | 4,739 | 4,361 |
| `witr-plain` | 2,950 | 3,033 |

## Every item: time in tools in ms

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 105 | 69 |
| `bubbletea-code` | 79 | 490 |
| `bubbletea-data` | 0 | 0 |
| `bubbletea-commands` | 115 | 179 |
| `bubbletea-page` | 0 | 0 |
| `bubbletea-plain` | 26 | 30 |
| `casbin-change` | 75 | 89 |
| `casbin-code` | 41 | 618 |
| `casbin-data` | 0 | 0 |
| `casbin-commands` | 112 | 108 |
| `casbin-page` | 0 | 0 |
| `casbin-plain` | 26 | 45 |
| `chezmoi-change` | 196 | 115 |
| `chezmoi-code` | 153 | 604 |
| `chezmoi-data` | 0 | 0 |
| `chezmoi-commands` | 107 | 140 |
| `chezmoi-page` | 0 | 0 |
| `chezmoi-plain` | 35 | 58 |
| `colima-change` | 85 | 85 |
| `colima-code` | 54 | 450 |
| `colima-data` | 0 | 0 |
| `colima-commands` | 101 | 111 |
| `colima-page` | 0 | 0 |
| `colima-plain` | 28 | 35 |
| `dex-change` | 137 | 112 |
| `dex-code` | 51 | 693 |
| `dex-commands` | 111 | 115 |
| `dex-data` | 0 | 0 |
| `dex-page` | 0 | 0 |
| `dex-plain` | 102 | 34 |
| `ent-change` | 325 | 1,760 |
| `ent-code` | 120 | 1,646 |
| `ent-data` | 0 | 0 |
| `ent-commands` | 150 | 174 |
| `ent-page` | 0 | 0 |
| `gh-dash-change` | 327 | 695 |
| `gh-dash-code` | 240 | 705 |
| `ent-plain` | 30 | 127 |
| `gh-dash-data` | 0 | 0 |
| `gh-dash-commands` | 278 | 207 |
| `gh-dash-page` | 0 | 0 |
| `gh-dash-plain` | 123 | 89 |
| `github-mcp-server-change` | 192 | 138 |
| `github-mcp-server-code` | 95 | 718 |
| `github-mcp-server-commands` | 447 | 149 |
| `github-mcp-server-data` | 0 | 0 |
| `github-mcp-server-page` | 0 | 0 |
| `github-mcp-server-plain` | 27 | 49 |
| `go-zero-change` | 443 | 180 |
| `go-zero-code` | 132 | 1,422 |
| `go-zero-commands` | 246 | 145 |
| `go-zero-data` | 0 | 0 |
| `go-zero-page` | 0 | 0 |
| `go-zero-plain` | 28 | 31 |
| `gofr-change` | 337 | 150 |
| `gofr-code` | 54 | 700 |
| `gofr-data` | 0 | 0 |
| `gofr-page` | 0 | 0 |
| `gofr-commands` | 262 | 204 |
| `gofr-plain` | 22 | 24 |
| `kind-code` | 112 | 541 |
| `kind-change` | 101 | 123 |
| `kind-data` | 0 | 0 |
| `kind-commands` | 213 | 180 |
| `kind-plain` | 26 | 30 |
| `kind-page` | 0 | 0 |
| `kratos-code` | 237 | 1,814 |
| `kratos-change` | 172 | 442 |
| `kratos-data` | 0 | 0 |
| `kratos-page` | 0 | 0 |
| `kratos-commands` | 271 | 224 |
| `kratos-plain` | 27 | 54 |
| `livekit-change` | 265 | 141 |
| `livekit-code` | 92 | 915 |
| `livekit-commands` | 308 | 189 |
| `livekit-data` | 0 | 0 |
| `livekit-page` | 0 | 0 |
| `livekit-plain` | 31 | 43 |
| `mediamtx-change` | 175 | 764 |
| `mediamtx-code` | 52 | 752 |
| `mediamtx-data` | 0 | 0 |
| `mediamtx-commands` | 176 | 134 |
| `mediamtx-page` | 0 | 62 |
| `mediamtx-plain` | 23 | 51 |
| `neko-code` | 44 | 540 |
| `neko-change` | 216 | 102 |
| `neko-data` | 0 | 0 |
| `neko-commands` | 158 | 206 |
| `neko-page` | 0 | 0 |
| `neko-plain` | 34 | 164 |
| `nsq-change` | 142 | 133 |
| `nsq-code` | 97 | 612 |
| `nsq-commands` | 173 | 112 |
| `nsq-data` | 0 | 0 |
| `nsq-page` | 0 | 0 |
| `nsq-plain` | 32 | 48 |
| `ntfy-change` | 433 | 863 |
| `ntfy-code` | 55 | 668 |
| `ntfy-commands` | 252 | 119 |
| `ntfy-data` | 0 | 0 |
| `ntfy-page` | 0 | 0 |
| `ntfy-plain` | 24 | 71 |
| `oauth2-proxy-change` | 150 | 162 |
| `oauth2-proxy-code` | 96 | 547 |
| `oauth2-proxy-commands` | 113 | 136 |
| `oauth2-proxy-data` | 0 | 0 |
| `oauth2-proxy-page` | 0 | 0 |
| `oauth2-proxy-plain` | 27 | 43 |
| `picoclaw-change` | 286 | 204 |
| `picoclaw-code` | 64 | 748 |
| `picoclaw-commands` | 254 | 318 |
| `picoclaw-data` | 0 | 0 |
| `picoclaw-page` | 0 | 0 |
| `picoclaw-plain` | 35 | 61 |
| `plandex-change` | 331 | 708 |
| `plandex-commands` | 338 | 450 |
| `plandex-code` | 106 | 915 |
| `plandex-data` | 0 | 0 |
| `plandex-page` | 0 | 0 |
| `plandex-plain` | 27 | 32 |
| `posting-change` | 771 | 756 |
| `posting-code` | 81 | 974 |
| `posting-commands` | 224 | 224 |
| `posting-data` | 0 | 0 |
| `posting-page` | 0 | 0 |
| `posting-plain` | 30 | 41 |
| `shiori-change` | 439 | 360 |
| `shiori-code` | 65 | 529 |
| `shiori-data` | 0 | 0 |
| `shiori-commands` | 139 | 129 |
| `shiori-page` | 0 | 0 |
| `shiori-plain` | 36 | 43 |
| `witr-change` | 386 | 949 |
| `witr-code` | 75 | 1,085 |
| `witr-data` | 0 | 0 |
| `witr-commands` | 119 | 139 |
| `witr-page` | 0 | 0 |
| `witr-plain` | 11 | 30 |

## Every item: fresh input tokens

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 18,037 | 10,945 |
| `bubbletea-code` | 20,623 | 11,360 |
| `bubbletea-data` | 20,398 | 10,983 |
| `bubbletea-commands` | 21,156 | 13,809 |
| `bubbletea-page` | 20,806 | 11,971 |
| `bubbletea-plain` | 17,702 | 10,178 |
| `casbin-change` | 18,506 | 10,960 |
| `casbin-code` | 18,854 | 10,358 |
| `casbin-data` | 53,134 | 43,552 |
| `casbin-commands` | 22,937 | 14,410 |
| `casbin-page` | 26,138 | 12,215 |
| `casbin-plain` | 17,801 | 10,257 |
| `chezmoi-change` | 18,618 | 11,053 |
| `chezmoi-code` | 20,632 | 10,195 |
| `chezmoi-data` | 22,839 | 12,969 |
| `chezmoi-commands` | 20,880 | 12,829 |
| `chezmoi-page` | 24,290 | 11,994 |
| `chezmoi-plain` | 18,310 | 10,226 |
| `colima-change` | 18,766 | 11,784 |
| `colima-code` | 22,510 | 10,147 |
| `colima-data` | 19,889 | 12,035 |
| `colima-commands` | 21,799 | 12,155 |
| `colima-page` | 31,176 | 20,194 |
| `colima-plain` | 17,681 | 10,281 |
| `dex-change` | 19,000 | 11,332 |
| `dex-code` | 20,452 | 10,720 |
| `dex-commands` | 21,060 | 12,391 |
| `dex-data` | 19,691 | 10,964 |
| `dex-page` | 19,944 | 10,601 |
| `dex-plain` | 17,658 | 10,093 |
| `ent-change` | 18,913 | 11,290 |
| `ent-code` | 24,539 | 10,150 |
| `ent-data` | 33,253 | 22,845 |
| `ent-commands` | 21,633 | 12,782 |
| `ent-page` | 34,907 | 17,710 |
| `gh-dash-change` | 19,219 | 11,766 |
| `gh-dash-code` | 19,216 | 10,199 |
| `ent-plain` | 17,756 | 11,093 |
| `gh-dash-data` | 31,962 | 17,737 |
| `gh-dash-commands` | 22,572 | 13,534 |
| `gh-dash-page` | 37,392 | 29,768 |
| `gh-dash-plain` | 19,915 | 10,180 |
| `github-mcp-server-change` | 19,267 | 11,722 |
| `github-mcp-server-code` | 24,638 | 10,180 |
| `github-mcp-server-commands` | 21,801 | 12,425 |
| `github-mcp-server-data` | 31,765 | 17,644 |
| `github-mcp-server-page` | 20,157 | 10,706 |
| `github-mcp-server-plain` | 17,805 | 10,287 |
| `go-zero-change` | 18,500 | 10,812 |
| `go-zero-code` | 18,574 | 10,252 |
| `go-zero-commands` | 24,088 | 13,238 |
| `go-zero-data` | 21,630 | 12,202 |
| `go-zero-page` | 21,226 | 12,052 |
| `go-zero-plain` | 17,711 | 10,532 |
| `gofr-change` | 19,040 | 11,066 |
| `gofr-code` | 22,434 | 10,255 |
| `gofr-data` | 19,068 | 10,703 |
| `gofr-page` | 21,216 | 11,886 |
| `gofr-commands` | 20,697 | 14,906 |
| `gofr-plain` | 17,760 | 10,236 |
| `kind-code` | 23,516 | 10,228 |
| `kind-change` | 19,329 | 11,826 |
| `kind-data` | 24,907 | 16,828 |
| `kind-commands` | 22,544 | 12,270 |
| `kind-plain` | 17,964 | 10,498 |
| `kind-page` | 19,715 | 10,249 |
| `kratos-code` | 24,920 | 10,485 |
| `kratos-change` | 19,096 | 11,037 |
| `kratos-data` | 37,140 | 22,208 |
| `kratos-page` | 24,974 | 9,813 |
| `kratos-commands` | 20,406 | 13,504 |
| `kratos-plain` | 17,657 | 10,136 |
| `livekit-change` | 19,749 | 12,209 |
| `livekit-code` | 20,876 | 14,823 |
| `livekit-commands` | 24,115 | 12,973 |
| `livekit-data` | 32,264 | 18,216 |
| `livekit-page` | 20,505 | 10,847 |
| `livekit-plain` | 18,233 | 10,428 |
| `mediamtx-change` | 19,857 | 12,485 |
| `mediamtx-code` | 20,477 | 10,283 |
| `mediamtx-data` | 19,967 | 11,121 |
| `mediamtx-commands` | 20,174 | 13,083 |
| `mediamtx-page` | 28,321 | 17,146 |
| `mediamtx-plain` | 17,982 | 10,142 |
| `neko-code` | 18,940 | 10,205 |
| `neko-change` | 18,938 | 10,720 |
| `neko-data` | 34,046 | 19,185 |
| `neko-commands` | 26,175 | 16,893 |
| `neko-page` | 21,245 | 13,621 |
| `neko-plain` | 17,806 | 10,233 |
| `nsq-change` | 18,556 | 11,073 |
| `nsq-code` | 18,171 | 10,370 |
| `nsq-commands` | 22,839 | 12,439 |
| `nsq-data` | 20,660 | 11,954 |
| `nsq-page` | 48,737 | 11,833 |
| `nsq-plain` | 17,755 | 10,577 |
| `ntfy-change` | 19,203 | 12,979 |
| `ntfy-code` | 19,563 | 10,290 |
| `ntfy-commands` | 24,639 | 11,548 |
| `ntfy-data` | 35,232 | 24,019 |
| `ntfy-page` | 36,147 | 19,780 |
| `ntfy-plain` | 18,278 | 10,267 |
| `oauth2-proxy-change` | 18,513 | 10,973 |
| `oauth2-proxy-code` | 19,386 | 10,194 |
| `oauth2-proxy-commands` | 27,378 | 15,868 |
| `oauth2-proxy-data` | 35,033 | 16,893 |
| `oauth2-proxy-page` | 43,834 | 19,224 |
| `oauth2-proxy-plain` | 17,679 | 10,374 |
| `picoclaw-change` | 20,696 | 10,925 |
| `picoclaw-code` | 20,278 | 10,289 |
| `picoclaw-commands` | 20,535 | 12,041 |
| `picoclaw-data` | 27,946 | 16,702 |
| `picoclaw-page` | 22,983 | 12,256 |
| `picoclaw-plain` | 17,753 | 10,235 |
| `plandex-change` | 20,195 | 11,448 |
| `plandex-commands` | 21,279 | 13,419 |
| `plandex-code` | 18,232 | 10,579 |
| `plandex-data` | 33,872 | 23,290 |
| `plandex-page` | 23,486 | 15,862 |
| `plandex-plain` | 17,714 | 10,187 |
| `posting-change` | 18,767 | 11,545 |
| `posting-code` | 19,577 | 10,290 |
| `posting-commands` | 26,034 | 13,413 |
| `posting-data` | 24,211 | 15,195 |
| `posting-page` | 25,677 | 10,346 |
| `posting-plain` | 17,709 | 10,190 |
| `shiori-change` | 18,684 | 11,585 |
| `shiori-code` | 21,327 | 10,187 |
| `shiori-data` | 18,884 | 10,932 |
| `shiori-commands` | 22,123 | 14,138 |
| `shiori-page` | 38,817 | 26,297 |
| `shiori-plain` | 17,696 | 10,232 |
| `witr-change` | 20,475 | 12,440 |
| `witr-code` | 18,320 | 11,206 |
| `witr-data` | 23,902 | 14,342 |
| `witr-commands` | 20,381 | 12,483 |
| `witr-page` | 48,439 | 15,588 |
| `witr-plain` | 18,267 | 10,517 |

## Every item: cached input tokens

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 35,095 | 20,053 |
| `bubbletea-code` | 55,642 | 31,010 |
| `bubbletea-data` | 0 | 0 |
| `bubbletea-commands` | 116,043 | 70,488 |
| `bubbletea-page` | 0 | 0 |
| `bubbletea-plain` | 17,466 | 9,942 |
| `casbin-change` | 35,268 | 20,194 |
| `casbin-code` | 35,211 | 9,938 |
| `casbin-data` | 0 | 0 |
| `casbin-commands` | 118,142 | 71,988 |
| `casbin-page` | 0 | 0 |
| `casbin-plain` | 17,459 | 9,935 |
| `chezmoi-change` | 35,134 | 20,057 |
| `chezmoi-code` | 56,080 | 9,969 |
| `chezmoi-data` | 0 | 0 |
| `chezmoi-commands` | 114,646 | 67,939 |
| `chezmoi-page` | 0 | 0 |
| `chezmoi-plain` | 17,465 | 9,941 |
| `colima-change` | 35,131 | 20,468 |
| `colima-code` | 36,410 | 9,964 |
| `colima-data` | 0 | 0 |
| `colima-commands` | 116,040 | 65,436 |
| `colima-page` | 0 | 0 |
| `colima-plain` | 17,473 | 9,949 |
| `dex-change` | 35,137 | 20,039 |
| `dex-code` | 37,194 | 9,933 |
| `dex-commands` | 116,537 | 65,743 |
| `dex-data` | 0 | 0 |
| `dex-page` | 0 | 0 |
| `dex-plain` | 17,465 | 9,941 |
| `ent-change` | 35,162 | 20,190 |
| `ent-code` | 37,059 | 9,960 |
| `ent-data` | 0 | 0 |
| `ent-commands` | 115,088 | 67,919 |
| `ent-page` | 0 | 0 |
| `gh-dash-change` | 35,261 | 20,412 |
| `gh-dash-code` | 53,934 | 9,973 |
| `ent-plain` | 17,476 | 9,952 |
| `gh-dash-data` | 0 | 0 |
| `gh-dash-commands` | 119,259 | 69,728 |
| `gh-dash-page` | 0 | 0 |
| `gh-dash-plain` | 17,471 | 9,947 |
| `github-mcp-server-change` | 35,441 | 20,119 |
| `github-mcp-server-code` | 60,957 | 9,964 |
| `github-mcp-server-commands` | 136,474 | 66,887 |
| `github-mcp-server-data` | 0 | 0 |
| `github-mcp-server-page` | 0 | 0 |
| `github-mcp-server-plain` | 17,472 | 9,948 |
| `go-zero-change` | 35,291 | 20,207 |
| `go-zero-code` | 35,186 | 9,939 |
| `go-zero-commands` | 120,573 | 67,908 |
| `go-zero-data` | 0 | 0 |
| `go-zero-page` | 0 | 0 |
| `go-zero-plain` | 17,463 | 9,939 |
| `gofr-change` | 35,253 | 20,215 |
| `gofr-code` | 35,247 | 9,950 |
| `gofr-data` | 0 | 0 |
| `gofr-page` | 0 | 0 |
| `gofr-commands` | 114,244 | 86,412 |
| `gofr-plain` | 17,492 | 9,968 |
| `kind-code` | 58,001 | 9,964 |
| `kind-change` | 35,208 | 20,136 |
| `kind-data` | 0 | 0 |
| `kind-commands` | 119,258 | 55,305 |
| `kind-plain` | 17,493 | 9,969 |
| `kind-page` | 0 | 0 |
| `kratos-code` | 59,279 | 9,956 |
| `kratos-change` | 35,337 | 20,256 |
| `kratos-data` | 0 | 0 |
| `kratos-page` | 0 | 0 |
| `kratos-commands` | 113,896 | 69,231 |
| `kratos-plain` | 17,483 | 9,959 |
| `livekit-change` | 36,588 | 21,523 |
| `livekit-code` | 56,004 | 20,343 |
| `livekit-commands` | 118,961 | 54,565 |
| `livekit-data` | 0 | 0 |
| `livekit-page` | 0 | 0 |
| `livekit-plain` | 17,491 | 9,967 |
| `mediamtx-change` | 36,275 | 21,442 |
| `mediamtx-code` | 35,150 | 9,955 |
| `mediamtx-data` | 0 | 0 |
| `mediamtx-commands` | 112,461 | 68,000 |
| `mediamtx-page` | 0 | 16,618 |
| `mediamtx-plain` | 17,469 | 9,945 |
| `neko-code` | 35,142 | 9,942 |
| `neko-change` | 35,273 | 20,112 |
| `neko-data` | 0 | 0 |
| `neko-commands` | 149,776 | 88,902 |
| `neko-page` | 0 | 0 |
| `neko-plain` | 17,468 | 9,944 |
| `nsq-change` | 35,266 | 20,194 |
| `nsq-code` | 35,297 | 9,945 |
| `nsq-commands` | 117,523 | 66,093 |
| `nsq-data` | 0 | 0 |
| `nsq-page` | 0 | 0 |
| `nsq-plain` | 17,473 | 9,949 |
| `ntfy-change` | 35,296 | 20,859 |
| `ntfy-code` | 35,175 | 9,959 |
| `ntfy-commands` | 123,046 | 53,373 |
| `ntfy-data` | 0 | 0 |
| `ntfy-page` | 0 | 0 |
| `ntfy-plain` | 17,454 | 9,930 |
| `oauth2-proxy-change` | 35,131 | 20,066 |
| `oauth2-proxy-code` | 35,820 | 9,936 |
| `oauth2-proxy-commands` | 148,761 | 81,568 |
| `oauth2-proxy-data` | 0 | 0 |
| `oauth2-proxy-page` | 0 | 0 |
| `oauth2-proxy-plain` | 17,479 | 9,955 |
| `picoclaw-change` | 36,157 | 20,154 |
| `picoclaw-code` | 35,204 | 9,965 |
| `picoclaw-commands` | 112,722 | 65,878 |
| `picoclaw-data` | 0 | 0 |
| `picoclaw-page` | 0 | 0 |
| `picoclaw-plain` | 17,474 | 9,950 |
| `plandex-change` | 35,941 | 20,835 |
| `plandex-commands` | 134,536 | 69,489 |
| `plandex-code` | 35,428 | 9,953 |
| `plandex-data` | 0 | 0 |
| `plandex-page` | 0 | 0 |
| `plandex-plain` | 17,466 | 9,942 |
| `posting-change` | 35,161 | 31,407 |
| `posting-code` | 35,250 | 9,960 |
| `posting-commands` | 153,219 | 81,949 |
| `posting-data` | 0 | 0 |
| `posting-page` | 0 | 0 |
| `posting-plain` | 17,461 | 9,937 |
| `shiori-change` | 35,126 | 20,547 |
| `shiori-code` | 55,922 | 9,952 |
| `shiori-data` | 0 | 0 |
| `shiori-commands` | 116,716 | 70,284 |
| `shiori-page` | 0 | 0 |
| `shiori-plain` | 17,483 | 9,959 |
| `witr-change` | 35,957 | 20,372 |
| `witr-code` | 35,487 | 20,500 |
| `witr-data` | 0 | 0 |
| `witr-commands` | 114,595 | 67,181 |
| `witr-page` | 0 | 0 |
| `witr-plain` | 17,465 | 9,941 |

## Every item: output tokens

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 354 | 420 |
| `bubbletea-code` | 786 | 724 |
| `bubbletea-data` | 147 | 160 |
| `bubbletea-commands` | 1,510 | 1,344 |
| `bubbletea-page` | 112 | 140 |
| `bubbletea-plain` | 150 | 153 |
| `casbin-change` | 332 | 520 |
| `casbin-code` | 329 | 249 |
| `casbin-data` | 151 | 146 |
| `casbin-commands` | 1,511 | 1,498 |
| `casbin-page` | 247 | 172 |
| `casbin-plain` | 152 | 180 |
| `chezmoi-change` | 408 | 573 |
| `chezmoi-code` | 630 | 242 |
| `chezmoi-data` | 128 | 243 |
| `chezmoi-commands` | 1,682 | 1,525 |
| `chezmoi-page` | 97 | 124 |
| `chezmoi-plain` | 212 | 183 |
| `colima-change` | 345 | 559 |
| `colima-code` | 534 | 408 |
| `colima-data` | 145 | 176 |
| `colima-commands` | 1,461 | 1,132 |
| `colima-page` | 202 | 251 |
| `colima-plain` | 168 | 214 |
| `dex-change` | 332 | 404 |
| `dex-code` | 390 | 343 |
| `dex-commands` | 1,298 | 1,098 |
| `dex-data` | 193 | 151 |
| `dex-page` | 144 | 148 |
| `dex-plain` | 190 | 167 |
| `ent-change` | 709 | 660 |
| `ent-code` | 716 | 343 |
| `ent-data` | 441 | 645 |
| `ent-commands` | 1,409 | 1,326 |
| `ent-page` | 284 | 178 |
| `gh-dash-change` | 574 | 458 |
| `gh-dash-code` | 756 | 342 |
| `ent-plain` | 196 | 144 |
| `gh-dash-data` | 160 | 163 |
| `gh-dash-commands` | 1,668 | 1,757 |
| `gh-dash-page` | 226 | 245 |
| `gh-dash-plain` | 211 | 162 |
| `github-mcp-server-change` | 695 | 582 |
| `github-mcp-server-code` | 677 | 355 |
| `github-mcp-server-commands` | 2,008 | 1,272 |
| `github-mcp-server-data` | 318 | 359 |
| `github-mcp-server-page` | 180 | 111 |
| `github-mcp-server-plain` | 174 | 179 |
| `go-zero-change` | 452 | 367 |
| `go-zero-code` | 486 | 269 |
| `go-zero-commands` | 1,739 | 1,276 |
| `go-zero-data` | 261 | 279 |
| `go-zero-page` | 185 | 187 |
| `go-zero-plain` | 148 | 170 |
| `gofr-change` | 535 | 669 |
| `gofr-code` | 467 | 295 |
| `gofr-data` | 124 | 138 |
| `gofr-page` | 186 | 214 |
| `gofr-commands` | 1,383 | 1,674 |
| `gofr-plain` | 202 | 202 |
| `kind-code` | 658 | 394 |
| `kind-change` | 444 | 607 |
| `kind-data` | 190 | 138 |
| `kind-commands` | 1,786 | 1,218 |
| `kind-plain` | 216 | 228 |
| `kind-page` | 226 | 131 |
| `kratos-code` | 611 | 276 |
| `kratos-change` | 571 | 699 |
| `kratos-data` | 380 | 186 |
| `kratos-page` | 168 | 154 |
| `kratos-commands` | 1,468 | 1,569 |
| `kratos-plain` | 204 | 180 |
| `livekit-change` | 635 | 679 |
| `livekit-code` | 708 | 626 |
| `livekit-commands` | 1,971 | 1,113 |
| `livekit-data` | 624 | 184 |
| `livekit-page` | 127 | 113 |
| `livekit-plain` | 220 | 203 |
| `mediamtx-change` | 697 | 590 |
| `mediamtx-code` | 326 | 284 |
| `mediamtx-data` | 361 | 311 |
| `mediamtx-commands` | 1,386 | 1,477 |
| `mediamtx-page` | 324 | 638 |
| `mediamtx-plain` | 166 | 162 |
| `neko-code` | 304 | 272 |
| `neko-change` | 383 | 323 |
| `neko-data` | 227 | 205 |
| `neko-commands` | 1,841 | 1,944 |
| `neko-page` | 355 | 277 |
| `neko-plain` | 210 | 186 |
| `nsq-change` | 344 | 415 |
| `nsq-code` | 313 | 254 |
| `nsq-commands` | 1,717 | 1,148 |
| `nsq-data` | 227 | 247 |
| `nsq-page` | 236 | 207 |
| `nsq-plain` | 173 | 166 |
| `ntfy-change` | 605 | 685 |
| `ntfy-code` | 476 | 371 |
| `ntfy-commands` | 1,712 | 849 |
| `ntfy-data` | 287 | 269 |
| `ntfy-page` | 195 | 281 |
| `ntfy-plain` | 163 | 137 |
| `oauth2-proxy-change` | 384 | 393 |
| `oauth2-proxy-code` | 531 | 235 |
| `oauth2-proxy-commands` | 2,870 | 1,576 |
| `oauth2-proxy-data` | 228 | 176 |
| `oauth2-proxy-page` | 218 | 125 |
| `oauth2-proxy-plain` | 161 | 133 |
| `picoclaw-change` | 701 | 687 |
| `picoclaw-code` | 381 | 320 |
| `picoclaw-commands` | 1,254 | 984 |
| `picoclaw-data` | 567 | 446 |
| `picoclaw-page` | 249 | 149 |
| `picoclaw-plain` | 159 | 155 |
| `plandex-change` | 644 | 583 |
| `plandex-commands` | 1,993 | 1,455 |
| `plandex-code` | 357 | 460 |
| `plandex-data` | 210 | 230 |
| `plandex-page` | 106 | 184 |
| `plandex-plain` | 187 | 150 |
| `posting-change` | 524 | 765 |
| `posting-code` | 522 | 275 |
| `posting-commands` | 2,063 | 1,663 |
| `posting-data` | 317 | 344 |
| `posting-page` | 169 | 190 |
| `posting-plain` | 160 | 165 |
| `shiori-change` | 424 | 521 |
| `shiori-code` | 685 | 309 |
| `shiori-data` | 158 | 210 |
| `shiori-commands` | 1,456 | 1,262 |
| `shiori-page` | 295 | 306 |
| `shiori-plain` | 184 | 156 |
| `witr-change` | 612 | 754 |
| `witr-code` | 523 | 544 |
| `witr-data` | 251 | 209 |
| `witr-commands` | 1,217 | 1,279 |
| `witr-page` | 508 | 408 |
| `witr-plain` | 136 | 143 |

## Every item: thinking tokens

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 30 | 45 |
| `bubbletea-code` | 171 | 287 |
| `bubbletea-data` | 40 | 0 |
| `bubbletea-commands` | 476 | 327 |
| `bubbletea-page` | 0 | 0 |
| `bubbletea-plain` | 0 | 0 |
| `casbin-change` | 0 | 50 |
| `casbin-code` | 25 | 60 |
| `casbin-data` | 41 | 51 |
| `casbin-commands` | 327 | 361 |
| `casbin-page` | 72 | 0 |
| `casbin-plain` | 0 | 0 |
| `chezmoi-change` | 0 | 109 |
| `chezmoi-code` | 133 | 108 |
| `chezmoi-data` | 0 | 136 |
| `chezmoi-commands` | 414 | 308 |
| `chezmoi-page` | 0 | 0 |
| `chezmoi-plain` | 0 | 6 |
| `colima-change` | 0 | 72 |
| `colima-code` | 174 | 209 |
| `colima-data` | 0 | 0 |
| `colima-commands` | 398 | 228 |
| `colima-page` | 94 | 0 |
| `colima-plain` | 0 | 0 |
| `dex-change` | 0 | 51 |
| `dex-code` | 96 | 164 |
| `dex-commands` | 258 | 213 |
| `dex-data` | 56 | 98 |
| `dex-page` | 0 | 0 |
| `dex-plain` | 0 | 0 |
| `ent-change` | 143 | 63 |
| `ent-code` | 225 | 160 |
| `ent-data` | 371 | 516 |
| `ent-commands` | 249 | 331 |
| `ent-page` | 136 | 108 |
| `gh-dash-change` | 92 | 71 |
| `gh-dash-code` | 235 | 133 |
| `ent-plain` | 0 | 0 |
| `gh-dash-data` | 58 | 74 |
| `gh-dash-commands` | 404 | 586 |
| `gh-dash-page` | 97 | 93 |
| `gh-dash-plain` | 0 | 0 |
| `github-mcp-server-change` | 225 | 161 |
| `github-mcp-server-code` | 213 | 97 |
| `github-mcp-server-commands` | 525 | 300 |
| `github-mcp-server-data` | 250 | 258 |
| `github-mcp-server-page` | 83 | 0 |
| `github-mcp-server-plain` | 0 | 0 |
| `go-zero-change` | 0 | 0 |
| `go-zero-code` | 89 | 69 |
| `go-zero-commands` | 493 | 242 |
| `go-zero-data` | 144 | 137 |
| `go-zero-page` | 0 | 0 |
| `go-zero-plain` | 0 | 0 |
| `gofr-change` | 58 | 170 |
| `gofr-code` | 113 | 114 |
| `gofr-data` | 0 | 0 |
| `gofr-page` | 0 | 0 |
| `gofr-commands` | 234 | 380 |
| `gofr-plain` | 0 | 0 |
| `kind-code` | 134 | 118 |
| `kind-change` | 23 | 144 |
| `kind-data` | 0 | 21 |
| `kind-commands` | 260 | 308 |
| `kind-plain` | 0 | 0 |
| `kind-page` | 87 | 0 |
| `kratos-code` | 188 | 72 |
| `kratos-change` | 86 | 163 |
| `kratos-data` | 288 | 62 |
| `kratos-page` | 51 | 0 |
| `kratos-commands` | 292 | 502 |
| `kratos-plain` | 0 | 0 |
| `livekit-change` | 159 | 201 |
| `livekit-code` | 184 | 138 |
| `livekit-commands` | 439 | 174 |
| `livekit-data` | 571 | 98 |
| `livekit-page` | 0 | 0 |
| `livekit-plain` | 0 | 0 |
| `mediamtx-change` | 131 | 114 |
| `mediamtx-code` | 44 | 100 |
| `mediamtx-data` | 232 | 212 |
| `mediamtx-commands` | 395 | 341 |
| `mediamtx-page` | 118 | 277 |
| `mediamtx-plain` | 0 | 0 |
| `neko-code` | 36 | 62 |
| `neko-change` | 0 | 0 |
| `neko-data` | 126 | 86 |
| `neko-commands` | 473 | 585 |
| `neko-page` | 129 | 0 |
| `neko-plain` | 0 | 0 |
| `nsq-change` | 0 | 41 |
| `nsq-code` | 13 | 61 |
| `nsq-commands` | 623 | 172 |
| `nsq-data` | 172 | 176 |
| `nsq-page` | 82 | 0 |
| `nsq-plain` | 0 | 0 |
| `ntfy-change` | 53 | 194 |
| `ntfy-code` | 106 | 45 |
| `ntfy-commands` | 578 | 140 |
| `ntfy-data` | 226 | 217 |
| `ntfy-page` | 54 | 117 |
| `ntfy-plain` | 0 | 0 |
| `oauth2-proxy-change` | 0 | 0 |
| `oauth2-proxy-code` | 147 | 40 |
| `oauth2-proxy-commands` | 1,264 | 299 |
| `oauth2-proxy-data` | 90 | 85 |
| `oauth2-proxy-page` | 68 | 0 |
| `oauth2-proxy-plain` | 0 | 0 |
| `picoclaw-change` | 75 | 196 |
| `picoclaw-code` | 31 | 92 |
| `picoclaw-commands` | 253 | 128 |
| `picoclaw-data` | 435 | 355 |
| `picoclaw-page` | 77 | 0 |
| `picoclaw-plain` | 0 | 0 |
| `plandex-change` | 88 | 69 |
| `plandex-commands` | 413 | 311 |
| `plandex-code` | 52 | 73 |
| `plandex-data` | 128 | 130 |
| `plandex-page` | 0 | 60 |
| `plandex-plain` | 32 | 0 |
| `posting-change` | 39 | 107 |
| `posting-code` | 44 | 47 |
| `posting-commands` | 700 | 416 |
| `posting-data` | 194 | 233 |
| `posting-page` | 0 | 0 |
| `posting-plain` | 0 | 0 |
| `shiori-change` | 22 | 103 |
| `shiori-code` | 197 | 130 |
| `shiori-data` | 108 | 0 |
| `shiori-commands` | 265 | 329 |
| `shiori-page` | 114 | 105 |
| `shiori-plain` | 0 | 0 |
| `witr-change` | 157 | 270 |
| `witr-code` | 69 | 97 |
| `witr-data` | 89 | 129 |
| `witr-commands` | 302 | 187 |
| `witr-page` | 266 | 229 |
| `witr-plain` | 0 | 0 |

## Every item: right

| Item | nothing | setsuzoku |
|---|---|---|
| `bubbletea-change` | 1 of 1 | 1 of 1 |
| `bubbletea-code` | 1 of 1 | 1 of 1 |
| `bubbletea-data` | 1 of 1 | 1 of 1 |
| `bubbletea-commands` | 1 of 1 | 1 of 1 |
| `bubbletea-page` | 1 of 1 | 1 of 1 |
| `bubbletea-plain` | 1 of 1 | 1 of 1 |
| `casbin-change` | 1 of 1 | 1 of 1 |
| `casbin-code` | 1 of 1 | 1 of 1 |
| `casbin-data` | 1 of 1 | 1 of 1 |
| `casbin-commands` | 1 of 1 | 1 of 1 |
| `casbin-page` | 1 of 1 | 1 of 1 |
| `casbin-plain` | 1 of 1 | 1 of 1 |
| `chezmoi-change` | 1 of 1 | 1 of 1 |
| `chezmoi-code` | 1 of 1 | 1 of 1 |
| `chezmoi-data` | 1 of 1 | 1 of 1 |
| `chezmoi-commands` | 1 of 1 | 1 of 1 |
| `chezmoi-page` | 1 of 1 | 1 of 1 |
| `chezmoi-plain` | 1 of 1 | 1 of 1 |
| `colima-change` | 1 of 1 | 1 of 1 |
| `colima-code` | 1 of 1 | 1 of 1 |
| `colima-data` | 1 of 1 | 1 of 1 |
| `colima-commands` | 1 of 1 | 1 of 1 |
| `colima-page` | 1 of 1 | 1 of 1 |
| `colima-plain` | 1 of 1 | 1 of 1 |
| `dex-change` | 1 of 1 | 1 of 1 |
| `dex-code` | 1 of 1 | 1 of 1 |
| `dex-commands` | 1 of 1 | 1 of 1 |
| `dex-data` | 1 of 1 | 1 of 1 |
| `dex-page` | 1 of 1 | 1 of 1 |
| `dex-plain` | 1 of 1 | 1 of 1 |
| `ent-change` | 1 of 1 | 1 of 1 |
| `ent-code` | 1 of 1 | 1 of 1 |
| `ent-data` | 1 of 1 | 1 of 1 |
| `ent-commands` | 1 of 1 | 1 of 1 |
| `ent-page` | 1 of 1 | 1 of 1 |
| `gh-dash-change` | 1 of 1 | 1 of 1 |
| `gh-dash-code` | 1 of 1 | 1 of 1 |
| `ent-plain` | 1 of 1 | 1 of 1 |
| `gh-dash-data` | 1 of 1 | 1 of 1 |
| `gh-dash-commands` | 1 of 1 | 1 of 1 |
| `gh-dash-page` | 1 of 1 | 1 of 1 |
| `gh-dash-plain` | 1 of 1 | 1 of 1 |
| `github-mcp-server-change` | 1 of 1 | 1 of 1 |
| `github-mcp-server-code` | 1 of 1 | 1 of 1 |
| `github-mcp-server-commands` | 1 of 1 | 1 of 1 |
| `github-mcp-server-data` | 1 of 1 | 1 of 1 |
| `github-mcp-server-page` | 1 of 1 | 1 of 1 |
| `github-mcp-server-plain` | 1 of 1 | 1 of 1 |
| `go-zero-change` | 1 of 1 | 1 of 1 |
| `go-zero-code` | 1 of 1 | 1 of 1 |
| `go-zero-commands` | 1 of 1 | 1 of 1 |
| `go-zero-data` | 1 of 1 | 1 of 1 |
| `go-zero-page` | 1 of 1 | 1 of 1 |
| `go-zero-plain` | 1 of 1 | 1 of 1 |
| `gofr-change` | 1 of 1 | 1 of 1 |
| `gofr-code` | 1 of 1 | 1 of 1 |
| `gofr-data` | 1 of 1 | 1 of 1 |
| `gofr-page` | 1 of 1 | 1 of 1 |
| `gofr-commands` | 1 of 1 | 1 of 1 |
| `gofr-plain` | 1 of 1 | 1 of 1 |
| `kind-code` | 1 of 1 | 1 of 1 |
| `kind-change` | 1 of 1 | 1 of 1 |
| `kind-data` | 1 of 1 | 1 of 1 |
| `kind-commands` | 1 of 1 | 1 of 1 |
| `kind-plain` | 1 of 1 | 1 of 1 |
| `kind-page` | 1 of 1 | 1 of 1 |
| `kratos-code` | 1 of 1 | 1 of 1 |
| `kratos-change` | 1 of 1 | 1 of 1 |
| `kratos-data` | 1 of 1 | 1 of 1 |
| `kratos-page` | 1 of 1 | 1 of 1 |
| `kratos-commands` | 1 of 1 | 1 of 1 |
| `kratos-plain` | 1 of 1 | 1 of 1 |
| `livekit-change` | 1 of 1 | 1 of 1 |
| `livekit-code` | 1 of 1 | 1 of 1 |
| `livekit-commands` | 1 of 1 | 1 of 1 |
| `livekit-data` | 1 of 1 | 1 of 1 |
| `livekit-page` | 1 of 1 | 1 of 1 |
| `livekit-plain` | 1 of 1 | 1 of 1 |
| `mediamtx-change` | 1 of 1 | 1 of 1 |
| `mediamtx-code` | 1 of 1 | 1 of 1 |
| `mediamtx-data` | 1 of 1 | 1 of 1 |
| `mediamtx-commands` | 1 of 1 | 1 of 1 |
| `mediamtx-page` | 1 of 1 | 1 of 1 |
| `mediamtx-plain` | 1 of 1 | 1 of 1 |
| `neko-code` | 1 of 1 | 1 of 1 |
| `neko-change` | 1 of 1 | 1 of 1 |
| `neko-data` | 1 of 1 | 1 of 1 |
| `neko-commands` | 1 of 1 | 1 of 1 |
| `neko-page` | 1 of 1 | 1 of 1 |
| `neko-plain` | 1 of 1 | 1 of 1 |
| `nsq-change` | 1 of 1 | 1 of 1 |
| `nsq-code` | 1 of 1 | 1 of 1 |
| `nsq-commands` | 1 of 1 | 1 of 1 |
| `nsq-data` | 1 of 1 | 1 of 1 |
| `nsq-page` | 1 of 1 | 1 of 1 |
| `nsq-plain` | 1 of 1 | 1 of 1 |
| `ntfy-change` | 1 of 1 | 1 of 1 |
| `ntfy-code` | 1 of 1 | 1 of 1 |
| `ntfy-commands` | 1 of 1 | 1 of 1 |
| `ntfy-data` | 1 of 1 | 1 of 1 |
| `ntfy-page` | 1 of 1 | 1 of 1 |
| `ntfy-plain` | 1 of 1 | 1 of 1 |
| `oauth2-proxy-change` | 1 of 1 | 1 of 1 |
| `oauth2-proxy-code` | 1 of 1 | 1 of 1 |
| `oauth2-proxy-commands` | 1 of 1 | 1 of 1 |
| `oauth2-proxy-data` | 1 of 1 | 1 of 1 |
| `oauth2-proxy-page` | 1 of 1 | 1 of 1 |
| `oauth2-proxy-plain` | 1 of 1 | 1 of 1 |
| `picoclaw-change` | 1 of 1 | 1 of 1 |
| `picoclaw-code` | 1 of 1 | 1 of 1 |
| `picoclaw-commands` | 1 of 1 | 1 of 1 |
| `picoclaw-data` | 1 of 1 | 1 of 1 |
| `picoclaw-page` | 1 of 1 | 1 of 1 |
| `picoclaw-plain` | 1 of 1 | 1 of 1 |
| `plandex-change` | 1 of 1 | 1 of 1 |
| `plandex-commands` | 1 of 1 | 1 of 1 |
| `plandex-code` | 1 of 1 | 1 of 1 |
| `plandex-data` | 1 of 1 | 1 of 1 |
| `plandex-page` | 1 of 1 | 1 of 1 |
| `plandex-plain` | 1 of 1 | 1 of 1 |
| `posting-change` | 1 of 1 | 1 of 1 |
| `posting-code` | 1 of 1 | 1 of 1 |
| `posting-commands` | 1 of 1 | 1 of 1 |
| `posting-data` | 1 of 1 | 1 of 1 |
| `posting-page` | 1 of 1 | 1 of 1 |
| `posting-plain` | 1 of 1 | 1 of 1 |
| `shiori-change` | 1 of 1 | 1 of 1 |
| `shiori-code` | 1 of 1 | 1 of 1 |
| `shiori-data` | 1 of 1 | 1 of 1 |
| `shiori-commands` | 1 of 1 | 1 of 1 |
| `shiori-page` | 1 of 1 | 0 of 1 |
| `shiori-plain` | 1 of 1 | 1 of 1 |
| `witr-change` | 1 of 1 | 1 of 1 |
| `witr-code` | 1 of 1 | 1 of 1 |
| `witr-data` | 1 of 1 | 1 of 1 |
| `witr-commands` | 1 of 1 | 1 of 1 |
| `witr-page` | 1 of 1 | 1 of 1 |
| `witr-plain` | 1 of 1 | 1 of 1 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
