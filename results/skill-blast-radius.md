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
| **Runs** | 1 per job and side, 36 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A script counts only when its place is broken, the verdict says so, and the script fails on the change and passes on the repair. A job is right when every verdict is right and every broken place has such a script. |
| **Who judges** | a program without a model: it compares every verdict with the truth, which was found by running each place on both versions; then it runs every script of the agent twice, with its own place broken and with everything repaired |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twelve jobs, each with one change to a small open source library and a list of 6 to 10 places that use it. Six libraries are in Go and six in JavaScript. One agent, one model and one effort. AI models wrote the changes, the lists and the truth for this test. The list describes each place in one to four sentences, and its program is not there, so the agent writes what it runs. The list names every place, so this says nothing about users of the code that nobody knows of. The author of the skill made it to be used together with others, and only its own file was installed. Version tested: the file of commit 200f83121db3. The computer was busy at times: all times of 2 of 12 rounds are left out on every side, because a session waited for a processor for more than 2% of its time. Everything else of these rounds counts. |
| **Provisional** | first part, 12 of 60 pairs |

## Scoreboard

| Side | Quality | right verdicts in percent | right verdicts in percent, typical change | scripts that tell the change from the repair, in percent | scripts that tell the change from the repair, in percent, typical change | cost in dollars | cost in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | requests | requests, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | broken places that were found, in percent | broken places that were found, in percent, typical change | safe places that were cleared, in percent | safe places that were cleared, in percent, typical change | total time in ms | total time in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | time in tools in ms | time in tools in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | time to the first answer in ms | time to the first answer in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-skill (the reference) | right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%) | 1,200 | the reference | 1,200 | the reference | 3.567 | the reference | 633,339 | the reference | 77 | the reference | 544,842 | the reference | 2,310,802 | the reference | 115,681 | the reference | 50,561 | the reference | 1,200 | the reference | 1,200 | the reference | 2,333,733 | the reference | 69,327 | the reference | 563,234 | the reference | 1,691,480 | the reference | 9,692 | the reference | 1,872,413 | the reference | 77 | the reference | 79 | the reference | 0 | the reference | 49 | the reference | 912.284 | the reference | 1,013 | the reference | 0 | the reference |
| plain-sentence | right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%) | 1,200 | 0.0% (0.0% to 0.0%) | 1,200 | 0.0% (0.0% to 0.0%) | 3.8229 | +6.8% (-1.6% to +14.8%) | 744,488 | +16.6% (+6.0% to +32.9%) | 81 | +6.9% (-0.9% to +24.9%) | 555,344 | +2.1% (-6.0% to +8.1%) | 2,509,050 | +14.2% (-2.5% to +49.4%) | 135,097 | +15.2% (+6.5% to +30.0%) | 57,952 | +13.8% (+3.0% to +29.1%) | 1,200 | 0.0% (0.0% to 0.0%) | 1,200 | 0.0% (0.0% to 0.0%) | 2,618,857 | +18.4% (-10.7% to +94.2%) | 78,993 | +14.5% (-1.3% to +95.1%) | 665,519 | +17.1% (+6.5% to +32.7%) | 1,863,848 | +37.8% (-25.7% to +158.7%) | 10,497 | +2.9% (-16.6% to +25.1%) | 1,802,729 | +7.7% (-30.8% to +51.9%) | 81 | +6.9% (-0.9% to +24.9%) | 79 | +0.6% (-9.5% to +28.6%) | 0 | none in most jobs | 57 | +13.6% (+4.6% to +27.3%) | 939.721 | +3.2% (0.0% to +27.7%) | 1,031 | +1.9% (-0.2% to +10.2%) | 0 | none in most jobs |
| blast-radius | right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%) | 1,200 | 0.0% (0.0% to 0.0%) | 1,200 | 0.0% (0.0% to 0.0%) | 4.119 | +16.4% (+7.6% to +35.3%) | 793,696 | +26.6% (+13.9% to +62.6%) | 91 | +20.7% (-3.6% to +55.8%) | 596,721 | +10.0% (+2.3% to +21.6%) | 3,004,030 | +43.0% (+0.3% to +109.9%) | 143,205 | +25.1% (+15.4% to +59.7%) | 62,250 | +23.8% (+12.7% to +47.5%) | 1,200 | 0.0% (0.0% to 0.0%) | 1,200 | 0.0% (0.0% to 0.0%) | 2,672,192 | +43.1% (+12.3% to +130.4%) | 86,802 | +26.6% (-5.1% to +70.1%) | 706,844 | +26.6% (+14.9% to +66.5%) | 1,869,993 | +111.0% (+16.9% to +421.3%) | 8,553 | -11.3% (-28.8% to +3.8%) | 854,964 | +8.4% (-58.4% to +97.5%) | 91 | +20.7% (-3.6% to +55.8%) | 93 | +19.2% (-5.2% to +54.8%) | 3 | none in most jobs | 66 | +37.2% (+6.7% to +87.6%) | 975.708 | +7.3% (+0.4% to +16.6%) | 1,056 | +4.5% (+0.2% to +11.3%) | 0 | none in most jobs |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, no-skill. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

**Use of the tool.** 12 of 12 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%), against 12 of 12 (100.0%, interval 75.8% to 100.0%); difference 0.0 points, 95% interval -24.2 to +24.2: not proven; no project has fewer right answers than before

**Evidence for the thesis**

- right verdicts in percent: typically 0.0%; 95% interval: 0.0% to 0.0%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 0 items, worse in 0, equal in 12 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 12 of 12 items changed by less than that; the median change is 0.0%
- scripts that tell the change from the repair, in percent: 0.0% (0.0% to 0.0%), no change
- cost in dollars: +16.4% (+7.6% to +35.3%), not proven
- time waiting for the model in ms: +26.6% (+13.9% to +62.6%), not proven
- requests: +20.7% (-3.6% to +55.8%), not proven
- fresh input tokens: +10.0% (+2.3% to +21.6%), not proven
- cached input tokens: +43.0% (+0.3% to +109.9%), not proven
- output tokens: +25.1% (+15.4% to +59.7%), not proven
- thinking tokens: +23.8% (+12.7% to +47.5%), not proven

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

- right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%), against 12 of 12 (100.0%, interval 75.8% to 100.0%); difference 0.0 points, 95% interval -24.2 to +24.2: not proven; no project has fewer right answers than before

**Evidence for the thesis**

- right verdicts in percent: typically 0.0%; 95% interval: 0.0% to 0.0%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 0 items, worse in 0, equal in 12 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 12 of 12 items changed by less than that; the median change is 0.0%
- scripts that tell the change from the repair, in percent: 0.0% (0.0% to 0.0%), no change
- cost in dollars: +6.8% (-1.6% to +14.8%), not proven
- time waiting for the model in ms: +16.6% (+6.0% to +32.9%), not proven
- requests: +6.9% (-0.9% to +24.9%), not proven
- fresh input tokens: +2.1% (-6.0% to +8.1%), not proven
- cached input tokens: +14.2% (-2.5% to +49.4%), not proven
- output tokens: +15.2% (+6.5% to +30.0%), not proven
- thinking tokens: +13.8% (+3.0% to +29.1%), not proven

**Attempts to overturn the answer on right verdicts in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on right verdicts in percent:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on right verdicts in percent:** nothing yet. A second question of a recording is answered only at its final size.

### blast-radius vs plain-sentence

**Second question.**

**Thesis.** With the skill, more verdicts about the places are right than with one plain sentence.

**Verdict: no change.**

**Use of the tool.** 12 of 12 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%), against 12 of 12 (100.0%, interval 75.8% to 100.0%); difference 0.0 points, 95% interval -24.2 to +24.2: not proven; no project has fewer right answers than before

**Evidence for the thesis**

- right verdicts in percent: typically 0.0%; 95% interval: 0.0% to 0.0%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 0 items, worse in 0, equal in 12 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 12 of 12 items changed by less than that; the median change is 0.0%
- scripts that tell the change from the repair, in percent: 0.0% (0.0% to 0.0%), no change
- cost in dollars: +9.0% (-4.8% to +22.7%), not proven
- time waiting for the model in ms: +8.7% (-10.2% to +31.9%), not proven
- requests: +13.3% (-12.5% to +40.3%), not proven
- fresh input tokens: +7.8% (-2.4% to +17.0%), not proven
- cached input tokens: +27.2% (-16.2% to +77.5%), not proven
- output tokens: +8.6% (-5.9% to +26.9%), not proven
- thinking tokens: +8.7% (-6.0% to +32.2%), not proven

**Attempts to overturn the answer on right verdicts in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on right verdicts in percent:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on right verdicts in percent:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| blast-radius vs no-skill | right answer | 12 of 12 (100.0%, interval 75.8% to 100.0%) | 12 of 12 (100.0%, interval 75.8% to 100.0%) | 0.0 points, 95% interval -24.2 to +24.2 | 0 / 0 / 12 | 1.0000 | **not proven** |
| plain-sentence vs no-skill | right answer | 12 of 12 (100.0%, interval 75.8% to 100.0%) | 12 of 12 (100.0%, interval 75.8% to 100.0%) | 0.0 points, 95% interval -24.2 to +24.2 | 0 / 0 / 12 | 1.0000 | **not proven** |
| blast-radius vs plain-sentence | right answer | 12 of 12 (100.0%, interval 75.8% to 100.0%) | 12 of 12 (100.0%, interval 75.8% to 100.0%) | 0.0 points, 95% interval -24.2 to +24.2 | 0 / 0 / 12 | 1.0000 | **not proven** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| blast-radius vs no-skill | right verdicts in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| blast-radius vs no-skill | scripts that tell the change from the repair, in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| blast-radius vs no-skill | cost in dollars | 3.567 | 4.119 | +15.5% | +15.2% | +16.4% | +7.6% to +35.3% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| blast-radius vs no-skill | time waiting for the model in ms | 633,339 | 793,696 | +25.3% | +23.3% | +26.6% | +13.9% to +62.6% | 0 / 9 / 1 | 0.0039 | 2 | not proven |
| blast-radius vs no-skill | requests | 77 | 91 | +18.2% | +20.8% | +20.7% | -3.6% to +55.8% | 3 / 7 / 2 | 0.3438 | 0 | not proven |
| blast-radius vs no-skill | fresh input tokens | 544,842 | 596,721 | +9.5% | +11.3% | +10.0% | +2.3% to +21.6% | 4 / 7 / 1 | 0.5488 | 0 | not proven |
| blast-radius vs no-skill | cached input tokens | 2,310,802 | 3,004,030 | +30.0% | +44.3% | +43.0% | +0.3% to +109.9% | 3 / 9 / 0 | 0.1460 | 0 | not proven |
| blast-radius vs no-skill | output tokens | 115,681 | 143,205 | +23.8% | +20.3% | +25.1% | +15.4% to +59.7% | 0 / 12 / 0 | 0.0005 | 0 | not proven |
| blast-radius vs no-skill | thinking tokens | 50,561 | 62,250 | +23.1% | +23.6% | +23.8% | +12.7% to +47.5% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| blast-radius vs no-skill | broken places that were found, in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| blast-radius vs no-skill | safe places that were cleared, in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| blast-radius vs no-skill | total time in ms | 2,333,733 | 2,672,192 | +14.5% | +30.3% | +43.1% | +12.3% to +130.4% | 2 / 7 / 1 | 0.1797 | 2 | not asked |
| blast-radius vs no-skill | time waiting for the first token in ms | 69,327 | 86,802 | +25.2% | +35.0% | +26.6% | -5.1% to +70.1% | 3 / 7 / 0 | 0.3438 | 2 | not asked |
| blast-radius vs no-skill | time of the model at work in ms | 563,234 | 706,844 | +25.5% | +22.6% | +26.6% | +14.9% to +66.5% | 0 / 10 / 0 | 0.0020 | 2 | not asked |
| blast-radius vs no-skill | time in tools in ms | 1,691,480 | 1,869,993 | +10.6% | +115.5% | +111.0% | +16.9% to +421.3% | 3 / 6 / 1 | 0.5078 | 2 | not asked |
| blast-radius vs no-skill | rest of the time in ms | 9,692 | 8,553 | -11.8% | +1.0% | -11.3% | -28.8% to +3.8% | 4 / 5 / 1 | 1.0000 | 2 | not asked |
| blast-radius vs no-skill | time to the first answer in ms | 1,872,413 | 854,964 | -54.3% | +45.0% | +8.4% | -58.4% to +97.5% | 4 / 6 / 0 | 0.7539 | 2 | not asked |
| blast-radius vs no-skill | steps | 77 | 91 | +18.2% | +20.8% | +20.7% | -3.6% to +55.8% | 3 / 7 / 2 | 0.3438 | 0 | not asked |
| blast-radius vs no-skill | tool calls | 79 | 93 | +17.7% | +15.4% | +19.2% | -5.2% to +54.8% | 3 / 6 / 3 | 0.5078 | 0 | not asked |
| blast-radius vs no-skill | commands that asked the internet | 0 | 3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 12 jobs have any) |
| blast-radius vs no-skill | reasoning calls | 49 | 66 | +34.7% | +36.8% | +37.2% | +6.7% to +87.6% | 2 / 8 / 2 | 0.1094 | 0 | not asked |
| blast-radius vs no-skill | tokens from the cache in percent | 912.284 | 975.708 | +7.0% | +6.6% | +7.3% | +0.4% to +16.6% | 8 / 4 / 0 | 0.3877 | 0 | not asked |
| blast-radius vs no-skill | tokens from the cache after the first request in percent | 1,013 | 1,056 | +4.3% | +2.7% | +4.5% | +0.2% to +11.3% | 7 / 3 / 2 | 0.3438 | 0 | not asked |
| blast-radius vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| plain-sentence vs no-skill | right verdicts in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| plain-sentence vs no-skill | scripts that tell the change from the repair, in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| plain-sentence vs no-skill | cost in dollars | 3.567 | 3.8229 | +7.2% | +8.9% | +6.8% | -1.6% to +14.8% | 2 / 9 / 1 | 0.0654 | 0 | not proven |
| plain-sentence vs no-skill | time waiting for the model in ms | 633,339 | 744,488 | +17.5% | +17.2% | +16.6% | +6.0% to +32.9% | 2 / 8 / 0 | 0.1094 | 2 | not proven |
| plain-sentence vs no-skill | requests | 77 | 81 | +5.2% | 0.0% | +6.9% | -0.9% to +24.9% | 1 / 3 / 8 | 0.6250 | 0 | not proven |
| plain-sentence vs no-skill | fresh input tokens | 544,842 | 555,344 | +1.9% | +3.7% | +2.1% | -6.0% to +8.1% | 2 / 7 / 3 | 0.1797 | 0 | not proven |
| plain-sentence vs no-skill | cached input tokens | 2,310,802 | 2,509,050 | +8.6% | +0.4% | +14.2% | -2.5% to +49.4% | 4 / 5 / 3 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | output tokens | 115,681 | 135,097 | +16.8% | +14.4% | +15.2% | +6.5% to +30.0% | 1 / 9 / 2 | 0.0215 | 0 | not proven |
| plain-sentence vs no-skill | thinking tokens | 50,561 | 57,952 | +14.6% | +13.3% | +13.8% | +3.0% to +29.1% | 3 / 9 / 0 | 0.1460 | 0 | not proven |
| plain-sentence vs no-skill | broken places that were found, in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | safe places that were cleared, in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | total time in ms | 2,333,733 | 2,618,857 | +12.2% | +12.4% | +18.4% | -10.7% to +94.2% | 3 / 7 / 0 | 0.3438 | 2 | not asked |
| plain-sentence vs no-skill | time waiting for the first token in ms | 69,327 | 78,993 | +13.9% | +1.9% | +14.5% | -1.3% to +95.1% | 4 / 5 / 1 | 1.0000 | 2 | not asked |
| plain-sentence vs no-skill | time of the model at work in ms | 563,234 | 665,519 | +18.2% | +18.7% | +17.1% | +6.5% to +32.7% | 2 / 8 / 0 | 0.1094 | 2 | not asked |
| plain-sentence vs no-skill | time in tools in ms | 1,691,480 | 1,863,848 | +10.2% | +33.2% | +37.8% | -25.7% to +158.7% | 2 / 8 / 0 | 0.1094 | 2 | not asked |
| plain-sentence vs no-skill | rest of the time in ms | 9,692 | 10,497 | +8.3% | +8.3% | +2.9% | -16.6% to +25.1% | 4 / 6 / 0 | 0.7539 | 2 | not asked |
| plain-sentence vs no-skill | time to the first answer in ms | 1,872,413 | 1,802,729 | -3.7% | +24.9% | +7.7% | -30.8% to +51.9% | 4 / 6 / 0 | 0.7539 | 2 | not asked |
| plain-sentence vs no-skill | steps | 77 | 81 | +5.2% | 0.0% | +6.9% | -0.9% to +24.9% | 1 / 3 / 8 | 0.6250 | 0 | not asked |
| plain-sentence vs no-skill | tool calls | 79 | 79 | 0.0% | 0.0% | +0.6% | -9.5% to +28.6% | 5 / 2 / 5 | 0.4531 | 0 | not asked |
| plain-sentence vs no-skill | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| plain-sentence vs no-skill | reasoning calls | 49 | 57 | +16.3% | +8.0% | +13.6% | +4.6% to +27.3% | 0 / 6 / 6 | 0.0312 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache in percent | 912.284 | 939.721 | +3.0% | +0.1% | +3.2% | 0.0% to +27.7% | 4 / 2 / 6 | 0.6875 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache after the first request in percent | 1,013 | 1,031 | +1.8% | +0.1% | +1.9% | -0.2% to +10.2% | 4 / 2 / 6 | 0.6875 | 0 | not asked |
| plain-sentence vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| blast-radius vs plain-sentence | right verdicts in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| blast-radius vs plain-sentence | scripts that tell the change from the repair, in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| blast-radius vs plain-sentence | cost in dollars | 3.8229 | 4.119 | +7.7% | +12.5% | +9.0% | -4.8% to +22.7% | 3 / 9 / 0 | 0.1460 | 0 | not proven |
| blast-radius vs plain-sentence | time waiting for the model in ms | 744,488 | 793,696 | +6.6% | +9.4% | +8.7% | -10.2% to +31.9% | 3 / 6 / 1 | 0.5078 | 2 | not proven |
| blast-radius vs plain-sentence | requests | 81 | 91 | +12.3% | +16.7% | +13.3% | -12.5% to +40.3% | 2 / 7 / 3 | 0.1797 | 0 | not proven |
| blast-radius vs plain-sentence | fresh input tokens | 555,344 | 596,721 | +7.5% | +9.2% | +7.8% | -2.4% to +17.0% | 3 / 9 / 0 | 0.1460 | 0 | not proven |
| blast-radius vs plain-sentence | cached input tokens | 2,509,050 | 3,004,030 | +19.7% | +29.6% | +27.2% | -16.2% to +77.5% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| blast-radius vs plain-sentence | output tokens | 135,097 | 143,205 | +6.0% | +9.6% | +8.6% | -5.9% to +26.9% | 3 / 8 / 1 | 0.2266 | 0 | not proven |
| blast-radius vs plain-sentence | thinking tokens | 57,952 | 62,250 | +7.4% | +7.7% | +8.7% | -6.0% to +32.2% | 4 / 8 / 0 | 0.3877 | 0 | not proven |
| blast-radius vs plain-sentence | broken places that were found, in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| blast-radius vs plain-sentence | safe places that were cleared, in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| blast-radius vs plain-sentence | total time in ms | 2,618,857 | 2,672,192 | +2.0% | +14.3% | +18.1% | -25.0% to +81.2% | 3 / 5 / 2 | 0.7266 | 2 | not asked |
| blast-radius vs plain-sentence | time waiting for the first token in ms | 78,993 | 86,802 | +9.9% | +19.8% | +10.6% | -24.0% to +50.2% | 3 / 7 / 0 | 0.3438 | 2 | not asked |
| blast-radius vs plain-sentence | time of the model at work in ms | 665,519 | 706,844 | +6.2% | +8.1% | +8.2% | -9.0% to +29.6% | 2 / 7 / 1 | 0.1797 | 2 | not asked |
| blast-radius vs plain-sentence | time in tools in ms | 1,863,848 | 1,869,993 | +0.3% | +81.0% | +49.9% | -35.7% to +252.2% | 4 / 6 / 0 | 0.7539 | 2 | not asked |
| blast-radius vs plain-sentence | rest of the time in ms | 10,497 | 8,553 | -18.5% | -16.5% | -13.8% | -30.0% to +8.3% | 6 / 4 / 0 | 0.7539 | 2 | not asked |
| blast-radius vs plain-sentence | time to the first answer in ms | 1,802,729 | 854,964 | -52.6% | +4.5% | +3.4% | -48.9% to +55.5% | 4 / 5 / 1 | 1.0000 | 2 | not asked |
| blast-radius vs plain-sentence | steps | 81 | 91 | +12.3% | +16.7% | +13.3% | -12.5% to +40.3% | 2 / 7 / 3 | 0.1797 | 0 | not asked |
| blast-radius vs plain-sentence | tool calls | 79 | 93 | +17.7% | +15.5% | +18.7% | -10.3% to +50.6% | 2 / 8 / 2 | 0.1094 | 0 | not asked |
| blast-radius vs plain-sentence | commands that asked the internet | 0 | 3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 12 jobs have any) |
| blast-radius vs plain-sentence | reasoning calls | 57 | 66 | +15.8% | +11.8% | +21.5% | -11.0% to +67.6% | 3 / 6 / 3 | 0.5078 | 0 | not asked |
| blast-radius vs plain-sentence | tokens from the cache in percent | 939.721 | 975.708 | +3.8% | +5.2% | +4.0% | -3.0% to +10.3% | 7 / 3 / 2 | 0.3438 | 0 | not asked |
| blast-radius vs plain-sentence | tokens from the cache after the first request in percent | 1,031 | 1,056 | +2.5% | +4.0% | +2.5% | -1.3% to +6.3% | 7 / 3 / 2 | 0.3438 | 0 | not asked |
| blast-radius vs plain-sentence | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: blast-radius vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| Go | right verdicts in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | scripts that tell the change from the repair, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | cost in dollars | 6 | 6 | 2.0291 | 2.1578 | +6.3% | +7.5% | -3.5% to +26.0% | not proven | not measured |
| Go | time waiting for the model in ms | 4 | 4 | 316,166 | 338,250 | +7.0% | +9.2% | too few items | too few to tell | not measured |
| Go | requests | 6 | 6 | 48 | 42 | -12.5% | -9.8% | -31.1% to +8.5% | not proven | not measured |
| Go | fresh input tokens | 6 | 6 | 292,121 | 310,972 | +6.5% | +6.8% | -4.1% to +30.7% | not proven | not measured |
| Go | cached input tokens | 6 | 6 | 1,672,461 | 1,394,427 | -16.6% | -6.5% | -45.3% to +31.5% | not proven | not measured |
| Go | output tokens | 6 | 6 | 69,352 | 77,461 | +11.7% | +12.8% | +1.8% to +19.5% | more output tokens | not measured |
| Go | thinking tokens | 6 | 6 | 28,579 | 32,620 | +14.1% | +16.3% | -11.1% to +30.6% | not proven | not measured |
| Go | broken places that were found, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | safe places that were cleared, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 4 | 4 | 1,986,915 | 1,980,698 | -0.3% | +14.4% | too few items | not asked | not measured |
| Go | time waiting for the first token in ms | 4 | 4 | 37,182 | 31,325 | -15.8% | -13.1% | too few items | not asked | not measured |
| Go | time of the model at work in ms | 4 | 4 | 278,666 | 306,717 | +10.1% | +12.2% | too few items | not asked | not measured |
| Go | time in tools in ms | 4 | 4 | 1,668,069 | 1,640,049 | -1.7% | +26.2% | too few items | not asked | not measured |
| Go | rest of the time in ms | 4 | 4 | 2,998 | 2,607 | -13.0% | -15.1% | too few items | not asked | not measured |
| Go | time to the first answer in ms | 4 | 4 | 1,636,123 | 360,760 | -78.0% | -54.3% | too few items | not asked | not measured |
| Go | steps | 6 | 6 | 48 | 42 | -12.5% | -9.8% | -31.1% to +8.5% | not asked | not measured |
| Go | tool calls | 6 | 6 | 49 | 45 | -8.2% | -5.6% | -25.7% to +17.3% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | reasoning calls | 6 | 6 | 33 | 32 | -3.0% | -2.6% | -28.7% to +21.9% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 492.103 | 481.555 | -2.1% | -2.2% | -7.1% to +4.2% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 529.742 | 522.051 | -1.5% | -1.4% | -4.0% to +1.8% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| JavaScript | right verdicts in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | scripts that tell the change from the repair, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | cost in dollars | 6 | 6 | 1.5379 | 1.9612 | +27.5% | +26.1% | +11.3% to +87.2% | more expensive | not measured |
| JavaScript | time waiting for the model in ms | 6 | 6 | 317,173 | 455,446 | +43.6% | +39.9% | +21.0% to +992.9% | slower | not measured |
| JavaScript | requests | 6 | 6 | 29 | 49 | +69.0% | +62.9% | +36.1% to +143.8% | more requests | not measured |
| JavaScript | fresh input tokens | 6 | 6 | 252,721 | 285,749 | +13.1% | +13.3% | -2.4% to +33.1% | not proven | not measured |
| JavaScript | cached input tokens | 6 | 6 | 638,341 | 1,609,603 | +152.2% | +126.4% | +74.0% to +352.3% | more cached input tokens | not measured |
| JavaScript | output tokens | 6 | 6 | 46,329 | 65,744 | +41.9% | +38.9% | +20.0% to +398.1% | more output tokens | not measured |
| JavaScript | thinking tokens | 6 | 6 | 21,982 | 29,630 | +34.8% | +31.8% | +11.4% to +130.4% | more thinking tokens | not measured |
| JavaScript | broken places that were found, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | safe places that were cleared, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | total time in ms | 6 | 6 | 346,818 | 691,494 | +99.4% | +66.8% | +24.9% to +1762.9% | not asked | not measured |
| JavaScript | time waiting for the first token in ms | 6 | 6 | 32,145 | 55,477 | +72.6% | +64.0% | +36.5% to +232.7% | not asked | not measured |
| JavaScript | time of the model at work in ms | 6 | 6 | 284,568 | 400,127 | +40.6% | +37.4% | +18.6% to +309.1% | not asked | not measured |
| JavaScript | time in tools in ms | 6 | 6 | 23,411 | 229,944 | +882.2% | +214.8% | -18.2% to +1821.0% | not asked | not measured |
| JavaScript | rest of the time in ms | 6 | 6 | 6,694 | 5,946 | -11.2% | -8.7% | -66.6% to +13.8% | not asked | not measured |
| JavaScript | time to the first answer in ms | 6 | 6 | 236,290 | 494,204 | +109.2% | +92.3% | +11.3% to +240.9% | not asked | not measured |
| JavaScript | steps | 6 | 6 | 29 | 49 | +69.0% | +62.9% | +36.1% to +143.8% | not asked | not measured |
| JavaScript | tool calls | 6 | 6 | 30 | 48 | +60.0% | +51.3% | -10.0% to +100.1% | not asked | not measured |
| JavaScript | commands that asked the internet | 6 | 6 | 0 | 3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| JavaScript | reasoning calls | 6 | 6 | 16 | 34 | +112.5% | +97.1% | +61.7% to +241.1% | not asked | not measured |
| JavaScript | tokens from the cache in percent | 6 | 6 | 420.182 | 494.153 | +17.6% | +17.8% | +7.3% to +29.8% | not asked | not measured |
| JavaScript | tokens from the cache after the first request in percent | 6 | 6 | 483.153 | 534.332 | +10.6% | +10.8% | +4.4% to +19.6% | not asked | not measured |
| JavaScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## By group: plain-sentence vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| Go | right verdicts in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | scripts that tell the change from the repair, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | cost in dollars | 6 | 6 | 2.0291 | 2.2023 | +8.5% | +8.2% | -7.4% to +25.4% | not proven | not measured |
| Go | time waiting for the model in ms | 4 | 4 | 316,166 | 388,146 | +22.8% | +23.8% | too few items | too few to tell | not measured |
| Go | requests | 6 | 6 | 48 | 49 | +2.1% | +3.7% | -7.1% to +30.0% | not proven | not measured |
| Go | fresh input tokens | 6 | 6 | 292,121 | 299,403 | +2.5% | +2.6% | -12.2% to +15.0% | not proven | not measured |
| Go | cached input tokens | 6 | 6 | 1,672,461 | 1,732,989 | +3.6% | +8.5% | -15.1% to +65.2% | not proven | not measured |
| Go | output tokens | 6 | 6 | 69,352 | 83,154 | +19.9% | +18.8% | +2.9% to +65.2% | not proven | not measured |
| Go | thinking tokens | 6 | 6 | 28,579 | 33,343 | +16.7% | +17.6% | -7.1% to +51.6% | not proven | not measured |
| Go | broken places that were found, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | safe places that were cleared, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 4 | 4 | 1,986,915 | 2,229,255 | +12.2% | +27.0% | too few items | not asked | not measured |
| Go | time waiting for the first token in ms | 4 | 4 | 37,182 | 39,244 | +5.5% | +6.9% | too few items | not asked | not measured |
| Go | time of the model at work in ms | 4 | 4 | 278,666 | 348,664 | +25.1% | +26.1% | too few items | not asked | not measured |
| Go | time in tools in ms | 4 | 4 | 1,668,069 | 1,838,231 | +10.2% | +30.8% | too few items | not asked | not measured |
| Go | rest of the time in ms | 4 | 4 | 2,998 | 3,116 | +3.9% | -5.2% | too few items | not asked | not measured |
| Go | time to the first answer in ms | 4 | 4 | 1,636,123 | 1,520,547 | -7.1% | -16.0% | too few items | not asked | not measured |
| Go | steps | 6 | 6 | 48 | 49 | +2.1% | +3.7% | -7.1% to +30.0% | not asked | not measured |
| Go | tool calls | 6 | 6 | 49 | 48 | -2.0% | +0.9% | -11.6% to +49.1% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | reasoning calls | 6 | 6 | 33 | 39 | +18.2% | +15.1% | -5.3% to +29.2% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 492.103 | 498.519 | +1.3% | +1.4% | -1.2% to +14.4% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 529.742 | 532.984 | +0.6% | +0.6% | -0.5% to +11.9% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| JavaScript | right verdicts in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | scripts that tell the change from the repair, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | cost in dollars | 6 | 6 | 1.5379 | 1.6207 | +5.4% | +5.5% | -14.3% to +13.1% | not proven | not measured |
| JavaScript | time waiting for the model in ms | 6 | 6 | 317,173 | 356,342 | +12.3% | +12.1% | -1.8% to +23.6% | not proven | not measured |
| JavaScript | requests | 6 | 6 | 29 | 32 | +10.3% | +10.2% | -1.5% to +28.0% | not proven | not measured |
| JavaScript | fresh input tokens | 6 | 6 | 252,721 | 255,941 | +1.3% | +1.7% | -12.5% to +8.1% | not proven | not measured |
| JavaScript | cached input tokens | 6 | 6 | 638,341 | 776,061 | +21.6% | +20.3% | -6.7% to +208.6% | not proven | not measured |
| JavaScript | output tokens | 6 | 6 | 46,329 | 51,943 | +12.1% | +11.8% | -4.8% to +23.2% | not proven | not measured |
| JavaScript | thinking tokens | 6 | 6 | 21,982 | 24,609 | +12.0% | +10.1% | -3.2% to +25.0% | not proven | not measured |
| JavaScript | broken places that were found, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | safe places that were cleared, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | total time in ms | 6 | 6 | 346,818 | 389,602 | +12.3% | +13.1% | -4.9% to +28.1% | not asked | not measured |
| JavaScript | time waiting for the first token in ms | 6 | 6 | 32,145 | 39,749 | +23.7% | +19.9% | -5.3% to +451.3% | not asked | not measured |
| JavaScript | time of the model at work in ms | 6 | 6 | 284,568 | 316,855 | +11.3% | +11.4% | -7.8% to +19.9% | not asked | not measured |
| JavaScript | time in tools in ms | 6 | 6 | 23,411 | 25,617 | +9.4% | +42.7% | -68.0% to +148.5% | not asked | not measured |
| JavaScript | rest of the time in ms | 6 | 6 | 6,694 | 7,381 | +10.3% | +8.8% | -17.1% to +30.8% | not asked | not measured |
| JavaScript | time to the first answer in ms | 6 | 6 | 236,290 | 282,182 | +19.4% | +27.3% | -47.3% to +93.8% | not asked | not measured |
| JavaScript | steps | 6 | 6 | 29 | 32 | +10.3% | +10.2% | -1.5% to +28.0% | not asked | not measured |
| JavaScript | tool calls | 6 | 6 | 30 | 31 | +3.3% | +0.3% | -14.4% to +39.7% | not asked | not measured |
| JavaScript | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| JavaScript | reasoning calls | 6 | 6 | 16 | 18 | +12.5% | +12.1% | -0.8% to +25.8% | not asked | not measured |
| JavaScript | tokens from the cache in percent | 6 | 6 | 420.182 | 441.202 | +5.0% | +5.1% | -1.5% to +85.2% | not asked | not measured |
| JavaScript | tokens from the cache after the first request in percent | 6 | 6 | 483.153 | 498.052 | +3.1% | +3.3% | -1.6% to +21.8% | not asked | not measured |
| JavaScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## By group: blast-radius vs plain-sentence

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| Go | right verdicts in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | scripts that tell the change from the repair, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | cost in dollars | 6 | 6 | 2.2023 | 2.1578 | -2.0% | -0.7% | -36.8% to +16.9% | not proven | not measured |
| Go | time waiting for the model in ms | 4 | 4 | 388,146 | 338,250 | -12.9% | -11.8% | too few items | too few to tell | not measured |
| Go | requests | 6 | 6 | 49 | 42 | -14.3% | -12.9% | -60.6% to +8.1% | not proven | not measured |
| Go | fresh input tokens | 6 | 6 | 299,403 | 310,972 | +3.9% | +4.2% | -18.9% to +20.3% | not proven | not measured |
| Go | cached input tokens | 6 | 6 | 1,732,989 | 1,394,427 | -19.5% | -13.1% | -83.8% to +27.3% | not proven | not measured |
| Go | output tokens | 6 | 6 | 83,154 | 77,461 | -6.8% | -5.1% | -47.8% to +10.4% | not proven | not measured |
| Go | thinking tokens | 6 | 6 | 33,343 | 32,620 | -2.2% | -1.2% | -20.2% to +21.3% | not proven | not measured |
| Go | broken places that were found, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | safe places that were cleared, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 4 | 4 | 2,229,255 | 1,980,698 | -11.1% | -15.8% | too few items | not asked | not measured |
| Go | time waiting for the first token in ms | 4 | 4 | 39,244 | 31,325 | -20.2% | -18.5% | too few items | not asked | not measured |
| Go | time of the model at work in ms | 4 | 4 | 348,664 | 306,717 | -12.0% | -11.2% | too few items | not asked | not measured |
| Go | time in tools in ms | 4 | 4 | 1,838,231 | 1,640,049 | -10.8% | -18.1% | too few items | not asked | not measured |
| Go | rest of the time in ms | 4 | 4 | 3,116 | 2,607 | -16.3% | -10.5% | too few items | not asked | not measured |
| Go | time to the first answer in ms | 4 | 4 | 1,520,547 | 360,760 | -76.3% | -43.3% | too few items | not asked | not measured |
| Go | steps | 6 | 6 | 49 | 42 | -14.3% | -12.9% | -60.6% to +8.1% | not asked | not measured |
| Go | tool calls | 6 | 6 | 48 | 45 | -6.2% | -6.1% | -60.5% to +24.3% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | reasoning calls | 6 | 6 | 39 | 32 | -17.9% | -15.2% | -44.1% to +12.0% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 498.519 | 481.555 | -3.4% | -3.5% | -14.3% to +2.5% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 532.984 | 522.051 | -2.1% | -2.1% | -5.7% to +1.8% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| JavaScript | right verdicts in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | scripts that tell the change from the repair, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| JavaScript | cost in dollars | 6 | 6 | 1.6207 | 1.9612 | +21.0% | +19.7% | +3.4% to +46.8% | not proven | not measured |
| JavaScript | time waiting for the model in ms | 6 | 6 | 356,342 | 455,446 | +27.8% | +25.0% | +5.5% to +69.9% | not proven | not measured |
| JavaScript | requests | 6 | 6 | 32 | 49 | +53.1% | +48.1% | +24.9% to +98.7% | more requests | not measured |
| JavaScript | fresh input tokens | 6 | 6 | 255,941 | 285,749 | +11.6% | +11.4% | +1.3% to +28.4% | not proven | not measured |
| JavaScript | cached input tokens | 6 | 6 | 776,061 | 1,609,603 | +107.4% | +89.9% | +20.2% to +179.6% | more cached input tokens | not measured |
| JavaScript | output tokens | 6 | 6 | 51,943 | 65,744 | +26.6% | +24.4% | +4.0% to +63.2% | not proven | not measured |
| JavaScript | thinking tokens | 6 | 6 | 24,609 | 29,630 | +20.4% | +19.7% | -5.7% to +65.4% | not proven | not measured |
| JavaScript | broken places that were found, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | safe places that were cleared, in percent | 6 | 6 | 600 | 600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| JavaScript | total time in ms | 6 | 6 | 389,602 | 691,494 | +77.5% | +48.5% | +6.2% to +362.5% | not asked | not measured |
| JavaScript | time waiting for the first token in ms | 6 | 6 | 39,749 | 55,477 | +39.6% | +35.8% | -23.4% to +90.0% | not asked | not measured |
| JavaScript | time of the model at work in ms | 6 | 6 | 316,855 | 400,127 | +26.3% | +23.5% | +6.3% to +70.3% | not asked | not measured |
| JavaScript | time in tools in ms | 6 | 6 | 25,617 | 229,944 | +797.6% | +132.8% | -68.0% to +788.3% | not asked | not measured |
| JavaScript | rest of the time in ms | 6 | 6 | 7,381 | 5,946 | -19.4% | -16.0% | -39.0% to +33.6% | not asked | not measured |
| JavaScript | time to the first answer in ms | 6 | 6 | 282,182 | 494,204 | +75.1% | +53.9% | +10.2% to +183.3% | not asked | not measured |
| JavaScript | steps | 6 | 6 | 32 | 49 | +53.1% | +48.1% | +24.9% to +98.7% | not asked | not measured |
| JavaScript | tool calls | 6 | 6 | 31 | 48 | +54.8% | +50.8% | -4.2% to +105.2% | not asked | not measured |
| JavaScript | commands that asked the internet | 6 | 6 | 0 | 3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| JavaScript | reasoning calls | 6 | 6 | 18 | 34 | +88.9% | +76.2% | +15.8% to +129.2% | not asked | not measured |
| JavaScript | tokens from the cache in percent | 6 | 6 | 441.202 | 494.153 | +12.0% | +12.1% | +6.7% to +19.3% | not asked | not measured |
| JavaScript | tokens from the cache after the first request in percent | 6 | 6 | 498.052 | 534.332 | +7.3% | +7.3% | +4.8% to +12.6% | not asked | not measured |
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
| `decimal-fewer-copies` | 0.329459 | 0.286255 | 0.338275 |
| `earcut-no-garbage` | 0.321398 | 0.326579 | 0.390449 |
| `envconfig-once` | 0.235821 | 0.314867 | 0.231799 |
| `flatted-smaller-files` | 0.273357 | 0.242984 | 0.295355 |
| `httprouter-less-garbage` | 0.278878 | 0.329449 | 0.339734 |
| `jwt-cheap-refusals` | 0.316287 | 0.329499 | 0.384268 |
| `kdbush-lazy` | 0.24767 | 0.276779 | 0.454649 |
| `lumberjack-buffer` | 0.280813 | 0.281012 | 0.305073 |
| `nanoevents-cleanup` | 0.165269 | 0.186029 | 0.198962 |
| `pbf-fewer-bytes` | 0.316626 | 0.361635 | 0.3493 |
| `scs-improvements` | 0.5878 | 0.661173 | 0.558624 |
| `set-cookie-less-work` | 0.213572 | 0.226667 | 0.272485 |

## Every item: time waiting for the model in ms

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | no data | no data | no data |
| `earcut-no-garbage` | 71,682 | 77,348 | 90,034 |
| `envconfig-once` | 43,180 | 71,454 | 48,421 |
| `flatted-smaller-files` | 58,042 | 54,169 | 70,282 |
| `httprouter-less-garbage` | 66,988 | 79,234 | 79,340 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 53,615 | 63,978 | 119,057 |
| `lumberjack-buffer` | 66,569 | 65,061 | 71,543 |
| `nanoevents-cleanup` | 32,926 | 38,269 | 41,675 |
| `pbf-fewer-bytes` | 59,210 | 76,937 | 75,123 |
| `scs-improvements` | 139,429 | 172,397 | 138,946 |
| `set-cookie-less-work` | 41,698 | 45,641 | 59,275 |

## Every item: requests

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 9 | 8 | 8 |
| `earcut-no-garbage` | 7 | 7 | 10 |
| `envconfig-once` | 5 | 7 | 4 |
| `flatted-smaller-files` | 5 | 5 | 8 |
| `httprouter-less-garbage` | 7 | 7 | 7 |
| `jwt-cheap-refusals` | 7 | 7 | 7 |
| `kdbush-lazy` | 5 | 6 | 13 |
| `lumberjack-buffer` | 6 | 6 | 7 |
| `nanoevents-cleanup` | 4 | 4 | 5 |
| `pbf-fewer-bytes` | 4 | 6 | 7 |
| `scs-improvements` | 14 | 14 | 9 |
| `set-cookie-less-work` | 4 | 4 | 6 |

## Every item: fresh input tokens

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 50,421 | 41,297 | 49,794 |
| `earcut-no-garbage` | 48,438 | 48,166 | 55,598 |
| `envconfig-once` | 39,435 | 46,088 | 36,839 |
| `flatted-smaller-files` | 45,138 | 39,486 | 43,590 |
| `httprouter-less-garbage` | 41,043 | 48,090 | 50,405 |
| `jwt-cheap-refusals` | 44,662 | 44,790 | 55,550 |
| `kdbush-lazy` | 39,363 | 41,663 | 57,175 |
| `lumberjack-buffer` | 42,039 | 42,018 | 45,365 |
| `nanoevents-cleanup` | 28,161 | 31,327 | 32,490 |
| `pbf-fewer-bytes` | 54,714 | 56,970 | 54,317 |
| `scs-improvements` | 74,521 | 77,120 | 73,019 |
| `set-cookie-less-work` | 36,907 | 38,329 | 42,579 |

## Every item: cached input tokens

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 289,309 | 213,890 | 264,308 |
| `earcut-no-garbage` | 200,843 | 201,826 | 378,266 |
| `envconfig-once` | 118,313 | 209,534 | 84,093 |
| `flatted-smaller-files` | 121,047 | 107,396 | 240,074 |
| `httprouter-less-garbage` | 170,335 | 215,967 | 223,920 |
| `jwt-cheap-refusals` | 219,373 | 217,172 | 226,662 |
| `kdbush-lazy` | 98,580 | 155,708 | 532,413 |
| `lumberjack-buffer` | 145,113 | 145,439 | 200,106 |
| `nanoevents-cleanup` | 60,513 | 67,272 | 91,425 |
| `pbf-fewer-bytes` | 84,760 | 172,486 | 206,498 |
| `scs-improvements` | 730,018 | 730,987 | 395,338 |
| `set-cookie-less-work` | 72,598 | 71,373 | 160,927 |

## Every item: output tokens

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 9,888 | 9,971 | 11,270 |
| `earcut-no-garbage` | 10,759 | 11,376 | 13,027 |
| `envconfig-once` | 6,627 | 10,959 | 7,605 |
| `flatted-smaller-files` | 8,072 | 7,432 | 9,702 |
| `httprouter-less-garbage` | 9,770 | 11,552 | 11,575 |
| `jwt-cheap-refusals` | 11,573 | 12,865 | 13,943 |
| `kdbush-lazy` | 8,038 | 9,458 | 17,276 |
| `lumberjack-buffer` | 9,817 | 9,842 | 10,363 |
| `nanoevents-cleanup` | 4,659 | 5,401 | 5,988 |
| `pbf-fewer-bytes` | 8,931 | 11,653 | 11,141 |
| `scs-improvements` | 21,677 | 27,965 | 22,705 |
| `set-cookie-less-work` | 5,870 | 6,623 | 8,610 |

## Every item: thinking tokens

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 4,226 | 3,889 | 5,295 |
| `earcut-no-garbage` | 4,614 | 5,167 | 5,633 |
| `envconfig-once` | 2,618 | 4,199 | 3,097 |
| `flatted-smaller-files` | 3,968 | 3,541 | 4,398 |
| `httprouter-less-garbage` | 3,989 | 5,521 | 5,389 |
| `jwt-cheap-refusals` | 4,648 | 5,552 | 5,910 |
| `kdbush-lazy` | 3,653 | 3,834 | 7,859 |
| `lumberjack-buffer` | 4,547 | 4,317 | 4,487 |
| `nanoevents-cleanup` | 1,998 | 2,179 | 2,500 |
| `pbf-fewer-bytes` | 4,707 | 6,403 | 5,030 |
| `scs-improvements` | 8,551 | 9,865 | 8,442 |
| `set-cookie-less-work` | 3,042 | 3,485 | 4,210 |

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
| `earcut-no-garbage` | 83,502 | 81,998 | 106,733 |
| `envconfig-once` | 65,680 | 439,912 | 136,676 |
| `flatted-smaller-files` | 60,843 | 59,372 | 108,457 |
| `httprouter-less-garbage` | 320,802 | 347,152 | 282,123 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 59,694 | 71,629 | 281,582 |
| `lumberjack-buffer` | 553,597 | 256,492 | 555,825 |
| `nanoevents-cleanup` | 35,622 | 43,602 | 43,793 |
| `pbf-fewer-bytes` | 61,843 | 82,469 | 82,187 |
| `scs-improvements` | 1,046,836 | 1,185,699 | 1,006,074 |
| `set-cookie-less-work` | 45,314 | 50,532 | 68,742 |

## Every item: time waiting for the first token in ms

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | no data | no data | no data |
| `earcut-no-garbage` | 7,804 | 7,536 | 11,364 |
| `envconfig-once` | 5,345 | 7,848 | 4,283 |
| `flatted-smaller-files` | 6,227 | 6,188 | 9,742 |
| `httprouter-less-garbage` | 8,934 | 8,639 | 8,770 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 5,312 | 6,696 | 15,561 |
| `lumberjack-buffer` | 7,316 | 6,484 | 8,038 |
| `nanoevents-cleanup` | 4,226 | 4,659 | 5,393 |
| `pbf-fewer-bytes` | 4,260 | 10,565 | 7,251 |
| `scs-improvements` | 15,587 | 16,273 | 10,234 |
| `set-cookie-less-work` | 4,316 | 4,105 | 6,166 |

## Every item: time of the model at work in ms

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | no data | no data | no data |
| `earcut-no-garbage` | 63,663 | 69,718 | 78,549 |
| `envconfig-once` | 37,821 | 63,521 | 44,127 |
| `flatted-smaller-files` | 51,708 | 47,795 | 60,211 |
| `httprouter-less-garbage` | 57,902 | 70,544 | 70,548 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 48,263 | 57,760 | 104,112 |
| `lumberjack-buffer` | 59,195 | 58,539 | 63,446 |
| `nanoevents-cleanup` | 28,647 | 33,703 | 36,309 |
| `pbf-fewer-bytes` | 54,969 | 66,369 | 67,885 |
| `scs-improvements` | 123,748 | 156,060 | 128,596 |
| `set-cookie-less-work` | 37,318 | 41,510 | 53,061 |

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
| `earcut-no-garbage` | 82,692 | 57,628 | 79,604 |
| `envconfig-once` | 54,963 | 30,422 | 24,201 |
| `flatted-smaller-files` | 34,153 | 26,819 | 47,682 |
| `httprouter-less-garbage` | 32,168 | 50,238 | 48,484 |
| `jwt-cheap-refusals` | no data | no data | no data |
| `kdbush-lazy` | 34,161 | 54,926 | 188,197 |
| `lumberjack-buffer` | 552,804 | 256,276 | 211,141 |
| `nanoevents-cleanup` | 20,816 | 43,027 | 43,439 |
| `pbf-fewer-bytes` | 37,504 | 49,272 | 80,677 |
| `scs-improvements` | 996,188 | 1,183,611 | 76,934 |
| `set-cookie-less-work` | 26,964 | 50,510 | 54,605 |

## Every item: steps

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 9 | 8 | 8 |
| `earcut-no-garbage` | 7 | 7 | 10 |
| `envconfig-once` | 5 | 7 | 4 |
| `flatted-smaller-files` | 5 | 5 | 8 |
| `httprouter-less-garbage` | 7 | 7 | 7 |
| `jwt-cheap-refusals` | 7 | 7 | 7 |
| `kdbush-lazy` | 5 | 6 | 13 |
| `lumberjack-buffer` | 6 | 6 | 7 |
| `nanoevents-cleanup` | 4 | 4 | 5 |
| `pbf-fewer-bytes` | 4 | 6 | 7 |
| `scs-improvements` | 14 | 14 | 9 |
| `set-cookie-less-work` | 4 | 4 | 6 |

## Every item: tool calls

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 8 | 7 | 8 |
| `earcut-no-garbage` | 7 | 7 | 11 |
| `envconfig-once` | 4 | 6 | 3 |
| `flatted-smaller-files` | 5 | 4 | 7 |
| `httprouter-less-garbage` | 7 | 7 | 7 |
| `jwt-cheap-refusals` | 6 | 6 | 8 |
| `kdbush-lazy` | 5 | 5 | 12 |
| `lumberjack-buffer` | 7 | 6 | 7 |
| `nanoevents-cleanup` | 5 | 4 | 4 |
| `pbf-fewer-bytes` | 5 | 8 | 9 |
| `scs-improvements` | 17 | 16 | 12 |
| `set-cookie-less-work` | 3 | 3 | 5 |

## Every item: commands that asked the internet

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 0 | 0 | 0 |
| `earcut-no-garbage` | 0 | 0 | 0 |
| `envconfig-once` | 0 | 0 | 0 |
| `flatted-smaller-files` | 0 | 0 | 0 |
| `httprouter-less-garbage` | 0 | 0 | 0 |
| `jwt-cheap-refusals` | 0 | 0 | 0 |
| `kdbush-lazy` | 0 | 0 | 3 |
| `lumberjack-buffer` | 0 | 0 | 0 |
| `nanoevents-cleanup` | 0 | 0 | 0 |
| `pbf-fewer-bytes` | 0 | 0 | 0 |
| `scs-improvements` | 0 | 0 | 0 |
| `set-cookie-less-work` | 0 | 0 | 0 |

## Every item: reasoning calls

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 6 | 7 | 7 |
| `earcut-no-garbage` | 4 | 4 | 7 |
| `envconfig-once` | 4 | 5 | 3 |
| `flatted-smaller-files` | 3 | 3 | 5 |
| `httprouter-less-garbage` | 5 | 5 | 5 |
| `jwt-cheap-refusals` | 5 | 6 | 5 |
| `kdbush-lazy` | 3 | 4 | 11 |
| `lumberjack-buffer` | 4 | 4 | 5 |
| `nanoevents-cleanup` | 2 | 3 | 3 |
| `pbf-fewer-bytes` | 2 | 2 | 4 |
| `scs-improvements` | 9 | 12 | 7 |
| `set-cookie-less-work` | 2 | 2 | 4 |

## Every item: tokens from the cache in percent

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 85.1585 | 83.817 | 84.1472 |
| `earcut-no-garbage` | 80.5689 | 80.733 | 87.1854 |
| `envconfig-once` | 75.0013 | 81.9703 | 69.5374 |
| `flatted-smaller-files` | 72.8387 | 73.1172 | 84.6332 |
| `httprouter-less-garbage` | 80.5831 | 81.788 | 81.6258 |
| `jwt-cheap-refusals` | 83.0848 | 82.9021 | 80.3162 |
| `kdbush-lazy` | 71.4643 | 78.891 | 90.3026 |
| `lumberjack-buffer` | 77.5375 | 77.5853 | 81.5192 |
| `nanoevents-cleanup` | 68.2421 | 68.2279 | 73.7804 |
| `pbf-fewer-bytes` | 60.7712 | 75.1717 | 79.1741 |
| `scs-improvements` | 90.7374 | 90.4567 | 84.4095 |
| `set-cookie-less-work` | 66.2965 | 65.0608 | 79.0773 |

## Every item: tokens from the cache after the first request in percent

| Item | no-skill | plain-sentence | blast-radius |
|---|---|---|---|
| `decimal-fewer-copies` | 89.7636 | 89.9699 | 89.4676 |
| `earcut-no-garbage` | 86.6435 | 86.8099 | 91.1287 |
| `envconfig-once` | 84.3136 | 87.9744 | 82.2313 |
| `flatted-smaller-files` | 81.3712 | 82.9742 | 90.5974 |
| `httprouter-less-garbage` | 87.8237 | 87.5754 | 87.5885 |
| `jwt-cheap-refusals` | 89.585 | 89.4518 | 86.5767 |
| `kdbush-lazy` | 81.8193 | 86.5573 | 93.2669 |
| `lumberjack-buffer` | 85.4979 | 85.5478 | 88.2317 |
| `nanoevents-cleanup` | 84.9782 | 82.9372 | 86.9365 |
| `pbf-fewer-bytes` | 69.4492 | 81.3594 | 85.2818 |
| `scs-improvements` | 92.7584 | 92.465 | 87.9553 |
| `set-cookie-less-work` | 78.892 | 77.4144 | 87.1208 |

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
| `decimal-fewer-copies` | 1 of 1 | 1 of 1 | 1 of 1 |
| `earcut-no-garbage` | 1 of 1 | 1 of 1 | 1 of 1 |
| `envconfig-once` | 1 of 1 | 1 of 1 | 1 of 1 |
| `flatted-smaller-files` | 1 of 1 | 1 of 1 | 1 of 1 |
| `httprouter-less-garbage` | 1 of 1 | 1 of 1 | 1 of 1 |
| `jwt-cheap-refusals` | 1 of 1 | 1 of 1 | 1 of 1 |
| `kdbush-lazy` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lumberjack-buffer` | 1 of 1 | 1 of 1 | 1 of 1 |
| `nanoevents-cleanup` | 1 of 1 | 1 of 1 | 1 of 1 |
| `pbf-fewer-bytes` | 1 of 1 | 1 of 1 | 1 of 1 |
| `scs-improvements` | 1 of 1 | 1 of 1 | 1 of 1 |
| `set-cookie-less-work` | 1 of 1 | 1 of 1 | 1 of 1 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
