# Working from a pasted log that our form made shorter: 24 logs that had not been used

**The idea.** Hand over the same log as it is, in our short form and in the form of logzip, and ask the same question.

**Question.** On 24 logs of 24 programs that nothing before had used, is work from the short form of Setsuzoku cheaper than from the log itself and than from logzip, and is the answer as often right?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 24 questions about one log each, in five wordings |
| **Runs** | 5 per job and side, 360 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | An answer is right when it names what the log holds and nothing false beside it. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twenty-four logs from twenty-four public server programs, one job in each, with one agent, one model and one effort. We made the logs ourselves: the official programs ran in containers without a network for a minute or two, and we let something go wrong on purpose. So they are shorter and tidier than the log of a real server, at most 30,000 bytes, and what went wrong was chosen by us, as were the questions. Each log was asked one question. In a long talk about one log the text is read again with every request, and that is not measured. The program is ours, so we tested our own tool. logzip ran in the mode that its manual marks, with its explanation for the model, and it leaves out colours, some spaces and the last digits of some times: in the log of etcd it cuts microseconds to milliseconds, and the question about that log asks for every digit. Two of the 120 requests can be understood in two ways: the first error, when two parts of a program fail, and the moment of a change that two lines name. The readers got our reading. Two texts for the readers were false, about the begin of a ban and about the cause of a refused push, and two fresh readers judged these two jobs again with the right ones. The agent could not reach the internet, and the plain log was gone before it started. 5 of 360 sessions found their whole text in the cache (plain 2, log 2, logzip 1). They are counted at the price of storing it. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| plain (the reference) | right answer: 118 of 120 (98.3%, interval 94.1% to 99.5%); answer names the fact: 114 of 120 (95.0%, interval 89.5% to 97.7%); nothing false beside the answer: 120 of 120 (100.0%, interval 96.9% to 100.0%) | 2.8653 | the reference | 123,722 | the reference | 112,205 | the reference | 25,738 | the reference | 86,616 | the reference | 11,316 | the reference | 24.8 | the reference | 23.4 | the reference | 1.379 | the reference | no data | no data | 0 | the reference | no data | no data | 72.5 | the reference | no data | no data | 86,323 | the reference | 52.4 | the reference | 24.8 | the reference | 0.8 | the reference | 0 | the reference | 681,864 | the reference | 23,533 | the reference | 13,555 | the reference | 7,173 | the reference |
| log | right answer: 118 of 120 (98.3%, interval 94.1% to 99.5%); answer names the fact: 112 of 120 (93.3%, interval 87.4% to 96.6%); nothing false beside the answer: 119 of 120 (99.2%, interval 95.4% to 99.9%) | 2.5555 | -10.7% (-12.9% to -8.7%) | 128,119 | +4.1% (-4.2% to +11.1%) | 116,875 | +4.7% (-4.7% to +12.8%) | 29,212 | +13.9% (+5.9% to +19.8%) | 87,838 | 0.0% (-11.4% to +12.0%) | 11,069 | -1.2% (-6.6% to +5.0%) | 24 | -2.7% (-5.4% to +0.1%) | 23.4 | +0.4% (-6.3% to +6.7%) | 0 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 70 | -1.4% (-7.9% to +7.0%) | no data | no data | 97,483 | +13.8% (+2.5% to +23.5%) | 0 | none in most jobs | 24 | -2.7% (-5.4% to +0.1%) | 0 | none in most jobs | 0 | none in most jobs | 605,222 | -10.9% (-13.3% to -8.6%) | 0 | none in most jobs | 13,468 | -2.5% (-12.9% to +8.8%) | 8,283 | +14.5% (-5.5% to +34.0%) |
| logzip | right answer: 114 of 120 (95.0%, interval 89.5% to 97.7%); answer names the fact: 108 of 120 (90.0%, interval 83.3% to 94.2%); nothing false beside the answer: 114 of 120 (95.0%, interval 89.5% to 97.7%) | 2.5699 | -9.8% (-12.1% to -7.4%) | 152,162 | +24.5% (+16.6% to +32.9%) | 140,741 | +27.2% (+18.3% to +36.9%) | 32,273 | +26.6% (+16.2% to +34.4%) | 108,629 | +27.1% (+15.8% to +40.1%) | 11,250 | +0.4% (-6.3% to +5.3%) | 24.2 | -2.0% (-5.2% to +0.1%) | 24.2 | +4.2% (-0.3% to +10.4%) | 0.4097 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 70 | -11.8% (-73.5% to +7.1%) | no data | no data | 115,550 | +35.1% (+24.2% to +47.3%) | 8.8 | none in most jobs | 24.2 | -2.0% (-5.2% to +0.1%) | 0.2 | none in most jobs | 0 | none in most jobs | 600,216 | -11.4% (-14.2% to -8.7%) | 5,798 | none in most jobs | 16,852 | +26.5% (+15.3% to +39.7%) | 10,632 | +51.4% (+30.9% to +74.7%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, plain. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### log vs plain

**Main question**, named before the recording.

**Thesis.** Work from our short form costs less than work from the log itself.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 118 of 120 (98.3%, interval 94.1% to 99.5%), against 118 of 120 (98.3%, interval 94.1% to 99.5%); difference 0.0 points, 95% interval -3.1 to +3.1: held on these jobs; no project has fewer right answers than before
- answer names the fact: 112 of 120 (93.3%, interval 87.4% to 96.6%), against 114 of 120 (95.0%, interval 89.5% to 97.7%); difference -1.7 points, 95% interval -6.8 to +3.0: not asked
- nothing false beside the answer: 119 of 120 (99.2%, interval 95.4% to 99.9%), against 120 of 120 (100.0%, interval 96.9% to 100.0%); difference -0.8 points, 95% interval -4.6 to +2.3: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -10.7%; 95% interval: -12.9% to -8.7%
- better in 24 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 24 items at least this unevenly with probability < 0.0001
- fresh input tokens: -10.9% (-13.3% to -8.6%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: +4.7% (-4.7% to +12.8%), not proven
- requests: -2.7% (-5.4% to +0.1%), not proven
- output tokens: -2.5% (-12.9% to +8.8%), not proven
- thinking tokens: +14.5% (-5.5% to +34.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 24 of 24 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -8.7%).

**What this test could have seen on cost in dollars:** a real change of -5.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### log vs logzip

**Second question.**

**Thesis.** Work from our short form costs less than work from the form of logzip.

**Verdict: saving not proven.**

**Quality first**

- right answer: 118 of 120 (98.3%, interval 94.1% to 99.5%), against 114 of 120 (95.0%, interval 89.5% to 97.7%); difference +3.3 points, 95% interval -3.6 to +10.2: held on these jobs; no project has fewer right answers than before
- answer names the fact: 112 of 120 (93.3%, interval 87.4% to 96.6%), against 108 of 120 (90.0%, interval 83.3% to 94.2%); difference +3.3 points, 95% interval -4.0 to +10.7: not asked
- nothing false beside the answer: 119 of 120 (99.2%, interval 95.4% to 99.9%), against 114 of 120 (95.0%, interval 89.5% to 97.7%); difference +4.2 points, 95% interval -0.2 to +9.8: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -0.9%; 95% interval: -3.3% to +2.2%
- better in 12 items, worse in 7, equal in 5 (a change of less than 1% counts as equal); a fair coin would split 19 items at least this unevenly with probability 0.3593
- time waiting for the model in ms: -17.6% (-26.5% to -11.3%), faster
- output tokens: -22.6% (-32.8% to -14.2%), fewer output tokens

**Evidence against it, or that weakens it**

- requests: -0.8% (-1.5% to +0.2%), not proven
- fresh input tokens: +0.6% (-1.9% to +4.0%), not proven
- thinking tokens: -23.2% (-38.4% to -10.6%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 24 of 24 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.4935 in 10,000 random draws, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.3593

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -6.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### logzip vs plain

**Second question.**

**Thesis.** Work from the form of logzip costs less than work from the log itself.

**Verdict: cheaper in most of the examples that changed (1 did not), but quality is not proven.**

**Quality first**

- right answer: 114 of 120 (95.0%, interval 89.5% to 97.7%), against 118 of 120 (98.3%, interval 94.1% to 99.5%); difference -3.3 points, 95% interval -10.2 to +3.6: not proven; the largest loss in one project: etcd-log, 4 of 5 right with plain and 0 of 5 with logzip
- answer names the fact: 108 of 120 (90.0%, interval 83.3% to 94.2%), against 114 of 120 (95.0%, interval 89.5% to 97.7%); difference -5.0 points, 95% interval -12.6 to +2.6: not asked
- nothing false beside the answer: 114 of 120 (95.0%, interval 89.5% to 97.7%), against 120 of 120 (100.0%, interval 96.9% to 100.0%); difference -5.0 points, 95% interval -10.5 to -0.5: not asked

**Evidence for the thesis**

- cost in dollars: typically -9.8%; 95% interval: -12.1% to -7.4%
- better in 23 items, worse in 0, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 23 items at least this unevenly with probability < 0.0001
- fresh input tokens: -11.4% (-14.2% to -8.7%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- time waiting for the model in ms: +27.2% (+18.3% to +36.9%), slower
- requests: -2.0% (-5.2% to +0.1%), not proven
- output tokens: +26.5% (+15.3% to +39.7%), more output tokens
- thinking tokens: +51.4% (+30.9% to +74.7%), more thinking tokens

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 24 of 24 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- ask all 2 second questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -7.4%).

**What this test could have seen on cost in dollars:** a real change of -7.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| log vs plain | right answer | 118 of 120 (98.3%, interval 94.1% to 99.5%) | 118 of 120 (98.3%, interval 94.1% to 99.5%) | 0.0 points, 95% interval -3.1 to +3.1 | 0 / 0 / 24 | 1.0000 | **held on these jobs** |
| log vs plain | answer names the fact | 114 of 120 (95.0%, interval 89.5% to 97.7%) | 112 of 120 (93.3%, interval 87.4% to 96.6%) | -1.7 points, 95% interval -6.8 to +3.0 | 1 / 3 / 20 | 0.6875 | **not asked** |
| log vs plain | nothing false beside the answer | 120 of 120 (100.0%, interval 96.9% to 100.0%) | 119 of 120 (99.2%, interval 95.4% to 99.9%) | -0.8 points, 95% interval -4.6 to +2.3 | 0 / 1 / 23 | 1.0000 | **not asked** |
| log vs logzip | right answer | 114 of 120 (95.0%, interval 89.5% to 97.7%) | 118 of 120 (98.3%, interval 94.1% to 99.5%) | +3.3 points, 95% interval -3.6 to +10.2 | 1 / 0 / 23 | 0.1250 | **held on these jobs** |
| log vs logzip | answer names the fact | 108 of 120 (90.0%, interval 83.3% to 94.2%) | 112 of 120 (93.3%, interval 87.4% to 96.6%) | +3.3 points, 95% interval -4.0 to +10.7 | 2 / 1 / 21 | 0.2891 | **not asked** |
| log vs logzip | nothing false beside the answer | 114 of 120 (95.0%, interval 89.5% to 97.7%) | 119 of 120 (99.2%, interval 95.4% to 99.9%) | +4.2 points, 95% interval -0.2 to +9.8 | 4 / 0 / 20 | 0.1250 | **not asked** |
| logzip vs plain | right answer | 118 of 120 (98.3%, interval 94.1% to 99.5%) | 114 of 120 (95.0%, interval 89.5% to 97.7%) | -3.3 points, 95% interval -10.2 to +3.6 | 0 / 1 / 23 | 0.1250 | **not proven** |
| logzip vs plain | answer names the fact | 114 of 120 (95.0%, interval 89.5% to 97.7%) | 108 of 120 (90.0%, interval 83.3% to 94.2%) | -5.0 points, 95% interval -12.6 to +2.6 | 1 / 4 / 19 | 0.0703 | **not asked** |
| logzip vs plain | nothing false beside the answer | 120 of 120 (100.0%, interval 96.9% to 100.0%) | 114 of 120 (95.0%, interval 89.5% to 97.7%) | -5.0 points, 95% interval -10.5 to -0.5 | 0 / 5 / 19 | 0.0312 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| log vs plain | cost in dollars | 2.8653 | 2.5555 | -10.8% | -10.1% | -10.7% | -12.9% to -8.7% | 24 / 0 / 0 | < 0.0001 | 0 | cheaper |
| log vs plain | total time in ms | 123,722 | 128,119 | +3.6% | +5.8% | +4.1% | -4.2% to +11.1% | 8 / 16 / 0 | 0.1516 | 0 | not asked |
| log vs plain | time waiting for the model in ms | 112,205 | 116,875 | +4.2% | +6.6% | +4.7% | -4.7% to +12.8% | 8 / 16 / 0 | 0.1516 | 0 | not proven |
| log vs plain | time waiting for the first token in ms | 25,738 | 29,212 | +13.5% | +17.2% | +13.9% | +5.9% to +19.8% | 3 / 21 / 0 | 0.0003 | 0 | not asked |
| log vs plain | time of the model at work in ms | 86,616 | 87,838 | +1.4% | -1.8% | 0.0% | -11.4% to +12.0% | 12 / 11 / 1 | 1.0000 | 0 | not asked |
| log vs plain | rest of the time in ms | 11,316 | 11,069 | -2.2% | -0.8% | -1.2% | -6.6% to +5.0% | 11 / 8 / 5 | 0.6476 | 0 | not asked |
| log vs plain | requests | 24.8 | 24 | -3.2% | 0.0% | -2.7% | -5.4% to +0.1% | 2 / 0 / 22 | 0.5000 | 0 | not proven |
| log vs plain | reasoning calls | 23.4 | 23.4 | 0.0% | 0.0% | +0.4% | -6.3% to +6.7% | 4 / 5 / 15 | 1.0000 | 0 | not asked |
| log vs plain | tokens from the cache in percent | 1.379 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) |
| log vs plain | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 24 | no data |
| log vs plain | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) |
| log vs plain | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 24 | no data |
| log vs plain | facts kept in the answer in percent | 72.5 | 70 | -3.4% | 0.0% | -1.4% | -7.9% to +7.0% | 1 / 3 / 20 | 0.6250 | 0 | not asked |
| log vs plain | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 24 | no data |
| log vs plain | time to the first answer in ms | 86,323 | 97,483 | +12.9% | +13.8% | +13.8% | +2.5% to +23.5% | 5 / 18 / 1 | 0.0106 | 0 | not asked |
| log vs plain | time in tools in ms | 52.4 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) |
| log vs plain | steps | 24.8 | 24 | -3.2% | 0.0% | -2.7% | -5.4% to +0.1% | 2 / 0 / 22 | 0.5000 | 0 | not asked |
| log vs plain | tool calls | 0.8 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) |
| log vs plain | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) |
| log vs plain | fresh input tokens | 681,864 | 605,222 | -11.2% | -10.8% | -10.9% | -13.3% to -8.6% | 23 / 0 / 1 | < 0.0001 | 0 | fewer fresh input tokens |
| log vs plain | cached input tokens | 23,533 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) |
| log vs plain | output tokens | 13,555 | 13,468 | -0.6% | -4.6% | -2.5% | -12.9% to +8.8% | 13 / 11 / 0 | 0.8388 | 0 | not proven |
| log vs plain | thinking tokens | 7,173 | 8,283 | +15.5% | +11.8% | +14.5% | -5.5% to +34.0% | 6 / 17 / 1 | 0.0347 | 0 | not proven |
| log vs logzip | cost in dollars | 2.5699 | 2.5555 | -0.6% | -1.0% | -0.9% | -3.3% to +2.2% | 12 / 7 / 5 | 0.3593 | 0 | not proven |
| log vs logzip | total time in ms | 152,162 | 128,119 | -15.8% | -15.3% | -16.2% | -24.6% to -10.6% | 20 / 3 / 1 | 0.0005 | 0 | not asked |
| log vs logzip | time waiting for the model in ms | 140,741 | 116,875 | -17.0% | -16.8% | -17.6% | -26.5% to -11.3% | 19 / 4 / 1 | 0.0026 | 0 | faster |
| log vs logzip | time waiting for the first token in ms | 32,273 | 29,212 | -9.5% | -8.2% | -10.0% | -17.1% to -4.1% | 16 / 4 / 4 | 0.0118 | 0 | not asked |
| log vs logzip | time of the model at work in ms | 108,629 | 87,838 | -19.1% | -20.3% | -21.0% | -31.4% to -12.4% | 19 / 4 / 1 | 0.0026 | 0 | not asked |
| log vs logzip | rest of the time in ms | 11,250 | 11,069 | -1.6% | -3.3% | -1.6% | -5.8% to +4.4% | 16 / 8 / 0 | 0.1516 | 0 | not asked |
| log vs logzip | requests | 24.2 | 24 | -0.8% | 0.0% | -0.8% | -1.5% to +0.2% | 1 / 0 / 23 | 1.0000 | 0 | not proven |
| log vs logzip | reasoning calls | 24.2 | 23.4 | -3.3% | 0.0% | -3.7% | -12.2% to -0.4% | 3 / 0 / 21 | 0.2500 | 0 | not asked |
| log vs logzip | tokens from the cache in percent | 0.4097 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) |
| log vs logzip | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 24 | no data |
| log vs logzip | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) |
| log vs logzip | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 24 | no data |
| log vs logzip | facts kept in the answer in percent | 70 | 70 | 0.0% | 0.0% | +11.5% | -7.8% to +129.4% | 3 / 4 / 17 | 1.0000 | 0 | not asked |
| log vs logzip | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 24 | no data |
| log vs logzip | time to the first answer in ms | 115,550 | 97,483 | -15.6% | -12.8% | -15.5% | -26.5% to -8.0% | 18 / 5 / 1 | 0.0106 | 0 | not asked |
| log vs logzip | time in tools in ms | 8.8 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) |
| log vs logzip | steps | 24.2 | 24 | -0.8% | 0.0% | -0.8% | -1.5% to +0.2% | 1 / 0 / 23 | 1.0000 | 0 | not asked |
| log vs logzip | tool calls | 0.2 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) |
| log vs logzip | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) |
| log vs logzip | fresh input tokens | 600,216 | 605,222 | +0.8% | -0.3% | +0.6% | -1.9% to +4.0% | 9 / 11 / 4 | 0.8238 | 0 | not proven |
| log vs logzip | cached input tokens | 5,798 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) |
| log vs logzip | output tokens | 16,852 | 13,468 | -20.1% | -19.0% | -22.6% | -32.8% to -14.2% | 20 / 4 / 0 | 0.0015 | 0 | fewer output tokens |
| log vs logzip | thinking tokens | 10,632 | 8,283 | -22.1% | -22.3% | -23.2% | -38.4% to -10.6% | 18 / 6 / 0 | 0.0227 | 0 | not proven |
| logzip vs plain | cost in dollars | 2.8653 | 2.5699 | -10.3% | -10.3% | -9.8% | -12.1% to -7.4% | 23 / 0 / 1 | < 0.0001 | 0 | cheaper |
| logzip vs plain | total time in ms | 123,722 | 152,162 | +23.0% | +24.6% | +24.5% | +16.6% to +32.9% | 2 / 22 / 0 | < 0.0001 | 0 | not asked |
| logzip vs plain | time waiting for the model in ms | 112,205 | 140,741 | +25.4% | +27.8% | +27.2% | +18.3% to +36.9% | 2 / 22 / 0 | < 0.0001 | 0 | slower |
| logzip vs plain | time waiting for the first token in ms | 25,738 | 32,273 | +25.4% | +28.3% | +26.6% | +16.2% to +34.4% | 1 / 23 / 0 | < 0.0001 | 0 | not asked |
| logzip vs plain | time of the model at work in ms | 86,616 | 108,629 | +25.4% | +23.3% | +27.1% | +15.8% to +40.1% | 3 / 19 / 2 | 0.0009 | 0 | not asked |
| logzip vs plain | rest of the time in ms | 11,316 | 11,250 | -0.6% | +3.0% | +0.4% | -6.3% to +5.3% | 8 / 14 / 2 | 0.2863 | 0 | not asked |
| logzip vs plain | requests | 24.8 | 24.2 | -2.4% | 0.0% | -2.0% | -5.2% to +0.1% | 2 / 0 / 22 | 0.5000 | 0 | not proven |
| logzip vs plain | reasoning calls | 23.4 | 24.2 | +3.4% | 0.0% | +4.2% | -0.3% to +10.4% | 2 / 6 / 16 | 0.2891 | 0 | not asked |
| logzip vs plain | tokens from the cache in percent | 1.379 | 0.4097 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) |
| logzip vs plain | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 24 | no data |
| logzip vs plain | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) |
| logzip vs plain | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 24 | no data |
| logzip vs plain | facts kept in the answer in percent | 72.5 | 70 | -3.4% | 0.0% | -11.8% | -73.5% to +7.1% | 2 / 3 / 19 | 1.0000 | 0 | not asked |
| logzip vs plain | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 24 | no data |
| logzip vs plain | time to the first answer in ms | 86,323 | 115,550 | +33.9% | +34.7% | +35.1% | +24.2% to +47.3% | 1 / 23 / 0 | < 0.0001 | 0 | not asked |
| logzip vs plain | time in tools in ms | 52.4 | 8.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) |
| logzip vs plain | steps | 24.8 | 24.2 | -2.4% | 0.0% | -2.0% | -5.2% to +0.1% | 2 / 0 / 22 | 0.5000 | 0 | not asked |
| logzip vs plain | tool calls | 0.8 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) |
| logzip vs plain | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) |
| logzip vs plain | fresh input tokens | 681,864 | 600,216 | -12.0% | -11.3% | -11.4% | -14.2% to -8.7% | 22 / 0 / 2 | < 0.0001 | 0 | fewer fresh input tokens |
| logzip vs plain | cached input tokens | 23,533 | 5,798 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) |
| logzip vs plain | output tokens | 13,555 | 16,852 | +24.3% | +25.2% | +26.5% | +15.3% to +39.7% | 2 / 20 / 2 | 0.0001 | 0 | more output tokens |
| logzip vs plain | thinking tokens | 7,173 | 10,632 | +48.2% | +49.4% | +51.4% | +30.9% to +74.7% | 2 / 22 / 0 | < 0.0001 | 0 | more thinking tokens |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: log vs plain

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| pasted-log | cost in dollars | 24 | 24 | 2.8653 | 2.5555 | -10.8% | -10.7% | -12.9% to -8.7% | cheaper | not measured |
| pasted-log | total time in ms | 24 | 24 | 123,722 | 128,119 | +3.6% | +4.1% | -4.2% to +11.1% | not asked | not measured |
| pasted-log | time waiting for the model in ms | 24 | 24 | 112,205 | 116,875 | +4.2% | +4.7% | -4.7% to +12.8% | not proven | not measured |
| pasted-log | time waiting for the first token in ms | 24 | 24 | 25,738 | 29,212 | +13.5% | +13.9% | +5.9% to +19.8% | not asked | not measured |
| pasted-log | time of the model at work in ms | 24 | 24 | 86,616 | 87,838 | +1.4% | 0.0% | -11.4% to +12.0% | not asked | not measured |
| pasted-log | rest of the time in ms | 24 | 24 | 11,316 | 11,069 | -2.2% | -1.2% | -6.6% to +5.0% | not asked | not measured |
| pasted-log | requests | 24 | 24 | 24.8 | 24 | -3.2% | -2.7% | -5.4% to +0.1% | not proven | not measured |
| pasted-log | reasoning calls | 24 | 24 | 23.4 | 23.4 | 0.0% | +0.4% | -6.3% to +6.7% | not asked | not measured |
| pasted-log | tokens from the cache in percent | 24 | 24 | 1.379 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) | not measured |
| pasted-log | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| pasted-log | cache breaks | 24 | 24 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) | not measured |
| pasted-log | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| pasted-log | facts kept in the answer in percent | 24 | 24 | 72.5 | 70 | -3.4% | -1.4% | -7.9% to +7.0% | not asked | not measured |
| pasted-log | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| pasted-log | time to the first answer in ms | 24 | 24 | 86,323 | 97,483 | +12.9% | +13.8% | +2.5% to +23.5% | not asked | not measured |
| pasted-log | time in tools in ms | 24 | 24 | 52.4 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) | not measured |
| pasted-log | steps | 24 | 24 | 24.8 | 24 | -3.2% | -2.7% | -5.4% to +0.1% | not asked | not measured |
| pasted-log | tool calls | 24 | 24 | 0.8 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) | not measured |
| pasted-log | commands that asked the internet | 24 | 24 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) | not measured |
| pasted-log | fresh input tokens | 24 | 24 | 681,864 | 605,222 | -11.2% | -10.9% | -13.3% to -8.6% | fewer fresh input tokens | not measured |
| pasted-log | cached input tokens | 24 | 24 | 23,533 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) | not measured |
| pasted-log | output tokens | 24 | 24 | 13,555 | 13,468 | -0.6% | -2.5% | -12.9% to +8.8% | not proven | not measured |
| pasted-log | thinking tokens | 24 | 24 | 7,173 | 8,283 | +15.5% | +14.5% | -5.5% to +34.0% | not proven | not measured |

## By group: log vs logzip

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| pasted-log | cost in dollars | 24 | 24 | 2.5699 | 2.5555 | -0.6% | -0.9% | -3.3% to +2.2% | not proven | not measured |
| pasted-log | total time in ms | 24 | 24 | 152,162 | 128,119 | -15.8% | -16.2% | -24.6% to -10.6% | not asked | not measured |
| pasted-log | time waiting for the model in ms | 24 | 24 | 140,741 | 116,875 | -17.0% | -17.6% | -26.5% to -11.3% | faster | not measured |
| pasted-log | time waiting for the first token in ms | 24 | 24 | 32,273 | 29,212 | -9.5% | -10.0% | -17.1% to -4.1% | not asked | not measured |
| pasted-log | time of the model at work in ms | 24 | 24 | 108,629 | 87,838 | -19.1% | -21.0% | -31.4% to -12.4% | not asked | not measured |
| pasted-log | rest of the time in ms | 24 | 24 | 11,250 | 11,069 | -1.6% | -1.6% | -5.8% to +4.4% | not asked | not measured |
| pasted-log | requests | 24 | 24 | 24.2 | 24 | -0.8% | -0.8% | -1.5% to +0.2% | not proven | not measured |
| pasted-log | reasoning calls | 24 | 24 | 24.2 | 23.4 | -3.3% | -3.7% | -12.2% to -0.4% | not asked | not measured |
| pasted-log | tokens from the cache in percent | 24 | 24 | 0.4097 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) | not measured |
| pasted-log | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| pasted-log | cache breaks | 24 | 24 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) | not measured |
| pasted-log | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| pasted-log | facts kept in the answer in percent | 24 | 24 | 70 | 70 | 0.0% | +11.5% | -7.8% to +129.4% | not asked | not measured |
| pasted-log | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| pasted-log | time to the first answer in ms | 24 | 24 | 115,550 | 97,483 | -15.6% | -15.5% | -26.5% to -8.0% | not asked | not measured |
| pasted-log | time in tools in ms | 24 | 24 | 8.8 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) | not measured |
| pasted-log | steps | 24 | 24 | 24.2 | 24 | -0.8% | -0.8% | -1.5% to +0.2% | not asked | not measured |
| pasted-log | tool calls | 24 | 24 | 0.2 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) | not measured |
| pasted-log | commands that asked the internet | 24 | 24 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) | not measured |
| pasted-log | fresh input tokens | 24 | 24 | 600,216 | 605,222 | +0.8% | +0.6% | -1.9% to +4.0% | not proven | not measured |
| pasted-log | cached input tokens | 24 | 24 | 5,798 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 24 jobs have any) | not measured |
| pasted-log | output tokens | 24 | 24 | 16,852 | 13,468 | -20.1% | -22.6% | -32.8% to -14.2% | fewer output tokens | not measured |
| pasted-log | thinking tokens | 24 | 24 | 10,632 | 8,283 | -22.1% | -23.2% | -38.4% to -10.6% | fewer thinking tokens | not measured |

## By group: logzip vs plain

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| pasted-log | cost in dollars | 24 | 24 | 2.8653 | 2.5699 | -10.3% | -9.8% | -12.1% to -7.4% | cheaper | not measured |
| pasted-log | total time in ms | 24 | 24 | 123,722 | 152,162 | +23.0% | +24.5% | +16.6% to +32.9% | not asked | not measured |
| pasted-log | time waiting for the model in ms | 24 | 24 | 112,205 | 140,741 | +25.4% | +27.2% | +18.3% to +36.9% | slower | not measured |
| pasted-log | time waiting for the first token in ms | 24 | 24 | 25,738 | 32,273 | +25.4% | +26.6% | +16.2% to +34.4% | not asked | not measured |
| pasted-log | time of the model at work in ms | 24 | 24 | 86,616 | 108,629 | +25.4% | +27.1% | +15.8% to +40.1% | not asked | not measured |
| pasted-log | rest of the time in ms | 24 | 24 | 11,316 | 11,250 | -0.6% | +0.4% | -6.3% to +5.3% | not asked | not measured |
| pasted-log | requests | 24 | 24 | 24.8 | 24.2 | -2.4% | -2.0% | -5.2% to +0.1% | not proven | not measured |
| pasted-log | reasoning calls | 24 | 24 | 23.4 | 24.2 | +3.4% | +4.2% | -0.3% to +10.4% | not asked | not measured |
| pasted-log | tokens from the cache in percent | 24 | 24 | 1.379 | 0.4097 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) | not measured |
| pasted-log | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| pasted-log | cache breaks | 24 | 24 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) | not measured |
| pasted-log | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| pasted-log | facts kept in the answer in percent | 24 | 24 | 72.5 | 70 | -3.4% | -11.8% | -73.5% to +7.1% | not asked | not measured |
| pasted-log | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| pasted-log | time to the first answer in ms | 24 | 24 | 86,323 | 115,550 | +33.9% | +35.1% | +24.2% to +47.3% | not asked | not measured |
| pasted-log | time in tools in ms | 24 | 24 | 52.4 | 8.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) | not measured |
| pasted-log | steps | 24 | 24 | 24.8 | 24.2 | -2.4% | -2.0% | -5.2% to +0.1% | not asked | not measured |
| pasted-log | tool calls | 24 | 24 | 0.8 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) | not measured |
| pasted-log | commands that asked the internet | 24 | 24 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) | not measured |
| pasted-log | fresh input tokens | 24 | 24 | 681,864 | 600,216 | -12.0% | -11.4% | -14.2% to -8.7% | fewer fresh input tokens | not measured |
| pasted-log | cached input tokens | 24 | 24 | 23,533 | 5,798 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 24 jobs have any) | not measured |
| pasted-log | output tokens | 24 | 24 | 13,555 | 16,852 | +24.3% | +26.5% | +15.3% to +39.7% | more output tokens | not measured |
| pasted-log | thinking tokens | 24 | 24 | 7,173 | 10,632 | +48.2% | +51.4% | +30.9% to +74.7% | more thinking tokens | not measured |

## Every item: cost in dollars

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 0.0898404 | 0.0849844 | 0.0895984 |
| `log-alertmanager` | 0.112094 | 0.0970816 | 0.0981616 |
| `log-authelia` | 0.111828 | 0.103136 | 0.0950444 |
| `log-caddy` | 0.144045 | 0.131577 | 0.118262 |
| `log-cassandra` | 0.134276 | 0.123056 | 0.1198 |
| `log-couchdb` | 0.112048 | 0.10191 | 0.101576 |
| `log-envoy` | 0.144345 | 0.13035 | 0.1304 |
| `log-etcd` | 0.132544 | 0.114952 | 0.126896 |
| `log-flink` | 0.131283 | 0.108355 | 0.117263 |
| `log-fluentbit` | 0.138098 | 0.109952 | 0.119083 |
| `log-gitea` | 0.0961228 | 0.0897468 | 0.092644 |
| `log-gotify` | 0.084018 | 0.08074 | 0.0818156 |
| `log-influxdb` | 0.132077 | 0.105371 | 0.11494 |
| `log-kafka` | 0.132038 | 0.116288 | 0.112272 |
| `log-nats` | 0.113855 | 0.0989628 | 0.0987724 |
| `log-postgres` | 0.12983 | 0.116196 | 0.117592 |
| `log-prometheus` | 0.0949948 | 0.0835268 | 0.0921788 |
| `log-rabbitmq` | 0.133955 | 0.119153 | 0.116162 |
| `log-registry` | 0.15254 | 0.14922 | 0.144451 |
| `log-rqlite` | 0.0803568 | 0.0784768 | 0.0791408 |
| `log-telegraf` | 0.08866 | 0.079944 | 0.0854716 |
| `log-traefik` | 0.142593 | 0.130231 | 0.111822 |
| `log-valkey` | 0.118286 | 0.106102 | 0.106502 |
| `log-victoriametrics` | 0.115528 | 0.096156 | 0.100016 |

## Every item: total time in ms

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 7,902 | 6,055 | 8,164 |
| `log-alertmanager` | 4,470 | 4,822 | 6,684 |
| `log-authelia` | 5,817 | 6,093 | 7,044 |
| `log-caddy` | 6,781 | 8,627 | 10,179 |
| `log-cassandra` | 3,105 | 3,362 | 3,764 |
| `log-couchdb` | 4,409 | 4,186 | 4,946 |
| `log-envoy` | 10,339 | 11,174 | 11,122 |
| `log-etcd` | 3,374 | 3,297 | 4,197 |
| `log-flink` | 3,926 | 4,739 | 4,398 |
| `log-fluentbit` | 6,863 | 7,788 | 9,466 |
| `log-gitea` | 5,428 | 5,600 | 5,326 |
| `log-gotify` | 3,243 | 3,669 | 4,045 |
| `log-influxdb` | 4,818 | 4,881 | 7,171 |
| `log-kafka` | 2,981 | 3,788 | 4,510 |
| `log-nats` | 3,218 | 2,993 | 4,282 |
| `log-postgres` | 4,768 | 4,906 | 6,363 |
| `log-prometheus` | 4,300 | 2,700 | 6,572 |
| `log-rabbitmq` | 3,001 | 3,901 | 3,947 |
| `log-registry` | 14,543 | 13,266 | 15,100 |
| `log-rqlite` | 4,502 | 4,051 | 4,214 |
| `log-telegraf` | 3,409 | 4,755 | 5,244 |
| `log-traefik` | 5,070 | 5,934 | 7,239 |
| `log-valkey` | 3,414 | 3,649 | 3,587 |
| `log-victoriametrics` | 4,040 | 3,885 | 4,595 |

## Every item: time waiting for the model in ms

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 7,468 | 5,538 | 7,759 |
| `log-alertmanager` | 4,001 | 4,392 | 6,223 |
| `log-authelia` | 5,280 | 5,658 | 6,508 |
| `log-caddy` | 6,114 | 8,154 | 9,726 |
| `log-cassandra` | 2,656 | 2,818 | 3,206 |
| `log-couchdb` | 3,935 | 3,727 | 4,522 |
| `log-envoy` | 9,376 | 10,434 | 10,329 |
| `log-etcd` | 2,890 | 2,804 | 3,696 |
| `log-flink` | 3,507 | 4,324 | 3,969 |
| `log-fluentbit` | 6,424 | 7,356 | 8,979 |
| `log-gitea` | 4,979 | 5,154 | 4,849 |
| `log-gotify` | 2,824 | 3,241 | 3,607 |
| `log-influxdb` | 4,380 | 4,451 | 6,716 |
| `log-kafka` | 2,558 | 3,367 | 4,076 |
| `log-nats` | 2,786 | 2,549 | 3,857 |
| `log-postgres` | 4,339 | 4,479 | 5,858 |
| `log-prometheus` | 3,877 | 2,280 | 6,159 |
| `log-rabbitmq` | 2,579 | 3,480 | 3,481 |
| `log-registry` | 14,107 | 12,773 | 14,616 |
| `log-rqlite` | 4,073 | 3,610 | 3,783 |
| `log-telegraf` | 2,956 | 4,321 | 4,789 |
| `log-traefik` | 4,535 | 5,437 | 6,804 |
| `log-valkey` | 2,932 | 3,237 | 3,089 |
| `log-victoriametrics` | 3,627 | 3,290 | 4,142 |

## Every item: time waiting for the first token in ms

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 960.2 | 1,039 | 1,252 |
| `log-alertmanager` | 1,069 | 1,309 | 1,314 |
| `log-authelia` | 1,755 | 1,314 | 1,229 |
| `log-caddy` | 1,073 | 1,111 | 1,265 |
| `log-cassandra` | 1,094 | 1,380 | 1,381 |
| `log-couchdb` | 1,072 | 1,402 | 1,300 |
| `log-envoy` | 1,524 | 1,379 | 1,783 |
| `log-etcd` | 1,033 | 1,311 | 1,504 |
| `log-flink` | 948.6 | 1,130 | 1,304 |
| `log-fluentbit` | 1,308 | 1,361 | 1,366 |
| `log-gitea` | 1,055 | 1,359 | 1,363 |
| `log-gotify` | 954.8 | 1,189 | 1,227 |
| `log-influxdb` | 943.4 | 1,269 | 1,386 |
| `log-kafka` | 1,050 | 1,263 | 1,398 |
| `log-nats` | 1,103 | 1,409 | 1,428 |
| `log-postgres` | 1,003 | 1,157 | 1,223 |
| `log-prometheus` | 786.8 | 761 | 1,259 |
| `log-rabbitmq` | 845 | 943 | 1,408 |
| `log-registry` | 887.4 | 943.2 | 1,439 |
| `log-rqlite` | 903.6 | 1,195 | 1,015 |
| `log-telegraf` | 1,028 | 1,123 | 1,318 |
| `log-traefik` | 1,091 | 1,232 | 1,338 |
| `log-valkey` | 1,220 | 1,581 | 1,426 |
| `log-victoriametrics` | 1,030 | 1,049 | 1,348 |

## Every item: time of the model at work in ms

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 6,513 | 4,504 | 6,511 |
| `log-alertmanager` | 2,938 | 3,087 | 4,914 |
| `log-authelia` | 3,524 | 4,350 | 5,285 |
| `log-caddy` | 5,049 | 7,043 | 8,467 |
| `log-cassandra` | 1,577 | 1,452 | 1,836 |
| `log-couchdb` | 2,866 | 2,331 | 3,225 |
| `log-envoy` | 7,853 | 9,065 | 8,562 |
| `log-etcd` | 1,864 | 1,502 | 2,200 |
| `log-flink` | 2,565 | 3,200 | 2,671 |
| `log-fluentbit` | 5,124 | 6,001 | 7,617 |
| `log-gitea` | 3,929 | 3,802 | 3,492 |
| `log-gotify` | 1,875 | 2,058 | 2,386 |
| `log-influxdb` | 3,446 | 3,189 | 5,336 |
| `log-kafka` | 1,514 | 2,110 | 2,685 |
| `log-nats` | 1,690 | 1,145 | 2,436 |
| `log-postgres` | 3,342 | 3,330 | 4,641 |
| `log-prometheus` | 3,098 | 1,525 | 4,906 |
| `log-rabbitmq` | 1,742 | 2,542 | 2,081 |
| `log-registry` | 13,227 | 11,848 | 13,182 |
| `log-rqlite` | 3,175 | 2,419 | 2,772 |
| `log-telegraf` | 1,933 | 3,205 | 3,475 |
| `log-traefik` | 3,452 | 4,211 | 5,475 |
| `log-valkey` | 1,719 | 1,660 | 1,667 |
| `log-victoriametrics` | 2,604 | 2,258 | 2,810 |

## Every item: rest of the time in ms

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 429 | 512.2 | 401.2 |
| `log-alertmanager` | 463.6 | 425.2 | 456 |
| `log-authelia` | 508.6 | 427.8 | 530.6 |
| `log-caddy` | 659 | 473.4 | 447.2 |
| `log-cassandra` | 434.4 | 529.8 | 547.4 |
| `log-couchdb` | 470.8 | 453.4 | 421 |
| `log-envoy` | 939.4 | 730 | 769.4 |
| `log-etcd` | 477 | 483.6 | 492 |
| `log-flink` | 412.2 | 408.8 | 423.6 |
| `log-fluentbit` | 431.8 | 425.2 | 483 |
| `log-gitea` | 444 | 438.8 | 471.4 |
| `log-gotify` | 413 | 422 | 432.6 |
| `log-influxdb` | 429.4 | 422.4 | 449.4 |
| `log-kafka` | 417.2 | 413.8 | 428 |
| `log-nats` | 425 | 438.8 | 418.4 |
| `log-postgres` | 422.6 | 419.2 | 499.4 |
| `log-prometheus` | 416 | 414.4 | 406.8 |
| `log-rabbitmq` | 413.8 | 415.4 | 458 |
| `log-registry` | 429 | 474 | 479.4 |
| `log-rqlite` | 423.6 | 437 | 426.8 |
| `log-telegraf` | 448.2 | 426.8 | 451 |
| `log-traefik` | 527.2 | 490.4 | 426.2 |
| `log-valkey` | 474.8 | 408.6 | 494.2 |
| `log-victoriametrics` | 406.4 | 577.8 | 437.4 |

## Every item: requests

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 1 | 1 | 1 |
| `log-alertmanager` | 1 | 1 | 1 |
| `log-authelia` | 1.4 | 1 | 1 |
| `log-caddy` | 1 | 1 | 1 |
| `log-cassandra` | 1 | 1 | 1 |
| `log-couchdb` | 1 | 1 | 1 |
| `log-envoy` | 1.4 | 1 | 1.2 |
| `log-etcd` | 1 | 1 | 1 |
| `log-flink` | 1 | 1 | 1 |
| `log-fluentbit` | 1 | 1 | 1 |
| `log-gitea` | 1 | 1 | 1 |
| `log-gotify` | 1 | 1 | 1 |
| `log-influxdb` | 1 | 1 | 1 |
| `log-kafka` | 1 | 1 | 1 |
| `log-nats` | 1 | 1 | 1 |
| `log-postgres` | 1 | 1 | 1 |
| `log-prometheus` | 1 | 1 | 1 |
| `log-rabbitmq` | 1 | 1 | 1 |
| `log-registry` | 1 | 1 | 1 |
| `log-rqlite` | 1 | 1 | 1 |
| `log-telegraf` | 1 | 1 | 1 |
| `log-traefik` | 1 | 1 | 1 |
| `log-valkey` | 1 | 1 | 1 |
| `log-victoriametrics` | 1 | 1 | 1 |

## Every item: reasoning calls

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 1 | 0.8 | 1 |
| `log-alertmanager` | 1 | 1 | 1 |
| `log-authelia` | 1.2 | 1 | 1 |
| `log-caddy` | 1 | 1 | 1 |
| `log-cassandra` | 1 | 1 | 1 |
| `log-couchdb` | 1 | 1 | 1 |
| `log-envoy` | 1.4 | 1 | 1.2 |
| `log-etcd` | 0.8 | 1 | 1 |
| `log-flink` | 1 | 1 | 1 |
| `log-fluentbit` | 1 | 1 | 1 |
| `log-gitea` | 1 | 1 | 1 |
| `log-gotify` | 1 | 1 | 1 |
| `log-influxdb` | 1 | 1 | 1 |
| `log-kafka` | 0.8 | 1 | 1 |
| `log-nats` | 0.8 | 1 | 1 |
| `log-postgres` | 1 | 1 | 1 |
| `log-prometheus` | 0.8 | 0.6 | 1 |
| `log-rabbitmq` | 1 | 1 | 1 |
| `log-registry` | 1 | 1 | 1 |
| `log-rqlite` | 1 | 1 | 1 |
| `log-telegraf` | 0.8 | 1 | 1 |
| `log-traefik` | 1 | 1 | 1 |
| `log-valkey` | 1 | 1 | 1 |
| `log-victoriametrics` | 0.8 | 1 | 1 |

## Every item: tokens from the cache in percent

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 0 | 0 | 0 |
| `log-alertmanager` | 0 | 0 | 0 |
| `log-authelia` | 19.8441 | 0 | 0 |
| `log-caddy` | 0 | 0 | 0 |
| `log-cassandra` | 0 | 0 | 0 |
| `log-couchdb` | 0 | 0 | 0 |
| `log-envoy` | 13.2487 | 0 | 9.83329 |
| `log-etcd` | 0 | 0 | 0 |
| `log-flink` | 0 | 0 | 0 |
| `log-fluentbit` | 0 | 0 | 0 |
| `log-gitea` | 0 | 0 | 0 |
| `log-gotify` | 0 | 0 | 0 |
| `log-influxdb` | 0 | 0 | 0 |
| `log-kafka` | 0 | 0 | 0 |
| `log-nats` | 0 | 0 | 0 |
| `log-postgres` | 0 | 0 | 0 |
| `log-prometheus` | 0 | 0 | 0 |
| `log-rabbitmq` | 0 | 0 | 0 |
| `log-registry` | 0 | 0 | 0 |
| `log-rqlite` | 0 | 0 | 0 |
| `log-telegraf` | 0 | 0 | 0 |
| `log-traefik` | 0 | 0 | 0 |
| `log-valkey` | 0 | 0 | 0 |
| `log-victoriametrics` | 0 | 0 | 0 |

## Every item: tokens from the cache after the first request in percent

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | no data | no data | no data |
| `log-alertmanager` | no data | no data | no data |
| `log-authelia` | no data | no data | no data |
| `log-caddy` | no data | no data | no data |
| `log-cassandra` | no data | no data | no data |
| `log-couchdb` | no data | no data | no data |
| `log-envoy` | no data | no data | no data |
| `log-etcd` | no data | no data | no data |
| `log-flink` | no data | no data | no data |
| `log-fluentbit` | no data | no data | no data |
| `log-gitea` | no data | no data | no data |
| `log-gotify` | no data | no data | no data |
| `log-influxdb` | no data | no data | no data |
| `log-kafka` | no data | no data | no data |
| `log-nats` | no data | no data | no data |
| `log-postgres` | no data | no data | no data |
| `log-prometheus` | no data | no data | no data |
| `log-rabbitmq` | no data | no data | no data |
| `log-registry` | no data | no data | no data |
| `log-rqlite` | no data | no data | no data |
| `log-telegraf` | no data | no data | no data |
| `log-traefik` | no data | no data | no data |
| `log-valkey` | no data | no data | no data |
| `log-victoriametrics` | no data | no data | no data |

## Every item: cache breaks

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 0 | 0 | 0 |
| `log-alertmanager` | 0 | 0 | 0 |
| `log-authelia` | 0 | 0 | 0 |
| `log-caddy` | 0 | 0 | 0 |
| `log-cassandra` | 0 | 0 | 0 |
| `log-couchdb` | 0 | 0 | 0 |
| `log-envoy` | 0 | 0 | 0 |
| `log-etcd` | 0 | 0 | 0 |
| `log-flink` | 0 | 0 | 0 |
| `log-fluentbit` | 0 | 0 | 0 |
| `log-gitea` | 0 | 0 | 0 |
| `log-gotify` | 0 | 0 | 0 |
| `log-influxdb` | 0 | 0 | 0 |
| `log-kafka` | 0 | 0 | 0 |
| `log-nats` | 0 | 0 | 0 |
| `log-postgres` | 0 | 0 | 0 |
| `log-prometheus` | 0 | 0 | 0 |
| `log-rabbitmq` | 0 | 0 | 0 |
| `log-registry` | 0 | 0 | 0 |
| `log-rqlite` | 0 | 0 | 0 |
| `log-telegraf` | 0 | 0 | 0 |
| `log-traefik` | 0 | 0 | 0 |
| `log-valkey` | 0 | 0 | 0 |
| `log-victoriametrics` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | no data | no data | no data |
| `log-alertmanager` | no data | no data | no data |
| `log-authelia` | no data | no data | no data |
| `log-caddy` | no data | no data | no data |
| `log-cassandra` | no data | no data | no data |
| `log-couchdb` | no data | no data | no data |
| `log-envoy` | no data | no data | no data |
| `log-etcd` | no data | no data | no data |
| `log-flink` | no data | no data | no data |
| `log-fluentbit` | no data | no data | no data |
| `log-gitea` | no data | no data | no data |
| `log-gotify` | no data | no data | no data |
| `log-influxdb` | no data | no data | no data |
| `log-kafka` | no data | no data | no data |
| `log-nats` | no data | no data | no data |
| `log-postgres` | no data | no data | no data |
| `log-prometheus` | no data | no data | no data |
| `log-rabbitmq` | no data | no data | no data |
| `log-registry` | no data | no data | no data |
| `log-rqlite` | no data | no data | no data |
| `log-telegraf` | no data | no data | no data |
| `log-traefik` | no data | no data | no data |
| `log-valkey` | no data | no data | no data |
| `log-victoriametrics` | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 0 | 0 | 0 |
| `log-alertmanager` | 80 | 60 | 100 |
| `log-authelia` | 100 | 100 | 100 |
| `log-caddy` | 100 | 100 | 100 |
| `log-cassandra` | 100 | 100 | 100 |
| `log-couchdb` | 100 | 100 | 100 |
| `log-envoy` | 0 | 0 | 0 |
| `log-etcd` | 80 | 80 | 0 |
| `log-flink` | 60 | 60 | 60 |
| `log-fluentbit` | 100 | 100 | 100 |
| `log-gitea` | 80 | 80 | 80 |
| `log-gotify` | 20 | 20 | 0 |
| `log-influxdb` | 0 | 0 | 0 |
| `log-kafka` | 100 | 60 | 100 |
| `log-nats` | 20 | 40 | 60 |
| `log-postgres` | 100 | 100 | 100 |
| `log-prometheus` | 100 | 100 | 100 |
| `log-rabbitmq` | 100 | 100 | 100 |
| `log-registry` | 0 | 0 | 0 |
| `log-rqlite` | 100 | 100 | 100 |
| `log-telegraf` | 100 | 100 | 80 |
| `log-traefik` | 100 | 100 | 100 |
| `log-valkey` | 100 | 100 | 100 |
| `log-victoriametrics` | 100 | 80 | 100 |

## Every item: wrong statements in the answer

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | no data | no data | no data |
| `log-alertmanager` | no data | no data | no data |
| `log-authelia` | no data | no data | no data |
| `log-caddy` | no data | no data | no data |
| `log-cassandra` | no data | no data | no data |
| `log-couchdb` | no data | no data | no data |
| `log-envoy` | no data | no data | no data |
| `log-etcd` | no data | no data | no data |
| `log-flink` | no data | no data | no data |
| `log-fluentbit` | no data | no data | no data |
| `log-gitea` | no data | no data | no data |
| `log-gotify` | no data | no data | no data |
| `log-influxdb` | no data | no data | no data |
| `log-kafka` | no data | no data | no data |
| `log-nats` | no data | no data | no data |
| `log-postgres` | no data | no data | no data |
| `log-prometheus` | no data | no data | no data |
| `log-rabbitmq` | no data | no data | no data |
| `log-registry` | no data | no data | no data |
| `log-rqlite` | no data | no data | no data |
| `log-telegraf` | no data | no data | no data |
| `log-traefik` | no data | no data | no data |
| `log-valkey` | no data | no data | no data |
| `log-victoriametrics` | no data | no data | no data |

## Every item: time to the first answer in ms

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 4,362 | 3,677 | 4,868 |
| `log-alertmanager` | 3,545 | 3,977 | 5,728 |
| `log-authelia` | 5,187 | 4,949 | 5,508 |
| `log-caddy` | 4,174 | 5,750 | 7,252 |
| `log-cassandra` | 2,352 | 2,811 | 2,994 |
| `log-couchdb` | 3,132 | 3,245 | 3,742 |
| `log-envoy` | 5,954 | 8,151 | 7,042 |
| `log-etcd` | 2,438 | 2,770 | 3,195 |
| `log-flink` | 2,376 | 3,631 | 3,290 |
| `log-fluentbit` | 4,503 | 5,359 | 7,209 |
| `log-gitea` | 3,520 | 4,439 | 3,831 |
| `log-gotify` | 2,617 | 3,047 | 3,379 |
| `log-influxdb` | 3,044 | 3,380 | 5,235 |
| `log-kafka` | 2,068 | 3,080 | 3,510 |
| `log-nats` | 2,639 | 2,629 | 3,711 |
| `log-postgres` | 3,188 | 3,631 | 4,564 |
| `log-prometheus` | 2,818 | 1,678 | 5,457 |
| `log-rabbitmq` | 2,193 | 3,219 | 3,236 |
| `log-registry` | 11,350 | 10,201 | 12,287 |
| `log-rqlite` | 3,286 | 3,071 | 2,995 |
| `log-telegraf` | 2,660 | 4,130 | 4,393 |
| `log-traefik` | 3,470 | 4,492 | 5,992 |
| `log-valkey` | 2,796 | 3,161 | 2,878 |
| `log-victoriametrics` | 2,653 | 3,004 | 3,252 |

## Every item: time in tools in ms

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 0 | 0 | 0 |
| `log-alertmanager` | 0 | 0 | 0 |
| `log-authelia` | 29.6 | 0 | 0 |
| `log-caddy` | 0 | 0 | 0 |
| `log-cassandra` | 0 | 0 | 0 |
| `log-couchdb` | 0 | 0 | 0 |
| `log-envoy` | 22.8 | 0 | 8.8 |
| `log-etcd` | 0 | 0 | 0 |
| `log-flink` | 0 | 0 | 0 |
| `log-fluentbit` | 0 | 0 | 0 |
| `log-gitea` | 0 | 0 | 0 |
| `log-gotify` | 0 | 0 | 0 |
| `log-influxdb` | 0 | 0 | 0 |
| `log-kafka` | 0 | 0 | 0 |
| `log-nats` | 0 | 0 | 0 |
| `log-postgres` | 0 | 0 | 0 |
| `log-prometheus` | 0 | 0 | 0 |
| `log-rabbitmq` | 0 | 0 | 0 |
| `log-registry` | 0 | 0 | 0 |
| `log-rqlite` | 0 | 0 | 0 |
| `log-telegraf` | 0 | 0 | 0 |
| `log-traefik` | 0 | 0 | 0 |
| `log-valkey` | 0 | 0 | 0 |
| `log-victoriametrics` | 0 | 0 | 0 |

## Every item: steps

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 1 | 1 | 1 |
| `log-alertmanager` | 1 | 1 | 1 |
| `log-authelia` | 1.4 | 1 | 1 |
| `log-caddy` | 1 | 1 | 1 |
| `log-cassandra` | 1 | 1 | 1 |
| `log-couchdb` | 1 | 1 | 1 |
| `log-envoy` | 1.4 | 1 | 1.2 |
| `log-etcd` | 1 | 1 | 1 |
| `log-flink` | 1 | 1 | 1 |
| `log-fluentbit` | 1 | 1 | 1 |
| `log-gitea` | 1 | 1 | 1 |
| `log-gotify` | 1 | 1 | 1 |
| `log-influxdb` | 1 | 1 | 1 |
| `log-kafka` | 1 | 1 | 1 |
| `log-nats` | 1 | 1 | 1 |
| `log-postgres` | 1 | 1 | 1 |
| `log-prometheus` | 1 | 1 | 1 |
| `log-rabbitmq` | 1 | 1 | 1 |
| `log-registry` | 1 | 1 | 1 |
| `log-rqlite` | 1 | 1 | 1 |
| `log-telegraf` | 1 | 1 | 1 |
| `log-traefik` | 1 | 1 | 1 |
| `log-valkey` | 1 | 1 | 1 |
| `log-victoriametrics` | 1 | 1 | 1 |

## Every item: tool calls

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 0 | 0 | 0 |
| `log-alertmanager` | 0 | 0 | 0 |
| `log-authelia` | 0.4 | 0 | 0 |
| `log-caddy` | 0 | 0 | 0 |
| `log-cassandra` | 0 | 0 | 0 |
| `log-couchdb` | 0 | 0 | 0 |
| `log-envoy` | 0.4 | 0 | 0.2 |
| `log-etcd` | 0 | 0 | 0 |
| `log-flink` | 0 | 0 | 0 |
| `log-fluentbit` | 0 | 0 | 0 |
| `log-gitea` | 0 | 0 | 0 |
| `log-gotify` | 0 | 0 | 0 |
| `log-influxdb` | 0 | 0 | 0 |
| `log-kafka` | 0 | 0 | 0 |
| `log-nats` | 0 | 0 | 0 |
| `log-postgres` | 0 | 0 | 0 |
| `log-prometheus` | 0 | 0 | 0 |
| `log-rabbitmq` | 0 | 0 | 0 |
| `log-registry` | 0 | 0 | 0 |
| `log-rqlite` | 0 | 0 | 0 |
| `log-telegraf` | 0 | 0 | 0 |
| `log-traefik` | 0 | 0 | 0 |
| `log-valkey` | 0 | 0 | 0 |
| `log-victoriametrics` | 0 | 0 | 0 |

## Every item: commands that asked the internet

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 0 | 0 | 0 |
| `log-alertmanager` | 0 | 0 | 0 |
| `log-authelia` | 0 | 0 | 0 |
| `log-caddy` | 0 | 0 | 0 |
| `log-cassandra` | 0 | 0 | 0 |
| `log-couchdb` | 0 | 0 | 0 |
| `log-envoy` | 0 | 0 | 0 |
| `log-etcd` | 0 | 0 | 0 |
| `log-flink` | 0 | 0 | 0 |
| `log-fluentbit` | 0 | 0 | 0 |
| `log-gitea` | 0 | 0 | 0 |
| `log-gotify` | 0 | 0 | 0 |
| `log-influxdb` | 0 | 0 | 0 |
| `log-kafka` | 0 | 0 | 0 |
| `log-nats` | 0 | 0 | 0 |
| `log-postgres` | 0 | 0 | 0 |
| `log-prometheus` | 0 | 0 | 0 |
| `log-rabbitmq` | 0 | 0 | 0 |
| `log-registry` | 0 | 0 | 0 |
| `log-rqlite` | 0 | 0 | 0 |
| `log-telegraf` | 0 | 0 | 0 |
| `log-traefik` | 0 | 0 | 0 |
| `log-valkey` | 0 | 0 | 0 |
| `log-victoriametrics` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 19,938 | 19,499 | 19,803 |
| `log-alertmanager` | 26,909 | 23,106 | 22,660 |
| `log-authelia` | 26,223 | 24,209 | 21,850 |
| `log-caddy` | 33,835 | 29,988 | 26,097 |
| `log-cassandra` | 32,904 | 30,197 | 29,146 |
| `log-couchdb` | 26,924 | 24,584 | 24,236 |
| `log-envoy` | 32,706 | 29,122 | 29,217 |
| `log-etcd` | 32,394 | 28,150 | 30,836 |
| `log-flink` | 31,741 | 25,897 | 28,217 |
| `log-fluentbit` | 32,344 | 25,070 | 26,656 |
| `log-gitea` | 22,539 | 21,053 | 21,793 |
| `log-gotify` | 20,304 | 19,422 | 19,571 |
| `log-influxdb` | 31,745 | 25,155 | 26,689 |
| `log-kafka` | 32,416 | 28,307 | 26,991 |
| `log-nats` | 27,864 | 24,290 | 23,680 |
| `log-postgres` | 31,167 | 27,869 | 27,536 |
| `log-prometheus` | 22,613 | 20,335 | 21,333 |
| `log-rabbitmq` | 32,825 | 28,807 | 28,214 |
| `log-registry` | 33,193 | 32,822 | 31,152 |
| `log-rqlite` | 18,850 | 18,711 | 18,746 |
| `log-telegraf` | 21,434 | 18,762 | 20,100 |
| `log-traefik` | 34,258 | 30,845 | 25,804 |
| `log-valkey` | 28,879 | 25,850 | 25,939 |
| `log-victoriametrics` | 27,858 | 23,172 | 23,950 |

## Every item: cached input tokens

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 0 | 0 | 0 |
| `log-alertmanager` | 0 | 0 | 0 |
| `log-authelia` | 10,415 | 0 | 0 |
| `log-caddy` | 0 | 0 | 0 |
| `log-cassandra` | 0 | 0 | 0 |
| `log-couchdb` | 0 | 0 | 0 |
| `log-envoy` | 13,117 | 0 | 5,798 |
| `log-etcd` | 0 | 0 | 0 |
| `log-flink` | 0 | 0 | 0 |
| `log-fluentbit` | 0 | 0 | 0 |
| `log-gitea` | 0 | 0 | 0 |
| `log-gotify` | 0 | 0 | 0 |
| `log-influxdb` | 0 | 0 | 0 |
| `log-kafka` | 0 | 0 | 0 |
| `log-nats` | 0 | 0 | 0 |
| `log-postgres` | 0 | 0 | 0 |
| `log-prometheus` | 0 | 0 | 0 |
| `log-rabbitmq` | 0 | 0 | 0 |
| `log-registry` | 0 | 0 | 0 |
| `log-rqlite` | 0 | 0 | 0 |
| `log-telegraf` | 0 | 0 | 0 |
| `log-traefik` | 0 | 0 | 0 |
| `log-valkey` | 0 | 0 | 0 |
| `log-victoriametrics` | 0 | 0 | 0 |

## Every item: output tokens

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 1,009 | 699.4 | 1,039 |
| `log-alertmanager` | 446 | 466 | 752.4 |
| `log-authelia` | 589.8 | 630.6 | 765 |
| `log-caddy` | 871 | 1,163 | 1,388 |
| `log-cassandra` | 266.6 | 227.4 | 322.2 |
| `log-couchdb` | 435.8 | 358 | 463.6 |
| `log-envoy` | 1,221 | 1,387 | 1,296 |
| `log-etcd` | 297.4 | 235.8 | 355.8 |
| `log-flink` | 432.2 | 477 | 439.8 |
| `log-fluentbit` | 872.4 | 967.4 | 1,246 |
| `log-gitea` | 597 | 553.8 | 547.6 |
| `log-gotify` | 280.6 | 305.6 | 353.4 |
| `log-influxdb` | 510.2 | 475.6 | 818.6 |
| `log-kafka` | 238 | 306.6 | 431.4 |
| `log-nats` | 240.2 | 180.6 | 405.8 |
| `log-postgres` | 516.4 | 472.2 | 745.4 |
| `log-prometheus` | 454.6 | 219 | 685 |
| `log-rabbitmq` | 265.8 | 392.8 | 330.8 |
| `log-registry` | 1,977 | 1,793 | 1,985 |
| `log-rqlite` | 496 | 363.6 | 416 |
| `log-telegraf` | 292.8 | 490 | 507.4 |
| `log-traefik` | 556.6 | 685.6 | 860.8 |
| `log-valkey` | 277.4 | 270.6 | 275.2 |
| `log-victoriametrics` | 410 | 347.2 | 422 |

## Every item: thinking tokens

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 424 | 318 | 481.2 |
| `log-alertmanager` | 281.8 | 319.8 | 585.8 |
| `log-authelia` | 338.4 | 442.8 | 516 |
| `log-caddy` | 389.2 | 631.2 | 850.6 |
| `log-cassandra` | 121.2 | 125.8 | 173.4 |
| `log-couchdb` | 230.6 | 205.6 | 281.2 |
| `log-envoy` | 593.6 | 888.4 | 726 |
| `log-etcd` | 133.8 | 142.4 | 181.6 |
| `log-flink` | 160.2 | 293.6 | 234.6 |
| `log-fluentbit` | 430.8 | 519.2 | 813.8 |
| `log-gitea` | 283.8 | 361.8 | 296.6 |
| `log-gotify` | 180 | 199 | 240 |
| `log-influxdb` | 227 | 228.2 | 487.8 |
| `log-kafka` | 92.2 | 197.2 | 256.4 |
| `log-nats` | 144.6 | 114.2 | 307.6 |
| `log-postgres` | 250.8 | 278.8 | 442.8 |
| `log-prometheus` | 226.4 | 64 | 495.2 |
| `log-rabbitmq` | 128.2 | 264.2 | 207.8 |
| `log-registry` | 1,483 | 1,318 | 1,528 |
| `log-rqlite` | 277.8 | 205 | 207.2 |
| `log-telegraf` | 166.2 | 375 | 361.4 |
| `log-traefik` | 263.8 | 405.8 | 604.8 |
| `log-valkey` | 167.8 | 185.6 | 149.4 |
| `log-victoriametrics` | 177.8 | 199.8 | 202.4 |

## Every item: right answer

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-alertmanager` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-authelia` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-caddy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-cassandra` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-couchdb` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-envoy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-etcd` | 4 of 5 | 4 of 5 | 0 of 5 |
| `log-flink` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-fluentbit` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-gitea` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-gotify` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-influxdb` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-kafka` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-nats` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-postgres` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-prometheus` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-rabbitmq` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-registry` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-rqlite` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-telegraf` | 4 of 5 | 4 of 5 | 4 of 5 |
| `log-traefik` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-valkey` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-victoriametrics` | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: answer names the fact

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-alertmanager` | 4 of 5 | 5 of 5 | 4 of 5 |
| `log-authelia` | 4 of 5 | 3 of 5 | 3 of 5 |
| `log-caddy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-cassandra` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-couchdb` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-envoy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-etcd` | 4 of 5 | 4 of 5 | 0 of 5 |
| `log-flink` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-fluentbit` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-gitea` | 4 of 5 | 4 of 5 | 4 of 5 |
| `log-gotify` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-influxdb` | 5 of 5 | 4 of 5 | 4 of 5 |
| `log-kafka` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-nats` | 5 of 5 | 4 of 5 | 4 of 5 |
| `log-postgres` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-prometheus` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-rabbitmq` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-registry` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-rqlite` | 4 of 5 | 4 of 5 | 5 of 5 |
| `log-telegraf` | 4 of 5 | 4 of 5 | 4 of 5 |
| `log-traefik` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-valkey` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-victoriametrics` | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: nothing false beside the answer

| Item | plain | log | logzip |
|---|---|---|---|
| `log-activemq` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-alertmanager` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-authelia` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-caddy` | 5 of 5 | 5 of 5 | 4 of 5 |
| `log-cassandra` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-couchdb` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-envoy` | 5 of 5 | 4 of 5 | 4 of 5 |
| `log-etcd` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-flink` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-fluentbit` | 5 of 5 | 5 of 5 | 3 of 5 |
| `log-gitea` | 5 of 5 | 5 of 5 | 4 of 5 |
| `log-gotify` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-influxdb` | 5 of 5 | 5 of 5 | 4 of 5 |
| `log-kafka` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-nats` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-postgres` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-prometheus` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-rabbitmq` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-registry` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-rqlite` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-telegraf` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-traefik` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-valkey` | 5 of 5 | 5 of 5 | 5 of 5 |
| `log-victoriametrics` | 5 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
