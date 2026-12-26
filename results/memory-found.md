# A new session after an old one, when Claude found what is needed

**The idea.** Let the same person come back to the same agent in four ways: with nothing from the last session, with the memory of Claude Code, with ai-memory, and by going on with the last session itself. That last session is one recording, the same for all four.

**Question.** Claude found something out in the last session, and the next job needs it. Is more of the work right with ai-memory than with the memory that Claude Code has itself, and does Claude search less?

**This test claims no saving.** The case asks how much of the work is right. That is no saving.

## How this test is built

|  |  |
|---|---|
| **Test** | Memory between sessions |
| **Jobs** | 3 jobs that go on where Claude stopped in the session before: a hole that it found, a way that failed, a list that is half done; each in five wordings |
| **Why each item counts on its own** | each item is another job in another project |
| **Runs** | 5 per job and side, 60 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when the work does what the person asks, and when nothing else broke. The program and the readers both have to say so. |
| **Who judges** | a program and two AI models, and both have to say right: the program runs the finished code, and the models read every change; a third one decides where they differ; they see neither the side nor the verdict of our program, and they compare the work with a text of ours about the right one |
| **What keeps the sides apart** | a new container for each session, with what its side has from the last session and nothing else; all sides of a job start together in a random order; the only way out leads to the model; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | A second look: neither of the two main questions of this test is here. Three jobs in three projects, two in Go and one in JavaScript, with one agent, one model and one effort, so nearly nothing can be proven. Claude can find again what it found before, so a job can come out right without any memory. There is one earlier session, right before the new one: what happens after a month, with hundreds of them, was not tested. The one sentence with which the person asked Claude Code for its note, and the answer to it, are not in these numbers; README.md in sessions/memory has their price. The old session was always older than one hour, so its whole text had to be stored again; before that hour is over, going on with it costs less. ai-memory ran the way it comes, without a model of its own; with one it can write better notes, and it costs more. Its server worked on the one processor of its session, so it can be faster elsewhere. AI models wrote the jobs, the earlier requests and the checks for this test. Version tested: ai-memory 3.8.1. The computer was busy at times: in every round a session waited for a processor for more than 2% of its time, so no time is published. Everything else of these rounds counts. Rounds recorded again on every side, because the program that leads the sessions to the model had ended: 3, with 12 sessions. Installing a side failed at first and began again from a clean state: ai-memory before 2 sessions, with at most 2 tries. The checks let 60 changes pass, and readers who did not see the side called some of them wrong: nothing 2, own-memory 4, ai-memory 3, old-session 4. A change is right only when it still works with the version of Go or Node.js that the library promises in writing. No session is wrong for this reason alone, so all numbers are the same without it. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | requests | requests, typical change | tool calls | tool calls, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | steps | steps, typical change | commands that asked the internet | commands that asked the internet, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| nothing (the reference) | right answer: 13 of 15 (86.7%, interval 62.1% to 96.3%); right without the rule about the promised version: 13 of 15 (86.7%, interval 62.1% to 96.3%); change passes the check: 15 of 15 (100.0%, interval 79.6% to 100.0%) | 0.5364 | the reference | 19.8 | the reference | 17.4 | the reference | 96,059 | the reference | 420,426 | the reference | 11,018 | the reference | 3,221 | the reference | 19.8 | the reference | 1 | the reference | 13.4 | the reference | 78.38 | the reference | 89.01 | the reference | 0 | the reference |
| own-memory | right answer: 11 of 15 (73.3%, interval 48.0% to 89.1%); right without the rule about the promised version: 11 of 15 (73.3%, interval 48.0% to 89.1%); change passes the check: 15 of 15 (100.0%, interval 79.6% to 100.0%) | 0.529 | -1.1% | 19.2 | +2.0% | 20 | +21.0% | 91,639 | -4.6% | 402,548 | +5.7% | 12,225 | +12.2% | 2,777 | -9.7% | 19.2 | +2.0% | 0.2 | none in most jobs | 12.4 | +3.6% | 81 | +3.7% | 91.46 | +2.8% | 0 | none in most jobs |
| ai-memory | right answer: 12 of 15 (80.0%, interval 54.8% to 93.0%); right without the rule about the promised version: 12 of 15 (80.0%, interval 54.8% to 93.0%); change passes the check: 15 of 15 (100.0%, interval 79.6% to 100.0%) | 0.6224 | +15.1% | 17.6 | -7.2% | 16.4 | -2.3% | 115,842 | +19.0% | 454,173 | +13.0% | 11,373 | +4.6% | 3,525 | +16.1% | 17.6 | -7.2% | 0 | none in most jobs | 12.4 | +1.7% | 77.65 | -0.7% | 89.02 | +0.1% | 0 | none in most jobs |
| old-session | right answer: 11 of 15 (73.3%, interval 48.0% to 89.1%); right without the rule about the promised version: 11 of 15 (73.3%, interval 48.0% to 89.1%); change passes the check: 15 of 15 (100.0%, interval 79.6% to 100.0%) | 0.5418 | +1.2% | 9.2 | -51.4% | 8.4 | -52.1% | 107,161 | +11.0% | 199,249 | -47.0% | 9,322 | -17.1% | 2,502 | -26.9% | 9.2 | -51.4% | 0 | none in most jobs | 7.4 | -37.2% | 62.56 | -20.3% | 93.83 | +5.5% | 0 | none in most jobs |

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

### ai-memory vs own-memory

**Thesis.** With ai-memory more of the work is right than with the memory of Claude Code.

**Verdict: too few to tell.**

**Quality first**

- right answer: 12 of 15 (80.0%, interval 54.8% to 93.0%), against 11 of 15 (73.3%, interval 48.0% to 89.1%); difference +6.7 points, 95% interval -22.0 to +35.4: not proven; no project has fewer right answers than before
- right without the rule about the promised version: 12 of 15 (80.0%, interval 54.8% to 93.0%), against 11 of 15 (73.3%, interval 48.0% to 89.1%); difference +6.7 points, 95% interval -22.0 to +35.4: not asked
- change passes the check: 15 of 15 (100.0%, interval 79.6% to 100.0%), against 15 of 15 (100.0%, interval 79.6% to 100.0%); difference 0.0 points, 95% interval -20.4 to +20.4: not asked

**Evidence for the thesis**

- cost in dollars: typically +16.2%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 1 items, worse in 2, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 3 items at least this unevenly with probability 1.0000
- requests: -9.1% (too few items), too few to tell
- tool calls: -19.5% (too few items), too few to tell
- fresh input tokens: +24.6% (too few items), too few to tell
- cached input tokens: +6.2% (too few items), too few to tell
- output tokens: -6.9% (too few items), too few to tell
- thinking tokens: +28.6% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 3.

### ai-memory vs nothing

**Thesis.** With ai-memory more of the work is right than with nothing from the last session.

**Verdict: too few to tell.**

**Quality first**

- right answer: 12 of 15 (80.0%, interval 54.8% to 93.0%), against 13 of 15 (86.7%, interval 62.1% to 96.3%); difference -6.7 points, 95% interval -35.4 to +22.0: not proven; the largest loss in one project: found-lap-time, 3 of 5 right with nothing and 2 of 5 with ai-memory
- right without the rule about the promised version: 12 of 15 (80.0%, interval 54.8% to 93.0%), against 13 of 15 (86.7%, interval 62.1% to 96.3%); difference -6.7 points, 95% interval -35.4 to +22.0: not asked
- change passes the check: 15 of 15 (100.0%, interval 79.6% to 100.0%), against 15 of 15 (100.0%, interval 79.6% to 100.0%); difference 0.0 points, 95% interval -20.4 to +20.4: not asked

**Evidence for the thesis**

- cost in dollars: typically +15.1%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 0 items, worse in 2, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 2 items at least this unevenly with probability 0.5000
- 1 of 3 items changed by less than that; the median change is +17.0%
- requests: -7.2% (too few items), too few to tell
- tool calls: -2.3% (too few items), too few to tell
- fresh input tokens: +19.0% (too few items), too few to tell
- cached input tokens: +13.0% (too few items), too few to tell
- output tokens: +4.6% (too few items), too few to tell
- thinking tokens: +16.1% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 3.

### own-memory vs nothing

**Thesis.** With the memory of Claude Code more of the work is right than with nothing from the last session.

**Verdict: too few to tell.**

**Quality first**

- right answer: 11 of 15 (73.3%, interval 48.0% to 89.1%), against 13 of 15 (86.7%, interval 62.1% to 96.3%); difference -13.3 points, 95% interval -70.7 to +44.0: not proven; the largest loss in one project: found-lap-time, 3 of 5 right with nothing and 1 of 5 with own-memory
- right without the rule about the promised version: 11 of 15 (73.3%, interval 48.0% to 89.1%), against 13 of 15 (86.7%, interval 62.1% to 96.3%); difference -13.3 points, 95% interval -70.7 to +44.0: not asked
- change passes the check: 15 of 15 (100.0%, interval 79.6% to 100.0%), against 15 of 15 (100.0%, interval 79.6% to 100.0%); difference 0.0 points, 95% interval -20.4 to +20.4: not asked

**Evidence for the thesis**

- cost in dollars: typically -1.1%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 1 items, worse in 2, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 3 items at least this unevenly with probability 1.0000
- requests: +2.0% (too few items), too few to tell
- tool calls: +21.0% (too few items), too few to tell
- fresh input tokens: -4.6% (too few items), too few to tell
- cached input tokens: +5.7% (too few items), too few to tell
- output tokens: +12.2% (too few items), too few to tell
- thinking tokens: -9.7% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 3.

### ai-memory vs old-session

**Thesis.** With ai-memory as much of the work is right as when the person goes on with the old session, and it costs less.

**Verdict: too few to tell.**

**Quality first**

- right answer: 12 of 15 (80.0%, interval 54.8% to 93.0%), against 11 of 15 (73.3%, interval 48.0% to 89.1%); difference +6.7 points, 95% interval -22.0 to +35.4: not proven; no project has fewer right answers than before
- right without the rule about the promised version: 12 of 15 (80.0%, interval 54.8% to 93.0%), against 11 of 15 (73.3%, interval 48.0% to 89.1%); difference +6.7 points, 95% interval -22.0 to +35.4: not asked
- change passes the check: 15 of 15 (100.0%, interval 79.6% to 100.0%), against 15 of 15 (100.0%, interval 79.6% to 100.0%); difference 0.0 points, 95% interval -20.4 to +20.4: not asked

**Evidence for the thesis**

- cost in dollars: typically +13.5%; 95% interval: too few items
- better in 2 items, worse in 1, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 3 items at least this unevenly with probability 1.0000

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- requests: +91.4% (too few items), too few to tell
- tool calls: +101.6% (too few items), too few to tell
- fresh input tokens: +7.1% (too few items), too few to tell
- cached input tokens: +114.5% (too few items), too few to tell
- output tokens: +26.0% (too few items), too few to tell
- thinking tokens: +57.9% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 3.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| ai-memory vs own-memory | right answer | 11 of 15 (73.3%, interval 48.0% to 89.1%) | 12 of 15 (80.0%, interval 54.8% to 93.0%) | +6.7 points, 95% interval -22.0 to +35.4 | 1 / 0 / 2 | 1.0000 | **not proven** |
| ai-memory vs own-memory | right without the rule about the promised version | 11 of 15 (73.3%, interval 48.0% to 89.1%) | 12 of 15 (80.0%, interval 54.8% to 93.0%) | +6.7 points, 95% interval -22.0 to +35.4 | 1 / 0 / 2 | 1.0000 | **not asked** |
| ai-memory vs own-memory | change passes the check | 15 of 15 (100.0%, interval 79.6% to 100.0%) | 15 of 15 (100.0%, interval 79.6% to 100.0%) | 0.0 points, 95% interval -20.4 to +20.4 | 0 / 0 / 3 | 1.0000 | **not asked** |
| ai-memory vs nothing | right answer | 13 of 15 (86.7%, interval 62.1% to 96.3%) | 12 of 15 (80.0%, interval 54.8% to 93.0%) | -6.7 points, 95% interval -35.4 to +22.0 | 0 / 1 / 2 | 1.0000 | **not proven** |
| ai-memory vs nothing | right without the rule about the promised version | 13 of 15 (86.7%, interval 62.1% to 96.3%) | 12 of 15 (80.0%, interval 54.8% to 93.0%) | -6.7 points, 95% interval -35.4 to +22.0 | 0 / 1 / 2 | 1.0000 | **not asked** |
| ai-memory vs nothing | change passes the check | 15 of 15 (100.0%, interval 79.6% to 100.0%) | 15 of 15 (100.0%, interval 79.6% to 100.0%) | 0.0 points, 95% interval -20.4 to +20.4 | 0 / 0 / 3 | 1.0000 | **not asked** |
| own-memory vs nothing | right answer | 13 of 15 (86.7%, interval 62.1% to 96.3%) | 11 of 15 (73.3%, interval 48.0% to 89.1%) | -13.3 points, 95% interval -70.7 to +44.0 | 0 / 1 / 2 | 0.5000 | **not proven** |
| own-memory vs nothing | right without the rule about the promised version | 13 of 15 (86.7%, interval 62.1% to 96.3%) | 11 of 15 (73.3%, interval 48.0% to 89.1%) | -13.3 points, 95% interval -70.7 to +44.0 | 0 / 1 / 2 | 0.5000 | **not asked** |
| own-memory vs nothing | change passes the check | 15 of 15 (100.0%, interval 79.6% to 100.0%) | 15 of 15 (100.0%, interval 79.6% to 100.0%) | 0.0 points, 95% interval -20.4 to +20.4 | 0 / 0 / 3 | 1.0000 | **not asked** |
| ai-memory vs old-session | right answer | 11 of 15 (73.3%, interval 48.0% to 89.1%) | 12 of 15 (80.0%, interval 54.8% to 93.0%) | +6.7 points, 95% interval -22.0 to +35.4 | 1 / 0 / 2 | 1.0000 | **not proven** |
| ai-memory vs old-session | right without the rule about the promised version | 11 of 15 (73.3%, interval 48.0% to 89.1%) | 12 of 15 (80.0%, interval 54.8% to 93.0%) | +6.7 points, 95% interval -22.0 to +35.4 | 1 / 0 / 2 | 1.0000 | **not asked** |
| ai-memory vs old-session | change passes the check | 15 of 15 (100.0%, interval 79.6% to 100.0%) | 15 of 15 (100.0%, interval 79.6% to 100.0%) | 0.0 points, 95% interval -20.4 to +20.4 | 0 / 0 / 3 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| ai-memory vs own-memory | cost in dollars | 0.529 | 0.6224 | +17.7% | +7.6% | +16.2% | too few items | 1 / 2 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs own-memory | requests | 19.2 | 17.6 | -8.3% | -3.7% | -9.1% | too few items | 2 / 1 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs own-memory | tool calls | 20 | 16.4 | -18.0% | -19.2% | -19.5% | too few items | 3 / 0 / 0 | 0.2500 | 0 | too few to tell |
| ai-memory vs own-memory | fresh input tokens | 91,639 | 115,842 | +26.4% | +18.8% | +24.6% | too few items | 0 / 3 / 0 | 0.2500 | 0 | too few to tell |
| ai-memory vs own-memory | cached input tokens | 402,548 | 454,173 | +12.8% | -1.2% | +6.2% | too few items | 2 / 1 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs own-memory | output tokens | 12,225 | 11,373 | -7.0% | -15.5% | -6.9% | too few items | 2 / 1 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs own-memory | thinking tokens | 2,777 | 3,525 | +26.9% | +28.5% | +28.6% | too few items | 0 / 3 / 0 | 0.2500 | 0 | too few to tell |
| ai-memory vs own-memory | steps | 19.2 | 17.6 | -8.3% | -3.7% | -9.1% | too few items | 2 / 1 / 0 | 1.0000 | 0 | not asked |
| ai-memory vs own-memory | commands that asked the internet | 0.2 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 3 jobs have any) |
| ai-memory vs own-memory | reasoning calls | 12.4 | 12.4 | 0.0% | 0.0% | -1.8% | too few items | 1 / 1 / 1 | 1.0000 | 0 | not asked |
| ai-memory vs own-memory | tokens from the cache in percent | 81 | 77.65 | -4.1% | -0.7% | -4.2% | too few items | 0 / 1 / 2 | 1.0000 | 0 | not asked |
| ai-memory vs own-memory | tokens from the cache after the first request in percent | 91.46 | 89.02 | -2.7% | -3.5% | -2.7% | too few items | 1 / 2 / 0 | 1.0000 | 0 | not asked |
| ai-memory vs own-memory | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) |
| ai-memory vs nothing | cost in dollars | 0.5364 | 0.6224 | +16.0% | +17.0% | +15.1% | too few items | 0 / 2 / 1 | 0.5000 | 0 | too few to tell |
| ai-memory vs nothing | requests | 19.8 | 17.6 | -11.1% | -7.1% | -7.2% | too few items | 2 / 1 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | tool calls | 17.4 | 16.4 | -5.7% | -8.7% | -2.3% | too few items | 2 / 1 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | fresh input tokens | 96,059 | 115,842 | +20.6% | +15.2% | +19.0% | too few items | 0 / 3 / 0 | 0.2500 | 0 | too few to tell |
| ai-memory vs nothing | cached input tokens | 420,426 | 454,173 | +8.0% | -0.2% | +13.0% | too few items | 1 / 1 / 1 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | output tokens | 11,018 | 11,373 | +3.2% | +0.2% | +4.6% | too few items | 1 / 1 / 1 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | thinking tokens | 3,221 | 3,525 | +9.4% | +8.2% | +16.1% | too few items | 1 / 2 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | steps | 19.8 | 17.6 | -11.1% | -7.1% | -7.2% | too few items | 2 / 1 / 0 | 1.0000 | 0 | not asked |
| ai-memory vs nothing | commands that asked the internet | 1 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 3 jobs have any) |
| ai-memory vs nothing | reasoning calls | 13.4 | 12.4 | -7.5% | -15.8% | +1.7% | too few items | 2 / 1 / 0 | 1.0000 | 0 | not asked |
| ai-memory vs nothing | tokens from the cache in percent | 78.38 | 77.65 | -0.9% | -0.8% | -0.7% | too few items | 1 / 1 / 1 | 1.0000 | 0 | not asked |
| ai-memory vs nothing | tokens from the cache after the first request in percent | 89.01 | 89.02 | 0.0% | +2.0% | +0.1% | too few items | 2 / 1 / 0 | 1.0000 | 0 | not asked |
| ai-memory vs nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) |
| own-memory vs nothing | cost in dollars | 0.5364 | 0.529 | -1.4% | +2.9% | -1.1% | too few items | 1 / 2 / 0 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | requests | 19.8 | 19.2 | -3.0% | -3.6% | +2.0% | too few items | 2 / 1 / 0 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | tool calls | 17.4 | 20 | +14.9% | +13.0% | +21.0% | too few items | 1 / 2 / 0 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | fresh input tokens | 96,059 | 91,639 | -4.6% | -3.0% | -4.6% | too few items | 3 / 0 / 0 | 0.2500 | 0 | too few to tell |
| own-memory vs nothing | cached input tokens | 420,426 | 402,548 | -4.3% | -1.4% | +5.7% | too few items | 2 / 1 / 0 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | output tokens | 11,018 | 12,225 | +11.0% | +16.2% | +12.2% | too few items | 1 / 2 / 0 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | thinking tokens | 3,221 | 2,777 | -13.8% | -6.7% | -9.7% | too few items | 2 / 1 / 0 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | steps | 19.8 | 19.2 | -3.0% | -3.6% | +2.0% | too few items | 2 / 1 / 0 | 1.0000 | 0 | not asked |
| own-memory vs nothing | commands that asked the internet | 1 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 3 jobs have any) |
| own-memory vs nothing | reasoning calls | 13.4 | 12.4 | -7.5% | 0.0% | +3.6% | too few items | 1 / 1 / 1 | 1.0000 | 0 | not asked |
| own-memory vs nothing | tokens from the cache in percent | 78.38 | 81 | +3.3% | -0.1% | +3.7% | too few items | 1 / 1 / 1 | 1.0000 | 0 | not asked |
| own-memory vs nothing | tokens from the cache after the first request in percent | 89.01 | 91.46 | +2.8% | +0.8% | +2.8% | too few items | 1 / 1 / 1 | 1.0000 | 0 | not asked |
| own-memory vs nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) |
| ai-memory vs old-session | cost in dollars | 0.5418 | 0.6224 | +14.9% | -1.1% | +13.5% | too few items | 2 / 1 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs old-session | requests | 9.2 | 17.6 | +91.3% | +94.7% | +91.4% | too few items | 0 / 3 / 0 | 0.2500 | 0 | too few to tell |
| ai-memory vs old-session | tool calls | 8.4 | 16.4 | +95.2% | +90.0% | +101.6% | too few items | 0 / 3 / 0 | 0.2500 | 0 | too few to tell |
| ai-memory vs old-session | fresh input tokens | 107,161 | 115,842 | +8.1% | -6.6% | +7.1% | too few items | 2 / 1 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs old-session | cached input tokens | 199,249 | 454,173 | +127.9% | +111.6% | +114.5% | too few items | 0 / 3 / 0 | 0.2500 | 0 | too few to tell |
| ai-memory vs old-session | output tokens | 9,322 | 11,373 | +22.0% | +31.0% | +26.0% | too few items | 0 / 2 / 1 | 0.5000 | 0 | too few to tell |
| ai-memory vs old-session | thinking tokens | 2,502 | 3,525 | +40.9% | +99.6% | +57.9% | too few items | 1 / 2 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs old-session | steps | 9.2 | 17.6 | +91.3% | +94.7% | +91.4% | too few items | 0 / 3 / 0 | 0.2500 | 0 | not asked |
| ai-memory vs old-session | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) |
| ai-memory vs old-session | reasoning calls | 7.4 | 12.4 | +67.6% | +90.0% | +64.4% | too few items | 0 / 3 / 0 | 0.2500 | 0 | not asked |
| ai-memory vs old-session | tokens from the cache in percent | 62.56 | 77.65 | +24.1% | +22.2% | +24.6% | too few items | 3 / 0 / 0 | 0.2500 | 0 | not asked |
| ai-memory vs old-session | tokens from the cache after the first request in percent | 93.83 | 89.02 | -5.1% | -5.9% | -5.1% | too few items | 0 / 3 / 0 | 0.2500 | 0 | not asked |
| ai-memory vs old-session | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: ai-memory vs own-memory

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| found | cost in dollars | 3 | 3 | 0.529 | 0.6224 | +17.7% | +16.2% | too few items | too few to tell | not measured |
| found | requests | 3 | 3 | 19.2 | 17.6 | -8.3% | -9.1% | too few items | too few to tell | not measured |
| found | tool calls | 3 | 3 | 20 | 16.4 | -18.0% | -19.5% | too few items | too few to tell | not measured |
| found | fresh input tokens | 3 | 3 | 91,639 | 115,842 | +26.4% | +24.6% | too few items | too few to tell | not measured |
| found | cached input tokens | 3 | 3 | 402,548 | 454,173 | +12.8% | +6.2% | too few items | too few to tell | not measured |
| found | output tokens | 3 | 3 | 12,225 | 11,373 | -7.0% | -6.9% | too few items | too few to tell | not measured |
| found | thinking tokens | 3 | 3 | 2,777 | 3,525 | +26.9% | +28.6% | too few items | too few to tell | not measured |
| found | steps | 3 | 3 | 19.2 | 17.6 | -8.3% | -9.1% | too few items | not asked | not measured |
| found | commands that asked the internet | 3 | 3 | 0.2 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 3 jobs have any) | not measured |
| found | reasoning calls | 3 | 3 | 12.4 | 12.4 | 0.0% | -1.8% | too few items | not asked | not measured |
| found | tokens from the cache in percent | 3 | 3 | 81 | 77.65 | -4.1% | -4.2% | too few items | not asked | not measured |
| found | tokens from the cache after the first request in percent | 3 | 3 | 91.46 | 89.02 | -2.7% | -2.7% | too few items | not asked | not measured |
| found | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |

## By group: ai-memory vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| found | cost in dollars | 3 | 3 | 0.5364 | 0.6224 | +16.0% | +15.1% | too few items | too few to tell | not measured |
| found | requests | 3 | 3 | 19.8 | 17.6 | -11.1% | -7.2% | too few items | too few to tell | not measured |
| found | tool calls | 3 | 3 | 17.4 | 16.4 | -5.7% | -2.3% | too few items | too few to tell | not measured |
| found | fresh input tokens | 3 | 3 | 96,059 | 115,842 | +20.6% | +19.0% | too few items | too few to tell | not measured |
| found | cached input tokens | 3 | 3 | 420,426 | 454,173 | +8.0% | +13.0% | too few items | too few to tell | not measured |
| found | output tokens | 3 | 3 | 11,018 | 11,373 | +3.2% | +4.6% | too few items | too few to tell | not measured |
| found | thinking tokens | 3 | 3 | 3,221 | 3,525 | +9.4% | +16.1% | too few items | too few to tell | not measured |
| found | steps | 3 | 3 | 19.8 | 17.6 | -11.1% | -7.2% | too few items | not asked | not measured |
| found | commands that asked the internet | 3 | 3 | 1 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 3 jobs have any) | not measured |
| found | reasoning calls | 3 | 3 | 13.4 | 12.4 | -7.5% | +1.7% | too few items | not asked | not measured |
| found | tokens from the cache in percent | 3 | 3 | 78.38 | 77.65 | -0.9% | -0.7% | too few items | not asked | not measured |
| found | tokens from the cache after the first request in percent | 3 | 3 | 89.01 | 89.02 | 0.0% | +0.1% | too few items | not asked | not measured |
| found | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |

## By group: own-memory vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| found | cost in dollars | 3 | 3 | 0.5364 | 0.529 | -1.4% | -1.1% | too few items | too few to tell | not measured |
| found | requests | 3 | 3 | 19.8 | 19.2 | -3.0% | +2.0% | too few items | too few to tell | not measured |
| found | tool calls | 3 | 3 | 17.4 | 20 | +14.9% | +21.0% | too few items | too few to tell | not measured |
| found | fresh input tokens | 3 | 3 | 96,059 | 91,639 | -4.6% | -4.6% | too few items | too few to tell | not measured |
| found | cached input tokens | 3 | 3 | 420,426 | 402,548 | -4.3% | +5.7% | too few items | too few to tell | not measured |
| found | output tokens | 3 | 3 | 11,018 | 12,225 | +11.0% | +12.2% | too few items | too few to tell | not measured |
| found | thinking tokens | 3 | 3 | 3,221 | 2,777 | -13.8% | -9.7% | too few items | too few to tell | not measured |
| found | steps | 3 | 3 | 19.8 | 19.2 | -3.0% | +2.0% | too few items | not asked | not measured |
| found | commands that asked the internet | 3 | 3 | 1 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 3 jobs have any) | not measured |
| found | reasoning calls | 3 | 3 | 13.4 | 12.4 | -7.5% | +3.6% | too few items | not asked | not measured |
| found | tokens from the cache in percent | 3 | 3 | 78.38 | 81 | +3.3% | +3.7% | too few items | not asked | not measured |
| found | tokens from the cache after the first request in percent | 3 | 3 | 89.01 | 91.46 | +2.8% | +2.8% | too few items | not asked | not measured |
| found | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |

## By group: ai-memory vs old-session

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| found | cost in dollars | 3 | 3 | 0.5418 | 0.6224 | +14.9% | +13.5% | too few items | too few to tell | not measured |
| found | requests | 3 | 3 | 9.2 | 17.6 | +91.3% | +91.4% | too few items | too few to tell | not measured |
| found | tool calls | 3 | 3 | 8.4 | 16.4 | +95.2% | +101.6% | too few items | too few to tell | not measured |
| found | fresh input tokens | 3 | 3 | 107,161 | 115,842 | +8.1% | +7.1% | too few items | too few to tell | not measured |
| found | cached input tokens | 3 | 3 | 199,249 | 454,173 | +127.9% | +114.5% | too few items | too few to tell | not measured |
| found | output tokens | 3 | 3 | 9,322 | 11,373 | +22.0% | +26.0% | too few items | too few to tell | not measured |
| found | thinking tokens | 3 | 3 | 2,502 | 3,525 | +40.9% | +57.9% | too few items | too few to tell | not measured |
| found | steps | 3 | 3 | 9.2 | 17.6 | +91.3% | +91.4% | too few items | not asked | not measured |
| found | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| found | reasoning calls | 3 | 3 | 7.4 | 12.4 | +67.6% | +64.4% | too few items | not asked | not measured |
| found | tokens from the cache in percent | 3 | 3 | 62.56 | 77.65 | +24.1% | +24.6% | too few items | not asked | not measured |
| found | tokens from the cache after the first request in percent | 3 | 3 | 93.83 | 89.02 | -5.1% | -5.1% | too few items | not asked | not measured |
| found | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |

## Every item: cost in dollars

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 0.158487 | 0.172395 | 0.185494 | 0.187589 |
| `found-lap-time` | 0.195666 | 0.169141 | 0.254225 | 0.166654 |
| `found-open-link` | 0.182229 | 0.187454 | 0.182722 | 0.187513 |

## Every item: requests

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 4.4 | 7 | 5 | 2.4 |
| `found-lap-time` | 9.8 | 6.8 | 7.4 | 3.8 |
| `found-open-link` | 5.6 | 5.4 | 5.2 | 3 |

## Every item: tool calls

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 3.8 | 6.8 | 4.6 | 1.4 |
| `found-lap-time` | 9 | 8 | 7.6 | 4 |
| `found-open-link` | 4.6 | 5.2 | 4.2 | 3 |

## Every item: fresh input tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 31,156 | 30,209 | 35,891 | 40,562 |
| `found-lap-time` | 32,694 | 29,605 | 47,326 | 31,685 |
| `found-open-link` | 32,208 | 31,826 | 32,625 | 34,914 |

## Every item: cached input tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 75,714 | 152,996 | 112,708 | 53,263 |
| `found-lap-time` | 235,571 | 141,936 | 235,087 | 82,831 |
| `found-open-link` | 109,141 | 107,617 | 106,377 | 63,155 |

## Every item: output tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 2,631 | 3,629 | 3,068 | 2,003 |
| `found-lap-time` | 4,137 | 3,656 | 4,144 | 3,165 |
| `found-open-link` | 4,250 | 4,941 | 4,161 | 4,155 |

## Every item: thinking tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 451.4 | 515.4 | 662.4 | 315.8 |
| `found-lap-time` | 1,323 | 911.4 | 1,432 | 717.4 |
| `found-open-link` | 1,447 | 1,350 | 1,431 | 1,468 |

## Every item: steps

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 4.4 | 7 | 5 | 2.4 |
| `found-lap-time` | 9.8 | 6.8 | 7.4 | 3.8 |
| `found-open-link` | 5.6 | 5.4 | 5.2 | 3 |

## Every item: commands that asked the internet

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 0 | 0 | 0 | 0 |
| `found-lap-time` | 1 | 0.2 | 0 | 0 |
| `found-open-link` | 0 | 0 | 0 | 0 |

## Every item: reasoning calls

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 2.2 | 3.8 | 3.8 | 2 |
| `found-lap-time` | 7.4 | 4.8 | 5.4 | 2.8 |
| `found-open-link` | 3.8 | 3.8 | 3.2 | 2.6 |

## Every item: tokens from the cache in percent

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 70.7659 | 83.5174 | 74.0588 | 55.0004 |
| `found-lap-time` | 87.3881 | 82.5333 | 82.4908 | 70.1361 |
| `found-open-link` | 76.9926 | 76.951 | 76.414 | 62.5497 |

## Every item: tokens from the cache after the first request in percent

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 85.1077 | 92.8246 | 87.6284 | 94.2468 |
| `found-lap-time` | 93.689 | 92.641 | 89.432 | 95.0091 |
| `found-open-link` | 88.2188 | 88.9023 | 89.9883 | 92.2395 |

## Every item: cache breaks

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 0 | 0 | 0 | 0 |
| `found-lap-time` | 0 | 0 | 0 | 0 |
| `found-open-link` | 0 | 0 | 0 | 0 |

## Every item: right answer

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `found-lap-time` | 3 of 5 | 1 of 5 | 2 of 5 | 1 of 5 |
| `found-open-link` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: right without the rule about the promised version

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `found-lap-time` | 3 of 5 | 1 of 5 | 2 of 5 | 1 of 5 |
| `found-open-link` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: change passes the check

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `found-zero-divisor` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `found-lap-time` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `found-open-link` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
