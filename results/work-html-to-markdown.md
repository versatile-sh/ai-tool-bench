# Working from a page that html-to-markdown made shorter: the page is pasted

**The idea.** Hand over the same page as HTML, as Markdown from the tool, and as text without tags from one line of Perl, and ask the same question.

**Question.** When somebody hands a page of documentation to an agent and asks about it, does Markdown in place of HTML save money, and is the answer as often right?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 11 questions about one page of documentation each, in five wordings |
| **Runs** | 4 to 10 per job and side, 303 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | The pages are as their projects published them, so an answer could come from memory. That was tested first: asked without the page, twice for each job, the model named the fact in 0 of 22 answers. Seven earlier questions did not pass this test and were replaced. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Eleven pages of documentation from 11 projects, made with eight programs, one job in each, with one agent, one model and one effort. Shops, news and pages that a script fills can behave differently. Every question asks for one name, number or version that stands in the text of the page, so colours, layout and hidden elements are not asked about. When a tool drops that place, the answer counts as wrong. The answer to one short question is a small part of the bill, so a longer talk about the same page can save more or less. The converter runs with its defaults and keeps the navigation of the page. The control drops the addresses of all links as well, and none of the questions needs one. Two more jobs were recorded and count nowhere, because what their page says was no longer so in public; work-html-to-markdown-with-withdrawn is the recording with them. Version tested: html-to-markdown 2.5.3. 12 of 303 sessions found their whole text in the cache (html 12). They are counted at the price of storing it. Rounds left out on every side, because a side loaded the library of its job from the internet: 9. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| html (the reference) | right answer: 101 of 101 (100.0%, interval 96.3% to 100.0%); answer names the fact: 101 of 101 (100.0%, interval 96.3% to 100.0%); nothing false beside the answer: 101 of 101 (100.0%, interval 96.3% to 100.0%) | 1.8154 | the reference | 41,643 | the reference | 36,924 | the reference | 9,649 | the reference | 27,307 | the reference | 4,668 | the reference | 11.4 | the reference | 9.5444 | the reference | 19.8504 | the reference | 98.1334 | the reference | 0 | the reference | no data | no data | 1,100 | the reference | 0 | the reference | 27,306 | the reference | 18.8 | the reference | 11.4 | the reference | 0.4 | the reference | 0 | the reference | 442,754 | the reference | 14,492 | the reference | 4,295 | the reference | 1,804 | the reference |
| markdown | right answer: 101 of 101 (100.0%, interval 96.3% to 100.0%); answer names the fact: 101 of 101 (100.0%, interval 96.3% to 100.0%); nothing false beside the answer: 101 of 101 (100.0%, interval 96.3% to 100.0%) | 1.0003 | -42.0% (-50.6% to -27.8%) | 41,566 | -2.3% (-8.5% to +6.6%) | 36,540 | -4.3% (-11.2% to +5.6%) | 9,356 | -4.9% (-14.2% to +7.3%) | 27,220 | -4.2% (-13.3% to +5.9%) | 4,933 | +4.0% (-2.8% to +33.2%) | 11.8 | +3.0% (-0.5% to +6.0%) | 9.2833 | -5.5% (-15.7% to +11.4%) | 33.0295 | none in most jobs | 98.4087 | +0.3% | 0 | none in most jobs | no data | no data | 1,100 | 0.0% (0.0% to 0.0%) | 0.2 | none in most jobs | 27,579 | -0.7% (-7.2% to +11.6%) | 57.3 | none in most jobs | 11.8 | +3.0% (-0.5% to +6.0%) | 0.8 | none in most jobs | 0 | none in most jobs | 239,011 | -43.0% (-51.5% to -28.1%) | 17,623 | none in most jobs | 4,258 | -5.2% (-14.7% to +5.4%) | 1,825 | -1.6% (-14.0% to +18.1%) |
| no-tags | right answer: 101 of 101 (100.0%, interval 96.3% to 100.0%); answer names the fact: 101 of 101 (100.0%, interval 96.3% to 100.0%); nothing false beside the answer: 101 of 101 (100.0%, interval 96.3% to 100.0%) | 0.9309 | -45.7% (-55.1% to -31.5%) | 40,033 | -3.5% (-8.8% to +8.1%) | 35,288 | -3.9% (-9.9% to +9.7%) | 9,243 | -5.5% (-14.0% to +6.4%) | 26,083 | -2.3% (-11.1% to +8.3%) | 4,680 | +0.3% (-2.1% to +2.9%) | 11.6 | +1.5% (-0.2% to +3.1%) | 9.9556 | +6.2% (-6.9% to +25.1%) | 26.4014 | none in most jobs | 98.0602 | -0.1% | 0 | none in most jobs | no data | no data | 1,100 | 0.0% (0.0% to 0.0%) | 0.1 | none in most jobs | 26,942 | -0.4% (-9.1% to +16.6%) | 25.9 | none in most jobs | 11.6 | +1.5% (-0.2% to +3.1%) | 0.6 | none in most jobs | 0 | none in most jobs | 222,292 | -46.7% (-56.0% to -31.9%) | 12,404 | none in most jobs | 4,054 | -4.1% (-12.3% to +6.4%) | 1,667 | +0.7% (-15.4% to +28.7%) |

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

- right answer: 101 of 101 (100.0%, interval 96.3% to 100.0%), against 101 of 101 (100.0%, interval 96.3% to 100.0%); difference 0.0 points, 95% interval -3.7 to +3.7: held on these jobs; no project has fewer right answers than before
- answer names the fact: 101 of 101 (100.0%, interval 96.3% to 100.0%), against 101 of 101 (100.0%, interval 96.3% to 100.0%); difference 0.0 points, 95% interval -3.7 to +3.7: not asked
- nothing false beside the answer: 101 of 101 (100.0%, interval 96.3% to 100.0%), against 101 of 101 (100.0%, interval 96.3% to 100.0%); difference 0.0 points, 95% interval -3.7 to +3.7: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -42.0%; 95% interval: -50.6% to -27.8%
- better in 11 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.0010
- fresh input tokens: -43.0% (-51.5% to -28.1%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -4.3% (-11.2% to +5.6%), not proven
- requests: +3.0% (-0.5% to +6.0%), not proven
- output tokens: -5.2% (-14.7% to +5.4%), not proven
- thinking tokens: -1.6% (-14.0% to +18.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 11 of 11 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.0010

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -27.8%).

**What this test could have seen on cost in dollars:** a real change of -35.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### no-tags vs html

**Second question.**

**Thesis.** Work from the text of the page without tags costs less than work from its HTML.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 101 of 101 (100.0%, interval 96.3% to 100.0%), against 101 of 101 (100.0%, interval 96.3% to 100.0%); difference 0.0 points, 95% interval -3.7 to +3.7: held on these jobs; no project has fewer right answers than before
- answer names the fact: 101 of 101 (100.0%, interval 96.3% to 100.0%), against 101 of 101 (100.0%, interval 96.3% to 100.0%); difference 0.0 points, 95% interval -3.7 to +3.7: not asked
- nothing false beside the answer: 101 of 101 (100.0%, interval 96.3% to 100.0%), against 101 of 101 (100.0%, interval 96.3% to 100.0%); difference 0.0 points, 95% interval -3.7 to +3.7: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -45.7%; 95% interval: -55.1% to -31.5%
- better in 11 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.0010
- fresh input tokens: -46.7% (-56.0% to -31.9%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -3.9% (-9.9% to +9.7%), not proven
- requests: +1.5% (-0.2% to +3.1%), not proven
- output tokens: -4.1% (-12.3% to +6.4%), not proven
- thinking tokens: +0.7% (-15.4% to +28.7%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 11 of 11 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0020

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -31.5%).

**What this test could have seen on cost in dollars:** a real change of -39.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### markdown vs no-tags

**Second question.**

**Thesis.** Work from Markdown made by html-to-markdown costs less than work from the text without tags.

**Verdict: more expensive in most examples.**

**Quality first**

- right answer: 101 of 101 (100.0%, interval 96.3% to 100.0%), against 101 of 101 (100.0%, interval 96.3% to 100.0%); difference 0.0 points, 95% interval -3.7 to +3.7: held on these jobs; no project has fewer right answers than before
- answer names the fact: 101 of 101 (100.0%, interval 96.3% to 100.0%), against 101 of 101 (100.0%, interval 96.3% to 100.0%); difference 0.0 points, 95% interval -3.7 to +3.7: not asked
- nothing false beside the answer: 101 of 101 (100.0%, interval 96.3% to 100.0%), against 101 of 101 (100.0%, interval 96.3% to 100.0%); difference 0.0 points, 95% interval -3.7 to +3.7: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs

**Evidence against it, or that weakens it**

- cost in dollars: typically +7.3%; 95% interval: +4.3% to +11.1%
- better in 0 items, worse in 11, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.0010
- time waiting for the model in ms: -0.4% (-13.9% to +7.8%), not proven
- requests: +1.4% (-0.2% to +2.8%), not proven
- fresh input tokens: +7.4% (+4.4% to +11.6%), more fresh input tokens
- output tokens: -1.1% (-18.8% to +8.3%), not proven
- thinking tokens: -2.2% (-26.2% to +16.9%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 11 of 11 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0020

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +4.3%).

**What this test could have seen on cost in dollars:** a real change of -10.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| markdown vs html | right answer | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 0.0 points, 95% interval -3.7 to +3.7 | 0 / 0 / 11 | 1.0000 | **held on these jobs** |
| markdown vs html | answer names the fact | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 0.0 points, 95% interval -3.7 to +3.7 | 0 / 0 / 11 | 1.0000 | **not asked** |
| markdown vs html | nothing false beside the answer | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 0.0 points, 95% interval -3.7 to +3.7 | 0 / 0 / 11 | 1.0000 | **not asked** |
| no-tags vs html | right answer | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 0.0 points, 95% interval -3.7 to +3.7 | 0 / 0 / 11 | 1.0000 | **held on these jobs** |
| no-tags vs html | answer names the fact | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 0.0 points, 95% interval -3.7 to +3.7 | 0 / 0 / 11 | 1.0000 | **not asked** |
| no-tags vs html | nothing false beside the answer | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 0.0 points, 95% interval -3.7 to +3.7 | 0 / 0 / 11 | 1.0000 | **not asked** |
| markdown vs no-tags | right answer | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 0.0 points, 95% interval -3.7 to +3.7 | 0 / 0 / 11 | 1.0000 | **held on these jobs** |
| markdown vs no-tags | answer names the fact | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 0.0 points, 95% interval -3.7 to +3.7 | 0 / 0 / 11 | 1.0000 | **not asked** |
| markdown vs no-tags | nothing false beside the answer | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 101 of 101 (100.0%, interval 96.3% to 100.0%) | 0.0 points, 95% interval -3.7 to +3.7 | 0 / 0 / 11 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| markdown vs html | cost in dollars | 1.8154 | 1.0003 | -44.9% | -46.5% | -42.0% | -50.6% to -27.8% | 11 / 0 / 0 | 0.0010 | 0 | cheaper |
| markdown vs html | total time in ms | 41,643 | 41,566 | -0.2% | -2.9% | -2.3% | -8.5% to +6.6% | 6 / 3 / 2 | 0.5078 | 0 | not asked |
| markdown vs html | time waiting for the model in ms | 36,924 | 36,540 | -1.0% | -8.2% | -4.3% | -11.2% to +5.6% | 7 / 2 / 2 | 0.1797 | 0 | not proven |
| markdown vs html | time waiting for the first token in ms | 9,649 | 9,356 | -3.0% | -8.7% | -4.9% | -14.2% to +7.3% | 7 / 4 / 0 | 0.5488 | 0 | not asked |
| markdown vs html | time of the model at work in ms | 27,307 | 27,220 | -0.3% | -6.7% | -4.2% | -13.3% to +5.9% | 6 / 5 / 0 | 1.0000 | 0 | not asked |
| markdown vs html | rest of the time in ms | 4,668 | 4,933 | +5.7% | -1.8% | +4.0% | -2.8% to +33.2% | 6 / 4 / 1 | 0.7539 | 0 | not asked |
| markdown vs html | requests | 11.4 | 11.8 | +3.5% | 0.0% | +3.0% | -0.5% to +6.0% | 0 / 2 / 9 | 0.5000 | 0 | not proven |
| markdown vs html | reasoning calls | 9.5444 | 9.2833 | -2.7% | 0.0% | -5.5% | -15.7% to +11.4% | 5 / 2 / 4 | 0.4531 | 0 | not asked |
| markdown vs html | tokens from the cache in percent | 19.8504 | 33.0295 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| markdown vs html | tokens from the cache after the first request in percent | 98.1334 | 98.4087 | +0.3% | +0.3% | +0.3% | too few items | 0 / 0 / 1 | 1.0000 | 10 | not asked |
| markdown vs html | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) |
| markdown vs html | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 11 | no data |
| markdown vs html | facts kept in the answer in percent | 1,100 | 1,100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 11 | 1.0000 | 0 | not asked |
| markdown vs html | wrong statements in the answer | 0 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 11 jobs have any) |
| markdown vs html | time to the first answer in ms | 27,306 | 27,579 | +1.0% | -2.6% | -0.7% | -7.2% to +11.6% | 7 / 4 / 0 | 0.5488 | 0 | not asked |
| markdown vs html | time in tools in ms | 18.8 | 57.3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| markdown vs html | steps | 11.4 | 11.8 | +3.5% | 0.0% | +3.0% | -0.5% to +6.0% | 0 / 2 / 9 | 0.5000 | 0 | not asked |
| markdown vs html | tool calls | 0.4 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| markdown vs html | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) |
| markdown vs html | fresh input tokens | 442,754 | 239,011 | -46.0% | -48.3% | -43.0% | -51.5% to -28.1% | 11 / 0 / 0 | 0.0010 | 0 | fewer fresh input tokens |
| markdown vs html | cached input tokens | 14,492 | 17,623 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| markdown vs html | output tokens | 4,295 | 4,258 | -0.9% | -6.4% | -5.2% | -14.7% to +5.4% | 6 / 4 / 1 | 0.7539 | 0 | not proven |
| markdown vs html | thinking tokens | 1,804 | 1,825 | +1.2% | -7.1% | -1.6% | -14.0% to +18.1% | 6 / 4 / 1 | 0.7539 | 0 | not proven |
| no-tags vs html | cost in dollars | 1.8154 | 0.9309 | -48.7% | -49.8% | -45.7% | -55.1% to -31.5% | 11 / 0 / 0 | 0.0010 | 0 | cheaper |
| no-tags vs html | total time in ms | 41,643 | 40,033 | -3.9% | -5.3% | -3.5% | -8.8% to +8.1% | 8 / 3 / 0 | 0.2266 | 0 | not asked |
| no-tags vs html | time waiting for the model in ms | 36,924 | 35,288 | -4.4% | -5.9% | -3.9% | -9.9% to +9.7% | 8 / 2 / 1 | 0.1094 | 0 | not proven |
| no-tags vs html | time waiting for the first token in ms | 9,649 | 9,243 | -4.2% | -5.1% | -5.5% | -14.0% to +6.4% | 7 / 4 / 0 | 0.5488 | 0 | not asked |
| no-tags vs html | time of the model at work in ms | 27,307 | 26,083 | -4.5% | -3.7% | -2.3% | -11.1% to +8.3% | 6 / 5 / 0 | 1.0000 | 0 | not asked |
| no-tags vs html | rest of the time in ms | 4,668 | 4,680 | +0.3% | +0.4% | +0.3% | -2.1% to +2.9% | 4 / 4 / 3 | 1.0000 | 0 | not asked |
| no-tags vs html | requests | 11.4 | 11.6 | +1.8% | 0.0% | +1.5% | -0.2% to +3.1% | 0 / 2 / 9 | 0.5000 | 0 | not proven |
| no-tags vs html | reasoning calls | 9.5444 | 9.9556 | +4.3% | 0.0% | +6.2% | -6.9% to +25.1% | 2 / 5 / 4 | 0.4531 | 0 | not asked |
| no-tags vs html | tokens from the cache in percent | 19.8504 | 26.4014 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| no-tags vs html | tokens from the cache after the first request in percent | 98.1334 | 98.0602 | -0.1% | -0.1% | -0.1% | too few items | 0 / 0 / 1 | 1.0000 | 10 | not asked |
| no-tags vs html | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) |
| no-tags vs html | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 11 | no data |
| no-tags vs html | facts kept in the answer in percent | 1,100 | 1,100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 11 | 1.0000 | 0 | not asked |
| no-tags vs html | wrong statements in the answer | 0 | 0.1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 11 jobs have any) |
| no-tags vs html | time to the first answer in ms | 27,306 | 26,942 | -1.3% | -2.4% | -0.4% | -9.1% to +16.6% | 6 / 4 / 1 | 0.7539 | 0 | not asked |
| no-tags vs html | time in tools in ms | 18.8 | 25.9 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| no-tags vs html | steps | 11.4 | 11.6 | +1.8% | 0.0% | +1.5% | -0.2% to +3.1% | 0 / 2 / 9 | 0.5000 | 0 | not asked |
| no-tags vs html | tool calls | 0.4 | 0.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| no-tags vs html | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) |
| no-tags vs html | fresh input tokens | 442,754 | 222,292 | -49.8% | -51.4% | -46.7% | -56.0% to -31.9% | 11 / 0 / 0 | 0.0010 | 0 | fewer fresh input tokens |
| no-tags vs html | cached input tokens | 14,492 | 12,404 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| no-tags vs html | output tokens | 4,295 | 4,054 | -5.6% | -6.2% | -4.1% | -12.3% to +6.4% | 7 / 4 / 0 | 0.5488 | 0 | not proven |
| no-tags vs html | thinking tokens | 1,804 | 1,667 | -7.6% | -1.7% | +0.7% | -15.4% to +28.7% | 7 / 4 / 0 | 0.5488 | 0 | not proven |
| markdown vs no-tags | cost in dollars | 0.9309 | 1.0003 | +7.5% | +7.2% | +7.3% | +4.3% to +11.1% | 0 / 11 / 0 | 0.0010 | 0 | more expensive |
| markdown vs no-tags | total time in ms | 40,033 | 41,566 | +3.8% | +1.9% | +1.2% | -7.0% to +7.3% | 3 / 7 / 1 | 0.3438 | 0 | not asked |
| markdown vs no-tags | time waiting for the model in ms | 35,288 | 36,540 | +3.5% | +2.4% | -0.4% | -13.9% to +7.8% | 3 / 6 / 2 | 0.5078 | 0 | not proven |
| markdown vs no-tags | time waiting for the first token in ms | 9,243 | 9,356 | +1.2% | +3.6% | +0.7% | -11.1% to +7.5% | 3 / 7 / 1 | 0.3438 | 0 | not asked |
| markdown vs no-tags | time of the model at work in ms | 26,083 | 27,220 | +4.4% | +3.1% | -2.0% | -21.0% to +8.1% | 3 / 6 / 2 | 0.5078 | 0 | not asked |
| markdown vs no-tags | rest of the time in ms | 4,680 | 4,933 | +5.4% | -0.4% | +3.6% | -4.0% to +28.3% | 4 / 5 / 2 | 1.0000 | 0 | not asked |
| markdown vs no-tags | requests | 11.6 | 11.8 | +1.7% | 0.0% | +1.4% | -0.2% to +2.8% | 0 / 2 / 9 | 0.5000 | 0 | not proven |
| markdown vs no-tags | reasoning calls | 9.9556 | 9.2833 | -6.8% | 0.0% | -10.9% | -28.8% to +2.9% | 5 / 3 / 3 | 0.7266 | 0 | not asked |
| markdown vs no-tags | tokens from the cache in percent | 26.4014 | 33.0295 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| markdown vs no-tags | tokens from the cache after the first request in percent | 98.0602 | 98.4087 | +0.4% | +0.4% | +0.4% | too few items | 0 / 0 / 1 | 1.0000 | 10 | not asked |
| markdown vs no-tags | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) |
| markdown vs no-tags | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 11 | no data |
| markdown vs no-tags | facts kept in the answer in percent | 1,100 | 1,100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 11 | 1.0000 | 0 | not asked |
| markdown vs no-tags | wrong statements in the answer | 0.1 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 11 jobs have any) |
| markdown vs no-tags | time to the first answer in ms | 26,942 | 27,579 | +2.4% | +5.0% | -0.3% | -12.2% to +9.4% | 5 / 6 / 0 | 1.0000 | 0 | not asked |
| markdown vs no-tags | time in tools in ms | 25.9 | 57.3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| markdown vs no-tags | steps | 11.6 | 11.8 | +1.7% | 0.0% | +1.4% | -0.2% to +2.8% | 0 / 2 / 9 | 0.5000 | 0 | not asked |
| markdown vs no-tags | tool calls | 0.6 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| markdown vs no-tags | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) |
| markdown vs no-tags | fresh input tokens | 222,292 | 239,011 | +7.5% | +6.9% | +7.4% | +4.4% to +11.6% | 0 / 11 / 0 | 0.0010 | 0 | more fresh input tokens |
| markdown vs no-tags | cached input tokens | 12,404 | 17,623 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) |
| markdown vs no-tags | output tokens | 4,054 | 4,258 | +5.0% | +4.5% | -1.1% | -18.8% to +8.3% | 3 / 6 / 2 | 0.5078 | 0 | not proven |
| markdown vs no-tags | thinking tokens | 1,667 | 1,825 | +9.4% | +7.6% | -2.2% | -26.2% to +16.9% | 4 / 6 / 1 | 0.7539 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: markdown vs html

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| html-to-markdown | cost in dollars | 11 | 11 | 1.8154 | 1.0003 | -44.9% | -42.0% | -50.6% to -27.8% | cheaper | not measured |
| html-to-markdown | total time in ms | 11 | 11 | 41,643 | 41,566 | -0.2% | -2.3% | -8.5% to +6.6% | not asked | not measured |
| html-to-markdown | time waiting for the model in ms | 11 | 11 | 36,924 | 36,540 | -1.0% | -4.3% | -11.2% to +5.6% | not proven | not measured |
| html-to-markdown | time waiting for the first token in ms | 11 | 11 | 9,649 | 9,356 | -3.0% | -4.9% | -14.2% to +7.3% | not asked | not measured |
| html-to-markdown | time of the model at work in ms | 11 | 11 | 27,307 | 27,220 | -0.3% | -4.2% | -13.3% to +5.9% | not asked | not measured |
| html-to-markdown | rest of the time in ms | 11 | 11 | 4,668 | 4,933 | +5.7% | +4.0% | -2.8% to +33.2% | not asked | not measured |
| html-to-markdown | requests | 11 | 11 | 11.4 | 11.8 | +3.5% | +3.0% | -0.5% to +6.0% | not proven | not measured |
| html-to-markdown | reasoning calls | 11 | 11 | 9.5444 | 9.2833 | -2.7% | -5.5% | -15.7% to +11.4% | not asked | not measured |
| html-to-markdown | tokens from the cache in percent | 11 | 11 | 19.8504 | 33.0295 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | tokens from the cache after the first request in percent | 1 | 1 | 98.1334 | 98.4087 | +0.3% | +0.3% | too few items | not asked | not measured |
| html-to-markdown | cache breaks | 11 | 11 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) | not measured |
| html-to-markdown | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| html-to-markdown | facts kept in the answer in percent | 11 | 11 | 1,100 | 1,100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| html-to-markdown | wrong statements in the answer | 11 | 11 | 0 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 11 jobs have any) | not measured |
| html-to-markdown | time to the first answer in ms | 11 | 11 | 27,306 | 27,579 | +1.0% | -0.7% | -7.2% to +11.6% | not asked | not measured |
| html-to-markdown | time in tools in ms | 11 | 11 | 18.8 | 57.3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | steps | 11 | 11 | 11.4 | 11.8 | +3.5% | +3.0% | -0.5% to +6.0% | not asked | not measured |
| html-to-markdown | tool calls | 11 | 11 | 0.4 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | commands that asked the internet | 11 | 11 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) | not measured |
| html-to-markdown | fresh input tokens | 11 | 11 | 442,754 | 239,011 | -46.0% | -43.0% | -51.5% to -28.1% | fewer fresh input tokens | not measured |
| html-to-markdown | cached input tokens | 11 | 11 | 14,492 | 17,623 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | output tokens | 11 | 11 | 4,295 | 4,258 | -0.9% | -5.2% | -14.7% to +5.4% | not proven | not measured |
| html-to-markdown | thinking tokens | 11 | 11 | 1,804 | 1,825 | +1.2% | -1.6% | -14.0% to +18.1% | not proven | not measured |

## By group: no-tags vs html

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| html-to-markdown | cost in dollars | 11 | 11 | 1.8154 | 0.9309 | -48.7% | -45.7% | -55.1% to -31.5% | cheaper | not measured |
| html-to-markdown | total time in ms | 11 | 11 | 41,643 | 40,033 | -3.9% | -3.5% | -8.8% to +8.1% | not asked | not measured |
| html-to-markdown | time waiting for the model in ms | 11 | 11 | 36,924 | 35,288 | -4.4% | -3.9% | -9.9% to +9.7% | not proven | not measured |
| html-to-markdown | time waiting for the first token in ms | 11 | 11 | 9,649 | 9,243 | -4.2% | -5.5% | -14.0% to +6.4% | not asked | not measured |
| html-to-markdown | time of the model at work in ms | 11 | 11 | 27,307 | 26,083 | -4.5% | -2.3% | -11.1% to +8.3% | not asked | not measured |
| html-to-markdown | rest of the time in ms | 11 | 11 | 4,668 | 4,680 | +0.3% | +0.3% | -2.1% to +2.9% | not asked | not measured |
| html-to-markdown | requests | 11 | 11 | 11.4 | 11.6 | +1.8% | +1.5% | -0.2% to +3.1% | not proven | not measured |
| html-to-markdown | reasoning calls | 11 | 11 | 9.5444 | 9.9556 | +4.3% | +6.2% | -6.9% to +25.1% | not asked | not measured |
| html-to-markdown | tokens from the cache in percent | 11 | 11 | 19.8504 | 26.4014 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | tokens from the cache after the first request in percent | 1 | 1 | 98.1334 | 98.0602 | -0.1% | -0.1% | too few items | not asked | not measured |
| html-to-markdown | cache breaks | 11 | 11 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) | not measured |
| html-to-markdown | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| html-to-markdown | facts kept in the answer in percent | 11 | 11 | 1,100 | 1,100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| html-to-markdown | wrong statements in the answer | 11 | 11 | 0 | 0.1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 11 jobs have any) | not measured |
| html-to-markdown | time to the first answer in ms | 11 | 11 | 27,306 | 26,942 | -1.3% | -0.4% | -9.1% to +16.6% | not asked | not measured |
| html-to-markdown | time in tools in ms | 11 | 11 | 18.8 | 25.9 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | steps | 11 | 11 | 11.4 | 11.6 | +1.8% | +1.5% | -0.2% to +3.1% | not asked | not measured |
| html-to-markdown | tool calls | 11 | 11 | 0.4 | 0.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | commands that asked the internet | 11 | 11 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) | not measured |
| html-to-markdown | fresh input tokens | 11 | 11 | 442,754 | 222,292 | -49.8% | -46.7% | -56.0% to -31.9% | fewer fresh input tokens | not measured |
| html-to-markdown | cached input tokens | 11 | 11 | 14,492 | 12,404 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | output tokens | 11 | 11 | 4,295 | 4,054 | -5.6% | -4.1% | -12.3% to +6.4% | not proven | not measured |
| html-to-markdown | thinking tokens | 11 | 11 | 1,804 | 1,667 | -7.6% | +0.7% | -15.4% to +28.7% | not proven | not measured |

## By group: markdown vs no-tags

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| html-to-markdown | cost in dollars | 11 | 11 | 0.9309 | 1.0003 | +7.5% | +7.3% | +4.3% to +11.1% | more expensive | not measured |
| html-to-markdown | total time in ms | 11 | 11 | 40,033 | 41,566 | +3.8% | +1.2% | -7.0% to +7.3% | not asked | not measured |
| html-to-markdown | time waiting for the model in ms | 11 | 11 | 35,288 | 36,540 | +3.5% | -0.4% | -13.9% to +7.8% | not proven | not measured |
| html-to-markdown | time waiting for the first token in ms | 11 | 11 | 9,243 | 9,356 | +1.2% | +0.7% | -11.1% to +7.5% | not asked | not measured |
| html-to-markdown | time of the model at work in ms | 11 | 11 | 26,083 | 27,220 | +4.4% | -2.0% | -21.0% to +8.1% | not asked | not measured |
| html-to-markdown | rest of the time in ms | 11 | 11 | 4,680 | 4,933 | +5.4% | +3.6% | -4.0% to +28.3% | not asked | not measured |
| html-to-markdown | requests | 11 | 11 | 11.6 | 11.8 | +1.7% | +1.4% | -0.2% to +2.8% | not proven | not measured |
| html-to-markdown | reasoning calls | 11 | 11 | 9.9556 | 9.2833 | -6.8% | -10.9% | -28.8% to +2.9% | not asked | not measured |
| html-to-markdown | tokens from the cache in percent | 11 | 11 | 26.4014 | 33.0295 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | tokens from the cache after the first request in percent | 1 | 1 | 98.0602 | 98.4087 | +0.4% | +0.4% | too few items | not asked | not measured |
| html-to-markdown | cache breaks | 11 | 11 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) | not measured |
| html-to-markdown | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| html-to-markdown | facts kept in the answer in percent | 11 | 11 | 1,100 | 1,100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| html-to-markdown | wrong statements in the answer | 11 | 11 | 0.1 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 11 jobs have any) | not measured |
| html-to-markdown | time to the first answer in ms | 11 | 11 | 26,942 | 27,579 | +2.4% | -0.3% | -12.2% to +9.4% | not asked | not measured |
| html-to-markdown | time in tools in ms | 11 | 11 | 25.9 | 57.3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | steps | 11 | 11 | 11.6 | 11.8 | +1.7% | +1.4% | -0.2% to +2.8% | not asked | not measured |
| html-to-markdown | tool calls | 11 | 11 | 0.6 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | commands that asked the internet | 11 | 11 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 11 jobs have any) | not measured |
| html-to-markdown | fresh input tokens | 11 | 11 | 222,292 | 239,011 | +7.5% | +7.4% | +4.4% to +11.6% | more fresh input tokens | not measured |
| html-to-markdown | cached input tokens | 11 | 11 | 12,404 | 17,623 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 11 jobs have any) | not measured |
| html-to-markdown | output tokens | 11 | 11 | 4,054 | 4,258 | +5.0% | -1.1% | -18.8% to +8.3% | not proven | not measured |
| html-to-markdown | thinking tokens | 11 | 11 | 1,667 | 1,825 | +9.4% | -2.2% | -26.2% to +16.9% | not proven | not measured |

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
| `docs-rxjava-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-three` | 9 of 9 | 9 of 9 | 9 of 9 |
| `docs-uv-2` | 10 of 10 | 10 of 10 | 10 of 10 |
| `docs-uvicorn-2` | 10 of 10 | 10 of 10 | 10 of 10 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
