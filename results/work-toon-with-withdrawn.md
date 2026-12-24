# Working from data that TOON made shorter, as first recorded

**The idea.** Hand over the same data as the JSON that its program wrote, as TOON, and as JSON without spaces, and ask the same question.

**Question.** What does the first recording of TOON say with the six jobs that we withdrew later?

**This result counts nowhere.** This is the first recording as it was: 13 jobs, of which we withdrew six. In those the value that we had changed contradicts a public one, and some answers trusted the public one and said so. sessions/readings/DECISIONS.md has the decision with its reasons. Nobody goes on with this recording. The result that counts is the one of work-toon, with six other jobs in their place.

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 questions and small jobs about one file of data each, in five wordings |
| **Runs** | 2 to 5 per job and side, 183 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | The checks and the readers of work-toon. In the six withdrawn jobs the right answer is a value that we had changed and that contradicts a public one. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | In six of the 13 jobs an answer that rightly doubts our file is counted as wrong, so this page says less about TOON than work-toon does. Everything that limits work-toon limits this page too: one agent, one model, one effort, and a mean that depends on the mix of files. Version tested: TOON 4.4.0. Rounds left out on every side, because a side loaded the library of its job from the internet: 4. |
| **Provisional** | first part, 61 of 130 pairs |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| json (the reference) | right answer: 50 of 61 (82.0%, interval 70.5% to 89.6%); answer names the fact: 59 of 61 (96.7%, interval 88.8% to 99.1%); nothing false beside the answer: 61 of 61 (100.0%, interval 94.1% to 100.0%) | 1.4889 | the reference | 63,625 | the reference | 55,668 | the reference | 13,683 | the reference | 42,146 | the reference | 6,808 | the reference | 14.4 | the reference | 13.2 | the reference | 53.8063 | the reference | 190.364 | the reference | 0 | the reference | no data | no data | 1,300 | the reference | 2.85 | the reference | 41,784 | the reference | 988.2 | the reference | 14.4 | the reference | 1.4 | the reference | 2 | the reference | 354,867 | the reference | 38,426 | the reference | 6,560 | the reference | 3,419 | the reference |
| toon | right answer: 51 of 61 (83.6%, interval 72.4% to 90.8%); answer names the fact: 60 of 61 (98.4%, interval 91.3% to 99.7%); nothing false beside the answer: 60 of 61 (98.4%, interval 91.3% to 99.7%) | 1.2966 | -10.3% (-35.3% to -3.7%) | 70,120 | +6.7% (-4.0% to +60.9%) | 60,368 | +5.6% (-5.2% to +41.7%) | 14,414 | +4.4% (-6.2% to +130.1%) | 46,107 | +6.1% (-6.2% to +32.0%) | 6,344 | -3.8% (-24.2% to +7.2%) | 15.9 | +9.4% (-1.1% to +27.4%) | 13.7 | -0.3% (-19.0% to +16.3%) | 105.786 | none in most jobs | 189.549 | -0.4% | 0 | none in most jobs | no data | no data | 1,300 | 0.0% (0.0% to 0.0%) | 3.9 | +78.6% (+17.0% to +635.7%) | 45,112 | +3.7% (-4.3% to +18.3%) | 3,256 | none in most jobs | 15.9 | +9.4% (-1.1% to +27.4%) | 2.9 | none in most jobs | 4.2 | none in most jobs | 304,197 | -11.2% (-36.0% to -4.7%) | 78,006 | none in most jobs | 7,208 | +5.2% (-7.5% to +42.3%) | 3,520 | -1.9% (-19.0% to +15.9%) |
| compact-json | right answer: 49 of 61 (80.3%, interval 68.7% to 88.4%); answer names the fact: 58 of 61 (95.1%, interval 86.5% to 98.3%); nothing false beside the answer: 60 of 61 (98.4%, interval 91.3% to 99.7%) | 1.3781 | -6.3% (-9.7% to -3.3%) | 64,772 | -1.6% (-23.5% to +13.5%) | 55,641 | -2.1% (-28.4% to +13.6%) | 13,252 | -2.8% (-18.3% to +8.7%) | 42,546 | -1.9% (-30.9% to +16.2%) | 6,564 | -1.3% (-15.4% to +8.2%) | 15 | +4.3% (-0.9% to +15.8%) | 13.25 | -1.8% (-25.3% to +14.0%) | 90.8956 | none in most jobs | 190.301 | 0.0% | 0 | none in most jobs | no data | no data | 1,300 | 0.0% (0.0% to 0.0%) | 3 | +36.4% (-4.7% to +484.4%) | 40,639 | -4.7% (-33.3% to +9.9%) | 2,411 | none in most jobs | 15 | +4.3% (-0.9% to +15.8%) | 2 | none in most jobs | 3.2 | none in most jobs | 326,476 | -6.6% (-11.6% to -4.1%) | 52,989 | none in most jobs | 6,700 | -2.3% (-27.8% to +16.8%) | 3,475 | -7.8% (-50.1% to +16.7%) |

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

- right answer: 51 of 61 (83.6%, interval 72.4% to 90.8%), against 50 of 61 (82.0%, interval 70.5% to 89.6%); difference +1.6 points, 95% interval -8.2 to +12.8: not proven; the largest loss in one project: advisory-data, 5 of 5 right with json and 4 of 5 with toon
- answer names the fact: 60 of 61 (98.4%, interval 91.3% to 99.7%), against 59 of 61 (96.7%, interval 88.8% to 99.1%); difference +1.6 points, 95% interval -4.4 to +8.7: not asked
- nothing false beside the answer: 60 of 61 (98.4%, interval 91.3% to 99.7%), against 61 of 61 (100.0%, interval 94.1% to 100.0%); difference -1.6 points, 95% interval -8.7 to +4.4: not asked

**Evidence for the thesis**

- cost in dollars: typically -10.3%; 95% interval: -35.3% to -3.7%
- better in 11 items, worse in 1, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0063

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- time waiting for the model in ms: +5.6% (-5.2% to +41.7%), not proven
- requests: +9.4% (-1.1% to +27.4%), not proven
- fresh input tokens: -11.2% (-36.0% to -4.7%), not proven
- output tokens: +5.2% (-7.5% to +42.3%), not proven
- thinking tokens: -1.9% (-19.0% to +15.9%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.0063

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -3.7%).

**What this test could have seen on cost in dollars:** a real change of -20.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### compact-json vs json

**Second question.**

**Thesis.** Work from JSON without spaces costs less than work from the JSON that the program wrote.

**Verdict: saving not proven: only the first part is recorded.**

**Quality first**

- right answer: 49 of 61 (80.3%, interval 68.7% to 88.4%), against 50 of 61 (82.0%, interval 70.5% to 89.6%); difference -1.6 points, 95% interval -9.8 to +10.8: not proven; the largest loss in one project: advisory-data, 5 of 5 right with json and 4 of 5 with compact-json
- answer names the fact: 58 of 61 (95.1%, interval 86.5% to 98.3%), against 59 of 61 (96.7%, interval 88.8% to 99.1%); difference -1.6 points, 95% interval -9.8 to +5.9: not asked
- nothing false beside the answer: 60 of 61 (98.4%, interval 91.3% to 99.7%), against 61 of 61 (100.0%, interval 94.1% to 100.0%); difference -1.6 points, 95% interval -8.7 to +4.4: not asked

**Evidence for the thesis**

- cost in dollars: typically -6.3%; 95% interval: -9.7% to -3.3%
- better in 12 items, worse in 1, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0034

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- time waiting for the model in ms: -2.1% (-28.4% to +13.6%), not proven
- requests: +4.3% (-0.9% to +15.8%), not proven
- fresh input tokens: -6.6% (-11.6% to -4.1%), not proven
- output tokens: -2.3% (-27.8% to +16.8%), not proven
- thinking tokens: -7.8% (-50.1% to +16.7%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0012 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0068

**What would change the answer on cost in dollars:** the same answer at the final size of the recording.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### toon vs compact-json

**Second question.**

**Thesis.** Work from TOON costs less than work from JSON without spaces.

**Verdict: saving not proven.**

**Quality first**

- right answer: 51 of 61 (83.6%, interval 72.4% to 90.8%), against 49 of 61 (80.3%, interval 68.7% to 88.4%); difference +3.3 points, 95% interval -11.2 to +14.3: not proven; the largest loss in one project: node-abi-data, 1 of 2 right with compact-json and 0 of 2 with toon
- answer names the fact: 60 of 61 (98.4%, interval 91.3% to 99.7%), against 58 of 61 (95.1%, interval 86.5% to 98.3%); difference +3.3 points, 95% interval -3.6 to +11.2: not asked
- nothing false beside the answer: 60 of 61 (98.4%, interval 91.3% to 99.7%), against 60 of 61 (98.4%, interval 91.3% to 99.7%); difference 0.0 points, 95% interval -5.9 to +5.9: not asked

**Evidence for the thesis**

- cost in dollars: typically -4.4%; 95% interval: -24.7% to +1.8%
- better in 6 items, worse in 4, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 10 items at least this unevenly with probability 0.7539

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- time waiting for the model in ms: +8.1% (-6.4% to +52.0%), not proven
- requests: +5.0% (-3.6% to +18.3%), not proven
- fresh input tokens: -5.0% (-28.1% to +0.9%), not proven
- output tokens: +8.0% (-8.6% to +55.0%), not proven
- thinking tokens: +8.4% (-13.5% to +78.8%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.4009 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.7539

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| toon vs json | right answer | 50 of 61 (82.0%, interval 70.5% to 89.6%) | 51 of 61 (83.6%, interval 72.4% to 90.8%) | +1.6 points, 95% interval -8.2 to +12.8 | 2 / 2 / 9 | 1.0000 | **not proven** |
| toon vs json | answer names the fact | 59 of 61 (96.7%, interval 88.8% to 99.1%) | 60 of 61 (98.4%, interval 91.3% to 99.7%) | +1.6 points, 95% interval -4.4 to +8.7 | 1 / 0 / 12 | 1.0000 | **not asked** |
| toon vs json | nothing false beside the answer | 61 of 61 (100.0%, interval 94.1% to 100.0%) | 60 of 61 (98.4%, interval 91.3% to 99.7%) | -1.6 points, 95% interval -8.7 to +4.4 | 0 / 1 / 12 | 1.0000 | **not asked** |
| compact-json vs json | right answer | 50 of 61 (82.0%, interval 70.5% to 89.6%) | 49 of 61 (80.3%, interval 68.7% to 88.4%) | -1.6 points, 95% interval -9.8 to +10.8 | 1 / 2 / 10 | 1.0000 | **not proven** |
| compact-json vs json | answer names the fact | 59 of 61 (96.7%, interval 88.8% to 99.1%) | 58 of 61 (95.1%, interval 86.5% to 98.3%) | -1.6 points, 95% interval -9.8 to +5.9 | 0 / 1 / 12 | 1.0000 | **not asked** |
| compact-json vs json | nothing false beside the answer | 61 of 61 (100.0%, interval 94.1% to 100.0%) | 60 of 61 (98.4%, interval 91.3% to 99.7%) | -1.6 points, 95% interval -8.7 to +4.4 | 0 / 1 / 12 | 1.0000 | **not asked** |
| toon vs compact-json | right answer | 49 of 61 (80.3%, interval 68.7% to 88.4%) | 51 of 61 (83.6%, interval 72.4% to 90.8%) | +3.3 points, 95% interval -11.2 to +14.3 | 2 / 1 / 10 | 0.6250 | **not proven** |
| toon vs compact-json | answer names the fact | 58 of 61 (95.1%, interval 86.5% to 98.3%) | 60 of 61 (98.4%, interval 91.3% to 99.7%) | +3.3 points, 95% interval -3.6 to +11.2 | 1 / 0 / 12 | 0.5000 | **not asked** |
| toon vs compact-json | nothing false beside the answer | 60 of 61 (98.4%, interval 91.3% to 99.7%) | 60 of 61 (98.4%, interval 91.3% to 99.7%) | 0.0 points, 95% interval -5.9 to +5.9 | 0 / 0 / 13 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| toon vs json | cost in dollars | 1.4889 | 1.2966 | -12.9% | -5.8% | -10.3% | -35.3% to -3.7% | 11 / 1 / 1 | 0.0063 | 0 | cheaper |
| toon vs json | total time in ms | 63,625 | 70,120 | +10.2% | -1.7% | +6.7% | -4.0% to +60.9% | 7 / 5 / 1 | 0.7744 | 0 | not asked |
| toon vs json | time waiting for the model in ms | 55,668 | 60,368 | +8.4% | +0.3% | +5.6% | -5.2% to +41.7% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| toon vs json | time waiting for the first token in ms | 13,683 | 14,414 | +5.3% | -5.6% | +4.4% | -6.2% to +130.1% | 9 / 3 / 1 | 0.1460 | 0 | not asked |
| toon vs json | time of the model at work in ms | 42,146 | 46,107 | +9.4% | +2.4% | +6.1% | -6.2% to +32.0% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| toon vs json | rest of the time in ms | 6,808 | 6,344 | -6.8% | +0.8% | -3.8% | -24.2% to +7.2% | 4 / 6 / 3 | 0.7539 | 0 | not asked |
| toon vs json | requests | 14.4 | 15.9 | +10.4% | 0.0% | +9.4% | -1.1% to +27.4% | 1 / 3 / 9 | 0.6250 | 0 | not proven |
| toon vs json | reasoning calls | 13.2 | 13.7 | +3.8% | 0.0% | -0.3% | -19.0% to +16.3% | 3 / 4 / 6 | 1.0000 | 0 | not asked |
| toon vs json | tokens from the cache in percent | 53.8063 | 105.786 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs json | tokens from the cache after the first request in percent | 190.364 | 189.549 | -0.4% | -0.4% | -0.4% | too few items | 0 / 0 / 2 | 1.0000 | 11 | not asked |
| toon vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| toon vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs json | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| toon vs json | wrong statements in the answer | 2.85 | 3.9 | +36.8% | 0.0% | +78.6% | +17.0% to +635.7% | 0 / 5 / 8 | 0.0625 | 0 | not asked |
| toon vs json | time to the first answer in ms | 41,784 | 45,112 | +8.0% | -0.9% | +3.7% | -4.3% to +18.3% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| toon vs json | time in tools in ms | 988.2 | 3,256 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs json | steps | 14.4 | 15.9 | +10.4% | 0.0% | +9.4% | -1.1% to +27.4% | 1 / 3 / 9 | 0.6250 | 0 | not asked |
| toon vs json | tool calls | 1.4 | 2.9 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs json | commands that asked the internet | 2 | 4.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| toon vs json | fresh input tokens | 354,867 | 304,197 | -14.3% | -5.5% | -11.2% | -36.0% to -4.7% | 13 / 0 / 0 | 0.0002 | 0 | not proven |
| toon vs json | cached input tokens | 38,426 | 78,006 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs json | output tokens | 6,560 | 7,208 | +9.9% | -3.5% | +5.2% | -7.5% to +42.3% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| toon vs json | thinking tokens | 3,419 | 3,520 | +3.0% | +2.0% | -1.9% | -19.0% to +15.9% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| compact-json vs json | cost in dollars | 1.4889 | 1.3781 | -7.4% | -6.3% | -6.3% | -9.7% to -3.3% | 12 / 1 / 0 | 0.0034 | 0 | not proven |
| compact-json vs json | total time in ms | 63,625 | 64,772 | +1.8% | +1.5% | -1.6% | -23.5% to +13.5% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| compact-json vs json | time waiting for the model in ms | 55,668 | 55,641 | 0.0% | +4.7% | -2.1% | -28.4% to +13.6% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| compact-json vs json | time waiting for the first token in ms | 13,683 | 13,252 | -3.1% | -0.4% | -2.8% | -18.3% to +8.7% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| compact-json vs json | time of the model at work in ms | 42,146 | 42,546 | +0.9% | +4.1% | -1.9% | -30.9% to +16.2% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| compact-json vs json | rest of the time in ms | 6,808 | 6,564 | -3.6% | -0.3% | -1.3% | -15.4% to +8.2% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| compact-json vs json | requests | 14.4 | 15 | +4.2% | 0.0% | +4.3% | -0.9% to +15.8% | 1 / 3 / 9 | 0.6250 | 0 | not proven |
| compact-json vs json | reasoning calls | 13.2 | 13.25 | +0.4% | 0.0% | -1.8% | -25.3% to +14.0% | 3 / 5 / 5 | 0.7266 | 0 | not asked |
| compact-json vs json | tokens from the cache in percent | 53.8063 | 90.8956 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| compact-json vs json | tokens from the cache after the first request in percent | 190.364 | 190.301 | 0.0% | 0.0% | 0.0% | too few items | 0 / 0 / 2 | 1.0000 | 11 | not asked |
| compact-json vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| compact-json vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| compact-json vs json | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| compact-json vs json | wrong statements in the answer | 2.85 | 3 | +5.3% | 0.0% | +36.4% | -4.7% to +484.4% | 1 / 3 / 9 | 0.6250 | 0 | not asked |
| compact-json vs json | time to the first answer in ms | 41,784 | 40,639 | -2.7% | +0.6% | -4.7% | -33.3% to +9.9% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| compact-json vs json | time in tools in ms | 988.2 | 2,411 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| compact-json vs json | steps | 14.4 | 15 | +4.2% | 0.0% | +4.3% | -0.9% to +15.8% | 1 / 3 / 9 | 0.6250 | 0 | not asked |
| compact-json vs json | tool calls | 1.4 | 2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| compact-json vs json | commands that asked the internet | 2 | 3.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| compact-json vs json | fresh input tokens | 354,867 | 326,476 | -8.0% | -4.3% | -6.6% | -11.6% to -4.1% | 13 / 0 / 0 | 0.0002 | 0 | not proven |
| compact-json vs json | cached input tokens | 38,426 | 52,989 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| compact-json vs json | output tokens | 6,560 | 6,700 | +2.1% | +5.3% | -2.3% | -27.8% to +16.8% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| compact-json vs json | thinking tokens | 3,419 | 3,475 | +1.6% | +6.4% | -7.8% | -50.1% to +16.7% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| toon vs compact-json | cost in dollars | 1.3781 | 1.2966 | -5.9% | -0.5% | -4.4% | -24.7% to +1.8% | 6 / 4 / 3 | 0.7539 | 0 | not proven |
| toon vs compact-json | total time in ms | 64,772 | 70,120 | +8.3% | -2.7% | +8.6% | -4.7% to +46.4% | 7 / 6 / 0 | 1.0000 | 0 | not asked |
| toon vs compact-json | time waiting for the model in ms | 55,641 | 60,368 | +8.5% | -3.2% | +8.1% | -6.4% to +52.0% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| toon vs compact-json | time waiting for the first token in ms | 13,252 | 14,414 | +8.8% | +3.2% | +7.6% | -3.5% to +31.0% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| toon vs compact-json | time of the model at work in ms | 42,546 | 46,107 | +8.4% | -5.5% | +8.5% | -8.5% to +56.7% | 7 / 6 / 0 | 1.0000 | 0 | not asked |
| toon vs compact-json | rest of the time in ms | 6,564 | 6,344 | -3.4% | +1.0% | -2.5% | -14.4% to +8.4% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| toon vs compact-json | requests | 15 | 15.9 | +6.0% | 0.0% | +5.0% | -3.6% to +18.3% | 1 / 4 / 8 | 0.3750 | 0 | not proven |
| toon vs compact-json | reasoning calls | 13.25 | 13.7 | +3.4% | 0.0% | +1.6% | -17.6% to +25.4% | 3 / 4 / 6 | 1.0000 | 0 | not asked |
| toon vs compact-json | tokens from the cache in percent | 90.8956 | 105.786 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs compact-json | tokens from the cache after the first request in percent | 190.301 | 189.549 | -0.4% | -0.4% | -0.4% | too few items | 0 / 0 / 2 | 1.0000 | 11 | not asked |
| toon vs compact-json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| toon vs compact-json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs compact-json | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| toon vs compact-json | wrong statements in the answer | 3 | 3.9 | +30.0% | 0.0% | +29.4% | +0.8% to +163.5% | 0 / 3 / 10 | 0.2500 | 0 | not asked |
| toon vs compact-json | time to the first answer in ms | 40,639 | 45,112 | +11.0% | -2.9% | +8.4% | -9.1% to +75.5% | 8 / 4 / 1 | 0.3877 | 0 | not asked |
| toon vs compact-json | time in tools in ms | 2,411 | 3,256 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs compact-json | steps | 15 | 15.9 | +6.0% | 0.0% | +5.0% | -3.6% to +18.3% | 1 / 4 / 8 | 0.3750 | 0 | not asked |
| toon vs compact-json | tool calls | 2 | 2.9 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs compact-json | commands that asked the internet | 3.2 | 4.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| toon vs compact-json | fresh input tokens | 326,476 | 304,197 | -6.8% | -0.1% | -5.0% | -28.1% to +0.9% | 5 / 2 / 6 | 0.4531 | 0 | not proven |
| toon vs compact-json | cached input tokens | 52,989 | 78,006 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs compact-json | output tokens | 6,700 | 7,208 | +7.6% | -6.3% | +8.0% | -8.6% to +55.0% | 7 / 6 / 0 | 1.0000 | 0 | not proven |
| toon vs compact-json | thinking tokens | 3,475 | 3,520 | +1.3% | +1.6% | +8.4% | -13.5% to +78.8% | 6 / 7 / 0 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: toon vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.4889 | 1.2966 | -12.9% | -10.3% | -35.3% to -3.7% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 63,625 | 70,120 | +10.2% | +6.7% | -4.0% to +60.9% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 55,668 | 60,368 | +8.4% | +5.6% | -5.2% to +41.7% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 13,683 | 14,414 | +5.3% | +4.4% | -6.2% to +130.1% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 42,146 | 46,107 | +9.4% | +6.1% | -6.2% to +32.0% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,808 | 6,344 | -6.8% | -3.8% | -24.2% to +7.2% | not asked | not measured |
| toon | requests | 13 | 13 | 14.4 | 15.9 | +10.4% | +9.4% | -1.1% to +27.4% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 13.2 | 13.7 | +3.8% | -0.3% | -19.0% to +16.3% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 53.8063 | 105.786 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 2 | 2 | 190.364 | 189.549 | -0.4% | -0.4% | too few items | not asked | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 2.85 | 3.9 | +36.8% | +78.6% | +17.0% to +635.7% | not asked | not measured |
| toon | time to the first answer in ms | 13 | 13 | 41,784 | 45,112 | +8.0% | +3.7% | -4.3% to +18.3% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 988.2 | 3,256 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 14.4 | 15.9 | +10.4% | +9.4% | -1.1% to +27.4% | not asked | not measured |
| toon | tool calls | 13 | 13 | 1.4 | 2.9 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 2 | 4.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 354,867 | 304,197 | -14.3% | -11.2% | -36.0% to -4.7% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 38,426 | 78,006 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 6,560 | 7,208 | +9.9% | +5.2% | -7.5% to +42.3% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 3,419 | 3,520 | +3.0% | -1.9% | -19.0% to +15.9% | not proven | not measured |

## By group: compact-json vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.4889 | 1.3781 | -7.4% | -6.3% | -9.7% to -3.3% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 63,625 | 64,772 | +1.8% | -1.6% | -23.5% to +13.5% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 55,668 | 55,641 | 0.0% | -2.1% | -28.4% to +13.6% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 13,683 | 13,252 | -3.1% | -2.8% | -18.3% to +8.7% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 42,146 | 42,546 | +0.9% | -1.9% | -30.9% to +16.2% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,808 | 6,564 | -3.6% | -1.3% | -15.4% to +8.2% | not asked | not measured |
| toon | requests | 13 | 13 | 14.4 | 15 | +4.2% | +4.3% | -0.9% to +15.8% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 13.2 | 13.25 | +0.4% | -1.8% | -25.3% to +14.0% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 53.8063 | 90.8956 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 2 | 2 | 190.364 | 190.301 | 0.0% | 0.0% | too few items | not asked | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 2.85 | 3 | +5.3% | +36.4% | -4.7% to +484.4% | not asked | not measured |
| toon | time to the first answer in ms | 13 | 13 | 41,784 | 40,639 | -2.7% | -4.7% | -33.3% to +9.9% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 988.2 | 2,411 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 14.4 | 15 | +4.2% | +4.3% | -0.9% to +15.8% | not asked | not measured |
| toon | tool calls | 13 | 13 | 1.4 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 2 | 3.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 354,867 | 326,476 | -8.0% | -6.6% | -11.6% to -4.1% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 38,426 | 52,989 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 6,560 | 6,700 | +2.1% | -2.3% | -27.8% to +16.8% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 3,419 | 3,475 | +1.6% | -7.8% | -50.1% to +16.7% | not proven | not measured |

## By group: toon vs compact-json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.3781 | 1.2966 | -5.9% | -4.4% | -24.7% to +1.8% | not proven | not measured |
| toon | total time in ms | 13 | 13 | 64,772 | 70,120 | +8.3% | +8.6% | -4.7% to +46.4% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 55,641 | 60,368 | +8.5% | +8.1% | -6.4% to +52.0% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 13,252 | 14,414 | +8.8% | +7.6% | -3.5% to +31.0% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 42,546 | 46,107 | +8.4% | +8.5% | -8.5% to +56.7% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,564 | 6,344 | -3.4% | -2.5% | -14.4% to +8.4% | not asked | not measured |
| toon | requests | 13 | 13 | 15 | 15.9 | +6.0% | +5.0% | -3.6% to +18.3% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 13.25 | 13.7 | +3.4% | +1.6% | -17.6% to +25.4% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 90.8956 | 105.786 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 2 | 2 | 190.301 | 189.549 | -0.4% | -0.4% | too few items | not asked | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 3 | 3.9 | +30.0% | +29.4% | +0.8% to +163.5% | not asked | not measured |
| toon | time to the first answer in ms | 13 | 13 | 40,639 | 45,112 | +11.0% | +8.4% | -9.1% to +75.5% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 2,411 | 3,256 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 15 | 15.9 | +6.0% | +5.0% | -3.6% to +18.3% | not asked | not measured |
| toon | tool calls | 13 | 13 | 2 | 2.9 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 3.2 | 4.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 326,476 | 304,197 | -6.8% | -5.0% | -28.1% to +0.9% | not proven | not measured |
| toon | cached input tokens | 13 | 13 | 52,989 | 78,006 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 6,700 | 7,208 | +7.6% | +8.0% | -8.6% to +55.0% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 3,475 | 3,520 | +1.3% | +8.4% | -13.5% to +78.8% | not proven | not measured |

## Every item: cost in dollars

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 0.106069 | 0.108268 | 0.109761 |
| `data-chrome` | 0.102051 | 0.0858608 | 0.0929008 |
| `data-cldr` | 0.092846 | 0.0865795 | 0.086977 |
| `data-cyclonedx` | 0.14881 | 0.129358 | 0.135782 |
| `data-energy` | 0.0788936 | 0.0743136 | 0.0771256 |
| `data-football` | 0.164092 | 0.154027 | 0.138196 |
| `data-kubernetes` | 0.0942176 | 0.0933316 | 0.0920436 |
| `data-mdn` | 0.0920204 | 0.0887664 | 0.0872984 |
| `data-octokit` | 0.0935416 | 0.0904776 | 0.0902116 |
| `data-otel` | 0.0783824 | 0.0767904 | 0.0770424 |
| `data-penguins` | 0.227071 | 0.111965 | 0.194867 |
| `data-trivy` | 0.116024 | 0.111797 | 0.108456 |
| `data-nodeabi` | 0.094832 | 0.0850712 | 0.087478 |

## Every item: total time in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 7,061 | 10,544 | 11,453 |
| `data-chrome` | 2,115 | 2,049 | 2,106 |
| `data-cldr` | 3,821 | 3,399 | 4,201 |
| `data-cyclonedx` | 7,241 | 6,224 | 7,713 |
| `data-energy` | 2,800 | 2,521 | 2,712 |
| `data-football` | 3,678 | 7,306 | 4,906 |
| `data-kubernetes` | 5,598 | 7,040 | 6,016 |
| `data-mdn` | 4,649 | 4,778 | 3,917 |
| `data-octokit` | 2,414 | 2,404 | 2,329 |
| `data-otel` | 4,234 | 4,339 | 4,587 |
| `data-penguins` | 3,289 | 3,154 | 3,338 |
| `data-trivy` | 10,989 | 10,800 | 9,287 |
| `data-nodeabi` | 5,736 | 5,563 | 2,208 |

## Every item: time waiting for the model in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 6,397 | 8,708 | 9,571 |
| `data-chrome` | 1,663 | 1,447 | 1,647 |
| `data-cldr` | 3,384 | 2,966 | 3,775 |
| `data-cyclonedx` | 6,560 | 5,708 | 6,923 |
| `data-energy` | 2,355 | 2,024 | 2,245 |
| `data-football` | 2,809 | 5,812 | 3,849 |
| `data-kubernetes` | 5,163 | 6,569 | 5,500 |
| `data-mdn` | 4,230 | 4,350 | 3,503 |
| `data-octokit` | 1,845 | 1,851 | 1,797 |
| `data-otel` | 3,777 | 3,825 | 3,954 |
| `data-penguins` | 2,330 | 2,476 | 2,807 |
| `data-trivy` | 9,840 | 9,583 | 8,296 |
| `data-nodeabi` | 5,316 | 5,048 | 1,774 |

## Every item: time waiting for the first token in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 973.4 | 1,782 | 1,361 |
| `data-chrome` | 997.4 | 933.8 | 1,011 |
| `data-cldr` | 662.75 | 635 | 691.75 |
| `data-cyclonedx` | 1,355 | 1,216 | 1,506 |
| `data-energy` | 777.2 | 722.8 | 737 |
| `data-football` | 754.8 | 1,363 | 930.4 |
| `data-kubernetes` | 872.6 | 892.8 | 969.2 |
| `data-mdn` | 1,015 | 1,014 | 882.8 |
| `data-octokit` | 1,041 | 938 | 1,036 |
| `data-otel` | 861.8 | 842.6 | 803.8 |
| `data-penguins` | 972.6 | 918 | 889.6 |
| `data-trivy` | 2,108 | 1,957 | 1,769 |
| `data-nodeabi` | 1,292 | 1,199 | 664.5 |

## Every item: time of the model at work in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 5,446 | 6,929 | 8,229 |
| `data-chrome` | 664.8 | 519.6 | 643.6 |
| `data-cldr` | 2,728 | 2,336 | 3,086 |
| `data-cyclonedx` | 5,208 | 4,491 | 5,423 |
| `data-energy` | 1,584 | 1,307 | 1,516 |
| `data-football` | 2,081 | 4,479 | 2,950 |
| `data-kubernetes` | 4,299 | 5,685 | 4,539 |
| `data-mdn` | 3,212 | 3,342 | 2,619 |
| `data-octokit` | 848 | 959.8 | 806.2 |
| `data-otel` | 2,921 | 2,991 | 3,166 |
| `data-penguins` | 1,392 | 1,587 | 1,941 |
| `data-trivy` | 7,733 | 7,627 | 6,509 |
| `data-nodeabi` | 4,030 | 3,854 | 1,117 |

## Every item: rest of the time in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 641.6 | 443.2 | 598.6 |
| `data-chrome` | 452.4 | 595.2 | 451.2 |
| `data-cldr` | 431 | 428 | 423.75 |
| `data-cyclonedx` | 431 | 484.2 | 453.8 |
| `data-energy` | 438.2 | 491.2 | 458.8 |
| `data-football` | 842 | 524.2 | 784.8 |
| `data-kubernetes` | 426.2 | 462.8 | 508.2 |
| `data-mdn` | 422 | 422 | 415 |
| `data-octokit` | 525.4 | 506.2 | 486.4 |
| `data-otel` | 451.2 | 505.4 | 616.8 |
| `data-penguins` | 924.2 | 649.2 | 507.2 |
| `data-trivy` | 407.6 | 411 | 433.4 |
| `data-nodeabi` | 415 | 421 | 426 |

## Every item: requests

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 1 | 1.6 | 1.4 |
| `data-chrome` | 1 | 1 | 1 |
| `data-cldr` | 1 | 1 | 1 |
| `data-cyclonedx` | 1.4 | 1.2 | 1.6 |
| `data-energy` | 1 | 1 | 1 |
| `data-football` | 1 | 1.6 | 1.2 |
| `data-kubernetes` | 1 | 1 | 1 |
| `data-mdn` | 1 | 1 | 1 |
| `data-octokit` | 1 | 1 | 1 |
| `data-otel` | 1 | 1 | 1 |
| `data-penguins` | 1 | 1 | 1 |
| `data-trivy` | 2 | 2 | 1.8 |
| `data-nodeabi` | 1 | 1.5 | 1 |

## Every item: reasoning calls

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 1 | 1.4 | 1.4 |
| `data-chrome` | 0.6 | 0.4 | 0.8 |
| `data-cldr` | 1 | 0.5 | 0.75 |
| `data-cyclonedx` | 1.4 | 1.2 | 1.6 |
| `data-energy` | 1 | 1 | 1 |
| `data-football` | 1 | 1.6 | 1.2 |
| `data-kubernetes` | 0.8 | 0.8 | 0.8 |
| `data-mdn` | 1 | 1 | 0.6 |
| `data-octokit` | 0.6 | 0.8 | 0.8 |
| `data-otel` | 1 | 1 | 1 |
| `data-penguins` | 1 | 1 | 1 |
| `data-trivy` | 1.8 | 2 | 1.8 |
| `data-nodeabi` | 1 | 1 | 0.5 |

## Every item: tokens from the cache in percent

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 0 | 14.5803 | 12.9829 |
| `data-chrome` | 0 | 0 | 0 |
| `data-cldr` | 0 | 0 | 0 |
| `data-cyclonedx` | 19.5046 | 9.6675 | 29.2867 |
| `data-energy` | 0 | 0 | 0 |
| `data-football` | 0 | 14.5686 | 9.3999 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-trivy` | 34.3017 | 42.4115 | 39.2262 |
| `data-nodeabi` | 0 | 24.5585 | 0 |

## Every item: tokens from the cache after the first request in percent

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | no data | no data | no data |
| `data-chrome` | no data | no data | no data |
| `data-cldr` | no data | no data | no data |
| `data-cyclonedx` | 94.3801 | 93.5698 | 93.765 |
| `data-energy` | no data | no data | no data |
| `data-football` | no data | no data | no data |
| `data-kubernetes` | no data | no data | no data |
| `data-mdn` | no data | no data | no data |
| `data-octokit` | no data | no data | no data |
| `data-otel` | no data | no data | no data |
| `data-penguins` | no data | no data | no data |
| `data-trivy` | 95.9836 | 95.9797 | 96.5356 |
| `data-nodeabi` | no data | no data | no data |

## Every item: cache breaks

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 0 | 0 | 0 |
| `data-chrome` | 0 | 0 | 0 |
| `data-cldr` | 0 | 0 | 0 |
| `data-cyclonedx` | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 |
| `data-football` | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-trivy` | 0 | 0 | 0 |
| `data-nodeabi` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | no data | no data | no data |
| `data-chrome` | no data | no data | no data |
| `data-cldr` | no data | no data | no data |
| `data-cyclonedx` | no data | no data | no data |
| `data-energy` | no data | no data | no data |
| `data-football` | no data | no data | no data |
| `data-kubernetes` | no data | no data | no data |
| `data-mdn` | no data | no data | no data |
| `data-octokit` | no data | no data | no data |
| `data-otel` | no data | no data | no data |
| `data-penguins` | no data | no data | no data |
| `data-trivy` | no data | no data | no data |
| `data-nodeabi` | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 100 | 100 | 100 |
| `data-chrome` | 100 | 100 | 100 |
| `data-cldr` | 100 | 100 | 100 |
| `data-cyclonedx` | 100 | 100 | 100 |
| `data-energy` | 100 | 100 | 100 |
| `data-football` | 100 | 100 | 100 |
| `data-kubernetes` | 100 | 100 | 100 |
| `data-mdn` | 100 | 100 | 100 |
| `data-octokit` | 100 | 100 | 100 |
| `data-otel` | 100 | 100 | 100 |
| `data-penguins` | 100 | 100 | 100 |
| `data-trivy` | 100 | 100 | 100 |
| `data-nodeabi` | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 0 | 0.2 | 0.2 |
| `data-chrome` | 0 | 0 | 0 |
| `data-cldr` | 0.25 | 0.5 | 0.5 |
| `data-cyclonedx` | 0 | 0 | 0 |
| `data-energy` | 0.4 | 0.4 | 0.4 |
| `data-football` | 0.2 | 0.4 | 0.2 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0.2 | 0.2 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0.2 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-trivy` | 1 | 1 | 1 |
| `data-nodeabi` | 1 | 1 | 0.5 |

## Every item: time to the first answer in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 5,432 | 4,857 | 6,821 |
| `data-chrome` | 1,806 | 1,725 | 1,777 |
| `data-cldr` | 2,656 | 2,281 | 2,952 |
| `data-cyclonedx` | 2,802 | 3,115 | 3,897 |
| `data-energy` | 2,032 | 1,914 | 1,908 |
| `data-football` | 3,058 | 2,729 | 2,905 |
| `data-kubernetes` | 3,357 | 4,614 | 3,818 |
| `data-mdn` | 3,016 | 3,156 | 2,526 |
| `data-octokit` | 1,874 | 1,857 | 1,904 |
| `data-otel` | 2,826 | 3,043 | 3,234 |
| `data-penguins` | 2,850 | 2,665 | 2,868 |
| `data-trivy` | 5,833 | 8,227 | 4,708 |
| `data-nodeabi` | 4,242 | 4,928 | 1,320 |

## Every item: time in tools in ms

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 0 | 1,390 | 1,264 |
| `data-chrome` | 0 | 0 | 0 |
| `data-cldr` | 0 | 0 | 0 |
| `data-cyclonedx` | 247.4 | 32.8 | 330.2 |
| `data-energy` | 0 | 0 | 0 |
| `data-football` | 0 | 939.4 | 240.4 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-trivy` | 740.8 | 804.8 | 576 |
| `data-nodeabi` | 0 | 88.5 | 0 |

## Every item: steps

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 1 | 1.6 | 1.4 |
| `data-chrome` | 1 | 1 | 1 |
| `data-cldr` | 1 | 1 | 1 |
| `data-cyclonedx` | 1.4 | 1.2 | 1.6 |
| `data-energy` | 1 | 1 | 1 |
| `data-football` | 1 | 1.6 | 1.2 |
| `data-kubernetes` | 1 | 1 | 1 |
| `data-mdn` | 1 | 1 | 1 |
| `data-octokit` | 1 | 1 | 1 |
| `data-otel` | 1 | 1 | 1 |
| `data-penguins` | 1 | 1 | 1 |
| `data-trivy` | 2 | 2 | 1.8 |
| `data-nodeabi` | 1 | 1.5 | 1 |

## Every item: tool calls

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 0 | 0.6 | 0.4 |
| `data-chrome` | 0 | 0 | 0 |
| `data-cldr` | 0 | 0 | 0 |
| `data-cyclonedx` | 0.4 | 0.2 | 0.6 |
| `data-energy` | 0 | 0 | 0 |
| `data-football` | 0 | 0.6 | 0.2 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-trivy` | 1 | 1 | 0.8 |
| `data-nodeabi` | 0 | 0.5 | 0 |

## Every item: commands that asked the internet

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 0 | 1.2 | 0.8 |
| `data-chrome` | 0 | 0 | 0 |
| `data-cldr` | 0 | 0 | 0 |
| `data-cyclonedx` | 0.6 | 0.4 | 0.8 |
| `data-energy` | 0 | 0 | 0 |
| `data-football` | 0 | 1.4 | 0.4 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-trivy` | 1.4 | 1.2 | 1.2 |
| `data-nodeabi` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 24,448 | 23,856 | 23,876 |
| `data-chrome` | 25,260 | 21,273 | 23,011 |
| `data-cldr` | 22,215 | 20,779 | 20,614 |
| `data-cyclonedx` | 34,769 | 30,421 | 31,285 |
| `data-energy` | 19,098 | 18,046 | 18,713 |
| `data-football` | 40,231 | 35,981 | 33,227 |
| `data-kubernetes` | 21,908 | 21,235 | 21,268 |
| `data-mdn` | 21,779 | 20,885 | 20,836 |
| `data-octokit` | 23,062 | 22,292 | 22,246 |
| `data-otel` | 18,436 | 18,089 | 18,033 |
| `data-penguins` | 56,246 | 27,433 | 47,997 |
| `data-trivy` | 25,181 | 24,269 | 23,957 |
| `data-nodeabi` | 22,234 | 19,638 | 21,413 |

## Every item: cached input tokens

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 0 | 14,940 | 9,661 |
| `data-chrome` | 0 | 0 | 0 |
| `data-cldr` | 0 | 0 | 0 |
| `data-cyclonedx` | 13,647 | 5,998 | 18,246 |
| `data-energy` | 0 | 0 | 0 |
| `data-football` | 0 | 23,968 | 6,497 |
| `data-kubernetes` | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 |
| `data-trivy` | 24,779 | 23,448 | 18,585 |
| `data-nodeabi` | 0 | 9,652 | 0 |

## Every item: output tokens

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 828 | 1,136 | 1,330 |
| `data-chrome` | 101.4 | 77.2 | 86 |
| `data-cldr` | 399 | 346.75 | 452.5 |
| `data-cyclonedx` | 837.6 | 707.8 | 882.4 |
| `data-energy` | 250.4 | 213.2 | 227.6 |
| `data-football` | 317.2 | 771.4 | 464.2 |
| `data-kubernetes` | 658.8 | 839.4 | 697.4 |
| `data-mdn` | 491 | 523.2 | 396 |
| `data-octokit` | 129.6 | 131.2 | 123 |
| `data-otel` | 464.4 | 444 | 491.6 |
| `data-penguins` | 209.2 | 223.8 | 288.4 |
| `data-trivy` | 1,283 | 1,238 | 1,078 |
| `data-nodeabi` | 590 | 556 | 183 |

## Every item: thinking tokens

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 564.2 | 554.8 | 887 |
| `data-chrome` | 54.6 | 28 | 35.4 |
| `data-cldr` | 214 | 183.25 | 265.25 |
| `data-cyclonedx` | 335.6 | 300.6 | 357 |
| `data-energy` | 120.8 | 103.4 | 101.8 |
| `data-football` | 210.8 | 327.8 | 246.8 |
| `data-kubernetes` | 281 | 437.2 | 328.4 |
| `data-mdn` | 222.4 | 252 | 181.8 |
| `data-octokit` | 48 | 52.8 | 50.4 |
| `data-otel` | 237.6 | 242.4 | 265.8 |
| `data-penguins` | 131.2 | 141.6 | 204.6 |
| `data-trivy` | 629.6 | 646 | 520.4 |
| `data-nodeabi` | 369.5 | 250.5 | 30 |

## Every item: right answer

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 5 of 5 | 4 of 5 | 4 of 5 |
| `data-chrome` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-cldr` | 2 of 4 | 4 of 4 | 2 of 4 |
| `data-cyclonedx` | 3 of 5 | 4 of 5 | 3 of 5 |
| `data-energy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-football` | 5 of 5 | 4 of 5 | 4 of 5 |
| `data-kubernetes` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-mdn` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-octokit` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-otel` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-penguins` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-trivy` | 0 of 5 | 0 of 5 | 0 of 5 |
| `data-nodeabi` | 0 of 2 | 0 of 2 | 1 of 2 |

## Every item: answer names the fact

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-chrome` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-cldr` | 4 of 4 | 4 of 4 | 4 of 4 |
| `data-cyclonedx` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-energy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-football` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-kubernetes` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-mdn` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-octokit` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-otel` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-penguins` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-trivy` | 4 of 5 | 5 of 5 | 3 of 5 |
| `data-nodeabi` | 1 of 2 | 1 of 2 | 1 of 2 |

## Every item: nothing false beside the answer

| Item | json | toon | compact-json |
|---|---|---|---|
| `data-advisory` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-chrome` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-cldr` | 4 of 4 | 4 of 4 | 4 of 4 |
| `data-cyclonedx` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-energy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-football` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-kubernetes` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-mdn` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-octokit` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-otel` | 5 of 5 | 4 of 5 | 4 of 5 |
| `data-penguins` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-trivy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `data-nodeabi` | 2 of 2 | 2 of 2 | 2 of 2 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
