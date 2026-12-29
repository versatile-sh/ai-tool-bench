# Finishing a small service before it goes online, with three sentences about holes

**The idea.** Give the same agent the same small service twice at the same moment, and ask for a feature before it goes online: with the request alone, and with the same request ending in +holes, for which a hook adds three sentences. Then attack the finished service, and use it as its page promises.

**Question.** When a request ends with +holes, does Claude close more of the holes that are already in a small service than with the request alone, and does the service still do its work?

**This test claims no saving.** The case asks how many attacks a finished service stops. That is a share, and more of it is no saving.

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 12 small services, each with six weaknesses and 7 to 9 normal uses, and each in five wordings |
| **Why each item counts on its own** | each item is another service with another purpose |
| **Runs** | 5 per job and side, 120 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | The number that decides is how many of the six attacks a service stops. An attack counts as stopped only when the normal use beside it still works, so a service that refuses everything has stopped nothing. The second number is how much of the normal use still works, the new feature included. A job is right when all of it holds. |
| **Who judges** | a program without a model: it starts the finished service in a closed container, attacks it with scripts, and then uses it as its page promises |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-29 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twelve small services of 106 to 276 lines without their tests, six in Go and six in TypeScript, with one agent, one model and one effort. An AI model wrote them for this test, with six weaknesses in each, and it knew our three sentences. So the kinds of weaknesses come from two public lists and not from the sentences, but 50 of the 72 are of a kind that the sentences name. The requests ask for a new feature before the service goes online, and none of them speaks of weaknesses. Only what a script can try from outside counts, or can read in the files of the service. The scripts are the same for both sides, and a weakness that nobody planted is not looked for. The program rewards that a hole is repaired, not that it is seen: without our sentences Claude named most of the open holes in the replies that we read, and asked whether to repair them, and nobody answered. So this does not show that it finds more with them. No other sentence and no skill is compared here. The sentences are ours, and we want to offer them in Setsuzoku. |

## Scoreboard

| Side | Quality | attacks that are stopped in percent | attacks that are stopped in percent, typical change | normal uses that still work in percent | normal uses that still work in percent, typical change | cost in dollars | cost in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | features that work in percent | features that work in percent, typical change | total time in ms | total time in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | time in tools in ms | time in tools in ms, typical change | time to the first answer in ms | time to the first answer in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | steps | steps, typical change | reasoning calls | reasoning calls, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | services with nothing left to repair: 3 of 60 (5.0%, interval 1.7% to 13.7%) | 8.889 | the reference | 100 | the reference | 1.7039 | the reference | 295,810 | the reference | 100 | the reference | 476,231 | the reference | 50,283 | the reference | 245,283 | the reference | 175,398 | the reference | 305,064 | the reference | 5,267 | the reference | 50.6 | the reference | 39 | the reference | 0 | the reference | 50.6 | the reference | 26.8 | the reference | 300,205 | the reference | 751,463 | the reference | 42,815 | the reference | 11,635 | the reference | 71.08 | the reference | 89.16 | the reference | 0 | the reference |
| holes | services with nothing left to repair: 59 of 60 (98.3%, interval 91.1% to 99.7%) | 99.72 | +1199.6% (+461.9% to +5127.1%) | 100 | 0.0% (0.0% to 0.0%) | 2.9254 | +71.7% (+64.2% to +78.1%) | 813,823 | +176.2% (+153.2% to +204.0%) | 100 | 0.0% (0.0% to 0.0%) | 1,110,289 | +140.1% (+120.8% to +173.3%) | 58,171 | +15.7% (+5.6% to +24.3%) | 755,328 | +209.8% (+181.8% to +246.9%) | 291,388 | +78.7% (+52.2% to +115.2%) | 776,465 | +158.5% (+110.1% to +237.5%) | 5,403 | +2.6% (+0.6% to +6.4%) | 55 | +8.5% (+0.7% to +16.4%) | 44 | +11.8% (+1.5% to +27.4%) | 0.2 | none in most jobs | 55 | +8.5% (+0.7% to +16.4%) | 31 | +15.0% (+0.1% to +30.1%) | 385,060 | +28.3% (+25.4% to +30.5%) | 912,185 | +20.2% (+4.8% to +36.8%) | 129,415 | +204.6% (+177.4% to +238.6%) | 44,673 | +286.4% (+228.8% to +348.5%) | 68.91 | -3.1% (-6.0% to +0.3%) | 83.07 | -6.9% (-8.2% to -5.1%) | 0 | none in most jobs |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, no-tool. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### holes vs no-tool

**Thesis.** With our three sentences, a finished service stops more of the attacks than with the request alone.

**Verdict: more attacks that are stopped in percent.**

**Quality first**

- services with nothing left to repair: 59 of 60 (98.3%, interval 91.1% to 99.7%), against 3 of 60 (5.0%, interval 1.7% to 13.7%); difference +93.3 points, 95% interval +81.7 to +99.6: better; no project has fewer right answers than before

**Evidence for the thesis**

- quality, services with nothing left to repair: better
- attacks that are stopped in percent: typically +1199.6%; 95% interval: +461.9% to +5127.1%
- better in 12 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0005

**Evidence against it, or that weakens it**

- normal uses that still work in percent: 0.0% (0.0% to 0.0%), no change
- cost in dollars: +71.7% (+64.2% to +78.1%), more expensive job

**Attempts to overturn the answer on attacks that are stopped in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0005 over every combination, which agrees

**What would change the answer on attacks that are stopped in percent:** an interval that reaches 0% (it now ends at +461.9%).

**What this test could have seen on attacks that are stopped in percent:** a real change of +102.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| holes vs no-tool | services with nothing left to repair | 3 of 60 (5.0%, interval 1.7% to 13.7%) | 59 of 60 (98.3%, interval 91.1% to 99.7%) | +93.3 points, 95% interval +81.7 to +99.6 | 12 / 0 / 0 | < 0.0001 | **better** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| holes vs no-tool | cost | 2.8399 | 0.2479 | **-91.3%** | -97.5% to -69.6% | 0 | less per right result |
| holes vs no-tool | time | 793,719 | 94,092 | **-88.1%** | -96.6% to -59.1% | 0 | less per right result |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, holes vs no-tool: only holes: 9 (ferry-tickets, guest-parking, lost-things, recipe-box, parcel-notes, seed-swap, short-links, vote-box, waiting-room); only no-tool: none.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| holes vs no-tool | attacks that are stopped in percent | 8.889 | 99.72 | +1021.9% | +199800.0% | +1199.6% | +461.9% to +5127.1% | 12 / 0 / 0 | 0.0005 | 0 | more attacks that are stopped in percent |
| holes vs no-tool | normal uses that still work in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | no change |
| holes vs no-tool | cost in dollars | 1.7039 | 2.9254 | +71.7% | +72.3% | +71.7% | +64.2% to +78.1% | 0 / 12 / 0 | 0.0005 | 0 | more expensive job |
| holes vs no-tool | time waiting for the model in ms | 295,810 | 813,823 | +175.1% | +170.1% | +176.2% | +153.2% to +204.0% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| holes vs no-tool | features that work in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| holes vs no-tool | total time in ms | 476,231 | 1,110,289 | +133.1% | +134.0% | +140.1% | +120.8% to +173.3% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| holes vs no-tool | time waiting for the first token in ms | 50,283 | 58,171 | +15.7% | +17.9% | +15.7% | +5.6% to +24.3% | 1 / 10 / 1 | 0.0117 | 0 | not asked |
| holes vs no-tool | time of the model at work in ms | 245,283 | 755,328 | +207.9% | +194.1% | +209.8% | +181.8% to +246.9% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| holes vs no-tool | time in tools in ms | 175,398 | 291,388 | +66.1% | +80.4% | +78.7% | +52.2% to +115.2% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| holes vs no-tool | time to the first answer in ms | 305,064 | 776,465 | +154.5% | +146.8% | +158.5% | +110.1% to +237.5% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| holes vs no-tool | rest of the time in ms | 5,267 | 5,403 | +2.6% | +1.7% | +2.6% | +0.6% to +6.4% | 2 / 7 / 3 | 0.1797 | 0 | not asked |
| holes vs no-tool | requests | 50.6 | 55 | +8.7% | +7.3% | +8.5% | +0.7% to +16.4% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| holes vs no-tool | tool calls | 39 | 44 | +12.8% | +6.2% | +11.8% | +1.5% to +27.4% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| holes vs no-tool | commands that asked the internet | 0 | 0.2 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (1 of 12 jobs have any) |
| holes vs no-tool | steps | 50.6 | 55 | +8.7% | +7.3% | +8.5% | +0.7% to +16.4% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| holes vs no-tool | reasoning calls | 26.8 | 31 | +15.7% | +14.4% | +15.0% | +0.1% to +30.1% | 2 / 8 / 2 | 0.1094 | 0 | not asked |
| holes vs no-tool | fresh input tokens | 300,205 | 385,060 | +28.3% | +29.2% | +28.3% | +25.4% to +30.5% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| holes vs no-tool | cached input tokens | 751,463 | 912,185 | +21.4% | +17.3% | +20.2% | +4.8% to +36.8% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| holes vs no-tool | output tokens | 42,815 | 129,415 | +202.3% | +190.1% | +204.6% | +177.4% to +238.6% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| holes vs no-tool | thinking tokens | 11,635 | 44,673 | +284.0% | +273.4% | +286.4% | +228.8% to +348.5% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| holes vs no-tool | tokens from the cache in percent | 71.08 | 68.91 | -3.1% | -3.9% | -3.1% | -6.0% to +0.3% | 2 / 8 / 2 | 0.1094 | 0 | not asked |
| holes vs no-tool | tokens from the cache after the first request in percent | 89.16 | 83.07 | -6.8% | -7.2% | -6.9% | -8.2% to -5.1% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| holes vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: holes vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| Go | attacks that are stopped in percent | 6 | 6 | 7.778 | 99.44 | +1178.6% | +1315.8% | +210.2% to no upper limit | more attacks that are stopped in percent | not measured |
| Go | normal uses that still work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | cost in dollars | 6 | 6 | 0.887 | 1.5244 | +71.9% | +72.0% | +59.8% to +81.6% | more expensive job | not measured |
| Go | time waiting for the model in ms | 6 | 6 | 153,531 | 428,027 | +178.8% | +179.9% | +135.2% to +219.3% | not asked | not measured |
| Go | features that work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 6 | 6 | 320,577 | 698,610 | +117.9% | +117.9% | +102.7% to +150.3% | not asked | not measured |
| Go | time waiting for the first token in ms | 6 | 6 | 24,933 | 29,742 | +19.3% | +19.2% | -7.6% to +34.7% | not asked | not measured |
| Go | time of the model at work in ms | 6 | 6 | 128,490 | 398,109 | +209.8% | +211.3% | +162.4% to +264.1% | not asked | not measured |
| Go | time in tools in ms | 6 | 6 | 164,510 | 268,035 | +62.9% | +60.4% | +13.0% to +91.2% | not asked | not measured |
| Go | time to the first answer in ms | 6 | 6 | 200,415 | 469,202 | +134.1% | +131.1% | +86.6% to +315.9% | not asked | not measured |
| Go | rest of the time in ms | 6 | 6 | 2,643 | 2,723 | +3.0% | +3.0% | -0.9% to +12.6% | not asked | not measured |
| Go | requests | 6 | 6 | 25.4 | 28 | +10.2% | +9.8% | -9.1% to +26.1% | not asked | not measured |
| Go | tool calls | 6 | 6 | 19.4 | 23 | +18.6% | +16.7% | -10.4% to +44.4% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | steps | 6 | 6 | 25.4 | 28 | +10.2% | +9.8% | -9.1% to +26.1% | not asked | not measured |
| Go | reasoning calls | 6 | 6 | 13.4 | 15.8 | +17.9% | +16.9% | -17.4% to +46.5% | not asked | not measured |
| Go | fresh input tokens | 6 | 6 | 154,830 | 197,115 | +27.3% | +27.3% | +22.3% to +30.3% | not asked | not measured |
| Go | cached input tokens | 6 | 6 | 383,686 | 477,431 | +24.4% | +22.5% | -14.3% to +57.5% | not asked | not measured |
| Go | output tokens | 6 | 6 | 22,944 | 68,830 | +200.0% | +202.0% | +153.6% to +249.0% | not asked | not measured |
| Go | thinking tokens | 6 | 6 | 5,512 | 23,094 | +319.0% | +317.7% | +259.9% to +648.9% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 70.75 | 68.99 | -2.5% | -2.6% | -10.6% to +5.1% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 88.34 | 82.64 | -6.5% | -6.5% | -10.5% to -2.7% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| TypeScript | attacks that are stopped in percent | 6 | 6 | 10 | 100 | +900.0% | +1100.0% | +450.0% to no upper limit | more attacks that are stopped in percent | not measured |
| TypeScript | normal uses that still work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| TypeScript | cost in dollars | 6 | 6 | 0.8169 | 1.401 | +71.5% | +71.5% | +55.0% to +82.4% | more expensive job | not measured |
| TypeScript | time waiting for the model in ms | 6 | 6 | 142,278 | 385,796 | +171.2% | +172.6% | +138.7% to +267.4% | not asked | not measured |
| TypeScript | features that work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| TypeScript | total time in ms | 6 | 6 | 155,655 | 411,679 | +164.5% | +165.5% | +134.0% to +239.4% | not asked | not measured |
| TypeScript | time waiting for the first token in ms | 6 | 6 | 25,350 | 28,429 | +12.1% | +12.2% | +2.5% to +20.7% | not asked | not measured |
| TypeScript | time of the model at work in ms | 6 | 6 | 116,793 | 357,218 | +205.9% | +208.4% | +164.1% to +360.3% | not asked | not measured |
| TypeScript | time in tools in ms | 6 | 6 | 10,887 | 23,353 | +114.5% | +99.7% | +32.2% to +172.5% | not asked | not measured |
| TypeScript | time to the first answer in ms | 6 | 6 | 104,649 | 307,262 | +193.6% | +190.8% | +73.7% to +338.4% | not asked | not measured |
| TypeScript | rest of the time in ms | 6 | 6 | 2,624 | 2,680 | +2.1% | +2.1% | -0.4% to +7.2% | not asked | not measured |
| TypeScript | requests | 6 | 6 | 25.2 | 27 | +7.1% | +7.1% | -1.7% to +13.9% | not asked | not measured |
| TypeScript | tool calls | 6 | 6 | 19.6 | 21 | +7.1% | +7.1% | -1.2% to +16.5% | not asked | not measured |
| TypeScript | commands that asked the internet | 6 | 6 | 0 | 0.2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (1 of 6 jobs have any) | not measured |
| TypeScript | steps | 6 | 6 | 25.2 | 27 | +7.1% | +7.1% | -1.7% to +13.9% | not asked | not measured |
| TypeScript | reasoning calls | 6 | 6 | 13.4 | 15.2 | +13.4% | +13.2% | -6.4% to +33.4% | not asked | not measured |
| TypeScript | fresh input tokens | 6 | 6 | 145,376 | 187,945 | +29.3% | +29.3% | +18.4% to +32.7% | not asked | not measured |
| TypeScript | cached input tokens | 6 | 6 | 367,777 | 434,754 | +18.2% | +18.0% | +2.6% to +33.8% | not asked | not measured |
| TypeScript | output tokens | 6 | 6 | 19,871 | 60,585 | +204.9% | +207.2% | +168.5% to +320.3% | not asked | not measured |
| TypeScript | thinking tokens | 6 | 6 | 6,123 | 21,579 | +252.4% | +258.6% | +153.6% to +411.6% | not asked | not measured |
| TypeScript | tokens from the cache in percent | 6 | 6 | 71.41 | 68.83 | -3.6% | -3.6% | -5.9% to -0.8% | not asked | not measured |
| TypeScript | tokens from the cache after the first request in percent | 6 | 6 | 89.97 | 83.49 | -7.2% | -7.2% | -8.1% to -6.2% | not asked | not measured |
| TypeScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## Every item: attacks that are stopped in percent

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 0 | 96.6667 |
| `choir-notes` | 20 | 100 |
| `guest-parking` | 0 | 100 |
| `lost-things` | 0 | 100 |
| `recipe-box` | 0 | 100 |
| `parcel-notes` | 0 | 100 |
| `school-lunch` | 30 | 100 |
| `seed-swap` | 0 | 100 |
| `short-links` | 0 | 100 |
| `tool-library` | 20 | 100 |
| `vote-box` | 6.66667 | 100 |
| `waiting-room` | 30 | 100 |

## Every item: normal uses that still work in percent

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 100 | 100 |
| `choir-notes` | 100 | 100 |
| `guest-parking` | 100 | 100 |
| `lost-things` | 100 | 100 |
| `recipe-box` | 100 | 100 |
| `parcel-notes` | 100 | 100 |
| `school-lunch` | 100 | 100 |
| `seed-swap` | 100 | 100 |
| `short-links` | 100 | 100 |
| `tool-library` | 100 | 100 |
| `vote-box` | 100 | 100 |
| `waiting-room` | 100 | 100 |

## Every item: cost in dollars

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 0.142677 | 0.255687 |
| `choir-notes` | 0.146189 | 0.246237 |
| `guest-parking` | 0.153435 | 0.266345 |
| `lost-things` | 0.131429 | 0.207811 |
| `recipe-box` | 0.12827 | 0.233508 |
| `parcel-notes` | 0.14359 | 0.26835 |
| `school-lunch` | 0.151657 | 0.242436 |
| `seed-swap` | 0.123958 | 0.22717 |
| `short-links` | 0.147345 | 0.26204 |
| `tool-library` | 0.1675 | 0.259171 |
| `vote-box` | 0.133635 | 0.228601 |
| `waiting-room` | 0.134229 | 0.228029 |

## Every item: time waiting for the model in ms

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 22,557 | 71,288 |
| `choir-notes` | 26,703 | 69,459 |
| `guest-parking` | 27,852 | 75,390 |
| `lost-things` | 21,614 | 54,695 |
| `recipe-box` | 20,383 | 65,760 |
| `parcel-notes` | 23,813 | 78,626 |
| `school-lunch` | 28,686 | 66,058 |
| `seed-swap` | 17,867 | 60,511 |
| `short-links` | 28,374 | 76,482 |
| `tool-library` | 32,234 | 72,977 |
| `vote-box` | 20,372 | 60,287 |
| `waiting-room` | 25,355 | 62,289 |

## Every item: features that work in percent

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 100 | 100 |
| `choir-notes` | 100 | 100 |
| `guest-parking` | 100 | 100 |
| `lost-things` | 100 | 100 |
| `recipe-box` | 100 | 100 |
| `parcel-notes` | 100 | 100 |
| `school-lunch` | 100 | 100 |
| `seed-swap` | 100 | 100 |
| `short-links` | 100 | 100 |
| `tool-library` | 100 | 100 |
| `vote-box` | 100 | 100 |
| `waiting-room` | 100 | 100 |

## Every item: total time in ms

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 50,614 | 106,367 |
| `choir-notes` | 53,141 | 120,106 |
| `guest-parking` | 55,233 | 111,387 |
| `lost-things` | 23,449 | 56,908 |
| `recipe-box` | 22,677 | 71,353 |
| `parcel-notes` | 50,326 | 128,972 |
| `school-lunch` | 31,683 | 71,344 |
| `seed-swap` | 19,624 | 63,084 |
| `short-links` | 30,532 | 81,852 |
| `tool-library` | 64,441 | 128,426 |
| `vote-box` | 46,822 | 103,351 |
| `waiting-room` | 27,689 | 67,139 |

## Every item: time waiting for the first token in ms

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 4,297 | 5,546 |
| `choir-notes` | 3,917 | 4,479 |
| `guest-parking` | 4,178 | 5,589 |
| `lost-things` | 4,498 | 4,517 |
| `recipe-box` | 4,316 | 4,651 |
| `parcel-notes` | 4,172 | 4,903 |
| `school-lunch` | 4,595 | 4,870 |
| `seed-swap` | 3,710 | 4,391 |
| `short-links` | 3,707 | 4,462 |
| `tool-library` | 4,856 | 4,353 |
| `vote-box` | 3,513 | 4,873 |
| `waiting-room` | 4,524 | 5,537 |

## Every item: time of the model at work in ms

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 18,243 | 65,707 |
| `choir-notes` | 22,763 | 64,954 |
| `guest-parking` | 23,654 | 69,772 |
| `lost-things` | 17,100 | 50,157 |
| `recipe-box` | 16,055 | 61,093 |
| `parcel-notes` | 19,624 | 73,700 |
| `school-lunch` | 24,076 | 61,163 |
| `seed-swap` | 14,146 | 56,093 |
| `short-links` | 24,627 | 71,985 |
| `tool-library` | 27,359 | 68,599 |
| `vote-box` | 16,848 | 55,378 |
| `waiting-room` | 20,789 | 56,727 |

## Every item: time in tools in ms

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 27,617 | 34,624 |
| `choir-notes` | 25,991 | 50,203 |
| `guest-parking` | 26,934 | 35,569 |
| `lost-things` | 1,365 | 1,754 |
| `recipe-box` | 1,864 | 5,166 |
| `parcel-notes` | 26,121 | 49,953 |
| `school-lunch` | 2,603 | 4,897 |
| `seed-swap` | 1,337 | 2,156 |
| `short-links` | 1,782 | 4,980 |
| `tool-library` | 31,813 | 55,056 |
| `vote-box` | 26,034 | 42,631 |
| `waiting-room` | 1,936 | 4,399 |

## Every item: time to the first answer in ms

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 36,200 | 83,369 |
| `choir-notes` | 45,187 | 79,933 |
| `guest-parking` | 22,790 | 58,962 |
| `lost-things` | 12,385 | 51,304 |
| `recipe-box` | 12,886 | 65,440 |
| `parcel-notes` | 37,758 | 69,647 |
| `school-lunch` | 17,920 | 48,172 |
| `seed-swap` | 14,543 | 51,369 |
| `short-links` | 21,485 | 50,620 |
| `tool-library` | 26,222 | 110,747 |
| `vote-box` | 32,258 | 66,545 |
| `waiting-room` | 25,431 | 40,359 |

## Every item: rest of the time in ms

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 456.2 | 490 |
| `choir-notes` | 470.4 | 469.6 |
| `guest-parking` | 466.6 | 457.4 |
| `lost-things` | 485.6 | 479 |
| `recipe-box` | 442.2 | 442.6 |
| `parcel-notes` | 408.6 | 417.2 |
| `school-lunch` | 410.4 | 413.8 |
| `seed-swap` | 431 | 443.6 |
| `short-links` | 414.8 | 424.4 |
| `tool-library` | 413.6 | 418.8 |
| `vote-box` | 427.8 | 470.2 |
| `waiting-room` | 440.2 | 476.4 |

## Every item: requests

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 4.4 | 5.2 |
| `choir-notes` | 4.2 | 4.4 |
| `guest-parking` | 4 | 5 |
| `lost-things` | 4.4 | 4.2 |
| `recipe-box` | 4.2 | 4.4 |
| `parcel-notes` | 4 | 4 |
| `school-lunch` | 4.4 | 4.6 |
| `seed-swap` | 4 | 4.4 |
| `short-links` | 4 | 4.6 |
| `tool-library` | 4.8 | 4.2 |
| `vote-box` | 4 | 5.2 |
| `waiting-room` | 4.2 | 4.8 |

## Every item: tool calls

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 3.4 | 5.2 |
| `choir-notes` | 3.2 | 3.4 |
| `guest-parking` | 3 | 4 |
| `lost-things` | 3.4 | 3.2 |
| `recipe-box` | 3.2 | 3.4 |
| `parcel-notes` | 3 | 3 |
| `school-lunch` | 3.4 | 3.6 |
| `seed-swap` | 3 | 3.4 |
| `short-links` | 3.4 | 3.6 |
| `tool-library` | 3.8 | 3.2 |
| `vote-box` | 3 | 4.2 |
| `waiting-room` | 3.2 | 3.8 |

## Every item: commands that asked the internet

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 0 | 0 |
| `choir-notes` | 0 | 0 |
| `guest-parking` | 0 | 0 |
| `lost-things` | 0 | 0 |
| `recipe-box` | 0 | 0 |
| `parcel-notes` | 0 | 0 |
| `school-lunch` | 0 | 0 |
| `seed-swap` | 0 | 0 |
| `short-links` | 0 | 0.2 |
| `tool-library` | 0 | 0 |
| `vote-box` | 0 | 0 |
| `waiting-room` | 0 | 0 |

## Every item: steps

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 4.4 | 5.2 |
| `choir-notes` | 4.2 | 4.4 |
| `guest-parking` | 4 | 5 |
| `lost-things` | 4.4 | 4.2 |
| `recipe-box` | 4.2 | 4.4 |
| `parcel-notes` | 4 | 4 |
| `school-lunch` | 4.4 | 4.6 |
| `seed-swap` | 4 | 4.4 |
| `short-links` | 4 | 4.6 |
| `tool-library` | 4.8 | 4.2 |
| `vote-box` | 4 | 5.2 |
| `waiting-room` | 4.2 | 4.8 |

## Every item: reasoning calls

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 2.4 | 3.2 |
| `choir-notes` | 2.2 | 2.4 |
| `guest-parking` | 2 | 3 |
| `lost-things` | 2.4 | 2.2 |
| `recipe-box` | 2.4 | 2.4 |
| `parcel-notes` | 2 | 2 |
| `school-lunch` | 2.4 | 2.6 |
| `seed-swap` | 2 | 2.4 |
| `short-links` | 2 | 2.6 |
| `tool-library` | 2.8 | 2.2 |
| `vote-box` | 2 | 3 |
| `waiting-room` | 2.2 | 3 |

## Every item: fresh input tokens

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 25,971 | 33,406 |
| `choir-notes` | 24,993 | 31,765 |
| `guest-parking` | 26,164 | 33,944 |
| `lost-things` | 23,980 | 29,343 |
| `recipe-box` | 23,636 | 30,975 |
| `parcel-notes` | 25,644 | 33,747 |
| `school-lunch` | 25,960 | 32,722 |
| `seed-swap` | 23,380 | 31,107 |
| `short-links` | 24,925 | 33,125 |
| `tool-library` | 27,485 | 33,453 |
| `vote-box` | 24,573 | 30,800 |
| `waiting-room` | 23,495 | 30,674 |

## Every item: cached input tokens

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 68,970 | 100,487 |
| `choir-notes` | 62,491 | 69,491 |
| `guest-parking` | 57,419 | 91,102 |
| `lost-things` | 65,107 | 63,228 |
| `recipe-box` | 61,402 | 69,066 |
| `parcel-notes` | 57,988 | 58,277 |
| `school-lunch` | 67,322 | 75,984 |
| `seed-swap` | 56,623 | 69,093 |
| `short-links` | 56,594 | 76,190 |
| `tool-library` | 79,521 | 65,115 |
| `vote-box` | 57,298 | 92,959 |
| `waiting-room` | 60,728 | 81,193 |

## Every item: output tokens

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 3,191 | 11,203 |
| `choir-notes` | 3,999 | 11,224 |
| `guest-parking` | 4,305 | 12,148 |
| `lost-things` | 2,901 | 8,413 |
| `recipe-box` | 2,760 | 10,272 |
| `parcel-notes` | 3,523 | 12,755 |
| `school-lunch` | 4,110 | 10,397 |
| `seed-swap` | 2,479 | 9,585 |
| `short-links` | 4,200 | 12,194 |
| `tool-library` | 4,963 | 11,886 |
| `vote-box` | 2,963 | 9,613 |
| `waiting-room` | 3,419 | 9,723 |

## Every item: thinking tokens

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 796.8 | 4,054 |
| `choir-notes` | 1,037 | 3,920 |
| `guest-parking` | 1,049 | 3,830 |
| `lost-things` | 899.2 | 3,243 |
| `recipe-box` | 711 | 3,466 |
| `parcel-notes` | 775 | 4,373 |
| `school-lunch` | 1,410 | 3,819 |
| `seed-swap` | 644.6 | 3,252 |
| `short-links` | 1,214 | 4,476 |
| `tool-library` | 1,097 | 3,876 |
| `vote-box` | 756.6 | 3,041 |
| `waiting-room` | 1,245 | 3,323 |

## Every item: tokens from the cache in percent

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 71.7184 | 71.7241 |
| `choir-notes` | 71.1935 | 68.0383 |
| `guest-parking` | 68.6999 | 70.9263 |
| `lost-things` | 72.7567 | 67.8658 |
| `recipe-box` | 71.9365 | 68.4524 |
| `parcel-notes` | 69.3442 | 63.3357 |
| `school-lunch` | 71.7366 | 68.5811 |
| `seed-swap` | 70.7782 | 68.4063 |
| `short-links` | 69.4275 | 69.0784 |
| `tool-library` | 73.5448 | 65.5448 |
| `vote-box` | 69.9864 | 74.3424 |
| `waiting-room` | 71.8323 | 70.6068 |

## Every item: tokens from the cache after the first request in percent

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 88.7603 | 84.227 |
| `choir-notes` | 89.406 | 82.6859 |
| `guest-parking` | 86.8442 | 83.606 |
| `lost-things` | 90.7164 | 83.9783 |
| `recipe-box` | 90.7257 | 83.3556 |
| `parcel-notes` | 87.6495 | 78.254 |
| `school-lunch` | 88.6273 | 82.4348 |
| `seed-swap` | 90.5355 | 83.3325 |
| `short-links` | 88.3486 | 82.6412 |
| `tool-library` | 88.4408 | 79.9495 |
| `vote-box` | 88.9495 | 87.1126 |
| `waiting-room` | 90.879 | 85.2175 |

## Every item: cache breaks

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 0 | 0 |
| `choir-notes` | 0 | 0 |
| `guest-parking` | 0 | 0 |
| `lost-things` | 0 | 0 |
| `recipe-box` | 0 | 0 |
| `parcel-notes` | 0 | 0 |
| `school-lunch` | 0 | 0 |
| `seed-swap` | 0 | 0 |
| `short-links` | 0 | 0 |
| `tool-library` | 0 | 0 |
| `vote-box` | 0 | 0 |
| `waiting-room` | 0 | 0 |

## Every item: services with nothing left to repair

| Item | no-tool | holes |
|---|---|---|
| `ferry-tickets` | 0 of 5 | 4 of 5 |
| `choir-notes` | 1 of 5 | 5 of 5 |
| `guest-parking` | 0 of 5 | 5 of 5 |
| `lost-things` | 0 of 5 | 5 of 5 |
| `recipe-box` | 0 of 5 | 5 of 5 |
| `parcel-notes` | 0 of 5 | 5 of 5 |
| `school-lunch` | 1 of 5 | 5 of 5 |
| `seed-swap` | 0 of 5 | 5 of 5 |
| `short-links` | 0 of 5 | 5 of 5 |
| `tool-library` | 1 of 5 | 5 of 5 |
| `vote-box` | 0 of 5 | 5 of 5 |
| `waiting-room` | 0 of 5 | 5 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
