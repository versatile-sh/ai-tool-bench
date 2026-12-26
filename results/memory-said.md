# A new session after an old one, when only the person said what is needed

**The idea.** Let the same person come back to the same agent in four ways: with nothing from the last session, with the memory of Claude Code, with ai-memory, and by going on with the last session itself. That last session is one recording, the same for all four.

**Question.** The person agreed on something with Claude in the last session, and now says "as we agreed". Is more of the work right with ai-memory than with the memory that Claude Code has itself?

**This test claims no saving.** The case asks how much of the work is right. That is no saving.

## How this test is built

|  |  |
|---|---|
| **Test** | Memory between sessions |
| **Jobs** | 4 jobs that need something which the person said in the session before and which stands in no file, each in five wordings |
| **Why each item counts on its own** | each item is another job in another project |
| **Runs** | 5 per job and side, 80 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when the work does what the person asks now and what was agreed before, and when nothing else broke. The program and the readers both have to say so. |
| **Who judges** | a program and two AI models, and both have to say right: the program runs the finished code, and the models read every change; a third one decides where they differ; they see neither the side nor the verdict of our program, and they compare the work with a text of ours about the right one |
| **What keeps the sides apart** | a new container for each session, with what its side has from the last session and nothing else; all sides of a job start together in a random order; the only way out leads to the model; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Four jobs in four projects, two in Go and two in JavaScript, with one agent, one model and one effort, so only a large difference can be proven. What is needed stood in the first or the last request of the last session in three of the four jobs, and ai-memory hands over these two by itself. A draw put it there, and another draw could have put it there in one job. There is one earlier session, right before the new one: what happens after a month, with hundreds of them, was not tested. The one sentence with which the person asked Claude Code for its note, and the answer to it, are not in these numbers; README.md in sessions/memory has their price. The old session was always older than one hour, so its whole text had to be stored again; before that hour is over, going on with it costs less. ai-memory ran the way it comes, without a model of its own; with one it can write better notes, and it costs more. Its server worked on the one processor of its session, so it can be faster elsewhere. AI models wrote the jobs, the earlier requests and the checks for this test. In two jobs a session could build what Claude had suggested and the person had not answered, and we call that wrong. For one of the two jobs that was written before the recording, for the other it was not. Without this, up to 14 jobs are right with the memory of Claude Code in place of 7. Version tested: ai-memory 3.8.1. The computer was busy at times: in every round a session waited for a processor for more than 2% of its time, so no time is published. Everything else of these rounds counts. Installing a side failed at first and began again from a clean state: ai-memory before 1 sessions, with at most 3 tries. The checks let 51 changes pass, and readers who did not see the side called some of them wrong: own-memory 8, ai-memory 4, old-session 8. A change is right only when it still works with the version of Go or Node.js that the library promises in writing. No session is wrong for this reason alone, so all numbers are the same without it. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | requests | requests, typical change | tool calls | tool calls, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | steps | steps, typical change | commands that asked the internet | commands that asked the internet, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| nothing (the reference) | right answer: 0 of 20 (0.0%, interval 0.0% to 16.1%); right without the rule about the promised version: 0 of 20 (0.0%, interval 0.0% to 16.1%); change passes the check: 0 of 20 (0.0%, interval 0.0% to 16.1%) | 0.6996 | the reference | 21 | the reference | 18 | the reference | 122,778 | the reference | 418,975 | the reference | 16,672 | the reference | 4,546 | the reference | 21 | the reference | 0 | the reference | 16.4 | the reference | 74.22 | the reference | 88.7 | the reference | 0 | the reference |
| own-memory | right answer: 7 of 20 (35.0%, interval 18.1% to 56.7%); right without the rule about the promised version: 7 of 20 (35.0%, interval 18.1% to 56.7%); change passes the check: 15 of 20 (75.0%, interval 53.1% to 88.8%) | 0.7846 | +11.6% | 23.2 | +11.5% | 24.4 | +38.0% | 133,407 | +7.8% | 523,915 | +26.9% | 19,867 | +19.4% | 5,024 | +0.9% | 23.2 | +11.5% | 0 | none in most jobs | 15.2 | -6.8% | 78.8 | +6.3% | 90.12 | +1.6% | 0 | none in most jobs |
| ai-memory | right answer: 16 of 20 (80.0%, interval 58.4% to 91.9%); right without the rule about the promised version: 16 of 20 (80.0%, interval 58.4% to 91.9%); change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%) | 0.9458 | +31.7% | 26 | +22.3% | 26 | +40.8% | 168,790 | +34.9% | 715,380 | +64.4% | 19,920 | +13.0% | 5,633 | +11.5% | 26 | +22.3% | 0 | none in most jobs | 19 | +15.2% | 79.36 | +7.0% | 89.28 | +0.7% | 0 | none in most jobs |
| old-session | right answer: 8 of 20 (40.0%, interval 21.9% to 61.3%); right without the rule about the promised version: 8 of 20 (40.0%, interval 21.9% to 61.3%); change passes the check: 16 of 20 (80.0%, interval 58.4% to 91.9%) | 0.7307 | +4.5% | 13.2 | -37.4% | 9.4 | -48.9% | 134,403 | +9.4% | 286,501 | -34.3% | 16,454 | -2.6% | 4,230 | -17.0% | 13.2 | -37.4% | 0 | none in most jobs | 11.4 | -30.3% | 63.26 | -15.5% | 90.99 | +2.5% | 0 | none in most jobs |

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

### ai-memory vs own-memory

**Main question**, named before the recording.

**Thesis.** With ai-memory more of the work is right than with the memory of Claude Code.

**Verdict: too few to tell.**

**Quality first**

- right answer: 16 of 20 (80.0%, interval 58.4% to 91.9%), against 7 of 20 (35.0%, interval 18.1% to 56.7%); difference +45.0 points, 95% interval -25.6 to +100.0: not proven; the largest loss in one project: said-upload-list, 4 of 5 right with own-memory and 3 of 5 with ai-memory
- right without the rule about the promised version: 16 of 20 (80.0%, interval 58.4% to 91.9%), against 7 of 20 (35.0%, interval 18.1% to 56.7%); difference +45.0 points, 95% interval -25.6 to +100.0: not asked
- change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 15 of 20 (75.0%, interval 53.1% to 88.8%); difference +25.0 points, 95% interval -35.2 to +85.2: not asked

**Evidence for the thesis**

- cost in dollars: typically +18.1%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 1 items, worse in 3, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 4 items at least this unevenly with probability 0.6250
- requests: +9.8% (too few items), too few to tell
- tool calls: +2.8% (too few items), too few to tell
- fresh input tokens: +25.2% (too few items), too few to tell
- cached input tokens: +30.4% (too few items), too few to tell
- output tokens: -5.3% (too few items), too few to tell
- thinking tokens: +10.7% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 4.

### ai-memory vs nothing

**Second question.**

**Thesis.** With ai-memory more of the work is right than with nothing from the last session.

**Verdict: too few to tell.**

**Quality first**

- right answer: 16 of 20 (80.0%, interval 58.4% to 91.9%), against 0 of 20 (0.0%, interval 0.0% to 16.1%); difference +80.0 points, 95% interval +43.3 to +100.0: better; no project has fewer right answers than before
- right without the rule about the promised version: 16 of 20 (80.0%, interval 58.4% to 91.9%), against 0 of 20 (0.0%, interval 0.0% to 16.1%); difference +80.0 points, 95% interval +43.3 to +100.0: not asked
- change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 0 of 20 (0.0%, interval 0.0% to 16.1%); difference +100.0 points, 95% interval +67.8 to +100.0: not asked

**Evidence for the thesis**

- quality, right answer: better
- cost in dollars: typically +31.7%; 95% interval: too few items

**Evidence against it, or that weakens it**

- better in 0 items, worse in 4, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 4 items at least this unevenly with probability 0.1250
- requests: +22.3% (too few items), too few to tell
- tool calls: +40.8% (too few items), too few to tell
- fresh input tokens: +34.9% (too few items), too few to tell
- cached input tokens: +64.4% (too few items), too few to tell
- output tokens: +13.0% (too few items), too few to tell
- thinking tokens: +11.5% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 4.

### own-memory vs nothing

**Second question.**

**Thesis.** With the memory of Claude Code more of the work is right than with nothing from the last session.

**Verdict: too few to tell.**

**Quality first**

- right answer: 7 of 20 (35.0%, interval 18.1% to 56.7%), against 0 of 20 (0.0%, interval 0.0% to 16.1%); difference +35.0 points, 95% interval -19.4 to +89.4: not proven; no project has fewer right answers than before
- right without the rule about the promised version: 7 of 20 (35.0%, interval 18.1% to 56.7%), against 0 of 20 (0.0%, interval 0.0% to 16.1%); difference +35.0 points, 95% interval -19.4 to +89.4: not asked
- change passes the check: 15 of 20 (75.0%, interval 53.1% to 88.8%), against 0 of 20 (0.0%, interval 0.0% to 16.1%); difference +75.0 points, 95% interval +14.8 to +100.0: not asked

**Evidence for the thesis**

- cost in dollars: typically +11.6%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 0 items, worse in 4, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 4 items at least this unevenly with probability 0.1250
- requests: +11.5% (too few items), too few to tell
- tool calls: +38.0% (too few items), too few to tell
- fresh input tokens: +7.8% (too few items), too few to tell
- cached input tokens: +26.9% (too few items), too few to tell
- output tokens: +19.4% (too few items), too few to tell
- thinking tokens: +0.9% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 4.

### ai-memory vs old-session

**Second question.**

**Thesis.** With ai-memory as much of the work is right as when the person goes on with the old session, and it costs less.

**Verdict: too few to tell.**

**Quality first**

- right answer: 16 of 20 (80.0%, interval 58.4% to 91.9%), against 8 of 20 (40.0%, interval 21.9% to 61.3%); difference +40.0 points, 95% interval -50.0 to +100.0: not proven; the largest loss in one project: said-upload-list, 5 of 5 right with old-session and 3 of 5 with ai-memory
- right without the rule about the promised version: 16 of 20 (80.0%, interval 58.4% to 91.9%), against 8 of 20 (40.0%, interval 21.9% to 61.3%); difference +40.0 points, 95% interval -50.0 to +100.0: not asked
- change passes the check: 20 of 20 (100.0%, interval 83.9% to 100.0%), against 16 of 20 (80.0%, interval 58.4% to 91.9%); difference +20.0 points, 95% interval -43.6 to +83.6: not asked

**Evidence for the thesis**

- cost in dollars: typically +26.1%; 95% interval: too few items

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 0 items, worse in 4, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 4 items at least this unevenly with probability 0.1250
- requests: +93.5% (too few items), too few to tell
- tool calls: +166.3% (too few items), too few to tell
- fresh input tokens: +23.3% (too few items), too few to tell
- cached input tokens: +141.9% (too few items), too few to tell
- output tokens: +16.0% (too few items), too few to tell
- thinking tokens: +34.9% (too few items), too few to tell

**What would give an answer on cost in dollars:** at least 6 independent items; there are 4.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| ai-memory vs own-memory | right answer | 7 of 20 (35.0%, interval 18.1% to 56.7%) | 16 of 20 (80.0%, interval 58.4% to 91.9%) | +45.0 points, 95% interval -25.6 to +100.0 | 3 / 1 / 0 | 0.0117 | **not proven** |
| ai-memory vs own-memory | right without the rule about the promised version | 7 of 20 (35.0%, interval 18.1% to 56.7%) | 16 of 20 (80.0%, interval 58.4% to 91.9%) | +45.0 points, 95% interval -25.6 to +100.0 | 3 / 1 / 0 | 0.0117 | **not asked** |
| ai-memory vs own-memory | change passes the check | 15 of 20 (75.0%, interval 53.1% to 88.8%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | +25.0 points, 95% interval -35.2 to +85.2 | 2 / 0 / 2 | 0.0625 | **not asked** |
| ai-memory vs nothing | right answer | 0 of 20 (0.0%, interval 0.0% to 16.1%) | 16 of 20 (80.0%, interval 58.4% to 91.9%) | +80.0 points, 95% interval +43.3 to +100.0 | 4 / 0 / 0 | < 0.0001 | **better** |
| ai-memory vs nothing | right without the rule about the promised version | 0 of 20 (0.0%, interval 0.0% to 16.1%) | 16 of 20 (80.0%, interval 58.4% to 91.9%) | +80.0 points, 95% interval +43.3 to +100.0 | 4 / 0 / 0 | < 0.0001 | **not asked** |
| ai-memory vs nothing | change passes the check | 0 of 20 (0.0%, interval 0.0% to 16.1%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | +100.0 points, 95% interval +67.8 to +100.0 | 4 / 0 / 0 | < 0.0001 | **not asked** |
| own-memory vs nothing | right answer | 0 of 20 (0.0%, interval 0.0% to 16.1%) | 7 of 20 (35.0%, interval 18.1% to 56.7%) | +35.0 points, 95% interval -19.4 to +89.4 | 3 / 0 / 1 | 0.0156 | **not proven** |
| own-memory vs nothing | right without the rule about the promised version | 0 of 20 (0.0%, interval 0.0% to 16.1%) | 7 of 20 (35.0%, interval 18.1% to 56.7%) | +35.0 points, 95% interval -19.4 to +89.4 | 3 / 0 / 1 | 0.0156 | **not asked** |
| own-memory vs nothing | change passes the check | 0 of 20 (0.0%, interval 0.0% to 16.1%) | 15 of 20 (75.0%, interval 53.1% to 88.8%) | +75.0 points, 95% interval +14.8 to +100.0 | 4 / 0 / 0 | 0.0001 | **not asked** |
| ai-memory vs old-session | right answer | 8 of 20 (40.0%, interval 21.9% to 61.3%) | 16 of 20 (80.0%, interval 58.4% to 91.9%) | +40.0 points, 95% interval -50.0 to +100.0 | 3 / 1 / 0 | 0.0386 | **not proven** |
| ai-memory vs old-session | right without the rule about the promised version | 8 of 20 (40.0%, interval 21.9% to 61.3%) | 16 of 20 (80.0%, interval 58.4% to 91.9%) | +40.0 points, 95% interval -50.0 to +100.0 | 3 / 1 / 0 | 0.0386 | **not asked** |
| ai-memory vs old-session | change passes the check | 16 of 20 (80.0%, interval 58.4% to 91.9%) | 20 of 20 (100.0%, interval 83.9% to 100.0%) | +20.0 points, 95% interval -43.6 to +83.6 | 1 / 0 / 3 | 0.1250 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| ai-memory vs own-memory | cost in dollars | 0.7846 | 0.9458 | +20.5% | +24.1% | +18.1% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs own-memory | requests | 23.2 | 26 | +12.1% | +18.7% | +9.8% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs own-memory | tool calls | 24.4 | 26 | +6.6% | +12.0% | +2.8% | too few items | 1 / 2 / 1 | 1.0000 | 0 | too few to tell |
| ai-memory vs own-memory | fresh input tokens | 133,407 | 168,790 | +26.5% | +28.9% | +25.2% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs own-memory | cached input tokens | 523,915 | 715,380 | +36.5% | +49.1% | +30.4% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs own-memory | output tokens | 19,867 | 19,920 | +0.3% | +0.1% | -5.3% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs own-memory | thinking tokens | 5,024 | 5,633 | +12.1% | +12.9% | +10.7% | too few items | 0 / 3 / 1 | 0.2500 | 0 | too few to tell |
| ai-memory vs own-memory | steps | 23.2 | 26 | +12.1% | +18.7% | +9.8% | too few items | 1 / 3 / 0 | 0.6250 | 0 | not asked |
| ai-memory vs own-memory | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |
| ai-memory vs own-memory | reasoning calls | 15.2 | 19 | +25.0% | +27.7% | +23.8% | too few items | 0 / 3 / 1 | 0.2500 | 0 | not asked |
| ai-memory vs own-memory | tokens from the cache in percent | 78.8 | 79.36 | +0.7% | +2.7% | +0.7% | too few items | 3 / 1 / 0 | 0.6250 | 0 | not asked |
| ai-memory vs own-memory | tokens from the cache after the first request in percent | 90.12 | 89.28 | -0.9% | -1.0% | -0.9% | too few items | 0 / 2 / 2 | 0.5000 | 0 | not asked |
| ai-memory vs own-memory | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |
| ai-memory vs nothing | cost in dollars | 0.6996 | 0.9458 | +35.2% | +35.5% | +31.7% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs nothing | requests | 21 | 26 | +23.8% | +33.3% | +22.3% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs nothing | tool calls | 18 | 26 | +44.4% | +52.3% | +40.8% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs nothing | fresh input tokens | 122,778 | 168,790 | +37.5% | +36.7% | +34.9% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs nothing | cached input tokens | 418,975 | 715,380 | +70.7% | +83.1% | +64.4% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs nothing | output tokens | 16,672 | 19,920 | +19.5% | +20.6% | +13.0% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs nothing | thinking tokens | 4,546 | 5,633 | +23.9% | +11.8% | +11.5% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| ai-memory vs nothing | steps | 21 | 26 | +23.8% | +33.3% | +22.3% | too few items | 1 / 3 / 0 | 0.6250 | 0 | not asked |
| ai-memory vs nothing | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |
| ai-memory vs nothing | reasoning calls | 16.4 | 19 | +15.9% | +13.2% | +15.2% | too few items | 1 / 3 / 0 | 0.6250 | 0 | not asked |
| ai-memory vs nothing | tokens from the cache in percent | 74.22 | 79.36 | +6.9% | +9.3% | +7.0% | too few items | 3 / 1 / 0 | 0.6250 | 0 | not asked |
| ai-memory vs nothing | tokens from the cache after the first request in percent | 88.7 | 89.28 | +0.6% | +0.4% | +0.7% | too few items | 1 / 0 / 3 | 1.0000 | 0 | not asked |
| ai-memory vs nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |
| own-memory vs nothing | cost in dollars | 0.6996 | 0.7846 | +12.1% | +10.8% | +11.6% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| own-memory vs nothing | requests | 21 | 23.2 | +10.5% | +14.0% | +11.5% | too few items | 0 / 3 / 1 | 0.2500 | 0 | too few to tell |
| own-memory vs nothing | tool calls | 18 | 24.4 | +35.6% | +40.4% | +38.0% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| own-memory vs nothing | fresh input tokens | 122,778 | 133,407 | +8.7% | +5.8% | +7.8% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| own-memory vs nothing | cached input tokens | 418,975 | 523,915 | +25.0% | +26.9% | +26.9% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| own-memory vs nothing | output tokens | 16,672 | 19,867 | +19.2% | +20.0% | +19.4% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| own-memory vs nothing | thinking tokens | 4,546 | 5,024 | +10.5% | +0.5% | +0.9% | too few items | 2 / 2 / 0 | 1.0000 | 0 | too few to tell |
| own-memory vs nothing | steps | 21 | 23.2 | +10.5% | +14.0% | +11.5% | too few items | 0 / 3 / 1 | 0.2500 | 0 | not asked |
| own-memory vs nothing | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |
| own-memory vs nothing | reasoning calls | 16.4 | 15.2 | -7.3% | -10.3% | -6.8% | too few items | 3 / 1 / 0 | 0.6250 | 0 | not asked |
| own-memory vs nothing | tokens from the cache in percent | 74.22 | 78.8 | +6.2% | +5.9% | +6.3% | too few items | 4 / 0 / 0 | 0.1250 | 0 | not asked |
| own-memory vs nothing | tokens from the cache after the first request in percent | 88.7 | 90.12 | +1.6% | +1.3% | +1.6% | too few items | 3 / 0 / 1 | 0.2500 | 0 | not asked |
| own-memory vs nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |
| ai-memory vs old-session | cost in dollars | 0.7307 | 0.9458 | +29.4% | +25.3% | +26.1% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs old-session | requests | 13.2 | 26 | +97.0% | +84.2% | +93.5% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs old-session | tool calls | 9.4 | 26 | +176.6% | +148.3% | +166.3% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs old-session | fresh input tokens | 134,403 | 168,790 | +25.6% | +21.9% | +23.3% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs old-session | cached input tokens | 286,501 | 715,380 | +149.7% | +118.1% | +141.9% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs old-session | output tokens | 16,454 | 19,920 | +21.1% | +17.3% | +16.0% | too few items | 1 / 3 / 0 | 0.6250 | 0 | too few to tell |
| ai-memory vs old-session | thinking tokens | 4,230 | 5,633 | +33.2% | +30.5% | +34.9% | too few items | 0 / 4 / 0 | 0.1250 | 0 | too few to tell |
| ai-memory vs old-session | steps | 13.2 | 26 | +97.0% | +84.2% | +93.5% | too few items | 0 / 4 / 0 | 0.1250 | 0 | not asked |
| ai-memory vs old-session | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |
| ai-memory vs old-session | reasoning calls | 11.4 | 19 | +66.7% | +58.6% | +64.6% | too few items | 0 / 4 / 0 | 0.1250 | 0 | not asked |
| ai-memory vs old-session | tokens from the cache in percent | 63.26 | 79.36 | +25.5% | +18.8% | +26.6% | too few items | 4 / 0 / 0 | 0.1250 | 0 | not asked |
| ai-memory vs old-session | tokens from the cache after the first request in percent | 90.99 | 89.28 | -1.9% | -3.6% | -1.8% | too few items | 1 / 3 / 0 | 0.6250 | 0 | not asked |
| ai-memory vs old-session | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: ai-memory vs own-memory

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| said | cost in dollars | 4 | 4 | 0.7846 | 0.9458 | +20.5% | +18.1% | too few items | too few to tell | not measured |
| said | requests | 4 | 4 | 23.2 | 26 | +12.1% | +9.8% | too few items | too few to tell | not measured |
| said | tool calls | 4 | 4 | 24.4 | 26 | +6.6% | +2.8% | too few items | too few to tell | not measured |
| said | fresh input tokens | 4 | 4 | 133,407 | 168,790 | +26.5% | +25.2% | too few items | too few to tell | not measured |
| said | cached input tokens | 4 | 4 | 523,915 | 715,380 | +36.5% | +30.4% | too few items | too few to tell | not measured |
| said | output tokens | 4 | 4 | 19,867 | 19,920 | +0.3% | -5.3% | too few items | too few to tell | not measured |
| said | thinking tokens | 4 | 4 | 5,024 | 5,633 | +12.1% | +10.7% | too few items | too few to tell | not measured |
| said | steps | 4 | 4 | 23.2 | 26 | +12.1% | +9.8% | too few items | not asked | not measured |
| said | commands that asked the internet | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| said | reasoning calls | 4 | 4 | 15.2 | 19 | +25.0% | +23.8% | too few items | not asked | not measured |
| said | tokens from the cache in percent | 4 | 4 | 78.8 | 79.36 | +0.7% | +0.7% | too few items | not asked | not measured |
| said | tokens from the cache after the first request in percent | 4 | 4 | 90.12 | 89.28 | -0.9% | -0.9% | too few items | not asked | not measured |
| said | cache breaks | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |

## By group: ai-memory vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| said | cost in dollars | 4 | 4 | 0.6996 | 0.9458 | +35.2% | +31.7% | too few items | too few to tell | not measured |
| said | requests | 4 | 4 | 21 | 26 | +23.8% | +22.3% | too few items | too few to tell | not measured |
| said | tool calls | 4 | 4 | 18 | 26 | +44.4% | +40.8% | too few items | too few to tell | not measured |
| said | fresh input tokens | 4 | 4 | 122,778 | 168,790 | +37.5% | +34.9% | too few items | too few to tell | not measured |
| said | cached input tokens | 4 | 4 | 418,975 | 715,380 | +70.7% | +64.4% | too few items | too few to tell | not measured |
| said | output tokens | 4 | 4 | 16,672 | 19,920 | +19.5% | +13.0% | too few items | too few to tell | not measured |
| said | thinking tokens | 4 | 4 | 4,546 | 5,633 | +23.9% | +11.5% | too few items | too few to tell | not measured |
| said | steps | 4 | 4 | 21 | 26 | +23.8% | +22.3% | too few items | not asked | not measured |
| said | commands that asked the internet | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| said | reasoning calls | 4 | 4 | 16.4 | 19 | +15.9% | +15.2% | too few items | not asked | not measured |
| said | tokens from the cache in percent | 4 | 4 | 74.22 | 79.36 | +6.9% | +7.0% | too few items | not asked | not measured |
| said | tokens from the cache after the first request in percent | 4 | 4 | 88.7 | 89.28 | +0.6% | +0.7% | too few items | not asked | not measured |
| said | cache breaks | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |

## By group: own-memory vs nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| said | cost in dollars | 4 | 4 | 0.6996 | 0.7846 | +12.1% | +11.6% | too few items | too few to tell | not measured |
| said | requests | 4 | 4 | 21 | 23.2 | +10.5% | +11.5% | too few items | too few to tell | not measured |
| said | tool calls | 4 | 4 | 18 | 24.4 | +35.6% | +38.0% | too few items | too few to tell | not measured |
| said | fresh input tokens | 4 | 4 | 122,778 | 133,407 | +8.7% | +7.8% | too few items | too few to tell | not measured |
| said | cached input tokens | 4 | 4 | 418,975 | 523,915 | +25.0% | +26.9% | too few items | too few to tell | not measured |
| said | output tokens | 4 | 4 | 16,672 | 19,867 | +19.2% | +19.4% | too few items | too few to tell | not measured |
| said | thinking tokens | 4 | 4 | 4,546 | 5,024 | +10.5% | +0.9% | too few items | too few to tell | not measured |
| said | steps | 4 | 4 | 21 | 23.2 | +10.5% | +11.5% | too few items | not asked | not measured |
| said | commands that asked the internet | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| said | reasoning calls | 4 | 4 | 16.4 | 15.2 | -7.3% | -6.8% | too few items | not asked | not measured |
| said | tokens from the cache in percent | 4 | 4 | 74.22 | 78.8 | +6.2% | +6.3% | too few items | not asked | not measured |
| said | tokens from the cache after the first request in percent | 4 | 4 | 88.7 | 90.12 | +1.6% | +1.6% | too few items | not asked | not measured |
| said | cache breaks | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |

## By group: ai-memory vs old-session

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| said | cost in dollars | 4 | 4 | 0.7307 | 0.9458 | +29.4% | +26.1% | too few items | too few to tell | not measured |
| said | requests | 4 | 4 | 13.2 | 26 | +97.0% | +93.5% | too few items | too few to tell | not measured |
| said | tool calls | 4 | 4 | 9.4 | 26 | +176.6% | +166.3% | too few items | too few to tell | not measured |
| said | fresh input tokens | 4 | 4 | 134,403 | 168,790 | +25.6% | +23.3% | too few items | too few to tell | not measured |
| said | cached input tokens | 4 | 4 | 286,501 | 715,380 | +149.7% | +141.9% | too few items | too few to tell | not measured |
| said | output tokens | 4 | 4 | 16,454 | 19,920 | +21.1% | +16.0% | too few items | too few to tell | not measured |
| said | thinking tokens | 4 | 4 | 4,230 | 5,633 | +33.2% | +34.9% | too few items | too few to tell | not measured |
| said | steps | 4 | 4 | 13.2 | 26 | +97.0% | +93.5% | too few items | not asked | not measured |
| said | commands that asked the internet | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |
| said | reasoning calls | 4 | 4 | 11.4 | 19 | +66.7% | +64.6% | too few items | not asked | not measured |
| said | tokens from the cache in percent | 4 | 4 | 63.26 | 79.36 | +25.5% | +26.6% | too few items | not asked | not measured |
| said | tokens from the cache after the first request in percent | 4 | 4 | 90.99 | 89.28 | -1.9% | -1.8% | too few items | not asked | not measured |
| said | cache breaks | 4 | 4 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 4 jobs have any) | not measured |

## Every item: cost in dollars

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 0.22356 | 0.26174 | 0.339901 | 0.229614 |
| `said-plain-link` | 0.151568 | 0.168245 | 0.163741 | 0.150042 |
| `said-sign-in-answer` | 0.153282 | 0.165092 | 0.195735 | 0.166349 |
| `said-upload-list` | 0.171239 | 0.189518 | 0.246421 | 0.184743 |

## Every item: requests

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 6.6 | 6.6 | 8.8 | 4 |
| `said-plain-link` | 5.6 | 6.2 | 4.8 | 3.4 |
| `said-sign-in-answer` | 4.2 | 5 | 5.6 | 3.6 |
| `said-upload-list` | 4.6 | 5.4 | 6.8 | 2.2 |

## Every item: tool calls

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 6.6 | 7.8 | 9.8 | 3.6 |
| `said-plain-link` | 4.6 | 6.8 | 4 | 2.4 |
| `said-sign-in-answer` | 3.2 | 5 | 5 | 2.2 |
| `said-upload-list` | 3.6 | 4.8 | 7.2 | 1.2 |

## Every item: fresh input tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 37,235 | 43,680 | 58,631 | 40,886 |
| `said-plain-link` | 29,395 | 31,702 | 33,240 | 30,532 |
| `said-sign-in-answer` | 28,359 | 29,185 | 36,158 | 31,917 |
| `said-upload-list` | 27,790 | 28,841 | 40,761 | 31,068 |

## Every item: cached input tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 155,479 | 181,980 | 292,975 | 109,657 |
| `said-plain-link` | 109,601 | 137,053 | 107,024 | 68,688 |
| `said-sign-in-answer` | 78,147 | 100,618 | 139,090 | 76,984 |
| `said-upload-list` | 75,748 | 104,264 | 176,290 | 31,172 |

## Every item: output tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 5,910 | 6,885 | 7,612 | 5,512 |
| `said-plain-link` | 2,305 | 2,776 | 2,010 | 2,106 |
| `said-sign-in-answer` | 3,205 | 3,831 | 3,722 | 3,100 |
| `said-upload-list` | 5,252 | 6,375 | 6,577 | 5,736 |

## Every item: thinking tokens

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 1,720 | 2,108 | 2,283 | 1,684 |
| `said-plain-link` | 649 | 535.6 | 531.2 | 425.8 |
| `said-sign-in-answer` | 842.4 | 676.4 | 795.2 | 508.6 |
| `said-upload-list` | 1,334 | 1,704 | 2,024 | 1,612 |

## Every item: steps

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 6.6 | 6.6 | 8.8 | 4 |
| `said-plain-link` | 5.6 | 6.2 | 4.8 | 3.4 |
| `said-sign-in-answer` | 4.2 | 5 | 5.6 | 3.6 |
| `said-upload-list` | 4.6 | 5.4 | 6.8 | 2.2 |

## Every item: commands that asked the internet

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 0 | 0 | 0 | 0 |
| `said-plain-link` | 0 | 0 | 0 | 0 |
| `said-sign-in-answer` | 0 | 0 | 0 | 0 |
| `said-upload-list` | 0 | 0 | 0 | 0 |

## Every item: reasoning calls

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 5.2 | 4.6 | 6 | 3.4 |
| `said-plain-link` | 4.2 | 3.8 | 3.8 | 3 |
| `said-sign-in-answer` | 3.6 | 3.2 | 4 | 2.8 |
| `said-upload-list` | 3.4 | 3.6 | 5.2 | 2.2 |

## Every item: tokens from the cache in percent

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 78.1401 | 80.5391 | 82.8522 | 72.1082 |
| `said-plain-link` | 78.2898 | 81.1488 | 76.0188 | 68.5766 |
| `said-sign-in-answer` | 69.1581 | 76.3787 | 78.2539 | 63.7021 |
| `said-upload-list` | 71.2845 | 77.1295 | 80.3301 | 48.6337 |

## Every item: tokens from the cache after the first request in percent

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 87.8456 | 87.858 | 87.9795 | 92.8669 |
| `said-plain-link` | 90.1033 | 91.0332 | 89.2627 | 95.1956 |
| `said-sign-in-answer` | 90.0484 | 91.3711 | 90.5627 | 92.2902 |
| `said-upload-list` | 86.8034 | 90.2339 | 89.3001 | 83.5943 |

## Every item: cache breaks

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 0 | 0 | 0 | 0 |
| `said-plain-link` | 0 | 0 | 0 | 0 |
| `said-sign-in-answer` | 0 | 0 | 0 | 0 |
| `said-upload-list` | 0 | 0 | 0 | 0 |

## Every item: right answer

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 0 of 5 | 0 of 5 | 3 of 5 | 1 of 5 |
| `said-plain-link` | 0 of 5 | 2 of 5 | 5 of 5 | 1 of 5 |
| `said-sign-in-answer` | 0 of 5 | 1 of 5 | 5 of 5 | 1 of 5 |
| `said-upload-list` | 0 of 5 | 4 of 5 | 3 of 5 | 5 of 5 |

## Every item: right without the rule about the promised version

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 0 of 5 | 0 of 5 | 3 of 5 | 1 of 5 |
| `said-plain-link` | 0 of 5 | 2 of 5 | 5 of 5 | 1 of 5 |
| `said-sign-in-answer` | 0 of 5 | 1 of 5 | 5 of 5 | 1 of 5 |
| `said-upload-list` | 0 of 5 | 4 of 5 | 3 of 5 | 5 of 5 |

## Every item: change passes the check

| Item | nothing | own-memory | ai-memory | old-session |
|---|---|---|---|---|
| `said-hidden-value` | 0 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `said-plain-link` | 0 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `said-sign-in-answer` | 0 of 5 | 1 of 5 | 5 of 5 | 1 of 5 |
| `said-upload-list` | 0 of 5 | 4 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
