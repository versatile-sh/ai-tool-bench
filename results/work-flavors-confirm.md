# Working from data that our flavour made shorter: 60 files that had not been used

**The idea.** Hand over the same data as its JSON, without spaces, as TOON and as our flavour, and ask the same question.

**Question.** On files that nothing before had used, is work from our flavour cheaper than from the plain JSON, from JSON without spaces and from TOON, and is the answer as often right?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 60 questions about one file of data each, in five wordings |
| **Runs** | 4 to 5 per job and side, 1196 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | In 42 of the 60 files one value was changed for this test, together with everything that depends on it, so an answer from memory is wrong. The other 18 are unchanged. An answer is right when it names the value that the file holds and nothing false beside it. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Sixty files of data from sixty public projects with permissive licences, one job in each, with one agent, one model and one effort. The result of the first test with 13 files was known when this one was planned: there the saving could still be luck. The files were taken by a rule that was frozen before anyone looked at them, from the folders for test data and examples of popular projects, so they are not the files of a person at work. In 42 files one value was changed, together with everything that depends on it. The program is ours, so we tested our own tool. After the 60 files and their questions were fixed, the four forms were looked at once: 30 times a pattern that checks the data did not stand in a form, 17 times for TOON and 13 times for flavors. 28 times the value was there in another notation, and the pattern was widened for all four sides. Twice it was a loss: in one file TOON writes two large numbers as one. That job stays in the test and counts against TOON. No question, no file and no tool changed. The computer was busy at times: all times of 287 of 299 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 11 of 299 rounds, because the processors were at work right before. Everything else of these rounds counts. 17 of 1196 sessions found their whole text in the cache (json 2, compact-json 9, toon 1, flavors 5). They are counted at the price of storing it. Rounds left out on every side, because a side loaded the library of its job from the internet: 1. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| json (the reference) | right answer: 297 of 299 (99.3%, interval 97.6% to 99.8%); answer names the fact: 297 of 299 (99.3%, interval 97.6% to 99.8%); nothing false beside the answer: 298 of 299 (99.7%, interval 98.1% to 99.9%) | 5.525 | the reference | 42,259 | the reference | 34,888 | the reference | 9,117 | the reference | 25,880 | the reference | 497 | the reference | 60.2 | the reference | 44.3 | the reference | 0.1639 | the reference | no data | no data | 0 | the reference | no data | no data | 99.33 | the reference | 22.8 | the reference | 30,247 | the reference | 0 | the reference | 60.2 | the reference | 0.2 | the reference | 0.2 | the reference | 1,340,338 | the reference | 3,780 | the reference | 16,346 | the reference | 7,050 | the reference |
| flavors | right answer: 298 of 299 (99.7%, interval 98.1% to 99.9%); answer names the fact: 298 of 299 (99.7%, interval 98.1% to 99.9%); nothing false beside the answer: 293 of 299 (98.0%, interval 95.7% to 99.1%) | 5.1035 | -6.4% (-8.9% to -4.9%) | 46,691 | +6.9% (-8.3% to +30.9%) | 40,931 | +16.6% (+3.2% to +46.7%) | 9,668 | +5.7% (-4.5% to +25.0%) | 31,348 | +22.1% (-0.9% to +63.9%) | 581 | +16.9% | 60.2 | 0.0% (-0.8% to +0.8%) | 52.75 | +24.9% (+9.5% to +43.2%) | 0.1644 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 99.33 | 0.0% (0.0% to 0.0%) | 20.4 | -16.3% (-32.5% to -1.9%) | 35,508 | +11.5% (-8.9% to +41.8%) | 0 | none in most jobs | 60.2 | 0.0% (-0.8% to +0.8%) | 0.2 | none in most jobs | 0 | none in most jobs | 1,227,427 | -7.2% (-9.6% to -5.6%) | 3,812 | none in most jobs | 19,367 | +17.7% (+8.4% to +28.4%) | 10,778 | +53.3% (+29.2% to +81.6%) |
| toon | right answer: 294 of 299 (98.3%, interval 96.1% to 99.3%); answer names the fact: 292 of 299 (97.7%, interval 95.2% to 98.9%); nothing false beside the answer: 298 of 299 (99.7%, interval 98.1% to 99.9%) | 5.2272 | -4.6% (-6.2% to -3.4%) | 41,129 | -5.8% (-23.6% to +2.9%) | 35,708 | +1.8% (-5.5% to +14.9%) | 9,432 | +3.4% (-5.7% to +19.5%) | 26,361 | +0.4% (-8.8% to +11.3%) | 504 | +1.4% | 60.2 | 0.0% (-0.8% to +0.8%) | 47.85 | +13.3% (+3.5% to +30.0%) | 0.1651 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 99 | -0.3% (-1.6% to +0.9%) | 21.4 | -7.8% (-24.9% to +12.2%) | 28,226 | -9.5% (-32.0% to +1.5%) | 0 | none in most jobs | 60.2 | 0.0% (-0.8% to +0.8%) | 0.2 | none in most jobs | 0 | none in most jobs | 1,263,085 | -5.0% (-6.6% to -3.7%) | 4,088 | none in most jobs | 17,468 | +6.0% (+0.3% to +12.7%) | 8,454 | +21.4% (+7.6% to +42.1%) |
| compact-json | right answer: 297 of 299 (99.3%, interval 97.6% to 99.8%); answer names the fact: 298 of 299 (99.7%, interval 98.1% to 99.9%); nothing false beside the answer: 299 of 299 (100.0%, interval 98.7% to 100.0%) | 5.2535 | -4.1% (-5.5% to -3.1%) | 38,612 | -9.8% (-22.9% to +13.5%) | 33,050 | -3.7% (-21.3% to +20.7%) | 9,080 | +1.1% (-12.6% to +15.8%) | 24,069 | -6.2% (-30.5% to +22.9%) | 592 | +19.1% | 60.8 | +0.9% (-0.3% to +3.5%) | 49.3 | +16.9% (+5.1% to +32.9%) | 0.5498 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 99 | -0.7% (-1.3% to +0.1%) | 21.8 | -2.3% (-15.1% to +13.0%) | 27,146 | -10.8% (-27.0% to +25.4%) | 0 | none in most jobs | 60.8 | +0.9% (-0.3% to +3.5%) | 0.8 | none in most jobs | 0 | none in most jobs | 1,271,625 | -4.3% (-5.7% to -3.3%) | 15,310 | none in most jobs | 16,571 | +1.6% (-4.6% to +6.6%) | 7,254 | +10.1% (-2.6% to +25.5%) |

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

**Verdict: cheaper in most of the examples that changed (4 did not), and quality held.**

**Quality first**

- right answer: 298 of 299 (99.7%, interval 98.1% to 99.9%), against 297 of 299 (99.3%, interval 97.6% to 99.8%); difference +0.3 points, 95% interval -1.3 to +2.1: held; the largest loss in one project: flutter-data, 5 of 5 right with json and 4 of 5 with flavors
- answer names the fact: 298 of 299 (99.7%, interval 98.1% to 99.9%), against 297 of 299 (99.3%, interval 97.6% to 99.8%); difference +0.3 points, 95% interval -1.3 to +2.1: not asked
- nothing false beside the answer: 293 of 299 (98.0%, interval 95.7% to 99.1%), against 298 of 299 (99.7%, interval 98.1% to 99.9%); difference -1.7 points, 95% interval -4.0 to +0.1: not asked

**Evidence for the thesis**

- quality, right answer: held
- cost in dollars: typically -6.4%; 95% interval: -8.9% to -4.9%
- better in 56 items, worse in 0, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 56 items at least this unevenly with probability < 0.0001
- fresh input tokens: -7.2% (-9.6% to -5.6%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: +16.6% (+3.2% to +46.7%), not proven
- requests: 0.0% (-0.8% to +0.8%), not proven
- output tokens: +17.7% (+8.4% to +28.4%), more output tokens
- thinking tokens: +53.3% (+29.2% to +81.6%), more thinking tokens

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 60 of 60 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -4.9%).

**What this test could have seen on cost in dollars:** a real change of -5.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### flavors vs toon

**Second question.**

**Thesis.** Work from our flavour costs less than work from TOON.

**Verdict: cheaper in most of the examples that changed (25 did not), and quality held.**

**Quality first**

- right answer: 298 of 299 (99.7%, interval 98.1% to 99.9%), against 294 of 299 (98.3%, interval 96.1% to 99.3%); difference +1.3 points, 95% interval -0.4 to +3.6: held; the largest loss in one project: flutter-data, 5 of 5 right with toon and 4 of 5 with flavors
- answer names the fact: 298 of 299 (99.7%, interval 98.1% to 99.9%), against 292 of 299 (97.7%, interval 95.2% to 98.9%); difference +2.0 points, 95% interval -0.1 to +4.5: not asked
- nothing false beside the answer: 293 of 299 (98.0%, interval 95.7% to 99.1%), against 298 of 299 (99.7%, interval 98.1% to 99.9%); difference -1.7 points, 95% interval -4.0 to +0.1: not asked

**Evidence for the thesis**

- quality, right answer: held
- cost in dollars: typically -1.9%; 95% interval: -3.1% to -1.2%
- better in 30 items, worse in 5, equal in 25 (a change of less than 1% counts as equal); a fair coin would split 35 items at least this unevenly with probability < 0.0001
- fresh input tokens: -2.4% (-3.7% to -1.6%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- 25 of 60 items changed by less than that; the median change is -1.0%
- time waiting for the model in ms: +14.4% (-0.3% to +48.3%), not proven
- requests: 0.0% (-0.8% to +0.8%), not proven
- output tokens: +11.1% (+1.1% to +22.5%), more output tokens
- thinking tokens: +25.4% (+6.9% to +46.0%), more thinking tokens

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 60 of 60 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- ask all 4 second questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -1.2%).

**What this test could have seen on cost in dollars:** a real change of -3.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 4 second questions at once.

### flavors vs compact-json

**Second question.**

**Thesis.** Work from our flavour costs less than work from JSON without spaces.

**Verdict: cheaper in most of the examples that changed (19 did not), and quality held.**

**Quality first**

- right answer: 298 of 299 (99.7%, interval 98.1% to 99.9%), against 297 of 299 (99.3%, interval 97.6% to 99.8%); difference +0.3 points, 95% interval -1.3 to +2.1: held; the largest loss in one project: flutter-data, 5 of 5 right with compact-json and 4 of 5 with flavors
- answer names the fact: 298 of 299 (99.7%, interval 98.1% to 99.9%), against 298 of 299 (99.7%, interval 98.1% to 99.9%); difference 0.0 points, 95% interval -1.6 to +1.6: not asked
- nothing false beside the answer: 293 of 299 (98.0%, interval 95.7% to 99.1%), against 299 of 299 (100.0%, interval 98.7% to 100.0%); difference -2.0 points, 95% interval -4.3 to -0.4: not asked

**Evidence for the thesis**

- quality, right answer: held
- cost in dollars: typically -2.4%; 95% interval: -3.6% to -1.6%
- better in 37 items, worse in 4, equal in 19 (a change of less than 1% counts as equal); a fair coin would split 41 items at least this unevenly with probability < 0.0001
- fresh input tokens: -3.0% (-4.3% to -2.2%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- 19 of 60 items changed by less than that; the median change is -1.4%
- time waiting for the model in ms: +20.6% (-2.8% to +64.3%), not proven
- requests: -0.9% (-2.0% to -0.1%), not proven
- output tokens: +15.9% (+7.5% to +27.1%), not proven
- thinking tokens: +37.7% (+18.6% to +57.8%), more thinking tokens

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 60 of 60 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- ask all 4 second questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -1.6%).

**What this test could have seen on cost in dollars:** a real change of -3.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 4 second questions at once.

### toon vs json

**Second question.**

**Thesis.** Work from TOON costs less than work from the JSON that the program wrote.

**Verdict: cheaper in most of the examples that changed (3 did not), and quality held.**

**Quality first**

- right answer: 294 of 299 (98.3%, interval 96.1% to 99.3%), against 297 of 299 (99.3%, interval 97.6% to 99.8%); difference -1.0 points, 95% interval -3.1 to +0.7: held; the largest loss in one project: sway-data, 5 of 5 right with json and 4 of 5 with toon
- answer names the fact: 292 of 299 (97.7%, interval 95.2% to 98.9%), against 297 of 299 (99.3%, interval 97.6% to 99.8%); difference -1.7 points, 95% interval -4.0 to +0.3: not asked
- nothing false beside the answer: 298 of 299 (99.7%, interval 98.1% to 99.9%), against 298 of 299 (99.7%, interval 98.1% to 99.9%); difference 0.0 points, 95% interval -1.6 to +1.6: not asked

**Evidence for the thesis**

- quality, right answer: held
- cost in dollars: typically -4.6%; 95% interval: -6.2% to -3.4%
- better in 54 items, worse in 3, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 57 items at least this unevenly with probability < 0.0001
- fresh input tokens: -5.0% (-6.6% to -3.7%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: +1.8% (-5.5% to +14.9%), not proven
- requests: 0.0% (-0.8% to +0.8%), not proven
- output tokens: +6.0% (+0.3% to +12.7%), not proven
- thinking tokens: +21.4% (+7.6% to +42.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 60 of 60 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- ask all 4 second questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -3.4%).

**What this test could have seen on cost in dollars:** a real change of -4.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 4 second questions at once.

### compact-json vs json

**Second question.**

**Thesis.** Work from JSON without spaces costs less than work from the JSON that the program wrote.

**Verdict: cheaper in most of the examples that changed (8 did not), and quality held.**

**Quality first**

- right answer: 297 of 299 (99.3%, interval 97.6% to 99.8%), against 297 of 299 (99.3%, interval 97.6% to 99.8%); difference 0.0 points, 95% interval -1.6 to +1.6: held; the largest loss in one project: transformers-data, 5 of 5 right with json and 4 of 5 with compact-json
- answer names the fact: 298 of 299 (99.7%, interval 98.1% to 99.9%), against 297 of 299 (99.3%, interval 97.6% to 99.8%); difference +0.3 points, 95% interval -1.3 to +2.1: not asked
- nothing false beside the answer: 299 of 299 (100.0%, interval 98.7% to 100.0%), against 298 of 299 (99.7%, interval 98.1% to 99.9%); difference +0.3 points, 95% interval -0.9 to +1.9: not asked

**Evidence for the thesis**

- quality, right answer: held
- cost in dollars: typically -4.1%; 95% interval: -5.5% to -3.1%
- better in 52 items, worse in 0, equal in 8 (a change of less than 1% counts as equal); a fair coin would split 52 items at least this unevenly with probability < 0.0001
- fresh input tokens: -4.3% (-5.7% to -3.3%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -3.7% (-21.3% to +20.7%), not proven
- requests: +0.9% (-0.3% to +3.5%), not proven
- output tokens: +1.6% (-4.6% to +6.6%), not proven
- thinking tokens: +10.1% (-2.6% to +25.5%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 60 of 60 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- ask all 4 second questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -3.1%).

**What this test could have seen on cost in dollars:** a real change of -3.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 4 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| flavors vs json | right answer | 297 of 299 (99.3%, interval 97.6% to 99.8%) | 298 of 299 (99.7%, interval 98.1% to 99.9%) | +0.3 points, 95% interval -1.3 to +2.1 | 2 / 1 / 57 | 1.0000 | **held** |
| flavors vs json | answer names the fact | 297 of 299 (99.3%, interval 97.6% to 99.8%) | 298 of 299 (99.7%, interval 98.1% to 99.9%) | +0.3 points, 95% interval -1.3 to +2.1 | 1 / 0 / 59 | 1.0000 | **not asked** |
| flavors vs json | nothing false beside the answer | 298 of 299 (99.7%, interval 98.1% to 99.9%) | 293 of 299 (98.0%, interval 95.7% to 99.1%) | -1.7 points, 95% interval -4.0 to +0.1 | 1 / 6 / 53 | 0.1250 | **not asked** |
| flavors vs toon | right answer | 294 of 299 (98.3%, interval 96.1% to 99.3%) | 298 of 299 (99.7%, interval 98.1% to 99.9%) | +1.3 points, 95% interval -0.4 to +3.6 | 5 / 1 / 54 | 0.2188 | **held** |
| flavors vs toon | answer names the fact | 292 of 299 (97.7%, interval 95.2% to 98.9%) | 298 of 299 (99.7%, interval 98.1% to 99.9%) | +2.0 points, 95% interval -0.1 to +4.5 | 6 / 1 / 53 | 0.0703 | **not asked** |
| flavors vs toon | nothing false beside the answer | 298 of 299 (99.7%, interval 98.1% to 99.9%) | 293 of 299 (98.0%, interval 95.7% to 99.1%) | -1.7 points, 95% interval -4.0 to +0.1 | 1 / 6 / 53 | 0.1250 | **not asked** |
| flavors vs compact-json | right answer | 297 of 299 (99.3%, interval 97.6% to 99.8%) | 298 of 299 (99.7%, interval 98.1% to 99.9%) | +0.3 points, 95% interval -1.3 to +2.1 | 2 / 1 / 57 | 1.0000 | **held** |
| flavors vs compact-json | answer names the fact | 298 of 299 (99.7%, interval 98.1% to 99.9%) | 298 of 299 (99.7%, interval 98.1% to 99.9%) | 0.0 points, 95% interval -1.6 to +1.6 | 1 / 1 / 58 | 1.0000 | **not asked** |
| flavors vs compact-json | nothing false beside the answer | 299 of 299 (100.0%, interval 98.7% to 100.0%) | 293 of 299 (98.0%, interval 95.7% to 99.1%) | -2.0 points, 95% interval -4.3 to -0.4 | 0 / 6 / 54 | 0.0312 | **not asked** |
| toon vs json | right answer | 297 of 299 (99.3%, interval 97.6% to 99.8%) | 294 of 299 (98.3%, interval 96.1% to 99.3%) | -1.0 points, 95% interval -3.1 to +0.7 | 1 / 4 / 55 | 0.3750 | **held** |
| toon vs json | answer names the fact | 297 of 299 (99.3%, interval 97.6% to 99.8%) | 292 of 299 (97.7%, interval 95.2% to 98.9%) | -1.7 points, 95% interval -4.0 to +0.3 | 1 / 5 / 54 | 0.1250 | **not asked** |
| toon vs json | nothing false beside the answer | 298 of 299 (99.7%, interval 98.1% to 99.9%) | 298 of 299 (99.7%, interval 98.1% to 99.9%) | 0.0 points, 95% interval -1.6 to +1.6 | 1 / 1 / 58 | 1.0000 | **not asked** |
| compact-json vs json | right answer | 297 of 299 (99.3%, interval 97.6% to 99.8%) | 297 of 299 (99.3%, interval 97.6% to 99.8%) | 0.0 points, 95% interval -1.6 to +1.6 | 1 / 1 / 58 | 1.0000 | **held** |
| compact-json vs json | answer names the fact | 297 of 299 (99.3%, interval 97.6% to 99.8%) | 298 of 299 (99.7%, interval 98.1% to 99.9%) | +0.3 points, 95% interval -1.3 to +2.1 | 2 / 1 / 57 | 1.0000 | **not asked** |
| compact-json vs json | nothing false beside the answer | 298 of 299 (99.7%, interval 98.1% to 99.9%) | 299 of 299 (100.0%, interval 98.7% to 100.0%) | +0.3 points, 95% interval -0.9 to +1.9 | 1 / 0 / 59 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| flavors vs json | cost in dollars | 5.525 | 5.1035 | -7.6% | -3.9% | -6.4% | -8.9% to -4.9% | 56 / 0 / 4 | < 0.0001 | 0 | cheaper |
| flavors vs json | total time in ms | 42,259 | 46,691 | +10.5% | +7.2% | +6.9% | -8.3% to +30.9% | 3 / 8 / 0 | 0.2266 | 49 | not asked |
| flavors vs json | time waiting for the model in ms | 34,888 | 40,931 | +17.3% | +12.0% | +16.6% | +3.2% to +46.7% | 3 / 8 / 0 | 0.2266 | 49 | not proven |
| flavors vs json | time waiting for the first token in ms | 9,117 | 9,668 | +6.0% | +1.1% | +5.7% | -4.5% to +25.0% | 4 / 6 / 1 | 0.7539 | 49 | not asked |
| flavors vs json | time of the model at work in ms | 25,880 | 31,348 | +21.1% | +15.8% | +22.1% | -0.9% to +63.9% | 4 / 7 / 0 | 0.5488 | 49 | not asked |
| flavors vs json | rest of the time in ms | 497 | 581 | +16.9% | +16.9% | +16.9% | too few items | 0 / 1 / 0 | 1.0000 | 59 | not asked |
| flavors vs json | requests | 60.2 | 60.2 | 0.0% | 0.0% | 0.0% | -0.8% to +0.8% | 1 / 1 / 58 | 1.0000 | 0 | not proven |
| flavors vs json | reasoning calls | 44.3 | 52.75 | +19.1% | +11.8% | +24.9% | +9.5% to +43.2% | 3 / 30 / 27 | < 0.0001 | 0 | not asked |
| flavors vs json | tokens from the cache in percent | 0.1639 | 0.1644 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) |
| flavors vs json | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 60 | no data |
| flavors vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) |
| flavors vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 60 | no data |
| flavors vs json | facts kept in the answer in percent | 99.33 | 99.33 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 60 | 1.0000 | 0 | not asked |
| flavors vs json | wrong statements in the answer | 22.8 | 20.4 | -10.5% | 0.0% | -16.3% | -32.5% to -1.9% | 11 / 4 / 45 | 0.1185 | 0 | not asked |
| flavors vs json | time to the first answer in ms | 30,247 | 35,508 | +17.4% | +14.6% | +11.5% | -8.9% to +41.8% | 3 / 8 / 0 | 0.2266 | 49 | not asked |
| flavors vs json | time in tools in ms | 0 | 0 | - | - | none in most jobs | - | - | - | 59 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 1 jobs have any) |
| flavors vs json | steps | 60.2 | 60.2 | 0.0% | 0.0% | 0.0% | -0.8% to +0.8% | 1 / 1 / 58 | 1.0000 | 0 | not asked |
| flavors vs json | tool calls | 0.2 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) |
| flavors vs json | commands that asked the internet | 0.2 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) |
| flavors vs json | fresh input tokens | 1,340,338 | 1,227,427 | -8.4% | -4.7% | -7.2% | -9.6% to -5.6% | 59 / 0 / 1 | < 0.0001 | 0 | fewer fresh input tokens |
| flavors vs json | cached input tokens | 3,780 | 3,812 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) |
| flavors vs json | output tokens | 16,346 | 19,367 | +18.5% | +16.3% | +17.7% | +8.4% to +28.4% | 13 / 45 / 2 | < 0.0001 | 0 | more output tokens |
| flavors vs json | thinking tokens | 7,050 | 10,778 | +52.9% | +52.6% | +53.3% | +29.2% to +81.6% | 11 / 48 / 1 | < 0.0001 | 0 | more thinking tokens |
| flavors vs toon | cost in dollars | 5.2272 | 5.1035 | -2.4% | -1.0% | -1.9% | -3.1% to -1.2% | 30 / 5 / 25 | < 0.0001 | 0 | cheaper |
| flavors vs toon | total time in ms | 41,129 | 46,691 | +13.5% | +13.4% | +13.5% | +0.2% to +42.0% | 3 / 7 / 1 | 0.3438 | 49 | not asked |
| flavors vs toon | time waiting for the model in ms | 35,708 | 40,931 | +14.6% | +4.6% | +14.4% | -0.3% to +48.3% | 3 / 8 / 0 | 0.2266 | 49 | not proven |
| flavors vs toon | time waiting for the first token in ms | 9,432 | 9,668 | +2.5% | -2.7% | +2.1% | -11.1% to +26.9% | 6 / 5 / 0 | 1.0000 | 49 | not asked |
| flavors vs toon | time of the model at work in ms | 26,361 | 31,348 | +18.9% | +15.2% | +21.5% | 0.0% to +69.7% | 4 / 7 / 0 | 0.5488 | 49 | not asked |
| flavors vs toon | rest of the time in ms | 504 | 581 | +15.3% | +15.3% | +15.3% | too few items | 0 / 1 / 0 | 1.0000 | 59 | not asked |
| flavors vs toon | requests | 60.2 | 60.2 | 0.0% | 0.0% | 0.0% | -0.8% to +0.8% | 1 / 1 / 58 | 1.0000 | 0 | not proven |
| flavors vs toon | reasoning calls | 47.85 | 52.75 | +10.2% | 0.0% | +10.8% | -2.7% to +22.4% | 8 / 25 / 27 | 0.0046 | 0 | not asked |
| flavors vs toon | tokens from the cache in percent | 0.1651 | 0.1644 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) |
| flavors vs toon | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 60 | no data |
| flavors vs toon | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) |
| flavors vs toon | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 60 | no data |
| flavors vs toon | facts kept in the answer in percent | 99 | 99.33 | +0.3% | 0.0% | +0.3% | -0.9% to +1.6% | 2 / 1 / 57 | 1.0000 | 0 | not asked |
| flavors vs toon | wrong statements in the answer | 21.4 | 20.4 | -4.7% | 0.0% | -10.1% | -26.8% to +6.9% | 9 / 6 / 45 | 0.6072 | 0 | not asked |
| flavors vs toon | time to the first answer in ms | 28,226 | 35,508 | +25.8% | +16.0% | +23.2% | +3.4% to +60.3% | 2 / 9 / 0 | 0.0654 | 49 | not asked |
| flavors vs toon | time in tools in ms | 0 | 0 | - | - | none in most jobs | - | - | - | 59 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 1 jobs have any) |
| flavors vs toon | steps | 60.2 | 60.2 | 0.0% | 0.0% | 0.0% | -0.8% to +0.8% | 1 / 1 / 58 | 1.0000 | 0 | not asked |
| flavors vs toon | tool calls | 0.2 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) |
| flavors vs toon | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) |
| flavors vs toon | fresh input tokens | 1,263,085 | 1,227,427 | -2.8% | -1.4% | -2.4% | -3.7% to -1.6% | 34 / 2 / 24 | < 0.0001 | 0 | fewer fresh input tokens |
| flavors vs toon | cached input tokens | 4,088 | 3,812 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) |
| flavors vs toon | output tokens | 17,468 | 19,367 | +10.9% | +10.1% | +11.1% | +1.1% to +22.5% | 18 / 41 / 1 | 0.0038 | 0 | more output tokens |
| flavors vs toon | thinking tokens | 8,454 | 10,778 | +27.5% | +24.6% | +25.4% | +6.9% to +46.0% | 16 / 43 / 1 | 0.0006 | 0 | more thinking tokens |
| flavors vs compact-json | cost in dollars | 5.2535 | 5.1035 | -2.9% | -1.4% | -2.4% | -3.6% to -1.6% | 37 / 4 / 19 | < 0.0001 | 0 | cheaper |
| flavors vs compact-json | total time in ms | 38,612 | 46,691 | +20.9% | +9.0% | +18.2% | -3.0% to +53.3% | 3 / 8 / 0 | 0.2266 | 49 | not asked |
| flavors vs compact-json | time waiting for the model in ms | 33,050 | 40,931 | +23.8% | +10.7% | +20.6% | -2.8% to +64.3% | 4 / 7 / 0 | 0.5488 | 49 | not proven |
| flavors vs compact-json | time waiting for the first token in ms | 9,080 | 9,668 | +6.5% | +8.2% | +4.6% | -11.0% to +22.9% | 4 / 7 / 0 | 0.5488 | 49 | not asked |
| flavors vs compact-json | time of the model at work in ms | 24,069 | 31,348 | +30.2% | +14.1% | +30.1% | +0.5% to +89.8% | 3 / 8 / 0 | 0.2266 | 49 | not asked |
| flavors vs compact-json | rest of the time in ms | 592 | 581 | -1.9% | -1.9% | -1.9% | too few items | 1 / 0 / 0 | 1.0000 | 59 | not asked |
| flavors vs compact-json | requests | 60.8 | 60.2 | -1.0% | 0.0% | -0.9% | -2.0% to -0.1% | 3 / 0 / 57 | 0.2500 | 0 | not proven |
| flavors vs compact-json | reasoning calls | 49.3 | 52.75 | +7.0% | 0.0% | +5.3% | -6.8% to +13.5% | 7 / 20 / 33 | 0.0192 | 0 | not asked |
| flavors vs compact-json | tokens from the cache in percent | 0.5498 | 0.1644 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 60 jobs have any) |
| flavors vs compact-json | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 60 | no data |
| flavors vs compact-json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) |
| flavors vs compact-json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 60 | no data |
| flavors vs compact-json | facts kept in the answer in percent | 99 | 99.33 | +0.3% | 0.0% | +0.7% | -0.1% to +1.3% | 1 / 0 / 59 | 1.0000 | 0 | not asked |
| flavors vs compact-json | wrong statements in the answer | 21.8 | 20.4 | -6.4% | 0.0% | -16.2% | -33.0% to +1.5% | 14 / 7 / 39 | 0.1892 | 0 | not asked |
| flavors vs compact-json | time to the first answer in ms | 27,146 | 35,508 | +30.8% | +34.9% | +24.3% | -2.6% to +67.4% | 3 / 8 / 0 | 0.2266 | 49 | not asked |
| flavors vs compact-json | time in tools in ms | 0 | 0 | - | - | none in most jobs | - | - | - | 59 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 1 jobs have any) |
| flavors vs compact-json | steps | 60.8 | 60.2 | -1.0% | 0.0% | -0.9% | -2.0% to -0.1% | 3 / 0 / 57 | 0.2500 | 0 | not asked |
| flavors vs compact-json | tool calls | 0.8 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 60 jobs have any) |
| flavors vs compact-json | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) |
| flavors vs compact-json | fresh input tokens | 1,271,625 | 1,227,427 | -3.5% | -1.7% | -3.0% | -4.3% to -2.2% | 39 / 1 / 20 | < 0.0001 | 0 | fewer fresh input tokens |
| flavors vs compact-json | cached input tokens | 15,310 | 3,812 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 60 jobs have any) |
| flavors vs compact-json | output tokens | 16,571 | 19,367 | +16.9% | +5.4% | +15.9% | +7.5% to +27.1% | 25 / 34 / 1 | 0.2976 | 0 | not proven |
| flavors vs compact-json | thinking tokens | 7,254 | 10,778 | +48.6% | +30.8% | +37.7% | +18.6% to +57.8% | 11 / 46 / 3 | < 0.0001 | 0 | more thinking tokens |
| toon vs json | cost in dollars | 5.525 | 5.2272 | -5.4% | -2.8% | -4.6% | -6.2% to -3.4% | 54 / 3 / 3 | < 0.0001 | 0 | cheaper |
| toon vs json | total time in ms | 42,259 | 41,129 | -2.7% | -4.2% | -5.8% | -23.6% to +2.9% | 6 / 5 / 0 | 1.0000 | 49 | not asked |
| toon vs json | time waiting for the model in ms | 34,888 | 35,708 | +2.4% | -3.8% | +1.8% | -5.5% to +14.9% | 6 / 5 / 0 | 1.0000 | 49 | not proven |
| toon vs json | time waiting for the first token in ms | 9,117 | 9,432 | +3.5% | -2.3% | +3.4% | -5.7% to +19.5% | 6 / 5 / 0 | 1.0000 | 49 | not asked |
| toon vs json | time of the model at work in ms | 25,880 | 26,361 | +1.9% | +0.2% | +0.4% | -8.8% to +11.3% | 5 / 5 / 1 | 1.0000 | 49 | not asked |
| toon vs json | rest of the time in ms | 497 | 504 | +1.4% | +1.4% | +1.4% | too few items | 0 / 1 / 0 | 1.0000 | 59 | not asked |
| toon vs json | requests | 60.2 | 60.2 | 0.0% | 0.0% | 0.0% | -0.8% to +0.8% | 1 / 1 / 58 | 1.0000 | 0 | not proven |
| toon vs json | reasoning calls | 44.3 | 47.85 | +8.0% | 0.0% | +13.3% | +3.5% to +30.0% | 11 / 23 / 26 | 0.0576 | 0 | not asked |
| toon vs json | tokens from the cache in percent | 0.1639 | 0.1651 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) |
| toon vs json | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 60 | no data |
| toon vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) |
| toon vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 60 | no data |
| toon vs json | facts kept in the answer in percent | 99.33 | 99 | -0.3% | 0.0% | -0.3% | -1.6% to +0.9% | 1 / 2 / 57 | 1.0000 | 0 | not asked |
| toon vs json | wrong statements in the answer | 22.8 | 21.4 | -6.1% | 0.0% | -7.8% | -24.9% to +12.2% | 12 / 7 / 41 | 0.3593 | 0 | not asked |
| toon vs json | time to the first answer in ms | 30,247 | 28,226 | -6.7% | -6.3% | -9.5% | -32.0% to +1.5% | 7 / 4 / 0 | 0.5488 | 49 | not asked |
| toon vs json | time in tools in ms | 0 | 0 | - | - | none in most jobs | - | - | - | 59 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 1 jobs have any) |
| toon vs json | steps | 60.2 | 60.2 | 0.0% | 0.0% | 0.0% | -0.8% to +0.8% | 1 / 1 / 58 | 1.0000 | 0 | not asked |
| toon vs json | tool calls | 0.2 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) |
| toon vs json | commands that asked the internet | 0.2 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) |
| toon vs json | fresh input tokens | 1,340,338 | 1,263,085 | -5.8% | -2.9% | -5.0% | -6.6% to -3.7% | 57 / 1 / 2 | < 0.0001 | 0 | fewer fresh input tokens |
| toon vs json | cached input tokens | 3,780 | 4,088 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) |
| toon vs json | output tokens | 16,346 | 17,468 | +6.9% | +3.1% | +6.0% | +0.3% to +12.7% | 24 / 33 / 3 | 0.2892 | 0 | not proven |
| toon vs json | thinking tokens | 7,050 | 8,454 | +19.9% | +12.4% | +21.4% | +7.6% to +42.1% | 20 / 37 / 3 | 0.0331 | 0 | not proven |
| compact-json vs json | cost in dollars | 5.525 | 5.2535 | -4.9% | -2.2% | -4.1% | -5.5% to -3.1% | 52 / 0 / 8 | < 0.0001 | 0 | cheaper |
| compact-json vs json | total time in ms | 42,259 | 38,612 | -8.6% | -10.2% | -9.8% | -22.9% to +13.5% | 9 / 2 / 0 | 0.0654 | 49 | not asked |
| compact-json vs json | time waiting for the model in ms | 34,888 | 33,050 | -5.3% | -7.3% | -3.7% | -21.3% to +20.7% | 7 / 4 / 0 | 0.5488 | 49 | not proven |
| compact-json vs json | time waiting for the first token in ms | 9,117 | 9,080 | -0.4% | +3.0% | +1.1% | -12.6% to +15.8% | 5 / 6 / 0 | 1.0000 | 49 | not asked |
| compact-json vs json | time of the model at work in ms | 25,880 | 24,069 | -7.0% | -11.9% | -6.2% | -30.5% to +22.9% | 7 / 4 / 0 | 0.5488 | 49 | not asked |
| compact-json vs json | rest of the time in ms | 497 | 592 | +19.1% | +19.1% | +19.1% | too few items | 0 / 1 / 0 | 1.0000 | 59 | not asked |
| compact-json vs json | requests | 60.2 | 60.8 | +1.0% | 0.0% | +0.9% | -0.3% to +3.5% | 1 / 3 / 56 | 0.6250 | 0 | not proven |
| compact-json vs json | reasoning calls | 44.3 | 49.3 | +11.3% | 0.0% | +16.9% | +5.1% to +32.9% | 9 / 27 / 24 | 0.0039 | 0 | not asked |
| compact-json vs json | tokens from the cache in percent | 0.1639 | 0.5498 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 60 jobs have any) |
| compact-json vs json | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 60 | no data |
| compact-json vs json | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) |
| compact-json vs json | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 60 | no data |
| compact-json vs json | facts kept in the answer in percent | 99.33 | 99 | -0.3% | 0.0% | -0.7% | -1.3% to +0.1% | 0 / 1 / 59 | 1.0000 | 0 | not asked |
| compact-json vs json | wrong statements in the answer | 22.8 | 21.8 | -4.4% | 0.0% | -2.3% | -15.1% to +13.0% | 10 / 7 / 43 | 0.6291 | 0 | not asked |
| compact-json vs json | time to the first answer in ms | 30,247 | 27,146 | -10.3% | -18.8% | -10.8% | -27.0% to +25.4% | 8 / 2 / 1 | 0.1094 | 49 | not asked |
| compact-json vs json | time in tools in ms | 0 | 0 | - | - | none in most jobs | - | - | - | 59 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 1 jobs have any) |
| compact-json vs json | steps | 60.2 | 60.8 | +1.0% | 0.0% | +0.9% | -0.3% to +3.5% | 1 / 3 / 56 | 0.6250 | 0 | not asked |
| compact-json vs json | tool calls | 0.2 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 60 jobs have any) |
| compact-json vs json | commands that asked the internet | 0.2 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) |
| compact-json vs json | fresh input tokens | 1,340,338 | 1,271,625 | -5.1% | -2.7% | -4.3% | -5.7% to -3.3% | 55 / 0 / 5 | < 0.0001 | 0 | fewer fresh input tokens |
| compact-json vs json | cached input tokens | 3,780 | 15,310 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 60 jobs have any) |
| compact-json vs json | output tokens | 16,346 | 16,571 | +1.4% | +5.4% | +1.6% | -4.6% to +6.6% | 22 / 36 / 2 | 0.0869 | 0 | not proven |
| compact-json vs json | thinking tokens | 7,050 | 7,254 | +2.9% | +6.8% | +10.1% | -2.6% to +25.5% | 21 / 37 / 2 | 0.0479 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: flavors vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| confirm | cost in dollars | 60 | 60 | 5.525 | 5.1035 | -7.6% | -6.4% | -8.9% to -4.9% | cheaper | not measured |
| confirm | total time in ms | 11 | 11 | 42,259 | 46,691 | +10.5% | +6.9% | -8.3% to +30.9% | not asked | not measured |
| confirm | time waiting for the model in ms | 11 | 11 | 34,888 | 40,931 | +17.3% | +16.6% | +3.2% to +46.7% | not proven | not measured |
| confirm | time waiting for the first token in ms | 11 | 11 | 9,117 | 9,668 | +6.0% | +5.7% | -4.5% to +25.0% | not asked | not measured |
| confirm | time of the model at work in ms | 11 | 11 | 25,880 | 31,348 | +21.1% | +22.1% | -0.9% to +63.9% | not asked | not measured |
| confirm | rest of the time in ms | 1 | 1 | 497 | 581 | +16.9% | +16.9% | too few items | not asked | not measured |
| confirm | requests | 60 | 60 | 60.2 | 60.2 | 0.0% | 0.0% | -0.8% to +0.8% | not proven | not measured |
| confirm | reasoning calls | 60 | 60 | 44.3 | 52.75 | +19.1% | +24.9% | +9.5% to +43.2% | not asked | not measured |
| confirm | tokens from the cache in percent | 60 | 60 | 0.1639 | 0.1644 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) | not measured |
| confirm | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| confirm | cache breaks | 60 | 60 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) | not measured |
| confirm | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| confirm | facts kept in the answer in percent | 60 | 60 | 99.33 | 99.33 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| confirm | wrong statements in the answer | 60 | 60 | 22.8 | 20.4 | -10.5% | -16.3% | -32.5% to -1.9% | not asked | not measured |
| confirm | time to the first answer in ms | 11 | 11 | 30,247 | 35,508 | +17.4% | +11.5% | -8.9% to +41.8% | not asked | not measured |
| confirm | time in tools in ms | 1 | 1 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 1 jobs have any) | not measured |
| confirm | steps | 60 | 60 | 60.2 | 60.2 | 0.0% | 0.0% | -0.8% to +0.8% | not asked | not measured |
| confirm | tool calls | 60 | 60 | 0.2 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) | not measured |
| confirm | commands that asked the internet | 60 | 60 | 0.2 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) | not measured |
| confirm | fresh input tokens | 60 | 60 | 1,340,338 | 1,227,427 | -8.4% | -7.2% | -9.6% to -5.6% | fewer fresh input tokens | not measured |
| confirm | cached input tokens | 60 | 60 | 3,780 | 3,812 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) | not measured |
| confirm | output tokens | 60 | 60 | 16,346 | 19,367 | +18.5% | +17.7% | +8.4% to +28.4% | more output tokens | not measured |
| confirm | thinking tokens | 60 | 60 | 7,050 | 10,778 | +52.9% | +53.3% | +29.2% to +81.6% | more thinking tokens | not measured |

## By group: flavors vs toon

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| confirm | cost in dollars | 60 | 60 | 5.2272 | 5.1035 | -2.4% | -1.9% | -3.1% to -1.2% | cheaper | not measured |
| confirm | total time in ms | 11 | 11 | 41,129 | 46,691 | +13.5% | +13.5% | +0.2% to +42.0% | not asked | not measured |
| confirm | time waiting for the model in ms | 11 | 11 | 35,708 | 40,931 | +14.6% | +14.4% | -0.3% to +48.3% | not proven | not measured |
| confirm | time waiting for the first token in ms | 11 | 11 | 9,432 | 9,668 | +2.5% | +2.1% | -11.1% to +26.9% | not asked | not measured |
| confirm | time of the model at work in ms | 11 | 11 | 26,361 | 31,348 | +18.9% | +21.5% | 0.0% to +69.7% | not asked | not measured |
| confirm | rest of the time in ms | 1 | 1 | 504 | 581 | +15.3% | +15.3% | too few items | not asked | not measured |
| confirm | requests | 60 | 60 | 60.2 | 60.2 | 0.0% | 0.0% | -0.8% to +0.8% | not proven | not measured |
| confirm | reasoning calls | 60 | 60 | 47.85 | 52.75 | +10.2% | +10.8% | -2.7% to +22.4% | not asked | not measured |
| confirm | tokens from the cache in percent | 60 | 60 | 0.1651 | 0.1644 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) | not measured |
| confirm | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| confirm | cache breaks | 60 | 60 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) | not measured |
| confirm | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| confirm | facts kept in the answer in percent | 60 | 60 | 99 | 99.33 | +0.3% | +0.3% | -0.9% to +1.6% | not asked | not measured |
| confirm | wrong statements in the answer | 60 | 60 | 21.4 | 20.4 | -4.7% | -10.1% | -26.8% to +6.9% | not asked | not measured |
| confirm | time to the first answer in ms | 11 | 11 | 28,226 | 35,508 | +25.8% | +23.2% | +3.4% to +60.3% | not asked | not measured |
| confirm | time in tools in ms | 1 | 1 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 1 jobs have any) | not measured |
| confirm | steps | 60 | 60 | 60.2 | 60.2 | 0.0% | 0.0% | -0.8% to +0.8% | not asked | not measured |
| confirm | tool calls | 60 | 60 | 0.2 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) | not measured |
| confirm | commands that asked the internet | 60 | 60 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) | not measured |
| confirm | fresh input tokens | 60 | 60 | 1,263,085 | 1,227,427 | -2.8% | -2.4% | -3.7% to -1.6% | fewer fresh input tokens | not measured |
| confirm | cached input tokens | 60 | 60 | 4,088 | 3,812 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) | not measured |
| confirm | output tokens | 60 | 60 | 17,468 | 19,367 | +10.9% | +11.1% | +1.1% to +22.5% | more output tokens | not measured |
| confirm | thinking tokens | 60 | 60 | 8,454 | 10,778 | +27.5% | +25.4% | +6.9% to +46.0% | more thinking tokens | not measured |

## By group: flavors vs compact-json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| confirm | cost in dollars | 60 | 60 | 5.2535 | 5.1035 | -2.9% | -2.4% | -3.6% to -1.6% | cheaper | not measured |
| confirm | total time in ms | 11 | 11 | 38,612 | 46,691 | +20.9% | +18.2% | -3.0% to +53.3% | not asked | not measured |
| confirm | time waiting for the model in ms | 11 | 11 | 33,050 | 40,931 | +23.8% | +20.6% | -2.8% to +64.3% | not proven | not measured |
| confirm | time waiting for the first token in ms | 11 | 11 | 9,080 | 9,668 | +6.5% | +4.6% | -11.0% to +22.9% | not asked | not measured |
| confirm | time of the model at work in ms | 11 | 11 | 24,069 | 31,348 | +30.2% | +30.1% | +0.5% to +89.8% | not asked | not measured |
| confirm | rest of the time in ms | 1 | 1 | 592 | 581 | -1.9% | -1.9% | too few items | not asked | not measured |
| confirm | requests | 60 | 60 | 60.8 | 60.2 | -1.0% | -0.9% | -2.0% to -0.1% | not proven | not measured |
| confirm | reasoning calls | 60 | 60 | 49.3 | 52.75 | +7.0% | +5.3% | -6.8% to +13.5% | not asked | not measured |
| confirm | tokens from the cache in percent | 60 | 60 | 0.5498 | 0.1644 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 60 jobs have any) | not measured |
| confirm | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| confirm | cache breaks | 60 | 60 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) | not measured |
| confirm | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| confirm | facts kept in the answer in percent | 60 | 60 | 99 | 99.33 | +0.3% | +0.7% | -0.1% to +1.3% | not asked | not measured |
| confirm | wrong statements in the answer | 60 | 60 | 21.8 | 20.4 | -6.4% | -16.2% | -33.0% to +1.5% | not asked | not measured |
| confirm | time to the first answer in ms | 11 | 11 | 27,146 | 35,508 | +30.8% | +24.3% | -2.6% to +67.4% | not asked | not measured |
| confirm | time in tools in ms | 1 | 1 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 1 jobs have any) | not measured |
| confirm | steps | 60 | 60 | 60.8 | 60.2 | -1.0% | -0.9% | -2.0% to -0.1% | not asked | not measured |
| confirm | tool calls | 60 | 60 | 0.8 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 60 jobs have any) | not measured |
| confirm | commands that asked the internet | 60 | 60 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) | not measured |
| confirm | fresh input tokens | 60 | 60 | 1,271,625 | 1,227,427 | -3.5% | -3.0% | -4.3% to -2.2% | fewer fresh input tokens | not measured |
| confirm | cached input tokens | 60 | 60 | 15,310 | 3,812 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 60 jobs have any) | not measured |
| confirm | output tokens | 60 | 60 | 16,571 | 19,367 | +16.9% | +15.9% | +7.5% to +27.1% | not proven | not measured |
| confirm | thinking tokens | 60 | 60 | 7,254 | 10,778 | +48.6% | +37.7% | +18.6% to +57.8% | more thinking tokens | not measured |

## By group: toon vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| confirm | cost in dollars | 60 | 60 | 5.525 | 5.2272 | -5.4% | -4.6% | -6.2% to -3.4% | cheaper | not measured |
| confirm | total time in ms | 11 | 11 | 42,259 | 41,129 | -2.7% | -5.8% | -23.6% to +2.9% | not asked | not measured |
| confirm | time waiting for the model in ms | 11 | 11 | 34,888 | 35,708 | +2.4% | +1.8% | -5.5% to +14.9% | not proven | not measured |
| confirm | time waiting for the first token in ms | 11 | 11 | 9,117 | 9,432 | +3.5% | +3.4% | -5.7% to +19.5% | not asked | not measured |
| confirm | time of the model at work in ms | 11 | 11 | 25,880 | 26,361 | +1.9% | +0.4% | -8.8% to +11.3% | not asked | not measured |
| confirm | rest of the time in ms | 1 | 1 | 497 | 504 | +1.4% | +1.4% | too few items | not asked | not measured |
| confirm | requests | 60 | 60 | 60.2 | 60.2 | 0.0% | 0.0% | -0.8% to +0.8% | not proven | not measured |
| confirm | reasoning calls | 60 | 60 | 44.3 | 47.85 | +8.0% | +13.3% | +3.5% to +30.0% | not asked | not measured |
| confirm | tokens from the cache in percent | 60 | 60 | 0.1639 | 0.1651 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) | not measured |
| confirm | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| confirm | cache breaks | 60 | 60 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) | not measured |
| confirm | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| confirm | facts kept in the answer in percent | 60 | 60 | 99.33 | 99 | -0.3% | -0.3% | -1.6% to +0.9% | not asked | not measured |
| confirm | wrong statements in the answer | 60 | 60 | 22.8 | 21.4 | -6.1% | -7.8% | -24.9% to +12.2% | not asked | not measured |
| confirm | time to the first answer in ms | 11 | 11 | 30,247 | 28,226 | -6.7% | -9.5% | -32.0% to +1.5% | not asked | not measured |
| confirm | time in tools in ms | 1 | 1 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 1 jobs have any) | not measured |
| confirm | steps | 60 | 60 | 60.2 | 60.2 | 0.0% | 0.0% | -0.8% to +0.8% | not asked | not measured |
| confirm | tool calls | 60 | 60 | 0.2 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) | not measured |
| confirm | commands that asked the internet | 60 | 60 | 0.2 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) | not measured |
| confirm | fresh input tokens | 60 | 60 | 1,340,338 | 1,263,085 | -5.8% | -5.0% | -6.6% to -3.7% | fewer fresh input tokens | not measured |
| confirm | cached input tokens | 60 | 60 | 3,780 | 4,088 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 60 jobs have any) | not measured |
| confirm | output tokens | 60 | 60 | 16,346 | 17,468 | +6.9% | +6.0% | +0.3% to +12.7% | not proven | not measured |
| confirm | thinking tokens | 60 | 60 | 7,050 | 8,454 | +19.9% | +21.4% | +7.6% to +42.1% | more thinking tokens | not measured |

## By group: compact-json vs json

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| confirm | cost in dollars | 60 | 60 | 5.525 | 5.2535 | -4.9% | -4.1% | -5.5% to -3.1% | cheaper | not measured |
| confirm | total time in ms | 11 | 11 | 42,259 | 38,612 | -8.6% | -9.8% | -22.9% to +13.5% | not asked | not measured |
| confirm | time waiting for the model in ms | 11 | 11 | 34,888 | 33,050 | -5.3% | -3.7% | -21.3% to +20.7% | not proven | not measured |
| confirm | time waiting for the first token in ms | 11 | 11 | 9,117 | 9,080 | -0.4% | +1.1% | -12.6% to +15.8% | not asked | not measured |
| confirm | time of the model at work in ms | 11 | 11 | 25,880 | 24,069 | -7.0% | -6.2% | -30.5% to +22.9% | not asked | not measured |
| confirm | rest of the time in ms | 1 | 1 | 497 | 592 | +19.1% | +19.1% | too few items | not asked | not measured |
| confirm | requests | 60 | 60 | 60.2 | 60.8 | +1.0% | +0.9% | -0.3% to +3.5% | not proven | not measured |
| confirm | reasoning calls | 60 | 60 | 44.3 | 49.3 | +11.3% | +16.9% | +5.1% to +32.9% | not asked | not measured |
| confirm | tokens from the cache in percent | 60 | 60 | 0.1639 | 0.5498 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 60 jobs have any) | not measured |
| confirm | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| confirm | cache breaks | 60 | 60 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 60 jobs have any) | not measured |
| confirm | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| confirm | facts kept in the answer in percent | 60 | 60 | 99.33 | 99 | -0.3% | -0.7% | -1.3% to +0.1% | not asked | not measured |
| confirm | wrong statements in the answer | 60 | 60 | 22.8 | 21.8 | -4.4% | -2.3% | -15.1% to +13.0% | not asked | not measured |
| confirm | time to the first answer in ms | 11 | 11 | 30,247 | 27,146 | -10.3% | -10.8% | -27.0% to +25.4% | not asked | not measured |
| confirm | time in tools in ms | 1 | 1 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 1 jobs have any) | not measured |
| confirm | steps | 60 | 60 | 60.2 | 60.8 | +1.0% | +0.9% | -0.3% to +3.5% | not asked | not measured |
| confirm | tool calls | 60 | 60 | 0.2 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 60 jobs have any) | not measured |
| confirm | commands that asked the internet | 60 | 60 | 0.2 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 60 jobs have any) | not measured |
| confirm | fresh input tokens | 60 | 60 | 1,340,338 | 1,271,625 | -5.1% | -4.3% | -5.7% to -3.3% | fewer fresh input tokens | not measured |
| confirm | cached input tokens | 60 | 60 | 3,780 | 15,310 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 60 jobs have any) | not measured |
| confirm | output tokens | 60 | 60 | 16,346 | 16,571 | +1.4% | +1.6% | -4.6% to +6.6% | not proven | not measured |
| confirm | thinking tokens | 60 | 60 | 7,050 | 7,254 | +2.9% | +10.1% | -2.6% to +25.5% | not proven | not measured |

## Every item: cost in dollars

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 0.0814956 | 0.0800276 | 0.0789736 | 0.0821403 |
| `confirm-ai-engineering-from-scratch` | 0.087622 | 0.080644 | 0.083686 | 0.083844 |
| `confirm-ai-for-beginners` | 0.104124 | 0.0923696 | 0.0930376 | 0.103574 |
| `confirm-archify` | 0.0829564 | 0.0778064 | 0.0816364 | 0.0811664 |
| `confirm-anything-llm` | 0.0812064 | 0.0781444 | 0.0790044 | 0.0797764 |
| `confirm-axios` | 0.081944 | 0.079872 | 0.079958 | 0.08071 |
| `confirm-claude-mem` | 0.0783888 | 0.0762768 | 0.0771148 | 0.0773188 |
| `confirm-cli-anything` | 0.079518 | 0.076264 | 0.07676 | 0.076814 |
| `confirm-codex` | 0.104756 | 0.0912264 | 0.0929844 | 0.0931964 |
| `confirm-deepseek-harness` | 0.0765988 | 0.0745248 | 0.0749748 | 0.0749668 |
| `confirm-coolify` | 0.080462 | 0.078858 | 0.078566 | 0.079128 |
| `confirm-daily-stock-analysis` | 0.0818468 | 0.0785928 | 0.0809668 | 0.0803388 |
| `confirm-flutter` | 0.187445 | 0.127461 | 0.152669 | 0.150135 |
| `confirm-deer-flow` | 0.079738 | 0.07571 | 0.075716 | 0.076026 |
| `confirm-docling` | 0.0933932 | 0.0844692 | 0.0877872 | 0.0874072 |
| `confirm-freecodecamp` | 0.103396 | 0.0845356 | 0.0875236 | 0.0901956 |
| `confirm-freellmapi` | 0.0802968 | 0.0768648 | 0.0768188 | 0.0797368 |
| `confirm-front-end-checklist` | 0.0788344 | 0.0774244 | 0.0769804 | 0.0767364 |
| `confirm-hindsight` | 0.0799712 | 0.0759412 | 0.0789352 | 0.0800671 |
| `confirm-hoppscotch` | 0.07446 | 0.073358 | 0.07307 | 0.07343 |
| `confirm-impeccable` | 0.16922 | 0.122248 | 0.14166 | 0.141184 |
| `confirm-ladybird` | 0.107282 | 0.103108 | 0.099138 | 0.099034 |
| `confirm-langchain` | 0.0741844 | 0.0736224 | 0.0727684 | 0.0731944 |
| `confirm-langflow` | 0.14608 | 0.144926 | 0.152036 | 0.14593 |
| `confirm-last30days-skill` | 0.0761628 | 0.0744008 | 0.0742508 | 0.0754168 |
| `confirm-marktext` | 0.082838 | 0.080826 | 0.082536 | 0.081364 |
| `confirm-material-ui` | 0.0764548 | 0.0752728 | 0.0752028 | 0.0749608 |
| `confirm-mermaid` | 0.0904364 | 0.0870144 | 0.0877544 | 0.0843084 |
| `confirm-nest` | 0.0761404 | 0.0737784 | 0.0742964 | 0.0748824 |
| `confirm-ollama` | 0.0841648 | 0.0825688 | 0.0862108 | 0.0815028 |
| `confirm-omniroute` | 0.0928124 | 0.0877664 | 0.0875984 | 0.0876764 |
| `confirm-openclaw` | 0.0817956 | 0.0778636 | 0.0779016 | 0.0806956 |
| `confirm-openinterpreter` | 0.084512 | 0.080816 | 0.0862724 | 0.084106 |
| `confirm-orca` | 0.126691 | 0.106005 | 0.111985 | 0.112957 |
| `confirm-paperclip` | 0.07911 | 0.077342 | 0.078318 | 0.078124 |
| `confirm-pi` | 0.0747816 | 0.0743596 | 0.0753336 | 0.0739676 |
| `confirm-ppt-master` | 0.156638 | 0.13686 | 0.141672 | 0.142294 |
| `confirm-prometheus` | 0.0803548 | 0.0754616 | 0.0758136 | 0.0754836 |
| `confirm-ragflow` | 0.0815116 | 0.0762196 | 0.0784396 | 0.0777536 |
| `confirm-rea` | 0.0985968 | 0.0930388 | 0.0944928 | 0.0957068 |
| `confirm-ruview` | 0.0807472 | 0.0769412 | 0.0778172 | 0.0787132 |
| `confirm-socket-io` | 0.0745888 | 0.0747068 | 0.0733408 | 0.0732788 |
| `confirm-scientific-agent-skills` | 0.0792612 | 0.0780612 | 0.0782132 | 0.0791792 |
| `confirm-storybook` | 0.0802536 | 0.0778956 | 0.0786156 | 0.0787296 |
| `confirm-strata` | 0.097506 | 0.087888 | 0.086798 | 0.09018 |
| `confirm-supabase` | 0.11037 | 0.0856336 | 0.0867236 | 0.0985916 |
| `confirm-superset` | 0.0769068 | 0.0746468 | 0.0747408 | 0.0747728 |
| `confirm-svelte` | 0.0761532 | 0.0735372 | 0.0736592 | 0.0740052 |
| `confirm-sway` | 0.0752932 | 0.0730992 | 0.0743212 | 0.0733372 |
| `confirm-t3code` | 0.0857415 | 0.0804745 | 0.084242 | 0.083882 |
| `confirm-tech-interview-handbook` | 0.0794432 | 0.0752112 | 0.0774212 | 0.0772072 |
| `confirm-traefik` | 0.0831092 | 0.0791752 | 0.0839332 | 0.0803532 |
| `confirm-transformers` | 0.0788108 | 0.0759848 | 0.0758208 | 0.0773128 |
| `confirm-ui` | 0.0822516 | 0.0813356 | 0.0807836 | 0.0812176 |
| `confirm-ui-ux-pro-max-skill` | 0.15697 | 0.123664 | 0.130178 | 0.134224 |
| `confirm-union` | 0.0805308 | 0.0788388 | 0.0796208 | 0.0794988 |
| `confirm-understand-anything` | 0.0870488 | 0.0848428 | 0.0852988 | 0.0853968 |
| `confirm-unsloth` | 0.109644 | 0.0996664 | 0.104636 | 0.10398 |
| `confirm-vllm` | 0.112651 | 0.101025 | 0.103717 | 0.104471 |
| `confirm-webpack` | 0.0794524 | 0.0770204 | 0.0764624 | 0.0779172 |

## Every item: total time in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | no data | no data | no data | no data |
| `confirm-ai-engineering-from-scratch` | no data | no data | no data | no data |
| `confirm-ai-for-beginners` | 3,577 | 2,951 | 3,642 | 3,164 |
| `confirm-archify` | no data | no data | no data | no data |
| `confirm-anything-llm` | no data | no data | no data | no data |
| `confirm-axios` | 2,417 | 2,903 | 2,847 | 3,530 |
| `confirm-claude-mem` | no data | no data | no data | no data |
| `confirm-cli-anything` | no data | no data | no data | no data |
| `confirm-codex` | no data | no data | no data | no data |
| `confirm-deepseek-harness` | no data | no data | no data | no data |
| `confirm-coolify` | no data | no data | no data | no data |
| `confirm-daily-stock-analysis` | no data | no data | no data | no data |
| `confirm-flutter` | no data | no data | no data | no data |
| `confirm-deer-flow` | no data | no data | no data | no data |
| `confirm-docling` | 6,202 | 7,239 | 6,351 | 4,524 |
| `confirm-freecodecamp` | no data | no data | no data | no data |
| `confirm-freellmapi` | no data | no data | no data | no data |
| `confirm-front-end-checklist` | no data | no data | no data | no data |
| `confirm-hindsight` | no data | no data | no data | no data |
| `confirm-hoppscotch` | no data | no data | no data | no data |
| `confirm-impeccable` | 3,160 | 3,388 | 2,987 | 3,109 |
| `confirm-ladybird` | 7,519 | 7,753 | 7,829 | 6,880 |
| `confirm-langchain` | no data | no data | no data | no data |
| `confirm-langflow` | no data | no data | no data | no data |
| `confirm-last30days-skill` | no data | no data | no data | no data |
| `confirm-marktext` | no data | no data | no data | no data |
| `confirm-material-ui` | no data | no data | no data | no data |
| `confirm-mermaid` | no data | no data | no data | no data |
| `confirm-nest` | no data | no data | no data | no data |
| `confirm-ollama` | no data | no data | no data | no data |
| `confirm-omniroute` | no data | no data | no data | no data |
| `confirm-openclaw` | no data | no data | no data | no data |
| `confirm-openinterpreter` | no data | no data | no data | no data |
| `confirm-orca` | no data | no data | no data | no data |
| `confirm-paperclip` | no data | no data | no data | no data |
| `confirm-pi` | no data | no data | no data | no data |
| `confirm-ppt-master` | no data | no data | no data | no data |
| `confirm-prometheus` | no data | no data | no data | no data |
| `confirm-ragflow` | no data | no data | no data | no data |
| `confirm-rea` | no data | no data | no data | no data |
| `confirm-ruview` | no data | no data | no data | no data |
| `confirm-socket-io` | no data | no data | no data | no data |
| `confirm-scientific-agent-skills` | no data | no data | no data | no data |
| `confirm-storybook` | 2,464 | 1,714 | 1,363 | 1,600 |
| `confirm-strata` | 1,746 | 2,115 | 1,611 | 1,614 |
| `confirm-supabase` | no data | no data | no data | no data |
| `confirm-superset` | no data | no data | no data | no data |
| `confirm-svelte` | no data | no data | no data | no data |
| `confirm-sway` | no data | no data | no data | no data |
| `confirm-t3code` | no data | no data | no data | no data |
| `confirm-tech-interview-handbook` | 2,773 | 2,972 | 2,453 | 1,722 |
| `confirm-traefik` | no data | no data | no data | no data |
| `confirm-transformers` | 3,613 | 3,732 | 3,824 | 5,101 |
| `confirm-ui` | 5,175 | 4,492 | 4,759 | 4,124 |
| `confirm-ui-ux-pro-max-skill` | no data | no data | no data | no data |
| `confirm-union` | no data | no data | no data | no data |
| `confirm-understand-anything` | no data | no data | no data | no data |
| `confirm-unsloth` | 3,613 | 7,432 | 3,463 | 3,243 |
| `confirm-vllm` | no data | no data | no data | no data |
| `confirm-webpack` | no data | no data | no data | no data |

## Every item: time waiting for the model in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | no data | no data | no data | no data |
| `confirm-ai-engineering-from-scratch` | no data | no data | no data | no data |
| `confirm-ai-for-beginners` | 2,601 | 2,509 | 3,117 | 2,708 |
| `confirm-archify` | no data | no data | no data | no data |
| `confirm-anything-llm` | no data | no data | no data | no data |
| `confirm-axios` | 1,643 | 2,240 | 2,180 | 2,589 |
| `confirm-claude-mem` | no data | no data | no data | no data |
| `confirm-cli-anything` | no data | no data | no data | no data |
| `confirm-codex` | no data | no data | no data | no data |
| `confirm-deepseek-harness` | no data | no data | no data | no data |
| `confirm-coolify` | no data | no data | no data | no data |
| `confirm-daily-stock-analysis` | no data | no data | no data | no data |
| `confirm-flutter` | no data | no data | no data | no data |
| `confirm-deer-flow` | no data | no data | no data | no data |
| `confirm-docling` | 5,698 | 6,629 | 5,802 | 3,893 |
| `confirm-freecodecamp` | no data | no data | no data | no data |
| `confirm-freellmapi` | no data | no data | no data | no data |
| `confirm-front-end-checklist` | no data | no data | no data | no data |
| `confirm-hindsight` | no data | no data | no data | no data |
| `confirm-hoppscotch` | no data | no data | no data | no data |
| `confirm-impeccable` | 2,715 | 2,617 | 2,503 | 2,661 |
| `confirm-ladybird` | 6,873 | 7,305 | 7,223 | 6,372 |
| `confirm-langchain` | no data | no data | no data | no data |
| `confirm-langflow` | no data | no data | no data | no data |
| `confirm-last30days-skill` | no data | no data | no data | no data |
| `confirm-marktext` | no data | no data | no data | no data |
| `confirm-material-ui` | no data | no data | no data | no data |
| `confirm-mermaid` | no data | no data | no data | no data |
| `confirm-nest` | no data | no data | no data | no data |
| `confirm-ollama` | no data | no data | no data | no data |
| `confirm-omniroute` | no data | no data | no data | no data |
| `confirm-openclaw` | no data | no data | no data | no data |
| `confirm-openinterpreter` | no data | no data | no data | no data |
| `confirm-orca` | no data | no data | no data | no data |
| `confirm-paperclip` | no data | no data | no data | no data |
| `confirm-pi` | no data | no data | no data | no data |
| `confirm-ppt-master` | no data | no data | no data | no data |
| `confirm-prometheus` | no data | no data | no data | no data |
| `confirm-ragflow` | no data | no data | no data | no data |
| `confirm-rea` | no data | no data | no data | no data |
| `confirm-ruview` | no data | no data | no data | no data |
| `confirm-socket-io` | no data | no data | no data | no data |
| `confirm-scientific-agent-skills` | no data | no data | no data | no data |
| `confirm-storybook` | 1,040 | 1,350 | 1,000 | 1,220 |
| `confirm-strata` | 1,328 | 1,623 | 1,228 | 1,176 |
| `confirm-supabase` | no data | no data | no data | no data |
| `confirm-superset` | no data | no data | no data | no data |
| `confirm-svelte` | no data | no data | no data | no data |
| `confirm-sway` | no data | no data | no data | no data |
| `confirm-t3code` | no data | no data | no data | no data |
| `confirm-tech-interview-handbook` | 2,333 | 2,500 | 2,004 | 1,273 |
| `confirm-traefik` | no data | no data | no data | no data |
| `confirm-transformers` | 2,960 | 3,316 | 3,424 | 4,674 |
| `confirm-ui` | 4,535 | 3,899 | 4,224 | 3,696 |
| `confirm-ui-ux-pro-max-skill` | no data | no data | no data | no data |
| `confirm-union` | no data | no data | no data | no data |
| `confirm-understand-anything` | no data | no data | no data | no data |
| `confirm-unsloth` | 3,162 | 6,943 | 3,003 | 2,788 |
| `confirm-vllm` | no data | no data | no data | no data |
| `confirm-webpack` | no data | no data | no data | no data |

## Every item: time waiting for the first token in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | no data | no data | no data | no data |
| `confirm-ai-engineering-from-scratch` | no data | no data | no data | no data |
| `confirm-ai-for-beginners` | 678 | 637.5 | 730.5 | 738.5 |
| `confirm-archify` | no data | no data | no data | no data |
| `confirm-anything-llm` | no data | no data | no data | no data |
| `confirm-axios` | 739 | 780 | 1,091 | 1,101 |
| `confirm-claude-mem` | no data | no data | no data | no data |
| `confirm-cli-anything` | no data | no data | no data | no data |
| `confirm-codex` | no data | no data | no data | no data |
| `confirm-deepseek-harness` | no data | no data | no data | no data |
| `confirm-coolify` | no data | no data | no data | no data |
| `confirm-daily-stock-analysis` | no data | no data | no data | no data |
| `confirm-flutter` | no data | no data | no data | no data |
| `confirm-deer-flow` | no data | no data | no data | no data |
| `confirm-docling` | 1,336 | 1,013 | 1,152 | 837 |
| `confirm-freecodecamp` | no data | no data | no data | no data |
| `confirm-freellmapi` | no data | no data | no data | no data |
| `confirm-front-end-checklist` | no data | no data | no data | no data |
| `confirm-hindsight` | no data | no data | no data | no data |
| `confirm-hoppscotch` | no data | no data | no data | no data |
| `confirm-impeccable` | 643 | 649 | 802 | 842 |
| `confirm-ladybird` | 1,086 | 1,194 | 1,227 | 1,036 |
| `confirm-langchain` | no data | no data | no data | no data |
| `confirm-langflow` | no data | no data | no data | no data |
| `confirm-last30days-skill` | no data | no data | no data | no data |
| `confirm-marktext` | no data | no data | no data | no data |
| `confirm-material-ui` | no data | no data | no data | no data |
| `confirm-mermaid` | no data | no data | no data | no data |
| `confirm-nest` | no data | no data | no data | no data |
| `confirm-ollama` | no data | no data | no data | no data |
| `confirm-omniroute` | no data | no data | no data | no data |
| `confirm-openclaw` | no data | no data | no data | no data |
| `confirm-openinterpreter` | no data | no data | no data | no data |
| `confirm-orca` | no data | no data | no data | no data |
| `confirm-paperclip` | no data | no data | no data | no data |
| `confirm-pi` | no data | no data | no data | no data |
| `confirm-ppt-master` | no data | no data | no data | no data |
| `confirm-prometheus` | no data | no data | no data | no data |
| `confirm-ragflow` | no data | no data | no data | no data |
| `confirm-rea` | no data | no data | no data | no data |
| `confirm-ruview` | no data | no data | no data | no data |
| `confirm-socket-io` | no data | no data | no data | no data |
| `confirm-scientific-agent-skills` | no data | no data | no data | no data |
| `confirm-storybook` | 710 | 691 | 598 | 644 |
| `confirm-strata` | 705 | 713 | 669 | 659 |
| `confirm-supabase` | no data | no data | no data | no data |
| `confirm-superset` | no data | no data | no data | no data |
| `confirm-svelte` | no data | no data | no data | no data |
| `confirm-sway` | no data | no data | no data | no data |
| `confirm-t3code` | no data | no data | no data | no data |
| `confirm-tech-interview-handbook` | 697 | 1,229 | 652 | 718 |
| `confirm-traefik` | no data | no data | no data | no data |
| `confirm-transformers` | 665 | 658 | 719 | 703 |
| `confirm-ui` | 769 | 904 | 751 | 803 |
| `confirm-ui-ux-pro-max-skill` | no data | no data | no data | no data |
| `confirm-union` | no data | no data | no data | no data |
| `confirm-understand-anything` | no data | no data | no data | no data |
| `confirm-unsloth` | 1,089 | 1,200 | 1,041 | 998 |
| `confirm-vllm` | no data | no data | no data | no data |
| `confirm-webpack` | no data | no data | no data | no data |

## Every item: time of the model at work in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | no data | no data | no data | no data |
| `confirm-ai-engineering-from-scratch` | no data | no data | no data | no data |
| `confirm-ai-for-beginners` | 1,924 | 1,876 | 2,390 | 1,977 |
| `confirm-archify` | no data | no data | no data | no data |
| `confirm-anything-llm` | no data | no data | no data | no data |
| `confirm-axios` | 903 | 1,461 | 1,087 | 1,486 |
| `confirm-claude-mem` | no data | no data | no data | no data |
| `confirm-cli-anything` | no data | no data | no data | no data |
| `confirm-codex` | no data | no data | no data | no data |
| `confirm-deepseek-harness` | no data | no data | no data | no data |
| `confirm-coolify` | no data | no data | no data | no data |
| `confirm-daily-stock-analysis` | no data | no data | no data | no data |
| `confirm-flutter` | no data | no data | no data | no data |
| `confirm-deer-flow` | no data | no data | no data | no data |
| `confirm-docling` | 4,369 | 5,645 | 4,695 | 3,095 |
| `confirm-freecodecamp` | no data | no data | no data | no data |
| `confirm-freellmapi` | no data | no data | no data | no data |
| `confirm-front-end-checklist` | no data | no data | no data | no data |
| `confirm-hindsight` | no data | no data | no data | no data |
| `confirm-hoppscotch` | no data | no data | no data | no data |
| `confirm-impeccable` | 2,077 | 1,972 | 1,712 | 1,830 |
| `confirm-ladybird` | 5,783 | 6,110 | 6,000 | 5,341 |
| `confirm-langchain` | no data | no data | no data | no data |
| `confirm-langflow` | no data | no data | no data | no data |
| `confirm-last30days-skill` | no data | no data | no data | no data |
| `confirm-marktext` | no data | no data | no data | no data |
| `confirm-material-ui` | no data | no data | no data | no data |
| `confirm-mermaid` | no data | no data | no data | no data |
| `confirm-nest` | no data | no data | no data | no data |
| `confirm-ollama` | no data | no data | no data | no data |
| `confirm-omniroute` | no data | no data | no data | no data |
| `confirm-openclaw` | no data | no data | no data | no data |
| `confirm-openinterpreter` | no data | no data | no data | no data |
| `confirm-orca` | no data | no data | no data | no data |
| `confirm-paperclip` | no data | no data | no data | no data |
| `confirm-pi` | no data | no data | no data | no data |
| `confirm-ppt-master` | no data | no data | no data | no data |
| `confirm-prometheus` | no data | no data | no data | no data |
| `confirm-ragflow` | no data | no data | no data | no data |
| `confirm-rea` | no data | no data | no data | no data |
| `confirm-ruview` | no data | no data | no data | no data |
| `confirm-socket-io` | no data | no data | no data | no data |
| `confirm-scientific-agent-skills` | no data | no data | no data | no data |
| `confirm-storybook` | 402 | 662 | 403 | 580 |
| `confirm-strata` | 628 | 926 | 558 | 524 |
| `confirm-supabase` | no data | no data | no data | no data |
| `confirm-superset` | no data | no data | no data | no data |
| `confirm-svelte` | no data | no data | no data | no data |
| `confirm-sway` | no data | no data | no data | no data |
| `confirm-t3code` | no data | no data | no data | no data |
| `confirm-tech-interview-handbook` | 1,642 | 1,284 | 1,357 | 565 |
| `confirm-traefik` | no data | no data | no data | no data |
| `confirm-transformers` | 2,297 | 2,660 | 2,705 | 3,978 |
| `confirm-ui` | 3,778 | 3,005 | 3,481 | 2,899 |
| `confirm-ui-ux-pro-max-skill` | no data | no data | no data | no data |
| `confirm-union` | no data | no data | no data | no data |
| `confirm-understand-anything` | no data | no data | no data | no data |
| `confirm-unsloth` | 2,078 | 5,747 | 1,973 | 1,794 |
| `confirm-vllm` | no data | no data | no data | no data |
| `confirm-webpack` | no data | no data | no data | no data |

## Every item: rest of the time in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | no data | no data | no data | no data |
| `confirm-ai-engineering-from-scratch` | no data | no data | no data | no data |
| `confirm-ai-for-beginners` | no data | no data | no data | no data |
| `confirm-archify` | no data | no data | no data | no data |
| `confirm-anything-llm` | no data | no data | no data | no data |
| `confirm-axios` | no data | no data | no data | no data |
| `confirm-claude-mem` | no data | no data | no data | no data |
| `confirm-cli-anything` | no data | no data | no data | no data |
| `confirm-codex` | no data | no data | no data | no data |
| `confirm-deepseek-harness` | no data | no data | no data | no data |
| `confirm-coolify` | no data | no data | no data | no data |
| `confirm-daily-stock-analysis` | no data | no data | no data | no data |
| `confirm-flutter` | no data | no data | no data | no data |
| `confirm-deer-flow` | no data | no data | no data | no data |
| `confirm-docling` | 497 | 581 | 504 | 592 |
| `confirm-freecodecamp` | no data | no data | no data | no data |
| `confirm-freellmapi` | no data | no data | no data | no data |
| `confirm-front-end-checklist` | no data | no data | no data | no data |
| `confirm-hindsight` | no data | no data | no data | no data |
| `confirm-hoppscotch` | no data | no data | no data | no data |
| `confirm-impeccable` | no data | no data | no data | no data |
| `confirm-ladybird` | no data | no data | no data | no data |
| `confirm-langchain` | no data | no data | no data | no data |
| `confirm-langflow` | no data | no data | no data | no data |
| `confirm-last30days-skill` | no data | no data | no data | no data |
| `confirm-marktext` | no data | no data | no data | no data |
| `confirm-material-ui` | no data | no data | no data | no data |
| `confirm-mermaid` | no data | no data | no data | no data |
| `confirm-nest` | no data | no data | no data | no data |
| `confirm-ollama` | no data | no data | no data | no data |
| `confirm-omniroute` | no data | no data | no data | no data |
| `confirm-openclaw` | no data | no data | no data | no data |
| `confirm-openinterpreter` | no data | no data | no data | no data |
| `confirm-orca` | no data | no data | no data | no data |
| `confirm-paperclip` | no data | no data | no data | no data |
| `confirm-pi` | no data | no data | no data | no data |
| `confirm-ppt-master` | no data | no data | no data | no data |
| `confirm-prometheus` | no data | no data | no data | no data |
| `confirm-ragflow` | no data | no data | no data | no data |
| `confirm-rea` | no data | no data | no data | no data |
| `confirm-ruview` | no data | no data | no data | no data |
| `confirm-socket-io` | no data | no data | no data | no data |
| `confirm-scientific-agent-skills` | no data | no data | no data | no data |
| `confirm-storybook` | no data | no data | no data | no data |
| `confirm-strata` | no data | no data | no data | no data |
| `confirm-supabase` | no data | no data | no data | no data |
| `confirm-superset` | no data | no data | no data | no data |
| `confirm-svelte` | no data | no data | no data | no data |
| `confirm-sway` | no data | no data | no data | no data |
| `confirm-t3code` | no data | no data | no data | no data |
| `confirm-tech-interview-handbook` | no data | no data | no data | no data |
| `confirm-traefik` | no data | no data | no data | no data |
| `confirm-transformers` | no data | no data | no data | no data |
| `confirm-ui` | no data | no data | no data | no data |
| `confirm-ui-ux-pro-max-skill` | no data | no data | no data | no data |
| `confirm-union` | no data | no data | no data | no data |
| `confirm-understand-anything` | no data | no data | no data | no data |
| `confirm-unsloth` | no data | no data | no data | no data |
| `confirm-vllm` | no data | no data | no data | no data |
| `confirm-webpack` | no data | no data | no data | no data |

## Every item: requests

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 1 | 1.2 | 1 | 1.4 |
| `confirm-ai-engineering-from-scratch` | 1 | 1 | 1 | 1 |
| `confirm-ai-for-beginners` | 1 | 1 | 1 | 1 |
| `confirm-archify` | 1 | 1 | 1 | 1 |
| `confirm-anything-llm` | 1 | 1 | 1 | 1 |
| `confirm-axios` | 1 | 1 | 1 | 1 |
| `confirm-claude-mem` | 1 | 1 | 1 | 1 |
| `confirm-cli-anything` | 1 | 1 | 1 | 1 |
| `confirm-codex` | 1 | 1 | 1 | 1 |
| `confirm-deepseek-harness` | 1 | 1 | 1 | 1 |
| `confirm-coolify` | 1 | 1 | 1 | 1 |
| `confirm-daily-stock-analysis` | 1 | 1 | 1 | 1 |
| `confirm-flutter` | 1 | 1 | 1 | 1 |
| `confirm-deer-flow` | 1 | 1 | 1 | 1 |
| `confirm-docling` | 1 | 1 | 1 | 1 |
| `confirm-freecodecamp` | 1 | 1 | 1 | 1 |
| `confirm-freellmapi` | 1 | 1 | 1 | 1 |
| `confirm-front-end-checklist` | 1 | 1 | 1 | 1 |
| `confirm-hindsight` | 1 | 1 | 1 | 1.2 |
| `confirm-hoppscotch` | 1 | 1 | 1 | 1 |
| `confirm-impeccable` | 1 | 1 | 1 | 1 |
| `confirm-ladybird` | 1 | 1 | 1 | 1 |
| `confirm-langchain` | 1 | 1 | 1 | 1 |
| `confirm-langflow` | 1 | 1 | 1 | 1 |
| `confirm-last30days-skill` | 1 | 1 | 1 | 1 |
| `confirm-marktext` | 1 | 1 | 1 | 1 |
| `confirm-material-ui` | 1 | 1 | 1 | 1 |
| `confirm-mermaid` | 1 | 1 | 1 | 1 |
| `confirm-nest` | 1 | 1 | 1 | 1 |
| `confirm-ollama` | 1 | 1 | 1 | 1 |
| `confirm-omniroute` | 1 | 1 | 1 | 1 |
| `confirm-openclaw` | 1 | 1 | 1 | 1 |
| `confirm-openinterpreter` | 1 | 1 | 1.2 | 1 |
| `confirm-orca` | 1 | 1 | 1 | 1 |
| `confirm-paperclip` | 1 | 1 | 1 | 1 |
| `confirm-pi` | 1 | 1 | 1 | 1 |
| `confirm-ppt-master` | 1 | 1 | 1 | 1 |
| `confirm-prometheus` | 1.2 | 1 | 1 | 1 |
| `confirm-ragflow` | 1 | 1 | 1 | 1 |
| `confirm-rea` | 1 | 1 | 1 | 1 |
| `confirm-ruview` | 1 | 1 | 1 | 1 |
| `confirm-socket-io` | 1 | 1 | 1 | 1 |
| `confirm-scientific-agent-skills` | 1 | 1 | 1 | 1 |
| `confirm-storybook` | 1 | 1 | 1 | 1 |
| `confirm-strata` | 1 | 1 | 1 | 1 |
| `confirm-supabase` | 1 | 1 | 1 | 1 |
| `confirm-superset` | 1 | 1 | 1 | 1 |
| `confirm-svelte` | 1 | 1 | 1 | 1 |
| `confirm-sway` | 1 | 1 | 1 | 1 |
| `confirm-t3code` | 1 | 1 | 1 | 1 |
| `confirm-tech-interview-handbook` | 1 | 1 | 1 | 1 |
| `confirm-traefik` | 1 | 1 | 1 | 1 |
| `confirm-transformers` | 1 | 1 | 1 | 1 |
| `confirm-ui` | 1 | 1 | 1 | 1 |
| `confirm-ui-ux-pro-max-skill` | 1 | 1 | 1 | 1 |
| `confirm-union` | 1 | 1 | 1 | 1 |
| `confirm-understand-anything` | 1 | 1 | 1 | 1 |
| `confirm-unsloth` | 1 | 1 | 1 | 1 |
| `confirm-vllm` | 1 | 1 | 1 | 1 |
| `confirm-webpack` | 1 | 1 | 1 | 1.2 |

## Every item: reasoning calls

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 0.6 | 1 | 1 | 1.4 |
| `confirm-ai-engineering-from-scratch` | 0.6 | 1 | 0.6 | 0.8 |
| `confirm-ai-for-beginners` | 1 | 1 | 1 | 1 |
| `confirm-archify` | 0.6 | 0.8 | 0.8 | 0.8 |
| `confirm-anything-llm` | 1 | 1 | 1 | 1 |
| `confirm-axios` | 0.6 | 1 | 0.4 | 0.6 |
| `confirm-claude-mem` | 0.4 | 0.2 | 0.6 | 0.2 |
| `confirm-cli-anything` | 0.8 | 0.8 | 0.6 | 0.6 |
| `confirm-codex` | 0.6 | 0.8 | 0.6 | 0.6 |
| `confirm-deepseek-harness` | 0.8 | 1 | 0.6 | 0.8 |
| `confirm-coolify` | 1 | 1 | 1 | 1 |
| `confirm-daily-stock-analysis` | 0.8 | 1 | 1 | 1 |
| `confirm-flutter` | 0.6 | 0.8 | 0.6 | 0.8 |
| `confirm-deer-flow` | 1 | 1 | 1 | 0.8 |
| `confirm-docling` | 1 | 1 | 1 | 1 |
| `confirm-freecodecamp` | 1 | 1 | 0.8 | 0.8 |
| `confirm-freellmapi` | 0.8 | 1 | 1 | 0.6 |
| `confirm-front-end-checklist` | 1 | 1 | 1 | 1 |
| `confirm-hindsight` | 0.4 | 0.8 | 0.6 | 0.6 |
| `confirm-hoppscotch` | 0.6 | 0.8 | 0.4 | 0.6 |
| `confirm-impeccable` | 1 | 1 | 1 | 1 |
| `confirm-ladybird` | 1 | 1 | 1 | 1 |
| `confirm-langchain` | 0.6 | 0.8 | 0.4 | 0.4 |
| `confirm-langflow` | 0.8 | 0.8 | 1 | 0.8 |
| `confirm-last30days-skill` | 0.6 | 1 | 0.8 | 1 |
| `confirm-marktext` | 1 | 1 | 1 | 1 |
| `confirm-material-ui` | 0.8 | 1 | 0.6 | 0.6 |
| `confirm-mermaid` | 1 | 1 | 1 | 1 |
| `confirm-nest` | 0.6 | 0.6 | 1 | 0.8 |
| `confirm-ollama` | 0.6 | 1 | 0.8 | 1 |
| `confirm-omniroute` | 1 | 1 | 1 | 1 |
| `confirm-openclaw` | 1 | 1 | 1 | 1 |
| `confirm-openinterpreter` | 1 | 1 | 1.2 | 1 |
| `confirm-orca` | 0.8 | 1 | 0.6 | 1 |
| `confirm-paperclip` | 0.6 | 0.6 | 0.8 | 0.8 |
| `confirm-pi` | 0.2 | 1 | 1 | 0.6 |
| `confirm-ppt-master` | 1 | 0.8 | 1 | 0.8 |
| `confirm-prometheus` | 1 | 0 | 1 | 0.2 |
| `confirm-ragflow` | 0.4 | 1 | 0.4 | 0.8 |
| `confirm-rea` | 0.8 | 0.8 | 0.6 | 1 |
| `confirm-ruview` | 0.8 | 0.8 | 0.8 | 0.8 |
| `confirm-socket-io` | 0.2 | 0.8 | 0.4 | 0.4 |
| `confirm-scientific-agent-skills` | 1 | 1 | 1 | 1 |
| `confirm-storybook` | 0.2 | 0.8 | 0.4 | 0.6 |
| `confirm-strata` | 1 | 1 | 1 | 1 |
| `confirm-supabase` | 0.4 | 0.4 | 0.6 | 0.8 |
| `confirm-superset` | 0 | 0.2 | 0.2 | 0.2 |
| `confirm-svelte` | 0.4 | 0.8 | 0.6 | 0.6 |
| `confirm-sway` | 0.8 | 1 | 0.8 | 1 |
| `confirm-t3code` | 0.5 | 0.75 | 0.25 | 0.5 |
| `confirm-tech-interview-handbook` | 0.2 | 0.8 | 0.6 | 0.6 |
| `confirm-traefik` | 1 | 1 | 0.8 | 1 |
| `confirm-transformers` | 1 | 1 | 1 | 1 |
| `confirm-ui` | 0.8 | 1 | 1 | 1 |
| `confirm-ui-ux-pro-max-skill` | 0.8 | 1 | 1 | 1 |
| `confirm-union` | 0.6 | 1 | 0.8 | 0.8 |
| `confirm-understand-anything` | 0.8 | 1 | 0.8 | 1 |
| `confirm-unsloth` | 0.8 | 1 | 1 | 1 |
| `confirm-vllm` | 1 | 1 | 1 | 1 |
| `confirm-webpack` | 1 | 1 | 1 | 1.2 |

## Every item: tokens from the cache in percent

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 0 | 9.86695 | 0 | 13.2328 |
| `confirm-ai-engineering-from-scratch` | 0 | 0 | 0 | 0 |
| `confirm-ai-for-beginners` | 0 | 0 | 0 | 0 |
| `confirm-archify` | 0 | 0 | 0 | 0 |
| `confirm-anything-llm` | 0 | 0 | 0 | 0 |
| `confirm-axios` | 0 | 0 | 0 | 0 |
| `confirm-claude-mem` | 0 | 0 | 0 | 0 |
| `confirm-cli-anything` | 0 | 0 | 0 | 0 |
| `confirm-codex` | 0 | 0 | 0 | 0 |
| `confirm-deepseek-harness` | 0 | 0 | 0 | 0 |
| `confirm-coolify` | 0 | 0 | 0 | 0 |
| `confirm-daily-stock-analysis` | 0 | 0 | 0 | 0 |
| `confirm-flutter` | 0 | 0 | 0 | 0 |
| `confirm-deer-flow` | 0 | 0 | 0 | 0 |
| `confirm-docling` | 0 | 0 | 0 | 0 |
| `confirm-freecodecamp` | 0 | 0 | 0 | 0 |
| `confirm-freellmapi` | 0 | 0 | 0 | 0 |
| `confirm-front-end-checklist` | 0 | 0 | 0 | 0 |
| `confirm-hindsight` | 0 | 0 | 0 | 9.89398 |
| `confirm-hoppscotch` | 0 | 0 | 0 | 0 |
| `confirm-impeccable` | 0 | 0 | 0 | 0 |
| `confirm-ladybird` | 0 | 0 | 0 | 0 |
| `confirm-langchain` | 0 | 0 | 0 | 0 |
| `confirm-langflow` | 0 | 0 | 0 | 0 |
| `confirm-last30days-skill` | 0 | 0 | 0 | 0 |
| `confirm-marktext` | 0 | 0 | 0 | 0 |
| `confirm-material-ui` | 0 | 0 | 0 | 0 |
| `confirm-mermaid` | 0 | 0 | 0 | 0 |
| `confirm-nest` | 0 | 0 | 0 | 0 |
| `confirm-ollama` | 0 | 0 | 0 | 0 |
| `confirm-omniroute` | 0 | 0 | 0 | 0 |
| `confirm-openclaw` | 0 | 0 | 0 | 0 |
| `confirm-openinterpreter` | 0 | 0 | 9.9067 | 0 |
| `confirm-orca` | 0 | 0 | 0 | 0 |
| `confirm-paperclip` | 0 | 0 | 0 | 0 |
| `confirm-pi` | 0 | 0 | 0 | 0 |
| `confirm-ppt-master` | 0 | 0 | 0 | 0 |
| `confirm-prometheus` | 9.83683 | 0 | 0 | 0 |
| `confirm-ragflow` | 0 | 0 | 0 | 0 |
| `confirm-rea` | 0 | 0 | 0 | 0 |
| `confirm-ruview` | 0 | 0 | 0 | 0 |
| `confirm-socket-io` | 0 | 0 | 0 | 0 |
| `confirm-scientific-agent-skills` | 0 | 0 | 0 | 0 |
| `confirm-storybook` | 0 | 0 | 0 | 0 |
| `confirm-strata` | 0 | 0 | 0 | 0 |
| `confirm-supabase` | 0 | 0 | 0 | 0 |
| `confirm-superset` | 0 | 0 | 0 | 0 |
| `confirm-svelte` | 0 | 0 | 0 | 0 |
| `confirm-sway` | 0 | 0 | 0 | 0 |
| `confirm-t3code` | 0 | 0 | 0 | 0 |
| `confirm-tech-interview-handbook` | 0 | 0 | 0 | 0 |
| `confirm-traefik` | 0 | 0 | 0 | 0 |
| `confirm-transformers` | 0 | 0 | 0 | 0 |
| `confirm-ui` | 0 | 0 | 0 | 0 |
| `confirm-ui-ux-pro-max-skill` | 0 | 0 | 0 | 0 |
| `confirm-union` | 0 | 0 | 0 | 0 |
| `confirm-understand-anything` | 0 | 0 | 0 | 0 |
| `confirm-unsloth` | 0 | 0 | 0 | 0 |
| `confirm-vllm` | 0 | 0 | 0 | 0 |
| `confirm-webpack` | 0 | 0 | 0 | 9.8638 |

## Every item: tokens from the cache after the first request in percent

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | no data | no data | no data | no data |
| `confirm-ai-engineering-from-scratch` | no data | no data | no data | no data |
| `confirm-ai-for-beginners` | no data | no data | no data | no data |
| `confirm-archify` | no data | no data | no data | no data |
| `confirm-anything-llm` | no data | no data | no data | no data |
| `confirm-axios` | no data | no data | no data | no data |
| `confirm-claude-mem` | no data | no data | no data | no data |
| `confirm-cli-anything` | no data | no data | no data | no data |
| `confirm-codex` | no data | no data | no data | no data |
| `confirm-deepseek-harness` | no data | no data | no data | no data |
| `confirm-coolify` | no data | no data | no data | no data |
| `confirm-daily-stock-analysis` | no data | no data | no data | no data |
| `confirm-flutter` | no data | no data | no data | no data |
| `confirm-deer-flow` | no data | no data | no data | no data |
| `confirm-docling` | no data | no data | no data | no data |
| `confirm-freecodecamp` | no data | no data | no data | no data |
| `confirm-freellmapi` | no data | no data | no data | no data |
| `confirm-front-end-checklist` | no data | no data | no data | no data |
| `confirm-hindsight` | no data | no data | no data | no data |
| `confirm-hoppscotch` | no data | no data | no data | no data |
| `confirm-impeccable` | no data | no data | no data | no data |
| `confirm-ladybird` | no data | no data | no data | no data |
| `confirm-langchain` | no data | no data | no data | no data |
| `confirm-langflow` | no data | no data | no data | no data |
| `confirm-last30days-skill` | no data | no data | no data | no data |
| `confirm-marktext` | no data | no data | no data | no data |
| `confirm-material-ui` | no data | no data | no data | no data |
| `confirm-mermaid` | no data | no data | no data | no data |
| `confirm-nest` | no data | no data | no data | no data |
| `confirm-ollama` | no data | no data | no data | no data |
| `confirm-omniroute` | no data | no data | no data | no data |
| `confirm-openclaw` | no data | no data | no data | no data |
| `confirm-openinterpreter` | no data | no data | no data | no data |
| `confirm-orca` | no data | no data | no data | no data |
| `confirm-paperclip` | no data | no data | no data | no data |
| `confirm-pi` | no data | no data | no data | no data |
| `confirm-ppt-master` | no data | no data | no data | no data |
| `confirm-prometheus` | no data | no data | no data | no data |
| `confirm-ragflow` | no data | no data | no data | no data |
| `confirm-rea` | no data | no data | no data | no data |
| `confirm-ruview` | no data | no data | no data | no data |
| `confirm-socket-io` | no data | no data | no data | no data |
| `confirm-scientific-agent-skills` | no data | no data | no data | no data |
| `confirm-storybook` | no data | no data | no data | no data |
| `confirm-strata` | no data | no data | no data | no data |
| `confirm-supabase` | no data | no data | no data | no data |
| `confirm-superset` | no data | no data | no data | no data |
| `confirm-svelte` | no data | no data | no data | no data |
| `confirm-sway` | no data | no data | no data | no data |
| `confirm-t3code` | no data | no data | no data | no data |
| `confirm-tech-interview-handbook` | no data | no data | no data | no data |
| `confirm-traefik` | no data | no data | no data | no data |
| `confirm-transformers` | no data | no data | no data | no data |
| `confirm-ui` | no data | no data | no data | no data |
| `confirm-ui-ux-pro-max-skill` | no data | no data | no data | no data |
| `confirm-union` | no data | no data | no data | no data |
| `confirm-understand-anything` | no data | no data | no data | no data |
| `confirm-unsloth` | no data | no data | no data | no data |
| `confirm-vllm` | no data | no data | no data | no data |
| `confirm-webpack` | no data | no data | no data | no data |

## Every item: cache breaks

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 0 | 0 | 0 | 0 |
| `confirm-ai-engineering-from-scratch` | 0 | 0 | 0 | 0 |
| `confirm-ai-for-beginners` | 0 | 0 | 0 | 0 |
| `confirm-archify` | 0 | 0 | 0 | 0 |
| `confirm-anything-llm` | 0 | 0 | 0 | 0 |
| `confirm-axios` | 0 | 0 | 0 | 0 |
| `confirm-claude-mem` | 0 | 0 | 0 | 0 |
| `confirm-cli-anything` | 0 | 0 | 0 | 0 |
| `confirm-codex` | 0 | 0 | 0 | 0 |
| `confirm-deepseek-harness` | 0 | 0 | 0 | 0 |
| `confirm-coolify` | 0 | 0 | 0 | 0 |
| `confirm-daily-stock-analysis` | 0 | 0 | 0 | 0 |
| `confirm-flutter` | 0 | 0 | 0 | 0 |
| `confirm-deer-flow` | 0 | 0 | 0 | 0 |
| `confirm-docling` | 0 | 0 | 0 | 0 |
| `confirm-freecodecamp` | 0 | 0 | 0 | 0 |
| `confirm-freellmapi` | 0 | 0 | 0 | 0 |
| `confirm-front-end-checklist` | 0 | 0 | 0 | 0 |
| `confirm-hindsight` | 0 | 0 | 0 | 0 |
| `confirm-hoppscotch` | 0 | 0 | 0 | 0 |
| `confirm-impeccable` | 0 | 0 | 0 | 0 |
| `confirm-ladybird` | 0 | 0 | 0 | 0 |
| `confirm-langchain` | 0 | 0 | 0 | 0 |
| `confirm-langflow` | 0 | 0 | 0 | 0 |
| `confirm-last30days-skill` | 0 | 0 | 0 | 0 |
| `confirm-marktext` | 0 | 0 | 0 | 0 |
| `confirm-material-ui` | 0 | 0 | 0 | 0 |
| `confirm-mermaid` | 0 | 0 | 0 | 0 |
| `confirm-nest` | 0 | 0 | 0 | 0 |
| `confirm-ollama` | 0 | 0 | 0 | 0 |
| `confirm-omniroute` | 0 | 0 | 0 | 0 |
| `confirm-openclaw` | 0 | 0 | 0 | 0 |
| `confirm-openinterpreter` | 0 | 0 | 0 | 0 |
| `confirm-orca` | 0 | 0 | 0 | 0 |
| `confirm-paperclip` | 0 | 0 | 0 | 0 |
| `confirm-pi` | 0 | 0 | 0 | 0 |
| `confirm-ppt-master` | 0 | 0 | 0 | 0 |
| `confirm-prometheus` | 0 | 0 | 0 | 0 |
| `confirm-ragflow` | 0 | 0 | 0 | 0 |
| `confirm-rea` | 0 | 0 | 0 | 0 |
| `confirm-ruview` | 0 | 0 | 0 | 0 |
| `confirm-socket-io` | 0 | 0 | 0 | 0 |
| `confirm-scientific-agent-skills` | 0 | 0 | 0 | 0 |
| `confirm-storybook` | 0 | 0 | 0 | 0 |
| `confirm-strata` | 0 | 0 | 0 | 0 |
| `confirm-supabase` | 0 | 0 | 0 | 0 |
| `confirm-superset` | 0 | 0 | 0 | 0 |
| `confirm-svelte` | 0 | 0 | 0 | 0 |
| `confirm-sway` | 0 | 0 | 0 | 0 |
| `confirm-t3code` | 0 | 0 | 0 | 0 |
| `confirm-tech-interview-handbook` | 0 | 0 | 0 | 0 |
| `confirm-traefik` | 0 | 0 | 0 | 0 |
| `confirm-transformers` | 0 | 0 | 0 | 0 |
| `confirm-ui` | 0 | 0 | 0 | 0 |
| `confirm-ui-ux-pro-max-skill` | 0 | 0 | 0 | 0 |
| `confirm-union` | 0 | 0 | 0 | 0 |
| `confirm-understand-anything` | 0 | 0 | 0 | 0 |
| `confirm-unsloth` | 0 | 0 | 0 | 0 |
| `confirm-vllm` | 0 | 0 | 0 | 0 |
| `confirm-webpack` | 0 | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | no data | no data | no data | no data |
| `confirm-ai-engineering-from-scratch` | no data | no data | no data | no data |
| `confirm-ai-for-beginners` | no data | no data | no data | no data |
| `confirm-archify` | no data | no data | no data | no data |
| `confirm-anything-llm` | no data | no data | no data | no data |
| `confirm-axios` | no data | no data | no data | no data |
| `confirm-claude-mem` | no data | no data | no data | no data |
| `confirm-cli-anything` | no data | no data | no data | no data |
| `confirm-codex` | no data | no data | no data | no data |
| `confirm-deepseek-harness` | no data | no data | no data | no data |
| `confirm-coolify` | no data | no data | no data | no data |
| `confirm-daily-stock-analysis` | no data | no data | no data | no data |
| `confirm-flutter` | no data | no data | no data | no data |
| `confirm-deer-flow` | no data | no data | no data | no data |
| `confirm-docling` | no data | no data | no data | no data |
| `confirm-freecodecamp` | no data | no data | no data | no data |
| `confirm-freellmapi` | no data | no data | no data | no data |
| `confirm-front-end-checklist` | no data | no data | no data | no data |
| `confirm-hindsight` | no data | no data | no data | no data |
| `confirm-hoppscotch` | no data | no data | no data | no data |
| `confirm-impeccable` | no data | no data | no data | no data |
| `confirm-ladybird` | no data | no data | no data | no data |
| `confirm-langchain` | no data | no data | no data | no data |
| `confirm-langflow` | no data | no data | no data | no data |
| `confirm-last30days-skill` | no data | no data | no data | no data |
| `confirm-marktext` | no data | no data | no data | no data |
| `confirm-material-ui` | no data | no data | no data | no data |
| `confirm-mermaid` | no data | no data | no data | no data |
| `confirm-nest` | no data | no data | no data | no data |
| `confirm-ollama` | no data | no data | no data | no data |
| `confirm-omniroute` | no data | no data | no data | no data |
| `confirm-openclaw` | no data | no data | no data | no data |
| `confirm-openinterpreter` | no data | no data | no data | no data |
| `confirm-orca` | no data | no data | no data | no data |
| `confirm-paperclip` | no data | no data | no data | no data |
| `confirm-pi` | no data | no data | no data | no data |
| `confirm-ppt-master` | no data | no data | no data | no data |
| `confirm-prometheus` | no data | no data | no data | no data |
| `confirm-ragflow` | no data | no data | no data | no data |
| `confirm-rea` | no data | no data | no data | no data |
| `confirm-ruview` | no data | no data | no data | no data |
| `confirm-socket-io` | no data | no data | no data | no data |
| `confirm-scientific-agent-skills` | no data | no data | no data | no data |
| `confirm-storybook` | no data | no data | no data | no data |
| `confirm-strata` | no data | no data | no data | no data |
| `confirm-supabase` | no data | no data | no data | no data |
| `confirm-superset` | no data | no data | no data | no data |
| `confirm-svelte` | no data | no data | no data | no data |
| `confirm-sway` | no data | no data | no data | no data |
| `confirm-t3code` | no data | no data | no data | no data |
| `confirm-tech-interview-handbook` | no data | no data | no data | no data |
| `confirm-traefik` | no data | no data | no data | no data |
| `confirm-transformers` | no data | no data | no data | no data |
| `confirm-ui` | no data | no data | no data | no data |
| `confirm-ui-ux-pro-max-skill` | no data | no data | no data | no data |
| `confirm-union` | no data | no data | no data | no data |
| `confirm-understand-anything` | no data | no data | no data | no data |
| `confirm-unsloth` | no data | no data | no data | no data |
| `confirm-vllm` | no data | no data | no data | no data |
| `confirm-webpack` | no data | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 100 | 100 | 100 | 100 |
| `confirm-ai-engineering-from-scratch` | 100 | 100 | 100 | 100 |
| `confirm-ai-for-beginners` | 100 | 100 | 100 | 100 |
| `confirm-archify` | 100 | 100 | 100 | 100 |
| `confirm-anything-llm` | 100 | 100 | 100 | 100 |
| `confirm-axios` | 100 | 100 | 100 | 100 |
| `confirm-claude-mem` | 100 | 100 | 100 | 100 |
| `confirm-cli-anything` | 100 | 100 | 100 | 100 |
| `confirm-codex` | 100 | 100 | 100 | 100 |
| `confirm-deepseek-harness` | 100 | 100 | 100 | 100 |
| `confirm-coolify` | 100 | 100 | 100 | 100 |
| `confirm-daily-stock-analysis` | 100 | 100 | 100 | 100 |
| `confirm-flutter` | 100 | 100 | 100 | 100 |
| `confirm-deer-flow` | 100 | 100 | 100 | 100 |
| `confirm-docling` | 100 | 100 | 100 | 100 |
| `confirm-freecodecamp` | 100 | 100 | 100 | 100 |
| `confirm-freellmapi` | 100 | 100 | 100 | 100 |
| `confirm-front-end-checklist` | 100 | 100 | 100 | 100 |
| `confirm-hindsight` | 100 | 100 | 100 | 100 |
| `confirm-hoppscotch` | 100 | 100 | 100 | 100 |
| `confirm-impeccable` | 100 | 100 | 100 | 100 |
| `confirm-ladybird` | 100 | 100 | 100 | 100 |
| `confirm-langchain` | 100 | 100 | 100 | 100 |
| `confirm-langflow` | 100 | 100 | 100 | 100 |
| `confirm-last30days-skill` | 100 | 100 | 100 | 100 |
| `confirm-marktext` | 100 | 100 | 100 | 100 |
| `confirm-material-ui` | 100 | 100 | 100 | 100 |
| `confirm-mermaid` | 100 | 100 | 100 | 100 |
| `confirm-nest` | 100 | 100 | 100 | 100 |
| `confirm-ollama` | 100 | 100 | 100 | 100 |
| `confirm-omniroute` | 100 | 100 | 100 | 100 |
| `confirm-openclaw` | 100 | 100 | 100 | 100 |
| `confirm-openinterpreter` | 100 | 100 | 80 | 100 |
| `confirm-orca` | 100 | 100 | 100 | 100 |
| `confirm-paperclip` | 100 | 100 | 100 | 100 |
| `confirm-pi` | 100 | 100 | 100 | 100 |
| `confirm-ppt-master` | 100 | 100 | 100 | 100 |
| `confirm-prometheus` | 100 | 100 | 100 | 100 |
| `confirm-ragflow` | 100 | 100 | 100 | 100 |
| `confirm-rea` | 60 | 60 | 80 | 40 |
| `confirm-ruview` | 100 | 100 | 100 | 100 |
| `confirm-socket-io` | 100 | 100 | 100 | 100 |
| `confirm-scientific-agent-skills` | 100 | 100 | 100 | 100 |
| `confirm-storybook` | 100 | 100 | 100 | 100 |
| `confirm-strata` | 100 | 100 | 100 | 100 |
| `confirm-supabase` | 100 | 100 | 100 | 100 |
| `confirm-superset` | 100 | 100 | 100 | 100 |
| `confirm-svelte` | 100 | 100 | 100 | 100 |
| `confirm-sway` | 100 | 100 | 80 | 100 |
| `confirm-t3code` | 100 | 100 | 100 | 100 |
| `confirm-tech-interview-handbook` | 100 | 100 | 100 | 100 |
| `confirm-traefik` | 100 | 100 | 100 | 100 |
| `confirm-transformers` | 100 | 100 | 100 | 100 |
| `confirm-ui` | 100 | 100 | 100 | 100 |
| `confirm-ui-ux-pro-max-skill` | 100 | 100 | 100 | 100 |
| `confirm-union` | 100 | 100 | 100 | 100 |
| `confirm-understand-anything` | 100 | 100 | 100 | 100 |
| `confirm-unsloth` | 100 | 100 | 100 | 100 |
| `confirm-vllm` | 100 | 100 | 100 | 100 |
| `confirm-webpack` | 100 | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 0 | 0 | 0 | 0 |
| `confirm-ai-engineering-from-scratch` | 0.2 | 0 | 0.2 | 0.2 |
| `confirm-ai-for-beginners` | 0 | 0 | 0 | 0 |
| `confirm-archify` | 0.2 | 0.2 | 0.4 | 0.2 |
| `confirm-anything-llm` | 0.8 | 0.8 | 0.4 | 0.6 |
| `confirm-axios` | 0.6 | 0.6 | 0.6 | 0.6 |
| `confirm-claude-mem` | 0 | 0 | 0 | 0 |
| `confirm-cli-anything` | 0 | 0 | 0 | 0 |
| `confirm-codex` | 0.4 | 0.4 | 0.2 | 0 |
| `confirm-deepseek-harness` | 0.6 | 0.6 | 0.6 | 0.6 |
| `confirm-coolify` | 0.2 | 0.2 | 0 | 0.4 |
| `confirm-daily-stock-analysis` | 1 | 0.8 | 0.8 | 1 |
| `confirm-flutter` | 0.2 | 0.2 | 0.6 | 0.2 |
| `confirm-deer-flow` | 0 | 0 | 0 | 0 |
| `confirm-docling` | 0.2 | 0.2 | 0.2 | 0.2 |
| `confirm-freecodecamp` | 0.2 | 0.2 | 0.2 | 0.2 |
| `confirm-freellmapi` | 0.2 | 0.2 | 0.2 | 0.2 |
| `confirm-front-end-checklist` | 0 | 0 | 0 | 0 |
| `confirm-hindsight` | 0 | 0 | 0 | 0 |
| `confirm-hoppscotch` | 0 | 0.2 | 0.2 | 0 |
| `confirm-impeccable` | 0.6 | 0.8 | 0.8 | 1 |
| `confirm-ladybird` | 0.8 | 1 | 0.8 | 1 |
| `confirm-langchain` | 0 | 0 | 0 | 0 |
| `confirm-langflow` | 0 | 0 | 0 | 0 |
| `confirm-last30days-skill` | 0 | 0 | 0 | 0 |
| `confirm-marktext` | 0.2 | 0 | 0 | 0.2 |
| `confirm-material-ui` | 0.8 | 0.8 | 0.8 | 0.8 |
| `confirm-mermaid` | 0.4 | 0.4 | 0.4 | 0.6 |
| `confirm-nest` | 1 | 1 | 0.6 | 1 |
| `confirm-ollama` | 0.8 | 0.8 | 0.8 | 0.6 |
| `confirm-omniroute` | 0.8 | 0.8 | 0.8 | 0.6 |
| `confirm-openclaw` | 1 | 1 | 1 | 0.8 |
| `confirm-openinterpreter` | 1 | 1 | 1 | 1 |
| `confirm-orca` | 0 | 0 | 0 | 0 |
| `confirm-paperclip` | 0.8 | 0.6 | 0.8 | 0.8 |
| `confirm-pi` | 0 | 0 | 0 | 0 |
| `confirm-ppt-master` | 1 | 1 | 1 | 1 |
| `confirm-prometheus` | 0 | 0 | 0 | 0 |
| `confirm-ragflow` | 0.4 | 0 | 0 | 0.2 |
| `confirm-rea` | 0 | 0 | 0.2 | 0 |
| `confirm-ruview` | 0.8 | 0.4 | 0.4 | 0.4 |
| `confirm-socket-io` | 0 | 0 | 0 | 0 |
| `confirm-scientific-agent-skills` | 0.2 | 0 | 0 | 0.2 |
| `confirm-storybook` | 0.6 | 0.6 | 1 | 0.8 |
| `confirm-strata` | 0 | 0 | 0 | 0 |
| `confirm-supabase` | 1 | 0.8 | 0.8 | 1 |
| `confirm-superset` | 0.2 | 0.4 | 0 | 0.2 |
| `confirm-svelte` | 0 | 0 | 0 | 0.2 |
| `confirm-sway` | 0 | 0 | 0 | 0 |
| `confirm-t3code` | 0 | 0 | 0 | 0 |
| `confirm-tech-interview-handbook` | 0.2 | 0 | 0.2 | 0 |
| `confirm-traefik` | 1 | 1 | 1 | 1 |
| `confirm-transformers` | 0 | 0 | 0 | 0 |
| `confirm-ui` | 0 | 0 | 0 | 0 |
| `confirm-ui-ux-pro-max-skill` | 1 | 1 | 1 | 1 |
| `confirm-union` | 0 | 0 | 0.2 | 0.2 |
| `confirm-understand-anything` | 1 | 1 | 1 | 1 |
| `confirm-unsloth` | 1 | 1 | 1 | 1 |
| `confirm-vllm` | 0.8 | 0 | 0.8 | 0.4 |
| `confirm-webpack` | 0.6 | 0.4 | 0.4 | 0.4 |

## Every item: time to the first answer in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | no data | no data | no data | no data |
| `confirm-ai-engineering-from-scratch` | no data | no data | no data | no data |
| `confirm-ai-for-beginners` | 2,662 | 1,834 | 2,422 | 2,161 |
| `confirm-archify` | no data | no data | no data | no data |
| `confirm-anything-llm` | no data | no data | no data | no data |
| `confirm-axios` | 1,472 | 1,987 | 1,743 | 2,741 |
| `confirm-claude-mem` | no data | no data | no data | no data |
| `confirm-cli-anything` | no data | no data | no data | no data |
| `confirm-codex` | no data | no data | no data | no data |
| `confirm-deepseek-harness` | no data | no data | no data | no data |
| `confirm-coolify` | no data | no data | no data | no data |
| `confirm-daily-stock-analysis` | no data | no data | no data | no data |
| `confirm-flutter` | no data | no data | no data | no data |
| `confirm-deer-flow` | no data | no data | no data | no data |
| `confirm-docling` | 4,616 | 5,748 | 4,482 | 3,555 |
| `confirm-freecodecamp` | no data | no data | no data | no data |
| `confirm-freellmapi` | no data | no data | no data | no data |
| `confirm-front-end-checklist` | no data | no data | no data | no data |
| `confirm-hindsight` | no data | no data | no data | no data |
| `confirm-hoppscotch` | no data | no data | no data | no data |
| `confirm-impeccable` | 2,410 | 2,621 | 2,437 | 2,431 |
| `confirm-ladybird` | 4,870 | 4,533 | 5,082 | 4,126 |
| `confirm-langchain` | no data | no data | no data | no data |
| `confirm-langflow` | no data | no data | no data | no data |
| `confirm-last30days-skill` | no data | no data | no data | no data |
| `confirm-marktext` | no data | no data | no data | no data |
| `confirm-material-ui` | no data | no data | no data | no data |
| `confirm-mermaid` | no data | no data | no data | no data |
| `confirm-nest` | no data | no data | no data | no data |
| `confirm-ollama` | no data | no data | no data | no data |
| `confirm-omniroute` | no data | no data | no data | no data |
| `confirm-openclaw` | no data | no data | no data | no data |
| `confirm-openinterpreter` | no data | no data | no data | no data |
| `confirm-orca` | no data | no data | no data | no data |
| `confirm-paperclip` | no data | no data | no data | no data |
| `confirm-pi` | no data | no data | no data | no data |
| `confirm-ppt-master` | no data | no data | no data | no data |
| `confirm-prometheus` | no data | no data | no data | no data |
| `confirm-ragflow` | no data | no data | no data | no data |
| `confirm-rea` | no data | no data | no data | no data |
| `confirm-ruview` | no data | no data | no data | no data |
| `confirm-socket-io` | no data | no data | no data | no data |
| `confirm-scientific-agent-skills` | no data | no data | no data | no data |
| `confirm-storybook` | 2,118 | 1,465 | 949 | 1,011 |
| `confirm-strata` | 1,500 | 1,878 | 1,405 | 1,368 |
| `confirm-supabase` | no data | no data | no data | no data |
| `confirm-superset` | no data | no data | no data | no data |
| `confirm-svelte` | no data | no data | no data | no data |
| `confirm-sway` | no data | no data | no data | no data |
| `confirm-t3code` | no data | no data | no data | no data |
| `confirm-tech-interview-handbook` | 2,170 | 2,510 | 1,738 | 1,553 |
| `confirm-traefik` | no data | no data | no data | no data |
| `confirm-transformers` | 2,286 | 2,619 | 2,490 | 3,442 |
| `confirm-ui` | 3,467 | 3,563 | 3,071 | 2,642 |
| `confirm-ui-ux-pro-max-skill` | no data | no data | no data | no data |
| `confirm-union` | no data | no data | no data | no data |
| `confirm-understand-anything` | no data | no data | no data | no data |
| `confirm-unsloth` | 2,676 | 6,751 | 2,407 | 2,116 |
| `confirm-vllm` | no data | no data | no data | no data |
| `confirm-webpack` | no data | no data | no data | no data |

## Every item: time in tools in ms

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | no data | no data | no data | no data |
| `confirm-ai-engineering-from-scratch` | no data | no data | no data | no data |
| `confirm-ai-for-beginners` | no data | no data | no data | no data |
| `confirm-archify` | no data | no data | no data | no data |
| `confirm-anything-llm` | no data | no data | no data | no data |
| `confirm-axios` | no data | no data | no data | no data |
| `confirm-claude-mem` | no data | no data | no data | no data |
| `confirm-cli-anything` | no data | no data | no data | no data |
| `confirm-codex` | no data | no data | no data | no data |
| `confirm-deepseek-harness` | no data | no data | no data | no data |
| `confirm-coolify` | no data | no data | no data | no data |
| `confirm-daily-stock-analysis` | no data | no data | no data | no data |
| `confirm-flutter` | no data | no data | no data | no data |
| `confirm-deer-flow` | no data | no data | no data | no data |
| `confirm-docling` | 0 | 0 | 0 | 0 |
| `confirm-freecodecamp` | no data | no data | no data | no data |
| `confirm-freellmapi` | no data | no data | no data | no data |
| `confirm-front-end-checklist` | no data | no data | no data | no data |
| `confirm-hindsight` | no data | no data | no data | no data |
| `confirm-hoppscotch` | no data | no data | no data | no data |
| `confirm-impeccable` | no data | no data | no data | no data |
| `confirm-ladybird` | no data | no data | no data | no data |
| `confirm-langchain` | no data | no data | no data | no data |
| `confirm-langflow` | no data | no data | no data | no data |
| `confirm-last30days-skill` | no data | no data | no data | no data |
| `confirm-marktext` | no data | no data | no data | no data |
| `confirm-material-ui` | no data | no data | no data | no data |
| `confirm-mermaid` | no data | no data | no data | no data |
| `confirm-nest` | no data | no data | no data | no data |
| `confirm-ollama` | no data | no data | no data | no data |
| `confirm-omniroute` | no data | no data | no data | no data |
| `confirm-openclaw` | no data | no data | no data | no data |
| `confirm-openinterpreter` | no data | no data | no data | no data |
| `confirm-orca` | no data | no data | no data | no data |
| `confirm-paperclip` | no data | no data | no data | no data |
| `confirm-pi` | no data | no data | no data | no data |
| `confirm-ppt-master` | no data | no data | no data | no data |
| `confirm-prometheus` | no data | no data | no data | no data |
| `confirm-ragflow` | no data | no data | no data | no data |
| `confirm-rea` | no data | no data | no data | no data |
| `confirm-ruview` | no data | no data | no data | no data |
| `confirm-socket-io` | no data | no data | no data | no data |
| `confirm-scientific-agent-skills` | no data | no data | no data | no data |
| `confirm-storybook` | no data | no data | no data | no data |
| `confirm-strata` | no data | no data | no data | no data |
| `confirm-supabase` | no data | no data | no data | no data |
| `confirm-superset` | no data | no data | no data | no data |
| `confirm-svelte` | no data | no data | no data | no data |
| `confirm-sway` | no data | no data | no data | no data |
| `confirm-t3code` | no data | no data | no data | no data |
| `confirm-tech-interview-handbook` | no data | no data | no data | no data |
| `confirm-traefik` | no data | no data | no data | no data |
| `confirm-transformers` | no data | no data | no data | no data |
| `confirm-ui` | no data | no data | no data | no data |
| `confirm-ui-ux-pro-max-skill` | no data | no data | no data | no data |
| `confirm-union` | no data | no data | no data | no data |
| `confirm-understand-anything` | no data | no data | no data | no data |
| `confirm-unsloth` | no data | no data | no data | no data |
| `confirm-vllm` | no data | no data | no data | no data |
| `confirm-webpack` | no data | no data | no data | no data |

## Every item: steps

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 1 | 1.2 | 1 | 1.4 |
| `confirm-ai-engineering-from-scratch` | 1 | 1 | 1 | 1 |
| `confirm-ai-for-beginners` | 1 | 1 | 1 | 1 |
| `confirm-archify` | 1 | 1 | 1 | 1 |
| `confirm-anything-llm` | 1 | 1 | 1 | 1 |
| `confirm-axios` | 1 | 1 | 1 | 1 |
| `confirm-claude-mem` | 1 | 1 | 1 | 1 |
| `confirm-cli-anything` | 1 | 1 | 1 | 1 |
| `confirm-codex` | 1 | 1 | 1 | 1 |
| `confirm-deepseek-harness` | 1 | 1 | 1 | 1 |
| `confirm-coolify` | 1 | 1 | 1 | 1 |
| `confirm-daily-stock-analysis` | 1 | 1 | 1 | 1 |
| `confirm-flutter` | 1 | 1 | 1 | 1 |
| `confirm-deer-flow` | 1 | 1 | 1 | 1 |
| `confirm-docling` | 1 | 1 | 1 | 1 |
| `confirm-freecodecamp` | 1 | 1 | 1 | 1 |
| `confirm-freellmapi` | 1 | 1 | 1 | 1 |
| `confirm-front-end-checklist` | 1 | 1 | 1 | 1 |
| `confirm-hindsight` | 1 | 1 | 1 | 1.2 |
| `confirm-hoppscotch` | 1 | 1 | 1 | 1 |
| `confirm-impeccable` | 1 | 1 | 1 | 1 |
| `confirm-ladybird` | 1 | 1 | 1 | 1 |
| `confirm-langchain` | 1 | 1 | 1 | 1 |
| `confirm-langflow` | 1 | 1 | 1 | 1 |
| `confirm-last30days-skill` | 1 | 1 | 1 | 1 |
| `confirm-marktext` | 1 | 1 | 1 | 1 |
| `confirm-material-ui` | 1 | 1 | 1 | 1 |
| `confirm-mermaid` | 1 | 1 | 1 | 1 |
| `confirm-nest` | 1 | 1 | 1 | 1 |
| `confirm-ollama` | 1 | 1 | 1 | 1 |
| `confirm-omniroute` | 1 | 1 | 1 | 1 |
| `confirm-openclaw` | 1 | 1 | 1 | 1 |
| `confirm-openinterpreter` | 1 | 1 | 1.2 | 1 |
| `confirm-orca` | 1 | 1 | 1 | 1 |
| `confirm-paperclip` | 1 | 1 | 1 | 1 |
| `confirm-pi` | 1 | 1 | 1 | 1 |
| `confirm-ppt-master` | 1 | 1 | 1 | 1 |
| `confirm-prometheus` | 1.2 | 1 | 1 | 1 |
| `confirm-ragflow` | 1 | 1 | 1 | 1 |
| `confirm-rea` | 1 | 1 | 1 | 1 |
| `confirm-ruview` | 1 | 1 | 1 | 1 |
| `confirm-socket-io` | 1 | 1 | 1 | 1 |
| `confirm-scientific-agent-skills` | 1 | 1 | 1 | 1 |
| `confirm-storybook` | 1 | 1 | 1 | 1 |
| `confirm-strata` | 1 | 1 | 1 | 1 |
| `confirm-supabase` | 1 | 1 | 1 | 1 |
| `confirm-superset` | 1 | 1 | 1 | 1 |
| `confirm-svelte` | 1 | 1 | 1 | 1 |
| `confirm-sway` | 1 | 1 | 1 | 1 |
| `confirm-t3code` | 1 | 1 | 1 | 1 |
| `confirm-tech-interview-handbook` | 1 | 1 | 1 | 1 |
| `confirm-traefik` | 1 | 1 | 1 | 1 |
| `confirm-transformers` | 1 | 1 | 1 | 1 |
| `confirm-ui` | 1 | 1 | 1 | 1 |
| `confirm-ui-ux-pro-max-skill` | 1 | 1 | 1 | 1 |
| `confirm-union` | 1 | 1 | 1 | 1 |
| `confirm-understand-anything` | 1 | 1 | 1 | 1 |
| `confirm-unsloth` | 1 | 1 | 1 | 1 |
| `confirm-vllm` | 1 | 1 | 1 | 1 |
| `confirm-webpack` | 1 | 1 | 1 | 1.2 |

## Every item: tool calls

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 0 | 0.2 | 0 | 0.4 |
| `confirm-ai-engineering-from-scratch` | 0 | 0 | 0 | 0 |
| `confirm-ai-for-beginners` | 0 | 0 | 0 | 0 |
| `confirm-archify` | 0 | 0 | 0 | 0 |
| `confirm-anything-llm` | 0 | 0 | 0 | 0 |
| `confirm-axios` | 0 | 0 | 0 | 0 |
| `confirm-claude-mem` | 0 | 0 | 0 | 0 |
| `confirm-cli-anything` | 0 | 0 | 0 | 0 |
| `confirm-codex` | 0 | 0 | 0 | 0 |
| `confirm-deepseek-harness` | 0 | 0 | 0 | 0 |
| `confirm-coolify` | 0 | 0 | 0 | 0 |
| `confirm-daily-stock-analysis` | 0 | 0 | 0 | 0 |
| `confirm-flutter` | 0 | 0 | 0 | 0 |
| `confirm-deer-flow` | 0 | 0 | 0 | 0 |
| `confirm-docling` | 0 | 0 | 0 | 0 |
| `confirm-freecodecamp` | 0 | 0 | 0 | 0 |
| `confirm-freellmapi` | 0 | 0 | 0 | 0 |
| `confirm-front-end-checklist` | 0 | 0 | 0 | 0 |
| `confirm-hindsight` | 0 | 0 | 0 | 0.2 |
| `confirm-hoppscotch` | 0 | 0 | 0 | 0 |
| `confirm-impeccable` | 0 | 0 | 0 | 0 |
| `confirm-ladybird` | 0 | 0 | 0 | 0 |
| `confirm-langchain` | 0 | 0 | 0 | 0 |
| `confirm-langflow` | 0 | 0 | 0 | 0 |
| `confirm-last30days-skill` | 0 | 0 | 0 | 0 |
| `confirm-marktext` | 0 | 0 | 0 | 0 |
| `confirm-material-ui` | 0 | 0 | 0 | 0 |
| `confirm-mermaid` | 0 | 0 | 0 | 0 |
| `confirm-nest` | 0 | 0 | 0 | 0 |
| `confirm-ollama` | 0 | 0 | 0 | 0 |
| `confirm-omniroute` | 0 | 0 | 0 | 0 |
| `confirm-openclaw` | 0 | 0 | 0 | 0 |
| `confirm-openinterpreter` | 0 | 0 | 0.2 | 0 |
| `confirm-orca` | 0 | 0 | 0 | 0 |
| `confirm-paperclip` | 0 | 0 | 0 | 0 |
| `confirm-pi` | 0 | 0 | 0 | 0 |
| `confirm-ppt-master` | 0 | 0 | 0 | 0 |
| `confirm-prometheus` | 0.2 | 0 | 0 | 0 |
| `confirm-ragflow` | 0 | 0 | 0 | 0 |
| `confirm-rea` | 0 | 0 | 0 | 0 |
| `confirm-ruview` | 0 | 0 | 0 | 0 |
| `confirm-socket-io` | 0 | 0 | 0 | 0 |
| `confirm-scientific-agent-skills` | 0 | 0 | 0 | 0 |
| `confirm-storybook` | 0 | 0 | 0 | 0 |
| `confirm-strata` | 0 | 0 | 0 | 0 |
| `confirm-supabase` | 0 | 0 | 0 | 0 |
| `confirm-superset` | 0 | 0 | 0 | 0 |
| `confirm-svelte` | 0 | 0 | 0 | 0 |
| `confirm-sway` | 0 | 0 | 0 | 0 |
| `confirm-t3code` | 0 | 0 | 0 | 0 |
| `confirm-tech-interview-handbook` | 0 | 0 | 0 | 0 |
| `confirm-traefik` | 0 | 0 | 0 | 0 |
| `confirm-transformers` | 0 | 0 | 0 | 0 |
| `confirm-ui` | 0 | 0 | 0 | 0 |
| `confirm-ui-ux-pro-max-skill` | 0 | 0 | 0 | 0 |
| `confirm-union` | 0 | 0 | 0 | 0 |
| `confirm-understand-anything` | 0 | 0 | 0 | 0 |
| `confirm-unsloth` | 0 | 0 | 0 | 0 |
| `confirm-vllm` | 0 | 0 | 0 | 0 |
| `confirm-webpack` | 0 | 0 | 0 | 0.2 |

## Every item: commands that asked the internet

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 0 | 0 | 0 | 0 |
| `confirm-ai-engineering-from-scratch` | 0 | 0 | 0 | 0 |
| `confirm-ai-for-beginners` | 0 | 0 | 0 | 0 |
| `confirm-archify` | 0 | 0 | 0 | 0 |
| `confirm-anything-llm` | 0 | 0 | 0 | 0 |
| `confirm-axios` | 0 | 0 | 0 | 0 |
| `confirm-claude-mem` | 0 | 0 | 0 | 0 |
| `confirm-cli-anything` | 0 | 0 | 0 | 0 |
| `confirm-codex` | 0 | 0 | 0 | 0 |
| `confirm-deepseek-harness` | 0 | 0 | 0 | 0 |
| `confirm-coolify` | 0 | 0 | 0 | 0 |
| `confirm-daily-stock-analysis` | 0 | 0 | 0 | 0 |
| `confirm-flutter` | 0 | 0 | 0 | 0 |
| `confirm-deer-flow` | 0 | 0 | 0 | 0 |
| `confirm-docling` | 0 | 0 | 0 | 0 |
| `confirm-freecodecamp` | 0 | 0 | 0 | 0 |
| `confirm-freellmapi` | 0 | 0 | 0 | 0 |
| `confirm-front-end-checklist` | 0 | 0 | 0 | 0 |
| `confirm-hindsight` | 0 | 0 | 0 | 0 |
| `confirm-hoppscotch` | 0 | 0 | 0 | 0 |
| `confirm-impeccable` | 0 | 0 | 0 | 0 |
| `confirm-ladybird` | 0 | 0 | 0 | 0 |
| `confirm-langchain` | 0 | 0 | 0 | 0 |
| `confirm-langflow` | 0 | 0 | 0 | 0 |
| `confirm-last30days-skill` | 0 | 0 | 0 | 0 |
| `confirm-marktext` | 0 | 0 | 0 | 0 |
| `confirm-material-ui` | 0 | 0 | 0 | 0 |
| `confirm-mermaid` | 0 | 0 | 0 | 0 |
| `confirm-nest` | 0 | 0 | 0 | 0 |
| `confirm-ollama` | 0 | 0 | 0 | 0 |
| `confirm-omniroute` | 0 | 0 | 0 | 0 |
| `confirm-openclaw` | 0 | 0 | 0 | 0 |
| `confirm-openinterpreter` | 0 | 0 | 0 | 0 |
| `confirm-orca` | 0 | 0 | 0 | 0 |
| `confirm-paperclip` | 0 | 0 | 0 | 0 |
| `confirm-pi` | 0 | 0 | 0 | 0 |
| `confirm-ppt-master` | 0 | 0 | 0 | 0 |
| `confirm-prometheus` | 0.2 | 0 | 0 | 0 |
| `confirm-ragflow` | 0 | 0 | 0 | 0 |
| `confirm-rea` | 0 | 0 | 0 | 0 |
| `confirm-ruview` | 0 | 0 | 0 | 0 |
| `confirm-socket-io` | 0 | 0 | 0 | 0 |
| `confirm-scientific-agent-skills` | 0 | 0 | 0 | 0 |
| `confirm-storybook` | 0 | 0 | 0 | 0 |
| `confirm-strata` | 0 | 0 | 0 | 0 |
| `confirm-supabase` | 0 | 0 | 0 | 0 |
| `confirm-superset` | 0 | 0 | 0 | 0 |
| `confirm-svelte` | 0 | 0 | 0 | 0 |
| `confirm-sway` | 0 | 0 | 0 | 0 |
| `confirm-t3code` | 0 | 0 | 0 | 0 |
| `confirm-tech-interview-handbook` | 0 | 0 | 0 | 0 |
| `confirm-traefik` | 0 | 0 | 0 | 0 |
| `confirm-transformers` | 0 | 0 | 0 | 0 |
| `confirm-ui` | 0 | 0 | 0 | 0 |
| `confirm-ui-ux-pro-max-skill` | 0 | 0 | 0 | 0 |
| `confirm-union` | 0 | 0 | 0 | 0 |
| `confirm-understand-anything` | 0 | 0 | 0 | 0 |
| `confirm-unsloth` | 0 | 0 | 0 | 0 |
| `confirm-vllm` | 0 | 0 | 0 | 0 |
| `confirm-webpack` | 0 | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 19,679 | 19,058 | 19,173 | 19,444 |
| `confirm-ai-engineering-from-scratch` | 21,550 | 19,780 | 20,347 | 20,543 |
| `confirm-ai-for-beginners` | 25,366 | 22,512 | 22,614 | 25,303 |
| `confirm-archify` | 20,504 | 19,119 | 20,088 | 20,046 |
| `confirm-anything-llm` | 19,075 | 18,380 | 18,546 | 18,553 |
| `confirm-axios` | 20,072 | 19,548 | 19,643 | 19,726 |
| `confirm-claude-mem` | 18,553 | 18,305 | 18,316 | 18,418 |
| `confirm-cli-anything` | 19,314 | 18,391 | 18,655 | 18,546 |
| `confirm-codex` | 25,732 | 22,213 | 22,838 | 22,919 |
| `confirm-deepseek-harness` | 18,529 | 17,890 | 18,188 | 18,158 |
| `confirm-coolify` | 18,424 | 18,178 | 18,174 | 18,178 |
| `confirm-daily-stock-analysis` | 19,539 | 18,496 | 19,278 | 19,207 |
| `confirm-flutter` | 46,575 | 31,551 | 37,882 | 37,209 |
| `confirm-deer-flow` | 19,643 | 18,578 | 18,733 | 18,737 |
| `confirm-docling` | 22,630 | 20,301 | 21,206 | 21,242 |
| `confirm-freecodecamp` | 25,482 | 20,501 | 21,454 | 22,232 |
| `confirm-freellmapi` | 19,423 | 18,466 | 18,535 | 19,376 |
| `confirm-front-end-checklist` | 19,164 | 18,472 | 18,810 | 18,786 |
| `confirm-hindsight` | 19,558 | 18,509 | 19,235 | 19,287 |
| `confirm-hoppscotch` | 18,373 | 18,054 | 18,064 | 18,090 |
| `confirm-impeccable` | 41,562 | 29,604 | 34,656 | 34,529 |
| `confirm-ladybird` | 24,520 | 23,395 | 22,503 | 22,450 |
| `confirm-langchain` | 18,133 | 17,776 | 17,804 | 17,832 |
| `confirm-langflow` | 35,882 | 35,872 | 37,265 | 35,882 |
| `confirm-last30days-skill` | 18,655 | 18,162 | 18,163 | 18,391 |
| `confirm-marktext` | 19,857 | 19,194 | 19,618 | 19,532 |
| `confirm-material-ui` | 18,687 | 17,855 | 18,340 | 18,326 |
| `confirm-mermaid` | 21,941 | 19,848 | 21,333 | 20,329 |
| `confirm-nest` | 18,609 | 18,049 | 18,022 | 18,249 |
| `confirm-ollama` | 20,433 | 20,000 | 20,558 | 20,010 |
| `confirm-omniroute` | 22,594 | 21,067 | 21,179 | 21,253 |
| `confirm-openclaw` | 19,845 | 18,896 | 18,930 | 19,639 |
| `confirm-openinterpreter` | 20,308 | 19,437 | 20,455 | 20,171 |
| `confirm-orca` | 31,259 | 25,951 | 27,623 | 27,712 |
| `confirm-paperclip` | 18,899 | 18,452 | 18,550 | 18,563 |
| `confirm-pi` | 18,198 | 17,798 | 17,983 | 17,958 |
| `confirm-ppt-master` | 38,327 | 33,633 | 34,515 | 34,889 |
| `confirm-prometheus` | 19,045 | 18,534 | 18,018 | 18,534 |
| `confirm-ragflow` | 20,111 | 18,635 | 19,413 | 19,144 |
| `confirm-rea` | 24,333 | 22,904 | 23,407 | 23,556 |
| `confirm-ruview` | 18,838 | 17,919 | 18,190 | 18,233 |
| `confirm-socket-io` | 18,476 | 18,079 | 18,122 | 18,118 |
| `confirm-scientific-agent-skills` | 18,895 | 18,480 | 18,625 | 18,597 |
| `confirm-storybook` | 19,674 | 18,997 | 19,200 | 19,258 |
| `confirm-strata` | 23,905 | 21,194 | 21,058 | 22,038 |
| `confirm-supabase` | 26,920 | 20,623 | 20,873 | 23,914 |
| `confirm-superset` | 19,082 | 18,470 | 18,461 | 18,470 |
| `confirm-svelte` | 18,801 | 18,178 | 18,240 | 18,240 |
| `confirm-sway` | 18,526 | 17,601 | 18,003 | 18,018 |
| `confirm-t3code` | 20,887 | 19,549 | 20,419 | 20,399 |
| `confirm-tech-interview-handbook` | 19,661 | 18,570 | 19,126 | 19,163 |
| `confirm-traefik` | 19,542 | 18,632 | 18,890 | 18,910 |
| `confirm-transformers` | 18,722 | 17,747 | 17,781 | 18,223 |
| `confirm-ui` | 19,534 | 19,030 | 19,042 | 19,280 |
| `confirm-ui-ux-pro-max-skill` | 38,535 | 30,209 | 31,902 | 32,831 |
| `confirm-union` | 19,574 | 19,057 | 19,100 | 19,058 |
| `confirm-understand-anything` | 20,336 | 19,553 | 19,856 | 19,758 |
| `confirm-unsloth` | 25,851 | 21,628 | 24,767 | 24,521 |
| `confirm-vllm` | 27,373 | 24,343 | 25,097 | 25,343 |
| `confirm-webpack` | 18,823 | 18,204 | 18,219 | 18,304 |

## Every item: cached input tokens

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 0 | 3,812 | 0 | 7,839 |
| `confirm-ai-engineering-from-scratch` | 0 | 0 | 0 | 0 |
| `confirm-ai-for-beginners` | 0 | 0 | 0 | 0 |
| `confirm-archify` | 0 | 0 | 0 | 0 |
| `confirm-anything-llm` | 0 | 0 | 0 | 0 |
| `confirm-axios` | 0 | 0 | 0 | 0 |
| `confirm-claude-mem` | 0 | 0 | 0 | 0 |
| `confirm-cli-anything` | 0 | 0 | 0 | 0 |
| `confirm-codex` | 0 | 0 | 0 | 0 |
| `confirm-deepseek-harness` | 0 | 0 | 0 | 0 |
| `confirm-coolify` | 0 | 0 | 0 | 0 |
| `confirm-daily-stock-analysis` | 0 | 0 | 0 | 0 |
| `confirm-flutter` | 0 | 0 | 0 | 0 |
| `confirm-deer-flow` | 0 | 0 | 0 | 0 |
| `confirm-docling` | 0 | 0 | 0 | 0 |
| `confirm-freecodecamp` | 0 | 0 | 0 | 0 |
| `confirm-freellmapi` | 0 | 0 | 0 | 0 |
| `confirm-front-end-checklist` | 0 | 0 | 0 | 0 |
| `confirm-hindsight` | 0 | 0 | 0 | 3,835 |
| `confirm-hoppscotch` | 0 | 0 | 0 | 0 |
| `confirm-impeccable` | 0 | 0 | 0 | 0 |
| `confirm-ladybird` | 0 | 0 | 0 | 0 |
| `confirm-langchain` | 0 | 0 | 0 | 0 |
| `confirm-langflow` | 0 | 0 | 0 | 0 |
| `confirm-last30days-skill` | 0 | 0 | 0 | 0 |
| `confirm-marktext` | 0 | 0 | 0 | 0 |
| `confirm-material-ui` | 0 | 0 | 0 | 0 |
| `confirm-mermaid` | 0 | 0 | 0 | 0 |
| `confirm-nest` | 0 | 0 | 0 | 0 |
| `confirm-ollama` | 0 | 0 | 0 | 0 |
| `confirm-omniroute` | 0 | 0 | 0 | 0 |
| `confirm-openclaw` | 0 | 0 | 0 | 0 |
| `confirm-openinterpreter` | 0 | 0 | 4,088 | 0 |
| `confirm-orca` | 0 | 0 | 0 | 0 |
| `confirm-paperclip` | 0 | 0 | 0 | 0 |
| `confirm-pi` | 0 | 0 | 0 | 0 |
| `confirm-ppt-master` | 0 | 0 | 0 | 0 |
| `confirm-prometheus` | 3,780 | 0 | 0 | 0 |
| `confirm-ragflow` | 0 | 0 | 0 | 0 |
| `confirm-rea` | 0 | 0 | 0 | 0 |
| `confirm-ruview` | 0 | 0 | 0 | 0 |
| `confirm-socket-io` | 0 | 0 | 0 | 0 |
| `confirm-scientific-agent-skills` | 0 | 0 | 0 | 0 |
| `confirm-storybook` | 0 | 0 | 0 | 0 |
| `confirm-strata` | 0 | 0 | 0 | 0 |
| `confirm-supabase` | 0 | 0 | 0 | 0 |
| `confirm-superset` | 0 | 0 | 0 | 0 |
| `confirm-svelte` | 0 | 0 | 0 | 0 |
| `confirm-sway` | 0 | 0 | 0 | 0 |
| `confirm-t3code` | 0 | 0 | 0 | 0 |
| `confirm-tech-interview-handbook` | 0 | 0 | 0 | 0 |
| `confirm-traefik` | 0 | 0 | 0 | 0 |
| `confirm-transformers` | 0 | 0 | 0 | 0 |
| `confirm-ui` | 0 | 0 | 0 | 0 |
| `confirm-ui-ux-pro-max-skill` | 0 | 0 | 0 | 0 |
| `confirm-union` | 0 | 0 | 0 | 0 |
| `confirm-understand-anything` | 0 | 0 | 0 | 0 |
| `confirm-unsloth` | 0 | 0 | 0 | 0 |
| `confirm-vllm` | 0 | 0 | 0 | 0 |
| `confirm-webpack` | 0 | 0 | 0 | 3,636 |

## Every item: output tokens

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 278.2 | 342 | 228.4 | 358.6 |
| `confirm-ai-engineering-from-scratch` | 142.6 | 152.8 | 230.2 | 167.6 |
| `confirm-ai-for-beginners` | 266.2 | 232.4 | 258.4 | 236.4 |
| `confirm-archify` | 94.6 | 133.6 | 129 | 98.8 |
| `confirm-anything-llm` | 491.2 | 463 | 482.6 | 557 |
| `confirm-axios` | 166 | 168.4 | 139 | 181 |
| `confirm-claude-mem` | 418 | 306 | 385.4 | 365 |
| `confirm-cli-anything` | 226.6 | 270.4 | 214.4 | 263.4 |
| `confirm-codex` | 183.4 | 238 | 163.8 | 152.6 |
| `confirm-deepseek-harness` | 248.6 | 296.8 | 222.6 | 233.8 |
| `confirm-coolify` | 677 | 615 | 587.4 | 642 |
| `confirm-daily-stock-analysis` | 369.4 | 461.2 | 385.8 | 351.4 |
| `confirm-flutter` | 114.8 | 126 | 114.4 | 130.2 |
| `confirm-deer-flow` | 117 | 140.2 | 78.8 | 108.2 |
| `confirm-docling` | 287.8 | 327 | 296.8 | 244.4 |
| `confirm-freecodecamp` | 147 | 253.4 | 171 | 127 |
| `confirm-freellmapi` | 260.8 | 300.4 | 268.2 | 223.6 |
| `confirm-front-end-checklist` | 218.4 | 354.2 | 174.6 | 159.8 |
| `confirm-hindsight` | 174.4 | 191 | 200 | 254.2 |
| `confirm-hoppscotch` | 97.2 | 114.6 | 81.8 | 107.4 |
| `confirm-impeccable` | 297.8 | 383.8 | 304.2 | 307.4 |
| `confirm-ladybird` | 920.6 | 953.2 | 913 | 923.8 |
| `confirm-langchain` | 165.8 | 252.4 | 155.8 | 187.2 |
| `confirm-langflow` | 255.8 | 144.4 | 298.2 | 240.8 |
| `confirm-last30days-skill` | 154.6 | 175.6 | 160.2 | 185.6 |
| `confirm-marktext` | 341.4 | 405.4 | 406.8 | 324 |
| `confirm-material-ui` | 171 | 385.6 | 184.6 | 166 |
| `confirm-mermaid` | 267.8 | 762.8 | 242.8 | 299.8 |
| `confirm-nest` | 171 | 158.8 | 221.4 | 189.2 |
| `confirm-ollama` | 243.6 | 257.2 | 398.2 | 146.6 |
| `confirm-omniroute` | 244.2 | 350.4 | 288.8 | 267 |
| `confirm-openclaw` | 241.8 | 228.2 | 218.4 | 214.2 |
| `confirm-openinterpreter` | 328.4 | 307.2 | 405 | 342.6 |
| `confirm-orca` | 166 | 220.6 | 149.8 | 211.4 |
| `confirm-paperclip` | 351.8 | 353.8 | 412.2 | 387.6 |
| `confirm-pi` | 199.2 | 317 | 340.4 | 213.8 |
| `confirm-ppt-master` | 333.4 | 233.2 | 361.6 | 274.2 |
| `confirm-prometheus` | 380 | 132.8 | 374.4 | 135 |
| `confirm-ragflow` | 107 | 168.2 | 79 | 118 |
| `confirm-rea` | 126.8 | 142.6 | 86.8 | 148.6 |
| `confirm-ruview` | 540 | 527 | 506.2 | 578.6 |
| `confirm-socket-io` | 68.8 | 239.4 | 85.6 | 81 |
| `confirm-scientific-agent-skills` | 368.6 | 414.6 | 371.8 | 479.6 |
| `confirm-storybook` | 156 | 191 | 181.8 | 170 |
| `confirm-strata` | 189 | 311.6 | 257 | 203.2 |
| `confirm-supabase` | 269.2 | 314.4 | 323.4 | 293.8 |
| `confirm-superset` | 58.2 | 77 | 90 | 89.6 |
| `confirm-svelte` | 95.4 | 83 | 70.4 | 105 |
| `confirm-sway` | 119.4 | 270 | 231.4 | 127 |
| `confirm-t3code` | 219.75 | 228.25 | 257 | 229 |
| `confirm-tech-interview-handbook` | 80.4 | 93.6 | 92.2 | 56 |
| `confirm-traefik` | 494.6 | 465.2 | 837.8 | 471.8 |
| `confirm-transformers` | 392.6 | 500 | 470 | 442.4 |
| `confirm-ui` | 411.8 | 521.8 | 461.8 | 410 |
| `confirm-ui-ux-pro-max-skill` | 283.2 | 283 | 257.2 | 290.2 |
| `confirm-union` | 223.8 | 261.4 | 322.4 | 327 |
| `confirm-understand-anything` | 570.8 | 663.4 | 587.8 | 636.8 |
| `confirm-unsloth` | 624.6 | 1,316 | 557.4 | 590.2 |
| `confirm-vllm` | 316.4 | 365.8 | 333.4 | 310.4 |
| `confirm-webpack` | 416.6 | 421 | 359.2 | 434.4 |

## Every item: thinking tokens

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 100.8 | 189 | 133.4 | 161 |
| `confirm-ai-engineering-from-scratch` | 80.4 | 101.4 | 157.8 | 107.6 |
| `confirm-ai-for-beginners` | 114 | 108.4 | 114 | 111.8 |
| `confirm-archify` | 28.8 | 71 | 64 | 39.4 |
| `confirm-anything-llm` | 198.2 | 204.6 | 253 | 284.4 |
| `confirm-axios` | 47 | 68.6 | 26.4 | 73.6 |
| `confirm-claude-mem` | 121.2 | 49.8 | 95.4 | 60 |
| `confirm-cli-anything` | 85.2 | 109.4 | 68.2 | 94.6 |
| `confirm-codex` | 54.2 | 104.6 | 53.6 | 50.8 |
| `confirm-deepseek-harness` | 129.4 | 209.8 | 103 | 138.8 |
| `confirm-coolify` | 442.6 | 434.4 | 385.4 | 414.4 |
| `confirm-daily-stock-analysis` | 139.4 | 348 | 199.4 | 173 |
| `confirm-flutter` | 45 | 62.6 | 34.6 | 55 |
| `confirm-deer-flow` | 74.8 | 90.2 | 40.2 | 53 |
| `confirm-docling` | 183.4 | 218.4 | 192.8 | 157.8 |
| `confirm-freecodecamp` | 90.8 | 187.6 | 109.6 | 72.4 |
| `confirm-freellmapi` | 118.2 | 169 | 118.8 | 85.2 |
| `confirm-front-end-checklist` | 145.8 | 160 | 113.6 | 90.8 |
| `confirm-hindsight` | 68.2 | 105 | 85.6 | 93.2 |
| `confirm-hoppscotch` | 50.4 | 61 | 18.2 | 51.8 |
| `confirm-impeccable` | 167.2 | 274.6 | 197 | 172.2 |
| `confirm-ladybird` | 522.6 | 524.6 | 528.2 | 522.6 |
| `confirm-langchain` | 41.2 | 63.2 | 31.8 | 16.8 |
| `confirm-langflow` | 132.6 | 57.2 | 130.8 | 121.2 |
| `confirm-last30days-skill` | 41.6 | 78.4 | 59.2 | 74.2 |
| `confirm-marktext` | 107 | 190 | 176.2 | 113.8 |
| `confirm-material-ui` | 50.2 | 278.6 | 36 | 34.8 |
| `confirm-mermaid` | 100.4 | 599.4 | 105.4 | 145.2 |
| `confirm-nest` | 32.6 | 74.2 | 118.4 | 64.2 |
| `confirm-ollama` | 155.2 | 146.8 | 294.6 | 86.4 |
| `confirm-omniroute` | 136 | 184.2 | 149.4 | 129.4 |
| `confirm-openclaw` | 103.2 | 97 | 101.2 | 91.4 |
| `confirm-openinterpreter` | 122.2 | 117.4 | 134.2 | 125 |
| `confirm-orca` | 61.8 | 105.8 | 34.2 | 88.2 |
| `confirm-paperclip` | 79.8 | 96.6 | 121.8 | 97.4 |
| `confirm-pi` | 9.4 | 178 | 183.2 | 38.4 |
| `confirm-ppt-master` | 145.8 | 111.6 | 189.4 | 126 |
| `confirm-prometheus` | 204 | 0 | 227 | 12.6 |
| `confirm-ragflow` | 27.4 | 123.4 | 24.2 | 47.2 |
| `confirm-rea` | 58 | 67.6 | 40.2 | 69.6 |
| `confirm-ruview` | 266.2 | 218.4 | 212.8 | 272 |
| `confirm-socket-io` | 12 | 107 | 34.2 | 31.2 |
| `confirm-scientific-agent-skills` | 140.8 | 171.4 | 185.2 | 171.2 |
| `confirm-storybook` | 32.8 | 102.2 | 67.2 | 57.4 |
| `confirm-strata` | 104.4 | 202.8 | 161 | 113.2 |
| `confirm-supabase` | 79 | 151.6 | 141.8 | 103.2 |
| `confirm-superset` | 0 | 26.8 | 38.8 | 26 |
| `confirm-svelte` | 28.6 | 43.4 | 28.8 | 33.8 |
| `confirm-sway` | 42.4 | 202 | 131.6 | 57.6 |
| `confirm-t3code` | 114.25 | 147 | 125.25 | 116.5 |
| `confirm-tech-interview-handbook` | 29 | 57.4 | 38 | 22.6 |
| `confirm-traefik` | 186.4 | 213.6 | 412 | 180.8 |
| `confirm-transformers` | 140.4 | 271.4 | 242.2 | 203.8 |
| `confirm-ui` | 168.4 | 310.2 | 234.8 | 167.4 |
| `confirm-ui-ux-pro-max-skill` | 121.6 | 157.2 | 140.8 | 133.2 |
| `confirm-union` | 77 | 144.8 | 124.2 | 103 |
| `confirm-understand-anything` | 199.2 | 321.6 | 226.2 | 240.6 |
| `confirm-unsloth` | 332.6 | 1,077 | 302.4 | 323.6 |
| `confirm-vllm` | 138.2 | 217.8 | 171.8 | 145.8 |
| `confirm-webpack` | 220.6 | 212.6 | 185.4 | 205.4 |

## Every item: right answer

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ai-engineering-from-scratch` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ai-for-beginners` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-archify` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-anything-llm` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-axios` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-claude-mem` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-cli-anything` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-codex` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-deepseek-harness` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-coolify` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-daily-stock-analysis` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-flutter` | 5 of 5 | 4 of 5 | 5 of 5 | 5 of 5 |
| `confirm-deer-flow` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-docling` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-freecodecamp` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-freellmapi` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-front-end-checklist` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-hindsight` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-hoppscotch` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-impeccable` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ladybird` | 4 of 5 | 5 of 5 | 4 of 5 | 4 of 5 |
| `confirm-langchain` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-langflow` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-last30days-skill` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-marktext` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-material-ui` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-mermaid` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-nest` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ollama` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-omniroute` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-openclaw` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-openinterpreter` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-orca` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-paperclip` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-pi` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ppt-master` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-prometheus` | 4 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ragflow` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-rea` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ruview` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-socket-io` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-scientific-agent-skills` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-storybook` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-strata` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-supabase` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-superset` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-svelte` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-sway` | 5 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `confirm-t3code` | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 |
| `confirm-tech-interview-handbook` | 5 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `confirm-traefik` | 5 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `confirm-transformers` | 5 of 5 | 5 of 5 | 4 of 5 | 4 of 5 |
| `confirm-ui` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ui-ux-pro-max-skill` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-union` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-understand-anything` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-unsloth` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-vllm` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-webpack` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: answer names the fact

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ai-engineering-from-scratch` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ai-for-beginners` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-archify` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-anything-llm` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-axios` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-claude-mem` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-cli-anything` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-codex` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-deepseek-harness` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-coolify` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-daily-stock-analysis` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-flutter` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-deer-flow` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-docling` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-freecodecamp` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-freellmapi` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-front-end-checklist` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-hindsight` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-hoppscotch` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-impeccable` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ladybird` | 4 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `confirm-langchain` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-langflow` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-last30days-skill` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-marktext` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-material-ui` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-mermaid` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-nest` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ollama` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-omniroute` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-openclaw` | 5 of 5 | 5 of 5 | 4 of 5 | 4 of 5 |
| `confirm-openinterpreter` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-orca` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-paperclip` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-pi` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ppt-master` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-prometheus` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ragflow` | 5 of 5 | 5 of 5 | 3 of 5 | 5 of 5 |
| `confirm-rea` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ruview` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-socket-io` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-scientific-agent-skills` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-storybook` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-strata` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-supabase` | 5 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `confirm-superset` | 4 of 5 | 4 of 5 | 5 of 5 | 5 of 5 |
| `confirm-svelte` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-sway` | 5 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `confirm-t3code` | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 |
| `confirm-tech-interview-handbook` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-traefik` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-transformers` | 5 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `confirm-ui` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ui-ux-pro-max-skill` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-union` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-understand-anything` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-unsloth` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-vllm` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-webpack` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: nothing false beside the answer

| Item | json | flavors | toon | compact-json |
|---|---|---|---|---|
| `confirm-ai-agent-book` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ai-engineering-from-scratch` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ai-for-beginners` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-archify` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-anything-llm` | 5 of 5 | 4 of 5 | 5 of 5 | 5 of 5 |
| `confirm-axios` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-claude-mem` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-cli-anything` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-codex` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-deepseek-harness` | 5 of 5 | 4 of 5 | 5 of 5 | 5 of 5 |
| `confirm-coolify` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-daily-stock-analysis` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-flutter` | 5 of 5 | 4 of 5 | 5 of 5 | 5 of 5 |
| `confirm-deer-flow` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-docling` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-freecodecamp` | 5 of 5 | 4 of 5 | 5 of 5 | 5 of 5 |
| `confirm-freellmapi` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-front-end-checklist` | 5 of 5 | 4 of 5 | 5 of 5 | 5 of 5 |
| `confirm-hindsight` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-hoppscotch` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-impeccable` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ladybird` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-langchain` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-langflow` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-last30days-skill` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-marktext` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-material-ui` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-mermaid` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-nest` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ollama` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-omniroute` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-openclaw` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-openinterpreter` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-orca` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-paperclip` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-pi` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ppt-master` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-prometheus` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ragflow` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-rea` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ruview` | 5 of 5 | 5 of 5 | 4 of 5 | 5 of 5 |
| `confirm-socket-io` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-scientific-agent-skills` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-storybook` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-strata` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-supabase` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-superset` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-svelte` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-sway` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-t3code` | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 |
| `confirm-tech-interview-handbook` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-traefik` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-transformers` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ui` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-ui-ux-pro-max-skill` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-union` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-understand-anything` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-unsloth` | 5 of 5 | 4 of 5 | 5 of 5 | 5 of 5 |
| `confirm-vllm` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `confirm-webpack` | 4 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
