# Rewriting texts that a model wrote, with the skill unslop

**The idea.** Give the agent a text that a model wrote and ask for a better one: with the request alone, with one plain sentence after the request, and with the skill unslop, which the person starts by its name.

**Question.** Does the skill unslop take more of the words that models overuse out of a text than the request alone, or than one plain sentence, and does the text keep every fact?

**This test claims no saving.** The case asks how many overused words are left in a text. That is a share of its words, and less of it is no saving.

## How this test is built

|  |  |
|---|---|
| **Test** | Skills for agents |
| **Jobs** | 12 jobs with letters, notices, reports, pages and the comments of a package, each in five wordings |
| **Why each item counts on its own** | each item is another text about another subject |
| **Runs** | 1 per job and side, 36 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | The words left are counted only in texts that kept every fact; a text that lost one counts as if no word had been taken out. A job is right when every fact is still there, nothing was added, and at least half of the overused words are gone. |
| **Who judges** | a program without a model: it looks for every fact of the old text in the new one, and for names and numbers that are new, and it counts the words of a published list of words that models use too often |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twelve jobs in English with invented people and places, one agent, one model and one effort. A model wrote the texts for this test from lists of facts. Nobody judged whether a text has a voice or whether a reader likes it. The counted words are the 301 of a study about scientific abstracts. The twelve texts hold 452 of them in 8,495 words, so there is much to take out. Some are ordinary words, such as across and holds, so a good text can keep a few. Words inside a sentence that somebody said do not count. The program looks for each fact in many ways of saying it, and it can miss one that is said in a very unusual way; that text then counts as if no word had been taken out. Two AI models who did not know the sides read 82 of the 1,686 facts in the 36 texts of the first part. The program was wrong about 4 of the 5 that it had called lost and about none of the 77 others that they read, of 1,681; the four checks were repaired, and all texts were judged again. In 2 of the 36 texts both found something new, which the program sees only when it is a name or a number. The skill is one of many in a plugin, and only its own file was installed. Version tested: the file of commit 200f83121db3. |
| **Provisional** | first part, 12 of 60 pairs |

## Scoreboard

| Side | Quality | overused words left in percent | overused words left in percent, typical change | facts kept and nothing added in percent | facts kept and nothing added in percent, typical change | cost in dollars | cost in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | requests | requests, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | overused words taken out, whatever was lost, in percent | overused words taken out, whatever was lost, in percent, typical change | dashes, emoji and other marks taken out in percent | dashes, emoji and other marks taken out in percent, typical change | total time in ms | total time in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | time in tools in ms | time in tools in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | time to the first answer in ms | time to the first answer in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-skill (the reference) | right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%) | 33.2683 | the reference | 1,200 | the reference | 1.3511 | the reference | 180,014 | the reference | 41 | the reference | 259,313 | the reference | 544,720 | the reference | 25,957 | the reference | 5,303 | the reference | 1,167 | the reference | 950.833 | the reference | 231,312 | the reference | 39,747 | the reference | 140,503 | the reference | 44,511 | the reference | 6,551 | the reference | 212,757 | the reference | 41 | the reference | 29 | the reference | 0 | the reference | 23 | the reference | 802.265 | the reference | 1,105 | the reference | 0 | the reference |
| plain-sentence | right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%) | 33.5808 | 0.0% (-6.5% to +7.0%) | 1,200 | 0.0% (0.0% to 0.0%) | 1.3664 | +1.1% (-0.9% to +3.9%) | 188,192 | +5.3% (-0.4% to +17.5%) | 41 | -0.5% (-6.9% to +5.2%) | 259,471 | 0.0% (-2.1% to +1.4%) | 540,622 | -1.4% (-51.0% to +7.0%) | 27,465 | +7.1% (+1.3% to +20.3%) | 6,757 | +12.3% (-49.2% to +57.5%) | 1,166 | 0.0% (-0.4% to +0.3%) | 963.333 | +2.4% (-0.7% to +4.9%) | 240,459 | +5.0% (-0.3% to +18.5%) | 38,455 | -4.0% (-20.4% to +15.2%) | 149,739 | +5.9% (-1.7% to +17.1%) | 45,818 | -6.2% (-34.8% to +37.2%) | 6,447 | -2.1% (-11.8% to +4.4%) | 240,162 | +16.0% (-0.3% to +370.8%) | 41 | -0.5% (-6.9% to +5.2%) | 29 | -0.9% (-9.7% to +6.7%) | 0 | none in most jobs | 22 | -15.4% (-62.5% to +12.1%) | 797.408 | -0.7% (-6.4% to +1.6%) | 1,103 | -0.2% (-1.4% to +0.7%) | 0 | none in most jobs |
| unslop | right answer: 11 of 12 (91.7%, interval 64.6% to 98.5%) | 50.2679 | -20.7% (-69.6% to +28.1%) | 1,199 | -0.1% (-0.3% to 0.0%) | 1.4258 | +5.8% (+0.9% to +9.5%) | 183,386 | +4.9% (-7.1% to +14.6%) | 41 | +0.5% (-8.8% to +12.9%) | 276,477 | +6.5% (+4.4% to +9.6%) | 570,606 | +6.5% (-9.5% to +25.5%) | 26,298 | +4.8% (-6.9% to +13.3%) | 6,720 | +37.3% (+6.9% to +71.3%) | 1,175 | +0.7% (-0.9% to +3.2%) | 1,150 | +28.6% (+4.6% to +74.4%) | 237,654 | +3.4% (-7.6% to +12.2%) | 36,224 | -7.7% (-24.1% to +9.2%) | 147,079 | +9.0% (-4.1% to +22.3%) | 46,948 | -17.6% (-38.0% to +12.2%) | 7,403 | +9.6% (-2.1% to +44.5%) | 176,282 | +1.1% (-29.2% to +36.2%) | 41 | +0.5% (-8.8% to +12.9%) | 29 | +1.0% (-11.6% to +18.8%) | 0 | none in most jobs | 23 | -0.6% (-16.5% to +27.2%) | 802.735 | +0.1% (-4.4% to +5.2%) | 1,099 | -0.6% (-2.3% to +0.6%) | 0 | none in most jobs |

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

### unslop vs no-skill

**Main question**, named before the recording.

**Thesis.** With the skill, fewer overused words are left than with the request alone, in texts that keep every fact.

**Verdict: not proven.**

**Use of the tool.** 12 of 12 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- right answer: 11 of 12 (91.7%, interval 64.6% to 98.5%), against 12 of 12 (100.0%, interval 75.8% to 100.0%); difference -8.3 points, 95% interval -35.4 to +17.9: not proven; the largest loss in one project: tide-package, 1 of 1 right with no-skill and 0 of 1 with unslop

**Evidence for the thesis**

- overused words left in percent: typically -20.7%; 95% interval: -69.6% to +28.1%
- better in 3 items, worse in 1, equal in 8 (a change of less than 1% counts as equal); a fair coin would split 4 items at least this unevenly with probability 0.6250

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- 8 of 12 items changed by less than that; the median change is 0.0%
- facts kept and nothing added in percent: -0.1% (-0.3% to 0.0%), not proven
- cost in dollars: +5.8% (+0.9% to +9.5%), not proven
- time waiting for the model in ms: +4.9% (-7.1% to +14.6%), not proven
- requests: +0.5% (-8.8% to +12.9%), not proven
- fresh input tokens: +6.5% (+4.4% to +9.6%), not proven
- cached input tokens: +6.5% (-9.5% to +25.5%), not proven
- output tokens: +4.8% (-6.9% to +13.3%), not proven
- thinking tokens: +37.3% (+6.9% to +71.3%), not proven

**Attempts to overturn the answer on overused words left in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.3750 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.6250

**What would change the answer on overused words left in percent:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on overused words left in percent:** a real change of -95.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### plain-sentence vs no-skill

**Second question.**

**Thesis.** One plain sentence leaves fewer overused words than the request alone, in texts that keep every fact.

**Verdict: not proven.**

**Quality first**

- right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%), against 12 of 12 (100.0%, interval 75.8% to 100.0%); difference 0.0 points, 95% interval -24.2 to +24.2: not proven; no project has fewer right answers than before

**Evidence for the thesis**

- overused words left in percent: typically 0.0%; 95% interval: -6.5% to +7.0%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 1 items, worse in 1, equal in 10 (a change of less than 1% counts as equal); a fair coin would split 2 items at least this unevenly with probability 1.0000
- 10 of 12 items changed by less than that; the median change is 0.0%
- facts kept and nothing added in percent: 0.0% (0.0% to 0.0%), no change
- cost in dollars: +1.1% (-0.9% to +3.9%), not proven
- time waiting for the model in ms: +5.3% (-0.4% to +17.5%), not proven
- requests: -0.5% (-6.9% to +5.2%), not proven
- fresh input tokens: 0.0% (-2.1% to +1.4%), not proven
- cached input tokens: -1.4% (-51.0% to +7.0%), not proven
- output tokens: +7.1% (+1.3% to +20.3%), not proven
- thinking tokens: +12.3% (-49.2% to +57.5%), not proven

**Attempts to overturn the answer on overused words left in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on overused words left in percent:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on overused words left in percent:** nothing yet. A second question of a recording is answered only at its final size.

### unslop vs plain-sentence

**Second question.**

**Thesis.** The skill leaves fewer overused words than one plain sentence, in texts that keep every fact.

**Verdict: not proven.**

**Use of the tool.** 12 of 12 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- right answer: 11 of 12 (91.7%, interval 64.6% to 98.5%), against 12 of 12 (100.0%, interval 75.8% to 100.0%); difference -8.3 points, 95% interval -35.4 to +17.9: not proven; the largest loss in one project: tide-package, 1 of 1 right with plain-sentence and 0 of 1 with unslop

**Evidence for the thesis**

- overused words left in percent: typically -19.7%; 95% interval: -66.1% to +22.5%
- better in 2 items, worse in 1, equal in 9 (a change of less than 1% counts as equal); a fair coin would split 3 items at least this unevenly with probability 1.0000

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- 9 of 12 items changed by less than that; the median change is 0.0%
- facts kept and nothing added in percent: -0.1% (-0.3% to 0.0%), not proven
- cost in dollars: +4.6% (-0.9% to +9.1%), not proven
- time waiting for the model in ms: -0.4% (-10.1% to +10.3%), not proven
- requests: +1.1% (-7.9% to +13.9%), not proven
- fresh input tokens: +6.5% (+3.4% to +9.8%), not proven
- cached input tokens: +8.0% (-5.5% to +28.6%), not proven
- output tokens: -2.1% (-12.2% to +8.4%), not proven
- thinking tokens: +14.3% (-13.5% to +221.9%), not proven

**Attempts to overturn the answer on overused words left in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.5000 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on overused words left in percent:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on overused words left in percent:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| unslop vs no-skill | right answer | 12 of 12 (100.0%, interval 75.8% to 100.0%) | 11 of 12 (91.7%, interval 64.6% to 98.5%) | -8.3 points, 95% interval -35.4 to +17.9 | 0 / 1 / 11 | 1.0000 | **not proven** |
| plain-sentence vs no-skill | right answer | 12 of 12 (100.0%, interval 75.8% to 100.0%) | 12 of 12 (100.0%, interval 75.8% to 100.0%) | 0.0 points, 95% interval -24.2 to +24.2 | 0 / 0 / 12 | 1.0000 | **not proven** |
| unslop vs plain-sentence | right answer | 12 of 12 (100.0%, interval 75.8% to 100.0%) | 11 of 12 (91.7%, interval 64.6% to 98.5%) | -8.3 points, 95% interval -35.4 to +17.9 | 0 / 1 / 11 | 1.0000 | **not proven** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| unslop vs no-skill | overused words left in percent | 33.2683 | 50.2679 | +51.1% | 0.0% | -20.7% | -69.6% to +28.1% | 3 / 1 / 8 | 0.6250 | 0 | not proven |
| unslop vs no-skill | facts kept and nothing added in percent | 1,200 | 1,199 | -0.1% | 0.0% | -0.1% | -0.3% to 0.0% | 0 / 1 / 11 | 1.0000 | 0 | not proven |
| unslop vs no-skill | cost in dollars | 1.3511 | 1.4258 | +5.5% | +6.3% | +5.8% | +0.9% to +9.5% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| unslop vs no-skill | time waiting for the model in ms | 180,014 | 183,386 | +1.9% | +6.9% | +4.9% | -7.1% to +14.6% | 5 / 7 / 0 | 0.7744 | 0 | not proven |
| unslop vs no-skill | requests | 41 | 41 | 0.0% | 0.0% | +0.5% | -8.8% to +12.9% | 2 / 2 / 8 | 1.0000 | 0 | not proven |
| unslop vs no-skill | fresh input tokens | 259,313 | 276,477 | +6.6% | +5.9% | +6.5% | +4.4% to +9.6% | 0 / 11 / 1 | 0.0010 | 0 | not proven |
| unslop vs no-skill | cached input tokens | 544,720 | 570,606 | +4.8% | +5.6% | +6.5% | -9.5% to +25.5% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| unslop vs no-skill | output tokens | 25,957 | 26,298 | +1.3% | +7.9% | +4.8% | -6.9% to +13.3% | 3 / 7 / 2 | 0.3438 | 0 | not proven |
| unslop vs no-skill | thinking tokens | 5,303 | 6,720 | +26.7% | +45.9% | +37.3% | +6.9% to +71.3% | 1 / 11 / 0 | 0.0063 | 0 | not proven |
| unslop vs no-skill | overused words taken out, whatever was lost, in percent | 1,167 | 1,175 | +0.7% | 0.0% | +0.7% | -0.9% to +3.2% | 3 / 1 / 8 | 0.6250 | 0 | not asked |
| unslop vs no-skill | dashes, emoji and other marks taken out in percent | 950.833 | 1,150 | +20.9% | 0.0% | +28.6% | +4.6% to +74.4% | 4 / 0 / 8 | 0.1250 | 0 | not asked |
| unslop vs no-skill | total time in ms | 231,312 | 237,654 | +2.7% | +4.1% | +3.4% | -7.6% to +12.2% | 6 / 6 / 0 | 1.0000 | 0 | not asked |
| unslop vs no-skill | time waiting for the first token in ms | 39,747 | 36,224 | -8.9% | -5.5% | -7.7% | -24.1% to +9.2% | 7 / 4 / 1 | 0.5488 | 0 | not asked |
| unslop vs no-skill | time of the model at work in ms | 140,503 | 147,079 | +4.7% | +7.7% | +9.0% | -4.1% to +22.3% | 4 / 7 / 1 | 0.5488 | 0 | not asked |
| unslop vs no-skill | time in tools in ms | 44,511 | 46,948 | +5.5% | -15.4% | -17.6% | -38.0% to +12.2% | 8 / 4 / 0 | 0.3877 | 0 | not asked |
| unslop vs no-skill | rest of the time in ms | 6,551 | 7,403 | +13.0% | +1.0% | +9.6% | -2.1% to +44.5% | 5 / 6 / 1 | 1.0000 | 0 | not asked |
| unslop vs no-skill | time to the first answer in ms | 212,757 | 176,282 | -17.1% | +4.1% | +1.1% | -29.2% to +36.2% | 6 / 6 / 0 | 1.0000 | 0 | not asked |
| unslop vs no-skill | steps | 41 | 41 | 0.0% | 0.0% | +0.5% | -8.8% to +12.9% | 2 / 2 / 8 | 1.0000 | 0 | not asked |
| unslop vs no-skill | tool calls | 29 | 29 | 0.0% | 0.0% | +1.0% | -11.6% to +18.8% | 2 / 2 / 8 | 1.0000 | 0 | not asked |
| unslop vs no-skill | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| unslop vs no-skill | reasoning calls | 23 | 23 | 0.0% | 0.0% | -0.6% | -16.5% to +27.2% | 2 / 1 / 9 | 1.0000 | 0 | not asked |
| unslop vs no-skill | tokens from the cache in percent | 802.265 | 802.735 | +0.1% | 0.0% | +0.1% | -4.4% to +5.2% | 2 / 3 / 7 | 1.0000 | 0 | not asked |
| unslop vs no-skill | tokens from the cache after the first request in percent | 1,105 | 1,099 | -0.5% | +0.1% | -0.6% | -2.3% to +0.6% | 1 / 4 / 7 | 0.3750 | 0 | not asked |
| unslop vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| plain-sentence vs no-skill | overused words left in percent | 33.2683 | 33.5808 | +0.9% | 0.0% | 0.0% | -6.5% to +7.0% | 1 / 1 / 10 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | facts kept and nothing added in percent | 1,200 | 1,200 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| plain-sentence vs no-skill | cost in dollars | 1.3511 | 1.3664 | +1.1% | +0.7% | +1.1% | -0.9% to +3.9% | 3 / 6 / 3 | 0.5078 | 0 | not proven |
| plain-sentence vs no-skill | time waiting for the model in ms | 180,014 | 188,192 | +4.5% | +3.8% | +5.3% | -0.4% to +17.5% | 5 / 7 / 0 | 0.7744 | 0 | not proven |
| plain-sentence vs no-skill | requests | 41 | 41 | 0.0% | 0.0% | -0.5% | -6.9% to +5.2% | 1 / 1 / 10 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | fresh input tokens | 259,313 | 259,471 | +0.1% | +0.2% | 0.0% | -2.1% to +1.4% | 3 / 4 / 5 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | cached input tokens | 544,720 | 540,622 | -0.8% | +0.1% | -1.4% | -51.0% to +7.0% | 1 / 1 / 10 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | output tokens | 25,957 | 27,465 | +5.8% | +4.9% | +7.1% | +1.3% to +20.3% | 4 / 7 / 1 | 0.5488 | 0 | not proven |
| plain-sentence vs no-skill | thinking tokens | 5,303 | 6,757 | +27.4% | +26.5% | +12.3% | -49.2% to +57.5% | 3 / 8 / 1 | 0.2266 | 0 | not proven |
| plain-sentence vs no-skill | overused words taken out, whatever was lost, in percent | 1,167 | 1,166 | 0.0% | 0.0% | 0.0% | -0.4% to +0.3% | 1 / 1 / 10 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | dashes, emoji and other marks taken out in percent | 950.833 | 963.333 | +1.3% | 0.0% | +2.4% | -0.7% to +4.9% | 1 / 0 / 11 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | total time in ms | 231,312 | 240,459 | +4.0% | +2.3% | +5.0% | -0.3% to +18.5% | 4 / 7 / 1 | 0.5488 | 0 | not asked |
| plain-sentence vs no-skill | time waiting for the first token in ms | 39,747 | 38,455 | -3.3% | -3.6% | -4.0% | -20.4% to +15.2% | 9 / 3 / 0 | 0.1460 | 0 | not asked |
| plain-sentence vs no-skill | time of the model at work in ms | 140,503 | 149,739 | +6.6% | +6.7% | +5.9% | -1.7% to +17.1% | 4 / 8 / 0 | 0.3877 | 0 | not asked |
| plain-sentence vs no-skill | time in tools in ms | 44,511 | 45,818 | +2.9% | -6.1% | -6.2% | -34.8% to +37.2% | 6 / 6 / 0 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | rest of the time in ms | 6,551 | 6,447 | -1.6% | +0.6% | -2.1% | -11.8% to +4.4% | 5 / 6 / 1 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | time to the first answer in ms | 212,757 | 240,162 | +12.9% | +2.3% | +16.0% | -0.3% to +370.8% | 4 / 7 / 1 | 0.5488 | 0 | not asked |
| plain-sentence vs no-skill | steps | 41 | 41 | 0.0% | 0.0% | -0.5% | -6.9% to +5.2% | 1 / 1 / 10 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | tool calls | 29 | 29 | 0.0% | 0.0% | -0.9% | -9.7% to +6.7% | 1 / 1 / 10 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| plain-sentence vs no-skill | reasoning calls | 23 | 22 | -4.3% | 0.0% | -15.4% | -62.5% to +12.1% | 2 / 1 / 9 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache in percent | 802.265 | 797.408 | -0.6% | 0.0% | -0.7% | -6.4% to +1.6% | 2 / 1 / 9 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache after the first request in percent | 1,105 | 1,103 | -0.2% | 0.0% | -0.2% | -1.4% to +0.7% | 1 / 2 / 9 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| unslop vs plain-sentence | overused words left in percent | 33.5808 | 50.2679 | +49.7% | 0.0% | -19.7% | -66.1% to +22.5% | 2 / 1 / 9 | 1.0000 | 0 | not proven |
| unslop vs plain-sentence | facts kept and nothing added in percent | 1,200 | 1,199 | -0.1% | 0.0% | -0.1% | -0.3% to 0.0% | 0 / 1 / 11 | 1.0000 | 0 | not proven |
| unslop vs plain-sentence | cost in dollars | 1.3664 | 1.4258 | +4.3% | +4.5% | +4.6% | -0.9% to +9.1% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| unslop vs plain-sentence | time waiting for the model in ms | 188,192 | 183,386 | -2.6% | -2.9% | -0.4% | -10.1% to +10.3% | 7 / 5 / 0 | 0.7744 | 0 | not proven |
| unslop vs plain-sentence | requests | 41 | 41 | 0.0% | 0.0% | +1.1% | -7.9% to +13.9% | 2 / 2 / 8 | 1.0000 | 0 | not proven |
| unslop vs plain-sentence | fresh input tokens | 259,471 | 276,477 | +6.6% | +5.6% | +6.5% | +3.4% to +9.8% | 1 / 11 / 0 | 0.0063 | 0 | not proven |
| unslop vs plain-sentence | cached input tokens | 540,622 | 570,606 | +5.5% | +5.6% | +8.0% | -5.5% to +28.6% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| unslop vs plain-sentence | output tokens | 27,465 | 26,298 | -4.2% | -3.0% | -2.1% | -12.2% to +8.4% | 6 / 5 / 1 | 1.0000 | 0 | not proven |
| unslop vs plain-sentence | thinking tokens | 6,757 | 6,720 | -0.5% | -1.6% | +14.3% | -13.5% to +221.9% | 6 / 6 / 0 | 1.0000 | 0 | not proven |
| unslop vs plain-sentence | overused words taken out, whatever was lost, in percent | 1,166 | 1,175 | +0.7% | 0.0% | +0.7% | -0.4% to +3.4% | 2 / 1 / 9 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | dashes, emoji and other marks taken out in percent | 963.333 | 1,150 | +19.4% | 0.0% | +25.5% | +2.6% to +63.7% | 3 / 0 / 9 | 0.2500 | 0 | not asked |
| unslop vs plain-sentence | total time in ms | 240,459 | 237,654 | -1.2% | -2.9% | -1.5% | -11.6% to +6.2% | 7 / 5 / 0 | 0.7744 | 0 | not asked |
| unslop vs plain-sentence | time waiting for the first token in ms | 38,455 | 36,224 | -5.8% | -4.9% | -4.0% | -16.5% to +14.4% | 8 / 4 / 0 | 0.3877 | 0 | not asked |
| unslop vs plain-sentence | time of the model at work in ms | 149,739 | 147,079 | -1.8% | -2.9% | +2.9% | -9.6% to +20.1% | 7 / 5 / 0 | 0.7744 | 0 | not asked |
| unslop vs plain-sentence | time in tools in ms | 45,818 | 46,948 | +2.5% | -11.5% | -12.3% | -31.1% to +19.4% | 8 / 4 / 0 | 0.3877 | 0 | not asked |
| unslop vs plain-sentence | rest of the time in ms | 6,447 | 7,403 | +14.8% | +7.1% | +12.1% | +3.1% to +35.5% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| unslop vs plain-sentence | time to the first answer in ms | 240,162 | 176,282 | -26.6% | -4.9% | -13.2% | -58.8% to +3.0% | 8 / 4 / 0 | 0.3877 | 0 | not asked |
| unslop vs plain-sentence | steps | 41 | 41 | 0.0% | 0.0% | +1.1% | -7.9% to +13.9% | 2 / 2 / 8 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | tool calls | 29 | 29 | 0.0% | 0.0% | +1.9% | -9.7% to +20.8% | 2 / 2 / 8 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| unslop vs plain-sentence | reasoning calls | 22 | 23 | +4.5% | 0.0% | +18.2% | -12.0% to +175.7% | 2 / 3 / 7 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | tokens from the cache in percent | 797.408 | 802.735 | +0.7% | +0.1% | +0.7% | -2.4% to +6.6% | 2 / 3 / 7 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | tokens from the cache after the first request in percent | 1,103 | 1,099 | -0.3% | -0.1% | -0.4% | -1.8% to +0.1% | 0 / 1 / 11 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: unslop vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| report | overused words left in percent | 3 | 3 | 7.1429 | 7.1429 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | facts kept and nothing added in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | cost in dollars | 3 | 3 | 0.3057 | 0.3225 | +5.5% | +5.5% | too few items | too few to tell | not measured |
| report | time waiting for the model in ms | 3 | 3 | 39,263 | 40,210 | +2.4% | +3.1% | too few items | too few to tell | not measured |
| report | requests | 3 | 3 | 9 | 9 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | fresh input tokens | 3 | 3 | 60,741 | 64,038 | +5.4% | +5.4% | too few items | too few to tell | not measured |
| report | cached input tokens | 3 | 3 | 108,988 | 115,060 | +5.6% | +5.6% | too few items | too few to tell | not measured |
| report | output tokens | 3 | 3 | 5,183 | 5,489 | +5.9% | +6.1% | too few items | too few to tell | not measured |
| report | thinking tokens | 3 | 3 | 1,376 | 1,754 | +27.5% | +35.1% | too few items | too few to tell | not measured |
| report | overused words taken out, whatever was lost, in percent | 3 | 3 | 292.857 | 292.857 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | dashes, emoji and other marks taken out in percent | 3 | 3 | 240 | 300 | +25.0% | +33.3% | too few items | not asked | not measured |
| report | total time in ms | 3 | 3 | 41,663 | 42,515 | +2.0% | +2.8% | too few items | not asked | not measured |
| report | time waiting for the first token in ms | 3 | 3 | 7,990 | 7,950 | -0.5% | -0.6% | too few items | not asked | not measured |
| report | time of the model at work in ms | 3 | 3 | 31,378 | 32,232 | +2.7% | +3.7% | too few items | not asked | not measured |
| report | time in tools in ms | 3 | 3 | 414 | 354 | -14.5% | -14.2% | too few items | not asked | not measured |
| report | rest of the time in ms | 3 | 3 | 1,881 | 1,979 | +5.2% | +3.8% | too few items | not asked | not measured |
| report | time to the first answer in ms | 3 | 3 | 41,586 | 42,412 | +2.0% | +2.7% | too few items | not asked | not measured |
| report | steps | 3 | 3 | 9 | 9 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | tool calls | 3 | 3 | 6 | 6 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| report | reasoning calls | 3 | 3 | 6 | 6 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | tokens from the cache in percent | 3 | 3 | 192.639 | 192.735 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | tokens from the cache after the first request in percent | 3 | 3 | 278.704 | 279.291 | +0.2% | +0.2% | too few items | not asked | not measured |
| report | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| letter | overused words left in percent | 2 | 2 | 5.5556 | 0 | -100.0% | -66.7% | too few items | too few to tell | not measured |
| letter | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| letter | cost in dollars | 2 | 2 | 0.2 | 0.2175 | +8.8% | +8.6% | too few items | too few to tell | not measured |
| letter | time waiting for the model in ms | 2 | 2 | 21,872 | 26,347 | +20.5% | +20.1% | too few items | too few to tell | not measured |
| letter | requests | 2 | 2 | 7 | 8 | +14.3% | +15.4% | too few items | too few to tell | not measured |
| letter | fresh input tokens | 2 | 2 | 40,728 | 43,411 | +6.6% | +6.5% | too few items | too few to tell | not measured |
| letter | cached input tokens | 2 | 2 | 89,862 | 117,414 | +30.7% | +32.6% | too few items | too few to tell | not measured |
| letter | output tokens | 2 | 2 | 2,811 | 3,215 | +14.4% | +14.3% | too few items | too few to tell | not measured |
| letter | thinking tokens | 2 | 2 | 785 | 1,134 | +44.5% | +45.9% | too few items | too few to tell | not measured |
| letter | overused words taken out, whatever was lost, in percent | 2 | 2 | 194.444 | 200 | +2.9% | +2.9% | too few items | not asked | not measured |
| letter | dashes, emoji and other marks taken out in percent | 2 | 2 | 140 | 200 | +42.9% | +54.5% | too few items | not asked | not measured |
| letter | total time in ms | 2 | 2 | 23,810 | 28,731 | +20.7% | +20.7% | too few items | not asked | not measured |
| letter | time waiting for the first token in ms | 2 | 2 | 7,073 | 6,937 | -1.9% | -2.0% | too few items | not asked | not measured |
| letter | time of the model at work in ms | 2 | 2 | 14,710 | 19,329 | +31.4% | +29.0% | too few items | not asked | not measured |
| letter | time in tools in ms | 2 | 2 | 836 | 953 | +14.0% | +39.6% | too few items | not asked | not measured |
| letter | rest of the time in ms | 2 | 2 | 1,191 | 1,512 | +27.0% | +23.9% | too few items | not asked | not measured |
| letter | time to the first answer in ms | 2 | 2 | 23,770 | 28,421 | +19.6% | +19.4% | too few items | not asked | not measured |
| letter | steps | 2 | 2 | 7 | 8 | +14.3% | +15.4% | too few items | not asked | not measured |
| letter | tool calls | 2 | 2 | 5 | 6 | +20.0% | +22.2% | too few items | not asked | not measured |
| letter | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| letter | reasoning calls | 2 | 2 | 3 | 5 | +66.7% | +66.7% | too few items | not asked | not measured |
| letter | tokens from the cache in percent | 2 | 2 | 136.37 | 146.058 | +7.1% | +7.4% | too few items | not asked | not measured |
| letter | tokens from the cache after the first request in percent | 2 | 2 | 186.771 | 189.727 | +1.6% | +1.6% | too few items | not asked | not measured |
| letter | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| notice | overused words left in percent | 3 | 3 | 10.8824 | 5 | -54.1% | -50.0% | too few items | too few to tell | not measured |
| notice | facts kept and nothing added in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| notice | cost in dollars | 3 | 3 | 0.2664 | 0.2868 | +7.7% | +7.6% | too few items | too few to tell | not measured |
| notice | time waiting for the model in ms | 3 | 3 | 22,264 | 24,936 | +12.0% | +11.5% | too few items | too few to tell | not measured |
| notice | requests | 3 | 3 | 9 | 10 | +11.1% | +10.0% | too few items | too few to tell | not measured |
| notice | fresh input tokens | 3 | 3 | 56,975 | 60,612 | +6.4% | +6.4% | too few items | too few to tell | not measured |
| notice | cached input tokens | 3 | 3 | 106,969 | 132,756 | +24.1% | +21.2% | too few items | too few to tell | not measured |
| notice | output tokens | 3 | 3 | 2,787 | 3,115 | +11.8% | +11.2% | too few items | too few to tell | not measured |
| notice | thinking tokens | 3 | 3 | 511 | 604 | +18.2% | +33.2% | too few items | too few to tell | not measured |
| notice | overused words taken out, whatever was lost, in percent | 3 | 3 | 289.118 | 295 | +2.0% | +2.0% | too few items | not asked | not measured |
| notice | dashes, emoji and other marks taken out in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | not asked | not measured |
| notice | total time in ms | 3 | 3 | 24,589 | 26,739 | +8.7% | +8.1% | too few items | not asked | not measured |
| notice | time waiting for the first token in ms | 3 | 3 | 8,774 | 9,359 | +6.7% | +4.3% | too few items | not asked | not measured |
| notice | time of the model at work in ms | 3 | 3 | 13,499 | 15,581 | +15.4% | +17.2% | too few items | not asked | not measured |
| notice | time in tools in ms | 3 | 3 | 741 | 367 | -50.5% | -39.3% | too few items | not asked | not measured |
| notice | rest of the time in ms | 3 | 3 | 1,575 | 1,432 | -9.1% | -9.1% | too few items | not asked | not measured |
| notice | time to the first answer in ms | 3 | 3 | 24,512 | 26,661 | +8.8% | +8.1% | too few items | not asked | not measured |
| notice | steps | 3 | 3 | 9 | 10 | +11.1% | +10.0% | too few items | not asked | not measured |
| notice | tool calls | 3 | 3 | 6 | 7 | +16.7% | +14.3% | too few items | not asked | not measured |
| notice | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| notice | reasoning calls | 3 | 3 | 5 | 4 | -20.0% | -20.0% | too few items | not asked | not measured |
| notice | tokens from the cache in percent | 3 | 3 | 195.743 | 204.189 | +4.3% | +4.1% | too few items | not asked | not measured |
| notice | tokens from the cache after the first request in percent | 3 | 3 | 287.293 | 288.172 | +0.3% | +0.3% | too few items | not asked | not measured |
| notice | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| several pages | overused words left in percent | 2 | 2 | 5 | 3.75 | -25.0% | -13.3% | too few items | too few to tell | not measured |
| several pages | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| several pages | cost in dollars | 2 | 2 | 0.3012 | 0.2993 | -0.7% | -0.9% | too few items | too few to tell | not measured |
| several pages | time waiting for the model in ms | 2 | 2 | 51,702 | 43,745 | -15.4% | -14.8% | too few items | too few to tell | not measured |
| several pages | requests | 2 | 2 | 9 | 8 | -11.1% | -10.5% | too few items | too few to tell | not measured |
| several pages | fresh input tokens | 2 | 2 | 51,836 | 55,018 | +6.1% | +5.8% | too few items | too few to tell | not measured |
| several pages | cached input tokens | 2 | 2 | 138,205 | 122,566 | -11.3% | -10.0% | too few items | too few to tell | not measured |
| several pages | output tokens | 2 | 2 | 8,009 | 6,696 | -16.4% | -16.3% | too few items | too few to tell | not measured |
| several pages | thinking tokens | 2 | 2 | 1,618 | 1,517 | -6.2% | +17.2% | too few items | too few to tell | not measured |
| several pages | overused words taken out, whatever was lost, in percent | 2 | 2 | 195 | 196.25 | +0.6% | +0.7% | too few items | not asked | not measured |
| several pages | dashes, emoji and other marks taken out in percent | 2 | 2 | 70.8333 | 150 | +111.8% | +94.7% | too few items | not asked | not measured |
| several pages | total time in ms | 2 | 2 | 53,593 | 45,388 | -15.3% | -14.8% | too few items | not asked | not measured |
| several pages | time waiting for the first token in ms | 2 | 2 | 7,819 | 6,658 | -14.8% | -14.6% | too few items | not asked | not measured |
| several pages | time of the model at work in ms | 2 | 2 | 43,887 | 37,026 | -15.6% | -15.0% | too few items | not asked | not measured |
| several pages | time in tools in ms | 2 | 2 | 947 | 711 | -24.9% | -24.3% | too few items | not asked | not measured |
| several pages | rest of the time in ms | 2 | 2 | 940 | 993 | +5.6% | +5.7% | too few items | not asked | not measured |
| several pages | time to the first answer in ms | 2 | 2 | 35,284 | 45,335 | +28.5% | +59.3% | too few items | not asked | not measured |
| several pages | steps | 2 | 2 | 9 | 8 | -11.1% | -10.5% | too few items | not asked | not measured |
| several pages | tool calls | 2 | 2 | 7 | 6 | -14.3% | -13.3% | too few items | not asked | not measured |
| several pages | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| several pages | reasoning calls | 2 | 2 | 5 | 4 | -20.0% | -18.2% | too few items | not asked | not measured |
| several pages | tokens from the cache in percent | 2 | 2 | 144.55 | 138.127 | -4.4% | -4.3% | too few items | not asked | not measured |
| several pages | tokens from the cache after the first request in percent | 2 | 2 | 177.452 | 174.51 | -1.7% | -1.7% | too few items | not asked | not measured |
| several pages | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | overused words left in percent | 2 | 2 | 4.6875 | 34.375 | +633.3% | +122.6% | too few items | too few to tell | not measured |
| software | facts kept and nothing added in percent | 2 | 2 | 200 | 198.507 | -0.7% | -0.7% | too few items | too few to tell | not measured |
| software | cost in dollars | 2 | 2 | 0.2778 | 0.2997 | +7.9% | +7.7% | too few items | too few to tell | not measured |
| software | time waiting for the model in ms | 2 | 2 | 44,913 | 48,148 | +7.2% | +5.9% | too few items | too few to tell | not measured |
| software | requests | 2 | 2 | 7 | 6 | -14.3% | -13.3% | too few items | too few to tell | not measured |
| software | fresh input tokens | 2 | 2 | 49,033 | 53,398 | +8.9% | +8.8% | too few items | too few to tell | not measured |
| software | cached input tokens | 2 | 2 | 100,696 | 82,810 | -17.8% | -15.4% | too few items | too few to tell | not measured |
| software | output tokens | 2 | 2 | 7,167 | 7,783 | +8.6% | +8.3% | too few items | too few to tell | not measured |
| software | thinking tokens | 2 | 2 | 1,013 | 1,711 | +68.9% | +63.2% | too few items | too few to tell | not measured |
| software | overused words taken out, whatever was lost, in percent | 2 | 2 | 195.312 | 190.625 | -2.4% | -2.5% | too few items | not asked | not measured |
| software | dashes, emoji and other marks taken out in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | total time in ms | 2 | 2 | 87,657 | 94,281 | +7.6% | +1.3% | too few items | not asked | not measured |
| software | time waiting for the first token in ms | 2 | 2 | 8,091 | 5,320 | -34.2% | -30.5% | too few items | not asked | not measured |
| software | time of the model at work in ms | 2 | 2 | 37,029 | 42,911 | +15.9% | +14.4% | too few items | not asked | not measured |
| software | time in tools in ms | 2 | 2 | 41,573 | 44,563 | +7.2% | -22.1% | too few items | not asked | not measured |
| software | rest of the time in ms | 2 | 2 | 964 | 1,487 | +54.3% | +45.1% | too few items | not asked | not measured |
| software | time to the first answer in ms | 2 | 2 | 87,605 | 33,453 | -61.8% | -53.4% | too few items | not asked | not measured |
| software | steps | 2 | 2 | 7 | 6 | -14.3% | -13.3% | too few items | not asked | not measured |
| software | tool calls | 2 | 2 | 5 | 4 | -20.0% | -18.2% | too few items | not asked | not measured |
| software | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | reasoning calls | 2 | 2 | 4 | 4 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | tokens from the cache in percent | 2 | 2 | 132.962 | 121.626 | -8.5% | -8.2% | too few items | not asked | not measured |
| software | tokens from the cache after the first request in percent | 2 | 2 | 174.49 | 167.215 | -4.2% | -4.1% | too few items | not asked | not measured |
| software | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |

## By group: plain-sentence vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| report | overused words left in percent | 3 | 3 | 7.1429 | 7.1429 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | facts kept and nothing added in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | cost in dollars | 3 | 3 | 0.3057 | 0.3122 | +2.1% | +2.1% | too few items | too few to tell | not measured |
| report | time waiting for the model in ms | 3 | 3 | 39,263 | 41,813 | +6.5% | +7.2% | too few items | too few to tell | not measured |
| report | requests | 3 | 3 | 9 | 9 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | fresh input tokens | 3 | 3 | 60,741 | 60,916 | +0.3% | +0.3% | too few items | too few to tell | not measured |
| report | cached input tokens | 3 | 3 | 108,988 | 108,769 | -0.2% | -0.2% | too few items | too few to tell | not measured |
| report | output tokens | 3 | 3 | 5,183 | 5,767 | +11.3% | +11.1% | too few items | too few to tell | not measured |
| report | thinking tokens | 3 | 3 | 1,376 | 1,735 | +26.1% | +31.1% | too few items | too few to tell | not measured |
| report | overused words taken out, whatever was lost, in percent | 3 | 3 | 292.857 | 292.857 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | dashes, emoji and other marks taken out in percent | 3 | 3 | 240 | 240 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | total time in ms | 3 | 3 | 41,663 | 44,112 | +5.9% | +6.7% | too few items | not asked | not measured |
| report | time waiting for the first token in ms | 3 | 3 | 7,990 | 7,917 | -0.9% | -1.0% | too few items | not asked | not measured |
| report | time of the model at work in ms | 3 | 3 | 31,378 | 33,930 | +8.1% | +9.1% | too few items | not asked | not measured |
| report | time in tools in ms | 3 | 3 | 414 | 387 | -6.5% | -7.7% | too few items | not asked | not measured |
| report | rest of the time in ms | 3 | 3 | 1,881 | 1,878 | -0.2% | -0.9% | too few items | not asked | not measured |
| report | time to the first answer in ms | 3 | 3 | 41,586 | 44,046 | +5.9% | +6.8% | too few items | not asked | not measured |
| report | steps | 3 | 3 | 9 | 9 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | tool calls | 3 | 3 | 6 | 6 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| report | reasoning calls | 3 | 3 | 6 | 6 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | tokens from the cache in percent | 3 | 3 | 192.639 | 192.305 | -0.2% | -0.2% | too few items | not asked | not measured |
| report | tokens from the cache after the first request in percent | 3 | 3 | 278.704 | 278.446 | -0.1% | -0.1% | too few items | not asked | not measured |
| report | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| letter | overused words left in percent | 2 | 2 | 5.5556 | 5.5556 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| letter | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| letter | cost in dollars | 2 | 2 | 0.2 | 0.204 | +2.0% | +2.2% | too few items | too few to tell | not measured |
| letter | time waiting for the model in ms | 2 | 2 | 21,872 | 26,303 | +20.3% | +21.1% | too few items | too few to tell | not measured |
| letter | requests | 2 | 2 | 7 | 8 | +14.3% | +11.8% | too few items | too few to tell | not measured |
| letter | fresh input tokens | 2 | 2 | 40,728 | 39,715 | -2.5% | -2.4% | too few items | too few to tell | not measured |
| letter | cached input tokens | 2 | 2 | 89,862 | 108,786 | +21.1% | +16.0% | too few items | too few to tell | not measured |
| letter | output tokens | 2 | 2 | 2,811 | 3,433 | +22.1% | +23.8% | too few items | too few to tell | not measured |
| letter | thinking tokens | 2 | 2 | 785 | 1,237 | +57.6% | +61.4% | too few items | too few to tell | not measured |
| letter | overused words taken out, whatever was lost, in percent | 2 | 2 | 194.444 | 194.444 | 0.0% | 0.0% | too few items | not asked | not measured |
| letter | dashes, emoji and other marks taken out in percent | 2 | 2 | 140 | 140 | 0.0% | 0.0% | too few items | not asked | not measured |
| letter | total time in ms | 2 | 2 | 23,810 | 28,000 | +17.6% | +18.7% | too few items | not asked | not measured |
| letter | time waiting for the first token in ms | 2 | 2 | 7,073 | 8,519 | +20.4% | +10.0% | too few items | not asked | not measured |
| letter | time of the model at work in ms | 2 | 2 | 14,710 | 17,730 | +20.5% | +18.0% | too few items | not asked | not measured |
| letter | time in tools in ms | 2 | 2 | 836 | 634 | -24.2% | +4.0% | too few items | not asked | not measured |
| letter | rest of the time in ms | 2 | 2 | 1,191 | 1,117 | -6.2% | -6.3% | too few items | not asked | not measured |
| letter | time to the first answer in ms | 2 | 2 | 23,770 | 27,938 | +17.5% | +18.7% | too few items | not asked | not measured |
| letter | steps | 2 | 2 | 7 | 8 | +14.3% | +11.8% | too few items | not asked | not measured |
| letter | tool calls | 2 | 2 | 5 | 6 | +20.0% | +15.4% | too few items | not asked | not measured |
| letter | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| letter | reasoning calls | 2 | 2 | 3 | 4 | +33.3% | +40.0% | too few items | not asked | not measured |
| letter | tokens from the cache in percent | 2 | 2 | 136.37 | 142.951 | +4.8% | +4.6% | too few items | not asked | not measured |
| letter | tokens from the cache after the first request in percent | 2 | 2 | 186.771 | 190.373 | +1.9% | +2.0% | too few items | not asked | not measured |
| letter | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| notice | overused words left in percent | 3 | 3 | 10.8824 | 10.8824 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| notice | facts kept and nothing added in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| notice | cost in dollars | 3 | 3 | 0.2664 | 0.2668 | +0.1% | +0.1% | too few items | too few to tell | not measured |
| notice | time waiting for the model in ms | 3 | 3 | 22,264 | 22,325 | +0.3% | +0.1% | too few items | too few to tell | not measured |
| notice | requests | 3 | 3 | 9 | 9 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| notice | fresh input tokens | 3 | 3 | 56,975 | 57,021 | +0.1% | +0.1% | too few items | too few to tell | not measured |
| notice | cached input tokens | 3 | 3 | 106,969 | 106,940 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| notice | output tokens | 3 | 3 | 2,787 | 2,807 | +0.7% | +0.7% | too few items | too few to tell | not measured |
| notice | thinking tokens | 3 | 3 | 511 | 568 | +11.2% | -40.6% | too few items | too few to tell | not measured |
| notice | overused words taken out, whatever was lost, in percent | 3 | 3 | 289.118 | 289.118 | 0.0% | 0.0% | too few items | not asked | not measured |
| notice | dashes, emoji and other marks taken out in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | not asked | not measured |
| notice | total time in ms | 3 | 3 | 24,589 | 24,155 | -1.8% | -2.0% | too few items | not asked | not measured |
| notice | time waiting for the first token in ms | 3 | 3 | 8,774 | 9,199 | +4.8% | +5.4% | too few items | not asked | not measured |
| notice | time of the model at work in ms | 3 | 3 | 13,499 | 13,095 | -3.0% | -2.8% | too few items | not asked | not measured |
| notice | time in tools in ms | 3 | 3 | 741 | 429 | -42.1% | -30.0% | too few items | not asked | not measured |
| notice | rest of the time in ms | 3 | 3 | 1,575 | 1,432 | -9.1% | -9.5% | too few items | not asked | not measured |
| notice | time to the first answer in ms | 3 | 3 | 24,512 | 24,081 | -1.8% | -2.0% | too few items | not asked | not measured |
| notice | steps | 3 | 3 | 9 | 9 | 0.0% | 0.0% | too few items | not asked | not measured |
| notice | tool calls | 3 | 3 | 6 | 6 | 0.0% | 0.0% | too few items | not asked | not measured |
| notice | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| notice | reasoning calls | 3 | 3 | 5 | 3 | -40.0% | -61.5% | too few items | not asked | not measured |
| notice | tokens from the cache in percent | 3 | 3 | 195.743 | 195.669 | 0.0% | 0.0% | too few items | not asked | not measured |
| notice | tokens from the cache after the first request in percent | 3 | 3 | 287.293 | 287.369 | 0.0% | 0.0% | too few items | not asked | not measured |
| notice | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| several pages | overused words left in percent | 2 | 2 | 5 | 3.75 | -25.0% | -13.3% | too few items | too few to tell | not measured |
| several pages | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| several pages | cost in dollars | 2 | 2 | 0.3012 | 0.3123 | +3.7% | +3.7% | too few items | too few to tell | not measured |
| several pages | time waiting for the model in ms | 2 | 2 | 51,702 | 55,068 | +6.5% | +6.6% | too few items | too few to tell | not measured |
| several pages | requests | 2 | 2 | 9 | 9 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| several pages | fresh input tokens | 2 | 2 | 51,836 | 53,459 | +3.1% | +3.2% | too few items | too few to tell | not measured |
| several pages | cached input tokens | 2 | 2 | 138,205 | 139,039 | +0.6% | +0.6% | too few items | too few to tell | not measured |
| several pages | output tokens | 2 | 2 | 8,009 | 8,460 | +5.6% | +5.4% | too few items | too few to tell | not measured |
| several pages | thinking tokens | 2 | 2 | 1,618 | 2,158 | +33.4% | +58.2% | too few items | too few to tell | not measured |
| several pages | overused words taken out, whatever was lost, in percent | 2 | 2 | 195 | 196.25 | +0.6% | +0.7% | too few items | not asked | not measured |
| several pages | dashes, emoji and other marks taken out in percent | 2 | 2 | 70.8333 | 83.3333 | +17.6% | +15.4% | too few items | not asked | not measured |
| several pages | total time in ms | 2 | 2 | 53,593 | 57,475 | +7.2% | +7.3% | too few items | not asked | not measured |
| several pages | time waiting for the first token in ms | 2 | 2 | 7,819 | 7,543 | -3.5% | -3.5% | too few items | not asked | not measured |
| several pages | time of the model at work in ms | 2 | 2 | 43,887 | 47,535 | +8.3% | +8.4% | too few items | not asked | not measured |
| several pages | time in tools in ms | 2 | 2 | 947 | 1,451 | +53.2% | +55.5% | too few items | not asked | not measured |
| several pages | rest of the time in ms | 2 | 2 | 940 | 946 | +0.6% | 0.0% | too few items | not asked | not measured |
| several pages | time to the first answer in ms | 2 | 2 | 35,284 | 57,427 | +62.8% | +100.0% | too few items | not asked | not measured |
| several pages | steps | 2 | 2 | 9 | 9 | 0.0% | 0.0% | too few items | not asked | not measured |
| several pages | tool calls | 2 | 2 | 7 | 7 | 0.0% | 0.0% | too few items | not asked | not measured |
| several pages | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| several pages | reasoning calls | 2 | 2 | 5 | 5 | 0.0% | 0.0% | too few items | not asked | not measured |
| several pages | tokens from the cache in percent | 2 | 2 | 144.55 | 143.584 | -0.7% | -0.7% | too few items | not asked | not measured |
| several pages | tokens from the cache after the first request in percent | 2 | 2 | 177.452 | 175.85 | -0.9% | -0.9% | too few items | not asked | not measured |
| several pages | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | overused words left in percent | 2 | 2 | 4.6875 | 6.25 | +33.3% | +15.4% | too few items | too few to tell | not measured |
| software | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| software | cost in dollars | 2 | 2 | 0.2778 | 0.2711 | -2.4% | -2.4% | too few items | too few to tell | not measured |
| software | time waiting for the model in ms | 2 | 2 | 44,913 | 42,683 | -5.0% | -5.0% | too few items | too few to tell | not measured |
| software | requests | 2 | 2 | 7 | 6 | -14.3% | -13.3% | too few items | too few to tell | not measured |
| software | fresh input tokens | 2 | 2 | 49,033 | 48,360 | -1.4% | -1.4% | too few items | too few to tell | not measured |
| software | cached input tokens | 2 | 2 | 100,696 | 77,088 | -23.4% | -21.2% | too few items | too few to tell | not measured |
| software | output tokens | 2 | 2 | 7,167 | 6,998 | -2.4% | -2.4% | too few items | too few to tell | not measured |
| software | thinking tokens | 2 | 2 | 1,013 | 1,059 | +4.5% | +14.6% | too few items | too few to tell | not measured |
| software | overused words taken out, whatever was lost, in percent | 2 | 2 | 195.312 | 193.75 | -0.8% | -0.8% | too few items | not asked | not measured |
| software | dashes, emoji and other marks taken out in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | total time in ms | 2 | 2 | 87,657 | 86,717 | -1.1% | -1.7% | too few items | not asked | not measured |
| software | time waiting for the first token in ms | 2 | 2 | 8,091 | 5,277 | -34.8% | -31.2% | too few items | not asked | not measured |
| software | time of the model at work in ms | 2 | 2 | 37,029 | 37,449 | +1.1% | +1.2% | too few items | not asked | not measured |
| software | time in tools in ms | 2 | 2 | 41,573 | 42,917 | +3.2% | -19.0% | too few items | not asked | not measured |
| software | rest of the time in ms | 2 | 2 | 964 | 1,074 | +11.4% | +10.8% | too few items | not asked | not measured |
| software | time to the first answer in ms | 2 | 2 | 87,605 | 86,670 | -1.1% | -1.7% | too few items | not asked | not measured |
| software | steps | 2 | 2 | 7 | 6 | -14.3% | -13.3% | too few items | not asked | not measured |
| software | tool calls | 2 | 2 | 5 | 4 | -20.0% | -18.2% | too few items | not asked | not measured |
| software | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | reasoning calls | 2 | 2 | 4 | 4 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | tokens from the cache in percent | 2 | 2 | 132.962 | 122.899 | -7.6% | -7.3% | too few items | not asked | not measured |
| software | tokens from the cache after the first request in percent | 2 | 2 | 174.49 | 170.505 | -2.3% | -2.2% | too few items | not asked | not measured |
| software | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |

## By group: unslop vs plain-sentence

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| report | overused words left in percent | 3 | 3 | 7.1429 | 7.1429 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | facts kept and nothing added in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | cost in dollars | 3 | 3 | 0.3122 | 0.3225 | +3.3% | +3.3% | too few items | too few to tell | not measured |
| report | time waiting for the model in ms | 3 | 3 | 41,813 | 40,210 | -3.8% | -3.9% | too few items | too few to tell | not measured |
| report | requests | 3 | 3 | 9 | 9 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | fresh input tokens | 3 | 3 | 60,916 | 64,038 | +5.1% | +5.1% | too few items | too few to tell | not measured |
| report | cached input tokens | 3 | 3 | 108,769 | 115,060 | +5.8% | +5.8% | too few items | too few to tell | not measured |
| report | output tokens | 3 | 3 | 5,767 | 5,489 | -4.8% | -4.6% | too few items | too few to tell | not measured |
| report | thinking tokens | 3 | 3 | 1,735 | 1,754 | +1.1% | +2.4% | too few items | too few to tell | not measured |
| report | overused words taken out, whatever was lost, in percent | 3 | 3 | 292.857 | 292.857 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | dashes, emoji and other marks taken out in percent | 3 | 3 | 240 | 300 | +25.0% | +33.3% | too few items | not asked | not measured |
| report | total time in ms | 3 | 3 | 44,112 | 42,515 | -3.6% | -3.7% | too few items | not asked | not measured |
| report | time waiting for the first token in ms | 3 | 3 | 7,917 | 7,950 | +0.4% | +0.4% | too few items | not asked | not measured |
| report | time of the model at work in ms | 3 | 3 | 33,930 | 32,232 | -5.0% | -5.0% | too few items | not asked | not measured |
| report | time in tools in ms | 3 | 3 | 387 | 354 | -8.5% | -7.3% | too few items | not asked | not measured |
| report | rest of the time in ms | 3 | 3 | 1,878 | 1,979 | +5.4% | +4.8% | too few items | not asked | not measured |
| report | time to the first answer in ms | 3 | 3 | 44,046 | 42,412 | -3.7% | -3.8% | too few items | not asked | not measured |
| report | steps | 3 | 3 | 9 | 9 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | tool calls | 3 | 3 | 6 | 6 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| report | reasoning calls | 3 | 3 | 6 | 6 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | tokens from the cache in percent | 3 | 3 | 192.305 | 192.735 | +0.2% | +0.2% | too few items | not asked | not measured |
| report | tokens from the cache after the first request in percent | 3 | 3 | 278.446 | 279.291 | +0.3% | +0.3% | too few items | not asked | not measured |
| report | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| letter | overused words left in percent | 2 | 2 | 5.5556 | 0 | -100.0% | -66.7% | too few items | too few to tell | not measured |
| letter | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| letter | cost in dollars | 2 | 2 | 0.204 | 0.2175 | +6.6% | +6.3% | too few items | too few to tell | not measured |
| letter | time waiting for the model in ms | 2 | 2 | 26,303 | 26,347 | +0.2% | -0.8% | too few items | too few to tell | not measured |
| letter | requests | 2 | 2 | 8 | 8 | 0.0% | +3.2% | too few items | too few to tell | not measured |
| letter | fresh input tokens | 2 | 2 | 39,715 | 43,411 | +9.3% | +9.1% | too few items | too few to tell | not measured |
| letter | cached input tokens | 2 | 2 | 108,786 | 117,414 | +7.9% | +14.0% | too few items | too few to tell | not measured |
| letter | output tokens | 2 | 2 | 3,433 | 3,215 | -6.4% | -7.7% | too few items | too few to tell | not measured |
| letter | thinking tokens | 2 | 2 | 1,237 | 1,134 | -8.3% | -9.7% | too few items | too few to tell | not measured |
| letter | overused words taken out, whatever was lost, in percent | 2 | 2 | 194.444 | 200 | +2.9% | +2.9% | too few items | not asked | not measured |
| letter | dashes, emoji and other marks taken out in percent | 2 | 2 | 140 | 200 | +42.9% | +54.5% | too few items | not asked | not measured |
| letter | total time in ms | 2 | 2 | 28,000 | 28,731 | +2.6% | +1.6% | too few items | not asked | not measured |
| letter | time waiting for the first token in ms | 2 | 2 | 8,519 | 6,937 | -18.6% | -11.1% | too few items | not asked | not measured |
| letter | time of the model at work in ms | 2 | 2 | 17,730 | 19,329 | +9.0% | +9.4% | too few items | not asked | not measured |
| letter | time in tools in ms | 2 | 2 | 634 | 953 | +50.3% | +31.0% | too few items | not asked | not measured |
| letter | rest of the time in ms | 2 | 2 | 1,117 | 1,512 | +35.4% | +32.6% | too few items | not asked | not measured |
| letter | time to the first answer in ms | 2 | 2 | 27,938 | 28,421 | +1.7% | +0.6% | too few items | not asked | not measured |
| letter | steps | 2 | 2 | 8 | 8 | 0.0% | +3.2% | too few items | not asked | not measured |
| letter | tool calls | 2 | 2 | 6 | 6 | 0.0% | +5.9% | too few items | not asked | not measured |
| letter | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| letter | reasoning calls | 2 | 2 | 4 | 5 | +25.0% | +22.2% | too few items | not asked | not measured |
| letter | tokens from the cache in percent | 2 | 2 | 142.951 | 146.058 | +2.2% | +2.7% | too few items | not asked | not measured |
| letter | tokens from the cache after the first request in percent | 2 | 2 | 190.373 | 189.727 | -0.3% | -0.3% | too few items | not asked | not measured |
| letter | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| notice | overused words left in percent | 3 | 3 | 10.8824 | 5 | -54.1% | -50.0% | too few items | too few to tell | not measured |
| notice | facts kept and nothing added in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| notice | cost in dollars | 3 | 3 | 0.2668 | 0.2868 | +7.5% | +7.5% | too few items | too few to tell | not measured |
| notice | time waiting for the model in ms | 3 | 3 | 22,325 | 24,936 | +11.7% | +11.3% | too few items | too few to tell | not measured |
| notice | requests | 3 | 3 | 9 | 10 | +11.1% | +10.0% | too few items | too few to tell | not measured |
| notice | fresh input tokens | 3 | 3 | 57,021 | 60,612 | +6.3% | +6.3% | too few items | too few to tell | not measured |
| notice | cached input tokens | 3 | 3 | 106,940 | 132,756 | +24.1% | +21.2% | too few items | too few to tell | not measured |
| notice | output tokens | 3 | 3 | 2,807 | 3,115 | +11.0% | +10.4% | too few items | too few to tell | not measured |
| notice | thinking tokens | 3 | 3 | 568 | 604 | +6.3% | +75.5% | too few items | too few to tell | not measured |
| notice | overused words taken out, whatever was lost, in percent | 3 | 3 | 289.118 | 295 | +2.0% | +2.0% | too few items | not asked | not measured |
| notice | dashes, emoji and other marks taken out in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | not asked | not measured |
| notice | total time in ms | 3 | 3 | 24,155 | 26,739 | +10.7% | +10.3% | too few items | not asked | not measured |
| notice | time waiting for the first token in ms | 3 | 3 | 9,199 | 9,359 | +1.7% | -1.1% | too few items | not asked | not measured |
| notice | time of the model at work in ms | 3 | 3 | 13,095 | 15,581 | +19.0% | +20.5% | too few items | not asked | not measured |
| notice | time in tools in ms | 3 | 3 | 429 | 367 | -14.5% | -13.1% | too few items | not asked | not measured |
| notice | rest of the time in ms | 3 | 3 | 1,432 | 1,432 | 0.0% | +0.5% | too few items | not asked | not measured |
| notice | time to the first answer in ms | 3 | 3 | 24,081 | 26,661 | +10.7% | +10.3% | too few items | not asked | not measured |
| notice | steps | 3 | 3 | 9 | 10 | +11.1% | +10.0% | too few items | not asked | not measured |
| notice | tool calls | 3 | 3 | 6 | 7 | +16.7% | +14.3% | too few items | not asked | not measured |
| notice | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| notice | reasoning calls | 3 | 3 | 3 | 4 | +33.3% | +100.0% | too few items | not asked | not measured |
| notice | tokens from the cache in percent | 3 | 3 | 195.669 | 204.189 | +4.4% | +4.2% | too few items | not asked | not measured |
| notice | tokens from the cache after the first request in percent | 3 | 3 | 287.369 | 288.172 | +0.3% | +0.3% | too few items | not asked | not measured |
| notice | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| several pages | overused words left in percent | 2 | 2 | 3.75 | 3.75 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| several pages | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| several pages | cost in dollars | 2 | 2 | 0.3123 | 0.2993 | -4.2% | -4.4% | too few items | too few to tell | not measured |
| several pages | time waiting for the model in ms | 2 | 2 | 55,068 | 43,745 | -20.6% | -20.1% | too few items | too few to tell | not measured |
| several pages | requests | 2 | 2 | 9 | 8 | -11.1% | -10.5% | too few items | too few to tell | not measured |
| several pages | fresh input tokens | 2 | 2 | 53,459 | 55,018 | +2.9% | +2.6% | too few items | too few to tell | not measured |
| several pages | cached input tokens | 2 | 2 | 139,039 | 122,566 | -11.8% | -10.5% | too few items | too few to tell | not measured |
| several pages | output tokens | 2 | 2 | 8,460 | 6,696 | -20.9% | -20.6% | too few items | too few to tell | not measured |
| several pages | thinking tokens | 2 | 2 | 2,158 | 1,517 | -29.7% | -25.7% | too few items | too few to tell | not measured |
| several pages | overused words taken out, whatever was lost, in percent | 2 | 2 | 196.25 | 196.25 | 0.0% | 0.0% | too few items | not asked | not measured |
| several pages | dashes, emoji and other marks taken out in percent | 2 | 2 | 83.3333 | 150 | +80.0% | +66.7% | too few items | not asked | not measured |
| several pages | total time in ms | 2 | 2 | 57,475 | 45,388 | -21.0% | -20.7% | too few items | not asked | not measured |
| several pages | time waiting for the first token in ms | 2 | 2 | 7,543 | 6,658 | -11.7% | -11.6% | too few items | not asked | not measured |
| several pages | time of the model at work in ms | 2 | 2 | 47,535 | 37,026 | -22.1% | -21.6% | too few items | not asked | not measured |
| several pages | time in tools in ms | 2 | 2 | 1,451 | 711 | -51.0% | -51.3% | too few items | not asked | not measured |
| several pages | rest of the time in ms | 2 | 2 | 946 | 993 | +5.0% | +5.6% | too few items | not asked | not measured |
| several pages | time to the first answer in ms | 2 | 2 | 57,427 | 45,335 | -21.1% | -20.7% | too few items | not asked | not measured |
| several pages | steps | 2 | 2 | 9 | 8 | -11.1% | -10.5% | too few items | not asked | not measured |
| several pages | tool calls | 2 | 2 | 7 | 6 | -14.3% | -13.3% | too few items | not asked | not measured |
| several pages | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| several pages | reasoning calls | 2 | 2 | 5 | 4 | -20.0% | -18.2% | too few items | not asked | not measured |
| several pages | tokens from the cache in percent | 2 | 2 | 143.584 | 138.127 | -3.8% | -3.7% | too few items | not asked | not measured |
| several pages | tokens from the cache after the first request in percent | 2 | 2 | 175.85 | 174.51 | -0.8% | -0.8% | too few items | not asked | not measured |
| several pages | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | overused words left in percent | 2 | 2 | 6.25 | 34.375 | +450.0% | +105.9% | too few items | too few to tell | not measured |
| software | facts kept and nothing added in percent | 2 | 2 | 200 | 198.507 | -0.7% | -0.7% | too few items | too few to tell | not measured |
| software | cost in dollars | 2 | 2 | 0.2711 | 0.2997 | +10.5% | +10.3% | too few items | too few to tell | not measured |
| software | time waiting for the model in ms | 2 | 2 | 42,683 | 48,148 | +12.8% | +11.4% | too few items | too few to tell | not measured |
| software | requests | 2 | 2 | 6 | 6 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| software | fresh input tokens | 2 | 2 | 48,360 | 53,398 | +10.4% | +10.3% | too few items | too few to tell | not measured |
| software | cached input tokens | 2 | 2 | 77,088 | 82,810 | +7.4% | +7.4% | too few items | too few to tell | not measured |
| software | output tokens | 2 | 2 | 6,998 | 7,783 | +11.2% | +11.0% | too few items | too few to tell | not measured |
| software | thinking tokens | 2 | 2 | 1,059 | 1,711 | +61.6% | +41.0% | too few items | too few to tell | not measured |
| software | overused words taken out, whatever was lost, in percent | 2 | 2 | 193.75 | 190.625 | -1.6% | -1.7% | too few items | not asked | not measured |
| software | dashes, emoji and other marks taken out in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | total time in ms | 2 | 2 | 86,717 | 94,281 | +8.7% | +3.1% | too few items | not asked | not measured |
| software | time waiting for the first token in ms | 2 | 2 | 5,277 | 5,320 | +0.8% | +0.8% | too few items | not asked | not measured |
| software | time of the model at work in ms | 2 | 2 | 37,449 | 42,911 | +14.6% | +12.9% | too few items | not asked | not measured |
| software | time in tools in ms | 2 | 2 | 42,917 | 44,563 | +3.8% | -4.1% | too few items | not asked | not measured |
| software | rest of the time in ms | 2 | 2 | 1,074 | 1,487 | +38.5% | +31.3% | too few items | not asked | not measured |
| software | time to the first answer in ms | 2 | 2 | 86,670 | 33,453 | -61.4% | -52.5% | too few items | not asked | not measured |
| software | steps | 2 | 2 | 6 | 6 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | tool calls | 2 | 2 | 4 | 4 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | reasoning calls | 2 | 2 | 4 | 4 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | tokens from the cache in percent | 2 | 2 | 122.899 | 121.626 | -1.0% | -1.0% | too few items | not asked | not measured |
| software | tokens from the cache after the first request in percent | 2 | 2 | 170.505 | 167.215 | -1.9% | -1.9% | too few items | not asked | not measured |
| software | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |

## Every item: overused words left in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 0 | 0 | 0 |
| `dryer-repair` | 5.55556 | 5.55556 | 0 |
| `ferry-timetable` | 5.88235 | 5.88235 | 0 |
| `power-cut` | 3.57143 | 3.57143 | 3.57143 |
| `repair-cafe` | 0 | 0 | 0 |
| `rowing-club` | 0 | 0 | 0 |
| `rye-bread` | 5 | 5 | 5 |
| `school-garden` | 3.57143 | 3.57143 | 3.57143 |
| `tool-release` | 0 | 0 | 0 |
| `tower-clock` | 0 | 0 | 0 |
| `tide-package` | 4.6875 | 6.25 | 34.375 |
| `walking-trail` | 5 | 3.75 | 3.75 |

## Every item: facts kept and nothing added in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 100 | 100 | 100 |
| `dryer-repair` | 100 | 100 | 100 |
| `ferry-timetable` | 100 | 100 | 100 |
| `power-cut` | 100 | 100 | 100 |
| `repair-cafe` | 100 | 100 | 100 |
| `rowing-club` | 100 | 100 | 100 |
| `rye-bread` | 100 | 100 | 100 |
| `school-garden` | 100 | 100 | 100 |
| `tool-release` | 100 | 100 | 100 |
| `tower-clock` | 100 | 100 | 100 |
| `tide-package` | 100 | 100 | 98.5075 |
| `walking-trail` | 100 | 100 | 100 |

## Every item: cost in dollars

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 0.100981 | 0.100108 | 0.104279 |
| `dryer-repair` | 0.0938438 | 0.101306 | 0.100131 |
| `ferry-timetable` | 0.0884729 | 0.0900469 | 0.0995058 |
| `power-cut` | 0.104378 | 0.106032 | 0.109663 |
| `repair-cafe` | 0.149612 | 0.152657 | 0.160585 |
| `rowing-club` | 0.106136 | 0.102731 | 0.117373 |
| `rye-bread` | 0.0875135 | 0.0873867 | 0.0916231 |
| `school-garden` | 0.100297 | 0.106036 | 0.10857 |
| `tool-release` | 0.142196 | 0.136725 | 0.140638 |
| `tower-clock` | 0.0904445 | 0.0893784 | 0.0957047 |
| `tide-package` | 0.135647 | 0.13438 | 0.159041 |
| `walking-trail` | 0.151606 | 0.159646 | 0.138672 |

## Every item: time waiting for the model in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 12,062 | 12,330 | 11,849 |
| `dryer-repair` | 9,507 | 12,543 | 11,210 |
| `ferry-timetable` | 7,436 | 7,832 | 9,011 |
| `power-cut` | 15,849 | 15,099 | 14,823 |
| `repair-cafe` | 23,010 | 24,776 | 22,390 |
| `rowing-club` | 12,365 | 13,760 | 15,137 |
| `rye-bread` | 6,689 | 6,453 | 6,878 |
| `school-garden` | 11,352 | 14,384 | 13,538 |
| `tool-release` | 22,619 | 22,112 | 20,389 |
| `tower-clock` | 8,139 | 8,040 | 9,047 |
| `tide-package` | 22,294 | 20,571 | 27,759 |
| `walking-trail` | 28,692 | 30,292 | 21,355 |

## Every item: requests

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 3 | 3 | 3 |
| `dryer-repair` | 4 | 5 | 4 |
| `ferry-timetable` | 3 | 3 | 4 |
| `power-cut` | 3 | 3 | 3 |
| `repair-cafe` | 4 | 4 | 4 |
| `rowing-club` | 3 | 3 | 4 |
| `rye-bread` | 3 | 3 | 3 |
| `school-garden` | 3 | 3 | 3 |
| `tool-release` | 4 | 3 | 3 |
| `tower-clock` | 3 | 3 | 3 |
| `tide-package` | 3 | 3 | 3 |
| `walking-trail` | 5 | 5 | 4 |

## Every item: fresh input tokens

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 20,252 | 20,006 | 21,006 |
| `dryer-repair` | 19,289 | 19,627 | 20,385 |
| `ferry-timetable` | 18,931 | 19,108 | 20,759 |
| `power-cut` | 20,285 | 20,347 | 21,535 |
| `repair-cafe` | 26,570 | 27,071 | 29,684 |
| `rowing-club` | 21,439 | 20,088 | 23,026 |
| `rye-bread` | 18,881 | 18,883 | 19,815 |
| `school-garden` | 20,204 | 20,563 | 21,497 |
| `tool-release` | 24,476 | 23,863 | 25,326 |
| `tower-clock` | 19,163 | 19,030 | 20,038 |
| `tide-package` | 24,557 | 24,497 | 28,072 |
| `walking-trail` | 25,266 | 26,388 | 25,334 |

## Every item: cached input tokens

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 36,253 | 36,058 | 37,973 |
| `dryer-repair` | 53,638 | 72,776 | 56,668 |
| `ferry-timetable` | 35,609 | 35,669 | 57,658 |
| `power-cut` | 36,304 | 36,356 | 38,646 |
| `repair-cafe` | 57,483 | 57,794 | 63,549 |
| `rowing-club` | 36,224 | 36,010 | 60,746 |
| `rye-bread` | 35,615 | 35,667 | 37,551 |
| `school-garden` | 36,431 | 36,355 | 38,441 |
| `tool-release` | 61,683 | 37,949 | 39,958 |
| `tower-clock` | 35,745 | 35,604 | 37,547 |
| `tide-package` | 39,013 | 39,139 | 42,852 |
| `walking-trail` | 80,722 | 81,245 | 59,017 |

## Every item: output tokens

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 1,636 | 1,649 | 1,647 |
| `dryer-repair` | 1,134 | 1,554 | 1,294 |
| `ferry-timetable` | 920 | 1,006 | 1,072 |
| `power-cut` | 1,962 | 2,102 | 1,967 |
| `repair-cafe` | 3,760 | 3,861 | 3,551 |
| `rowing-club` | 1,677 | 1,879 | 1,921 |
| `rye-bread` | 844 | 830 | 862 |
| `school-garden` | 1,585 | 2,016 | 1,875 |
| `tool-release` | 3,814 | 3,749 | 3,535 |
| `tower-clock` | 1,023 | 971 | 1,181 |
| `tide-package` | 3,353 | 3,249 | 4,248 |
| `walking-trail` | 4,249 | 4,599 | 3,145 |

## Every item: thinking tokens

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 424 | 389 | 461 |
| `dryer-repair` | 266 | 470 | 401 |
| `ferry-timetable` | 182 | 292 | 191 |
| `power-cut` | 707 | 753 | 763 |
| `repair-cafe` | 305 | 723 | 671 |
| `rowing-club` | 519 | 767 | 733 |
| `rye-bread` | 55 | 0 | 119 |
| `school-garden` | 245 | 593 | 530 |
| `tool-release` | 261 | 383 | 399 |
| `tower-clock` | 274 | 276 | 294 |
| `tide-package` | 752 | 676 | 1,312 |
| `walking-trail` | 1,313 | 1,435 | 846 |

## Every item: overused words taken out, whatever was lost, in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 100 | 100 | 100 |
| `dryer-repair` | 94.4444 | 94.4444 | 100 |
| `ferry-timetable` | 94.1176 | 94.1176 | 100 |
| `power-cut` | 96.4286 | 96.4286 | 96.4286 |
| `repair-cafe` | 100 | 100 | 100 |
| `rowing-club` | 100 | 100 | 100 |
| `rye-bread` | 95 | 95 | 95 |
| `school-garden` | 96.4286 | 96.4286 | 96.4286 |
| `tool-release` | 100 | 100 | 100 |
| `tower-clock` | 100 | 100 | 100 |
| `tide-package` | 95.3125 | 93.75 | 90.625 |
| `walking-trail` | 95 | 96.25 | 96.25 |

## Every item: dashes, emoji and other marks taken out in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 100 | 100 | 100 |
| `dryer-repair` | 100 | 100 | 100 |
| `ferry-timetable` | 100 | 100 | 100 |
| `power-cut` | 100 | 100 | 100 |
| `repair-cafe` | 33.3333 | 33.3333 | 100 |
| `rowing-club` | 40 | 40 | 100 |
| `rye-bread` | 100 | 100 | 100 |
| `school-garden` | 40 | 40 | 100 |
| `tool-release` | 100 | 100 | 100 |
| `tower-clock` | 100 | 100 | 100 |
| `tide-package` | 100 | 100 | 100 |
| `walking-trail` | 37.5 | 50 | 50 |

## Every item: total time in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 12,899 | 13,199 | 12,654 |
| `dryer-repair` | 10,186 | 13,578 | 12,352 |
| `ferry-timetable` | 8,327 | 8,509 | 9,708 |
| `power-cut` | 16,846 | 16,010 | 15,754 |
| `repair-cafe` | 24,087 | 26,113 | 23,279 |
| `rowing-club` | 13,624 | 14,422 | 16,379 |
| `rye-bread` | 7,573 | 7,061 | 7,429 |
| `school-garden` | 11,918 | 14,903 | 14,107 |
| `tool-release` | 23,414 | 22,685 | 21,076 |
| `tower-clock` | 8,689 | 8,585 | 9,602 |
| `tide-package` | 64,243 | 64,032 | 73,205 |
| `walking-trail` | 29,506 | 31,362 | 22,109 |

## Every item: time waiting for the first token in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 2,659 | 2,812 | 2,637 |
| `dryer-repair` | 3,231 | 5,975 | 3,797 |
| `ferry-timetable` | 2,675 | 2,597 | 4,283 |
| `power-cut` | 2,715 | 2,556 | 2,513 |
| `repair-cafe` | 3,601 | 3,507 | 3,227 |
| `rowing-club` | 3,842 | 2,544 | 3,140 |
| `rye-bread` | 3,577 | 3,391 | 2,403 |
| `school-garden` | 2,616 | 2,549 | 2,800 |
| `tool-release` | 5,238 | 2,657 | 2,565 |
| `tower-clock` | 2,522 | 3,211 | 2,673 |
| `tide-package` | 2,853 | 2,620 | 2,755 |
| `walking-trail` | 4,218 | 4,036 | 3,431 |

## Every item: time of the model at work in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 9,431 | 9,535 | 9,191 |
| `dryer-repair` | 6,266 | 6,651 | 7,383 |
| `ferry-timetable` | 4,738 | 5,229 | 4,750 |
| `power-cut` | 13,227 | 12,580 | 12,295 |
| `repair-cafe` | 19,411 | 21,272 | 19,102 |
| `rowing-club` | 8,444 | 11,079 | 11,946 |
| `rye-bread` | 3,154 | 3,056 | 4,475 |
| `school-garden` | 8,720 | 11,815 | 10,746 |
| `tool-release` | 17,476 | 19,403 | 17,870 |
| `tower-clock` | 5,607 | 4,810 | 6,356 |
| `tide-package` | 19,553 | 18,046 | 25,041 |
| `walking-trail` | 24,476 | 26,263 | 17,924 |

## Every item: time in tools in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 130 | 174 | 154 |
| `dryer-repair` | 127 | 350 | 258 |
| `ferry-timetable` | 370 | 132 | 166 |
| `power-cut` | 176 | 121 | 101 |
| `repair-cafe` | 620 | 915 | 456 |
| `rowing-club` | 709 | 284 | 695 |
| `rye-bread` | 298 | 200 | 111 |
| `school-garden` | 108 | 92 | 99 |
| `tool-release` | 275 | 173 | 153 |
| `tower-clock` | 73 | 97 | 90 |
| `tide-package` | 41,298 | 42,744 | 44,410 |
| `walking-trail` | 327 | 536 | 255 |

## Every item: rest of the time in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 679 | 678 | 672 |
| `dryer-repair` | 562 | 602 | 914 |
| `ferry-timetable` | 544 | 551 | 509 |
| `power-cut` | 728 | 753 | 845 |
| `repair-cafe` | 455 | 419 | 494 |
| `rowing-club` | 629 | 515 | 598 |
| `rye-bread` | 544 | 414 | 440 |
| `school-garden` | 474 | 447 | 462 |
| `tool-release` | 425 | 452 | 488 |
| `tower-clock` | 487 | 467 | 483 |
| `tide-package` | 539 | 622 | 999 |
| `walking-trail` | 485 | 527 | 499 |

## Every item: time to the first answer in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 12,871 | 13,175 | 12,598 |
| `dryer-repair` | 10,168 | 13,544 | 12,060 |
| `ferry-timetable` | 8,302 | 8,489 | 9,681 |
| `power-cut` | 16,825 | 15,988 | 15,726 |
| `repair-cafe` | 5,797 | 26,085 | 23,253 |
| `rowing-club` | 13,602 | 14,394 | 16,361 |
| `rye-bread` | 7,553 | 7,030 | 7,399 |
| `school-garden` | 11,890 | 14,883 | 14,088 |
| `tool-release` | 23,390 | 22,658 | 21,050 |
| `tower-clock` | 8,657 | 8,562 | 9,581 |
| `tide-package` | 64,215 | 64,012 | 12,403 |
| `walking-trail` | 29,487 | 31,342 | 22,082 |

## Every item: steps

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 3 | 3 | 3 |
| `dryer-repair` | 4 | 5 | 4 |
| `ferry-timetable` | 3 | 3 | 4 |
| `power-cut` | 3 | 3 | 3 |
| `repair-cafe` | 4 | 4 | 4 |
| `rowing-club` | 3 | 3 | 4 |
| `rye-bread` | 3 | 3 | 3 |
| `school-garden` | 3 | 3 | 3 |
| `tool-release` | 4 | 3 | 3 |
| `tower-clock` | 3 | 3 | 3 |
| `tide-package` | 3 | 3 | 3 |
| `walking-trail` | 5 | 5 | 4 |

## Every item: tool calls

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 2 | 2 | 2 |
| `dryer-repair` | 3 | 4 | 3 |
| `ferry-timetable` | 2 | 2 | 3 |
| `power-cut` | 2 | 2 | 2 |
| `repair-cafe` | 3 | 3 | 3 |
| `rowing-club` | 2 | 2 | 3 |
| `rye-bread` | 2 | 2 | 2 |
| `school-garden` | 2 | 2 | 2 |
| `tool-release` | 3 | 2 | 2 |
| `tower-clock` | 2 | 2 | 2 |
| `tide-package` | 2 | 2 | 2 |
| `walking-trail` | 4 | 4 | 3 |

## Every item: commands that asked the internet

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 0 | 0 | 0 |
| `dryer-repair` | 0 | 0 | 0 |
| `ferry-timetable` | 0 | 0 | 0 |
| `power-cut` | 0 | 0 | 0 |
| `repair-cafe` | 0 | 0 | 0 |
| `rowing-club` | 0 | 0 | 0 |
| `rye-bread` | 0 | 0 | 0 |
| `school-garden` | 0 | 0 | 0 |
| `tool-release` | 0 | 0 | 0 |
| `tower-clock` | 0 | 0 | 0 |
| `tide-package` | 0 | 0 | 0 |
| `walking-trail` | 0 | 0 | 0 |

## Every item: reasoning calls

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 2 | 2 | 2 |
| `dryer-repair` | 2 | 2 | 2 |
| `ferry-timetable` | 2 | 2 | 1 |
| `power-cut` | 2 | 2 | 2 |
| `repair-cafe` | 2 | 2 | 2 |
| `rowing-club` | 1 | 2 | 3 |
| `rye-bread` | 1 | 0 | 1 |
| `school-garden` | 2 | 2 | 2 |
| `tool-release` | 2 | 2 | 2 |
| `tower-clock` | 2 | 1 | 2 |
| `tide-package` | 2 | 2 | 2 |
| `walking-trail` | 3 | 3 | 2 |

## Every item: tokens from the cache in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 64.1589 | 64.3158 | 64.3839 |
| `dryer-repair` | 73.5503 | 78.7593 | 73.5442 |
| `ferry-timetable` | 65.2897 | 65.1167 | 73.5274 |
| `power-cut` | 64.1538 | 64.1165 | 64.2163 |
| `repair-cafe` | 68.389 | 68.1011 | 68.1615 |
| `rowing-club` | 62.8202 | 64.1912 | 72.5135 |
| `rye-bread` | 65.3534 | 65.3841 | 65.4586 |
| `school-garden` | 64.3259 | 63.8726 | 64.1346 |
| `tool-release` | 71.5921 | 61.3942 | 61.2064 |
| `tower-clock` | 65.0998 | 65.1682 | 65.2027 |
| `tide-package` | 61.3701 | 61.5045 | 60.4196 |
| `walking-trail` | 76.1615 | 75.4834 | 69.966 |

## Every item: tokens from the cache after the first request in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 92.7519 | 93.3685 | 93.5733 |
| `dryer-repair` | 96.6816 | 97.1266 | 96.708 |
| `ferry-timetable` | 95.9113 | 95.53 | 96.0454 |
| `power-cut` | 92.987 | 92.9108 | 93.0579 |
| `repair-cafe` | 86.2732 | 85.7287 | 84.9302 |
| `rowing-club` | 90.0893 | 93.2467 | 93.0189 |
| `rye-bread` | 96.031 | 96.0986 | 96.3118 |
| `school-garden` | 92.9647 | 92.1663 | 92.6602 |
| `tool-release` | 89.7625 | 85.5767 | 85.302 |
| `tower-clock` | 95.3505 | 95.7406 | 95.8149 |
| `tide-package` | 84.728 | 84.9279 | 81.9131 |
| `walking-trail` | 91.1783 | 90.121 | 89.5799 |

## Every item: cache breaks

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 0 | 0 | 0 |
| `dryer-repair` | 0 | 0 | 0 |
| `ferry-timetable` | 0 | 0 | 0 |
| `power-cut` | 0 | 0 | 0 |
| `repair-cafe` | 0 | 0 | 0 |
| `rowing-club` | 0 | 0 | 0 |
| `rye-bread` | 0 | 0 | 0 |
| `school-garden` | 0 | 0 | 0 |
| `tool-release` | 0 | 0 | 0 |
| `tower-clock` | 0 | 0 | 0 |
| `tide-package` | 0 | 0 | 0 |
| `walking-trail` | 0 | 0 | 0 |

## Every item: right answer

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dryer-repair` | 1 of 1 | 1 of 1 | 1 of 1 |
| `ferry-timetable` | 1 of 1 | 1 of 1 | 1 of 1 |
| `power-cut` | 1 of 1 | 1 of 1 | 1 of 1 |
| `repair-cafe` | 1 of 1 | 1 of 1 | 1 of 1 |
| `rowing-club` | 1 of 1 | 1 of 1 | 1 of 1 |
| `rye-bread` | 1 of 1 | 1 of 1 | 1 of 1 |
| `school-garden` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tool-release` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tower-clock` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tide-package` | 1 of 1 | 1 of 1 | 0 of 1 |
| `walking-trail` | 1 of 1 | 1 of 1 | 1 of 1 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
