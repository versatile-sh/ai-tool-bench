# Asking about a folder that yek packed into one text

**The idea.** Pack the files of a folder into one text and hand it over together with a question that needs several of them, or let the agent look for them itself.

**Question.** When a folder is handed over as one text together with the question, does the answer get cheaper, and is it still right?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 questions about a folder, each in five wordings |
| **Runs** | 10 per job and side, 390 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | One value in the code was changed for this test, so an answer from memory is wrong. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the changed value, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen projects in Python, Go, JavaScript, TypeScript and Rust, one question in each, with one agent, one model and one effort. We chose the folder, and it holds the answer; somebody who packs the wrong folder gets less. The packed text comes with the question, so the agent pays for all of it in every request, also for the files that it never needs. The agent alone looks for the code with its own tools, and the others may do that too. A question about a whole project, or a longer talk about the same folder, can end differently. yek can also cut a text to a size; that is not measured. Version tested: yek 0.26.0. The computer was busy at times: all times of 1 of 130 rounds are left out on every side, because a session waited for a processor for more than 2% of its time. Everything else of these rounds counts. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| agent-alone (the reference) | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 129 of 130 (99.2%, interval 95.8% to 99.9%) | 1.2546 | the reference | 98,148 | the reference | 89,766 | the reference | 35,251 | the reference | 54,736 | the reference | 6,516 | the reference | 37.2 | the reference | 18.8 | the reference | 776.893 | the reference | 275.551 | the reference | 0 | the reference | no data | no data | 1,300 | the reference | 0 | the reference | 96,796 | the reference | 1,645 | the reference | 37.2 | the reference | 24.4 | the reference | 0 | the reference | 277,742 | the reference | 457,978 | the reference | 9,793 | the reference | 2,666 | the reference |
| yek-packed | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 127 of 130 (97.7%, interval 93.4% to 99.2%) | 2.4928 | +82.1% (+59.2% to +140.2%) | 76,946 | -22.0% (-28.7% to -16.2%) | 69,619 | -22.9% (-30.2% to -16.5%) | 16,208 | -55.0% (-61.0% to -44.7%) | 53,756 | -0.9% (-9.3% to +9.4%) | 6,676 | +2.5% (-2.6% to +9.8%) | 15.5 | -58.8% (-62.3% to -50.4%) | 14.2 | -22.8% (-34.1% to -4.3%) | 106.283 | -88.6% (-94.3% to -70.1%) | 289.669 | +5.1% | 0 | none in most jobs | no data | no data | 1,300 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 54,685 | -44.7% (-50.7% to -36.5%) | 305.8 | -87.5% (-95.2% to -64.4%) | 15.5 | -58.8% (-62.3% to -50.4%) | 2.5 | -91.6% (-96.0% to -76.1%) | 0 | none in most jobs | 599,062 | +96.1% (+70.9% to +156.9%) | 102,710 | -82.4% (-91.3% to -63.3%) | 8,632 | -12.0% (-20.4% to -3.9%) | 3,943 | +50.2% (+27.3% to +71.2%) |
| cat-packed | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 127 of 130 (97.7%, interval 93.4% to 99.2%) | 2.4879 | +81.9% (+59.3% to +138.5%) | 76,476 | -23.4% (-29.2% to -15.6%) | 69,108 | -24.4% (-30.7% to -16.1%) | 15,100 | -58.4% (-63.2% to -45.3%) | 54,321 | -0.9% (-10.4% to +7.8%) | 6,711 | +3.0% (-2.4% to +7.1%) | 14.9 | -60.8% (-64.5% to -46.8%) | 14 | -24.9% (-33.6% to -13.0%) | 68.3959 | -93.9% (-99.2% to -62.5%) | 291.978 | +6.0% | 0 | none in most jobs | no data | no data | 1,300 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 52,071 | -48.0% (-53.6% to -39.5%) | 344.022 | -92.6% (-99.3% to -17.7%) | 14.9 | -60.8% (-64.5% to -46.8%) | 1.9 | -95.0% (-99.7% to -46.1%) | 0.3 | none in most jobs | 598,684 | +95.9% (+70.8% to +156.5%) | 68,463 | -91.7% (-98.8% to -42.8%) | 8,637 | -12.9% (-20.6% to -4.1%) | 3,983 | +50.3% (+26.9% to +68.5%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, agent-alone. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### yek-packed vs agent-alone

**Main question**, named before the recording.

**Thesis.** A question about a folder costs less when yek hands the folder over as one text.

**Verdict: more expensive in most examples.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 127 of 130 (97.7%, interval 93.4% to 99.2%), against 129 of 130 (99.2%, interval 95.8% to 99.9%); difference -1.5 points, 95% interval -5.9 to +2.2: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- time waiting for the model in ms: -22.9% (-30.2% to -16.5%), faster
- requests: -58.8% (-62.3% to -50.4%), fewer requests
- time in tools in ms: -87.5% (-95.2% to -64.4%), faster
- tool calls: -91.6% (-96.0% to -76.1%), fewer tool calls
- cached input tokens: -82.4% (-91.3% to -63.3%), fewer cached input tokens

**Evidence against it, or that weakens it**

- cost in dollars: typically +82.1%; 95% interval: +59.2% to +140.2%
- better in 0 items, worse in 13, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: +96.1% (+70.9% to +156.9%), more fresh input tokens
- output tokens: -12.0% (-20.4% to -3.9%), not proven
- thinking tokens: +50.2% (+27.3% to +71.2%), more thinking tokens

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.0002

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +59.2%).

**What this test could have seen on cost in dollars:** a real change of -37.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### cat-packed vs agent-alone

**Second question.**

**Thesis.** A question about a folder costs less when cat hands its files over as one text.

**Verdict: more expensive in most examples.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 127 of 130 (97.7%, interval 93.4% to 99.2%), against 129 of 130 (99.2%, interval 95.8% to 99.9%); difference -1.5 points, 95% interval -5.9 to +2.2: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- time waiting for the model in ms: -24.4% (-30.7% to -16.1%), faster
- requests: -60.8% (-64.5% to -46.8%), fewer requests
- time in tools in ms: -92.6% (-99.3% to -17.7%), faster
- tool calls: -95.0% (-99.7% to -46.1%), fewer tool calls
- cached input tokens: -91.7% (-98.8% to -42.8%), fewer cached input tokens
- output tokens: -12.9% (-20.6% to -4.1%), fewer output tokens

**Evidence against it, or that weakens it**

- cost in dollars: typically +81.9%; 95% interval: +59.3% to +138.5%
- better in 0 items, worse in 13, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: +95.9% (+70.8% to +156.5%), more fresh input tokens
- thinking tokens: +50.3% (+26.9% to +68.5%), more thinking tokens

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0005

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +59.3%).

**What this test could have seen on cost in dollars:** a real change of -37.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### yek-packed vs cat-packed

**Second question.**

**Thesis.** The text of yek costs less than the same files from cat.

**Verdict: saving not proven.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 127 of 130 (97.7%, interval 93.4% to 99.2%), against 127 of 130 (97.7%, interval 93.4% to 99.2%); difference 0.0 points, 95% interval -4.1 to +4.1: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically +0.2%; 95% interval: -1.2% to +0.8%

**Evidence against it, or that weakens it**

- better in 1 items, worse in 3, equal in 9 (a change of less than 1% counts as equal); a fair coin would split 4 items at least this unevenly with probability 0.6250
- 9 of 13 items changed by less than that; the median change is +0.3%
- time waiting for the model in ms: +2.0% (-4.2% to +6.0%), not proven
- requests: +5.4% (-1.0% to +12.3%), not proven
- time in tools in ms: +191.2% (+31.6% to +768.7%), not proven
- tool calls: +186.9% (+40.8% to +842.9%), not proven
- fresh input tokens: +0.1% (-0.5% to +0.4%), not proven
- cached input tokens: +186.6% (+40.4% to +841.7%), not proven
- output tokens: +1.0% (-5.4% to +5.5%), not proven
- thinking tokens: 0.0% (-7.2% to +6.9%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.7368 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.6250

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -2.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| yek-packed vs agent-alone | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| yek-packed vs agent-alone | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| yek-packed vs agent-alone | nothing false beside the answer | 129 of 130 (99.2%, interval 95.8% to 99.9%) | 127 of 130 (97.7%, interval 93.4% to 99.2%) | -1.5 points, 95% interval -5.9 to +2.2 | 1 / 3 / 9 | 0.6250 | **not asked** |
| cat-packed vs agent-alone | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| cat-packed vs agent-alone | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| cat-packed vs agent-alone | nothing false beside the answer | 129 of 130 (99.2%, interval 95.8% to 99.9%) | 127 of 130 (97.7%, interval 93.4% to 99.2%) | -1.5 points, 95% interval -5.9 to +2.2 | 0 / 2 / 11 | 0.6250 | **not asked** |
| yek-packed vs cat-packed | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| yek-packed vs cat-packed | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| yek-packed vs cat-packed | nothing false beside the answer | 127 of 130 (97.7%, interval 93.4% to 99.2%) | 127 of 130 (97.7%, interval 93.4% to 99.2%) | 0.0 points, 95% interval -4.1 to +4.1 | 2 / 2 / 9 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| yek-packed vs agent-alone | cost in dollars | 1.2546 | 2.4928 | +98.7% | +75.1% | +82.1% | +59.2% to +140.2% | 0 / 13 / 0 | 0.0002 | 0 | more expensive |
| yek-packed vs agent-alone | total time in ms | 98,148 | 76,946 | -21.6% | -19.6% | -22.0% | -28.7% to -16.2% | 13 / 0 / 0 | 0.0002 | 0 | not asked |
| yek-packed vs agent-alone | time waiting for the model in ms | 89,766 | 69,619 | -22.4% | -21.3% | -22.9% | -30.2% to -16.5% | 13 / 0 / 0 | 0.0002 | 0 | faster |
| yek-packed vs agent-alone | time waiting for the first token in ms | 35,251 | 16,208 | -54.0% | -54.3% | -55.0% | -61.0% to -44.7% | 13 / 0 / 0 | 0.0002 | 0 | not asked |
| yek-packed vs agent-alone | time of the model at work in ms | 54,736 | 53,756 | -1.8% | -2.6% | -0.9% | -9.3% to +9.4% | 8 / 4 / 1 | 0.3877 | 0 | not asked |
| yek-packed vs agent-alone | rest of the time in ms | 6,516 | 6,676 | +2.5% | +1.6% | +2.5% | -2.6% to +9.8% | 4 / 7 / 2 | 0.5488 | 0 | not asked |
| yek-packed vs agent-alone | requests | 37.2 | 15.5 | -58.3% | -60.7% | -58.8% | -62.3% to -50.4% | 13 / 0 / 0 | 0.0002 | 0 | fewer requests |
| yek-packed vs agent-alone | reasoning calls | 18.8 | 14.2 | -24.5% | -30.8% | -22.8% | -34.1% to -4.3% | 10 / 3 / 0 | 0.0923 | 0 | not asked |
| yek-packed vs agent-alone | tokens from the cache in percent | 776.893 | 106.283 | -86.3% | -91.9% | -88.6% | -94.3% to -70.1% | 0 / 13 / 0 | 0.0002 | 0 | not asked |
| yek-packed vs agent-alone | tokens from the cache after the first request in percent | 275.551 | 289.669 | +5.1% | +5.1% | +5.1% | too few items | 3 / 0 / 0 | 0.2500 | 10 | not asked |
| yek-packed vs agent-alone | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| yek-packed vs agent-alone | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| yek-packed vs agent-alone | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| yek-packed vs agent-alone | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| yek-packed vs agent-alone | time to the first answer in ms | 96,796 | 54,685 | -43.5% | -42.3% | -44.7% | -50.7% to -36.5% | 13 / 0 / 0 | 0.0002 | 0 | not asked |
| yek-packed vs agent-alone | time in tools in ms | 1,645 | 305.8 | -81.4% | -93.7% | -87.5% | -95.2% to -64.4% | 13 / 0 / 0 | 0.0002 | 0 | faster |
| yek-packed vs agent-alone | steps | 37.2 | 15.5 | -58.3% | -60.7% | -58.8% | -62.3% to -50.4% | 13 / 0 / 0 | 0.0002 | 0 | not asked |
| yek-packed vs agent-alone | tool calls | 24.4 | 2.5 | -89.8% | -94.4% | -91.6% | -96.0% to -76.1% | 13 / 0 / 0 | 0.0002 | 0 | fewer tool calls |
| yek-packed vs agent-alone | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| yek-packed vs agent-alone | fresh input tokens | 277,742 | 599,062 | +115.7% | +89.5% | +96.1% | +70.9% to +156.9% | 0 / 13 / 0 | 0.0002 | 0 | more fresh input tokens |
| yek-packed vs agent-alone | cached input tokens | 457,978 | 102,710 | -77.6% | -87.8% | -82.4% | -91.3% to -63.3% | 13 / 0 / 0 | 0.0002 | 0 | fewer cached input tokens |
| yek-packed vs agent-alone | output tokens | 9,793 | 8,632 | -11.9% | -11.0% | -12.0% | -20.4% to -3.9% | 10 / 3 / 0 | 0.0923 | 0 | not proven |
| yek-packed vs agent-alone | thinking tokens | 2,666 | 3,943 | +47.9% | +65.0% | +50.2% | +27.3% to +71.2% | 1 / 12 / 0 | 0.0034 | 0 | more thinking tokens |
| cat-packed vs agent-alone | cost in dollars | 1.2546 | 2.4879 | +98.3% | +75.5% | +81.9% | +59.3% to +138.5% | 0 / 13 / 0 | 0.0002 | 0 | more expensive |
| cat-packed vs agent-alone | total time in ms | 98,148 | 76,476 | -22.1% | -22.2% | -23.4% | -29.2% to -15.6% | 12 / 1 / 0 | 0.0034 | 0 | not asked |
| cat-packed vs agent-alone | time waiting for the model in ms | 89,766 | 69,108 | -23.0% | -22.7% | -24.4% | -30.7% to -16.1% | 12 / 1 / 0 | 0.0034 | 0 | faster |
| cat-packed vs agent-alone | time waiting for the first token in ms | 35,251 | 15,100 | -57.2% | -59.3% | -58.4% | -63.2% to -45.3% | 13 / 0 / 0 | 0.0002 | 0 | not asked |
| cat-packed vs agent-alone | time of the model at work in ms | 54,736 | 54,321 | -0.8% | -2.2% | -0.9% | -10.4% to +7.8% | 7 / 4 / 2 | 0.5488 | 0 | not asked |
| cat-packed vs agent-alone | rest of the time in ms | 6,516 | 6,711 | +3.0% | +7.0% | +3.0% | -2.4% to +7.1% | 4 / 7 / 2 | 0.5488 | 0 | not asked |
| cat-packed vs agent-alone | requests | 37.2 | 14.9 | -59.9% | -63.0% | -60.8% | -64.5% to -46.8% | 13 / 0 / 0 | 0.0002 | 0 | fewer requests |
| cat-packed vs agent-alone | reasoning calls | 18.8 | 14 | -25.5% | -27.8% | -24.9% | -33.6% to -13.0% | 11 / 1 / 1 | 0.0063 | 0 | not asked |
| cat-packed vs agent-alone | tokens from the cache in percent | 776.893 | 68.3959 | -91.2% | -100.0% | -93.9% | -99.2% to -62.5% | 0 / 13 / 0 | 0.0002 | 0 | not asked |
| cat-packed vs agent-alone | tokens from the cache after the first request in percent | 275.551 | 291.978 | +6.0% | +6.5% | +6.0% | too few items | 3 / 0 / 0 | 0.2500 | 10 | not asked |
| cat-packed vs agent-alone | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| cat-packed vs agent-alone | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| cat-packed vs agent-alone | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| cat-packed vs agent-alone | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| cat-packed vs agent-alone | time to the first answer in ms | 96,796 | 52,071 | -46.2% | -49.7% | -48.0% | -53.6% to -39.5% | 13 / 0 / 0 | 0.0002 | 0 | not asked |
| cat-packed vs agent-alone | time in tools in ms | 1,645 | 344.022 | -79.1% | -100.0% | -92.6% | -99.3% to -17.7% | 12 / 1 / 0 | 0.0034 | 0 | faster |
| cat-packed vs agent-alone | steps | 37.2 | 14.9 | -59.9% | -63.0% | -60.8% | -64.5% to -46.8% | 13 / 0 / 0 | 0.0002 | 0 | not asked |
| cat-packed vs agent-alone | tool calls | 24.4 | 1.9 | -92.2% | -100.0% | -95.0% | -99.7% to -46.1% | 13 / 0 / 0 | 0.0002 | 0 | fewer tool calls |
| cat-packed vs agent-alone | commands that asked the internet | 0 | 0.3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| cat-packed vs agent-alone | fresh input tokens | 277,742 | 598,684 | +115.6% | +89.7% | +95.9% | +70.8% to +156.5% | 0 / 13 / 0 | 0.0002 | 0 | more fresh input tokens |
| cat-packed vs agent-alone | cached input tokens | 457,978 | 68,463 | -85.1% | -100.0% | -91.7% | -98.8% to -42.8% | 12 / 1 / 0 | 0.0034 | 0 | fewer cached input tokens |
| cat-packed vs agent-alone | output tokens | 9,793 | 8,637 | -11.8% | -11.1% | -12.9% | -20.6% to -4.1% | 11 / 2 / 0 | 0.0225 | 0 | fewer output tokens |
| cat-packed vs agent-alone | thinking tokens | 2,666 | 3,983 | +49.4% | +53.6% | +50.3% | +26.9% to +68.5% | 1 / 12 / 0 | 0.0034 | 0 | more thinking tokens |
| yek-packed vs cat-packed | cost in dollars | 2.4879 | 2.4928 | +0.2% | +0.3% | +0.2% | -1.2% to +0.8% | 1 / 3 / 9 | 0.6250 | 0 | not proven |
| yek-packed vs cat-packed | total time in ms | 76,476 | 76,946 | +0.6% | +3.4% | +1.9% | -4.6% to +5.8% | 3 / 8 / 2 | 0.2266 | 0 | not asked |
| yek-packed vs cat-packed | time waiting for the model in ms | 69,108 | 69,619 | +0.7% | +3.2% | +2.0% | -4.2% to +6.0% | 3 / 8 / 2 | 0.2266 | 0 | not proven |
| yek-packed vs cat-packed | time waiting for the first token in ms | 15,100 | 16,208 | +7.3% | +11.4% | +8.2% | -0.3% to +17.7% | 3 / 9 / 1 | 0.1460 | 0 | not asked |
| yek-packed vs cat-packed | time of the model at work in ms | 54,321 | 53,756 | -1.0% | -0.2% | 0.0% | -6.3% to +4.1% | 4 / 4 / 5 | 1.0000 | 0 | not asked |
| yek-packed vs cat-packed | rest of the time in ms | 6,711 | 6,676 | -0.5% | +0.2% | -0.4% | -4.6% to +5.1% | 5 / 6 / 2 | 1.0000 | 0 | not asked |
| yek-packed vs cat-packed | requests | 14.9 | 15.5 | +4.0% | +10.0% | +5.4% | -1.0% to +12.3% | 2 / 7 / 4 | 0.1797 | 0 | not proven |
| yek-packed vs cat-packed | reasoning calls | 14 | 14.2 | +1.4% | 0.0% | +2.7% | -6.4% to +10.2% | 3 / 6 / 4 | 0.5078 | 0 | not asked |
| yek-packed vs cat-packed | tokens from the cache in percent | 68.3959 | 106.283 | +55.4% | +231.5% | +184.2% | +41.2% to +792.0% | 7 / 2 / 4 | 0.1797 | 0 | not asked |
| yek-packed vs cat-packed | tokens from the cache after the first request in percent | 291.978 | 289.669 | -0.8% | +0.2% | -0.8% | too few items | 0 / 1 / 2 | 1.0000 | 10 | not asked |
| yek-packed vs cat-packed | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| yek-packed vs cat-packed | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| yek-packed vs cat-packed | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| yek-packed vs cat-packed | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| yek-packed vs cat-packed | time to the first answer in ms | 52,071 | 54,685 | +5.0% | +9.3% | +6.3% | -8.1% to +14.1% | 1 / 11 / 1 | 0.0063 | 0 | not asked |
| yek-packed vs cat-packed | time in tools in ms | 344.022 | 305.8 | -11.1% | +315.4% | +191.2% | +31.6% to +768.7% | 2 / 8 / 3 | 0.1094 | 0 | not proven |
| yek-packed vs cat-packed | steps | 14.9 | 15.5 | +4.0% | +10.0% | +5.4% | -1.0% to +12.3% | 2 / 7 / 4 | 0.1797 | 0 | not asked |
| yek-packed vs cat-packed | tool calls | 1.9 | 2.5 | +31.6% | +300.0% | +186.9% | +40.8% to +842.9% | 2 / 7 / 4 | 0.1797 | 0 | not proven |
| yek-packed vs cat-packed | commands that asked the internet | 0.3 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| yek-packed vs cat-packed | fresh input tokens | 598,684 | 599,062 | +0.1% | +0.1% | +0.1% | -0.5% to +0.4% | 1 / 1 / 11 | 1.0000 | 0 | not proven |
| yek-packed vs cat-packed | cached input tokens | 68,463 | 102,710 | +50.0% | +306.4% | +186.6% | +40.4% to +841.7% | 2 / 7 / 4 | 0.1797 | 0 | not proven |
| yek-packed vs cat-packed | output tokens | 8,637 | 8,632 | -0.1% | +1.4% | +1.0% | -5.4% to +5.5% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| yek-packed vs cat-packed | thinking tokens | 3,983 | 3,943 | -1.0% | -0.3% | 0.0% | -7.2% to +6.9% | 6 / 6 / 1 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: yek-packed vs agent-alone

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| yek-repo | cost in dollars | 13 | 13 | 1.2546 | 2.4928 | +98.7% | +82.1% | +59.2% to +140.2% | more expensive | not measured |
| yek-repo | total time in ms | 13 | 13 | 98,148 | 76,946 | -21.6% | -22.0% | -28.7% to -16.2% | not asked | not measured |
| yek-repo | time waiting for the model in ms | 13 | 13 | 89,766 | 69,619 | -22.4% | -22.9% | -30.2% to -16.5% | faster | not measured |
| yek-repo | time waiting for the first token in ms | 13 | 13 | 35,251 | 16,208 | -54.0% | -55.0% | -61.0% to -44.7% | not asked | not measured |
| yek-repo | time of the model at work in ms | 13 | 13 | 54,736 | 53,756 | -1.8% | -0.9% | -9.3% to +9.4% | not asked | not measured |
| yek-repo | rest of the time in ms | 13 | 13 | 6,516 | 6,676 | +2.5% | +2.5% | -2.6% to +9.8% | not asked | not measured |
| yek-repo | requests | 13 | 13 | 37.2 | 15.5 | -58.3% | -58.8% | -62.3% to -50.4% | fewer requests | not measured |
| yek-repo | reasoning calls | 13 | 13 | 18.8 | 14.2 | -24.5% | -22.8% | -34.1% to -4.3% | not asked | not measured |
| yek-repo | tokens from the cache in percent | 13 | 13 | 776.893 | 106.283 | -86.3% | -88.6% | -94.3% to -70.1% | not asked | not measured |
| yek-repo | tokens from the cache after the first request in percent | 3 | 3 | 275.551 | 289.669 | +5.1% | +5.1% | too few items | not asked | not measured |
| yek-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| yek-repo | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| yek-repo | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| yek-repo | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| yek-repo | time to the first answer in ms | 13 | 13 | 96,796 | 54,685 | -43.5% | -44.7% | -50.7% to -36.5% | not asked | not measured |
| yek-repo | time in tools in ms | 13 | 13 | 1,645 | 305.8 | -81.4% | -87.5% | -95.2% to -64.4% | faster | not measured |
| yek-repo | steps | 13 | 13 | 37.2 | 15.5 | -58.3% | -58.8% | -62.3% to -50.4% | not asked | not measured |
| yek-repo | tool calls | 13 | 13 | 24.4 | 2.5 | -89.8% | -91.6% | -96.0% to -76.1% | fewer tool calls | not measured |
| yek-repo | commands that asked the internet | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| yek-repo | fresh input tokens | 13 | 13 | 277,742 | 599,062 | +115.7% | +96.1% | +70.9% to +156.9% | more fresh input tokens | not measured |
| yek-repo | cached input tokens | 13 | 13 | 457,978 | 102,710 | -77.6% | -82.4% | -91.3% to -63.3% | fewer cached input tokens | not measured |
| yek-repo | output tokens | 13 | 13 | 9,793 | 8,632 | -11.9% | -12.0% | -20.4% to -3.9% | not proven | not measured |
| yek-repo | thinking tokens | 13 | 13 | 2,666 | 3,943 | +47.9% | +50.2% | +27.3% to +71.2% | more thinking tokens | not measured |

## By group: cat-packed vs agent-alone

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| yek-repo | cost in dollars | 13 | 13 | 1.2546 | 2.4879 | +98.3% | +81.9% | +59.3% to +138.5% | more expensive | not measured |
| yek-repo | total time in ms | 13 | 13 | 98,148 | 76,476 | -22.1% | -23.4% | -29.2% to -15.6% | not asked | not measured |
| yek-repo | time waiting for the model in ms | 13 | 13 | 89,766 | 69,108 | -23.0% | -24.4% | -30.7% to -16.1% | faster | not measured |
| yek-repo | time waiting for the first token in ms | 13 | 13 | 35,251 | 15,100 | -57.2% | -58.4% | -63.2% to -45.3% | not asked | not measured |
| yek-repo | time of the model at work in ms | 13 | 13 | 54,736 | 54,321 | -0.8% | -0.9% | -10.4% to +7.8% | not asked | not measured |
| yek-repo | rest of the time in ms | 13 | 13 | 6,516 | 6,711 | +3.0% | +3.0% | -2.4% to +7.1% | not asked | not measured |
| yek-repo | requests | 13 | 13 | 37.2 | 14.9 | -59.9% | -60.8% | -64.5% to -46.8% | fewer requests | not measured |
| yek-repo | reasoning calls | 13 | 13 | 18.8 | 14 | -25.5% | -24.9% | -33.6% to -13.0% | not asked | not measured |
| yek-repo | tokens from the cache in percent | 13 | 13 | 776.893 | 68.3959 | -91.2% | -93.9% | -99.2% to -62.5% | not asked | not measured |
| yek-repo | tokens from the cache after the first request in percent | 3 | 3 | 275.551 | 291.978 | +6.0% | +6.0% | too few items | not asked | not measured |
| yek-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| yek-repo | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| yek-repo | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| yek-repo | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| yek-repo | time to the first answer in ms | 13 | 13 | 96,796 | 52,071 | -46.2% | -48.0% | -53.6% to -39.5% | not asked | not measured |
| yek-repo | time in tools in ms | 13 | 13 | 1,645 | 344.022 | -79.1% | -92.6% | -99.3% to -17.7% | faster | not measured |
| yek-repo | steps | 13 | 13 | 37.2 | 14.9 | -59.9% | -60.8% | -64.5% to -46.8% | not asked | not measured |
| yek-repo | tool calls | 13 | 13 | 24.4 | 1.9 | -92.2% | -95.0% | -99.7% to -46.1% | fewer tool calls | not measured |
| yek-repo | commands that asked the internet | 13 | 13 | 0 | 0.3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| yek-repo | fresh input tokens | 13 | 13 | 277,742 | 598,684 | +115.6% | +95.9% | +70.8% to +156.5% | more fresh input tokens | not measured |
| yek-repo | cached input tokens | 13 | 13 | 457,978 | 68,463 | -85.1% | -91.7% | -98.8% to -42.8% | fewer cached input tokens | not measured |
| yek-repo | output tokens | 13 | 13 | 9,793 | 8,637 | -11.8% | -12.9% | -20.6% to -4.1% | fewer output tokens | not measured |
| yek-repo | thinking tokens | 13 | 13 | 2,666 | 3,983 | +49.4% | +50.3% | +26.9% to +68.5% | more thinking tokens | not measured |

## By group: yek-packed vs cat-packed

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| yek-repo | cost in dollars | 13 | 13 | 2.4879 | 2.4928 | +0.2% | +0.2% | -1.2% to +0.8% | not proven | not measured |
| yek-repo | total time in ms | 13 | 13 | 76,476 | 76,946 | +0.6% | +1.9% | -4.6% to +5.8% | not asked | not measured |
| yek-repo | time waiting for the model in ms | 13 | 13 | 69,108 | 69,619 | +0.7% | +2.0% | -4.2% to +6.0% | not proven | not measured |
| yek-repo | time waiting for the first token in ms | 13 | 13 | 15,100 | 16,208 | +7.3% | +8.2% | -0.3% to +17.7% | not asked | not measured |
| yek-repo | time of the model at work in ms | 13 | 13 | 54,321 | 53,756 | -1.0% | 0.0% | -6.3% to +4.1% | not asked | not measured |
| yek-repo | rest of the time in ms | 13 | 13 | 6,711 | 6,676 | -0.5% | -0.4% | -4.6% to +5.1% | not asked | not measured |
| yek-repo | requests | 13 | 13 | 14.9 | 15.5 | +4.0% | +5.4% | -1.0% to +12.3% | not proven | not measured |
| yek-repo | reasoning calls | 13 | 13 | 14 | 14.2 | +1.4% | +2.7% | -6.4% to +10.2% | not asked | not measured |
| yek-repo | tokens from the cache in percent | 13 | 13 | 68.3959 | 106.283 | +55.4% | +184.2% | +41.2% to +792.0% | not asked | not measured |
| yek-repo | tokens from the cache after the first request in percent | 3 | 3 | 291.978 | 289.669 | -0.8% | -0.8% | too few items | not asked | not measured |
| yek-repo | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| yek-repo | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| yek-repo | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| yek-repo | wrong statements in the answer | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| yek-repo | time to the first answer in ms | 13 | 13 | 52,071 | 54,685 | +5.0% | +6.3% | -8.1% to +14.1% | not asked | not measured |
| yek-repo | time in tools in ms | 13 | 13 | 344.022 | 305.8 | -11.1% | +191.2% | +31.6% to +768.7% | not proven | not measured |
| yek-repo | steps | 13 | 13 | 14.9 | 15.5 | +4.0% | +5.4% | -1.0% to +12.3% | not asked | not measured |
| yek-repo | tool calls | 13 | 13 | 1.9 | 2.5 | +31.6% | +186.9% | +40.8% to +842.9% | not proven | not measured |
| yek-repo | commands that asked the internet | 13 | 13 | 0.3 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| yek-repo | fresh input tokens | 13 | 13 | 598,684 | 599,062 | +0.1% | +0.1% | -0.5% to +0.4% | not proven | not measured |
| yek-repo | cached input tokens | 13 | 13 | 68,463 | 102,710 | +50.0% | +186.6% | +40.4% to +841.7% | not proven | not measured |
| yek-repo | output tokens | 13 | 13 | 8,637 | 8,632 | -0.1% | +1.0% | -5.4% to +5.5% | not proven | not measured |
| yek-repo | thinking tokens | 13 | 13 | 3,983 | 3,943 | -1.0% | 0.0% | -7.2% to +6.9% | not proven | not measured |

## Every item: cost in dollars

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 0.0961358 | 0.154272 | 0.15246 |
| `pack-chi` | 0.0941754 | 0.502636 | 0.501989 |
| `pack-express` | 0.0843246 | 0.175956 | 0.175349 |
| `pack-flask` | 0.0917711 | 0.131534 | 0.130548 |
| `pack-httpx` | 0.100922 | 0.144488 | 0.150751 |
| `pack-itsdangerous` | 0.113473 | 0.140163 | 0.138443 |
| `pack-koa` | 0.0933988 | 0.160506 | 0.15899 |
| `pack-mux` | 0.0916057 | 0.189638 | 0.188906 |
| `pack-pluggy` | 0.102711 | 0.192496 | 0.193846 |
| `pack-redux` | 0.0895223 | 0.156719 | 0.157076 |
| `pack-semver` | 0.10749 | 0.194617 | 0.194482 |
| `pack-tenacity` | 0.0965279 | 0.207409 | 0.202654 |
| `pack-zoxide` | 0.0924936 | 0.142341 | 0.142402 |

## Every item: total time in ms

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 7,056 | 5,678 | 5,492 |
| `pack-chi` | 6,394 | 4,942 | 4,653 |
| `pack-express` | 6,741 | 5,422 | 5,344 |
| `pack-flask` | 6,036 | 5,227 | 5,053 |
| `pack-httpx` | 10,132 | 9,072 | 11,137 |
| `pack-itsdangerous` | 9,617 | 5,954 | 5,634 |
| `pack-koa` | 7,591 | 6,115 | 5,702 |
| `pack-mux` | 6,383 | 5,556 | 5,128 |
| `pack-pluggy` | 9,220 | 7,180 | 7,342 |
| `pack-redux` | 6,020 | 3,778 | 3,862 |
| `pack-semver` | 8,715 | 6,196 | 6,257 |
| `pack-tenacity` | 7,284 | 6,910 | 6,001 |
| `pack-zoxide` | 6,960 | 4,917 | 4,872 |

## Every item: time waiting for the model in ms

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 6,461 | 5,165 | 4,996 |
| `pack-chi` | 5,795 | 4,346 | 4,054 |
| `pack-express` | 5,958 | 4,769 | 4,678 |
| `pack-flask` | 5,175 | 4,557 | 4,416 |
| `pack-httpx` | 9,341 | 8,389 | 10,260 |
| `pack-itsdangerous` | 8,997 | 5,436 | 5,174 |
| `pack-koa` | 6,978 | 5,492 | 5,195 |
| `pack-mux` | 5,763 | 5,036 | 4,624 |
| `pack-pluggy` | 8,606 | 6,642 | 6,792 |
| `pack-redux` | 5,477 | 3,243 | 3,328 |
| `pack-semver` | 8,026 | 5,682 | 5,667 |
| `pack-tenacity` | 6,746 | 6,415 | 5,506 |
| `pack-zoxide` | 6,443 | 4,447 | 4,418 |

## Every item: time waiting for the first token in ms

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 2,480 | 1,133 | 997.6 |
| `pack-chi` | 2,809 | 1,400 | 1,176 |
| `pack-express` | 2,394 | 1,268 | 1,102 |
| `pack-flask` | 2,627 | 1,255 | 1,096 |
| `pack-httpx` | 3,003 | 2,472 | 2,670 |
| `pack-itsdangerous` | 2,982 | 952.9 | 931.9 |
| `pack-koa` | 2,664 | 1,272 | 950.7 |
| `pack-mux` | 2,510 | 1,017 | 1,022 |
| `pack-pluggy` | 2,836 | 1,062 | 1,225 |
| `pack-redux` | 2,432 | 808 | 867.1 |
| `pack-semver` | 3,272 | 1,090 | 1,067 |
| `pack-tenacity` | 2,433 | 1,458 | 1,081 |
| `pack-zoxide` | 2,810 | 1,019 | 915 |

## Every item: time of the model at work in ms

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 3,984 | 4,047 | 4,015 |
| `pack-chi` | 2,996 | 2,974 | 2,913 |
| `pack-express` | 3,664 | 3,611 | 3,674 |
| `pack-flask` | 2,604 | 3,368 | 3,375 |
| `pack-httpx` | 6,346 | 5,924 | 7,597 |
| `pack-itsdangerous` | 6,012 | 4,491 | 4,246 |
| `pack-koa` | 4,360 | 4,246 | 4,262 |
| `pack-mux` | 3,248 | 4,063 | 3,636 |
| `pack-pluggy` | 5,772 | 5,584 | 5,571 |
| `pack-redux` | 3,058 | 2,449 | 2,482 |
| `pack-semver` | 4,758 | 4,600 | 4,609 |
| `pack-tenacity` | 4,304 | 4,961 | 4,430 |
| `pack-zoxide` | 3,629 | 3,440 | 3,511 |

## Every item: rest of the time in ms

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 490.9 | 490.8 | 479.4 |
| `pack-chi` | 521.5 | 563 | 564.4 |
| `pack-express` | 530.4 | 539 | 567.5 |
| `pack-flask` | 580.3 | 583.4 | 582 |
| `pack-httpx` | 519 | 512.1 | 566.8 |
| `pack-itsdangerous` | 475.8 | 506.8 | 456.4 |
| `pack-koa` | 451.6 | 572.7 | 489.3 |
| `pack-mux` | 537.7 | 476.2 | 470.6 |
| `pack-pluggy` | 542.6 | 493.1 | 527.2 |
| `pack-redux` | 449.2 | 521.3 | 512.7 |
| `pack-semver` | 528.8 | 498.7 | 566.8 |
| `pack-tenacity` | 439.556 | 461.333 | 482.778 |
| `pack-zoxide` | 448.7 | 457.7 | 445.6 |

## Every item: requests

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 2.8 | 1.1 | 1 |
| `pack-chi` | 2.9 | 1.1 | 1 |
| `pack-express` | 2.6 | 1.1 | 1 |
| `pack-flask` | 2.4 | 1.1 | 1 |
| `pack-httpx` | 3.2 | 2.1 | 2.4 |
| `pack-itsdangerous` | 3 | 1.1 | 1 |
| `pack-koa` | 3 | 1.2 | 1 |
| `pack-mux` | 2.9 | 1 | 1 |
| `pack-pluggy` | 2.9 | 1.2 | 1.3 |
| `pack-redux` | 2.7 | 1 | 1 |
| `pack-semver` | 3.4 | 1.1 | 1.1 |
| `pack-tenacity` | 2.8 | 1.4 | 1.1 |
| `pack-zoxide` | 2.6 | 1 | 1 |

## Every item: reasoning calls

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 1.2 | 1.1 | 1 |
| `pack-chi` | 0.8 | 1.1 | 0.9 |
| `pack-express` | 1.6 | 1.1 | 1 |
| `pack-flask` | 1 | 1.1 | 1 |
| `pack-httpx` | 2.3 | 1.6 | 2 |
| `pack-itsdangerous` | 1.5 | 1 | 1 |
| `pack-koa` | 1.3 | 1.2 | 1 |
| `pack-mux` | 1.6 | 0.9 | 1 |
| `pack-pluggy` | 1.8 | 1.1 | 1.3 |
| `pack-redux` | 1.3 | 0.7 | 0.7 |
| `pack-semver` | 1.9 | 1.1 | 1.1 |
| `pack-tenacity` | 1.2 | 1.3 | 1.1 |
| `pack-zoxide` | 1.3 | 0.9 | 0.9 |

## Every item: tokens from the cache in percent

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 59.9403 | 4.77853 | 0 |
| `pack-chi` | 61.8853 | 4.98679 | 0 |
| `pack-express` | 58.7042 | 4.9515 | 0 |
| `pack-flask` | 53.2139 | 4.9099 | 0 |
| `pack-httpx` | 62.3121 | 44.0439 | 46.9499 |
| `pack-itsdangerous` | 58.6335 | 4.7682 | 0 |
| `pack-koa` | 62.8815 | 9.8727 | 0 |
| `pack-mux` | 61.3168 | 0 | 0 |
| `pack-pluggy` | 57.2459 | 6.61631 | 11.5279 |
| `pack-redux` | 59.308 | 0 | 0 |
| `pack-semver` | 65.5102 | 4.94958 | 4.96933 |
| `pack-tenacity` | 59.1363 | 16.4058 | 4.9487 |
| `pack-zoxide` | 56.8044 | 0 | 0 |

## Every item: tokens from the cache after the first request in percent

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | no data | no data | no data |
| `pack-chi` | no data | no data | no data |
| `pack-express` | no data | no data | no data |
| `pack-flask` | no data | no data | no data |
| `pack-httpx` | 91.5682 | 96.1932 | 95.8789 |
| `pack-itsdangerous` | no data | no data | no data |
| `pack-koa` | no data | no data | no data |
| `pack-mux` | no data | no data | no data |
| `pack-pluggy` | 92.0234 | 98.3472 | 98.126 |
| `pack-redux` | no data | no data | no data |
| `pack-semver` | no data | no data | no data |
| `pack-tenacity` | 91.9592 | 95.1284 | 97.9729 |
| `pack-zoxide` | no data | no data | no data |

## Every item: cache breaks

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 0 | 0 | 0 |
| `pack-chi` | 0 | 0 | 0 |
| `pack-express` | 0 | 0 | 0 |
| `pack-flask` | 0 | 0 | 0 |
| `pack-httpx` | 0 | 0 | 0 |
| `pack-itsdangerous` | 0 | 0 | 0 |
| `pack-koa` | 0 | 0 | 0 |
| `pack-mux` | 0 | 0 | 0 |
| `pack-pluggy` | 0 | 0 | 0 |
| `pack-redux` | 0 | 0 | 0 |
| `pack-semver` | 0 | 0 | 0 |
| `pack-tenacity` | 0 | 0 | 0 |
| `pack-zoxide` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | no data | no data | no data |
| `pack-chi` | no data | no data | no data |
| `pack-express` | no data | no data | no data |
| `pack-flask` | no data | no data | no data |
| `pack-httpx` | no data | no data | no data |
| `pack-itsdangerous` | no data | no data | no data |
| `pack-koa` | no data | no data | no data |
| `pack-mux` | no data | no data | no data |
| `pack-pluggy` | no data | no data | no data |
| `pack-redux` | no data | no data | no data |
| `pack-semver` | no data | no data | no data |
| `pack-tenacity` | no data | no data | no data |
| `pack-zoxide` | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 100 | 100 | 100 |
| `pack-chi` | 100 | 100 | 100 |
| `pack-express` | 100 | 100 | 100 |
| `pack-flask` | 100 | 100 | 100 |
| `pack-httpx` | 100 | 100 | 100 |
| `pack-itsdangerous` | 100 | 100 | 100 |
| `pack-koa` | 100 | 100 | 100 |
| `pack-mux` | 100 | 100 | 100 |
| `pack-pluggy` | 100 | 100 | 100 |
| `pack-redux` | 100 | 100 | 100 |
| `pack-semver` | 100 | 100 | 100 |
| `pack-tenacity` | 100 | 100 | 100 |
| `pack-zoxide` | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 0 | 0 | 0 |
| `pack-chi` | 0 | 0 | 0 |
| `pack-express` | 0 | 0 | 0 |
| `pack-flask` | 0 | 0 | 0 |
| `pack-httpx` | 0 | 0 | 0 |
| `pack-itsdangerous` | 0 | 0 | 0 |
| `pack-koa` | 0 | 0 | 0 |
| `pack-mux` | 0 | 0 | 0 |
| `pack-pluggy` | 0 | 0 | 0 |
| `pack-redux` | 0 | 0 | 0 |
| `pack-semver` | 0 | 0 | 0 |
| `pack-tenacity` | 0 | 0 | 0 |
| `pack-zoxide` | 0 | 0 | 0 |

## Every item: time to the first answer in ms

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 7,032 | 4,118 | 3,326 |
| `pack-chi` | 6,369 | 3,675 | 3,202 |
| `pack-express` | 6,716 | 4,177 | 3,731 |
| `pack-flask` | 6,015 | 3,964 | 3,628 |
| `pack-httpx` | 10,104 | 8,761 | 8,268 |
| `pack-itsdangerous` | 8,560 | 3,579 | 3,051 |
| `pack-koa` | 7,565 | 4,557 | 3,506 |
| `pack-mux` | 6,359 | 3,782 | 3,445 |
| `pack-pluggy` | 9,197 | 4,044 | 6,138 |
| `pack-redux` | 5,997 | 2,614 | 2,520 |
| `pack-semver` | 8,690 | 4,606 | 4,617 |
| `pack-tenacity` | 7,260 | 3,694 | 3,563 |
| `pack-zoxide` | 6,931 | 3,113 | 3,077 |

## Every item: time in tools in ms

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 101.3 | 6.5 | 0 |
| `pack-chi` | 66.9 | 4.2 | 0 |
| `pack-express` | 152.1 | 4.3 | 0 |
| `pack-flask` | 225.2 | 20.9 | 0 |
| `pack-httpx` | 263.9 | 164.1 | 303.5 |
| `pack-itsdangerous` | 146.9 | 3.5 | 0 |
| `pack-koa` | 115.8 | 23.7 | 0 |
| `pack-mux` | 87.4 | 0 | 0 |
| `pack-pluggy` | 69.5 | 41.4 | 19 |
| `pack-redux` | 80.2 | 0 | 0 |
| `pack-semver` | 156.4 | 7.2 | 14.3 |
| `pack-tenacity` | 107.111 | 30 | 7.22222 |
| `pack-zoxide` | 72.4 | 0 | 0 |

## Every item: steps

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 2.8 | 1.1 | 1 |
| `pack-chi` | 2.9 | 1.1 | 1 |
| `pack-express` | 2.6 | 1.1 | 1 |
| `pack-flask` | 2.4 | 1.1 | 1 |
| `pack-httpx` | 3.2 | 2.1 | 2.4 |
| `pack-itsdangerous` | 3 | 1.1 | 1 |
| `pack-koa` | 3 | 1.2 | 1 |
| `pack-mux` | 2.9 | 1 | 1 |
| `pack-pluggy` | 2.9 | 1.2 | 1.3 |
| `pack-redux` | 2.7 | 1 | 1 |
| `pack-semver` | 3.4 | 1.1 | 1.1 |
| `pack-tenacity` | 2.8 | 1.4 | 1.1 |
| `pack-zoxide` | 2.6 | 1 | 1 |

## Every item: tool calls

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 1.8 | 0.1 | 0 |
| `pack-chi` | 2 | 0.1 | 0 |
| `pack-express` | 1.6 | 0.1 | 0 |
| `pack-flask` | 1.4 | 0.1 | 0 |
| `pack-httpx` | 2.2 | 1.1 | 1.4 |
| `pack-itsdangerous` | 2.1 | 0.1 | 0 |
| `pack-koa` | 2 | 0.2 | 0 |
| `pack-mux` | 1.9 | 0 | 0 |
| `pack-pluggy` | 1.9 | 0.2 | 0.3 |
| `pack-redux` | 1.7 | 0 | 0 |
| `pack-semver` | 2.4 | 0.1 | 0.1 |
| `pack-tenacity` | 1.8 | 0.4 | 0.1 |
| `pack-zoxide` | 1.6 | 0 | 0 |

## Every item: commands that asked the internet

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 0 | 0 | 0 |
| `pack-chi` | 0 | 0 | 0 |
| `pack-express` | 0 | 0 | 0 |
| `pack-flask` | 0 | 0 | 0 |
| `pack-httpx` | 0 | 0 | 0.3 |
| `pack-itsdangerous` | 0 | 0 | 0 |
| `pack-koa` | 0 | 0 | 0 |
| `pack-mux` | 0 | 0 | 0 |
| `pack-pluggy` | 0 | 0 | 0 |
| `pack-redux` | 0 | 0 | 0 |
| `pack-semver` | 0 | 0 | 0 |
| `pack-tenacity` | 0 | 0 | 0 |
| `pack-zoxide` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 21,380 | 36,832 | 36,493 |
| `pack-chi` | 21,244 | 124,187 | 124,370 |
| `pack-express` | 18,813 | 42,498 | 42,433 |
| `pack-flask` | 21,153 | 31,509 | 31,394 |
| `pack-httpx` | 21,366 | 32,637 | 33,286 |
| `pack-itsdangerous` | 24,652 | 33,047 | 32,810 |
| `pack-koa` | 20,466 | 38,221 | 38,046 |
| `pack-mux` | 20,547 | 45,858 | 45,858 |
| `pack-pluggy` | 22,280 | 45,638 | 45,920 |
| `pack-redux` | 20,189 | 38,265 | 38,299 |
| `pack-semver` | 23,494 | 46,783 | 46,746 |
| `pack-tenacity` | 21,357 | 49,328 | 48,771 |
| `pack-zoxide` | 20,802 | 34,258 | 34,258 |

## Every item: cached input tokens

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 33,266 | 3,659 | 0 |
| `pack-chi` | 35,328 | 12,421 | 0 |
| `pack-express` | 28,560 | 4,242 | 0 |
| `pack-flask` | 25,773 | 3,136 | 0 |
| `pack-httpx` | 43,384 | 34,649 | 45,087 |
| `pack-itsdangerous` | 40,341 | 3,274 | 0 |
| `pack-koa` | 37,584 | 7,623 | 0 |
| `pack-mux` | 34,591 | 0 | 0 |
| `pack-pluggy` | 37,458 | 9,211 | 13,833 |
| `pack-redux` | 31,207 | 0 | 0 |
| `pack-semver` | 47,784 | 4,678 | 4,666 |
| `pack-tenacity` | 33,667 | 19,818 | 4,877 |
| `pack-zoxide` | 29,036 | 0 | 0 |

## Every item: output tokens

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 730 | 658.1 | 649 |
| `pack-chi` | 567.9 | 465 | 451.5 |
| `pack-express` | 622.7 | 554.5 | 562.1 |
| `pack-flask` | 459.3 | 518.9 | 497.6 |
| `pack-httpx` | 1,113 | 1,048 | 1,311 |
| `pack-itsdangerous` | 1,084 | 765.2 | 720.7 |
| `pack-koa` | 779 | 686.3 | 680.9 |
| `pack-mux` | 597.1 | 620.8 | 547.6 |
| `pack-pluggy` | 985.8 | 902.8 | 878.9 |
| `pack-redux` | 565.6 | 366.1 | 388.2 |
| `pack-semver` | 875.1 | 702 | 703.7 |
| `pack-tenacity` | 774.6 | 812.1 | 708.6 |
| `pack-zoxide` | 639.2 | 531.5 | 537.6 |

## Every item: thinking tokens

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 176.5 | 294.6 | 281 |
| `pack-chi` | 118.9 | 197.8 | 210.6 |
| `pack-express` | 194.3 | 297.6 | 298.4 |
| `pack-flask` | 121.6 | 247.6 | 258 |
| `pack-httpx` | 386.1 | 422.5 | 557 |
| `pack-itsdangerous` | 266.2 | 263.5 | 249.8 |
| `pack-koa` | 169.2 | 279.1 | 301.2 |
| `pack-mux` | 173.9 | 321.4 | 258.3 |
| `pack-pluggy` | 332.9 | 492 | 468.6 |
| `pack-redux` | 152.3 | 176.6 | 166.7 |
| `pack-semver` | 217.1 | 364.2 | 380.4 |
| `pack-tenacity` | 173.8 | 360.9 | 313.8 |
| `pack-zoxide` | 182.9 | 225.1 | 239.2 |

## Every item: right answer

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-chi` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-express` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-flask` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-httpx` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-itsdangerous` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-koa` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-mux` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-pluggy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-redux` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-semver` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-tenacity` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-zoxide` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: answer names the fact

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-chi` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-express` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-flask` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-httpx` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-itsdangerous` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-koa` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-mux` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-pluggy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-redux` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-semver` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-tenacity` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-zoxide` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: nothing false beside the answer

| Item | agent-alone | yek-packed | cat-packed |
|---|---|---|---|
| `pack-bigcache` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-chi` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-express` | 10 of 10 | 10 of 10 | 9 of 10 |
| `pack-flask` | 10 of 10 | 9 of 10 | 10 of 10 |
| `pack-httpx` | 10 of 10 | 9 of 10 | 10 of 10 |
| `pack-itsdangerous` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-koa` | 9 of 10 | 10 of 10 | 9 of 10 |
| `pack-mux` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-pluggy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-redux` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-semver` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-tenacity` | 10 of 10 | 10 of 10 | 10 of 10 |
| `pack-zoxide` | 10 of 10 | 9 of 10 | 9 of 10 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
