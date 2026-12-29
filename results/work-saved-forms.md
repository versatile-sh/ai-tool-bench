# A saved page that cannot be fetched again: what its fields, choices and links hold

**The idea.** Hand over a saved web page as its HTML, in our short form and as Markdown, with no way to fetch it again, and ask the same question.

**Question.** On 16 pages that cannot be fetched again, is the answer about what its fields, choices and links hold as often right from Markdown and from our short form as from the HTML?

## How this test is built

|  |  |
|---|---|
| **Test** | Work from a shorter text |
| **Jobs** | 16 questions about one page each, in three wordings |
| **Runs** | 3 per job and side, 144 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | An answer is right when it names what the page holds and nothing false beside it. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one; the verdict of our program, which looks for the right value and for near misses, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; the containers reach the model and nothing else; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | The pages come from static application templates of public projects with permissive licences, one job in each, with one agent, one model and one effort. In each page one value was replaced by an invented one, or a box or an option was switched on, so an answer from memory is wrong. The sessions reach the model and nothing else, so the page cannot be fetched again. The questions were chosen by us. A template is not every page behind a login. html-to-markdown is compared as it runs without options. Setsuzoku 0.3.0 offers our web page form for a pasted page with form fields; the program becomes public with that release. 3 of 144 sessions found their whole text in the cache (html 1, page 1, markdown 1). They are counted at the price of storing it. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| html (the reference) | right answer: 48 of 48 (100.0%, interval 92.6% to 100.0%); answer names the fact: 47 of 48 (97.9%, interval 89.1% to 99.6%); nothing false beside the answer: 47 of 48 (97.9%, interval 89.1% to 99.6%) | 2.0828 | the reference | 47,170 | the reference | 40,206 | the reference | 19,370 | the reference | 20,946 | the reference | 6,823 | the reference | 16.6667 | the reference | 9.6667 | the reference | 2.074 | the reference | no data | no data | 0 | the reference | no data | no data | 100 | the reference | no data | no data | 36,629 | the reference | 31.3333 | the reference | 16.6667 | the reference | 0.6667 | the reference | 0.3333 | the reference | 512,062 | the reference | 30,053 | the reference | 3,162 | the reference | 1,274 | the reference |
| page | right answer: 46 of 48 (95.8%, interval 86.0% to 98.8%); answer names the fact: 46 of 48 (95.8%, interval 86.0% to 98.8%); nothing false beside the answer: 48 of 48 (100.0%, interval 92.6% to 100.0%) | 1.4172 | -31.8% (-41.5% to -24.6%) | 39,350 | -15.1% (-21.7% to -8.2%) | 32,536 | -17.3% (-24.4% to -9.2%) | 17,597 | -8.4% (-15.3% to -3.5%) | 15,033 | -25.4% (-35.3% to -10.8%) | 6,720 | -1.4% (-6.0% to +1.7%) | 16 | -3.5% (-6.9% to +0.3%) | 8.3333 | -9.1% (-35.8% to +18.1%) | 0 | none in most jobs | no data | no data | 0 | none in most jobs | no data | no data | 100 | 0.0% (0.0% to 0.0%) | no data | no data | 31,386 | -11.7% (-22.8% to -3.0%) | 0 | none in most jobs | 16 | -3.5% (-6.9% to +0.3%) | 0 | none in most jobs | 0 | none in most jobs | 348,692 | -31.8% (-41.7% to -24.5%) | 0 | none in most jobs | 2,246 | -26.1% (-35.9% to -12.4%) | 1,000 | -6.2% (-30.0% to +22.2%) |
| markdown | right answer: 20 of 48 (41.7%, interval 28.8% to 55.7%); answer names the fact: 30 of 48 (62.5%, interval 48.4% to 74.8%); nothing false beside the answer: 48 of 48 (100.0%, interval 92.6% to 100.0%) | 1.3044 | -34.6% (-45.5% to -26.5%) | 76,275 | +50.3% (+15.9% to +97.7%) | 69,228 | +57.3% (+17.3% to +112.9%) | 26,121 | +24.7% (-0.9% to +60.6%) | 43,133 | +82.4% (+24.6% to +173.8%) | 6,747 | -1.2% (-5.4% to +3.1%) | 21.6667 | +23.5% (+5.6% to +53.2%) | 19.3333 | +103.9% (+46.7% to +216.1%) | 14.62 | +119.9% (-5.6% to +450.8%) | no data | no data | 0 | none in most jobs | no data | no data | 64.58 | -51.2% (-78.6% to -18.6%) | no data | no data | 62,388 | +55.8% (+20.3% to +104.1%) | 275 | +121.2% (-4.4% to +453.1%) | 21.6667 | +23.5% (+5.6% to +53.2%) | 5.6667 | +120.0% (-5.7% to +451.3%) | 2 | none in most jobs | 306,742 | -37.4% (-48.1% to -30.1%) | 109,212 | +110.7% (+1.3% to +434.3%) | 6,663 | +83.8% (+23.8% to +181.1%) | 2,874 | +125.5% (+41.3% to +276.8%) |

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

**Verdict: cheaper in most examples, but quality got worse (right answer).**

**Quality first**

- right answer: 20 of 48 (41.7%, interval 28.8% to 55.7%), against 48 of 48 (100.0%, interval 92.6% to 100.0%); difference -58.3 points, 95% interval -84.7 to -32.0: worse; the largest loss in one project: admin-one-saved, 3 of 3 right with html and 0 of 3 with markdown
- answer names the fact: 30 of 48 (62.5%, interval 48.4% to 74.8%), against 47 of 48 (97.9%, interval 89.1% to 99.6%); difference -35.4 points, 95% interval -60.9 to -9.9: not asked
- nothing false beside the answer: 48 of 48 (100.0%, interval 92.6% to 100.0%), against 47 of 48 (97.9%, interval 89.1% to 99.6%); difference +2.1 points, 95% interval -5.5 to +10.9: not asked

**Evidence for the thesis**

- cost in dollars: typically -34.6%; 95% interval: -45.5% to -26.5%
- better in 16 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 16 items at least this unevenly with probability < 0.0001
- fresh input tokens: -37.4% (-48.1% to -30.1%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- quality, right answer: worse
- time waiting for the model in ms: +57.3% (+17.3% to +112.9%), not proven
- requests: +23.5% (+5.6% to +53.2%), not proven
- time in tools in ms: +121.2% (-4.4% to +453.1%), not proven
- tool calls: +120.0% (-5.7% to +451.3%), not proven
- cached input tokens: +110.7% (+1.3% to +434.3%), not proven
- output tokens: +83.8% (+23.8% to +181.1%), not proven
- thinking tokens: +125.5% (+41.3% to +276.8%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -26.5%).

**What this test could have seen on cost in dollars:** a real change of -23.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### page vs markdown

**Second question.**

**Thesis.** Work from our short form costs less than work from Markdown.

**Verdict: saving not proven.**

**Quality first**

- right answer: 46 of 48 (95.8%, interval 86.0% to 98.8%), against 20 of 48 (41.7%, interval 28.8% to 55.7%); difference +54.2 points, 95% interval +26.7 to +81.6: better; the largest loss in one project: coreui-saved, 3 of 3 right with markdown and 2 of 3 with page
- answer names the fact: 46 of 48 (95.8%, interval 86.0% to 98.8%), against 30 of 48 (62.5%, interval 48.4% to 74.8%); difference +33.3 points, 95% interval +6.6 to +60.1: not asked
- nothing false beside the answer: 48 of 48 (100.0%, interval 92.6% to 100.0%), against 48 of 48 (100.0%, interval 92.6% to 100.0%); difference 0.0 points, 95% interval -7.4 to +7.4: not asked

**Evidence for the thesis**

- quality, right answer: better
- cost in dollars: typically +4.1%; 95% interval: -3.8% to +55.0%
- better in 9 items, worse in 5, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 0.4240
- time waiting for the model in ms: -47.2% (-59.8% to -30.4%), faster
- requests: -21.9% (-36.7% to -10.0%), fewer requests
- time in tools in ms: -66.7% (-88.2% to -34.9%), faster
- tool calls: -66.7% (-88.2% to -34.9%), fewer tool calls
- cached input tokens: -66.7% (-88.2% to -34.9%), fewer cached input tokens
- output tokens: -59.4% (-72.3% to -39.6%), fewer output tokens
- thinking tokens: -59.8% (-74.2% to -36.1%), fewer thinking tokens

**Evidence against it, or that weakens it**

- fresh input tokens: +8.7% (+1.2% to +184.1%), more fresh input tokens

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.8776 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.4240

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -63.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### page vs html

**Second question.**

**Thesis.** Work from our short form costs less than work from the HTML of the page.

**Verdict: cheaper in most examples, but quality is not proven.**

**Quality first**

- right answer: 46 of 48 (95.8%, interval 86.0% to 98.8%), against 48 of 48 (100.0%, interval 92.6% to 100.0%); difference -4.2 points, 95% interval -14.0 to +3.6: not proven; the largest loss in one project: coreui-saved, 3 of 3 right with html and 2 of 3 with page
- answer names the fact: 46 of 48 (95.8%, interval 86.0% to 98.8%), against 47 of 48 (97.9%, interval 89.1% to 99.6%); difference -2.1 points, 95% interval -10.9 to +5.5: not asked
- nothing false beside the answer: 48 of 48 (100.0%, interval 92.6% to 100.0%), against 47 of 48 (97.9%, interval 89.1% to 99.6%); difference +2.1 points, 95% interval -5.5 to +10.9: not asked

**Evidence for the thesis**

- cost in dollars: typically -31.8%; 95% interval: -41.5% to -24.6%
- better in 16 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 16 items at least this unevenly with probability < 0.0001
- time waiting for the model in ms: -17.3% (-24.4% to -9.2%), faster
- fresh input tokens: -31.8% (-41.7% to -24.5%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- requests: -3.5% (-6.9% to +0.3%), not proven
- output tokens: -26.1% (-35.9% to -12.4%), not proven
- thinking tokens: -6.2% (-30.0% to +22.2%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0001

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -24.6%).

**What this test could have seen on cost in dollars:** a real change of -20.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| markdown vs html | right answer | 48 of 48 (100.0%, interval 92.6% to 100.0%) | 20 of 48 (41.7%, interval 28.8% to 55.7%) | -58.3 points, 95% interval -84.7 to -32.0 | 0 / 10 / 6 | < 0.0001 | **worse** |
| markdown vs html | answer names the fact | 47 of 48 (97.9%, interval 89.1% to 99.6%) | 30 of 48 (62.5%, interval 48.4% to 74.8%) | -35.4 points, 95% interval -60.9 to -9.9 | 0 / 6 / 10 | 0.0001 | **not asked** |
| markdown vs html | nothing false beside the answer | 47 of 48 (97.9%, interval 89.1% to 99.6%) | 48 of 48 (100.0%, interval 92.6% to 100.0%) | +2.1 points, 95% interval -5.5 to +10.9 | 1 / 0 / 15 | 1.0000 | **not asked** |
| page vs markdown | right answer | 20 of 48 (41.7%, interval 28.8% to 55.7%) | 46 of 48 (95.8%, interval 86.0% to 98.8%) | +54.2 points, 95% interval +26.7 to +81.6 | 10 / 1 / 5 | < 0.0001 | **better** |
| page vs markdown | answer names the fact | 30 of 48 (62.5%, interval 48.4% to 74.8%) | 46 of 48 (95.8%, interval 86.0% to 98.8%) | +33.3 points, 95% interval +6.6 to +60.1 | 6 / 1 / 9 | 0.0004 | **not asked** |
| page vs markdown | nothing false beside the answer | 48 of 48 (100.0%, interval 92.6% to 100.0%) | 48 of 48 (100.0%, interval 92.6% to 100.0%) | 0.0 points, 95% interval -7.4 to +7.4 | 0 / 0 / 16 | 1.0000 | **not asked** |
| page vs html | right answer | 48 of 48 (100.0%, interval 92.6% to 100.0%) | 46 of 48 (95.8%, interval 86.0% to 98.8%) | -4.2 points, 95% interval -14.0 to +3.6 | 0 / 2 / 14 | 0.5000 | **not proven** |
| page vs html | answer names the fact | 47 of 48 (97.9%, interval 89.1% to 99.6%) | 46 of 48 (95.8%, interval 86.0% to 98.8%) | -2.1 points, 95% interval -10.9 to +5.5 | 0 / 1 / 15 | 1.0000 | **not asked** |
| page vs html | nothing false beside the answer | 47 of 48 (97.9%, interval 89.1% to 99.6%) | 48 of 48 (100.0%, interval 92.6% to 100.0%) | +2.1 points, 95% interval -5.5 to +10.9 | 1 / 0 / 15 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| markdown vs html | cost in dollars | 2.0828 | 1.3044 | -37.4% | -28.9% | -34.6% | -45.5% to -26.5% | 16 / 0 / 0 | < 0.0001 | 0 | cheaper |
| markdown vs html | total time in ms | 47,170 | 76,275 | +61.7% | +49.9% | +50.3% | +15.9% to +97.7% | 4 / 12 / 0 | 0.0768 | 0 | not asked |
| markdown vs html | time waiting for the model in ms | 40,206 | 69,228 | +72.2% | +59.7% | +57.3% | +17.3% to +112.9% | 4 / 12 / 0 | 0.0768 | 0 | not proven |
| markdown vs html | time waiting for the first token in ms | 19,370 | 26,121 | +34.9% | +18.4% | +24.7% | -0.9% to +60.6% | 5 / 11 / 0 | 0.2101 | 0 | not asked |
| markdown vs html | time of the model at work in ms | 20,946 | 43,133 | +105.9% | +97.9% | +82.4% | +24.6% to +173.8% | 4 / 12 / 0 | 0.0768 | 0 | not asked |
| markdown vs html | rest of the time in ms | 6,823 | 6,747 | -1.1% | -2.3% | -1.2% | -5.4% to +3.1% | 10 / 5 / 1 | 0.3018 | 0 | not asked |
| markdown vs html | requests | 16.6667 | 21.6667 | +30.0% | 0.0% | +23.5% | +5.6% to +53.2% | 1 / 7 / 8 | 0.0703 | 0 | not proven |
| markdown vs html | reasoning calls | 9.6667 | 19.3333 | +100.0% | +100.0% | +103.9% | +46.7% to +216.1% | 1 / 13 / 2 | 0.0018 | 0 | not asked |
| markdown vs html | tokens from the cache in percent | 2.074 | 14.62 | +605.0% | 0.0% | +119.9% | -5.6% to +450.8% | 7 / 1 / 8 | 0.0703 | 0 | not asked |
| markdown vs html | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 16 | no data |
| markdown vs html | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) |
| markdown vs html | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 16 | no data |
| markdown vs html | facts kept in the answer in percent | 100 | 64.58 | -35.4% | 0.0% | -51.2% | -78.6% to -18.6% | 0 / 6 / 10 | 0.0312 | 0 | not asked |
| markdown vs html | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 16 | no data |
| markdown vs html | time to the first answer in ms | 36,629 | 62,388 | +70.3% | +60.3% | +55.8% | +20.3% to +104.1% | 3 / 13 / 0 | 0.0213 | 0 | not asked |
| markdown vs html | time in tools in ms | 31.3333 | 275 | +777.7% | +3.9% | +121.2% | -4.4% to +453.1% | 1 / 8 / 7 | 0.0391 | 0 | not proven |
| markdown vs html | steps | 16.6667 | 21.6667 | +30.0% | 0.0% | +23.5% | +5.6% to +53.2% | 1 / 7 / 8 | 0.0703 | 0 | not asked |
| markdown vs html | tool calls | 0.6667 | 5.6667 | +750.0% | 0.0% | +120.0% | -5.7% to +451.3% | 1 / 7 / 8 | 0.0703 | 0 | not proven |
| markdown vs html | commands that asked the internet | 0.3333 | 2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (3 of 16 jobs have any) |
| markdown vs html | fresh input tokens | 512,062 | 306,742 | -40.1% | -32.1% | -37.4% | -48.1% to -30.1% | 16 / 0 / 0 | < 0.0001 | 0 | fewer fresh input tokens |
| markdown vs html | cached input tokens | 30,053 | 109,212 | +263.4% | 0.0% | +110.7% | +1.3% to +434.3% | 2 / 7 / 7 | 0.1797 | 0 | not proven |
| markdown vs html | output tokens | 3,162 | 6,663 | +110.7% | +99.1% | +83.8% | +23.8% to +181.1% | 5 / 11 / 0 | 0.2101 | 0 | not proven |
| markdown vs html | thinking tokens | 1,274 | 2,874 | +125.5% | +183.1% | +125.5% | +41.3% to +276.8% | 3 / 13 / 0 | 0.0213 | 0 | not proven |
| page vs markdown | cost in dollars | 1.3044 | 1.4172 | +8.6% | -1.7% | +4.1% | -3.8% to +55.0% | 9 / 5 / 2 | 0.4240 | 0 | not proven |
| page vs markdown | total time in ms | 76,275 | 39,350 | -48.4% | -47.2% | -43.4% | -55.6% to -27.8% | 14 / 2 / 0 | 0.0042 | 0 | not asked |
| page vs markdown | time waiting for the model in ms | 69,228 | 32,536 | -53.0% | -52.9% | -47.2% | -59.8% to -30.4% | 14 / 2 / 0 | 0.0042 | 0 | faster |
| page vs markdown | time waiting for the first token in ms | 26,121 | 17,597 | -32.6% | -20.2% | -26.1% | -43.3% to -9.8% | 11 / 5 / 0 | 0.2101 | 0 | not asked |
| page vs markdown | time of the model at work in ms | 43,133 | 15,033 | -65.1% | -65.5% | -58.8% | -71.2% to -39.4% | 15 / 1 / 0 | 0.0005 | 0 | not asked |
| page vs markdown | rest of the time in ms | 6,747 | 6,720 | -0.4% | -0.5% | -0.3% | -4.8% to +3.5% | 7 / 7 / 2 | 1.0000 | 0 | not asked |
| page vs markdown | requests | 21.6667 | 16 | -26.2% | -13.3% | -21.9% | -36.7% to -10.0% | 8 / 0 / 8 | 0.0078 | 0 | fewer requests |
| page vs markdown | reasoning calls | 19.3333 | 8.3333 | -56.9% | -55.2% | -55.3% | -71.1% to -30.3% | 14 / 2 / 0 | 0.0042 | 0 | not asked |
| page vs markdown | tokens from the cache in percent | 14.62 | 0 | -100.0% | -66.7% | -66.7% | -88.2% to -34.9% | 0 / 8 / 8 | 0.0078 | 0 | not asked |
| page vs markdown | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 16 | no data |
| page vs markdown | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) |
| page vs markdown | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 16 | no data |
| page vs markdown | facts kept in the answer in percent | 64.58 | 100 | +54.8% | 0.0% | +104.8% | +22.9% to +366.3% | 6 / 0 / 10 | 0.0312 | 0 | not asked |
| page vs markdown | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 16 | no data |
| page vs markdown | time to the first answer in ms | 62,388 | 31,386 | -49.7% | -46.2% | -43.0% | -56.4% to -26.6% | 14 / 2 / 0 | 0.0042 | 0 | not asked |
| page vs markdown | time in tools in ms | 275 | 0 | -100.0% | -66.7% | -66.7% | -88.2% to -34.9% | 8 / 0 / 8 | 0.0078 | 0 | faster |
| page vs markdown | steps | 21.6667 | 16 | -26.2% | -13.3% | -21.9% | -36.7% to -10.0% | 8 / 0 / 8 | 0.0078 | 0 | not asked |
| page vs markdown | tool calls | 5.6667 | 0 | -100.0% | -66.7% | -66.7% | -88.2% to -34.9% | 8 / 0 / 8 | 0.0078 | 0 | fewer tool calls |
| page vs markdown | commands that asked the internet | 2 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) |
| page vs markdown | fresh input tokens | 306,742 | 348,692 | +13.7% | +2.4% | +8.7% | +1.2% to +184.1% | 0 / 14 / 2 | 0.0001 | 0 | more fresh input tokens |
| page vs markdown | cached input tokens | 109,212 | 0 | -100.0% | -66.7% | -66.7% | -88.2% to -34.9% | 8 / 0 / 8 | 0.0078 | 0 | fewer cached input tokens |
| page vs markdown | output tokens | 6,663 | 2,246 | -66.3% | -65.9% | -59.4% | -72.3% to -39.6% | 15 / 1 / 0 | 0.0005 | 0 | fewer output tokens |
| page vs markdown | thinking tokens | 2,874 | 1,000 | -65.2% | -65.5% | -59.8% | -74.2% to -36.1% | 13 / 3 / 0 | 0.0213 | 0 | fewer thinking tokens |
| page vs html | cost in dollars | 2.0828 | 1.4172 | -32.0% | -28.5% | -31.8% | -41.5% to -24.6% | 16 / 0 / 0 | < 0.0001 | 0 | cheaper |
| page vs html | total time in ms | 47,170 | 39,350 | -16.6% | -13.9% | -15.1% | -21.7% to -8.2% | 13 / 3 / 0 | 0.0213 | 0 | not asked |
| page vs html | time waiting for the model in ms | 40,206 | 32,536 | -19.1% | -16.1% | -17.3% | -24.4% to -9.2% | 13 / 2 / 1 | 0.0074 | 0 | faster |
| page vs html | time waiting for the first token in ms | 19,370 | 17,597 | -9.2% | -7.3% | -8.4% | -15.3% to -3.5% | 12 / 3 / 1 | 0.0352 | 0 | not asked |
| page vs html | time of the model at work in ms | 20,946 | 15,033 | -28.2% | -33.1% | -25.4% | -35.3% to -10.8% | 12 / 3 / 1 | 0.0352 | 0 | not asked |
| page vs html | rest of the time in ms | 6,823 | 6,720 | -1.5% | -1.3% | -1.4% | -6.0% to +1.7% | 8 / 7 / 1 | 1.0000 | 0 | not asked |
| page vs html | requests | 16.6667 | 16 | -4.0% | 0.0% | -3.5% | -6.9% to +0.3% | 2 / 0 / 14 | 0.5000 | 0 | not proven |
| page vs html | reasoning calls | 9.6667 | 8.3333 | -13.8% | 0.0% | -9.1% | -35.8% to +18.1% | 5 / 4 / 7 | 1.0000 | 0 | not asked |
| page vs html | tokens from the cache in percent | 2.074 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) |
| page vs html | tokens from the cache after the first request in percent | no data | no data | no data | no data | no data | no data | no data | no data | 16 | no data |
| page vs html | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) |
| page vs html | facts kept in what the agent read in percent | no data | no data | no data | no data | no data | no data | no data | no data | 16 | no data |
| page vs html | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 0 | not asked |
| page vs html | wrong statements in the answer | no data | no data | no data | no data | no data | no data | no data | no data | 16 | no data |
| page vs html | time to the first answer in ms | 36,629 | 31,386 | -14.3% | -7.1% | -11.7% | -22.8% to -3.0% | 9 / 7 / 0 | 0.8036 | 0 | not asked |
| page vs html | time in tools in ms | 31.3333 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) |
| page vs html | steps | 16.6667 | 16 | -4.0% | 0.0% | -3.5% | -6.9% to +0.3% | 2 / 0 / 14 | 0.5000 | 0 | not asked |
| page vs html | tool calls | 0.6667 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) |
| page vs html | commands that asked the internet | 0.3333 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 16 jobs have any) |
| page vs html | fresh input tokens | 512,062 | 348,692 | -31.9% | -28.7% | -31.8% | -41.7% to -24.5% | 15 / 0 / 1 | 0.0001 | 0 | fewer fresh input tokens |
| page vs html | cached input tokens | 30,053 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) |
| page vs html | output tokens | 3,162 | 2,246 | -29.0% | -32.9% | -26.1% | -35.9% to -12.4% | 13 / 3 / 0 | 0.0213 | 0 | not proven |
| page vs html | thinking tokens | 1,274 | 1,000 | -21.5% | -2.8% | -6.2% | -30.0% to +22.2% | 8 / 7 / 1 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: markdown vs html

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| forms | cost in dollars | 16 | 16 | 2.0828 | 1.3044 | -37.4% | -34.6% | -45.5% to -26.5% | cheaper | not measured |
| forms | total time in ms | 16 | 16 | 47,170 | 76,275 | +61.7% | +50.3% | +15.9% to +97.7% | not asked | not measured |
| forms | time waiting for the model in ms | 16 | 16 | 40,206 | 69,228 | +72.2% | +57.3% | +17.3% to +112.9% | not proven | not measured |
| forms | time waiting for the first token in ms | 16 | 16 | 19,370 | 26,121 | +34.9% | +24.7% | -0.9% to +60.6% | not asked | not measured |
| forms | time of the model at work in ms | 16 | 16 | 20,946 | 43,133 | +105.9% | +82.4% | +24.6% to +173.8% | not asked | not measured |
| forms | rest of the time in ms | 16 | 16 | 6,823 | 6,747 | -1.1% | -1.2% | -5.4% to +3.1% | not asked | not measured |
| forms | requests | 16 | 16 | 16.6667 | 21.6667 | +30.0% | +23.5% | +5.6% to +53.2% | not proven | not measured |
| forms | reasoning calls | 16 | 16 | 9.6667 | 19.3333 | +100.0% | +103.9% | +46.7% to +216.1% | not asked | not measured |
| forms | tokens from the cache in percent | 16 | 16 | 2.074 | 14.62 | +605.0% | +119.9% | -5.6% to +450.8% | not asked | not measured |
| forms | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| forms | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| forms | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| forms | facts kept in the answer in percent | 16 | 16 | 100 | 64.58 | -35.4% | -51.2% | -78.6% to -18.6% | not asked | not measured |
| forms | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| forms | time to the first answer in ms | 16 | 16 | 36,629 | 62,388 | +70.3% | +55.8% | +20.3% to +104.1% | not asked | not measured |
| forms | time in tools in ms | 16 | 16 | 31.3333 | 275 | +777.7% | +121.2% | -4.4% to +453.1% | not proven | not measured |
| forms | steps | 16 | 16 | 16.6667 | 21.6667 | +30.0% | +23.5% | +5.6% to +53.2% | not asked | not measured |
| forms | tool calls | 16 | 16 | 0.6667 | 5.6667 | +750.0% | +120.0% | -5.7% to +451.3% | not proven | not measured |
| forms | commands that asked the internet | 16 | 16 | 0.3333 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 16 jobs have any) | not measured |
| forms | fresh input tokens | 16 | 16 | 512,062 | 306,742 | -40.1% | -37.4% | -48.1% to -30.1% | fewer fresh input tokens | not measured |
| forms | cached input tokens | 16 | 16 | 30,053 | 109,212 | +263.4% | +110.7% | +1.3% to +434.3% | not proven | not measured |
| forms | output tokens | 16 | 16 | 3,162 | 6,663 | +110.7% | +83.8% | +23.8% to +181.1% | not proven | not measured |
| forms | thinking tokens | 16 | 16 | 1,274 | 2,874 | +125.5% | +125.5% | +41.3% to +276.8% | more thinking tokens | not measured |

## By group: page vs markdown

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| forms | cost in dollars | 16 | 16 | 1.3044 | 1.4172 | +8.6% | +4.1% | -3.8% to +55.0% | not proven | not measured |
| forms | total time in ms | 16 | 16 | 76,275 | 39,350 | -48.4% | -43.4% | -55.6% to -27.8% | not asked | not measured |
| forms | time waiting for the model in ms | 16 | 16 | 69,228 | 32,536 | -53.0% | -47.2% | -59.8% to -30.4% | faster | not measured |
| forms | time waiting for the first token in ms | 16 | 16 | 26,121 | 17,597 | -32.6% | -26.1% | -43.3% to -9.8% | not asked | not measured |
| forms | time of the model at work in ms | 16 | 16 | 43,133 | 15,033 | -65.1% | -58.8% | -71.2% to -39.4% | not asked | not measured |
| forms | rest of the time in ms | 16 | 16 | 6,747 | 6,720 | -0.4% | -0.3% | -4.8% to +3.5% | not asked | not measured |
| forms | requests | 16 | 16 | 21.6667 | 16 | -26.2% | -21.9% | -36.7% to -10.0% | fewer requests | not measured |
| forms | reasoning calls | 16 | 16 | 19.3333 | 8.3333 | -56.9% | -55.3% | -71.1% to -30.3% | not asked | not measured |
| forms | tokens from the cache in percent | 16 | 16 | 14.62 | 0 | -100.0% | -66.7% | -88.2% to -34.9% | not asked | not measured |
| forms | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| forms | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| forms | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| forms | facts kept in the answer in percent | 16 | 16 | 64.58 | 100 | +54.8% | +104.8% | +22.9% to +366.3% | not asked | not measured |
| forms | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| forms | time to the first answer in ms | 16 | 16 | 62,388 | 31,386 | -49.7% | -43.0% | -56.4% to -26.6% | not asked | not measured |
| forms | time in tools in ms | 16 | 16 | 275 | 0 | -100.0% | -66.7% | -88.2% to -34.9% | faster | not measured |
| forms | steps | 16 | 16 | 21.6667 | 16 | -26.2% | -21.9% | -36.7% to -10.0% | not asked | not measured |
| forms | tool calls | 16 | 16 | 5.6667 | 0 | -100.0% | -66.7% | -88.2% to -34.9% | fewer tool calls | not measured |
| forms | commands that asked the internet | 16 | 16 | 2 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) | not measured |
| forms | fresh input tokens | 16 | 16 | 306,742 | 348,692 | +13.7% | +8.7% | +1.2% to +184.1% | more fresh input tokens | not measured |
| forms | cached input tokens | 16 | 16 | 109,212 | 0 | -100.0% | -66.7% | -88.2% to -34.9% | fewer cached input tokens | not measured |
| forms | output tokens | 16 | 16 | 6,663 | 2,246 | -66.3% | -59.4% | -72.3% to -39.6% | fewer output tokens | not measured |
| forms | thinking tokens | 16 | 16 | 2,874 | 1,000 | -65.2% | -59.8% | -74.2% to -36.1% | fewer thinking tokens | not measured |

## By group: page vs html

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| forms | cost in dollars | 16 | 16 | 2.0828 | 1.4172 | -32.0% | -31.8% | -41.5% to -24.6% | cheaper | not measured |
| forms | total time in ms | 16 | 16 | 47,170 | 39,350 | -16.6% | -15.1% | -21.7% to -8.2% | not asked | not measured |
| forms | time waiting for the model in ms | 16 | 16 | 40,206 | 32,536 | -19.1% | -17.3% | -24.4% to -9.2% | faster | not measured |
| forms | time waiting for the first token in ms | 16 | 16 | 19,370 | 17,597 | -9.2% | -8.4% | -15.3% to -3.5% | not asked | not measured |
| forms | time of the model at work in ms | 16 | 16 | 20,946 | 15,033 | -28.2% | -25.4% | -35.3% to -10.8% | not asked | not measured |
| forms | rest of the time in ms | 16 | 16 | 6,823 | 6,720 | -1.5% | -1.4% | -6.0% to +1.7% | not asked | not measured |
| forms | requests | 16 | 16 | 16.6667 | 16 | -4.0% | -3.5% | -6.9% to +0.3% | not proven | not measured |
| forms | reasoning calls | 16 | 16 | 9.6667 | 8.3333 | -13.8% | -9.1% | -35.8% to +18.1% | not asked | not measured |
| forms | tokens from the cache in percent | 16 | 16 | 2.074 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) | not measured |
| forms | tokens from the cache after the first request in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| forms | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| forms | facts kept in what the agent read in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| forms | facts kept in the answer in percent | 16 | 16 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| forms | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| forms | time to the first answer in ms | 16 | 16 | 36,629 | 31,386 | -14.3% | -11.7% | -22.8% to -3.0% | not asked | not measured |
| forms | time in tools in ms | 16 | 16 | 31.3333 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) | not measured |
| forms | steps | 16 | 16 | 16.6667 | 16 | -4.0% | -3.5% | -6.9% to +0.3% | not asked | not measured |
| forms | tool calls | 16 | 16 | 0.6667 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) | not measured |
| forms | commands that asked the internet | 16 | 16 | 0.3333 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 16 jobs have any) | not measured |
| forms | fresh input tokens | 16 | 16 | 512,062 | 348,692 | -31.9% | -31.8% | -41.7% to -24.5% | fewer fresh input tokens | not measured |
| forms | cached input tokens | 16 | 16 | 30,053 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) | not measured |
| forms | output tokens | 16 | 16 | 3,162 | 2,246 | -29.0% | -26.1% | -35.9% to -12.4% | fewer output tokens | not measured |
| forms | thinking tokens | 16 | 16 | 1,274 | 1,000 | -21.5% | -6.2% | -30.0% to +22.2% | not proven | not measured |

## Every item: cost in dollars

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 0.208327 | 0.0743693 | 0.077444 |
| `saved-adminlte` | 0.157658 | 0.084674 | 0.086306 |
| `saved-arfa` | 0.0959933 | 0.074944 | 0.0744027 |
| `saved-atrana` | 0.0934713 | 0.0759533 | 0.0832573 |
| `saved-azzara` | 0.11674 | 0.082464 | 0.0849391 |
| `saved-bootflat` | 0.14933 | 0.0880373 | 0.0820168 |
| `saved-coreui` | 0.221132 | 0.217131 | 0.0837507 |
| `saved-deskapp` | 0.113402 | 0.0814607 | 0.092913 |
| `saved-label` | 0.109167 | 0.078596 | 0.0802435 |
| `saved-sb-admin` | 0.102887 | 0.0768987 | 0.0781033 |
| `saved-shards` | 0.124108 | 0.08078 | 0.0763867 |
| `saved-sleek` | 0.157649 | 0.0893493 | 0.0922579 |
| `saved-sneat` | 0.133393 | 0.0830293 | 0.0811707 |
| `saved-spur` | 0.093038 | 0.0750527 | 0.0750773 |
| `saved-startmin` | 0.095934 | 0.0758293 | 0.0794189 |
| `saved-voler` | 0.110577 | 0.078596 | 0.0767447 |

## Every item: total time in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 2,763 | 2,515 | 5,445 |
| `saved-adminlte` | 4,211 | 3,245 | 5,598 |
| `saved-arfa` | 2,525 | 2,174 | 2,337 |
| `saved-atrana` | 2,156 | 1,898 | 6,730 |
| `saved-azzara` | 2,491 | 2,732 | 6,985 |
| `saved-bootflat` | 3,200 | 2,289 | 3,867 |
| `saved-coreui` | 4,502 | 2,899 | 3,353 |
| `saved-deskapp` | 2,635 | 2,025 | 8,929 |
| `saved-label` | 4,371 | 3,058 | 5,431 |
| `saved-sb-admin` | 2,504 | 2,157 | 4,656 |
| `saved-shards` | 3,396 | 2,685 | 2,554 |
| `saved-sleek` | 2,695 | 2,383 | 5,341 |
| `saved-sneat` | 2,642 | 2,693 | 2,564 |
| `saved-spur` | 2,358 | 1,973 | 3,996 |
| `saved-startmin` | 2,262 | 2,336 | 5,961 |
| `saved-voler` | 2,460 | 2,288 | 2,528 |

## Every item: time waiting for the model in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 2,248 | 2,100 | 5,028 |
| `saved-adminlte` | 3,764 | 2,798 | 5,159 |
| `saved-arfa` | 2,091 | 1,747 | 1,910 |
| `saved-atrana` | 1,727 | 1,476 | 6,263 |
| `saved-azzara` | 2,081 | 2,316 | 6,509 |
| `saved-bootflat` | 2,737 | 1,863 | 3,350 |
| `saved-coreui` | 4,023 | 2,460 | 2,932 |
| `saved-deskapp` | 2,215 | 1,613 | 8,400 |
| `saved-label` | 3,953 | 2,619 | 5,022 |
| `saved-sb-admin` | 2,084 | 1,757 | 4,245 |
| `saved-shards` | 2,978 | 2,238 | 2,111 |
| `saved-sleek` | 2,271 | 1,952 | 4,918 |
| `saved-sneat` | 2,237 | 2,258 | 2,159 |
| `saved-spur` | 1,912 | 1,515 | 3,579 |
| `saved-startmin` | 1,840 | 1,935 | 5,528 |
| `saved-voler` | 2,046 | 1,888 | 2,115 |

## Every item: time waiting for the first token in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 1,218 | 1,069 | 1,268 |
| `saved-adminlte` | 1,063 | 1,010 | 1,577 |
| `saved-arfa` | 1,156 | 1,117 | 1,079 |
| `saved-atrana` | 1,032 | 927.333 | 2,616 |
| `saved-azzara` | 1,187 | 1,183 | 2,321 |
| `saved-bootflat` | 1,440 | 1,200 | 1,768 |
| `saved-coreui` | 1,876 | 1,275 | 979.333 |
| `saved-deskapp` | 1,288 | 1,011 | 3,592 |
| `saved-label` | 1,180 | 1,231 | 1,998 |
| `saved-sb-admin` | 1,115 | 1,186 | 1,160 |
| `saved-shards` | 1,278 | 1,174 | 1,030 |
| `saved-sleek` | 1,192 | 1,115 | 1,479 |
| `saved-sneat` | 1,219 | 1,090 | 1,106 |
| `saved-spur` | 1,109 | 986.667 | 945 |
| `saved-startmin` | 990.333 | 1,026 | 2,031 |
| `saved-voler` | 1,027 | 995 | 1,173 |

## Every item: time of the model at work in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 1,040 | 1,035 | 3,766 |
| `saved-adminlte` | 2,715 | 1,794 | 3,589 |
| `saved-arfa` | 943 | 638 | 836 |
| `saved-atrana` | 703.667 | 554.333 | 3,648 |
| `saved-azzara` | 900.667 | 1,137 | 4,185 |
| `saved-bootflat` | 1,309 | 670.667 | 1,586 |
| `saved-coreui` | 2,158 | 1,198 | 1,961 |
| `saved-deskapp` | 934 | 608.667 | 4,807 |
| `saved-label` | 2,774 | 1,391 | 3,011 |
| `saved-sb-admin` | 961.667 | 574.333 | 3,089 |
| `saved-shards` | 1,707 | 1,071 | 1,089 |
| `saved-sleek` | 1,092 | 842.333 | 3,442 |
| `saved-sneat` | 1,026 | 1,171 | 1,057 |
| `saved-spur` | 810.667 | 535.333 | 2,639 |
| `saved-startmin` | 855 | 914 | 3,479 |
| `saved-voler` | 1,017 | 897 | 948.667 |

## Every item: rest of the time in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 505 | 410.333 | 411.667 |
| `saved-adminlte` | 433.667 | 441 | 422.667 |
| `saved-arfa` | 425.667 | 418.667 | 421.333 |
| `saved-atrana` | 420.333 | 416.667 | 428.333 |
| `saved-azzara` | 404 | 411.667 | 454.333 |
| `saved-bootflat` | 442 | 418.333 | 503.667 |
| `saved-coreui` | 445 | 426 | 413.333 |
| `saved-deskapp` | 413.333 | 405.667 | 436.333 |
| `saved-label` | 416.667 | 435.333 | 387.667 |
| `saved-sb-admin` | 427 | 396.333 | 406.667 |
| `saved-shards` | 410.667 | 440 | 434.667 |
| `saved-sleek` | 411 | 425.333 | 401 |
| `saved-sneat` | 397.333 | 431.667 | 400.667 |
| `saved-spur` | 439 | 451.333 | 411.333 |
| `saved-startmin` | 416.333 | 395.667 | 406.667 |
| `saved-voler` | 416 | 396 | 406.333 |

## Every item: requests

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 1 | 1 | 1 |
| `saved-adminlte` | 1 | 1 | 1.33333 |
| `saved-arfa` | 1 | 1 | 1 |
| `saved-atrana` | 1 | 1 | 2 |
| `saved-azzara` | 1 | 1 | 1.66667 |
| `saved-bootflat` | 1.33333 | 1 | 1.33333 |
| `saved-coreui` | 1.33333 | 1 | 1 |
| `saved-deskapp` | 1 | 1 | 2.66667 |
| `saved-label` | 1 | 1 | 1.66667 |
| `saved-sb-admin` | 1 | 1 | 1 |
| `saved-shards` | 1 | 1 | 1 |
| `saved-sleek` | 1 | 1 | 1.33333 |
| `saved-sneat` | 1 | 1 | 1 |
| `saved-spur` | 1 | 1 | 1 |
| `saved-startmin` | 1 | 1 | 1.66667 |
| `saved-voler` | 1 | 1 | 1 |

## Every item: reasoning calls

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 0.333333 | 0.333333 | 1 |
| `saved-adminlte` | 1 | 0.666667 | 1.33333 |
| `saved-arfa` | 0.333333 | 0.333333 | 0.666667 |
| `saved-atrana` | 0.666667 | 0.666667 | 1.66667 |
| `saved-azzara` | 0.333333 | 0.333333 | 1.66667 |
| `saved-bootflat` | 1 | 0.333333 | 1.33333 |
| `saved-coreui` | 1.33333 | 0.333333 | 1 |
| `saved-deskapp` | 0.666667 | 0.333333 | 2.33333 |
| `saved-label` | 1 | 0.666667 | 1.33333 |
| `saved-sb-admin` | 0.333333 | 0.666667 | 1 |
| `saved-shards` | 0.666667 | 0.666667 | 1 |
| `saved-sleek` | 0.666667 | 1 | 1.33333 |
| `saved-sneat` | 0.333333 | 0.666667 | 0.333333 |
| `saved-spur` | 0 | 0 | 1 |
| `saved-startmin` | 0.333333 | 0.333333 | 1.66667 |
| `saved-voler` | 0.666667 | 1 | 0.666667 |

## Every item: tokens from the cache in percent

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 0 | 0 | 0 |
| `saved-adminlte` | 0 | 0 | 16.5254 |
| `saved-arfa` | 0 | 0 | 0 |
| `saved-atrana` | 0 | 0 | 38.5525 |
| `saved-azzara` | 0 | 0 | 32.9466 |
| `saved-bootflat` | 16.5973 | 0 | 16.5088 |
| `saved-coreui` | 16.5795 | 0 | 0 |
| `saved-deskapp` | 0 | 0 | 46.7896 |
| `saved-label` | 0 | 0 | 33.0584 |
| `saved-sb-admin` | 0 | 0 | 0 |
| `saved-shards` | 0 | 0 | 0 |
| `saved-sleek` | 0 | 0 | 16.4868 |
| `saved-sneat` | 0 | 0 | 0 |
| `saved-spur` | 0 | 0 | 0 |
| `saved-startmin` | 0 | 0 | 33.038 |
| `saved-voler` | 0 | 0 | 0 |

## Every item: tokens from the cache after the first request in percent

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | no data | no data | no data |
| `saved-adminlte` | no data | no data | no data |
| `saved-arfa` | no data | no data | no data |
| `saved-atrana` | no data | no data | no data |
| `saved-azzara` | no data | no data | no data |
| `saved-bootflat` | no data | no data | no data |
| `saved-coreui` | no data | no data | no data |
| `saved-deskapp` | no data | no data | no data |
| `saved-label` | no data | no data | no data |
| `saved-sb-admin` | no data | no data | no data |
| `saved-shards` | no data | no data | no data |
| `saved-sleek` | no data | no data | no data |
| `saved-sneat` | no data | no data | no data |
| `saved-spur` | no data | no data | no data |
| `saved-startmin` | no data | no data | no data |
| `saved-voler` | no data | no data | no data |

## Every item: cache breaks

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 0 | 0 | 0 |
| `saved-adminlte` | 0 | 0 | 0 |
| `saved-arfa` | 0 | 0 | 0 |
| `saved-atrana` | 0 | 0 | 0 |
| `saved-azzara` | 0 | 0 | 0 |
| `saved-bootflat` | 0 | 0 | 0 |
| `saved-coreui` | 0 | 0 | 0 |
| `saved-deskapp` | 0 | 0 | 0 |
| `saved-label` | 0 | 0 | 0 |
| `saved-sb-admin` | 0 | 0 | 0 |
| `saved-shards` | 0 | 0 | 0 |
| `saved-sleek` | 0 | 0 | 0 |
| `saved-sneat` | 0 | 0 | 0 |
| `saved-spur` | 0 | 0 | 0 |
| `saved-startmin` | 0 | 0 | 0 |
| `saved-voler` | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | no data | no data | no data |
| `saved-adminlte` | no data | no data | no data |
| `saved-arfa` | no data | no data | no data |
| `saved-atrana` | no data | no data | no data |
| `saved-azzara` | no data | no data | no data |
| `saved-bootflat` | no data | no data | no data |
| `saved-coreui` | no data | no data | no data |
| `saved-deskapp` | no data | no data | no data |
| `saved-label` | no data | no data | no data |
| `saved-sb-admin` | no data | no data | no data |
| `saved-shards` | no data | no data | no data |
| `saved-sleek` | no data | no data | no data |
| `saved-sneat` | no data | no data | no data |
| `saved-spur` | no data | no data | no data |
| `saved-startmin` | no data | no data | no data |
| `saved-voler` | no data | no data | no data |

## Every item: facts kept in the answer in percent

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 100 | 100 | 0 |
| `saved-adminlte` | 100 | 100 | 100 |
| `saved-arfa` | 100 | 100 | 100 |
| `saved-atrana` | 100 | 100 | 0 |
| `saved-azzara` | 100 | 100 | 0 |
| `saved-bootflat` | 100 | 100 | 100 |
| `saved-coreui` | 100 | 100 | 100 |
| `saved-deskapp` | 100 | 100 | 0 |
| `saved-label` | 100 | 100 | 100 |
| `saved-sb-admin` | 100 | 100 | 100 |
| `saved-shards` | 100 | 100 | 100 |
| `saved-sleek` | 100 | 100 | 33.3333 |
| `saved-sneat` | 100 | 100 | 100 |
| `saved-spur` | 100 | 100 | 100 |
| `saved-startmin` | 100 | 100 | 0 |
| `saved-voler` | 100 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | no data | no data | no data |
| `saved-adminlte` | no data | no data | no data |
| `saved-arfa` | no data | no data | no data |
| `saved-atrana` | no data | no data | no data |
| `saved-azzara` | no data | no data | no data |
| `saved-bootflat` | no data | no data | no data |
| `saved-coreui` | no data | no data | no data |
| `saved-deskapp` | no data | no data | no data |
| `saved-label` | no data | no data | no data |
| `saved-sb-admin` | no data | no data | no data |
| `saved-shards` | no data | no data | no data |
| `saved-sleek` | no data | no data | no data |
| `saved-sneat` | no data | no data | no data |
| `saved-spur` | no data | no data | no data |
| `saved-startmin` | no data | no data | no data |
| `saved-voler` | no data | no data | no data |

## Every item: time to the first answer in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 2,057 | 1,834 | 3,373 |
| `saved-adminlte` | 2,850 | 2,269 | 4,469 |
| `saved-arfa` | 1,722 | 1,748 | 1,857 |
| `saved-atrana` | 1,955 | 1,679 | 4,617 |
| `saved-azzara` | 1,943 | 2,069 | 6,636 |
| `saved-bootflat` | 2,883 | 1,960 | 3,677 |
| `saved-coreui` | 4,216 | 2,471 | 2,760 |
| `saved-deskapp` | 2,245 | 1,632 | 8,308 |
| `saved-label` | 3,371 | 2,214 | 4,993 |
| `saved-sb-admin` | 1,720 | 1,903 | 2,965 |
| `saved-shards` | 2,424 | 2,270 | 2,099 |
| `saved-sleek` | 2,080 | 2,105 | 4,357 |
| `saved-sneat` | 1,908 | 1,968 | 1,811 |
| `saved-spur` | 1,539 | 1,420 | 2,534 |
| `saved-startmin` | 1,777 | 1,817 | 5,742 |
| `saved-voler` | 1,939 | 2,029 | 2,192 |

## Every item: time in tools in ms

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 0 | 0 | 0 |
| `saved-adminlte` | 0 | 0 | 10.3333 |
| `saved-arfa` | 0 | 0 | 0 |
| `saved-atrana` | 0 | 0 | 38.6667 |
| `saved-azzara` | 0 | 0 | 25 |
| `saved-bootflat` | 8.33333 | 0 | 9 |
| `saved-coreui` | 23 | 0 | 0 |
| `saved-deskapp` | 0 | 0 | 93.6667 |
| `saved-label` | 0 | 0 | 34.3333 |
| `saved-sb-admin` | 0 | 0 | 0 |
| `saved-shards` | 0 | 0 | 0 |
| `saved-sleek` | 0 | 0 | 19 |
| `saved-sneat` | 0 | 0 | 0 |
| `saved-spur` | 0 | 0 | 0 |
| `saved-startmin` | 0 | 0 | 45 |
| `saved-voler` | 0 | 0 | 0 |

## Every item: steps

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 1 | 1 | 1 |
| `saved-adminlte` | 1 | 1 | 1.33333 |
| `saved-arfa` | 1 | 1 | 1 |
| `saved-atrana` | 1 | 1 | 2 |
| `saved-azzara` | 1 | 1 | 1.66667 |
| `saved-bootflat` | 1.33333 | 1 | 1.33333 |
| `saved-coreui` | 1.33333 | 1 | 1 |
| `saved-deskapp` | 1 | 1 | 2.66667 |
| `saved-label` | 1 | 1 | 1.66667 |
| `saved-sb-admin` | 1 | 1 | 1 |
| `saved-shards` | 1 | 1 | 1 |
| `saved-sleek` | 1 | 1 | 1.33333 |
| `saved-sneat` | 1 | 1 | 1 |
| `saved-spur` | 1 | 1 | 1 |
| `saved-startmin` | 1 | 1 | 1.66667 |
| `saved-voler` | 1 | 1 | 1 |

## Every item: tool calls

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 0 | 0 | 0 |
| `saved-adminlte` | 0 | 0 | 0.333333 |
| `saved-arfa` | 0 | 0 | 0 |
| `saved-atrana` | 0 | 0 | 1 |
| `saved-azzara` | 0 | 0 | 0.666667 |
| `saved-bootflat` | 0.333333 | 0 | 0.333333 |
| `saved-coreui` | 0.333333 | 0 | 0 |
| `saved-deskapp` | 0 | 0 | 1.66667 |
| `saved-label` | 0 | 0 | 0.666667 |
| `saved-sb-admin` | 0 | 0 | 0 |
| `saved-shards` | 0 | 0 | 0 |
| `saved-sleek` | 0 | 0 | 0.333333 |
| `saved-sneat` | 0 | 0 | 0 |
| `saved-spur` | 0 | 0 | 0 |
| `saved-startmin` | 0 | 0 | 0.666667 |
| `saved-voler` | 0 | 0 | 0 |

## Every item: commands that asked the internet

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 0 | 0 | 0 |
| `saved-adminlte` | 0 | 0 | 0 |
| `saved-arfa` | 0 | 0 | 0 |
| `saved-atrana` | 0 | 0 | 0 |
| `saved-azzara` | 0 | 0 | 0 |
| `saved-bootflat` | 0 | 0 | 0 |
| `saved-coreui` | 0.333333 | 0 | 0 |
| `saved-deskapp` | 0 | 0 | 1.66667 |
| `saved-label` | 0 | 0 | 0 |
| `saved-sb-admin` | 0 | 0 | 0 |
| `saved-shards` | 0 | 0 | 0 |
| `saved-sleek` | 0 | 0 | 0.333333 |
| `saved-sneat` | 0 | 0 | 0 |
| `saved-spur` | 0 | 0 | 0 |
| `saved-startmin` | 0 | 0 | 0 |
| `saved-voler` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 51,706 | 18,205 | 17,992 |
| `saved-adminlte` | 38,380 | 20,509 | 20,047 |
| `saved-arfa` | 23,646 | 18,502 | 18,285 |
| `saved-atrana` | 23,105 | 18,803 | 18,910 |
| `saved-azzara` | 28,876 | 20,232 | 19,273 |
| `saved-bootflat` | 36,477 | 21,767 | 19,741 |
| `saved-coreui` | 53,994 | 53,806 | 20,245 |
| `saved-deskapp` | 28,004 | 20,132 | 20,299 |
| `saved-label` | 26,280 | 19,098 | 18,530 |
| `saved-sb-admin` | 25,391 | 19,004 | 18,396 |
| `saved-shards` | 30,358 | 19,786 | 18,671 |
| `saved-sleek` | 39,008 | 22,018 | 21,563 |
| `saved-sneat` | 32,943 | 20,302 | 19,904 |
| `saved-spur` | 22,953 | 18,560 | 17,782 |
| `saved-startmin` | 23,674 | 18,667 | 18,274 |
| `saved-voler` | 27,268 | 19,302 | 18,830 |

## Every item: cached input tokens

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 0 | 0 | 0 |
| `saved-adminlte` | 0 | 0 | 6,647 |
| `saved-arfa` | 0 | 0 | 0 |
| `saved-atrana` | 0 | 0 | 18,686 |
| `saved-azzara` | 0 | 0 | 12,651 |
| `saved-bootflat` | 12,121 | 0 | 6,534 |
| `saved-coreui` | 17,932 | 0 | 0 |
| `saved-deskapp` | 0 | 0 | 33,297 |
| `saved-label` | 0 | 0 | 12,222 |
| `saved-sb-admin` | 0 | 0 | 0 |
| `saved-shards` | 0 | 0 | 0 |
| `saved-sleek` | 0 | 0 | 7,132 |
| `saved-sneat` | 0 | 0 | 0 |
| `saved-spur` | 0 | 0 | 0 |
| `saved-startmin` | 0 | 0 | 12,042 |
| `saved-voler` | 0 | 0 | 0 |

## Every item: output tokens

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 150.667 | 155.333 | 548 |
| `saved-adminlte` | 414.333 | 264.333 | 546 |
| `saved-arfa` | 141.333 | 94 | 126.667 |
| `saved-atrana` | 105.667 | 74.6667 | 575.667 |
| `saved-azzara` | 124 | 154 | 659 |
| `saved-bootflat` | 221.667 | 97.3333 | 240.333 |
| `saved-coreui` | 336.667 | 191 | 277.333 |
| `saved-deskapp` | 139 | 93.6667 | 839.667 |
| `saved-label` | 405 | 220.667 | 490.667 |
| `saved-sb-admin` | 132.667 | 88.6667 | 452.333 |
| `saved-shards` | 268 | 164 | 170.667 |
| `saved-sleek` | 162 | 128 | 529.667 |
| `saved-sneat` | 162.667 | 182.667 | 156 |
| `saved-spur` | 123 | 81.6667 | 395.333 |
| `saved-startmin` | 124.333 | 116.667 | 512.667 |
| `saved-voler` | 151 | 139.333 | 143 |

## Every item: thinking tokens

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 48 | 45.3333 | 231 |
| `saved-adminlte` | 195.667 | 114 | 233.667 |
| `saved-arfa` | 16.3333 | 26.6667 | 52 |
| `saved-atrana` | 70.6667 | 45.6667 | 179 |
| `saved-azzara` | 34.6667 | 67.3333 | 354 |
| `saved-bootflat` | 72 | 48.6667 | 127 |
| `saved-coreui` | 172.667 | 80 | 187.667 |
| `saved-deskapp` | 76 | 37.3333 | 300.667 |
| `saved-label` | 224.667 | 80.3333 | 119 |
| `saved-sb-admin` | 31.3333 | 56.6667 | 183.333 |
| `saved-shards` | 106 | 99 | 97.6667 |
| `saved-sleek` | 63.3333 | 76 | 267 |
| `saved-sneat` | 41.6667 | 67.6667 | 41 |
| `saved-spur` | 0 | 0 | 166.667 |
| `saved-startmin` | 48 | 56.3333 | 246 |
| `saved-voler` | 73.3333 | 99.3333 | 88 |

## Every item: right answer

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-adminlte` | 3 of 3 | 3 of 3 | 2 of 3 |
| `saved-arfa` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-atrana` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-azzara` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-bootflat` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-coreui` | 3 of 3 | 2 of 3 | 3 of 3 |
| `saved-deskapp` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-label` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-sb-admin` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-shards` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-sleek` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-sneat` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-spur` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-startmin` | 3 of 3 | 2 of 3 | 0 of 3 |
| `saved-voler` | 3 of 3 | 3 of 3 | 3 of 3 |

## Every item: answer names the fact

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-adminlte` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-arfa` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-atrana` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-azzara` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-bootflat` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-coreui` | 3 of 3 | 2 of 3 | 3 of 3 |
| `saved-deskapp` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-label` | 2 of 3 | 2 of 3 | 2 of 3 |
| `saved-sb-admin` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-shards` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-sleek` | 3 of 3 | 3 of 3 | 1 of 3 |
| `saved-sneat` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-spur` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-startmin` | 3 of 3 | 3 of 3 | 0 of 3 |
| `saved-voler` | 3 of 3 | 3 of 3 | 3 of 3 |

## Every item: nothing false beside the answer

| Item | html | page | markdown |
|---|---|---|---|
| `saved-admin-one` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-adminlte` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-arfa` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-atrana` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-azzara` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-bootflat` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-coreui` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-deskapp` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-label` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-sb-admin` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-shards` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-sleek` | 2 of 3 | 3 of 3 | 3 of 3 |
| `saved-sneat` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-spur` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-startmin` | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-voler` | 3 of 3 | 3 of 3 | 3 of 3 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
