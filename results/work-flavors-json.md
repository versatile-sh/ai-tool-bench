# Working from data that our flavour made shorter: the data is pasted

**The idea.** Hand over the same data as its JSON, without spaces, as TOON and as our flavour, and ask the same question.

**Question.** When somebody hands JSON to an agent and asks about it, does our flavour save at least as much money as the best other form, and is the answer as often right as with the plain JSON?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 questions and small jobs about one file of data each, in five wordings |
| **Runs** | 10 per job and side, 520 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | In 9 of the 13 files one value was changed for this test, together with everything that depends on it, so an answer from memory is wrong. The other four are unchanged. Three of their questions ask for something that is newer than 15 October 2026, and one for the score of a football match at half-time. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Thirteen files of data from 13 projects, one job in each, with one agent, one model and one effort. The same jobs as the published test of TOON. The program is ours, so we tested our own tool. It was developed on other files; its exam without a model used the 17 files of the test toon-json. The JSON stands as its project stores it. Every question asks for one value. This is the final size, 10 runs for each job and side. Both sizes were written down before the first session. We saw the numbers of the first 5 runs before the other 5 were recorded. The program had no public address when it was recorded; this page is published only after that address answers with the hash of the recorded program. Version tested: flavors 1.0.0. The computer was busy at times: all times of 4 of 130 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 14 of 130 rounds, because the processors were at work right before. Everything else of these rounds counts. 5 of 520 sessions found their whole text in the cache (json 1, compact-json 2, toon 1, flavors 1). They are counted at the price of storing it. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| json (the reference) | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 130 of 130 (100.0%, interval 97.1% to 100.0%) | 1.4709 | the reference | 52,476 | the reference | 45,709 | the reference | 12,219 | the reference | 33,610 | the reference | 6,179 | the reference | 13.9 | the reference | 12.4 | the reference | 1.223 | the reference | 94.97 | the reference | 0 | the reference | no data | no data | 97.69 | the reference | 0.8 | the reference | 33,546 | the reference | 464.778 | the reference | 13.9 | the reference | 0.9 | the reference | 1.2 | the reference | 354,221 | the reference | 22,530 | the reference | 5,182 | the reference | 2,377 | the reference |
| flavors | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 130 of 130 (100.0%, interval 97.1% to 100.0%) | 1.2218 | -13.8% (-33.1% to -7.1%) | 50,879 | -1.9% (-7.6% to +3.6%) | 44,294 | -2.0% (-8.6% to +4.4%) | 11,598 | -3.7% (-10.1% to +2.1%) | 32,818 | -1.6% (-11.0% to +6.4%) | 6,184 | 0.0% (-1.7% to +2.1%) | 13.6 | -1.3% (-2.6% to +0.3%) | 12.3 | -0.1% (-7.3% to +9.6%) | 1.135 | none in most jobs | 96.83 | +2.0% | 0 | none in most jobs | no data | no data | 97.69 | 0.0% (0.0% to 0.0%) | 0.5 | none in most jobs | 34,494 | +2.6% (-2.3% to +7.3%) | 257.667 | none in most jobs | 13.6 | -1.3% (-2.6% to +0.3%) | 0.6 | none in most jobs | 0.6 | none in most jobs | 292,597 | -13.9% (-32.9% to -7.0%) | 12,891 | none in most jobs | 5,017 | -2.4% (-10.7% to +5.0%) | 2,602 | +7.6% (-2.4% to +16.5%) |
| toon | right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 129 of 130 (99.2%, interval 95.8% to 99.9%) | 1.2812 | -10.1% (-32.9% to -3.3%) | 57,915 | +8.0% (+1.6% to +20.8%) | 50,658 | +8.2% (+1.0% to +19.4%) | 13,199 | +6.3% (+1.5% to +23.4%) | 37,570 | +8.2% (-1.3% to +19.8%) | 6,212 | +0.4% (-1.6% to +3.2%) | 14.5 | +3.6% (+0.2% to +12.3%) | 13.5 | +8.4% (+1.3% to +18.3%) | 2.181 | none in most jobs | 95.13 | +0.2% | 0 | none in most jobs | no data | no data | 99.23 | +1.7% (-0.2% to +3.5%) | 1.1 | none in most jobs | 36,799 | +8.3% (+1.0% to +18.9%) | 952.847 | none in most jobs | 14.5 | +3.6% (+0.2% to +12.3%) | 1.6 | none in most jobs | 1.7 | none in most jobs | 304,939 | -10.8% (-35.3% to -4.1%) | 34,982 | none in most jobs | 5,798 | +8.4% (-0.3% to +19.4%) | 2,776 | +10.3% (-3.5% to +25.0%) |
| compact-json | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 130 of 130 (100.0%, interval 97.1% to 100.0%) | 1.3642 | -6.2% (-9.2% to -4.0%) | 51,134 | -1.2% (-5.6% to +3.6%) | 44,510 | -1.2% (-6.0% to +4.6%) | 10,941 | -8.6% (-17.3% to -3.8%) | 33,680 | +1.3% (-4.6% to +10.2%) | 6,185 | +0.1% (-1.0% to +1.2%) | 13.4 | -2.3% (-4.6% to +0.6%) | 12.4 | +1.9% (-5.0% to +9.7%) | 0.5994 | none in most jobs | 94.27 | -0.7% | 0 | none in most jobs | no data | no data | 97.69 | 0.0% (0.0% to 0.0%) | 0.8 | none in most jobs | 34,018 | +0.8% (-5.5% to +6.2%) | 305 | none in most jobs | 13.4 | -2.3% (-4.6% to +0.6%) | 0.4 | none in most jobs | 0.5 | none in most jobs | 327,934 | -6.2% (-9.5% to -4.1%) | 9,488 | none in most jobs | 5,160 | +1.1% (-4.2% to +9.6%) | 2,543 | +5.1% (-7.1% to +17.7%) |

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

### flavors vs json

**Main question**, named before the recording.

**Thesis.** Work from our flavour costs less than work from the JSON that the program wrote.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -13.8%; 95% interval: -33.1% to -7.1%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: -13.9% (-32.9% to -7.0%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -2.0% (-8.6% to +4.4%), not proven
- requests: -1.3% (-2.6% to +0.3%), not proven
- output tokens: -2.4% (-10.7% to +5.0%), not proven
- thinking tokens: +7.6% (-2.4% to +16.5%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -7.1%).

**What this test could have seen on cost in dollars:** a real change of -20.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### flavors vs toon

**Second question.**

**Thesis.** Work from our flavour costs less than work from TOON.

**Verdict: cheaper in most of the examples that changed (4 did not), and quality held on these jobs.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 129 of 130 (99.2%, interval 95.8% to 99.9%); difference +0.8 points, 95% interval -2.1 to +4.2: held on these jobs; no project has fewer right answers than before
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 129 of 130 (99.2%, interval 95.8% to 99.9%); difference +0.8 points, 95% interval -2.1 to +4.2: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -4.1%; 95% interval: -10.9% to -1.8%
- better in 9 items, worse in 0, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.0039
- fresh input tokens: -3.5% (-11.1% to -1.3%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- 4 of 13 items changed by less than that; the median change is -2.5%
- time waiting for the model in ms: -9.4% (-17.2% to -2.7%), not proven
- requests: -4.7% (-18.4% to -0.2%), not proven
- output tokens: -10.0% (-17.9% to -2.2%), not proven
- thinking tokens: -2.5% (-11.8% to +7.3%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 4 second questions of this test at once: the coin test becomes 0.0117

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -1.8%).

**What this test could have seen on cost in dollars:** a real change of -8.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 4 second questions at once.

### flavors vs compact-json

**Second question.**

**Thesis.** Work from our flavour costs less than work from JSON without spaces.

**Verdict: cheaper in most of the examples that changed (4 did not), and quality held on these jobs.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -8.2%; 95% interval: -30.1% to -2.5%
- better in 9 items, worse in 0, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.0039
- fresh input tokens: -8.3% (-29.5% to -2.5%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- 4 of 13 items changed by less than that; the median change is -4.2%
- time waiting for the model in ms: -0.8% (-6.5% to +4.4%), not proven
- requests: +1.0% (-0.3% to +2.1%), not proven
- output tokens: -3.5% (-10.6% to +5.4%), not proven
- thinking tokens: +2.4% (-10.1% to +15.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0015 over every combination, which agrees
- ask all 4 second questions of this test at once: the coin test becomes 0.0117

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -2.5%).

**What this test could have seen on cost in dollars:** a real change of -20.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 4 second questions at once.

### toon vs json

**Second question.**

**Thesis.** Work from TOON costs less than work from the JSON that the program wrote.

**Verdict: cheaper in most of the examples that changed (2 did not), and quality held on these jobs.**

**Quality first**

- right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference -0.8 points, 95% interval -4.2 to +2.1: held on these jobs; the largest loss in one project: browser-data, 10 of 10 right with json and 9 of 10 with toon
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 129 of 130 (99.2%, interval 95.8% to 99.9%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference -0.8 points, 95% interval -4.2 to +2.1: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -10.1%; 95% interval: -32.9% to -3.3%
- better in 10 items, worse in 1, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.0117
- fresh input tokens: -10.8% (-35.3% to -4.1%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: +8.2% (+1.0% to +19.4%), not proven
- requests: +3.6% (+0.2% to +12.3%), not proven
- output tokens: +8.4% (-0.3% to +19.4%), not proven
- thinking tokens: +10.3% (-3.5% to +25.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 over every combination, which agrees
- ask all 4 second questions of this test at once: the coin test becomes 0.0117

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -3.3%).

**What this test could have seen on cost in dollars:** a real change of -24.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 4 second questions at once.

### compact-json vs json

**Second question.**

**Thesis.** Work from JSON without spaces costs less than work from the JSON that the program wrote.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: held on these jobs; no project has fewer right answers than before
- answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked
- nothing false beside the answer: 130 of 130 (100.0%, interval 97.1% to 100.0%), against 130 of 130 (100.0%, interval 97.1% to 100.0%); difference 0.0 points, 95% interval -2.9 to +2.9: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -6.2%; 95% interval: -9.2% to -4.0%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: -6.2% (-9.5% to -4.1%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -1.2% (-6.0% to +4.6%), not proven
- requests: -2.3% (-4.6% to +0.6%), not proven
- output tokens: +1.1% (-4.2% to +9.6%), not proven
- thinking tokens: +5.1% (-7.1% to +17.7%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 4 second questions of this test at once: the coin test becomes 0.0010

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -4.0%).

**What this test could have seen on cost in dollars:** a real change of -7.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 4 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| flavors vs json | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| flavors vs json | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| flavors vs json | nothing false beside the answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| flavors vs toon | right answer | 129 of 130 (99.2%, interval 95.8% to 99.9%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | +0.8 points, 95% interval -2.1 to +4.2 | 1 / 0 / 12 | 1.0000 | **held on these jobs** |
| flavors vs toon | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| flavors vs toon | nothing false beside the answer | 129 of 130 (99.2%, interval 95.8% to 99.9%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | +0.8 points, 95% interval -2.1 to +4.2 | 1 / 0 / 12 | 1.0000 | **not asked** |
| flavors vs compact-json | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| flavors vs compact-json | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| flavors vs compact-json | nothing false beside the answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| toon vs json | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 129 of 130 (99.2%, interval 95.8% to 99.9%) | -0.8 points, 95% interval -4.2 to +2.1 | 0 / 1 / 12 | 1.0000 | **held on these jobs** |
| toon vs json | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| toon vs json | nothing false beside the answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 129 of 130 (99.2%, interval 95.8% to 99.9%) | -0.8 points, 95% interval -4.2 to +2.1 | 0 / 1 / 12 | 1.0000 | **not asked** |
| compact-json vs json | right answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| compact-json vs json | answer names the fact | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |
| compact-json vs json | nothing false beside the answer | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 130 of 130 (100.0%, interval 97.1% to 100.0%) | 0.0 points, 95% interval -2.9 to +2.9 | 0 / 0 / 13 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| flavors vs json | cost in dollars | 1.4709 | 1.2218 | -16.9% | -8.1% | -13.8% | -33.1% to -7.1% | 13 / 0 / 0 | 0.0002 | 0 | cheaper |
| flavors vs json | total time in ms | 52,476 | 50,879 | -3.0% | +0.2% | -1.9% | -7.6% to +3.6% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| flavors vs json | time waiting for the model in ms | 45,709 | 44,294 | -3.1% | 0.0% | -2.0% | -8.6% to +4.4% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| flavors vs json | time waiting for the first token in ms | 12,219 | 11,598 | -5.1% | -1.1% | -3.7% | -10.1% to +2.1% | 7 / 4 / 2 | 0.5488 | 0 | not asked |
| flavors vs json | time of the model at work in ms | 33,610 | 32,818 | -2.4% | +1.2% | -1.6% | -11.0% to +6.4% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| flavors vs json | rest of the time in ms | 6,179 | 6,184 | +0.1% | -0.9% | 0.0% | -1.7% to +2.1% | 6 / 5 / 2 | 1.0000 | 0 | not asked |
| flavors vs json | requests | 13.9 | 13.6 | -2.2% | 0.0% | -1.3% | -2.6% to +0.3% | 1 / 0 / 12 | 1.0000 | 0 | not proven |
| flavors vs json | reasoning calls | 12.4 | 12.3 | -0.8% | 0.0% | -0.1% | -7.3% to +9.6% | 3 / 2 / 8 | 1.0000 | 0 | not asked |
| flavors vs json | tokens from the cache in percent | 1.223 | 1.135 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| flavors vs json | tokens from the cache after the first request in percent | 94.97 | 96.83 | +2.0% | +2.0% | +2.0% | too few items | 1 / 0 / 0 | 1.0000 | 12 | not asked |
| flavors vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| flavors vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| flavors vs json | facts kept in the answer in percent | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| flavors vs json | wrong statements in the answer | 0.8 | 0.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| flavors vs json | time to the first answer in ms | 33,546 | 34,494 | +2.8% | +2.7% | +2.6% | -2.3% to +7.3% | 4 / 8 / 1 | 0.3877 | 0 | not asked |
| flavors vs json | time in tools in ms | 464.778 | 257.667 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| flavors vs json | steps | 13.9 | 13.6 | -2.2% | 0.0% | -1.3% | -2.6% to +0.3% | 1 / 0 / 12 | 1.0000 | 0 | not asked |
| flavors vs json | tool calls | 0.9 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| flavors vs json | commands that asked the internet | 1.2 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| flavors vs json | fresh input tokens | 354,221 | 292,597 | -17.4% | -8.0% | -13.9% | -32.9% to -7.0% | 13 / 0 / 0 | 0.0002 | 0 | fewer fresh input tokens |
| flavors vs json | cached input tokens | 22,530 | 12,891 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| flavors vs json | output tokens | 5,182 | 5,017 | -3.2% | +3.9% | -2.4% | -10.7% to +5.0% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| flavors vs json | thinking tokens | 2,377 | 2,602 | +9.5% | +9.7% | +7.6% | -2.4% to +16.5% | 2 / 11 / 0 | 0.0225 | 0 | not proven |
| flavors vs toon | cost in dollars | 1.2812 | 1.2218 | -4.6% | -2.5% | -4.1% | -10.9% to -1.8% | 9 / 0 / 4 | 0.0039 | 0 | cheaper |
| flavors vs toon | total time in ms | 57,915 | 50,879 | -12.1% | -7.0% | -9.2% | -17.9% to -3.0% | 8 / 3 / 2 | 0.2266 | 0 | not asked |
| flavors vs toon | time waiting for the model in ms | 50,658 | 44,294 | -12.6% | -7.2% | -9.4% | -17.2% to -2.7% | 9 / 3 / 1 | 0.1460 | 0 | not proven |
| flavors vs toon | time waiting for the first token in ms | 13,199 | 11,598 | -12.1% | -3.1% | -9.4% | -23.1% to -1.4% | 7 / 5 / 1 | 0.7744 | 0 | not asked |
| flavors vs toon | time of the model at work in ms | 37,570 | 32,818 | -12.6% | -7.9% | -9.1% | -16.8% to -0.6% | 10 / 3 / 0 | 0.0923 | 0 | not asked |
| flavors vs toon | rest of the time in ms | 6,212 | 6,184 | -0.5% | +0.4% | -0.4% | -2.9% to +2.1% | 5 / 5 / 3 | 1.0000 | 0 | not asked |
| flavors vs toon | requests | 14.5 | 13.6 | -6.2% | 0.0% | -4.7% | -18.4% to -0.2% | 3 / 0 / 10 | 0.2500 | 0 | not proven |
| flavors vs toon | reasoning calls | 13.5 | 12.3 | -8.9% | 0.0% | -7.7% | -19.9% to +0.8% | 5 / 2 / 6 | 0.4531 | 0 | not asked |
| flavors vs toon | tokens from the cache in percent | 2.181 | 1.135 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| flavors vs toon | tokens from the cache after the first request in percent | 95.13 | 96.83 | +1.8% | +1.8% | +1.8% | too few items | 1 / 0 / 0 | 1.0000 | 12 | not asked |
| flavors vs toon | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| flavors vs toon | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| flavors vs toon | facts kept in the answer in percent | 99.23 | 97.69 | -1.6% | 0.0% | -1.7% | -3.4% to +0.2% | 0 / 2 / 11 | 0.5000 | 0 | not asked |
| flavors vs toon | wrong statements in the answer | 1.1 | 0.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| flavors vs toon | time to the first answer in ms | 36,799 | 34,494 | -6.3% | -3.9% | -5.3% | -12.9% to -0.3% | 7 / 5 / 1 | 0.7744 | 0 | not asked |
| flavors vs toon | time in tools in ms | 952.847 | 257.667 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| flavors vs toon | steps | 14.5 | 13.6 | -6.2% | 0.0% | -4.7% | -18.4% to -0.2% | 3 / 0 / 10 | 0.2500 | 0 | not asked |
| flavors vs toon | tool calls | 1.6 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| flavors vs toon | commands that asked the internet | 1.7 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| flavors vs toon | fresh input tokens | 304,939 | 292,597 | -4.0% | -1.3% | -3.5% | -11.1% to -1.3% | 8 / 0 / 5 | 0.0078 | 0 | fewer fresh input tokens |
| flavors vs toon | cached input tokens | 34,982 | 12,891 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| flavors vs toon | output tokens | 5,798 | 5,017 | -13.5% | -11.0% | -10.0% | -17.9% to -2.2% | 9 / 3 / 1 | 0.1460 | 0 | not proven |
| flavors vs toon | thinking tokens | 2,776 | 2,602 | -6.2% | +1.1% | -2.5% | -11.8% to +7.3% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| flavors vs compact-json | cost in dollars | 1.3642 | 1.2218 | -10.4% | -4.2% | -8.2% | -30.1% to -2.5% | 9 / 0 / 4 | 0.0039 | 0 | cheaper |
| flavors vs compact-json | total time in ms | 51,134 | 50,879 | -0.5% | +0.4% | -0.7% | -5.3% to +3.7% | 6 / 6 / 1 | 1.0000 | 0 | not asked |
| flavors vs compact-json | time waiting for the model in ms | 44,510 | 44,294 | -0.5% | -0.5% | -0.8% | -6.5% to +4.4% | 6 / 6 / 1 | 1.0000 | 0 | not proven |
| flavors vs compact-json | time waiting for the first token in ms | 10,941 | 11,598 | +6.0% | +4.6% | +5.4% | +0.4% to +10.9% | 2 / 10 / 1 | 0.0386 | 0 | not asked |
| flavors vs compact-json | time of the model at work in ms | 33,680 | 32,818 | -2.6% | -1.2% | -2.9% | -10.9% to +5.3% | 7 / 5 / 1 | 0.7744 | 0 | not asked |
| flavors vs compact-json | rest of the time in ms | 6,185 | 6,184 | 0.0% | -0.2% | -0.1% | -2.0% to +2.3% | 5 / 5 / 3 | 1.0000 | 0 | not asked |
| flavors vs compact-json | requests | 13.4 | 13.6 | +1.5% | 0.0% | +1.0% | -0.3% to +2.1% | 0 / 1 / 12 | 1.0000 | 0 | not proven |
| flavors vs compact-json | reasoning calls | 12.4 | 12.3 | -0.8% | 0.0% | -1.9% | -15.3% to +4.0% | 2 / 3 / 8 | 1.0000 | 0 | not asked |
| flavors vs compact-json | tokens from the cache in percent | 0.5994 | 1.135 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| flavors vs compact-json | tokens from the cache after the first request in percent | 94.27 | 96.83 | +2.7% | +2.7% | +2.7% | too few items | 1 / 0 / 0 | 1.0000 | 12 | not asked |
| flavors vs compact-json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| flavors vs compact-json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| flavors vs compact-json | facts kept in the answer in percent | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| flavors vs compact-json | wrong statements in the answer | 0.8 | 0.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| flavors vs compact-json | time to the first answer in ms | 34,018 | 34,494 | +1.4% | +7.7% | +1.8% | -4.8% to +7.4% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| flavors vs compact-json | time in tools in ms | 305 | 257.667 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| flavors vs compact-json | steps | 13.4 | 13.6 | +1.5% | 0.0% | +1.0% | -0.3% to +2.1% | 0 / 1 / 12 | 1.0000 | 0 | not asked |
| flavors vs compact-json | tool calls | 0.4 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| flavors vs compact-json | commands that asked the internet | 0.5 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| flavors vs compact-json | fresh input tokens | 327,934 | 292,597 | -10.8% | -3.8% | -8.3% | -29.5% to -2.5% | 8 / 0 / 5 | 0.0078 | 0 | fewer fresh input tokens |
| flavors vs compact-json | cached input tokens | 9,488 | 12,891 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| flavors vs compact-json | output tokens | 5,160 | 5,017 | -2.8% | -2.3% | -3.5% | -10.6% to +5.4% | 7 / 4 / 2 | 0.5488 | 0 | not proven |
| flavors vs compact-json | thinking tokens | 2,543 | 2,602 | +2.3% | +1.5% | +2.4% | -10.1% to +15.1% | 6 / 7 / 0 | 1.0000 | 0 | not proven |
| toon vs json | cost in dollars | 1.4709 | 1.2812 | -12.9% | -3.9% | -10.1% | -32.9% to -3.3% | 10 / 1 / 2 | 0.0117 | 0 | cheaper |
| toon vs json | total time in ms | 52,476 | 57,915 | +10.4% | +7.3% | +8.0% | +1.6% to +20.8% | 5 / 8 / 0 | 0.5811 | 0 | not asked |
| toon vs json | time waiting for the model in ms | 45,709 | 50,658 | +10.8% | +9.0% | +8.2% | +1.0% to +19.4% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| toon vs json | time waiting for the first token in ms | 12,219 | 13,199 | +8.0% | +3.7% | +6.3% | +1.5% to +23.4% | 2 / 9 / 2 | 0.0654 | 0 | not asked |
| toon vs json | time of the model at work in ms | 33,610 | 37,570 | +11.8% | +12.4% | +8.2% | -1.3% to +19.8% | 5 / 8 / 0 | 0.5811 | 0 | not asked |
| toon vs json | rest of the time in ms | 6,179 | 6,212 | +0.5% | +0.8% | +0.4% | -1.6% to +3.2% | 4 / 5 / 4 | 1.0000 | 0 | not asked |
| toon vs json | requests | 13.9 | 14.5 | +4.3% | 0.0% | +3.6% | +0.2% to +12.3% | 0 / 3 / 10 | 0.2500 | 0 | not proven |
| toon vs json | reasoning calls | 12.4 | 13.5 | +8.9% | 0.0% | +8.4% | +1.3% to +18.3% | 1 / 6 / 6 | 0.1250 | 0 | not asked |
| toon vs json | tokens from the cache in percent | 1.223 | 2.181 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| toon vs json | tokens from the cache after the first request in percent | 94.97 | 95.13 | +0.2% | +0.2% | +0.2% | too few items | 0 / 0 / 1 | 1.0000 | 12 | not asked |
| toon vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| toon vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| toon vs json | facts kept in the answer in percent | 97.69 | 99.23 | +1.6% | 0.0% | +1.7% | -0.2% to +3.5% | 2 / 0 / 11 | 0.5000 | 0 | not asked |
| toon vs json | wrong statements in the answer | 0.8 | 1.1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) |
| toon vs json | time to the first answer in ms | 33,546 | 36,799 | +9.7% | +2.8% | +8.3% | +1.0% to +18.9% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| toon vs json | time in tools in ms | 464.778 | 952.847 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| toon vs json | steps | 13.9 | 14.5 | +4.3% | 0.0% | +3.6% | +0.2% to +12.3% | 0 / 3 / 10 | 0.2500 | 0 | not asked |
| toon vs json | tool calls | 0.9 | 1.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| toon vs json | commands that asked the internet | 1.2 | 1.7 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) |
| toon vs json | fresh input tokens | 354,221 | 304,939 | -13.9% | -3.9% | -10.8% | -35.3% to -4.1% | 13 / 0 / 0 | 0.0002 | 0 | fewer fresh input tokens |
| toon vs json | cached input tokens | 22,530 | 34,982 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| toon vs json | output tokens | 5,182 | 5,798 | +11.9% | +12.8% | +8.4% | -0.3% to +19.4% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| toon vs json | thinking tokens | 2,377 | 2,776 | +16.7% | +14.9% | +10.3% | -3.5% to +25.0% | 5 / 7 / 1 | 0.7744 | 0 | not proven |
| compact-json vs json | cost in dollars | 1.4709 | 1.3642 | -7.3% | -4.1% | -6.2% | -9.2% to -4.0% | 13 / 0 / 0 | 0.0002 | 0 | cheaper |
| compact-json vs json | total time in ms | 52,476 | 51,134 | -2.6% | +0.1% | -1.2% | -5.6% to +3.6% | 5 / 5 / 3 | 1.0000 | 0 | not asked |
| compact-json vs json | time waiting for the model in ms | 45,709 | 44,510 | -2.6% | +0.3% | -1.2% | -6.0% to +4.6% | 5 / 5 / 3 | 1.0000 | 0 | not proven |
| compact-json vs json | time waiting for the first token in ms | 12,219 | 10,941 | -10.5% | -6.9% | -8.6% | -17.3% to -3.8% | 10 / 2 / 1 | 0.0386 | 0 | not asked |
| compact-json vs json | time of the model at work in ms | 33,610 | 33,680 | +0.2% | +2.2% | +1.3% | -4.6% to +10.2% | 5 / 8 / 0 | 0.5811 | 0 | not asked |
| compact-json vs json | rest of the time in ms | 6,179 | 6,185 | +0.1% | 0.0% | +0.1% | -1.0% to +1.2% | 4 / 5 / 4 | 1.0000 | 0 | not asked |
| compact-json vs json | requests | 13.9 | 13.4 | -3.6% | 0.0% | -2.3% | -4.6% to +0.6% | 1 / 0 / 12 | 1.0000 | 0 | not proven |
| compact-json vs json | reasoning calls | 12.4 | 12.4 | 0.0% | 0.0% | +1.9% | -5.0% to +9.7% | 3 / 4 / 6 | 1.0000 | 0 | not asked |
| compact-json vs json | tokens from the cache in percent | 1.223 | 0.5994 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| compact-json vs json | tokens from the cache after the first request in percent | 94.97 | 94.27 | -0.7% | -0.7% | -0.7% | too few items | 0 / 0 / 1 | 1.0000 | 12 | not asked |
| compact-json vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| compact-json vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| compact-json vs json | facts kept in the answer in percent | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| compact-json vs json | wrong statements in the answer | 0.8 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| compact-json vs json | time to the first answer in ms | 33,546 | 34,018 | +1.4% | +1.8% | +0.8% | -5.5% to +6.2% | 5 / 7 / 1 | 0.7744 | 0 | not asked |
| compact-json vs json | time in tools in ms | 464.778 | 305 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| compact-json vs json | steps | 13.9 | 13.4 | -3.6% | 0.0% | -2.3% | -4.6% to +0.6% | 1 / 0 / 12 | 1.0000 | 0 | not asked |
| compact-json vs json | tool calls | 0.9 | 0.4 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| compact-json vs json | commands that asked the internet | 1.2 | 0.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| compact-json vs json | fresh input tokens | 354,221 | 327,934 | -7.4% | -4.2% | -6.2% | -9.5% to -4.1% | 13 / 0 / 0 | 0.0002 | 0 | fewer fresh input tokens |
| compact-json vs json | cached input tokens | 22,530 | 9,488 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| compact-json vs json | output tokens | 5,182 | 5,160 | -0.4% | +0.8% | +1.1% | -4.2% to +9.6% | 5 / 6 / 2 | 1.0000 | 0 | not proven |
| compact-json vs json | thinking tokens | 2,377 | 2,543 | +7.0% | +10.2% | +5.1% | -7.1% to +17.7% | 5 / 8 / 0 | 0.5811 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: flavors vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.4709 | 1.2218 | -16.9% | -13.8% | -33.1% to -7.1% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 52,476 | 50,879 | -3.0% | -1.9% | -7.6% to +3.6% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 45,709 | 44,294 | -3.1% | -2.0% | -8.6% to +4.4% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 12,219 | 11,598 | -5.1% | -3.7% | -10.1% to +2.1% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 33,610 | 32,818 | -2.4% | -1.6% | -11.0% to +6.4% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,179 | 6,184 | +0.1% | 0.0% | -1.7% to +2.1% | not asked | not measured |
| toon | requests | 13 | 13 | 13.9 | 13.6 | -2.2% | -1.3% | -2.6% to +0.3% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 12.4 | 12.3 | -0.8% | -0.1% | -7.3% to +9.6% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 1.223 | 1.135 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 1 | 1 | 94.97 | 96.83 | +2.0% | +2.0% | too few items | not asked | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 0.8 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| toon | time to the first answer in ms | 13 | 13 | 33,546 | 34,494 | +2.8% | +2.6% | -2.3% to +7.3% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 464.778 | 257.667 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 13.9 | 13.6 | -2.2% | -1.3% | -2.6% to +0.3% | not asked | not measured |
| toon | tool calls | 13 | 13 | 0.9 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 1.2 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 354,221 | 292,597 | -17.4% | -13.9% | -32.9% to -7.0% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 22,530 | 12,891 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,182 | 5,017 | -3.2% | -2.4% | -10.7% to +5.0% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,377 | 2,602 | +9.5% | +7.6% | -2.4% to +16.5% | not proven | not measured |

## By group: flavors vs toon

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.2812 | 1.2218 | -4.6% | -4.1% | -10.9% to -1.8% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 57,915 | 50,879 | -12.1% | -9.2% | -17.9% to -3.0% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 50,658 | 44,294 | -12.6% | -9.4% | -17.2% to -2.7% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 13,199 | 11,598 | -12.1% | -9.4% | -23.1% to -1.4% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 37,570 | 32,818 | -12.6% | -9.1% | -16.8% to -0.6% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,212 | 6,184 | -0.5% | -0.4% | -2.9% to +2.1% | not asked | not measured |
| toon | requests | 13 | 13 | 14.5 | 13.6 | -6.2% | -4.7% | -18.4% to -0.2% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 13.5 | 12.3 | -8.9% | -7.7% | -19.9% to +0.8% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 2.181 | 1.135 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 1 | 1 | 95.13 | 96.83 | +1.8% | +1.8% | too few items | not asked | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 99.23 | 97.69 | -1.6% | -1.7% | -3.4% to +0.2% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 1.1 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | time to the first answer in ms | 13 | 13 | 36,799 | 34,494 | -6.3% | -5.3% | -12.9% to -0.3% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 952.847 | 257.667 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 14.5 | 13.6 | -6.2% | -4.7% | -18.4% to -0.2% | not asked | not measured |
| toon | tool calls | 13 | 13 | 1.6 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 1.7 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 304,939 | 292,597 | -4.0% | -3.5% | -11.1% to -1.3% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 34,982 | 12,891 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,798 | 5,017 | -13.5% | -10.0% | -17.9% to -2.2% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,776 | 2,602 | -6.2% | -2.5% | -11.8% to +7.3% | not proven | not measured |

## By group: flavors vs compact-json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.3642 | 1.2218 | -10.4% | -8.2% | -30.1% to -2.5% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 51,134 | 50,879 | -0.5% | -0.7% | -5.3% to +3.7% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 44,510 | 44,294 | -0.5% | -0.8% | -6.5% to +4.4% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 10,941 | 11,598 | +6.0% | +5.4% | +0.4% to +10.9% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 33,680 | 32,818 | -2.6% | -2.9% | -10.9% to +5.3% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,185 | 6,184 | 0.0% | -0.1% | -2.0% to +2.3% | not asked | not measured |
| toon | requests | 13 | 13 | 13.4 | 13.6 | +1.5% | +1.0% | -0.3% to +2.1% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 12.4 | 12.3 | -0.8% | -1.9% | -15.3% to +4.0% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 0.5994 | 1.135 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 1 | 1 | 94.27 | 96.83 | +2.7% | +2.7% | too few items | not asked | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 0.8 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | time to the first answer in ms | 13 | 13 | 34,018 | 34,494 | +1.4% | +1.8% | -4.8% to +7.4% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 305 | 257.667 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 13.4 | 13.6 | +1.5% | +1.0% | -0.3% to +2.1% | not asked | not measured |
| toon | tool calls | 13 | 13 | 0.4 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 0.5 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 327,934 | 292,597 | -10.8% | -8.3% | -29.5% to -2.5% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 9,488 | 12,891 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,160 | 5,017 | -2.8% | -3.5% | -10.6% to +5.4% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,543 | 2,602 | +2.3% | +2.4% | -10.1% to +15.1% | not proven | not measured |

## By group: toon vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.4709 | 1.2812 | -12.9% | -10.1% | -32.9% to -3.3% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 52,476 | 57,915 | +10.4% | +8.0% | +1.6% to +20.8% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 45,709 | 50,658 | +10.8% | +8.2% | +1.0% to +19.4% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 12,219 | 13,199 | +8.0% | +6.3% | +1.5% to +23.4% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 33,610 | 37,570 | +11.8% | +8.2% | -1.3% to +19.8% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,179 | 6,212 | +0.5% | +0.4% | -1.6% to +3.2% | not asked | not measured |
| toon | requests | 13 | 13 | 13.9 | 14.5 | +4.3% | +3.6% | +0.2% to +12.3% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 12.4 | 13.5 | +8.9% | +8.4% | +1.3% to +18.3% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 1.223 | 2.181 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 1 | 1 | 94.97 | 95.13 | +0.2% | +0.2% | too few items | not asked | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 97.69 | 99.23 | +1.6% | +1.7% | -0.2% to +3.5% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 0.8 | 1.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 13 jobs have any) | not measured |
| toon | time to the first answer in ms | 13 | 13 | 33,546 | 36,799 | +9.7% | +8.3% | +1.0% to +18.9% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 464.778 | 952.847 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 13.9 | 14.5 | +4.3% | +3.6% | +0.2% to +12.3% | not asked | not measured |
| toon | tool calls | 13 | 13 | 0.9 | 1.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 1.2 | 1.7 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 354,221 | 304,939 | -13.9% | -10.8% | -35.3% to -4.1% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 22,530 | 34,982 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,182 | 5,798 | +11.9% | +8.4% | -0.3% to +19.4% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,377 | 2,776 | +16.7% | +10.3% | -3.5% to +25.0% | not proven | not measured |

## By group: compact-json vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| toon | cost in dollars | 13 | 13 | 1.4709 | 1.3642 | -7.3% | -6.2% | -9.2% to -4.0% | cheaper | not measured |
| toon | total time in ms | 13 | 13 | 52,476 | 51,134 | -2.6% | -1.2% | -5.6% to +3.6% | not asked | not measured |
| toon | time waiting for the model in ms | 13 | 13 | 45,709 | 44,510 | -2.6% | -1.2% | -6.0% to +4.6% | not proven | not measured |
| toon | time waiting for the first token in ms | 13 | 13 | 12,219 | 10,941 | -10.5% | -8.6% | -17.3% to -3.8% | not asked | not measured |
| toon | time of the model at work in ms | 13 | 13 | 33,610 | 33,680 | +0.2% | +1.3% | -4.6% to +10.2% | not asked | not measured |
| toon | rest of the time in ms | 13 | 13 | 6,179 | 6,185 | +0.1% | +0.1% | -1.0% to +1.2% | not asked | not measured |
| toon | requests | 13 | 13 | 13.9 | 13.4 | -3.6% | -2.3% | -4.6% to +0.6% | not proven | not measured |
| toon | reasoning calls | 13 | 13 | 12.4 | 12.4 | 0.0% | +1.9% | -5.0% to +9.7% | not asked | not measured |
| toon | tokens from the cache in percent | 13 | 13 | 1.223 | 0.5994 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | tokens from the cache after the first request in percent | 1 | 1 | 94.97 | 94.27 | -0.7% | -0.7% | too few items | not asked | not measured |
| toon | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| toon | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| toon | facts kept in the answer in percent | 13 | 13 | 97.69 | 97.69 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| toon | wrong statements in the answer | 13 | 13 | 0.8 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| toon | time to the first answer in ms | 13 | 13 | 33,546 | 34,018 | +1.4% | +0.8% | -5.5% to +6.2% | not asked | not measured |
| toon | time in tools in ms | 13 | 13 | 464.778 | 305 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | steps | 13 | 13 | 13.9 | 13.4 | -3.6% | -2.3% | -4.6% to +0.6% | not asked | not measured |
| toon | tool calls | 13 | 13 | 0.9 | 0.4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | commands that asked the internet | 13 | 13 | 1.2 | 0.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | fresh input tokens | 13 | 13 | 354,221 | 327,934 | -7.4% | -6.2% | -9.5% to -4.1% | fewer fresh input tokens | not measured |
| toon | cached input tokens | 13 | 13 | 22,530 | 9,488 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| toon | output tokens | 13 | 13 | 5,182 | 5,160 | -0.4% | +1.1% | -4.2% to +9.6% | not proven | not measured |
| toon | thinking tokens | 13 | 13 | 2,377 | 2,543 | +7.0% | +5.1% | -7.1% to +17.7% | not proven | not measured |

## Every item: cost in dollars

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 0.106892 | 0.0946233 | 0.106207 | 0.097144 |
| `data-chrome` | 0.102004 | 0.0851478 | 0.0860038 | 0.0929208 |
| `data-cyclonedx-2` | 0.141983 | 0.12126 | 0.126621 | 0.1276 |
| `data-energy` | 0.0787826 | 0.0739366 | 0.0745066 | 0.0772146 |
| `data-football-2` | 0.158699 | 0.119508 | 0.143685 | 0.141725 |
| `data-kubernetes` | 0.0935456 | 0.0896196 | 0.0921836 | 0.0910346 |
| `data-mdn` | 0.0912774 | 0.0877624 | 0.092447 | 0.0875634 |
| `data-nodeabi-2` | 0.0941366 | 0.0801896 | 0.0806306 | 0.0902246 |
| `data-octokit` | 0.0935276 | 0.0859426 | 0.0902676 | 0.0902696 |
| `data-otel` | 0.0788724 | 0.0762334 | 0.0771114 | 0.0766814 |
| `data-penguins` | 0.227088 | 0.110624 | 0.11211 | 0.194743 |
| `data-trivy-2` | 0.103572 | 0.0995668 | 0.0995688 | 0.0997328 |
| `data-vscode` | 0.100519 | 0.09738 | 0.0998336 | 0.097379 |

## Every item: total time in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 9,371 | 8,193 | 10,447 | 8,097 |
| `data-chrome` | 2,116 | 2,142 | 2,047 | 1,964 |
| `data-cyclonedx-2` | 4,960 | 5,348 | 5,572 | 5,036 |
| `data-energy` | 2,858 | 2,456 | 2,770 | 2,660 |
| `data-football-2` | 2,312 | 2,586 | 2,609 | 2,387 |
| `data-kubernetes` | 5,196 | 4,784 | 6,134 | 5,225 |
| `data-mdn` | 4,293 | 4,559 | 6,626 | 4,273 |
| `data-nodeabi-2` | 2,542 | 2,677 | 2,597 | 2,544 |
| `data-octokit` | 2,294 | 2,072 | 2,228 | 2,360 |
| `data-otel` | 4,658 | 4,040 | 4,374 | 4,143 |
| `data-penguins` | 2,698 | 2,890 | 2,896 | 3,190 |
| `data-trivy-2` | 5,680 | 5,689 | 5,536 | 5,824 |
| `data-vscode` | 3,497 | 3,443 | 4,080 | 3,431 |

## Every item: time waiting for the model in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 8,476 | 7,483 | 9,586 | 7,336 |
| `data-chrome` | 1,655 | 1,693 | 1,581 | 1,512 |
| `data-cyclonedx-2` | 4,485 | 4,856 | 5,092 | 4,557 |
| `data-energy` | 2,402 | 2,009 | 2,316 | 2,197 |
| `data-football-2` | 1,828 | 2,082 | 2,131 | 1,909 |
| `data-kubernetes` | 4,671 | 4,284 | 5,591 | 4,707 |
| `data-mdn` | 3,807 | 4,077 | 5,707 | 3,796 |
| `data-nodeabi-2` | 2,033 | 2,197 | 2,109 | 2,038 |
| `data-octokit` | 1,801 | 1,557 | 1,677 | 1,854 |
| `data-otel` | 4,188 | 3,570 | 3,895 | 3,667 |
| `data-penguins` | 2,226 | 2,428 | 2,427 | 2,716 |
| `data-trivy-2` | 5,236 | 5,234 | 5,090 | 5,380 |
| `data-vscode` | 2,900 | 2,826 | 3,456 | 2,840 |

## Every item: time waiting for the first token in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 1,959 | 1,534 | 2,241 | 1,311 |
| `data-chrome` | 963 | 959 | 959.333 | 914.556 |
| `data-cyclonedx-2` | 947.5 | 809.3 | 982.3 | 793.4 |
| `data-energy` | 811 | 754.6 | 778.8 | 731.7 |
| `data-football-2` | 765.222 | 863.556 | 808.333 | 712.333 |
| `data-kubernetes` | 869.4 | 927 | 910 | 824.4 |
| `data-mdn` | 953.444 | 883.889 | 1,417 | 845.333 |
| `data-nodeabi-2` | 709.2 | 701.1 | 735.1 | 740.9 |
| `data-octokit` | 972.3 | 887.4 | 969.5 | 978.1 |
| `data-otel` | 848 | 903.3 | 864.8 | 786.7 |
| `data-penguins` | 877.4 | 936.4 | 912.4 | 886.4 |
| `data-trivy-2` | 761.222 | 759.556 | 739.889 | 740.889 |
| `data-vscode` | 782.9 | 679.2 | 880.1 | 675.4 |

## Every item: time of the model at work in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 6,522 | 5,959 | 7,350 | 6,030 |
| `data-chrome` | 701.778 | 741.778 | 633.333 | 608.333 |
| `data-cyclonedx-2` | 3,544 | 4,053 | 4,118 | 3,765 |
| `data-energy` | 1,596 | 1,262 | 1,540 | 1,474 |
| `data-football-2` | 1,073 | 1,225 | 1,330 | 1,206 |
| `data-kubernetes` | 3,816 | 3,366 | 4,690 | 3,892 |
| `data-mdn` | 2,867 | 3,210 | 4,298 | 2,964 |
| `data-nodeabi-2` | 1,338 | 1,510 | 1,390 | 1,309 |
| `data-octokit` | 840.6 | 682 | 719.6 | 888 |
| `data-otel` | 3,348 | 2,677 | 3,038 | 2,890 |
| `data-penguins` | 1,357 | 1,500 | 1,525 | 1,839 |
| `data-trivy-2` | 4,483 | 4,483 | 4,358 | 4,647 |
| `data-vscode` | 2,124 | 2,150 | 2,580 | 2,169 |

## Every item: rest of the time in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 473.778 | 472.333 | 470.333 | 484.222 |
| `data-chrome` | 451.375 | 443.375 | 455.875 | 444.375 |
| `data-cyclonedx-2` | 469.778 | 488.111 | 476.111 | 482.333 |
| `data-energy` | 451.111 | 437.889 | 454.889 | 454.778 |
| `data-football-2` | 476.375 | 498.625 | 459.75 | 467.5 |
| `data-kubernetes` | 518.778 | 496.333 | 539.222 | 514.556 |
| `data-mdn` | 475 | 464.75 | 458.25 | 462.125 |
| `data-nodeabi-2` | 477.333 | 466.222 | 450.889 | 488.333 |
| `data-octokit` | 468.556 | 490.556 | 518.111 | 475 |
| `data-otel` | 463.333 | 459.111 | 469.444 | 462.556 |
| `data-penguins` | 460.222 | 449.444 | 452.333 | 466 |
| `data-trivy-2` | 434 | 444.125 | 436.875 | 433.875 |
| `data-vscode` | 559.625 | 572.75 | 569.5 | 549.25 |

## Every item: requests

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 1.9 | 1.6 | 2.1 | 1.4 |
| `data-chrome` | 1 | 1 | 1 | 1 |
| `data-cyclonedx-2` | 1 | 1 | 1 | 1 |
| `data-energy` | 1 | 1 | 1 | 1 |
| `data-football-2` | 1 | 1 | 1 | 1 |
| `data-kubernetes` | 1 | 1 | 1 | 1 |
| `data-mdn` | 1 | 1 | 1.3 | 1 |
| `data-nodeabi-2` | 1 | 1 | 1 | 1 |
| `data-octokit` | 1 | 1 | 1 | 1 |
| `data-otel` | 1 | 1 | 1 | 1 |
| `data-penguins` | 1 | 1 | 1 | 1 |
| `data-trivy-2` | 1 | 1 | 1 | 1 |
| `data-vscode` | 1 | 1 | 1.1 | 1 |

## Every item: reasoning calls

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 1.7 | 1.5 | 2 | 1.4 |
| `data-chrome` | 0.6 | 0.8 | 0.7 | 0.7 |
| `data-cyclonedx-2` | 1 | 1 | 1 | 1 |
| `data-energy` | 1 | 1 | 1 | 0.9 |
| `data-football-2` | 1 | 1 | 1 | 1 |
| `data-kubernetes` | 0.8 | 0.6 | 0.9 | 0.9 |
| `data-mdn` | 1 | 0.9 | 1.3 | 0.9 |
| `data-nodeabi-2` | 1 | 1 | 1 | 1 |
| `data-octokit` | 0.6 | 0.6 | 0.7 | 0.7 |
| `data-otel` | 1 | 1 | 1 | 1 |
| `data-penguins` | 1 | 1 | 1 | 1 |
| `data-trivy-2` | 0.9 | 0.9 | 0.8 | 0.9 |
| `data-vscode` | 0.8 | 1 | 1.1 | 1 |

## Every item: tokens from the cache in percent

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 15.8979 | 14.7495 | 16.1351 | 7.79209 |
| `data-chrome` | 0 | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 | 0 |
| `data-football-2` | 0 | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 7.28776 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 4.93367 | 0 |

## Every item: tokens from the cache after the first request in percent

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 94.9749 | 96.833 | 95.1316 | 94.2711 |
| `data-chrome` | no data | no data | no data | no data |
| `data-cyclonedx-2` | no data | no data | no data | no data |
| `data-energy` | no data | no data | no data | no data |
| `data-football-2` | no data | no data | no data | no data |
| `data-kubernetes` | no data | no data | no data | no data |
| `data-mdn` | no data | no data | no data | no data |
| `data-nodeabi-2` | no data | no data | no data | no data |
| `data-octokit` | no data | no data | no data | no data |
| `data-otel` | no data | no data | no data | no data |
| `data-penguins` | no data | no data | no data | no data |
| `data-trivy-2` | no data | no data | no data | no data |
| `data-vscode` | no data | no data | no data | no data |

## Every item: cache breaks

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 0 | 0 | 0 | 0 |
| `data-chrome` | 0 | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 | 0 |
| `data-football-2` | 0 | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | no data | no data | no data | no data |
| `data-chrome` | no data | no data | no data | no data |
| `data-cyclonedx-2` | no data | no data | no data | no data |
| `data-energy` | no data | no data | no data | no data |
| `data-football-2` | no data | no data | no data | no data |
| `data-kubernetes` | no data | no data | no data | no data |
| `data-mdn` | no data | no data | no data | no data |
| `data-nodeabi-2` | no data | no data | no data | no data |
| `data-octokit` | no data | no data | no data | no data |
| `data-otel` | no data | no data | no data | no data |
| `data-penguins` | no data | no data | no data | no data |
| `data-trivy-2` | no data | no data | no data | no data |
| `data-vscode` | no data | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 100 | 100 | 100 | 100 |
| `data-chrome` | 100 | 100 | 100 | 100 |
| `data-cyclonedx-2` | 100 | 100 | 100 | 100 |
| `data-energy` | 80 | 80 | 90 | 80 |
| `data-football-2` | 90 | 90 | 100 | 90 |
| `data-kubernetes` | 100 | 100 | 100 | 100 |
| `data-mdn` | 100 | 100 | 100 | 100 |
| `data-nodeabi-2` | 100 | 100 | 100 | 100 |
| `data-octokit` | 100 | 100 | 100 | 100 |
| `data-otel` | 100 | 100 | 100 | 100 |
| `data-penguins` | 100 | 100 | 100 | 100 |
| `data-trivy-2` | 100 | 100 | 100 | 100 |
| `data-vscode` | 100 | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 0 | 0 | 0 | 0 |
| `data-chrome` | 0 | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 | 0 |
| `data-energy` | 0.5 | 0.2 | 0.4 | 0.4 |
| `data-football-2` | 0 | 0 | 0.1 | 0.1 |
| `data-kubernetes` | 0 | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0.1 | 0 |
| `data-nodeabi-2` | 0.2 | 0.2 | 0.4 | 0.2 |
| `data-octokit` | 0 | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 | 0 |
| `data-penguins` | 0.1 | 0.1 | 0.1 | 0.1 |
| `data-trivy-2` | 0 | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 0 | 0 |

## Every item: time to the first answer in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 3,697 | 3,497 | 3,803 | 4,007 |
| `data-chrome` | 1,786 | 1,800 | 1,733 | 1,662 |
| `data-cyclonedx-2` | 2,938 | 3,441 | 3,582 | 2,990 |
| `data-energy` | 2,251 | 2,007 | 2,103 | 1,819 |
| `data-football-2` | 1,890 | 2,135 | 2,156 | 1,967 |
| `data-kubernetes` | 2,929 | 3,064 | 3,724 | 3,188 |
| `data-mdn` | 2,965 | 3,221 | 3,911 | 2,881 |
| `data-nodeabi-2` | 2,014 | 2,109 | 1,995 | 1,958 |
| `data-octokit` | 1,796 | 1,666 | 1,773 | 1,890 |
| `data-otel` | 3,040 | 3,121 | 2,987 | 2,835 |
| `data-penguins` | 2,194 | 2,363 | 2,321 | 2,650 |
| `data-trivy-2` | 3,582 | 3,542 | 3,439 | 3,595 |
| `data-vscode` | 2,464 | 2,529 | 3,274 | 2,577 |

## Every item: time in tools in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 464.778 | 257.667 | 432.222 | 305 |
| `data-chrome` | 0 | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 | 0 |
| `data-football-2` | 0 | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 509 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 11.625 | 0 |

## Every item: steps

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 1.9 | 1.6 | 2.1 | 1.4 |
| `data-chrome` | 1 | 1 | 1 | 1 |
| `data-cyclonedx-2` | 1 | 1 | 1 | 1 |
| `data-energy` | 1 | 1 | 1 | 1 |
| `data-football-2` | 1 | 1 | 1 | 1 |
| `data-kubernetes` | 1 | 1 | 1 | 1 |
| `data-mdn` | 1 | 1 | 1.3 | 1 |
| `data-nodeabi-2` | 1 | 1 | 1 | 1 |
| `data-octokit` | 1 | 1 | 1 | 1 |
| `data-otel` | 1 | 1 | 1 | 1 |
| `data-penguins` | 1 | 1 | 1 | 1 |
| `data-trivy-2` | 1 | 1 | 1 | 1 |
| `data-vscode` | 1 | 1 | 1.1 | 1 |

## Every item: tool calls

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 0.9 | 0.6 | 1.2 | 0.4 |
| `data-chrome` | 0 | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 | 0 |
| `data-football-2` | 0 | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0.3 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 0.1 | 0 |

## Every item: commands that asked the internet

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 1.2 | 0.6 | 1.4 | 0.5 |
| `data-chrome` | 0 | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 | 0 |
| `data-football-2` | 0 | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 0.3 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 23,432 | 20,877 | 22,836 | 21,572 |
| `data-chrome` | 25,260 | 21,028 | 21,273 | 23,011 |
| `data-cyclonedx-2` | 34,131 | 28,710 | 30,064 | 30,451 |
| `data-energy` | 19,098 | 17,998 | 18,046 | 18,713 |
| `data-football-2` | 39,263 | 29,449 | 35,440 | 34,961 |
| `data-kubernetes` | 21,908 | 21,129 | 21,235 | 21,268 |
| `data-mdn` | 21,779 | 20,832 | 21,392 | 20,836 |
| `data-nodeabi-2` | 23,047 | 19,515 | 19,648 | 22,112 |
| `data-octokit` | 23,062 | 21,225 | 22,292 | 22,246 |
| `data-otel` | 18,436 | 18,019 | 18,089 | 18,033 |
| `data-penguins` | 56,246 | 27,084 | 27,433 | 47,997 |
| `data-trivy-2` | 24,237 | 23,227 | 23,286 | 23,230 |
| `data-vscode` | 24,321 | 23,503 | 23,903 | 23,503 |

## Every item: cached input tokens

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 22,530 | 12,891 | 25,594 | 9,488 |
| `data-chrome` | 0 | 0 | 0 | 0 |
| `data-cyclonedx-2` | 0 | 0 | 0 | 0 |
| `data-energy` | 0 | 0 | 0 | 0 |
| `data-football-2` | 0 | 0 | 0 | 0 |
| `data-kubernetes` | 0 | 0 | 0 | 0 |
| `data-mdn` | 0 | 0 | 7,004 | 0 |
| `data-nodeabi-2` | 0 | 0 | 0 | 0 |
| `data-octokit` | 0 | 0 | 0 | 0 |
| `data-otel` | 0 | 0 | 0 | 0 |
| `data-penguins` | 0 | 0 | 0 | 0 |
| `data-trivy-2` | 0 | 0 | 0 | 0 |
| `data-vscode` | 0 | 0 | 2,384 | 0 |

## Every item: output tokens

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 1,092 | 983.3 | 1,231 | 991.2 |
| `data-chrome` | 96.7 | 103.9 | 91.5 | 88 |
| `data-cyclonedx-2` | 546.3 | 642.4 | 636.9 | 580 |
| `data-energy` | 239.3 | 194.7 | 232.5 | 236.5 |
| `data-football-2` | 165.2 | 171.7 | 193 | 188.6 |
| `data-kubernetes` | 591.6 | 510.6 | 724.6 | 596.5 |
| `data-mdn` | 416.7 | 444 | 618.3 | 422.5 |
| `data-nodeabi-2` | 195.1 | 213.2 | 204.1 | 177.9 |
| `data-octokit` | 128.2 | 104.5 | 110.2 | 128.8 |
| `data-otel` | 513.4 | 416.3 | 476.1 | 455.5 |
| `data-penguins` | 210.9 | 229.3 | 238.3 | 276 |
| `data-trivy-2` | 662.7 | 666.2 | 642.8 | 681.6 |
| `data-vscode` | 323.9 | 337.2 | 398.8 | 337.1 |

## Every item: thinking tokens

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 436.5 | 449.9 | 523.6 | 481.1 |
| `data-chrome` | 48 | 53.4 | 40.7 | 42.5 |
| `data-cyclonedx-2` | 226 | 322.9 | 312.8 | 252.9 |
| `data-energy` | 130.7 | 110.4 | 118.2 | 92.4 |
| `data-football-2` | 98.1 | 107.6 | 124 | 118.8 |
| `data-kubernetes` | 219 | 231.6 | 327.1 | 257.3 |
| `data-mdn` | 199.9 | 236.2 | 279.4 | 196.3 |
| `data-nodeabi-2` | 106.4 | 124.2 | 106.2 | 90.8 |
| `data-octokit` | 49.3 | 40.3 | 38.2 | 56.1 |
| `data-otel` | 254.3 | 259.4 | 248 | 237.5 |
| `data-penguins` | 120.8 | 140.3 | 138.8 | 186.5 |
| `data-trivy-2` | 332.3 | 340.8 | 309.4 | 335.7 |
| `data-vscode` | 156.1 | 185.1 | 209.1 | 195.5 |

## Every item: right answer

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-chrome` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-cyclonedx-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-energy` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-football-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-kubernetes` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-mdn` | 10 of 10 | 10 of 10 | 9 of 10 | 10 of 10 |
| `data-nodeabi-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-octokit` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-otel` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-penguins` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-trivy-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-vscode` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: answer names the fact

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-chrome` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-cyclonedx-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-energy` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-football-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-kubernetes` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-mdn` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-nodeabi-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-octokit` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-otel` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-penguins` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-trivy-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-vscode` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: nothing false beside the answer

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `data-advisory-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-chrome` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-cyclonedx-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-energy` | 10 of 10 | 10 of 10 | 9 of 10 | 10 of 10 |
| `data-football-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-kubernetes` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-mdn` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-nodeabi-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-octokit` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-otel` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-penguins` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-trivy-2` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `data-vscode` | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
