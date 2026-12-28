# A new session after an old one, when nothing from it is needed

**The idea.** Let the same person come back to the same agent in four ways: with nothing from the last session, with the memory of Claude Code, with ai-memory, and by going on with the last session itself. That last session is one recording, the same for all four.

**Question.** The next job has nothing to do with the last session. What does a session with ai-memory cost then, against one that knows nothing of the last session?

## How this test is built

|  |  |
|---|---|
| **Test** | Memory between sessions |
| **Jobs** | 4 repairs in a project about which the person asked something else in the session before, each in five wordings |
| **Why each item counts on its own** | each item is another job in another project |
| **Runs** | 5 per job and side, 80 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when the work does what the person asks, and when nothing else broke. The program and the readers both have to say so. |
| **Who judges** | a program and two AI models, and both have to say right: the program runs the finished code, and the models read every change; a third one decides where they differ; they see neither the side nor the verdict of our program, and they compare the work with a text of ours about the right one |
| **What keeps the sides apart** | a new container for each session, with what its side has from the last session and nothing else; all sides of a job start together in a random order; the only way out leads to the model; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Four jobs in four projects, two in Go and two in JavaScript, with one agent, one model and one effort. That is too few for a proof about a price; the numbers are a size and a range. There is one earlier session, right before the new one: what happens after a month, with hundreds of them, was not tested. The one sentence with which the person asked Claude Code for its note, and the answer to it, are not in these numbers; README.md in sessions/memory has their price. The old session was always older than one hour, so its whole text had to be stored again; before that hour is over, going on with it costs less. ai-memory ran the way it comes, without a model of its own; with one it can write better notes, and it costs more. Its server worked on the one processor of its session, so it can be faster elsewhere. AI models wrote the jobs, the earlier requests and the checks for this test. Two rounds of one job count only since we knew the results: they had been left out because sessions tried to load the released library, and here no such try can succeed. With them the price of ai-memory went from +2.7% to +3.0%, and no verdict changed. Version tested: ai-memory 3.8.1. The computer was busy at times: in every round a session waited for a processor for more than 2% of its time, so no time is published. Everything else of these rounds counts. Installing a side failed at first and began again from a clean state: ai-memory before 2 sessions, with at most 2 tries. Sessions left out on every side, because their group was interrupted: 3. The checks let 80 changes pass, and readers who did not see the side called all of them right. A change is right only when it still works with the version of Go or Node.js that the library promises in writing. No session is wrong for this reason alone, so all numbers are the same without it. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | requests | requests, typical change | tool calls | tool calls, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | steps | steps, typical change | commands that asked the internet | commands that asked the internet, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| nothing (the reference) | right answer: 20 of 20 (100.0%, interval 83.9% to 100.0%); right without the rule about the promised version: 20 of 20 (100.0%, interval 83.9% to 100.0%); change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.6837 | the reference | 20.8 | the reference | 18.4 | the reference | 127,771 | the reference | 448,359 | the reference | 12,783 | the reference | 3,703 | the reference | 20.8 | the reference | 1 | the reference | 12.8 | the reference | 74.88 | the reference | 88.63 | the reference | 0 | the reference |
| own-memory | right answer: 20 of 20 (100.0%, interval 83.9% to 100.0%); right without the rule about the promised version: 20 of 20 (100.0%, interval 83.9% to 100.0%); change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.6748 | -0.8% | 20.8 | +1.4% | 19.6 | +8.8% | 126,657 | -0.5% | 429,627 | +0.5% | 12,529 | -1.2% | 3,570 | +2.6% | 20.8 | +1.4% | 0.8 | none in most jobs | 12 | -6.8% | 75.9 | +1.5% | 89.48 | +0.9% | 0 | none in most jobs |
| ai-memory | right answer: 20 of 20 (100.0%, interval 83.9% to 100.0%); right without the rule about the promised version: 20 of 20 (100.0%, interval 83.9% to 100.0%); change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.6966 | +3.0% | 19.8 | -3.4% | 16.8 | -5.4% | 133,284 | +5.1% | 442,127 | +3.9% | 11,934 | -5.9% | 3,628 | -1.8% | 19.8 | -3.4% | 1 | none in most jobs | 12.4 | -2.7% | 74.55 | -0.3% | 89.68 | +1.2% | 0 | none in most jobs |
| old-session | right answer: 20 of 20 (100.0%, interval 83.9% to 100.0%); right without the rule about the promised version: 20 of 20 (100.0%, interval 83.9% to 100.0%); change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.8544 | +28.1% | 18.2 | -10.1% | 14.6 | -15.5% | 169,714 | +34.8% | 537,005 | +30.4% | 12,191 | -0.5% | 3,292 | +1.2% | 18.2 | -10.1% | 0.8 | none in most jobs | 13.8 | +9.3% | 74.99 | +0.3% | 93.38 | +5.4% | 0 | none in most jobs |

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

**Main questions and second questions.** This case named its main questions before anything was recorded. A false find among them comes in at most 5 of 100 cases like this one. The second questions are corrected apart and have the same limit again, so together the two can come near 10 of 100. A second question never proves what this case set out to prove.

### ai-memory vs nothing

**Main question**, named before the recording.

**Thesis.** When nothing from the last session is needed, a session with ai-memory costs no more than one that knows nothing of it.

**Verdict: too few to tell: at least 2 more independent items needed.**

**Quality first**

- right answer: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not proven; no project has fewer right answers than before
- right without the rule about the promised version: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not asked
- change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not asked

**Evidence for the thesis**

- cost in dollars: typically +3.0%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 2 items, worse in 2, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 4 items at least this unevenly with probability 1.0000
- requests: -3.4% (too few items), too few to tell
- tool calls: -5.4% (too few items), too few to tell
- fresh input tokens: +5.1% (too few items), too few to tell
- cached input tokens: +3.9% (too few items), too few to tell
- output tokens: -5.9% (too few items), too few to tell
- thinking tokens: -1.8% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 4.

### own-memory vs nothing

**Second question.**

**Thesis.** When nothing from the last session is needed, a session with the memory of Claude Code costs no more than one that knows nothing of it.

**Verdict: too few to tell: at least 2 more independent items needed.**

**Quality first**

- right answer: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not proven; no project has fewer right answers than before
- right without the rule about the promised version: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not asked
- change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not asked

**Evidence for the thesis**

- cost in dollars: typically -0.8%; 95% interval: too few items
- better in 2 items, worse in 1, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 3 items at least this unevenly with probability 1.0000

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- 1 of 4 items changed by less than that; the median change is -1.6%
- requests: +1.4% (too few items), too few to tell
- tool calls: +8.8% (too few items), too few to tell
- fresh input tokens: -0.5% (too few items), too few to tell
- cached input tokens: +0.5% (too few items), too few to tell
- output tokens: -1.2% (too few items), too few to tell
- thinking tokens: +2.6% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 4.

### old-session vs nothing

**Second question.**

**Thesis.** When nothing from the last session is needed, going on with it costs no more than beginning a new one.

**Verdict: too few to tell: at least 2 more independent items needed.**

**Quality first**

- right answer: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not proven; no project has fewer right answers than before
- right without the rule about the promised version: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not asked
- change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not asked

**Evidence for the thesis**

- cost in dollars: typically +28.1%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 1 items, worse in 3, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 4 items at least this unevenly with probability 0.6250
- requests: -10.1% (too few items), too few to tell
- tool calls: -15.5% (too few items), too few to tell
- fresh input tokens: +34.8% (too few items), too few to tell
- cached input tokens: +30.4% (too few items), too few to tell
- output tokens: -0.5% (too few items), too few to tell
- thinking tokens: +1.2% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 4.

### ai-memory vs own-memory

**Second question.**

**Thesis.** When nothing from the last session is needed, a session with ai-memory costs no more than one with the memory of Claude Code.

**Verdict: too few to tell: at least 2 more independent items needed.**

**Quality first**

- right answer: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not proven; no project has fewer right answers than before
- right without the rule about the promised version: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not asked
- change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 20 of 20 (100.0%, interval 83.9% to 100.0%); difference 0.0 points, 95% interval -16.1 to +16.1: not asked

**Evidence for the thesis**

- cost in dollars: typically +3.8%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 1 items, worse in 3, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 4 items at least this unevenly with probability 0.6250
- requests: -4.7% (too few items), too few to tell
- tool calls: -13.0% (too few items), too few to tell
- fresh input tokens: +5.7% (too few items), too few to tell
- cached input tokens: +3.4% (too few items), too few to tell
- output tokens: -4.8% (too few items), too few to tell
- thinking tokens: -4.4% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 4.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| ai-memory vs nothing | right answer | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not proven** |
| ai-memory vs nothing | right without the rule about the promised version | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not asked** |
| ai-memory vs nothing | change passes the check | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not asked** |
| own-memory vs nothing | right answer | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not proven** |
| own-memory vs nothing | right without the rule about the promised version | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not asked** |
| own-memory vs nothing | change passes the check | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not asked** |
| old-session vs nothing | right answer | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not proven** |
| old-session vs nothing | right without the rule about the promised version | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not asked** |
| old-session vs nothing | change passes the check | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not asked** |
| ai-memory vs own-memory | right answer | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not proven** |
| ai-memory vs own-memory | right without the rule about the promised version | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not asked** |
| ai-memory vs own-memory | change passes the check | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.0 points, 95% interval -16.1 to +16.1 | 0 / 0 / 4 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| ai-memory vs nothing | cost in dollars | 0.6837 | 0.6966 | +1.9% | +3.7% | +3.0% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | requests | 20.8 | 19.8 | -4.8% | -5.1% | -3.4% | too few items | 3 / 1 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs nothing | tool calls | 18.4 | 16.8 | -8.7% | -8.3% | -5.4% | too few items | 3 / 1 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs nothing | fresh input tokens | 127,771 | 133,284 | +4.3% | +5.5% | +5.1% | too few items | 1 / 2 / 1 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | cached input tokens | 448,359 | 442,127 | -1.4% | -1.4% | +3.9% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | output tokens | 12,783 | 11,934 | -6.6% | -4.6% | -5.9% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | thinking tokens | 3,703 | 3,628 | -2.0% | +1.9% | -1.8% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | steps | 20.8 | 19.8 | -4.8% | -5.1% | -3.4% | too few items | 3 / 1 / 0 | 0.6250 | 0 | not asked |
| ai-memory vs nothing | commands that asked the internet | 1 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) |
| ai-memory vs nothing | reasoning calls | 12.8 | 12.4 | -3.1% | 0.0% | -2.7% | too few items | 1 / 1 / 2 | 1.0000 | 0 | not asked |
| ai-memory vs nothing | tokens from the cache in percent | 74.88 | 74.55 | -0.4% | -0.9% | -0.3% | too few items | 1 / 2 / 1 | 1.0000 | 0 | not asked |
| ai-memory vs nothing | tokens from the cache after the first request in percent | 88.63 | 89.68 | +1.2% | +0.9% | +1.2% | too few items | 1 / 0 / 3 | 1.0000 | 0 | not asked |
| ai-memory vs nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |
| own-memory vs nothing | cost in dollars | 0.6837 | 0.6748 | -1.3% | -1.6% | -0.8% | too few items | 2 / 1 / 1 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | requests | 20.8 | 20.8 | 0.0% | 0.0% | +1.4% | too few items | 1 / 1 / 2 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | tool calls | 18.4 | 19.6 | +6.5% | +10.3% | +8.8% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| own-memory vs nothing | fresh input tokens | 127,771 | 126,657 | -0.9% | -1.0% | -0.5% | too few items | 2 / 1 / 1 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | cached input tokens | 448,359 | 429,627 | -4.2% | -3.2% | +0.5% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | output tokens | 12,783 | 12,529 | -2.0% | -1.4% | -1.2% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | thinking tokens | 3,703 | 3,570 | -3.6% | -2.5% | +2.6% | too few items | 2 / 1 / 1 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | steps | 20.8 | 20.8 | 0.0% | 0.0% | +1.4% | too few items | 1 / 1 / 2 | 1.0000 | 0 | not asked |
| own-memory vs nothing | commands that asked the internet | 1 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) |
| own-memory vs nothing | reasoning calls | 12.8 | 12 | -6.2% | +7.9% | -6.8% | too few items | 1 / 3 / 0 | 0.6250 | 0 | not asked |
| own-memory vs nothing | tokens from the cache in percent | 74.88 | 75.9 | +1.4% | +0.4% | +1.5% | too few items | 1 / 1 / 2 | 1.0000 | 0 | not asked |
| own-memory vs nothing | tokens from the cache after the first request in percent | 88.63 | 89.48 | +1.0% | +0.6% | +0.9% | too few items | 2 / 0 / 2 | 0.5000 | 0 | not asked |
| own-memory vs nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |
| old-session vs nothing | cost in dollars | 0.6837 | 0.8544 | +25.0% | +37.6% | +28.1% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| old-session vs nothing | requests | 20.8 | 18.2 | -12.5% | -16.3% | -10.1% | too few items | 3 / 1 / 0 | 0.6250 | 0 | too few to tell |
| old-session vs nothing | tool calls | 18.4 | 14.6 | -20.7% | -21.4% | -15.5% | too few items | 3 / 1 / 0 | 0.6250 | 0 | too few to tell |
| old-session vs nothing | fresh input tokens | 127,771 | 169,714 | +32.8% | +48.6% | +34.8% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| old-session vs nothing | cached input tokens | 448,359 | 537,005 | +19.8% | +30.6% | +30.4% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| old-session vs nothing | output tokens | 12,783 | 12,191 | -4.6% | +1.8% | -0.5% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| old-session vs nothing | thinking tokens | 3,703 | 3,292 | -11.1% | -1.2% | +1.2% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| old-session vs nothing | steps | 20.8 | 18.2 | -12.5% | -16.3% | -10.1% | too few items | 3 / 1 / 0 | 0.6250 | 0 | not asked |
| old-session vs nothing | commands that asked the internet | 1 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) |
| old-session vs nothing | reasoning calls | 12.8 | 13.8 | +7.8% | -0.9% | +9.3% | too few items | 2 / 2 / 0 | 1.0000 | 0 | not asked |
| old-session vs nothing | tokens from the cache in percent | 74.88 | 74.99 | +0.1% | -3.3% | +0.3% | too few items | 1 / 3 / 0 | 0.6250 | 0 | not asked |
| old-session vs nothing | tokens from the cache after the first request in percent | 88.63 | 93.38 | +5.4% | +5.0% | +5.4% | too few items | 4 / 0 / 0 | 0.1250 | 0 | not asked |
| old-session vs nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |
| ai-memory vs own-memory | cost in dollars | 0.6748 | 0.6966 | +3.2% | +3.7% | +3.8% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs own-memory | requests | 20.8 | 19.8 | -4.8% | -4.5% | -4.7% | too few items | 4 / 0 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs own-memory | tool calls | 19.6 | 16.8 | -14.3% | -13.2% | -13.0% | too few items | 4 / 0 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs own-memory | fresh input tokens | 126,657 | 133,284 | +5.2% | +5.7% | +5.7% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs own-memory | cached input tokens | 429,627 | 442,127 | +2.9% | +3.5% | +3.4% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs own-memory | output tokens | 12,529 | 11,934 | -4.7% | -3.3% | -4.8% | too few items | 4 / 0 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs own-memory | thinking tokens | 3,570 | 3,628 | +1.6% | -5.6% | -4.4% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs own-memory | steps | 20.8 | 19.8 | -4.8% | -4.5% | -4.7% | too few items | 4 / 0 / 0 | 0.1250 | 0 | not asked |
| ai-memory vs own-memory | commands that asked the internet | 0.8 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) |
| ai-memory vs own-memory | reasoning calls | 12 | 12.4 | +3.3% | -1.3% | +4.6% | too few items | 2 / 2 / 0 | 1.0000 | 0 | not asked |
| ai-memory vs own-memory | tokens from the cache in percent | 75.9 | 74.55 | -1.8% | -1.7% | -1.8% | too few items | 0 / 3 / 1 | 0.2500 | 0 | not asked |
| ai-memory vs own-memory | tokens from the cache after the first request in percent | 89.48 | 89.68 | +0.2% | +0.1% | +0.2% | too few items | 1 / 0 / 3 | 1.0000 | 0 | not asked |
| ai-memory vs own-memory | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: ai-memory vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| nothing | cost in dollars | 4 | 4 | 0.6837 | 0.6966 | +1.9% | +3.0% | too few items | too few to tell | not measured |
| nothing | requests | 4 | 4 | 20.8 | 19.8 | -4.8% | -3.4% | too few items | too few to tell | not measured |
| nothing | tool calls | 4 | 4 | 18.4 | 16.8 | -8.7% | -5.4% | too few items | too few to tell | not measured |
| nothing | fresh input tokens | 4 | 4 | 127,771 | 133,284 | +4.3% | +5.1% | too few items | too few to tell | not measured |
| nothing | cached input tokens | 4 | 4 | 448,359 | 442,127 | -1.4% | +3.9% | too few items | too few to tell | not measured |
| nothing | output tokens | 4 | 4 | 12,783 | 11,934 | -6.6% | -5.9% | too few items | too few to tell | not measured |
| nothing | thinking tokens | 4 | 4 | 3,703 | 3,628 | -2.0% | -1.8% | too few items | too few to tell | not measured |
| nothing | steps | 4 | 4 | 20.8 | 19.8 | -4.8% | -3.4% | too few items | not asked | not measured |
| nothing | commands that asked the internet | 4 | 4 | 1 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| nothing | reasoning calls | 4 | 4 | 12.8 | 12.4 | -3.1% | -2.7% | too few items | not asked | not measured |
| nothing | tokens from the cache in percent | 4 | 4 | 74.88 | 74.55 | -0.4% | -0.3% | too few items | not asked | not measured |
| nothing | tokens from the cache after the first request in percent | 4 | 4 | 88.63 | 89.68 | +1.2% | +1.2% | too few items | not asked | not measured |
| nothing | cache breaks | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |

## By group: own-memory vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| nothing | cost in dollars | 4 | 4 | 0.6837 | 0.6748 | -1.3% | -0.8% | too few items | too few to tell | not measured |
| nothing | requests | 4 | 4 | 20.8 | 20.8 | 0.0% | +1.4% | too few items | too few to tell | not measured |
| nothing | tool calls | 4 | 4 | 18.4 | 19.6 | +6.5% | +8.8% | too few items | too few to tell | not measured |
| nothing | fresh input tokens | 4 | 4 | 127,771 | 126,657 | -0.9% | -0.5% | too few items | too few to tell | not measured |
| nothing | cached input tokens | 4 | 4 | 448,359 | 429,627 | -4.2% | +0.5% | too few items | too few to tell | not measured |
| nothing | output tokens | 4 | 4 | 12,783 | 12,529 | -2.0% | -1.2% | too few items | too few to tell | not measured |
| nothing | thinking tokens | 4 | 4 | 3,703 | 3,570 | -3.6% | +2.6% | too few items | too few to tell | not measured |
| nothing | steps | 4 | 4 | 20.8 | 20.8 | 0.0% | +1.4% | too few items | not asked | not measured |
| nothing | commands that asked the internet | 4 | 4 | 1 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| nothing | reasoning calls | 4 | 4 | 12.8 | 12 | -6.2% | -6.8% | too few items | not asked | not measured |
| nothing | tokens from the cache in percent | 4 | 4 | 74.88 | 75.9 | +1.4% | +1.5% | too few items | not asked | not measured |
| nothing | tokens from the cache after the first request in percent | 4 | 4 | 88.63 | 89.48 | +1.0% | +0.9% | too few items | not asked | not measured |
| nothing | cache breaks | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |

## By group: old-session vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| nothing | cost in dollars | 4 | 4 | 0.6837 | 0.8544 | +25.0% | +28.1% | too few items | too few to tell | not measured |
| nothing | requests | 4 | 4 | 20.8 | 18.2 | -12.5% | -10.1% | too few items | too few to tell | not measured |
| nothing | tool calls | 4 | 4 | 18.4 | 14.6 | -20.7% | -15.5% | too few items | too few to tell | not measured |
| nothing | fresh input tokens | 4 | 4 | 127,771 | 169,714 | +32.8% | +34.8% | too few items | too few to tell | not measured |
| nothing | cached input tokens | 4 | 4 | 448,359 | 537,005 | +19.8% | +30.4% | too few items | too few to tell | not measured |
| nothing | output tokens | 4 | 4 | 12,783 | 12,191 | -4.6% | -0.5% | too few items | too few to tell | not measured |
| nothing | thinking tokens | 4 | 4 | 3,703 | 3,292 | -11.1% | +1.2% | too few items | too few to tell | not measured |
| nothing | steps | 4 | 4 | 20.8 | 18.2 | -12.5% | -10.1% | too few items | not asked | not measured |
| nothing | commands that asked the internet | 4 | 4 | 1 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| nothing | reasoning calls | 4 | 4 | 12.8 | 13.8 | +7.8% | +9.3% | too few items | not asked | not measured |
| nothing | tokens from the cache in percent | 4 | 4 | 74.88 | 74.99 | +0.1% | +0.3% | too few items | not asked | not measured |
| nothing | tokens from the cache after the first request in percent | 4 | 4 | 88.63 | 93.38 | +5.4% | +5.4% | too few items | not asked | not measured |
| nothing | cache breaks | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |

## By group: ai-memory vs own-memory

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| nothing | cost in dollars | 4 | 4 | 0.6748 | 0.6966 | +3.2% | +3.8% | too few items | too few to tell | not measured |
| nothing | requests | 4 | 4 | 20.8 | 19.8 | -4.8% | -4.7% | too few items | too few to tell | not measured |
| nothing | tool calls | 4 | 4 | 19.6 | 16.8 | -14.3% | -13.0% | too few items | too few to tell | not measured |
| nothing | fresh input tokens | 4 | 4 | 126,657 | 133,284 | +5.2% | +5.7% | too few items | too few to tell | not measured |
| nothing | cached input tokens | 4 | 4 | 429,627 | 442,127 | +2.9% | +3.4% | too few items | too few to tell | not measured |
| nothing | output tokens | 4 | 4 | 12,529 | 11,934 | -4.7% | -4.8% | too few items | too few to tell | not measured |
| nothing | thinking tokens | 4 | 4 | 3,570 | 3,628 | +1.6% | -4.4% | too few items | too few to tell | not measured |
| nothing | steps | 4 | 4 | 20.8 | 19.8 | -4.8% | -4.7% | too few items | not asked | not measured |
| nothing | commands that asked the internet | 4 | 4 | 0.8 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 4 jobs have any) | not measured |
| nothing | reasoning calls | 4 | 4 | 12 | 12.4 | +3.3% | +4.6% | too few items | not asked | not measured |
| nothing | tokens from the cache in percent | 4 | 4 | 75.9 | 74.55 | -1.8% | -1.8% | too few items | not asked | not measured |
| nothing | tokens from the cache after the first request in percent | 4 | 4 | 89.48 | 89.68 | +0.2% | +0.2% | too few items | not asked | not measured |
| nothing | cache breaks | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |

## Every item: cost in dollars

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 0.165112 | 0.176626 | 0.182583 | 0.24191 |
| `apart-dead-job` | 0.109944 | 0.109809 | 0.122239 | 0.199946 |
| `apart-inline-table` | 0.176118 | 0.170908 | 0.16559 | 0.227806 |
| `apart-no-position` | 0.232487 | 0.217451 | 0.226196 | 0.184731 |

## Every item: requests

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 5 | 5 | 4.8 | 4.2 |
| `apart-dead-job` | 3.4 | 4 | 3.8 | 4.4 |
| `apart-inline-table` | 6 | 5.4 | 5.2 | 5 |
| `apart-no-position` | 6.4 | 6.4 | 6 | 4.6 |

## Every item: tool calls

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 4.4 | 5.2 | 4.2 | 3.4 |
| `apart-dead-job` | 2.4 | 3 | 2.8 | 3.4 |
| `apart-inline-table` | 5 | 4.6 | 4.4 | 4 |
| `apart-no-position` | 6.6 | 6.8 | 5.4 | 3.8 |

## Every item: fresh input tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 29,494 | 31,261 | 32,894 | 48,082 |
| `apart-dead-job` | 22,777 | 22,182 | 25,295 | 42,119 |
| `apart-inline-table` | 32,427 | 32,604 | 31,940 | 44,018 |
| `apart-no-position` | 43,074 | 40,610 | 43,155 | 35,496 |

## Every item: cached input tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 96,717 | 99,264 | 101,913 | 138,471 |
| `apart-dead-job` | 46,981 | 60,463 | 63,670 | 133,693 |
| `apart-inline-table` | 125,821 | 106,720 | 111,390 | 149,995 |
| `apart-no-position` | 178,840 | 163,180 | 165,155 | 114,845 |

## Every item: output tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 3,749 | 4,168 | 4,084 | 3,575 |
| `apart-dead-job` | 1,415 | 1,505 | 1,471 | 1,812 |
| `apart-inline-table` | 3,385 | 2,984 | 2,671 | 3,676 |
| `apart-no-position` | 4,233 | 3,872 | 3,708 | 3,128 |

## Every item: thinking tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 1,247 | 1,244 | 1,437 | 1,067 |
| `apart-dead-job` | 253.4 | 336.2 | 293.2 | 392 |
| `apart-inline-table` | 677.6 | 646.4 | 523.6 | 773.6 |
| `apart-no-position` | 1,525 | 1,344 | 1,374 | 1,060 |

## Every item: steps

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 5 | 5 | 4.8 | 4.2 |
| `apart-dead-job` | 3.4 | 4 | 3.8 | 4.4 |
| `apart-inline-table` | 6 | 5.4 | 5.2 | 5 |
| `apart-no-position` | 6.4 | 6.4 | 6 | 4.6 |

## Every item: commands that asked the internet

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 0 | 0 | 0 | 0 |
| `apart-dead-job` | 0 | 0 | 0 | 0 |
| `apart-inline-table` | 0 | 0 | 0 | 0 |
| `apart-no-position` | 1 | 0.8 | 1 | 0.8 |

## Every item: reasoning calls

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 3 | 3.2 | 3.4 | 2.8 |
| `apart-dead-job` | 2.2 | 2.4 | 2.2 | 3.6 |
| `apart-inline-table` | 3.8 | 2.2 | 3 | 3.4 |
| `apart-no-position` | 3.8 | 4.2 | 3.8 | 4 |

## Every item: tokens from the cache in percent

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 75.2832 | 75.5944 | 74.8775 | 73.1775 |
| `apart-dead-job` | 66.8362 | 72.4101 | 70.4245 | 75.3626 |
| `apart-inline-table` | 78.7 | 76.5171 | 75.1836 | 75.6898 |
| `apart-no-position` | 78.7104 | 79.0737 | 77.6986 | 75.7297 |

## Every item: tokens from the cache after the first request in percent

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 88.5317 | 88.2418 | 88.7886 | 93.1124 |
| `apart-dead-job` | 90.8655 | 94.0075 | 93.2536 | 95.1965 |
| `apart-inline-table` | 88.8425 | 88.132 | 89.5666 | 90.8934 |
| `apart-no-position` | 86.2735 | 87.5341 | 87.1106 | 94.3153 |

## Every item: cache breaks

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 0 | 0 | 0 | 0 |
| `apart-dead-job` | 0 | 0 | 0 | 0 |
| `apart-inline-table` | 0 | 0 | 0 | 0 |
| `apart-no-position` | 0 | 0 | 0 | 0 |

## Every item: right answer

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `apart-dead-job` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `apart-inline-table` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `apart-no-position` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: right without the rule about the promised version

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `apart-dead-job` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `apart-inline-table` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `apart-no-position` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: change passes the check

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `apart-comma-name` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `apart-dead-job` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `apart-inline-table` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `apart-no-position` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
