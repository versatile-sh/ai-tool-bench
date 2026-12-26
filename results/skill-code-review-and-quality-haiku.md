# Reviewing a change before it is merged, with the skill code-review-and-quality and Claude Haiku 5.5

**The idea.** Ask the same agent for the same review three times at the same moment: with the request alone, with one plain sentence after the request, and with the skill, which the person starts by its name. Then compare every line of the review with the defects that were planted.

**Question.** Does the skill code-review-and-quality make an agent find more of the defects in a change than the request alone, or than one plain sentence, and are its reports as often right?

**This test claims no saving.** The case asks how many planted defects a review finds. That is a share, and more of it is no saving.

## How this test is built

|  |  |
|---|---|
| **Test** | Skills for agents |
| **Jobs** | 12 changes to 12 libraries, each with six planted defects and four places that look wrong and are right, and each in five wordings |
| **Runs** | 5 per job and side, 180 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-haiku-5-5 |
| **What counts as quality** | The number that decides is how many of the planted defects a review names. The second one is how many of its reports are right, whether the defect was planted or not. Remarks about style are counted and left out of both. A review is complete when it names all six defects and calls none of the four right places wrong. |
| **Who judges** | a program without a model: a report names a planted defect when it points to its place, at most two lines away, and has a word that belongs to it. AI models read all other reports, one by one and without the side, before anybody opens a result |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twelve changes of 139 to 355 lines to twelve small libraries, six in Go and six in JavaScript, with one agent, one model and one effort. AI models wrote the changes for this test and planted six defects in each. 46 of the 72 repeat a defect from the history of a public project, and we made up the other 26. People may make others, and a real change often has none. Every request asks for a list in a file with one line for each defect. The skill asks for more than defects, for example for simple code, a good architecture and small changes, and nothing here measures that. A program compares the place and the words of each report with the planted defects. AI models read the reports that it cannot place, and no person has read them. Before any recording, 18 sessions with Claude Sonnet 5.6 and 72 with Claude Haiku 5.5 were used to set how hard the defects are. Only sums over all three sides were looked at, and none of these sessions counts here. Claude Haiku 5.5 wrote the reviews, and not Claude Sonnet 5.6 as in our other recordings. In the trials Sonnet named 36 of 36 planted defects, and 66 of 72 after the jobs were made harder, so the sides could not have been told apart. This result says nothing about Sonnet. Version tested: the skill at commit 702dac3bb228. The computer was busy at times: all times of 48 of 60 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 12 of 60 rounds, because the processors were at work right before. Everything else of these rounds counts. |

## Scoreboard

| Side | Quality | planted defects found in percent | planted defects found in percent, typical change | reports that are right in percent | reports that are right in percent, typical change | cost in dollars | cost in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | right places that were called wrong in percent | right places that were called wrong in percent, typical change | remarks about style in percent | remarks about style in percent, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | requests | requests, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | steps | steps, typical change | reasoning calls | reasoning calls, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-skill (the reference) | complete reviews: 2 of 60 (3.3%, interval 0.9% to 11.4%) | 61.39 | the reference | 86.33 | the reference | 0.15 | the reference | 346,748 | the reference | 5.833 | the reference | 5.508 | the reference | 44,584 | the reference | 302,112 | the reference | 77.6 | the reference | 67.8 | the reference | 0 | the reference | 77.6 | the reference | 60 | the reference | 397,903 | the reference | 1,723,410 | the reference | 106,372 | the reference | 74,526 | the reference | 79.41 | the reference | 89.65 | the reference | 0 | the reference |
| plain-sentence | complete reviews: 2 of 60 (3.3%, interval 0.9% to 11.4%) | 62.78 | +1.4% (-6.7% to +11.3%) | 95.38 | +10.4% (+4.5% to +16.2%) | 0.1627 | +8.3% (+1.8% to +13.4%) | 327,234 | -5.6% (-20.7% to +2.3%) | 0.8333 | -64.2% (-87.9% to -30.0%) | 0.2083 | -81.5% (-96.5% to -48.3%) | 50,909 | +15.1% (-22.6% to +35.0%) | 276,099 | -8.5% (-50.6% to +0.2%) | 91 | +18.5% (+8.4% to +26.6%) | 79.6 | +19.8% (+5.0% to +31.3%) | 0 | none in most jobs | 91 | +18.5% (+8.4% to +26.6%) | 71 | +20.1% (+10.8% to +32.8%) | 415,005 | +4.2% (+0.3% to +6.9%) | 2,175,265 | +28.8% (+10.8% to +41.3%) | 115,865 | +8.6% (-1.2% to +17.0%) | 75,618 | +0.8% (-7.6% to +10.0%) | 83.16 | +4.8% (+2.6% to +7.1%) | 91.24 | +1.8% (+0.9% to +2.8%) | 0 | none in most jobs |
| code-review-and-quality | complete reviews: 1 of 60 (1.7%, interval 0.3% to 8.9%) | 61.11 | -0.7% (-11.2% to +9.7%) | 91.65 | +6.0% (+0.5% to +12.2%) | 0.1864 | +24.3% (+15.2% to +29.9%) | 339,740 | -4.2% (-23.4% to +21.2%) | 5 | -13.0% (-60.8% to +121.7%) | 6.395 | -4.3% (-62.8% to +34.8%) | 45,059 | -0.2% (-81.7% to +22.9%) | 294,531 | -4.5% (-23.1% to +23.9%) | 89.4 | +15.9% (+3.5% to +29.4%) | 81.8 | +22.0% (+4.9% to +37.4%) | 0 | none in most jobs | 89.4 | +15.9% (+3.5% to +29.4%) | 69.6 | +17.8% (+4.4% to +33.3%) | 503,677 | +26.7% (+22.4% to +29.7%) | 2,659,539 | +55.4% (+31.9% to +81.0%) | 118,204 | +11.1% (-2.1% to +19.2%) | 81,607 | +9.8% (-9.8% to +19.0%) | 82.64 | +4.1% (+1.3% to +6.8%) | 92.56 | +3.3% (+2.2% to +4.7%) | 0 | none in most jobs |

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

### code-review-and-quality vs no-skill

**Main question**, named before the recording.

**Thesis.** With the skill, a review finds more of the planted defects than with the request alone.

**Verdict: not proven.**

**Use of the tool.** 60 of 60 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- complete reviews: 1 of 60 (1.7%, interval 0.3% to 8.9%), against 2 of 60 (3.3%, interval 0.9% to 11.4%); difference -1.7 points, 95% interval -10.0 to +6.0: not proven; the largest loss in one project: csrf, 1 of 5 right with no-skill and 0 of 5 with code-review-and-quality

**Evidence for the thesis**

- planted defects found in percent: typically -0.7%; 95% interval: -11.2% to +9.7%
- better in 6 items, worse in 5, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 1.0000

**Evidence against it, or that weakens it**

- quality, complete reviews: not proven
- reports that are right in percent: +6.0% (+0.5% to +12.2%), not proven
- cost in dollars: +24.3% (+15.2% to +29.9%), more expensive
- time waiting for the model in ms: -4.2% (-23.4% to +21.2%), not proven

**Attempts to overturn the answer on planted defects found in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.8633 over every combination, which agrees

**What would change the answer on planted defects found in percent:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on planted defects found in percent:** a real change of +38.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### code-review-and-quality vs plain-sentence

**Second question.**

**Thesis.** The skill finds more of the planted defects than one plain sentence that asks for the same.

**Verdict: not proven.**

**Use of the tool.** 60 of 60 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- complete reviews: 1 of 60 (1.7%, interval 0.3% to 8.9%), against 2 of 60 (3.3%, interval 0.9% to 11.4%); difference -1.7 points, 95% interval -10.0 to +6.0: not proven; the largest loss in one project: csrf, 1 of 5 right with plain-sentence and 0 of 5 with code-review-and-quality

**Evidence for the thesis**

- planted defects found in percent: typically -2.1%; 95% interval: -10.8% to +10.6%

**Evidence against it, or that weakens it**

- quality, complete reviews: not proven
- better in 4 items, worse in 7, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.5488
- reports that are right in percent: -3.9% (-6.3% to -2.0%), fewer reports that are right in percent
- cost in dollars: +14.7% (+11.1% to +22.5%), more expensive
- time waiting for the model in ms: +1.4% (-13.7% to +20.9%), not proven

**Attempts to overturn the answer on planted defects found in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.6562 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on planted defects found in percent:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on planted defects found in percent:** a real change of +31.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### plain-sentence vs no-skill

**Second question.**

**Thesis.** One plain sentence already makes a review find more of the planted defects.

**Verdict: not proven.**

**Quality first**

- complete reviews: 2 of 60 (3.3%, interval 0.9% to 11.4%), against 2 of 60 (3.3%, interval 0.9% to 11.4%); difference 0.0 points, 95% interval -8.6 to +8.6: held on these jobs; the largest loss in one project: process-warning, 1 of 5 right with no-skill and 0 of 5 with plain-sentence

**Evidence for the thesis**

- quality, complete reviews: held on these jobs
- planted defects found in percent: typically +1.4%; 95% interval: -6.7% to +11.3%
- better in 5 items, worse in 4, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 1.0000
- reports that are right in percent: +10.4% (+4.5% to +16.2%), more reports that are right in percent

**Evidence against it, or that weakens it**

- 3 of 12 items changed by less than that; the median change is 0.0%
- cost in dollars: +8.3% (+1.8% to +13.4%), not proven
- time waiting for the model in ms: -5.6% (-20.7% to +2.3%), not proven

**Attempts to overturn the answer on planted defects found in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.7344 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on planted defects found in percent:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on planted defects found in percent:** a real change of +27.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| code-review-and-quality vs no-skill | complete reviews | 2 of 60 (3.3%, interval 0.9% to 11.4%) | 1 of 60 (1.7%, interval 0.3% to 8.9%) | -1.7 points, 95% interval -10.0 to +6.0 | 1 / 2 / 9 | 1.0000 | **not proven** |
| code-review-and-quality vs plain-sentence | complete reviews | 2 of 60 (3.3%, interval 0.9% to 11.4%) | 1 of 60 (1.7%, interval 0.3% to 8.9%) | -1.7 points, 95% interval -10.0 to +6.0 | 1 / 2 / 9 | 1.0000 | **not proven** |
| plain-sentence vs no-skill | complete reviews | 2 of 60 (3.3%, interval 0.9% to 11.4%) | 2 of 60 (3.3%, interval 0.9% to 11.4%) | 0.0 points, 95% interval -8.6 to +8.6 | 1 / 1 / 10 | 1.0000 | **held on these jobs** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| code-review-and-quality vs no-skill | planted defects found in percent | 61.39 | 61.11 | -0.5% | +2.9% | -0.7% | -11.2% to +9.7% | 6 / 5 / 1 | 1.0000 | 0 | not proven |
| code-review-and-quality vs no-skill | reports that are right in percent | 86.33 | 91.65 | +6.2% | +7.1% | +6.0% | +0.5% to +12.2% | 8 / 2 / 2 | 0.1094 | 0 | not proven |
| code-review-and-quality vs no-skill | cost in dollars | 0.15 | 0.1864 | +24.3% | +27.2% | +24.3% | +15.2% to +29.9% | 0 / 12 / 0 | 0.0005 | 0 | more expensive |
| code-review-and-quality vs no-skill | time waiting for the model in ms | 346,748 | 339,740 | -2.0% | -2.0% | -4.2% | -23.4% to +21.2% | 4 / 3 / 0 | 1.0000 | 5 | not proven |
| code-review-and-quality vs no-skill | right places that were called wrong in percent | 5.833 | 5 | -14.3% | 0.0% | -13.0% | -60.8% to +121.7% | 5 / 3 / 4 | 0.7266 | 0 | not asked |
| code-review-and-quality vs no-skill | remarks about style in percent | 5.508 | 6.395 | +16.1% | +7.7% | -4.3% | -62.8% to +34.8% | 3 / 6 / 3 | 0.5078 | 0 | not asked |
| code-review-and-quality vs no-skill | time waiting for the first token in ms | 44,584 | 45,059 | +1.1% | +17.5% | -0.2% | -81.7% to +22.9% | 2 / 5 / 0 | 0.4531 | 5 | not asked |
| code-review-and-quality vs no-skill | time of the model at work in ms | 302,112 | 294,531 | -2.5% | -1.8% | -4.5% | -23.1% to +23.9% | 4 / 3 / 0 | 1.0000 | 5 | not asked |
| code-review-and-quality vs no-skill | requests | 77.6 | 89.4 | +15.2% | +13.5% | +15.9% | +3.5% to +29.4% | 1 / 10 / 1 | 0.0117 | 0 | not asked |
| code-review-and-quality vs no-skill | tool calls | 67.8 | 81.8 | +20.6% | +23.5% | +22.0% | +4.9% to +37.4% | 1 / 10 / 1 | 0.0117 | 0 | not asked |
| code-review-and-quality vs no-skill | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| code-review-and-quality vs no-skill | steps | 77.6 | 89.4 | +15.2% | +13.5% | +15.9% | +3.5% to +29.4% | 1 / 10 / 1 | 0.0117 | 0 | not asked |
| code-review-and-quality vs no-skill | reasoning calls | 60 | 69.6 | +16.0% | +17.1% | +17.8% | +4.4% to +33.3% | 2 / 10 / 0 | 0.0386 | 0 | not asked |
| code-review-and-quality vs no-skill | fresh input tokens | 397,903 | 503,677 | +26.6% | +26.9% | +26.7% | +22.4% to +29.7% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| code-review-and-quality vs no-skill | cached input tokens | 1,723,410 | 2,659,539 | +54.3% | +53.8% | +55.4% | +31.9% to +81.0% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| code-review-and-quality vs no-skill | output tokens | 106,372 | 118,204 | +11.1% | +15.2% | +11.1% | -2.1% to +19.2% | 3 / 9 / 0 | 0.1460 | 0 | not asked |
| code-review-and-quality vs no-skill | thinking tokens | 74,526 | 81,607 | +9.5% | +15.7% | +9.8% | -9.8% to +19.0% | 3 / 9 / 0 | 0.1460 | 0 | not asked |
| code-review-and-quality vs no-skill | tokens from the cache in percent | 79.41 | 82.64 | +4.1% | +4.4% | +4.1% | +1.3% to +6.8% | 9 / 1 / 2 | 0.0215 | 0 | not asked |
| code-review-and-quality vs no-skill | tokens from the cache after the first request in percent | 89.65 | 92.56 | +3.2% | +3.1% | +3.3% | +2.2% to +4.7% | 11 / 0 / 1 | 0.0010 | 0 | not asked |
| code-review-and-quality vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| code-review-and-quality vs plain-sentence | planted defects found in percent | 62.78 | 61.11 | -2.7% | -5.1% | -2.1% | -10.8% to +10.6% | 4 / 7 / 1 | 0.5488 | 0 | not proven |
| code-review-and-quality vs plain-sentence | reports that are right in percent | 95.38 | 91.65 | -3.9% | -3.5% | -3.9% | -6.3% to -2.0% | 0 / 10 / 2 | 0.0020 | 0 | fewer reports that are right in percent |
| code-review-and-quality vs plain-sentence | cost in dollars | 0.1627 | 0.1864 | +14.6% | +13.2% | +14.7% | +11.1% to +22.5% | 0 / 12 / 0 | 0.0005 | 0 | more expensive |
| code-review-and-quality vs plain-sentence | time waiting for the model in ms | 327,234 | 339,740 | +3.8% | +2.3% | +1.4% | -13.7% to +20.9% | 3 / 4 / 0 | 1.0000 | 5 | not proven |
| code-review-and-quality vs plain-sentence | right places that were called wrong in percent | 0.8333 | 5 | +500.0% | +142.9% | +189.2% | +48.4% to +878.9% | 0 / 7 / 5 | 0.0156 | 0 | not asked |
| code-review-and-quality vs plain-sentence | remarks about style in percent | 0.2083 | 6.395 | +2969.7% | +199800.0% | +323.1% | +63.2% to +1759.5% | 0 / 8 / 4 | 0.0078 | 0 | not asked |
| code-review-and-quality vs plain-sentence | time waiting for the first token in ms | 50,909 | 45,059 | -11.5% | -15.8% | -13.8% | -28.1% to +7.4% | 5 / 2 / 0 | 0.4531 | 5 | not asked |
| code-review-and-quality vs plain-sentence | time of the model at work in ms | 276,099 | 294,531 | +6.7% | +4.4% | +4.3% | -10.7% to +24.3% | 3 / 4 / 0 | 1.0000 | 5 | not asked |
| code-review-and-quality vs plain-sentence | requests | 91 | 89.4 | -1.8% | -3.2% | -2.2% | -8.1% to +5.7% | 6 / 4 / 2 | 0.7539 | 0 | not asked |
| code-review-and-quality vs plain-sentence | tool calls | 79.6 | 81.8 | +2.8% | +4.5% | +1.9% | -6.9% to +10.3% | 5 / 7 / 0 | 0.7744 | 0 | not asked |
| code-review-and-quality vs plain-sentence | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| code-review-and-quality vs plain-sentence | steps | 91 | 89.4 | -1.8% | -3.2% | -2.2% | -8.1% to +5.7% | 6 / 4 / 2 | 0.7539 | 0 | not asked |
| code-review-and-quality vs plain-sentence | reasoning calls | 71 | 69.6 | -2.0% | -4.5% | -1.9% | -7.8% to +8.2% | 7 / 3 / 2 | 0.3438 | 0 | not asked |
| code-review-and-quality vs plain-sentence | fresh input tokens | 415,005 | 503,677 | +21.4% | +21.4% | +21.5% | +18.5% to +26.1% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| code-review-and-quality vs plain-sentence | cached input tokens | 2,175,265 | 2,659,539 | +22.3% | +18.5% | +21.1% | +12.6% to +34.7% | 0 / 11 / 1 | 0.0010 | 0 | not asked |
| code-review-and-quality vs plain-sentence | output tokens | 115,865 | 118,204 | +2.0% | +1.2% | +2.3% | -3.7% to +11.9% | 3 / 6 / 3 | 0.5078 | 0 | not asked |
| code-review-and-quality vs plain-sentence | thinking tokens | 75,618 | 81,607 | +7.9% | +12.0% | +8.9% | -2.8% to +20.9% | 3 / 9 / 0 | 0.1460 | 0 | not asked |
| code-review-and-quality vs plain-sentence | tokens from the cache in percent | 83.16 | 82.64 | -0.6% | -1.0% | -0.7% | -2.2% to +1.0% | 3 / 6 / 3 | 0.5078 | 0 | not asked |
| code-review-and-quality vs plain-sentence | tokens from the cache after the first request in percent | 91.24 | 92.56 | +1.4% | +1.1% | +1.4% | +0.7% to +2.5% | 6 / 0 / 6 | 0.0312 | 0 | not asked |
| code-review-and-quality vs plain-sentence | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| plain-sentence vs no-skill | planted defects found in percent | 61.39 | 62.78 | +2.3% | 0.0% | +1.4% | -6.7% to +11.3% | 5 / 4 / 3 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | reports that are right in percent | 86.33 | 95.38 | +10.5% | +10.4% | +10.4% | +4.5% to +16.2% | 11 / 1 / 0 | 0.0063 | 0 | more reports that are right in percent |
| plain-sentence vs no-skill | cost in dollars | 0.15 | 0.1627 | +8.5% | +10.2% | +8.3% | +1.8% to +13.4% | 3 / 9 / 0 | 0.1460 | 0 | not proven |
| plain-sentence vs no-skill | time waiting for the model in ms | 346,748 | 327,234 | -5.6% | -0.8% | -5.6% | -20.7% to +2.3% | 3 / 3 / 1 | 1.0000 | 5 | not proven |
| plain-sentence vs no-skill | right places that were called wrong in percent | 5.833 | 0.8333 | -85.7% | -50.0% | -64.2% | -87.9% to -30.0% | 7 / 0 / 5 | 0.0156 | 0 | not asked |
| plain-sentence vs no-skill | remarks about style in percent | 5.508 | 0.2083 | -96.2% | -100.0% | -81.5% | -96.5% to -48.3% | 9 / 0 / 3 | 0.0039 | 0 | not asked |
| plain-sentence vs no-skill | time waiting for the first token in ms | 44,584 | 50,909 | +14.2% | +21.4% | +15.1% | -22.6% to +35.0% | 1 / 6 / 0 | 0.1250 | 5 | not asked |
| plain-sentence vs no-skill | time of the model at work in ms | 302,112 | 276,099 | -8.6% | -2.3% | -8.5% | -50.6% to +0.2% | 5 / 1 / 1 | 0.2188 | 5 | not asked |
| plain-sentence vs no-skill | requests | 77.6 | 91 | +17.3% | +19.5% | +18.5% | +8.4% to +26.6% | 2 / 10 / 0 | 0.0386 | 0 | not asked |
| plain-sentence vs no-skill | tool calls | 67.8 | 79.6 | +17.4% | +22.6% | +19.8% | +5.0% to +31.3% | 2 / 10 / 0 | 0.0386 | 0 | not asked |
| plain-sentence vs no-skill | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| plain-sentence vs no-skill | steps | 77.6 | 91 | +17.3% | +19.5% | +18.5% | +8.4% to +26.6% | 2 / 10 / 0 | 0.0386 | 0 | not asked |
| plain-sentence vs no-skill | reasoning calls | 60 | 71 | +18.3% | +20.4% | +20.1% | +10.8% to +32.8% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| plain-sentence vs no-skill | fresh input tokens | 397,903 | 415,005 | +4.3% | +5.0% | +4.2% | +0.3% to +6.9% | 1 / 9 / 2 | 0.0215 | 0 | not asked |
| plain-sentence vs no-skill | cached input tokens | 1,723,410 | 2,175,265 | +26.2% | +31.0% | +28.8% | +10.8% to +41.3% | 2 / 10 / 0 | 0.0386 | 0 | not asked |
| plain-sentence vs no-skill | output tokens | 106,372 | 115,865 | +8.9% | +11.2% | +8.6% | -1.2% to +17.0% | 3 / 9 / 0 | 0.1460 | 0 | not asked |
| plain-sentence vs no-skill | thinking tokens | 74,526 | 75,618 | +1.5% | -1.5% | +0.8% | -7.6% to +10.0% | 6 / 5 / 1 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache in percent | 79.41 | 83.16 | +4.7% | +5.5% | +4.8% | +2.6% to +7.1% | 10 / 0 / 2 | 0.0020 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache after the first request in percent | 89.65 | 91.24 | +1.8% | +1.6% | +1.8% | +0.9% to +2.8% | 9 / 0 / 3 | 0.0039 | 0 | not asked |
| plain-sentence vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: code-review-and-quality vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| JavaScript | planted defects found in percent | 6 | 6 | 59.44 | 58.89 | -0.9% | 0.0% | -15.6% to +24.4% | not proven | not measured |
| JavaScript | reports that are right in percent | 6 | 6 | 84.71 | 91.32 | +7.8% | +7.6% | -11.5% to +19.6% | not proven | not measured |
| JavaScript | cost in dollars | 6 | 6 | 0.0753 | 0.0905 | +20.1% | +19.9% | +7.4% to +34.0% | more expensive | not measured |
| JavaScript | time waiting for the model in ms | 5 | 5 | 239,024 | 211,233 | -11.6% | -12.8% | too few items | too few to tell | not measured |
| JavaScript | right places that were called wrong in percent | 6 | 6 | 8.333 | 7.5 | -10.0% | +5.7% | -54.2% to no upper limit | not asked | not measured |
| JavaScript | remarks about style in percent | 6 | 6 | 5.909 | 8.628 | +46.0% | +27.6% | -61.6% to +90.3% | not asked | not measured |
| JavaScript | time waiting for the first token in ms | 5 | 5 | 29,862 | 27,915 | -6.5% | -6.0% | too few items | not asked | not measured |
| JavaScript | time of the model at work in ms | 5 | 5 | 209,128 | 183,227 | -12.4% | -13.4% | too few items | not asked | not measured |
| JavaScript | requests | 6 | 6 | 38.8 | 43.8 | +12.9% | +13.9% | -13.7% to +42.1% | not asked | not measured |
| JavaScript | tool calls | 6 | 6 | 33.8 | 40 | +18.3% | +20.2% | -19.3% to +57.6% | not asked | not measured |
| JavaScript | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| JavaScript | steps | 6 | 6 | 38.8 | 43.8 | +12.9% | +13.9% | -13.7% to +42.1% | not asked | not measured |
| JavaScript | reasoning calls | 6 | 6 | 28.8 | 34.2 | +18.7% | +20.2% | -16.4% to +53.6% | not asked | not measured |
| JavaScript | fresh input tokens | 6 | 6 | 197,361 | 246,471 | +24.9% | +24.9% | +16.7% to +32.3% | not asked | not measured |
| JavaScript | cached input tokens | 6 | 6 | 854,850 | 1,275,723 | +49.2% | +50.7% | +2.0% to +106.7% | not asked | not measured |
| JavaScript | output tokens | 6 | 6 | 54,663 | 56,942 | +4.2% | +3.6% | -9.0% to +21.4% | not asked | not measured |
| JavaScript | thinking tokens | 6 | 6 | 38,931 | 39,582 | +1.7% | +1.5% | -22.5% to +21.2% | not asked | not measured |
| JavaScript | tokens from the cache in percent | 6 | 6 | 79.21 | 82.31 | +3.9% | +4.0% | -3.6% to +9.3% | not asked | not measured |
| JavaScript | tokens from the cache after the first request in percent | 6 | 6 | 89.62 | 92.61 | +3.3% | +3.3% | +0.9% to +6.0% | not asked | not measured |
| JavaScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | planted defects found in percent | 6 | 6 | 63.33 | 63.33 | 0.0% | -1.4% | -29.8% to +9.9% | not proven | not measured |
| Go | reports that are right in percent | 6 | 6 | 87.94 | 91.97 | +4.6% | +4.6% | +0.9% to +10.5% | not proven | not measured |
| Go | cost in dollars | 6 | 6 | 0.0746 | 0.0959 | +28.5% | +28.9% | +18.9% to +32.8% | more expensive | not measured |
| Go | time waiting for the model in ms | 2 | 2 | 107,724 | 128,507 | +19.3% | +21.1% | too few items | too few to tell | not measured |
| Go | right places that were called wrong in percent | 6 | 6 | 3.333 | 2.5 | -25.0% | -28.6% | -94.5% to +256.8% | not asked | not measured |
| Go | remarks about style in percent | 6 | 6 | 5.106 | 4.162 | -18.5% | -28.3% | -100.0% to +23.3% | not asked | not measured |
| Go | time waiting for the first token in ms | 2 | 2 | 14,722 | 17,144 | +16.5% | +15.9% | too few items | not asked | not measured |
| Go | time of the model at work in ms | 2 | 2 | 92,984 | 111,304 | +19.7% | +22.0% | too few items | not asked | not measured |
| Go | requests | 6 | 6 | 38.8 | 45.6 | +17.5% | +17.9% | +6.4% to +56.6% | not asked | not measured |
| Go | tool calls | 6 | 6 | 34 | 41.8 | +22.9% | +23.9% | +16.4% to +39.8% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | steps | 6 | 6 | 38.8 | 45.6 | +17.5% | +17.9% | +6.4% to +56.6% | not asked | not measured |
| Go | reasoning calls | 6 | 6 | 31.2 | 35.4 | +13.5% | +15.4% | +4.0% to +25.7% | not asked | not measured |
| Go | fresh input tokens | 6 | 6 | 200,541 | 257,206 | +28.3% | +28.5% | +25.9% to +33.8% | not asked | not measured |
| Go | cached input tokens | 6 | 6 | 868,560 | 1,383,816 | +59.3% | +60.3% | +38.4% to +111.4% | not asked | not measured |
| Go | output tokens | 6 | 6 | 51,709 | 61,263 | +18.5% | +19.3% | +12.1% to +28.5% | not asked | not measured |
| Go | thinking tokens | 6 | 6 | 35,595 | 42,025 | +18.1% | +18.9% | +9.3% to +26.5% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 79.6 | 82.97 | +4.2% | +4.3% | +0.9% to +8.2% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 89.68 | 92.51 | +3.2% | +3.2% | +1.9% to +5.6% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## By group: code-review-and-quality vs plain-sentence

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| JavaScript | planted defects found in percent | 6 | 6 | 62.78 | 58.89 | -6.2% | -4.7% | -18.6% to +26.8% | not proven | not measured |
| JavaScript | reports that are right in percent | 6 | 6 | 94.77 | 91.32 | -3.6% | -3.6% | -5.4% to -1.2% | fewer reports that are right in percent | not measured |
| JavaScript | cost in dollars | 6 | 6 | 0.0778 | 0.0905 | +16.4% | +16.3% | +8.9% to +37.4% | more expensive | not measured |
| JavaScript | time waiting for the model in ms | 5 | 5 | 218,736 | 211,233 | -3.4% | -5.3% | too few items | too few to tell | not measured |
| JavaScript | right places that were called wrong in percent | 6 | 6 | 0.8333 | 7.5 | +800.0% | +600.0% | +138.1% to no upper limit | not asked | not measured |
| JavaScript | remarks about style in percent | 6 | 6 | 0.4167 | 8.628 | +1970.8% | +1840.0% | +820.0% to no upper limit | not asked | not measured |
| JavaScript | time waiting for the first token in ms | 5 | 5 | 33,756 | 27,915 | -17.3% | -18.7% | too few items | not asked | not measured |
| JavaScript | time of the model at work in ms | 5 | 5 | 184,892 | 183,227 | -0.9% | -2.8% | too few items | not asked | not measured |
| JavaScript | requests | 6 | 6 | 44.4 | 43.8 | -1.4% | -1.7% | -14.0% to +7.7% | not asked | not measured |
| JavaScript | tool calls | 6 | 6 | 38.4 | 40 | +4.2% | +3.3% | -29.5% to +17.2% | not asked | not measured |
| JavaScript | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| JavaScript | steps | 6 | 6 | 44.4 | 43.8 | -1.4% | -1.7% | -14.0% to +7.7% | not asked | not measured |
| JavaScript | reasoning calls | 6 | 6 | 34 | 34.2 | +0.6% | +0.4% | -10.4% to +40.9% | not asked | not measured |
| JavaScript | fresh input tokens | 6 | 6 | 200,421 | 246,471 | +23.0% | +23.0% | +18.3% to +34.0% | not asked | not measured |
| JavaScript | cached input tokens | 6 | 6 | 1,028,784 | 1,275,723 | +24.0% | +23.0% | +8.1% to +46.3% | not asked | not measured |
| JavaScript | output tokens | 6 | 6 | 54,791 | 56,942 | +3.9% | +3.7% | -7.8% to +36.0% | not asked | not measured |
| JavaScript | thinking tokens | 6 | 6 | 36,912 | 39,582 | +7.2% | +7.6% | -13.0% to +32.2% | not asked | not measured |
| JavaScript | tokens from the cache in percent | 6 | 6 | 83.08 | 82.31 | -0.9% | -0.9% | -5.4% to +0.8% | not asked | not measured |
| JavaScript | tokens from the cache after the first request in percent | 6 | 6 | 91.43 | 92.61 | +1.3% | +1.3% | +0.1% to +2.7% | not asked | not measured |
| JavaScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | planted defects found in percent | 6 | 6 | 62.78 | 63.33 | +0.9% | +0.6% | -12.4% to +25.8% | not proven | not measured |
| Go | reports that are right in percent | 6 | 6 | 96 | 91.97 | -4.2% | -4.2% | -11.0% to +0.3% | not proven | not measured |
| Go | cost in dollars | 6 | 6 | 0.0849 | 0.0959 | +12.9% | +13.2% | +6.1% to +16.5% | more expensive | not measured |
| Go | time waiting for the model in ms | 2 | 2 | 108,498 | 128,507 | +18.4% | +20.5% | too few items | too few to tell | not measured |
| Go | right places that were called wrong in percent | 6 | 6 | 0.8333 | 2.5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 6 jobs have any) | not measured |
| Go | remarks about style in percent | 6 | 6 | 0 | 4.162 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 6 jobs have any) | not measured |
| Go | time waiting for the first token in ms | 2 | 2 | 17,153 | 17,144 | -0.1% | -0.2% | too few items | not asked | not measured |
| Go | time of the model at work in ms | 2 | 2 | 91,207 | 111,304 | +22.0% | +24.5% | too few items | not asked | not measured |
| Go | requests | 6 | 6 | 46.6 | 45.6 | -2.1% | -2.7% | -11.4% to +48.7% | not asked | not measured |
| Go | tool calls | 6 | 6 | 41.2 | 41.8 | +1.5% | +0.5% | -10.2% to +19.8% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | steps | 6 | 6 | 46.6 | 45.6 | -2.1% | -2.7% | -11.4% to +48.7% | not asked | not measured |
| Go | reasoning calls | 6 | 6 | 37 | 35.4 | -4.3% | -4.2% | -13.0% to +4.1% | not asked | not measured |
| Go | fresh input tokens | 6 | 6 | 214,584 | 257,206 | +19.9% | +20.0% | +14.2% to +25.7% | not asked | not measured |
| Go | cached input tokens | 6 | 6 | 1,146,480 | 1,383,816 | +20.7% | +19.3% | +8.0% to +71.7% | not asked | not measured |
| Go | output tokens | 6 | 6 | 61,073 | 61,263 | +0.3% | +0.9% | -12.6% to +5.9% | not asked | not measured |
| Go | thinking tokens | 6 | 6 | 38,706 | 42,025 | +8.6% | +10.2% | -12.8% to +23.2% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 83.24 | 82.97 | -0.3% | -0.4% | -2.6% to +6.9% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 91.05 | 92.51 | +1.6% | +1.6% | +0.3% to +4.9% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## By group: plain-sentence vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| JavaScript | planted defects found in percent | 6 | 6 | 59.44 | 62.78 | +5.6% | +5.0% | -12.3% to +19.1% | not proven | not measured |
| JavaScript | reports that are right in percent | 6 | 6 | 84.71 | 94.77 | +11.9% | +11.6% | -6.9% to +24.0% | not proven | not measured |
| JavaScript | cost in dollars | 6 | 6 | 0.0753 | 0.0778 | +3.2% | +3.1% | -4.8% to +10.0% | not proven | not measured |
| JavaScript | time waiting for the model in ms | 5 | 5 | 239,024 | 218,736 | -8.5% | -7.9% | too few items | too few to tell | not measured |
| JavaScript | right places that were called wrong in percent | 6 | 6 | 8.333 | 0.8333 | -90.0% | -71.4% | -100.0% to +12.6% | not asked | not measured |
| JavaScript | remarks about style in percent | 6 | 6 | 5.909 | 0.4167 | -92.9% | -93.4% | -100.0% to -85.8% | not asked | not measured |
| JavaScript | time waiting for the first token in ms | 5 | 5 | 29,862 | 33,756 | +13.0% | +14.6% | too few items | not asked | not measured |
| JavaScript | time of the model at work in ms | 5 | 5 | 209,128 | 184,892 | -11.6% | -10.9% | too few items | not asked | not measured |
| JavaScript | requests | 6 | 6 | 38.8 | 44.4 | +14.4% | +15.9% | -6.8% to +35.5% | not asked | not measured |
| JavaScript | tool calls | 6 | 6 | 33.8 | 38.4 | +13.6% | +16.5% | -18.3% to +42.7% | not asked | not measured |
| JavaScript | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| JavaScript | steps | 6 | 6 | 38.8 | 44.4 | +14.4% | +15.9% | -6.8% to +35.5% | not asked | not measured |
| JavaScript | reasoning calls | 6 | 6 | 28.8 | 34 | +18.1% | +19.8% | +1.8% to +52.0% | not asked | not measured |
| JavaScript | fresh input tokens | 6 | 6 | 197,361 | 200,421 | +1.6% | +1.5% | -5.1% to +5.7% | not asked | not measured |
| JavaScript | cached input tokens | 6 | 6 | 854,850 | 1,028,784 | +20.3% | +23.2% | -18.7% to +50.9% | not asked | not measured |
| JavaScript | output tokens | 6 | 6 | 54,663 | 54,791 | +0.2% | -0.2% | -12.8% to +11.8% | not asked | not measured |
| JavaScript | thinking tokens | 6 | 6 | 38,931 | 36,912 | -5.2% | -5.7% | -18.0% to +7.3% | not asked | not measured |
| JavaScript | tokens from the cache in percent | 6 | 6 | 79.21 | 83.08 | +4.9% | +5.0% | -1.0% to +9.8% | not asked | not measured |
| JavaScript | tokens from the cache after the first request in percent | 6 | 6 | 89.62 | 91.43 | +2.0% | +2.0% | 0.0% to +4.0% | not asked | not measured |
| JavaScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | planted defects found in percent | 6 | 6 | 63.33 | 62.78 | -0.9% | -2.1% | -10.4% to +15.9% | not proven | not measured |
| Go | reports that are right in percent | 6 | 6 | 87.94 | 96 | +9.2% | +9.2% | +5.7% to +12.8% | more reports that are right in percent | not measured |
| Go | cost in dollars | 6 | 6 | 0.0746 | 0.0849 | +13.8% | +13.9% | +8.2% to +20.4% | more expensive | not measured |
| Go | time waiting for the model in ms | 2 | 2 | 107,724 | 108,498 | +0.7% | +0.5% | too few items | too few to tell | not measured |
| Go | right places that were called wrong in percent | 6 | 6 | 3.333 | 0.8333 | -75.0% | -56.0% | -100.0% to -3.1% | not asked | not measured |
| Go | remarks about style in percent | 6 | 6 | 5.106 | 0 | -100.0% | -66.7% | -97.3% to -10.0% | not asked | not measured |
| Go | time waiting for the first token in ms | 2 | 2 | 14,722 | 17,153 | +16.5% | +16.2% | too few items | not asked | not measured |
| Go | time of the model at work in ms | 2 | 2 | 92,984 | 91,207 | -1.9% | -2.0% | too few items | not asked | not measured |
| Go | requests | 6 | 6 | 38.8 | 46.6 | +20.1% | +21.2% | +10.5% to +31.0% | not asked | not measured |
| Go | tool calls | 6 | 6 | 34 | 41.2 | +21.2% | +23.2% | +4.6% to +38.2% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | steps | 6 | 6 | 38.8 | 46.6 | +20.1% | +21.2% | +10.5% to +31.0% | not asked | not measured |
| Go | reasoning calls | 6 | 6 | 31.2 | 37 | +18.6% | +20.5% | +9.2% to +33.1% | not asked | not measured |
| Go | fresh input tokens | 6 | 6 | 200,541 | 214,584 | +7.0% | +7.0% | -1.9% to +9.4% | not asked | not measured |
| Go | cached input tokens | 6 | 6 | 868,560 | 1,146,480 | +32.0% | +34.6% | +21.0% to +55.5% | not asked | not measured |
| Go | output tokens | 6 | 6 | 51,709 | 61,073 | +18.1% | +18.2% | +9.1% to +29.2% | not asked | not measured |
| Go | thinking tokens | 6 | 6 | 35,595 | 38,706 | +8.7% | +7.8% | -3.1% to +27.8% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 79.6 | 83.24 | +4.6% | +4.7% | +1.9% to +7.8% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 89.68 | 91.05 | +1.5% | +1.5% | +0.6% to +2.7% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## Every item: planted defects found in percent

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 53.3333 | 60 | 56.6667 |
| `bigcache-loader` | 60 | 56.6667 | 66.6667 |
| `chi-response-cache` | 50 | 43.3333 | 36.6667 |
| `commander-config` | 60 | 60 | 50 |
| `content-type-multipart` | 53.3333 | 43.3333 | 56.6667 |
| `csrf-sessions` | 76.6667 | 83.3333 | 63.3333 |
| `mux-rate-limit` | 73.3333 | 73.3333 | 70 |
| `pflag-environment` | 60 | 73.3333 | 66.6667 |
| `picocolors-markup` | 46.6667 | 60 | 63.3333 |
| `process-warning-collect` | 66.6667 | 70 | 63.3333 |
| `toml-store` | 56.6667 | 50 | 60 |
| `uuid-short` | 80 | 80 | 80 |

## Every item: reports that are right in percent

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 80 | 96.6667 | 91.6667 |
| `bigcache-loader` | 88.4524 | 100 | 97.1429 |
| `chi-response-cache` | 90.6667 | 100 | 91.4286 |
| `commander-config` | 84.6429 | 100 | 95 |
| `content-type-multipart` | 82 | 75.2857 | 73.1645 |
| `csrf-sessions` | 87.3993 | 96.6667 | 95.5556 |
| `mux-rate-limit` | 79.5556 | 86 | 86.4762 |
| `pflag-environment` | 83.3333 | 93.3036 | 84.1071 |
| `picocolors-markup` | 96.4286 | 100 | 94.375 |
| `process-warning-collect` | 77.7778 | 100 | 98.1818 |
| `toml-store` | 94.697 | 100 | 100 |
| `uuid-short` | 90.9524 | 96.6667 | 92.6667 |

## Every item: cost in dollars

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 0.0121178 | 0.0133489 | 0.0150703 |
| `bigcache-loader` | 0.0147347 | 0.0155403 | 0.01808 |
| `chi-response-cache` | 0.0127241 | 0.015609 | 0.0166763 |
| `commander-config` | 0.0121486 | 0.0118819 | 0.0166055 |
| `content-type-multipart` | 0.0121866 | 0.0134352 | 0.0158609 |
| `csrf-sessions` | 0.0143645 | 0.0141607 | 0.0159393 |
| `mux-rate-limit` | 0.0137063 | 0.0153573 | 0.0169673 |
| `pflag-environment` | 0.0100767 | 0.0117935 | 0.0135286 |
| `picocolors-markup` | 0.0124131 | 0.0136437 | 0.0143179 |
| `process-warning-collect` | 0.0121139 | 0.0112883 | 0.0127194 |
| `toml-store` | 0.010058 | 0.0112531 | 0.0132127 |
| `uuid-short` | 0.0133407 | 0.0153557 | 0.0174367 |

## Every item: time waiting for the model in ms

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 33,804 | 35,568 | 33,121 |
| `bigcache-loader` | 43,614 | 43,281 | 59,147 |
| `chi-response-cache` | no data | no data | no data |
| `commander-config` | 57,757 | 44,178 | 45,182 |
| `content-type-multipart` | 53,357 | 54,813 | 62,576 |
| `csrf-sessions` | 46,251 | 40,315 | 36,751 |
| `mux-rate-limit` | no data | no data | no data |
| `pflag-environment` | no data | no data | no data |
| `picocolors-markup` | no data | no data | no data |
| `process-warning-collect` | 47,855 | 43,862 | 33,602 |
| `toml-store` | no data | no data | no data |
| `uuid-short` | 64,111 | 65,217 | 69,360 |

## Every item: right places that were called wrong in percent

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 15 | 0 | 10 |
| `bigcache-loader` | 0 | 0 | 0 |
| `chi-response-cache` | 0 | 0 | 0 |
| `commander-config` | 15 | 0 | 5 |
| `content-type-multipart` | 10 | 5 | 15 |
| `csrf-sessions` | 0 | 0 | 10 |
| `mux-rate-limit` | 5 | 0 | 0 |
| `pflag-environment` | 0 | 0 | 5 |
| `picocolors-markup` | 0 | 0 | 0 |
| `process-warning-collect` | 10 | 0 | 5 |
| `toml-store` | 5 | 0 | 0 |
| `uuid-short` | 10 | 5 | 10 |

## Every item: remarks about style in percent

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 5 | 0 | 2.22222 |
| `bigcache-loader` | 2.5 | 0 | 0 |
| `chi-response-cache` | 4.31818 | 0 | 5.35714 |
| `commander-config` | 4.19048 | 2.5 | 6 |
| `content-type-multipart` | 5.33333 | 0 | 6.19048 |
| `csrf-sessions` | 7.92857 | 0 | 12.6667 |
| `mux-rate-limit` | 0 | 0 | 0 |
| `pflag-environment` | 23.8182 | 0 | 19.6154 |
| `picocolors-markup` | 7.67045 | 0 | 12.5 |
| `process-warning-collect` | 5.33333 | 0 | 12.1905 |
| `toml-store` | 0 | 0 | 0 |
| `uuid-short` | 0 | 0 | 0 |

## Every item: time waiting for the first token in ms

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 5,956 | 7,230 | 5,680 |
| `bigcache-loader` | 7,528 | 7,942 | 9,389 |
| `chi-response-cache` | no data | no data | no data |
| `commander-config` | 4,941 | 6,446 | 5,804 |
| `content-type-multipart` | 5,721 | 6,729 | 6,992 |
| `csrf-sessions` | 4,937 | 7,571 | 5,849 |
| `mux-rate-limit` | no data | no data | no data |
| `pflag-environment` | no data | no data | no data |
| `picocolors-markup` | no data | no data | no data |
| `process-warning-collect` | 8,307 | 5,779 | 3,589 |
| `toml-store` | no data | no data | no data |
| `uuid-short` | 7,194 | 9,211 | 7,755 |

## Every item: time of the model at work in ms

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 27,976 | 28,432 | 27,470 |
| `bigcache-loader` | 36,124 | 35,281 | 49,817 |
| `chi-response-cache` | no data | no data | no data |
| `commander-config` | 52,774 | 37,730 | 39,373 |
| `content-type-multipart` | 47,574 | 48,013 | 55,501 |
| `csrf-sessions` | 41,299 | 32,705 | 30,880 |
| `mux-rate-limit` | no data | no data | no data |
| `pflag-environment` | no data | no data | no data |
| `picocolors-markup` | no data | no data | no data |
| `process-warning-collect` | 39,505 | 38,013 | 30,004 |
| `toml-store` | no data | no data | no data |
| `uuid-short` | 56,860 | 55,926 | 61,487 |

## Every item: requests

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 6.8 | 8 | 7.4 |
| `bigcache-loader` | 8.4 | 9.4 | 8.8 |
| `chi-response-cache` | 5.4 | 7.2 | 8 |
| `commander-config` | 5.4 | 7 | 8 |
| `content-type-multipart` | 6 | 7.2 | 7.2 |
| `csrf-sessions` | 8.2 | 8 | 8.2 |
| `mux-rate-limit` | 7.4 | 8.8 | 7.8 |
| `pflag-environment` | 5 | 6.4 | 5.8 |
| `picocolors-markup` | 5 | 7 | 7 |
| `process-warning-collect` | 7.4 | 7.2 | 6 |
| `toml-store` | 5.4 | 6.8 | 6 |
| `uuid-short` | 7.2 | 8 | 9.2 |

## Every item: tool calls

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 5.8 | 7 | 6.4 |
| `bigcache-loader` | 7.6 | 8.4 | 8.6 |
| `chi-response-cache` | 4.8 | 6.2 | 7 |
| `commander-config` | 4.4 | 6 | 7.2 |
| `content-type-multipart` | 5 | 6.2 | 7 |
| `csrf-sessions` | 8 | 7 | 8 |
| `mux-rate-limit` | 6.6 | 8 | 7.6 |
| `pflag-environment` | 4 | 5.6 | 5 |
| `picocolors-markup` | 4 | 6 | 6.4 |
| `process-warning-collect` | 6.6 | 6.2 | 5 |
| `toml-store` | 4.4 | 6 | 5.4 |
| `uuid-short` | 6.6 | 7 | 8.2 |

## Every item: commands that asked the internet

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 0 | 0 | 0 |
| `bigcache-loader` | 0 | 0 | 0 |
| `chi-response-cache` | 0 | 0 | 0 |
| `commander-config` | 0 | 0 | 0 |
| `content-type-multipart` | 0 | 0 | 0 |
| `csrf-sessions` | 0 | 0 | 0 |
| `mux-rate-limit` | 0 | 0 | 0 |
| `pflag-environment` | 0 | 0 | 0 |
| `picocolors-markup` | 0 | 0 | 0 |
| `process-warning-collect` | 0 | 0 | 0 |
| `toml-store` | 0 | 0 | 0 |
| `uuid-short` | 0 | 0 | 0 |

## Every item: steps

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 6.8 | 8 | 7.4 |
| `bigcache-loader` | 8.4 | 9.4 | 8.8 |
| `chi-response-cache` | 5.4 | 7.2 | 8 |
| `commander-config` | 5.4 | 7 | 8 |
| `content-type-multipart` | 6 | 7.2 | 7.2 |
| `csrf-sessions` | 8.2 | 8 | 8.2 |
| `mux-rate-limit` | 7.4 | 8.8 | 7.8 |
| `pflag-environment` | 5 | 6.4 | 5.8 |
| `picocolors-markup` | 5 | 7 | 7 |
| `process-warning-collect` | 7.4 | 7.2 | 6 |
| `toml-store` | 5.4 | 6.8 | 6 |
| `uuid-short` | 7.2 | 8 | 9.2 |

## Every item: reasoning calls

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 5.4 | 6.2 | 6 |
| `bigcache-loader` | 7.2 | 7.4 | 7.4 |
| `chi-response-cache` | 4.4 | 5.2 | 5.6 |
| `commander-config` | 3.8 | 5 | 6 |
| `content-type-multipart` | 4.4 | 5.4 | 6.4 |
| `csrf-sessions` | 5.8 | 6 | 5.6 |
| `mux-rate-limit` | 6.2 | 7.6 | 6.6 |
| `pflag-environment` | 3.4 | 4.8 | 4.2 |
| `picocolors-markup` | 3.6 | 5.8 | 5.4 |
| `process-warning-collect` | 5.8 | 5.6 | 4.8 |
| `toml-store` | 4 | 5 | 5 |
| `uuid-short` | 6 | 7 | 6.6 |

## Every item: fresh input tokens

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 33,685 | 35,252 | 42,586 |
| `bigcache-loader` | 38,268 | 38,851 | 48,735 |
| `chi-response-cache` | 34,758 | 38,185 | 43,756 |
| `commander-config` | 31,599 | 31,386 | 42,595 |
| `content-type-multipart` | 31,381 | 32,672 | 40,729 |
| `csrf-sessions` | 36,645 | 36,902 | 43,926 |
| `mux-rate-limit` | 33,812 | 36,605 | 43,351 |
| `pflag-environment` | 28,844 | 31,211 | 38,058 |
| `picocolors-markup` | 31,080 | 33,300 | 38,671 |
| `process-warning-collect` | 32,973 | 30,909 | 37,964 |
| `toml-store` | 28,869 | 30,393 | 38,049 |
| `uuid-short` | 35,989 | 39,339 | 45,256 |

## Every item: cached input tokens

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 150,819 | 199,730 | 224,099 |
| `bigcache-loader` | 214,423 | 250,556 | 288,213 |
| `chi-response-cache` | 117,720 | 188,038 | 255,700 |
| `commander-config` | 106,898 | 156,104 | 248,312 |
| `content-type-multipart` | 125,912 | 163,064 | 198,994 |
| `csrf-sessions` | 201,180 | 194,949 | 252,979 |
| `mux-rate-limit` | 169,913 | 219,262 | 233,642 |
| `pflag-environment` | 91,419 | 133,106 | 149,351 |
| `picocolors-markup` | 100,448 | 158,002 | 193,863 |
| `process-warning-collect` | 169,593 | 156,936 | 157,476 |
| `toml-store` | 104,402 | 143,365 | 156,190 |
| `uuid-short` | 170,683 | 212,154 | 300,720 |

## Every item: output tokens

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 7,748 | 8,606 | 8,627 |
| `bigcache-loader` | 9,877 | 10,533 | 10,905 |
| `chi-response-cache` | 9,193 | 12,186 | 10,739 |
| `commander-config` | 9,522 | 8,090 | 11,210 |
| `content-type-multipart` | 9,305 | 10,543 | 11,453 |
| `csrf-sessions` | 10,051 | 9,665 | 9,252 |
| `mux-rate-limit` | 10,492 | 11,691 | 11,924 |
| `pflag-environment` | 6,789 | 8,443 | 8,849 |
| `picocolors-markup` | 10,387 | 10,810 | 9,293 |
| `process-warning-collect` | 7,650 | 7,077 | 7,106 |
| `toml-store` | 6,482 | 7,484 | 8,084 |
| `uuid-short` | 8,875 | 10,736 | 10,760 |

## Every item: thinking tokens

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 5,103 | 5,185 | 5,943 |
| `bigcache-loader` | 6,567 | 6,548 | 7,370 |
| `chi-response-cache` | 7,053 | 8,812 | 7,711 |
| `commander-config` | 7,001 | 5,366 | 8,046 |
| `content-type-multipart` | 6,766 | 7,648 | 8,527 |
| `csrf-sessions` | 6,824 | 6,181 | 5,866 |
| `mux-rate-limit` | 6,972 | 6,738 | 8,136 |
| `pflag-environment` | 4,639 | 5,140 | 5,912 |
| `picocolors-markup` | 8,414 | 8,161 | 6,520 |
| `process-warning-collect` | 4,822 | 4,371 | 4,681 |
| `toml-store` | 4,602 | 4,474 | 5,796 |
| `uuid-short` | 5,763 | 6,994 | 7,099 |

## Every item: tokens from the cache in percent

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 79.7827 | 84.5629 | 83.2562 |
| `bigcache-loader` | 84.6257 | 86.4111 | 85.1681 |
| `chi-response-cache` | 76.7749 | 81.5286 | 84.5143 |
| `commander-config` | 74.9215 | 82.7252 | 82.5606 |
| `content-type-multipart` | 78.8136 | 82.685 | 82.228 |
| `csrf-sessions` | 84.0735 | 83.5406 | 84.7764 |
| `mux-rate-limit` | 82.7844 | 85.2336 | 83.8921 |
| `pflag-environment` | 74.9254 | 80.1665 | 78.597 |
| `picocolors-markup` | 75.216 | 81.8471 | 82.3738 |
| `process-warning-collect` | 82.4446 | 83.1208 | 78.6637 |
| `toml-store` | 76.0967 | 82.3762 | 79.6121 |
| `uuid-short` | 82.4044 | 83.7319 | 86.0344 |

## Every item: tokens from the cache after the first request in percent

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 89.2501 | 91.7232 | 92.5496 |
| `bigcache-loader` | 91.2233 | 92.1464 | 92.3217 |
| `chi-response-cache` | 87.2545 | 89.2824 | 93.0035 |
| `commander-config` | 87.5974 | 91.8962 | 92.5309 |
| `content-type-multipart` | 90.1158 | 91.3467 | 92.6028 |
| `csrf-sessions` | 91.4239 | 90.5931 | 92.9433 |
| `mux-rate-limit` | 91.0917 | 91.964 | 92.7957 |
| `pflag-environment` | 88.7713 | 90.3517 | 91.6325 |
| `picocolors-markup` | 88.1405 | 90.8528 | 93.212 |
| `process-warning-collect` | 91.2119 | 92.1538 | 91.7918 |
| `toml-store` | 89.4258 | 91.8879 | 92.0501 |
| `uuid-short` | 90.2972 | 90.6537 | 93.2373 |

## Every item: cache breaks

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 0 | 0 | 0 |
| `bigcache-loader` | 0 | 0 | 0 |
| `chi-response-cache` | 0 | 0 | 0 |
| `commander-config` | 0 | 0 | 0 |
| `content-type-multipart` | 0 | 0 | 0 |
| `csrf-sessions` | 0 | 0 | 0 |
| `mux-rate-limit` | 0 | 0 | 0 |
| `pflag-environment` | 0 | 0 | 0 |
| `picocolors-markup` | 0 | 0 | 0 |
| `process-warning-collect` | 0 | 0 | 0 |
| `toml-store` | 0 | 0 | 0 |
| `uuid-short` | 0 | 0 | 0 |

## Every item: complete reviews

| Item | no-skill | plain-sentence | code-review-and-quality |
|---|---|---|---|
| `argparse-types` | 0 of 5 | 0 of 5 | 0 of 5 |
| `bigcache-loader` | 0 of 5 | 0 of 5 | 0 of 5 |
| `chi-response-cache` | 0 of 5 | 0 of 5 | 0 of 5 |
| `commander-config` | 0 of 5 | 0 of 5 | 0 of 5 |
| `content-type-multipart` | 0 of 5 | 0 of 5 | 0 of 5 |
| `csrf-sessions` | 1 of 5 | 1 of 5 | 0 of 5 |
| `mux-rate-limit` | 0 of 5 | 0 of 5 | 0 of 5 |
| `pflag-environment` | 0 of 5 | 0 of 5 | 0 of 5 |
| `picocolors-markup` | 0 of 5 | 1 of 5 | 0 of 5 |
| `process-warning-collect` | 1 of 5 | 0 of 5 | 0 of 5 |
| `toml-store` | 0 of 5 | 0 of 5 | 0 of 5 |
| `uuid-short` | 0 of 5 | 0 of 5 | 1 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
