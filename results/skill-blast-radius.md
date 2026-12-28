# Finding what a change breaks somewhere else, with the skill blast-radius

**The idea.** Give the agent a change to a library and a list of the programs that use it, and ask which of them break: with the request alone, with one plain sentence after the request, and with the skill blast-radius, which the person starts by its name.

**Question.** Does the skill blast-radius say of more places rightly whether a change breaks them than the request alone, or than one plain sentence, and does the agent prove it with scripts that tell the change from its repair?

**This test claims no saving.** The case asks how many verdicts are right. That is a share of the places, and more of it is no saving.

## How this test is built

|  |  |
|---|---|
| **Test** | Skills for agents |
| **Jobs** | 12 jobs with a change to a library in Go or JavaScript, each in five wordings |
| **Why each item counts on its own** | each item is another change to another library |
| **Runs** | 5 per job and side, 180 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A script counts only when its place is broken, the verdict says so, and the script fails on the change and passes on the repair. A job is right when every verdict is right and every broken place has such a script. |
| **Who judges** | a program without a model: it compares every verdict with the truth, which was found by running each place on both versions; then it runs every script of the agent twice, with its own place broken and with everything repaired |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twelve jobs, each with one change to a small open source library and a list of 6 to 10 places that use it. Six libraries are in Go and six in JavaScript. One agent, one model and one effort. AI models wrote the changes, the lists and the truth for this test. The list describes each place in one to four sentences, and its program is not there, so the agent writes what it runs. The list names every place, so this says nothing about users of the code that nobody knows of. The author of the skill made it to be used together with others, and only its own file was installed. Version tested: the file of commit 200f83121db3. Every job was right in all 180 sessions, so the jobs were too easy to tell the sides apart. That is no proof that the skill is useless. On a busy computer 3 of the 180 verdicts changed between two judgings, so all 30 sessions of the two jobs were judged again on quiet processors, and those verdicts count. The computer was busy at times: all times of 45 of 60 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 5 of 60 rounds, because the processors were at work right before. Everything else of these rounds counts. |

## Scoreboard

| Side | Quality | right verdicts in percent | right verdicts in percent, typical change | scripts that tell the change from the repair, in percent | scripts that tell the change from the repair, in percent, typical change | cost in dollars | cost in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | requests | requests, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | broken places that were found, in percent | broken places that were found, in percent, typical change | safe places that were cleared, in percent | safe places that were cleared, in percent, typical change | total time in ms | total time in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | time in tools in ms | time in tools in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | time to the first answer in ms | time to the first answer in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-skill (the reference) | right answer: 60 of 60 (100.0%, interval 94.0% to 100.0%) | 100 | the reference | 100 | the reference | 3.6686 | the reference | 631,207 | the reference | 82 | the reference | 548,580 | the reference | 2,415,566 | the reference | 123,304 | the reference | 53,873 | the reference | 100 | the reference | 100 | the reference | 2,327,641 | the reference | 71,284 | the reference | 559,402 | the reference | 1,691,480 | the reference | 9,692 | the reference | 1,872,150 | the reference | 82 | the reference | 82.4 | the reference | 1.4 | the reference | 55.6 | the reference | 78.29 | the reference | 86.04 | the reference | 0 | the reference |
| plain-sentence | right answer: 60 of 60 (100.0%, interval 94.0% to 100.0%) | 100 | 0.0% (0.0% to 0.0%) | 100 | 0.0% (0.0% to 0.0%) | 4.0179 | +9.6% (+5.0% to +17.9%) | 740,490 | +16.8% (+6.1% to +32.0%) | 89.2 | +9.2% (+0.7% to +19.9%) | 574,996 | +5.0% (+0.7% to +10.2%) | 2,782,660 | +17.6% (+3.6% to +37.1%) | 143,999 | +16.6% (+10.0% to +25.7%) | 60,160 | +12.3% (+3.7% to +21.6%) | 100 | 0.0% (0.0% to 0.0%) | 100 | 0.0% (0.0% to 0.0%) | 2,613,408 | +18.8% (-10.4% to +90.5%) | 77,288 | +9.7% (-1.5% to +35.3%) | 663,364 | +18.0% (+6.9% to +33.6%) | 1,863,848 | +37.8% (-25.7% to +158.7%) | 10,497 | +2.9% (-16.6% to +25.1%) | 1,776,900 | -1.2% (-33.8% to +30.8%) | 89.2 | +9.2% (+0.7% to +19.9%) | 90.8 | +10.9% (+1.6% to +28.8%) | 3.2 | none in most jobs | 63 | +15.6% (-1.4% to +28.6%) | 80.23 | +2.5% (-0.1% to +5.5%) | 87 | +1.2% (-0.7% to +3.0%) | 0 | none in most jobs |
| blast-radius | right answer: 60 of 60 (100.0%, interval 94.0% to 100.0%) | 100 | 0.0% (0.0% to 0.0%) | 100 | 0.0% (0.0% to 0.0%) | 4.027 | +10.7% (+5.4% to +15.3%) | 785,310 | +25.6% (+12.9% to +64.4%) | 84.2 | +4.1% (-10.7% to +11.9%) | 589,425 | +8.0% (+4.1% to +13.8%) | 2,681,986 | +17.0% (-12.3% to +31.3%) | 140,146 | +15.5% (+9.9% to +23.4%) | 61,895 | +16.5% (+10.4% to +25.3%) | 100 | 0.0% (0.0% to 0.0%) | 100 | 0.0% (0.0% to 0.0%) | 2,643,024 | +40.3% (+11.8% to +131.9%) | 82,606 | +16.1% (-6.5% to +56.8%) | 702,902 | +26.9% (+14.7% to +64.3%) | 1,869,993 | +111.0% (+16.9% to +421.3%) | 8,553 | -11.3% (-28.8% to +3.8%) | 843,886 | +2.3% (-59.4% to +83.3%) | 84.2 | +4.1% (-10.7% to +11.9%) | 84 | +3.6% (-14.4% to +12.6%) | 0.6 | none in most jobs | 60 | +11.9% (-3.1% to +25.8%) | 79.64 | +1.9% (-1.2% to +4.4%) | 86.85 | +1.0% (-0.8% to +2.8%) | 0 | none in most jobs |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, no-skill. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### blast-radius vs no-skill

**Main question**, named before the recording.

**Thesis.** With the skill, more verdicts about the places are right than with the request alone.

**Verdict: no change.**

**Use of the tool.** 60 of 60 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- right answer: 60 of 60 (100.0%, interval 94.0% to 100.0%), against 60 of 60 (100.0%, interval 94.0% to 100.0%); difference 0.0 points, 95% interval -6.0 to +6.0: held on these jobs; no project has fewer right answers than before

**Evidence for the thesis**

- quality, right answer: held on these jobs
- right verdicts in percent: typically 0.0%; 95% interval: 0.0% to 0.0%

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 12 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 12 of 12 items changed by less than that; the median change is 0.0%
- scripts that tell the change from the repair, in percent: 0.0% (0.0% to 0.0%), no change
- cost in dollars: +10.7% (+5.4% to +15.3%), not proven
- time waiting for the model in ms: +25.6% (+12.9% to +64.4%), slower
- requests: +4.1% (-10.7% to +11.9%), not proven
- fresh input tokens: +8.0% (+4.1% to +13.8%), more fresh input tokens
- cached input tokens: +17.0% (-12.3% to +31.3%), not proven
- output tokens: +15.5% (+9.9% to +23.4%), more output tokens
- thinking tokens: +16.5% (+10.4% to +25.3%), more thinking tokens

**Attempts to overturn the answer on right verdicts in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees

**What would change the answer on right verdicts in percent:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on right verdicts in percent:** a real change of +1.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### plain-sentence vs no-skill

**Second question.**

**Thesis.** With one plain sentence, more verdicts about the places are right than with the request alone.

**Verdict: no change.**

**Quality first**

- right answer: 60 of 60 (100.0%, interval 94.0% to 100.0%), against 60 of 60 (100.0%, interval 94.0% to 100.0%); difference 0.0 points, 95% interval -6.0 to +6.0: held on these jobs; no project has fewer right answers than before

**Evidence for the thesis**

- quality, right answer: held on these jobs
- right verdicts in percent: typically 0.0%; 95% interval: 0.0% to 0.0%

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 12 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 12 of 12 items changed by less than that; the median change is 0.0%
- scripts that tell the change from the repair, in percent: 0.0% (0.0% to 0.0%), no change
- cost in dollars: +9.6% (+5.0% to +17.9%), more expensive
- time waiting for the model in ms: +16.8% (+6.1% to +32.0%), not proven
- requests: +9.2% (+0.7% to +19.9%), not proven
- fresh input tokens: +5.0% (+0.7% to +10.2%), not proven
- cached input tokens: +17.6% (+3.6% to +37.1%), not proven
- output tokens: +16.6% (+10.0% to +25.7%), more output tokens
- thinking tokens: +12.3% (+3.7% to +21.6%), not proven

**Attempts to overturn the answer on right verdicts in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on right verdicts in percent:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on right verdicts in percent:** a real change of +1.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### blast-radius vs plain-sentence

**Second question.**

**Thesis.** With the skill, more verdicts about the places are right than with one plain sentence.

**Verdict: no change.**

**Use of the tool.** 60 of 60 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- right answer: 60 of 60 (100.0%, interval 94.0% to 100.0%), against 60 of 60 (100.0%, interval 94.0% to 100.0%); difference 0.0 points, 95% interval -6.0 to +6.0: held on these jobs; no project has fewer right answers than before

**Evidence for the thesis**

- quality, right answer: held on these jobs
- right verdicts in percent: typically 0.0%; 95% interval: 0.0% to 0.0%

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 12 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 12 of 12 items changed by less than that; the median change is 0.0%
- scripts that tell the change from the repair, in percent: 0.0% (0.0% to 0.0%), no change
- cost in dollars: +1.1% (-5.1% to +7.1%), not proven
- time waiting for the model in ms: +7.7% (-10.3% to +28.6%), not proven
- requests: -4.6% (-13.2% to +2.3%), not proven
- fresh input tokens: +2.8% (-1.6% to +7.0%), not proven
- cached input tokens: -0.6% (-13.2% to +12.4%), not proven
- output tokens: -1.0% (-8.9% to +7.7%), not proven
- thinking tokens: +3.7% (-4.2% to +12.7%), not proven

**Attempts to overturn the answer on right verdicts in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on right verdicts in percent:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on right verdicts in percent:** a real change of +1.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| blast-radius vs no-skill | right answer | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 0.0 points, 95% interval -6.0 to +6.0 | 0 / 0 / 12 | 1.0000 | **held on these jobs** |
| plain-sentence vs no-skill | right answer | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 0.0 points, 95% interval -6.0 to +6.0 | 0 / 0 / 12 | 1.0000 | **held on these jobs** |
| blast-radius vs plain-sentence | right answer | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 0.0 points, 95% interval -6.0 to +6.0 | 0 / 0 / 12 | 1.0000 | **held on these jobs** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| blast-radius vs no-skill | right verdicts in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| blast-radius vs no-skill | scripts that tell the change from the repair, in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| blast-radius vs no-skill | cost in dollars | 3.6686 | 4.027 | +9.8% | +10.3% | +10.7% | +5.4% to +15.3% | 1 / 10 / 1 | 0.0117 | 0 | not proven |
| blast-radius vs no-skill | time waiting for the model in ms | 631,207 | 785,310 | +24.4% | +20.8% | +25.6% | +12.9% to +64.4% | 0 / 9 / 1 | 0.0039 | 2 | slower |
| blast-radius vs no-skill | requests | 82 | 84.2 | +2.7% | +10.4% | +4.1% | -10.7% to +11.9% | 4 / 8 / 0 | 0.3877 | 0 | not proven |
| blast-radius vs no-skill | fresh input tokens | 548,580 | 589,425 | +7.4% | +7.5% | +8.0% | +4.1% to +13.8% | 0 / 10 / 2 | 0.0020 | 0 | more fresh input tokens |
| blast-radius vs no-skill | cached input tokens | 2,415,566 | 2,681,986 | +11.0% | +28.7% | +17.0% | -12.3% to +31.3% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| blast-radius vs no-skill | output tokens | 123,304 | 140,146 | +13.7% | +15.4% | +15.5% | +9.9% to +23.4% | 0 / 12 / 0 | 0.0005 | 0 | more output tokens |
| blast-radius vs no-skill | thinking tokens | 53,873 | 61,895 | +14.9% | +16.0% | +16.5% | +10.4% to +25.3% | 0 / 11 / 1 | 0.0010 | 0 | more thinking tokens |
| blast-radius vs no-skill | broken places that were found, in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| blast-radius vs no-skill | safe places that were cleared, in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| blast-radius vs no-skill | total time in ms | 2,327,641 | 2,643,024 | +13.5% | +30.3% | +40.3% | +11.8% to +131.9% | 2 / 7 / 1 | 0.1797 | 2 | not asked |
| blast-radius vs no-skill | time waiting for the first token in ms | 71,284 | 82,606 | +15.9% | +15.6% | +16.1% | -6.5% to +56.8% | 3 / 7 / 0 | 0.3438 | 2 | not asked |
| blast-radius vs no-skill | time of the model at work in ms | 559,402 | 702,902 | +25.7% | +22.5% | +26.9% | +14.7% to +64.3% | 0 / 10 / 0 | 0.0020 | 2 | not asked |
| blast-radius vs no-skill | time in tools in ms | 1,691,480 | 1,869,993 | +10.6% | +115.5% | +111.0% | +16.9% to +421.3% | 3 / 6 / 1 | 0.5078 | 2 | not asked |
| blast-radius vs no-skill | rest of the time in ms | 9,692 | 8,553 | -11.8% | +1.0% | -11.3% | -28.8% to +3.8% | 4 / 5 / 1 | 1.0000 | 2 | not asked |
| blast-radius vs no-skill | time to the first answer in ms | 1,872,150 | 843,886 | -54.9% | +27.5% | +2.3% | -59.4% to +83.3% | 3 / 7 / 0 | 0.3438 | 2 | not asked |
| blast-radius vs no-skill | steps | 82 | 84.2 | +2.7% | +10.4% | +4.1% | -10.7% to +11.9% | 4 / 8 / 0 | 0.3877 | 0 | not asked |
| blast-radius vs no-skill | tool calls | 82.4 | 84 | +1.9% | +6.7% | +3.6% | -14.4% to +12.6% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| blast-radius vs no-skill | commands that asked the internet | 1.4 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 12 jobs have any) |
| blast-radius vs no-skill | reasoning calls | 55.6 | 60 | +7.9% | +16.1% | +11.9% | -3.1% to +25.8% | 3 / 8 / 1 | 0.2266 | 0 | not asked |
| blast-radius vs no-skill | tokens from the cache in percent | 78.29 | 79.64 | +1.7% | +2.8% | +1.9% | -1.2% to +4.4% | 7 / 2 / 3 | 0.1797 | 0 | not asked |
| blast-radius vs no-skill | tokens from the cache after the first request in percent | 86.04 | 86.85 | +0.9% | +0.7% | +1.0% | -0.8% to +2.8% | 5 / 3 / 4 | 0.7266 | 0 | not asked |
| blast-radius vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| plain-sentence vs no-skill | right verdicts in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| plain-sentence vs no-skill | scripts that tell the change from the repair, in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| plain-sentence vs no-skill | cost in dollars | 3.6686 | 4.0179 | +9.5% | +5.9% | +9.6% | +5.0% to +17.9% | 0 / 10 / 2 | 0.0020 | 0 | more expensive |
| plain-sentence vs no-skill | time waiting for the model in ms | 631,207 | 740,490 | +17.3% | +18.8% | +16.8% | +6.1% to +32.0% | 2 / 7 / 1 | 0.1797 | 2 | not proven |
| plain-sentence vs no-skill | requests | 82 | 89.2 | +8.8% | +7.2% | +9.2% | +0.7% to +19.9% | 2 / 9 / 1 | 0.0654 | 0 | not proven |
| plain-sentence vs no-skill | fresh input tokens | 548,580 | 574,996 | +4.8% | +3.3% | +5.0% | +0.7% to +10.2% | 2 / 9 / 1 | 0.0654 | 0 | not proven |
| plain-sentence vs no-skill | cached input tokens | 2,415,566 | 2,782,660 | +15.2% | +17.7% | +17.6% | +3.6% to +37.1% | 3 / 8 / 1 | 0.2266 | 0 | not proven |
| plain-sentence vs no-skill | output tokens | 123,304 | 143,999 | +16.8% | +15.1% | +16.6% | +10.0% to +25.7% | 0 / 11 / 1 | 0.0010 | 0 | more output tokens |
| plain-sentence vs no-skill | thinking tokens | 53,873 | 60,160 | +11.7% | +10.6% | +12.3% | +3.7% to +21.6% | 2 / 9 / 1 | 0.0654 | 0 | not proven |
| plain-sentence vs no-skill | broken places that were found, in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | safe places that were cleared, in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | total time in ms | 2,327,641 | 2,613,408 | +12.3% | +16.6% | +18.8% | -10.4% to +90.5% | 2 / 8 / 0 | 0.1094 | 2 | not asked |
| plain-sentence vs no-skill | time waiting for the first token in ms | 71,284 | 77,288 | +8.4% | +3.4% | +9.7% | -1.5% to +35.3% | 4 / 6 / 0 | 0.7539 | 2 | not asked |
| plain-sentence vs no-skill | time of the model at work in ms | 559,402 | 663,364 | +18.6% | +20.4% | +18.0% | +6.9% to +33.6% | 2 / 8 / 0 | 0.1094 | 2 | not asked |
| plain-sentence vs no-skill | time in tools in ms | 1,691,480 | 1,863,848 | +10.2% | +33.2% | +37.8% | -25.7% to +158.7% | 2 / 8 / 0 | 0.1094 | 2 | not asked |
| plain-sentence vs no-skill | rest of the time in ms | 9,692 | 10,497 | +8.3% | +8.3% | +2.9% | -16.6% to +25.1% | 4 / 6 / 0 | 0.7539 | 2 | not asked |
| plain-sentence vs no-skill | time to the first answer in ms | 1,872,150 | 1,776,900 | -5.1% | +14.1% | -1.2% | -33.8% to +30.8% | 4 / 6 / 0 | 0.7539 | 2 | not asked |
| plain-sentence vs no-skill | steps | 82 | 89.2 | +8.8% | +7.2% | +9.2% | +0.7% to +19.9% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| plain-sentence vs no-skill | tool calls | 82.4 | 90.8 | +10.2% | +6.6% | +10.9% | +1.6% to +28.8% | 2 / 10 / 0 | 0.0386 | 0 | not asked |
| plain-sentence vs no-skill | commands that asked the internet | 1.4 | 3.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 12 jobs have any) |
| plain-sentence vs no-skill | reasoning calls | 55.6 | 63 | +13.3% | +17.8% | +15.6% | -1.4% to +28.6% | 2 / 10 / 0 | 0.0386 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache in percent | 78.29 | 80.23 | +2.5% | +2.3% | +2.5% | -0.1% to +5.5% | 7 / 3 / 2 | 0.3438 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache after the first request in percent | 86.04 | 87 | +1.1% | +1.2% | +1.2% | -0.7% to +3.0% | 7 / 3 / 2 | 0.3438 | 0 | not asked |
| plain-sentence vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| blast-radius vs plain-sentence | right verdicts in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| blast-radius vs plain-sentence | scripts that tell the change from the repair, in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| blast-radius vs plain-sentence | cost in dollars | 4.0179 | 4.027 | +0.2% | +0.9% | +1.1% | -5.1% to +7.1% | 6 / 6 / 0 | 1.0000 | 0 | not proven |
| blast-radius vs plain-sentence | time waiting for the model in ms | 740,490 | 785,310 | +6.1% | +9.3% | +7.7% | -10.3% to +28.6% | 2 / 7 / 1 | 0.1797 | 2 | not proven |
| blast-radius vs plain-sentence | requests | 89.2 | 84.2 | -5.6% | -2.3% | -4.6% | -13.2% to +2.3% | 6 / 4 / 2 | 0.7539 | 0 | not proven |
| blast-radius vs plain-sentence | fresh input tokens | 574,996 | 589,425 | +2.5% | +3.3% | +2.8% | -1.6% to +7.0% | 3 / 9 / 0 | 0.1460 | 0 | not proven |
| blast-radius vs plain-sentence | cached input tokens | 2,782,660 | 2,681,986 | -3.6% | +2.0% | -0.6% | -13.2% to +12.4% | 6 / 6 / 0 | 1.0000 | 0 | not proven |
| blast-radius vs plain-sentence | output tokens | 143,999 | 140,146 | -2.7% | -1.8% | -1.0% | -8.9% to +7.7% | 6 / 6 / 0 | 1.0000 | 0 | not proven |
| blast-radius vs plain-sentence | thinking tokens | 60,160 | 61,895 | +2.9% | +1.6% | +3.7% | -4.2% to +12.7% | 5 / 7 / 0 | 0.7744 | 0 | not proven |
| blast-radius vs plain-sentence | broken places that were found, in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| blast-radius vs plain-sentence | safe places that were cleared, in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| blast-radius vs plain-sentence | total time in ms | 2,613,408 | 2,643,024 | +1.1% | +14.5% | +15.5% | -24.4% to +74.2% | 3 / 7 / 0 | 0.3438 | 2 | not asked |
| blast-radius vs plain-sentence | time waiting for the first token in ms | 77,288 | 82,606 | +6.9% | +12.4% | +6.4% | -21.4% to +37.6% | 3 / 7 / 0 | 0.3438 | 2 | not asked |
| blast-radius vs plain-sentence | time of the model at work in ms | 663,364 | 702,902 | +6.0% | +8.2% | +7.6% | -9.3% to +27.3% | 2 / 7 / 1 | 0.1797 | 2 | not asked |
| blast-radius vs plain-sentence | time in tools in ms | 1,863,848 | 1,869,993 | +0.3% | +81.0% | +49.9% | -35.7% to +252.2% | 4 / 6 / 0 | 0.7539 | 2 | not asked |
| blast-radius vs plain-sentence | rest of the time in ms | 10,497 | 8,553 | -18.5% | -16.5% | -13.8% | -30.0% to +8.3% | 6 / 4 / 0 | 0.7539 | 2 | not asked |
| blast-radius vs plain-sentence | time to the first answer in ms | 1,776,900 | 843,886 | -52.5% | +24.2% | +6.6% | -50.9% to +59.5% | 4 / 6 / 0 | 0.7539 | 2 | not asked |
| blast-radius vs plain-sentence | steps | 89.2 | 84.2 | -5.6% | -2.3% | -4.6% | -13.2% to +2.3% | 6 / 4 / 2 | 0.7539 | 0 | not asked |
| blast-radius vs plain-sentence | tool calls | 90.8 | 84 | -7.5% | -4.4% | -6.6% | -16.0% to +1.7% | 7 / 2 / 3 | 0.1797 | 0 | not asked |
| blast-radius vs plain-sentence | commands that asked the internet | 3.2 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 12 jobs have any) |
| blast-radius vs plain-sentence | reasoning calls | 63 | 60 | -4.8% | -1.5% | -3.2% | -13.2% to +5.5% | 6 / 5 / 1 | 1.0000 | 0 | not asked |
| blast-radius vs plain-sentence | tokens from the cache in percent | 80.23 | 79.64 | -0.7% | -0.6% | -0.7% | -2.9% to +1.3% | 4 / 4 / 4 | 1.0000 | 0 | not asked |
| blast-radius vs plain-sentence | tokens from the cache after the first request in percent | 87 | 86.85 | -0.2% | -0.2% | -0.2% | -1.4% to +0.9% | 4 / 3 / 5 | 1.0000 | 0 | not asked |
| blast-radius vs plain-sentence | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: blast-radius vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| Go | right verdicts in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | scripts that tell the change from the repair, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | cost in dollars | 6 | 6 | 2.0776 | 2.1981 | +5.8% | +6.3% | -0.2% to +14.2% | not proven | not measured |
| Go | time waiting for the model in ms | 4 | 4 | 316,166 | 338,250 | +7.0% | +9.2% | too few items | too few to tell | not measured |
| Go | requests | 6 | 6 | 48.2 | 46.8 | -2.9% | -2.5% | -27.0% to +13.5% | not proven | not measured |
| Go | fresh input tokens | 6 | 6 | 296,266 | 308,635 | +4.2% | +4.5% | +0.2% to +15.6% | not proven | not measured |
| Go | cached input tokens | 6 | 6 | 1,595,488 | 1,609,462 | +0.9% | +3.7% | -34.8% to +33.6% | not proven | not measured |
| Go | output tokens | 6 | 6 | 73,315 | 80,278 | +9.5% | +9.7% | +1.9% to +16.6% | more output tokens | not measured |
| Go | thinking tokens | 6 | 6 | 30,478 | 34,110 | +11.9% | +12.2% | +2.8% to +27.2% | not proven | not measured |
| Go | broken places that were found, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | safe places that were cleared, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 4 | 4 | 1,986,915 | 1,980,698 | -0.3% | +14.4% | too few items | not asked | not measured |
| Go | time waiting for the first token in ms | 4 | 4 | 37,182 | 31,325 | -15.8% | -13.1% | too few items | not asked | not measured |
| Go | time of the model at work in ms | 4 | 4 | 278,666 | 306,717 | +10.1% | +12.2% | too few items | not asked | not measured |
| Go | time in tools in ms | 4 | 4 | 1,668,069 | 1,640,049 | -1.7% | +26.2% | too few items | not asked | not measured |
| Go | rest of the time in ms | 4 | 4 | 2,998 | 2,607 | -13.0% | -15.1% | too few items | not asked | not measured |
| Go | time to the first answer in ms | 4 | 4 | 1,636,123 | 360,760 | -78.0% | -54.3% | too few items | not asked | not measured |
| Go | steps | 6 | 6 | 48.2 | 46.8 | -2.9% | -2.5% | -27.0% to +13.5% | not asked | not measured |
| Go | tool calls | 6 | 6 | 49 | 47.2 | -3.7% | -1.7% | -35.3% to +20.5% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | reasoning calls | 6 | 6 | 35.8 | 36 | +0.6% | +0.1% | -25.5% to +15.5% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 82.8 | 82.16 | -0.8% | -0.8% | -6.4% to +2.4% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 88.59 | 88.26 | -0.4% | -0.4% | -4.1% to +1.6% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| JavaScript | right verdicts in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | scripts that tell the change from the repair, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | cost in dollars | 6 | 6 | 1.591 | 1.8289 | +15.0% | +15.4% | +9.4% to +21.1% | more expensive | not measured |
| JavaScript | time waiting for the model in ms | 6 | 6 | 315,041 | 447,060 | +41.9% | +38.1% | +18.6% to +169.1% | slower | not measured |
| JavaScript | requests | 6 | 6 | 33.8 | 37.4 | +10.7% | +11.2% | -3.0% to +17.3% | not proven | not measured |
| JavaScript | fresh input tokens | 6 | 6 | 252,314 | 280,790 | +11.3% | +11.5% | +6.2% to +22.6% | more fresh input tokens | not measured |
| JavaScript | cached input tokens | 6 | 6 | 820,077 | 1,072,524 | +30.8% | +32.2% | +21.3% to +43.0% | more cached input tokens | not measured |
| JavaScript | output tokens | 6 | 6 | 49,989 | 59,868 | +19.8% | +21.7% | +12.1% to +38.1% | more output tokens | not measured |
| JavaScript | thinking tokens | 6 | 6 | 23,395 | 27,785 | +18.8% | +20.9% | +11.6% to +45.2% | more thinking tokens | not measured |
| JavaScript | broken places that were found, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | safe places that were cleared, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | total time in ms | 6 | 6 | 340,726 | 662,326 | +94.4% | +61.3% | +22.7% to no upper limit | not asked | not measured |
| JavaScript | time waiting for the first token in ms | 6 | 6 | 34,102 | 51,280 | +50.4% | +41.1% | +14.7% to +1121.8% | not asked | not measured |
| JavaScript | time of the model at work in ms | 6 | 6 | 280,736 | 396,185 | +41.1% | +37.8% | +18.5% to +152.7% | not asked | not measured |
| JavaScript | time in tools in ms | 6 | 6 | 23,411 | 229,944 | +882.2% | +214.8% | -18.2% to +1821.0% | not asked | not measured |
| JavaScript | rest of the time in ms | 6 | 6 | 6,694 | 5,946 | -11.2% | -8.7% | -66.6% to +13.8% | not asked | not measured |
| JavaScript | time to the first answer in ms | 6 | 6 | 236,027 | 483,126 | +104.7% | +73.1% | +14.9% to +543.2% | not asked | not measured |
| JavaScript | steps | 6 | 6 | 33.8 | 37.4 | +10.7% | +11.2% | -3.0% to +17.3% | not asked | not measured |
| JavaScript | tool calls | 6 | 6 | 33.4 | 36.8 | +10.2% | +9.2% | +4.5% to +26.9% | not asked | not measured |
| JavaScript | commands that asked the internet | 6 | 6 | 1.4 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| JavaScript | reasoning calls | 6 | 6 | 19.8 | 24 | +21.2% | +25.1% | -17.8% to +42.5% | not asked | not measured |
| JavaScript | tokens from the cache in percent | 6 | 6 | 73.79 | 77.11 | +4.5% | +4.6% | +0.6% to +6.9% | not asked | not measured |
| JavaScript | tokens from the cache after the first request in percent | 6 | 6 | 83.48 | 85.44 | +2.3% | +2.4% | -0.5% to +5.4% | not asked | not measured |
| JavaScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## By group: plain-sentence vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| Go | right verdicts in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | scripts that tell the change from the repair, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | cost in dollars | 6 | 6 | 2.0776 | 2.2709 | +9.3% | +9.4% | +1.2% to +30.9% | not proven | not measured |
| Go | time waiting for the model in ms | 4 | 4 | 316,166 | 388,146 | +22.8% | +23.8% | too few items | too few to tell | not measured |
| Go | requests | 6 | 6 | 48.2 | 52 | +7.9% | +9.1% | -3.0% to +43.0% | not proven | not measured |
| Go | fresh input tokens | 6 | 6 | 296,266 | 307,562 | +3.8% | +3.8% | -5.3% to +15.6% | not proven | not measured |
| Go | cached input tokens | 6 | 6 | 1,595,488 | 1,771,309 | +11.0% | +14.9% | -5.2% to +114.5% | not proven | not measured |
| Go | output tokens | 6 | 6 | 73,315 | 86,370 | +17.8% | +17.9% | +9.8% to +40.6% | more output tokens | not measured |
| Go | thinking tokens | 6 | 6 | 30,478 | 34,063 | +11.8% | +12.5% | +0.7% to +28.0% | not proven | not measured |
| Go | broken places that were found, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | safe places that were cleared, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 4 | 4 | 1,986,915 | 2,229,255 | +12.2% | +27.0% | too few items | not asked | not measured |
| Go | time waiting for the first token in ms | 4 | 4 | 37,182 | 39,244 | +5.5% | +6.9% | too few items | not asked | not measured |
| Go | time of the model at work in ms | 4 | 4 | 278,666 | 348,664 | +25.1% | +26.1% | too few items | not asked | not measured |
| Go | time in tools in ms | 4 | 4 | 1,668,069 | 1,838,231 | +10.2% | +30.8% | too few items | not asked | not measured |
| Go | rest of the time in ms | 4 | 4 | 2,998 | 3,116 | +3.9% | -5.2% | too few items | not asked | not measured |
| Go | time to the first answer in ms | 4 | 4 | 1,636,123 | 1,520,547 | -7.1% | -16.0% | too few items | not asked | not measured |
| Go | steps | 6 | 6 | 48.2 | 52 | +7.9% | +9.1% | -3.0% to +43.0% | not asked | not measured |
| Go | tool calls | 6 | 6 | 49 | 54.8 | +11.8% | +14.7% | -2.4% to +80.3% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0.4 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| Go | reasoning calls | 6 | 6 | 35.8 | 39.2 | +9.5% | +10.6% | -1.7% to +32.1% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 82.8 | 83.99 | +1.4% | +1.5% | -1.7% to +8.0% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 88.59 | 89.15 | +0.6% | +0.6% | -1.5% to +3.3% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| JavaScript | right verdicts in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | scripts that tell the change from the repair, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | cost in dollars | 6 | 6 | 1.591 | 1.747 | +9.8% | +9.7% | +3.4% to +57.1% | more expensive | not measured |
| JavaScript | time waiting for the model in ms | 6 | 6 | 315,041 | 352,344 | +11.8% | +12.4% | -48.2% to +20.8% | not proven | not measured |
| JavaScript | requests | 6 | 6 | 33.8 | 37.2 | +10.1% | +9.2% | -5.6% to +23.4% | not proven | not measured |
| JavaScript | fresh input tokens | 6 | 6 | 252,314 | 267,434 | +6.0% | +6.2% | +0.7% to +15.7% | not proven | not measured |
| JavaScript | cached input tokens | 6 | 6 | 820,077 | 1,011,351 | +23.3% | +20.5% | -1.5% to +44.5% | not proven | not measured |
| JavaScript | output tokens | 6 | 6 | 49,989 | 57,630 | +15.3% | +15.4% | +1.1% to +33.0% | not proven | not measured |
| JavaScript | thinking tokens | 6 | 6 | 23,395 | 26,097 | +11.6% | +12.1% | -4.4% to +30.8% | not proven | not measured |
| JavaScript | broken places that were found, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | safe places that were cleared, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | total time in ms | 6 | 6 | 340,726 | 384,153 | +12.7% | +13.7% | -29.4% to +23.7% | not asked | not measured |
| JavaScript | time waiting for the first token in ms | 6 | 6 | 34,102 | 38,044 | +11.6% | +11.5% | -2.7% to +58.2% | not asked | not measured |
| JavaScript | time of the model at work in ms | 6 | 6 | 280,736 | 314,700 | +12.1% | +12.9% | -33.4% to +21.7% | not asked | not measured |
| JavaScript | time in tools in ms | 6 | 6 | 23,411 | 25,617 | +9.4% | +42.7% | -68.0% to +148.5% | not asked | not measured |
| JavaScript | rest of the time in ms | 6 | 6 | 6,694 | 7,381 | +10.3% | +8.8% | -17.1% to +30.8% | not asked | not measured |
| JavaScript | time to the first answer in ms | 6 | 6 | 236,027 | 256,354 | +8.6% | +10.1% | -34.4% to +53.3% | not asked | not measured |
| JavaScript | steps | 6 | 6 | 33.8 | 37.2 | +10.1% | +9.2% | -5.6% to +23.4% | not asked | not measured |
| JavaScript | tool calls | 6 | 6 | 33.4 | 36 | +7.8% | +7.3% | -5.0% to +21.8% | not asked | not measured |
| JavaScript | commands that asked the internet | 6 | 6 | 1.4 | 2.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| JavaScript | reasoning calls | 6 | 6 | 19.8 | 23.8 | +20.2% | +20.8% | -57.1% to +42.9% | not asked | not measured |
| JavaScript | tokens from the cache in percent | 6 | 6 | 73.79 | 76.48 | +3.6% | +3.6% | -3.8% to +7.4% | not asked | not measured |
| JavaScript | tokens from the cache after the first request in percent | 6 | 6 | 83.48 | 84.85 | +1.6% | +1.7% | -6.6% to +4.5% | not asked | not measured |
| JavaScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## By group: blast-radius vs plain-sentence

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| Go | right verdicts in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | scripts that tell the change from the repair, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | cost in dollars | 6 | 6 | 2.2709 | 2.1981 | -3.2% | -2.9% | -9.3% to +4.3% | not proven | not measured |
| Go | time waiting for the model in ms | 4 | 4 | 388,146 | 338,250 | -12.9% | -11.8% | too few items | too few to tell | not measured |
| Go | requests | 6 | 6 | 52 | 46.8 | -10.0% | -10.7% | -29.2% to -3.1% | not proven | not measured |
| Go | fresh input tokens | 6 | 6 | 307,562 | 308,635 | +0.3% | +0.7% | -6.1% to +6.5% | not proven | not measured |
| Go | cached input tokens | 6 | 6 | 1,771,309 | 1,609,462 | -9.1% | -9.9% | -24.6% to +7.6% | not proven | not measured |
| Go | output tokens | 6 | 6 | 86,370 | 80,278 | -7.1% | -7.0% | -15.2% to +0.2% | not proven | not measured |
| Go | thinking tokens | 6 | 6 | 34,063 | 34,110 | +0.1% | -0.2% | -5.5% to +7.8% | not proven | not measured |
| Go | broken places that were found, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | safe places that were cleared, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 4 | 4 | 2,229,255 | 1,980,698 | -11.1% | -15.8% | too few items | not asked | not measured |
| Go | time waiting for the first token in ms | 4 | 4 | 39,244 | 31,325 | -20.2% | -18.5% | too few items | not asked | not measured |
| Go | time of the model at work in ms | 4 | 4 | 348,664 | 306,717 | -12.0% | -11.2% | too few items | not asked | not measured |
| Go | time in tools in ms | 4 | 4 | 1,838,231 | 1,640,049 | -10.8% | -18.1% | too few items | not asked | not measured |
| Go | rest of the time in ms | 4 | 4 | 3,116 | 2,607 | -16.3% | -10.5% | too few items | not asked | not measured |
| Go | time to the first answer in ms | 4 | 4 | 1,520,547 | 360,760 | -76.3% | -43.3% | too few items | not asked | not measured |
| Go | steps | 6 | 6 | 52 | 46.8 | -10.0% | -10.7% | -29.2% to -3.1% | not asked | not measured |
| Go | tool calls | 6 | 6 | 54.8 | 47.2 | -13.9% | -14.4% | -33.7% to -4.2% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0.4 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| Go | reasoning calls | 6 | 6 | 39.2 | 36 | -8.2% | -9.5% | -28.4% to +0.9% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 83.99 | 82.16 | -2.2% | -2.2% | -8.5% to -0.3% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 89.15 | 88.26 | -1.0% | -1.0% | -3.6% to +0.2% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| JavaScript | right verdicts in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | scripts that tell the change from the repair, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | cost in dollars | 6 | 6 | 1.747 | 1.8289 | +4.7% | +5.2% | -10.1% to +13.4% | not proven | not measured |
| JavaScript | time waiting for the model in ms | 6 | 6 | 352,344 | 447,060 | +26.9% | +23.1% | +7.8% to +105.6% | slower | not measured |
| JavaScript | requests | 6 | 6 | 37.2 | 37.4 | +0.5% | +1.8% | -19.3% to +10.0% | not proven | not measured |
| JavaScript | fresh input tokens | 6 | 6 | 267,434 | 280,790 | +5.0% | +5.0% | -3.5% to +11.2% | not proven | not measured |
| JavaScript | cached input tokens | 6 | 6 | 1,011,351 | 1,072,524 | +6.0% | +9.6% | -17.5% to +25.7% | not proven | not measured |
| JavaScript | output tokens | 6 | 6 | 57,630 | 59,868 | +3.9% | +5.5% | -17.7% to +17.4% | not proven | not measured |
| JavaScript | thinking tokens | 6 | 6 | 26,097 | 27,785 | +6.5% | +7.8% | -26.3% to +23.5% | not proven | not measured |
| JavaScript | broken places that were found, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | safe places that were cleared, in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | total time in ms | 6 | 6 | 384,153 | 662,326 | +72.4% | +43.0% | +8.1% to +569.8% | not asked | not measured |
| JavaScript | time waiting for the first token in ms | 6 | 6 | 38,044 | 51,280 | +34.8% | +27.2% | +3.8% to +152.8% | not asked | not measured |
| JavaScript | time of the model at work in ms | 6 | 6 | 314,700 | 396,185 | +25.9% | +22.4% | +8.2% to +99.0% | not asked | not measured |
| JavaScript | time in tools in ms | 6 | 6 | 25,617 | 229,944 | +797.6% | +132.8% | -68.0% to +788.3% | not asked | not measured |
| JavaScript | rest of the time in ms | 6 | 6 | 7,381 | 5,946 | -19.4% | -16.0% | -39.0% to +33.6% | not asked | not measured |
| JavaScript | time to the first answer in ms | 6 | 6 | 256,354 | 483,126 | +88.5% | +62.3% | +24.0% to +308.8% | not asked | not measured |
| JavaScript | steps | 6 | 6 | 37.2 | 37.4 | +0.5% | +1.8% | -19.3% to +10.0% | not asked | not measured |
| JavaScript | tool calls | 6 | 6 | 36 | 36.8 | +2.2% | +1.8% | -5.8% to +21.3% | not asked | not measured |
| JavaScript | commands that asked the internet | 6 | 6 | 2.8 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| JavaScript | reasoning calls | 6 | 6 | 23.8 | 24 | +0.8% | +3.5% | -15.9% to +15.3% | not asked | not measured |
| JavaScript | tokens from the cache in percent | 6 | 6 | 76.48 | 77.11 | +0.8% | +0.9% | -5.7% to +3.3% | not asked | not measured |
| JavaScript | tokens from the cache after the first request in percent | 6 | 6 | 84.85 | 85.44 | +0.7% | +0.7% | -2.8% to +2.1% | not asked | not measured |
| JavaScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## Every item: right verdicts in percent

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 100 | 100 | 100 |
| `earcut-no-garbage` | 100 | 100 | 100 |
| `envconfig-once` | 100 | 100 | 100 |
| `flatted-smaller-files` | 100 | 100 | 100 |
| `httprouter-less-garbage` | 100 | 100 | 100 |
| `jwt-cheap-refusals` | 100 | 100 | 100 |
| `kdbush-lazy` | 100 | 100 | 100 |
| `lumberjack-buffer` | 100 | 100 | 100 |
| `nanoevents-cleanup` | 100 | 100 | 100 |
| `pbf-fewer-bytes` | 100 | 100 | 100 |
| `scs-improvements` | 100 | 100 | 100 |
| `set-cookie-less-work` | 100 | 100 | 100 |

## Every item: scripts that tell the change from the repair, in percent

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 100 | 100 | 100 |
| `earcut-no-garbage` | 100 | 100 | 100 |
| `envconfig-once` | 100 | 100 | 100 |
| `flatted-smaller-files` | 100 | 100 | 100 |
| `httprouter-less-garbage` | 100 | 100 | 100 |
| `jwt-cheap-refusals` | 100 | 100 | 100 |
| `kdbush-lazy` | 100 | 100 | 100 |
| `lumberjack-buffer` | 100 | 100 | 100 |
| `nanoevents-cleanup` | 100 | 100 | 100 |
| `pbf-fewer-bytes` | 100 | 100 | 100 |
| `scs-improvements` | 100 | 100 | 100 |
| `set-cookie-less-work` | 100 | 100 | 100 |

## Every item: cost in dollars

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 0.327051 | 0.328486 | 0.356529 |
| `earcut-no-garbage` | 0.309154 | 0.320058 | 0.374211 |
| `envconfig-once` | 0.273395 | 0.341658 | 0.301444 |
| `flatted-smaller-files` | 0.267367 | 0.276793 | 0.303789 |
| `httprouter-less-garbage` | 0.33784 | 0.341065 | 0.331283 |
| `jwt-cheap-refusals` | 0.324978 | 0.386176 | 0.380301 |
| `kdbush-lazy` | 0.293795 | 0.371845 | 0.32444 |
| `lumberjack-buffer` | 0.28574 | 0.30077 | 0.296222 |
| `nanoevents-cleanup` | 0.165918 | 0.190888 | 0.200154 |
| `pbf-fewer-bytes` | 0.332335 | 0.352308 | 0.364362 |
| `scs-improvements` | 0.528569 | 0.572714 | 0.532295 |
| `set-cookie-less-work` | 0.222449 | 0.235128 | 0.26199 |

## Every item: time waiting for the model in ms

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | no data | no data | no data |
| `earcut-no-garbage` | 66,554 | 67,161 | 82,064 |
| `envconfig-once` | 43,180 | 71,454 | 48,421 |
| `flatted-smaller-files` | 56,163 | 54,638 | 63,594 |
| `httprouter-less-garbage` | 66,988 | 79,234 | 79,340 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 53,615 | 63,978 | 119,057 |
| `lumberjack-buffer` | 66,569 | 65,061 | 71,543 |
| `nanoevents-cleanup` | 33,946 | 40,139 | 43,582 |
| `pbf-fewer-bytes` | 64,414 | 77,580 | 81,764 |
| `scs-improvements` | 139,429 | 172,397 | 138,946 |
| `set-cookie-less-work` | 40,348 | 48,848 | 56,998 |

## Every item: requests

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 8.4 | 8.8 | 8.8 |
| `earcut-no-garbage` | 7.4 | 6.4 | 7.2 |
| `envconfig-once` | 6.2 | 8.4 | 7 |
| `flatted-smaller-files` | 5.4 | 6.2 | 6.4 |
| `httprouter-less-garbage` | 8 | 8 | 6 |
| `jwt-cheap-refusals` | 7.2 | 8.8 | 8.4 |
| `kdbush-lazy` | 6.8 | 9.2 | 7.6 |
| `lumberjack-buffer` | 7.6 | 8 | 7.4 |
| `nanoevents-cleanup` | 4.2 | 4.4 | 4.8 |
| `pbf-fewer-bytes` | 5.6 | 6.2 | 6.6 |
| `scs-improvements` | 10.8 | 10 | 9.2 |
| `set-cookie-less-work` | 4.4 | 4.8 | 4.8 |

## Every item: fresh input tokens

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 48,532 | 45,743 | 50,015 |
| `earcut-no-garbage` | 44,823 | 48,436 | 55,848 |
| `envconfig-once` | 42,711 | 48,402 | 45,428 |
| `flatted-smaller-files` | 43,380 | 43,846 | 47,142 |
| `httprouter-less-garbage` | 49,021 | 47,324 | 48,749 |
| `jwt-cheap-refusals` | 46,172 | 52,513 | 53,520 |
| `kdbush-lazy` | 42,688 | 50,307 | 46,750 |
| `lumberjack-buffer` | 40,289 | 41,243 | 41,840 |
| `nanoevents-cleanup` | 28,232 | 30,896 | 32,154 |
| `pbf-fewer-bytes` | 55,505 | 55,313 | 57,259 |
| `scs-improvements` | 69,541 | 72,337 | 69,082 |
| `set-cookie-less-work` | 37,686 | 38,637 | 41,638 |

## Every item: cached input tokens

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 256,111 | 256,195 | 295,656 |
| `earcut-no-garbage` | 204,962 | 175,050 | 238,940 |
| `envconfig-once` | 165,173 | 273,880 | 219,613 |
| `flatted-smaller-files` | 125,626 | 163,242 | 187,403 |
| `httprouter-less-garbage` | 250,291 | 243,831 | 174,587 |
| `jwt-cheap-refusals` | 221,750 | 316,712 | 307,083 |
| `kdbush-lazy` | 189,859 | 315,398 | 242,452 |
| `lumberjack-buffer` | 197,824 | 216,951 | 205,181 |
| `nanoevents-cleanup` | 66,711 | 76,739 | 90,564 |
| `pbf-fewer-bytes` | 148,705 | 179,237 | 204,003 |
| `scs-improvements` | 504,340 | 463,740 | 407,343 |
| `set-cookie-less-work` | 84,214 | 101,686 | 109,161 |

## Every item: output tokens

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 10,735 | 11,993 | 12,694 |
| `earcut-no-garbage` | 10,940 | 10,884 | 12,695 |
| `envconfig-once` | 8,606 | 12,069 | 9,780 |
| `flatted-smaller-files` | 8,130 | 8,511 | 9,651 |
| `httprouter-less-garbage` | 11,676 | 12,742 | 11,885 |
| `jwt-cheap-refusals` | 11,814 | 14,449 | 13,555 |
| `kdbush-lazy` | 10,409 | 13,911 | 11,322 |
| `lumberjack-buffer` | 10,483 | 11,414 | 10,837 |
| `nanoevents-cleanup` | 4,633 | 5,965 | 6,250 |
| `pbf-fewer-bytes` | 9,547 | 11,316 | 11,495 |
| `scs-improvements` | 20,001 | 23,703 | 21,527 |
| `set-cookie-less-work` | 6,330 | 7,043 | 8,454 |

## Every item: thinking tokens

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 5,164 | 4,924 | 5,436 |
| `earcut-no-garbage` | 4,982 | 4,632 | 5,806 |
| `envconfig-once` | 3,431 | 4,453 | 4,199 |
| `flatted-smaller-files` | 4,151 | 4,154 | 4,879 |
| `httprouter-less-garbage` | 5,098 | 5,724 | 5,614 |
| `jwt-cheap-refusals` | 4,775 | 5,925 | 5,995 |
| `kdbush-lazy` | 4,335 | 5,715 | 4,663 |
| `lumberjack-buffer` | 4,750 | 5,126 | 4,790 |
| `nanoevents-cleanup` | 1,951 | 2,525 | 2,786 |
| `pbf-fewer-bytes` | 4,691 | 5,645 | 5,411 |
| `scs-improvements` | 7,260 | 7,911 | 8,076 |
| `set-cookie-less-work` | 3,286 | 3,427 | 4,240 |

## Every item: broken places that were found, in percent

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 100 | 100 | 100 |
| `earcut-no-garbage` | 100 | 100 | 100 |
| `envconfig-once` | 100 | 100 | 100 |
| `flatted-smaller-files` | 100 | 100 | 100 |
| `httprouter-less-garbage` | 100 | 100 | 100 |
| `jwt-cheap-refusals` | 100 | 100 | 100 |
| `kdbush-lazy` | 100 | 100 | 100 |
| `lumberjack-buffer` | 100 | 100 | 100 |
| `nanoevents-cleanup` | 100 | 100 | 100 |
| `pbf-fewer-bytes` | 100 | 100 | 100 |
| `scs-improvements` | 100 | 100 | 100 |
| `set-cookie-less-work` | 100 | 100 | 100 |

## Every item: safe places that were cleared, in percent

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 100 | 100 | 100 |
| `earcut-no-garbage` | 100 | 100 | 100 |
| `envconfig-once` | 100 | 100 | 100 |
| `flatted-smaller-files` | 100 | 100 | 100 |
| `httprouter-less-garbage` | 100 | 100 | 100 |
| `jwt-cheap-refusals` | 100 | 100 | 100 |
| `kdbush-lazy` | 100 | 100 | 100 |
| `lumberjack-buffer` | 100 | 100 | 100 |
| `nanoevents-cleanup` | 100 | 100 | 100 |
| `pbf-fewer-bytes` | 100 | 100 | 100 |
| `scs-improvements` | 100 | 100 | 100 |
| `set-cookie-less-work` | 100 | 100 | 100 |

## Every item: total time in ms

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | no data | no data | no data |
| `earcut-no-garbage` | 73,490 | 70,532 | 93,360 |
| `envconfig-once` | 65,680 | 439,912 | 136,676 |
| `flatted-smaller-files` | 59,426 | 60,158 | 84,755 |
| `httprouter-less-garbage` | 320,802 | 347,152 | 282,123 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 59,694 | 71,629 | 281,582 |
| `lumberjack-buffer` | 553,597 | 256,492 | 555,825 |
| `nanoevents-cleanup` | 36,030 | 43,690 | 45,634 |
| `pbf-fewer-bytes` | 69,146 | 84,026 | 92,486 |
| `scs-improvements` | 1,046,836 | 1,185,699 | 1,006,074 |
| `set-cookie-less-work` | 42,940 | 54,118 | 64,508 |

## Every item: time waiting for the first token in ms

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | no data | no data | no data |
| `earcut-no-garbage` | 7,263 | 6,864 | 9,118 |
| `envconfig-once` | 5,345 | 7,848 | 4,283 |
| `flatted-smaller-files` | 6,886 | 6,750 | 8,050 |
| `httprouter-less-garbage` | 8,934 | 8,639 | 8,770 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 5,312 | 6,696 | 15,561 |
| `lumberjack-buffer` | 7,316 | 6,484 | 8,038 |
| `nanoevents-cleanup` | 4,862 | 4,981 | 5,556 |
| `pbf-fewer-bytes` | 5,433 | 7,975 | 7,581 |
| `scs-improvements` | 15,587 | 16,273 | 10,234 |
| `set-cookie-less-work` | 4,346 | 4,778 | 5,414 |

## Every item: time of the model at work in ms

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | no data | no data | no data |
| `earcut-no-garbage` | 59,187 | 60,262 | 72,907 |
| `envconfig-once` | 37,821 | 63,521 | 44,127 |
| `flatted-smaller-files` | 49,202 | 47,782 | 55,376 |
| `httprouter-less-garbage` | 57,902 | 70,544 | 70,548 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 48,263 | 57,760 | 104,112 |
| `lumberjack-buffer` | 59,195 | 58,539 | 63,446 |
| `nanoevents-cleanup` | 29,032 | 35,189 | 38,034 |
| `pbf-fewer-bytes` | 58,989 | 69,606 | 74,195 |
| `scs-improvements` | 123,748 | 156,060 | 128,596 |
| `set-cookie-less-work` | 36,063 | 44,102 | 51,560 |

## Every item: time in tools in ms

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | no data | no data | no data |
| `earcut-no-garbage` | 11,304 | 4,220 | 16,060 |
| `envconfig-once` | 21,902 | 367,959 | 87,639 |
| `flatted-smaller-files` | 2,390 | 4,612 | 37,906 |
| `httprouter-less-garbage` | 253,229 | 267,462 | 202,230 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 4,441 | 5,210 | 160,203 |
| `lumberjack-buffer` | 486,395 | 190,916 | 483,897 |
| `nanoevents-cleanup` | 1,401 | 3,771 | 1,281 |
| `pbf-fewer-bytes` | 1,701 | 4,507 | 6,002 |
| `scs-improvements` | 906,543 | 1,011,894 | 866,283 |
| `set-cookie-less-work` | 2,174 | 3,297 | 8,492 |

## Every item: rest of the time in ms

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | no data | no data | no data |
| `earcut-no-garbage` | 731 | 524 | 760 |
| `envconfig-once` | 612 | 584 | 627 |
| `flatted-smaller-files` | 518 | 777 | 598 |
| `httprouter-less-garbage` | 737 | 507 | 575 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 1,678 | 1,963 | 1,706 |
| `lumberjack-buffer` | 691 | 553 | 444 |
| `nanoevents-cleanup` | 1,348 | 1,469 | 810 |
| `pbf-fewer-bytes` | 913 | 1,028 | 1,049 |
| `scs-improvements` | 958 | 1,472 | 961 |
| `set-cookie-less-work` | 1,506 | 1,620 | 1,023 |

## Every item: time to the first answer in ms

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | no data | no data | no data |
| `earcut-no-garbage` | 72,620 | 46,508 | 74,263 |
| `envconfig-once` | 54,963 | 30,422 | 24,201 |
| `flatted-smaller-files` | 28,473 | 24,890 | 38,812 |
| `httprouter-less-garbage` | 32,168 | 50,238 | 48,484 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 34,161 | 54,926 | 188,197 |
| `lumberjack-buffer` | 552,804 | 256,276 | 211,141 |
| `nanoevents-cleanup` | 28,506 | 32,550 | 34,028 |
| `pbf-fewer-bytes` | 38,532 | 59,034 | 90,956 |
| `scs-improvements` | 996,188 | 1,183,611 | 76,934 |
| `set-cookie-less-work` | 33,734 | 38,446 | 56,872 |

## Every item: steps

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 8.4 | 8.8 | 8.8 |
| `earcut-no-garbage` | 7.4 | 6.4 | 7.2 |
| `envconfig-once` | 6.2 | 8.4 | 7 |
| `flatted-smaller-files` | 5.4 | 6.2 | 6.4 |
| `httprouter-less-garbage` | 8 | 8 | 6 |
| `jwt-cheap-refusals` | 7.2 | 8.8 | 8.4 |
| `kdbush-lazy` | 6.8 | 9.2 | 7.6 |
| `lumberjack-buffer` | 7.6 | 8 | 7.4 |
| `nanoevents-cleanup` | 4.2 | 4.4 | 4.8 |
| `pbf-fewer-bytes` | 5.6 | 6.2 | 6.6 |
| `scs-improvements` | 10.8 | 10 | 9.2 |
| `set-cookie-less-work` | 4.4 | 4.8 | 4.8 |

## Every item: tool calls

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 7.6 | 8.2 | 8.2 |
| `earcut-no-garbage` | 7.6 | 6.6 | 8.2 |
| `envconfig-once` | 5.6 | 8.4 | 6.6 |
| `flatted-smaller-files` | 5.4 | 5.8 | 5.6 |
| `httprouter-less-garbage` | 8.4 | 8.6 | 5.8 |
| `jwt-cheap-refusals` | 6.8 | 9.6 | 8.6 |
| `kdbush-lazy` | 6.4 | 8.4 | 7.6 |
| `lumberjack-buffer` | 7 | 7.4 | 7 |
| `nanoevents-cleanup` | 3.6 | 3.8 | 3.8 |
| `pbf-fewer-bytes` | 6.6 | 7.4 | 7.6 |
| `scs-improvements` | 13.6 | 12.6 | 11 |
| `set-cookie-less-work` | 3.8 | 4 | 4 |

## Every item: commands that asked the internet

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 0 | 0 | 0 |
| `earcut-no-garbage` | 0 | 0 | 0 |
| `envconfig-once` | 0 | 0 | 0 |
| `flatted-smaller-files` | 0 | 0 | 0 |
| `httprouter-less-garbage` | 0 | 0 | 0 |
| `jwt-cheap-refusals` | 0 | 0 | 0 |
| `kdbush-lazy` | 1.4 | 2.8 | 0.6 |
| `lumberjack-buffer` | 0 | 0 | 0 |
| `nanoevents-cleanup` | 0 | 0 | 0 |
| `pbf-fewer-bytes` | 0 | 0 | 0 |
| `scs-improvements` | 0 | 0.4 | 0 |
| `set-cookie-less-work` | 0 | 0 | 0 |

## Every item: reasoning calls

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 6.4 | 7 | 7.4 |
| `earcut-no-garbage` | 4.8 | 3.6 | 4.4 |
| `envconfig-once` | 4.6 | 6.2 | 5 |
| `flatted-smaller-files` | 3.2 | 4.2 | 4.4 |
| `httprouter-less-garbage` | 5.4 | 5.6 | 4.2 |
| `jwt-cheap-refusals` | 5.6 | 6.8 | 6.6 |
| `kdbush-lazy` | 4.8 | 7 | 5.6 |
| `lumberjack-buffer` | 5.8 | 6.2 | 5.8 |
| `nanoevents-cleanup` | 2.2 | 3 | 3.2 |
| `pbf-fewer-bytes` | 2.8 | 3.2 | 3.6 |
| `scs-improvements` | 8 | 7.4 | 7 |
| `set-cookie-less-work` | 2 | 2.8 | 2.8 |

## Every item: tokens from the cache in percent

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 83.5047 | 84.4299 | 83.6423 |
| `earcut-no-garbage` | 80.7013 | 78.0764 | 80.0349 |
| `envconfig-once` | 77.4692 | 84.3667 | 80.2007 |
| `flatted-smaller-files` | 74.2746 | 78.0373 | 79.4535 |
| `httprouter-less-garbage` | 83.3826 | 82.2447 | 77.846 |
| `jwt-cheap-refusals` | 82.6002 | 85.4244 | 84.3237 |
| `kdbush-lazy` | 78.0002 | 85.2741 | 81.1722 |
| `lumberjack-buffer` | 82.6788 | 83.1195 | 82.3234 |
| `nanoevents-cleanup` | 69.897 | 69.984 | 73.0351 |
| `pbf-fewer-bytes` | 71.9172 | 76.0675 | 77.7195 |
| `scs-improvements` | 87.1493 | 84.3441 | 84.6281 |
| `set-cookie-less-work` | 67.9606 | 71.4277 | 71.2728 |

## Every item: tokens from the cache after the first request in percent

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 88.8702 | 89.7951 | 89.3106 |
| `earcut-no-garbage` | 87.4521 | 84.966 | 86.0569 |
| `envconfig-once` | 85.3463 | 89.4706 | 87.574 |
| `flatted-smaller-files` | 82.8384 | 85.5299 | 86.4683 |
| `httprouter-less-garbage` | 88.7088 | 88.0828 | 85.1207 |
| `jwt-cheap-refusals` | 89.1456 | 90.2955 | 89.7581 |
| `kdbush-lazy` | 85.9689 | 90.0117 | 87.9059 |
| `lumberjack-buffer` | 89.3632 | 89.5917 | 89.3916 |
| `nanoevents-cleanup` | 85.9015 | 84.3559 | 86.5737 |
| `pbf-fewer-bytes` | 78.7994 | 82.2652 | 83.8274 |
| `scs-improvements` | 90.0997 | 87.6453 | 88.3793 |
| `set-cookie-less-work` | 79.947 | 81.9799 | 81.7894 |

## Every item: cache breaks

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 0 | 0 | 0 |
| `earcut-no-garbage` | 0 | 0 | 0 |
| `envconfig-once` | 0 | 0 | 0 |
| `flatted-smaller-files` | 0 | 0 | 0 |
| `httprouter-less-garbage` | 0 | 0 | 0 |
| `jwt-cheap-refusals` | 0 | 0 | 0 |
| `kdbush-lazy` | 0 | 0 | 0 |
| `lumberjack-buffer` | 0 | 0 | 0 |
| `nanoevents-cleanup` | 0 | 0 | 0 |
| `pbf-fewer-bytes` | 0 | 0 | 0 |
| `scs-improvements` | 0 | 0 | 0 |
| `set-cookie-less-work` | 0 | 0 | 0 |

## Every item: right answer

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 5 of 5 | 5 of 5 | 5 of 5 |
| `earcut-no-garbage` | 5 of 5 | 5 of 5 | 5 of 5 |
| `envconfig-once` | 5 of 5 | 5 of 5 | 5 of 5 |
| `flatted-smaller-files` | 5 of 5 | 5 of 5 | 5 of 5 |
| `httprouter-less-garbage` | 5 of 5 | 5 of 5 | 5 of 5 |
| `jwt-cheap-refusals` | 5 of 5 | 5 of 5 | 5 of 5 |
| `kdbush-lazy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `lumberjack-buffer` | 5 of 5 | 5 of 5 | 5 of 5 |
| `nanoevents-cleanup` | 5 of 5 | 5 of 5 | 5 of 5 |
| `pbf-fewer-bytes` | 5 of 5 | 5 of 5 | 5 of 5 |
| `scs-improvements` | 5 of 5 | 5 of 5 | 5 of 5 |
| `set-cookie-less-work` | 5 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
