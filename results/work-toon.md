# Working from data that TOON made shorter: the data is pasted

**The idea.** Hand over the same data as the JSON that its program wrote, as TOON, and as JSON without spaces, and ask the same question.

**Question.** When somebody hands structured data to an agent and asks about it, does TOON in place of JSON save money, and is the answer as often right?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 questions and small jobs about one file of data each, in five wordings |
| **Runs** | 5 per job and side, 195 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | In 9 of the 13 files one value was changed for this test, together with everything that depends on it, so an answer from memory is wrong. The other four are unchanged. Three of their questions ask for something that is newer than 15 October 2026, and one for the score of a football match at half-time. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen files of data from 13 projects, one job in each, with one agent, one model and one effort. TOON promises its gain for tables: four files are one flat table, three hold tables inside other data, and six are nested and give no table of more than one row, so the mean over all jobs depends on this mix. The JSON stands as its project stores it, with line breaks and spaces. A program that already sends JSON without spaces can save less, and the third side shows how much less. The files have between 3,000 and 67,000 characters. Every question asks for one value, and none asks the agent to write or change data. The answer to one short question is a small part of the bill, so a longer talk about the same data can save more or less. Six more jobs were recorded and count nowhere, because the value that we had changed in them contradicts a public one; work-toon-with-withdrawn is the first recording with them. Version tested: TOON 4.4.0. 12 of 195 sessions found their whole text in the cache (json 12). They are counted at the price of storing it. |
| **Provisional** | first part, 65 of 130 pairs |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| json (the reference) | right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%); answer names the fact: 65 of 65 (100.0%, interval 94.4% to 100.0%); nothing false beside the answer: 65 of 65 (100.0%, interval 94.4% to 100.0%) | 1.4747 | the reference | 53,686 | the reference | 46,218 | the reference | 12,561 | the reference | 33,763 | the reference | 6,225 | the reference | 14.2 | the reference | 12.8 | the reference | 16.6865 | the reference | no data | no data | 0 | the reference | no data | no data | 1,280 | the reference | 0.6 | the reference | 32,691 | the reference | 1,138 | the reference | 14.2 | the reference | 1.2 | the reference | 1.8 | the reference | 354,576 | the reference | 30,792 | the reference | 5,338 | the reference | 2,445 | the reference |
| toon | right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%); answer names the fact: 65 of 65 (100.0%, interval 94.4% to 100.0%); nothing false beside the answer: 64 of 65 (98.5%, interval 91.8% to 99.7%) | 1.2706 | -11.1% (-33.9% to -4.7%) | 53,725 | +0.4% (-5.8% to +7.9%) | 46,385 | 0.0% (-7.6% to +8.2%) | 11,907 | -3.4% (-8.5% to +0.1%) | 34,606 | +1.1% (-9.6% to +11.0%) | 6,276 | +2.7% (-7.2% to +9.6%) | 13.8 | -1.5% (-3.0% to +0.4%) | 12.2 | -4.0% (-13.3% to +4.3%) | 15.3446 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 1,280 | 0.0% (0.0% to 0.0%) | 1 | none in most jobs | 34,537 | +3.4% (-3.3% to +20.8%) | 936 | none in most jobs | 13.8 | -1.5% (-3.0% to +0.4%) | 0.8 | none in most jobs | 1.2 | none in most jobs | 303,823 | -11.3% (-35.8% to -4.8%) | 18,482 | none in most jobs | 5,354 | -0.5% (-11.0% to +8.7%) | 2,642 | +1.5% (-15.7% to +20.0%) |
| compact-json | right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%); answer names the fact: 65 of 65 (100.0%, interval 94.4% to 100.0%); nothing false beside the answer: 63 of 65 (96.9%, interval 89.5% to 99.2%) | 1.3614 | -6.6% (-11.1% to -4.0%) | 49,940 | -3.2% (-19.2% to +6.0%) | 43,777 | -1.8% (-16.1% to +8.0%) | 11,050 | -7.2% (-36.6% to +2.9%) | 32,848 | -0.7% (-12.9% to +12.8%) | 6,033 | -1.0% (-15.1% to +8.3%) | 13.2 | -4.3% (-25.6% to +4.3%) | 11.8 | -3.0% (-27.3% to +11.3%) | 9.8613 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 1,280 | 0.0% (0.0% to 0.0%) | 1.2 | none in most jobs | 33,922 | +1.7% (-6.6% to +12.0%) | 9.2 | none in most jobs | 13.2 | -4.3% (-25.6% to +4.3%) | 0.2 | none in most jobs | 0 | none in most jobs | 327,489 | -6.5% (-9.7% to -4.1%) | 4,701 | none in most jobs | 5,098 | -1.3% (-15.0% to +11.1%) | 2,493 | -1.6% (-15.7% to +19.2%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, json. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

**Verdict: cheaper in most of the examples that changed (1 did not), but quality is not proven.**

**Quality first**

- right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not proven; no project has fewer right answers than before
- answer names the fact: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not asked
- nothing false beside the answer: 64 of 65 (98.5%, interval 91.8% to 99.7%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference -1.5 points, 95% interval -8.2 to +4.1: not asked

**Evidence for the thesis**

- cost in dollars: typically -11.1%; 95% interval: -33.9% to -4.7%
- better in 12 items, worse in 0, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0005

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- time waiting for the model in ms: 0.0% (-7.6% to +8.2%), not proven
- requests: -1.5% (-3.0% to +0.4%), not proven
- fresh input tokens: -11.3% (-35.8% to -4.8%), not proven
- output tokens: -0.5% (-11.0% to +8.7%), not proven
- thinking tokens: +1.5% (-15.7% to +20.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.0005

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -4.7%).

**What this test could have seen on cost in dollars:** a real change of -19.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### compact-json vs json

**Second question.**

**Thesis.** Work from JSON without spaces costs less than work from the JSON that the program wrote.

**Verdict: saving not proven: only the first part is recorded.**

**Quality first**

- right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not proven; no project has fewer right answers than before
- answer names the fact: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not asked
- nothing false beside the answer: 63 of 65 (96.9%, interval 89.5% to 99.2%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference -3.1 points, 95% interval -10.5 to +2.7: not asked

**Evidence for the thesis**

- cost in dollars: typically -6.6%; 95% interval: -11.1% to -4.0%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- time waiting for the model in ms: -1.8% (-16.1% to +8.0%), not proven
- requests: -4.3% (-25.6% to +4.3%), not proven
- fresh input tokens: -6.5% (-9.7% to -4.1%), not proven
- output tokens: -1.3% (-15.0% to +11.1%), not proven
- thinking tokens: -1.6% (-15.7% to +19.2%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0005

**What would change the answer on cost in dollars:** the same answer at the final size of the recording.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### toon vs compact-json

**Second question.**

**Thesis.** Work from TOON costs less than work from JSON without spaces.

**Verdict: saving not proven.**

**Quality first**

- right answer: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not proven; no project has fewer right answers than before
- answer names the fact: 65 of 65 (100.0%, interval 94.4% to 100.0%), against 65 of 65 (100.0%, interval 94.4% to 100.0%); difference 0.0 points, 95% interval -5.6 to +5.6: not asked
- nothing false beside the answer: 64 of 65 (98.5%, interval 91.8% to 99.7%), against 63 of 65 (96.9%, interval 89.5% to 99.2%); difference +1.5 points, 95% interval -4.1 to +8.2: not asked

**Evidence for the thesis**

- cost in dollars: typically -4.9%; 95% interval: -26.4% to +1.3%
- better in 5 items, worse in 4, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 1.0000

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- 4 of 13 items changed by less than that; the median change is -0.4%
- time waiting for the model in ms: +1.9% (-5.7% to +16.1%), not proven
- requests: +3.0% (-3.9% to +20.2%), not proven
- fresh input tokens: -5.2% (-33.3% to +0.7%), not proven
- output tokens: +0.9% (-9.1% to +14.3%), not proven
- thinking tokens: +3.0% (-10.2% to +14.9%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2854 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| toon vs json | right answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not proven** |
| toon vs json | answer names the fact | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not asked** |
| toon vs json | nothing false beside the answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 64 of 65 (98.5%, interval 91.8% to 99.7%) | -1.5 points, 95% interval -8.2 to +4.1 | 0 / 1 / 12 | 1.0000 | **not asked** |
| compact-json vs json | right answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not proven** |
| compact-json vs json | answer names the fact | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not asked** |
| compact-json vs json | nothing false beside the answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 63 of 65 (96.9%, interval 89.5% to 99.2%) | -3.1 points, 95% interval -10.5 to +2.7 | 0 / 2 / 11 | 0.5000 | **not asked** |
| toon vs compact-json | right answer | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not proven** |
| toon vs compact-json | answer names the fact | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 65 of 65 (100.0%, interval 94.4% to 100.0%) | 0.0 points, 95% interval -5.6 to +5.6 | 0 / 0 / 13 | 1.0000 | **not asked** |
| toon vs compact-json | nothing false beside the answer | 63 of 65 (96.9%, interval 89.5% to 99.2%) | 64 of 65 (98.5%, interval 91.8% to 99.7%) | +1.5 points, 95% interval -4.1 to +8.2 | 1 / 0 / 12 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| toon vs json | cost in dollars | 1.4747 | 1.2706 | -13.8% | -5.8% | -11.1% | -33.9% to -4.7% | 12 / 0 / 1 | 0.0005 | 0 | cheaper |
| toon vs json | total time in ms | 53,686 | 53,725 | +0.1% | -0.1% | +0.4% | -5.8% to +7.9% | 5 / 6 / 2 | 1.0000 | 0 | not asked |
| toon vs json | time waiting for the model in ms | 46,218 | 46,385 | +0.4% | +1.3% | 0.0% | -7.6% to +8.2% | 4 / 7 / 2 | 0.5488 | 0 | not proven |
| toon vs json | time waiting for the first token in ms | 12,561 | 11,907 | -5.2% | -2.2% | -3.4% | -8.5% to +0.1% | 8 / 3 / 2 | 0.2266 | 0 | not asked |
| toon vs json | time of the model at work in ms | 33,763 | 34,606 | +2.5% | +4.0% | +1.1% | -9.6% to +11.0% | 4 / 9 / 0 | 0.2668 | 0 | not asked |
| toon vs json | rest of the time in ms | 6,225 | 6,276 | +0.8% | +2.9% | +2.7% | -7.2% to +9.6% | 3 / 7 / 3 | 0.3438 | 0 | not asked |
| toon vs json | requests | 14.2 | 13.8 | -2.8% | 0.0% | -1.5% | -3.0% to +0.4% | 1 / 0 / 12 | 1.0000 | 0 | not proven |
| toon vs json | reasoning calls | 12.8 | 12.2 | -4.7% | 0.0% | -4.0% | -13.3% to +4.3% | 3 / 1 / 9 | 0.6250 | 0 | not asked |
| toon vs json | tokens from the cache in percent | 16.6865 | 15.3446 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| toon vs json | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| toon vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs json | facts kept in the answer in percent | 1,280 | 1,280 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| toon vs json | wrong statements in the answer | 0.6 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| toon vs json | time to the first answer in ms | 32,691 | 34,537 | +5.6% | -0.9% | +3.4% | -3.3% to +20.8% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| toon vs json | time in tools in ms | 1,138 | 936 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| toon vs json | steps | 14.2 | 13.8 | -2.8% | 0.0% | -1.5% | -3.0% to +0.4% | 1 / 0 / 12 | 1.0000 | 0 | not asked |
| toon vs json | tool calls | 1.2 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| toon vs json | commands that asked the internet | 1.8 | 1.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| toon vs json | fresh input tokens | 354,576 | 303,823 | -14.3% | -5.5% | -11.3% | -35.8% to -4.8% | 13 / 0 / 0 | 0.0002 | 0 | not proven |
| toon vs json | cached input tokens | 30,792 | 18,482 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| toon vs json | output tokens | 5,338 | 5,354 | +0.3% | +6.6% | -0.5% | -11.0% to +8.7% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| toon vs json | thinking tokens | 2,445 | 2,642 | +8.0% | +7.9% | +1.5% | -15.7% to +20.0% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| compact-json vs json | cost in dollars | 1.4747 | 1.3614 | -7.7% | -3.9% | -6.6% | -11.1% to -4.0% | 13 / 0 / 0 | 0.0002 | 0 | not proven |
| compact-json vs json | total time in ms | 53,686 | 49,940 | -7.0% | -3.1% | -3.2% | -19.2% to +6.0% | 7 / 5 / 1 | 0.7744 | 0 | not asked |
| compact-json vs json | time waiting for the model in ms | 46,218 | 43,777 | -5.3% | -2.6% | -1.8% | -16.1% to +8.0% | 7 / 5 / 1 | 0.7744 | 0 | not proven |
| compact-json vs json | time waiting for the first token in ms | 12,561 | 11,050 | -12.0% | -0.4% | -7.2% | -36.6% to +2.9% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| compact-json vs json | time of the model at work in ms | 33,763 | 32,848 | -2.7% | -4.3% | -0.7% | -12.9% to +12.8% | 8 / 5 / 0 | 0.5811 | 0 | not asked |
| compact-json vs json | rest of the time in ms | 6,225 | 6,033 | -3.1% | -0.3% | -1.0% | -15.1% to +8.3% | 5 / 6 / 2 | 1.0000 | 0 | not asked |
| compact-json vs json | requests | 14.2 | 13.2 | -7.0% | 0.0% | -4.3% | -25.6% to +4.3% | 1 / 1 / 11 | 1.0000 | 0 | not proven |
| compact-json vs json | reasoning calls | 12.8 | 11.8 | -7.8% | 0.0% | -3.0% | -27.3% to +11.3% | 2 / 3 / 8 | 1.0000 | 0 | not asked |
| compact-json vs json | tokens from the cache in percent | 16.6865 | 9.8613 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| compact-json vs json | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| compact-json vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| compact-json vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| compact-json vs json | facts kept in the answer in percent | 1,280 | 1,280 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| compact-json vs json | wrong statements in the answer | 0.6 | 1.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| compact-json vs json | time to the first answer in ms | 32,691 | 33,922 | +3.8% | +0.6% | +1.7% | -6.6% to +12.0% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| compact-json vs json | time in tools in ms | 1,138 | 9.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| compact-json vs json | steps | 14.2 | 13.2 | -7.0% | 0.0% | -4.3% | -25.6% to +4.3% | 1 / 1 / 11 | 1.0000 | 0 | not asked |
| compact-json vs json | tool calls | 1.2 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| compact-json vs json | commands that asked the internet | 1.8 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| compact-json vs json | fresh input tokens | 354,576 | 327,489 | -7.6% | -4.2% | -6.5% | -9.7% to -4.1% | 13 / 0 / 0 | 0.0002 | 0 | not proven |
| compact-json vs json | cached input tokens | 30,792 | 4,701 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| compact-json vs json | output tokens | 5,338 | 5,098 | -4.5% | -0.7% | -1.3% | -15.0% to +11.1% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| compact-json vs json | thinking tokens | 2,445 | 2,493 | +2.0% | -5.2% | -1.6% | -15.7% to +19.2% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| toon vs compact-json | cost in dollars | 1.3614 | 1.2706 | -6.7% | -0.4% | -4.9% | -26.4% to +1.3% | 5 / 4 / 4 | 1.0000 | 0 | not proven |
| toon vs compact-json | total time in ms | 49,940 | 53,725 | +7.6% | -2.7% | +3.9% | -3.2% to +21.7% | 7 / 6 / 0 | 1.0000 | 0 | not asked |
| toon vs compact-json | time waiting for the model in ms | 43,777 | 46,385 | +6.0% | -3.2% | +1.9% | -5.7% to +16.1% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| toon vs compact-json | time waiting for the first token in ms | 11,050 | 11,907 | +7.8% | -2.1% | +4.3% | -4.7% to +44.0% | 8 / 5 / 0 | 0.5811 | 0 | not asked |
| toon vs compact-json | time of the model at work in ms | 32,848 | 34,606 | +5.4% | -5.5% | +1.9% | -8.5% to +14.3% | 7 / 6 / 0 | 1.0000 | 0 | not asked |
| toon vs compact-json | rest of the time in ms | 6,033 | 6,276 | +4.0% | +2.8% | +3.7% | -2.8% to +12.9% | 2 / 9 / 2 | 0.0654 | 0 | not asked |
| toon vs compact-json | requests | 13.2 | 13.8 | +4.5% | 0.0% | +3.0% | -3.9% to +20.2% | 1 / 1 / 11 | 1.0000 | 0 | not proven |
| toon vs compact-json | reasoning calls | 11.8 | 12.2 | +3.4% | 0.0% | -0.8% | -16.6% to +20.3% | 3 / 2 / 8 | 1.0000 | 0 | not asked |
| toon vs compact-json | tokens from the cache in percent | 9.8613 | 15.3446 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs compact-json | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs compact-json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| toon vs compact-json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs compact-json | facts kept in the answer in percent | 1,280 | 1,280 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| toon vs compact-json | wrong statements in the answer | 1.2 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs compact-json | time to the first answer in ms | 33,922 | 34,537 | +1.8% | +0.3% | +1.8% | -5.3% to +9.6% | 6 / 5 / 2 | 1.0000 | 0 | not asked |
| toon vs compact-json | time in tools in ms | 9.2 | 936 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs compact-json | steps | 13.2 | 13.8 | +4.5% | 0.0% | +3.0% | -3.9% to +20.2% | 1 / 1 / 11 | 1.0000 | 0 | not asked |
| toon vs compact-json | tool calls | 0.2 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs compact-json | commands that asked the internet | 0 | 1.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| toon vs compact-json | fresh input tokens | 327,489 | 303,823 | -7.2% | +0.2% | -5.2% | -33.3% to +0.7% | 5 / 2 / 6 | 0.4531 | 0 | not proven |
| toon vs compact-json | cached input tokens | 4,701 | 18,482 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs compact-json | output tokens | 5,098 | 5,354 | +5.0% | -6.3% | +0.9% | -9.1% to +14.3% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| toon vs compact-json | thinking tokens | 2,493 | 2,642 | +6.0% | +5.1% | +3.0% | -10.2% to +14.9% | 4 / 9 / 0 | 0.2668 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: toon vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.4747 | 1.2706 | -13.8% | -11.1% | -33.9% to -4.7% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 53,686 | 53,725 | +0.1% | +0.4% | -5.8% to +7.9% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 46,218 | 46,385 | +0.4% | 0.0% | -7.6% to +8.2% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 12,561 | 11,907 | -5.2% | -3.4% | -8.5% to +0.1% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 33,763 | 34,606 | +2.5% | +1.1% | -9.6% to +11.0% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,225 | 6,276 | +0.8% | +2.7% | -7.2% to +9.6% | not asked | not measured |
| toon | requests | 13 | 13 | 14.2 | 13.8 | -2.8% | -1.5% | -3.0% to +0.4% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 12.8 | 12.2 | -4.7% | -4.0% | -13.3% to +4.3% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 16.6865 | 15.3446 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 1,280 | 1,280 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 0.6 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | time to the first answer in ms | 13 | 13 | 32,691 | 34,537 | +5.6% | +3.4% | -3.3% to +20.8% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 1,138 | 936 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 14.2 | 13.8 | -2.8% | -1.5% | -3.0% to +0.4% | not asked | not measured |
| toon | tool calls | 13 | 13 | 1.2 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 1.8 | 1.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 354,576 | 303,823 | -14.3% | -11.3% | -35.8% to -4.8% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 30,792 | 18,482 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,338 | 5,354 | +0.3% | -0.5% | -11.0% to +8.7% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,445 | 2,642 | +8.0% | +1.5% | -15.7% to +20.0% | not proven | not measured |

## By group: compact-json vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.4747 | 1.3614 | -7.7% | -6.6% | -11.1% to -4.0% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 53,686 | 49,940 | -7.0% | -3.2% | -19.2% to +6.0% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 46,218 | 43,777 | -5.3% | -1.8% | -16.1% to +8.0% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 12,561 | 11,050 | -12.0% | -7.2% | -36.6% to +2.9% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 33,763 | 32,848 | -2.7% | -0.7% | -12.9% to +12.8% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,225 | 6,033 | -3.1% | -1.0% | -15.1% to +8.3% | not asked | not measured |
| toon | requests | 13 | 13 | 14.2 | 13.2 | -7.0% | -4.3% | -25.6% to +4.3% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 12.8 | 11.8 | -7.8% | -3.0% | -27.3% to +11.3% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 16.6865 | 9.8613 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 1,280 | 1,280 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 0.6 | 1.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | time to the first answer in ms | 13 | 13 | 32,691 | 33,922 | +3.8% | +1.7% | -6.6% to +12.0% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 1,138 | 9.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 14.2 | 13.2 | -7.0% | -4.3% | -25.6% to +4.3% | not asked | not measured |
| toon | tool calls | 13 | 13 | 1.2 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 1.8 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 354,576 | 327,489 | -7.6% | -6.5% | -9.7% to -4.1% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 30,792 | 4,701 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,338 | 5,098 | -4.5% | -1.3% | -15.0% to +11.1% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,445 | 2,493 | +2.0% | -1.6% | -15.7% to +19.2% | not proven | not measured |

## By group: toon vs compact-json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.3614 | 1.2706 | -6.7% | -4.9% | -26.4% to +1.3% | not proven | not measured |
| toon | total time in ms | 13 | 13 | 49,940 | 53,725 | +7.6% | +3.9% | -3.2% to +21.7% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 43,777 | 46,385 | +6.0% | +1.9% | -5.7% to +16.1% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 11,050 | 11,907 | +7.8% | +4.3% | -4.7% to +44.0% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 32,848 | 34,606 | +5.4% | +1.9% | -8.5% to +14.3% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,033 | 6,276 | +4.0% | +3.7% | -2.8% to +12.9% | not asked | not measured |
| toon | requests | 13 | 13 | 13.2 | 13.8 | +4.5% | +3.0% | -3.9% to +20.2% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 11.8 | 12.2 | +3.4% | -0.8% | -16.6% to +20.3% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 9.8613 | 15.3446 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 1,280 | 1,280 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 1.2 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | time to the first answer in ms | 13 | 13 | 33,922 | 34,537 | +1.8% | +1.8% | -5.3% to +9.6% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 9.2 | 936 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 13.2 | 13.8 | +4.5% | +3.0% | -3.9% to +20.2% | not asked | not measured |
| toon | tool calls | 13 | 13 | 0.2 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 0 | 1.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 327,489 | 303,823 | -7.2% | -5.2% | -33.3% to +0.7% | not proven | not measured |
| toon | cached input tokens | 13 | 13 | 4,701 | 18,482 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,098 | 5,354 | +5.0% | +0.9% | -9.1% to +14.3% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,493 | 2,642 | +6.0% | +3.0% | -10.2% to +14.9% | not proven | not measured |

## Every item: cost in dollars

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0.102051 | 0.0858608 | 0.0929008 |
| `data-energy` | 0.0788936 | 0.0743136 | 0.0771256 |
| `data-kubernetes` | 0.0942176 | 0.0933316 | 0.0920436 |
| `data-mdn` | 0.0920204 | 0.0887664 | 0.0872984 |
| `data-octokit` | 0.0935416 | 0.0904776 | 0.0902116 |
| `data-otel` | 0.0783824 | 0.0767904 | 0.0770424 |
| `data-penguins` | 0.227071 | 0.111965 | 0.194867 |
| `data-cyclonedx-2` | 0.141326 | 0.125622 | 0.128016 |
| `data-nodeabi-2` | 0.0940316 | 0.0806316 | 0.0903216 |
| `data-trivy-2` | 0.102381 | 0.0994068 | 0.0997628 |
| `data-advisory-2` | 0.110784 | 0.101233 | 0.0913664 |
| `data-football-2` | 0.158869 | 0.143767 | 0.141571 |
| `data-vscode` | 0.101132 | 0.098458 | 0.0988305 |

## Every item: total time in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 2,115 | 2,049 | 2,106 |
| `data-energy` | 2,800 | 2,521 | 2,712 |
| `data-kubernetes` | 5,598 | 7,040 | 6,016 |
| `data-mdn` | 4,649 | 4,778 | 3,917 |
| `data-octokit` | 2,414 | 2,404 | 2,329 |
| `data-otel` | 4,234 | 4,339 | 4,587 |
| `data-penguins` | 3,289 | 3,154 | 3,338 |
| `data-cyclonedx-2` | 4,318 | 4,859 | 5,267 |
| `data-nodeabi-2` | 2,439 | 2,436 | 2,351 |
| `data-trivy-2` | 4,496 | 5,137 | 5,543 |
| `data-advisory-2` | 11,207 | 9,251 | 5,913 |
| `data-football-2` | 2,406 | 2,465 | 2,256 |
| `data-vscode` | 3,722 | 3,293 | 3,605 |

## Every item: time waiting for the model in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 1,663 | 1,447 | 1,647 |
| `data-energy` | 2,355 | 2,024 | 2,245 |
| `data-kubernetes` | 5,163 | 6,569 | 5,500 |
| `data-mdn` | 4,230 | 4,350 | 3,503 |
| `data-octokit` | 1,845 | 1,851 | 1,797 |
| `data-otel` | 3,777 | 3,825 | 3,954 |
| `data-penguins` | 2,330 | 2,476 | 2,807 |
| `data-cyclonedx-2` | 3,916 | 4,447 | 4,859 |
| `data-nodeabi-2` | 2,005 | 1,998 | 1,936 |
| `data-trivy-2` | 4,097 | 4,719 | 5,123 |
| `data-advisory-2` | 9,661 | 7,872 | 5,480 |
| `data-football-2` | 1,907 | 1,969 | 1,781 |
| `data-vscode` | 3,268 | 2,838 | 3,144 |

## Every item: time waiting for the first token in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 997.4 | 933.8 | 1,011 |
| `data-energy` | 777.2 | 722.8 | 737 |
| `data-kubernetes` | 872.6 | 892.8 | 969.2 |
| `data-mdn` | 1,015 | 1,014 | 882.8 |
| `data-octokit` | 1,041 | 938 | 1,036 |
| `data-otel` | 861.8 | 842.6 | 803.8 |
| `data-penguins` | 972.6 | 918 | 889.6 |
| `data-cyclonedx-2` | 884 | 942 | 820.8 |
| `data-nodeabi-2` | 675 | 649.2 | 741 |
| `data-trivy-2` | 659.8 | 685.8 | 715.4 |
| `data-advisory-2` | 2,283 | 1,852 | 868.2 |
| `data-football-2` | 746.4 | 738 | 754 |
| `data-vscode` | 775.6 | 778.8 | 821 |

## Every item: time of the model at work in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 664.8 | 519.6 | 643.6 |
| `data-energy` | 1,584 | 1,307 | 1,516 |
| `data-kubernetes` | 4,299 | 5,685 | 4,539 |
| `data-mdn` | 3,212 | 3,342 | 2,619 |
| `data-octokit` | 848 | 959.8 | 806.2 |
| `data-otel` | 2,921 | 2,991 | 3,166 |
| `data-penguins` | 1,392 | 1,587 | 1,941 |
| `data-cyclonedx-2` | 3,036 | 3,507 | 4,043 |
| `data-nodeabi-2` | 1,330 | 1,351 | 1,196 |
| `data-trivy-2` | 3,441 | 4,035 | 4,409 |
| `data-advisory-2` | 7,380 | 6,021 | 4,615 |
| `data-football-2` | 1,164 | 1,241 | 1,032 |
| `data-vscode` | 2,490 | 2,059 | 2,321 |

## Every item: rest of the time in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 452.4 | 595.2 | 451.2 |
| `data-energy` | 438.2 | 491.2 | 458.8 |
| `data-kubernetes` | 426.2 | 462.8 | 508.2 |
| `data-mdn` | 422 | 422 | 415 |
| `data-octokit` | 525.4 | 506.2 | 486.4 |
| `data-otel` | 451.2 | 505.4 | 616.8 |
| `data-penguins` | 924.2 | 649.2 | 507.2 |
| `data-cyclonedx-2` | 398 | 409.6 | 403 |
| `data-nodeabi-2` | 434 | 436 | 414 |
| `data-trivy-2` | 395 | 415.8 | 419.4 |
| `data-advisory-2` | 406.4 | 441.8 | 429.8 |
| `data-football-2` | 495 | 485.2 | 469.8 |
| `data-vscode` | 456.6 | 455.4 | 453 |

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
| `data-advisory-2` | 2.2 | 1.8 | 1 |
| `data-football-2` | 1 | 1 | 1 |
| `data-vscode` | 1 | 1 | 1.2 |

## Every item: reasoning calls

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 0.6 | 0.4 | 0.8 |
| `data-energy` | 1 | 1 | 1 |
| `data-kubernetes` | 0.8 | 0.8 | 0.8 |
| `data-mdn` | 1 | 1 | 0.6 |
| `data-octokit` | 0.6 | 0.8 | 0.8 |
| `data-otel` | 1 | 1 | 1 |
| `data-penguins` | 1 | 1 | 1 |
| `data-cyclonedx-2` | 1 | 1 | 1 |
| `data-nodeabi-2` | 1 | 1 | 1 |
| `data-trivy-2` | 0.6 | 0.6 | 0.8 |
| `data-advisory-2` | 2.2 | 1.8 | 1 |
| `data-football-2` | 1 | 1 | 1 |
| `data-vscode` | 1 | 0.8 | 1 |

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
| `data-advisory-2` | 16.6865 | 15.3446 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 9.86134 |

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
| `data-energy` | 100 | 100 | 100 |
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
| `data-energy` | 0.4 | 0.4 | 0.4 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0.2 | 0.2 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0.2 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0.2 |
| `data-nodeabi-2` | 0.2 | 0.2 | 0.4 |
| `data-trivy-2` | 0 | 0 | 0 |
| `data-advisory-2` | 0 | 0 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 0 |

## Every item: time to the first answer in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 1,806 | 1,725 | 1,777 |
| `data-energy` | 2,032 | 1,914 | 1,908 |
| `data-kubernetes` | 3,357 | 4,614 | 3,818 |
| `data-mdn` | 3,016 | 3,156 | 2,526 |
| `data-octokit` | 1,874 | 1,857 | 1,904 |
| `data-otel` | 2,826 | 3,043 | 3,234 |
| `data-penguins` | 2,850 | 2,665 | 2,868 |
| `data-cyclonedx-2` | 2,604 | 2,809 | 2,840 |
| `data-nodeabi-2` | 1,981 | 1,755 | 1,738 |
| `data-trivy-2` | 2,435 | 3,376 | 3,318 |
| `data-advisory-2` | 3,320 | 3,161 | 4,003 |
| `data-football-2` | 1,975 | 2,034 | 1,862 |
| `data-vscode` | 2,614 | 2,428 | 2,127 |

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
| `data-advisory-2` | 1,138 | 936 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 9.2 |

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
| `data-advisory-2` | 2.2 | 1.8 | 1 |
| `data-football-2` | 1 | 1 | 1 |
| `data-vscode` | 1 | 1 | 1.2 |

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
| `data-advisory-2` | 1.2 | 0.8 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 0.2 |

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
| `data-advisory-2` | 1.8 | 1.2 | 0 |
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
| `data-advisory-2` | 23,787 | 22,293 | 20,996 |
| `data-football-2` | 39,263 | 35,440 | 34,961 |
| `data-vscode` | 24,321 | 23,839 | 23,635 |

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
| `data-advisory-2` | 30,792 | 18,482 | 0 |
| `data-football-2` | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 4,701 |

## Every item: output tokens

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 101.4 | 77.2 | 86 |
| `data-energy` | 250.4 | 213.2 | 227.6 |
| `data-kubernetes` | 658.8 | 839.4 | 697.4 |
| `data-mdn` | 491 | 523.2 | 396 |
| `data-octokit` | 129.6 | 131.2 | 123 |
| `data-otel` | 464.4 | 444 | 491.6 |
| `data-penguins` | 209.2 | 223.8 | 288.4 |
| `data-cyclonedx-2` | 480.6 | 537 | 621.6 |
| `data-nodeabi-2` | 184.6 | 204.2 | 187.6 |
| `data-trivy-2` | 543.6 | 626.6 | 684.6 |
| `data-advisory-2` | 1,257 | 1,022 | 738.8 |
| `data-football-2` | 182.2 | 201.2 | 173.2 |
| `data-vscode` | 385.2 | 310.6 | 382.6 |

## Every item: thinking tokens

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 54.6 | 28 | 35.4 |
| `data-energy` | 120.8 | 103.4 | 101.8 |
| `data-kubernetes` | 281 | 437.2 | 328.4 |
| `data-mdn` | 222.4 | 252 | 181.8 |
| `data-octokit` | 48 | 52.8 | 50.4 |
| `data-otel` | 237.6 | 242.4 | 265.8 |
| `data-penguins` | 131.2 | 141.6 | 204.6 |
| `data-cyclonedx-2` | 196.8 | 212.6 | 247 |
| `data-nodeabi-2` | 106.4 | 92.8 | 81.4 |
| `data-trivy-2` | 204.4 | 340.8 | 323.6 |
| `data-advisory-2` | 528.6 | 433.8 | 412.6 |
| `data-football-2` | 115.8 | 134.8 | 109.8 |
| `data-vscode` | 197.6 | 169.4 | 150.4 |

## Every item: right answer

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-energy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-kubernetes` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-mdn` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-octokit` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-otel` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-penguins` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-cyclonedx-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-nodeabi-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-trivy-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-advisory-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-football-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-vscode` | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: answer names the fact

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-energy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-kubernetes` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-mdn` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-octokit` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-otel` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-penguins` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-cyclonedx-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-nodeabi-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-trivy-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-advisory-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-football-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-vscode` | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: nothing false beside the answer

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-chrome` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-energy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-kubernetes` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-mdn` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-octokit` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-otel` | 5 of 5 | 4 of 5 | 4 of 5 |
| `data-penguins` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-cyclonedx-2` | 5 of 5 | 5 of 5 | 4 of 5 |
| `data-nodeabi-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-trivy-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-advisory-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-football-2` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-vscode` | 5 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
