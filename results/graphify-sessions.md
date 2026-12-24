# Questions about a larger code base, with and without a map from Graphify

**The idea.** Ask the same agent the same question in three ways, at the same time: without a map, with a map from Graphify 0.9.133, and with as many added tokens that hold no map.

**Question.** When an agent answers a question about a larger code base, does a map from Graphify make the answer cheaper, and is the answer still right?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 67 questions about 15 code bases in Go, TypeScript, Rust and Python |
| **Runs** | 1 per job and side, 201 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | An answer is right when it names every function that the person needs, in the right order for a path, and when nothing in it makes the person do something wrong. |
| **Who judges** | two AI models read every answer, and a third one where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a page that was written from the pinned source before they saw an answer; the verdict of our program, which looks for the functions that a language server gave, is shown apart |
| **What keeps the sides apart** | a new container and an empty home folder for each session; the map is made fresh for each session, before its clock starts; all sides of a question start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Sixty-seven questions about fifteen public code bases in four languages, with one agent, one model and one effort. The first part asks each question in one wording, the whole recording in two. There are only three kinds of question: who calls a function, what breaks when it changes, and how one function reaches another. We asked only about functions whose callers a language server knows for certain, so a function that is called through an interface is missing. The map was made from the code alone. Graphify can also read documents with a model; that costs tokens, and it was not tested. The time to make the map is not in these numbers. The code bases are well known, so the model may remember parts of them, on every side alike. Version tested: Graphify 0.9.133. |
| **Provisional** | first part, 67 of 134 pairs |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right answer: 64 of 67 (95.5%, interval 87.6% to 98.5%); answer names the fact: 53 of 67 (79.1%, interval 67.9% to 87.1%); nothing false beside the answer: 63 of 67 (94.0%, interval 85.6% to 97.7%) | 8.1025 | the reference | 866,296 | the reference | 776,004 | the reference | 239,795 | the reference | 555,166 | the reference | 43,917 | the reference | 258 | the reference | 147 | the reference | 4,487 | the reference | 5,966 | the reference | 0 | the reference | 802,998 | the reference | 27,418 | the reference | 258 | the reference | 199 | the reference | 2 | the reference | 1,685,690 | the reference | 4,028,714 | the reference | 95,790 | the reference | 29,532 | the reference |
| same-length | right answer: 64 of 67 (95.5%, interval 87.6% to 98.5%); answer names the fact: 53 of 67 (79.1%, interval 67.9% to 87.1%); nothing false beside the answer: 65 of 67 (97.0%, interval 89.8% to 99.2%) | 8.3543 | +3.8% (-1.0% to +7.4%) | 817,770 | -3.8% (-9.2% to +2.0%) | 741,822 | -2.8% (-8.6% to +2.9%) | 234,308 | -2.0% (-7.6% to +4.8%) | 511,897 | -3.5% (-11.3% to +7.1%) | 42,937 | -1.6% (-6.7% to +4.5%) | 248 | -3.1% (-9.6% to +3.6%) | 171 | +23.0% (+12.5% to +34.1%) | 4,426 | -1.2% (-4.2% to +2.0%) | 5,943 | -0.3% (-1.8% to +0.8%) | 0 | none in most jobs | 775,590 | -3.6% (-7.7% to +2.7%) | 28,628 | +44.2% (+23.6% to +64.2%) | 248 | -3.1% (-9.6% to +3.6%) | 184 | -5.6% (-14.7% to +3.7%) | 1 | none in most jobs | 1,761,854 | +5.0% (+1.2% to +8.2%) | 3,957,433 | +0.7% (-9.8% to +11.5%) | 91,216 | -1.9% (-9.0% to +4.2%) | 30,922 | +19.1% (+3.0% to +38.7%) |
| graphify | right answer: 66 of 67 (98.5%, interval 92.0% to 99.7%); answer names the fact: 62 of 67 (92.5%, interval 83.7% to 96.8%); nothing false beside the answer: 67 of 67 (100.0%, interval 94.6% to 100.0%) | 7.0225 | -13.7% (-20.2% to -7.4%) | 869,921 | -5.4% (-16.6% to +10.1%) | 630,878 | -24.2% (-33.6% to -12.9%) | 216,876 | -11.9% (-25.6% to +3.5%) | 417,052 | -33.1% (-43.0% to -21.4%) | 41,058 | -4.3% (-10.8% to +2.1%) | 234 | -11.6% (-24.3% to +3.5%) | 148 | -10.2% (-34.3% to +17.7%) | 4,315 | -4.4% (-11.4% to +3.6%) | 6,393 | +7.6% (+5.6% to +10.6%) | 0 | none in most jobs | 774,587 | -7.0% (-17.7% to +6.2%) | 194,935 | +716.0% (+455.7% to +1054.3%) | 234 | -11.6% (-24.3% to +3.5%) | 171 | -19.0% (-34.6% to +2.9%) | 0 | none in most jobs | 1,482,302 | -12.1% (-18.1% to -6.5%) | 3,419,591 | -18.8% (-35.9% to +4.0%) | 75,228 | -28.6% (-38.0% to -17.3%) | 26,635 | -24.2% (-39.7% to -6.8%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, no-tool. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### graphify vs no-tool

**Main question**, named before the recording.

**Thesis.** With a map from Graphify an answer costs less than without a map.

**Verdict: cheaper job in most of the examples that changed (1 did not), but quality is not proven.**

**Quality first**

- right answer: 66 of 67 (98.5%, interval 92.0% to 99.7%), against 64 of 67 (95.5%, interval 87.6% to 98.5%); difference +3.0 points, 95% interval -2.6 to +10.2: not proven; no project has fewer right answers than before
- answer names the fact: 62 of 67 (92.5%, interval 83.7% to 96.8%), against 53 of 67 (79.1%, interval 67.9% to 87.1%); difference +13.4 points, 95% interval +3.0 to +25.6: not asked
- nothing false beside the answer: 67 of 67 (100.0%, interval 94.6% to 100.0%), against 63 of 67 (94.0%, interval 85.6% to 97.7%); difference +6.0 points, 95% interval +0.1 to +14.4: not asked

**Evidence for the thesis**

- cost in dollars: typically -13.7%; 95% interval: -20.2% to -7.4%
- better in 13 items, worse in 1, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 0.0018

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- total time in ms: -5.4% (-16.6% to +10.1%), not proven
- time waiting for the model in ms: -24.2% (-33.6% to -12.9%), not proven
- time waiting for the first token in ms: -11.9% (-25.6% to +3.5%), not proven
- time of the model at work in ms: -33.1% (-43.0% to -21.4%), not proven
- rest of the time in ms: -4.3% (-10.8% to +2.1%), not proven
- requests: -11.6% (-24.3% to +3.5%), not proven
- reasoning calls: -10.2% (-34.3% to +17.7%), not proven
- tokens from the cache in percent: -4.4% (-11.4% to +3.6%), not proven
- tokens from the cache after the first request in percent: +7.6% (+5.6% to +10.6%), not proven
- time to the first answer in ms: -7.0% (-17.7% to +6.2%), not proven
- time in tools in ms: +716.0% (+455.7% to +1054.3%), not proven
- steps: -11.6% (-24.3% to +3.5%), not proven
- tool calls: -19.0% (-34.6% to +2.9%), not proven
- fresh input tokens: -12.1% (-18.1% to -6.5%), not proven
- cached input tokens: -18.8% (-35.9% to +4.0%), not proven
- output tokens: -28.6% (-38.0% to -17.3%), not proven
- thinking tokens: -24.2% (-39.7% to -6.8%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0004 over every combination, which agrees
- ask all 1 questions of this test at once: the coin test becomes 0.0018

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -7.4%).

**What this test could have seen on cost in dollars:** a real change of -16.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### graphify vs same-length

**Second question.**

**Thesis.** With a map from Graphify an answer costs less than with as many added tokens that hold no map.

**Verdict: saving not proven: only the first part is recorded.**

**Quality first**

- right answer: 66 of 67 (98.5%, interval 92.0% to 99.7%), against 64 of 67 (95.5%, interval 87.6% to 98.5%); difference +3.0 points, 95% interval -2.6 to +10.2: not proven; no project has fewer right answers than before
- answer names the fact: 62 of 67 (92.5%, interval 83.7% to 96.8%), against 53 of 67 (79.1%, interval 67.9% to 87.1%); difference +13.4 points, 95% interval +3.2 to +23.6: not asked
- nothing false beside the answer: 67 of 67 (100.0%, interval 94.6% to 100.0%), against 65 of 67 (97.0%, interval 89.8% to 99.2%); difference +3.0 points, 95% interval -2.6 to +10.2: not asked

**Evidence for the thesis**

- cost in dollars: typically -16.9%; 95% interval: -21.8% to -11.2%
- better in 15 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0001

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- total time in ms: -1.6% (-13.1% to +15.2%), not proven
- time waiting for the model in ms: -21.8% (-31.3% to -9.4%), not proven
- time waiting for the first token in ms: -10.1% (-21.9% to +4.0%), not proven
- time of the model at work in ms: -30.3% (-40.9% to -17.3%), not proven
- rest of the time in ms: -2.6% (-11.8% to +3.3%), not proven
- requests: -8.8% (-20.2% to +4.7%), not proven
- reasoning calls: -25.3% (-43.2% to -5.3%), not proven
- tokens from the cache in percent: -3.3% (-9.3% to +3.8%), not proven
- tokens from the cache after the first request in percent: +7.9% (+5.9% to +10.6%), not proven
- time to the first answer in ms: -3.6% (-15.3% to +10.4%), not proven
- time in tools in ms: +490.4% (+371.4% to +680.7%), not proven
- steps: -8.8% (-20.2% to +4.7%), not proven
- tool calls: -14.2% (-29.1% to +3.8%), not proven
- fresh input tokens: -16.3% (-20.6% to -11.2%), not proven
- cached input tokens: -19.1% (-34.2% to -0.8%), not proven
- output tokens: -27.1% (-36.6% to -14.9%), not proven
- thinking tokens: -32.5% (-45.8% to -18.0%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0001

**What would change the answer on cost in dollars:** the same answer at the final size of the recording.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### same-length vs no-tool

**Second question.**

**Thesis.** As many added tokens that hold no map change nothing by themselves.

**Verdict: saving not proven.**

**Quality first**

- right answer: 64 of 67 (95.5%, interval 87.6% to 98.5%), against 64 of 67 (95.5%, interval 87.6% to 98.5%); difference 0.0 points, 95% interval -5.4 to +5.4: not proven; no project has fewer right answers than before
- answer names the fact: 53 of 67 (79.1%, interval 67.9% to 87.1%), against 53 of 67 (79.1%, interval 67.9% to 87.1%); difference 0.0 points, 95% interval -11.7 to +12.4: not asked
- nothing false beside the answer: 65 of 67 (97.0%, interval 89.8% to 99.2%), against 63 of 67 (94.0%, interval 85.6% to 97.7%); difference +3.0 points, 95% interval -5.3 to +11.9: not asked

**Evidence for the thesis**

- cost in dollars: typically +3.8%; 95% interval: -1.0% to +7.4%

**Evidence against it, or that weakens it**

- quality, right answer: not proven
- better in 4 items, worse in 10, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 0.1796
- total time in ms: -3.8% (-9.2% to +2.0%), not proven
- time waiting for the model in ms: -2.8% (-8.6% to +2.9%), not proven
- time waiting for the first token in ms: -2.0% (-7.6% to +4.8%), not proven
- time of the model at work in ms: -3.5% (-11.3% to +7.1%), not proven
- rest of the time in ms: -1.6% (-6.7% to +4.5%), not proven
- requests: -3.1% (-9.6% to +3.6%), not proven
- reasoning calls: +23.0% (+12.5% to +34.1%), not proven
- tokens from the cache in percent: -1.2% (-4.2% to +2.0%), not proven
- tokens from the cache after the first request in percent: -0.3% (-1.8% to +0.8%), not proven
- time to the first answer in ms: -3.6% (-7.7% to +2.7%), not proven
- time in tools in ms: +44.2% (+23.6% to +64.2%), not proven
- steps: -3.1% (-9.6% to +3.6%), not proven
- tool calls: -5.6% (-14.7% to +3.7%), not proven
- fresh input tokens: +5.0% (+1.2% to +8.2%), not proven
- cached input tokens: +0.7% (-9.8% to +11.5%), not proven
- output tokens: -1.9% (-9.0% to +4.2%), not proven
- thinking tokens: +19.1% (+3.0% to +38.7%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 15 of 15 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0565 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.1796

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| graphify vs no-tool | right answer | 64 of 67 (95.5%, interval 87.6% to 98.5%) | 66 of 67 (98.5%, interval 92.0% to 99.7%) | +3.0 points, 95% interval -2.6 to +10.2 | 2 / 0 / 65 | 0.5000 | **not proven** |
| graphify vs no-tool | answer names the fact | 53 of 67 (79.1%, interval 67.9% to 87.1%) | 62 of 67 (92.5%, interval 83.7% to 96.8%) | +13.4 points, 95% interval +3.0 to +25.6 | 9 / 0 / 58 | 0.0039 | **not asked** |
| graphify vs no-tool | nothing false beside the answer | 63 of 67 (94.0%, interval 85.6% to 97.7%) | 67 of 67 (100.0%, interval 94.6% to 100.0%) | +6.0 points, 95% interval +0.1 to +14.4 | 4 / 0 / 63 | 0.1250 | **not asked** |
| graphify vs same-length | right answer | 64 of 67 (95.5%, interval 87.6% to 98.5%) | 66 of 67 (98.5%, interval 92.0% to 99.7%) | +3.0 points, 95% interval -2.6 to +10.2 | 2 / 0 / 65 | 0.5000 | **not proven** |
| graphify vs same-length | answer names the fact | 53 of 67 (79.1%, interval 67.9% to 87.1%) | 62 of 67 (92.5%, interval 83.7% to 96.8%) | +13.4 points, 95% interval +3.2 to +23.6 | 9 / 0 / 58 | 0.0039 | **not asked** |
| graphify vs same-length | nothing false beside the answer | 65 of 67 (97.0%, interval 89.8% to 99.2%) | 67 of 67 (100.0%, interval 94.6% to 100.0%) | +3.0 points, 95% interval -2.6 to +10.2 | 2 / 0 / 65 | 0.5000 | **not asked** |
| same-length vs no-tool | right answer | 64 of 67 (95.5%, interval 87.6% to 98.5%) | 64 of 67 (95.5%, interval 87.6% to 98.5%) | 0.0 points, 95% interval -5.4 to +5.4 | 0 / 0 / 67 | 1.0000 | **not proven** |
| same-length vs no-tool | answer names the fact | 53 of 67 (79.1%, interval 67.9% to 87.1%) | 53 of 67 (79.1%, interval 67.9% to 87.1%) | 0.0 points, 95% interval -11.7 to +12.4 | 7 / 7 / 53 | 1.0000 | **not asked** |
| same-length vs no-tool | nothing false beside the answer | 63 of 67 (94.0%, interval 85.6% to 97.7%) | 65 of 67 (97.0%, interval 89.8% to 99.2%) | +3.0 points, 95% interval -5.3 to +11.9 | 4 / 2 / 61 | 0.6875 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| graphify vs no-tool | cost | 0.1266 | 0.1064 | **-16.0%** | -24.1% to -6.9% | 0 | less per right result |
| graphify vs no-tool | time | 13,536 | 13,181 | **-2.6%** | -17.3% to +14.7% | 0 | not proven |
| graphify vs same-length | cost | 0.1305 | 0.1064 | **-18.5%** | -26.4% to -9.7% | 0 | less per right result |
| graphify vs same-length | time | 12,778 | 13,181 | **+3.2%** | -13.1% to +22.4% | 0 | not proven |
| same-length vs no-tool | cost | 0.1266 | 0.1305 | **+3.1%** | -1.6% to +8.0% | 0 | not proven |
| same-length vs no-tool | time | 13,536 | 12,778 | **-5.6%** | -13.0% to +2.4% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, graphify vs no-tool: only graphify: 2 (code-server-breaks-2, frp-callers-1); only no-tool: none.

Jobs that only one side ever got right, graphify vs same-length: only graphify: 2 (code-server-breaks-2, frp-callers-1); only same-length: none.

Jobs that only one side ever got right, same-length vs no-tool: only same-length: none; only no-tool: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| graphify vs no-tool | -3.3% | -13.8% | -25.4% | **-11.3%** | -17.3% to -6.3% | 15 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| graphify vs no-tool | cost in dollars | 8.1025 | 7.0225 | -13.3% | -11.2% | -13.7% | -20.2% to -7.4% | 13 / 1 / 1 | 0.0018 | 0 | cheaper job |
| graphify vs no-tool | total time in ms | 866,296 | 869,921 | +0.4% | -9.2% | -5.4% | -16.6% to +10.1% | 9 / 5 / 1 | 0.4240 | 0 | not proven |
| graphify vs no-tool | time waiting for the model in ms | 776,004 | 630,878 | -18.7% | -21.7% | -24.2% | -33.6% to -12.9% | 13 / 2 / 0 | 0.0074 | 0 | not proven |
| graphify vs no-tool | time waiting for the first token in ms | 239,795 | 216,876 | -9.6% | -14.4% | -11.9% | -25.6% to +3.5% | 9 / 6 / 0 | 0.6072 | 0 | not proven |
| graphify vs no-tool | time of the model at work in ms | 555,166 | 417,052 | -24.9% | -30.3% | -33.1% | -43.0% to -21.4% | 14 / 1 / 0 | 0.0010 | 0 | not proven |
| graphify vs no-tool | rest of the time in ms | 43,917 | 41,058 | -6.5% | -1.7% | -4.3% | -10.8% to +2.1% | 8 / 5 / 2 | 0.5811 | 0 | not proven |
| graphify vs no-tool | requests | 258 | 234 | -9.3% | -12.5% | -11.6% | -24.3% to +3.5% | 10 / 5 / 0 | 0.3018 | 0 | not proven |
| graphify vs no-tool | reasoning calls | 147 | 148 | +0.7% | -3.2% | -10.2% | -34.3% to +17.7% | 8 / 7 / 0 | 1.0000 | 0 | not proven |
| graphify vs no-tool | tokens from the cache in percent | 4,487 | 4,315 | -3.8% | -3.1% | -4.4% | -11.4% to +3.6% | 5 / 9 / 1 | 0.4240 | 0 | not proven |
| graphify vs no-tool | tokens from the cache after the first request in percent | 5,966 | 6,393 | +7.1% | +7.0% | +7.6% | +5.6% to +10.6% | 15 / 0 / 0 | 0.0001 | 0 | not proven |
| graphify vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 67 jobs have any) |
| graphify vs no-tool | time to the first answer in ms | 802,998 | 774,587 | -3.5% | -7.0% | -7.0% | -17.7% to +6.2% | 8 / 5 / 2 | 0.5811 | 0 | not proven |
| graphify vs no-tool | time in tools in ms | 27,418 | 194,935 | +611.0% | +781.2% | +716.0% | +455.7% to +1054.3% | 0 / 15 / 0 | 0.0001 | 0 | not proven |
| graphify vs no-tool | steps | 258 | 234 | -9.3% | -12.5% | -11.6% | -24.3% to +3.5% | 10 / 5 / 0 | 0.3018 | 0 | not proven |
| graphify vs no-tool | tool calls | 199 | 171 | -14.1% | -22.8% | -19.0% | -34.6% to +2.9% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs no-tool | commands that asked the internet | 2 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 67 jobs have any) |
| graphify vs no-tool | fresh input tokens | 1,685,690 | 1,482,302 | -12.1% | -8.5% | -12.1% | -18.1% to -6.5% | 13 / 1 / 1 | 0.0018 | 0 | not proven |
| graphify vs no-tool | cached input tokens | 4,028,714 | 3,419,591 | -15.1% | -19.9% | -18.8% | -35.9% to +4.0% | 10 / 5 / 0 | 0.3018 | 0 | not proven |
| graphify vs no-tool | output tokens | 95,790 | 75,228 | -21.5% | -28.5% | -28.6% | -38.0% to -17.3% | 14 / 1 / 0 | 0.0010 | 0 | not proven |
| graphify vs no-tool | thinking tokens | 29,532 | 26,635 | -9.8% | -25.2% | -24.2% | -39.7% to -6.8% | 10 / 4 / 1 | 0.1796 | 0 | not proven |
| graphify vs same-length | cost in dollars | 8.3543 | 7.0225 | -15.9% | -14.1% | -16.9% | -21.8% to -11.2% | 15 / 0 / 0 | 0.0001 | 0 | not proven |
| graphify vs same-length | total time in ms | 817,770 | 869,921 | +6.4% | -9.1% | -1.6% | -13.1% to +15.2% | 8 / 7 / 0 | 1.0000 | 0 | not proven |
| graphify vs same-length | time waiting for the model in ms | 741,822 | 630,878 | -15.0% | -26.9% | -21.8% | -31.3% to -9.4% | 11 / 4 / 0 | 0.1185 | 0 | not proven |
| graphify vs same-length | time waiting for the first token in ms | 234,308 | 216,876 | -7.4% | -7.7% | -10.1% | -21.9% to +4.0% | 10 / 4 / 1 | 0.1796 | 0 | not proven |
| graphify vs same-length | time of the model at work in ms | 511,897 | 417,052 | -18.5% | -30.0% | -30.3% | -40.9% to -17.3% | 12 / 3 / 0 | 0.0352 | 0 | not proven |
| graphify vs same-length | rest of the time in ms | 42,937 | 41,058 | -4.4% | -0.5% | -2.6% | -11.8% to +3.3% | 6 / 5 / 4 | 1.0000 | 0 | not proven |
| graphify vs same-length | requests | 248 | 234 | -5.6% | -6.8% | -8.8% | -20.2% to +4.7% | 9 / 6 / 0 | 0.6072 | 0 | not proven |
| graphify vs same-length | reasoning calls | 171 | 148 | -13.5% | -19.5% | -25.3% | -43.2% to -5.3% | 9 / 3 / 3 | 0.1460 | 0 | not proven |
| graphify vs same-length | tokens from the cache in percent | 4,426 | 4,315 | -2.5% | -4.5% | -3.3% | -9.3% to +3.8% | 6 / 9 / 0 | 0.6072 | 0 | not proven |
| graphify vs same-length | tokens from the cache after the first request in percent | 5,943 | 6,393 | +7.6% | +7.2% | +7.9% | +5.9% to +10.6% | 15 / 0 / 0 | 0.0001 | 0 | not proven |
| graphify vs same-length | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 67 jobs have any) |
| graphify vs same-length | time to the first answer in ms | 775,590 | 774,587 | -0.1% | +2.7% | -3.6% | -15.3% to +10.4% | 7 / 8 / 0 | 1.0000 | 0 | not proven |
| graphify vs same-length | time in tools in ms | 28,628 | 194,935 | +580.9% | +475.7% | +490.4% | +371.4% to +680.7% | 0 / 15 / 0 | 0.0001 | 0 | not proven |
| graphify vs same-length | steps | 248 | 234 | -5.6% | -6.8% | -8.8% | -20.2% to +4.7% | 9 / 6 / 0 | 0.6072 | 0 | not proven |
| graphify vs same-length | tool calls | 184 | 171 | -7.1% | -14.0% | -14.2% | -29.1% to +3.8% | 9 / 6 / 0 | 0.6072 | 0 | not proven |
| graphify vs same-length | commands that asked the internet | 1 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 67 jobs have any) |
| graphify vs same-length | fresh input tokens | 1,761,854 | 1,482,302 | -15.9% | -15.0% | -16.3% | -20.6% to -11.2% | 15 / 0 / 0 | 0.0001 | 0 | not proven |
| graphify vs same-length | cached input tokens | 3,957,433 | 3,419,591 | -13.6% | -17.2% | -19.1% | -34.2% to -0.8% | 9 / 6 / 0 | 0.6072 | 0 | not proven |
| graphify vs same-length | output tokens | 91,216 | 75,228 | -17.5% | -29.7% | -27.1% | -36.6% to -14.9% | 12 / 3 / 0 | 0.0352 | 0 | not proven |
| graphify vs same-length | thinking tokens | 30,922 | 26,635 | -13.9% | -23.1% | -32.5% | -45.8% to -18.0% | 12 / 1 / 2 | 0.0034 | 0 | not proven |
| same-length vs no-tool | cost in dollars | 8.1025 | 8.3543 | +3.1% | +6.5% | +3.8% | -1.0% to +7.4% | 4 / 10 / 1 | 0.1796 | 0 | not proven |
| same-length vs no-tool | total time in ms | 866,296 | 817,770 | -5.6% | -2.8% | -3.8% | -9.2% to +2.0% | 10 / 4 / 1 | 0.1796 | 0 | not proven |
| same-length vs no-tool | time waiting for the model in ms | 776,004 | 741,822 | -4.4% | -2.7% | -2.8% | -8.6% to +2.9% | 9 / 4 / 2 | 0.2668 | 0 | not proven |
| same-length vs no-tool | time waiting for the first token in ms | 239,795 | 234,308 | -2.3% | -2.7% | -2.0% | -7.6% to +4.8% | 8 / 7 / 0 | 1.0000 | 0 | not proven |
| same-length vs no-tool | time of the model at work in ms | 555,166 | 511,897 | -7.8% | -0.7% | -3.5% | -11.3% to +7.1% | 7 / 7 / 1 | 1.0000 | 0 | not proven |
| same-length vs no-tool | rest of the time in ms | 43,917 | 42,937 | -2.2% | -1.9% | -1.6% | -6.7% to +4.5% | 9 / 5 / 1 | 0.4240 | 0 | not proven |
| same-length vs no-tool | requests | 258 | 248 | -3.9% | 0.0% | -3.1% | -9.6% to +3.6% | 7 / 6 / 2 | 1.0000 | 0 | not proven |
| same-length vs no-tool | reasoning calls | 147 | 171 | +16.3% | +18.2% | +23.0% | +12.5% to +34.1% | 2 / 13 / 0 | 0.0074 | 0 | not proven |
| same-length vs no-tool | tokens from the cache in percent | 4,487 | 4,426 | -1.4% | -1.0% | -1.2% | -4.2% to +2.0% | 5 / 8 / 2 | 0.5811 | 0 | not proven |
| same-length vs no-tool | tokens from the cache after the first request in percent | 5,966 | 5,943 | -0.4% | -0.1% | -0.3% | -1.8% to +0.8% | 4 / 6 / 5 | 0.7539 | 0 | not proven |
| same-length vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 67 jobs have any) |
| same-length vs no-tool | time to the first answer in ms | 802,998 | 775,590 | -3.4% | -3.0% | -3.6% | -7.7% to +2.7% | 11 / 3 / 1 | 0.0574 | 0 | not proven |
| same-length vs no-tool | time in tools in ms | 27,418 | 28,628 | +4.4% | +55.0% | +44.2% | +23.6% to +64.2% | 1 / 13 / 1 | 0.0018 | 0 | not proven |
| same-length vs no-tool | steps | 258 | 248 | -3.9% | 0.0% | -3.1% | -9.6% to +3.6% | 7 / 6 / 2 | 1.0000 | 0 | not proven |
| same-length vs no-tool | tool calls | 199 | 184 | -7.5% | -6.9% | -5.6% | -14.7% to +3.7% | 8 / 6 / 1 | 0.7905 | 0 | not proven |
| same-length vs no-tool | commands that asked the internet | 2 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 67 jobs have any) |
| same-length vs no-tool | fresh input tokens | 1,685,690 | 1,761,854 | +4.5% | +7.1% | +5.0% | +1.2% to +8.2% | 4 / 11 / 0 | 0.1185 | 0 | not proven |
| same-length vs no-tool | cached input tokens | 4,028,714 | 3,957,433 | -1.8% | +4.9% | +0.7% | -9.8% to +11.5% | 7 / 8 / 0 | 1.0000 | 0 | not proven |
| same-length vs no-tool | output tokens | 95,790 | 91,216 | -4.8% | -0.1% | -1.9% | -9.0% to +4.2% | 7 / 5 / 3 | 0.7744 | 0 | not proven |
| same-length vs no-tool | thinking tokens | 29,532 | 30,922 | +4.7% | +23.5% | +19.1% | +3.0% to +38.7% | 4 / 10 / 1 | 0.1796 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: graphify vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 25 | 15 | 3.351 | 2.8779 | -14.1% | -15.0% | -22.6% to -5.9% | cheaper job | not measured |
| what breaks when it changes | total time in ms | 25 | 15 | 430,652 | 439,224 | +2.0% | -5.3% | -18.6% to +12.7% | not proven | not measured |
| what breaks when it changes | time waiting for the model in ms | 25 | 15 | 385,486 | 325,832 | -15.5% | -20.9% | -32.6% to -7.2% | not proven | not measured |
| what breaks when it changes | time waiting for the first token in ms | 25 | 15 | 107,796 | 96,322 | -10.6% | -15.3% | -31.9% to +5.8% | not proven | not measured |
| what breaks when it changes | time of the model at work in ms | 25 | 15 | 288,547 | 230,501 | -20.1% | -25.4% | -36.7% to -13.5% | faster | not measured |
| what breaks when it changes | rest of the time in ms | 25 | 15 | 17,669 | 16,307 | -7.7% | -6.2% | -17.5% to +3.9% | not proven | not measured |
| what breaks when it changes | requests | 25 | 15 | 113 | 102 | -9.7% | -12.0% | -27.9% to +8.6% | not proven | not measured |
| what breaks when it changes | reasoning calls | 25 | 15 | 71 | 67 | -5.6% | -16.2% | -36.2% to +18.6% | not proven | not measured |
| what breaks when it changes | tokens from the cache in percent | 25 | 15 | 1,781 | 1,711 | -3.9% | -3.9% | -11.9% to +5.3% | not proven | not measured |
| what breaks when it changes | tokens from the cache after the first request in percent | 25 | 15 | 2,213 | 2,379 | +7.5% | +7.3% | +4.5% to +10.3% | more tokens from the cache after the first request in percent | not measured |
| what breaks when it changes | cache breaks | 25 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 25 jobs have any) | not measured |
| what breaks when it changes | time to the first answer in ms | 25 | 15 | 385,517 | 345,542 | -10.4% | -13.8% | -28.5% to +0.3% | not proven | not measured |
| what breaks when it changes | time in tools in ms | 25 | 15 | 16,640 | 96,094 | +477.5% | +606.9% | +171.5% to +1002.7% | slower | not measured |
| what breaks when it changes | steps | 25 | 15 | 113 | 102 | -9.7% | -12.0% | -27.9% to +8.6% | not proven | not measured |
| what breaks when it changes | tool calls | 25 | 15 | 91 | 80 | -12.1% | -17.5% | -37.4% to +10.4% | not proven | not measured |
| what breaks when it changes | commands that asked the internet | 25 | 15 | 1 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 25 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 25 | 15 | 669,091 | 577,924 | -13.6% | -13.6% | -20.1% to -5.2% | fewer fresh input tokens | not measured |
| what breaks when it changes | cached input tokens | 25 | 15 | 1,912,174 | 1,626,191 | -15.0% | -20.1% | -41.2% to +9.9% | not proven | not measured |
| what breaks when it changes | output tokens | 25 | 15 | 48,385 | 40,397 | -16.5% | -22.5% | -33.8% to -9.3% | fewer output tokens | not measured |
| what breaks when it changes | thinking tokens | 25 | 15 | 16,366 | 16,884 | +3.2% | +0.1% | -20.0% to +22.3% | not proven | not measured |
| who calls it | cost in dollars | 21 | 13 | 2.1616 | 1.9857 | -8.1% | -8.3% | -40.9% to +0.3% | not proven | not measured |
| who calls it | total time in ms | 21 | 13 | 185,022 | 185,403 | +0.2% | -2.1% | -26.2% to +20.3% | not proven | not measured |
| who calls it | time waiting for the model in ms | 21 | 13 | 162,276 | 130,106 | -19.8% | -21.9% | -41.0% to -4.2% | not proven | not measured |
| who calls it | time waiting for the first token in ms | 21 | 13 | 63,121 | 55,111 | -12.7% | -11.6% | -31.6% to +7.3% | not proven | not measured |
| who calls it | time of the model at work in ms | 21 | 13 | 103,227 | 75,263 | -27.1% | -34.7% | -51.6% to -15.5% | faster | not measured |
| who calls it | rest of the time in ms | 21 | 13 | 13,383 | 11,807 | -11.8% | -10.4% | -22.0% to -1.0% | not proven | not measured |
| who calls it | requests | 21 | 13 | 69 | 62 | -10.1% | -10.3% | -30.4% to +7.1% | not proven | not measured |
| who calls it | reasoning calls | 21 | 13 | 40 | 35 | -12.5% | -30.2% | -61.6% to +8.6% | not proven | not measured |
| who calls it | tokens from the cache in percent | 21 | 13 | 1,340 | 1,285 | -4.1% | -4.2% | -15.5% to +8.0% | not proven | not measured |
| who calls it | tokens from the cache after the first request in percent | 21 | 13 | 1,933 | 2,022 | +4.6% | +5.2% | +1.6% to +14.0% | more tokens from the cache after the first request in percent | not measured |
| who calls it | cache breaks | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | time to the first answer in ms | 21 | 13 | 184,398 | 184,881 | +0.3% | -2.1% | -26.2% to +20.4% | not proven | not measured |
| who calls it | time in tools in ms | 21 | 13 | 5,291 | 43,222 | +716.9% | +746.1% | +411.5% to +1064.8% | slower | not measured |
| who calls it | steps | 21 | 13 | 69 | 62 | -10.1% | -10.3% | -30.4% to +7.1% | not proven | not measured |
| who calls it | tool calls | 21 | 13 | 51 | 41 | -19.6% | -17.6% | -42.8% to +7.4% | not proven | not measured |
| who calls it | commands that asked the internet | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | fresh input tokens | 21 | 13 | 469,471 | 440,345 | -6.2% | -6.4% | -31.7% to +1.1% | not proven | not measured |
| who calls it | cached input tokens | 21 | 13 | 952,548 | 809,865 | -15.0% | -14.5% | -43.4% to +15.3% | not proven | not measured |
| who calls it | output tokens | 21 | 13 | 18,876 | 14,361 | -23.9% | -29.4% | -49.4% to -9.4% | not proven | not measured |
| who calls it | thinking tokens | 21 | 13 | 4,025 | 3,787 | -5.9% | -25.1% | -63.8% to +7.2% | not proven | not measured |
| how one function reaches another | cost in dollars | 21 | 15 | 2.5899 | 2.1589 | -16.6% | -16.4% | -22.1% to -7.7% | cheaper job | not measured |
| how one function reaches another | total time in ms | 21 | 15 | 250,622 | 245,294 | -2.1% | -10.0% | -27.9% to +15.3% | not proven | not measured |
| how one function reaches another | time waiting for the model in ms | 21 | 15 | 228,242 | 174,940 | -23.4% | -30.3% | -46.0% to -11.3% | faster | not measured |
| how one function reaches another | time waiting for the first token in ms | 21 | 15 | 68,878 | 65,443 | -5.0% | -8.5% | -21.5% to +7.5% | not proven | not measured |
| how one function reaches another | time of the model at work in ms | 21 | 15 | 163,392 | 111,288 | -31.9% | -39.9% | -60.3% to -14.0% | faster | not measured |
| how one function reaches another | rest of the time in ms | 21 | 15 | 12,865 | 12,944 | +0.6% | 0.0% | -10.5% to +10.8% | not proven | not measured |
| how one function reaches another | requests | 21 | 15 | 76 | 70 | -7.9% | -12.9% | -26.8% to +5.1% | not proven | not measured |
| how one function reaches another | reasoning calls | 21 | 15 | 36 | 46 | +27.8% | +12.6% | -33.5% to +58.0% | not proven | not measured |
| how one function reaches another | tokens from the cache in percent | 21 | 15 | 1,366 | 1,319 | -3.4% | -5.8% | -15.0% to +2.9% | not proven | not measured |
| how one function reaches another | tokens from the cache after the first request in percent | 21 | 15 | 1,821 | 1,992 | +9.4% | +8.8% | +5.2% to +13.0% | more tokens from the cache after the first request in percent | not measured |
| how one function reaches another | cache breaks | 21 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| how one function reaches another | time to the first answer in ms | 21 | 15 | 233,083 | 244,164 | +4.8% | -5.1% | -25.7% to +27.2% | not proven | not measured |
| how one function reaches another | time in tools in ms | 21 | 15 | 5,487 | 55,619 | +913.7% | +921.2% | +472.7% to +1596.2% | slower | not measured |
| how one function reaches another | steps | 21 | 15 | 76 | 70 | -7.9% | -12.9% | -26.8% to +5.1% | not proven | not measured |
| how one function reaches another | tool calls | 21 | 15 | 57 | 50 | -12.3% | -20.4% | -39.2% to +5.1% | not proven | not measured |
| how one function reaches another | commands that asked the internet | 21 | 15 | 1 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 21 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 21 | 15 | 547,128 | 464,033 | -15.2% | -14.0% | -19.3% to -6.6% | fewer fresh input tokens | not measured |
| how one function reaches another | cached input tokens | 21 | 15 | 1,163,992 | 983,535 | -15.5% | -22.8% | -40.7% to +2.3% | not proven | not measured |
| how one function reaches another | output tokens | 21 | 15 | 28,529 | 20,470 | -28.2% | -35.5% | -52.2% to -15.6% | fewer output tokens | not measured |
| how one function reaches another | thinking tokens | 21 | 15 | 9,141 | 5,964 | -34.8% | -42.4% | -66.6% to -9.3% | fewer thinking tokens | not measured |

## By group: graphify vs same-length

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 25 | 15 | 3.4991 | 2.8779 | -17.8% | -19.0% | -27.2% to -9.3% | cheaper job | not measured |
| what breaks when it changes | total time in ms | 25 | 15 | 396,708 | 439,224 | +10.7% | +1.3% | -15.6% to +22.7% | not proven | not measured |
| what breaks when it changes | time waiting for the model in ms | 25 | 15 | 363,244 | 325,832 | -10.3% | -16.1% | -30.0% to +0.7% | not proven | not measured |
| what breaks when it changes | time waiting for the first token in ms | 25 | 15 | 105,931 | 96,322 | -9.1% | -13.6% | -29.5% to +7.7% | not proven | not measured |
| what breaks when it changes | time of the model at work in ms | 25 | 15 | 259,040 | 230,501 | -11.0% | -17.4% | -31.3% to -1.2% | not proven | not measured |
| what breaks when it changes | rest of the time in ms | 25 | 15 | 17,459 | 16,307 | -6.6% | -8.5% | -24.3% to +2.6% | not proven | not measured |
| what breaks when it changes | requests | 25 | 15 | 111 | 102 | -8.1% | -10.6% | -26.1% to +10.0% | not proven | not measured |
| what breaks when it changes | reasoning calls | 25 | 15 | 82 | 67 | -18.3% | -27.0% | -44.1% to -1.7% | not proven | not measured |
| what breaks when it changes | tokens from the cache in percent | 25 | 15 | 1,782 | 1,711 | -4.0% | -3.6% | -11.8% to +5.3% | not proven | not measured |
| what breaks when it changes | tokens from the cache after the first request in percent | 25 | 15 | 2,205 | 2,379 | +7.9% | +7.9% | +5.7% to +10.5% | more tokens from the cache after the first request in percent | not measured |
| what breaks when it changes | cache breaks | 25 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 25 jobs have any) | not measured |
| what breaks when it changes | time to the first answer in ms | 25 | 15 | 385,994 | 345,542 | -10.5% | -13.0% | -24.2% to +3.8% | not proven | not measured |
| what breaks when it changes | time in tools in ms | 25 | 15 | 14,278 | 96,094 | +573.0% | +411.3% | +279.2% to +656.2% | slower | not measured |
| what breaks when it changes | steps | 25 | 15 | 111 | 102 | -8.1% | -10.6% | -26.1% to +10.0% | not proven | not measured |
| what breaks when it changes | tool calls | 25 | 15 | 88 | 80 | -9.1% | -15.6% | -35.6% to +11.0% | not proven | not measured |
| what breaks when it changes | commands that asked the internet | 25 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 25 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 25 | 15 | 712,134 | 577,924 | -18.8% | -19.1% | -25.9% to -10.8% | fewer fresh input tokens | not measured |
| what breaks when it changes | cached input tokens | 25 | 15 | 1,941,429 | 1,626,191 | -16.2% | -22.7% | -42.3% to +6.2% | not proven | not measured |
| what breaks when it changes | output tokens | 25 | 15 | 45,688 | 40,397 | -11.6% | -18.6% | -32.4% to -2.6% | not proven | not measured |
| what breaks when it changes | thinking tokens | 25 | 15 | 16,546 | 16,884 | +2.0% | +0.1% | -25.5% to +24.6% | not proven | not measured |
| who calls it | cost in dollars | 21 | 13 | 2.2162 | 1.9857 | -10.4% | -10.3% | -18.7% to -1.5% | cheaper job | not measured |
| who calls it | total time in ms | 21 | 13 | 180,820 | 185,403 | +2.5% | 0.0% | -41.6% to +17.1% | not proven | not measured |
| who calls it | time waiting for the model in ms | 21 | 13 | 161,925 | 130,106 | -19.7% | -22.9% | -43.5% to -8.8% | faster | not measured |
| who calls it | time waiting for the first token in ms | 21 | 13 | 57,496 | 55,111 | -4.1% | -3.2% | -27.0% to +9.6% | not proven | not measured |
| who calls it | time of the model at work in ms | 21 | 13 | 104,942 | 75,263 | -28.3% | -39.6% | -56.9% to -21.9% | faster | not measured |
| who calls it | rest of the time in ms | 21 | 13 | 12,864 | 11,807 | -8.2% | -4.8% | -23.2% to +4.2% | not proven | not measured |
| who calls it | requests | 21 | 13 | 63 | 62 | -1.6% | -4.4% | -24.2% to +7.5% | not proven | not measured |
| who calls it | reasoning calls | 21 | 13 | 42 | 35 | -16.7% | -34.7% | -67.0% to -8.5% | not proven | not measured |
| who calls it | tokens from the cache in percent | 21 | 13 | 1,293 | 1,285 | -0.6% | -1.6% | -10.8% to +6.3% | not proven | not measured |
| who calls it | tokens from the cache after the first request in percent | 21 | 13 | 1,921 | 2,022 | +5.2% | +5.0% | +1.4% to +8.8% | more tokens from the cache after the first request in percent | not measured |
| who calls it | cache breaks | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | time to the first answer in ms | 21 | 13 | 168,636 | 184,881 | +9.6% | +9.5% | -17.3% to +50.1% | not proven | not measured |
| who calls it | time in tools in ms | 21 | 13 | 5,518 | 43,222 | +683.3% | +649.5% | +469.1% to +883.2% | slower | not measured |
| who calls it | steps | 21 | 13 | 63 | 62 | -1.6% | -4.4% | -24.2% to +7.5% | not proven | not measured |
| who calls it | tool calls | 21 | 13 | 43 | 41 | -4.7% | -9.2% | -39.7% to +8.3% | not proven | not measured |
| who calls it | commands that asked the internet | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | fresh input tokens | 21 | 13 | 485,614 | 440,345 | -9.3% | -8.9% | -15.8% to 0.0% | not proven | not measured |
| who calls it | cached input tokens | 21 | 13 | 849,818 | 809,865 | -4.7% | -10.2% | -42.7% to +8.6% | not proven | not measured |
| who calls it | output tokens | 21 | 13 | 18,902 | 14,361 | -24.0% | -31.5% | -50.8% to -15.4% | fewer output tokens | not measured |
| who calls it | thinking tokens | 21 | 13 | 5,894 | 3,787 | -35.7% | -50.4% | -73.9% to -32.8% | fewer thinking tokens | not measured |
| how one function reaches another | cost in dollars | 21 | 15 | 2.639 | 2.1589 | -18.2% | -19.1% | -27.3% to -12.1% | cheaper job | not measured |
| how one function reaches another | total time in ms | 21 | 15 | 240,242 | 245,294 | +2.1% | -7.8% | -31.9% to +19.9% | not proven | not measured |
| how one function reaches another | time waiting for the model in ms | 21 | 15 | 216,653 | 174,940 | -19.3% | -28.0% | -49.2% to -6.8% | faster | not measured |
| how one function reaches another | time waiting for the first token in ms | 21 | 15 | 70,881 | 65,443 | -7.7% | -12.5% | -29.0% to +14.4% | not proven | not measured |
| how one function reaches another | time of the model at work in ms | 21 | 15 | 147,915 | 111,288 | -24.8% | -36.7% | -63.4% to -15.0% | faster | not measured |
| how one function reaches another | rest of the time in ms | 21 | 15 | 12,614 | 12,944 | +2.6% | +1.9% | -5.7% to +13.1% | not proven | not measured |
| how one function reaches another | requests | 21 | 15 | 74 | 70 | -5.4% | -11.7% | -29.0% to +13.3% | not proven | not measured |
| how one function reaches another | reasoning calls | 21 | 15 | 47 | 46 | -2.1% | -18.7% | -51.9% to +15.4% | not proven | not measured |
| how one function reaches another | tokens from the cache in percent | 21 | 15 | 1,351 | 1,319 | -2.3% | -5.6% | -16.1% to +6.5% | not proven | not measured |
| how one function reaches another | tokens from the cache after the first request in percent | 21 | 15 | 1,817 | 1,992 | +9.6% | +8.8% | +6.0% to +13.1% | more tokens from the cache after the first request in percent | not measured |
| how one function reaches another | cache breaks | 21 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| how one function reaches another | time to the first answer in ms | 21 | 15 | 220,960 | 244,164 | +10.5% | -2.0% | -29.0% to +32.2% | not proven | not measured |
| how one function reaches another | time in tools in ms | 21 | 15 | 8,832 | 55,619 | +529.7% | +524.4% | +288.9% to +901.1% | slower | not measured |
| how one function reaches another | steps | 21 | 15 | 74 | 70 | -5.4% | -11.7% | -29.0% to +13.3% | not proven | not measured |
| how one function reaches another | tool calls | 21 | 15 | 53 | 50 | -5.7% | -16.7% | -40.8% to +18.4% | not proven | not measured |
| how one function reaches another | commands that asked the internet | 21 | 15 | 1 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 21 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 21 | 15 | 564,106 | 464,033 | -17.7% | -17.7% | -24.1% to -12.5% | fewer fresh input tokens | not measured |
| how one function reaches another | cached input tokens | 21 | 15 | 1,166,186 | 983,535 | -15.7% | -24.5% | -46.4% to +9.1% | not proven | not measured |
| how one function reaches another | output tokens | 21 | 15 | 26,626 | 20,470 | -23.1% | -32.8% | -54.7% to -11.5% | fewer output tokens | not measured |
| how one function reaches another | thinking tokens | 21 | 15 | 8,482 | 5,964 | -29.7% | -40.3% | -70.4% to -15.1% | fewer thinking tokens | not measured |

## By group: same-length vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| what breaks when it changes | cost in dollars | 25 | 15 | 3.351 | 3.4991 | +4.4% | +5.0% | +1.3% to +8.0% | not proven | not measured |
| what breaks when it changes | total time in ms | 25 | 15 | 430,652 | 396,708 | -7.9% | -6.4% | -14.8% to -0.2% | not proven | not measured |
| what breaks when it changes | time waiting for the model in ms | 25 | 15 | 385,486 | 363,244 | -5.8% | -5.4% | -12.7% to +0.9% | not proven | not measured |
| what breaks when it changes | time waiting for the first token in ms | 25 | 15 | 107,796 | 105,931 | -1.7% | -1.6% | -11.6% to +10.8% | not proven | not measured |
| what breaks when it changes | time of the model at work in ms | 25 | 15 | 288,547 | 259,040 | -10.2% | -9.6% | -16.5% to -3.3% | not proven | not measured |
| what breaks when it changes | rest of the time in ms | 25 | 15 | 17,669 | 17,459 | -1.2% | +2.6% | -4.9% to +27.4% | not proven | not measured |
| what breaks when it changes | requests | 25 | 15 | 113 | 111 | -1.8% | -1.3% | -11.2% to +9.9% | not proven | not measured |
| what breaks when it changes | reasoning calls | 25 | 15 | 71 | 82 | +15.5% | +17.3% | -3.1% to +40.3% | not proven | not measured |
| what breaks when it changes | tokens from the cache in percent | 25 | 15 | 1,781 | 1,782 | +0.1% | -0.3% | -4.5% to +4.1% | not proven | not measured |
| what breaks when it changes | tokens from the cache after the first request in percent | 25 | 15 | 2,213 | 2,205 | -0.4% | -0.6% | -2.6% to +1.6% | not proven | not measured |
| what breaks when it changes | cache breaks | 25 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 25 jobs have any) | not measured |
| what breaks when it changes | time to the first answer in ms | 25 | 15 | 385,517 | 385,994 | +0.1% | -1.2% | -8.3% to +10.1% | not proven | not measured |
| what breaks when it changes | time in tools in ms | 25 | 15 | 16,640 | 14,278 | -14.2% | +39.5% | +0.4% to +81.0% | slower | not measured |
| what breaks when it changes | steps | 25 | 15 | 113 | 111 | -1.8% | -1.3% | -11.2% to +9.9% | not proven | not measured |
| what breaks when it changes | tool calls | 25 | 15 | 91 | 88 | -3.3% | -1.5% | -13.7% to +13.2% | not proven | not measured |
| what breaks when it changes | commands that asked the internet | 25 | 15 | 1 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 25 jobs have any) | not measured |
| what breaks when it changes | fresh input tokens | 25 | 15 | 669,091 | 712,134 | +6.4% | +6.9% | +3.5% to +9.1% | more fresh input tokens | not measured |
| what breaks when it changes | cached input tokens | 25 | 15 | 1,912,174 | 1,941,429 | +1.5% | +4.8% | -10.1% to +20.6% | not proven | not measured |
| what breaks when it changes | output tokens | 25 | 15 | 48,385 | 45,688 | -5.6% | -4.5% | -13.3% to +3.3% | not proven | not measured |
| what breaks when it changes | thinking tokens | 25 | 15 | 16,366 | 16,546 | +1.1% | +1.2% | -8.9% to +13.3% | not proven | not measured |
| who calls it | cost in dollars | 21 | 13 | 2.1616 | 2.2162 | +2.5% | +2.1% | -7.4% to +9.8% | not proven | not measured |
| who calls it | total time in ms | 21 | 13 | 185,022 | 180,820 | -2.3% | -2.1% | -15.1% to +12.0% | not proven | not measured |
| who calls it | time waiting for the model in ms | 21 | 13 | 162,276 | 161,925 | -0.2% | +0.9% | -14.9% to +16.7% | not proven | not measured |
| who calls it | time waiting for the first token in ms | 21 | 13 | 63,121 | 57,496 | -8.9% | -8.9% | -25.6% to +2.9% | not proven | not measured |
| who calls it | time of the model at work in ms | 21 | 13 | 103,227 | 104,942 | +1.7% | +7.6% | -10.9% to +31.8% | not proven | not measured |
| who calls it | rest of the time in ms | 21 | 13 | 13,383 | 12,864 | -3.9% | -5.8% | -14.5% to +4.7% | not proven | not measured |
| who calls it | requests | 21 | 13 | 69 | 63 | -8.7% | -6.5% | -18.1% to +6.8% | not proven | not measured |
| who calls it | reasoning calls | 21 | 13 | 40 | 42 | +5.0% | +9.0% | -7.5% to +40.8% | not proven | not measured |
| who calls it | tokens from the cache in percent | 21 | 13 | 1,340 | 1,293 | -3.5% | -2.6% | -9.8% to +6.5% | not proven | not measured |
| who calls it | tokens from the cache after the first request in percent | 21 | 13 | 1,933 | 1,921 | -0.6% | +0.2% | -2.3% to +3.3% | not proven | not measured |
| who calls it | cache breaks | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | time to the first answer in ms | 21 | 13 | 184,398 | 168,636 | -8.5% | -10.6% | -42.5% to +8.2% | not proven | not measured |
| who calls it | time in tools in ms | 21 | 13 | 5,291 | 5,518 | +4.3% | +18.4% | -16.7% to +58.9% | not proven | not measured |
| who calls it | steps | 21 | 13 | 69 | 63 | -8.7% | -6.5% | -18.1% to +6.8% | not proven | not measured |
| who calls it | tool calls | 21 | 13 | 51 | 43 | -15.7% | -10.5% | -27.1% to +10.9% | not proven | not measured |
| who calls it | commands that asked the internet | 21 | 13 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| who calls it | fresh input tokens | 21 | 13 | 469,471 | 485,614 | +3.4% | +2.6% | -7.7% to +9.7% | not proven | not measured |
| who calls it | cached input tokens | 21 | 13 | 952,548 | 849,818 | -10.8% | -6.1% | -24.6% to +19.8% | not proven | not measured |
| who calls it | output tokens | 21 | 13 | 18,876 | 18,902 | +0.1% | +2.4% | -13.3% to +20.1% | not proven | not measured |
| who calls it | thinking tokens | 21 | 13 | 4,025 | 5,894 | +46.4% | +69.5% | +31.2% to +124.6% | more thinking tokens | not measured |
| how one function reaches another | cost in dollars | 21 | 15 | 2.5899 | 2.639 | +1.9% | +3.4% | -3.0% to +9.2% | not proven | not measured |
| how one function reaches another | total time in ms | 21 | 15 | 250,622 | 240,242 | -4.1% | -1.9% | -11.1% to +6.9% | not proven | not measured |
| how one function reaches another | time waiting for the model in ms | 21 | 15 | 228,242 | 216,653 | -5.1% | -2.0% | -11.6% to +7.8% | not proven | not measured |
| how one function reaches another | time waiting for the first token in ms | 21 | 15 | 68,878 | 70,881 | +2.9% | +4.6% | -9.4% to +21.2% | not proven | not measured |
| how one function reaches another | time of the model at work in ms | 21 | 15 | 163,392 | 147,915 | -9.5% | -3.0% | -16.4% to +16.1% | not proven | not measured |
| how one function reaches another | rest of the time in ms | 21 | 15 | 12,865 | 12,614 | -2.0% | -1.8% | -13.9% to +10.6% | not proven | not measured |
| how one function reaches another | requests | 21 | 15 | 76 | 74 | -2.6% | -1.4% | -8.8% to +9.2% | not proven | not measured |
| how one function reaches another | reasoning calls | 21 | 15 | 36 | 47 | +30.6% | +41.3% | +17.7% to +84.0% | more reasoning calls | not measured |
| how one function reaches another | tokens from the cache in percent | 21 | 15 | 1,366 | 1,351 | -1.1% | -0.2% | -4.8% to +5.4% | not proven | not measured |
| how one function reaches another | tokens from the cache after the first request in percent | 21 | 15 | 1,821 | 1,817 | -0.2% | 0.0% | -2.8% to +3.7% | not proven | not measured |
| how one function reaches another | cache breaks | 21 | 15 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 21 jobs have any) | not measured |
| how one function reaches another | time to the first answer in ms | 21 | 15 | 233,083 | 220,960 | -5.2% | -2.8% | -11.7% to +6.5% | not proven | not measured |
| how one function reaches another | time in tools in ms | 21 | 15 | 5,487 | 8,832 | +61.0% | +75.1% | +38.4% to +108.0% | slower | not measured |
| how one function reaches another | steps | 21 | 15 | 76 | 74 | -2.6% | -1.4% | -8.8% to +9.2% | not proven | not measured |
| how one function reaches another | tool calls | 21 | 15 | 57 | 53 | -7.0% | -4.1% | -14.3% to +11.9% | not proven | not measured |
| how one function reaches another | commands that asked the internet | 21 | 15 | 1 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 21 jobs have any) | not measured |
| how one function reaches another | fresh input tokens | 21 | 15 | 547,128 | 564,106 | +3.1% | +4.6% | -1.5% to +10.2% | not proven | not measured |
| how one function reaches another | cached input tokens | 21 | 15 | 1,163,992 | 1,166,186 | +0.2% | +3.3% | -9.0% to +24.2% | not proven | not measured |
| how one function reaches another | output tokens | 21 | 15 | 28,529 | 26,626 | -6.7% | -2.7% | -13.8% to +9.9% | not proven | not measured |
| how one function reaches another | thinking tokens | 21 | 15 | 9,141 | 8,482 | -7.2% | +2.5% | -20.9% to +32.9% | not proven | not measured |

## Every item: cost in dollars

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 0.207135 | 0.169217 | 0.167665 |
| `act-breaks-2` | 0.111358 | 0.120141 | 0.106259 |
| `act-callers-1` | 0.180978 | 0.150622 | 0.184495 |
| `act-path` | 0.140684 | 0.112478 | 0.106344 |
| `act-path-2` | 0.124738 | 0.124912 | 0.115545 |
| `alacritty-breaks-1` | 0.128113 | 0.163554 | 0.133072 |
| `alacritty-breaks-2` | 0.177261 | 0.1669 | 0.162095 |
| `alacritty-callers-1` | 0.080834 | 0.0879572 | 0.0837577 |
| `alacritty-callers-2` | 0.0933347 | 0.133779 | 0.0950622 |
| `alacritty-path` | 0.102487 | 0.110105 | 0.116529 |
| `code-server-breaks-2` | 0.12469 | 0.13551 | 0.0933217 |
| `code-server-callers-2` | 0.082979 | 0.0812171 | 0.0790965 |
| `code-server-path` | 0.113335 | 0.11367 | 0.0797288 |
| `code-server-path-2` | 0.105753 | 0.122745 | 0.0790426 |
| `dive-breaks-1` | 0.122863 | 0.138979 | 0.0904369 |
| `dive-breaks-2` | 0.161595 | 0.151847 | 0.0974822 |
| `dive-path` | 0.101842 | 0.101316 | 0.0799198 |
| `dive-path-2` | 0.13338 | 0.111678 | 0.0981494 |
| `etcd-breaks-2` | 0.117758 | 0.117697 | 0.123505 |
| `etcd-callers-1` | 0.0946897 | 0.0981485 | 0.100106 |
| `etcd-callers-2` | 0.109091 | 0.121823 | 0.12287 |
| `etcd-path` | 0.109682 | 0.123719 | 0.0996432 |
| `etcd-path-2` | 0.0918522 | 0.0966238 | 0.0840638 |
| `fd-breaks-1` | 0.140399 | 0.131621 | 0.147513 |
| `fd-breaks-2` | 0.104267 | 0.131018 | 0.10029 |
| `fd-callers-1` | 0.0851318 | 0.102325 | 0.084055 |
| `fd-path` | 0.133358 | 0.119691 | 0.112888 |
| `frp-breaks-1` | 0.127218 | 0.132237 | 0.0844166 |
| `frp-breaks-2` | 0.140061 | 0.176113 | 0.085291 |
| `frp-callers-1` | 0.0794229 | 0.0841444 | 0.0815142 |
| `frp-path` | 0.204023 | 0.205375 | 0.158534 |
| `hugo-breaks-2` | 0.144182 | 0.150533 | 0.166797 |
| `hugo-callers-1` | 0.091543 | 0.0970669 | 0.104762 |
| `hugo-callers-2` | 0.103317 | 0.102988 | 0.0841441 |
| `hugo-path` | 0.120829 | 0.149466 | 0.0858909 |
| `lazydocker-breaks-1` | 0.0976446 | 0.1024 | 0.0815097 |
| `lazydocker-breaks-2` | 0.134888 | 0.160875 | 0.135626 |
| `lazydocker-callers-1` | 0.0884005 | 0.0797872 | 0.0785448 |
| `lazydocker-callers-2` | 0.0848575 | 0.0920708 | 0.0901826 |
| `lazydocker-path` | 0.0976647 | 0.111558 | 0.0804182 |
| `manim-breaks-1` | 0.142561 | 0.113575 | 0.0942591 |
| `manim-breaks-2` | 0.10519 | 0.144055 | 0.0888094 |
| `manim-callers-1` | 0.123231 | 0.0987487 | 0.0786127 |
| `manim-callers-2` | 0.129068 | 0.122836 | 0.0837538 |
| `manim-path` | 0.18886 | 0.163326 | 0.134107 |
| `tailwindcss-breaks-2` | 0.123695 | 0.122454 | 0.0939055 |
| `tailwindcss-callers-1` | 0.149861 | 0.119001 | 0.079793 |
| `tailwindcss-path` | 0.16481 | 0.151336 | 0.129367 |
| `tailwindcss-path-2` | 0.122825 | 0.142048 | 0.112335 |
| `tauri-breaks-1` | 0.104575 | 0.104416 | 0.0877422 |
| `tauri-breaks-2` | 0.194079 | 0.180122 | 0.223945 |
| `tauri-path` | 0.112875 | 0.113158 | 0.122117 |
| `tauri-path-2` | 0.106334 | 0.118104 | 0.0940623 |
| `vue-breaks-2` | 0.131678 | 0.144107 | 0.100995 |
| `vue-callers-1` | 0.0834538 | 0.0945009 | 0.0776883 |
| `vue-callers-2` | 0.109213 | 0.124752 | 0.0885945 |
| `vue-path` | 0.0956577 | 0.100516 | 0.0834617 |
| `whisper-breaks-1` | 0.148716 | 0.150521 | 0.102098 |
| `whisper-breaks-2` | 0.0970599 | 0.107148 | 0.0815174 |
| `whisper-callers-1` | 0.0788711 | 0.0841861 | 0.0881845 |
| `whisper-callers-2` | 0.137021 | 0.148201 | 0.116423 |
| `whisper-path` | 0.116073 | 0.130187 | 0.0804767 |
| `youtube-dl-breaks-1` | 0.129417 | 0.143988 | 0.10622 |
| `youtube-dl-breaks-2` | 0.134575 | 0.140088 | 0.123106 |
| `youtube-dl-callers-1` | 0.0815766 | 0.087855 | 0.0844201 |
| `youtube-dl-callers-2` | 0.0947487 | 0.104196 | 0.0996686 |
| `youtube-dl-path` | 0.102836 | 0.116998 | 0.106281 |

## Every item: total time in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 42,292 | 18,812 | 30,711 |
| `act-breaks-2` | 9,841 | 9,895 | 10,019 |
| `act-callers-1` | 17,386 | 15,200 | 17,758 |
| `act-path` | 9,060 | 8,208 | 8,413 |
| `act-path-2` | 11,300 | 10,799 | 13,559 |
| `alacritty-breaks-1` | 12,712 | 12,550 | 29,767 |
| `alacritty-breaks-2` | 26,305 | 25,959 | 22,812 |
| `alacritty-callers-1` | 4,593 | 4,586 | 6,924 |
| `alacritty-callers-2` | 9,955 | 9,461 | 9,702 |
| `alacritty-path` | 8,042 | 8,052 | 19,129 |
| `code-server-breaks-2` | 12,122 | 12,534 | 10,856 |
| `code-server-callers-2` | 5,718 | 3,995 | 4,714 |
| `code-server-path` | 7,328 | 8,792 | 5,252 |
| `code-server-path-2` | 7,945 | 8,124 | 4,355 |
| `dive-breaks-1` | 13,973 | 12,394 | 9,829 |
| `dive-breaks-2` | 16,994 | 18,676 | 16,578 |
| `dive-path` | 6,801 | 7,271 | 4,772 |
| `dive-path-2` | 8,536 | 7,300 | 10,741 |
| `etcd-breaks-2` | 17,824 | 14,895 | 20,473 |
| `etcd-callers-1` | 8,525 | 7,437 | 10,392 |
| `etcd-callers-2` | 12,988 | 14,750 | 19,702 |
| `etcd-path` | 14,980 | 13,524 | 13,219 |
| `etcd-path-2` | 11,103 | 9,205 | 7,401 |
| `fd-breaks-1` | 13,597 | 13,286 | 27,090 |
| `fd-breaks-2` | 10,612 | 9,656 | 13,561 |
| `fd-callers-1` | 5,105 | 7,543 | 9,289 |
| `fd-path` | 13,216 | 9,697 | 13,916 |
| `frp-breaks-1` | 7,785 | 6,819 | 5,767 |
| `frp-breaks-2` | 18,778 | 23,258 | 8,011 |
| `frp-callers-1` | 6,249 | 6,271 | 6,828 |
| `frp-path` | 29,545 | 29,708 | 27,431 |
| `hugo-breaks-2` | 21,451 | 16,588 | 27,291 |
| `hugo-callers-1` | 7,985 | 7,953 | 12,232 |
| `hugo-callers-2` | 9,244 | 7,893 | 4,894 |
| `hugo-path` | 11,965 | 15,020 | 5,884 |
| `lazydocker-breaks-1` | 15,202 | 12,749 | 7,096 |
| `lazydocker-breaks-2` | 22,626 | 22,912 | 31,684 |
| `lazydocker-callers-1` | 5,872 | 3,669 | 4,411 |
| `lazydocker-callers-2` | 6,465 | 6,225 | 7,936 |
| `lazydocker-path` | 11,308 | 13,483 | 4,761 |
| `manim-breaks-1` | 18,357 | 12,073 | 11,348 |
| `manim-breaks-2` | 12,603 | 18,136 | 10,546 |
| `manim-callers-1` | 12,110 | 6,449 | 4,000 |
| `manim-callers-2` | 18,372 | 14,978 | 9,980 |
| `manim-path` | 25,515 | 19,747 | 20,384 |
| `tailwindcss-breaks-2` | 16,352 | 13,612 | 13,778 |
| `tailwindcss-callers-1` | 8,802 | 10,346 | 4,578 |
| `tailwindcss-path` | 11,720 | 10,175 | 17,444 |
| `tailwindcss-path-2` | 10,393 | 11,369 | 16,109 |
| `tauri-breaks-1` | 9,604 | 9,611 | 9,673 |
| `tauri-breaks-2` | 35,771 | 32,720 | 51,870 |
| `tauri-path` | 11,687 | 8,216 | 15,854 |
| `tauri-path-2` | 10,294 | 9,043 | 9,246 |
| `vue-breaks-2` | 17,546 | 19,001 | 13,011 |
| `vue-callers-1` | 5,468 | 6,446 | 3,854 |
| `vue-callers-2` | 8,610 | 11,610 | 7,404 |
| `vue-path` | 6,369 | 7,171 | 6,811 |
| `whisper-breaks-1` | 17,150 | 14,575 | 14,029 |
| `whisper-breaks-2` | 9,496 | 10,220 | 5,771 |
| `whisper-callers-1` | 4,549 | 4,866 | 8,400 |
| `whisper-callers-2` | 12,617 | 15,851 | 14,950 |
| `whisper-path` | 8,747 | 10,120 | 4,921 |
| `youtube-dl-breaks-1` | 13,329 | 17,808 | 15,223 |
| `youtube-dl-breaks-2` | 18,330 | 17,969 | 22,430 |
| `youtube-dl-callers-1` | 5,817 | 5,910 | 6,096 |
| `youtube-dl-callers-2` | 8,592 | 9,381 | 11,359 |
| `youtube-dl-path` | 14,768 | 15,218 | 15,692 |

## Every item: time waiting for the model in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 33,926 | 17,657 | 24,097 |
| `act-breaks-2` | 8,485 | 8,544 | 8,127 |
| `act-callers-1` | 16,822 | 14,549 | 15,683 |
| `act-path` | 8,505 | 7,616 | 6,865 |
| `act-path-2` | 10,598 | 10,067 | 9,373 |
| `alacritty-breaks-1` | 11,843 | 11,777 | 19,837 |
| `alacritty-breaks-2` | 25,201 | 24,880 | 20,097 |
| `alacritty-callers-1` | 3,956 | 3,917 | 4,163 |
| `alacritty-callers-2` | 9,035 | 8,576 | 7,331 |
| `alacritty-path` | 7,411 | 7,420 | 12,018 |
| `code-server-breaks-2` | 11,463 | 11,912 | 9,023 |
| `code-server-callers-2` | 5,171 | 3,512 | 3,501 |
| `code-server-path` | 6,035 | 7,305 | 3,142 |
| `code-server-path-2` | 7,370 | 7,451 | 2,881 |
| `dive-breaks-1` | 13,229 | 11,576 | 7,755 |
| `dive-breaks-2` | 15,484 | 14,706 | 10,095 |
| `dive-path` | 6,078 | 6,336 | 3,245 |
| `dive-path-2` | 7,556 | 6,306 | 7,075 |
| `etcd-breaks-2` | 15,257 | 13,623 | 15,908 |
| `etcd-callers-1` | 5,866 | 6,757 | 6,058 |
| `etcd-callers-2` | 11,126 | 13,171 | 13,197 |
| `etcd-path` | 12,916 | 11,500 | 8,167 |
| `etcd-path-2` | 6,260 | 5,935 | 3,900 |
| `fd-breaks-1` | 12,562 | 12,212 | 18,851 |
| `fd-breaks-2` | 9,769 | 8,696 | 9,229 |
| `fd-callers-1` | 4,054 | 6,450 | 5,225 |
| `fd-path` | 12,745 | 9,035 | 8,358 |
| `frp-breaks-1` | 6,715 | 5,661 | 4,568 |
| `frp-breaks-2` | 16,144 | 20,964 | 4,449 |
| `frp-callers-1` | 3,196 | 3,821 | 2,599 |
| `frp-path` | 27,076 | 25,149 | 20,131 |
| `hugo-breaks-2` | 20,061 | 15,804 | 20,269 |
| `hugo-callers-1` | 6,556 | 6,225 | 8,591 |
| `hugo-callers-2` | 7,554 | 7,037 | 2,985 |
| `hugo-path` | 11,287 | 14,388 | 3,453 |
| `lazydocker-breaks-1` | 10,225 | 9,811 | 3,944 |
| `lazydocker-breaks-2` | 16,751 | 20,596 | 18,834 |
| `lazydocker-callers-1` | 5,203 | 2,853 | 2,411 |
| `lazydocker-callers-2` | 5,276 | 5,471 | 5,797 |
| `lazydocker-path` | 10,541 | 12,750 | 3,003 |
| `manim-breaks-1` | 17,586 | 11,086 | 8,325 |
| `manim-breaks-2` | 12,054 | 17,330 | 9,139 |
| `manim-callers-1` | 11,567 | 5,900 | 2,885 |
| `manim-callers-2` | 17,018 | 13,944 | 7,187 |
| `manim-path` | 24,835 | 18,982 | 17,416 |
| `tailwindcss-breaks-2` | 14,523 | 11,652 | 9,421 |
| `tailwindcss-callers-1` | 8,137 | 9,790 | 3,506 |
| `tailwindcss-path` | 11,206 | 9,590 | 13,944 |
| `tailwindcss-path-2` | 9,847 | 10,670 | 12,223 |
| `tauri-breaks-1` | 8,583 | 8,650 | 7,431 |
| `tauri-breaks-2` | 33,682 | 31,260 | 39,490 |
| `tauri-path` | 11,045 | 7,586 | 11,845 |
| `tauri-path-2` | 9,684 | 8,464 | 6,853 |
| `vue-breaks-2` | 16,425 | 17,597 | 10,914 |
| `vue-callers-1` | 4,915 | 5,511 | 2,068 |
| `vue-callers-2` | 8,102 | 10,956 | 5,746 |
| `vue-path` | 5,303 | 6,372 | 4,538 |
| `whisper-breaks-1` | 16,497 | 13,829 | 11,273 |
| `whisper-breaks-2` | 8,953 | 9,336 | 4,723 |
| `whisper-callers-1` | 3,806 | 4,283 | 6,018 |
| `whisper-callers-2` | 12,093 | 15,212 | 12,739 |
| `whisper-path` | 8,064 | 9,423 | 3,782 |
| `youtube-dl-breaks-1` | 12,808 | 17,053 | 12,490 |
| `youtube-dl-breaks-2` | 17,260 | 17,032 | 17,543 |
| `youtube-dl-callers-1` | 4,980 | 5,353 | 4,120 |
| `youtube-dl-callers-2` | 7,843 | 8,637 | 8,296 |
| `youtube-dl-path` | 13,880 | 14,308 | 12,728 |

## Every item: time waiting for the first token in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 8,574 | 4,477 | 5,065 |
| `act-breaks-2` | 3,266 | 3,158 | 2,652 |
| `act-callers-1` | 4,383 | 3,723 | 3,656 |
| `act-path` | 2,369 | 2,478 | 2,205 |
| `act-path-2` | 2,627 | 2,528 | 2,718 |
| `alacritty-breaks-1` | 3,437 | 3,680 | 6,210 |
| `alacritty-breaks-2` | 5,083 | 5,527 | 4,411 |
| `alacritty-callers-1` | 1,824 | 1,638 | 2,396 |
| `alacritty-callers-2` | 3,732 | 2,841 | 2,489 |
| `alacritty-path` | 4,872 | 2,595 | 5,582 |
| `code-server-breaks-2` | 3,745 | 3,945 | 2,478 |
| `code-server-callers-2` | 3,371 | 1,645 | 2,094 |
| `code-server-path` | 3,037 | 2,889 | 1,654 |
| `code-server-path-2` | 2,447 | 2,735 | 1,681 |
| `dive-breaks-1` | 5,719 | 3,764 | 2,588 |
| `dive-breaks-2` | 5,476 | 5,033 | 3,422 |
| `dive-path` | 3,044 | 3,351 | 1,999 |
| `dive-path-2` | 2,304 | 2,786 | 3,350 |
| `etcd-breaks-2` | 3,606 | 3,485 | 4,358 |
| `etcd-callers-1` | 2,513 | 2,984 | 2,740 |
| `etcd-callers-2` | 3,417 | 3,943 | 5,255 |
| `etcd-path` | 2,560 | 3,222 | 2,966 |
| `etcd-path-2` | 2,620 | 2,508 | 1,826 |
| `fd-breaks-1` | 3,085 | 3,032 | 6,845 |
| `fd-breaks-2` | 3,764 | 3,382 | 3,742 |
| `fd-callers-1` | 2,101 | 2,734 | 3,329 |
| `fd-path` | 3,476 | 3,661 | 4,584 |
| `frp-breaks-1` | 3,730 | 2,957 | 2,476 |
| `frp-breaks-2` | 6,216 | 6,864 | 1,513 |
| `frp-callers-1` | 1,874 | 1,886 | 2,067 |
| `frp-path` | 8,885 | 9,042 | 5,094 |
| `hugo-breaks-2` | 3,955 | 2,987 | 4,697 |
| `hugo-callers-1` | 2,741 | 2,442 | 3,805 |
| `hugo-callers-2` | 2,520 | 2,673 | 1,681 |
| `hugo-path` | 2,279 | 4,123 | 1,882 |
| `lazydocker-breaks-1` | 3,609 | 3,684 | 1,799 |
| `lazydocker-breaks-2` | 4,353 | 5,553 | 6,179 |
| `lazydocker-callers-1` | 2,406 | 1,552 | 1,924 |
| `lazydocker-callers-2` | 2,628 | 2,582 | 2,642 |
| `lazydocker-path` | 3,368 | 3,197 | 2,654 |
| `manim-breaks-1` | 5,673 | 3,713 | 3,640 |
| `manim-breaks-2` | 3,539 | 5,249 | 1,599 |
| `manim-callers-1` | 5,011 | 2,600 | 1,787 |
| `manim-callers-2` | 5,332 | 4,502 | 2,083 |
| `manim-path` | 5,208 | 5,475 | 4,218 |
| `tailwindcss-breaks-2` | 4,387 | 3,614 | 3,687 |
| `tailwindcss-callers-1` | 2,760 | 2,653 | 1,694 |
| `tailwindcss-path` | 3,850 | 3,106 | 5,686 |
| `tailwindcss-path-2` | 2,615 | 2,638 | 3,599 |
| `tauri-breaks-1` | 2,311 | 3,292 | 2,393 |
| `tauri-breaks-2` | 6,725 | 7,779 | 10,671 |
| `tauri-path` | 3,323 | 2,508 | 4,117 |
| `tauri-path-2` | 2,278 | 2,322 | 2,550 |
| `vue-breaks-2` | 3,629 | 4,662 | 2,386 |
| `vue-callers-1` | 3,565 | 2,564 | 1,682 |
| `vue-callers-2` | 2,418 | 3,557 | 2,589 |
| `vue-path` | 2,471 | 2,223 | 1,724 |
| `whisper-breaks-1` | 4,219 | 3,579 | 3,510 |
| `whisper-breaks-2` | 3,515 | 3,357 | 1,613 |
| `whisper-callers-1` | 1,623 | 1,573 | 2,247 |
| `whisper-callers-2` | 3,181 | 3,459 | 3,348 |
| `whisper-path` | 2,277 | 3,333 | 1,654 |
| `youtube-dl-breaks-1` | 3,164 | 6,008 | 4,248 |
| `youtube-dl-breaks-2` | 3,016 | 3,150 | 4,140 |
| `youtube-dl-callers-1` | 2,537 | 2,826 | 2,437 |
| `youtube-dl-callers-2` | 3,184 | 3,119 | 3,166 |
| `youtube-dl-path` | 2,968 | 4,161 | 3,700 |

## Every item: time of the model at work in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 25,392 | 13,288 | 19,085 |
| `act-breaks-2` | 5,619 | 5,366 | 5,460 |
| `act-callers-1` | 12,415 | 10,805 | 12,004 |
| `act-path` | 6,144 | 5,128 | 4,655 |
| `act-path-2` | 7,993 | 7,534 | 6,648 |
| `alacritty-breaks-1` | 8,534 | 8,099 | 13,564 |
| `alacritty-breaks-2` | 20,134 | 19,353 | 15,664 |
| `alacritty-callers-1` | 2,210 | 2,292 | 1,772 |
| `alacritty-callers-2` | 5,369 | 5,749 | 4,863 |
| `alacritty-path` | 2,634 | 4,835 | 6,420 |
| `code-server-breaks-2` | 7,725 | 7,954 | 6,583 |
| `code-server-callers-2` | 1,740 | 1,867 | 1,412 |
| `code-server-path` | 3,014 | 4,497 | 1,587 |
| `code-server-path-2` | 4,928 | 4,720 | 1,216 |
| `dive-breaks-1` | 7,477 | 7,834 | 5,171 |
| `dive-breaks-2` | 10,172 | 9,895 | 6,840 |
| `dive-path` | 3,055 | 3,010 | 1,261 |
| `dive-path-2` | 5,277 | 3,522 | 3,740 |
| `etcd-breaks-2` | 13,438 | 10,128 | 11,525 |
| `etcd-callers-1` | 4,722 | 3,768 | 3,306 |
| `etcd-callers-2` | 8,015 | 9,254 | 7,981 |
| `etcd-path` | 10,367 | 8,198 | 5,190 |
| `etcd-path-2` | 6,490 | 5,233 | 3,447 |
| `fd-breaks-1` | 9,447 | 9,238 | 12,005 |
| `fd-breaks-2` | 6,001 | 5,315 | 5,484 |
| `fd-callers-1` | 1,949 | 3,806 | 1,907 |
| `fd-path` | 9,258 | 5,369 | 3,777 |
| `frp-breaks-1` | 3,222 | 2,708 | 2,108 |
| `frp-breaks-2` | 10,513 | 14,131 | 3,083 |
| `frp-callers-1` | 1,667 | 2,165 | 664 |
| `frp-path` | 18,470 | 16,266 | 15,206 |
| `hugo-breaks-2` | 16,522 | 12,836 | 15,543 |
| `hugo-callers-1` | 4,435 | 3,780 | 4,770 |
| `hugo-callers-2` | 5,977 | 4,362 | 1,361 |
| `hugo-path` | 9,177 | 10,268 | 1,563 |
| `lazydocker-breaks-1` | 9,125 | 6,180 | 2,204 |
| `lazydocker-breaks-2` | 15,767 | 16,032 | 12,960 |
| `lazydocker-callers-1` | 2,875 | 1,316 | 472 |
| `lazydocker-callers-2` | 2,781 | 2,937 | 3,177 |
| `lazydocker-path` | 7,401 | 9,557 | 384 |
| `manim-breaks-1` | 11,892 | 7,367 | 4,701 |
| `manim-breaks-2` | 8,502 | 12,060 | 7,550 |
| `manim-callers-1` | 6,531 | 3,307 | 1,103 |
| `manim-callers-2` | 11,839 | 9,480 | 5,092 |
| `manim-path` | 19,584 | 13,498 | 13,188 |
| `tailwindcss-breaks-2` | 10,132 | 8,117 | 5,756 |
| `tailwindcss-callers-1` | 5,376 | 7,139 | 1,821 |
| `tailwindcss-path` | 7,337 | 6,493 | 8,229 |
| `tailwindcss-path-2` | 7,243 | 8,040 | 8,665 |
| `tauri-breaks-1` | 6,513 | 5,391 | 5,058 |
| `tauri-breaks-2` | 27,773 | 23,653 | 29,010 |
| `tauri-path` | 7,775 | 5,095 | 7,732 |
| `tauri-path-2` | 7,449 | 6,149 | 4,316 |
| `vue-breaks-2` | 12,874 | 12,940 | 8,548 |
| `vue-callers-1` | 1,356 | 3,005 | 433 |
| `vue-callers-2` | 5,669 | 7,394 | 3,152 |
| `vue-path` | 3,084 | 4,242 | 2,879 |
| `whisper-breaks-1` | 12,261 | 10,241 | 7,754 |
| `whisper-breaks-2` | 5,440 | 6,003 | 3,112 |
| `whisper-callers-1` | 2,243 | 2,717 | 3,776 |
| `whisper-callers-2` | 8,923 | 11,741 | 9,372 |
| `whisper-path` | 5,800 | 6,091 | 2,145 |
| `youtube-dl-breaks-1` | 9,655 | 11,024 | 8,227 |
| `youtube-dl-breaks-2` | 14,417 | 13,887 | 13,506 |
| `youtube-dl-callers-1` | 2,474 | 2,528 | 1,694 |
| `youtube-dl-callers-2` | 4,661 | 5,530 | 5,131 |
| `youtube-dl-path` | 10,912 | 10,170 | 9,040 |

## Every item: rest of the time in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 715 | 633 | 631 |
| `act-breaks-2` | 412 | 512 | 516 |
| `act-callers-1` | 417 | 427 | 439 |
| `act-path` | 453 | 446 | 450 |
| `act-path-2` | 593 | 586 | 549 |
| `alacritty-breaks-1` | 513 | 502 | 609 |
| `alacritty-breaks-2` | 621 | 596 | 551 |
| `alacritty-callers-1` | 460 | 462 | 677 |
| `alacritty-callers-2` | 749 | 681 | 658 |
| `alacritty-path` | 441 | 417 | 484 |
| `code-server-breaks-2` | 502 | 448 | 442 |
| `code-server-callers-2` | 491 | 420 | 428 |
| `code-server-path` | 498 | 679 | 632 |
| `code-server-path-2` | 490 | 478 | 501 |
| `dive-breaks-1` | 494 | 499 | 448 |
| `dive-breaks-2` | 1,023 | 1,038 | 1,759 |
| `dive-path` | 618 | 751 | 891 |
| `dive-path-2` | 658 | 867 | 636 |
| `etcd-breaks-2` | 483 | 920 | 550 |
| `etcd-callers-1` | 560 | 486 | 492 |
| `etcd-callers-2` | 821 | 710 | 694 |
| `etcd-path` | 969 | 798 | 905 |
| `etcd-path-2` | 1,303 | 478 | 630 |
| `fd-breaks-1` | 973 | 746 | 838 |
| `fd-breaks-2` | 697 | 704 | 702 |
| `fd-callers-1` | 915 | 798 | 931 |
| `fd-path` | 419 | 539 | 444 |
| `frp-breaks-1` | 562 | 954 | 418 |
| `frp-breaks-2` | 929 | 557 | 543 |
| `frp-callers-1` | 1,461 | 1,606 | 871 |
| `frp-path` | 1,232 | 1,795 | 1,395 |
| `hugo-breaks-2` | 473 | 489 | 508 |
| `hugo-callers-1` | 628 | 1,132 | 620 |
| `hugo-callers-2` | 509 | 480 | 487 |
| `hugo-path` | 425 | 420 | 435 |
| `lazydocker-breaks-1` | 2,217 | 1,925 | 1,312 |
| `lazydocker-breaks-2` | 726 | 741 | 568 |
| `lazydocker-callers-1` | 439 | 691 | 691 |
| `lazydocker-callers-2` | 945 | 560 | 663 |
| `lazydocker-path` | 413 | 459 | 451 |
| `manim-breaks-1` | 607 | 460 | 485 |
| `manim-breaks-2` | 453 | 465 | 500 |
| `manim-callers-1` | 437 | 409 | 410 |
| `manim-callers-2` | 944 | 723 | 597 |
| `manim-path` | 532 | 464 | 479 |
| `tailwindcss-breaks-2` | 1,583 | 1,353 | 1,205 |
| `tailwindcss-callers-1` | 582 | 404 | 415 |
| `tailwindcss-path` | 427 | 433 | 425 |
| `tailwindcss-path-2` | 469 | 465 | 1,068 |
| `tauri-breaks-1` | 671 | 663 | 628 |
| `tauri-breaks-2` | 507 | 558 | 765 |
| `tauri-path` | 514 | 489 | 489 |
| `tauri-path-2` | 501 | 448 | 441 |
| `vue-breaks-2` | 729 | 943 | 518 |
| `vue-callers-1` | 468 | 595 | 539 |
| `vue-callers-2` | 429 | 450 | 437 |
| `vue-path` | 569 | 476 | 573 |
| `whisper-breaks-1` | 471 | 435 | 488 |
| `whisper-breaks-2` | 447 | 466 | 437 |
| `whisper-callers-1` | 473 | 433 | 447 |
| `whisper-callers-2` | 436 | 459 | 407 |
| `whisper-path` | 611 | 526 | 475 |
| `youtube-dl-breaks-1` | 416 | 420 | 423 |
| `youtube-dl-breaks-2` | 445 | 432 | 463 |
| `youtube-dl-callers-1` | 718 | 445 | 472 |
| `youtube-dl-callers-2` | 501 | 493 | 432 |
| `youtube-dl-path` | 730 | 600 | 591 |

## Every item: requests

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 10 | 5 | 6 |
| `act-breaks-2` | 4 | 4 | 3 |
| `act-callers-1` | 5 | 4 | 4 |
| `act-path` | 3 | 3 | 3 |
| `act-path-2` | 3 | 3 | 3 |
| `alacritty-breaks-1` | 4 | 4 | 7 |
| `alacritty-breaks-2` | 6 | 6 | 5 |
| `alacritty-callers-1` | 2 | 2 | 3 |
| `alacritty-callers-2` | 4 | 3 | 3 |
| `alacritty-path` | 4 | 3 | 6 |
| `code-server-breaks-2` | 4 | 4 | 3 |
| `code-server-callers-2` | 3 | 2 | 2 |
| `code-server-path` | 4 | 3 | 2 |
| `code-server-path-2` | 3 | 3 | 2 |
| `dive-breaks-1` | 5 | 4 | 3 |
| `dive-breaks-2` | 5 | 4 | 3 |
| `dive-path` | 3 | 3 | 2 |
| `dive-path-2` | 3 | 3 | 4 |
| `etcd-breaks-2` | 3 | 3 | 4 |
| `etcd-callers-1` | 3 | 3 | 3 |
| `etcd-callers-2` | 4 | 4 | 6 |
| `etcd-path` | 3 | 3 | 3 |
| `etcd-path-2` | 3 | 3 | 2 |
| `fd-breaks-1` | 3 | 3 | 7 |
| `fd-breaks-2` | 4 | 4 | 4 |
| `fd-callers-1` | 2 | 3 | 3 |
| `fd-path` | 3 | 3 | 4 |
| `frp-breaks-1` | 3 | 3 | 2 |
| `frp-breaks-2` | 6 | 7 | 2 |
| `frp-callers-1` | 2 | 2 | 2 |
| `frp-path` | 8 | 9 | 6 |
| `hugo-breaks-2` | 4 | 3 | 5 |
| `hugo-callers-1` | 3 | 3 | 4 |
| `hugo-callers-2` | 3 | 3 | 2 |
| `hugo-path` | 3 | 4 | 2 |
| `lazydocker-breaks-1` | 4 | 4 | 2 |
| `lazydocker-breaks-2` | 5 | 6 | 7 |
| `lazydocker-callers-1` | 3 | 2 | 2 |
| `lazydocker-callers-2` | 3 | 3 | 3 |
| `lazydocker-path` | 4 | 4 | 2 |
| `manim-breaks-1` | 7 | 4 | 4 |
| `manim-breaks-2` | 4 | 6 | 2 |
| `manim-callers-1` | 6 | 3 | 2 |
| `manim-callers-2` | 5 | 4 | 2 |
| `manim-path` | 6 | 5 | 5 |
| `tailwindcss-breaks-2` | 5 | 4 | 4 |
| `tailwindcss-callers-1` | 3 | 3 | 2 |
| `tailwindcss-path` | 4 | 3 | 5 |
| `tailwindcss-path-2` | 3 | 3 | 4 |
| `tauri-breaks-1` | 3 | 4 | 3 |
| `tauri-breaks-2` | 6 | 7 | 9 |
| `tauri-path` | 4 | 3 | 5 |
| `tauri-path-2` | 3 | 3 | 3 |
| `vue-breaks-2` | 4 | 5 | 3 |
| `vue-callers-1` | 3 | 3 | 2 |
| `vue-callers-2` | 3 | 4 | 3 |
| `vue-path` | 3 | 3 | 2 |
| `whisper-breaks-1` | 4 | 4 | 4 |
| `whisper-breaks-2` | 4 | 4 | 2 |
| `whisper-callers-1` | 2 | 2 | 3 |
| `whisper-callers-2` | 4 | 4 | 4 |
| `whisper-path` | 3 | 4 | 2 |
| `youtube-dl-breaks-1` | 3 | 6 | 4 |
| `youtube-dl-breaks-2` | 3 | 3 | 4 |
| `youtube-dl-callers-1` | 3 | 3 | 3 |
| `youtube-dl-callers-2` | 3 | 3 | 4 |
| `youtube-dl-path` | 3 | 3 | 3 |

## Every item: reasoning calls

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 7 | 4 | 4 |
| `act-breaks-2` | 2 | 2 | 2 |
| `act-callers-1` | 4 | 3 | 3 |
| `act-path` | 1 | 2 | 2 |
| `act-path-2` | 2 | 2 | 2 |
| `alacritty-breaks-1` | 3 | 3 | 6 |
| `alacritty-breaks-2` | 3 | 4 | 4 |
| `alacritty-callers-1` | 1 | 1 | 1 |
| `alacritty-callers-2` | 3 | 2 | 2 |
| `alacritty-path` | 1 | 2 | 5 |
| `code-server-breaks-2` | 2 | 3 | 1 |
| `code-server-callers-2` | 1 | 1 | 1 |
| `code-server-path` | 3 | 2 | 1 |
| `code-server-path-2` | 1 | 2 | 1 |
| `dive-breaks-1` | 4 | 3 | 1 |
| `dive-breaks-2` | 3 | 3 | 2 |
| `dive-path` | 1 | 2 | 1 |
| `dive-path-2` | 1 | 2 | 3 |
| `etcd-breaks-2` | 2 | 2 | 2 |
| `etcd-callers-1` | 1 | 2 | 2 |
| `etcd-callers-2` | 2 | 3 | 5 |
| `etcd-path` | 1 | 2 | 2 |
| `etcd-path-2` | 2 | 2 | 1 |
| `fd-breaks-1` | 1 | 2 | 5 |
| `fd-breaks-2` | 2 | 3 | 3 |
| `fd-callers-1` | 1 | 2 | 2 |
| `fd-path` | 2 | 2 | 3 |
| `frp-breaks-1` | 2 | 2 | 1 |
| `frp-breaks-2` | 4 | 6 | 1 |
| `frp-callers-1` | 1 | 1 | 0 |
| `frp-path` | 5 | 5 | 5 |
| `hugo-breaks-2` | 3 | 2 | 3 |
| `hugo-callers-1` | 2 | 2 | 3 |
| `hugo-callers-2` | 2 | 2 | 1 |
| `hugo-path` | 1 | 3 | 1 |
| `lazydocker-breaks-1` | 2 | 3 | 1 |
| `lazydocker-breaks-2` | 4 | 5 | 5 |
| `lazydocker-callers-1` | 1 | 1 | 0 |
| `lazydocker-callers-2` | 2 | 2 | 2 |
| `lazydocker-path` | 2 | 2 | 0 |
| `manim-breaks-1` | 5 | 3 | 3 |
| `manim-breaks-2` | 2 | 5 | 1 |
| `manim-callers-1` | 4 | 2 | 1 |
| `manim-callers-2` | 3 | 3 | 1 |
| `manim-path` | 4 | 4 | 3 |
| `tailwindcss-breaks-2` | 4 | 3 | 2 |
| `tailwindcss-callers-1` | 2 | 2 | 1 |
| `tailwindcss-path` | 1 | 2 | 4 |
| `tailwindcss-path-2` | 2 | 2 | 3 |
| `tauri-breaks-1` | 1 | 3 | 1 |
| `tauri-breaks-2` | 4 | 6 | 8 |
| `tauri-path` | 2 | 2 | 3 |
| `tauri-path-2` | 1 | 1 | 2 |
| `vue-breaks-2` | 3 | 4 | 2 |
| `vue-callers-1` | 1 | 2 | 0 |
| `vue-callers-2` | 2 | 3 | 2 |
| `vue-path` | 1 | 1 | 1 |
| `whisper-breaks-1` | 2 | 3 | 3 |
| `whisper-breaks-2` | 3 | 3 | 1 |
| `whisper-callers-1` | 1 | 1 | 2 |
| `whisper-callers-2` | 2 | 3 | 2 |
| `whisper-path` | 1 | 3 | 1 |
| `youtube-dl-breaks-1` | 2 | 3 | 3 |
| `youtube-dl-breaks-2` | 1 | 2 | 2 |
| `youtube-dl-callers-1` | 2 | 2 | 2 |
| `youtube-dl-callers-2` | 2 | 2 | 2 |
| `youtube-dl-path` | 1 | 2 | 2 |

## Every item: tokens from the cache in percent

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 88.2868 | 75.7721 | 80.5093 |
| `act-breaks-2` | 72.7792 | 72.5033 | 64.8583 |
| `act-callers-1` | 74.9973 | 69.7457 | 66.5685 |
| `act-path` | 56.3881 | 63.8146 | 64.4138 |
| `act-path-2` | 60.9783 | 62.328 | 63.3237 |
| `alacritty-breaks-1` | 70.81 | 70.1382 | 83.7388 |
| `alacritty-breaks-2` | 77.5146 | 79.6081 | 74.4132 |
| `alacritty-callers-1` | 48.1954 | 47.3206 | 66.046 |
| `alacritty-callers-2` | 73.3131 | 59.9946 | 64.0306 |
| `alacritty-path` | 71.8748 | 61.8262 | 80.7071 |
| `code-server-breaks-2` | 69.9512 | 69.8367 | 65.4548 |
| `code-server-callers-2` | 65.7519 | 49.2716 | 49.7131 |
| `code-server-path` | 70.1751 | 59.9668 | 49.6392 |
| `code-server-path-2` | 60.6774 | 60.24 | 49.662 |
| `dive-breaks-1` | 76.3983 | 69.5727 | 65.6803 |
| `dive-breaks-2` | 75.7914 | 69.2405 | 64.3937 |
| `dive-path` | 62.7226 | 63.774 | 49.5947 |
| `dive-path-2` | 53.8573 | 59.6333 | 72.5606 |
| `etcd-breaks-2` | 62.7436 | 63.2758 | 71.8414 |
| `etcd-callers-1` | 63.4874 | 64.1458 | 63.4022 |
| `etcd-callers-2` | 72.4732 | 71.726 | 81.8138 |
| `etcd-path` | 63.5769 | 59.9179 | 64.4772 |
| `etcd-path-2` | 64.9111 | 64.8086 | 49.5463 |
| `fd-breaks-1` | 54.4386 | 57.8216 | 82.6657 |
| `fd-breaks-2` | 71.9539 | 67.7772 | 72.7446 |
| `fd-callers-1` | 46.7211 | 63.5462 | 66.1164 |
| `fd-path` | 58.7863 | 61.2138 | 69.3341 |
| `frp-breaks-1` | 60.7902 | 60.8494 | 49.6889 |
| `frp-breaks-2` | 79.7843 | 81.0997 | 49.6549 |
| `frp-callers-1` | 49.5678 | 49.3879 | 49.7397 |
| `frp-path` | 84.0435 | 85.598 | 79.5633 |
| `hugo-breaks-2` | 70.59 | 60.1084 | 73.3278 |
| `hugo-callers-1` | 65.2878 | 65.2306 | 73.2489 |
| `hugo-callers-2` | 62.8109 | 63.7469 | 49.7518 |
| `hugo-path` | 61.4954 | 69.1275 | 49.4252 |
| `lazydocker-breaks-1` | 73.44 | 73.2664 | 49.6067 |
| `lazydocker-breaks-2` | 76.4919 | 79.9973 | 83.2473 |
| `lazydocker-callers-1` | 64.3824 | 49.462 | 49.7495 |
| `lazydocker-callers-2` | 65.4864 | 64.9154 | 65.0389 |
| `lazydocker-path` | 73.4941 | 72.6592 | 49.5775 |
| `manim-breaks-1` | 82.2905 | 71.9001 | 73.7061 |
| `manim-breaks-2` | 72.2398 | 80.0969 | 49.6518 |
| `manim-callers-1` | 80.7851 | 63.1447 | 49.6902 |
| `manim-callers-2` | 76.657 | 70.8601 | 49.7135 |
| `manim-path` | 78.9192 | 75.0278 | 75.5167 |
| `tailwindcss-breaks-2` | 76.8813 | 71.1125 | 74.1478 |
| `tailwindcss-callers-1` | 58.0193 | 61.3311 | 49.5848 |
| `tailwindcss-path` | 65.2491 | 56.6234 | 76.4363 |
| `tailwindcss-path-2` | 61.5377 | 55.005 | 71.3851 |
| `tauri-breaks-1` | 61.2076 | 72.6869 | 66.1107 |
| `tauri-breaks-2` | 77.7865 | 82.2384 | 84.9145 |
| `tauri-path` | 71.4349 | 61.858 | 77.3464 |
| `tauri-path-2` | 61.1971 | 60.6206 | 64.4968 |
| `vue-breaks-2` | 69.4212 | 75.7753 | 64.071 |
| `vue-callers-1` | 65.3543 | 64.0237 | 49.7534 |
| `vue-callers-2` | 59.9552 | 70.4804 | 65.2866 |
| `vue-path` | 62.3028 | 63.2498 | 48.9386 |
| `whisper-breaks-1` | 67.6651 | 68.1439 | 73.3819 |
| `whisper-breaks-2` | 73.1434 | 72.4544 | 49.638 |
| `whisper-callers-1` | 48.7949 | 48.6175 | 65.5884 |
| `whisper-callers-2` | 68.2832 | 67.7063 | 71.3054 |
| `whisper-path` | 58.7185 | 70.8647 | 49.6084 |
| `youtube-dl-breaks-1` | 61.079 | 79.2978 | 72.736 |
| `youtube-dl-breaks-2` | 57.5606 | 57.6247 | 70.64 |
| `youtube-dl-callers-1` | 65.7233 | 65.4089 | 65.7666 |
| `youtube-dl-callers-2` | 63.7656 | 63.2889 | 73.1896 |
| `youtube-dl-path` | 63.6705 | 62.5025 | 63.5168 |

## Every item: tokens from the cache after the first request in percent

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 94.8846 | 89.0958 | 92.9756 |
| `act-breaks-2` | 94.5217 | 93.5779 | 95.5784 |
| `act-callers-1` | 86.8162 | 87.5467 | 81.2126 |
| `act-path` | 78.2211 | 92.414 | 94.7067 |
| `act-path-2` | 86.2425 | 88.4813 | 91.9058 |
| `alacritty-breaks-1` | 87.4637 | 83.1347 | 95.5294 |
| `alacritty-breaks-2` | 87.8342 | 90.6823 | 87.5056 |
| `alacritty-callers-1` | 93.0432 | 89.8363 | 98.2656 |
| `alacritty-callers-2` | 96.1733 | 79.5119 | 93.8923 |
| `alacritty-path` | 92.414 | 86.8948 | 95.2211 |
| `code-server-breaks-2` | 87.4649 | 86.6145 | 96.9726 |
| `code-server-callers-2` | 96.8303 | 97.1385 | 98.8694 |
| `code-server-path` | 88.3751 | 84.4468 | 98.5778 |
| `code-server-path-2` | 86.0357 | 82.0736 | 98.6677 |
| `dive-breaks-1` | 91.1851 | 85.8711 | 97.4027 |
| `dive-breaks-2` | 86.7788 | 84.1005 | 94.3853 |
| `dive-path` | 87.5104 | 90.2063 | 98.4024 |
| `dive-path-2` | 73.5065 | 84.3412 | 95.2522 |
| `etcd-breaks-2` | 88.9043 | 89.7763 | 92.7355 |
| `etcd-callers-1` | 92.6793 | 93.8884 | 92.5847 |
| `etcd-callers-2` | 93.4385 | 91.8293 | 95.7525 |
| `etcd-path` | 91.1491 | 84.8397 | 94.6686 |
| `etcd-path-2` | 94.9654 | 94.7808 | 98.2114 |
| `fd-breaks-1` | 73.9913 | 80.2553 | 93.395 |
| `fd-breaks-2` | 92.5458 | 85.3228 | 95.2831 |
| `fd-callers-1` | 87.7004 | 89.8442 | 98.5063 |
| `fd-path` | 78.5905 | 83.7889 | 89.764 |
| `frp-breaks-1` | 80.7973 | 80.9553 | 98.7734 |
| `frp-breaks-2` | 92.2032 | 90.7993 | 98.6393 |
| `frp-callers-1` | 98.2965 | 97.5913 | 98.9743 |
| `frp-path` | 91.1313 | 92.2559 | 91.5214 |
| `hugo-breaks-2` | 88.3106 | 80.3757 | 87.2772 |
| `hugo-callers-1` | 96.5198 | 95.5531 | 95.8729 |
| `hugo-callers-2` | 90.7739 | 92.9062 | 99.0219 |
| `hugo-path` | 86.1879 | 85.9219 | 97.7368 |
| `lazydocker-breaks-1` | 96.1945 | 95.6029 | 98.4495 |
| `lazydocker-breaks-2` | 90.7207 | 91.0029 | 94.963 |
| `lazydocker-callers-1` | 94.2386 | 97.8812 | 99.0135 |
| `lazydocker-callers-2` | 96.5398 | 94.9361 | 95.9657 |
| `lazydocker-path` | 96.0699 | 94.0926 | 98.3347 |
| `manim-breaks-1` | 92.9284 | 91.8458 | 97.2266 |
| `manim-breaks-2` | 93.7597 | 92.2308 | 98.6273 |
| `manim-callers-1` | 93.2964 | 90.9019 | 98.7792 |
| `manim-callers-2` | 91.3712 | 90.0409 | 98.871 |
| `manim-path` | 88.0036 | 87.337 | 91.2982 |
| `tailwindcss-breaks-2` | 92.2545 | 89.7272 | 97.9312 |
| `tailwindcss-callers-1` | 74.0558 | 84.7037 | 98.3633 |
| `tailwindcss-path` | 78.3615 | 74.0065 | 91.508 |
| `tailwindcss-path-2` | 82.3031 | 74.9419 | 92.4877 |
| `tauri-breaks-1` | 87.128 | 93.9503 | 98.4157 |
| `tauri-breaks-2` | 87.7737 | 91.9423 | 91.678 |
| `tauri-path` | 90.8882 | 86.2716 | 93.0018 |
| `tauri-path-2` | 87.354 | 84.2864 | 94.6026 |
| `vue-breaks-2` | 87.1159 | 89.8463 | 93.9086 |
| `vue-callers-1` | 96.7224 | 92.9023 | 99.0293 |
| `vue-callers-2` | 84.8384 | 88.7052 | 96.502 |
| `vue-path` | 89.3338 | 90.6986 | 95.8527 |
| `whisper-breaks-1` | 83.0885 | 83.7996 | 96.3775 |
| `whisper-breaks-2` | 94.8932 | 93.4169 | 98.573 |
| `whisper-callers-1` | 95.3036 | 94.6284 | 97.1218 |
| `whisper-callers-2` | 84.4604 | 83.9829 | 91.8243 |
| `whisper-path` | 81.8831 | 87.6357 | 98.4562 |
| `youtube-dl-breaks-1` | 80.9171 | 91.5433 | 94.6498 |
| `youtube-dl-breaks-2` | 79.2431 | 79.3719 | 91.623 |
| `youtube-dl-callers-1` | 97.5465 | 96.6172 | 97.7795 |
| `youtube-dl-callers-2` | 92.032 | 90.1057 | 95.6939 |
| `youtube-dl-path` | 92.3013 | 87.7448 | 91.7298 |

## Every item: cache breaks

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 0 | 0 | 0 |
| `act-breaks-2` | 0 | 0 | 0 |
| `act-callers-1` | 0 | 0 | 0 |
| `act-path` | 0 | 0 | 0 |
| `act-path-2` | 0 | 0 | 0 |
| `alacritty-breaks-1` | 0 | 0 | 0 |
| `alacritty-breaks-2` | 0 | 0 | 0 |
| `alacritty-callers-1` | 0 | 0 | 0 |
| `alacritty-callers-2` | 0 | 0 | 0 |
| `alacritty-path` | 0 | 0 | 0 |
| `code-server-breaks-2` | 0 | 0 | 0 |
| `code-server-callers-2` | 0 | 0 | 0 |
| `code-server-path` | 0 | 0 | 0 |
| `code-server-path-2` | 0 | 0 | 0 |
| `dive-breaks-1` | 0 | 0 | 0 |
| `dive-breaks-2` | 0 | 0 | 0 |
| `dive-path` | 0 | 0 | 0 |
| `dive-path-2` | 0 | 0 | 0 |
| `etcd-breaks-2` | 0 | 0 | 0 |
| `etcd-callers-1` | 0 | 0 | 0 |
| `etcd-callers-2` | 0 | 0 | 0 |
| `etcd-path` | 0 | 0 | 0 |
| `etcd-path-2` | 0 | 0 | 0 |
| `fd-breaks-1` | 0 | 0 | 0 |
| `fd-breaks-2` | 0 | 0 | 0 |
| `fd-callers-1` | 0 | 0 | 0 |
| `fd-path` | 0 | 0 | 0 |
| `frp-breaks-1` | 0 | 0 | 0 |
| `frp-breaks-2` | 0 | 0 | 0 |
| `frp-callers-1` | 0 | 0 | 0 |
| `frp-path` | 0 | 0 | 0 |
| `hugo-breaks-2` | 0 | 0 | 0 |
| `hugo-callers-1` | 0 | 0 | 0 |
| `hugo-callers-2` | 0 | 0 | 0 |
| `hugo-path` | 0 | 0 | 0 |
| `lazydocker-breaks-1` | 0 | 0 | 0 |
| `lazydocker-breaks-2` | 0 | 0 | 0 |
| `lazydocker-callers-1` | 0 | 0 | 0 |
| `lazydocker-callers-2` | 0 | 0 | 0 |
| `lazydocker-path` | 0 | 0 | 0 |
| `manim-breaks-1` | 0 | 0 | 0 |
| `manim-breaks-2` | 0 | 0 | 0 |
| `manim-callers-1` | 0 | 0 | 0 |
| `manim-callers-2` | 0 | 0 | 0 |
| `manim-path` | 0 | 0 | 0 |
| `tailwindcss-breaks-2` | 0 | 0 | 0 |
| `tailwindcss-callers-1` | 0 | 0 | 0 |
| `tailwindcss-path` | 0 | 0 | 0 |
| `tailwindcss-path-2` | 0 | 0 | 0 |
| `tauri-breaks-1` | 0 | 0 | 0 |
| `tauri-breaks-2` | 0 | 0 | 0 |
| `tauri-path` | 0 | 0 | 0 |
| `tauri-path-2` | 0 | 0 | 0 |
| `vue-breaks-2` | 0 | 0 | 0 |
| `vue-callers-1` | 0 | 0 | 0 |
| `vue-callers-2` | 0 | 0 | 0 |
| `vue-path` | 0 | 0 | 0 |
| `whisper-breaks-1` | 0 | 0 | 0 |
| `whisper-breaks-2` | 0 | 0 | 0 |
| `whisper-callers-1` | 0 | 0 | 0 |
| `whisper-callers-2` | 0 | 0 | 0 |
| `whisper-path` | 0 | 0 | 0 |
| `youtube-dl-breaks-1` | 0 | 0 | 0 |
| `youtube-dl-breaks-2` | 0 | 0 | 0 |
| `youtube-dl-callers-1` | 0 | 0 | 0 |
| `youtube-dl-callers-2` | 0 | 0 | 0 |
| `youtube-dl-path` | 0 | 0 | 0 |

## Every item: time to the first answer in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 9,620 | 18,779 | 10,369 |
| `act-breaks-2` | 9,811 | 9,865 | 9,997 |
| `act-callers-1` | 17,364 | 3,528 | 17,731 |
| `act-path` | 9,028 | 8,177 | 8,377 |
| `act-path-2` | 11,275 | 10,770 | 13,536 |
| `alacritty-breaks-1` | 12,688 | 12,521 | 19,086 |
| `alacritty-breaks-2` | 25,345 | 24,994 | 21,658 |
| `alacritty-callers-1` | 4,570 | 4,564 | 6,896 |
| `alacritty-callers-2` | 9,927 | 9,427 | 9,677 |
| `alacritty-path` | 8,019 | 8,026 | 19,101 |
| `code-server-breaks-2` | 12,096 | 12,502 | 10,824 |
| `code-server-callers-2` | 5,648 | 3,976 | 4,694 |
| `code-server-path` | 7,302 | 8,765 | 5,230 |
| `code-server-path-2` | 7,915 | 8,087 | 4,327 |
| `dive-breaks-1` | 13,948 | 12,367 | 9,806 |
| `dive-breaks-2` | 16,976 | 18,653 | 16,517 |
| `dive-path` | 6,752 | 7,181 | 4,746 |
| `dive-path-2` | 8,514 | 7,275 | 10,714 |
| `etcd-breaks-2` | 17,802 | 14,876 | 20,452 |
| `etcd-callers-1` | 8,494 | 7,404 | 10,367 |
| `etcd-callers-2` | 12,956 | 14,732 | 19,676 |
| `etcd-path` | 14,952 | 13,507 | 13,200 |
| `etcd-path-2` | 11,077 | 9,182 | 7,357 |
| `fd-breaks-1` | 13,510 | 13,266 | 19,856 |
| `fd-breaks-2` | 10,583 | 9,620 | 13,532 |
| `fd-callers-1` | 5,071 | 7,516 | 9,264 |
| `fd-path` | 13,184 | 9,669 | 13,890 |
| `frp-breaks-1` | 7,756 | 6,798 | 5,747 |
| `frp-breaks-2` | 18,756 | 15,113 | 7,986 |
| `frp-callers-1` | 6,225 | 6,245 | 6,800 |
| `frp-path` | 12,570 | 11,014 | 26,860 |
| `hugo-breaks-2` | 20,815 | 16,563 | 8,975 |
| `hugo-callers-1` | 7,954 | 7,914 | 12,201 |
| `hugo-callers-2` | 9,210 | 7,865 | 4,870 |
| `hugo-path` | 11,946 | 14,993 | 5,860 |
| `lazydocker-breaks-1` | 15,183 | 12,724 | 7,071 |
| `lazydocker-breaks-2` | 22,605 | 22,894 | 20,947 |
| `lazydocker-callers-1` | 5,840 | 3,651 | 4,389 |
| `lazydocker-callers-2` | 6,442 | 6,205 | 7,914 |
| `lazydocker-path` | 11,289 | 13,452 | 4,741 |
| `manim-breaks-1` | 10,665 | 12,049 | 11,328 |
| `manim-breaks-2` | 12,582 | 18,110 | 10,513 |
| `manim-callers-1` | 12,083 | 6,427 | 3,979 |
| `manim-callers-2` | 18,339 | 14,948 | 9,960 |
| `manim-path` | 25,457 | 19,728 | 20,362 |
| `tailwindcss-breaks-2` | 16,330 | 13,588 | 13,754 |
| `tailwindcss-callers-1` | 8,771 | 10,321 | 4,551 |
| `tailwindcss-path` | 11,697 | 10,149 | 17,404 |
| `tailwindcss-path-2` | 10,362 | 11,346 | 16,081 |
| `tauri-breaks-1` | 9,578 | 9,591 | 9,641 |
| `tauri-breaks-2` | 33,970 | 32,034 | 27,154 |
| `tauri-path` | 11,662 | 8,195 | 15,807 |
| `tauri-path-2` | 10,271 | 9,021 | 9,218 |
| `vue-breaks-2` | 17,526 | 18,939 | 12,990 |
| `vue-callers-1` | 5,450 | 6,413 | 3,833 |
| `vue-callers-2` | 8,574 | 11,588 | 7,377 |
| `vue-path` | 6,347 | 7,148 | 6,786 |
| `whisper-breaks-1` | 16,670 | 14,550 | 13,996 |
| `whisper-breaks-2` | 9,464 | 10,196 | 5,742 |
| `whisper-callers-1` | 4,522 | 4,842 | 8,364 |
| `whisper-callers-2` | 12,594 | 15,828 | 14,927 |
| `whisper-path` | 8,715 | 10,079 | 4,900 |
| `youtube-dl-breaks-1` | 13,305 | 17,784 | 15,199 |
| `youtube-dl-breaks-2` | 17,933 | 17,618 | 22,402 |
| `youtube-dl-callers-1` | 5,796 | 5,886 | 6,072 |
| `youtube-dl-callers-2` | 8,568 | 9,356 | 11,339 |
| `youtube-dl-path` | 14,749 | 15,196 | 15,667 |

## Every item: time in tools in ms

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 7,611 | 414 | 5,930 |
| `act-breaks-2` | 544 | 859 | 1,391 |
| `act-callers-1` | 171 | 245 | 1,659 |
| `act-path` | 94 | 156 | 1,103 |
| `act-path-2` | 87 | 151 | 3,644 |
| `alacritty-breaks-1` | 228 | 269 | 9,384 |
| `alacritty-breaks-2` | 467 | 483 | 2,186 |
| `alacritty-callers-1` | 99 | 194 | 2,079 |
| `alacritty-callers-2` | 105 | 190 | 1,692 |
| `alacritty-path` | 95 | 205 | 6,643 |
| `code-server-breaks-2` | 150 | 187 | 1,353 |
| `code-server-callers-2` | 116 | 63 | 780 |
| `code-server-path` | 779 | 727 | 1,379 |
| `code-server-path-2` | 80 | 191 | 957 |
| `dive-breaks-1` | 283 | 297 | 1,622 |
| `dive-breaks-2` | 323 | 2,710 | 4,557 |
| `dive-path` | 84 | 159 | 621 |
| `dive-path-2` | 297 | 125 | 3,015 |
| `etcd-breaks-2` | 297 | 362 | 4,040 |
| `etcd-callers-1` | 730 | 199 | 3,854 |
| `etcd-callers-2` | 735 | 843 | 5,772 |
| `etcd-path` | 1,084 | 1,306 | 4,158 |
| `etcd-path-2` | 690 | 986 | 1,498 |
| `fd-breaks-1` | 92 | 270 | 7,402 |
| `fd-breaks-2` | 150 | 255 | 3,633 |
| `fd-callers-1` | 140 | 205 | 3,122 |
| `fd-path` | 63 | 128 | 5,111 |
| `frp-breaks-1` | 271 | 200 | 765 |
| `frp-breaks-2` | 1,120 | 1,706 | 2,872 |
| `frp-callers-1` | 1,247 | 614 | 3,226 |
| `frp-path` | 958 | 2,605 | 5,736 |
| `hugo-breaks-2` | 501 | 276 | 6,543 |
| `hugo-callers-1` | 181 | 599 | 3,037 |
| `hugo-callers-2` | 238 | 378 | 1,365 |
| `hugo-path` | 84 | 209 | 2,004 |
| `lazydocker-breaks-1` | 251 | 960 | 1,781 |
| `lazydocker-breaks-2` | 1,780 | 586 | 11,977 |
| `lazydocker-callers-1` | 152 | 110 | 1,324 |
| `lazydocker-callers-2` | 111 | 146 | 1,454 |
| `lazydocker-path` | 126 | 270 | 1,272 |
| `manim-breaks-1` | 185 | 533 | 2,522 |
| `manim-breaks-2` | 109 | 362 | 897 |
| `manim-callers-1` | 131 | 133 | 700 |
| `manim-callers-2` | 257 | 273 | 2,208 |
| `manim-path` | 191 | 310 | 2,499 |
| `tailwindcss-breaks-2` | 250 | 528 | 3,130 |
| `tailwindcss-callers-1` | 84 | 150 | 648 |
| `tailwindcss-path` | 106 | 143 | 3,104 |
| `tailwindcss-path-2` | 66 | 226 | 2,777 |
| `tauri-breaks-1` | 109 | 265 | 1,594 |
| `tauri-breaks-2` | 766 | 730 | 11,424 |
| `tauri-path` | 75 | 124 | 3,516 |
| `tauri-path-2` | 66 | 124 | 1,939 |
| `vue-breaks-2` | 314 | 456 | 1,559 |
| `vue-callers-1` | 79 | 282 | 1,200 |
| `vue-callers-2` | 94 | 209 | 1,226 |
| `vue-path` | 245 | 230 | 1,635 |
| `whisper-breaks-1` | 199 | 320 | 2,277 |
| `whisper-breaks-2` | 94 | 394 | 609 |
| `whisper-callers-1` | 210 | 143 | 1,930 |
| `whisper-callers-2` | 77 | 192 | 1,823 |
| `whisper-path` | 59 | 170 | 647 |
| `youtube-dl-breaks-1` | 94 | 356 | 2,325 |
| `youtube-dl-breaks-2` | 452 | 500 | 4,321 |
| `youtube-dl-callers-1` | 88 | 111 | 1,493 |
| `youtube-dl-callers-2` | 246 | 239 | 2,630 |
| `youtube-dl-path` | 158 | 287 | 2,361 |

## Every item: steps

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 10 | 5 | 6 |
| `act-breaks-2` | 4 | 4 | 3 |
| `act-callers-1` | 5 | 4 | 4 |
| `act-path` | 3 | 3 | 3 |
| `act-path-2` | 3 | 3 | 3 |
| `alacritty-breaks-1` | 4 | 4 | 7 |
| `alacritty-breaks-2` | 6 | 6 | 5 |
| `alacritty-callers-1` | 2 | 2 | 3 |
| `alacritty-callers-2` | 4 | 3 | 3 |
| `alacritty-path` | 4 | 3 | 6 |
| `code-server-breaks-2` | 4 | 4 | 3 |
| `code-server-callers-2` | 3 | 2 | 2 |
| `code-server-path` | 4 | 3 | 2 |
| `code-server-path-2` | 3 | 3 | 2 |
| `dive-breaks-1` | 5 | 4 | 3 |
| `dive-breaks-2` | 5 | 4 | 3 |
| `dive-path` | 3 | 3 | 2 |
| `dive-path-2` | 3 | 3 | 4 |
| `etcd-breaks-2` | 3 | 3 | 4 |
| `etcd-callers-1` | 3 | 3 | 3 |
| `etcd-callers-2` | 4 | 4 | 6 |
| `etcd-path` | 3 | 3 | 3 |
| `etcd-path-2` | 3 | 3 | 2 |
| `fd-breaks-1` | 3 | 3 | 7 |
| `fd-breaks-2` | 4 | 4 | 4 |
| `fd-callers-1` | 2 | 3 | 3 |
| `fd-path` | 3 | 3 | 4 |
| `frp-breaks-1` | 3 | 3 | 2 |
| `frp-breaks-2` | 6 | 7 | 2 |
| `frp-callers-1` | 2 | 2 | 2 |
| `frp-path` | 8 | 9 | 6 |
| `hugo-breaks-2` | 4 | 3 | 5 |
| `hugo-callers-1` | 3 | 3 | 4 |
| `hugo-callers-2` | 3 | 3 | 2 |
| `hugo-path` | 3 | 4 | 2 |
| `lazydocker-breaks-1` | 4 | 4 | 2 |
| `lazydocker-breaks-2` | 5 | 6 | 7 |
| `lazydocker-callers-1` | 3 | 2 | 2 |
| `lazydocker-callers-2` | 3 | 3 | 3 |
| `lazydocker-path` | 4 | 4 | 2 |
| `manim-breaks-1` | 7 | 4 | 4 |
| `manim-breaks-2` | 4 | 6 | 2 |
| `manim-callers-1` | 6 | 3 | 2 |
| `manim-callers-2` | 5 | 4 | 2 |
| `manim-path` | 6 | 5 | 5 |
| `tailwindcss-breaks-2` | 5 | 4 | 4 |
| `tailwindcss-callers-1` | 3 | 3 | 2 |
| `tailwindcss-path` | 4 | 3 | 5 |
| `tailwindcss-path-2` | 3 | 3 | 4 |
| `tauri-breaks-1` | 3 | 4 | 3 |
| `tauri-breaks-2` | 6 | 7 | 9 |
| `tauri-path` | 4 | 3 | 5 |
| `tauri-path-2` | 3 | 3 | 3 |
| `vue-breaks-2` | 4 | 5 | 3 |
| `vue-callers-1` | 3 | 3 | 2 |
| `vue-callers-2` | 3 | 4 | 3 |
| `vue-path` | 3 | 3 | 2 |
| `whisper-breaks-1` | 4 | 4 | 4 |
| `whisper-breaks-2` | 4 | 4 | 2 |
| `whisper-callers-1` | 2 | 2 | 3 |
| `whisper-callers-2` | 4 | 4 | 4 |
| `whisper-path` | 3 | 4 | 2 |
| `youtube-dl-breaks-1` | 3 | 6 | 4 |
| `youtube-dl-breaks-2` | 3 | 3 | 4 |
| `youtube-dl-callers-1` | 3 | 3 | 3 |
| `youtube-dl-callers-2` | 3 | 3 | 4 |
| `youtube-dl-path` | 3 | 3 | 3 |

## Every item: tool calls

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 10 | 4 | 5 |
| `act-breaks-2` | 3 | 3 | 2 |
| `act-callers-1` | 4 | 3 | 3 |
| `act-path` | 3 | 2 | 2 |
| `act-path-2` | 2 | 2 | 2 |
| `alacritty-breaks-1` | 3 | 3 | 6 |
| `alacritty-breaks-2` | 6 | 5 | 4 |
| `alacritty-callers-1` | 1 | 1 | 2 |
| `alacritty-callers-2` | 3 | 3 | 2 |
| `alacritty-path` | 3 | 2 | 5 |
| `code-server-breaks-2` | 3 | 3 | 2 |
| `code-server-callers-2` | 2 | 1 | 1 |
| `code-server-path` | 3 | 2 | 1 |
| `code-server-path-2` | 2 | 2 | 1 |
| `dive-breaks-1` | 4 | 4 | 2 |
| `dive-breaks-2` | 4 | 3 | 2 |
| `dive-path` | 2 | 2 | 1 |
| `dive-path-2` | 2 | 2 | 3 |
| `etcd-breaks-2` | 2 | 2 | 3 |
| `etcd-callers-1` | 3 | 2 | 2 |
| `etcd-callers-2` | 3 | 3 | 5 |
| `etcd-path` | 2 | 2 | 2 |
| `etcd-path-2` | 2 | 2 | 1 |
| `fd-breaks-1` | 3 | 3 | 7 |
| `fd-breaks-2` | 3 | 3 | 3 |
| `fd-callers-1` | 1 | 2 | 2 |
| `fd-path` | 2 | 2 | 3 |
| `frp-breaks-1` | 2 | 2 | 1 |
| `frp-breaks-2` | 5 | 6 | 1 |
| `frp-callers-1` | 1 | 1 | 1 |
| `frp-path` | 7 | 8 | 5 |
| `hugo-breaks-2` | 3 | 2 | 4 |
| `hugo-callers-1` | 2 | 2 | 3 |
| `hugo-callers-2` | 2 | 2 | 1 |
| `hugo-path` | 2 | 3 | 1 |
| `lazydocker-breaks-1` | 3 | 3 | 1 |
| `lazydocker-breaks-2` | 4 | 5 | 6 |
| `lazydocker-callers-1` | 2 | 1 | 1 |
| `lazydocker-callers-2` | 2 | 2 | 2 |
| `lazydocker-path` | 3 | 3 | 1 |
| `manim-breaks-1` | 6 | 3 | 3 |
| `manim-breaks-2` | 3 | 5 | 1 |
| `manim-callers-1` | 5 | 2 | 1 |
| `manim-callers-2` | 5 | 3 | 1 |
| `manim-path` | 5 | 4 | 4 |
| `tailwindcss-breaks-2` | 4 | 3 | 3 |
| `tailwindcss-callers-1` | 2 | 2 | 1 |
| `tailwindcss-path` | 4 | 2 | 4 |
| `tailwindcss-path-2` | 2 | 2 | 3 |
| `tauri-breaks-1` | 2 | 3 | 2 |
| `tauri-breaks-2` | 5 | 6 | 9 |
| `tauri-path` | 3 | 2 | 4 |
| `tauri-path-2` | 2 | 2 | 2 |
| `vue-breaks-2` | 3 | 4 | 2 |
| `vue-callers-1` | 2 | 2 | 1 |
| `vue-callers-2` | 2 | 3 | 2 |
| `vue-path` | 2 | 2 | 1 |
| `whisper-breaks-1` | 3 | 3 | 3 |
| `whisper-breaks-2` | 3 | 3 | 1 |
| `whisper-callers-1` | 1 | 1 | 2 |
| `whisper-callers-2` | 4 | 3 | 3 |
| `whisper-path` | 2 | 3 | 1 |
| `youtube-dl-breaks-1` | 2 | 5 | 3 |
| `youtube-dl-breaks-2` | 2 | 2 | 4 |
| `youtube-dl-callers-1` | 2 | 2 | 2 |
| `youtube-dl-callers-2` | 2 | 2 | 3 |
| `youtube-dl-path` | 2 | 2 | 3 |

## Every item: commands that asked the internet

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 1 | 0 | 0 |
| `act-breaks-2` | 0 | 0 | 0 |
| `act-callers-1` | 0 | 0 | 0 |
| `act-path` | 0 | 0 | 0 |
| `act-path-2` | 0 | 0 | 0 |
| `alacritty-breaks-1` | 0 | 0 | 0 |
| `alacritty-breaks-2` | 0 | 0 | 0 |
| `alacritty-callers-1` | 0 | 0 | 0 |
| `alacritty-callers-2` | 0 | 0 | 0 |
| `alacritty-path` | 0 | 0 | 0 |
| `code-server-breaks-2` | 0 | 0 | 0 |
| `code-server-callers-2` | 0 | 0 | 0 |
| `code-server-path` | 0 | 0 | 0 |
| `code-server-path-2` | 0 | 0 | 0 |
| `dive-breaks-1` | 0 | 0 | 0 |
| `dive-breaks-2` | 0 | 0 | 0 |
| `dive-path` | 0 | 0 | 0 |
| `dive-path-2` | 0 | 0 | 0 |
| `etcd-breaks-2` | 0 | 0 | 0 |
| `etcd-callers-1` | 0 | 0 | 0 |
| `etcd-callers-2` | 0 | 0 | 0 |
| `etcd-path` | 0 | 0 | 0 |
| `etcd-path-2` | 0 | 0 | 0 |
| `fd-breaks-1` | 0 | 0 | 0 |
| `fd-breaks-2` | 0 | 0 | 0 |
| `fd-callers-1` | 0 | 0 | 0 |
| `fd-path` | 0 | 0 | 0 |
| `frp-breaks-1` | 0 | 0 | 0 |
| `frp-breaks-2` | 0 | 0 | 0 |
| `frp-callers-1` | 0 | 0 | 0 |
| `frp-path` | 1 | 1 | 0 |
| `hugo-breaks-2` | 0 | 0 | 0 |
| `hugo-callers-1` | 0 | 0 | 0 |
| `hugo-callers-2` | 0 | 0 | 0 |
| `hugo-path` | 0 | 0 | 0 |
| `lazydocker-breaks-1` | 0 | 0 | 0 |
| `lazydocker-breaks-2` | 0 | 0 | 0 |
| `lazydocker-callers-1` | 0 | 0 | 0 |
| `lazydocker-callers-2` | 0 | 0 | 0 |
| `lazydocker-path` | 0 | 0 | 0 |
| `manim-breaks-1` | 0 | 0 | 0 |
| `manim-breaks-2` | 0 | 0 | 0 |
| `manim-callers-1` | 0 | 0 | 0 |
| `manim-callers-2` | 0 | 0 | 0 |
| `manim-path` | 0 | 0 | 0 |
| `tailwindcss-breaks-2` | 0 | 0 | 0 |
| `tailwindcss-callers-1` | 0 | 0 | 0 |
| `tailwindcss-path` | 0 | 0 | 0 |
| `tailwindcss-path-2` | 0 | 0 | 0 |
| `tauri-breaks-1` | 0 | 0 | 0 |
| `tauri-breaks-2` | 0 | 0 | 0 |
| `tauri-path` | 0 | 0 | 0 |
| `tauri-path-2` | 0 | 0 | 0 |
| `vue-breaks-2` | 0 | 0 | 0 |
| `vue-callers-1` | 0 | 0 | 0 |
| `vue-callers-2` | 0 | 0 | 0 |
| `vue-path` | 0 | 0 | 0 |
| `whisper-breaks-1` | 0 | 0 | 0 |
| `whisper-breaks-2` | 0 | 0 | 0 |
| `whisper-callers-1` | 0 | 0 | 0 |
| `whisper-callers-2` | 0 | 0 | 0 |
| `whisper-path` | 0 | 0 | 0 |
| `youtube-dl-breaks-1` | 0 | 0 | 0 |
| `youtube-dl-breaks-2` | 0 | 0 | 0 |
| `youtube-dl-callers-1` | 0 | 0 | 0 |
| `youtube-dl-callers-2` | 0 | 0 | 0 |
| `youtube-dl-path` | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 33,766 | 33,966 | 30,541 |
| `act-breaks-2` | 23,690 | 25,564 | 22,944 |
| `act-callers-1` | 36,807 | 31,187 | 38,944 |
| `act-path` | 31,295 | 24,495 | 23,357 |
| `act-path-2` | 26,733 | 26,752 | 24,806 |
| `alacritty-breaks-1` | 26,684 | 35,021 | 24,204 |
| `alacritty-breaks-2` | 33,398 | 30,693 | 31,494 |
| `alacritty-callers-1` | 18,703 | 20,408 | 19,020 |
| `alacritty-callers-2` | 19,550 | 29,892 | 20,786 |
| `alacritty-path` | 22,033 | 24,269 | 23,263 |
| `code-server-breaks-2` | 26,119 | 28,549 | 19,526 |
| `code-server-callers-2` | 18,569 | 18,873 | 18,577 |
| `code-server-path` | 25,205 | 25,315 | 18,635 |
| `code-server-path-2` | 23,218 | 27,399 | 18,616 |
| `dive-breaks-1` | 25,361 | 29,422 | 19,380 |
| `dive-breaks-2` | 33,351 | 31,981 | 20,626 |
| `dive-path` | 23,049 | 22,801 | 18,780 |
| `dive-path-2` | 30,056 | 25,274 | 21,167 |
| `etcd-breaks-2` | 23,251 | 23,989 | 24,157 |
| `etcd-callers-1` | 21,151 | 21,690 | 22,306 |
| `etcd-callers-2` | 22,414 | 24,783 | 24,033 |
| `etcd-path` | 21,977 | 26,160 | 21,405 |
| `etcd-path-2` | 20,240 | 21,339 | 19,570 |
| `fd-breaks-1` | 30,050 | 27,699 | 27,756 |
| `fd-breaks-2` | 21,941 | 28,735 | 21,169 |
| `fd-callers-1` | 19,840 | 22,827 | 18,926 |
| `fd-path` | 28,646 | 26,553 | 24,901 |
| `frp-breaks-1` | 29,256 | 30,413 | 19,568 |
| `frp-breaks-2` | 27,555 | 33,926 | 19,477 |
| `frp-callers-1` | 18,669 | 19,639 | 19,403 |
| `frp-path` | 37,735 | 38,332 | 30,100 |
| `hugo-breaks-2` | 27,431 | 31,066 | 32,842 |
| `hugo-callers-1` | 20,039 | 21,475 | 22,270 |
| `hugo-callers-2` | 22,550 | 22,635 | 19,837 |
| `hugo-path` | 25,115 | 30,967 | 20,106 |
| `lazydocker-breaks-1` | 19,792 | 21,103 | 18,770 |
| `lazydocker-breaks-2` | 26,492 | 30,582 | 25,158 |
| `lazydocker-callers-1` | 19,808 | 18,833 | 18,654 |
| `lazydocker-callers-2` | 18,939 | 20,488 | 20,075 |
| `lazydocker-path` | 19,889 | 22,140 | 18,797 |
| `manim-breaks-1` | 26,920 | 23,718 | 19,960 |
| `manim-breaks-2` | 21,080 | 27,773 | 18,652 |
| `manim-callers-1` | 24,933 | 22,125 | 18,596 |
| `manim-callers-2` | 25,390 | 25,234 | 18,691 |
| `manim-path` | 35,654 | 32,577 | 26,097 |
| `tailwindcss-breaks-2` | 24,151 | 25,536 | 19,558 |
| `tailwindcss-callers-1` | 33,781 | 25,721 | 18,698 |
| `tailwindcss-path` | 36,281 | 33,983 | 26,373 |
| `tailwindcss-path-2` | 26,629 | 31,119 | 23,116 |
| `tauri-breaks-1` | 22,711 | 22,140 | 18,978 |
| `tauri-breaks-2` | 34,227 | 31,071 | 37,825 |
| `tauri-path` | 23,254 | 24,737 | 24,747 |
| `tauri-path-2` | 22,574 | 25,736 | 20,512 |
| `vue-breaks-2` | 26,251 | 28,410 | 20,809 |
| `vue-callers-1` | 18,585 | 21,212 | 18,545 |
| `vue-callers-2` | 23,781 | 26,361 | 19,729 |
| `vue-path` | 21,720 | 22,300 | 19,195 |
| `whisper-breaks-1` | 30,355 | 31,298 | 20,517 |
| `whisper-breaks-2` | 20,400 | 22,513 | 18,642 |
| `whisper-callers-1` | 18,250 | 19,363 | 19,457 |
| `whisper-callers-2` | 28,861 | 30,586 | 23,620 |
| `whisper-path` | 25,398 | 27,911 | 18,657 |
| `youtube-dl-breaks-1` | 27,674 | 28,419 | 21,664 |
| `youtube-dl-breaks-2` | 27,185 | 28,547 | 23,707 |
| `youtube-dl-callers-1` | 18,288 | 19,636 | 19,208 |
| `youtube-dl-callers-2` | 20,563 | 22,646 | 20,970 |
| `youtube-dl-path` | 20,427 | 23,947 | 21,833 |

## Every item: cached input tokens

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 254,507 | 106,228 | 126,154 |
| `act-breaks-2` | 63,339 | 67,407 | 42,346 |
| `act-callers-1` | 110,405 | 71,896 | 77,545 |
| `act-path` | 40,463 | 43,198 | 42,278 |
| `act-path-2` | 41,775 | 44,261 | 42,829 |
| `alacritty-breaks-1` | 64,731 | 82,256 | 124,641 |
| `alacritty-breaks-2` | 115,134 | 119,823 | 91,593 |
| `alacritty-callers-1` | 17,400 | 18,332 | 36,997 |
| `alacritty-callers-2` | 53,707 | 44,828 | 37,002 |
| `alacritty-path` | 56,306 | 39,306 | 97,315 |
| `code-server-breaks-2` | 60,803 | 66,099 | 36,997 |
| `code-server-callers-2` | 35,650 | 18,331 | 18,365 |
| `code-server-path` | 59,305 | 37,920 | 18,368 |
| `code-server-path-2` | 35,827 | 41,512 | 18,366 |
| `dive-breaks-1` | 82,093 | 67,274 | 37,089 |
| `dive-breaks-2` | 104,414 | 71,990 | 37,302 |
| `dive-path` | 38,782 | 40,140 | 18,478 |
| `dive-path-2` | 35,081 | 37,337 | 55,974 |
| `etcd-breaks-2` | 39,157 | 41,333 | 61,632 |
| `etcd-callers-1` | 36,777 | 38,805 | 38,643 |
| `etcd-callers-2` | 59,012 | 62,870 | 108,117 |
| `etcd-path` | 38,361 | 39,106 | 38,852 |
| `etcd-path-2` | 37,442 | 39,298 | 19,218 |
| `fd-breaks-1` | 35,905 | 37,972 | 132,366 |
| `fd-breaks-2` | 56,291 | 60,441 | 56,500 |
| `fd-callers-1` | 17,398 | 39,792 | 36,930 |
| `fd-path` | 40,860 | 41,907 | 56,300 |
| `frp-breaks-1` | 45,358 | 47,269 | 19,326 |
| `frp-breaks-2` | 108,750 | 145,574 | 19,210 |
| `frp-callers-1` | 18,349 | 19,164 | 19,202 |
| `frp-path` | 198,751 | 227,826 | 117,184 |
| `hugo-breaks-2` | 65,840 | 46,810 | 90,290 |
| `hugo-callers-1` | 37,690 | 40,289 | 60,979 |
| `hugo-callers-2` | 38,086 | 39,801 | 19,641 |
| `hugo-path` | 40,111 | 69,339 | 19,649 |
| `lazydocker-breaks-1` | 54,726 | 57,835 | 18,477 |
| `lazydocker-breaks-2` | 86,201 | 122,307 | 125,015 |
| `lazydocker-callers-1` | 35,805 | 18,432 | 18,468 |
| `lazydocker-callers-2` | 35,935 | 37,908 | 37,346 |
| `lazydocker-path` | 55,147 | 58,838 | 18,482 |
| `manim-breaks-1` | 125,089 | 60,688 | 55,951 |
| `manim-breaks-2` | 54,856 | 111,768 | 18,394 |
| `manim-callers-1` | 104,826 | 37,907 | 18,367 |
| `manim-callers-2` | 83,379 | 61,362 | 18,478 |
| `manim-path` | 133,476 | 97,876 | 80,494 |
| `tailwindcss-breaks-2` | 80,314 | 62,862 | 56,095 |
| `tailwindcss-callers-1` | 46,687 | 40,795 | 18,390 |
| `tailwindcss-path` | 68,122 | 44,361 | 85,549 |
| `tailwindcss-path-2` | 42,605 | 38,042 | 57,667 |
| `tauri-breaks-1` | 35,834 | 58,920 | 37,022 |
| `tauri-breaks-2` | 119,855 | 143,863 | 212,912 |
| `tauri-path` | 58,153 | 40,118 | 84,494 |
| `tauri-path-2` | 35,602 | 39,618 | 37,263 |
| `vue-breaks-2` | 59,596 | 88,867 | 37,108 |
| `vue-callers-1` | 35,058 | 37,749 | 18,363 |
| `vue-callers-2` | 35,605 | 62,939 | 37,105 |
| `vue-path` | 35,897 | 38,380 | 18,397 |
| `whisper-breaks-1` | 63,522 | 66,950 | 56,562 |
| `whisper-breaks-2` | 55,559 | 59,217 | 18,374 |
| `whisper-callers-1` | 17,391 | 18,321 | 37,085 |
| `whisper-callers-2` | 62,135 | 64,126 | 58,695 |
| `whisper-path` | 36,126 | 67,887 | 18,367 |
| `youtube-dl-breaks-1` | 43,429 | 108,856 | 57,796 |
| `youtube-dl-breaks-2` | 36,871 | 38,820 | 57,039 |
| `youtube-dl-callers-1` | 35,066 | 37,130 | 36,901 |
| `youtube-dl-callers-2` | 36,187 | 39,041 | 57,246 |
| `youtube-dl-path` | 35,800 | 39,916 | 38,011 |

## Every item: output tokens

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 4,666 | 2,275 | 3,291 |
| `act-breaks-2` | 1,028 | 1,116 | 1,026 |
| `act-callers-1` | 2,273 | 1,870 | 2,098 |
| `act-path` | 1,147 | 1,019 | 870 |
| `act-path-2` | 1,364 | 1,349 | 1,205 |
| `alacritty-breaks-1` | 1,492 | 1,526 | 2,382 |
| `alacritty-breaks-2` | 3,218 | 3,217 | 2,698 |
| `alacritty-callers-1` | 429 | 450 | 399 |
| `alacritty-callers-2` | 978 | 974 | 823 |
| `alacritty-path` | 874 | 911 | 1,377 |
| `code-server-breaks-2` | 1,415 | 1,472 | 1,153 |
| `code-server-callers-2` | 515 | 390 | 296 |
| `code-server-path` | 660 | 863 | 336 |
| `code-server-path-2` | 931 | 901 | 275 |
| `dive-breaks-1` | 1,323 | 1,458 | 922 |
| `dive-breaks-2` | 1,777 | 1,674 | 1,126 |
| `dive-path` | 578 | 611 | 296 |
| `dive-path-2` | 966 | 686 | 790 |
| `etcd-breaks-2` | 2,085 | 1,762 | 2,073 |
| `etcd-callers-1` | 642 | 752 | 703 |
| `etcd-callers-2` | 1,355 | 1,642 | 1,595 |
| `etcd-path` | 1,795 | 1,518 | 1,015 |
| `etcd-path-2` | 716 | 735 | 387 |
| `fd-breaks-1` | 1,662 | 1,704 | 2,328 |
| `fd-breaks-2` | 1,089 | 1,005 | 998 |
| `fd-callers-1` | 404 | 705 | 467 |
| `fd-path` | 1,470 | 930 | 767 |
| `frp-breaks-1` | 567 | 587 | 422 |
| `frp-breaks-2` | 1,899 | 2,588 | 547 |
| `frp-callers-1` | 292 | 368 | 199 |
| `frp-path` | 3,324 | 2,930 | 2,644 |
| `hugo-breaks-2` | 2,789 | 2,160 | 2,642 |
| `hugo-callers-1` | 763 | 715 | 960 |
| `hugo-callers-2` | 932 | 848 | 284 |
| `hugo-path` | 1,637 | 1,868 | 351 |
| `lazydocker-breaks-1` | 1,302 | 1,222 | 459 |
| `lazydocker-breaks-2` | 2,032 | 2,634 | 2,252 |
| `lazydocker-callers-1` | 560 | 262 | 209 |
| `lazydocker-callers-2` | 552 | 634 | 616 |
| `lazydocker-path` | 1,261 | 1,713 | 339 |
| `manim-breaks-1` | 2,240 | 1,265 | 884 |
| `manim-breaks-2` | 1,540 | 2,181 | 1,237 |
| `manim-callers-1` | 1,304 | 647 | 240 |
| `manim-callers-2` | 1,919 | 1,578 | 715 |
| `manim-path` | 3,292 | 2,325 | 2,169 |
| `tailwindcss-breaks-2` | 1,908 | 1,404 | 1,008 |
| `tailwindcss-callers-1` | 1,008 | 1,205 | 317 |
| `tailwindcss-path` | 1,289 | 1,098 | 1,534 |
| `tailwindcss-path-2` | 1,206 | 1,378 | 1,412 |
| `tauri-breaks-1` | 1,016 | 998 | 814 |
| `tauri-breaks-2` | 4,521 | 4,148 | 5,139 |
| `tauri-path` | 1,406 | 1,021 | 1,470 |
| `tauri-path-2` | 1,249 | 1,121 | 830 |
| `vue-breaks-2` | 2,073 | 2,160 | 1,406 |
| `vue-callers-1` | 562 | 589 | 168 |
| `vue-callers-2` | 1,054 | 1,303 | 598 |
| `vue-path` | 520 | 749 | 485 |
| `whisper-breaks-1` | 2,096 | 1,865 | 1,439 |
| `whisper-breaks-2` | 992 | 1,119 | 512 |
| `whisper-callers-1` | 414 | 491 | 666 |
| `whisper-callers-2` | 1,538 | 1,946 | 1,609 |
| `whisper-path` | 1,088 | 1,177 | 402 |
| `youtube-dl-breaks-1` | 1,439 | 1,945 | 1,380 |
| `youtube-dl-breaks-2` | 2,216 | 2,203 | 2,259 |
| `youtube-dl-callers-1` | 493 | 561 | 391 |
| `youtube-dl-callers-2` | 889 | 972 | 1,008 |
| `youtube-dl-path` | 1,756 | 1,723 | 1,516 |

## Every item: thinking tokens

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 1,394 | 839 | 1,158 |
| `act-breaks-2` | 98 | 130 | 457 |
| `act-callers-1` | 671 | 635 | 700 |
| `act-path` | 262 | 261 | 191 |
| `act-path-2` | 330 | 432 | 250 |
| `alacritty-breaks-1` | 361 | 452 | 944 |
| `alacritty-breaks-2` | 1,328 | 1,351 | 1,138 |
| `alacritty-callers-1` | 60 | 127 | 62 |
| `alacritty-callers-2` | 262 | 341 | 290 |
| `alacritty-path` | 146 | 211 | 276 |
| `code-server-breaks-2` | 336 | 451 | 561 |
| `code-server-callers-2` | 26 | 63 | 56 |
| `code-server-path` | 107 | 335 | 27 |
| `code-server-path-2` | 130 | 268 | 33 |
| `dive-breaks-1` | 425 | 434 | 229 |
| `dive-breaks-2` | 604 | 667 | 541 |
| `dive-path` | 168 | 177 | 18 |
| `dive-path-2` | 283 | 112 | 95 |
| `etcd-breaks-2` | 721 | 580 | 861 |
| `etcd-callers-1` | 119 | 162 | 111 |
| `etcd-callers-2` | 301 | 577 | 472 |
| `etcd-path` | 840 | 444 | 123 |
| `etcd-path-2` | 55 | 92 | 145 |
| `fd-breaks-1` | 628 | 638 | 763 |
| `fd-breaks-2` | 227 | 231 | 339 |
| `fd-callers-1` | 96 | 158 | 70 |
| `fd-path` | 574 | 210 | 143 |
| `frp-breaks-1` | 239 | 228 | 169 |
| `frp-breaks-2` | 478 | 933 | 183 |
| `frp-callers-1` | 28 | 109 | 0 |
| `frp-path` | 1,212 | 874 | 978 |
| `hugo-breaks-2` | 984 | 880 | 1,222 |
| `hugo-callers-1` | 93 | 150 | 146 |
| `hugo-callers-2` | 152 | 226 | 87 |
| `hugo-path` | 500 | 641 | 54 |
| `lazydocker-breaks-1` | 390 | 408 | 75 |
| `lazydocker-breaks-2` | 800 | 1,187 | 876 |
| `lazydocker-callers-1` | 55 | 45 | 0 |
| `lazydocker-callers-2` | 52 | 72 | 182 |
| `lazydocker-path` | 389 | 645 | 0 |
| `manim-breaks-1` | 497 | 463 | 375 |
| `manim-breaks-2` | 516 | 845 | 797 |
| `manim-callers-1` | 222 | 169 | 50 |
| `manim-callers-2` | 715 | 710 | 431 |
| `manim-path` | 1,631 | 1,167 | 935 |
| `tailwindcss-breaks-2` | 611 | 474 | 420 |
| `tailwindcss-callers-1` | 112 | 404 | 107 |
| `tailwindcss-path` | 457 | 530 | 700 |
| `tailwindcss-path-2` | 307 | 463 | 658 |
| `tauri-breaks-1` | 351 | 238 | 338 |
| `tauri-breaks-2` | 1,972 | 1,891 | 2,338 |
| `tauri-path` | 280 | 143 | 296 |
| `tauri-path-2` | 426 | 390 | 84 |
| `vue-breaks-2` | 863 | 680 | 707 |
| `vue-callers-1` | 48 | 177 | 0 |
| `vue-callers-2` | 258 | 387 | 153 |
| `vue-path` | 121 | 215 | 209 |
| `whisper-breaks-1` | 675 | 533 | 456 |
| `whisper-breaks-2` | 168 | 226 | 217 |
| `whisper-callers-1` | 61 | 134 | 114 |
| `whisper-callers-2` | 399 | 806 | 494 |
| `whisper-path` | 199 | 177 | 144 |
| `youtube-dl-breaks-1` | 574 | 676 | 573 |
| `youtube-dl-breaks-2` | 1,126 | 1,111 | 1,147 |
| `youtube-dl-callers-1` | 134 | 143 | 83 |
| `youtube-dl-callers-2` | 161 | 299 | 179 |
| `youtube-dl-path` | 724 | 695 | 605 |

## Every item: right answer

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 0 of 1 | 0 of 1 | 0 of 1 |
| `act-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `act-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `act-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `act-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `code-server-breaks-2` | 0 of 1 | 0 of 1 | 1 of 1 |
| `code-server-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `code-server-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `code-server-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `frp-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `frp-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `frp-callers-1` | 0 of 1 | 0 of 1 | 1 of 1 |
| `frp-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `hugo-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `hugo-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `hugo-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `hugo-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tailwindcss-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tailwindcss-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tailwindcss-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tailwindcss-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tauri-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tauri-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tauri-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tauri-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-path` | 1 of 1 | 1 of 1 | 1 of 1 |

## Every item: answer names the fact

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 0 of 1 | 0 of 1 | 0 of 1 |
| `act-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `act-callers-1` | 0 of 1 | 0 of 1 | 0 of 1 |
| `act-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `act-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `code-server-breaks-2` | 0 of 1 | 1 of 1 | 1 of 1 |
| `code-server-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `code-server-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `code-server-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-breaks-2` | 0 of 1 | 1 of 1 | 1 of 1 |
| `etcd-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-path` | 1 of 1 | 0 of 1 | 1 of 1 |
| `etcd-path-2` | 1 of 1 | 0 of 1 | 1 of 1 |
| `fd-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-path` | 0 of 1 | 1 of 1 | 1 of 1 |
| `frp-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `frp-breaks-2` | 0 of 1 | 1 of 1 | 1 of 1 |
| `frp-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `frp-path` | 0 of 1 | 0 of 1 | 0 of 1 |
| `hugo-breaks-2` | 0 of 1 | 0 of 1 | 1 of 1 |
| `hugo-callers-1` | 0 of 1 | 1 of 1 | 1 of 1 |
| `hugo-callers-2` | 0 of 1 | 1 of 1 | 1 of 1 |
| `hugo-path` | 1 of 1 | 0 of 1 | 1 of 1 |
| `lazydocker-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-breaks-2` | 1 of 1 | 0 of 1 | 1 of 1 |
| `lazydocker-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-breaks-2` | 0 of 1 | 1 of 1 | 1 of 1 |
| `manim-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tailwindcss-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tailwindcss-callers-1` | 1 of 1 | 0 of 1 | 1 of 1 |
| `tailwindcss-path` | 0 of 1 | 0 of 1 | 0 of 1 |
| `tailwindcss-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tauri-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tauri-breaks-2` | 0 of 1 | 0 of 1 | 0 of 1 |
| `tauri-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tauri-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-callers-2` | 0 of 1 | 0 of 1 | 1 of 1 |
| `vue-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-breaks-1` | 1 of 1 | 0 of 1 | 1 of 1 |
| `whisper-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-callers-2` | 1 of 1 | 0 of 1 | 1 of 1 |
| `whisper-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-path` | 1 of 1 | 1 of 1 | 1 of 1 |

## Every item: nothing false beside the answer

| Item | no-tool | same-length | graphify |
|---|---|---|---|
| `act-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `act-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `act-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `act-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `act-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-breaks-1` | 0 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `alacritty-callers-2` | 1 of 1 | 0 of 1 | 1 of 1 |
| `alacritty-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `code-server-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `code-server-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `code-server-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `code-server-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `dive-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `etcd-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `fd-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `frp-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `frp-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `frp-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `frp-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `hugo-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `hugo-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `hugo-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `hugo-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `lazydocker-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-breaks-1` | 0 of 1 | 1 of 1 | 1 of 1 |
| `manim-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `manim-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tailwindcss-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tailwindcss-callers-1` | 0 of 1 | 1 of 1 | 1 of 1 |
| `tailwindcss-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tailwindcss-path-2` | 1 of 1 | 0 of 1 | 1 of 1 |
| `tauri-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tauri-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tauri-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `tauri-path-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `vue-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-breaks-1` | 0 of 1 | 1 of 1 | 1 of 1 |
| `whisper-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `whisper-path` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-breaks-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-breaks-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-callers-1` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-callers-2` | 1 of 1 | 1 of 1 | 1 of 1 |
| `youtube-dl-path` | 1 of 1 | 1 of 1 | 1 of 1 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
