# Working from a web page that our form made shorter: 27 pages that had not been used

**The idea.** Hand over the same web page as its HTML, in our short form and as Markdown, and ask the same question.

**Question.** On 27 pages of documentation that nothing before had used, is work from the short form of Setsuzoku cheaper than from the HTML and than from Markdown, and is the answer as often right?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 27 questions about one page each, in five wordings |
| **Runs** | 3 to 5 per job and side, 393 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | An answer is right when it names what the page holds and nothing false beside it. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-28 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twenty-seven pages of documentation from twenty-seven public projects with permissive licences, one job in each, with one agent, one model and one effort. The pages were taken by a rule that was fixed before any form was run on them. They are unchanged, so a model may know some answers by heart, and no run without the page has checked that. The questions were chosen by us: nine of the 27 ask for a link or for something in a form, where a shorter text can lose, and the other 18 for text or a table. An HTML page from a generator of documentation is not every web page. The program is ours, so we tested our own tool. The agent could reach the internet: in 15 of the 135 sessions with Markdown the agent used the network, in 3 of those with our form and in 1 of those with HTML. Markdown drops the fields of forms, and in the two jobs that ask for such a field of anime.js and of Faiss it fetched the live page in all 5 runs with Markdown. A round counts unless a command names the library of its job, so most of these sessions count. The test therefore does not show that Markdown answers as well from its text alone about links and forms, and it does not show that our form is of no use there. Setsuzoku 0.3.0 offers our web page form for a pasted page with form fields, and html-to-markdown for the others. The program becomes public with that release; until then it can be built from commit bddcdcc95f24b04154425aaceaef0a20a7d55137 of Setsuzoku, folder flavors/src/bin/page. 6 of 393 sessions found their whole text in the cache (html 2, page 2, markdown 2). They are counted at the price of storing it. Rounds left out on every side, because a side loaded the library of its job from the internet: 4. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| html (the reference) | right answer: 131 of 131 (100.0%, interval 97.2% to 100.0%); answer names the fact: 129 of 131 (98.5%, interval 94.6% to 99.6%); nothing false beside the answer: 131 of 131 (100.0%, interval 97.2% to 100.0%) | 4.5883 | the reference | 107,911 | the reference | 95,948 | the reference | 32,914 | the reference | 63,139 | the reference | 11,472 | the reference | 27.4 | the reference | 20.3167 | the reference | 0.7212 | the reference | 94.98 | the reference | 0 | the reference | no data | no data | 100 | the reference | no data | no data | 73,994 | the reference | 386 | the reference | 27.4 | the reference | 0.6 | the reference | 0.4 | the reference | 1,122,106 | the reference | 15,579 | the reference | 9,842 | the reference | 4,240 | the reference |
| page | right answer: 130 of 131 (99.2%, interval 95.8% to 99.9%); answer names the fact: 130 of 131 (99.2%, interval 95.8% to 99.9%); nothing false beside the answer: 131 of 131 (100.0%, interval 97.2% to 100.0%) | 2.6894 | -39.6% (-45.3% to -33.9%) | 102,366 | -5.9% (-9.6% to -1.2%) | 90,432 | -6.7% (-10.9% to -1.3%) | 30,289 | -8.8% (-12.4% to -3.2%) | 60,175 | -5.6% (-12.5% to +5.0%) | 11,490 | +0.2% (-1.8% to +2.2%) | 27.8 | +1.1% (-0.2% to +2.1%) | 19.9 | 0.0% (-13.9% to +18.4%) | 0.9052 | none in most jobs | 96.62 | +1.8% | 0 | none in most jobs | no data | no data | 100 | 0.0% (0.0% to 0.0%) | no data | no data | 68,484 | -7.0% (-12.1% to -0.8%) | 412.6 | none in most jobs | 27.8 | +1.1% (-0.2% to +2.1%) | 0.8 | none in most jobs | 0.8 | none in most jobs | 648,493 | -40.3% (-46.0% to -34.5%) | 20,004 | none in most jobs | 9,354 | -5.9% (-12.4% to +3.4%) | 3,810 | -3.2% (-18.5% to +31.1%) |
| markdown | right answer: 131 of 131 (100.0%, interval 97.2% to 100.0%); answer names the fact: 130 of 131 (99.2%, interval 95.8% to 99.9%); nothing false beside the answer: 131 of 131 (100.0%, interval 97.2% to 100.0%) | 2.6581 | -40.4% (-46.1% to -34.4%) | 120,184 | +6.8% (-2.9% to +36.1%) | 105,661 | +6.3% (-3.7% to +32.6%) | 34,993 | -0.6% (-9.8% to +20.5%) | 70,666 | +11.5% (-1.7% to +42.5%) | 11,483 | -0.1% (-2.7% to +3.6%) | 31.3333 | +9.7% (+2.4% to +40.3%) | 24.1833 | +15.4% (-2.8% to +54.5%) | 6.05 | none in most jobs | 94.9 | -0.1% | 0 | none in most jobs | no data | no data | 100 | 0.0% (0.0% to 0.0%) | no data | no data | 75,119 | +0.4% (-8.1% to +15.7%) | 3,042 | none in most jobs | 31.3333 | +9.7% (+2.4% to +40.3%) | 4.3333 | none in most jobs | 4.6 | none in most jobs | 633,164 | -41.8% (-47.3% to -35.9%) | 116,879 | none in most jobs | 11,385 | +13.8% (-0.3% to +46.2%) | 4,974 | +20.6% (-3.0% to +74.7%) |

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

### page vs html

**Main question**, named before the recording.

**Thesis.** Work from our short form costs less than work from the HTML of the page.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 130 of 131 (99.2%, interval 95.8% to 99.9%), against 131 of 131 (100.0%, interval 97.2% to 100.0%); difference -0.8 points, 95% interval -4.2 to +2.1: held on these jobs; the largest loss in one project: gptresearcher-page, 5 of 5 right with html and 4 of 5 with page
- answer names the fact: 130 of 131 (99.2%, interval 95.8% to 99.9%), against 129 of 131 (98.5%, interval 94.6% to 99.6%); difference +0.8 points, 95% interval -2.1 to +4.2: not asked
- nothing false beside the answer: 131 of 131 (100.0%, interval 97.2% to 100.0%), against 131 of 131 (100.0%, interval 97.2% to 100.0%); difference 0.0 points, 95% interval -2.8 to +2.8: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -39.6%; 95% interval: -45.3% to -33.9%
- better in 27 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 27 items at least this unevenly with probability < 0.0001
- fresh input tokens: -40.3% (-46.0% to -34.5%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -6.7% (-10.9% to -1.3%), not proven
- requests: +1.1% (-0.2% to +2.1%), not proven
- output tokens: -5.9% (-12.4% to +3.4%), not proven
- thinking tokens: -3.2% (-18.5% to +31.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 27 of 27 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -33.9%).

**What this test could have seen on cost in dollars:** a real change of -20.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### page vs markdown

**Second question.**

**Thesis.** Work from our short form costs less than work from Markdown.

**Verdict: saving not proven.**

**Quality first**

- right answer: 130 of 131 (99.2%, interval 95.8% to 99.9%), against 131 of 131 (100.0%, interval 97.2% to 100.0%); difference -0.8 points, 95% interval -4.2 to +2.1: held on these jobs; the largest loss in one project: gptresearcher-page, 5 of 5 right with markdown and 4 of 5 with page
- answer names the fact: 130 of 131 (99.2%, interval 95.8% to 99.9%), against 130 of 131 (99.2%, interval 95.8% to 99.9%); difference 0.0 points, 95% interval -3.5 to +3.5: not asked
- nothing false beside the answer: 131 of 131 (100.0%, interval 97.2% to 100.0%), against 131 of 131 (100.0%, interval 97.2% to 100.0%); difference 0.0 points, 95% interval -2.8 to +2.8: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically +1.4%; 95% interval: -0.7% to +4.3%

**Evidence against it, or that weakens it**

- better in 5 items, worse in 13, equal in 9 (a change of less than 1% counts as equal); a fair coin would split 18 items at least this unevenly with probability 0.0963
- 9 of 27 items changed by less than that; the median change is +0.6%
- time waiting for the model in ms: -12.3% (-25.9% to -3.2%), not proven
- requests: -7.8% (-36.0% to -1.6%), not proven
- fresh input tokens: +2.5% (+1.0% to +5.9%), more fresh input tokens
- output tokens: -17.3% (-34.0% to -5.7%), not proven
- thinking tokens: -19.7% (-35.7% to -4.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 27 of 27 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2741 in 10,000 random draws, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0963

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -6.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### markdown vs html

**Second question.**

**Thesis.** Work from Markdown costs less than work from the HTML of the page.

**Verdict: cheaper in most examples, and quality held on these jobs.**

**Quality first**

- right answer: 131 of 131 (100.0%, interval 97.2% to 100.0%), against 131 of 131 (100.0%, interval 97.2% to 100.0%); difference 0.0 points, 95% interval -2.8 to +2.8: held on these jobs; no project has fewer right answers than before
- answer names the fact: 130 of 131 (99.2%, interval 95.8% to 99.9%), against 129 of 131 (98.5%, interval 94.6% to 99.6%); difference +0.8 points, 95% interval -2.8 to +4.7: not asked
- nothing false beside the answer: 131 of 131 (100.0%, interval 97.2% to 100.0%), against 131 of 131 (100.0%, interval 97.2% to 100.0%); difference 0.0 points, 95% interval -2.8 to +2.8: not asked

**Evidence for the thesis**

- quality, right answer: held on these jobs
- cost in dollars: typically -40.4%; 95% interval: -46.1% to -34.4%
- better in 27 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 27 items at least this unevenly with probability < 0.0001
- fresh input tokens: -41.8% (-47.3% to -35.9%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- time waiting for the model in ms: +6.3% (-3.7% to +32.6%), not proven
- requests: +9.7% (+2.4% to +40.3%), not proven
- output tokens: +13.8% (-0.3% to +46.2%), not proven
- thinking tokens: +20.6% (-3.0% to +74.7%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 27 of 27 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- ask all 2 second questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -34.4%).

**What this test could have seen on cost in dollars:** a real change of -22.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| page vs html | right answer | 131 of 131 (100.0%, interval 97.2% to 100.0%) | 130 of 131 (99.2%, interval 95.8% to 99.9%) | -0.8 points, 95% interval -4.2 to +2.1 | 0 / 1 / 26 | 1.0000 | **held on these jobs** |
| page vs html | answer names the fact | 129 of 131 (98.5%, interval 94.6% to 99.6%) | 130 of 131 (99.2%, interval 95.8% to 99.9%) | +0.8 points, 95% interval -2.1 to +4.2 | 1 / 0 / 26 | 1.0000 | **not asked** |
| page vs html | nothing false beside the answer | 131 of 131 (100.0%, interval 97.2% to 100.0%) | 131 of 131 (100.0%, interval 97.2% to 100.0%) | 0.0 points, 95% interval -2.8 to +2.8 | 0 / 0 / 27 | 1.0000 | **not asked** |
| page vs markdown | right answer | 131 of 131 (100.0%, interval 97.2% to 100.0%) | 130 of 131 (99.2%, interval 95.8% to 99.9%) | -0.8 points, 95% interval -4.2 to +2.1 | 0 / 1 / 26 | 1.0000 | **held on these jobs** |
| page vs markdown | answer names the fact | 130 of 131 (99.2%, interval 95.8% to 99.9%) | 130 of 131 (99.2%, interval 95.8% to 99.9%) | 0.0 points, 95% interval -3.5 to +3.5 | 0 / 0 / 27 | 1.0000 | **not asked** |
| page vs markdown | nothing false beside the answer | 131 of 131 (100.0%, interval 97.2% to 100.0%) | 131 of 131 (100.0%, interval 97.2% to 100.0%) | 0.0 points, 95% interval -2.8 to +2.8 | 0 / 0 / 27 | 1.0000 | **not asked** |
| markdown vs html | right answer | 131 of 131 (100.0%, interval 97.2% to 100.0%) | 131 of 131 (100.0%, interval 97.2% to 100.0%) | 0.0 points, 95% interval -2.8 to +2.8 | 0 / 0 / 27 | 1.0000 | **held on these jobs** |
| markdown vs html | answer names the fact | 129 of 131 (98.5%, interval 94.6% to 99.6%) | 130 of 131 (99.2%, interval 95.8% to 99.9%) | +0.8 points, 95% interval -2.8 to +4.7 | 1 / 0 / 26 | 1.0000 | **not asked** |
| markdown vs html | nothing false beside the answer | 131 of 131 (100.0%, interval 97.2% to 100.0%) | 131 of 131 (100.0%, interval 97.2% to 100.0%) | 0.0 points, 95% interval -2.8 to +2.8 | 0 / 0 / 27 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| page vs html | cost in dollars | 4.5883 | 2.6894 | -41.4% | -39.6% | -39.6% | -45.3% to -33.9% | 27 / 0 / 0 | < 0.0001 | 0 | cheaper |
| page vs html | total time in ms | 107,911 | 102,366 | -5.1% | -6.0% | -5.9% | -9.6% to -1.2% | 20 / 7 / 0 | 0.0192 | 0 | not asked |
| page vs html | time waiting for the model in ms | 95,948 | 90,432 | -5.7% | -6.5% | -6.7% | -10.9% to -1.3% | 20 / 7 / 0 | 0.0192 | 0 | not proven |
| page vs html | time waiting for the first token in ms | 32,914 | 30,289 | -8.0% | -8.6% | -8.8% | -12.4% to -3.2% | 22 / 2 / 3 | < 0.0001 | 0 | not asked |
| page vs html | time of the model at work in ms | 63,139 | 60,175 | -4.7% | -6.4% | -5.6% | -12.5% to +5.0% | 18 / 8 / 1 | 0.0755 | 0 | not asked |
| page vs html | rest of the time in ms | 11,472 | 11,490 | +0.2% | +0.5% | +0.2% | -1.8% to +2.2% | 8 / 10 / 9 | 0.8145 | 0 | not asked |
| page vs html | requests | 27.4 | 27.8 | +1.5% | 0.0% | +1.1% | -0.2% to +2.1% | 0 / 1 / 26 | 1.0000 | 0 | not proven |
| page vs html | reasoning calls | 20.3167 | 19.9 | -2.1% | 0.0% | 0.0% | -13.9% to +18.4% | 11 / 9 / 7 | 0.8238 | 0 | not asked |
| page vs html | tokens from the cache in percent | 0.7212 | 0.9052 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 27 jobs have any) |
| page vs html | tokens from the cache after the first request in percent | 94.98 | 96.62 | +1.7% | +1.8% | +1.8% | too few items | 1 / 0 / 1 | 1.0000 | 25 | not asked |
| page vs html | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 27 jobs have any) |
| page vs html | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| page vs html | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 27 | 1.0000 | 0 | not asked |
| page vs html | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| page vs html | time to the first answer in ms | 73,994 | 68,484 | -7.4% | -6.5% | -7.0% | -12.1% to -0.8% | 17 / 7 / 3 | 0.0639 | 0 | not asked |
| page vs html | time in tools in ms | 386 | 412.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 27 jobs have any) |
| page vs html | steps | 27.4 | 27.8 | +1.5% | 0.0% | +1.1% | -0.2% to +2.1% | 0 / 1 / 26 | 1.0000 | 0 | not asked |
| page vs html | tool calls | 0.6 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 27 jobs have any) |
| page vs html | commands that asked the internet | 0.4 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 27 jobs have any) |
| page vs html | fresh input tokens | 1,122,106 | 648,493 | -42.2% | -39.8% | -40.3% | -46.0% to -34.5% | 27 / 0 / 0 | < 0.0001 | 0 | fewer fresh input tokens |
| page vs html | cached input tokens | 15,579 | 20,004 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 27 jobs have any) |
| page vs html | output tokens | 9,842 | 9,354 | -5.0% | -10.8% | -5.9% | -12.4% to +3.4% | 17 / 9 / 1 | 0.1686 | 0 | not proven |
| page vs html | thinking tokens | 4,240 | 3,810 | -10.1% | -11.1% | -3.2% | -18.5% to +31.1% | 16 / 10 / 1 | 0.3269 | 0 | not proven |
| page vs markdown | cost in dollars | 2.6581 | 2.6894 | +1.2% | +0.6% | +1.4% | -0.7% to +4.3% | 5 / 13 / 9 | 0.0963 | 0 | not proven |
| page vs markdown | total time in ms | 120,184 | 102,366 | -14.8% | -6.1% | -12.0% | -26.9% to -3.2% | 16 / 9 / 2 | 0.2295 | 0 | not asked |
| page vs markdown | time waiting for the model in ms | 105,661 | 90,432 | -14.4% | -5.2% | -12.3% | -25.9% to -3.2% | 16 / 9 / 2 | 0.2295 | 0 | not proven |
| page vs markdown | time waiting for the first token in ms | 34,993 | 30,289 | -13.4% | +0.2% | -8.2% | -24.0% to +0.2% | 12 / 12 / 3 | 1.0000 | 0 | not asked |
| page vs markdown | time of the model at work in ms | 70,666 | 60,175 | -14.8% | -7.1% | -15.2% | -31.2% to -4.3% | 17 / 9 / 1 | 0.1686 | 0 | not asked |
| page vs markdown | rest of the time in ms | 11,483 | 11,490 | +0.1% | +2.3% | +0.2% | -3.1% to +2.4% | 8 / 17 / 2 | 0.1078 | 0 | not asked |
| page vs markdown | requests | 31.3333 | 27.8 | -11.3% | 0.0% | -7.8% | -36.0% to -1.6% | 5 / 0 / 22 | 0.0625 | 0 | not proven |
| page vs markdown | reasoning calls | 24.1833 | 19.9 | -17.7% | -20.0% | -14.4% | -30.8% to +4.1% | 15 / 9 / 3 | 0.3075 | 0 | not asked |
| page vs markdown | tokens from the cache in percent | 6.05 | 0.9052 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) |
| page vs markdown | tokens from the cache after the first request in percent | 94.9 | 96.62 | +1.8% | +1.9% | +1.9% | too few items | 1 / 0 / 1 | 1.0000 | 25 | not asked |
| page vs markdown | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 27 jobs have any) |
| page vs markdown | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| page vs markdown | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 27 | 1.0000 | 0 | not asked |
| page vs markdown | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| page vs markdown | time to the first answer in ms | 75,119 | 68,484 | -8.8% | -0.8% | -7.4% | -16.2% to +1.2% | 13 / 11 / 3 | 0.8388 | 0 | not asked |
| page vs markdown | time in tools in ms | 3,042 | 412.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) |
| page vs markdown | steps | 31.3333 | 27.8 | -11.3% | 0.0% | -7.8% | -36.0% to -1.6% | 5 / 0 / 22 | 0.0625 | 0 | not asked |
| page vs markdown | tool calls | 4.3333 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) |
| page vs markdown | commands that asked the internet | 4.6 | 0.8 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 27 jobs have any) |
| page vs markdown | fresh input tokens | 633,164 | 648,493 | +2.4% | +1.2% | +2.5% | +1.0% to +5.9% | 3 / 15 / 9 | 0.0075 | 0 | more fresh input tokens |
| page vs markdown | cached input tokens | 116,879 | 20,004 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) |
| page vs markdown | output tokens | 11,385 | 9,354 | -17.8% | -6.3% | -17.3% | -34.0% to -5.7% | 19 / 6 / 2 | 0.0146 | 0 | not proven |
| page vs markdown | thinking tokens | 4,974 | 3,810 | -23.4% | -16.4% | -19.7% | -35.7% to -4.1% | 17 / 9 / 1 | 0.1686 | 0 | not proven |
| markdown vs html | cost in dollars | 4.5883 | 2.6581 | -42.1% | -40.5% | -40.4% | -46.1% to -34.4% | 27 / 0 / 0 | < 0.0001 | 0 | cheaper |
| markdown vs html | total time in ms | 107,911 | 120,184 | +11.4% | -3.7% | +6.8% | -2.9% to +36.1% | 14 / 12 / 1 | 0.8450 | 0 | not asked |
| markdown vs html | time waiting for the model in ms | 95,948 | 105,661 | +10.1% | -5.2% | +6.3% | -3.7% to +32.6% | 14 / 13 / 0 | 1.0000 | 0 | not proven |
| markdown vs html | time waiting for the first token in ms | 32,914 | 34,993 | +6.3% | -7.0% | -0.6% | -9.8% to +20.5% | 18 / 8 / 1 | 0.0755 | 0 | not asked |
| markdown vs html | time of the model at work in ms | 63,139 | 70,666 | +11.9% | -1.1% | +11.5% | -1.7% to +42.5% | 14 / 11 / 2 | 0.6900 | 0 | not asked |
| markdown vs html | rest of the time in ms | 11,472 | 11,483 | +0.1% | -0.6% | -0.1% | -2.7% to +3.6% | 13 / 11 / 3 | 0.8388 | 0 | not asked |
| markdown vs html | requests | 27.4 | 31.3333 | +14.4% | 0.0% | +9.7% | +2.4% to +40.3% | 0 / 5 / 22 | 0.0625 | 0 | not proven |
| markdown vs html | reasoning calls | 20.3167 | 24.1833 | +19.0% | 0.0% | +15.4% | -2.8% to +54.5% | 8 / 8 / 11 | 1.0000 | 0 | not asked |
| markdown vs html | tokens from the cache in percent | 0.7212 | 6.05 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) |
| markdown vs html | tokens from the cache after the first request in percent | 94.98 | 94.9 | -0.1% | -0.1% | -0.1% | too few items | 0 / 0 / 2 | 1.0000 | 25 | not asked |
| markdown vs html | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 27 jobs have any) |
| markdown vs html | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| markdown vs html | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 27 | 1.0000 | 0 | not asked |
| markdown vs html | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 27 | no data |
| markdown vs html | time to the first answer in ms | 73,994 | 75,119 | +1.5% | -6.0% | +0.4% | -8.1% to +15.7% | 17 / 9 / 1 | 0.1686 | 0 | not asked |
| markdown vs html | time in tools in ms | 386 | 3,042 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) |
| markdown vs html | steps | 27.4 | 31.3333 | +14.4% | 0.0% | +9.7% | +2.4% to +40.3% | 0 / 5 / 22 | 0.0625 | 0 | not asked |
| markdown vs html | tool calls | 0.6 | 4.3333 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) |
| markdown vs html | commands that asked the internet | 0.4 | 4.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 27 jobs have any) |
| markdown vs html | fresh input tokens | 1,122,106 | 633,164 | -43.6% | -41.9% | -41.8% | -47.3% to -35.9% | 27 / 0 / 0 | < 0.0001 | 0 | fewer fresh input tokens |
| markdown vs html | cached input tokens | 15,579 | 116,879 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) |
| markdown vs html | output tokens | 9,842 | 11,385 | +15.7% | -1.4% | +13.8% | -0.3% to +46.2% | 14 / 11 / 2 | 0.6900 | 0 | not proven |
| markdown vs html | thinking tokens | 4,240 | 4,974 | +17.3% | -1.9% | +20.6% | -3.0% to +74.7% | 14 / 12 / 1 | 0.8450 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: page vs html

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| web-page | cost in dollars | 27 | 27 | 4.5883 | 2.6894 | -41.4% | -39.6% | -45.3% to -33.9% | cheaper | not measured |
| web-page | total time in ms | 27 | 27 | 107,911 | 102,366 | -5.1% | -5.9% | -9.6% to -1.2% | not asked | not measured |
| web-page | time waiting for the model in ms | 27 | 27 | 95,948 | 90,432 | -5.7% | -6.7% | -10.9% to -1.3% | faster | not measured |
| web-page | time waiting for the first token in ms | 27 | 27 | 32,914 | 30,289 | -8.0% | -8.8% | -12.4% to -3.2% | not asked | not measured |
| web-page | time of the model at work in ms | 27 | 27 | 63,139 | 60,175 | -4.7% | -5.6% | -12.5% to +5.0% | not asked | not measured |
| web-page | rest of the time in ms | 27 | 27 | 11,472 | 11,490 | +0.2% | +0.2% | -1.8% to +2.2% | not asked | not measured |
| web-page | requests | 27 | 27 | 27.4 | 27.8 | +1.5% | +1.1% | -0.2% to +2.1% | not proven | not measured |
| web-page | reasoning calls | 27 | 27 | 20.3167 | 19.9 | -2.1% | 0.0% | -13.9% to +18.4% | not asked | not measured |
| web-page | tokens from the cache in percent | 27 | 27 | 0.7212 | 0.9052 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 27 jobs have any) | not measured |
| web-page | tokens from the cache after the first request in percent | 2 | 2 | 94.98 | 96.62 | +1.7% | +1.8% | too few items | not asked | not measured |
| web-page | cache breaks | 27 | 27 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 27 jobs have any) | not measured |
| web-page | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| web-page | facts kept in the answer in percent | 27 | 27 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| web-page | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| web-page | time to the first answer in ms | 27 | 27 | 73,994 | 68,484 | -7.4% | -7.0% | -12.1% to -0.8% | not asked | not measured |
| web-page | time in tools in ms | 27 | 27 | 386 | 412.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 27 jobs have any) | not measured |
| web-page | steps | 27 | 27 | 27.4 | 27.8 | +1.5% | +1.1% | -0.2% to +2.1% | not asked | not measured |
| web-page | tool calls | 27 | 27 | 0.6 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 27 jobs have any) | not measured |
| web-page | commands that asked the internet | 27 | 27 | 0.4 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 27 jobs have any) | not measured |
| web-page | fresh input tokens | 27 | 27 | 1,122,106 | 648,493 | -42.2% | -40.3% | -46.0% to -34.5% | fewer fresh input tokens | not measured |
| web-page | cached input tokens | 27 | 27 | 15,579 | 20,004 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 27 jobs have any) | not measured |
| web-page | output tokens | 27 | 27 | 9,842 | 9,354 | -5.0% | -5.9% | -12.4% to +3.4% | not proven | not measured |
| web-page | thinking tokens | 27 | 27 | 4,240 | 3,810 | -10.1% | -3.2% | -18.5% to +31.1% | not proven | not measured |

## By group: page vs markdown

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| web-page | cost in dollars | 27 | 27 | 2.6581 | 2.6894 | +1.2% | +1.4% | -0.7% to +4.3% | not proven | not measured |
| web-page | total time in ms | 27 | 27 | 120,184 | 102,366 | -14.8% | -12.0% | -26.9% to -3.2% | not asked | not measured |
| web-page | time waiting for the model in ms | 27 | 27 | 105,661 | 90,432 | -14.4% | -12.3% | -25.9% to -3.2% | not proven | not measured |
| web-page | time waiting for the first token in ms | 27 | 27 | 34,993 | 30,289 | -13.4% | -8.2% | -24.0% to +0.2% | not asked | not measured |
| web-page | time of the model at work in ms | 27 | 27 | 70,666 | 60,175 | -14.8% | -15.2% | -31.2% to -4.3% | not asked | not measured |
| web-page | rest of the time in ms | 27 | 27 | 11,483 | 11,490 | +0.1% | +0.2% | -3.1% to +2.4% | not asked | not measured |
| web-page | requests | 27 | 27 | 31.3333 | 27.8 | -11.3% | -7.8% | -36.0% to -1.6% | not proven | not measured |
| web-page | reasoning calls | 27 | 27 | 24.1833 | 19.9 | -17.7% | -14.4% | -30.8% to +4.1% | not asked | not measured |
| web-page | tokens from the cache in percent | 27 | 27 | 6.05 | 0.9052 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) | not measured |
| web-page | tokens from the cache after the first request in percent | 2 | 2 | 94.9 | 96.62 | +1.8% | +1.9% | too few items | not asked | not measured |
| web-page | cache breaks | 27 | 27 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 27 jobs have any) | not measured |
| web-page | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| web-page | facts kept in the answer in percent | 27 | 27 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| web-page | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| web-page | time to the first answer in ms | 27 | 27 | 75,119 | 68,484 | -8.8% | -7.4% | -16.2% to +1.2% | not asked | not measured |
| web-page | time in tools in ms | 27 | 27 | 3,042 | 412.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) | not measured |
| web-page | steps | 27 | 27 | 31.3333 | 27.8 | -11.3% | -7.8% | -36.0% to -1.6% | not asked | not measured |
| web-page | tool calls | 27 | 27 | 4.3333 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) | not measured |
| web-page | commands that asked the internet | 27 | 27 | 4.6 | 0.8 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 27 jobs have any) | not measured |
| web-page | fresh input tokens | 27 | 27 | 633,164 | 648,493 | +2.4% | +2.5% | +1.0% to +5.9% | more fresh input tokens | not measured |
| web-page | cached input tokens | 27 | 27 | 116,879 | 20,004 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) | not measured |
| web-page | output tokens | 27 | 27 | 11,385 | 9,354 | -17.8% | -17.3% | -34.0% to -5.7% | fewer output tokens | not measured |
| web-page | thinking tokens | 27 | 27 | 4,974 | 3,810 | -23.4% | -19.7% | -35.7% to -4.1% | not proven | not measured |

## By group: markdown vs html

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| web-page | cost in dollars | 27 | 27 | 4.5883 | 2.6581 | -42.1% | -40.4% | -46.1% to -34.4% | cheaper | not measured |
| web-page | total time in ms | 27 | 27 | 107,911 | 120,184 | +11.4% | +6.8% | -2.9% to +36.1% | not asked | not measured |
| web-page | time waiting for the model in ms | 27 | 27 | 95,948 | 105,661 | +10.1% | +6.3% | -3.7% to +32.6% | not proven | not measured |
| web-page | time waiting for the first token in ms | 27 | 27 | 32,914 | 34,993 | +6.3% | -0.6% | -9.8% to +20.5% | not asked | not measured |
| web-page | time of the model at work in ms | 27 | 27 | 63,139 | 70,666 | +11.9% | +11.5% | -1.7% to +42.5% | not asked | not measured |
| web-page | rest of the time in ms | 27 | 27 | 11,472 | 11,483 | +0.1% | -0.1% | -2.7% to +3.6% | not asked | not measured |
| web-page | requests | 27 | 27 | 27.4 | 31.3333 | +14.4% | +9.7% | +2.4% to +40.3% | not proven | not measured |
| web-page | reasoning calls | 27 | 27 | 20.3167 | 24.1833 | +19.0% | +15.4% | -2.8% to +54.5% | not asked | not measured |
| web-page | tokens from the cache in percent | 27 | 27 | 0.7212 | 6.05 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) | not measured |
| web-page | tokens from the cache after the first request in percent | 2 | 2 | 94.98 | 94.9 | -0.1% | -0.1% | too few items | not asked | not measured |
| web-page | cache breaks | 27 | 27 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 27 jobs have any) | not measured |
| web-page | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| web-page | facts kept in the answer in percent | 27 | 27 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| web-page | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| web-page | time to the first answer in ms | 27 | 27 | 73,994 | 75,119 | +1.5% | +0.4% | -8.1% to +15.7% | not asked | not measured |
| web-page | time in tools in ms | 27 | 27 | 386 | 3,042 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) | not measured |
| web-page | steps | 27 | 27 | 27.4 | 31.3333 | +14.4% | +9.7% | +2.4% to +40.3% | not asked | not measured |
| web-page | tool calls | 27 | 27 | 0.6 | 4.3333 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) | not measured |
| web-page | commands that asked the internet | 27 | 27 | 0.4 | 4.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 27 jobs have any) | not measured |
| web-page | fresh input tokens | 27 | 27 | 1,122,106 | 633,164 | -43.6% | -41.8% | -47.3% to -35.9% | fewer fresh input tokens | not measured |
| web-page | cached input tokens | 27 | 27 | 15,579 | 116,879 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 27 jobs have any) | not measured |
| web-page | output tokens | 27 | 27 | 9,842 | 11,385 | +15.7% | +13.8% | -0.3% to +46.2% | not proven | not measured |
| web-page | thinking tokens | 27 | 27 | 4,240 | 4,974 | +17.3% | +20.6% | -3.0% to +74.7% | not proven | not measured |

## Every item: cost in dollars

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 0.154856 | 0.0828216 | 0.0924234 |
| `page-authelia` | 0.165009 | 0.0996448 | 0.102823 |
| `page-backstage` | 0.124572 | 0.0920983 | 0.0968034 |
| `page-csdiy` | 0.216903 | 0.122987 | 0.116363 |
| `page-cyberchef` | 0.253178 | 0.0957447 | 0.0986009 |
| `page-diagrams` | 0.113365 | 0.0854788 | 0.0850428 |
| `page-dotenv` | 0.203376 | 0.10287 | 0.101126 |
| `page-etcher` | 0.197209 | 0.111945 | 0.111817 |
| `page-faiss` | 0.186024 | 0.142092 | 0.158522 |
| `page-fuels` | 0.110769 | 0.0883528 | 0.0886408 |
| `page-gptresearcher` | 0.140258 | 0.0873924 | 0.0870184 |
| `page-grpc` | 0.105871 | 0.0829068 | 0.0832468 |
| `page-hasura` | 0.144294 | 0.107804 | 0.0849524 |
| `page-headroom` | 0.186288 | 0.0960576 | 0.0919676 |
| `page-headscale` | 0.158506 | 0.0922395 | 0.089099 |
| `page-linera` | 0.202538 | 0.1537 | 0.154634 |
| `page-monaco` | 0.233328 | 0.104936 | 0.104272 |
| `page-okhttp` | 0.113158 | 0.0891864 | 0.0852324 |
| `page-openapi` | 0.133314 | 0.0952936 | 0.0909056 |
| `page-openblas` | 0.127976 | 0.0825944 | 0.0808044 |
| `page-paddleocr` | 0.223571 | 0.0908568 | 0.0866648 |
| `page-polly` | 0.109472 | 0.0932584 | 0.0928624 |
| `page-qwenpaw` | 0.229788 | 0.0818596 | 0.0821396 |
| `page-supervision` | 0.233585 | 0.0996745 | 0.0928565 |
| `page-timm` | 0.149154 | 0.088912 | 0.08758 |
| `page-wego` | 0.180022 | 0.111174 | 0.10709 |
| `page-zeroclaw` | 0.191908 | 0.107518 | 0.104582 |

## Every item: total time in ms

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 2,671 | 2,819 | 8,757 |
| `page-authelia` | 2,397 | 2,197 | 4,649 |
| `page-backstage` | 7,525 | 8,018 | 8,618 |
| `page-csdiy` | 4,501 | 4,873 | 4,544 |
| `page-cyberchef` | 3,367 | 2,904 | 4,510 |
| `page-diagrams` | 3,341 | 2,937 | 2,832 |
| `page-dotenv` | 5,409 | 5,084 | 5,113 |
| `page-etcher` | 3,439 | 3,076 | 2,993 |
| `page-faiss` | 4,284 | 4,633 | 10,550 |
| `page-fuels` | 5,738 | 5,639 | 5,796 |
| `page-gptresearcher` | 2,394 | 2,185 | 2,891 |
| `page-grpc` | 3,413 | 2,743 | 3,215 |
| `page-hasura` | 3,935 | 4,063 | 3,641 |
| `page-headroom` | 5,286 | 4,424 | 4,428 |
| `page-headscale` | 5,543 | 5,283 | 5,706 |
| `page-linera` | 4,417 | 3,812 | 4,633 |
| `page-monaco` | 3,345 | 3,234 | 3,539 |
| `page-okhttp` | 4,028 | 3,479 | 3,646 |
| `page-openapi` | 3,434 | 3,345 | 2,942 |
| `page-openblas` | 3,163 | 3,078 | 3,278 |
| `page-paddleocr` | 3,786 | 3,584 | 3,385 |
| `page-polly` | 4,234 | 3,689 | 4,076 |
| `page-qwenpaw` | 3,939 | 3,186 | 3,567 |
| `page-supervision` | 2,563 | 3,130 | 2,779 |
| `page-timm` | 3,981 | 3,260 | 3,554 |
| `page-wego` | 3,331 | 2,734 | 2,589 |
| `page-zeroclaw` | 4,446 | 4,958 | 3,948 |

## Every item: time waiting for the model in ms

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 2,247 | 2,390 | 6,449 |
| `page-authelia` | 1,982 | 1,784 | 4,243 |
| `page-backstage` | 6,703 | 7,184 | 7,575 |
| `page-csdiy` | 4,047 | 4,454 | 4,139 |
| `page-cyberchef` | 2,972 | 2,463 | 4,072 |
| `page-diagrams` | 2,922 | 2,513 | 2,431 |
| `page-dotenv` | 4,987 | 4,661 | 4,684 |
| `page-etcher` | 2,976 | 2,656 | 2,570 |
| `page-faiss` | 3,830 | 4,215 | 9,657 |
| `page-fuels` | 5,302 | 5,228 | 5,387 |
| `page-gptresearcher` | 1,956 | 1,790 | 2,470 |
| `page-grpc` | 2,997 | 2,327 | 2,800 |
| `page-hasura` | 3,531 | 3,643 | 3,233 |
| `page-headroom` | 4,835 | 3,987 | 4,024 |
| `page-headscale` | 5,109 | 4,830 | 5,232 |
| `page-linera` | 3,982 | 3,356 | 4,185 |
| `page-monaco` | 2,902 | 2,817 | 3,132 |
| `page-okhttp` | 3,621 | 3,035 | 3,224 |
| `page-openapi` | 2,995 | 2,908 | 2,533 |
| `page-openblas` | 2,751 | 2,658 | 2,789 |
| `page-paddleocr` | 3,356 | 3,151 | 2,870 |
| `page-polly` | 3,821 | 3,279 | 3,624 |
| `page-qwenpaw` | 3,520 | 2,750 | 3,139 |
| `page-supervision` | 2,129 | 2,690 | 2,376 |
| `page-timm` | 3,562 | 2,827 | 3,136 |
| `page-wego` | 2,901 | 2,303 | 2,173 |
| `page-zeroclaw` | 4,014 | 4,532 | 3,514 |

## Every item: time waiting for the first token in ms

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 1,257 | 1,149 | 2,973 |
| `page-authelia` | 1,160 | 1,126 | 1,128 |
| `page-backstage` | 1,329 | 1,882 | 1,868 |
| `page-csdiy` | 1,224 | 1,063 | 1,116 |
| `page-cyberchef` | 1,196 | 1,179 | 1,692 |
| `page-diagrams` | 1,223 | 1,075 | 1,013 |
| `page-dotenv` | 1,144 | 930 | 877.4 |
| `page-etcher` | 1,334 | 1,199 | 1,164 |
| `page-faiss` | 1,315 | 1,260 | 3,430 |
| `page-fuels` | 1,175 | 1,112 | 1,081 |
| `page-gptresearcher` | 1,080 | 816.4 | 1,004 |
| `page-grpc` | 1,147 | 1,066 | 986.4 |
| `page-hasura` | 1,241 | 1,145 | 1,070 |
| `page-headroom` | 1,209 | 924 | 1,027 |
| `page-headscale` | 946 | 954.5 | 1,024 |
| `page-linera` | 1,426 | 1,448 | 1,774 |
| `page-monaco` | 1,310 | 1,100 | 1,098 |
| `page-okhttp` | 1,103 | 1,038 | 1,051 |
| `page-openapi` | 963.6 | 963.4 | 931.8 |
| `page-openblas` | 1,274 | 1,280 | 1,264 |
| `page-paddleocr` | 1,278 | 1,200 | 1,235 |
| `page-polly` | 1,033 | 852.6 | 1,091 |
| `page-qwenpaw` | 1,327 | 1,134 | 946.4 |
| `page-supervision` | 1,248 | 1,017 | 894 |
| `page-timm` | 1,184 | 932.2 | 1,228 |
| `page-wego` | 1,348 | 1,219 | 985.6 |
| `page-zeroclaw` | 1,437 | 1,224 | 1,040 |

## Every item: time of the model at work in ms

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 992.6 | 1,245 | 3,473 |
| `page-authelia` | 826.8 | 659.8 | 3,118 |
| `page-backstage` | 5,378 | 5,299 | 5,705 |
| `page-csdiy` | 2,834 | 3,393 | 3,024 |
| `page-cyberchef` | 1,777 | 1,285 | 2,380 |
| `page-diagrams` | 1,703 | 1,438 | 1,418 |
| `page-dotenv` | 3,847 | 3,733 | 3,806 |
| `page-etcher` | 1,644 | 1,456 | 1,409 |
| `page-faiss` | 2,523 | 2,957 | 6,221 |
| `page-fuels` | 4,129 | 4,116 | 4,305 |
| `page-gptresearcher` | 879.4 | 974.2 | 1,469 |
| `page-grpc` | 1,851 | 1,258 | 1,816 |
| `page-hasura` | 2,291 | 2,499 | 2,162 |
| `page-headroom` | 3,631 | 3,065 | 2,996 |
| `page-headscale` | 4,168 | 3,876 | 4,208 |
| `page-linera` | 2,561 | 1,910 | 2,412 |
| `page-monaco` | 1,597 | 1,717 | 2,034 |
| `page-okhttp` | 2,516 | 2,000 | 2,174 |
| `page-openapi` | 2,036 | 1,947 | 1,601 |
| `page-openblas` | 1,474 | 1,379 | 1,525 |
| `page-paddleocr` | 2,082 | 1,951 | 1,636 |
| `page-polly` | 2,789 | 2,428 | 2,529 |
| `page-qwenpaw` | 2,198 | 1,617 | 2,191 |
| `page-supervision` | 890.25 | 1,675 | 1,482 |
| `page-timm` | 2,382 | 1,896 | 1,909 |
| `page-wego` | 1,559 | 1,089 | 1,188 |
| `page-zeroclaw` | 2,580 | 3,310 | 2,476 |

## Every item: rest of the time in ms

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 421.4 | 424.6 | 404.4 |
| `page-authelia` | 409.8 | 411.8 | 403.8 |
| `page-backstage` | 438.8 | 429.6 | 444 |
| `page-csdiy` | 442.4 | 417.8 | 404.6 |
| `page-cyberchef` | 393.333 | 440 | 425.333 |
| `page-diagrams` | 416.2 | 424.8 | 401.4 |
| `page-dotenv` | 418.4 | 420.6 | 430 |
| `page-etcher` | 461.2 | 420.6 | 420 |
| `page-faiss` | 445.6 | 416.2 | 392.6 |
| `page-fuels` | 433.4 | 410.6 | 410.6 |
| `page-gptresearcher` | 434.8 | 394.4 | 418.4 |
| `page-grpc` | 415.4 | 418 | 412.8 |
| `page-hasura` | 403 | 418.4 | 408.8 |
| `page-headroom` | 445.6 | 434.6 | 405.6 |
| `page-headscale` | 429.5 | 452 | 474.5 |
| `page-linera` | 423 | 448.6 | 433.4 |
| `page-monaco` | 437.4 | 416.6 | 407.2 |
| `page-okhttp` | 408.8 | 440.4 | 420.8 |
| `page-openapi` | 434.6 | 434.8 | 408.8 |
| `page-openblas` | 415.8 | 419.8 | 489.6 |
| `page-paddleocr` | 426.2 | 432.8 | 513.8 |
| `page-polly` | 411.6 | 408.8 | 455.8 |
| `page-qwenpaw` | 414.4 | 434.4 | 429.6 |
| `page-supervision` | 424.5 | 437 | 402.75 |
| `page-timm` | 414.8 | 432.2 | 418 |
| `page-wego` | 423.8 | 425.8 | 414.8 |
| `page-zeroclaw` | 428.4 | 424.4 | 431.4 |

## Every item: requests

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 1 | 1 | 2.4 |
| `page-authelia` | 1 | 1 | 1 |
| `page-backstage` | 1.2 | 1.6 | 1.8 |
| `page-csdiy` | 1 | 1 | 1 |
| `page-cyberchef` | 1 | 1 | 1.33333 |
| `page-diagrams` | 1 | 1 | 1 |
| `page-dotenv` | 1 | 1 | 1 |
| `page-etcher` | 1 | 1 | 1 |
| `page-faiss` | 1 | 1 | 2.4 |
| `page-fuels` | 1 | 1 | 1 |
| `page-gptresearcher` | 1 | 1 | 1 |
| `page-grpc` | 1 | 1 | 1 |
| `page-hasura` | 1 | 1 | 1 |
| `page-headroom` | 1 | 1 | 1 |
| `page-headscale` | 1 | 1 | 1 |
| `page-linera` | 1.2 | 1.2 | 1.4 |
| `page-monaco` | 1 | 1 | 1 |
| `page-okhttp` | 1 | 1 | 1 |
| `page-openapi` | 1 | 1 | 1 |
| `page-openblas` | 1 | 1 | 1 |
| `page-paddleocr` | 1 | 1 | 1 |
| `page-polly` | 1 | 1 | 1 |
| `page-qwenpaw` | 1 | 1 | 1 |
| `page-supervision` | 1 | 1 | 1 |
| `page-timm` | 1 | 1 | 1 |
| `page-wego` | 1 | 1 | 1 |
| `page-zeroclaw` | 1 | 1 | 1 |

## Every item: reasoning calls

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 0.4 | 0.4 | 1.8 |
| `page-authelia` | 0.2 | 0.4 | 1 |
| `page-backstage` | 1 | 1.2 | 1.4 |
| `page-csdiy` | 1 | 0.8 | 0.8 |
| `page-cyberchef` | 0.666667 | 1 | 1.33333 |
| `page-diagrams` | 1 | 0.8 | 0.6 |
| `page-dotenv` | 0.8 | 1 | 0.8 |
| `page-etcher` | 0.8 | 0.8 | 0.6 |
| `page-faiss` | 0.6 | 0.6 | 2 |
| `page-fuels` | 0.8 | 0.8 | 1 |
| `page-gptresearcher` | 0.2 | 0.4 | 0.8 |
| `page-grpc` | 0.8 | 0.6 | 0.8 |
| `page-hasura` | 0.6 | 0.6 | 0.4 |
| `page-headroom` | 1 | 0.8 | 1 |
| `page-headscale` | 1 | 0.75 | 1 |
| `page-linera` | 1 | 0.8 | 1 |
| `page-monaco` | 1 | 1 | 0.8 |
| `page-okhttp` | 0.8 | 1 | 0.8 |
| `page-openapi` | 1 | 0.8 | 0.8 |
| `page-openblas` | 0.8 | 1 | 1 |
| `page-paddleocr` | 0.6 | 0.6 | 0.4 |
| `page-polly` | 1 | 0.8 | 1 |
| `page-qwenpaw` | 1 | 0.6 | 0.8 |
| `page-supervision` | 0.25 | 0.75 | 0.25 |
| `page-timm` | 0.6 | 0.2 | 0.6 |
| `page-wego` | 0.6 | 0.4 | 0.6 |
| `page-zeroclaw` | 0.8 | 1 | 0.8 |

## Every item: tokens from the cache in percent

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 0 | 0 | 55.9567 |
| `page-authelia` | 0 | 0 | 0 |
| `page-backstage` | 9.50014 | 14.4848 | 15.0442 |
| `page-csdiy` | 0 | 0 | 0 |
| `page-cyberchef` | 0 | 0 | 16.511 |
| `page-diagrams` | 0 | 0 | 0 |
| `page-dotenv` | 0 | 0 | 0 |
| `page-etcher` | 0 | 0 | 0 |
| `page-faiss` | 0 | 0 | 55.9471 |
| `page-fuels` | 0 | 0 | 0 |
| `page-gptresearcher` | 0 | 0 | 0 |
| `page-grpc` | 0 | 0 | 0 |
| `page-hasura` | 0 | 0 | 0 |
| `page-headroom` | 0 | 0 | 0 |
| `page-headscale` | 0 | 0 | 0 |
| `page-linera` | 9.97334 | 9.9561 | 19.9032 |
| `page-monaco` | 0 | 0 | 0 |
| `page-okhttp` | 0 | 0 | 0 |
| `page-openapi` | 0 | 0 | 0 |
| `page-openblas` | 0 | 0 | 0 |
| `page-paddleocr` | 0 | 0 | 0 |
| `page-polly` | 0 | 0 | 0 |
| `page-qwenpaw` | 0 | 0 | 0 |
| `page-supervision` | 0 | 0 | 0 |
| `page-timm` | 0 | 0 | 0 |
| `page-wego` | 0 | 0 | 0 |
| `page-zeroclaw` | 0 | 0 | 0 |

## Every item: tokens from the cache after the first request in percent

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | no data | no data | no data |
| `page-authelia` | no data | no data | no data |
| `page-backstage` | 90.4845 | 94.1081 | 90.6865 |
| `page-csdiy` | no data | no data | no data |
| `page-cyberchef` | no data | no data | no data |
| `page-diagrams` | no data | no data | no data |
| `page-dotenv` | no data | no data | no data |
| `page-etcher` | no data | no data | no data |
| `page-faiss` | no data | no data | no data |
| `page-fuels` | no data | no data | no data |
| `page-gptresearcher` | no data | no data | no data |
| `page-grpc` | no data | no data | no data |
| `page-hasura` | no data | no data | no data |
| `page-headroom` | no data | no data | no data |
| `page-headscale` | no data | no data | no data |
| `page-linera` | 99.4722 | 99.1311 | 99.1122 |
| `page-monaco` | no data | no data | no data |
| `page-okhttp` | no data | no data | no data |
| `page-openapi` | no data | no data | no data |
| `page-openblas` | no data | no data | no data |
| `page-paddleocr` | no data | no data | no data |
| `page-polly` | no data | no data | no data |
| `page-qwenpaw` | no data | no data | no data |
| `page-supervision` | no data | no data | no data |
| `page-timm` | no data | no data | no data |
| `page-wego` | no data | no data | no data |
| `page-zeroclaw` | no data | no data | no data |

## Every item: cache breaks

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 0 | 0 | 0 |
| `page-authelia` | 0 | 0 | 0 |
| `page-backstage` | 0 | 0 | 0 |
| `page-csdiy` | 0 | 0 | 0 |
| `page-cyberchef` | 0 | 0 | 0 |
| `page-diagrams` | 0 | 0 | 0 |
| `page-dotenv` | 0 | 0 | 0 |
| `page-etcher` | 0 | 0 | 0 |
| `page-faiss` | 0 | 0 | 0 |
| `page-fuels` | 0 | 0 | 0 |
| `page-gptresearcher` | 0 | 0 | 0 |
| `page-grpc` | 0 | 0 | 0 |
| `page-hasura` | 0 | 0 | 0 |
| `page-headroom` | 0 | 0 | 0 |
| `page-headscale` | 0 | 0 | 0 |
| `page-linera` | 0 | 0 | 0 |
| `page-monaco` | 0 | 0 | 0 |
| `page-okhttp` | 0 | 0 | 0 |
| `page-openapi` | 0 | 0 | 0 |
| `page-openblas` | 0 | 0 | 0 |
| `page-paddleocr` | 0 | 0 | 0 |
| `page-polly` | 0 | 0 | 0 |
| `page-qwenpaw` | 0 | 0 | 0 |
| `page-supervision` | 0 | 0 | 0 |
| `page-timm` | 0 | 0 | 0 |
| `page-wego` | 0 | 0 | 0 |
| `page-zeroclaw` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | no data | no data | no data |
| `page-authelia` | no data | no data | no data |
| `page-backstage` | no data | no data | no data |
| `page-csdiy` | no data | no data | no data |
| `page-cyberchef` | no data | no data | no data |
| `page-diagrams` | no data | no data | no data |
| `page-dotenv` | no data | no data | no data |
| `page-etcher` | no data | no data | no data |
| `page-faiss` | no data | no data | no data |
| `page-fuels` | no data | no data | no data |
| `page-gptresearcher` | no data | no data | no data |
| `page-grpc` | no data | no data | no data |
| `page-hasura` | no data | no data | no data |
| `page-headroom` | no data | no data | no data |
| `page-headscale` | no data | no data | no data |
| `page-linera` | no data | no data | no data |
| `page-monaco` | no data | no data | no data |
| `page-okhttp` | no data | no data | no data |
| `page-openapi` | no data | no data | no data |
| `page-openblas` | no data | no data | no data |
| `page-paddleocr` | no data | no data | no data |
| `page-polly` | no data | no data | no data |
| `page-qwenpaw` | no data | no data | no data |
| `page-supervision` | no data | no data | no data |
| `page-timm` | no data | no data | no data |
| `page-wego` | no data | no data | no data |
| `page-zeroclaw` | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 100 | 100 | 100 |
| `page-authelia` | 100 | 100 | 100 |
| `page-backstage` | 100 | 100 | 100 |
| `page-csdiy` | 100 | 100 | 100 |
| `page-cyberchef` | 100 | 100 | 100 |
| `page-diagrams` | 100 | 100 | 100 |
| `page-dotenv` | 100 | 100 | 100 |
| `page-etcher` | 100 | 100 | 100 |
| `page-faiss` | 100 | 100 | 100 |
| `page-fuels` | 100 | 100 | 100 |
| `page-gptresearcher` | 100 | 100 | 100 |
| `page-grpc` | 100 | 100 | 100 |
| `page-hasura` | 100 | 100 | 100 |
| `page-headroom` | 100 | 100 | 100 |
| `page-headscale` | 100 | 100 | 100 |
| `page-linera` | 100 | 100 | 100 |
| `page-monaco` | 100 | 100 | 100 |
| `page-okhttp` | 100 | 100 | 100 |
| `page-openapi` | 100 | 100 | 100 |
| `page-openblas` | 100 | 100 | 100 |
| `page-paddleocr` | 100 | 100 | 100 |
| `page-polly` | 100 | 100 | 100 |
| `page-qwenpaw` | 100 | 100 | 100 |
| `page-supervision` | 100 | 100 | 100 |
| `page-timm` | 100 | 100 | 100 |
| `page-wego` | 100 | 100 | 100 |
| `page-zeroclaw` | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | no data | no data | no data |
| `page-authelia` | no data | no data | no data |
| `page-backstage` | no data | no data | no data |
| `page-csdiy` | no data | no data | no data |
| `page-cyberchef` | no data | no data | no data |
| `page-diagrams` | no data | no data | no data |
| `page-dotenv` | no data | no data | no data |
| `page-etcher` | no data | no data | no data |
| `page-faiss` | no data | no data | no data |
| `page-fuels` | no data | no data | no data |
| `page-gptresearcher` | no data | no data | no data |
| `page-grpc` | no data | no data | no data |
| `page-hasura` | no data | no data | no data |
| `page-headroom` | no data | no data | no data |
| `page-headscale` | no data | no data | no data |
| `page-linera` | no data | no data | no data |
| `page-monaco` | no data | no data | no data |
| `page-okhttp` | no data | no data | no data |
| `page-openapi` | no data | no data | no data |
| `page-openblas` | no data | no data | no data |
| `page-paddleocr` | no data | no data | no data |
| `page-polly` | no data | no data | no data |
| `page-qwenpaw` | no data | no data | no data |
| `page-supervision` | no data | no data | no data |
| `page-timm` | no data | no data | no data |
| `page-wego` | no data | no data | no data |
| `page-zeroclaw` | no data | no data | no data |

## Every item: time to the first answer in ms

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 1,871 | 2,120 | 3,205 |
| `page-authelia` | 1,938 | 1,897 | 3,547 |
| `page-backstage` | 2,976 | 2,966 | 2,152 |
| `page-csdiy` | 2,978 | 3,488 | 3,460 |
| `page-cyberchef` | 2,730 | 2,552 | 4,138 |
| `page-diagrams` | 2,658 | 2,163 | 1,967 |
| `page-dotenv` | 3,844 | 3,288 | 3,299 |
| `page-etcher` | 2,676 | 2,397 | 2,276 |
| `page-faiss` | 2,510 | 2,973 | 4,916 |
| `page-fuels` | 4,102 | 3,586 | 3,960 |
| `page-gptresearcher` | 1,689 | 1,640 | 2,126 |
| `page-grpc` | 2,555 | 1,953 | 2,402 |
| `page-hasura` | 2,341 | 2,264 | 2,116 |
| `page-headroom` | 3,690 | 2,784 | 2,842 |
| `page-headscale` | 3,731 | 3,345 | 3,908 |
| `page-linera` | 3,586 | 3,091 | 2,881 |
| `page-monaco` | 2,798 | 2,856 | 2,801 |
| `page-okhttp` | 2,619 | 2,322 | 2,340 |
| `page-openapi` | 2,151 | 2,203 | 1,916 |
| `page-openblas` | 2,325 | 2,342 | 2,484 |
| `page-paddleocr` | 2,423 | 2,476 | 2,263 |
| `page-polly` | 2,645 | 2,124 | 2,846 |
| `page-qwenpaw` | 2,997 | 2,073 | 2,601 |
| `page-supervision` | 1,697 | 2,247 | 1,663 |
| `page-timm` | 2,564 | 1,954 | 2,412 |
| `page-wego` | 2,645 | 2,124 | 1,922 |
| `page-zeroclaw` | 3,257 | 3,257 | 2,677 |

## Every item: time in tools in ms

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 0 | 0 | 1,906 |
| `page-authelia` | 0 | 0 | 0 |
| `page-backstage` | 379.4 | 407 | 601.6 |
| `page-csdiy` | 0 | 0 | 0 |
| `page-cyberchef` | 0 | 0 | 12.3333 |
| `page-diagrams` | 0 | 0 | 0 |
| `page-dotenv` | 0 | 0 | 0 |
| `page-etcher` | 0 | 0 | 0 |
| `page-faiss` | 0 | 0 | 507 |
| `page-fuels` | 0 | 0 | 0 |
| `page-gptresearcher` | 0 | 0 | 0 |
| `page-grpc` | 0 | 0 | 0 |
| `page-hasura` | 0 | 0 | 0 |
| `page-headroom` | 0 | 0 | 0 |
| `page-headscale` | 0 | 0 | 0 |
| `page-linera` | 6.6 | 5.6 | 14.6 |
| `page-monaco` | 0 | 0 | 0 |
| `page-okhttp` | 0 | 0 | 0 |
| `page-openapi` | 0 | 0 | 0 |
| `page-openblas` | 0 | 0 | 0 |
| `page-paddleocr` | 0 | 0 | 0 |
| `page-polly` | 0 | 0 | 0 |
| `page-qwenpaw` | 0 | 0 | 0 |
| `page-supervision` | 0 | 0 | 0 |
| `page-timm` | 0 | 0 | 0 |
| `page-wego` | 0 | 0 | 0 |
| `page-zeroclaw` | 0 | 0 | 0 |

## Every item: steps

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 1 | 1 | 2.4 |
| `page-authelia` | 1 | 1 | 1 |
| `page-backstage` | 1.2 | 1.6 | 1.8 |
| `page-csdiy` | 1 | 1 | 1 |
| `page-cyberchef` | 1 | 1 | 1.33333 |
| `page-diagrams` | 1 | 1 | 1 |
| `page-dotenv` | 1 | 1 | 1 |
| `page-etcher` | 1 | 1 | 1 |
| `page-faiss` | 1 | 1 | 2.4 |
| `page-fuels` | 1 | 1 | 1 |
| `page-gptresearcher` | 1 | 1 | 1 |
| `page-grpc` | 1 | 1 | 1 |
| `page-hasura` | 1 | 1 | 1 |
| `page-headroom` | 1 | 1 | 1 |
| `page-headscale` | 1 | 1 | 1 |
| `page-linera` | 1.2 | 1.2 | 1.4 |
| `page-monaco` | 1 | 1 | 1 |
| `page-okhttp` | 1 | 1 | 1 |
| `page-openapi` | 1 | 1 | 1 |
| `page-openblas` | 1 | 1 | 1 |
| `page-paddleocr` | 1 | 1 | 1 |
| `page-polly` | 1 | 1 | 1 |
| `page-qwenpaw` | 1 | 1 | 1 |
| `page-supervision` | 1 | 1 | 1 |
| `page-timm` | 1 | 1 | 1 |
| `page-wego` | 1 | 1 | 1 |
| `page-zeroclaw` | 1 | 1 | 1 |

## Every item: tool calls

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 0 | 0 | 1.4 |
| `page-authelia` | 0 | 0 | 0 |
| `page-backstage` | 0.4 | 0.6 | 0.8 |
| `page-csdiy` | 0 | 0 | 0 |
| `page-cyberchef` | 0 | 0 | 0.333333 |
| `page-diagrams` | 0 | 0 | 0 |
| `page-dotenv` | 0 | 0 | 0 |
| `page-etcher` | 0 | 0 | 0 |
| `page-faiss` | 0 | 0 | 1.4 |
| `page-fuels` | 0 | 0 | 0 |
| `page-gptresearcher` | 0 | 0 | 0 |
| `page-grpc` | 0 | 0 | 0 |
| `page-hasura` | 0 | 0 | 0 |
| `page-headroom` | 0 | 0 | 0 |
| `page-headscale` | 0 | 0 | 0 |
| `page-linera` | 0.2 | 0.2 | 0.4 |
| `page-monaco` | 0 | 0 | 0 |
| `page-okhttp` | 0 | 0 | 0 |
| `page-openapi` | 0 | 0 | 0 |
| `page-openblas` | 0 | 0 | 0 |
| `page-paddleocr` | 0 | 0 | 0 |
| `page-polly` | 0 | 0 | 0 |
| `page-qwenpaw` | 0 | 0 | 0 |
| `page-supervision` | 0 | 0 | 0 |
| `page-timm` | 0 | 0 | 0 |
| `page-wego` | 0 | 0 | 0 |
| `page-zeroclaw` | 0 | 0 | 0 |

## Every item: commands that asked the internet

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 0 | 0 | 1.8 |
| `page-authelia` | 0 | 0 | 0 |
| `page-backstage` | 0.4 | 0.8 | 1.2 |
| `page-csdiy` | 0 | 0 | 0 |
| `page-cyberchef` | 0 | 0 | 0 |
| `page-diagrams` | 0 | 0 | 0 |
| `page-dotenv` | 0 | 0 | 0 |
| `page-etcher` | 0 | 0 | 0 |
| `page-faiss` | 0 | 0 | 1.6 |
| `page-fuels` | 0 | 0 | 0 |
| `page-gptresearcher` | 0 | 0 | 0 |
| `page-grpc` | 0 | 0 | 0 |
| `page-hasura` | 0 | 0 | 0 |
| `page-headroom` | 0 | 0 | 0 |
| `page-headscale` | 0 | 0 | 0 |
| `page-linera` | 0 | 0 | 0 |
| `page-monaco` | 0 | 0 | 0 |
| `page-okhttp` | 0 | 0 | 0 |
| `page-openapi` | 0 | 0 | 0 |
| `page-openblas` | 0 | 0 | 0 |
| `page-paddleocr` | 0 | 0 | 0 |
| `page-polly` | 0 | 0 | 0 |
| `page-qwenpaw` | 0 | 0 | 0 |
| `page-supervision` | 0 | 0 | 0 |
| `page-timm` | 0 | 0 | 0 |
| `page-wego` | 0 | 0 | 0 |
| `page-zeroclaw` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 38,332 | 20,269 | 20,811 |
| `page-authelia` | 40,940 | 24,649 | 24,545 |
| `page-backstage` | 29,063 | 20,642 | 21,467 |
| `page-csdiy` | 52,937 | 29,356 | 27,868 |
| `page-cyberchef` | 62,661 | 23,456 | 23,420 |
| `page-diagrams` | 27,642 | 20,770 | 20,686 |
| `page-dotenv` | 49,338 | 24,284 | 23,780 |
| `page-etcher` | 48,695 | 27,445 | 27,401 |
| `page-faiss` | 45,453 | 34,436 | 35,629 |
| `page-fuels` | 26,101 | 20,491 | 20,464 |
| `page-gptresearcher` | 34,721 | 21,438 | 21,179 |
| `page-grpc` | 25,770 | 20,255 | 20,088 |
| `page-hasura` | 35,111 | 25,906 | 20,343 |
| `page-headroom` | 45,102 | 22,809 | 21,795 |
| `page-headscale` | 38,009 | 21,638 | 20,701 |
| `page-linera` | 49,421 | 37,478 | 37,308 |
| `page-monaco` | 57,751 | 25,603 | 25,317 |
| `page-okhttp` | 27,352 | 21,476 | 20,472 |
| `page-openapi` | 32,483 | 22,991 | 22,067 |
| `page-openblas` | 31,404 | 20,107 | 19,623 |
| `page-paddleocr` | 55,037 | 21,967 | 21,047 |
| `page-polly` | 26,258 | 22,332 | 22,167 |
| `page-qwenpaw` | 56,596 | 19,843 | 19,696 |
| `page-supervision` | 58,042 | 24,302 | 22,600 |
| `page-timm` | 36,438 | 21,541 | 21,156 |
| `page-wego` | 44,443 | 27,415 | 26,353 |
| `page-zeroclaw` | 47,005 | 25,593 | 25,181 |

## Every item: cached input tokens

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 0 | 0 | 28,346 |
| `page-authelia` | 0 | 0 | 0 |
| `page-backstage` | 5,704 | 12,519 | 17,410 |
| `page-csdiy` | 0 | 0 | 0 |
| `page-cyberchef` | 0 | 0 | 7,762 |
| `page-diagrams` | 0 | 0 | 0 |
| `page-dotenv` | 0 | 0 | 0 |
| `page-etcher` | 0 | 0 | 0 |
| `page-faiss` | 0 | 0 | 48,483 |
| `page-fuels` | 0 | 0 | 0 |
| `page-gptresearcher` | 0 | 0 | 0 |
| `page-grpc` | 0 | 0 | 0 |
| `page-hasura` | 0 | 0 | 0 |
| `page-headroom` | 0 | 0 | 0 |
| `page-headscale` | 0 | 0 | 0 |
| `page-linera` | 9,876 | 7,485 | 14,878 |
| `page-monaco` | 0 | 0 | 0 |
| `page-okhttp` | 0 | 0 | 0 |
| `page-openapi` | 0 | 0 | 0 |
| `page-openblas` | 0 | 0 | 0 |
| `page-paddleocr` | 0 | 0 | 0 |
| `page-polly` | 0 | 0 | 0 |
| `page-qwenpaw` | 0 | 0 | 0 |
| `page-supervision` | 0 | 0 | 0 |
| `page-timm` | 0 | 0 | 0 |
| `page-wego` | 0 | 0 | 0 |
| `page-zeroclaw` | 0 | 0 | 0 |

## Every item: output tokens

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 153 | 174.8 | 635.6 |
| `page-authelia` | 125.2 | 105.2 | 464.6 |
| `page-backstage` | 775.4 | 828.4 | 920 |
| `page-csdiy` | 515.8 | 556.6 | 489.4 |
| `page-cyberchef` | 253.667 | 192.333 | 415 |
| `page-diagrams` | 280 | 240.2 | 230.2 |
| `page-dotenv` | 602.6 | 573.6 | 600.8 |
| `page-etcher` | 243.4 | 217 | 221.8 |
| `page-faiss` | 421.6 | 435.2 | 1,117 |
| `page-fuels` | 636.8 | 639.2 | 678.8 |
| `page-gptresearcher` | 138 | 164.6 | 230.8 |
| `page-grpc` | 279.4 | 189 | 289.8 |
| `page-hasura` | 385.6 | 418.6 | 358.6 |
| `page-headroom` | 588.2 | 482.4 | 479 |
| `page-headscale` | 647.5 | 569.25 | 630 |
| `page-linera` | 387.2 | 304.4 | 391.8 |
| `page-monaco` | 232.8 | 252.8 | 300.8 |
| `page-okhttp` | 375.6 | 328.8 | 335 |
| `page-openapi` | 338.4 | 333.2 | 264 |
| `page-openblas` | 236.6 | 217.2 | 231.8 |
| `page-paddleocr` | 342.6 | 299.2 | 248 |
| `page-polly` | 444.6 | 393.6 | 420 |
| `page-qwenpaw` | 340.6 | 249 | 335.8 |
| `page-supervision` | 142.25 | 247.25 | 246.25 |
| `page-timm` | 340.6 | 275.2 | 296 |
| `page-wego` | 225.4 | 151.8 | 168.2 |
| `page-zeroclaw` | 389.2 | 515 | 386.2 |

## Every item: thinking tokens

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 29 | 62.8 | 210.8 |
| `page-authelia` | 41.2 | 43.2 | 282 |
| `page-backstage` | 361 | 321 | 349.4 |
| `page-csdiy` | 230.8 | 315.2 | 296.2 |
| `page-cyberchef` | 161 | 130 | 241.667 |
| `page-diagrams` | 123.8 | 93.6 | 73.6 |
| `page-dotenv` | 298.6 | 276.6 | 292.8 |
| `page-etcher` | 117.8 | 101.2 | 95.2 |
| `page-faiss` | 124.4 | 164.2 | 486.4 |
| `page-fuels` | 328.4 | 275.8 | 358.8 |
| `page-gptresearcher` | 31 | 76 | 102.4 |
| `page-grpc` | 130.2 | 61 | 149.2 |
| `page-hasura` | 104.8 | 104.4 | 96 |
| `page-headroom` | 290.6 | 207.6 | 202.8 |
| `page-headscale` | 334.75 | 262.5 | 322.5 |
| `page-linera` | 158.2 | 103.2 | 141 |
| `page-monaco` | 127.8 | 168.4 | 179.8 |
| `page-okhttp` | 145.2 | 103 | 123.2 |
| `page-openapi` | 106.6 | 112.8 | 73 |
| `page-openblas` | 90.2 | 84.2 | 103 |
| `page-paddleocr` | 113.2 | 115 | 75.2 |
| `page-polly` | 171.6 | 129.8 | 173.6 |
| `page-qwenpaw` | 184.6 | 80 | 183.4 |
| `page-supervision` | 2.25 | 75.25 | 43.25 |
| `page-timm` | 117.8 | 75.2 | 109.6 |
| `page-wego` | 113 | 52.6 | 52.6 |
| `page-zeroclaw` | 201.8 | 215.2 | 156.6 |

## Every item: right answer

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-authelia` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-backstage` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-csdiy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-cyberchef` | 3 of 3 | 3 of 3 | 3 of 3 |
| `page-diagrams` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-dotenv` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-etcher` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-faiss` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-fuels` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-gptresearcher` | 5 of 5 | 4 of 5 | 5 of 5 |
| `page-grpc` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-hasura` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-headroom` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-headscale` | 4 of 4 | 4 of 4 | 4 of 4 |
| `page-linera` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-monaco` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-okhttp` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-openapi` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-openblas` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-paddleocr` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-polly` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-qwenpaw` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-supervision` | 4 of 4 | 4 of 4 | 4 of 4 |
| `page-timm` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-wego` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-zeroclaw` | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: answer names the fact

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-authelia` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-backstage` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-csdiy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-cyberchef` | 2 of 3 | 2 of 3 | 2 of 3 |
| `page-diagrams` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-dotenv` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-etcher` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-faiss` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-fuels` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-gptresearcher` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-grpc` | 4 of 5 | 5 of 5 | 5 of 5 |
| `page-hasura` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-headroom` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-headscale` | 4 of 4 | 4 of 4 | 4 of 4 |
| `page-linera` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-monaco` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-okhttp` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-openapi` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-openblas` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-paddleocr` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-polly` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-qwenpaw` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-supervision` | 4 of 4 | 4 of 4 | 4 of 4 |
| `page-timm` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-wego` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-zeroclaw` | 5 of 5 | 5 of 5 | 5 of 5 |

## Every item: nothing false beside the answer

| Item | html | page | markdown |
|---|---|---|---|
| `page-anime` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-authelia` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-backstage` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-csdiy` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-cyberchef` | 3 of 3 | 3 of 3 | 3 of 3 |
| `page-diagrams` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-dotenv` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-etcher` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-faiss` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-fuels` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-gptresearcher` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-grpc` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-hasura` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-headroom` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-headscale` | 4 of 4 | 4 of 4 | 4 of 4 |
| `page-linera` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-monaco` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-okhttp` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-openapi` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-openblas` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-paddleocr` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-polly` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-qwenpaw` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-supervision` | 4 of 4 | 4 of 4 | 4 of 4 |
| `page-timm` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-wego` | 5 of 5 | 5 of 5 | 5 of 5 |
| `page-zeroclaw` | 5 of 5 | 5 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
