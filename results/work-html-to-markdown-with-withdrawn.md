# Working from a page that html-to-markdown made shorter, with all 13 pages

**The idea.** Hand over the same page as HTML, as Markdown from the tool, and as text without tags from one line of Perl, and ask the same question.

**Question.** What does the recording of html-to-markdown say with the two jobs that we withdrew later?

**This result counts nowhere.** This is the recording as it was planned: 13 jobs, of which we withdrew two. What the page says in those was no longer so in public, and some answers looked there and said so. sessions/readings/DECISIONS.md has the decision with its reasons. The result that counts is the one of work-html-to-markdown, with the other 11 jobs.

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 13 questions about one page of documentation each, in five wordings |
| **Runs** | 4 to 10 per job and side, 354 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | The checks and the readers of work-html-to-markdown. In the two withdrawn jobs the right answer is what the page says, and in public it was no longer so. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | In two of the 13 jobs an answer that rightly corrects the page is counted as wrong, so this page says less about right answers than work-html-to-markdown does. Everything that limits work-html-to-markdown limits this page too: pages of documentation only, one agent, one model, one effort, and one short question about each page. Version tested: html-to-markdown 2.5.3. 14 of 354 sessions found their whole text in the cache (html 14). They are counted at the price of storing it. Rounds left out on every side, because a side loaded the library of its job from the internet: 12. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| html (the reference) | right answer: 118 of 118 (100.0%, interval 96.8% to 100.0%); answer names the fact: 118 of 118 (100.0%, interval 96.8% to 100.0%); nothing false beside the answer: 118 of 118 (100.0%, interval 96.8% to 100.0%) | 2.088 | the reference | 50,036 | the reference | 44,451 | the reference | 11,266 | the reference | 33,222 | the reference | 5,529 | the reference | 13.4 | the reference | 11.5444 | the reference | 19.8504 | the reference | 98.1334 | the reference | 0 | the reference | no data | no data | 1,300 | the reference | 0 | the reference | 33,110 | the reference | 18.8 | the reference | 13.4 | the reference | 0.4 | the reference | 0 | the reference | 508,525 | the reference | 14,492 | the reference | 5,249 | the reference | 2,294 | the reference |
| markdown | right answer: 118 of 118 (100.0%, interval 96.8% to 100.0%); answer names the fact: 118 of 118 (100.0%, interval 96.8% to 100.0%); nothing false beside the answer: 117 of 118 (99.2%, interval 95.4% to 99.9%) | 1.1714 | -41.3% (-48.9% to -30.9%) | 49,502 | -2.8% (-7.8% to +4.7%) | 43,643 | -4.5% (-10.2% to +3.7%) | 10,754 | -6.2% (-14.1% to +4.3%) | 32,935 | -4.1% (-11.6% to +3.9%) | 5,755 | +2.6% (-3.2% to +28.1%) | 13.8 | +2.5% (-0.3% to +5.1%) | 10.7 | -9.6% (-19.3% to +5.9%) | 33.0295 | none in most jobs | 98.4087 | +0.3% | 0 | none in most jobs | no data | no data | 1,300 | 0.0% (0.0% to 0.0%) | 0.2 | none in most jobs | 32,629 | -2.7% (-8.4% to +8.3%) | 57.3 | none in most jobs | 13.8 | +2.5% (-0.3% to +5.1%) | 0.8 | none in most jobs | 0 | none in most jobs | 279,448 | -42.4% (-49.8% to -31.5%) | 17,623 | none in most jobs | 5,195 | -4.7% (-12.8% to +3.6%) | 2,241 | -3.8% (-13.7% to +13.9%) |
| no-tags | right answer: 118 of 118 (100.0%, interval 96.8% to 100.0%); answer names the fact: 118 of 118 (100.0%, interval 96.8% to 100.0%); nothing false beside the answer: 118 of 118 (100.0%, interval 96.8% to 100.0%) | 1.0948 | -44.9% (-53.2% to -34.2%) | 47,416 | -4.8% (-9.4% to +5.4%) | 41,827 | -5.4% (-10.5% to +6.9%) | 10,850 | -5.0% (-13.9% to +6.7%) | 31,023 | -4.6% (-12.4% to +5.2%) | 5,508 | -0.4% (-2.5% to +2.1%) | 13.85 | +3.0% (+0.2% to +10.6%) | 11.7472 | +3.0% (-11.0% to +18.8%) | 38.8071 | none in most jobs | 98.0602 | -0.1% | 0 | none in most jobs | no data | no data | 1,300 | 0.0% (0.0% to 0.0%) | 0.1 | none in most jobs | 32,242 | -1.8% (-9.6% to +12.4%) | 34.775 | none in most jobs | 13.85 | +3.0% (+0.2% to +10.6%) | 0.85 | none in most jobs | 0 | none in most jobs | 261,149 | -45.9% (-54.2% to -35.0%) | 17,216 | none in most jobs | 4,849 | -6.2% (-13.1% to +3.6%) | 1,992 | -5.4% (-20.5% to +18.0%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, html. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

**Thesis.** Work from Markdown made by html-to-markdown costs less than work from the HTML of the page.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 118 of 118 (100.0%, interval 96.8% to 100.0%), against 118 of 118 (100.0%, interval 96.8% to 100.0%); difference 0.0 points, 95% interval -3.2 to +3.2: held on these jobs; no project has fewer right answers than before
- answer names the fact: 118 of 118 (100.0%, interval 96.8% to 100.0%), against 118 of 118 (100.0%, interval 96.8% to 100.0%); difference 0.0 points, 95% interval -3.2 to +3.2: not asked
- nothing false beside the answer: 117 of 118 (99.2%, interval 95.4% to 99.9%), against 118 of 118 (100.0%, interval 96.8% to 100.0%); difference -0.8 points, 95% interval -4.6 to +2.3: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -41.3%; 95% interval: -48.9% to -30.9%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: -42.4% (-49.8% to -31.5%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -4.5% (-10.2% to +3.7%), not proven
- requests: +2.5% (-0.3% to +5.1%), not proven
- output tokens: -4.7% (-12.8% to +3.6%), not proven
- thinking tokens: -3.8% (-13.7% to +13.9%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.0002

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -30.9%).

**What this test could have seen on cost in dollars:** a real change of -32.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### no-tags vs html

**Second question.**

**Thesis.** Work from the text of the page without tags costs less than work from its HTML.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 118 of 118 (100.0%, interval 96.8% to 100.0%), against 118 of 118 (100.0%, interval 96.8% to 100.0%); difference 0.0 points, 95% interval -3.2 to +3.2: held on these jobs; no project has fewer right answers than before
- answer names the fact: 118 of 118 (100.0%, interval 96.8% to 100.0%), against 118 of 118 (100.0%, interval 96.8% to 100.0%); difference 0.0 points, 95% interval -3.2 to +3.2: not asked
- nothing false beside the answer: 118 of 118 (100.0%, interval 96.8% to 100.0%), against 118 of 118 (100.0%, interval 96.8% to 100.0%); difference 0.0 points, 95% interval -3.2 to +3.2: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -44.9%; 95% interval: -53.2% to -34.2%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- fresh input tokens: -45.9% (-54.2% to -35.0%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -5.4% (-10.5% to +6.9%), not proven
- requests: +3.0% (+0.2% to +10.6%), not proven
- output tokens: -6.2% (-13.1% to +3.6%), not proven
- thinking tokens: -5.4% (-20.5% to +18.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0005

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -34.2%).

**What this test could have seen on cost in dollars:** a real change of -35.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### markdown vs no-tags

**Second question.**

**Thesis.** Work from Markdown made by html-to-markdown costs less than work from the text without tags.

**Verdict: more expensive in most examples.**

**Quality first**

- right answer: 118 of 118 (100.0%, interval 96.8% to 100.0%), against 118 of 118 (100.0%, interval 96.8% to 100.0%); difference 0.0 points, 95% interval -3.2 to +3.2: held on these jobs; no project has fewer right answers than before
- answer names the fact: 118 of 118 (100.0%, interval 96.8% to 100.0%), against 118 of 118 (100.0%, interval 96.8% to 100.0%); difference 0.0 points, 95% interval -3.2 to +3.2: not asked
- nothing false beside the answer: 117 of 118 (99.2%, interval 95.4% to 99.9%), against 118 of 118 (100.0%, interval 96.8% to 100.0%); difference -0.8 points, 95% interval -4.6 to +2.3: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs

**Evidence against it, or that weakens it**

- cost in dollars: typically +6.9%; 95% interval: +4.4% to +10.3%
- better in 0 items, worse in 13, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- time waiting for the model in ms: +0.9% (-11.5% to +7.6%), not proven
- requests: -0.5% (-5.9% to +2.3%), not proven
- fresh input tokens: +6.9% (+4.4% to +10.6%), more fresh input tokens
- output tokens: +1.6% (-13.0% to +10.1%), not proven
- thinking tokens: +1.9% (-20.6% to +19.3%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0005

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +4.4%).

**What this test could have seen on cost in dollars:** a real change of -6.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| markdown vs html | right answer | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 0.0 points, 95% interval -3.2 to +3.2 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| markdown vs html | answer names the fact | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 0.0 points, 95% interval -3.2 to +3.2 | 0 / 0 / 13 | 1.0000 | **not asked** |
| markdown vs html | nothing false beside the answer | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 117 of 118 (99.2%, interval 95.4% to 99.9%) | -0.8 points, 95% interval -4.6 to +2.3 | 0 / 1 / 12 | 1.0000 | **not asked** |
| no-tags vs html | right answer | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 0.0 points, 95% interval -3.2 to +3.2 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| no-tags vs html | answer names the fact | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 0.0 points, 95% interval -3.2 to +3.2 | 0 / 0 / 13 | 1.0000 | **not asked** |
| no-tags vs html | nothing false beside the answer | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 0.0 points, 95% interval -3.2 to +3.2 | 0 / 0 / 13 | 1.0000 | **not asked** |
| markdown vs no-tags | right answer | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 0.0 points, 95% interval -3.2 to +3.2 | 0 / 0 / 13 | 1.0000 | **held on these jobs** |
| markdown vs no-tags | answer names the fact | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 0.0 points, 95% interval -3.2 to +3.2 | 0 / 0 / 13 | 1.0000 | **not asked** |
| markdown vs no-tags | nothing false beside the answer | 118 of 118 (100.0%, interval 96.8% to 100.0%) | 117 of 118 (99.2%, interval 95.4% to 99.9%) | -0.8 points, 95% interval -4.6 to +2.3 | 0 / 1 / 12 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| markdown vs html | cost in dollars | 2.088 | 1.1714 | -43.9% | -41.5% | -41.3% | -48.9% to -30.9% | 13 / 0 / 0 | 0.0002 | 0 | cheaper |
| markdown vs html | total time in ms | 50,036 | 49,502 | -1.1% | -3.7% | -2.8% | -7.8% to +4.7% | 8 / 3 / 2 | 0.2266 | 0 | not asked |
| markdown vs html | time waiting for the model in ms | 44,451 | 43,643 | -1.8% | -7.8% | -4.5% | -10.2% to +3.7% | 9 / 2 / 2 | 0.0654 | 0 | not proven |
| markdown vs html | time waiting for the first token in ms | 11,266 | 10,754 | -4.5% | -8.7% | -6.2% | -14.1% to +4.3% | 9 / 4 / 0 | 0.2668 | 0 | not asked |
| markdown vs html | time of the model at work in ms | 33,222 | 32,935 | -0.9% | -3.6% | -4.1% | -11.6% to +3.9% | 8 / 5 / 0 | 0.5811 | 0 | not asked |
| markdown vs html | rest of the time in ms | 5,529 | 5,755 | +4.1% | -2.6% | +2.6% | -3.2% to +28.1% | 8 / 4 / 1 | 0.3877 | 0 | not asked |
| markdown vs html | requests | 13.4 | 13.8 | +3.0% | 0.0% | +2.5% | -0.3% to +5.1% | 0 / 2 / 11 | 0.5000 | 0 | not proven |
| markdown vs html | reasoning calls | 11.5444 | 10.7 | -7.3% | -12.5% | -9.6% | -19.3% to +5.9% | 7 / 2 / 4 | 0.1797 | 0 | not asked |
| markdown vs html | tokens from the cache in percent | 19.8504 | 33.0295 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| markdown vs html | tokens from the cache after the first request in percent | 98.1334 | 98.4087 | +0.3% | +0.3% | +0.3% | too few items | 0 / 0 / 1 | 1.0000 | 12 | not asked |
| markdown vs html | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| markdown vs html | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| markdown vs html | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| markdown vs html | wrong statements in the answer | 0 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| markdown vs html | time to the first answer in ms | 33,110 | 32,629 | -1.5% | -6.5% | -2.7% | -8.4% to +8.3% | 9 / 4 / 0 | 0.2668 | 0 | not asked |
| markdown vs html | time in tools in ms | 18.8 | 57.3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| markdown vs html | steps | 13.4 | 13.8 | +3.0% | 0.0% | +2.5% | -0.3% to +5.1% | 0 / 2 / 11 | 0.5000 | 0 | not asked |
| markdown vs html | tool calls | 0.4 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| markdown vs html | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| markdown vs html | fresh input tokens | 508,525 | 279,448 | -45.0% | -43.7% | -42.4% | -49.8% to -31.5% | 13 / 0 / 0 | 0.0002 | 0 | fewer fresh input tokens |
| markdown vs html | cached input tokens | 14,492 | 17,623 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) |
| markdown vs html | output tokens | 5,249 | 5,195 | -1.0% | -3.9% | -4.7% | -12.8% to +3.6% | 7 / 4 / 2 | 0.5488 | 0 | not proven |
| markdown vs html | thinking tokens | 2,294 | 2,241 | -2.3% | -8.5% | -3.8% | -13.7% to +13.9% | 8 / 4 / 1 | 0.3877 | 0 | not proven |
| no-tags vs html | cost in dollars | 2.088 | 1.0948 | -47.6% | -45.8% | -44.9% | -53.2% to -34.2% | 13 / 0 / 0 | 0.0002 | 0 | cheaper |
| no-tags vs html | total time in ms | 50,036 | 47,416 | -5.2% | -6.7% | -4.8% | -9.4% to +5.4% | 10 / 3 / 0 | 0.0923 | 0 | not asked |
| no-tags vs html | time waiting for the model in ms | 44,451 | 41,827 | -5.9% | -7.9% | -5.4% | -10.5% to +6.9% | 10 / 2 / 1 | 0.0386 | 0 | not proven |
| no-tags vs html | time waiting for the first token in ms | 11,266 | 10,850 | -3.7% | -5.1% | -5.0% | -13.9% to +6.7% | 8 / 5 / 0 | 0.5811 | 0 | not asked |
| no-tags vs html | time of the model at work in ms | 33,222 | 31,023 | -6.6% | -7.6% | -4.6% | -12.4% to +5.2% | 8 / 5 / 0 | 0.5811 | 0 | not asked |
| no-tags vs html | rest of the time in ms | 5,529 | 5,508 | -0.4% | -0.3% | -0.4% | -2.5% to +2.1% | 6 / 4 / 3 | 0.7539 | 0 | not asked |
| no-tags vs html | requests | 13.4 | 13.85 | +3.4% | 0.0% | +3.0% | +0.2% to +10.6% | 0 / 3 / 10 | 0.2500 | 0 | not proven |
| no-tags vs html | reasoning calls | 11.5444 | 11.7472 | +1.8% | 0.0% | +3.0% | -11.0% to +18.8% | 3 / 6 / 4 | 0.5078 | 0 | not asked |
| no-tags vs html | tokens from the cache in percent | 19.8504 | 38.8071 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-tags vs html | tokens from the cache after the first request in percent | 98.1334 | 98.0602 | -0.1% | -0.1% | -0.1% | too few items | 0 / 0 / 1 | 1.0000 | 12 | not asked |
| no-tags vs html | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| no-tags vs html | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| no-tags vs html | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| no-tags vs html | wrong statements in the answer | 0 | 0.1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| no-tags vs html | time to the first answer in ms | 33,110 | 32,242 | -2.6% | -2.4% | -1.8% | -9.6% to +12.4% | 7 / 4 / 2 | 0.5488 | 0 | not asked |
| no-tags vs html | time in tools in ms | 18.8 | 34.775 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-tags vs html | steps | 13.4 | 13.85 | +3.4% | 0.0% | +3.0% | +0.2% to +10.6% | 0 / 3 / 10 | 0.2500 | 0 | not asked |
| no-tags vs html | tool calls | 0.4 | 0.85 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-tags vs html | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| no-tags vs html | fresh input tokens | 508,525 | 261,149 | -48.6% | -47.3% | -45.9% | -54.2% to -35.0% | 13 / 0 / 0 | 0.0002 | 0 | fewer fresh input tokens |
| no-tags vs html | cached input tokens | 14,492 | 17,216 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| no-tags vs html | output tokens | 5,249 | 4,849 | -7.6% | -7.9% | -6.2% | -13.1% to +3.6% | 9 / 4 / 0 | 0.2668 | 0 | not proven |
| no-tags vs html | thinking tokens | 2,294 | 1,992 | -13.1% | -14.1% | -5.4% | -20.5% to +18.0% | 9 / 4 / 0 | 0.2668 | 0 | not proven |
| markdown vs no-tags | cost in dollars | 1.0948 | 1.1714 | +7.0% | +6.6% | +6.9% | +4.4% to +10.3% | 0 / 13 / 0 | 0.0002 | 0 | more expensive |
| markdown vs no-tags | total time in ms | 47,416 | 49,502 | +4.4% | +5.8% | +2.2% | -5.3% to +7.1% | 3 / 9 / 1 | 0.1460 | 0 | not asked |
| markdown vs no-tags | time waiting for the model in ms | 41,827 | 43,643 | +4.3% | +6.4% | +0.9% | -11.5% to +7.6% | 3 / 8 / 2 | 0.2266 | 0 | not proven |
| markdown vs no-tags | time waiting for the first token in ms | 10,850 | 10,754 | -0.9% | +3.6% | -1.2% | -15.2% to +5.9% | 4 / 8 / 1 | 0.3877 | 0 | not asked |
| markdown vs no-tags | time of the model at work in ms | 31,023 | 32,935 | +6.2% | +7.0% | +0.5% | -15.3% to +9.6% | 3 / 8 / 2 | 0.2266 | 0 | not asked |
| markdown vs no-tags | rest of the time in ms | 5,508 | 5,755 | +4.5% | -0.4% | +3.0% | -3.3% to +23.1% | 5 / 6 / 2 | 1.0000 | 0 | not asked |
| markdown vs no-tags | requests | 13.85 | 13.8 | -0.4% | 0.0% | -0.5% | -5.9% to +2.3% | 1 / 2 / 10 | 1.0000 | 0 | not proven |
| markdown vs no-tags | reasoning calls | 11.7472 | 10.7 | -8.9% | 0.0% | -12.1% | -26.2% to +0.2% | 6 / 3 / 4 | 0.5078 | 0 | not asked |
| markdown vs no-tags | tokens from the cache in percent | 38.8071 | 33.0295 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| markdown vs no-tags | tokens from the cache after the first request in percent | 98.0602 | 98.4087 | +0.4% | +0.4% | +0.4% | too few items | 0 / 0 / 1 | 1.0000 | 12 | not asked |
| markdown vs no-tags | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| markdown vs no-tags | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 13 | no data |
| markdown vs no-tags | facts kept in the answer in percent | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | not asked |
| markdown vs no-tags | wrong statements in the answer | 0.1 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) |
| markdown vs no-tags | time to the first answer in ms | 32,242 | 32,629 | +1.2% | +4.3% | -0.9% | -10.5% to +7.5% | 6 / 7 / 0 | 1.0000 | 0 | not asked |
| markdown vs no-tags | time in tools in ms | 34.775 | 57.3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| markdown vs no-tags | steps | 13.85 | 13.8 | -0.4% | 0.0% | -0.5% | -5.9% to +2.3% | 1 / 2 / 10 | 1.0000 | 0 | not asked |
| markdown vs no-tags | tool calls | 0.85 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| markdown vs no-tags | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) |
| markdown vs no-tags | fresh input tokens | 261,149 | 279,448 | +7.0% | +6.4% | +6.9% | +4.4% to +10.6% | 0 / 13 / 0 | 0.0002 | 0 | more fresh input tokens |
| markdown vs no-tags | cached input tokens | 17,216 | 17,623 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) |
| markdown vs no-tags | output tokens | 4,849 | 5,195 | +7.1% | +5.5% | +1.6% | -13.0% to +10.1% | 3 / 8 / 2 | 0.2266 | 0 | not proven |
| markdown vs no-tags | thinking tokens | 1,992 | 2,241 | +12.5% | +8.7% | +1.9% | -20.6% to +19.3% | 4 / 8 / 1 | 0.3877 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: markdown vs html

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| html-to-markdown | cost in dollars | 13 | 13 | 2.088 | 1.1714 | -43.9% | -41.3% | -48.9% to -30.9% | cheaper | not measured |
| html-to-markdown | total time in ms | 13 | 13 | 50,036 | 49,502 | -1.1% | -2.8% | -7.8% to +4.7% | not asked | not measured |
| html-to-markdown | time waiting for the model in ms | 13 | 13 | 44,451 | 43,643 | -1.8% | -4.5% | -10.2% to +3.7% | not proven | not measured |
| html-to-markdown | time waiting for the first token in ms | 13 | 13 | 11,266 | 10,754 | -4.5% | -6.2% | -14.1% to +4.3% | not asked | not measured |
| html-to-markdown | time of the model at work in ms | 13 | 13 | 33,222 | 32,935 | -0.9% | -4.1% | -11.6% to +3.9% | not asked | not measured |
| html-to-markdown | rest of the time in ms | 13 | 13 | 5,529 | 5,755 | +4.1% | +2.6% | -3.2% to +28.1% | not asked | not measured |
| html-to-markdown | requests | 13 | 13 | 13.4 | 13.8 | +3.0% | +2.5% | -0.3% to +5.1% | not proven | not measured |
| html-to-markdown | reasoning calls | 13 | 13 | 11.5444 | 10.7 | -7.3% | -9.6% | -19.3% to +5.9% | not asked | not measured |
| html-to-markdown | tokens from the cache in percent | 13 | 13 | 19.8504 | 33.0295 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| html-to-markdown | tokens from the cache after the first request in percent | 1 | 1 | 98.1334 | 98.4087 | +0.3% | +0.3% | too few items | not asked | not measured |
| html-to-markdown | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| html-to-markdown | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| html-to-markdown | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| html-to-markdown | wrong statements in the answer | 13 | 13 | 0 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| html-to-markdown | time to the first answer in ms | 13 | 13 | 33,110 | 32,629 | -1.5% | -2.7% | -8.4% to +8.3% | not asked | not measured |
| html-to-markdown | time in tools in ms | 13 | 13 | 18.8 | 57.3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| html-to-markdown | steps | 13 | 13 | 13.4 | 13.8 | +3.0% | +2.5% | -0.3% to +5.1% | not asked | not measured |
| html-to-markdown | tool calls | 13 | 13 | 0.4 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| html-to-markdown | commands that asked the internet | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| html-to-markdown | fresh input tokens | 13 | 13 | 508,525 | 279,448 | -45.0% | -42.4% | -49.8% to -31.5% | fewer fresh input tokens | not measured |
| html-to-markdown | cached input tokens | 13 | 13 | 14,492 | 17,623 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 13 jobs have any) | not measured |
| html-to-markdown | output tokens | 13 | 13 | 5,249 | 5,195 | -1.0% | -4.7% | -12.8% to +3.6% | not proven | not measured |
| html-to-markdown | thinking tokens | 13 | 13 | 2,294 | 2,241 | -2.3% | -3.8% | -13.7% to +13.9% | not proven | not measured |

## By group: no-tags vs html

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| html-to-markdown | cost in dollars | 13 | 13 | 2.088 | 1.0948 | -47.6% | -44.9% | -53.2% to -34.2% | cheaper | not measured |
| html-to-markdown | total time in ms | 13 | 13 | 50,036 | 47,416 | -5.2% | -4.8% | -9.4% to +5.4% | not asked | not measured |
| html-to-markdown | time waiting for the model in ms | 13 | 13 | 44,451 | 41,827 | -5.9% | -5.4% | -10.5% to +6.9% | not proven | not measured |
| html-to-markdown | time waiting for the first token in ms | 13 | 13 | 11,266 | 10,850 | -3.7% | -5.0% | -13.9% to +6.7% | not asked | not measured |
| html-to-markdown | time of the model at work in ms | 13 | 13 | 33,222 | 31,023 | -6.6% | -4.6% | -12.4% to +5.2% | not asked | not measured |
| html-to-markdown | rest of the time in ms | 13 | 13 | 5,529 | 5,508 | -0.4% | -0.4% | -2.5% to +2.1% | not asked | not measured |
| html-to-markdown | requests | 13 | 13 | 13.4 | 13.85 | +3.4% | +3.0% | +0.2% to +10.6% | not proven | not measured |
| html-to-markdown | reasoning calls | 13 | 13 | 11.5444 | 11.7472 | +1.8% | +3.0% | -11.0% to +18.8% | not asked | not measured |
| html-to-markdown | tokens from the cache in percent | 13 | 13 | 19.8504 | 38.8071 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| html-to-markdown | tokens from the cache after the first request in percent | 1 | 1 | 98.1334 | 98.0602 | -0.1% | -0.1% | too few items | not asked | not measured |
| html-to-markdown | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| html-to-markdown | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| html-to-markdown | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| html-to-markdown | wrong statements in the answer | 13 | 13 | 0 | 0.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| html-to-markdown | time to the first answer in ms | 13 | 13 | 33,110 | 32,242 | -2.6% | -1.8% | -9.6% to +12.4% | not asked | not measured |
| html-to-markdown | time in tools in ms | 13 | 13 | 18.8 | 34.775 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| html-to-markdown | steps | 13 | 13 | 13.4 | 13.85 | +3.4% | +3.0% | +0.2% to +10.6% | not asked | not measured |
| html-to-markdown | tool calls | 13 | 13 | 0.4 | 0.85 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| html-to-markdown | commands that asked the internet | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| html-to-markdown | fresh input tokens | 13 | 13 | 508,525 | 261,149 | -48.6% | -45.9% | -54.2% to -35.0% | fewer fresh input tokens | not measured |
| html-to-markdown | cached input tokens | 13 | 13 | 14,492 | 17,216 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| html-to-markdown | output tokens | 13 | 13 | 5,249 | 4,849 | -7.6% | -6.2% | -13.1% to +3.6% | not proven | not measured |
| html-to-markdown | thinking tokens | 13 | 13 | 2,294 | 1,992 | -13.1% | -5.4% | -20.5% to +18.0% | not proven | not measured |

## By group: markdown vs no-tags

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| html-to-markdown | cost in dollars | 13 | 13 | 1.0948 | 1.1714 | +7.0% | +6.9% | +4.4% to +10.3% | more expensive | not measured |
| html-to-markdown | total time in ms | 13 | 13 | 47,416 | 49,502 | +4.4% | +2.2% | -5.3% to +7.1% | not asked | not measured |
| html-to-markdown | time waiting for the model in ms | 13 | 13 | 41,827 | 43,643 | +4.3% | +0.9% | -11.5% to +7.6% | not proven | not measured |
| html-to-markdown | time waiting for the first token in ms | 13 | 13 | 10,850 | 10,754 | -0.9% | -1.2% | -15.2% to +5.9% | not asked | not measured |
| html-to-markdown | time of the model at work in ms | 13 | 13 | 31,023 | 32,935 | +6.2% | +0.5% | -15.3% to +9.6% | not asked | not measured |
| html-to-markdown | rest of the time in ms | 13 | 13 | 5,508 | 5,755 | +4.5% | +3.0% | -3.3% to +23.1% | not asked | not measured |
| html-to-markdown | requests | 13 | 13 | 13.85 | 13.8 | -0.4% | -0.5% | -5.9% to +2.3% | not proven | not measured |
| html-to-markdown | reasoning calls | 13 | 13 | 11.7472 | 10.7 | -8.9% | -12.1% | -26.2% to +0.2% | not asked | not measured |
| html-to-markdown | tokens from the cache in percent | 13 | 13 | 38.8071 | 33.0295 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| html-to-markdown | tokens from the cache after the first request in percent | 1 | 1 | 98.0602 | 98.4087 | +0.4% | +0.4% | too few items | not asked | not measured |
| html-to-markdown | cache breaks | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| html-to-markdown | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| html-to-markdown | facts kept in the answer in percent | 13 | 13 | 1,300 | 1,300 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| html-to-markdown | wrong statements in the answer | 13 | 13 | 0.1 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 13 jobs have any) | not measured |
| html-to-markdown | time to the first answer in ms | 13 | 13 | 32,242 | 32,629 | +1.2% | -0.9% | -10.5% to +7.5% | not asked | not measured |
| html-to-markdown | time in tools in ms | 13 | 13 | 34.775 | 57.3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| html-to-markdown | steps | 13 | 13 | 13.85 | 13.8 | -0.4% | -0.5% | -5.9% to +2.3% | not asked | not measured |
| html-to-markdown | tool calls | 13 | 13 | 0.85 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| html-to-markdown | commands that asked the internet | 13 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 13 jobs have any) | not measured |
| html-to-markdown | fresh input tokens | 13 | 13 | 261,149 | 279,448 | +7.0% | +6.9% | +4.4% to +10.6% | more fresh input tokens | not measured |
| html-to-markdown | cached input tokens | 13 | 13 | 17,216 | 17,623 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any) | not measured |
| html-to-markdown | output tokens | 13 | 13 | 4,849 | 5,195 | +7.1% | +1.6% | -13.0% to +10.1% | not proven | not measured |
| html-to-markdown | thinking tokens | 13 | 13 | 1,992 | 2,241 | +12.5% | +1.9% | -20.6% to +19.3% | not proven | not measured |

## Every item: cost in dollars

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 0.245913 | 0.0946826 | 0.0798906 |
| `docs-chartjs-2` | 0.194477 | 0.101908 | 0.0959056 |
| `docs-cmsis` | 0.0920448 | 0.0782638 | 0.0770678 |
| `docs-flatbuffers` | 0.195336 | 0.10459 | 0.0981263 |
| `docs-hatch` | 0.187079 | 0.085235 | 0.076891 |
| `docs-jj` | 0.191172 | 0.0935985 | 0.085205 |
| `docs-just-2` | 0.131634 | 0.0804167 | 0.0791955 |
| `docs-okio` | 0.13603 | 0.0861912 | 0.0814287 |
| `docs-rustup-2` | 0.13659 | 0.0849167 | 0.0824227 |
| `docs-rxjava-2` | 0.118797 | 0.0887087 | 0.0827538 |
| `docs-three` | 0.088474 | 0.0781733 | 0.0770444 |
| `docs-uv-2` | 0.197899 | 0.093879 | 0.085312 |
| `docs-uvicorn-2` | 0.172543 | 0.100884 | 0.0935144 |

## Every item: total time in ms

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 2,536 | 2,642 | 2,857 |
| `docs-chartjs-2` | 2,833 | 2,751 | 2,750 |
| `docs-cmsis` | 3,020 | 2,758 | 2,707 |
| `docs-flatbuffers` | 6,930 | 6,878 | 6,208 |
| `docs-hatch` | 3,555 | 3,284 | 3,104 |
| `docs-jj` | 2,862 | 2,594 | 2,900 |
| `docs-just-2` | 2,873 | 2,882 | 2,680 |
| `docs-okio` | 4,259 | 4,102 | 3,765 |
| `docs-rustup-2` | 4,134 | 3,835 | 3,618 |
| `docs-rxjava-2` | 4,398 | 5,361 | 5,281 |
| `docs-three` | 2,212 | 1,787 | 2,121 |
| `docs-uv-2` | 4,983 | 4,588 | 4,271 |
| `docs-uvicorn-2` | 5,440 | 6,041 | 5,154 |

## Every item: time waiting for the model in ms

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 2,071 | 1,894 | 2,419 |
| `docs-chartjs-2` | 2,391 | 2,318 | 2,327 |
| `docs-cmsis` | 2,600 | 2,348 | 2,293 |
| `docs-flatbuffers` | 6,487 | 6,470 | 5,735 |
| `docs-hatch` | 3,122 | 2,867 | 2,678 |
| `docs-jj` | 2,444 | 2,138 | 2,462 |
| `docs-just-2` | 2,468 | 2,453 | 2,274 |
| `docs-okio` | 3,821 | 3,687 | 3,328 |
| `docs-rustup-2` | 3,707 | 3,417 | 3,211 |
| `docs-rxjava-2` | 3,984 | 4,896 | 4,857 |
| `docs-three` | 1,790 | 1,364 | 1,696 |
| `docs-uv-2` | 4,565 | 4,186 | 3,841 |
| `docs-uvicorn-2` | 5,001 | 5,608 | 4,708 |

## Every item: time waiting for the first token in ms

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 780.7 | 691 | 969.6 |
| `docs-chartjs-2` | 906.1 | 718.5 | 717.2 |
| `docs-cmsis` | 922.1 | 978.7 | 965 |
| `docs-flatbuffers` | 954 | 871.1 | 908 |
| `docs-hatch` | 754.2 | 693.3 | 652.9 |
| `docs-jj` | 753 | 813.75 | 714.75 |
| `docs-just-2` | 774 | 669.5 | 644.75 |
| `docs-okio` | 756 | 724.375 | 957.375 |
| `docs-rustup-2` | 861 | 674.111 | 649.222 |
| `docs-rxjava-2` | 1,055 | 1,275 | 1,219 |
| `docs-three` | 931.556 | 688.111 | 722.111 |
| `docs-uv-2` | 825.3 | 749.3 | 723.1 |
| `docs-uvicorn-2` | 993.3 | 1,207 | 1,007 |

## Every item: time of the model at work in ms

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 1,297 | 1,210 | 1,453 |
| `docs-chartjs-2` | 1,488 | 1,601 | 1,610 |
| `docs-cmsis` | 1,677 | 1,374 | 1,333 |
| `docs-flatbuffers` | 5,533 | 5,604 | 4,828 |
| `docs-hatch` | 2,372 | 2,178 | 2,031 |
| `docs-jj` | 1,695 | 1,328 | 1,755 |
| `docs-just-2` | 1,694 | 1,786 | 1,632 |
| `docs-okio` | 3,068 | 2,970 | 2,374 |
| `docs-rustup-2` | 2,847 | 2,745 | 2,566 |
| `docs-rxjava-2` | 2,933 | 3,620 | 3,637 |
| `docs-three` | 864.333 | 681.222 | 979.889 |
| `docs-uv-2` | 3,745 | 3,438 | 3,121 |
| `docs-uvicorn-2` | 4,010 | 4,400 | 3,704 |

## Every item: rest of the time in ms

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 458.5 | 741.4 | 434.4 |
| `docs-chartjs-2` | 439 | 430.9 | 422.5 |
| `docs-cmsis` | 420.9 | 405.8 | 409.1 |
| `docs-flatbuffers` | 437.6 | 400.3 | 469.2 |
| `docs-hatch` | 429.4 | 411.9 | 420.3 |
| `docs-jj` | 414 | 452.5 | 429.75 |
| `docs-just-2` | 405.125 | 425.875 | 403.75 |
| `docs-okio` | 435.125 | 407.625 | 424.5 |
| `docs-rustup-2` | 426.556 | 415.333 | 402.667 |
| `docs-rxjava-2` | 402 | 425.5 | 410.8 |
| `docs-three` | 415.889 | 417.444 | 419.111 |
| `docs-uv-2` | 412.8 | 400.7 | 427.1 |
| `docs-uvicorn-2` | 432.6 | 420.2 | 434.4 |

## Every item: requests

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 1 | 1 | 1 |
| `docs-chartjs-2` | 1 | 1 | 1 |
| `docs-cmsis` | 1 | 1 | 1 |
| `docs-flatbuffers` | 1.1 | 1.1 | 1.1 |
| `docs-hatch` | 1 | 1 | 1 |
| `docs-jj` | 1 | 1 | 1 |
| `docs-just-2` | 1 | 1 | 1 |
| `docs-okio` | 1 | 1 | 1.25 |
| `docs-rustup-2` | 1 | 1 | 1 |
| `docs-rxjava-2` | 1.2 | 1.4 | 1.3 |
| `docs-three` | 1 | 1 | 1 |
| `docs-uv-2` | 1 | 1 | 1 |
| `docs-uvicorn-2` | 1.1 | 1.3 | 1.2 |

## Every item: reasoning calls

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 0.4 | 0.4 | 0.7 |
| `docs-chartjs-2` | 0.8 | 0.8 | 0.9 |
| `docs-cmsis` | 1 | 0.8 | 1 |
| `docs-flatbuffers` | 1.1 | 1.1 | 1.1 |
| `docs-hatch` | 0.8 | 0.7 | 0.6 |
| `docs-jj` | 1 | 0.75 | 1 |
| `docs-just-2` | 1 | 1 | 1 |
| `docs-okio` | 1 | 0.75 | 1.125 |
| `docs-rustup-2` | 1 | 0.666667 | 0.666667 |
| `docs-rxjava-2` | 0.9 | 1.3 | 1.1 |
| `docs-three` | 0.444444 | 0.333333 | 0.555556 |
| `docs-uv-2` | 1 | 0.8 | 0.8 |
| `docs-uvicorn-2` | 1.1 | 1.3 | 1.2 |

## Every item: tokens from the cache in percent

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 0 | 0 | 0 |
| `docs-chartjs-2` | 0 | 0 | 0 |
| `docs-cmsis` | 0 | 0 | 0 |
| `docs-flatbuffers` | 4.9726 | 4.94803 | 4.94618 |
| `docs-hatch` | 0 | 0 | 0 |
| `docs-jj` | 0 | 0 | 0 |
| `docs-just-2` | 0 | 0 | 0 |
| `docs-okio` | 0 | 0 | 12.4056 |
| `docs-rustup-2` | 0 | 0 | 0 |
| `docs-rxjava-2` | 9.90541 | 13.2316 | 11.5568 |
| `docs-three` | 0 | 0 | 0 |
| `docs-uv-2` | 0 | 0 | 0 |
| `docs-uvicorn-2` | 4.97241 | 14.8499 | 9.89844 |

## Every item: tokens from the cache after the first request in percent

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | no data | no data | no data |
| `docs-chartjs-2` | no data | no data | no data |
| `docs-cmsis` | no data | no data | no data |
| `docs-flatbuffers` | no data | no data | no data |
| `docs-hatch` | no data | no data | no data |
| `docs-jj` | no data | no data | no data |
| `docs-just-2` | no data | no data | no data |
| `docs-okio` | no data | no data | no data |
| `docs-rustup-2` | no data | no data | no data |
| `docs-rxjava-2` | 98.1334 | 98.4087 | 98.0602 |
| `docs-three` | no data | no data | no data |
| `docs-uv-2` | no data | no data | no data |
| `docs-uvicorn-2` | no data | no data | no data |

## Every item: cache breaks

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 0 | 0 | 0 |
| `docs-chartjs-2` | 0 | 0 | 0 |
| `docs-cmsis` | 0 | 0 | 0 |
| `docs-flatbuffers` | 0 | 0 | 0 |
| `docs-hatch` | 0 | 0 | 0 |
| `docs-jj` | 0 | 0 | 0 |
| `docs-just-2` | 0 | 0 | 0 |
| `docs-okio` | 0 | 0 | 0 |
| `docs-rustup-2` | 0 | 0 | 0 |
| `docs-rxjava-2` | 0 | 0 | 0 |
| `docs-three` | 0 | 0 | 0 |
| `docs-uv-2` | 0 | 0 | 0 |
| `docs-uvicorn-2` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | no data | no data | no data |
| `docs-chartjs-2` | no data | no data | no data |
| `docs-cmsis` | no data | no data | no data |
| `docs-flatbuffers` | no data | no data | no data |
| `docs-hatch` | no data | no data | no data |
| `docs-jj` | no data | no data | no data |
| `docs-just-2` | no data | no data | no data |
| `docs-okio` | no data | no data | no data |
| `docs-rustup-2` | no data | no data | no data |
| `docs-rxjava-2` | no data | no data | no data |
| `docs-three` | no data | no data | no data |
| `docs-uv-2` | no data | no data | no data |
| `docs-uvicorn-2` | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 100 | 100 | 100 |
| `docs-chartjs-2` | 100 | 100 | 100 |
| `docs-cmsis` | 100 | 100 | 100 |
| `docs-flatbuffers` | 100 | 100 | 100 |
| `docs-hatch` | 100 | 100 | 100 |
| `docs-jj` | 100 | 100 | 100 |
| `docs-just-2` | 100 | 100 | 100 |
| `docs-okio` | 100 | 100 | 100 |
| `docs-rustup-2` | 100 | 100 | 100 |
| `docs-rxjava-2` | 100 | 100 | 100 |
| `docs-three` | 100 | 100 | 100 |
| `docs-uv-2` | 100 | 100 | 100 |
| `docs-uvicorn-2` | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 0 | 0 | 0 |
| `docs-chartjs-2` | 0 | 0 | 0 |
| `docs-cmsis` | 0 | 0.2 | 0.1 |
| `docs-flatbuffers` | 0 | 0 | 0 |
| `docs-hatch` | 0 | 0 | 0 |
| `docs-jj` | 0 | 0 | 0 |
| `docs-just-2` | 0 | 0 | 0 |
| `docs-okio` | 0 | 0 | 0 |
| `docs-rustup-2` | 0 | 0 | 0 |
| `docs-rxjava-2` | 0 | 0 | 0 |
| `docs-three` | 0 | 0 | 0 |
| `docs-uv-2` | 0 | 0 | 0 |
| `docs-uvicorn-2` | 0 | 0 | 0 |

## Every item: time to the first answer in ms

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 1,545 | 1,745 | 1,867 |
| `docs-chartjs-2` | 2,008 | 1,956 | 1,863 |
| `docs-cmsis` | 2,005 | 1,874 | 1,957 |
| `docs-flatbuffers` | 4,575 | 4,520 | 3,993 |
| `docs-hatch` | 2,302 | 2,144 | 1,923 |
| `docs-jj` | 2,295 | 2,128 | 2,340 |
| `docs-just-2` | 2,128 | 2,181 | 2,073 |
| `docs-okio` | 3,064 | 2,687 | 3,034 |
| `docs-rustup-2` | 2,740 | 2,364 | 2,266 |
| `docs-rxjava-2` | 2,133 | 2,261 | 3,150 |
| `docs-three` | 1,617 | 1,366 | 1,617 |
| `docs-uv-2` | 3,224 | 2,823 | 2,562 |
| `docs-uvicorn-2` | 3,473 | 4,582 | 3,597 |

## Every item: time in tools in ms

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 0 | 0 | 0 |
| `docs-chartjs-2` | 0 | 0 | 0 |
| `docs-cmsis` | 0 | 0 | 0 |
| `docs-flatbuffers` | 5.8 | 3.3 | 3.3 |
| `docs-hatch` | 0 | 0 | 0 |
| `docs-jj` | 0 | 0 | 0 |
| `docs-just-2` | 0 | 0 | 0 |
| `docs-okio` | 0 | 0 | 8.875 |
| `docs-rustup-2` | 0 | 0 | 0 |
| `docs-rxjava-2` | 8.9 | 40.5 | 14.1 |
| `docs-three` | 0 | 0 | 0 |
| `docs-uv-2` | 0 | 0 | 0 |
| `docs-uvicorn-2` | 4.1 | 13.5 | 8.5 |

## Every item: steps

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 1 | 1 | 1 |
| `docs-chartjs-2` | 1 | 1 | 1 |
| `docs-cmsis` | 1 | 1 | 1 |
| `docs-flatbuffers` | 1.1 | 1.1 | 1.1 |
| `docs-hatch` | 1 | 1 | 1 |
| `docs-jj` | 1 | 1 | 1 |
| `docs-just-2` | 1 | 1 | 1 |
| `docs-okio` | 1 | 1 | 1.25 |
| `docs-rustup-2` | 1 | 1 | 1 |
| `docs-rxjava-2` | 1.2 | 1.4 | 1.3 |
| `docs-three` | 1 | 1 | 1 |
| `docs-uv-2` | 1 | 1 | 1 |
| `docs-uvicorn-2` | 1.1 | 1.3 | 1.2 |

## Every item: tool calls

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 0 | 0 | 0 |
| `docs-chartjs-2` | 0 | 0 | 0 |
| `docs-cmsis` | 0 | 0 | 0 |
| `docs-flatbuffers` | 0.1 | 0.1 | 0.1 |
| `docs-hatch` | 0 | 0 | 0 |
| `docs-jj` | 0 | 0 | 0 |
| `docs-just-2` | 0 | 0 | 0 |
| `docs-okio` | 0 | 0 | 0.25 |
| `docs-rustup-2` | 0 | 0 | 0 |
| `docs-rxjava-2` | 0.2 | 0.4 | 0.3 |
| `docs-three` | 0 | 0 | 0 |
| `docs-uv-2` | 0 | 0 | 0 |
| `docs-uvicorn-2` | 0.1 | 0.3 | 0.2 |

## Every item: commands that asked the internet

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 0 | 0 | 0 |
| `docs-chartjs-2` | 0 | 0 | 0 |
| `docs-cmsis` | 0 | 0 | 0 |
| `docs-flatbuffers` | 0 | 0 | 0 |
| `docs-hatch` | 0 | 0 | 0 |
| `docs-jj` | 0 | 0 | 0 |
| `docs-just-2` | 0 | 0 | 0 |
| `docs-okio` | 0 | 0 | 0 |
| `docs-rustup-2` | 0 | 0 | 0 |
| `docs-rxjava-2` | 0 | 0 | 0 |
| `docs-three` | 0 | 0 | 0 |
| `docs-uv-2` | 0 | 0 | 0 |
| `docs-uvicorn-2` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 60,940 | 23,179 | 19,402 |
| `docs-chartjs-2` | 48,027 | 24,819 | 23,318 |
| `docs-cmsis` | 22,344 | 19,027 | 18,751 |
| `docs-flatbuffers` | 46,593 | 23,951 | 22,611 |
| `docs-hatch` | 45,848 | 20,481 | 18,438 |
| `docs-jj` | 47,155 | 22,914 | 20,690 |
| `docs-just-2` | 32,235 | 19,422 | 19,167 |
| `docs-okio` | 32,807 | 20,345 | 19,281 |
| `docs-rustup-2` | 32,965 | 20,093 | 19,577 |
| `docs-rxjava-2` | 28,388 | 20,535 | 19,113 |
| `docs-three` | 21,778 | 19,282 | 18,887 |
| `docs-uv-2` | 47,969 | 22,061 | 20,077 |
| `docs-uvicorn-2` | 41,476 | 23,339 | 21,838 |

## Every item: cached input tokens

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 0 | 0 | 0 |
| `docs-chartjs-2` | 0 | 0 | 0 |
| `docs-cmsis` | 0 | 0 | 0 |
| `docs-flatbuffers` | 4,663 | 2,399 | 2,265 |
| `docs-hatch` | 0 | 0 | 0 |
| `docs-jj` | 0 | 0 | 0 |
| `docs-just-2` | 0 | 0 | 0 |
| `docs-okio` | 0 | 0 | 4,812 |
| `docs-rustup-2` | 0 | 0 | 0 |
| `docs-rxjava-2` | 5,673 | 8,273 | 5,776 |
| `docs-three` | 0 | 0 | 0 |
| `docs-uv-2` | 0 | 0 | 0 |
| `docs-uvicorn-2` | 4,155 | 6,951 | 4,362 |

## Every item: output tokens

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 215.5 | 196.9 | 228.5 |
| `docs-chartjs-2` | 237.1 | 263.4 | 263.6 |
| `docs-cmsis` | 267.2 | 215.9 | 206.7 |
| `docs-flatbuffers` | 850 | 854.9 | 745.9 |
| `docs-hatch` | 369.1 | 331.5 | 314.3 |
| `docs-jj` | 255.75 | 194.75 | 245 |
| `docs-just-2` | 269.875 | 273.375 | 253.25 |
| `docs-okio` | 480.75 | 481.625 | 383 |
| `docs-rustup-2` | 473.556 | 455 | 412 |
| `docs-rxjava-2` | 468.2 | 574.7 | 572.9 |
| `docs-three` | 136.778 | 105.111 | 150.222 |
| `docs-uv-2` | 602.7 | 563.9 | 500.8 |
| `docs-uvicorn-2` | 622.7 | 683.7 | 573.3 |

## Every item: thinking tokens

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 45.1 | 41.9 | 60.4 |
| `docs-chartjs-2` | 86.6 | 120.1 | 99.6 |
| `docs-cmsis` | 97.5 | 72.1 | 83.8 |
| `docs-flatbuffers` | 380.9 | 382.9 | 300.4 |
| `docs-hatch` | 161 | 147.3 | 124.7 |
| `docs-jj` | 157.75 | 114.5 | 155 |
| `docs-just-2` | 143.875 | 153 | 142.25 |
| `docs-okio` | 270.25 | 224.25 | 148 |
| `docs-rustup-2` | 219.556 | 192.333 | 176.889 |
| `docs-rxjava-2` | 163.5 | 239 | 240.2 |
| `docs-three` | 41.2222 | 35.5556 | 70.6667 |
| `docs-uv-2` | 291.8 | 257.7 | 207.6 |
| `docs-uvicorn-2` | 234.7 | 260.8 | 182.7 |

## Every item: right answer

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-chartjs-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-cmsis` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-flatbuffers` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-hatch` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-jj` | 4 of 4 | 4 of 4 | 4 of 4 |
| `docs-just-2` | 8 of 8 | 8 of 8 | 8 of 8 |
| `docs-okio` | 8 of 8 | 8 of 8 | 8 of 8 |
| `docs-rustup-2` | 9 of 9 | 9 of 9 | 9 of 9 |
| `docs-rxjava-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-three` | 9 of 9 | 9 of 9 | 9 of 9 |
| `docs-uv-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-uvicorn-2` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: answer names the fact

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-chartjs-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-cmsis` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-flatbuffers` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-hatch` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-jj` | 4 of 4 | 4 of 4 | 4 of 4 |
| `docs-just-2` | 8 of 8 | 8 of 8 | 8 of 8 |
| `docs-okio` | 8 of 8 | 8 of 8 | 8 of 8 |
| `docs-rustup-2` | 9 of 9 | 9 of 9 | 9 of 9 |
| `docs-rxjava-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-three` | 9 of 9 | 9 of 9 | 9 of 9 |
| `docs-uv-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-uvicorn-2` | 10 of 10 | 10 of 10 | 10 of 10 |

## Every item: nothing false beside the answer

| Item | html | markdown | no-tags |
|---|---|---|---|
| `docs-bootstrap-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-chartjs-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-cmsis` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-flatbuffers` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-hatch` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-jj` | 4 of 4 | 4 of 4 | 4 of 4 |
| `docs-just-2` | 8 of 8 | 8 of 8 | 8 of 8 |
| `docs-okio` | 8 of 8 | 8 of 8 | 8 of 8 |
| `docs-rustup-2` | 9 of 9 | 8 of 9 | 9 of 9 |
| `docs-rxjava-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-three` | 9 of 9 | 9 of 9 | 9 of 9 |
| `docs-uv-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-uvicorn-2` | 10 of 10 | 10 of 10 | 10 of 10 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
