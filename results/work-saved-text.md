# A saved page that cannot be fetched again: what its text and tables hold

**The idea.** Hand over a saved web page as its HTML, in our short form and as Markdown, with no way to fetch it again, and ask the same question.

**Question.** On 10 pages that cannot be fetched again, is the answer about what its text and tables hold as often right from Markdown and from our short form as from the HTML?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 10 questions about one page each, in three wordings |
| **Runs** | 3 per job and side, 90 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | An answer is right when it names what the page holds and nothing false beside it. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; the containers reach the model and nothing else; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | The pages come from static application templates of public projects with permissive licences, one job in each, with one agent, one model and one effort. In each page one value was replaced by an invented one, or a box or an option was switched on, so an answer from memory is wrong. The sessions reach the model and nothing else, so the page cannot be fetched again. The questions were chosen by us. A template is not every page behind a login. html-to-markdown is compared as it runs without options. Setsuzoku 0.3.0 offers our web page form for a pasted page with form fields; the program becomes public with that release. 3 of 90 sessions found their whole text in the cache (html 1, page 1, markdown 1). They are counted at the price of storing it. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| html (the reference) | right answer: 30 of 30 (100.0%, interval 88.6% to 100.0%); answer names the fact: 30 of 30 (100.0%, interval 88.6% to 100.0%); nothing false beside the answer: 30 of 30 (100.0%, interval 88.6% to 100.0%) | 1.2436 | the reference | 28,863 | the reference | 24,399 | the reference | 9,853 | the reference | 14,633 | the reference | 4,349 | the reference | 10.3333 | the reference | 8 | the reference | 1.657 | the reference | no data | no data | 0 | the reference | no data | no data | 100 | the reference | no data | no data | 22,563 | the reference | 27.6667 | the reference | 10.3333 | the reference | 0.3333 | the reference | 0 | the reference | 304,954 | the reference | 11,079 | the reference | 2,270 | the reference | 1,064 | the reference |
| page | right answer: 28 of 30 (93.3%, interval 78.7% to 98.2%); answer names the fact: 29 of 30 (96.7%, interval 83.3% to 99.4%); nothing false beside the answer: 30 of 30 (100.0%, interval 88.6% to 100.0%) | 0.8497 | -30.6% (-39.4% to -18.0%) | 27,518 | -2.8% (-13.3% to +9.5%) | 23,056 | -3.1% (-14.3% to +12.4%) | 9,579 | -2.5% (-10.6% to +7.1%) | 13,531 | -1.1% (-17.5% to +43.2%) | 4,408 | +0.7% (-4.3% to +6.9%) | 10 | -2.8% (-5.6% to +0.9%) | 6.6667 | -11.5% (-26.4% to +27.1%) | 0 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 96.67 | -3.9% (-7.7% to +1.2%) | no data | no data | 21,226 | -3.9% (-15.7% to +11.8%) | 0 | none in most jobs | 10 | -2.8% (-5.6% to +0.9%) | 0 | none in most jobs | 0 | none in most jobs | 207,133 | -31.1% (-39.9% to -18.2%) | 0 | none in most jobs | 2,125 | +0.2% (-17.6% to +50.7%) | 1,091 | +10.0% (-16.2% to +134.9%) |
| markdown | right answer: 29 of 30 (96.7%, interval 83.3% to 99.4%); answer names the fact: 30 of 30 (100.0%, interval 88.6% to 100.0%); nothing false beside the answer: 30 of 30 (100.0%, interval 88.6% to 100.0%) | 0.7942 | -34.6% (-41.5% to -25.4%) | 28,330 | -1.5% (-13.9% to +12.0%) | 23,973 | -1.3% (-15.0% to +15.5%) | 9,147 | -7.1% (-20.0% to +19.5%) | 14,877 | +6.9% (-13.1% to +50.5%) | 4,291 | -1.5% (-9.7% to +1.7%) | 10.6667 | +2.9% (-6.4% to +15.5%) | 9 | +15.6% (-4.4% to +56.4%) | 3.309 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 100 | 0.0% (0.0% to 0.0%) | no data | no data | 22,623 | +0.2% (-20.0% to +19.7%) | 14.6667 | none in most jobs | 10.6667 | +2.9% (-6.4% to +15.5%) | 0.6667 | none in most jobs | 0 | none in most jobs | 192,502 | -35.4% (-42.2% to -26.1%) | 12,332 | none in most jobs | 2,298 | +6.3% (-13.7% to +56.5%) | 1,179 | +17.5% (-8.5% to +108.0%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, html. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### markdown vs html

**Main question**, named before the recording.

**Thesis.** Work from Markdown costs less than work from the HTML of the page.

**Verdict: cheaper in most examples, but quality is not proven.**

**Quality first**

- right answer: 29 of 30 (96.7%, interval 83.3% to 99.4%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference -3.3 points, 95% interval -16.7 to +8.4: not proven; the largest loss in one project: freedash-saved, 3 of 3 right with html and 2 of 3 with markdown
- answer names the fact: 30 of 30 (100.0%, interval 88.6% to 100.0%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference 0.0 points, 95% interval -11.4 to +11.4: not asked
- nothing false beside the answer: 30 of 30 (100.0%, interval 88.6% to 100.0%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference 0.0 points, 95% interval -11.4 to +11.4: not asked

**Evidence for the thesis**

- cost in dollars: typically -34.6%; 95% interval: -41.5% to -25.4%
- better in 10 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 10 items at least this unevenly with probability 0.0020
- fresh input tokens: -35.4% (-42.2% to -26.1%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- time waiting for the model in ms: -1.3% (-15.0% to +15.5%), not proven
- requests: +2.9% (-6.4% to +15.5%), not proven
- output tokens: +6.3% (-13.7% to +56.5%), not proven
- thinking tokens: +17.5% (-8.5% to +108.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0020 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -25.4%).

**What this test could have seen on cost in dollars:** a real change of -22.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### page vs markdown

**Second question.**

**Thesis.** Work from our short form costs less than work from Markdown.

**Verdict: saving not proven.**

**Quality first**

- right answer: 28 of 30 (93.3%, interval 78.7% to 98.2%), against 29 of 30 (96.7%, interval 83.3% to 99.4%); difference -3.3 points, 95% interval -16.7 to +8.4: not proven; the largest loss in one project: robust-saved, 3 of 3 right with markdown and 2 of 3 with page
- answer names the fact: 29 of 30 (96.7%, interval 83.3% to 99.4%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference -3.3 points, 95% interval -16.7 to +8.4: not asked
- nothing false beside the answer: 30 of 30 (100.0%, interval 88.6% to 100.0%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference 0.0 points, 95% interval -11.4 to +11.4: not asked

**Evidence for the thesis**

- cost in dollars: typically +5.9%; 95% interval: -0.8% to +105.2%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 2 items, worse in 5, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 7 items at least this unevenly with probability 0.4531
- 3 of 10 items changed by less than that; the median change is +1.3%
- time waiting for the model in ms: -1.8% (-11.4% to +7.6%), not proven
- requests: -5.6% (-10.8% to +1.1%), not proven
- fresh input tokens: +6.4% (-0.2% to +160.4%), not proven
- output tokens: -5.9% (-20.6% to +4.9%), not proven
- thinking tokens: -6.3% (-26.7% to +12.8%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0527 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.4531

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -74.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### page vs html

**Second question.**

**Thesis.** Work from our short form costs less than work from the HTML of the page.

**Verdict: cheaper in most of the examples that changed (1 did not), but quality is not proven.**

**Quality first**

- right answer: 28 of 30 (93.3%, interval 78.7% to 98.2%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference -6.7 points, 95% interval -21.3 to +5.4: not proven; the largest loss in one project: freedash-saved, 3 of 3 right with html and 2 of 3 with page
- answer names the fact: 29 of 30 (96.7%, interval 83.3% to 99.4%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference -3.3 points, 95% interval -16.7 to +8.4: not asked
- nothing false beside the answer: 30 of 30 (100.0%, interval 88.6% to 100.0%), against 30 of 30 (100.0%, interval 88.6% to 100.0%); difference 0.0 points, 95% interval -11.4 to +11.4: not asked

**Evidence for the thesis**

- cost in dollars: typically -30.6%; 95% interval: -39.4% to -18.0%
- better in 9 items, worse in 0, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.0039
- fresh input tokens: -31.1% (-39.9% to -18.2%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- time waiting for the model in ms: -3.1% (-14.3% to +12.4%), not proven
- requests: -2.8% (-5.6% to +0.9%), not proven
- output tokens: +0.2% (-17.6% to +50.7%), not proven
- thinking tokens: +10.0% (-16.2% to +134.9%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0020 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0078

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -18.0%).

**What this test could have seen on cost in dollars:** a real change of -32.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| markdown vs html | right answer | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 29 of 30 (96.7%, interval 83.3% to 99.4%) | -3.3 points, 95% interval -16.7 to +8.4 | 0 / 1 / 9 | 1.0000 | **not proven** |
| markdown vs html | answer names the fact | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 0.0 points, 95% interval -11.4 to +11.4 | 0 / 0 / 10 | 1.0000 | **not asked** |
| markdown vs html | nothing false beside the answer | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 0.0 points, 95% interval -11.4 to +11.4 | 0 / 0 / 10 | 1.0000 | **not asked** |
| page vs markdown | right answer | 29 of 30 (96.7%, interval 83.3% to 99.4%) | 28 of 30 (93.3%, interval 78.7% to 98.2%) | -3.3 points, 95% interval -16.7 to +8.4 | 0 / 1 / 9 | 1.0000 | **not proven** |
| page vs markdown | answer names the fact | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 29 of 30 (96.7%, interval 83.3% to 99.4%) | -3.3 points, 95% interval -16.7 to +8.4 | 0 / 1 / 9 | 1.0000 | **not asked** |
| page vs markdown | nothing false beside the answer | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 0.0 points, 95% interval -11.4 to +11.4 | 0 / 0 / 10 | 1.0000 | **not asked** |
| page vs html | right answer | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 28 of 30 (93.3%, interval 78.7% to 98.2%) | -6.7 points, 95% interval -21.3 to +5.4 | 0 / 2 / 8 | 0.5000 | **not proven** |
| page vs html | answer names the fact | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 29 of 30 (96.7%, interval 83.3% to 99.4%) | -3.3 points, 95% interval -16.7 to +8.4 | 0 / 1 / 9 | 1.0000 | **not asked** |
| page vs html | nothing false beside the answer | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 30 of 30 (100.0%, interval 88.6% to 100.0%) | 0.0 points, 95% interval -11.4 to +11.4 | 0 / 0 / 10 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| markdown vs html | cost in dollars | 1.2436 | 0.7942 | -36.1% | -37.0% | -34.6% | -41.5% to -25.4% | 10 / 0 / 0 | 0.0020 | 0 | cheaper |
| markdown vs html | total time in ms | 28,863 | 28,330 | -1.8% | +3.2% | -1.5% | -13.9% to +12.0% | 4 / 6 / 0 | 0.7539 | 0 | not asked |
| markdown vs html | time waiting for the model in ms | 24,399 | 23,973 | -1.7% | +3.2% | -1.3% | -15.0% to +15.5% | 4 / 6 / 0 | 0.7539 | 0 | not proven |
| markdown vs html | time waiting for the first token in ms | 9,853 | 9,147 | -7.2% | -10.8% | -7.1% | -20.0% to +19.5% | 7 / 3 / 0 | 0.3438 | 0 | not asked |
| markdown vs html | time of the model at work in ms | 14,633 | 14,877 | +1.7% | -5.8% | +6.9% | -13.1% to +50.5% | 6 / 4 / 0 | 0.7539 | 0 | not asked |
| markdown vs html | rest of the time in ms | 4,349 | 4,291 | -1.3% | -0.2% | -1.5% | -9.7% to +1.7% | 3 / 3 / 4 | 1.0000 | 0 | not asked |
| markdown vs html | requests | 10.3333 | 10.6667 | +3.2% | 0.0% | +2.9% | -6.4% to +15.5% | 1 / 2 / 7 | 1.0000 | 0 | not proven |
| markdown vs html | reasoning calls | 8 | 9 | +12.5% | 0.0% | +15.6% | -4.4% to +56.4% | 1 / 3 / 6 | 0.6250 | 0 | not asked |
| markdown vs html | tokens from the cache in percent | 1.657 | 3.309 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 10 jobs have any) |
| markdown vs html | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 10 | no data |
| markdown vs html | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) |
| markdown vs html | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 10 | no data |
| markdown vs html | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | not asked |
| markdown vs html | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 10 | no data |
| markdown vs html | time to the first answer in ms | 22,563 | 22,623 | +0.3% | +1.8% | +0.2% | -20.0% to +19.7% | 5 / 5 / 0 | 1.0000 | 0 | not asked |
| markdown vs html | time in tools in ms | 27.6667 | 14.6667 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 10 jobs have any) |
| markdown vs html | steps | 10.3333 | 10.6667 | +3.2% | 0.0% | +2.9% | -6.4% to +15.5% | 1 / 2 / 7 | 1.0000 | 0 | not asked |
| markdown vs html | tool calls | 0.3333 | 0.6667 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 10 jobs have any) |
| markdown vs html | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) |
| markdown vs html | fresh input tokens | 304,954 | 192,502 | -36.9% | -37.6% | -35.4% | -42.2% to -26.1% | 10 / 0 / 0 | 0.0020 | 0 | fewer fresh input tokens |
| markdown vs html | cached input tokens | 11,079 | 12,332 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 10 jobs have any) |
| markdown vs html | output tokens | 2,270 | 2,298 | +1.2% | -6.4% | +6.3% | -13.7% to +56.5% | 6 / 4 / 0 | 0.7539 | 0 | not proven |
| markdown vs html | thinking tokens | 1,064 | 1,179 | +10.8% | +3.8% | +17.5% | -8.5% to +108.0% | 4 / 6 / 0 | 0.7539 | 0 | not proven |
| page vs markdown | cost in dollars | 0.7942 | 0.8497 | +7.0% | +1.3% | +5.9% | -0.8% to +105.2% | 2 / 5 / 3 | 0.4531 | 0 | not proven |
| page vs markdown | total time in ms | 28,330 | 27,518 | -2.9% | +0.2% | -1.3% | -10.2% to +6.6% | 5 / 5 / 0 | 1.0000 | 0 | not asked |
| page vs markdown | time waiting for the model in ms | 23,973 | 23,056 | -3.8% | -1.9% | -1.8% | -11.4% to +7.6% | 6 / 4 / 0 | 0.7539 | 0 | not proven |
| page vs markdown | time waiting for the first token in ms | 9,147 | 9,579 | +4.7% | +11.7% | +5.0% | -19.0% to +17.6% | 3 / 7 / 0 | 0.3438 | 0 | not asked |
| page vs markdown | time of the model at work in ms | 14,877 | 13,531 | -9.0% | -2.3% | -7.5% | -27.1% to +2.0% | 6 / 4 / 0 | 0.7539 | 0 | not asked |
| page vs markdown | rest of the time in ms | 4,291 | 4,408 | +2.7% | +1.2% | +2.3% | -0.8% to +9.4% | 1 / 5 / 4 | 0.2188 | 0 | not asked |
| page vs markdown | requests | 10.6667 | 10 | -6.2% | 0.0% | -5.6% | -10.8% to +1.1% | 2 / 0 / 8 | 0.5000 | 0 | not proven |
| page vs markdown | reasoning calls | 9 | 6.6667 | -25.9% | -33.3% | -23.5% | -36.8% to -8.0% | 6 / 0 / 4 | 0.0312 | 0 | not asked |
| page vs markdown | tokens from the cache in percent | 3.309 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 10 jobs have any) |
| page vs markdown | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 10 | no data |
| page vs markdown | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) |
| page vs markdown | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 10 | no data |
| page vs markdown | facts kept in the answer in percent | 100 | 96.67 | -3.3% | 0.0% | -3.9% | -7.7% to +1.2% | 0 / 1 / 9 | 1.0000 | 0 | not asked |
| page vs markdown | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 10 | no data |
| page vs markdown | time to the first answer in ms | 22,623 | 21,226 | -6.2% | +2.2% | -3.9% | -23.1% to +8.2% | 4 / 6 / 0 | 0.7539 | 0 | not asked |
| page vs markdown | time in tools in ms | 14.6667 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 10 jobs have any) |
| page vs markdown | steps | 10.6667 | 10 | -6.2% | 0.0% | -5.6% | -10.8% to +1.1% | 2 / 0 / 8 | 0.5000 | 0 | not asked |
| page vs markdown | tool calls | 0.6667 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 10 jobs have any) |
| page vs markdown | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) |
| page vs markdown | fresh input tokens | 192,502 | 207,133 | +7.6% | +1.4% | +6.4% | -0.2% to +160.4% | 0 / 7 / 3 | 0.0156 | 0 | not proven |
| page vs markdown | cached input tokens | 12,332 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 10 jobs have any) |
| page vs markdown | output tokens | 2,298 | 2,125 | -7.5% | -3.9% | -5.9% | -20.6% to +4.9% | 6 / 4 / 0 | 0.7539 | 0 | not proven |
| page vs markdown | thinking tokens | 1,179 | 1,091 | -7.5% | -8.5% | -6.3% | -26.7% to +12.8% | 6 / 4 / 0 | 0.7539 | 0 | not proven |
| page vs html | cost in dollars | 1.2436 | 0.8497 | -31.7% | -33.5% | -30.6% | -39.4% to -18.0% | 9 / 0 / 1 | 0.0039 | 0 | cheaper |
| page vs html | total time in ms | 28,863 | 27,518 | -4.7% | -1.5% | -2.8% | -13.3% to +9.5% | 6 / 4 / 0 | 0.7539 | 0 | not asked |
| page vs html | time waiting for the model in ms | 24,399 | 23,056 | -5.5% | -2.1% | -3.1% | -14.3% to +12.4% | 6 / 4 / 0 | 0.7539 | 0 | not proven |
| page vs html | time waiting for the first token in ms | 9,853 | 9,579 | -2.8% | -5.0% | -2.5% | -10.6% to +7.1% | 6 / 4 / 0 | 0.7539 | 0 | not asked |
| page vs html | time of the model at work in ms | 14,633 | 13,531 | -7.5% | -8.5% | -1.1% | -17.5% to +43.2% | 6 / 3 / 1 | 0.5078 | 0 | not asked |
| page vs html | rest of the time in ms | 4,349 | 4,408 | +1.4% | +0.8% | +0.7% | -4.3% to +6.9% | 3 / 4 / 3 | 1.0000 | 0 | not asked |
| page vs html | requests | 10.3333 | 10 | -3.2% | 0.0% | -2.8% | -5.6% to +0.9% | 1 / 0 / 9 | 1.0000 | 0 | not proven |
| page vs html | reasoning calls | 8 | 6.6667 | -16.7% | -13.3% | -11.5% | -26.4% to +27.1% | 5 / 1 / 4 | 0.2188 | 0 | not asked |
| page vs html | tokens from the cache in percent | 1.657 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 10 jobs have any) |
| page vs html | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 10 | no data |
| page vs html | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) |
| page vs html | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 10 | no data |
| page vs html | facts kept in the answer in percent | 100 | 96.67 | -3.3% | 0.0% | -3.9% | -7.7% to +1.2% | 0 / 1 / 9 | 1.0000 | 0 | not asked |
| page vs html | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 10 | no data |
| page vs html | time to the first answer in ms | 22,563 | 21,226 | -5.9% | -5.6% | -3.9% | -15.7% to +11.8% | 6 / 3 / 1 | 0.5078 | 0 | not asked |
| page vs html | time in tools in ms | 27.6667 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 10 jobs have any) |
| page vs html | steps | 10.3333 | 10 | -3.2% | 0.0% | -2.8% | -5.6% to +0.9% | 1 / 0 / 9 | 1.0000 | 0 | not asked |
| page vs html | tool calls | 0.3333 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 10 jobs have any) |
| page vs html | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) |
| page vs html | fresh input tokens | 304,954 | 207,133 | -32.1% | -34.4% | -31.1% | -39.9% to -18.2% | 9 / 0 / 1 | 0.0039 | 0 | fewer fresh input tokens |
| page vs html | cached input tokens | 11,079 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 10 jobs have any) |
| page vs html | output tokens | 2,270 | 2,125 | -6.4% | -9.3% | +0.2% | -17.6% to +50.7% | 5 / 4 / 1 | 1.0000 | 0 | not proven |
| page vs html | thinking tokens | 1,064 | 1,091 | +2.5% | -4.6% | +10.0% | -16.2% to +134.9% | 5 / 5 / 0 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: markdown vs html

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| text | cost in dollars | 10 | 10 | 1.2436 | 0.7942 | -36.1% | -34.6% | -41.5% to -25.4% | cheaper | not measured |
| text | total time in ms | 10 | 10 | 28,863 | 28,330 | -1.8% | -1.5% | -13.9% to +12.0% | not asked | not measured |
| text | time waiting for the model in ms | 10 | 10 | 24,399 | 23,973 | -1.7% | -1.3% | -15.0% to +15.5% | not proven | not measured |
| text | time waiting for the first token in ms | 10 | 10 | 9,853 | 9,147 | -7.2% | -7.1% | -20.0% to +19.5% | not asked | not measured |
| text | time of the model at work in ms | 10 | 10 | 14,633 | 14,877 | +1.7% | +6.9% | -13.1% to +50.5% | not asked | not measured |
| text | rest of the time in ms | 10 | 10 | 4,349 | 4,291 | -1.3% | -1.5% | -9.7% to +1.7% | not asked | not measured |
| text | requests | 10 | 10 | 10.3333 | 10.6667 | +3.2% | +2.9% | -6.4% to +15.5% | not proven | not measured |
| text | reasoning calls | 10 | 10 | 8 | 9 | +12.5% | +15.6% | -4.4% to +56.4% | not asked | not measured |
| text | tokens from the cache in percent | 10 | 10 | 1.657 | 3.309 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 10 jobs have any) | not measured |
| text | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| text | cache breaks | 10 | 10 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) | not measured |
| text | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| text | facts kept in the answer in percent | 10 | 10 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| text | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| text | time to the first answer in ms | 10 | 10 | 22,563 | 22,623 | +0.3% | +0.2% | -20.0% to +19.7% | not asked | not measured |
| text | time in tools in ms | 10 | 10 | 27.6667 | 14.6667 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 10 jobs have any) | not measured |
| text | steps | 10 | 10 | 10.3333 | 10.6667 | +3.2% | +2.9% | -6.4% to +15.5% | not asked | not measured |
| text | tool calls | 10 | 10 | 0.3333 | 0.6667 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 10 jobs have any) | not measured |
| text | commands that asked the internet | 10 | 10 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) | not measured |
| text | fresh input tokens | 10 | 10 | 304,954 | 192,502 | -36.9% | -35.4% | -42.2% to -26.1% | fewer fresh input tokens | not measured |
| text | cached input tokens | 10 | 10 | 11,079 | 12,332 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 10 jobs have any) | not measured |
| text | output tokens | 10 | 10 | 2,270 | 2,298 | +1.2% | +6.3% | -13.7% to +56.5% | not proven | not measured |
| text | thinking tokens | 10 | 10 | 1,064 | 1,179 | +10.8% | +17.5% | -8.5% to +108.0% | not proven | not measured |

## By group: page vs markdown

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| text | cost in dollars | 10 | 10 | 0.7942 | 0.8497 | +7.0% | +5.9% | -0.8% to +105.2% | not proven | not measured |
| text | total time in ms | 10 | 10 | 28,330 | 27,518 | -2.9% | -1.3% | -10.2% to +6.6% | not asked | not measured |
| text | time waiting for the model in ms | 10 | 10 | 23,973 | 23,056 | -3.8% | -1.8% | -11.4% to +7.6% | not proven | not measured |
| text | time waiting for the first token in ms | 10 | 10 | 9,147 | 9,579 | +4.7% | +5.0% | -19.0% to +17.6% | not asked | not measured |
| text | time of the model at work in ms | 10 | 10 | 14,877 | 13,531 | -9.0% | -7.5% | -27.1% to +2.0% | not asked | not measured |
| text | rest of the time in ms | 10 | 10 | 4,291 | 4,408 | +2.7% | +2.3% | -0.8% to +9.4% | not asked | not measured |
| text | requests | 10 | 10 | 10.6667 | 10 | -6.2% | -5.6% | -10.8% to +1.1% | not proven | not measured |
| text | reasoning calls | 10 | 10 | 9 | 6.6667 | -25.9% | -23.5% | -36.8% to -8.0% | not asked | not measured |
| text | tokens from the cache in percent | 10 | 10 | 3.309 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 10 jobs have any) | not measured |
| text | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| text | cache breaks | 10 | 10 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) | not measured |
| text | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| text | facts kept in the answer in percent | 10 | 10 | 100 | 96.67 | -3.3% | -3.9% | -7.7% to +1.2% | not asked | not measured |
| text | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| text | time to the first answer in ms | 10 | 10 | 22,623 | 21,226 | -6.2% | -3.9% | -23.1% to +8.2% | not asked | not measured |
| text | time in tools in ms | 10 | 10 | 14.6667 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 10 jobs have any) | not measured |
| text | steps | 10 | 10 | 10.6667 | 10 | -6.2% | -5.6% | -10.8% to +1.1% | not asked | not measured |
| text | tool calls | 10 | 10 | 0.6667 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 10 jobs have any) | not measured |
| text | commands that asked the internet | 10 | 10 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) | not measured |
| text | fresh input tokens | 10 | 10 | 192,502 | 207,133 | +7.6% | +6.4% | -0.2% to +160.4% | not proven | not measured |
| text | cached input tokens | 10 | 10 | 12,332 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 10 jobs have any) | not measured |
| text | output tokens | 10 | 10 | 2,298 | 2,125 | -7.5% | -5.9% | -20.6% to +4.9% | not proven | not measured |
| text | thinking tokens | 10 | 10 | 1,179 | 1,091 | -7.5% | -6.3% | -26.7% to +12.8% | not proven | not measured |

## By group: page vs html

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| text | cost in dollars | 10 | 10 | 1.2436 | 0.8497 | -31.7% | -30.6% | -39.4% to -18.0% | cheaper | not measured |
| text | total time in ms | 10 | 10 | 28,863 | 27,518 | -4.7% | -2.8% | -13.3% to +9.5% | not asked | not measured |
| text | time waiting for the model in ms | 10 | 10 | 24,399 | 23,056 | -5.5% | -3.1% | -14.3% to +12.4% | not proven | not measured |
| text | time waiting for the first token in ms | 10 | 10 | 9,853 | 9,579 | -2.8% | -2.5% | -10.6% to +7.1% | not asked | not measured |
| text | time of the model at work in ms | 10 | 10 | 14,633 | 13,531 | -7.5% | -1.1% | -17.5% to +43.2% | not asked | not measured |
| text | rest of the time in ms | 10 | 10 | 4,349 | 4,408 | +1.4% | +0.7% | -4.3% to +6.9% | not asked | not measured |
| text | requests | 10 | 10 | 10.3333 | 10 | -3.2% | -2.8% | -5.6% to +0.9% | not proven | not measured |
| text | reasoning calls | 10 | 10 | 8 | 6.6667 | -16.7% | -11.5% | -26.4% to +27.1% | not asked | not measured |
| text | tokens from the cache in percent | 10 | 10 | 1.657 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 10 jobs have any) | not measured |
| text | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| text | cache breaks | 10 | 10 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) | not measured |
| text | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| text | facts kept in the answer in percent | 10 | 10 | 100 | 96.67 | -3.3% | -3.9% | -7.7% to +1.2% | not asked | not measured |
| text | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| text | time to the first answer in ms | 10 | 10 | 22,563 | 21,226 | -5.9% | -3.9% | -15.7% to +11.8% | not asked | not measured |
| text | time in tools in ms | 10 | 10 | 27.6667 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 10 jobs have any) | not measured |
| text | steps | 10 | 10 | 10.3333 | 10 | -3.2% | -2.8% | -5.6% to +0.9% | not asked | not measured |
| text | tool calls | 10 | 10 | 0.3333 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 10 jobs have any) | not measured |
| text | commands that asked the internet | 10 | 10 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 10 jobs have any) | not measured |
| text | fresh input tokens | 10 | 10 | 304,954 | 207,133 | -32.1% | -31.1% | -39.9% to -18.2% | fewer fresh input tokens | not measured |
| text | cached input tokens | 10 | 10 | 11,079 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 10 jobs have any) | not measured |
| text | output tokens | 10 | 10 | 2,270 | 2,125 | -6.4% | +0.2% | -17.6% to +50.7% | not proven | not measured |
| text | thinking tokens | 10 | 10 | 1,064 | 1,091 | +2.5% | +10.0% | -16.2% to +134.9% | not proven | not measured |

## Every item: cost in dollars

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 0.135124 | 0.0825007 | 0.079942 |
| `saved-freedash` | 0.119783 | 0.0772067 | 0.0780547 |
| `saved-light` | 0.0886393 | 0.0735387 | 0.0729213 |
| `saved-metis` | 0.123048 | 0.122755 | 0.074944 |
| `saved-plain` | 0.138994 | 0.079602 | 0.0807142 |
| `saved-reza` | 0.0974393 | 0.0777507 | 0.0771283 |
| `saved-robust` | 0.189609 | 0.0970407 | 0.0952513 |
| `saved-simple-admin` | 0.095756 | 0.0758807 | 0.075958 |
| `saved-sing` | 0.137973 | 0.0831387 | 0.0803353 |
| `saved-star` | 0.117213 | 0.0803307 | 0.0789247 |

## Every item: total time in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 3,576 | 2,646 | 2,904 |
| `saved-freedash` | 1,924 | 2,475 | 2,503 |
| `saved-light` | 2,159 | 1,952 | 1,815 |
| `saved-metis` | 2,563 | 2,511 | 2,114 |
| `saved-plain` | 4,469 | 3,783 | 4,611 |
| `saved-reza` | 3,336 | 3,412 | 3,562 |
| `saved-robust` | 2,497 | 2,620 | 2,579 |
| `saved-simple-admin` | 2,523 | 2,498 | 2,960 |
| `saved-sing` | 3,649 | 3,096 | 2,849 |
| `saved-star` | 2,167 | 2,525 | 2,434 |

## Every item: time waiting for the model in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 3,175 | 2,251 | 2,507 |
| `saved-freedash` | 1,505 | 2,056 | 2,093 |
| `saved-light` | 1,707 | 1,504 | 1,371 |
| `saved-metis` | 2,116 | 2,062 | 1,701 |
| `saved-plain` | 4,015 | 3,340 | 4,138 |
| `saved-reza` | 2,915 | 2,985 | 3,131 |
| `saved-robust` | 1,964 | 1,987 | 2,030 |
| `saved-simple-admin` | 2,107 | 2,071 | 2,544 |
| `saved-sing` | 3,157 | 2,704 | 2,454 |
| `saved-star` | 1,739 | 2,096 | 2,005 |

## Every item: time waiting for the first token in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 1,245 | 968.333 | 812.667 |
| `saved-freedash` | 960.667 | 1,015 | 971 |
| `saved-light` | 1,080 | 962 | 813.667 |
| `saved-metis` | 1,016 | 1,174 | 901 |
| `saved-plain` | 788.333 | 733.667 | 1,053 |
| `saved-reza` | 794 | 931.667 | 1,164 |
| `saved-robust` | 1,048 | 954 | 976 |
| `saved-simple-admin` | 1,015 | 966.333 | 779.667 |
| `saved-sing` | 942 | 959.667 | 812 |
| `saved-star` | 963.333 | 913.667 | 865 |

## Every item: time of the model at work in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 1,937 | 1,288 | 1,698 |
| `saved-freedash` | 553.333 | 1,046 | 1,124 |
| `saved-light` | 632.333 | 546.667 | 561.667 |
| `saved-metis` | 1,108 | 895.333 | 807.333 |
| `saved-plain` | 3,232 | 2,611 | 3,092 |
| `saved-reza` | 2,126 | 2,059 | 1,973 |
| `saved-robust` | 936.667 | 1,040 | 1,060 |
| `saved-simple-admin` | 1,098 | 1,107 | 1,768 |
| `saved-sing` | 2,223 | 1,749 | 1,647 |
| `saved-star` | 786.333 | 1,189 | 1,146 |

## Every item: rest of the time in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 394 | 390 | 393.333 |
| `saved-freedash` | 410 | 414 | 407.667 |
| `saved-light` | 446.667 | 443.667 | 439.667 |
| `saved-metis` | 438.667 | 441.667 | 405.333 |
| `saved-plain` | 449 | 437.667 | 462 |
| `saved-reza` | 415.333 | 421.333 | 414.667 |
| `saved-robust` | 511.667 | 626.333 | 542.667 |
| `saved-simple-admin` | 409.667 | 424.333 | 412.333 |
| `saved-sing` | 457 | 387 | 390.333 |
| `saved-star` | 417 | 422.333 | 423 |

## Every item: requests

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 1 | 1 | 1 |
| `saved-freedash` | 1 | 1 | 1 |
| `saved-light` | 1 | 1 | 1 |
| `saved-metis` | 1 | 1 | 1 |
| `saved-plain` | 1 | 1 | 1.33333 |
| `saved-reza` | 1 | 1 | 1.33333 |
| `saved-robust` | 1 | 1 | 1 |
| `saved-simple-admin` | 1 | 1 | 1 |
| `saved-sing` | 1.33333 | 1 | 1 |
| `saved-star` | 1 | 1 | 1 |

## Every item: reasoning calls

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 1 | 0.666667 | 1 |
| `saved-freedash` | 0.333333 | 0.666667 | 0.666667 |
| `saved-light` | 0.666667 | 0.666667 | 0.666667 |
| `saved-metis` | 1 | 0.666667 | 1 |
| `saved-plain` | 1 | 0.666667 | 1 |
| `saved-reza` | 0.666667 | 0.666667 | 1.33333 |
| `saved-robust` | 1 | 0.666667 | 1 |
| `saved-simple-admin` | 0.666667 | 0.666667 | 1 |
| `saved-sing` | 1.33333 | 1 | 1 |
| `saved-star` | 0.333333 | 0.333333 | 0.333333 |

## Every item: tokens from the cache in percent

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 0 | 0 | 0 |
| `saved-freedash` | 0 | 0 | 0 |
| `saved-light` | 0 | 0 | 0 |
| `saved-metis` | 0 | 0 | 0 |
| `saved-plain` | 0 | 0 | 16.5325 |
| `saved-reza` | 0 | 0 | 16.5552 |
| `saved-robust` | 0 | 0 | 0 |
| `saved-simple-admin` | 0 | 0 | 0 |
| `saved-sing` | 16.5665 | 0 | 0 |
| `saved-star` | 0 | 0 | 0 |

## Every item: tokens from the cache after the first request in percent

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | no data | no data | no data |
| `saved-freedash` | no data | no data | no data |
| `saved-light` | no data | no data | no data |
| `saved-metis` | no data | no data | no data |
| `saved-plain` | no data | no data | no data |
| `saved-reza` | no data | no data | no data |
| `saved-robust` | no data | no data | no data |
| `saved-simple-admin` | no data | no data | no data |
| `saved-sing` | no data | no data | no data |
| `saved-star` | no data | no data | no data |

## Every item: cache breaks

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 0 | 0 | 0 |
| `saved-freedash` | 0 | 0 | 0 |
| `saved-light` | 0 | 0 | 0 |
| `saved-metis` | 0 | 0 | 0 |
| `saved-plain` | 0 | 0 | 0 |
| `saved-reza` | 0 | 0 | 0 |
| `saved-robust` | 0 | 0 | 0 |
| `saved-simple-admin` | 0 | 0 | 0 |
| `saved-sing` | 0 | 0 | 0 |
| `saved-star` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | no data | no data | no data |
| `saved-freedash` | no data | no data | no data |
| `saved-light` | no data | no data | no data |
| `saved-metis` | no data | no data | no data |
| `saved-plain` | no data | no data | no data |
| `saved-reza` | no data | no data | no data |
| `saved-robust` | no data | no data | no data |
| `saved-simple-admin` | no data | no data | no data |
| `saved-sing` | no data | no data | no data |
| `saved-star` | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 100 | 100 | 100 |
| `saved-freedash` | 100 | 100 | 100 |
| `saved-light` | 100 | 100 | 100 |
| `saved-metis` | 100 | 100 | 100 |
| `saved-plain` | 100 | 100 | 100 |
| `saved-reza` | 100 | 100 | 100 |
| `saved-robust` | 100 | 66.6667 | 100 |
| `saved-simple-admin` | 100 | 100 | 100 |
| `saved-sing` | 100 | 100 | 100 |
| `saved-star` | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | no data | no data | no data |
| `saved-freedash` | no data | no data | no data |
| `saved-light` | no data | no data | no data |
| `saved-metis` | no data | no data | no data |
| `saved-plain` | no data | no data | no data |
| `saved-reza` | no data | no data | no data |
| `saved-robust` | no data | no data | no data |
| `saved-simple-admin` | no data | no data | no data |
| `saved-sing` | no data | no data | no data |
| `saved-star` | no data | no data | no data |

## Every item: time to the first answer in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 2,686 | 2,171 | 2,421 |
| `saved-freedash` | 1,585 | 2,171 | 2,111 |
| `saved-light` | 1,966 | 1,813 | 1,589 |
| `saved-metis` | 2,203 | 2,121 | 1,841 |
| `saved-plain` | 2,673 | 2,186 | 3,557 |
| `saved-reza` | 2,065 | 2,282 | 2,948 |
| `saved-robust` | 2,249 | 2,257 | 2,223 |
| `saved-simple-admin` | 1,977 | 1,829 | 2,072 |
| `saved-sing` | 3,476 | 2,438 | 2,007 |
| `saved-star` | 1,682 | 1,960 | 1,853 |

## Every item: time in tools in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 0 | 0 | 0 |
| `saved-freedash` | 0 | 0 | 0 |
| `saved-light` | 0 | 0 | 0 |
| `saved-metis` | 0 | 0 | 0 |
| `saved-plain` | 0 | 0 | 4 |
| `saved-reza` | 0 | 0 | 10.6667 |
| `saved-robust` | 0 | 0 | 0 |
| `saved-simple-admin` | 0 | 0 | 0 |
| `saved-sing` | 27.6667 | 0 | 0 |
| `saved-star` | 0 | 0 | 0 |

## Every item: steps

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 1 | 1 | 1 |
| `saved-freedash` | 1 | 1 | 1 |
| `saved-light` | 1 | 1 | 1 |
| `saved-metis` | 1 | 1 | 1 |
| `saved-plain` | 1 | 1 | 1.33333 |
| `saved-reza` | 1 | 1 | 1.33333 |
| `saved-robust` | 1 | 1 | 1 |
| `saved-simple-admin` | 1 | 1 | 1 |
| `saved-sing` | 1.33333 | 1 | 1 |
| `saved-star` | 1 | 1 | 1 |

## Every item: tool calls

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 0 | 0 | 0 |
| `saved-freedash` | 0 | 0 | 0 |
| `saved-light` | 0 | 0 | 0 |
| `saved-metis` | 0 | 0 | 0 |
| `saved-plain` | 0 | 0 | 0.333333 |
| `saved-reza` | 0 | 0 | 0.333333 |
| `saved-robust` | 0 | 0 | 0 |
| `saved-simple-admin` | 0 | 0 | 0 |
| `saved-sing` | 0.333333 | 0 | 0 |
| `saved-star` | 0 | 0 | 0 |

## Every item: commands that asked the internet

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 0 | 0 | 0 |
| `saved-freedash` | 0 | 0 | 0 |
| `saved-light` | 0 | 0 | 0 |
| `saved-metis` | 0 | 0 | 0 |
| `saved-plain` | 0 | 0 | 0 |
| `saved-reza` | 0 | 0 | 0 |
| `saved-robust` | 0 | 0 | 0 |
| `saved-simple-admin` | 0 | 0 | 0 |
| `saved-sing` | 0 | 0 | 0 |
| `saved-star` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 33,014 | 20,119 | 19,371 |
| `saved-freedash` | 29,746 | 18,896 | 19,063 |
| `saved-light` | 21,890 | 18,164 | 18,023 |
| `saved-metis` | 30,355 | 30,355 | 18,414 |
| `saved-plain` | 33,504 | 18,876 | 18,821 |
| `saved-reza` | 23,497 | 18,564 | 18,347 |
| `saved-robust` | 47,054 | 23,862 | 23,388 |
| `saved-simple-admin` | 23,508 | 18,540 | 18,301 |
| `saved-sing` | 33,373 | 20,132 | 19,422 |
| `saved-star` | 29,014 | 19,625 | 19,351 |

## Every item: cached input tokens

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 0 | 0 | 0 |
| `saved-freedash` | 0 | 0 | 0 |
| `saved-light` | 0 | 0 | 0 |
| `saved-metis` | 0 | 0 | 0 |
| `saved-plain` | 0 | 0 | 6,242 |
| `saved-reza` | 0 | 0 | 6,090 |
| `saved-robust` | 0 | 0 | 0 |
| `saved-simple-admin` | 0 | 0 | 0 |
| `saved-sing` | 11,079 | 0 | 0 |
| `saved-star` | 0 | 0 | 0 |

## Every item: output tokens

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 307.333 | 203 | 246.333 |
| `saved-freedash` | 80.3333 | 162.667 | 180.667 |
| `saved-light` | 108.333 | 88.6667 | 83.3333 |
| `saved-metis` | 163.333 | 134 | 129.333 |
| `saved-plain` | 498.333 | 410.333 | 481 |
| `saved-reza` | 345.667 | 350 | 313.667 |
| `saved-robust` | 139.667 | 159.667 | 170.333 |
| `saved-simple-admin` | 172.667 | 172.333 | 275.667 |
| `saved-sing` | 338 | 261.333 | 265 |
| `saved-star` | 116 | 183.333 | 152.333 |

## Every item: thinking tokens

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 156.333 | 123.333 | 162 |
| `saved-freedash` | 27 | 108.333 | 114.333 |
| `saved-light` | 73.6667 | 65 | 54 |
| `saved-metis` | 103.333 | 71 | 80.3333 |
| `saved-plain` | 214.333 | 152.333 | 206 |
| `saved-reza` | 123.333 | 153.333 | 128.333 |
| `saved-robust` | 95.3333 | 98.3333 | 113 |
| `saved-simple-admin` | 79.6667 | 65 | 124.667 |
| `saved-sing` | 143.667 | 156.333 | 118.333 |
| `saved-star` | 47.6667 | 98 | 78 |

## Every item: right answer

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-freedash` | 3 of 3 | 2 of 3 | 2 of 3 |
| `saved-light` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-metis` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-plain` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-reza` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-robust` | 3 of 3 | 2 of 3 | 3 of 3 |
| `saved-simple-admin` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-sing` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-star` | 3 of 3 | 3 of 3 | 3 of 3 |

## Every item: answer names the fact

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-freedash` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-light` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-metis` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-plain` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-reza` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-robust` | 3 of 3 | 2 of 3 | 3 of 3 |
| `saved-simple-admin` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-sing` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-star` | 3 of 3 | 3 of 3 | 3 of 3 |

## Every item: nothing false beside the answer

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one-bulma` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-freedash` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-light` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-metis` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-plain` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-reza` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-robust` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-simple-admin` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-sing` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-star` | 3 of 3 | 3 of 3 | 3 of 3 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
