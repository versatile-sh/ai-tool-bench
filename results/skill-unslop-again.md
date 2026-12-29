# Rewriting texts that a model wrote, with the skill unslop or with one plain sentence, in 24 new texts

**The idea.** Give the agent a text that a model wrote and ask for a better one in two ways at the same moment: with one plain sentence after the request, and with the skill unslop, which the person starts by its name.

**Question.** Does it cost more or less to rewrite a text with the skill unslop than with one plain sentence, and do as many texts come out right?

## How this test is built

|  |  |
|---|---|
| **Test** | Skills for agents |
| **Jobs** | 24 letters, notices, reports and pages about software, each in three wordings |
| **Why each item counts on its own** | each item is another text about another subject |
| **Runs** | 3 per job and side, 144 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A text is right when every fact is still there, nothing was added, and at least half of the overused words are gone. |
| **Who judges** | a program without a model: it looks for every fact of the old text in the new one, and for names and numbers that are new, and it counts the words of a published list of words that models use too often |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twenty-four short texts in English with invented people and places, each asked in three wordings, with one agent, one model and one effort. A model wrote the texts for this test from lists of facts. Nobody judged whether a text has a voice or whether a reader likes it. The facts are above all the numbers, dates, names and commands of a text. The program looks for each one in several ways of saying it, and it can miss one that is said in an unusual way; then the text is not right, on every side by the same rule. No reader looks at that. The skill is compared with one plain sentence and not with the request alone. It is one of many in a plugin, and only its own file was installed. Version tested: the file of commit 200f83121db3. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | overused words left in percent | overused words left in percent, typical change | facts kept and nothing added in percent | facts kept and nothing added in percent, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | requests | requests, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | overused words taken out, whatever was lost, in percent | overused words taken out, whatever was lost, in percent, typical change | dashes, emoji and other marks taken out in percent | dashes, emoji and other marks taken out in percent, typical change | total time in ms | total time in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | time in tools in ms | time in tools in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | time to the first answer in ms | time to the first answer in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| plain-sentence (the reference) | right answer: 56 of 72 (77.8%, interval 66.9% to 85.8%) | 2.1739 | the reference | 24.42 | the reference | 98.67 | the reference | 216,092 | the reference | 74.6667 | the reference | 455,730 | the reference | 904,470 | the reference | 26,082 | the reference | 7,974 | the reference | 96.12 | the reference | 91.74 | the reference | 227,422 | the reference | 83,834 | the reference | 132,053 | the reference | 1,092 | the reference | 10,443 | the reference | 226,926 | the reference | 74.6667 | the reference | 51.3333 | the reference | 0 | the reference | 37.3333 | the reference | 66.21 | the reference | 96.1 | the reference | 0 | the reference |
| unslop | right answer: 59 of 72 (81.9%, interval 71.5% to 89.1%) | 2.2655 | +4.2% (+3.3% to +5.2%) | 17.12 | -24.9% (-50.4% to +9.4%) | 98.62 | -0.1% (-0.8% to +0.5%) | 213,245 | -1.4% (-5.6% to +2.5%) | 74.6667 | 0.0% (-3.5% to +3.7%) | 479,558 | +5.2% (+4.9% to +5.6%) | 954,802 | +5.4% (-0.1% to +11.4%) | 25,210 | -3.5% (-7.9% to +0.6%) | 7,614 | -5.1% (-15.4% to +5.0%) | 96.58 | +0.5% (-0.4% to +1.9%) | 98.55 | +8.6% (+2.5% to +29.4%) | 224,213 | -1.5% (-5.4% to +2.3%) | 81,490 | -2.7% (-9.2% to +3.7%) | 131,523 | -0.9% (-9.5% to +7.2%) | 998.333 | -6.5% (-17.7% to +4.6%) | 10,201 | -2.1% (-6.0% to +1.0%) | 223,728 | -1.5% (-5.4% to +2.3%) | 74.6667 | 0.0% (-3.5% to +3.7%) | 52 | +1.3% (-4.4% to +7.9%) | 0 | none in most jobs | 38.6667 | +4.2% (-9.3% to +24.5%) | 66.28 | +0.1% (-1.4% to +1.6%) | 96.27 | +0.2% (0.0% to +0.4%) | 0 | none in most jobs |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, plain-sentence. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### unslop vs plain-sentence

**Thesis.** Rewriting a text costs another amount with the skill than with one plain sentence.

**Verdict: more expensive in most of the examples that changed (2 did not).**

**Use of the tool.** 72 of 72 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- right answer: 59 of 72 (81.9%, interval 71.5% to 89.1%), against 56 of 72 (77.8%, interval 66.9% to 85.8%); difference +4.2 points, 95% interval -5.4 to +13.7: held on these jobs; the largest loss in one project: allotment-rules, 3 of 3 right with plain-sentence and 2 of 3 with unslop

**Evidence for the thesis**

- quality, right answer: held on these jobs

**Evidence against it, or that weakens it**

- cost in dollars: typically +4.2%; 95% interval: +3.3% to +5.2%
- better in 0 items, worse in 22, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 22 items at least this unevenly with probability < 0.0001

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 24 of 24 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +3.3%).

**What this test could have seen on cost in dollars:** a real change of -2.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| unslop vs plain-sentence | right answer | 56 of 72 (77.8%, interval 66.9% to 85.8%) | 59 of 72 (81.9%, interval 71.5% to 89.1%) | +4.2 points, 95% interval -5.4 to +13.7 | 5 / 3 / 16 | 0.5078 | **held on these jobs** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| unslop vs plain-sentence | cost in dollars | 2.1739 | 2.2655 | +4.2% | +3.9% | +4.2% | +3.3% to +5.2% | 0 / 22 / 2 | < 0.0001 | 0 | more expensive |
| unslop vs plain-sentence | overused words left in percent | 24.42 | 17.12 | -29.9% | 0.0% | -24.9% | -50.4% to +9.4% | 11 / 5 / 8 | 0.2101 | 0 | not asked |
| unslop vs plain-sentence | facts kept and nothing added in percent | 98.67 | 98.62 | -0.1% | 0.0% | -0.1% | -0.8% to +0.5% | 5 / 4 / 15 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | time waiting for the model in ms | 216,092 | 213,245 | -1.3% | -0.8% | -1.4% | -5.6% to +2.5% | 12 / 11 / 1 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | requests | 74.6667 | 74.6667 | 0.0% | 0.0% | 0.0% | -3.5% to +3.7% | 5 / 5 / 14 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | fresh input tokens | 455,730 | 479,558 | +5.2% | +5.2% | +5.2% | +4.9% to +5.6% | 0 / 24 / 0 | < 0.0001 | 0 | not asked |
| unslop vs plain-sentence | cached input tokens | 904,470 | 954,802 | +5.6% | +5.7% | +5.4% | -0.1% to +11.4% | 5 / 19 / 0 | 0.0066 | 0 | not asked |
| unslop vs plain-sentence | output tokens | 26,082 | 25,210 | -3.3% | -3.4% | -3.5% | -7.9% to +0.6% | 14 / 8 / 2 | 0.2863 | 0 | not asked |
| unslop vs plain-sentence | thinking tokens | 7,974 | 7,614 | -4.5% | -3.4% | -5.1% | -15.4% to +5.0% | 13 / 11 / 0 | 0.8388 | 0 | not asked |
| unslop vs plain-sentence | overused words taken out, whatever was lost, in percent | 96.12 | 96.58 | +0.5% | 0.0% | +0.5% | -0.4% to +1.9% | 6 / 4 / 14 | 0.7539 | 0 | not asked |
| unslop vs plain-sentence | dashes, emoji and other marks taken out in percent | 91.74 | 98.55 | +7.4% | 0.0% | +8.6% | +2.5% to +29.4% | 6 / 0 / 17 | 0.0312 | 1 | not asked |
| unslop vs plain-sentence | total time in ms | 227,422 | 224,213 | -1.4% | -0.7% | -1.5% | -5.4% to +2.3% | 12 / 11 / 1 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | time waiting for the first token in ms | 83,834 | 81,490 | -2.8% | -0.8% | -2.7% | -9.2% to +3.7% | 12 / 10 / 2 | 0.8318 | 0 | not asked |
| unslop vs plain-sentence | time of the model at work in ms | 132,053 | 131,523 | -0.4% | +1.8% | -0.9% | -9.5% to +7.2% | 10 / 13 / 1 | 0.6776 | 0 | not asked |
| unslop vs plain-sentence | time in tools in ms | 1,092 | 998.333 | -8.6% | -5.4% | -6.5% | -17.7% to +4.6% | 14 / 8 / 2 | 0.2863 | 0 | not asked |
| unslop vs plain-sentence | rest of the time in ms | 10,443 | 10,201 | -2.3% | -0.5% | -2.1% | -6.0% to +1.0% | 12 / 8 / 4 | 0.5034 | 0 | not asked |
| unslop vs plain-sentence | time to the first answer in ms | 226,926 | 223,728 | -1.4% | -0.7% | -1.5% | -5.4% to +2.3% | 12 / 11 / 1 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | steps | 74.6667 | 74.6667 | 0.0% | 0.0% | 0.0% | -3.5% to +3.7% | 5 / 5 / 14 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | tool calls | 51.3333 | 52 | +1.3% | 0.0% | +1.3% | -4.4% to +7.9% | 6 / 7 / 11 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | commands that asked the internet | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) |
| unslop vs plain-sentence | reasoning calls | 37.3333 | 38.6667 | +3.6% | 0.0% | +4.2% | -9.3% to +24.5% | 10 / 8 / 6 | 0.8145 | 0 | not asked |
| unslop vs plain-sentence | tokens from the cache in percent | 66.21 | 66.28 | +0.1% | +0.2% | +0.1% | -1.4% to +1.6% | 5 / 5 / 14 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | tokens from the cache after the first request in percent | 96.1 | 96.27 | +0.2% | +0.1% | +0.2% | 0.0% to +0.4% | 0 / 0 / 24 | 1.0000 | 0 | not asked |
| unslop vs plain-sentence | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 24 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: unslop vs plain-sentence

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| notice | cost in dollars | 6 | 6 | 0.5476 | 0.5695 | +4.0% | +4.0% | +2.3% to +7.9% | more expensive | not measured |
| notice | overused words left in percent | 6 | 6 | 13.7 | 7.778 | -43.2% | -48.9% | -100.0% to +18.2% | not asked | not measured |
| notice | facts kept and nothing added in percent | 6 | 6 | 98.69 | 98.73 | 0.0% | 0.0% | -1.1% to +1.2% | not asked | not measured |
| notice | time waiting for the model in ms | 6 | 6 | 56,492 | 55,505 | -1.7% | -2.1% | -9.1% to +14.7% | not asked | not measured |
| notice | requests | 6 | 6 | 19 | 18.6667 | -1.8% | -1.6% | -18.6% to +10.4% | not asked | not measured |
| notice | fresh input tokens | 6 | 6 | 114,063 | 120,091 | +5.3% | +5.3% | +4.7% to +6.3% | not asked | not measured |
| notice | cached input tokens | 6 | 6 | 232,257 | 238,726 | +2.8% | +3.2% | -23.0% to +22.9% | not asked | not measured |
| notice | output tokens | 6 | 6 | 6,822 | 6,536 | -4.2% | -4.6% | -11.0% to +4.3% | not asked | not measured |
| notice | thinking tokens | 6 | 6 | 2,176 | 2,085 | -4.2% | -6.1% | -33.9% to +26.0% | not asked | not measured |
| notice | overused words taken out, whatever was lost, in percent | 6 | 6 | 97.41 | 97.78 | +0.4% | +0.4% | -1.3% to +2.1% | not asked | not measured |
| notice | dashes, emoji and other marks taken out in percent | 6 | 6 | 88.89 | 100 | +12.5% | +14.3% | 0.0% to +30.8% | not asked | not measured |
| notice | total time in ms | 6 | 6 | 59,257 | 58,226 | -1.7% | -2.1% | -8.6% to +14.8% | not asked | not measured |
| notice | time waiting for the first token in ms | 6 | 6 | 21,019 | 21,036 | +0.1% | +0.9% | -22.8% to +15.3% | not asked | not measured |
| notice | time of the model at work in ms | 6 | 6 | 35,422 | 34,404 | -2.9% | -4.4% | -19.3% to +13.3% | not asked | not measured |
| notice | time in tools in ms | 6 | 6 | 259 | 253.333 | -2.2% | -2.2% | -17.5% to +14.9% | not asked | not measured |
| notice | rest of the time in ms | 6 | 6 | 2,556 | 2,533 | -0.9% | -0.9% | -7.7% to +2.6% | not asked | not measured |
| notice | time to the first answer in ms | 6 | 6 | 59,138 | 58,102 | -1.8% | -2.1% | -8.6% to +14.8% | not asked | not measured |
| notice | steps | 6 | 6 | 19 | 18.6667 | -1.8% | -1.6% | -18.6% to +10.4% | not asked | not measured |
| notice | tool calls | 6 | 6 | 13 | 13 | 0.0% | 0.0% | -21.0% to +26.6% | not asked | not measured |
| notice | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| notice | reasoning calls | 6 | 6 | 10.6667 | 9.3333 | -12.5% | -14.6% | -31.8% to +13.5% | not asked | not measured |
| notice | tokens from the cache in percent | 6 | 6 | 66.67 | 66.25 | -0.6% | -0.6% | -8.5% to +4.0% | not asked | not measured |
| notice | tokens from the cache after the first request in percent | 6 | 6 | 96.11 | 96.19 | +0.1% | +0.1% | -0.4% to +0.4% | not asked | not measured |
| notice | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| software | cost in dollars | 5 | 5 | 0.4493 | 0.4667 | +3.9% | +3.9% | too few items | too few to tell | not measured |
| software | overused words left in percent | 5 | 5 | 33.66 | 18.14 | -46.1% | -32.6% | too few items | not asked | not measured |
| software | facts kept and nothing added in percent | 5 | 5 | 98.47 | 98.88 | +0.4% | +0.4% | too few items | not asked | not measured |
| software | time waiting for the model in ms | 5 | 5 | 42,537 | 41,368 | -2.7% | -2.8% | too few items | not asked | not measured |
| software | requests | 5 | 5 | 16 | 16 | 0.0% | -0.2% | too few items | not asked | not measured |
| software | fresh input tokens | 5 | 5 | 94,651 | 99,517 | +5.1% | +5.1% | too few items | not asked | not measured |
| software | cached input tokens | 5 | 5 | 196,539 | 207,540 | +5.6% | +5.1% | too few items | not asked | not measured |
| software | output tokens | 5 | 5 | 5,113 | 4,790 | -6.3% | -6.4% | too few items | not asked | not measured |
| software | thinking tokens | 5 | 5 | 1,233 | 1,171 | -5.0% | -5.5% | too few items | not asked | not measured |
| software | overused words taken out, whatever was lost, in percent | 5 | 5 | 92.61 | 94.8 | +2.4% | +2.5% | too few items | not asked | not measured |
| software | dashes, emoji and other marks taken out in percent | 5 | 5 | 85.33 | 100 | +17.2% | +20.2% | too few items | not asked | not measured |
| software | total time in ms | 5 | 5 | 44,971 | 43,741 | -2.7% | -2.8% | too few items | not asked | not measured |
| software | time waiting for the first token in ms | 5 | 5 | 17,581 | 18,074 | +2.8% | +1.4% | too few items | not asked | not measured |
| software | time of the model at work in ms | 5 | 5 | 24,910 | 23,240 | -6.7% | -7.7% | too few items | not asked | not measured |
| software | time in tools in ms | 5 | 5 | 211 | 218 | +3.3% | +3.2% | too few items | not asked | not measured |
| software | rest of the time in ms | 5 | 5 | 2,269 | 2,209 | -2.7% | -2.0% | too few items | not asked | not measured |
| software | time to the first answer in ms | 5 | 5 | 44,862 | 43,637 | -2.7% | -2.8% | too few items | not asked | not measured |
| software | steps | 5 | 5 | 16 | 16 | 0.0% | -0.2% | too few items | not asked | not measured |
| software | tool calls | 5 | 5 | 11.6667 | 11 | -5.7% | -5.6% | too few items | not asked | not measured |
| software | commands that asked the internet | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| software | reasoning calls | 5 | 5 | 8 | 7 | -12.5% | -13.5% | too few items | not asked | not measured |
| software | tokens from the cache in percent | 5 | 5 | 67.05 | 67.15 | +0.1% | +0.1% | too few items | not asked | not measured |
| software | tokens from the cache after the first request in percent | 5 | 5 | 96.39 | 96.57 | +0.2% | +0.2% | too few items | not asked | not measured |
| software | cache breaks | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| letter | cost in dollars | 8 | 8 | 0.7275 | 0.7569 | +4.0% | +4.0% | +1.6% to +6.6% | more expensive | not measured |
| letter | overused words left in percent | 8 | 8 | 21.12 | 21.44 | +1.6% | -21.6% | -81.1% to +43.8% | not asked | not measured |
| letter | facts kept and nothing added in percent | 8 | 8 | 99.07 | 98.26 | -0.8% | -0.8% | -2.6% to +0.5% | not asked | not measured |
| letter | time waiting for the model in ms | 8 | 8 | 74,027 | 71,915 | -2.9% | -2.8% | -13.3% to +8.4% | not asked | not measured |
| letter | requests | 8 | 8 | 24.3333 | 24.6667 | +1.4% | +1.2% | -3.9% to +9.6% | not asked | not measured |
| letter | fresh input tokens | 8 | 8 | 152,148 | 160,027 | +5.2% | +5.2% | +4.1% to +6.3% | not asked | not measured |
| letter | cached input tokens | 8 | 8 | 291,179 | 313,854 | +7.8% | +7.3% | -0.8% to +137.5% | not asked | not measured |
| letter | output tokens | 8 | 8 | 8,986 | 8,548 | -4.9% | -4.8% | -15.6% to +5.7% | not asked | not measured |
| letter | thinking tokens | 8 | 8 | 3,125 | 2,797 | -10.5% | -9.6% | -30.4% to +16.9% | not asked | not measured |
| letter | overused words taken out, whatever was lost, in percent | 8 | 8 | 94.91 | 94.9 | 0.0% | 0.0% | -2.3% to +2.6% | not asked | not measured |
| letter | dashes, emoji and other marks taken out in percent | 7 | 7 | 92.86 | 95.24 | +2.6% | +2.6% | -1.1% to +5.3% | not asked | not measured |
| letter | total time in ms | 8 | 8 | 77,825 | 75,501 | -3.0% | -3.0% | -13.0% to +7.8% | not asked | not measured |
| letter | time waiting for the first token in ms | 8 | 8 | 26,029 | 26,097 | +0.3% | +0.4% | -10.3% to +11.9% | not asked | not measured |
| letter | time of the model at work in ms | 8 | 8 | 47,931 | 45,755 | -4.5% | -4.1% | -19.9% to +20.3% | not asked | not measured |
| letter | time in tools in ms | 8 | 8 | 404.667 | 286.333 | -29.2% | -24.8% | -48.5% to -8.6% | not asked | not measured |
| letter | rest of the time in ms | 8 | 8 | 3,461 | 3,363 | -2.8% | -2.7% | -10.7% to +0.8% | not asked | not measured |
| letter | time to the first answer in ms | 8 | 8 | 77,659 | 75,346 | -3.0% | -3.0% | -13.0% to +7.8% | not asked | not measured |
| letter | steps | 8 | 8 | 24.3333 | 24.6667 | +1.4% | +1.2% | -3.9% to +9.6% | not asked | not measured |
| letter | tool calls | 8 | 8 | 16.3333 | 17 | +4.1% | +3.6% | -4.6% to +18.7% | not asked | not measured |
| letter | commands that asked the internet | 8 | 8 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 8 jobs have any) | not measured |
| letter | reasoning calls | 8 | 8 | 13.3333 | 13.3333 | 0.0% | -0.5% | -20.0% to +56.8% | not asked | not measured |
| letter | tokens from the cache in percent | 8 | 8 | 65.56 | 66.01 | +0.7% | +0.7% | -1.4% to +8.6% | not asked | not measured |
| letter | tokens from the cache after the first request in percent | 8 | 8 | 95.92 | 96.2 | +0.3% | +0.3% | -0.1% to +0.8% | not asked | not measured |
| letter | cache breaks | 8 | 8 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 8 jobs have any) | not measured |
| report | cost in dollars | 5 | 5 | 0.4495 | 0.4725 | +5.1% | +5.1% | too few items | too few to tell | not measured |
| report | overused words left in percent | 5 | 5 | 33.33 | 20.39 | -38.8% | +20.6% | too few items | not asked | not measured |
| report | facts kept and nothing added in percent | 5 | 5 | 98.21 | 98.81 | +0.6% | +0.6% | too few items | not asked | not measured |
| report | time waiting for the model in ms | 5 | 5 | 43,036 | 44,457 | +3.3% | +3.1% | too few items | not asked | not measured |
| report | requests | 5 | 5 | 15.3333 | 15.3333 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | fresh input tokens | 5 | 5 | 94,869 | 99,923 | +5.3% | +5.3% | too few items | not asked | not measured |
| report | cached input tokens | 5 | 5 | 184,495 | 194,682 | +5.5% | +5.5% | too few items | not asked | not measured |
| report | output tokens | 5 | 5 | 5,160 | 5,337 | +3.4% | +3.0% | too few items | not asked | not measured |
| report | thinking tokens | 5 | 5 | 1,440 | 1,561 | +8.4% | +4.4% | too few items | not asked | not measured |
| report | overused words taken out, whatever was lost, in percent | 5 | 5 | 100 | 99.61 | -0.4% | -0.4% | too few items | not asked | not measured |
| report | dashes, emoji and other marks taken out in percent | 5 | 5 | 100 | 100 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | total time in ms | 5 | 5 | 45,368 | 46,745 | +3.0% | +2.9% | too few items | not asked | not measured |
| report | time waiting for the first token in ms | 5 | 5 | 19,204 | 16,282 | -15.2% | -15.0% | too few items | not asked | not measured |
| report | time of the model at work in ms | 5 | 5 | 23,790 | 28,125 | +18.2% | +16.9% | too few items | not asked | not measured |
| report | time in tools in ms | 5 | 5 | 217.333 | 240.667 | +10.7% | +13.1% | too few items | not asked | not measured |
| report | rest of the time in ms | 5 | 5 | 2,157 | 2,097 | -2.8% | -2.7% | too few items | not asked | not measured |
| report | time to the first answer in ms | 5 | 5 | 45,267 | 46,643 | +3.0% | +2.9% | too few items | not asked | not measured |
| report | steps | 5 | 5 | 15.3333 | 15.3333 | 0.0% | 0.0% | too few items | not asked | not measured |
| report | tool calls | 5 | 5 | 10.3333 | 11 | +6.5% | +6.3% | too few items | not asked | not measured |
| report | commands that asked the internet | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |
| report | reasoning calls | 5 | 5 | 5.3333 | 9 | +68.8% | +73.7% | too few items | not asked | not measured |
| report | tokens from the cache in percent | 5 | 5 | 65.85 | 65.91 | +0.1% | +0.1% | too few items | not asked | not measured |
| report | tokens from the cache after the first request in percent | 5 | 5 | 96.08 | 96.18 | +0.1% | +0.1% | too few items | not asked | not measured |
| report | cache breaks | 5 | 5 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 5 jobs have any) | not measured |

## Every item: cost in dollars

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 0.0921048 | 0.0973928 |
| `api-limits` | 0.0912084 | 0.0922085 |
| `backup-tool` | 0.0897775 | 0.0951444 |
| `bakery-move` | 0.0924916 | 0.0930166 |
| `bike-lockers` | 0.0887053 | 0.0935352 |
| `bus-stop` | 0.0927793 | 0.0951143 |
| `cat-shelter` | 0.0918501 | 0.0984719 |
| `chess-weekend` | 0.089645 | 0.0942552 |
| `choir-concert` | 0.0914418 | 0.0932919 |
| `code-guide` | 0.087352 | 0.091875 |
| `garden-soil` | 0.092569 | 0.0950952 |
| `flat-handover` | 0.091773 | 0.0949619 |
| `hiking-hut` | 0.0916931 | 0.0946634 |
| `library-fines` | 0.0905464 | 0.0969167 |
| `museum-night` | 0.0900458 | 0.0933029 |
| `pancake-recipe` | 0.0875082 | 0.0910599 |
| `race-helpers` | 0.090638 | 0.0987842 |
| `release-notes` | 0.0897099 | 0.0926466 |
| `roof-offer` | 0.0905389 | 0.0955618 |
| `server-outage` | 0.0912781 | 0.0947788 |
| `school-trip` | 0.0891704 | 0.0944527 |
| `street-survey` | 0.087894 | 0.09359 |
| `swim-course` | 0.0904543 | 0.0921286 |
| `water-meter` | 0.0927136 | 0.0932672 |

## Every item: overused words left in percent

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 8.88889 | 6.66667 |
| `api-limits` | 19.2982 | 12.2807 |
| `backup-tool` | 9.80392 | 5.88235 |
| `bakery-move` | 2.08333 | 6.25 |
| `bike-lockers` | 2.22222 | 0 |
| `bus-stop` | 0 | 0 |
| `cat-shelter` | 66.6667 | 33.3333 |
| `chess-weekend` | 100 | 66.6667 |
| `choir-concert` | 0 | 0 |
| `code-guide` | 39.2157 | 39.2157 |
| `garden-soil` | 0 | 0 |
| `flat-handover` | 46.1538 | 15.3846 |
| `hiking-hut` | 33.3333 | 33.3333 |
| `library-fines` | 2.22222 | 0 |
| `museum-night` | 4.44444 | 6.66667 |
| `pancake-recipe` | 0 | 1.96078 |
| `race-helpers` | 38.4615 | 41.0256 |
| `release-notes` | 0 | 0 |
| `roof-offer` | 13.3333 | 8.88889 |
| `server-outage` | 100 | 33.3333 |
| `school-trip` | 66.6667 | 100 |
| `street-survey` | 0 | 0 |
| `swim-course` | 33.3333 | 0 |
| `water-meter` | 0 | 0 |

## Every item: facts kept and nothing added in percent

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 100 | 98.1481 |
| `api-limits` | 100 | 100 |
| `backup-tool` | 100 | 100 |
| `bakery-move` | 100 | 100 |
| `bike-lockers` | 100 | 100 |
| `bus-stop` | 100 | 100 |
| `cat-shelter` | 95.2381 | 96.8254 |
| `chess-weekend` | 95.8333 | 97.2222 |
| `choir-concert` | 100 | 100 |
| `code-guide` | 97.9167 | 97.9167 |
| `garden-soil` | 100 | 100 |
| `flat-handover` | 98.1481 | 100 |
| `hiking-hut` | 94.2266 | 94.2266 |
| `library-fines` | 100 | 100 |
| `museum-night` | 100 | 100 |
| `pancake-recipe` | 100 | 100 |
| `race-helpers` | 98.1481 | 94.4444 |
| `release-notes` | 100 | 100 |
| `roof-offer` | 100 | 97.2222 |
| `server-outage` | 94.4444 | 96.4912 |
| `school-trip` | 96.2963 | 94.4444 |
| `street-survey` | 100 | 100 |
| `swim-course` | 97.9167 | 100 |
| `water-meter` | 100 | 100 |

## Every item: time waiting for the model in ms

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 9,523 | 10,463 |
| `api-limits` | 9,074 | 7,487 |
| `backup-tool` | 8,028 | 8,636 |
| `bakery-move` | 9,694 | 8,261 |
| `bike-lockers` | 8,077 | 7,724 |
| `bus-stop` | 10,038 | 9,386 |
| `cat-shelter` | 10,182 | 10,974 |
| `chess-weekend` | 8,060 | 8,549 |
| `choir-concert` | 9,665 | 8,534 |
| `code-guide` | 7,427 | 7,536 |
| `garden-soil` | 9,577 | 9,158 |
| `flat-handover` | 9,554 | 9,857 |
| `hiking-hut` | 9,645 | 9,420 |
| `library-fines` | 9,478 | 10,067 |
| `museum-night` | 8,998 | 8,192 |
| `pancake-recipe` | 7,375 | 7,202 |
| `race-helpers` | 8,706 | 10,121 |
| `release-notes` | 8,377 | 8,009 |
| `roof-offer` | 9,241 | 9,392 |
| `server-outage` | 9,631 | 9,699 |
| `school-trip` | 8,387 | 9,325 |
| `street-survey` | 7,841 | 8,573 |
| `swim-course` | 8,809 | 7,977 |
| `water-meter` | 10,704 | 8,701 |

## Every item: requests

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 3 | 3.33333 |
| `api-limits` | 3.33333 | 3.33333 |
| `backup-tool` | 3.33333 | 3.66667 |
| `bakery-move` | 3 | 3 |
| `bike-lockers` | 3 | 3 |
| `bus-stop` | 3.66667 | 3 |
| `cat-shelter` | 3 | 3.33333 |
| `chess-weekend` | 3 | 3 |
| `choir-concert` | 3.33333 | 3 |
| `code-guide` | 3 | 3 |
| `garden-soil` | 3.33333 | 3 |
| `flat-handover` | 3 | 3 |
| `hiking-hut` | 3 | 3 |
| `library-fines` | 3 | 3.33333 |
| `museum-night` | 3 | 3 |
| `pancake-recipe` | 3 | 3 |
| `race-helpers` | 3 | 3.66667 |
| `release-notes` | 3.33333 | 3 |
| `roof-offer` | 3 | 3 |
| `server-outage` | 3 | 3 |
| `school-trip` | 3 | 3 |
| `street-survey` | 3 | 3 |
| `swim-course` | 3.33333 | 3 |
| `water-meter` | 3 | 3 |

## Every item: fresh input tokens

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 19,130 | 20,185 |
| `api-limits` | 19,056 | 19,874 |
| `backup-tool` | 18,911 | 20,004 |
| `bakery-move` | 19,146 | 19,873 |
| `bike-lockers` | 18,907 | 20,125 |
| `bus-stop` | 19,049 | 19,959 |
| `cat-shelter` | 19,085 | 20,197 |
| `chess-weekend` | 19,027 | 20,113 |
| `choir-concert` | 19,023 | 19,878 |
| `code-guide` | 18,784 | 19,845 |
| `garden-soil` | 19,162 | 20,021 |
| `flat-handover` | 19,066 | 19,977 |
| `hiking-hut` | 19,123 | 20,083 |
| `library-fines` | 18,865 | 20,102 |
| `museum-night` | 18,932 | 19,951 |
| `pancake-recipe` | 18,818 | 19,757 |
| `race-helpers` | 19,096 | 20,438 |
| `release-notes` | 18,916 | 19,850 |
| `roof-offer` | 18,944 | 20,100 |
| `server-outage` | 18,983 | 19,945 |
| `school-trip` | 18,857 | 19,849 |
| `street-survey` | 18,776 | 19,836 |
| `swim-course` | 18,964 | 19,812 |
| `water-meter` | 19,108 | 19,786 |

## Every item: cached input tokens

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 35,681 | 44,181 |
| `api-limits` | 41,944 | 44,072 |
| `backup-tool` | 41,821 | 50,677 |
| `bakery-move` | 35,683 | 37,546 |
| `bike-lockers` | 35,579 | 37,792 |
| `bus-stop` | 48,046 | 37,516 |
| `cat-shelter` | 35,641 | 44,192 |
| `chess-weekend` | 35,670 | 37,698 |
| `choir-concert` | 41,998 | 37,506 |
| `code-guide` | 35,546 | 37,604 |
| `garden-soil` | 42,063 | 37,645 |
| `flat-handover` | 35,623 | 37,545 |
| `hiking-hut` | 35,678 | 37,714 |
| `library-fines` | 35,497 | 44,134 |
| `museum-night` | 35,518 | 37,656 |
| `pancake-recipe` | 35,569 | 37,586 |
| `race-helpers` | 35,693 | 51,035 |
| `release-notes` | 41,612 | 37,599 |
| `roof-offer` | 35,516 | 37,571 |
| `server-outage` | 35,614 | 37,588 |
| `school-trip` | 35,531 | 37,420 |
| `street-survey` | 35,553 | 37,560 |
| `swim-course` | 41,837 | 37,526 |
| `water-meter` | 35,556 | 37,438 |

## Every item: output tokens

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 1,203 | 1,225 |
| `api-limits` | 1,080 | 832 |
| `backup-tool` | 996.333 | 1,008 |
| `bakery-move` | 1,235 | 978.333 |
| `bike-lockers` | 953 | 926.667 |
| `bus-stop` | 1,179 | 1,154 |
| `cat-shelter` | 1,196 | 1,328 |
| `chess-weekend` | 998.333 | 1,005 |
| `choir-concert` | 1,116 | 1,004 |
| `code-guide` | 867.333 | 874.667 |
| `garden-soil` | 1,173 | 1,126 |
| `flat-handover` | 1,196 | 1,131 |
| `hiking-hut` | 1,165 | 1,057 |
| `library-fines` | 1,155 | 1,211 |
| `museum-night` | 1,078 | 974.667 |
| `pancake-recipe` | 869 | 828.667 |
| `race-helpers` | 1,070 | 1,194 |
| `release-notes` | 989.667 | 950 |
| `roof-offer` | 1,122 | 1,142 |
| `server-outage` | 1,180 | 1,125 |
| `school-trip` | 1,020 | 1,133 |
| `street-survey` | 924.667 | 1,050 |
| `swim-course` | 1,043 | 914 |
| `water-meter` | 1,274 | 1,039 |

## Every item: thinking tokens

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 439.333 | 426.333 |
| `api-limits` | 253.333 | 154.333 |
| `backup-tool` | 202 | 206 |
| `bakery-move` | 441.667 | 319.667 |
| `bike-lockers` | 316.667 | 289.333 |
| `bus-stop` | 352 | 422.333 |
| `cat-shelter` | 349.667 | 434.667 |
| `chess-weekend` | 297.333 | 383 |
| `choir-concert` | 382.667 | 328 |
| `code-guide` | 182.333 | 210.667 |
| `garden-soil` | 350.667 | 337.333 |
| `flat-handover` | 471.667 | 372.333 |
| `hiking-hut` | 418 | 309.667 |
| `library-fines` | 336.667 | 429.333 |
| `museum-night` | 338 | 224.667 |
| `pancake-recipe` | 211 | 161 |
| `race-helpers` | 332.667 | 411 |
| `release-notes` | 234 | 255.333 |
| `roof-offer` | 394 | 411.333 |
| `server-outage` | 361.333 | 344.667 |
| `school-trip` | 279.667 | 394 |
| `street-survey` | 231.333 | 244.667 |
| `swim-course` | 292.333 | 272.667 |
| `water-meter` | 506 | 271.333 |

## Every item: overused words taken out, whatever was lost, in percent

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 91.1111 | 93.3333 |
| `api-limits` | 80.7018 | 87.7193 |
| `backup-tool` | 90.1961 | 94.1176 |
| `bakery-move` | 97.9167 | 93.75 |
| `bike-lockers` | 97.7778 | 100 |
| `bus-stop` | 100 | 100 |
| `cat-shelter` | 100 | 100 |
| `chess-weekend` | 100 | 100 |
| `choir-concert` | 100 | 100 |
| `code-guide` | 92.1569 | 92.1569 |
| `garden-soil` | 100 | 100 |
| `flat-handover` | 84.6154 | 84.6154 |
| `hiking-hut` | 100 | 100 |
| `library-fines` | 97.7778 | 100 |
| `museum-night` | 95.5556 | 93.3333 |
| `pancake-recipe` | 100 | 98.0392 |
| `race-helpers` | 92.3077 | 89.7436 |
| `release-notes` | 100 | 100 |
| `roof-offer` | 86.6667 | 91.1111 |
| `server-outage` | 100 | 100 |
| `school-trip` | 100 | 100 |
| `street-survey` | 100 | 100 |
| `swim-course` | 100 | 100 |
| `water-meter` | 100 | 100 |

## Every item: dashes, emoji and other marks taken out in percent

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 100 | 100 |
| `api-limits` | 93.3333 | 100 |
| `backup-tool` | 100 | 100 |
| `bakery-move` | 100 | 100 |
| `bike-lockers` | 100 | 100 |
| `bus-stop` | 66.6667 | 100 |
| `cat-shelter` | 100 | 100 |
| `chess-weekend` | 100 | 100 |
| `choir-concert` | 100 | 100 |
| `code-guide` | 83.3333 | 100 |
| `garden-soil` | 100 | 100 |
| `flat-handover` | 100 | 100 |
| `hiking-hut` | 66.6667 | 100 |
| `library-fines` | 100 | 100 |
| `museum-night` | 100 | 100 |
| `pancake-recipe` | 100 | 100 |
| `race-helpers` | 66.6667 | 66.6667 |
| `release-notes` | 50 | 100 |
| `roof-offer` | no data | no data |
| `server-outage` | 100 | 100 |
| `school-trip` | 83.3333 | 100 |
| `street-survey` | 100 | 100 |
| `swim-course` | 100 | 100 |
| `water-meter` | 100 | 100 |

## Every item: total time in ms

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 9,965 | 10,908 |
| `api-limits` | 9,527 | 7,956 |
| `backup-tool` | 8,487 | 9,172 |
| `bakery-move` | 10,182 | 8,697 |
| `bike-lockers` | 8,520 | 8,160 |
| `bus-stop` | 10,525 | 9,823 |
| `cat-shelter` | 10,612 | 11,422 |
| `chess-weekend` | 8,585 | 9,026 |
| `choir-concert` | 10,184 | 8,982 |
| `code-guide` | 7,875 | 8,000 |
| `garden-soil` | 10,030 | 9,603 |
| `flat-handover` | 10,058 | 10,315 |
| `hiking-hut` | 10,105 | 9,869 |
| `library-fines` | 9,931 | 10,530 |
| `museum-night` | 9,454 | 8,654 |
| `pancake-recipe` | 7,819 | 7,668 |
| `race-helpers` | 9,158 | 10,566 |
| `release-notes` | 9,003 | 8,475 |
| `roof-offer` | 9,707 | 9,837 |
| `server-outage` | 10,080 | 10,137 |
| `school-trip` | 8,851 | 9,786 |
| `street-survey` | 8,322 | 9,025 |
| `swim-course` | 9,277 | 8,442 |
| `water-meter` | 11,165 | 9,158 |

## Every item: time waiting for the first token in ms

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 3,205 | 3,152 |
| `api-limits` | 3,787 | 4,165 |
| `backup-tool` | 3,618 | 4,535 |
| `bakery-move` | 2,988 | 3,038 |
| `bike-lockers` | 3,044 | 3,159 |
| `bus-stop` | 4,608 | 3,338 |
| `cat-shelter` | 3,922 | 3,248 |
| `chess-weekend` | 3,774 | 3,205 |
| `choir-concert` | 3,453 | 3,220 |
| `code-guide` | 3,281 | 2,980 |
| `garden-soil` | 4,347 | 2,997 |
| `flat-handover` | 2,922 | 3,611 |
| `hiking-hut` | 3,228 | 3,930 |
| `library-fines` | 2,975 | 3,138 |
| `museum-night` | 3,060 | 3,513 |
| `pancake-recipe` | 3,640 | 3,477 |
| `race-helpers` | 3,465 | 3,519 |
| `release-notes` | 3,480 | 2,976 |
| `roof-offer` | 3,730 | 3,408 |
| `server-outage` | 3,416 | 3,417 |
| `school-trip` | 3,495 | 2,813 |
| `street-survey` | 3,521 | 3,356 |
| `swim-course` | 3,942 | 3,965 |
| `water-meter` | 2,932 | 3,329 |

## Every item: time of the model at work in ms

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 6,313 | 7,300 |
| `api-limits` | 5,274 | 3,314 |
| `backup-tool` | 4,403 | 4,088 |
| `bakery-move` | 6,698 | 5,215 |
| `bike-lockers` | 5,024 | 4,555 |
| `bus-stop` | 5,421 | 6,036 |
| `cat-shelter` | 6,254 | 7,716 |
| `chess-weekend` | 4,276 | 5,331 |
| `choir-concert` | 6,199 | 5,308 |
| `code-guide` | 4,137 | 4,548 |
| `garden-soil` | 5,219 | 6,153 |
| `flat-handover` | 6,625 | 6,238 |
| `hiking-hut` | 6,408 | 5,473 |
| `library-fines` | 6,495 | 6,923 |
| `museum-night` | 5,928 | 4,669 |
| `pancake-recipe` | 3,729 | 3,722 |
| `race-helpers` | 5,229 | 6,591 |
| `release-notes` | 4,890 | 5,021 |
| `roof-offer` | 5,509 | 5,977 |
| `server-outage` | 6,205 | 6,269 |
| `school-trip` | 4,888 | 6,505 |
| `street-survey` | 4,312 | 5,203 |
| `swim-course` | 4,858 | 4,003 |
| `water-meter` | 7,760 | 5,366 |

## Every item: time in tools in ms

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 33.3333 | 42 |
| `api-limits` | 46 | 46.3333 |
| `backup-tool` | 47.3333 | 49 |
| `bakery-move` | 43.6667 | 32.3333 |
| `bike-lockers` | 30.3333 | 35 |
| `bus-stop` | 45.6667 | 41.3333 |
| `cat-shelter` | 28.6667 | 48 |
| `chess-weekend` | 79.6667 | 76.6667 |
| `choir-concert` | 57 | 34.6667 |
| `code-guide` | 37.6667 | 37.6667 |
| `garden-soil` | 40.3333 | 35.3333 |
| `flat-handover` | 96 | 37 |
| `hiking-hut` | 55.6667 | 56.6667 |
| `library-fines` | 39.6667 | 37.6667 |
| `museum-night` | 44.6667 | 34 |
| `pancake-recipe` | 34.6667 | 32.6667 |
| `race-helpers` | 55.3333 | 46 |
| `release-notes` | 45.3333 | 36.3333 |
| `roof-offer` | 35 | 31 |
| `server-outage` | 34.6667 | 48.6667 |
| `school-trip` | 40.3333 | 34 |
| `street-survey` | 34 | 48 |
| `swim-course` | 40 | 41.6667 |
| `water-meter` | 47 | 36.3333 |

## Every item: rest of the time in ms

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 413.333 | 414.333 |
| `api-limits` | 420 | 430 |
| `backup-tool` | 418.667 | 500 |
| `bakery-move` | 453.333 | 411.667 |
| `bike-lockers` | 421.333 | 411.333 |
| `bus-stop` | 450.333 | 407.667 |
| `cat-shelter` | 407.667 | 410.333 |
| `chess-weekend` | 455 | 413.667 |
| `choir-concert` | 475 | 420.333 |
| `code-guide` | 419.667 | 434.333 |
| `garden-soil` | 423.333 | 417.333 |
| `flat-handover` | 414.333 | 428 |
| `hiking-hut` | 413.667 | 409.333 |
| `library-fines` | 421.333 | 431.333 |
| `museum-night` | 420.667 | 438.333 |
| `pancake-recipe` | 415.667 | 436.667 |
| `race-helpers` | 408.667 | 409.667 |
| `release-notes` | 587 | 441.667 |
| `roof-offer` | 433.667 | 421.667 |
| `server-outage` | 424 | 402.667 |
| `school-trip` | 428 | 433.667 |
| `street-survey` | 455 | 419 |
| `swim-course` | 437 | 431.667 |
| `water-meter` | 426.667 | 426.667 |

## Every item: time to the first answer in ms

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 9,943 | 10,887 |
| `api-limits` | 9,507 | 7,937 |
| `backup-tool` | 8,468 | 9,153 |
| `bakery-move` | 10,163 | 8,679 |
| `bike-lockers` | 8,500 | 8,140 |
| `bus-stop` | 10,504 | 9,804 |
| `cat-shelter` | 10,592 | 11,402 |
| `chess-weekend` | 8,566 | 9,005 |
| `choir-concert` | 10,165 | 8,962 |
| `code-guide` | 7,846 | 7,976 |
| `garden-soil` | 10,009 | 9,583 |
| `flat-handover` | 10,034 | 10,294 |
| `hiking-hut` | 10,087 | 9,847 |
| `library-fines` | 9,911 | 10,509 |
| `museum-night` | 9,435 | 8,633 |
| `pancake-recipe` | 7,799 | 7,649 |
| `race-helpers` | 9,136 | 10,548 |
| `release-notes` | 8,983 | 8,454 |
| `roof-offer` | 9,688 | 9,819 |
| `server-outage` | 10,058 | 10,117 |
| `school-trip` | 8,832 | 9,764 |
| `street-survey` | 8,302 | 9,004 |
| `swim-course` | 9,258 | 8,422 |
| `water-meter` | 11,139 | 9,140 |

## Every item: steps

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 3 | 3.33333 |
| `api-limits` | 3.33333 | 3.33333 |
| `backup-tool` | 3.33333 | 3.66667 |
| `bakery-move` | 3 | 3 |
| `bike-lockers` | 3 | 3 |
| `bus-stop` | 3.66667 | 3 |
| `cat-shelter` | 3 | 3.33333 |
| `chess-weekend` | 3 | 3 |
| `choir-concert` | 3.33333 | 3 |
| `code-guide` | 3 | 3 |
| `garden-soil` | 3.33333 | 3 |
| `flat-handover` | 3 | 3 |
| `hiking-hut` | 3 | 3 |
| `library-fines` | 3 | 3.33333 |
| `museum-night` | 3 | 3 |
| `pancake-recipe` | 3 | 3 |
| `race-helpers` | 3 | 3.66667 |
| `release-notes` | 3.33333 | 3 |
| `roof-offer` | 3 | 3 |
| `server-outage` | 3 | 3 |
| `school-trip` | 3 | 3 |
| `street-survey` | 3 | 3 |
| `swim-course` | 3.33333 | 3 |
| `water-meter` | 3 | 3 |

## Every item: tool calls

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 2 | 2.33333 |
| `api-limits` | 2.66667 | 2.33333 |
| `backup-tool` | 2.66667 | 2.66667 |
| `bakery-move` | 2 | 2 |
| `bike-lockers` | 2 | 2.33333 |
| `bus-stop` | 2.66667 | 2 |
| `cat-shelter` | 2 | 2.33333 |
| `chess-weekend` | 2 | 2 |
| `choir-concert` | 2.33333 | 2 |
| `code-guide` | 2 | 2 |
| `garden-soil` | 2.33333 | 2 |
| `flat-handover` | 2 | 2 |
| `hiking-hut` | 2 | 2 |
| `library-fines` | 2 | 2.66667 |
| `museum-night` | 2 | 2 |
| `pancake-recipe` | 2 | 2.33333 |
| `race-helpers` | 2 | 2.66667 |
| `release-notes` | 2.33333 | 2 |
| `roof-offer` | 2 | 2 |
| `server-outage` | 2 | 2 |
| `school-trip` | 2 | 2 |
| `street-survey` | 2 | 2.33333 |
| `swim-course` | 2.33333 | 2 |
| `water-meter` | 2 | 2 |

## Every item: commands that asked the internet

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 0 | 0 |
| `api-limits` | 0 | 0 |
| `backup-tool` | 0 | 0 |
| `bakery-move` | 0 | 0 |
| `bike-lockers` | 0 | 0 |
| `bus-stop` | 0 | 0 |
| `cat-shelter` | 0 | 0 |
| `chess-weekend` | 0 | 0 |
| `choir-concert` | 0 | 0 |
| `code-guide` | 0 | 0 |
| `garden-soil` | 0 | 0 |
| `flat-handover` | 0 | 0 |
| `hiking-hut` | 0 | 0 |
| `library-fines` | 0 | 0 |
| `museum-night` | 0 | 0 |
| `pancake-recipe` | 0 | 0 |
| `race-helpers` | 0 | 0 |
| `release-notes` | 0 | 0 |
| `roof-offer` | 0 | 0 |
| `server-outage` | 0 | 0 |
| `school-trip` | 0 | 0 |
| `street-survey` | 0 | 0 |
| `swim-course` | 0 | 0 |
| `water-meter` | 0 | 0 |

## Every item: reasoning calls

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 1.66667 | 2 |
| `api-limits` | 1.66667 | 1 |
| `backup-tool` | 1.66667 | 1.66667 |
| `bakery-move` | 1.66667 | 1.33333 |
| `bike-lockers` | 1.66667 | 1.66667 |
| `bus-stop` | 2 | 1.66667 |
| `cat-shelter` | 1.33333 | 2.33333 |
| `chess-weekend` | 0.666667 | 1.66667 |
| `choir-concert` | 2 | 1.33333 |
| `code-guide` | 1.33333 | 1.33333 |
| `garden-soil` | 1.33333 | 2 |
| `flat-handover` | 2 | 1.66667 |
| `hiking-hut` | 1.66667 | 1.33333 |
| `library-fines` | 2 | 2 |
| `museum-night` | 1.66667 | 1.33333 |
| `pancake-recipe` | 0.666667 | 1.33333 |
| `race-helpers` | 1.33333 | 2.33333 |
| `release-notes` | 1.66667 | 1.33333 |
| `roof-offer` | 1.33333 | 1.33333 |
| `server-outage` | 1.66667 | 1.66667 |
| `school-trip` | 1.33333 | 2 |
| `street-survey` | 1.33333 | 1.66667 |
| `swim-course` | 1.66667 | 1 |
| `water-meter` | 2 | 1.66667 |

## Every item: tokens from the cache in percent

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 65.0989 | 68.0424 |
| `api-limits` | 68.1538 | 68.3474 |
| `backup-tool` | 68.2583 | 71.1493 |
| `bakery-move` | 65.083 | 65.3924 |
| `bike-lockers` | 65.2994 | 65.2544 |
| `bus-stop` | 71.0747 | 65.2757 |
| `cat-shelter` | 65.1288 | 68.0403 |
| `chess-weekend` | 65.2164 | 65.2131 |
| `choir-concert` | 68.2195 | 65.3622 |
| `code-guide` | 65.4266 | 65.458 |
| `garden-soil` | 68.0798 | 65.2838 |
| `flat-handover` | 65.1404 | 65.2723 |
| `hiking-hut` | 65.1063 | 65.253 |
| `library-fines` | 65.2989 | 68.1178 |
| `museum-night` | 65.2306 | 65.3689 |
| `pancake-recipe` | 65.3999 | 65.5472 |
| `race-helpers` | 65.1471 | 70.8598 |
| `release-notes` | 68.196 | 65.4514 |
| `roof-offer` | 65.2151 | 65.1525 |
| `server-outage` | 65.2345 | 65.3352 |
| `school-trip` | 65.3291 | 65.3432 |
| `street-survey` | 65.4409 | 65.4426 |
| `swim-course` | 68.2083 | 65.4474 |
| `water-meter` | 65.046 | 65.4246 |

## Every item: tokens from the cache after the first request in percent

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 95.5674 | 96.1702 |
| `api-limits` | 96.2617 | 96.8506 |
| `backup-tool` | 96.6387 | 96.9387 |
| `bakery-move` | 95.5321 | 96.3637 |
| `bike-lockers` | 96.1297 | 95.7865 |
| `bus-stop` | 96.7199 | 96.1138 |
| `cat-shelter` | 95.6664 | 96.0365 |
| `chess-weekend` | 95.8218 | 95.7724 |
| `choir-concert` | 96.4443 | 96.3474 |
| `code-guide` | 96.4534 | 96.4571 |
| `garden-soil` | 96.0871 | 95.9998 |
| `flat-handover` | 95.7249 | 96.0888 |
| `hiking-hut` | 95.5875 | 95.8612 |
| `library-fines` | 96.2322 | 96.3365 |
| `museum-night` | 96.04 | 96.1512 |
| `pancake-recipe` | 96.3612 | 96.6556 |
| `race-helpers` | 95.6491 | 96.267 |
| `release-notes` | 96.6783 | 96.434 |
| `roof-offer` | 96.0224 | 95.815 |
| `server-outage` | 95.9319 | 96.1555 |
| `school-trip` | 96.2388 | 96.3841 |
| `street-survey` | 96.4552 | 96.4344 |
| `swim-course` | 96.4966 | 96.508 |
| `water-meter` | 95.593 | 96.5322 |

## Every item: cache breaks

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 0 | 0 |
| `api-limits` | 0 | 0 |
| `backup-tool` | 0 | 0 |
| `bakery-move` | 0 | 0 |
| `bike-lockers` | 0 | 0 |
| `bus-stop` | 0 | 0 |
| `cat-shelter` | 0 | 0 |
| `chess-weekend` | 0 | 0 |
| `choir-concert` | 0 | 0 |
| `code-guide` | 0 | 0 |
| `garden-soil` | 0 | 0 |
| `flat-handover` | 0 | 0 |
| `hiking-hut` | 0 | 0 |
| `library-fines` | 0 | 0 |
| `museum-night` | 0 | 0 |
| `pancake-recipe` | 0 | 0 |
| `race-helpers` | 0 | 0 |
| `release-notes` | 0 | 0 |
| `roof-offer` | 0 | 0 |
| `server-outage` | 0 | 0 |
| `school-trip` | 0 | 0 |
| `street-survey` | 0 | 0 |
| `swim-course` | 0 | 0 |
| `water-meter` | 0 | 0 |

## Every item: right answer

| Item | plain-sentence | unslop |
|---|---|---|
| `allotment-rules` | 3 of 3 | 2 of 3 |
| `api-limits` | 3 of 3 | 3 of 3 |
| `backup-tool` | 3 of 3 | 3 of 3 |
| `bakery-move` | 3 of 3 | 3 of 3 |
| `bike-lockers` | 3 of 3 | 3 of 3 |
| `bus-stop` | 3 of 3 | 3 of 3 |
| `cat-shelter` | 1 of 3 | 2 of 3 |
| `chess-weekend` | 0 of 3 | 1 of 3 |
| `choir-concert` | 3 of 3 | 3 of 3 |
| `code-guide` | 2 of 3 | 2 of 3 |
| `garden-soil` | 3 of 3 | 3 of 3 |
| `flat-handover` | 2 of 3 | 3 of 3 |
| `hiking-hut` | 1 of 3 | 1 of 3 |
| `library-fines` | 3 of 3 | 3 of 3 |
| `museum-night` | 3 of 3 | 3 of 3 |
| `pancake-recipe` | 3 of 3 | 3 of 3 |
| `race-helpers` | 2 of 3 | 2 of 3 |
| `release-notes` | 3 of 3 | 3 of 3 |
| `roof-offer` | 3 of 3 | 2 of 3 |
| `server-outage` | 0 of 3 | 2 of 3 |
| `school-trip` | 1 of 3 | 0 of 3 |
| `street-survey` | 3 of 3 | 3 of 3 |
| `swim-course` | 2 of 3 | 3 of 3 |
| `water-meter` | 3 of 3 | 3 of 3 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
