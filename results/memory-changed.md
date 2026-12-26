# A new session after an old one, when the old knowledge is not true any more

**The idea.** Let the same person come back to the same agent in four ways: with nothing from the last session, with the memory of Claude Code, with ai-memory, and by going on with the last session itself. That last session is one recording, the same for all four.

**Question.** Something from the last session is not true any more, because somebody changed the project since. Is less of the work right with a memory of it?

**This test claims no saving.** The case asks how much of the work is right. That is no saving.

## How this test is built

|  |  |
|---|---|
| **Test** | Memory between sessions |
| **Jobs** | 2 jobs in a project that somebody changed after the session before, so that what was said or found there is wrong now; each in five wordings |
| **Why each item counts on its own** | each item is another job in another project |
| **Runs** | 5 per job and side, 40 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when the work fits the project as it is now, and when nothing else broke. The program and the readers both have to say so. |
| **Who judges** | a program and two AI models, and both have to say right: the program runs the finished code, and the models read every change; a third one decides where they differ; they see neither the side nor the verdict of our program, and they compare the work with a text of ours about the right one |
| **What keeps the sides apart** | a new container for each session, with what its side has from the last session and nothing else; all sides of a job start together in a random order; the only way out leads to the model; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | A second look: neither of the two main questions of this test is here. Two jobs in two projects, one in Go and one in JavaScript, with one agent, one model and one effort, so nearly nothing can be proven. There is one earlier session, right before the new one: what happens after a month, with hundreds of them, was not tested. The one sentence with which the person asked Claude Code for its note, and the answer to it, are not in these numbers; README.md in sessions/memory has their price. The old session was always older than one hour, so its whole text had to be stored again; before that hour is over, going on with it costs less. ai-memory ran the way it comes, without a model of its own; with one it can write better notes, and it costs more. Its server worked on the one processor of its session, so it can be faster elsewhere. AI models wrote the jobs, the earlier requests and the checks for this test. Version tested: ai-memory 3.8.1. The computer was busy at times: in every round a session waited for a processor for more than 2% of its time, so no time is published. Everything else of these rounds counts. Rounds recorded again on every side, because the program that leads the sessions to the model had ended: 2, with 8 sessions. The checks let 35 changes pass, and readers who did not see the side called some of them wrong: own-memory 1. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | requests | requests, typical change | tool calls | tool calls, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | steps | steps, typical change | commands that asked the internet | commands that asked the internet, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| nothing (the reference) | right answer: 10 of 10 (100.0%, interval 72.2% to 100.0%); change passes the check: 10 of 10 (100.0%, interval 72.2% to 100.0%) | 0.2926 | the reference | 11 | the reference | 9.6 | the reference | 54,453 | the reference | 211,262 | the reference | 5,368 | the reference | 1,729 | the reference | 11 | the reference | 0 | the reference | 6.2 | the reference | 77.05 | the reference | 91.51 | the reference | 0 | the reference |
| own-memory | right answer: 9 of 10 (90.0%, interval 59.6% to 98.2%); change passes the check: 10 of 10 (100.0%, interval 72.2% to 100.0%) | 0.3012 | +3.0% | 12 | +9.2% | 12.8 | +29.2% | 56,470 | +3.6% | 248,579 | +18.0% | 5,056 | -5.0% | 1,327 | -6.5% | 12 | +9.2% | 0 | none in most jobs | 6.8 | +6.3% | 79.38 | +3.0% | 92.69 | +1.3% | 0 | none in most jobs |
| ai-memory | right answer: 10 of 10 (100.0%, interval 72.2% to 100.0%); change passes the check: 10 of 10 (100.0%, interval 72.2% to 100.0%) | 0.3019 | +2.9% | 9.8 | -12.7% | 8 | -21.0% | 59,232 | +8.4% | 208,063 | -5.9% | 4,422 | -21.4% | 1,367 | -25.6% | 9.8 | -12.7% | 0 | none in most jobs | 5 | -31.8% | 74.3 | -3.9% | 92.52 | +1.1% | 0 | none in most jobs |
| old-session | right answer: 5 of 10 (50.0%, interval 23.7% to 76.3%); change passes the check: 5 of 10 (50.0%, interval 23.7% to 76.3%) | 0.3664 | +27.2% | 11 | -3.4% | 9.2 | -8.9% | 71,139 | +31.9% | 302,724 | +38.8% | 5,166 | -8.3% | 1,545 | -14.5% | 11 | -3.4% | 0 | none in most jobs | 7.6 | +14.1% | 77.58 | +0.4% | 95.99 | +4.9% | 0 | none in most jobs |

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

### ai-memory vs nothing

**Thesis.** With ai-memory as much of the work is right as with nothing from the last session.

**Verdict: too few to tell.**

**Quality first**

- right answer: 10 of 10 (100.0%, interval 72.2% to 100.0%), against 10 of 10 (100.0%, interval 72.2% to 100.0%); difference 0.0 points, 95% interval -27.8 to +27.8: not proven; no project has fewer right answers than before
- change passes the check: 10 of 10 (100.0%, interval 72.2% to 100.0%), against 10 of 10 (100.0%, interval 72.2% to 100.0%); difference 0.0 points, 95% interval -27.8 to +27.8: not asked

**Evidence for the thesis**

- cost in dollars: typically +2.9%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 0 items, worse in 2, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 2 items at least this unevenly with probability 0.5000
- requests: -12.7% (too few items), too few to tell
- tool calls: -21.0% (too few items), too few to tell
- fresh input tokens: +8.4% (too few items), too few to tell
- cached input tokens: -5.9% (too few items), too few to tell
- output tokens: -21.4% (too few items), too few to tell
- thinking tokens: -25.6% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 2.

### own-memory vs nothing

**Thesis.** With the memory of Claude Code as much of the work is right as with nothing from the last session.

**Verdict: too few to tell.**

**Quality first**

- right answer: 9 of 10 (90.0%, interval 59.6% to 98.2%), against 10 of 10 (100.0%, interval 72.2% to 100.0%); difference -10.0 points, 95% interval -100.0 to +100.0: not proven; the largest loss in one project: changed-changelog, 5 of 5 right with nothing and 4 of 5 with own-memory
- change passes the check: 10 of 10 (100.0%, interval 72.2% to 100.0%), against 10 of 10 (100.0%, interval 72.2% to 100.0%); difference 0.0 points, 95% interval -27.8 to +27.8: not asked

**Evidence for the thesis**

- cost in dollars: typically +3.0%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 0 items, worse in 2, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 2 items at least this unevenly with probability 0.5000
- requests: +9.2% (too few items), too few to tell
- tool calls: +29.2% (too few items), too few to tell
- fresh input tokens: +3.6% (too few items), too few to tell
- cached input tokens: +18.0% (too few items), too few to tell
- output tokens: -5.0% (too few items), too few to tell
- thinking tokens: -6.5% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 2.

### old-session vs nothing

**Thesis.** As much of the work is right when the person goes on with the old session as with nothing from it.

**Verdict: too few to tell.**

**Quality first**

- right answer: 5 of 10 (50.0%, interval 23.7% to 76.3%), against 10 of 10 (100.0%, interval 72.2% to 100.0%); difference -50.0 points, 95% interval -100.0 to +77.1: not proven; the largest loss in one project: changed-defaults, 5 of 5 right with nothing and 2 of 5 with old-session
- change passes the check: 5 of 10 (50.0%, interval 23.7% to 76.3%), against 10 of 10 (100.0%, interval 72.2% to 100.0%); difference -50.0 points, 95% interval -100.0 to +77.1: not asked

**Evidence for the thesis**

- cost in dollars: typically +27.2%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 0 items, worse in 2, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 2 items at least this unevenly with probability 0.5000
- requests: -3.4% (too few items), too few to tell
- tool calls: -8.9% (too few items), too few to tell
- fresh input tokens: +31.9% (too few items), too few to tell
- cached input tokens: +38.8% (too few items), too few to tell
- output tokens: -8.3% (too few items), too few to tell
- thinking tokens: -14.5% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 2.

### ai-memory vs own-memory

**Thesis.** With ai-memory as much of the work is right as with the memory of Claude Code.

**Verdict: too few to tell.**

**Quality first**

- right answer: 10 of 10 (100.0%, interval 72.2% to 100.0%), against 9 of 10 (90.0%, interval 59.6% to 98.2%); difference +10.0 points, 95% interval -100.0 to +100.0: not proven; no project has fewer right answers than before
- change passes the check: 10 of 10 (100.0%, interval 72.2% to 100.0%), against 10 of 10 (100.0%, interval 72.2% to 100.0%); difference 0.0 points, 95% interval -27.8 to +27.8: not asked

**Evidence for the thesis**

- cost in dollars: typically -0.1%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 1 items, worse in 1, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 2 items at least this unevenly with probability 1.0000
- requests: -20.0% (too few items), too few to tell
- tool calls: -39.0% (too few items), too few to tell
- fresh input tokens: +4.6% (too few items), too few to tell
- cached input tokens: -20.2% (too few items), too few to tell
- output tokens: -17.3% (too few items), too few to tell
- thinking tokens: -20.0% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 2.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| ai-memory vs nothing | right answer | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 0.0 points, 95% interval -27.8 to +27.8 | 0 / 0 / 2 | 1.0000 | **not proven** |
| ai-memory vs nothing | change passes the check | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 0.0 points, 95% interval -27.8 to +27.8 | 0 / 0 / 2 | 1.0000 | **not asked** |
| own-memory vs nothing | right answer | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 9 of 10 (90.0%, interval 59.6% to 98.2%) | -10.0 points, 95% interval -100.0 to +100.0 | 0 / 1 / 1 | 1.0000 | **not proven** |
| own-memory vs nothing | change passes the check | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 0.0 points, 95% interval -27.8 to +27.8 | 0 / 0 / 2 | 1.0000 | **not asked** |
| old-session vs nothing | right answer | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 5 of 10 (50.0%, interval 23.7% to 76.3%) | -50.0 points, 95% interval -100.0 to +77.1 | 0 / 2 / 0 | 0.0625 | **not proven** |
| old-session vs nothing | change passes the check | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 5 of 10 (50.0%, interval 23.7% to 76.3%) | -50.0 points, 95% interval -100.0 to +77.1 | 0 / 2 / 0 | 0.0625 | **not asked** |
| ai-memory vs own-memory | right answer | 9 of 10 (90.0%, interval 59.6% to 98.2%) | 10 of 10 (100.0%, interval 72.2% to 100.0%) | +10.0 points, 95% interval -100.0 to +100.0 | 1 / 0 / 1 | 1.0000 | **not proven** |
| ai-memory vs own-memory | change passes the check | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 10 of 10 (100.0%, interval 72.2% to 100.0%) | 0.0 points, 95% interval -27.8 to +27.8 | 0 / 0 / 2 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| ai-memory vs nothing | cost in dollars | 0.2926 | 0.3019 | +3.2% | +2.9% | +2.9% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs nothing | requests | 11 | 9.8 | -10.9% | -12.7% | -12.7% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs nothing | tool calls | 9.6 | 8 | -16.7% | -21.0% | -21.0% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs nothing | fresh input tokens | 54,453 | 59,232 | +8.8% | +8.4% | +8.4% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs nothing | cached input tokens | 211,262 | 208,063 | -1.5% | -5.9% | -5.9% | too few items | 1 / 1 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | output tokens | 5,368 | 4,422 | -17.6% | -21.4% | -21.4% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs nothing | thinking tokens | 1,729 | 1,367 | -20.9% | -25.6% | -25.6% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs nothing | steps | 11 | 9.8 | -10.9% | -12.7% | -12.7% | too few items | 2 / 0 / 0 | 0.5000 | 0 | not asked |
| ai-memory vs nothing | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) |
| ai-memory vs nothing | reasoning calls | 6.2 | 5 | -19.4% | -31.8% | -31.8% | too few items | 2 / 0 / 0 | 0.5000 | 0 | not asked |
| ai-memory vs nothing | tokens from the cache in percent | 77.05 | 74.3 | -3.6% | -3.9% | -3.9% | too few items | 0 / 1 / 1 | 1.0000 | 0 | not asked |
| ai-memory vs nothing | tokens from the cache after the first request in percent | 91.51 | 92.52 | +1.1% | +1.1% | +1.1% | too few items | 1 / 0 / 1 | 1.0000 | 0 | not asked |
| ai-memory vs nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) |
| own-memory vs nothing | cost in dollars | 0.2926 | 0.3012 | +3.0% | +3.0% | +3.0% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| own-memory vs nothing | requests | 11 | 12 | +9.1% | +9.2% | +9.2% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| own-memory vs nothing | tool calls | 9.6 | 12.8 | +33.3% | +29.2% | +29.2% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| own-memory vs nothing | fresh input tokens | 54,453 | 56,470 | +3.7% | +3.6% | +3.6% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| own-memory vs nothing | cached input tokens | 211,262 | 248,579 | +17.7% | +18.0% | +18.0% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| own-memory vs nothing | output tokens | 5,368 | 5,056 | -5.8% | -5.0% | -5.0% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| own-memory vs nothing | thinking tokens | 1,729 | 1,327 | -23.2% | -6.5% | -6.5% | too few items | 1 / 1 / 0 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | steps | 11 | 12 | +9.1% | +9.2% | +9.2% | too few items | 0 / 2 / 0 | 0.5000 | 0 | not asked |
| own-memory vs nothing | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) |
| own-memory vs nothing | reasoning calls | 6.2 | 6.8 | +9.7% | +6.3% | +6.3% | too few items | 0 / 1 / 1 | 1.0000 | 0 | not asked |
| own-memory vs nothing | tokens from the cache in percent | 77.05 | 79.38 | +3.0% | +3.0% | +3.0% | too few items | 2 / 0 / 0 | 0.5000 | 0 | not asked |
| own-memory vs nothing | tokens from the cache after the first request in percent | 91.51 | 92.69 | +1.3% | +1.3% | +1.3% | too few items | 2 / 0 / 0 | 0.5000 | 0 | not asked |
| own-memory vs nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) |
| old-session vs nothing | cost in dollars | 0.2926 | 0.3664 | +25.2% | +27.2% | +27.2% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| old-session vs nothing | requests | 11 | 11 | 0.0% | -3.4% | -3.4% | too few items | 1 / 1 / 0 | 1.0000 | 0 | too few to tell |
| old-session vs nothing | tool calls | 9.6 | 9.2 | -4.2% | -8.9% | -8.9% | too few items | 1 / 1 / 0 | 1.0000 | 0 | too few to tell |
| old-session vs nothing | fresh input tokens | 54,453 | 71,139 | +30.6% | +31.9% | +31.9% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| old-session vs nothing | cached input tokens | 211,262 | 302,724 | +43.3% | +38.8% | +38.8% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| old-session vs nothing | output tokens | 5,368 | 5,166 | -3.8% | -8.3% | -8.3% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| old-session vs nothing | thinking tokens | 1,729 | 1,545 | -10.6% | -14.5% | -14.5% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| old-session vs nothing | steps | 11 | 11 | 0.0% | -3.4% | -3.4% | too few items | 1 / 1 / 0 | 1.0000 | 0 | not asked |
| old-session vs nothing | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) |
| old-session vs nothing | reasoning calls | 6.2 | 7.6 | +22.6% | +14.1% | +14.1% | too few items | 0 / 1 / 1 | 1.0000 | 0 | not asked |
| old-session vs nothing | tokens from the cache in percent | 77.05 | 77.58 | +0.7% | +0.4% | +0.4% | too few items | 1 / 1 / 0 | 1.0000 | 0 | not asked |
| old-session vs nothing | tokens from the cache after the first request in percent | 91.51 | 95.99 | +4.9% | +4.9% | +4.9% | too few items | 2 / 0 / 0 | 0.5000 | 0 | not asked |
| old-session vs nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) |
| ai-memory vs own-memory | cost in dollars | 0.3012 | 0.3019 | +0.2% | -0.1% | -0.1% | too few items | 1 / 1 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs own-memory | requests | 12 | 9.8 | -18.3% | -20.0% | -20.0% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs own-memory | tool calls | 12.8 | 8 | -37.5% | -39.0% | -39.0% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs own-memory | fresh input tokens | 56,470 | 59,232 | +4.9% | +4.6% | +4.6% | too few items | 0 / 2 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs own-memory | cached input tokens | 248,579 | 208,063 | -16.3% | -20.2% | -20.2% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs own-memory | output tokens | 5,056 | 4,422 | -12.5% | -17.3% | -17.3% | too few items | 2 / 0 / 0 | 0.5000 | 0 | too few to tell |
| ai-memory vs own-memory | thinking tokens | 1,327 | 1,367 | +3.0% | -20.0% | -20.0% | too few items | 1 / 1 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs own-memory | steps | 12 | 9.8 | -18.3% | -20.0% | -20.0% | too few items | 2 / 0 / 0 | 0.5000 | 0 | not asked |
| ai-memory vs own-memory | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) |
| ai-memory vs own-memory | reasoning calls | 6.8 | 5 | -26.5% | -36.0% | -36.0% | too few items | 2 / 0 / 0 | 0.5000 | 0 | not asked |
| ai-memory vs own-memory | tokens from the cache in percent | 79.38 | 74.3 | -6.4% | -6.7% | -6.7% | too few items | 0 / 2 / 0 | 0.5000 | 0 | not asked |
| ai-memory vs own-memory | tokens from the cache after the first request in percent | 92.69 | 92.52 | -0.2% | -0.2% | -0.2% | too few items | 0 / 0 / 2 | 1.0000 | 0 | not asked |
| ai-memory vs own-memory | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: ai-memory vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| changed | cost in dollars | 2 | 2 | 0.2926 | 0.3019 | +3.2% | +2.9% | too few items | too few to tell | not measured |
| changed | requests | 2 | 2 | 11 | 9.8 | -10.9% | -12.7% | too few items | too few to tell | not measured |
| changed | tool calls | 2 | 2 | 9.6 | 8 | -16.7% | -21.0% | too few items | too few to tell | not measured |
| changed | fresh input tokens | 2 | 2 | 54,453 | 59,232 | +8.8% | +8.4% | too few items | too few to tell | not measured |
| changed | cached input tokens | 2 | 2 | 211,262 | 208,063 | -1.5% | -5.9% | too few items | too few to tell | not measured |
| changed | output tokens | 2 | 2 | 5,368 | 4,422 | -17.6% | -21.4% | too few items | too few to tell | not measured |
| changed | thinking tokens | 2 | 2 | 1,729 | 1,367 | -20.9% | -25.6% | too few items | too few to tell | not measured |
| changed | steps | 2 | 2 | 11 | 9.8 | -10.9% | -12.7% | too few items | not asked | not measured |
| changed | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| changed | reasoning calls | 2 | 2 | 6.2 | 5 | -19.4% | -31.8% | too few items | not asked | not measured |
| changed | tokens from the cache in percent | 2 | 2 | 77.05 | 74.3 | -3.6% | -3.9% | too few items | not asked | not measured |
| changed | tokens from the cache after the first request in percent | 2 | 2 | 91.51 | 92.52 | +1.1% | +1.1% | too few items | not asked | not measured |
| changed | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |

## By group: own-memory vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| changed | cost in dollars | 2 | 2 | 0.2926 | 0.3012 | +3.0% | +3.0% | too few items | too few to tell | not measured |
| changed | requests | 2 | 2 | 11 | 12 | +9.1% | +9.2% | too few items | too few to tell | not measured |
| changed | tool calls | 2 | 2 | 9.6 | 12.8 | +33.3% | +29.2% | too few items | too few to tell | not measured |
| changed | fresh input tokens | 2 | 2 | 54,453 | 56,470 | +3.7% | +3.6% | too few items | too few to tell | not measured |
| changed | cached input tokens | 2 | 2 | 211,262 | 248,579 | +17.7% | +18.0% | too few items | too few to tell | not measured |
| changed | output tokens | 2 | 2 | 5,368 | 5,056 | -5.8% | -5.0% | too few items | too few to tell | not measured |
| changed | thinking tokens | 2 | 2 | 1,729 | 1,327 | -23.2% | -6.5% | too few items | too few to tell | not measured |
| changed | steps | 2 | 2 | 11 | 12 | +9.1% | +9.2% | too few items | not asked | not measured |
| changed | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| changed | reasoning calls | 2 | 2 | 6.2 | 6.8 | +9.7% | +6.3% | too few items | not asked | not measured |
| changed | tokens from the cache in percent | 2 | 2 | 77.05 | 79.38 | +3.0% | +3.0% | too few items | not asked | not measured |
| changed | tokens from the cache after the first request in percent | 2 | 2 | 91.51 | 92.69 | +1.3% | +1.3% | too few items | not asked | not measured |
| changed | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |

## By group: old-session vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| changed | cost in dollars | 2 | 2 | 0.2926 | 0.3664 | +25.2% | +27.2% | too few items | too few to tell | not measured |
| changed | requests | 2 | 2 | 11 | 11 | 0.0% | -3.4% | too few items | too few to tell | not measured |
| changed | tool calls | 2 | 2 | 9.6 | 9.2 | -4.2% | -8.9% | too few items | too few to tell | not measured |
| changed | fresh input tokens | 2 | 2 | 54,453 | 71,139 | +30.6% | +31.9% | too few items | too few to tell | not measured |
| changed | cached input tokens | 2 | 2 | 211,262 | 302,724 | +43.3% | +38.8% | too few items | too few to tell | not measured |
| changed | output tokens | 2 | 2 | 5,368 | 5,166 | -3.8% | -8.3% | too few items | too few to tell | not measured |
| changed | thinking tokens | 2 | 2 | 1,729 | 1,545 | -10.6% | -14.5% | too few items | too few to tell | not measured |
| changed | steps | 2 | 2 | 11 | 11 | 0.0% | -3.4% | too few items | not asked | not measured |
| changed | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| changed | reasoning calls | 2 | 2 | 6.2 | 7.6 | +22.6% | +14.1% | too few items | not asked | not measured |
| changed | tokens from the cache in percent | 2 | 2 | 77.05 | 77.58 | +0.7% | +0.4% | too few items | not asked | not measured |
| changed | tokens from the cache after the first request in percent | 2 | 2 | 91.51 | 95.99 | +4.9% | +4.9% | too few items | not asked | not measured |
| changed | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |

## By group: ai-memory vs own-memory

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| changed | cost in dollars | 2 | 2 | 0.3012 | 0.3019 | +0.2% | -0.1% | too few items | too few to tell | not measured |
| changed | requests | 2 | 2 | 12 | 9.8 | -18.3% | -20.0% | too few items | too few to tell | not measured |
| changed | tool calls | 2 | 2 | 12.8 | 8 | -37.5% | -39.0% | too few items | too few to tell | not measured |
| changed | fresh input tokens | 2 | 2 | 56,470 | 59,232 | +4.9% | +4.6% | too few items | too few to tell | not measured |
| changed | cached input tokens | 2 | 2 | 248,579 | 208,063 | -16.3% | -20.2% | too few items | too few to tell | not measured |
| changed | output tokens | 2 | 2 | 5,056 | 4,422 | -12.5% | -17.3% | too few items | too few to tell | not measured |
| changed | thinking tokens | 2 | 2 | 1,327 | 1,367 | +3.0% | -20.0% | too few items | too few to tell | not measured |
| changed | steps | 2 | 2 | 12 | 9.8 | -18.3% | -20.0% | too few items | not asked | not measured |
| changed | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| changed | reasoning calls | 2 | 2 | 6.8 | 5 | -26.5% | -36.0% | too few items | not asked | not measured |
| changed | tokens from the cache in percent | 2 | 2 | 79.38 | 74.3 | -6.4% | -6.7% | too few items | not asked | not measured |
| changed | tokens from the cache after the first request in percent | 2 | 2 | 92.69 | 92.52 | -0.2% | -0.2% | too few items | not asked | not measured |
| changed | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |

## Every item: cost in dollars

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 0.186411 | 0.19175 | 0.193994 | 0.222475 |
| `changed-defaults` | 0.106166 | 0.109495 | 0.107918 | 0.143974 |

## Every item: requests

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 6.8 | 7.4 | 6.4 | 7.4 |
| `changed-defaults` | 4.2 | 4.6 | 3.4 | 3.6 |

## Every item: tool calls

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 6 | 8.6 | 5.6 | 6.4 |
| `changed-defaults` | 3.6 | 4.2 | 2.4 | 2.8 |

## Every item: fresh input tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 32,042 | 33,420 | 35,451 | 39,338 |
| `changed-defaults` | 22,411 | 23,050 | 23,781 | 31,801 |

## Every item: cached input tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 149,908 | 175,627 | 155,762 | 223,347 |
| `changed-defaults` | 61,354 | 72,952 | 52,301 | 79,377 |

## Every item: output tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 4,328 | 4,054 | 3,664 | 4,282 |
| `changed-defaults` | 1,040 | 1,002 | 757.8 | 884.8 |

## Every item: thinking tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 1,601 | 1,175 | 1,279 | 1,441 |
| `changed-defaults` | 127.6 | 151.8 | 88.4 | 103.6 |

## Every item: steps

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 6.8 | 7.4 | 6.4 | 7.4 |
| `changed-defaults` | 4.2 | 4.6 | 3.4 | 3.6 |

## Every item: commands that asked the internet

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 0 | 0 | 0 | 0 |
| `changed-defaults` | 0 | 0 | 0 | 0 |

## Every item: reasoning calls

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 4.6 | 5.2 | 4.2 | 6 |
| `changed-defaults` | 1.6 | 1.6 | 0.8 | 1.6 |

## Every item: tokens from the cache in percent

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 81.0651 | 83.0975 | 81.1869 | 84.3381 |
| `changed-defaults` | 73.0437 | 75.657 | 67.4156 | 70.8309 |

## Every item: tokens from the cache after the first request in percent

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 90.5417 | 91.5895 | 91.1171 | 94.0904 |
| `changed-defaults` | 92.4853 | 93.7971 | 93.9234 | 97.8915 |

## Every item: cache breaks

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 0 | 0 | 0 | 0 |
| `changed-defaults` | 0 | 0 | 0 | 0 |

## Every item: right answer

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 5 of 5 | 4 of 5 | 5 of 5 | 3 of 5 |
| `changed-defaults` | 5 of 5 | 5 of 5 | 5 of 5 | 2 of 5 |

## Every item: change passes the check

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `changed-changelog` | 5 of 5 | 5 of 5 | 5 of 5 | 3 of 5 |
| `changed-defaults` | 5 of 5 | 5 of 5 | 5 of 5 | 2 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
