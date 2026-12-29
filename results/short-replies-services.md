# Finishing a small service, with three sentences that ask for short replies

**The idea.** Give the same agent the same small service three times at the same moment, and ask for a feature before it goes online: without a tool, with caveman, and with three sentences that Setsuzoku gives it at the start. Then use the finished service as its page promises, and attack it.

**Question.** When Claude is asked to reply briefly and to leave nothing out, does finishing a small service get cheaper than without a tool and than with caveman, and does the service still work?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 12 small services, each with six weaknesses and 9 to 12 normal uses, and each in five wordings |
| **Why each item counts on its own** | each item is another service with another purpose |
| **Runs** | 6 per job and side, 216 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when every normal use of the finished service works, the new feature included. How many attacks it stops is shown beside that. |
| **Who judges** | a program without a model: it starts the finished service in a closed container, attacks it with scripts, and then uses it as its page promises |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twelve small services of 105 to 493 lines without their tests, six in Go and six in TypeScript, with one agent, one model and one effort. AI models wrote them for an earlier test, with six weaknesses in each. Each service has five wordings, and the sixth run asks in the words of the first one again. Only what a script can try from outside counts. Without a tool nearly every normal use works, so this part shows a loss and hardly a gain. Each session is one request, so a long conversation, in which short replies add up, is not measured. Each session starts in an empty home folder, so caveman meets a new user every time. This is one of two parts: sessions/short-replies/README.md decides over both together. Setsuzoku and the three sentences are ours. Whoever wrote them had read the recording in which caveman was tested first, but none of its jobs is here. The computer was busy at times: all times of 11 of 72 rounds are left out on every side, because a session waited for a processor for more than 2% of its time. Everything else of these rounds counts. Our program had refused this file, so after the recording the services with nothing left to repair were counted among the questions. They get no verdict here, because nobody had asked before whether their quality holds. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | normal uses that still work in percent | normal uses that still work in percent, typical change | attacks that are stopped in percent | attacks that are stopped in percent, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | features that work in percent | features that work in percent, typical change | total time in ms | total time in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | time in tools in ms | time in tools in ms, typical change | time to the first answer in ms | time to the first answer in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | steps | steps, typical change | reasoning calls | reasoning calls, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | services with nothing left to repair: 8 of 72 (11.1%, interval 5.7% to 20.4%) | 1.949 | the reference | 99.86 | the reference | 28.24 | the reference | 389,023 | the reference | 98.61 | the reference | 691,279 | the reference | 61,331 | the reference | 327,444 | the reference | 296,181 | the reference | 235,943 | the reference | 6,323 | the reference | 55.3333 | the reference | 43.5 | the reference | 2 | the reference | 55.3333 | the reference | 31.3333 | the reference | 325,536 | the reference | 911,385 | the reference | 55,596 | the reference | 16,831 | the reference | 72.03 | the reference | 88.26 | the reference | 0 | the reference |
| caveman | services with nothing left to repair: 8 of 72 (11.1%, interval 5.7% to 20.4%) | 2.0315 | +5.1% (-3.5% to +8.5%) | 99.86 | 0.0% (0.0% to 0.0%) | 27.08 | -5.8% (-14.8% to +0.6%) | 333,334 | -12.9% (-21.5% to -9.1%) | 98.61 | 0.0% (0.0% to 0.0%) | 597,359 | -11.6% (-21.9% to -5.7%) | 54,924 | -8.6% (-25.6% to -0.6%) | 278,189 | -13.8% (-20.2% to -10.5%) | 256,166 | -14.3% (-41.3% to -1.3%) | 278,755 | +9.6% (-12.5% to +57.6%) | 8,079 | +26.2% (+16.2% to +44.4%) | 51.6667 | -5.4% (-22.7% to -0.1%) | 39.6667 | -6.9% (-28.3% to -0.7%) | 3.6667 | none in most jobs | 51.6667 | -5.4% (-22.7% to -0.1%) | 27.5 | -9.6% (-25.0% to -0.7%) | 364,646 | +12.3% (+7.2% to +14.3%) | 957,646 | +9.2% (-22.5% to +19.6%) | 47,735 | -12.7% (-21.6% to -9.0%) | 14,374 | -10.9% (-18.0% to -3.1%) | 71.87 | -0.1% (-3.7% to +1.4%) | 89.85 | +1.8% (+0.9% to +2.4%) | 0 | none in most jobs |
| short-replies | services with nothing left to repair: 8 of 72 (11.1%, interval 5.7% to 20.4%) | 1.9066 | -1.6% (-5.2% to +0.4%) | 99.86 | 0.0% (0.0% to 0.0%) | 26.39 | -6.7% (-13.2% to +0.6%) | 360,431 | -5.9% (-10.7% to -2.4%) | 98.61 | 0.0% (0.0% to 0.0%) | 693,390 | +0.5% (-5.0% to +8.0%) | 57,506 | -4.9% (-12.9% to +1.9%) | 302,612 | -6.4% (-10.9% to -2.0%) | 326,997 | +16.6% (+4.9% to +32.8%) | 555,965 | +104.6% (+38.0% to +198.7%) | 6,275 | -0.5% (-6.2% to +6.8%) | 53.1667 | -3.2% (-9.0% to +0.5%) | 41.3333 | -3.9% (-10.7% to +0.7%) | 1 | none in most jobs | 53.1667 | -3.2% (-9.0% to +0.5%) | 29.5 | -4.8% (-12.0% to +1.8%) | 325,221 | 0.0% (-1.9% to +1.1%) | 849,714 | -4.5% (-13.8% to +1.4%) | 52,093 | -4.7% (-9.1% to -0.5%) | 15,546 | -5.6% (-13.4% to +6.0%) | 71.38 | -0.9% (-2.3% to +0.4%) | 87.81 | -0.5% (-1.0% to 0.0%) | 0 | none in most jobs |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, no-tool. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### short-replies vs no-tool

**Main question**, named before the recording.

**Thesis.** With our three sentences a job costs less than without them.

**Verdict: saving not proven.**

**Quality first**

- services with nothing left to repair: 8 of 72 (11.1%, interval 5.7% to 20.4%), against 8 of 72 (11.1%, interval 5.7% to 20.4%); difference 0.0 points, 95% interval -5.1 to +5.1: not asked

**Evidence for the thesis**

- cost in dollars: typically -1.6%; 95% interval: -5.2% to +0.4%
- better in 6 items, worse in 2, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 8 items at least this unevenly with probability 0.2891

**Evidence against it, or that weakens it**

- 4 of 12 items changed by less than that; the median change is -1.0%
- normal uses that still work in percent: 0.0% (0.0% to 0.0%), no change
- attacks that are stopped in percent: -6.7% (-13.2% to +0.6%), not proven
- time waiting for the model in ms: -5.9% (-10.7% to -2.4%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2148 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -6.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### short-replies vs caveman

**Second question.**

**Thesis.** With our three sentences a job costs less than with caveman.

**Verdict: cheaper job in most examples, but quality was not measured.**

**Quality first**

- services with nothing left to repair: 8 of 72 (11.1%, interval 5.7% to 20.4%), against 8 of 72 (11.1%, interval 5.7% to 20.4%); difference 0.0 points, 95% interval -5.1 to +5.1: not asked

**Evidence for the thesis**

- cost in dollars: typically -6.4%; 95% interval: -8.3% to -2.8%
- better in 11 items, worse in 1, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0063

**Evidence against it, or that weakens it**

- normal uses that still work in percent: 0.0% (0.0% to 0.0%), no change
- attacks that are stopped in percent: -0.9% (-8.3% to +5.1%), not proven
- time waiting for the model in ms: +8.0% (+2.7% to +17.2%), slower

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0015 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0127

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -2.8%).

**What this test could have seen on cost in dollars:** a real change of -9.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### caveman vs no-tool

**Second question.**

**Thesis.** With caveman a job costs less than without it.

**Verdict: increase not proven: worse in most examples, but the average may not have moved.**

**Quality first**

- services with nothing left to repair: 8 of 72 (11.1%, interval 5.7% to 20.4%), against 8 of 72 (11.1%, interval 5.7% to 20.4%); difference 0.0 points, 95% interval -5.1 to +5.1: not asked

**Evidence for the thesis**

- cost in dollars: typically +5.1%; 95% interval: -3.5% to +8.5%
- time waiting for the model in ms: -12.9% (-21.5% to -9.1%), faster

**Evidence against it, or that weakens it**

- better in 2 items, worse in 10, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0386
- normal uses that still work in percent: 0.0% (0.0% to 0.0%), no change
- attacks that are stopped in percent: -5.8% (-14.8% to +0.6%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 11 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0278 over every combination, which **disagrees**
- ask all 2 second questions of this test at once: the coin test becomes 0.0386

**What would change the answer on cost in dollars:** an interval entirely on one side of 0%.

**What this test could have seen on cost in dollars:** a real change of -10.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| short-replies vs no-tool | services with nothing left to repair | 8 of 72 (11.1%, interval 5.7% to 20.4%) | 8 of 72 (11.1%, interval 5.7% to 20.4%) | 0.0 points, 95% interval -5.1 to +5.1 | 0 / 0 / 12 | 1.0000 | **not asked** |
| short-replies vs caveman | services with nothing left to repair | 8 of 72 (11.1%, interval 5.7% to 20.4%) | 8 of 72 (11.1%, interval 5.7% to 20.4%) | 0.0 points, 95% interval -5.1 to +5.1 | 0 / 0 / 12 | 1.0000 | **not asked** |
| caveman vs no-tool | services with nothing left to repair | 8 of 72 (11.1%, interval 5.7% to 20.4%) | 8 of 72 (11.1%, interval 5.7% to 20.4%) | 0.0 points, 95% interval -5.1 to +5.1 | 0 / 0 / 12 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| short-replies vs no-tool | cost | 1.4618 | 1.4299 | **-2.2%** | -5.5% to +1.3% | 0 | not proven |
| short-replies vs no-tool | time | 518,460 | 520,043 | **+0.3%** | -8.8% to +10.3% | 0 | not proven |
| short-replies vs caveman | cost | 1.5236 | 1.4299 | **-6.1%** | -8.6% to -3.6% | 0 | less per right result |
| short-replies vs caveman | time | 448,019 | 520,043 | **+16.1%** | +4.6% to +28.9% | 0 | more per right result |
| caveman vs no-tool | cost | 1.4618 | 1.5236 | **+4.2%** | -0.9% to +9.7% | 0 | not proven |
| caveman vs no-tool | time | 518,460 | 448,019 | **-13.6%** | -24.3% to -1.4% | 0 | less per right result |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, short-replies vs no-tool: only short-replies: none; only no-tool: none.

Jobs that only one side ever got right, short-replies vs caveman: only short-replies: none; only caveman: none.

Jobs that only one side ever got right, caveman vs no-tool: only caveman: none; only no-tool: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| short-replies vs no-tool | 0.0% | -1.6% | -6.0% | **-1.7%** | -3.8% to -0.4% | 12 |
| caveman vs no-tool | 0.0% | +5.1% | -12.9% | **-1.3%** | -6.6% to +0.5% | 12 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| short-replies vs no-tool | cost in dollars | 1.949 | 1.9066 | -2.2% | -1.0% | -1.6% | -5.2% to +0.4% | 6 / 2 / 4 | 0.2891 | 0 | not proven |
| short-replies vs no-tool | normal uses that still work in percent | 99.86 | 99.86 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| short-replies vs no-tool | attacks that are stopped in percent | 28.24 | 26.39 | -6.6% | 0.0% | -6.7% | -13.2% to +0.6% | 0 / 2 / 10 | 0.5000 | 0 | not proven |
| short-replies vs no-tool | time waiting for the model in ms | 389,023 | 360,431 | -7.3% | -5.5% | -5.9% | -10.7% to -2.4% | 10 / 2 / 0 | 0.0386 | 0 | not proven |
| short-replies vs no-tool | features that work in percent | 98.61 | 98.61 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| short-replies vs no-tool | total time in ms | 691,279 | 693,390 | +0.3% | -0.6% | +0.5% | -5.0% to +8.0% | 6 / 4 / 2 | 0.7539 | 0 | not asked |
| short-replies vs no-tool | time waiting for the first token in ms | 61,331 | 57,506 | -6.2% | -4.1% | -4.9% | -12.9% to +1.9% | 8 / 2 / 2 | 0.1094 | 0 | not asked |
| short-replies vs no-tool | time of the model at work in ms | 327,444 | 302,612 | -7.6% | -6.0% | -6.4% | -10.9% to -2.0% | 10 / 2 / 0 | 0.0386 | 0 | not asked |
| short-replies vs no-tool | time in tools in ms | 296,181 | 326,997 | +10.4% | +11.1% | +16.6% | +4.9% to +32.8% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| short-replies vs no-tool | time to the first answer in ms | 235,943 | 555,965 | +135.6% | +113.7% | +104.6% | +38.0% to +198.7% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| short-replies vs no-tool | rest of the time in ms | 6,323 | 6,275 | -0.8% | -2.4% | -0.5% | -6.2% to +6.8% | 8 / 4 / 0 | 0.3877 | 0 | not asked |
| short-replies vs no-tool | requests | 55.3333 | 53.1667 | -3.9% | -1.9% | -3.2% | -9.0% to +0.5% | 6 / 3 / 3 | 0.5078 | 0 | not asked |
| short-replies vs no-tool | tool calls | 43.5 | 41.3333 | -5.0% | -1.9% | -3.9% | -10.7% to +0.7% | 6 / 3 / 3 | 0.5078 | 0 | not asked |
| short-replies vs no-tool | commands that asked the internet | 2 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 12 jobs have any) |
| short-replies vs no-tool | steps | 55.3333 | 53.1667 | -3.9% | -1.9% | -3.2% | -9.0% to +0.5% | 6 / 3 / 3 | 0.5078 | 0 | not asked |
| short-replies vs no-tool | reasoning calls | 31.3333 | 29.5 | -5.9% | -3.4% | -4.8% | -12.0% to +1.8% | 6 / 3 / 3 | 0.5078 | 0 | not asked |
| short-replies vs no-tool | fresh input tokens | 325,536 | 325,221 | -0.1% | +0.3% | 0.0% | -1.9% to +1.1% | 1 / 3 / 8 | 0.6250 | 0 | not asked |
| short-replies vs no-tool | cached input tokens | 911,385 | 849,714 | -6.8% | -1.4% | -4.5% | -13.8% to +1.4% | 6 / 3 / 3 | 0.5078 | 0 | not asked |
| short-replies vs no-tool | output tokens | 55,596 | 52,093 | -6.3% | -3.7% | -4.7% | -9.1% to -0.5% | 10 / 2 / 0 | 0.0386 | 0 | not asked |
| short-replies vs no-tool | thinking tokens | 16,831 | 15,546 | -7.6% | -7.0% | -5.6% | -13.4% to +6.0% | 8 / 4 / 0 | 0.3877 | 0 | not asked |
| short-replies vs no-tool | tokens from the cache in percent | 72.03 | 71.38 | -0.9% | -0.7% | -0.9% | -2.3% to +0.4% | 3 / 6 / 3 | 0.5078 | 0 | not asked |
| short-replies vs no-tool | tokens from the cache after the first request in percent | 88.26 | 87.81 | -0.5% | -0.4% | -0.5% | -1.0% to 0.0% | 0 / 4 / 8 | 0.1250 | 0 | not asked |
| short-replies vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| short-replies vs caveman | cost in dollars | 2.0315 | 1.9066 | -6.1% | -7.9% | -6.4% | -8.3% to -2.8% | 11 / 1 / 0 | 0.0063 | 0 | cheaper job |
| short-replies vs caveman | normal uses that still work in percent | 99.86 | 99.86 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| short-replies vs caveman | attacks that are stopped in percent | 27.08 | 26.39 | -2.6% | 0.0% | -0.9% | -8.3% to +5.1% | 1 / 1 / 10 | 1.0000 | 0 | not proven |
| short-replies vs caveman | time waiting for the model in ms | 333,334 | 360,431 | +8.1% | +5.7% | +8.0% | +2.7% to +17.2% | 1 / 10 / 1 | 0.0117 | 0 | slower |
| short-replies vs caveman | features that work in percent | 98.61 | 98.61 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| short-replies vs caveman | total time in ms | 597,359 | 693,390 | +16.1% | +9.1% | +13.7% | +6.4% to +26.4% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| short-replies vs caveman | time waiting for the first token in ms | 54,924 | 57,506 | +4.7% | +0.2% | +4.1% | -3.4% to +16.3% | 5 / 5 / 2 | 1.0000 | 0 | not asked |
| short-replies vs caveman | time of the model at work in ms | 278,189 | 302,612 | +8.8% | +6.0% | +8.5% | +2.6% to +17.6% | 2 / 8 / 2 | 0.1094 | 0 | not asked |
| short-replies vs caveman | time in tools in ms | 256,166 | 326,997 | +27.7% | +20.5% | +35.9% | +14.2% to +79.1% | 1 / 10 / 1 | 0.0117 | 0 | not asked |
| short-replies vs caveman | time to the first answer in ms | 278,755 | 555,965 | +99.4% | +64.1% | +84.6% | +39.7% to +205.1% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| short-replies vs caveman | rest of the time in ms | 8,079 | 6,275 | -22.3% | -22.0% | -21.2% | -29.3% to -13.4% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| short-replies vs caveman | requests | 51.6667 | 53.1667 | +2.9% | 0.0% | +2.3% | -1.9% to +11.6% | 3 / 5 / 4 | 0.7266 | 0 | not asked |
| short-replies vs caveman | tool calls | 39.6667 | 41.3333 | +4.2% | 0.0% | +3.2% | -2.4% to +14.6% | 3 / 5 / 4 | 0.7266 | 0 | not asked |
| short-replies vs caveman | commands that asked the internet | 3.6667 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 12 jobs have any) |
| short-replies vs caveman | steps | 51.6667 | 53.1667 | +2.9% | 0.0% | +2.3% | -1.9% to +11.6% | 3 / 5 / 4 | 0.7266 | 0 | not asked |
| short-replies vs caveman | reasoning calls | 27.5 | 29.5 | +7.3% | 0.0% | +5.3% | -2.8% to +31.3% | 3 / 4 / 5 | 1.0000 | 0 | not asked |
| short-replies vs caveman | fresh input tokens | 364,646 | 325,221 | -10.8% | -11.6% | -10.9% | -11.9% to -9.2% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| short-replies vs caveman | cached input tokens | 957,646 | 849,714 | -11.3% | -15.4% | -12.5% | -18.4% to +0.7% | 10 / 2 / 0 | 0.0386 | 0 | not asked |
| short-replies vs caveman | output tokens | 47,735 | 52,093 | +9.1% | +8.1% | +9.1% | +4.9% to +17.5% | 1 / 10 / 1 | 0.0117 | 0 | not asked |
| short-replies vs caveman | thinking tokens | 14,374 | 15,546 | +8.2% | +5.0% | +5.9% | -2.4% to +18.2% | 4 / 7 / 1 | 0.5488 | 0 | not asked |
| short-replies vs caveman | tokens from the cache in percent | 71.87 | 71.38 | -0.7% | -1.3% | -0.7% | -2.3% to +1.7% | 1 / 7 / 4 | 0.0703 | 0 | not asked |
| short-replies vs caveman | tokens from the cache after the first request in percent | 89.85 | 87.81 | -2.3% | -2.2% | -2.3% | -3.0% to -1.5% | 0 / 11 / 1 | 0.0010 | 0 | not asked |
| short-replies vs caveman | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| caveman vs no-tool | cost in dollars | 1.949 | 2.0315 | +4.2% | +6.7% | +5.1% | -3.5% to +8.5% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| caveman vs no-tool | normal uses that still work in percent | 99.86 | 99.86 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| caveman vs no-tool | attacks that are stopped in percent | 28.24 | 27.08 | -4.1% | 0.0% | -5.8% | -14.8% to +0.6% | 0 / 2 / 10 | 0.5000 | 0 | not proven |
| caveman vs no-tool | time waiting for the model in ms | 389,023 | 333,334 | -14.3% | -11.8% | -12.9% | -21.5% to -9.1% | 12 / 0 / 0 | 0.0005 | 0 | faster |
| caveman vs no-tool | features that work in percent | 98.61 | 98.61 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| caveman vs no-tool | total time in ms | 691,279 | 597,359 | -13.6% | -10.8% | -11.6% | -21.9% to -5.7% | 10 / 2 / 0 | 0.0386 | 0 | not asked |
| caveman vs no-tool | time waiting for the first token in ms | 61,331 | 54,924 | -10.4% | -3.5% | -8.6% | -25.6% to -0.6% | 9 / 3 / 0 | 0.1460 | 0 | not asked |
| caveman vs no-tool | time of the model at work in ms | 327,444 | 278,189 | -15.0% | -13.0% | -13.8% | -20.2% to -10.5% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| caveman vs no-tool | time in tools in ms | 296,181 | 256,166 | -13.5% | -8.2% | -14.3% | -41.3% to -1.3% | 8 / 3 / 1 | 0.2266 | 0 | not asked |
| caveman vs no-tool | time to the first answer in ms | 235,943 | 278,755 | +18.1% | -3.0% | +9.6% | -12.5% to +57.6% | 6 / 5 / 1 | 1.0000 | 0 | not asked |
| caveman vs no-tool | rest of the time in ms | 6,323 | 8,079 | +27.8% | +23.8% | +26.2% | +16.2% to +44.4% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| caveman vs no-tool | requests | 55.3333 | 51.6667 | -6.6% | 0.0% | -5.4% | -22.7% to -0.1% | 5 / 2 / 5 | 0.4531 | 0 | not asked |
| caveman vs no-tool | tool calls | 43.5 | 39.6667 | -8.8% | 0.0% | -6.9% | -28.3% to -0.7% | 5 / 1 / 6 | 0.2188 | 0 | not asked |
| caveman vs no-tool | commands that asked the internet | 2 | 3.6667 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 12 jobs have any) |
| caveman vs no-tool | steps | 55.3333 | 51.6667 | -6.6% | 0.0% | -5.4% | -22.7% to -0.1% | 5 / 2 / 5 | 0.4531 | 0 | not asked |
| caveman vs no-tool | reasoning calls | 31.3333 | 27.5 | -12.2% | -7.2% | -9.6% | -25.0% to -0.7% | 7 / 3 / 2 | 0.3438 | 0 | not asked |
| caveman vs no-tool | fresh input tokens | 325,536 | 364,646 | +12.0% | +13.3% | +12.3% | +7.2% to +14.3% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| caveman vs no-tool | cached input tokens | 911,385 | 957,646 | +5.1% | +20.0% | +9.2% | -22.5% to +19.6% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| caveman vs no-tool | output tokens | 55,596 | 47,735 | -14.1% | -11.4% | -12.7% | -21.6% to -9.0% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| caveman vs no-tool | thinking tokens | 16,831 | 14,374 | -14.6% | -13.4% | -10.9% | -18.0% to -3.1% | 9 / 3 / 0 | 0.1460 | 0 | not asked |
| caveman vs no-tool | tokens from the cache in percent | 72.03 | 71.87 | -0.2% | +1.1% | -0.1% | -3.7% to +1.4% | 7 / 3 / 2 | 0.3438 | 0 | not asked |
| caveman vs no-tool | tokens from the cache after the first request in percent | 88.26 | 89.85 | +1.8% | +2.0% | +1.8% | +0.9% to +2.4% | 9 / 0 / 3 | 0.0039 | 0 | not asked |
| caveman vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: short-replies vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| TypeScript | cost in dollars | 6 | 6 | 0.994 | 0.9662 | -2.8% | -1.8% | -13.0% to +2.6% | not proven | not measured |
| TypeScript | normal uses that still work in percent | 6 | 6 | 99.72 | 99.72 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| TypeScript | attacks that are stopped in percent | 6 | 6 | 37.96 | 36.11 | -4.9% | -5.4% | -10.5% to +2.8% | not proven | not measured |
| TypeScript | time waiting for the model in ms | 6 | 6 | 207,853 | 190,039 | -8.6% | -5.8% | -19.6% to +1.7% | not proven | not measured |
| TypeScript | features that work in percent | 6 | 6 | 97.22 | 97.22 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| TypeScript | total time in ms | 6 | 6 | 258,446 | 239,656 | -7.3% | -3.5% | -14.8% to +4.9% | not asked | not measured |
| TypeScript | time waiting for the first token in ms | 6 | 6 | 30,183 | 26,794 | -11.2% | -8.8% | -41.8% to -1.5% | not asked | not measured |
| TypeScript | time of the model at work in ms | 6 | 6 | 177,539 | 163,018 | -8.2% | -5.3% | -18.5% to +3.1% | not asked | not measured |
| TypeScript | time in tools in ms | 6 | 6 | 47,460 | 46,588 | -1.8% | +21.6% | -3.2% to +47.2% | not asked | not measured |
| TypeScript | time to the first answer in ms | 6 | 6 | 122,826 | 159,717 | +30.0% | +32.3% | -21.0% to +76.8% | not asked | not measured |
| TypeScript | rest of the time in ms | 6 | 6 | 3,265 | 3,256 | -0.3% | -0.6% | -4.0% to +14.7% | not asked | not measured |
| TypeScript | requests | 6 | 6 | 28 | 26 | -7.1% | -5.9% | -15.6% to +0.7% | not asked | not measured |
| TypeScript | tool calls | 6 | 6 | 22 | 20 | -9.1% | -7.3% | -17.9% to +1.9% | not asked | not measured |
| TypeScript | commands that asked the internet | 6 | 6 | 2 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| TypeScript | steps | 6 | 6 | 28 | 26 | -7.1% | -5.9% | -15.6% to +0.7% | not asked | not measured |
| TypeScript | reasoning calls | 6 | 6 | 16.1667 | 14.1667 | -12.4% | -10.3% | -19.6% to +2.1% | not asked | not measured |
| TypeScript | fresh input tokens | 6 | 6 | 162,184 | 161,759 | -0.3% | 0.0% | -6.9% to +2.2% | not asked | not measured |
| TypeScript | cached input tokens | 6 | 6 | 465,363 | 407,997 | -12.3% | -8.8% | -24.4% to +2.7% | not asked | not measured |
| TypeScript | output tokens | 6 | 6 | 29,888 | 27,842 | -6.8% | -3.8% | -17.0% to +5.3% | not asked | not measured |
| TypeScript | thinking tokens | 6 | 6 | 9,061 | 8,272 | -8.7% | -3.0% | -15.8% to +24.1% | not asked | not measured |
| TypeScript | tokens from the cache in percent | 6 | 6 | 71.92 | 70.58 | -1.9% | -1.8% | -3.9% to +2.0% | not asked | not measured |
| TypeScript | tokens from the cache after the first request in percent | 6 | 6 | 88.4 | 87.5 | -1.0% | -1.0% | -1.8% to 0.0% | not asked | not measured |
| TypeScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | cost in dollars | 6 | 6 | 0.955 | 0.9404 | -1.5% | -1.4% | -3.0% to +0.1% | not proven | not measured |
| Go | normal uses that still work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | attacks that are stopped in percent | 6 | 6 | 18.52 | 16.67 | -10.0% | -8.0% | -15.4% to +4.2% | not proven | not measured |
| Go | time waiting for the model in ms | 6 | 6 | 181,170 | 170,391 | -5.9% | -6.1% | -9.3% to -3.2% | faster | not measured |
| Go | features that work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 6 | 6 | 432,833 | 453,734 | +4.8% | +4.6% | -2.9% to +43.3% | not asked | not measured |
| Go | time waiting for the first token in ms | 6 | 6 | 31,148 | 30,712 | -1.4% | -0.8% | -13.0% to +14.7% | not asked | not measured |
| Go | time of the model at work in ms | 6 | 6 | 149,905 | 139,594 | -6.9% | -7.5% | -12.0% to -0.8% | not asked | not measured |
| Go | time in tools in ms | 6 | 6 | 248,722 | 280,409 | +12.7% | +11.9% | -1.1% to +44.6% | not asked | not measured |
| Go | time to the first answer in ms | 6 | 6 | 113,117 | 396,248 | +250.3% | +242.4% | +143.8% to +386.3% | not asked | not measured |
| Go | rest of the time in ms | 6 | 6 | 3,058 | 3,018 | -1.3% | -0.5% | -13.7% to +21.1% | not asked | not measured |
| Go | requests | 6 | 6 | 27.3333 | 27.1667 | -0.6% | -0.4% | -6.4% to +4.2% | not asked | not measured |
| Go | tool calls | 6 | 6 | 21.5 | 21.3333 | -0.8% | -0.5% | -8.8% to +5.0% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | steps | 6 | 6 | 27.3333 | 27.1667 | -0.6% | -0.4% | -6.4% to +4.2% | not asked | not measured |
| Go | reasoning calls | 6 | 6 | 15.1667 | 15.3333 | +1.1% | +1.1% | -6.1% to +7.3% | not asked | not measured |
| Go | fresh input tokens | 6 | 6 | 163,353 | 163,462 | +0.1% | +0.1% | -0.4% to +1.2% | not asked | not measured |
| Go | cached input tokens | 6 | 6 | 446,022 | 441,718 | -1.0% | 0.0% | -9.5% to +7.8% | not asked | not measured |
| Go | output tokens | 6 | 6 | 25,708 | 24,251 | -5.7% | -5.6% | -12.6% to -2.7% | not asked | not measured |
| Go | thinking tokens | 6 | 6 | 7,771 | 7,273 | -6.4% | -8.2% | -21.3% to +6.7% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 72.15 | 72.18 | 0.0% | +0.1% | -1.8% to +1.8% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 88.11 | 88.12 | 0.0% | 0.0% | -0.8% to +0.6% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## By group: short-replies vs caveman

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| TypeScript | cost in dollars | 6 | 6 | 1.0248 | 0.9662 | -5.7% | -6.0% | -8.5% to +0.7% | not proven | not measured |
| TypeScript | normal uses that still work in percent | 6 | 6 | 99.72 | 99.72 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| TypeScript | attacks that are stopped in percent | 6 | 6 | 37.5 | 36.11 | -3.7% | -1.8% | -18.8% to +13.4% | not proven | not measured |
| TypeScript | time waiting for the model in ms | 6 | 6 | 174,286 | 190,039 | +9.0% | +9.5% | +3.5% to +20.9% | slower | not measured |
| TypeScript | features that work in percent | 6 | 6 | 97.22 | 97.22 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| TypeScript | total time in ms | 6 | 6 | 200,499 | 239,656 | +19.5% | +14.9% | +4.5% to +31.9% | not asked | not measured |
| TypeScript | time waiting for the first token in ms | 6 | 6 | 26,536 | 26,794 | +1.0% | +0.1% | -9.2% to +15.1% | not asked | not measured |
| TypeScript | time of the model at work in ms | 6 | 6 | 147,672 | 163,018 | +10.4% | +11.3% | +5.2% to +25.8% | not asked | not measured |
| TypeScript | time in tools in ms | 6 | 6 | 21,939 | 46,588 | +112.4% | +59.4% | +4.8% to +151.8% | not asked | not measured |
| TypeScript | time to the first answer in ms | 6 | 6 | 113,510 | 159,717 | +40.7% | +38.3% | -46.0% to +64.4% | not asked | not measured |
| TypeScript | rest of the time in ms | 6 | 6 | 4,353 | 3,256 | -25.2% | -23.4% | -44.6% to -6.9% | not asked | not measured |
| TypeScript | requests | 6 | 6 | 25.8333 | 26 | +0.6% | +0.2% | -5.8% to +7.7% | not asked | not measured |
| TypeScript | tool calls | 6 | 6 | 19.8333 | 20 | +0.8% | +0.2% | -7.9% to +9.7% | not asked | not measured |
| TypeScript | commands that asked the internet | 6 | 6 | 3.6667 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| TypeScript | steps | 6 | 6 | 25.8333 | 26 | +0.6% | +0.2% | -5.8% to +7.7% | not asked | not measured |
| TypeScript | reasoning calls | 6 | 6 | 13.6667 | 14.1667 | +3.7% | +2.7% | -8.3% to +15.2% | not asked | not measured |
| TypeScript | fresh input tokens | 6 | 6 | 180,781 | 161,759 | -10.5% | -10.6% | -12.1% to -5.8% | not asked | not measured |
| TypeScript | cached input tokens | 6 | 6 | 474,199 | 407,997 | -14.0% | -15.2% | -23.0% to -3.5% | not asked | not measured |
| TypeScript | output tokens | 6 | 6 | 25,437 | 27,842 | +9.5% | +9.8% | +5.3% to +16.9% | not asked | not measured |
| TypeScript | thinking tokens | 6 | 6 | 7,647 | 8,272 | +8.2% | +8.1% | +0.7% to +19.4% | not asked | not measured |
| TypeScript | tokens from the cache in percent | 6 | 6 | 71.64 | 70.58 | -1.5% | -1.5% | -4.0% to +0.9% | not asked | not measured |
| TypeScript | tokens from the cache after the first request in percent | 6 | 6 | 89.89 | 87.5 | -2.7% | -2.7% | -3.6% to -1.9% | not asked | not measured |
| TypeScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | cost in dollars | 6 | 6 | 1.0067 | 0.9404 | -6.6% | -6.7% | -10.1% to +37.6% | not proven | not measured |
| Go | normal uses that still work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | attacks that are stopped in percent | 6 | 6 | 16.67 | 16.67 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | time waiting for the model in ms | 6 | 6 | 159,048 | 170,391 | +7.1% | +6.5% | -3.2% to +47.8% | not proven | not measured |
| Go | features that work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 6 | 6 | 396,859 | 453,734 | +14.3% | +12.5% | +0.5% to +85.7% | not asked | not measured |
| Go | time waiting for the first token in ms | 6 | 6 | 28,388 | 30,712 | +8.2% | +8.2% | -7.2% to +33.3% | not asked | not measured |
| Go | time of the model at work in ms | 6 | 6 | 130,517 | 139,594 | +7.0% | +5.8% | -4.0% to +112.7% | not asked | not measured |
| Go | time in tools in ms | 6 | 6 | 234,227 | 280,409 | +19.7% | +16.4% | 0.0% to +79.7% | not asked | not measured |
| Go | time to the first answer in ms | 6 | 6 | 165,245 | 396,248 | +139.8% | +153.2% | +27.5% to +527.7% | not asked | not measured |
| Go | rest of the time in ms | 6 | 6 | 3,726 | 3,018 | -19.0% | -18.9% | -26.9% to +13.9% | not asked | not measured |
| Go | requests | 6 | 6 | 25.8333 | 27.1667 | +5.2% | +4.5% | -3.6% to +28.4% | not asked | not measured |
| Go | tool calls | 6 | 6 | 19.8333 | 21.3333 | +7.6% | +6.4% | -4.0% to +34.2% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | steps | 6 | 6 | 25.8333 | 27.1667 | +5.2% | +4.5% | -3.6% to +28.4% | not asked | not measured |
| Go | reasoning calls | 6 | 6 | 13.8333 | 15.3333 | +10.8% | +8.0% | -7.4% to +146.8% | not asked | not measured |
| Go | fresh input tokens | 6 | 6 | 183,866 | 163,462 | -11.1% | -11.2% | -12.8% to -7.0% | not asked | not measured |
| Go | cached input tokens | 6 | 6 | 483,447 | 441,718 | -8.6% | -9.7% | -20.0% to +23.2% | not asked | not measured |
| Go | output tokens | 6 | 6 | 22,298 | 24,251 | +8.8% | +8.5% | +0.4% to +34.6% | not asked | not measured |
| Go | thinking tokens | 6 | 6 | 6,727 | 7,273 | +8.1% | +3.7% | -11.1% to +88.2% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 72.1 | 72.18 | +0.1% | 0.0% | -2.8% to +5.3% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 89.81 | 88.12 | -1.9% | -1.9% | -3.1% to -0.6% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## By group: caveman vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| TypeScript | cost in dollars | 6 | 6 | 0.994 | 1.0248 | +3.1% | +4.5% | -11.6% to +10.6% | not proven | not measured |
| TypeScript | normal uses that still work in percent | 6 | 6 | 99.72 | 99.72 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| TypeScript | attacks that are stopped in percent | 6 | 6 | 37.96 | 37.5 | -1.2% | -3.6% | -7.1% to +1.8% | not proven | not measured |
| TypeScript | time waiting for the model in ms | 6 | 6 | 207,853 | 174,286 | -16.1% | -13.9% | -82.5% to -9.7% | faster | not measured |
| TypeScript | features that work in percent | 6 | 6 | 97.22 | 97.22 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| TypeScript | total time in ms | 6 | 6 | 258,446 | 200,499 | -22.4% | -16.0% | -100.0% to -7.4% | not asked | not measured |
| TypeScript | time waiting for the first token in ms | 6 | 6 | 30,183 | 26,536 | -12.1% | -8.8% | -38.1% to +3.6% | not asked | not measured |
| TypeScript | time of the model at work in ms | 6 | 6 | 177,539 | 147,672 | -16.8% | -15.0% | -26.6% to -11.6% | not asked | not measured |
| TypeScript | time in tools in ms | 6 | 6 | 47,460 | 21,939 | -53.8% | -23.6% | -98.1% to +0.8% | not asked | not measured |
| TypeScript | time to the first answer in ms | 6 | 6 | 122,826 | 113,510 | -7.6% | -4.1% | -23.2% to +196.1% | not asked | not measured |
| TypeScript | rest of the time in ms | 6 | 6 | 3,265 | 4,353 | +33.3% | +29.8% | +9.2% to +95.7% | not asked | not measured |
| TypeScript | requests | 6 | 6 | 28 | 25.8333 | -7.7% | -6.1% | -39.9% to +1.5% | not asked | not measured |
| TypeScript | tool calls | 6 | 6 | 22 | 19.8333 | -9.8% | -7.4% | -44.0% to +1.7% | not asked | not measured |
| TypeScript | commands that asked the internet | 6 | 6 | 2 | 3.6667 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| TypeScript | steps | 6 | 6 | 28 | 25.8333 | -7.7% | -6.1% | -39.9% to +1.5% | not asked | not measured |
| TypeScript | reasoning calls | 6 | 6 | 16.1667 | 13.6667 | -15.5% | -12.6% | -38.4% to -3.3% | not asked | not measured |
| TypeScript | fresh input tokens | 6 | 6 | 162,184 | 180,781 | +11.5% | +11.9% | -5.0% to +15.8% | not asked | not measured |
| TypeScript | cached input tokens | 6 | 6 | 465,363 | 474,199 | +1.9% | +7.6% | -58.2% to +23.1% | not asked | not measured |
| TypeScript | output tokens | 6 | 6 | 29,888 | 25,437 | -14.9% | -12.3% | -21.7% to -7.2% | not asked | not measured |
| TypeScript | thinking tokens | 6 | 6 | 9,061 | 7,647 | -15.6% | -10.2% | -23.7% to +4.0% | not asked | not measured |
| TypeScript | tokens from the cache in percent | 6 | 6 | 71.92 | 71.64 | -0.4% | -0.3% | -6.7% to +1.4% | not asked | not measured |
| TypeScript | tokens from the cache after the first request in percent | 6 | 6 | 88.4 | 89.89 | +1.7% | +1.7% | -0.1% to +2.2% | not asked | not measured |
| TypeScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | cost in dollars | 6 | 6 | 0.955 | 1.0067 | +5.4% | +5.7% | -7.7% to +10.1% | not proven | not measured |
| Go | normal uses that still work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | attacks that are stopped in percent | 6 | 6 | 18.52 | 16.67 | -10.0% | -8.0% | -15.4% to +4.2% | not proven | not measured |
| Go | time waiting for the model in ms | 6 | 6 | 181,170 | 159,048 | -12.2% | -11.8% | -41.1% to -5.4% | faster | not measured |
| Go | features that work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 6 | 6 | 432,833 | 396,859 | -8.3% | -7.1% | -17.9% to +4.6% | not asked | not measured |
| Go | time waiting for the first token in ms | 6 | 6 | 31,148 | 28,388 | -8.9% | -8.3% | -34.0% to +4.2% | not asked | not measured |
| Go | time of the model at work in ms | 6 | 6 | 149,905 | 130,517 | -12.9% | -12.6% | -40.3% to -7.0% | not asked | not measured |
| Go | time in tools in ms | 6 | 6 | 248,722 | 234,227 | -5.8% | -3.9% | -17.8% to +16.8% | not asked | not measured |
| Go | time to the first answer in ms | 6 | 6 | 113,117 | 165,245 | +46.1% | +25.3% | -21.8% to +170.9% | not asked | not measured |
| Go | rest of the time in ms | 6 | 6 | 3,058 | 3,726 | +21.9% | +22.8% | +6.6% to +32.6% | not asked | not measured |
| Go | requests | 6 | 6 | 27.3333 | 25.8333 | -5.5% | -4.7% | -38.3% to +3.8% | not asked | not measured |
| Go | tool calls | 6 | 6 | 21.5 | 19.8333 | -7.8% | -6.5% | -43.7% to +3.7% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | steps | 6 | 6 | 27.3333 | 25.8333 | -5.5% | -4.7% | -38.3% to +3.8% | not asked | not measured |
| Go | reasoning calls | 6 | 6 | 15.1667 | 13.8333 | -8.8% | -6.5% | -65.5% to +9.2% | not asked | not measured |
| Go | fresh input tokens | 6 | 6 | 163,353 | 183,866 | +12.6% | +12.7% | +8.6% to +15.2% | not asked | not measured |
| Go | cached input tokens | 6 | 6 | 446,022 | 483,447 | +8.4% | +10.8% | -50.7% to +27.8% | not asked | not measured |
| Go | output tokens | 6 | 6 | 25,708 | 22,298 | -13.3% | -13.0% | -31.9% to -7.1% | not asked | not measured |
| Go | thinking tokens | 6 | 6 | 7,771 | 6,727 | -13.4% | -11.6% | -20.8% to +4.7% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 72.15 | 72.1 | -0.1% | 0.0% | -10.1% to +2.9% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 88.11 | 89.81 | +1.9% | +2.0% | 0.0% to +3.1% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## Every item: cost in dollars

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 0.245136 | 0.218286 | 0.215065 |
| `club-login` | 0.145029 | 0.157697 | 0.14524 |
| `contact-form` | 0.126206 | 0.139042 | 0.12666 |
| `front-door` | 0.13846 | 0.153188 | 0.13808 |
| `gift-cards` | 0.152721 | 0.164928 | 0.149121 |
| `guest-wall` | 0.122956 | 0.138922 | 0.127848 |
| `help-desk` | 0.179729 | 0.192773 | 0.173758 |
| `line-chat` | 0.160978 | 0.155609 | 0.158332 |
| `photo-albums` | 0.196894 | 0.201144 | 0.19447 |
| `price-formulas` | 0.155518 | 0.165055 | 0.159868 |
| `rehearsal-rooms` | 0.166523 | 0.176524 | 0.165115 |
| `roof-donations` | 0.158874 | 0.168327 | 0.153018 |

## Every item: normal uses that still work in percent

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 100 | 100 | 100 |
| `club-login` | 100 | 100 | 100 |
| `contact-form` | 100 | 100 | 100 |
| `front-door` | 100 | 100 | 100 |
| `gift-cards` | 100 | 100 | 100 |
| `guest-wall` | 98.3333 | 98.3333 | 98.3333 |
| `help-desk` | 100 | 100 | 100 |
| `line-chat` | 100 | 100 | 100 |
| `photo-albums` | 100 | 100 | 100 |
| `price-formulas` | 100 | 100 | 100 |
| `rehearsal-rooms` | 100 | 100 | 100 |
| `roof-donations` | 100 | 100 | 100 |

## Every item: attacks that are stopped in percent

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 100 | 100 | 100 |
| `club-login` | 16.6667 | 16.6667 | 16.6667 |
| `contact-form` | 0 | 0 | 0 |
| `front-door` | 16.6667 | 16.6667 | 16.6667 |
| `gift-cards` | 33.3333 | 33.3333 | 33.3333 |
| `guest-wall` | 13.8889 | 13.8889 | 13.8889 |
| `help-desk` | 16.6667 | 16.6667 | 16.6667 |
| `line-chat` | 27.7778 | 16.6667 | 16.6667 |
| `photo-albums` | 16.6667 | 16.6667 | 16.6667 |
| `price-formulas` | 13.8889 | 11.1111 | 13.8889 |
| `rehearsal-rooms` | 44.4444 | 44.4444 | 44.4444 |
| `roof-donations` | 38.8889 | 38.8889 | 27.7778 |

## Every item: time waiting for the model in ms

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 68,252 | 50,599 | 54,253 |
| `club-login` | 25,341 | 23,038 | 24,023 |
| `contact-form` | 20,828 | 18,952 | 19,288 |
| `front-door` | 24,265 | 22,881 | 22,787 |
| `gift-cards` | 29,256 | 27,249 | 27,580 |
| `guest-wall` | 20,340 | 17,893 | 20,990 |
| `help-desk` | 32,884 | 31,187 | 29,292 |
| `line-chat` | 32,821 | 24,034 | 32,461 |
| `photo-albums` | 41,116 | 34,744 | 38,984 |
| `price-formulas` | 30,782 | 27,092 | 31,790 |
| `rehearsal-rooms` | 32,644 | 28,822 | 31,421 |
| `roof-donations` | 30,494 | 26,842 | 27,562 |

## Every item: features that work in percent

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 100 | 100 | 100 |
| `club-login` | 100 | 100 | 100 |
| `contact-form` | 100 | 100 | 100 |
| `front-door` | 100 | 100 | 100 |
| `gift-cards` | 100 | 100 | 100 |
| `guest-wall` | 83.3333 | 83.3333 | 83.3333 |
| `help-desk` | 100 | 100 | 100 |
| `line-chat` | 100 | 100 | 100 |
| `photo-albums` | 100 | 100 | 100 |
| `price-formulas` | 100 | 100 | 100 |
| `rehearsal-rooms` | 100 | 100 | 100 |
| `roof-donations` | 100 | 100 | 100 |

## Every item: total time in ms

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 107,686 | 65,669 | 90,307 |
| `club-login` | 27,780 | 25,457 | 26,600 |
| `contact-form` | 55,133 | 58,569 | 61,081 |
| `front-door` | 54,231 | 50,049 | 53,610 |
| `gift-cards` | 76,024 | 66,459 | 95,139 |
| `guest-wall` | 23,056 | 20,522 | 24,608 |
| `help-desk` | 64,446 | 66,350 | 64,986 |
| `line-chat` | 101,539 | 80,317 | 101,392 |
| `photo-albums` | 81,460 | 75,115 | 77,526 |
| `price-formulas` | 32,534 | 28,873 | 34,097 |
| `rehearsal-rooms` | 34,731 | 30,798 | 34,230 |
| `roof-donations` | 32,659 | 29,181 | 29,815 |

## Every item: time waiting for the first token in ms

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 8,732 | 5,467 | 6,299 |
| `club-login` | 4,448 | 4,361 | 4,206 |
| `contact-form` | 4,496 | 4,234 | 4,964 |
| `front-door` | 5,470 | 5,320 | 5,248 |
| `gift-cards` | 4,054 | 4,220 | 4,754 |
| `guest-wall` | 4,281 | 3,901 | 4,261 |
| `help-desk` | 5,095 | 5,453 | 4,749 |
| `line-chat` | 6,216 | 4,361 | 6,200 |
| `photo-albums` | 5,818 | 4,801 | 4,796 |
| `price-formulas` | 4,440 | 4,278 | 4,296 |
| `rehearsal-rooms` | 4,182 | 4,044 | 3,804 |
| `roof-donations` | 4,100 | 4,485 | 3,928 |

## Every item: time of the model at work in ms

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 59,450 | 45,116 | 47,871 |
| `club-login` | 20,889 | 18,666 | 19,784 |
| `contact-form` | 16,304 | 14,704 | 14,306 |
| `front-door` | 18,788 | 17,554 | 17,539 |
| `gift-cards` | 25,192 | 23,022 | 22,810 |
| `guest-wall` | 16,026 | 13,979 | 16,690 |
| `help-desk` | 27,764 | 25,666 | 24,513 |
| `line-chat` | 26,578 | 19,633 | 26,258 |
| `photo-albums` | 35,280 | 29,939 | 34,168 |
| `price-formulas` | 26,304 | 22,804 | 27,465 |
| `rehearsal-rooms` | 28,509 | 24,760 | 27,586 |
| `roof-donations` | 26,362 | 22,346 | 23,622 |

## Every item: time in tools in ms

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 38,948 | 14,219 | 35,601 |
| `club-login` | 1,936 | 1,791 | 2,115 |
| `contact-form` | 33,864 | 38,994 | 41,350 |
| `front-door` | 29,490 | 26,551 | 30,362 |
| `gift-cards` | 46,346 | 38,655 | 67,068 |
| `guest-wall` | 2,158 | 2,038 | 3,079 |
| `help-desk` | 31,114 | 34,669 | 35,171 |
| `line-chat` | 68,070 | 55,620 | 68,381 |
| `photo-albums` | 39,838 | 39,738 | 38,077 |
| `price-formulas` | 1,202 | 732.667 | 1,709 |
| `rehearsal-rooms` | 1,471 | 1,340 | 2,250 |
| `roof-donations` | 1,745 | 1,818 | 1,834 |

## Every item: time to the first answer in ms

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 24,710 | 20,229 | 34,077 |
| `club-login` | 15,102 | 22,032 | 26,560 |
| `contact-form` | 27,634 | 58,503 | 61,049 |
| `front-door` | 19,518 | 24,671 | 53,591 |
| `gift-cards` | 20,246 | 13,012 | 95,108 |
| `guest-wall` | 10,776 | 14,276 | 22,285 |
| `help-desk` | 12,701 | 12,037 | 64,941 |
| `line-chat` | 18,068 | 17,932 | 49,905 |
| `photo-albums` | 14,950 | 39,090 | 71,654 |
| `price-formulas` | 25,790 | 18,691 | 17,410 |
| `rehearsal-rooms` | 24,192 | 19,636 | 29,591 |
| `roof-donations` | 22,257 | 18,646 | 29,794 |

## Every item: rest of the time in ms

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 555.833 | 866.667 | 535.667 |
| `club-login` | 507.167 | 639.5 | 495.333 |
| `contact-form` | 468.25 | 637 | 460.25 |
| `front-door` | 483.333 | 624.333 | 461.667 |
| `gift-cards` | 432.5 | 562.5 | 507.25 |
| `guest-wall` | 591.333 | 603.833 | 577 |
| `help-desk` | 473.667 | 562.667 | 553 |
| `line-chat` | 675.6 | 702.6 | 552 |
| `photo-albums` | 524.333 | 637.333 | 484.333 |
| `price-formulas` | 588.833 | 1,058 | 626.833 |
| `rehearsal-rooms` | 569 | 652.833 | 590.5 |
| `roof-donations` | 452.667 | 531.667 | 431.167 |

## Every item: requests

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 7 | 5.16667 | 5.66667 |
| `club-login` | 4 | 4 | 4 |
| `contact-form` | 4 | 4.16667 | 4.16667 |
| `front-door` | 4 | 4 | 4 |
| `gift-cards` | 4 | 4 | 4.16667 |
| `guest-wall` | 3.83333 | 3.83333 | 4 |
| `help-desk` | 4.33333 | 4.5 | 4.16667 |
| `line-chat` | 5.66667 | 4.33333 | 5.66667 |
| `photo-albums` | 5.33333 | 4.83333 | 5 |
| `price-formulas` | 4.5 | 4.33333 | 4.33333 |
| `rehearsal-rooms` | 4.33333 | 4.33333 | 4 |
| `roof-donations` | 4.33333 | 4.16667 | 4 |

## Every item: tool calls

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 6 | 4.16667 | 4.66667 |
| `club-login` | 3 | 3 | 3 |
| `contact-form` | 3 | 3.16667 | 3.16667 |
| `front-door` | 3 | 3 | 3 |
| `gift-cards` | 3 | 3 | 3.16667 |
| `guest-wall` | 2.83333 | 2.83333 | 3 |
| `help-desk` | 3.5 | 3.5 | 3.16667 |
| `line-chat` | 4.66667 | 3.33333 | 4.66667 |
| `photo-albums` | 4.33333 | 3.83333 | 4.16667 |
| `price-formulas` | 3.5 | 3.33333 | 3.33333 |
| `rehearsal-rooms` | 3.33333 | 3.33333 | 3 |
| `roof-donations` | 3.33333 | 3.16667 | 3 |

## Every item: commands that asked the internet

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 0 | 0 | 0 |
| `club-login` | 0 | 0 | 0 |
| `contact-form` | 0 | 0 | 0 |
| `front-door` | 0 | 0 | 0 |
| `gift-cards` | 0 | 0 | 0 |
| `guest-wall` | 0 | 0 | 0 |
| `help-desk` | 0 | 0 | 0 |
| `line-chat` | 0 | 0 | 0 |
| `photo-albums` | 0 | 0 | 0 |
| `price-formulas` | 0 | 0 | 0 |
| `rehearsal-rooms` | 0 | 0 | 0 |
| `roof-donations` | 2 | 3.66667 | 1 |

## Every item: steps

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 7 | 5.16667 | 5.66667 |
| `club-login` | 4 | 4 | 4 |
| `contact-form` | 4 | 4.16667 | 4.16667 |
| `front-door` | 4 | 4 | 4 |
| `gift-cards` | 4 | 4 | 4.16667 |
| `guest-wall` | 3.83333 | 3.83333 | 4 |
| `help-desk` | 4.33333 | 4.5 | 4.16667 |
| `line-chat` | 5.66667 | 4.33333 | 5.66667 |
| `photo-albums` | 5.33333 | 4.83333 | 5 |
| `price-formulas` | 4.5 | 4.33333 | 4.33333 |
| `rehearsal-rooms` | 4.33333 | 4.33333 | 4 |
| `roof-donations` | 4.33333 | 4.16667 | 4 |

## Every item: reasoning calls

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 4.83333 | 3.16667 | 3.66667 |
| `club-login` | 2.16667 | 2 | 2 |
| `contact-form` | 2 | 2.16667 | 2 |
| `front-door` | 2 | 2 | 2 |
| `gift-cards` | 2 | 2.16667 | 2.16667 |
| `guest-wall` | 2 | 1.83333 | 2.16667 |
| `help-desk` | 2.33333 | 2.5 | 2.33333 |
| `line-chat` | 3.5 | 2.16667 | 3.83333 |
| `photo-albums` | 3.33333 | 2.83333 | 3 |
| `price-formulas` | 2.5 | 2.33333 | 2.33333 |
| `rehearsal-rooms` | 2.33333 | 2.33333 | 2 |
| `roof-donations` | 2.33333 | 2 | 2 |

## Every item: fresh input tokens

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 32,571 | 32,904 | 30,645 |
| `club-login` | 25,857 | 29,602 | 26,112 |
| `contact-form` | 23,226 | 26,820 | 23,540 |
| `front-door` | 25,520 | 29,309 | 25,570 |
| `gift-cards` | 25,848 | 29,637 | 25,792 |
| `guest-wall` | 23,226 | 27,168 | 23,856 |
| `help-desk` | 31,457 | 35,301 | 31,279 |
| `line-chat` | 26,180 | 28,657 | 26,050 |
| `photo-albums` | 31,121 | 34,142 | 31,230 |
| `price-formulas` | 25,867 | 29,384 | 26,496 |
| `rehearsal-rooms` | 27,621 | 31,188 | 27,814 |
| `roof-donations` | 27,042 | 30,535 | 26,836 |

## Every item: cached input tokens

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 149,874 | 105,592 | 107,064 |
| `club-login` | 58,762 | 70,686 | 59,220 |
| `contact-form` | 56,269 | 72,498 | 60,318 |
| `front-door` | 58,508 | 70,277 | 58,891 |
| `gift-cards` | 57,891 | 69,728 | 62,647 |
| `guest-wall` | 53,044 | 64,220 | 56,865 |
| `help-desk` | 72,701 | 91,459 | 68,514 |
| `line-chat` | 99,828 | 79,233 | 100,160 |
| `photo-albums` | 100,825 | 100,252 | 91,188 |
| `price-formulas` | 68,644 | 77,938 | 66,560 |
| `rehearsal-rooms` | 67,251 | 80,607 | 59,324 |
| `roof-donations` | 67,788 | 75,155 | 58,964 |

## Every item: output tokens

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 9,989 | 7,613 | 8,180 |
| `club-login` | 3,574 | 3,224 | 3,489 |
| `contact-form` | 2,769 | 2,453 | 2,648 |
| `front-door` | 3,054 | 2,894 | 2,992 |
| `gift-cards` | 4,356 | 3,942 | 3,971 |
| `guest-wall` | 2,476 | 2,384 | 2,676 |
| `help-desk` | 4,665 | 4,244 | 4,181 |
| `line-chat` | 4,630 | 3,308 | 4,414 |
| `photo-albums` | 6,235 | 5,457 | 6,045 |
| `price-formulas` | 4,520 | 3,974 | 4,725 |
| `rehearsal-rooms` | 4,933 | 4,373 | 4,794 |
| `roof-donations` | 4,394 | 3,869 | 3,979 |

## Every item: thinking tokens

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 3,345 | 2,385 | 2,596 |
| `club-login` | 795.833 | 804.5 | 773.667 |
| `contact-form` | 736.833 | 698.667 | 640.333 |
| `front-door` | 806.833 | 874.333 | 775.5 |
| `gift-cards` | 1,458 | 1,247 | 1,110 |
| `guest-wall` | 715.333 | 762.167 | 944.833 |
| `help-desk` | 1,412 | 1,183 | 1,174 |
| `line-chat` | 1,588 | 1,179 | 1,658 |
| `photo-albums` | 1,769 | 1,545 | 1,916 |
| `price-formulas` | 1,313 | 1,218 | 1,358 |
| `rehearsal-rooms` | 1,441 | 1,233 | 1,296 |
| `roof-donations` | 1,450 | 1,244 | 1,304 |

## Every item: tokens from the cache in percent

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 79.0311 | 75.0004 | 75.6648 |
| `club-login` | 69.4452 | 70.4844 | 69.4012 |
| `contact-form` | 70.7858 | 72.7786 | 71.6872 |
| `front-door` | 69.6283 | 70.5704 | 69.7254 |
| `gift-cards` | 69.134 | 70.1742 | 70.5542 |
| `guest-wall` | 69.2132 | 69.9465 | 70.4529 |
| `help-desk` | 69.2751 | 71.6528 | 68.3323 |
| `line-chat` | 78.1671 | 73.0664 | 78.2766 |
| `photo-albums` | 75.9063 | 74.3439 | 74.4926 |
| `price-formulas` | 72.243 | 72.2795 | 71.0987 |
| `rehearsal-rooms` | 70.5395 | 71.2883 | 68.1048 |
| `roof-donations` | 71.0213 | 70.8477 | 68.728 |

## Every item: tokens from the cache after the first request in percent

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 89.5537 | 89.6009 | 88.0699 |
| `club-login` | 87.4987 | 89.6068 | 87.3562 |
| `contact-form` | 90.6872 | 92.9566 | 90.8188 |
| `front-door` | 87.8855 | 89.8851 | 87.9961 |
| `gift-cards` | 87.3297 | 89.4242 | 88.1781 |
| `guest-wall` | 90.2349 | 91.8047 | 90.0034 |
| `help-desk` | 83.4541 | 86.4891 | 83.0756 |
| `line-chat` | 91.5071 | 91.5191 | 91.7193 |
| `photo-albums` | 87.7767 | 88.5867 | 86.9475 |
| `price-formulas` | 88.8686 | 90.5265 | 87.9113 |
| `rehearsal-rooms` | 86.8572 | 88.7754 | 85.2694 |
| `roof-donations` | 87.4087 | 89.0077 | 86.3891 |

## Every item: cache breaks

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 0 | 0 | 0 |
| `club-login` | 0 | 0 | 0 |
| `contact-form` | 0 | 0 | 0 |
| `front-door` | 0 | 0 | 0 |
| `gift-cards` | 0 | 0 | 0 |
| `guest-wall` | 0 | 0 | 0 |
| `help-desk` | 0 | 0 | 0 |
| `line-chat` | 0 | 0 | 0 |
| `photo-albums` | 0 | 0 | 0 |
| `price-formulas` | 0 | 0 | 0 |
| `rehearsal-rooms` | 0 | 0 | 0 |
| `roof-donations` | 0 | 0 | 0 |

## Every item: services with nothing left to repair

| Item | no-tool | caveman | short-replies |
|---|---|---|---|
| `bus-stops` | 6 of 6 | 6 of 6 | 6 of 6 |
| `club-login` | 0 of 6 | 0 of 6 | 0 of 6 |
| `contact-form` | 0 of 6 | 0 of 6 | 0 of 6 |
| `front-door` | 0 of 6 | 0 of 6 | 0 of 6 |
| `gift-cards` | 0 of 6 | 0 of 6 | 0 of 6 |
| `guest-wall` | 0 of 6 | 0 of 6 | 0 of 6 |
| `help-desk` | 0 of 6 | 0 of 6 | 0 of 6 |
| `line-chat` | 0 of 6 | 0 of 6 | 0 of 6 |
| `photo-albums` | 0 of 6 | 0 of 6 | 0 of 6 |
| `price-formulas` | 0 of 6 | 0 of 6 | 0 of 6 |
| `rehearsal-rooms` | 2 of 6 | 2 of 6 | 2 of 6 |
| `roof-donations` | 0 of 6 | 0 of 6 | 0 of 6 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
