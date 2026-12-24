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
| **Runs** | 5 per job and side, 180 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | The words left are counted only in texts that kept every fact; a text that lost one counts as if no word had been taken out. A job is right when every fact is still there, nothing was added, and at least half of the overused words are gone. |
| **Who judges** | a program without a model: it looks for every fact of the old text in the new one, and for names and numbers that are new, and it counts the words of a published list of words that models use too often |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twelve jobs in English with invented people and places, one agent, one model and one effort. A model wrote the texts for this test from lists of facts. Nobody judged whether a text has a voice or whether a reader likes it. The counted words are the 301 of a study about scientific abstracts. The twelve texts hold 452 of them in 8,495 words, so there is much to take out. Some are ordinary words, such as across and holds, so a good text can keep a few. Words inside a sentence that somebody said do not count. The program looks for each fact in many ways of saying it, and it can miss one that is said in a very unusual way; that text then counts as if no word had been taken out. AI models who did not know the sides read 531 of the 8,430 facts in the 180 texts. The program was wrong about 17 of the 23 that it had called lost and about none of the 508 others that they read, of 8,407; its checks were repaired, and all texts were judged again. In 5 of the 180 texts both found something new, which the program sees only when it is a name or a number. Before the first session we promised to call a result proven only when it is the same in at least 11 of the 12 jobs. The program of all tests leaves out the jobs in which nothing moved, so its word proven can rest on fewer. Then the promise counts, and the page of this test says so. The skill is one of many in a plugin, and only its own file was installed. Version tested: the file of commit 200f83121db3. |

## Scoreboard

| Side | Quality | overused words left in percent | overused words left in percent, typical change | facts kept and nothing added in percent | facts kept and nothing added in percent, typical change | cost in dollars | cost in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | requests | requests, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | overused words taken out, whatever was lost, in percent | overused words taken out, whatever was lost, in percent, typical change | dashes, emoji and other marks taken out in percent | dashes, emoji and other marks taken out in percent, typical change | total time in ms | total time in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | time in tools in ms | time in tools in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | time to the first answer in ms | time to the first answer in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-skill (the reference) | right answer: 57 of 60 (95.0%, interval 86.3% to 98.3%) | 56.3803 | the reference | 1,197 | the reference | 1.3405 | the reference | 174,629 | the reference | 40 | the reference | 259,476 | the reference | 522,548 | the reference | 25,051 | the reference | 5,083 | the reference | 1,169 | the reference | 945 | the reference | 210,655 | the reference | 38,641 | the reference | 135,722 | the reference | 29,848 | the reference | 6,443 | the reference | 201,096 | the reference | 40 | the reference | 28 | the reference | 0 | the reference | 22.4 | the reference | 793.352 | the reference | 1,102 | the reference | 0 | the reference |
| plain-sentence | right answer: 60 of 60 (100.0%, interval 94.0% to 100.0%) | 34.704 | +8.3% (-30.4% to +101.4%) | 1,200 | +0.2% (0.0% to +2.0%) | 1.3626 | +1.6% (-1.2% to +3.2%) | 185,710 | +7.0% (+0.5% to +10.8%) | 40.4 | +0.9% (-3.6% to +5.1%) | 260,526 | +0.3% (-1.0% to +2.0%) | 529,858 | +1.3% (-6.5% to +8.5%) | 26,766 | +8.0% (-0.2% to +12.3%) | 6,395 | +33.4% (+18.3% to +52.8%) | 1,165 | -0.3% (-1.1% to +0.6%) | 935.333 | -2.9% (-23.5% to +5.2%) | 227,722 | +6.8% (+1.3% to +11.0%) | 38,931 | +1.2% (-9.6% to +12.4%) | 146,741 | +10.0% (+4.0% to +16.2%) | 35,948 | -12.5% (-33.6% to +9.8%) | 6,102 | -4.3% (-12.8% to +1.8%) | 226,288 | +10.7% (+5.1% to +19.5%) | 40.4 | +0.9% (-3.6% to +5.1%) | 28.4 | +1.3% (-5.2% to +7.5%) | 0 | none in most jobs | 23 | +3.0% (-3.4% to +12.4%) | 794.613 | +0.2% (-1.8% to +2.0%) | 1,102 | 0.0% (-0.5% to +0.4%) | 0 | none in most jobs |
| unslop | right answer: 58 of 60 (96.7%, interval 88.6% to 99.1%) | 58.3749 | -5.4% (-54.2% to +27.6%) | 1,198 | +0.1% (0.0% to +0.1%) | 1.4144 | +5.7% (+3.8% to +7.8%) | 185,238 | +7.0% (+3.2% to +10.0%) | 40.6 | +1.8% (-3.0% to +6.6%) | 273,304 | +5.3% (+4.0% to +8.0%) | 560,159 | +8.2% (-0.7% to +16.8%) | 26,533 | +7.2% (+3.0% to +11.3%) | 7,053 | +45.1% (+29.5% to +62.0%) | 1,167 | -0.2% (-0.9% to +0.5%) | 1,124 | +23.1% (+8.8% to +55.2%) | 227,533 | +6.9% (+3.4% to +10.7%) | 37,209 | -2.9% (-10.9% to +4.4%) | 147,835 | +10.6% (+6.7% to +15.1%) | 36,224 | -11.9% (-29.3% to +17.1%) | 6,265 | -2.1% (-9.4% to +7.1%) | 206,050 | +5.1% (+0.2% to +8.5%) | 40.6 | +1.8% (-3.0% to +6.6%) | 28.8 | +3.5% (-2.2% to +10.8%) | 0 | none in most jobs | 23.4 | +5.2% (-1.5% to +14.0%) | 799.082 | +0.7% (-1.6% to +2.9%) | 1,104 | +0.1% (-0.9% to +0.8%) | 0 | none in most jobs |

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

**Use of the tool.** 60 of 60 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- right answer: 58 of 60 (96.7%, interval 88.6% to 99.1%), against 57 of 60 (95.0%, interval 86.3% to 98.3%); difference +1.7 points, 95% interval -6.0 to +10.0: held on these jobs; no project has fewer right answers than before

**Evidence for the thesis**

- quality, right answer: held on these jobs
- overused words left in percent: typically -5.4%; 95% interval: -54.2% to +27.6%

**Evidence against it, or that weakens it**

- better in 2 items, worse in 5, equal in 5 (a change of less than 1% counts as equal); a fair coin would split 7 items at least this unevenly with probability 0.4531
- 5 of 12 items changed by less than that; the median change is 0.0%
- facts kept and nothing added in percent: +0.1% (0.0% to +0.1%), no change
- cost in dollars: +5.7% (+3.8% to +7.8%), more expensive
- time waiting for the model in ms: +7.0% (+3.2% to +10.0%), not proven
- requests: +1.8% (-3.0% to +6.6%), not proven
- fresh input tokens: +5.3% (+4.0% to +8.0%), more fresh input tokens
- cached input tokens: +8.2% (-0.7% to +16.8%), not proven
- output tokens: +7.2% (+3.0% to +11.3%), not proven
- thinking tokens: +45.1% (+29.5% to +62.0%), more thinking tokens

**Attempts to overturn the answer on overused words left in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.8750 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.4531

**What would change the answer on overused words left in percent:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on overused words left in percent:** a real change of -66.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### plain-sentence vs no-skill

**Second question.**

**Thesis.** One plain sentence leaves fewer overused words than the request alone, in texts that keep every fact.

**Verdict: not proven.**

**Quality first**

- right answer: 60 of 60 (100.0%, interval 94.0% to 100.0%), against 57 of 60 (95.0%, interval 86.3% to 98.3%); difference +5.0 points, 95% interval -2.9 to +13.7: held on these jobs; no project has fewer right answers than before

**Evidence for the thesis**

- quality, right answer: held on these jobs
- overused words left in percent: typically +8.3%; 95% interval: -30.4% to +101.4%

**Evidence against it, or that weakens it**

- better in 4 items, worse in 4, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 8 items at least this unevenly with probability 1.0000
- 4 of 12 items changed by less than that; the median change is 0.0%
- facts kept and nothing added in percent: +0.2% (0.0% to +2.0%), not proven
- cost in dollars: +1.6% (-1.2% to +3.2%), not proven
- time waiting for the model in ms: +7.0% (+0.5% to +10.8%), not proven
- requests: +0.9% (-3.6% to +5.1%), not proven
- fresh input tokens: +0.3% (-1.0% to +2.0%), not proven
- cached input tokens: +1.3% (-6.5% to +8.5%), not proven
- output tokens: +8.0% (-0.2% to +12.3%), not proven
- thinking tokens: +33.4% (+18.3% to +52.8%), not proven

**Attempts to overturn the answer on overused words left in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.7031 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on overused words left in percent:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on overused words left in percent:** no change, however large, because the results of the items lie too far apart.

### unslop vs plain-sentence

**Second question.**

**Thesis.** The skill leaves fewer overused words than one plain sentence, in texts that keep every fact.

**Verdict: not proven.**

**Use of the tool.** 60 of 60 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- right answer: 58 of 60 (96.7%, interval 88.6% to 99.1%), against 60 of 60 (100.0%, interval 94.0% to 100.0%); difference -3.3 points, 95% interval -11.4 to +2.9: not proven; the largest loss in one project: ferry-timetable, 5 of 5 right with plain-sentence and 4 of 5 with unslop

**Evidence for the thesis**

- overused words left in percent: typically -7.8%; 95% interval: -69.9% to +55.3%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 3 items, worse in 6, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.5078
- 3 of 12 items changed by less than that; the median change is +6.9%
- facts kept and nothing added in percent: -0.2% (-0.9% to 0.0%), not proven
- cost in dollars: +4.0% (+0.7% to +5.8%), not proven
- time waiting for the model in ms: 0.0% (-3.9% to +4.1%), not proven
- requests: +0.8% (-2.0% to +4.0%), not proven
- fresh input tokens: +5.0% (+2.2% to +6.5%), not proven
- cached input tokens: +6.9% (+1.7% to +12.4%), not proven
- output tokens: -0.7% (-5.5% to +4.3%), not proven
- thinking tokens: +8.7% (+2.7% to +19.3%), not proven

**Attempts to overturn the answer on overused words left in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.8438 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on overused words left in percent:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on overused words left in percent:** a real change of -88.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| unslop vs no-skill | right answer | 57 of 60 (95.0%, interval 86.3% to 98.3%) | 58 of 60 (96.7%, interval 88.6% to 99.1%) | +1.7 points, 95% interval -6.0 to +10.0 | 1 / 0 / 11 | 1.0000 | **held on these jobs** |
| plain-sentence vs no-skill | right answer | 57 of 60 (95.0%, interval 86.3% to 98.3%) | 60 of 60 (100.0%, interval 94.0% to 100.0%) | +5.0 points, 95% interval -2.9 to +13.7 | 2 / 0 / 10 | 0.2500 | **held on these jobs** |
| unslop vs plain-sentence | right answer | 60 of 60 (100.0%, interval 94.0% to 100.0%) | 58 of 60 (96.7%, interval 88.6% to 99.1%) | -3.3 points, 95% interval -11.4 to +2.9 | 0 / 2 / 10 | 0.5000 | **not proven** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| unslop vs no-skill | overused words left in percent | 56.3803 | 58.3749 | +3.5% | 0.0% | -5.4% | -54.2% to +27.6% | 2 / 5 / 5 | 0.4531 | 0 | not proven |
| unslop vs no-skill | facts kept and nothing added in percent | 1,197 | 1,198 | +0.1% | 0.0% | +0.1% | 0.0% to +0.1% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| unslop vs no-skill | cost in dollars | 1.3405 | 1.4144 | +5.5% | +5.7% | +5.7% | +3.8% to +7.8% | 0 / 11 / 1 | 0.0010 | 0 | more expensive |
| unslop vs no-skill | time waiting for the model in ms | 174,629 | 185,238 | +6.1% | +8.1% | +7.0% | +3.2% to +10.0% | 1 / 10 / 1 | 0.0117 | 0 | not proven |
| unslop vs no-skill | requests | 40 | 40.6 | +1.5% | 0.0% | +1.8% | -3.0% to +6.6% | 3 / 5 / 4 | 0.7266 | 0 | not proven |
| unslop vs no-skill | fresh input tokens | 259,476 | 273,304 | +5.3% | +4.8% | +5.3% | +4.0% to +8.0% | 0 / 12 / 0 | 0.0005 | 0 | more fresh input tokens |
| unslop vs no-skill | cached input tokens | 522,548 | 560,159 | +7.2% | +6.3% | +8.2% | -0.7% to +16.8% | 3 / 9 / 0 | 0.1460 | 0 | not proven |
| unslop vs no-skill | output tokens | 25,051 | 26,533 | +5.9% | +8.4% | +7.2% | +3.0% to +11.3% | 1 / 10 / 1 | 0.0117 | 0 | not proven |
| unslop vs no-skill | thinking tokens | 5,083 | 7,053 | +38.8% | +51.2% | +45.1% | +29.5% to +62.0% | 0 / 12 / 0 | 0.0005 | 0 | more thinking tokens |
| unslop vs no-skill | overused words taken out, whatever was lost, in percent | 1,169 | 1,167 | -0.2% | 0.0% | -0.2% | -0.9% to +0.5% | 1 / 3 / 8 | 0.6250 | 0 | not asked |
| unslop vs no-skill | dashes, emoji and other marks taken out in percent | 945 | 1,124 | +18.9% | +19.2% | +23.1% | +8.8% to +55.2% | 7 / 0 / 5 | 0.0156 | 0 | not asked |
| unslop vs no-skill | total time in ms | 210,655 | 227,533 | +8.0% | +7.2% | +6.9% | +3.4% to +10.7% | 1 / 10 / 1 | 0.0117 | 0 | not asked |
| unslop vs no-skill | time waiting for the first token in ms | 38,641 | 37,209 | -3.7% | -1.7% | -2.9% | -10.9% to +4.4% | 6 / 4 / 2 | 0.7539 | 0 | not asked |
| unslop vs no-skill | time of the model at work in ms | 135,722 | 147,835 | +8.9% | +9.2% | +10.6% | +6.7% to +15.1% | 0 / 11 / 1 | 0.0010 | 0 | not asked |
| unslop vs no-skill | time in tools in ms | 29,848 | 36,224 | +21.4% | -17.0% | -11.9% | -29.3% to +17.1% | 9 / 3 / 0 | 0.1460 | 0 | not asked |
| unslop vs no-skill | rest of the time in ms | 6,443 | 6,265 | -2.8% | -2.7% | -2.1% | -9.4% to +7.1% | 7 / 3 / 2 | 0.3438 | 0 | not asked |
| unslop vs no-skill | time to the first answer in ms | 201,096 | 206,050 | +2.5% | +7.3% | +5.1% | +0.2% to +8.5% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| unslop vs no-skill | steps | 40 | 40.6 | +1.5% | 0.0% | +1.8% | -3.0% to +6.6% | 3 / 5 / 4 | 0.7266 | 0 | not asked |
| unslop vs no-skill | tool calls | 28 | 28.8 | +2.9% | 0.0% | +3.5% | -2.2% to +10.8% | 3 / 5 / 4 | 0.7266 | 0 | not asked |
| unslop vs no-skill | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| unslop vs no-skill | reasoning calls | 22.4 | 23.4 | +4.5% | 0.0% | +5.2% | -1.5% to +14.0% | 2 / 5 / 5 | 0.4531 | 0 | not asked |
| unslop vs no-skill | tokens from the cache in percent | 793.352 | 799.082 | +0.7% | +0.5% | +0.7% | -1.6% to +2.9% | 5 / 4 / 3 | 1.0000 | 0 | not asked |
| unslop vs no-skill | tokens from the cache after the first request in percent | 1,102 | 1,104 | +0.2% | +0.3% | +0.1% | -0.9% to +0.8% | 2 / 2 / 8 | 1.0000 | 0 | not asked |
| unslop vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| plain-sentence vs no-skill | overused words left in percent | 56.3803 | 34.704 | -38.4% | 0.0% | +8.3% | -30.4% to +101.4% | 4 / 4 / 4 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | facts kept and nothing added in percent | 1,197 | 1,200 | +0.2% | 0.0% | +0.2% | 0.0% to +2.0% | 1 / 0 / 11 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | cost in dollars | 1.3405 | 1.3626 | +1.6% | +1.8% | +1.6% | -1.2% to +3.2% | 2 / 8 / 2 | 0.1094 | 0 | not proven |
| plain-sentence vs no-skill | time waiting for the model in ms | 174,629 | 185,710 | +6.3% | +9.0% | +7.0% | +0.5% to +10.8% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| plain-sentence vs no-skill | requests | 40 | 40.4 | +1.0% | 0.0% | +0.9% | -3.6% to +5.1% | 3 / 5 / 4 | 0.7266 | 0 | not proven |
| plain-sentence vs no-skill | fresh input tokens | 259,476 | 260,526 | +0.4% | +0.3% | +0.3% | -1.0% to +2.0% | 3 / 4 / 5 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | cached input tokens | 522,548 | 529,858 | +1.4% | -0.1% | +1.3% | -6.5% to +8.5% | 4 / 5 / 3 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | output tokens | 25,051 | 26,766 | +6.8% | +10.6% | +8.0% | -0.2% to +12.3% | 2 / 10 / 0 | 0.0386 | 0 | not proven |
| plain-sentence vs no-skill | thinking tokens | 5,083 | 6,395 | +25.8% | +34.4% | +33.4% | +18.3% to +52.8% | 1 / 11 / 0 | 0.0063 | 0 | not proven |
| plain-sentence vs no-skill | overused words taken out, whatever was lost, in percent | 1,169 | 1,165 | -0.3% | 0.0% | -0.3% | -1.1% to +0.6% | 1 / 3 / 8 | 0.6250 | 0 | not asked |
| plain-sentence vs no-skill | dashes, emoji and other marks taken out in percent | 945 | 935.333 | -1.0% | 0.0% | -2.9% | -23.5% to +5.2% | 3 / 2 / 7 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | total time in ms | 210,655 | 227,722 | +8.1% | +6.8% | +6.8% | +1.3% to +11.0% | 2 / 10 / 0 | 0.0386 | 0 | not asked |
| plain-sentence vs no-skill | time waiting for the first token in ms | 38,641 | 38,931 | +0.7% | +2.0% | +1.2% | -9.6% to +12.4% | 5 / 7 / 0 | 0.7744 | 0 | not asked |
| plain-sentence vs no-skill | time of the model at work in ms | 135,722 | 146,741 | +8.1% | +10.2% | +10.0% | +4.0% to +16.2% | 2 / 10 / 0 | 0.0386 | 0 | not asked |
| plain-sentence vs no-skill | time in tools in ms | 29,848 | 35,948 | +20.4% | -2.5% | -12.5% | -33.6% to +9.8% | 7 / 5 / 0 | 0.7744 | 0 | not asked |
| plain-sentence vs no-skill | rest of the time in ms | 6,443 | 6,102 | -5.3% | -2.6% | -4.3% | -12.8% to +1.8% | 6 / 5 / 1 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | time to the first answer in ms | 201,096 | 226,288 | +12.5% | +8.7% | +10.7% | +5.1% to +19.5% | 1 / 10 / 1 | 0.0117 | 0 | not asked |
| plain-sentence vs no-skill | steps | 40 | 40.4 | +1.0% | 0.0% | +0.9% | -3.6% to +5.1% | 3 / 5 / 4 | 0.7266 | 0 | not asked |
| plain-sentence vs no-skill | tool calls | 28 | 28.4 | +1.4% | 0.0% | +1.3% | -5.2% to +7.5% | 3 / 5 / 4 | 0.7266 | 0 | not asked |
| plain-sentence vs no-skill | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| plain-sentence vs no-skill | reasoning calls | 22.4 | 23 | +2.7% | 0.0% | +3.0% | -3.4% to +12.4% | 3 / 4 / 5 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache in percent | 793.352 | 794.613 | +0.2% | +0.2% | +0.2% | -1.8% to +2.0% | 5 / 4 / 3 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache after the first request in percent | 1,102 | 1,102 | 0.0% | 0.0% | 0.0% | -0.5% to +0.4% | 1 / 1 / 10 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| unslop vs plain-sentence | overused words left in percent | 34.704 | 58.3749 | +68.2% | +6.9% | -7.8% | -69.9% to +55.3% | 3 / 6 / 3 | 0.5078 | 0 | not proven |
| unslop vs plain-sentence | facts kept and nothing added in percent | 1,200 | 1,198 | -0.2% | 0.0% | -0.2% | -0.9% to 0.0% | 0 / 1 / 11 | 1.0000 | 0 | not proven |
| unslop vs plain-sentence | cost in dollars | 1.3626 | 1.4144 | +3.8% | +4.4% | +4.0% | +0.7% to +5.8% | 1 / 10 / 1 | 0.0117 | 0 | not proven |
| unslop vs plain-sentence | time waiting for the model in ms | 185,710 | 185,238 | -0.3% | +1.2% | 0.0% | -3.9% to +4.1% | 5 / 6 / 1 | 1.0000 | 0 | not proven |
| unslop vs plain-sentence | requests | 40.4 | 40.6 | +0.5% | 0.0% | +0.8% | -2.0% to +4.0% | 3 / 4 / 5 | 1.0000 | 0 | not proven |
| unslop vs plain-sentence | fresh input tokens | 260,526 | 273,304 | +4.9% | +5.3% | +5.0% | +2.2% to +6.5% | 1 / 11 / 0 | 0.0063 | 0 | not proven |
| unslop vs plain-sentence | cached input tokens | 529,858 | 560,159 | +5.7% | +5.6% | +6.9% | +1.7% to +12.4% | 3 / 9 / 0 | 0.1460 | 0 | not proven |
| unslop vs plain-sentence | output tokens | 26,766 | 26,533 | -0.9% | +0.5% | -0.7% | -5.5% to +4.3% | 5 / 6 / 1 | 1.0000 | 0 | not proven |
| unslop vs plain-sentence | thinking tokens | 6,395 | 7,053 | +10.3% | +6.3% | +8.7% | +2.7% to +19.3% | 2 / 9 / 1 | 0.0654 | 0 | not proven |
| unslop vs plain-sentence | overused words taken out, whatever was lost, in percent | 1,165 | 1,167 | +0.1% | 0.0% | +0.1% | -0.5% to +1.1% | 3 / 2 / 7 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | dashes, emoji and other marks taken out in percent | 935.333 | 1,124 | +20.2% | +5.4% | +26.0% | +7.2% to +102.4% | 6 / 0 / 6 | 0.0312 | 0 | not asked |
| unslop vs plain-sentence | total time in ms | 227,722 | 227,533 | -0.1% | +1.4% | 0.0% | -3.8% to +4.1% | 5 / 7 / 0 | 0.7744 | 0 | not asked |
| unslop vs plain-sentence | time waiting for the first token in ms | 38,931 | 37,209 | -4.4% | -2.5% | -4.0% | -11.7% to +2.0% | 8 / 4 / 0 | 0.3877 | 0 | not asked |
| unslop vs plain-sentence | time of the model at work in ms | 146,741 | 147,835 | +0.7% | +2.5% | +0.5% | -4.0% to +4.6% | 5 / 6 / 1 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | time in tools in ms | 35,948 | 36,224 | +0.8% | -2.1% | +0.9% | -19.6% to +30.7% | 6 / 6 / 0 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | rest of the time in ms | 6,102 | 6,265 | +2.7% | +1.1% | +2.3% | -3.1% to +9.9% | 5 / 6 / 1 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | time to the first answer in ms | 226,288 | 206,050 | -8.9% | -3.4% | -5.0% | -13.0% to +0.9% | 7 / 5 / 0 | 0.7744 | 0 | not asked |
| unslop vs plain-sentence | steps | 40.4 | 40.6 | +0.5% | 0.0% | +0.8% | -2.0% to +4.0% | 3 / 4 / 5 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | tool calls | 28.4 | 28.8 | +1.4% | 0.0% | +2.1% | -2.5% to +6.7% | 3 / 5 / 4 | 0.7266 | 0 | not asked |
| unslop vs plain-sentence | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| unslop vs plain-sentence | reasoning calls | 23 | 23.4 | +1.7% | 0.0% | +2.1% | -3.4% to +13.8% | 3 / 3 / 6 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | tokens from the cache in percent | 794.613 | 799.082 | +0.6% | +0.2% | +0.6% | -1.0% to +1.8% | 5 / 2 / 5 | 0.4531 | 0 | not asked |
| unslop vs plain-sentence | tokens from the cache after the first request in percent | 1,102 | 1,104 | +0.2% | +0.3% | +0.1% | -0.9% to +0.8% | 2 / 1 / 9 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: unslop vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| report | overused words left in percent | 3 | 3 | 9.2857 | 9.2857 | 0.0% | +11.0% | too few items | too few to tell | not measured |
| report | facts kept and nothing added in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | cost in dollars | 3 | 3 | 0.3077 | 0.3263 | +6.0% | +6.1% | too few items | too few to tell | not measured |
| report | time waiting for the model in ms | 3 | 3 | 38,556 | 40,665 | +5.5% | +5.4% | too few items | too few to tell | not measured |
| report | requests | 3 | 3 | 9.2 | 9.6 | +4.3% | +4.3% | too few items | too few to tell | not measured |
| report | fresh input tokens | 3 | 3 | 61,232 | 64,448 | +5.3% | +5.3% | too few items | too few to tell | not measured |
| report | cached input tokens | 3 | 3 | 112,822 | 127,490 | +13.0% | +12.8% | too few items | too few to tell | not measured |
| report | output tokens | 3 | 3 | 5,155 | 5,583 | +8.3% | +8.4% | too few items | too few to tell | not measured |
| report | thinking tokens | 3 | 3 | 1,338 | 1,802 | +34.7% | +36.8% | too few items | too few to tell | not measured |
| report | overused words taken out, whatever was lost, in percent | 3 | 3 | 290.714 | 290.714 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | dashes, emoji and other marks taken out in percent | 3 | 3 | 220 | 288 | +30.9% | +38.7% | too few items | not asked | not measured |
| report | total time in ms | 3 | 3 | 40,479 | 42,589 | +5.2% | +5.2% | too few items | not asked | not measured |
| report | time waiting for the first token in ms | 3 | 3 | 8,568 | 8,849 | +3.3% | +3.3% | too few items | not asked | not measured |
| report | time of the model at work in ms | 3 | 3 | 29,970 | 31,755 | +6.0% | +6.0% | too few items | not asked | not measured |
| report | time in tools in ms | 3 | 3 | 339.8 | 359.4 | +5.8% | +5.0% | too few items | not asked | not measured |
| report | rest of the time in ms | 3 | 3 | 1,601 | 1,626 | +1.5% | +2.0% | too few items | not asked | not measured |
| report | time to the first answer in ms | 3 | 3 | 40,408 | 42,511 | +5.2% | +5.2% | too few items | not asked | not measured |
| report | steps | 3 | 3 | 9.2 | 9.6 | +4.3% | +4.3% | too few items | not asked | not measured |
| report | tool calls | 3 | 3 | 6.2 | 6.6 | +6.5% | +6.2% | too few items | not asked | not measured |
| report | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| report | reasoning calls | 3 | 3 | 6 | 5.8 | -3.3% | -3.4% | too few items | not asked | not measured |
| report | tokens from the cache in percent | 3 | 3 | 193.873 | 197.833 | +2.0% | +2.0% | too few items | not asked | not measured |
| report | tokens from the cache after the first request in percent | 3 | 3 | 278.067 | 279.902 | +0.7% | +0.7% | too few items | not asked | not measured |
| report | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| letter | overused words left in percent | 2 | 2 | 5.2778 | 4.4444 | -15.8% | -66.7% | too few items | too few to tell | not measured |
| letter | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| letter | cost in dollars | 2 | 2 | 0.1941 | 0.2062 | +6.2% | +6.2% | too few items | too few to tell | not measured |
| letter | time waiting for the model in ms | 2 | 2 | 20,972 | 23,565 | +12.4% | +12.1% | too few items | too few to tell | not measured |
| letter | requests | 2 | 2 | 6.2 | 6.8 | +9.7% | +9.7% | too few items | too few to tell | not measured |
| letter | fresh input tokens | 2 | 2 | 39,752 | 41,864 | +5.3% | +5.3% | too few items | too few to tell | not measured |
| letter | cached input tokens | 2 | 2 | 75,474 | 92,477 | +22.5% | +22.6% | too few items | too few to tell | not measured |
| letter | output tokens | 2 | 2 | 2,756 | 2,951 | +7.1% | +6.6% | too few items | too few to tell | not measured |
| letter | thinking tokens | 2 | 2 | 717.2 | 1,048 | +46.2% | +43.6% | too few items | too few to tell | not measured |
| letter | overused words taken out, whatever was lost, in percent | 2 | 2 | 194.722 | 195.556 | +0.4% | +0.4% | too few items | not asked | not measured |
| letter | dashes, emoji and other marks taken out in percent | 2 | 2 | 152 | 176 | +15.8% | +20.7% | too few items | not asked | not measured |
| letter | total time in ms | 2 | 2 | 22,405 | 24,945 | +11.3% | +11.2% | too few items | not asked | not measured |
| letter | time waiting for the first token in ms | 2 | 2 | 5,593 | 6,384 | +14.1% | +14.0% | too few items | not asked | not measured |
| letter | time of the model at work in ms | 2 | 2 | 15,254 | 17,128 | +12.3% | +11.9% | too few items | not asked | not measured |
| letter | time in tools in ms | 2 | 2 | 407.6 | 338.8 | -16.9% | -17.0% | too few items | not asked | not measured |
| letter | rest of the time in ms | 2 | 2 | 1,151 | 1,095 | -4.9% | -4.1% | too few items | not asked | not measured |
| letter | time to the first answer in ms | 2 | 2 | 22,308 | 24,841 | +11.4% | +11.1% | too few items | not asked | not measured |
| letter | steps | 2 | 2 | 6.2 | 6.8 | +9.7% | +9.7% | too few items | not asked | not measured |
| letter | tool calls | 2 | 2 | 4.2 | 4.8 | +14.3% | +14.4% | too few items | not asked | not measured |
| letter | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| letter | reasoning calls | 2 | 2 | 3.8 | 4.2 | +10.5% | +10.5% | too few items | not asked | not measured |
| letter | tokens from the cache in percent | 2 | 2 | 130.541 | 136.387 | +4.5% | +4.5% | too few items | not asked | not measured |
| letter | tokens from the cache after the first request in percent | 2 | 2 | 187.797 | 190.003 | +1.2% | +1.2% | too few items | not asked | not measured |
| letter | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| notice | overused words left in percent | 3 | 3 | 26.1765 | 27.1765 | +3.8% | +6.2% | too few items | too few to tell | not measured |
| notice | facts kept and nothing added in percent | 3 | 3 | 297.533 | 298.333 | +0.3% | +0.3% | too few items | too few to tell | not measured |
| notice | cost in dollars | 3 | 3 | 0.2719 | 0.2896 | +6.5% | +6.5% | too few items | too few to tell | not measured |
| notice | time waiting for the model in ms | 3 | 3 | 24,590 | 26,874 | +9.3% | +8.9% | too few items | too few to tell | not measured |
| notice | requests | 3 | 3 | 9.2 | 9.4 | +2.2% | +2.2% | too few items | too few to tell | not measured |
| notice | fresh input tokens | 3 | 3 | 57,518 | 60,776 | +5.7% | +5.7% | too few items | too few to tell | not measured |
| notice | cached input tokens | 3 | 3 | 111,153 | 121,376 | +9.2% | +9.2% | too few items | too few to tell | not measured |
| notice | output tokens | 3 | 3 | 3,077 | 3,444 | +11.9% | +11.2% | too few items | too few to tell | not measured |
| notice | thinking tokens | 3 | 3 | 578.8 | 867.4 | +49.9% | +61.2% | too few items | too few to tell | not measured |
| notice | overused words taken out, whatever was lost, in percent | 3 | 3 | 293.824 | 292.824 | -0.3% | -0.4% | too few items | not asked | not measured |
| notice | dashes, emoji and other marks taken out in percent | 3 | 3 | 280 | 300 | +7.1% | +7.7% | too few items | not asked | not measured |
| notice | total time in ms | 3 | 3 | 26,752 | 28,790 | +7.6% | +7.3% | too few items | not asked | not measured |
| notice | time waiting for the first token in ms | 3 | 3 | 9,642 | 9,112 | -5.5% | -5.8% | too few items | not asked | not measured |
| notice | time of the model at work in ms | 3 | 3 | 14,932 | 17,793 | +19.2% | +18.7% | too few items | not asked | not measured |
| notice | time in tools in ms | 3 | 3 | 417 | 325 | -22.1% | -14.7% | too few items | not asked | not measured |
| notice | rest of the time in ms | 3 | 3 | 1,761 | 1,560 | -11.4% | -10.2% | too few items | not asked | not measured |
| notice | time to the first answer in ms | 3 | 3 | 26,667 | 28,704 | +7.6% | +7.3% | too few items | not asked | not measured |
| notice | steps | 3 | 3 | 9.2 | 9.4 | +2.2% | +2.2% | too few items | not asked | not measured |
| notice | tool calls | 3 | 3 | 6.2 | 6.4 | +3.2% | +3.2% | too few items | not asked | not measured |
| notice | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| notice | reasoning calls | 3 | 3 | 4.2 | 5 | +19.0% | +19.0% | too few items | not asked | not measured |
| notice | tokens from the cache in percent | 3 | 3 | 197.15 | 198.89 | +0.9% | +0.9% | too few items | not asked | not measured |
| notice | tokens from the cache after the first request in percent | 3 | 3 | 286.618 | 287.041 | +0.1% | +0.1% | too few items | not asked | not measured |
| notice | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| several pages | overused words left in percent | 2 | 2 | 3.75 | 4 | +6.7% | +3.3% | too few items | too few to tell | not measured |
| several pages | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| several pages | cost in dollars | 2 | 2 | 0.2878 | 0.2937 | +2.1% | +2.1% | too few items | too few to tell | not measured |
| several pages | time waiting for the model in ms | 2 | 2 | 48,083 | 48,835 | +1.6% | +1.9% | too few items | too few to tell | not measured |
| several pages | requests | 2 | 2 | 8.4 | 8.2 | -2.4% | -2.2% | too few items | too few to tell | not measured |
| several pages | fresh input tokens | 2 | 2 | 50,414 | 51,699 | +2.5% | +2.6% | too few items | too few to tell | not measured |
| several pages | cached input tokens | 2 | 2 | 124,861 | 125,422 | +0.4% | +1.1% | too few items | too few to tell | not measured |
| several pages | output tokens | 2 | 2 | 7,368 | 7,441 | +1.0% | +1.3% | too few items | too few to tell | not measured |
| several pages | thinking tokens | 2 | 2 | 1,454 | 1,805 | +24.1% | +30.2% | too few items | too few to tell | not measured |
| several pages | overused words taken out, whatever was lost, in percent | 2 | 2 | 196.25 | 196 | -0.1% | -0.1% | too few items | not asked | not measured |
| several pages | dashes, emoji and other marks taken out in percent | 2 | 2 | 105 | 160 | +52.4% | +48.9% | too few items | not asked | not measured |
| several pages | total time in ms | 2 | 2 | 49,539 | 50,102 | +1.1% | +1.4% | too few items | not asked | not measured |
| several pages | time waiting for the first token in ms | 2 | 2 | 8,192 | 7,032 | -14.2% | -12.9% | too few items | not asked | not measured |
| several pages | time of the model at work in ms | 2 | 2 | 39,789 | 41,717 | +4.8% | +5.1% | too few items | not asked | not measured |
| several pages | time in tools in ms | 2 | 2 | 565 | 411.8 | -27.1% | -26.5% | too few items | not asked | not measured |
| several pages | rest of the time in ms | 2 | 2 | 993.6 | 941.4 | -5.3% | -5.2% | too few items | not asked | not measured |
| several pages | time to the first answer in ms | 2 | 2 | 45,821 | 46,686 | +1.9% | +2.8% | too few items | not asked | not measured |
| several pages | steps | 2 | 2 | 8.4 | 8.2 | -2.4% | -2.2% | too few items | not asked | not measured |
| several pages | tool calls | 2 | 2 | 6.4 | 6.2 | -3.1% | -2.8% | too few items | not asked | not measured |
| several pages | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| several pages | reasoning calls | 2 | 2 | 4.2 | 4.4 | +4.8% | +4.4% | too few items | not asked | not measured |
| several pages | tokens from the cache in percent | 2 | 2 | 141.069 | 140.568 | -0.4% | -0.3% | too few items | not asked | not measured |
| several pages | tokens from the cache after the first request in percent | 2 | 2 | 177.4 | 178.576 | +0.7% | +0.7% | too few items | not asked | not measured |
| several pages | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | overused words left in percent | 2 | 2 | 11.8904 | 13.4682 | +13.3% | +47.6% | too few items | too few to tell | not measured |
| software | facts kept and nothing added in percent | 2 | 2 | 199.702 | 199.702 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| software | cost in dollars | 2 | 2 | 0.279 | 0.2985 | +7.0% | +7.0% | too few items | too few to tell | not measured |
| software | time waiting for the model in ms | 2 | 2 | 42,428 | 45,300 | +6.8% | +6.8% | too few items | too few to tell | not measured |
| software | requests | 2 | 2 | 7 | 6.6 | -5.7% | -5.7% | too few items | too few to tell | not measured |
| software | fresh input tokens | 2 | 2 | 50,560 | 54,517 | +7.8% | +7.8% | too few items | too few to tell | not measured |
| software | cached input tokens | 2 | 2 | 98,238 | 93,395 | -4.9% | -5.0% | too few items | too few to tell | not measured |
| software | output tokens | 2 | 2 | 6,695 | 7,114 | +6.3% | +6.4% | too few items | too few to tell | not measured |
| software | thinking tokens | 2 | 2 | 994.4 | 1,530 | +53.9% | +53.2% | too few items | too few to tell | not measured |
| software | overused words taken out, whatever was lost, in percent | 2 | 2 | 193.422 | 191.532 | -1.0% | -1.0% | too few items | not asked | not measured |
| software | dashes, emoji and other marks taken out in percent | 2 | 2 | 188 | 200 | +6.4% | +6.6% | too few items | not asked | not measured |
| software | total time in ms | 2 | 2 | 71,480 | 81,107 | +13.5% | +10.4% | too few items | not asked | not measured |
| software | time waiting for the first token in ms | 2 | 2 | 6,647 | 5,833 | -12.2% | -12.0% | too few items | not asked | not measured |
| software | time of the model at work in ms | 2 | 2 | 35,778 | 39,442 | +10.2% | +10.3% | too few items | not asked | not measured |
| software | time in tools in ms | 2 | 2 | 28,119 | 34,789 | +23.7% | -9.7% | too few items | not asked | not measured |
| software | rest of the time in ms | 2 | 2 | 936 | 1,043 | +11.4% | +10.5% | too few items | not asked | not measured |
| software | time to the first answer in ms | 2 | 2 | 65,892 | 63,308 | -3.9% | -1.6% | too few items | not asked | not measured |
| software | steps | 2 | 2 | 7 | 6.6 | -5.7% | -5.7% | too few items | not asked | not measured |
| software | tool calls | 2 | 2 | 5 | 4.8 | -4.0% | -3.9% | too few items | not asked | not measured |
| software | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | reasoning calls | 2 | 2 | 4.2 | 4 | -4.8% | -4.7% | too few items | not asked | not measured |
| software | tokens from the cache in percent | 2 | 2 | 130.719 | 125.405 | -4.1% | -4.1% | too few items | not asked | not measured |
| software | tokens from the cache after the first request in percent | 2 | 2 | 171.886 | 168.163 | -2.2% | -2.2% | too few items | not asked | not measured |
| software | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |

## By group: plain-sentence vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| report | overused words left in percent | 3 | 3 | 9.2857 | 8.5714 | -7.7% | +5.7% | too few items | too few to tell | not measured |
| report | facts kept and nothing added in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | cost in dollars | 3 | 3 | 0.3077 | 0.3108 | +1.0% | +1.0% | too few items | too few to tell | not measured |
| report | time waiting for the model in ms | 3 | 3 | 38,556 | 40,355 | +4.7% | +4.6% | too few items | too few to tell | not measured |
| report | requests | 3 | 3 | 9.2 | 9.4 | +2.2% | +2.0% | too few items | too few to tell | not measured |
| report | fresh input tokens | 3 | 3 | 61,232 | 61,143 | -0.1% | -0.1% | too few items | too few to tell | not measured |
| report | cached input tokens | 3 | 3 | 112,822 | 116,592 | +3.3% | +3.0% | too few items | too few to tell | not measured |
| report | output tokens | 3 | 3 | 5,155 | 5,465 | +6.0% | +6.0% | too few items | too few to tell | not measured |
| report | thinking tokens | 3 | 3 | 1,338 | 1,588 | +18.6% | +21.1% | too few items | too few to tell | not measured |
| report | overused words taken out, whatever was lost, in percent | 3 | 3 | 290.714 | 291.429 | +0.2% | +0.3% | too few items | not asked | not measured |
| report | dashes, emoji and other marks taken out in percent | 3 | 3 | 220 | 210 | -4.5% | -4.3% | too few items | not asked | not measured |
| report | total time in ms | 3 | 3 | 40,479 | 42,225 | +4.3% | +4.2% | too few items | not asked | not measured |
| report | time waiting for the first token in ms | 3 | 3 | 8,568 | 9,294 | +8.5% | +8.3% | too few items | not asked | not measured |
| report | time of the model at work in ms | 3 | 3 | 29,970 | 31,056 | +3.6% | +3.6% | too few items | not asked | not measured |
| report | time in tools in ms | 3 | 3 | 339.8 | 322 | -5.2% | -7.1% | too few items | not asked | not measured |
| report | rest of the time in ms | 3 | 3 | 1,601 | 1,553 | -3.0% | -2.1% | too few items | not asked | not measured |
| report | time to the first answer in ms | 3 | 3 | 40,408 | 42,143 | +4.3% | +4.2% | too few items | not asked | not measured |
| report | steps | 3 | 3 | 9.2 | 9.4 | +2.2% | +2.0% | too few items | not asked | not measured |
| report | tool calls | 3 | 3 | 6.2 | 6.4 | +3.2% | +2.9% | too few items | not asked | not measured |
| report | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| report | reasoning calls | 3 | 3 | 6 | 6 | 0.0% | -0.3% | too few items | not asked | not measured |
| report | tokens from the cache in percent | 3 | 3 | 193.873 | 195.773 | +1.0% | +1.0% | too few items | not asked | not measured |
| report | tokens from the cache after the first request in percent | 3 | 3 | 278.067 | 279.002 | +0.3% | +0.3% | too few items | not asked | not measured |
| report | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| letter | overused words left in percent | 2 | 2 | 5.2778 | 7.2222 | +36.8% | +57.1% | too few items | too few to tell | not measured |
| letter | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| letter | cost in dollars | 2 | 2 | 0.1941 | 0.1988 | +2.4% | +2.5% | too few items | too few to tell | not measured |
| letter | time waiting for the model in ms | 2 | 2 | 20,972 | 23,495 | +12.0% | +12.3% | too few items | too few to tell | not measured |
| letter | requests | 2 | 2 | 6.2 | 6.6 | +6.5% | +6.5% | too few items | too few to tell | not measured |
| letter | fresh input tokens | 2 | 2 | 39,752 | 39,915 | +0.4% | +0.4% | too few items | too few to tell | not measured |
| letter | cached input tokens | 2 | 2 | 75,474 | 83,158 | +10.2% | +10.2% | too few items | too few to tell | not measured |
| letter | output tokens | 2 | 2 | 2,756 | 3,089 | +12.1% | +12.5% | too few items | too few to tell | not measured |
| letter | thinking tokens | 2 | 2 | 717.2 | 958.4 | +33.6% | +32.8% | too few items | too few to tell | not measured |
| letter | overused words taken out, whatever was lost, in percent | 2 | 2 | 194.722 | 192.778 | -1.0% | -1.0% | too few items | not asked | not measured |
| letter | dashes, emoji and other marks taken out in percent | 2 | 2 | 152 | 152 | 0.0% | 0.0% | too few items | not asked | not measured |
| letter | total time in ms | 2 | 2 | 22,405 | 24,761 | +10.5% | +10.9% | too few items | not asked | not measured |
| letter | time waiting for the first token in ms | 2 | 2 | 5,593 | 6,447 | +15.3% | +15.4% | too few items | not asked | not measured |
| letter | time of the model at work in ms | 2 | 2 | 15,254 | 16,993 | +11.4% | +11.6% | too few items | not asked | not measured |
| letter | time in tools in ms | 2 | 2 | 407.6 | 312.2 | -23.4% | -17.9% | too few items | not asked | not measured |
| letter | rest of the time in ms | 2 | 2 | 1,151 | 1,010 | -12.3% | -11.6% | too few items | not asked | not measured |
| letter | time to the first answer in ms | 2 | 2 | 22,308 | 24,703 | +10.7% | +11.1% | too few items | not asked | not measured |
| letter | steps | 2 | 2 | 6.2 | 6.6 | +6.5% | +6.5% | too few items | not asked | not measured |
| letter | tool calls | 2 | 2 | 4.2 | 4.6 | +9.5% | +9.5% | too few items | not asked | not measured |
| letter | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| letter | reasoning calls | 2 | 2 | 3.8 | 3.8 | 0.0% | 0.0% | too few items | not asked | not measured |
| letter | tokens from the cache in percent | 2 | 2 | 130.541 | 133.27 | +2.1% | +2.1% | too few items | not asked | not measured |
| letter | tokens from the cache after the first request in percent | 2 | 2 | 187.797 | 188.298 | +0.3% | +0.3% | too few items | not asked | not measured |
| letter | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| notice | overused words left in percent | 3 | 3 | 26.1765 | 8.5294 | -67.4% | -38.5% | too few items | too few to tell | not measured |
| notice | facts kept and nothing added in percent | 3 | 3 | 297.533 | 300 | +0.8% | +0.8% | too few items | too few to tell | not measured |
| notice | cost in dollars | 3 | 3 | 0.2719 | 0.2749 | +1.1% | +1.1% | too few items | too few to tell | not measured |
| notice | time waiting for the model in ms | 3 | 3 | 24,590 | 26,600 | +8.2% | +8.5% | too few items | too few to tell | not measured |
| notice | requests | 3 | 3 | 9.2 | 9 | -2.2% | -2.1% | too few items | too few to tell | not measured |
| notice | fresh input tokens | 3 | 3 | 57,518 | 57,533 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| notice | cached input tokens | 3 | 3 | 111,153 | 107,232 | -3.5% | -3.4% | too few items | too few to tell | not measured |
| notice | output tokens | 3 | 3 | 3,077 | 3,408 | +10.7% | +11.0% | too few items | too few to tell | not measured |
| notice | thinking tokens | 3 | 3 | 578.8 | 869.8 | +50.3% | +61.4% | too few items | too few to tell | not measured |
| notice | overused words taken out, whatever was lost, in percent | 3 | 3 | 293.824 | 291.471 | -0.8% | -0.8% | too few items | not asked | not measured |
| notice | dashes, emoji and other marks taken out in percent | 3 | 3 | 280 | 290 | +3.6% | +4.0% | too few items | not asked | not measured |
| notice | total time in ms | 3 | 3 | 26,752 | 28,524 | +6.6% | +6.8% | too few items | not asked | not measured |
| notice | time waiting for the first token in ms | 3 | 3 | 9,642 | 8,729 | -9.5% | -9.5% | too few items | not asked | not measured |
| notice | time of the model at work in ms | 3 | 3 | 14,932 | 17,945 | +20.2% | +20.7% | too few items | not asked | not measured |
| notice | time in tools in ms | 3 | 3 | 417 | 279.8 | -32.9% | -26.3% | too few items | not asked | not measured |
| notice | rest of the time in ms | 3 | 3 | 1,761 | 1,570 | -10.8% | -9.2% | too few items | not asked | not measured |
| notice | time to the first answer in ms | 3 | 3 | 26,667 | 28,445 | +6.7% | +6.9% | too few items | not asked | not measured |
| notice | steps | 3 | 3 | 9.2 | 9 | -2.2% | -2.1% | too few items | not asked | not measured |
| notice | tool calls | 3 | 3 | 6.2 | 6 | -3.2% | -3.1% | too few items | not asked | not measured |
| notice | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| notice | reasoning calls | 3 | 3 | 4.2 | 4.8 | +14.3% | +14.4% | too few items | not asked | not measured |
| notice | tokens from the cache in percent | 3 | 3 | 197.15 | 195.247 | -1.0% | -1.0% | too few items | not asked | not measured |
| notice | tokens from the cache after the first request in percent | 3 | 3 | 286.618 | 286.323 | -0.1% | -0.1% | too few items | not asked | not measured |
| notice | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| several pages | overused words left in percent | 2 | 2 | 3.75 | 3.803 | +1.4% | +186.7% | too few items | too few to tell | not measured |
| several pages | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| several pages | cost in dollars | 2 | 2 | 0.2878 | 0.3001 | +4.3% | +4.3% | too few items | too few to tell | not measured |
| several pages | time waiting for the model in ms | 2 | 2 | 48,083 | 52,190 | +8.5% | +8.9% | too few items | too few to tell | not measured |
| several pages | requests | 2 | 2 | 8.4 | 8.6 | +2.4% | +2.6% | too few items | too few to tell | not measured |
| several pages | fresh input tokens | 2 | 2 | 50,414 | 51,819 | +2.8% | +2.7% | too few items | too few to tell | not measured |
| several pages | cached input tokens | 2 | 2 | 124,861 | 128,952 | +3.3% | +4.0% | too few items | too few to tell | not measured |
| several pages | output tokens | 2 | 2 | 7,368 | 7,993 | +8.5% | +8.8% | too few items | too few to tell | not measured |
| several pages | thinking tokens | 2 | 2 | 1,454 | 1,736 | +19.4% | +25.2% | too few items | too few to tell | not measured |
| several pages | overused words taken out, whatever was lost, in percent | 2 | 2 | 196.25 | 196.197 | 0.0% | 0.0% | too few items | not asked | not measured |
| several pages | dashes, emoji and other marks taken out in percent | 2 | 2 | 105 | 83.3333 | -20.6% | -20.9% | too few items | not asked | not measured |
| several pages | total time in ms | 2 | 2 | 49,539 | 53,792 | +8.6% | +8.9% | too few items | not asked | not measured |
| several pages | time waiting for the first token in ms | 2 | 2 | 8,192 | 8,151 | -0.5% | +1.3% | too few items | not asked | not measured |
| several pages | time of the model at work in ms | 2 | 2 | 39,789 | 44,027 | +10.7% | +10.7% | too few items | not asked | not measured |
| several pages | time in tools in ms | 2 | 2 | 565 | 583.2 | +3.2% | +4.7% | too few items | not asked | not measured |
| several pages | rest of the time in ms | 2 | 2 | 993.6 | 1,031 | +3.8% | +3.7% | too few items | not asked | not measured |
| several pages | time to the first answer in ms | 2 | 2 | 45,821 | 52,632 | +14.9% | +16.6% | too few items | not asked | not measured |
| several pages | steps | 2 | 2 | 8.4 | 8.6 | +2.4% | +2.6% | too few items | not asked | not measured |
| several pages | tool calls | 2 | 2 | 6.4 | 6.6 | +3.1% | +3.5% | too few items | not asked | not measured |
| several pages | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| several pages | reasoning calls | 2 | 2 | 4.2 | 4.4 | +4.8% | +3.1% | too few items | not asked | not measured |
| several pages | tokens from the cache in percent | 2 | 2 | 141.069 | 141.987 | +0.7% | +0.7% | too few items | not asked | not measured |
| several pages | tokens from the cache after the first request in percent | 2 | 2 | 177.4 | 176.665 | -0.4% | -0.4% | too few items | not asked | not measured |
| several pages | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | overused words left in percent | 2 | 2 | 11.8904 | 6.5779 | -44.7% | -26.0% | too few items | too few to tell | not measured |
| software | facts kept and nothing added in percent | 2 | 2 | 199.702 | 200 | +0.1% | +0.1% | too few items | too few to tell | not measured |
| software | cost in dollars | 2 | 2 | 0.279 | 0.2779 | -0.4% | -0.4% | too few items | too few to tell | not measured |
| software | time waiting for the model in ms | 2 | 2 | 42,428 | 43,071 | +1.5% | +1.5% | too few items | too few to tell | not measured |
| software | requests | 2 | 2 | 7 | 6.8 | -2.9% | -3.0% | too few items | too few to tell | not measured |
| software | fresh input tokens | 2 | 2 | 50,560 | 50,116 | -0.9% | -0.9% | too few items | too few to tell | not measured |
| software | cached input tokens | 2 | 2 | 98,238 | 93,924 | -4.4% | -4.9% | too few items | too few to tell | not measured |
| software | output tokens | 2 | 2 | 6,695 | 6,810 | +1.7% | +1.9% | too few items | too few to tell | not measured |
| software | thinking tokens | 2 | 2 | 994.4 | 1,242 | +24.9% | +24.8% | too few items | too few to tell | not measured |
| software | overused words taken out, whatever was lost, in percent | 2 | 2 | 193.422 | 193.422 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | dashes, emoji and other marks taken out in percent | 2 | 2 | 188 | 200 | +6.4% | +6.6% | too few items | not asked | not measured |
| software | total time in ms | 2 | 2 | 71,480 | 78,420 | +9.7% | +4.8% | too few items | not asked | not measured |
| software | time waiting for the first token in ms | 2 | 2 | 6,647 | 6,311 | -5.1% | -5.6% | too few items | not asked | not measured |
| software | time of the model at work in ms | 2 | 2 | 35,778 | 36,721 | +2.6% | +2.7% | too few items | not asked | not measured |
| software | time in tools in ms | 2 | 2 | 28,119 | 34,451 | +22.5% | -7.8% | too few items | not asked | not measured |
| software | rest of the time in ms | 2 | 2 | 936 | 937 | +0.1% | -0.1% | too few items | not asked | not measured |
| software | time to the first answer in ms | 2 | 2 | 65,892 | 78,365 | +18.9% | +20.6% | too few items | not asked | not measured |
| software | steps | 2 | 2 | 7 | 6.8 | -2.9% | -3.0% | too few items | not asked | not measured |
| software | tool calls | 2 | 2 | 5 | 4.8 | -4.0% | -4.2% | too few items | not asked | not measured |
| software | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | reasoning calls | 2 | 2 | 4.2 | 4 | -4.8% | -4.7% | too few items | not asked | not measured |
| software | tokens from the cache in percent | 2 | 2 | 130.719 | 128.336 | -1.8% | -1.8% | too few items | not asked | not measured |
| software | tokens from the cache after the first request in percent | 2 | 2 | 171.886 | 171.599 | -0.2% | -0.2% | too few items | not asked | not measured |
| software | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |

## By group: unslop vs plain-sentence

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| report | overused words left in percent | 3 | 3 | 8.5714 | 9.2857 | +8.3% | +5.3% | too few items | too few to tell | not measured |
| report | facts kept and nothing added in percent | 3 | 3 | 300 | 300 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| report | cost in dollars | 3 | 3 | 0.3108 | 0.3263 | +5.0% | +5.0% | too few items | too few to tell | not measured |
| report | time waiting for the model in ms | 3 | 3 | 40,355 | 40,665 | +0.8% | +0.9% | too few items | too few to tell | not measured |
| report | requests | 3 | 3 | 9.4 | 9.6 | +2.1% | +2.2% | too few items | too few to tell | not measured |
| report | fresh input tokens | 3 | 3 | 61,143 | 64,448 | +5.4% | +5.4% | too few items | too few to tell | not measured |
| report | cached input tokens | 3 | 3 | 116,592 | 127,490 | +9.3% | +9.5% | too few items | too few to tell | not measured |
| report | output tokens | 3 | 3 | 5,465 | 5,583 | +2.2% | +2.3% | too few items | too few to tell | not measured |
| report | thinking tokens | 3 | 3 | 1,588 | 1,802 | +13.5% | +12.9% | too few items | too few to tell | not measured |
| report | overused words taken out, whatever was lost, in percent | 3 | 3 | 291.429 | 290.714 | -0.2% | -0.2% | too few items | not asked | not measured |
| report | dashes, emoji and other marks taken out in percent | 3 | 3 | 210 | 288 | +37.1% | +45.0% | too few items | not asked | not measured |
| report | total time in ms | 3 | 3 | 42,225 | 42,589 | +0.9% | +0.9% | too few items | not asked | not measured |
| report | time waiting for the first token in ms | 3 | 3 | 9,294 | 8,849 | -4.8% | -4.6% | too few items | not asked | not measured |
| report | time of the model at work in ms | 3 | 3 | 31,056 | 31,755 | +2.3% | +2.3% | too few items | not asked | not measured |
| report | time in tools in ms | 3 | 3 | 322 | 359.4 | +11.6% | +13.1% | too few items | not asked | not measured |
| report | rest of the time in ms | 3 | 3 | 1,553 | 1,626 | +4.7% | +4.2% | too few items | not asked | not measured |
| report | time to the first answer in ms | 3 | 3 | 42,143 | 42,511 | +0.9% | +0.9% | too few items | not asked | not measured |
| report | steps | 3 | 3 | 9.4 | 9.6 | +2.1% | +2.2% | too few items | not asked | not measured |
| report | tool calls | 3 | 3 | 6.4 | 6.6 | +3.1% | +3.2% | too few items | not asked | not measured |
| report | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| report | reasoning calls | 3 | 3 | 6 | 5.8 | -3.3% | -3.1% | too few items | not asked | not measured |
| report | tokens from the cache in percent | 3 | 3 | 195.773 | 197.833 | +1.1% | +1.1% | too few items | not asked | not measured |
| report | tokens from the cache after the first request in percent | 3 | 3 | 279.002 | 279.902 | +0.3% | +0.3% | too few items | not asked | not measured |
| report | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| letter | overused words left in percent | 2 | 2 | 7.2222 | 4.4444 | -38.5% | -71.4% | too few items | too few to tell | not measured |
| letter | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| letter | cost in dollars | 2 | 2 | 0.1988 | 0.2062 | +3.7% | +3.7% | too few items | too few to tell | not measured |
| letter | time waiting for the model in ms | 2 | 2 | 23,495 | 23,565 | +0.3% | -0.2% | too few items | too few to tell | not measured |
| letter | requests | 2 | 2 | 6.6 | 6.8 | +3.0% | +3.1% | too few items | too few to tell | not measured |
| letter | fresh input tokens | 2 | 2 | 39,915 | 41,864 | +4.9% | +4.9% | too few items | too few to tell | not measured |
| letter | cached input tokens | 2 | 2 | 83,158 | 92,477 | +11.2% | +11.3% | too few items | too few to tell | not measured |
| letter | output tokens | 2 | 2 | 3,089 | 2,951 | -4.5% | -5.2% | too few items | too few to tell | not measured |
| letter | thinking tokens | 2 | 2 | 958.4 | 1,048 | +9.4% | +8.2% | too few items | too few to tell | not measured |
| letter | overused words taken out, whatever was lost, in percent | 2 | 2 | 192.778 | 195.556 | +1.4% | +1.4% | too few items | not asked | not measured |
| letter | dashes, emoji and other marks taken out in percent | 2 | 2 | 152 | 176 | +15.8% | +20.7% | too few items | not asked | not measured |
| letter | total time in ms | 2 | 2 | 24,761 | 24,945 | +0.7% | +0.2% | too few items | not asked | not measured |
| letter | time waiting for the first token in ms | 2 | 2 | 6,447 | 6,384 | -1.0% | -1.2% | too few items | not asked | not measured |
| letter | time of the model at work in ms | 2 | 2 | 16,993 | 17,128 | +0.8% | +0.3% | too few items | not asked | not measured |
| letter | time in tools in ms | 2 | 2 | 312.2 | 338.8 | +8.5% | +3.0% | too few items | not asked | not measured |
| letter | rest of the time in ms | 2 | 2 | 1,010 | 1,095 | +8.4% | +8.4% | too few items | not asked | not measured |
| letter | time to the first answer in ms | 2 | 2 | 24,703 | 24,841 | +0.6% | 0.0% | too few items | not asked | not measured |
| letter | steps | 2 | 2 | 6.6 | 6.8 | +3.0% | +3.1% | too few items | not asked | not measured |
| letter | tool calls | 2 | 2 | 4.6 | 4.8 | +4.3% | +4.4% | too few items | not asked | not measured |
| letter | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| letter | reasoning calls | 2 | 2 | 3.8 | 4.2 | +10.5% | +10.5% | too few items | not asked | not measured |
| letter | tokens from the cache in percent | 2 | 2 | 133.27 | 136.387 | +2.3% | +2.4% | too few items | not asked | not measured |
| letter | tokens from the cache after the first request in percent | 2 | 2 | 188.298 | 190.003 | +0.9% | +0.9% | too few items | not asked | not measured |
| letter | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| notice | overused words left in percent | 3 | 3 | 8.5294 | 27.1765 | +218.6% | +73.4% | too few items | too few to tell | not measured |
| notice | facts kept and nothing added in percent | 3 | 3 | 300 | 298.333 | -0.6% | -0.6% | too few items | too few to tell | not measured |
| notice | cost in dollars | 3 | 3 | 0.2749 | 0.2896 | +5.4% | +5.3% | too few items | too few to tell | not measured |
| notice | time waiting for the model in ms | 3 | 3 | 26,600 | 26,874 | +1.0% | +0.4% | too few items | too few to tell | not measured |
| notice | requests | 3 | 3 | 9 | 9.4 | +4.4% | +4.4% | too few items | too few to tell | not measured |
| notice | fresh input tokens | 3 | 3 | 57,533 | 60,776 | +5.6% | +5.6% | too few items | too few to tell | not measured |
| notice | cached input tokens | 3 | 3 | 107,232 | 121,376 | +13.2% | +13.1% | too few items | too few to tell | not measured |
| notice | output tokens | 3 | 3 | 3,408 | 3,444 | +1.1% | +0.2% | too few items | too few to tell | not measured |
| notice | thinking tokens | 3 | 3 | 869.8 | 867.4 | -0.3% | -0.2% | too few items | too few to tell | not measured |
| notice | overused words taken out, whatever was lost, in percent | 3 | 3 | 291.471 | 292.824 | +0.5% | +0.5% | too few items | not asked | not measured |
| notice | dashes, emoji and other marks taken out in percent | 3 | 3 | 290 | 300 | +3.4% | +3.6% | too few items | not asked | not measured |
| notice | total time in ms | 3 | 3 | 28,524 | 28,790 | +0.9% | +0.4% | too few items | not asked | not measured |
| notice | time waiting for the first token in ms | 3 | 3 | 8,729 | 9,112 | +4.4% | +4.1% | too few items | not asked | not measured |
| notice | time of the model at work in ms | 3 | 3 | 17,945 | 17,793 | -0.8% | -1.7% | too few items | not asked | not measured |
| notice | time in tools in ms | 3 | 3 | 279.8 | 325 | +16.2% | +14.9% | too few items | not asked | not measured |
| notice | rest of the time in ms | 3 | 3 | 1,570 | 1,560 | -0.7% | -1.0% | too few items | not asked | not measured |
| notice | time to the first answer in ms | 3 | 3 | 28,445 | 28,704 | +0.9% | +0.3% | too few items | not asked | not measured |
| notice | steps | 3 | 3 | 9 | 9.4 | +4.4% | +4.4% | too few items | not asked | not measured |
| notice | tool calls | 3 | 3 | 6 | 6.4 | +6.7% | +6.6% | too few items | not asked | not measured |
| notice | commands that asked the internet | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| notice | reasoning calls | 3 | 3 | 4.8 | 5 | +4.2% | +4.0% | too few items | not asked | not measured |
| notice | tokens from the cache in percent | 3 | 3 | 195.247 | 198.89 | +1.9% | +1.9% | too few items | not asked | not measured |
| notice | tokens from the cache after the first request in percent | 3 | 3 | 286.323 | 287.041 | +0.3% | +0.3% | too few items | not asked | not measured |
| notice | cache breaks | 3 | 3 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 3 jobs have any) | not measured |
| several pages | overused words left in percent | 2 | 2 | 3.803 | 4 | +5.2% | -63.6% | too few items | too few to tell | not measured |
| several pages | facts kept and nothing added in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | too few to tell | not measured |
| several pages | cost in dollars | 2 | 2 | 0.3001 | 0.2937 | -2.1% | -2.1% | too few items | too few to tell | not measured |
| several pages | time waiting for the model in ms | 2 | 2 | 52,190 | 48,835 | -6.4% | -6.4% | too few items | too few to tell | not measured |
| several pages | requests | 2 | 2 | 8.6 | 8.2 | -4.7% | -4.7% | too few items | too few to tell | not measured |
| several pages | fresh input tokens | 2 | 2 | 51,819 | 51,699 | -0.2% | -0.2% | too few items | too few to tell | not measured |
| several pages | cached input tokens | 2 | 2 | 128,952 | 125,422 | -2.7% | -2.7% | too few items | too few to tell | not measured |
| several pages | output tokens | 2 | 2 | 7,993 | 7,441 | -6.9% | -6.9% | too few items | too few to tell | not measured |
| several pages | thinking tokens | 2 | 2 | 1,736 | 1,805 | +3.9% | +4.1% | too few items | too few to tell | not measured |
| several pages | overused words taken out, whatever was lost, in percent | 2 | 2 | 196.197 | 196 | -0.1% | -0.1% | too few items | not asked | not measured |
| several pages | dashes, emoji and other marks taken out in percent | 2 | 2 | 83.3333 | 160 | +92.0% | +83.9% | too few items | not asked | not measured |
| several pages | total time in ms | 2 | 2 | 53,792 | 50,102 | -6.9% | -6.9% | too few items | not asked | not measured |
| several pages | time waiting for the first token in ms | 2 | 2 | 8,151 | 7,032 | -13.7% | -14.0% | too few items | not asked | not measured |
| several pages | time of the model at work in ms | 2 | 2 | 44,027 | 41,717 | -5.2% | -5.1% | too few items | not asked | not measured |
| several pages | time in tools in ms | 2 | 2 | 583.2 | 411.8 | -29.4% | -29.8% | too few items | not asked | not measured |
| several pages | rest of the time in ms | 2 | 2 | 1,031 | 941.4 | -8.7% | -8.6% | too few items | not asked | not measured |
| several pages | time to the first answer in ms | 2 | 2 | 52,632 | 46,686 | -11.3% | -11.9% | too few items | not asked | not measured |
| several pages | steps | 2 | 2 | 8.6 | 8.2 | -4.7% | -4.7% | too few items | not asked | not measured |
| several pages | tool calls | 2 | 2 | 6.6 | 6.2 | -6.1% | -6.1% | too few items | not asked | not measured |
| several pages | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| several pages | reasoning calls | 2 | 2 | 4.4 | 4.4 | 0.0% | +1.3% | too few items | not asked | not measured |
| several pages | tokens from the cache in percent | 2 | 2 | 141.987 | 140.568 | -1.0% | -1.0% | too few items | not asked | not measured |
| several pages | tokens from the cache after the first request in percent | 2 | 2 | 176.665 | 178.576 | +1.1% | +1.1% | too few items | not asked | not measured |
| several pages | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | overused words left in percent | 2 | 2 | 6.5779 | 13.4682 | +104.8% | +102.5% | too few items | too few to tell | not measured |
| software | facts kept and nothing added in percent | 2 | 2 | 200 | 199.702 | -0.1% | -0.1% | too few items | too few to tell | not measured |
| software | cost in dollars | 2 | 2 | 0.2779 | 0.2985 | +7.4% | +7.4% | too few items | too few to tell | not measured |
| software | time waiting for the model in ms | 2 | 2 | 43,071 | 45,300 | +5.2% | +5.2% | too few items | too few to tell | not measured |
| software | requests | 2 | 2 | 6.8 | 6.6 | -2.9% | -2.8% | too few items | too few to tell | not measured |
| software | fresh input tokens | 2 | 2 | 50,116 | 54,517 | +8.8% | +8.7% | too few items | too few to tell | not measured |
| software | cached input tokens | 2 | 2 | 93,924 | 93,395 | -0.6% | -0.1% | too few items | too few to tell | not measured |
| software | output tokens | 2 | 2 | 6,810 | 7,114 | +4.5% | +4.4% | too few items | too few to tell | not measured |
| software | thinking tokens | 2 | 2 | 1,242 | 1,530 | +23.2% | +22.7% | too few items | too few to tell | not measured |
| software | overused words taken out, whatever was lost, in percent | 2 | 2 | 193.422 | 191.532 | -1.0% | -1.0% | too few items | not asked | not measured |
| software | dashes, emoji and other marks taken out in percent | 2 | 2 | 200 | 200 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | total time in ms | 2 | 2 | 78,420 | 81,107 | +3.4% | +5.3% | too few items | not asked | not measured |
| software | time waiting for the first token in ms | 2 | 2 | 6,311 | 5,833 | -7.6% | -6.7% | too few items | not asked | not measured |
| software | time of the model at work in ms | 2 | 2 | 36,721 | 39,442 | +7.4% | +7.4% | too few items | not asked | not measured |
| software | time in tools in ms | 2 | 2 | 34,451 | 34,789 | +1.0% | -2.1% | too few items | not asked | not measured |
| software | rest of the time in ms | 2 | 2 | 937 | 1,043 | +11.3% | +10.7% | too few items | not asked | not measured |
| software | time to the first answer in ms | 2 | 2 | 78,365 | 63,308 | -19.2% | -18.4% | too few items | not asked | not measured |
| software | steps | 2 | 2 | 6.8 | 6.6 | -2.9% | -2.8% | too few items | not asked | not measured |
| software | tool calls | 2 | 2 | 4.8 | 4.8 | 0.0% | +0.3% | too few items | not asked | not measured |
| software | commands that asked the internet | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |
| software | reasoning calls | 2 | 2 | 4 | 4 | 0.0% | 0.0% | too few items | not asked | not measured |
| software | tokens from the cache in percent | 2 | 2 | 128.336 | 125.405 | -2.3% | -2.3% | too few items | not asked | not measured |
| software | tokens from the cache after the first request in percent | 2 | 2 | 171.599 | 168.163 | -2.0% | -2.0% | too few items | not asked | not measured |
| software | cache breaks | 2 | 2 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 2 jobs have any) | not measured |

## Every item: overused words left in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 0 | 0 | 0 |
| `dryer-repair` | 4.44444 | 5.55556 | 4.44444 |
| `ferry-timetable` | 21.1765 | 3.52941 | 21.1765 |
| `power-cut` | 2.14286 | 4.28571 | 4.28571 |
| `repair-cafe` | 0 | 0.30303 | 0 |
| `rowing-club` | 0.833333 | 1.66667 | 0 |
| `rye-bread` | 5 | 5 | 6 |
| `school-garden` | 7.14286 | 4.28571 | 5 |
| `tool-release` | 0.327869 | 0.327869 | 0.655738 |
| `tower-clock` | 0 | 0 | 0 |
| `tide-package` | 11.5625 | 6.25 | 12.8125 |
| `walking-trail` | 3.75 | 3.5 | 4 |

## Every item: facts kept and nothing added in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 100 | 100 | 100 |
| `dryer-repair` | 100 | 100 | 100 |
| `ferry-timetable` | 97.5333 | 100 | 98.3333 |
| `power-cut` | 100 | 100 | 100 |
| `repair-cafe` | 100 | 100 | 100 |
| `rowing-club` | 100 | 100 | 100 |
| `rye-bread` | 100 | 100 | 100 |
| `school-garden` | 100 | 100 | 100 |
| `tool-release` | 100 | 100 | 100 |
| `tower-clock` | 100 | 100 | 100 |
| `tide-package` | 99.7015 | 100 | 99.7015 |
| `walking-trail` | 100 | 100 | 100 |

## Every item: cost in dollars

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 0.103978 | 0.101266 | 0.1084 |
| `dryer-repair` | 0.0924452 | 0.0956123 | 0.0983394 |
| `ferry-timetable` | 0.0912724 | 0.0927982 | 0.0983015 |
| `power-cut` | 0.099954 | 0.104899 | 0.109524 |
| `repair-cafe` | 0.138444 | 0.14416 | 0.144788 |
| `rowing-club` | 0.101642 | 0.103229 | 0.107846 |
| `rye-bread` | 0.0885544 | 0.090222 | 0.0933203 |
| `school-garden` | 0.103792 | 0.104681 | 0.10841 |
| `tool-release` | 0.142769 | 0.135681 | 0.146183 |
| `tower-clock` | 0.0920985 | 0.0918806 | 0.0980258 |
| `tide-package` | 0.136214 | 0.142249 | 0.152341 |
| `walking-trail` | 0.149347 | 0.155906 | 0.148925 |

## Every item: time waiting for the model in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 13,106 | 12,536 | 13,193 |
| `dryer-repair` | 9,431 | 10,896 | 10,327 |
| `ferry-timetable` | 8,691 | 9,467 | 9,699 |
| `power-cut` | 12,811 | 13,875 | 14,062 |
| `repair-cafe` | 21,695 | 24,696 | 23,158 |
| `rowing-club` | 11,541 | 12,599 | 13,237 |
| `rye-bread` | 7,034 | 8,018 | 7,315 |
| `school-garden` | 12,638 | 13,944 | 13,411 |
| `tool-release` | 22,011 | 20,743 | 22,751 |
| `tower-clock` | 8,865 | 9,115 | 9,860 |
| `tide-package` | 20,417 | 22,328 | 22,549 |
| `walking-trail` | 26,388 | 27,494 | 25,677 |

## Every item: requests

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 3 | 3 | 3.2 |
| `dryer-repair` | 3.2 | 3.4 | 3.4 |
| `ferry-timetable` | 3 | 3 | 3.2 |
| `power-cut` | 3 | 3.4 | 3.4 |
| `repair-cafe` | 3.8 | 4 | 3.8 |
| `rowing-club` | 3 | 3.2 | 3.4 |
| `rye-bread` | 3 | 3 | 3 |
| `school-garden` | 3.2 | 3 | 3 |
| `tool-release` | 3.6 | 3.2 | 3.2 |
| `tower-clock` | 3.2 | 3 | 3.2 |
| `tide-package` | 3.4 | 3.6 | 3.4 |
| `walking-trail` | 4.6 | 4.6 | 4.4 |

## Every item: fresh input tokens

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 20,526 | 20,151 | 21,456 |
| `dryer-repair` | 19,101 | 19,296 | 20,321 |
| `ferry-timetable` | 19,233 | 19,270 | 20,456 |
| `power-cut` | 19,987 | 20,565 | 21,549 |
| `repair-cafe` | 24,904 | 25,008 | 25,826 |
| `rowing-club` | 20,650 | 20,619 | 21,543 |
| `rye-bread` | 19,011 | 19,083 | 20,086 |
| `school-garden` | 20,719 | 20,427 | 21,443 |
| `tool-release` | 25,528 | 24,511 | 26,302 |
| `tower-clock` | 19,274 | 19,180 | 20,234 |
| `tide-package` | 25,032 | 25,605 | 28,215 |
| `walking-trail` | 25,510 | 26,810 | 25,873 |

## Every item: cached input tokens

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 36,213 | 36,140 | 42,512 |
| `dryer-repair` | 39,232 | 43,095 | 45,442 |
| `ferry-timetable` | 35,796 | 35,750 | 41,787 |
| `power-cut` | 36,120 | 44,154 | 46,619 |
| `repair-cafe` | 52,655 | 57,606 | 56,060 |
| `rowing-club` | 36,242 | 40,063 | 47,035 |
| `rye-bread` | 35,752 | 35,752 | 37,791 |
| `school-garden` | 40,489 | 36,298 | 38,359 |
| `tool-release` | 51,578 | 41,633 | 43,890 |
| `tower-clock` | 39,605 | 35,730 | 41,798 |
| `tide-package` | 46,661 | 52,291 | 49,505 |
| `walking-trail` | 72,206 | 71,346 | 69,362 |

## Every item: output tokens

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 1,827 | 1,706 | 1,834 |
| `dryer-repair` | 1,213 | 1,413 | 1,252 |
| `ferry-timetable` | 1,077 | 1,216 | 1,231 |
| `power-cut` | 1,641 | 1,824 | 1,868 |
| `repair-cafe` | 3,358 | 3,838 | 3,589 |
| `rowing-club` | 1,543 | 1,676 | 1,699 |
| `rye-bread` | 894.8 | 1,033 | 921 |
| `school-garden` | 1,688 | 1,935 | 1,881 |
| `tool-release` | 3,551 | 3,349 | 3,660 |
| `tower-clock` | 1,105 | 1,160 | 1,292 |
| `tide-package` | 3,143 | 3,461 | 3,454 |
| `walking-trail` | 4,011 | 4,155 | 3,852 |

## Every item: thinking tokens

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 562.6 | 512.4 | 623.4 |
| `dryer-repair` | 314 | 399 | 409.2 |
| `ferry-timetable` | 288.8 | 412.4 | 385.6 |
| `power-cut` | 447 | 569.4 | 670.2 |
| `repair-cafe` | 458.8 | 678.8 | 710.4 |
| `rowing-club` | 403.2 | 559.4 | 639.2 |
| `rye-bread` | 71 | 152.6 | 148 |
| `school-garden` | 328.8 | 506.2 | 508.8 |
| `tool-release` | 497.6 | 595.4 | 831.4 |
| `tower-clock` | 219 | 304.8 | 333.8 |
| `tide-package` | 496.8 | 646.6 | 698.6 |
| `walking-trail` | 995.4 | 1,058 | 1,094 |

## Every item: overused words taken out, whatever was lost, in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 100 | 100 | 100 |
| `dryer-repair` | 95.5556 | 94.4444 | 95.5556 |
| `ferry-timetable` | 98.8235 | 96.4706 | 98.8235 |
| `power-cut` | 97.8571 | 95.7143 | 95.7143 |
| `repair-cafe` | 100 | 99.697 | 100 |
| `rowing-club` | 99.1667 | 98.3333 | 100 |
| `rye-bread` | 95 | 95 | 94 |
| `school-garden` | 92.8571 | 95.7143 | 95 |
| `tool-release` | 99.6721 | 99.6721 | 99.3443 |
| `tower-clock` | 100 | 100 | 100 |
| `tide-package` | 93.75 | 93.75 | 92.1875 |
| `walking-trail` | 96.25 | 96.5 | 96 |

## Every item: dashes, emoji and other marks taken out in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 100 | 100 | 100 |
| `dryer-repair` | 100 | 100 | 100 |
| `ferry-timetable` | 80 | 90 | 100 |
| `power-cut` | 80 | 70 | 100 |
| `repair-cafe` | 60 | 33.3333 | 100 |
| `rowing-club` | 52 | 52 | 76 |
| `rye-bread` | 100 | 100 | 100 |
| `school-garden` | 40 | 40 | 88 |
| `tool-release` | 88 | 100 | 100 |
| `tower-clock` | 100 | 100 | 100 |
| `tide-package` | 100 | 100 | 100 |
| `walking-trail` | 45 | 50 | 60 |

## Every item: total time in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 13,756 | 13,189 | 13,843 |
| `dryer-repair` | 10,012 | 11,548 | 10,978 |
| `ferry-timetable` | 9,618 | 10,205 | 10,411 |
| `power-cut` | 13,561 | 14,507 | 14,760 |
| `repair-cafe` | 22,511 | 25,594 | 23,838 |
| `rowing-club` | 12,394 | 13,214 | 13,967 |
| `rye-bread` | 7,765 | 8,653 | 7,953 |
| `school-garden` | 13,163 | 14,529 | 13,986 |
| `tool-release` | 22,646 | 21,278 | 23,319 |
| `tower-clock` | 9,369 | 9,666 | 10,426 |
| `tide-package` | 48,834 | 57,141 | 57,788 |
| `walking-trail` | 27,028 | 28,199 | 26,264 |

## Every item: time waiting for the first token in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 2,734 | 2,808 | 2,751 |
| `dryer-repair` | 2,664 | 3,250 | 2,971 |
| `ferry-timetable` | 3,210 | 2,776 | 2,931 |
| `power-cut` | 2,755 | 3,365 | 3,021 |
| `repair-cafe` | 3,313 | 4,193 | 3,193 |
| `rowing-club` | 2,928 | 3,197 | 3,413 |
| `rye-bread` | 3,097 | 2,946 | 2,801 |
| `school-garden` | 3,079 | 3,121 | 3,076 |
| `tool-release` | 3,563 | 2,734 | 2,851 |
| `tower-clock` | 3,335 | 3,008 | 3,380 |
| `tide-package` | 3,084 | 3,577 | 2,982 |
| `walking-trail` | 4,878 | 3,958 | 3,839 |

## Every item: time of the model at work in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 10,374 | 9,722 | 10,431 |
| `dryer-repair` | 6,722 | 7,623 | 7,337 |
| `ferry-timetable` | 5,463 | 6,760 | 6,803 |
| `power-cut` | 10,080 | 10,525 | 11,010 |
| `repair-cafe` | 18,316 | 20,500 | 19,902 |
| `rowing-club` | 8,532 | 9,369 | 9,791 |
| `rye-bread` | 3,957 | 5,087 | 4,529 |
| `school-garden` | 9,517 | 10,808 | 10,314 |
| `tool-release` | 18,427 | 17,978 | 19,886 |
| `tower-clock` | 5,512 | 6,097 | 6,461 |
| `tide-package` | 17,350 | 18,743 | 19,556 |
| `walking-trail` | 21,472 | 23,527 | 21,815 |

## Every item: time in tools in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 103.4 | 118 | 148.8 |
| `dryer-repair` | 125 | 196.2 | 103.4 |
| `ferry-timetable` | 209.4 | 108 | 86 |
| `power-cut` | 101.2 | 73.4 | 97.8 |
| `repair-cafe` | 356 | 350.4 | 253.2 |
| `rowing-club` | 282.6 | 116 | 235.4 |
| `rye-bread` | 136.6 | 90.4 | 107.6 |
| `school-garden` | 135.2 | 130.6 | 112.8 |
| `tool-release` | 190.8 | 131.6 | 124.8 |
| `tower-clock` | 71 | 81.4 | 131.4 |
| `tide-package` | 27,928 | 34,319 | 34,664 |
| `walking-trail` | 209 | 232.8 | 158.6 |

## Every item: rest of the time in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 544.6 | 540.4 | 512.2 |
| `dryer-repair` | 500.8 | 478.6 | 567.2 |
| `ferry-timetable` | 735.8 | 560.8 | 591.4 |
| `power-cut` | 625 | 544.4 | 631 |
| `repair-cafe` | 525.4 | 550.2 | 490.2 |
| `rowing-club` | 650.4 | 531.4 | 527.4 |
| `rye-bread` | 574.2 | 529.6 | 515.6 |
| `school-garden` | 431.8 | 468.4 | 482.4 |
| `tool-release` | 464.6 | 435.2 | 456 |
| `tower-clock` | 451.2 | 480 | 453 |
| `tide-package` | 471.4 | 501.8 | 587 |
| `walking-trail` | 468.2 | 481.2 | 451.2 |

## Every item: time to the first answer in ms

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 13,733 | 13,161 | 13,815 |
| `dryer-repair` | 9,986 | 11,523 | 10,900 |
| `ferry-timetable` | 9,583 | 10,182 | 10,391 |
| `power-cut` | 13,535 | 14,485 | 14,734 |
| `repair-cafe` | 18,814 | 25,551 | 20,443 |
| `rowing-club` | 12,322 | 13,180 | 13,942 |
| `rye-bread` | 7,740 | 8,623 | 7,910 |
| `school-garden` | 13,140 | 14,497 | 13,962 |
| `tool-release` | 17,093 | 21,254 | 17,699 |
| `tower-clock` | 9,343 | 9,640 | 10,403 |
| `tide-package` | 48,799 | 57,111 | 45,609 |
| `walking-trail` | 27,007 | 27,080 | 26,243 |

## Every item: steps

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 3 | 3 | 3.2 |
| `dryer-repair` | 3.2 | 3.4 | 3.4 |
| `ferry-timetable` | 3 | 3 | 3.2 |
| `power-cut` | 3 | 3.4 | 3.4 |
| `repair-cafe` | 3.8 | 4 | 3.8 |
| `rowing-club` | 3 | 3.2 | 3.4 |
| `rye-bread` | 3 | 3 | 3 |
| `school-garden` | 3.2 | 3 | 3 |
| `tool-release` | 3.6 | 3.2 | 3.2 |
| `tower-clock` | 3.2 | 3 | 3.2 |
| `tide-package` | 3.4 | 3.6 | 3.4 |
| `walking-trail` | 4.6 | 4.6 | 4.4 |

## Every item: tool calls

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 2 | 2 | 2.2 |
| `dryer-repair` | 2.2 | 2.4 | 2.4 |
| `ferry-timetable` | 2 | 2 | 2.2 |
| `power-cut` | 2 | 2.4 | 2.4 |
| `repair-cafe` | 2.8 | 3 | 2.8 |
| `rowing-club` | 2 | 2.2 | 2.4 |
| `rye-bread` | 2 | 2 | 2 |
| `school-garden` | 2.2 | 2 | 2 |
| `tool-release` | 2.6 | 2.2 | 2.4 |
| `tower-clock` | 2.2 | 2 | 2.2 |
| `tide-package` | 2.4 | 2.6 | 2.4 |
| `walking-trail` | 3.6 | 3.6 | 3.4 |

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
| `ferry-timetable` | 1.6 | 2 | 1.8 |
| `power-cut` | 2 | 2.2 | 2 |
| `repair-cafe` | 2 | 1.8 | 2 |
| `rowing-club` | 1.8 | 1.8 | 2.2 |
| `rye-bread` | 1 | 1.2 | 1.2 |
| `school-garden` | 2 | 1.8 | 1.8 |
| `tool-release` | 2.2 | 2 | 2 |
| `tower-clock` | 1.6 | 1.6 | 2 |
| `tide-package` | 2 | 2 | 2 |
| `walking-trail` | 2.2 | 2.6 | 2.4 |

## Every item: tokens from the cache in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 63.8262 | 64.2031 | 65.9605 |
| `dryer-repair` | 66.8354 | 67.7494 | 68.4888 |
| `ferry-timetable` | 65.0506 | 64.9778 | 66.692 |
| `power-cut` | 64.3778 | 67.5805 | 67.7271 |
| `repair-cafe` | 67.622 | 69.7152 | 68.1864 |
| `rowing-club` | 63.7055 | 65.5208 | 67.8977 |
| `rye-bread` | 65.2854 | 65.1994 | 65.2966 |
| `school-garden` | 65.6689 | 63.9892 | 64.1454 |
| `tool-release` | 66.1671 | 62.6276 | 62.1938 |
| `tower-clock` | 66.8138 | 65.0702 | 66.9011 |
| `tide-package` | 64.5522 | 65.7081 | 63.2111 |
| `walking-trail` | 73.4474 | 72.2715 | 72.3814 |

## Every item: tokens from the cache after the first request in percent

| Item | no-skill | plain-sentence | unslop |
|---|---|---|---|
| `bird-count` | 92.1745 | 93.1061 | 93.4128 |
| `dryer-repair` | 95.8872 | 95.7092 | 95.9801 |
| `ferry-timetable` | 95.2369 | 95.2013 | 95.3354 |
| `power-cut` | 93.4366 | 93.4149 | 93.7021 |
| `repair-cafe` | 87.5979 | 88.4547 | 88.4126 |
| `rowing-club` | 91.9092 | 92.5893 | 94.0229 |
| `rye-bread` | 95.8146 | 95.6959 | 95.8691 |
| `school-garden` | 92.4562 | 92.481 | 92.7871 |
| `tool-release` | 86.0575 | 85.5436 | 84.7944 |
| `tower-clock` | 95.5667 | 95.4256 | 95.8362 |
| `tide-package` | 85.828 | 86.055 | 83.369 |
| `walking-trail` | 89.8017 | 88.2105 | 90.1634 |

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
| `bird-count` | 5 of 5 | 5 of 5 | 5 of 5 |
| `dryer-repair` | 5 of 5 | 5 of 5 | 5 of 5 |
| `ferry-timetable` | 3 of 5 | 5 of 5 | 4 of 5 |
| `power-cut` | 5 of 5 | 5 of 5 | 5 of 5 |
| `repair-cafe` | 5 of 5 | 5 of 5 | 5 of 5 |
| `rowing-club` | 5 of 5 | 5 of 5 | 5 of 5 |
| `rye-bread` | 5 of 5 | 5 of 5 | 5 of 5 |
| `school-garden` | 5 of 5 | 5 of 5 | 5 of 5 |
| `tool-release` | 5 of 5 | 5 of 5 | 5 of 5 |
| `tower-clock` | 5 of 5 | 5 of 5 | 5 of 5 |
| `tide-package` | 4 of 5 | 5 of 5 | 4 of 5 |
| `walking-trail` | 5 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
