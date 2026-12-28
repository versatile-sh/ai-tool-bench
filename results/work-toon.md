# Working from data that TOON made shorter: the data is pasted

**The idea.** Hand over the same data as the JSON that its program wrote, as TOON, and as JSON without spaces, and ask the same question.

**Question.** When somebody hands structured data to an agent and asks about it, does TOON in place of JSON save money, and is the answer as often right?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 questions and small jobs about one file of data each, in five wordings |
| **Runs** | 10 per job and side, 390 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | In 9 of the 13 files one value was changed for this test, together with everything that depends on it, so an answer from memory is wrong. The other four are unchanged. Three of their questions ask for something that is newer than 15 October 2026, and one for the score of a football match at half-time. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen files of data from 13 projects, one job in each, with one agent, one model and one effort. TOON promises its gain for tables: four files are one flat table, three hold tables inside other data, and six are nested and give no table of more than one row, so the mean over all jobs depends on this mix. The JSON stands as its project stores it, with line breaks and spaces. A program that already sends JSON without spaces can save less, and the third side shows how much less. The files have between 3,000 and 67,000 characters. Every question asks for one value, and none asks the agent to write or change data. The answer to one short question is a small part of the bill, so a longer talk about the same data can save more or less. Six more jobs were recorded and count nowhere, because the value that we had changed in them contradicts a public one; work-toon-with-withdrawn is the first recording with them. Version tested: TOON 4.4.0. The computer was busy at times: all times of 1 of 130 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 10 of 130 rounds, because the processors were at work right before. Everything else of these rounds counts. 12 of 390 sessions found their whole text in the cache (json 12). They are counted at the price of storing it. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| json (the reference) | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 130 of 130 (100.0%, interval 97.1% to 100.0%) | 1.4739 | the reference | 54,440 | the reference | 46,776 | the reference | 12,599 | the reference | 34,311 | the reference | 6,578 | the reference | 14.1 | the reference | 12.9 | the reference | 1.625 | the reference | no data | no data | 0 | the reference | no data | no data | 97.69 | the reference | 0.5 | the reference | 33,807 | the reference | 632.222 | the reference | 14.1 | the reference | 1.1 | the reference | 1.5 | the reference | 354,276 | the reference | 27,617 | the reference | 5,410 | the reference | 2,521 | the reference |
| toon | right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | 1.2693 | -11.2% (-35.3% to -4.7%) | 53,838 | -0.6% (-5.4% to +4.1%) | 46,461 | -0.8% (-6.4% to +4.5%) | 12,283 | -2.4% (-4.7% to +1.6%) | 34,336 | 0.0% (-8.0% to +7.4%) | 6,516 | -0.6% (-7.4% to +4.8%) | 13.9 | -1.1% (-2.6% to 0.0%) | 12.2 | -6.7% (-18.5% to +0.2%) | 1.222 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 97.69 | 0.0% (0.0% to 0.0%) | 1 | none in most jobs | 34,857 | +2.4% (-2.5% to +7.4%) | 520 | none in most jobs | 13.9 | -1.1% (-2.6% to 0.0%) | 0.9 | none in most jobs | 1.1 | none in most jobs | 303,505 | -11.3% (-35.9% to -4.8%) | 20,685 | none in most jobs | 5,322 | -1.9% (-9.9% to +5.9%) | 2,617 | +1.3% (-8.6% to +10.9%) |
| compact-json | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | 1.3606 | -6.7% (-10.4% to -4.2%) | 50,206 | -3.6% (-17.7% to +4.4%) | 43,549 | -2.8% (-14.1% to +7.1%) | 10,896 | -10.1% (-39.5% to -2.2%) | 32,780 | +0.2% (-10.4% to +15.2%) | 6,473 | -0.8% (-12.7% to +5.7%) | 13.1 | -5.0% (-9.8% to +1.4%) | 12 | -3.8% (-20.7% to +8.4%) | 0.3793 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 97.69 | 0.0% (0.0% to 0.0%) | 1 | none in most jobs | 34,608 | +1.8% (-3.2% to +8.1%) | 5.75 | none in most jobs | 13.1 | -5.0% (-9.8% to +1.4%) | 0.1 | none in most jobs | 0 | none in most jobs | 327,423 | -6.4% (-9.5% to -4.1%) | 2,350 | none in most jobs | 5,077 | -0.7% (-12.0% to +14.0%) | 2,543 | +2.7% (-8.5% to +26.6%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, json. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### toon vs json

**Main question**, named before the recording.

**Thesis.** Work from TOON costs less than work from the JSON that the program wrote.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference -0.8 points, 95% interval -4.2 to +2.1: held on these jobs; the largest loss in one project: trivy-data, 10 of 10 right with json and 9 of 10 with toon
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference -1.5 points, 95% interval -5.4 to +1.4: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -11.2%; 95% interval: -35.3% to -4.7%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: -11.3% (-35.9% to -4.8%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -0.8% (-6.4% to +4.5%), not proven
- requests: -1.1% (-2.6% to 0.0%), not proven
- output tokens: -1.9% (-9.9% to +5.9%), not proven
- thinking tokens: +1.3% (-8.6% to +10.9%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -4.7%).

**What this test could have seen on cost in dollars:** a real change of -19.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### compact-json vs json

**Second question.**

**Thesis.** Work from JSON without spaces costs less than work from the JSON that the program wrote.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference -1.5 points, 95% interval -5.4 to +1.4: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -6.7%; 95% interval: -10.4% to -4.2%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: -6.4% (-9.5% to -4.1%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -2.8% (-14.1% to +7.1%), not proven
- requests: -5.0% (-9.8% to +1.4%), not proven
- output tokens: -0.7% (-12.0% to +14.0%), not proven
- thinking tokens: +2.7% (-8.5% to +26.6%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0005

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -4.2%).

**What this test could have seen on cost in dollars:** a real change of -6.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### toon vs compact-json

**Second question.**

**Thesis.** Work from TOON costs less than work from JSON without spaces.

**Verdict: saving not proven.**

**Quality first**

- right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference -0.8 points, 95% interval -4.2 to +2.1: held on these jobs; the largest loss in one project: trivy-data, 10 of 10 right with compact-json and 9 of 10 with toon
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%), against 128 of 130 (98.5%, interval 94.6% to 99.6%); difference 0.0 points, 95% interval -3.5 to +3.5: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -4.9%; 95% interval: -27.4% to +1.3%
- better in 5 items, worse in 4, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 1.0000

**Evidence against it, or that weakens it**

- 4 of 13 items changed by less than that; the median change is -0.2%
- time waiting for the model in ms: +2.1% (-7.1% to +15.4%), not proven
- requests: +4.1% (-2.6% to +43.8%), not proven
- fresh input tokens: -5.3% (-36.4% to +0.5%), not proven
- output tokens: -1.1% (-13.7% to +12.2%), not proven
- thinking tokens: -1.4% (-20.4% to +12.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2791 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -17.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| toon vs json | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 129 of 130 (99.2%, interval 95.8% to 99.9%) | -0.8 points, 95% interval -4.2 to +2.1 | 0 / 1 / 12 | 1.0000 | **held on these jobs** |
| toon vs json | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| toon vs json | nothing false beside the answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 128 of 130 (98.5%, interval 94.6% to 99.6%) | -1.5 points, 95% interval -5.4 to +1.4 | 0 / 2 / 11 | 0.5000 | **not asked** |
| compact-json vs json | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| compact-json vs json | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| compact-json vs json | nothing false beside the answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 128 of 130 (98.5%, interval 94.6% to 99.6%) | -1.5 points, 95% interval -5.4 to +1.4 | 0 / 2 / 11 | 0.5000 | **not asked** |
| toon vs compact-json | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 129 of 130 (99.2%, interval 95.8% to 99.9%) | -0.8 points, 95% interval -4.2 to +2.1 | 0 / 1 / 12 | 1.0000 | **held on these jobs** |
| toon vs compact-json | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| toon vs compact-json | nothing false beside the answer | 128 of 130 (98.5%, interval 94.6% to 99.6%) | 128 of 130 (98.5%, interval 94.6% to 99.6%) | 0.0 points, 95% interval -3.5 to +3.5 | 1 / 1 / 11 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| toon vs json | cost in dollars | 1.4739 | 1.2693 | -13.9% | -5.8% | -11.2% | -35.3% to -4.7% | 13 / 0 / 0 | 0.0002 | 0 | cheaper |
| toon vs json | total time in ms | 54,440 | 53,838 | -1.1% | -2.1% | -0.6% | -5.4% to +4.1% | 7 / 6 / 0 | 1.0000 | 0 | not asked |
| toon vs json | time waiting for the model in ms | 46,776 | 46,461 | -0.7% | +1.7% | -0.8% | -6.4% to +4.5% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| toon vs json | time waiting for the first token in ms | 12,599 | 12,283 | -2.5% | -4.0% | -2.4% | -4.7% to +1.6% | 8 / 2 / 3 | 0.1094 | 0 | not asked |
| toon vs json | time of the model at work in ms | 34,311 | 34,336 | +0.1% | +3.0% | 0.0% | -8.0% to +7.4% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| toon vs json | rest of the time in ms | 6,578 | 6,516 | -0.9% | -0.6% | -0.6% | -7.4% to +4.8% | 6 / 5 / 2 | 1.0000 | 0 | not asked |
| toon vs json | requests | 14.1 | 13.9 | -1.4% | 0.0% | -1.1% | -2.6% to 0.0% | 2 / 0 / 11 | 0.5000 | 0 | not proven |
| toon vs json | reasoning calls | 12.9 | 12.2 | -5.4% | 0.0% | -6.7% | -18.5% to +0.2% | 5 / 1 / 7 | 0.2188 | 0 | not asked |
| toon vs json | tokens from the cache in percent | 1.625 | 1.222 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs json | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| toon vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs json | facts kept in the answer in percent | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| toon vs json | wrong statements in the answer | 0.5 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs json | time to the first answer in ms | 33,807 | 34,857 | +3.1% | +4.5% | +2.4% | -2.5% to +7.4% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| toon vs json | time in tools in ms | 632.222 | 520 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| toon vs json | steps | 14.1 | 13.9 | -1.4% | 0.0% | -1.1% | -2.6% to 0.0% | 2 / 0 / 11 | 0.5000 | 0 | not asked |
| toon vs json | tool calls | 1.1 | 0.9 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs json | commands that asked the internet | 1.5 | 1.1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| toon vs json | fresh input tokens | 354,276 | 303,505 | -14.3% | -5.5% | -11.3% | -35.9% to -4.8% | 13 / 0 / 0 | 0.0002 | 0 | fewer fresh input tokens |
| toon vs json | cached input tokens | 27,617 | 20,685 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs json | output tokens | 5,410 | 5,322 | -1.6% | -0.5% | -1.9% | -9.9% to +5.9% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| toon vs json | thinking tokens | 2,521 | 2,617 | +3.8% | +0.8% | +1.3% | -8.6% to +10.9% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| compact-json vs json | cost in dollars | 1.4739 | 1.3606 | -7.7% | -3.9% | -6.7% | -10.4% to -4.2% | 13 / 0 / 0 | 0.0002 | 0 | cheaper |
| compact-json vs json | total time in ms | 54,440 | 50,206 | -7.8% | -0.3% | -3.6% | -17.7% to +4.4% | 5 / 5 / 3 | 1.0000 | 0 | not asked |
| compact-json vs json | time waiting for the model in ms | 46,776 | 43,549 | -6.9% | -0.7% | -2.8% | -14.1% to +7.1% | 6 / 4 / 3 | 0.7539 | 0 | not proven |
| compact-json vs json | time waiting for the first token in ms | 12,599 | 10,896 | -13.5% | -5.0% | -10.1% | -39.5% to -2.2% | 9 / 1 / 3 | 0.0215 | 0 | not asked |
| compact-json vs json | time of the model at work in ms | 34,311 | 32,780 | -4.5% | -1.8% | +0.2% | -10.4% to +15.2% | 8 / 5 / 0 | 0.5811 | 0 | not asked |
| compact-json vs json | rest of the time in ms | 6,578 | 6,473 | -1.6% | -0.7% | -0.8% | -12.7% to +5.7% | 6 / 5 / 2 | 1.0000 | 0 | not asked |
| compact-json vs json | requests | 14.1 | 13.1 | -7.1% | 0.0% | -5.0% | -9.8% to +1.4% | 1 / 0 / 12 | 1.0000 | 0 | not proven |
| compact-json vs json | reasoning calls | 12.9 | 12 | -7.0% | 0.0% | -3.8% | -20.7% to +8.4% | 4 / 3 / 6 | 1.0000 | 0 | not asked |
| compact-json vs json | tokens from the cache in percent | 1.625 | 0.3793 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| compact-json vs json | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| compact-json vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| compact-json vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| compact-json vs json | facts kept in the answer in percent | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| compact-json vs json | wrong statements in the answer | 0.5 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| compact-json vs json | time to the first answer in ms | 33,807 | 34,608 | +2.4% | +2.8% | +1.8% | -3.2% to +8.1% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| compact-json vs json | time in tools in ms | 632.222 | 5.75 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| compact-json vs json | steps | 14.1 | 13.1 | -7.1% | 0.0% | -5.0% | -9.8% to +1.4% | 1 / 0 / 12 | 1.0000 | 0 | not asked |
| compact-json vs json | tool calls | 1.1 | 0.1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| compact-json vs json | commands that asked the internet | 1.5 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| compact-json vs json | fresh input tokens | 354,276 | 327,423 | -7.6% | -4.2% | -6.4% | -9.5% to -4.1% | 13 / 0 / 0 | 0.0002 | 0 | fewer fresh input tokens |
| compact-json vs json | cached input tokens | 27,617 | 2,350 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| compact-json vs json | output tokens | 5,410 | 5,077 | -6.2% | -1.6% | -0.7% | -12.0% to +14.0% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| compact-json vs json | thinking tokens | 2,521 | 2,543 | +0.8% | -1.6% | +2.7% | -8.5% to +26.6% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| toon vs compact-json | cost in dollars | 1.3606 | 1.2693 | -6.7% | -0.2% | -4.9% | -27.4% to +1.3% | 5 / 4 / 4 | 1.0000 | 0 | not proven |
| toon vs compact-json | total time in ms | 50,206 | 53,838 | +7.2% | -1.7% | +3.2% | -4.5% to +18.6% | 7 / 5 / 1 | 0.7744 | 0 | not asked |
| toon vs compact-json | time waiting for the model in ms | 43,549 | 46,461 | +6.7% | 0.0% | +2.1% | -7.1% to +15.4% | 6 / 5 / 2 | 1.0000 | 0 | not proven |
| toon vs compact-json | time waiting for the first token in ms | 10,896 | 12,283 | +12.7% | +3.5% | +8.7% | -0.2% to +52.3% | 4 / 8 / 1 | 0.3877 | 0 | not asked |
| toon vs compact-json | time of the model at work in ms | 32,780 | 34,336 | +4.7% | -1.9% | -0.2% | -14.4% to +12.6% | 7 / 6 / 0 | 1.0000 | 0 | not asked |
| toon vs compact-json | rest of the time in ms | 6,473 | 6,516 | +0.7% | -1.4% | +0.1% | -5.1% to +8.5% | 7 / 5 / 1 | 0.7744 | 0 | not asked |
| toon vs compact-json | requests | 13.1 | 13.9 | +6.1% | 0.0% | +4.1% | -2.6% to +43.8% | 1 / 1 / 11 | 1.0000 | 0 | not proven |
| toon vs compact-json | reasoning calls | 12 | 12.2 | +1.7% | 0.0% | -2.9% | -18.9% to +15.2% | 4 / 2 / 7 | 0.6875 | 0 | not asked |
| toon vs compact-json | tokens from the cache in percent | 0.3793 | 1.222 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs compact-json | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs compact-json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| toon vs compact-json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs compact-json | facts kept in the answer in percent | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| toon vs compact-json | wrong statements in the answer | 1 | 1 | 0.0% | 0.0% | -2.9% | -53.1% to +104.5% | 3 / 3 / 7 | 1.0000 | 0 | not asked |
| toon vs compact-json | time to the first answer in ms | 34,608 | 34,857 | +0.7% | -0.5% | +0.7% | -6.3% to +8.2% | 6 / 4 / 3 | 0.7539 | 0 | not asked |
| toon vs compact-json | time in tools in ms | 5.75 | 520 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs compact-json | steps | 13.1 | 13.9 | +6.1% | 0.0% | +4.1% | -2.6% to +43.8% | 1 / 1 / 11 | 1.0000 | 0 | not asked |
| toon vs compact-json | tool calls | 0.1 | 0.9 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs compact-json | commands that asked the internet | 0 | 1.1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| toon vs compact-json | fresh input tokens | 327,423 | 303,505 | -7.3% | +0.2% | -5.3% | -36.4% to +0.5% | 5 / 3 / 5 | 0.7266 | 0 | not proven |
| toon vs compact-json | cached input tokens | 2,350 | 20,685 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs compact-json | output tokens | 5,077 | 5,322 | +4.8% | -4.4% | -1.1% | -13.7% to +12.2% | 8 / 5 / 0 | 0.5811 | 0 | not proven |
| toon vs compact-json | thinking tokens | 2,543 | 2,617 | +2.9% | 0.0% | -1.4% | -20.4% to +12.0% | 6 / 6 / 1 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: toon vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.4739 | 1.2693 | -13.9% | -11.2% | -35.3% to -4.7% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 54,440 | 53,838 | -1.1% | -0.6% | -5.4% to +4.1% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 46,776 | 46,461 | -0.7% | -0.8% | -6.4% to +4.5% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 12,599 | 12,283 | -2.5% | -2.4% | -4.7% to +1.6% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 34,311 | 34,336 | +0.1% | 0.0% | -8.0% to +7.4% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,578 | 6,516 | -0.9% | -0.6% | -7.4% to +4.8% | not asked | not measured |
| toon | requests | 13 | 13 | 14.1 | 13.9 | -1.4% | -1.1% | -2.6% to 0.0% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 12.9 | 12.2 | -5.4% | -6.7% | -18.5% to +0.2% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 1.625 | 1.222 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 0.5 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | time to the first answer in ms | 13 | 13 | 33,807 | 34,857 | +3.1% | +2.4% | -2.5% to +7.4% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 632.222 | 520 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 14.1 | 13.9 | -1.4% | -1.1% | -2.6% to 0.0% | not asked | not measured |
| toon | tool calls | 13 | 13 | 1.1 | 0.9 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 1.5 | 1.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 354,276 | 303,505 | -14.3% | -11.3% | -35.9% to -4.8% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 27,617 | 20,685 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,410 | 5,322 | -1.6% | -1.9% | -9.9% to +5.9% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,521 | 2,617 | +3.8% | +1.3% | -8.6% to +10.9% | not proven | not measured |

## By group: compact-json vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.4739 | 1.3606 | -7.7% | -6.7% | -10.4% to -4.2% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 54,440 | 50,206 | -7.8% | -3.6% | -17.7% to +4.4% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 46,776 | 43,549 | -6.9% | -2.8% | -14.1% to +7.1% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 12,599 | 10,896 | -13.5% | -10.1% | -39.5% to -2.2% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 34,311 | 32,780 | -4.5% | +0.2% | -10.4% to +15.2% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,578 | 6,473 | -1.6% | -0.8% | -12.7% to +5.7% | not asked | not measured |
| toon | requests | 13 | 13 | 14.1 | 13.1 | -7.1% | -5.0% | -9.8% to +1.4% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 12.9 | 12 | -7.0% | -3.8% | -20.7% to +8.4% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 1.625 | 0.3793 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 0.5 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | time to the first answer in ms | 13 | 13 | 33,807 | 34,608 | +2.4% | +1.8% | -3.2% to +8.1% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 632.222 | 5.75 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 14.1 | 13.1 | -7.1% | -5.0% | -9.8% to +1.4% | not asked | not measured |
| toon | tool calls | 13 | 13 | 1.1 | 0.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 1.5 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 354,276 | 327,423 | -7.6% | -6.4% | -9.5% to -4.1% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 27,617 | 2,350 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,410 | 5,077 | -6.2% | -0.7% | -12.0% to +14.0% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,521 | 2,543 | +0.8% | +2.7% | -8.5% to +26.6% | not proven | not measured |

## By group: toon vs compact-json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.3606 | 1.2693 | -6.7% | -4.9% | -27.4% to +1.3% | not proven | not measured |
| toon | total time in ms | 13 | 13 | 50,206 | 53,838 | +7.2% | +3.2% | -4.5% to +18.6% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 43,549 | 46,461 | +6.7% | +2.1% | -7.1% to +15.4% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 10,896 | 12,283 | +12.7% | +8.7% | -0.2% to +52.3% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 32,780 | 34,336 | +4.7% | -0.2% | -14.4% to +12.6% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,473 | 6,516 | +0.7% | +0.1% | -5.1% to +8.5% | not asked | not measured |
| toon | requests | 13 | 13 | 13.1 | 13.9 | +6.1% | +4.1% | -2.6% to +43.8% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 12 | 12.2 | +1.7% | -2.9% | -18.9% to +15.2% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 0.3793 | 1.222 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 1 | 1 | 0.0% | -2.9% | -53.1% to +104.5% | not asked | not measured |
| toon | time to the first answer in ms | 13 | 13 | 34,608 | 34,857 | +0.7% | +0.7% | -6.3% to +8.2% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 5.75 | 520 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 13.1 | 13.9 | +6.1% | +4.1% | -2.6% to +43.8% | not asked | not measured |
| toon | tool calls | 13 | 13 | 0.1 | 0.9 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 0 | 1.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 327,423 | 303,505 | -7.3% | -5.3% | -36.4% to +0.5% | not proven | not measured |
| toon | cached input tokens | 13 | 13 | 2,350 | 20,685 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,077 | 5,322 | +4.8% | -1.1% | -13.7% to +12.2% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,543 | 2,617 | +2.9% | -1.4% | -20.4% to +12.0% | not proven | not measured |

## Every item: cost in dollars

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0.102023 | 0.0858848 | 0.0930788 |
| `data-energy` | 0.0789786 | 0.0743926 | 0.0771626 |
| `data-kubernetes` | 0.0946626 | 0.0927316 | 0.0914056 |
| `data-mdn` | 0.0915934 | 0.0885914 | 0.0873154 |
| `data-octokit` | 0.0935146 | 0.0903716 | 0.0902126 |
| `data-otel` | 0.0785744 | 0.0767484 | 0.0768854 |
| `data-penguins` | 0.226943 | 0.111783 | 0.195239 |
| `data-cyclonedx-2` | 0.142001 | 0.125706 | 0.127956 |
| `data-nodeabi-2` | 0.0940216 | 0.0806326 | 0.0903236 |
| `data-trivy-2` | 0.1027 | 0.0994268 | 0.0998998 |
| `data-advisory-2` | 0.108066 | 0.100396 | 0.0913364 |
| `data-football-2` | 0.158798 | 0.143808 | 0.141631 |
| `data-vscode` | 0.102034 | 0.098784 | 0.0981972 |

## Every item: total time in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 2,211 | 2,159 | 2,277 |
| `data-energy` | 2,912 | 2,593 | 2,686 |
| `data-kubernetes` | 5,932 | 6,592 | 5,517 |
| `data-mdn` | 4,424 | 4,782 | 3,962 |
| `data-octokit` | 2,309 | 2,391 | 2,333 |
| `data-otel` | 4,471 | 4,244 | 4,432 |
| `data-penguins` | 2,979 | 2,893 | 3,585 |
| `data-cyclonedx-2` | 4,782 | 4,880 | 5,231 |
| `data-nodeabi-2` | 2,534 | 2,481 | 2,525 |
| `data-trivy-2` | 4,929 | 5,247 | 5,682 |
| `data-advisory-2` | 10,584 | 9,398 | 6,031 |
| `data-football-2` | 2,369 | 2,598 | 2,372 |
| `data-vscode` | 4,006 | 3,580 | 3,572 |

## Every item: time waiting for the model in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 1,624 | 1,460 | 1,702 |
| `data-energy` | 2,431 | 2,117 | 2,213 |
| `data-kubernetes` | 5,394 | 6,043 | 4,939 |
| `data-mdn` | 3,932 | 4,278 | 3,470 |
| `data-octokit` | 1,802 | 1,885 | 1,789 |
| `data-otel` | 4,006 | 3,754 | 3,871 |
| `data-penguins` | 2,257 | 2,296 | 3,070 |
| `data-cyclonedx-2` | 4,336 | 4,442 | 4,789 |
| `data-nodeabi-2` | 2,004 | 2,016 | 2,012 |
| `data-trivy-2` | 4,462 | 4,784 | 5,196 |
| `data-advisory-2` | 9,126 | 8,260 | 5,525 |
| `data-football-2` | 1,878 | 2,029 | 1,876 |
| `data-vscode` | 3,525 | 3,097 | 3,097 |

## Every item: time waiting for the first token in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 993.1 | 945.1 | 991.3 |
| `data-energy` | 807.4 | 754.5 | 751.9 |
| `data-kubernetes` | 905.1 | 907.1 | 880.2 |
| `data-mdn` | 1,020 | 1,023 | 895.5 |
| `data-octokit` | 1,007 | 952.889 | 1,004 |
| `data-otel` | 884.3 | 833.3 | 805.4 |
| `data-penguins` | 945.3 | 945.6 | 897.8 |
| `data-cyclonedx-2` | 889.5 | 986.4 | 830.2 |
| `data-nodeabi-2` | 690.7 | 663.1 | 723.5 |
| `data-trivy-2` | 733.5 | 722 | 731.9 |
| `data-advisory-2` | 2,080 | 1,976 | 892 |
| `data-football-2` | 754.5 | 765.7 | 729.3 |
| `data-vscode` | 888 | 808 | 762.3 |

## Every item: time of the model at work in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 646.2 | 534.5 | 727.3 |
| `data-energy` | 1,636 | 1,369 | 1,470 |
| `data-kubernetes` | 4,499 | 5,146 | 4,068 |
| `data-mdn` | 2,928 | 3,274 | 2,589 |
| `data-octokit` | 821.111 | 962.556 | 806.556 |
| `data-otel` | 3,129 | 2,928 | 3,076 |
| `data-penguins` | 1,330 | 1,370 | 2,188 |
| `data-cyclonedx-2` | 3,451 | 3,464 | 3,963 |
| `data-nodeabi-2` | 1,320 | 1,360 | 1,293 |
| `data-trivy-2` | 3,737 | 4,066 | 4,470 |
| `data-advisory-2` | 7,052 | 6,289 | 4,644 |
| `data-football-2` | 1,125 | 1,283 | 1,151 |
| `data-vscode` | 2,636 | 2,290 | 2,335 |

## Every item: rest of the time in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 571.3 | 679.3 | 558.7 |
| `data-energy` | 468.2 | 469.7 | 464.7 |
| `data-kubernetes` | 527.4 | 539.1 | 569.5 |
| `data-mdn` | 465.222 | 455.667 | 456.222 |
| `data-octokit` | 480.444 | 475.222 | 522.111 |
| `data-otel` | 452.667 | 477.889 | 551.333 |
| `data-penguins` | 761.375 | 585.75 | 494.875 |
| `data-cyclonedx-2` | 442.4 | 430.2 | 437.7 |
| `data-nodeabi-2` | 473.556 | 455.222 | 504.111 |
| `data-trivy-2` | 431 | 428.25 | 458.875 |
| `data-advisory-2` | 543 | 489.111 | 496.222 |
| `data-football-2` | 488.9 | 550.1 | 492.1 |
| `data-vscode` | 472.625 | 480.5 | 466.875 |

## Every item: requests

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 1 | 1 | 1 |
| `data-energy` | 1 | 1 | 1 |
| `data-kubernetes` | 1 | 1 | 1 |
| `data-mdn` | 1 | 1 | 1 |
| `data-octokit` | 1 | 1 | 1 |
| `data-otel` | 1 | 1 | 1 |
| `data-penguins` | 1 | 1 | 1 |
| `data-cyclonedx-2` | 1 | 1 | 1 |
| `data-nodeabi-2` | 1 | 1 | 1 |
| `data-trivy-2` | 1 | 1 | 1 |
| `data-advisory-2` | 2 | 1.9 | 1 |
| `data-football-2` | 1 | 1 | 1 |
| `data-vscode` | 1.1 | 1 | 1.1 |

## Every item: reasoning calls

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0.6 | 0.4 | 0.8 |
| `data-energy` | 1 | 1 | 1 |
| `data-kubernetes` | 0.9 | 0.8 | 0.8 |
| `data-mdn` | 1 | 1 | 0.7 |
| `data-octokit` | 0.6 | 0.7 | 0.8 |
| `data-otel` | 1 | 1 | 1 |
| `data-penguins` | 1 | 1 | 1 |
| `data-cyclonedx-2` | 1 | 1 | 1 |
| `data-nodeabi-2` | 1 | 1 | 1 |
| `data-trivy-2` | 0.8 | 0.6 | 0.9 |
| `data-advisory-2` | 1.9 | 1.8 | 1 |
| `data-football-2` | 1 | 1 | 1 |
| `data-vscode` | 1.1 | 0.9 | 1 |

## Every item: tokens from the cache in percent

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 |
| `data-advisory-2` | 16.183 | 15.888 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 4.93858 | 0 | 4.93067 |

## Every item: tokens from the cache after the first request in percent

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | no data | no data | no data |
| `data-energy` | no data | no data | no data |
| `data-kubernetes` | no data | no data | no data |
| `data-mdn` | no data | no data | no data |
| `data-octokit` | no data | no data | no data |
| `data-otel` | no data | no data | no data |
| `data-penguins` | no data | no data | no data |
| `data-cyclonedx-2` | no data | no data | no data |
| `data-nodeabi-2` | no data | no data | no data |
| `data-trivy-2` | no data | no data | no data |
| `data-advisory-2` | no data | no data | no data |
| `data-football-2` | no data | no data | no data |
| `data-vscode` | no data | no data | no data |

## Every item: cache breaks

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 |
| `data-advisory-2` | 0 | 0 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | no data | no data | no data |
| `data-energy` | no data | no data | no data |
| `data-kubernetes` | no data | no data | no data |
| `data-mdn` | no data | no data | no data |
| `data-octokit` | no data | no data | no data |
| `data-otel` | no data | no data | no data |
| `data-penguins` | no data | no data | no data |
| `data-cyclonedx-2` | no data | no data | no data |
| `data-nodeabi-2` | no data | no data | no data |
| `data-trivy-2` | no data | no data | no data |
| `data-advisory-2` | no data | no data | no data |
| `data-football-2` | no data | no data | no data |
| `data-vscode` | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 100 | 100 | 100 |
| `data-energy` | 90 | 90 | 90 |
| `data-kubernetes` | 100 | 100 | 100 |
| `data-mdn` | 100 | 100 | 100 |
| `data-octokit` | 100 | 100 | 100 |
| `data-otel` | 100 | 100 | 100 |
| `data-penguins` | 100 | 100 | 100 |
| `data-cyclonedx-2` | 100 | 100 | 100 |
| `data-nodeabi-2` | 100 | 100 | 100 |
| `data-trivy-2` | 100 | 100 | 100 |
| `data-advisory-2` | 100 | 100 | 100 |
| `data-football-2` | 80 | 80 | 80 |
| `data-vscode` | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0 | 0 | 0 |
| `data-energy` | 0.3 | 0.4 | 0.3 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0.1 | 0.2 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0.1 | 0 |
| `data-penguins` | 0 | 0 | 0.1 |
| `data-cyclonedx-2` | 0 | 0 | 0.1 |
| `data-nodeabi-2` | 0.2 | 0.3 | 0.3 |
| `data-trivy-2` | 0 | 0 | 0 |
| `data-advisory-2` | 0 | 0 | 0 |
| `data-football-2` | 0 | 0.1 | 0 |
| `data-vscode` | 0 | 0 | 0 |

## Every item: time to the first answer in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 1,884 | 1,868 | 1,951 |
| `data-energy` | 2,089 | 1,930 | 1,968 |
| `data-kubernetes` | 3,656 | 4,182 | 3,525 |
| `data-mdn` | 2,995 | 3,210 | 2,660 |
| `data-octokit` | 1,755 | 1,834 | 1,835 |
| `data-otel` | 3,036 | 2,968 | 3,122 |
| `data-penguins` | 2,509 | 2,445 | 3,056 |
| `data-cyclonedx-2` | 2,756 | 2,912 | 2,994 |
| `data-nodeabi-2` | 2,061 | 1,876 | 1,885 |
| `data-trivy-2` | 2,992 | 3,412 | 3,428 |
| `data-advisory-2` | 3,712 | 3,423 | 3,936 |
| `data-football-2` | 1,935 | 2,143 | 1,931 |
| `data-vscode` | 2,427 | 2,653 | 2,317 |

## Every item: time in tools in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 |
| `data-advisory-2` | 632.222 | 520 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 5.75 |

## Every item: steps

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 1 | 1 | 1 |
| `data-energy` | 1 | 1 | 1 |
| `data-kubernetes` | 1 | 1 | 1 |
| `data-mdn` | 1 | 1 | 1 |
| `data-octokit` | 1 | 1 | 1 |
| `data-otel` | 1 | 1 | 1 |
| `data-penguins` | 1 | 1 | 1 |
| `data-cyclonedx-2` | 1 | 1 | 1 |
| `data-nodeabi-2` | 1 | 1 | 1 |
| `data-trivy-2` | 1 | 1 | 1 |
| `data-advisory-2` | 2 | 1.9 | 1 |
| `data-football-2` | 1 | 1 | 1 |
| `data-vscode` | 1.1 | 1 | 1.1 |

## Every item: tool calls

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 |
| `data-advisory-2` | 1 | 0.9 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 0.1 | 0 | 0.1 |

## Every item: commands that asked the internet

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 |
| `data-advisory-2` | 1.5 | 1.1 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 25,260 | 21,273 | 23,011 |
| `data-energy` | 19,098 | 18,046 | 18,713 |
| `data-kubernetes` | 21,908 | 21,235 | 21,268 |
| `data-mdn` | 21,779 | 20,885 | 20,836 |
| `data-octokit` | 23,062 | 22,292 | 22,246 |
| `data-otel` | 18,436 | 18,089 | 18,033 |
| `data-penguins` | 56,246 | 27,433 | 47,997 |
| `data-cyclonedx-2` | 34,131 | 30,064 | 30,451 |
| `data-nodeabi-2` | 23,047 | 19,648 | 22,112 |
| `data-trivy-2` | 24,237 | 23,286 | 23,230 |
| `data-advisory-2` | 23,427 | 21,974 | 20,996 |
| `data-football-2` | 39,263 | 35,440 | 34,961 |
| `data-vscode` | 24,381 | 23,839 | 23,569 |

## Every item: cached input tokens

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 |
| `data-advisory-2` | 25,185 | 20,685 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 2,432 | 0 | 2,350 |

## Every item: output tokens

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 98.6 | 79.6 | 103.8 |
| `data-energy` | 258.9 | 221.1 | 231.3 |
| `data-kubernetes` | 703.3 | 779.4 | 633.6 |
| `data-mdn` | 448.3 | 505.7 | 397.7 |
| `data-octokit` | 126.9 | 120.6 | 123.1 |
| `data-otel` | 483.6 | 439.8 | 475.9 |
| `data-penguins` | 196.4 | 205.6 | 325.6 |
| `data-cyclonedx-2` | 548.1 | 545.4 | 615.6 |
| `data-nodeabi-2` | 183.6 | 204.3 | 187.8 |
| `data-trivy-2` | 575.5 | 628.6 | 698.3 |
| `data-advisory-2` | 1,185 | 1,044 | 735.8 |
| `data-football-2` | 175.1 | 205.3 | 179.2 |
| `data-vscode` | 427 | 343.2 | 369.1 |

## Every item: thinking tokens

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 48.1 | 35.1 | 51.6 |
| `data-energy` | 118.7 | 104.7 | 115.4 |
| `data-kubernetes` | 316 | 376.2 | 300.8 |
| `data-mdn` | 210.4 | 243 | 190.1 |
| `data-octokit` | 49.9 | 46.6 | 49.1 |
| `data-otel` | 252.3 | 240.1 | 258.7 |
| `data-penguins` | 117.9 | 127.1 | 234.2 |
| `data-cyclonedx-2` | 213.8 | 224.8 | 266.5 |
| `data-nodeabi-2` | 104.7 | 105.5 | 85.9 |
| `data-trivy-2` | 259.4 | 330 | 330 |
| `data-advisory-2` | 518.7 | 455.9 | 382 |
| `data-football-2` | 109.2 | 134.9 | 110.7 |
| `data-vscode` | 202.2 | 192.8 | 167.6 |

## Every item: right answer

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-energy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-kubernetes` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-mdn` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-octokit` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-otel` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-penguins` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-cyclonedx-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-nodeabi-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-trivy-2` | 10 of 10 | 9 of 10 | 10 of 10 |
| `data-advisory-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-football-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-vscode` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: answer names the fact

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-energy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-kubernetes` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-mdn` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-octokit` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-otel` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-penguins` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-cyclonedx-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-nodeabi-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-trivy-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-advisory-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-football-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-vscode` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: nothing false beside the answer

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-energy` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-kubernetes` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-mdn` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-octokit` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-otel` | 10 of 10 | 9 of 10 | 9 of 10 |
| `data-penguins` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-cyclonedx-2` | 10 of 10 | 10 of 10 | 9 of 10 |
| `data-nodeabi-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-trivy-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-advisory-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-football-2` | 10 of 10 | 9 of 10 | 10 of 10 |
| `data-vscode` | 10 of 10 | 10 of 10 | 10 of 10 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
