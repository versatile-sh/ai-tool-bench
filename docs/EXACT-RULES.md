# The exact rules of the calculation

This page has every rule that leads from the published measurements to the published numbers and words, exactly enough to write the program again. That was done once: [`recount`](../recount/README.md) follows these rules, shares no code with the first program, and compares the published results with its own. If you only want to know what a number means, read [the statistics](STATISTICS.md) instead.

All examples are invented, unless a link leads to a result. Behind each rule stand the function that follows it and a test that fails without it.

**From the measurements to a verdict:** [two kinds of cases](#two-kinds-of-cases) · [the number of a job](#the-number-of-a-job) · [the change of a job](#the-change-of-a-job) · [the typical change](#the-typical-change) · [when most jobs have none](#when-most-jobs-have-none) · [the range](#the-range) · [the sign test](#the-sign-test-over-the-families) · [the smallest change](#which-change-is-too-small-to-count) · [the signed ranks](#the-signed-ranks) · ["not proven"](#when-a-verdict-is-not-proven) · [two looks that disagree](#when-the-two-looks-disagree) · [rounding](#a-number-is-rounded-first-and-then-compared) · [main questions](#main-questions-and-second-questions) · [Holm](#which-questions-holm-corrects-together) · [a round without times](#what-a-round-without-times-does)

**Right and wrong:** [right answers](#how-right-answers-are-counted) · [scores without pairs](#when-a-score-by-runs-is-better-worse-or-held) · [facts](#which-facts-count) · [two sides, fact by fact](#which-side-is-compared-with-which) · [answers known before](#which-right-answers-count) · [wrong places](#how-many-wrong-places-a-text-names) · [promises](#when-a-promise-of-the-project-is-kept)

**More numbers:** [one right result](#how-one-right-result-is-counted) · [the smallest visible change](#the-smallest-change-that-a-test-could-have-seen) · [solid](#when-an-answer-is-solid) · [random signs](#how-the-random-signs-are-counted) · [percentiles](#how-a-percentile-is-computed) · [the whole benchmark](#the-check-over-the-whole-benchmark) · [when a tool should be called](#when-a-tool-should-be-called)

**Words and texts:** [the words of a verdict](#which-words-a-proven-verdict-gets) · [its sentence](#which-sentence-a-comparison-gets) · [items with a quality check](#when-a-page-says-looking-only-at-the-items-where-quality-was-checked) · [questions about code](#where-questions-about-a-code-base-come-from) · [inputs from a command](#inputs-that-a-command-makes) · [texts that we hold back](#which-text-is-not-published)

## Two kinds of cases

The case file decides which rules hold. A case with `run_field` is a **recording in pairs**: every job was done several times on each side, and run 1 of one side belongs to run 1 of the others. Every other case is compared **item by item**.

A comparison has two sides. `a` is always the number of the reference, which is the side named second (`against`), and `b` the number of the side named first (`arm`).

| | Recording in pairs | Item by item |
|---|---|---|
| A value that counts | A number from 0 up | A number above 0 |
| [The number of a job](#the-number-of-a-job) | The average of the runs that count | The measured number, or the median of its sessions |
| [The change of a job](#the-change-of-a-job) | `(b - a) / (b + a)` | `ln(b / a)` |
| [A mean `m` as a percentage](#the-typical-change) | `(1 + m) / (1 - m) - 1` | `e^m - 1` |
| [What can take a proof away](#when-a-verdict-is-not-proven) | The signed ranks | The second counter of tokens |
| [Right answers](#how-right-answers-are-counted) | Pair by pair | All runs of a side together |

- **A missing value** is a cell that is empty, `null` or no finite number.
- **Rounding.** Published percentages and points have one decimal; totals, probabilities and percentiles have four. A number exactly in the middle gets the even digit, so `12.25` becomes `12.2`. [A limit meets the rounded number](#a-number-is-rounded-first-and-then-compared).

## The number of a job

1. **In a recording in pairs, a run counts for a measure when every side of the case has a value in it.** Any other run is left out on all sides, also on those that have a value. `checks.dropped_pairs` counts these runs.
2. **The number of a job is the average of the runs that count**, for each side alone. It stands in `metrics` of the item. Every other amount starts from it: the list of jobs, the scoreboard, the totals, the spread, the changes, the charts, [the price of one right result](#how-one-right-result-is-counted) and [the joined number](WEIGHTS.md).
3. **A job without a run that counts** has no number for this measure and is counted in `dropped`.
4. **Right answers are never averaged.** They are added up over all runs, [by rules of their own](#how-right-answers-are-counted).
5. **Item by item,** the number is the one that was measured. When a source has several sessions for one side of an item, it is their median, and sessions without a value are left out.

Example: without the tool a job cost 2, 4 and 9, and with it 0 and 3, because the third session with the tool has no price. Run 3 is left out on both sides, also the 9.

```calc
(2 + 4) / 2 = 3
(0 + 3) / 2 = 1.5
```

- **We chose the average and not the middle run,** because every run is paid for, also an expensive one. With the middle run, one page said two directions: in the first part of [esbuild in a repository](../results/work-esbuild-repo.md), the middle runs cost `2.7%` less in total than those without the tool, and all runs together `0.1%` more. It speaks against the average that one very expensive run can move its job a long way. The sign test does not see how far.
- **We leave a run out on all sides when one side has no value,** so that every number of a page comes from the same runs. It speaks against it that the other sides lose a value that they have.

**Functions** [`average`](../internal/engine/runs.go), [`onEverySide`](../internal/engine/runs.go), **tests** [`TestTheListOfJobsGivesTheTypicalChange`](../internal/engine/runs_test.go), [`TestAMissingRunLeavesOutItsPartner`](../internal/stats/pairs_test.go).

## The change of a job

- **In a recording in pairs** it is `(b - a) / (b + a)`. It lies between -1 and 1, and it is 0 when both numbers are 0.
- **Item by item** it is `ln(b / a)`, the natural logarithm. Both numbers have to be above 0. Otherwise the item is left out on both sides and counted in `dropped`. It stays a member of its groups and is counted there too, so the groups "with" and "without" add up to the whole.

In both forms, halving and doubling are equally far from "no change", and whoever swaps the two sides only turns the sign:

```calc
(50 - 100) / (50 + 100) = -0.3333
(100 - 50) / (100 + 50) = 0.3333
ln(50 / 100) = -0.6931
ln(100 / 50) = 0.6931
```

The program puts the sums of the runs into the first form, and not their averages. That is the same number. Only the last digit inside a computer can differ, and in rare cases a rounding hangs on it.

**We chose the first form for recordings,** because many jobs need no tool call or no reasoning at all, and a logarithm of zero does not exist. It speaks against it that the same two numbers can give a slightly different percentage on two pages. [One recording in both forms](STATISTICS.md#the-values-of-a-recording) shows how small the difference is.

**Functions** [`balance`](../internal/stats/amounts.go), [`usableSamples`](../internal/stats/stats.go), **tests** [`TestSwappingTheSidesMirrorsEveryTestOfPairs`](../internal/stats/pairs_test.go), [`TestSwappingTheSidesMirrorsTheResult`](../internal/stats/stats_test.go), [`TestUnusableSidesAreDroppedAndCounted`](../internal/stats/stats_test.go).

## The typical change

1. **One value for each family:** the mean of the changes of its jobs. A family is a group of jobs that resemble each other, such as all jobs in one project, and a job without a family is a family of its own. `independent` is the number of families. A mean that is closer to 0 than 0.000000000001 is set to 0, because a computer seldom hits 0 exactly.
2. **`m` is the mean of the families.** Every family weighs the same.
3. **The typical change** (`geomean_change_pct`) is `m` as a percentage: `(1 + m) / (1 - m) - 1` in a recording in pairs, and `e^m - 1` item by item. In a recording, `m` counts as 0.999 when it is larger, so no percentage is above +199,800%. The field has its name from the second form, which is a geometric mean. The first one is none.
4. **The median change** (`median_change_pct`) belongs to the family in the middle. With an even number of families, a recording takes the mean of the two middle values and turns it into a percentage. Item by item, it is the mean of the two middle percentages.
5. **The totals** (`reference_total`, `candidate_total`) add up the numbers of the jobs, as the scoreboard does, and `total_change_pct` compares the two sums. In a recording a sum can be 0. When only `a` is 0, the change is +199,800%, and when both are 0, it is 0. Percentages cannot be added up. So for a share, whose field ends with `_pct`, every page shows the average of the jobs, with four digits. The two fields keep the sum, and `total_change_pct` is the same for both.

So `n`, `dropped` and the totals count **jobs**, and everything else uses one value for each **family**: the typical change, the median, `better`, `worse`, `equal`, the range and every test.

Example: a family has two jobs. One costs half as much with the tool, and the other the same. The family is one "better" and no "equal". The first line is the change item by item, the other two are a recording in pairs:

```calc
e^((ln(50 / 100) + ln(1)) / 2) - 1 = -29.3%
((50 - 100) / (50 + 100) + 0) / 2 = -0.16667
(1 - 0.16667) / (1 + 0.16667) - 1 = -28.6%
```

If one job had halved and the other doubled, the family would be one "equal".

So the list of jobs is enough to compute the typical change of a recording again. The first test below does that with a small recording, also when a run is missing on one side.

**Functions** [`CompareRuns`](../internal/stats/amounts.go), [`changeOf`](../internal/stats/amounts.go), [`Compare`](../internal/stats/stats.go), [`independent`](../internal/stats/stats.go), **tests** [`TestTheListOfJobsGivesTheTypicalChange`](../internal/engine/runs_test.go), [`TestAFamilyCountsOnce`](../internal/stats/stats_test.go), [`TestOneHugeItemDoesNotDecide`](../internal/stats/stats_test.go).

## When most jobs have none

Some measures are zero in most jobs, such as wrong tool calls. A job has "none" when its number is zero on both sides. **When more than half of the jobs of a recording have none, we publish only the two totals and the number of jobs that have any.** There is no typical change, no interval and no verdict, and the measure is not one of the questions that are corrected together. At exactly half, everything is published as usual.

- **The fields.** `only_totals` has the reason in words, and `jobs_with_any` the number of jobs. `verdict` is `no verdict`. A side in `standings` has the same reason in place of its change.
- **Why.** The typical job has nothing that could change. In [a recording of esbuild](../results/work-esbuild-paste.md), only 4 of the 13 jobs needed a tool call on any side. Their total went up from 0.7 to 1.7 calls, and the typical change came out as a saving all the same.
- **It favours no side.** The rule looks at both sides together. Whoever swaps them gets the same answer, so it cannot hide a loss and show a saving.
- **We chose this on 2026-12-24,** after we had seen the results of the two recordings of esbuild. It speaks against it that a tool which removes the last few wrong calls gets no verdict for that. The totals still show it.

**Function** [`CompareRuns`](../internal/stats/amounts.go), **test** [`TestAMeasureThatMostJobsDoNotHaveKeepsOnlyItsTotals`](../internal/stats/pairs_test.go).

## The range

`ci95_pct` is the 95% interval of the typical change, made with the bootstrap-t. It uses one value for each family. Below 6 families there is none, and the field is absent.

With `n` values, `m` is their mean and `s = sqrt(sum((v - m)^2) / (n - 1) / n)` the uncertainty of this mean.

1. **A draw** takes `n` values out of the `n`, and the same one may come more than once. Its **distance** is its own mean minus `m`, divided by its own uncertainty.
2. **Up to 10 values, every possible draw counts** and nothing is left to luck. With 10 values there are 10,000,000,000 draws, and only 92,378 of them differ when the order does not matter. A draw that holds the values `k1`, `k2`, ... times can happen in `n! / (k1! * k2! * ...)` ways, and that is its weight. All weights together are `n^n`.
   - The **low distance:** go from the smallest distance upwards, add up the weights, and stop at the first distance where the sum is more than 1/40 of all.
   - The **high distance** is the same from the largest downwards.
3. **Above 10 values, 10,000 draws** are made with the random numbers of a fixed seed, and their distances are put in order. Counted from 0, the low distance is number 250 and the high distance number 9,749. The random numbers come from the PCG generator of Go with the seed 20261223, and each one picks a place in the list of the values in rising order. Another generator moves the ends a little.
4. **The range** goes from `m - high distance * s` to `m - low distance * s`. Both ends become a percentage in the same way as `m`. In a recording, an end below -1 counts as -1, which is -100%, and one above 0.999 as 0.999. A page writes this upper end as "no upper limit".

**A draw without spread.** With six values, one draw can hold the same value six times. Its own uncertainty is then 0, and nothing can be divided by it. Such a draw is not left out: `s` takes the place of its own uncertainty whenever that is not above one billionth of `s`. When `s` is 0 too, for example with six jobs that all changed by -30%, every distance is 0, and the range is the single point -30% to -30%.

Example: two values are too few for a range, but they show the weights. Of the values 1 and 2, the draws are "1 and 1" with the weight 1, "1 and 2" with the weight 2, and "2 and 2" with the weight 1. Together that is `2^2 = 4`.

[How often this range holds the truth](INTERVALS.md) was counted, also against two other ways to make one.

**Functions** [`bootstrapT`](../internal/stats/significance.go), [`distance`](../internal/stats/significance.go), **tests** [`TestEveryDrawIsCountedAsOftenAsItHappens`](../internal/stats/every_test.go), [`TestDrawsWithoutSpreadKeepTheOriginalSpread`](../internal/stats/limits_test.go), [`TestTooFewValuesGetNoInterval`](../internal/stats/every_test.go), [`TestCompareMatchesThePythonVersion`](../internal/stats/stats_test.go).

## The sign test over the families

`better` counts the families that moved the way that is good for this measure, `worse` those that moved the other way, and `equal` those that did not move. The case says which way is good: `better = "higher"`, or lower when it says nothing.

`equal` takes no part. With `n = better + worse` and `k` the smaller of the two, the probability (`sign_test_p`) is

`2 * (C(n, 0) + C(n, 1) + ... + C(n, k)) / 2^n`, and never more than 1.

`C(n, i)` is the number of ways to choose `i` out of `n`. When no family moved, the probability is 1.

Example: 11 families are better and 2 are worse.

```calc
2 * (1 + 13 + 78) / 2^13 = 0.0225
```

[Why this test decides](STATISTICS.md#the-sign-test-is-the-direction-luck), and what speaks against it, stands with the statistics.

**Function** [`SignTest`](../internal/stats/significance.go), **tests** [`TestStatisticsMatchSciPy`](../internal/stats/stats_test.go), [`TestTheCoinRarelyCallsAnEvenSplitProven`](../internal/stats/settle_test.go).

## Which change is too small to count

In a new case, a family that moves by less than 1% of its value without the tool counts as "did not change", upwards and downwards. A move of exactly 1% counts. Only `better`, `worse`, `equal`, the sign test and the signed ranks read it that way. The typical change, the median, the totals and the interval keep the measured value.

- **The field.** `smallest_change` of a case is that share. It is 0.01 when the case does not name it, and at most 0.05. It is written before the first run, and it is published beside the verdicts. The 15 cases that were published before this rule say `smallest_change = 0`, because we had seen their results: there every change counts, and the results leave the field out.
- **Why.** Without it, the smallest move is worth as much as the largest one in the sign test. In [everyday commands](../results/rtk-commands.md) the tool made one output 3 tokens longer, 6,988 instead of 6,985. In the count, that weighs as much against the tool as an output that doubles.
- **We chose 1%.** No measurement forces this number. It speaks against it that many real savings below 1% add up on a large bill, and that this rule cannot see them. We would change it for new cases if two recordings without any tool differed by more than that in most examples.

Example: with 1%, the changes `-0.5%`, `-1%`, `+0.9%` and `+3%` are one better, one worse and two equal.

In numbers: `s` is the share and `m` [the mean of the family](#the-typical-change). The family did not change when `m` lies between two limits. Item by item these are `ln(1 - s)` and `ln(1 + s)`, and in a recording `-s / (2 - s)` and `s / (2 + s)`. For a share of 1%:

```calc
ln(1 - 0.01) = -0.01005
ln(1 + 0.01) = 0.00995
-0.01 / (2 - 0.01) = -0.005025
0.01 / (2 + 0.01) = 0.004975
```

A family on a limit did change. So that no rounding in a computer can hide it, a family that is less than one billionth inside a limit counts as on it. With a share of 0, only a family with `m = 0` did not change.

## The signed ranks

This test is used in recordings in pairs. It can take a proof away and never give one ([why](STATISTICS.md#signed-ranks-a-second-look-that-can-only-take-away)).

1. A family that did not move [by the smallest change](#which-change-is-too-small-to-count) is left out.
2. The others are put in order by the size of their change, without its sign, and get the ranks 1, 2, 3 and so on. Sizes that are equal share the mean of their ranks. Two sizes are equal when they differ by no more than 0.000000000001 of the larger one.
3. The ranks of all changes above 0 are added up, and those of all changes below 0. `T` is the smaller sum.
4. Every change could have had either sign, which makes `2^n` ways. The probability (`checks.signed_rank_p`) is twice the share of the ways in which the ranks of the changes above 0 add up to `T` or less, and never more than 1.

Example: eight families got cheaper, one more expensive, and its change is the smallest. So `T` is 1. Two of the 512 ways reach at most 1: no rank at all, or only rank 1.

```calc
2 * 2 / 2^9 = 0.0078
```

**Function** [`SignedRank`](../internal/stats/ranks.go), **tests** [`TestTestsOfPairsMatchOtherPrograms`](../internal/stats/pairs_test.go), [`TestTheSignedRanksOnlyTakeAProofAway`](../internal/stats/pairs_test.go).

## When a verdict is "not proven"

One measure of one comparison gets its word in two steps. **First, from its own numbers.** The first line that fits decides:

| When | Verdict |
|---|---|
| No job has a number on both sides | `no data` |
| [Most jobs of a recording have none](#when-most-jobs-have-none) | `no verdict` |
| The case says `question = false` for this measure | `not asked` |
| The case says `asked_late = true` for this yes or no, because it became a question after the recording. It is counted in the correction all the same, so the other questions get no easier | `not asked` |
| There are fewer than 6 families | `too few to tell` |
| No family moved by the smallest change that counts | `no change` |
| The sign test is below 0.05, more families are better than worse, and the whole range lies on the good side of zero | `improves` |
| The sign test is below 0.05, more families are worse than better, and the whole range lies on the bad side of zero | `worsens` |
| Anything else | `not proven` |

**Then a proof can still be lost.** Each of these turns `improves` or `worsens` into `not proven`. When several apply, the first one is named:

| What takes it away | Where | Field |
|---|---|---|
| The signed ranks have a probability of 0.05 or more | Recordings in pairs | `checks.took_away` |
| The second counter of tokens gives another verdict | Item by item | `settled.lost_to` |
| The probability is 0.025 or more, before any correction | The main questions of a recording | `settled.lost_to` |
| [The corrected probability](#which-questions-holm-corrects-together) reaches the limit. It is 0.05, and 0.025 for the main questions of a recording | [The questions of a case](#which-questions-holm-corrects-together) | `settled.lost_to` |
| The recording is a first part, and this is no main question | Recordings in pairs | `settled.lost_to` |

- **Why 0.025.** A recording is looked at twice, after its first part and at its final size. Half of 0.05 for each look keeps both together below 0.05.
- **A first part** has `first_part = true` in its case. When the case names main questions, only these can be proven in it. All others wait for the final size.
- **The final size is fixed in the plan before the first run.** Nothing that a first part shows changes it, or these rules. When we stop a recording early, for its cost or for another reason, it stays a first part. [What stopping does to the numbers](INTERVALS.md#the-first-part-and-stopping-early) was counted.
- **"Not proven" never means that nothing changed.** It means that these data cannot tell.
- **`most_only`** is true when the sign test alone is below 0.05 and the range touches zero. Then most of the families that moved went one way, and the average may still not have moved. The verdict is "not proven", and the page says both.

**Functions** [`decide`](../internal/stats/stats.go), [`CompareRuns`](../internal/stats/amounts.go), [`settleRuns`](../internal/stats/settle_runs.go), **tests** [`TestAnIntervalThatReachesZeroOnlyTakesAProofAway`](../internal/stats/limits_test.go), [`TestMostExamplesMayImproveWhileTheAverageDoesNot`](../internal/stats/pairs_test.go), [`TestAMainSavingOfARecordingUsesHalfTheLimit`](../internal/stats/pairs_test.go), [`TestFiveItemsProveNothing`](../internal/stats/stats_test.go).

## When the two looks disagree

A recording is looked at after its first part and once more when it is complete. **The complete recording decides alone.** Its page takes the place of the first one. It is computed from all pairs, those of the first part included, and its limit is 0.025 again. So a change that the first part had proven can be unproven at the end, and the other way round. This holds for every recording, whichever side it helps.

- **When we wrote this down.** On 24 December 2026, after it had happened: the first part of `comby` had proven a higher price, and [the complete recording does not](LIMITS.md#a-first-part-can-prove-something-that-does-not-last). The program had worked like this for every recording before. And the plan had said before the first session that a first part is [never a result of its own](../sessions/rewrite/README.md "The first part is never a result of its own"). But nobody had written what counts when the two looks disagree.
- **What it does to false proofs.** Each look proves a change that is not there in at most 2.5 of 100 recordings. So the page that stays is wrong in at most 2.5, and somebody who reads both pages meets a false proof in at most 5.
- **What it costs.** A real change that only the first part had proven is lost. [Invented recordings](INTERVALS.md#when-the-first-part-and-the-end-disagree) show how often.
- **Why we chose it.** The complete recording holds the first part, so the first part knows nothing more. And a verdict has to be true for the numbers beside it: a page that says "proven" next to a probability of 0.0386 would break its own limit of 0.025.
- **What speaks against it.** With 2.5 of 100 for each look, a proof of either look could stand as well, and both together would stay below 5. Then the page would say that `comby` makes a job dearer. We decided after we had seen this case, so nobody has to take our word for the choice: the numbers of both looks are published.
- **What would change it.** A plan that names another rule before its first session, for example a very small limit for the first look and almost the whole 5 of 100 for the last.

**Functions** [`lookLimit`](../internal/stats/settle_runs.go), [`Settle`](../internal/stats/settle.go), **tests** [`TestAMainSavingOfARecordingUsesHalfTheLimit`](../internal/stats/pairs_test.go), [`TestTheRulesForPairsAreUpToDate`](../internal/stats/pairs_simulation_test.go).

## A number is rounded first and then compared

Every limit meets the rounded number that stands on the page: percentages and points with one decimal, probabilities with four. So a range that is shown to end at `0.0%` touches zero and proves nothing, and a loss that can reach `-10.0` points is not "held" ([`decide`](../internal/stats/stats.go), [`TestARangeThatIsShownToEndAtZeroProvesNothing`](../internal/stats/stats_test.go), [`TestEveryWordAboutQualityFollowsFromTheNumbersShown`](../internal/stats/pairs_test.go)).

We chose this because a verdict has to be true for the numbers that a reader sees. It speaks against it that a hair can decide: an end of `-0.04%` proves nothing, and one of `-0.06%` does. The [smallest change that a test could have seen](#the-smallest-change-that-a-test-could-have-seen) is an estimate and uses the exact ends.

## Main questions and second questions

A case with many comparisons corrects for all of them, and then hardly anything can be proven. So a case may mark some comparisons with `main = true`:

- The mark is written before the first recording. The case file is in the history of this repository, so anybody can check the dates from the day on which it is public. For older tests [you have our word](CHANGES.md#what-you-cannot-check-here). When a mark changes after the recording, the old correction over all questions counts, so the marks have to leave the case file again. The program cannot see such a change, and the results do not show it: only the history does.
- All main questions are asked against the same side. Otherwise somebody could mark every pair.
- The main questions are corrected among themselves. All others are the second family, with a correction of its own, and the page calls them "second question".

**What it costs.** A false find among the main questions comes in at most 5 of 100 cases, and the same again among the second ones. Together it can come near 10 of 100. That is weaker than one correction for all. In return, the page says which answer the test was made for, and a second question never proves that one.

**What it brings is small.** With 9 independent examples that all agree, the sign test is strong enough for three questions and also for nine. With one exception among the 9, it is too weak for both. The mark first helps with 12 examples and one exception.

**Why the correction stops at the case.** With 12 items the smallest possible sign test is about 0.0005. Corrected over every case, nothing could be proven after about 100 comparisons, one tool would lose its proof because somebody added another tool, and nobody could repeat one case alone.

**Functions** [`Settle`](../internal/stats/settle.go), **tests** [`TestMainQuestionsAreCorrectedApart`](../internal/stats/settle_test.go), [`TestMainQuestionsShareOneSideAndLeaveOthers`](../internal/manifest/manifest_test.go).

## Which questions Holm corrects together

- Each comparison of the case asks one question with its deciding metric, the first one. When some of its items have a quality check and others have none, it asks two more: the same metric on the group `with ...` and on the group `without ...`. Other groups, such as "small" and "large", are tables only and ask nothing. Example: three comparisons, one of them split, are five questions.
- **A question with fewer than 6 independent values does not take part.** It has no verdict to correct, and it does not make the others harder. A question with enough values takes part even when its answer is "no change" or "not proven".
- **With two token counters, the larger probability is used.** This holds when the deciding metric is `tokens` and the case also has `tokens_cl100k`. Example: ten of ten items are better with the first counter (`0.0020`) and nine of ten with the second (`0.0215`). Holm gets `0.0215`. Both counters must also give the same verdict alone.
- When a case names main questions, all of this is done twice: once for the main ones and once for all others.
- **In a recording with `run_field`, each comparison has one more set of questions.** It holds every amount behind the deciding one that has a change and at least 6 independent values, and every yes or no. A metric with `question = false` is shown without a verdict and is in no set. A case may ask ten questions at most, the deciding one included ([`checkQuestions`](../internal/manifest/check.go), [`TestARecordingAsksTenQuestionsAtMost`](../internal/manifest/manifest_test.go)). Three recordings keep more, because their results were known before this limit: `graphify-sessions`, `work-esbuild-paste` and `work-esbuild-repo`.
- Holm multiplies the smallest probability by the number of questions, the next one by one less, and so on, and never lets a later result be smaller than an earlier one. Example: `0.01`, `0.02` and `0.04` become `0.03`, `0.04` and `0.04`.

The published fields are in `settled`: `alone` is the verdict before this step, `other_counter` the verdict with the second counter, `questions` how many were corrected together, `second` whether this is a second question of a case that names main ones, `corrected_p` the result, and `lost_to` what took the proof away. It is there only when `alone` is `improves` or `worsens` and the final word is `not proven`, and it has four forms: `the other token counter`, `the limit for each look`, `the number of questions` and `the first part of a recording`. The second and the last occur only in recordings. When several apply, the first of them is named. So a recording with one main question never blames the number of questions ([`TestALossNamesTheLimitThatItMissed`](../internal/stats/pairs_test.go)).

## What a round without times does

A round is one run of one job, started on all sides at the same moment. A busy computer makes the sessions slower, and then a time says more about the computer than about the tool. So some times are left out. The rule looks only at the load and never at a result:

| What the recorder saw in the round | What is left out, on all sides |
|---|---|
| One session waited for a processor during more than 2% of its length, or nobody measured its wait | Every time |
| The busiest processor of one session had worked for 25% or more of the two seconds before it, or nobody looked | Only the times of local programs: `tool_ms`, `phase_tool_ms` and `phase_rest_ms` |

- **Left out** means that the value is `null` in the published rows. Then this run does not count for this time, on any side, [as for every missing value](#the-number-of-a-job). `model_times_left_out` and `tool_times_left_out` of a row say why.
- **Everything else stays.** Price, tokens, calls and answers of the same round count as before. So a time can come from fewer runs than the price beside it.
- **A job that lost all its rounds** has no number for this time and is counted in `dropped`. The typical change then speaks about the other jobs, and below 6 families there is no verdict.
- **When no job has the time left,** it has "no data". It stops nothing else.

[How the load is measured](../sessions/README.md#from-a-recording-to-a-published-case), and why these limits are only our choice, stands with the recorder.

**Functions** [`untimed`](../internal/session/busy.go), [`leaveOut`](../internal/session/measures.go), **tests** [`TestEachKindOfTimeHasItsOwnLimit`](../internal/session/busy_test.go), [`TestOneBadSessionTakesTheTimesOfItsWholeRound`](../internal/session/busy_test.go), [`TestATimeThatWasLeftOutStopsNothing`](../internal/engine/runs_test.go).

## How right answers are counted

**When is a session right?**

- **A program judges.** `passed` is true when the agent ended by itself and every hidden check says yes. It is false when a check says no, and also when the session did not finish. It is `null`, a missing value, when a check itself broke or has not run.
- **People ask for some answers in words.** Two AI models read each of these answers and are not told which side wrote it. When the two differ, a third one decides. The answer is right when the readers say so and the files of the project were left alone. Without their verdict, a recording with such jobs cannot be published. [More about the readers](RIGHT-ANSWERS.md#two-ai-models-read-every-answer).
- **Seven jobs need both.** They are the jobs of [esbuild in a repository](../results/work-esbuild-repo.md) that change code. The program judges first. Then two AI models read every change that it let pass, and a third one decides where they differ. `passed` is true when the program and the readers say yes. A change that the program refused stays wrong, whatever a reader says. `passes_check` is what the program alone said. When nobody has read a change that passed, the recording cannot be published.

**How are two sides compared?** In a recording in pairs, one pair is one run of a job on both sides.

1. A pair counts when both sessions were judged. Otherwise it is left out on both sides and counted in `pairs.dropped`.
2. The change of a pair is 1 when only `arm` was right (`only_candidate_right`), -1 when only the reference was right (`only_reference_right`), and 0 otherwise.
3. `difference_points` is 100 times the mean of all pairs: the right answers of `arm` minus those of the reference, divided by the number of pairs.
4. **McNemar** (`mcnemar_p`) is [the sign test](#the-sign-test-over-the-families) with the two counts of rule 2. A page shows it as the coin test of the right answers.
5. **The range** (`ci95_points`) reaches from the lowest to the highest end of three ranges. The first one alone would be too narrow, because sessions of one job and jobs of one project resemble each other.
   - **Over the pairs** (`ci95_over_pairs`): the score interval of Tango. [Its formula](STATISTICS.md#right-or-wrong-in-pairs) stands with the statistics. The factor is 1.959963984540054, and each end is found by halving 60 times.
   - **Over the jobs** (`ci95_over_jobs`): the mean of the jobs, plus and minus `t * s`. The value of a job is the mean of its pairs, `s` is the uncertainty [from the range above](#the-range), and `t` is the 97.5% point of the Student distribution with one degree of freedom less than there are jobs.
   - **Over the families** (`ci95_over_families`): the same with one value for each family, the mean of its jobs. In both, an end never passes -100 or 100 points, and with fewer than 2 values the range is -100 to 100.
6. **The word.** The first line that fits decides:

   | When | Verdict |
   |---|---|
   | The whole range is above 0, and McNemar is below 0.05 | `better` |
   | The whole range is below 0, and McNemar is below 0.05 | `worse` |
   | The low end is above -10 points, and the high end is 0 or more | `held` |
   | Anything else | `not proven` |

7. **McNemar is corrected, too,** [together with the other measures](#which-questions-holm-corrects-together) of the comparison. "Worse" needs a corrected probability below 0.025, in the first part and at the end. "Better" needs one below 0.05, otherwise it becomes "held".
8. **A first part never says "held" or "better".** Both become `not proven`, with the reason in `pairs.lost_to`. "Worse" may stand there.
9. `general` is true from 35 families on. Below that, the page says "held on these jobs".
10. **The largest loss.** For each family, take the right answers of the reference minus those of `arm`, divided by the pairs of the family. `largest_loss` names the family with the largest share and both counts. When two shares are equal, the family with more pairs comes first, and then the name that comes first in the alphabet. The field is absent when no family has fewer right answers than before. It decides nothing, and the page names it beside the verdict.
11. **One side alone**, such as "57 of 60" on the scoreboard, counts every session of the side that was judged, also one whose partner was not. So a side can hold more sessions there than in a comparison.

Example: 65 pairs in 13 projects. The tool lost two pairs in one project and won one in another.

```calc
100 * (1 - 2) / 65 = -1.5
2 * (1 + 3) / 2^3 = 1
```

- **We chose 10 points as the limit for "held",** because one more failed job in ten is a loss that a user would notice. It speaks against it that a real loss of 5 points is often called "held". The range stands beside the word for that reason.

**Functions** [`OutcomeOfPairs`](../internal/stats/judged.go), [`tango`](../internal/stats/tango.go), [`aroundMean`](../internal/stats/judged.go), [`settleQuality`](../internal/stats/settle_runs.go), [`Read`](../internal/session/readings.go), [`decide`](../internal/blind/readings.go), **tests** [`TestQualityOfPairs`](../internal/stats/pairs_test.go), [`TestJobsOfOneLibraryDoNotCountAsSeparateProof`](../internal/stats/pairs_test.go), [`TestQualityHasToSurviveTheOtherQuestions`](../internal/stats/pairs_test.go), [`TestTheGroupWithTheLargestLossIsNamedBesideHeld`](../internal/stats/pairs_test.go), [`TestTestsOfPairsMatchOtherPrograms`](../internal/stats/pairs_test.go), [`TestAThirdReaderOnlyDecidesWhatDiffers`](../internal/blind/readings_test.go), [`TestReadersDecideAboutTheWordsAndTheCheckAboutTheFiles`](../internal/session/readings_test.go), [`TestAChangeIsRightWhenTheCheckAndTheReadersSaySo`](../internal/session/passed_test.go), [`TestAChangeThatPassedWaitsForItsReaders`](../internal/session/passed_test.go).

## When a score by runs is better, worse or held

The interval of the difference decides. "Better" means that it lies above zero, "worse" that it lies below zero, "held" that it lies above -10 points, and everything else is "not proven". They are tried in this order. So a loss that is certain is "worse" even when it is surely smaller than 10 points.

**Function** [`Outcome`](../internal/stats/quality.go), **tests** [`TestOutcomeVerdicts`](../internal/stats/quality_test.go), [`TestProportionsMatchStatsmodels`](../internal/stats/quality_test.go).

## Which facts count

- **Lines and repeats.** The pattern runs on each line alone, and a repeated fact counts once.
- **Whole words.** `app.py` is not visible in `wsgi_app.py`. A word is made of letters, digits and `_`. A side of the fact that touches a word in the original itself (seven characters of a longer commit id) may touch one in the shorter text too.
- **Which appearance frees a side.** The two ends of a fact are judged one by one, and only by the places where the pattern of the case matched in the original. An end is free as soon as one of these matches touches a letter, a digit or `_` there. If no match does, that end must also stand alone in the shorter text. Example: the pattern finds `1a2b3c4` at the start of the commit id `1a2b3c4d5e`. The right end touched a `d`, so it is free, and the left end is not. The fact is visible in `1a2b3c4 fix` and in `1a2b3c4d fix`, but not in `x1a2b3c4 fix`. If the same characters stand somewhere the pattern does not match, that place frees nothing.
- **Two kinds of fact with the same value.** Repeats are removed inside one kind, not between kinds. If the kind "line numbers" and the kind "error codes" both find `404`, it counts twice in `facts`: `2` wanted, and `2` or `0` visible. `facts_by_kind` holds the count of each named kind.
- **A match of one kind frees nothing in another.** Each kind looks at its own matches only. Example: one kind finds `app` inside `app_id`, and another finds `app` alone. The first one may touch a word in the shorter text, the second may not.
- **An end that is no letter, digit or `_` cannot be glued to a word.** Such an end always counts as standing alone. Example: the fact `run()` is visible in `run()x`, because `)` and `x` do not make one word.
- **Facts after a cut.** `facts_after_cut` has one entry per model of a host, named like the metric that uses the same model. `tokens_after_host_cut` keeps the first 30,000 characters. `tokens_after_preview` is the preview below. The facts are always those of the full original, and the original side is cut too. Example: `"tokens_after_host_cut": {"wanted": 10, "raw": 6, "rtk": 10}` means that the host itself hides four of ten facts of the original, and that all ten are visible in what the host shows of the shorter text.
- **The preview.** A text of up to 30,000 characters stays as it is. A longer one is replaced by this notice, with its size in units of 1,024 bytes and its first 2,000 characters:

  ```text
  Output too large (39.1KB). Full output saved to: /home/user/.claude/projects/-home-user-project/0123456789abcdef/tool-results/output.txt

  Preview (first 2KB):
  <the first 2,000 characters>
  ...
  ```

  The path is invented and always the same, because its length also costs tokens. The size is that of the full text in bytes, with one decimal. A line break stands between the 2,000 characters and the three dots, and the notice ends with a line break. The size counts the whole notice, and the facts are looked for only in the 2,000 characters: a word of the notice is no information of the original.

- **Several replies to one item.** Facts are counted only where a command ran, so there is one text per side.
- **Large originals.** A case stops when an original has more than 30,000 characters. `allow_oversize = true` lifts only this limit, for a case that measures what a host does with long outputs.

**Functions** [`extract`](../internal/engine/facts.go), [`visible`](../internal/engine/facts.go), **tests** [`TestAFactIsVisibleOnlyAsAWholeWord`](../internal/engine/facts_test.go), [`TestFactsAreReadLineByLineAndCountOnce`](../internal/engine/facts_test.go), [`TestAFactSeenOnceInsideAWordIsNotStrictThere`](../internal/engine/facts_test.go), [`TestEachKindOfFactIsCountedApart`](../internal/engine/engine_test.go), [`TestFactsAreCountedOnWhatTheHostLetsThrough`](../internal/engine/engine_test.go).

## Which side is compared with which

- The two sides of a comparison are compared fact by fact, and the reference is not always the original. A control can lose facts too. `better` counts the facts that only the first side shows, `worse` those that only the reference shows, and `equal` all others: the facts that both show and the facts that both lost.
- One `worse` fact makes the verdict "worse", even when `better` is larger, because something that the reference shows is missing. Without a `worse` fact the verdict is "better" when `better` is above zero, and otherwise "held". Example: of 279 links, the tool shows 270 and the control 247. The tool shows 31 that the control lost and loses 8 that the control shows. The result is +8.2 points, `31 / 8 / 240`, and "worse". The page then says that information is missing.
- `facts_shared` of an item holds how many facts both sides of a comparison show, under `all` and under each model of a host. Then `better` is the count of the first side minus the shared ones, and `worse` the count of the reference minus the shared ones.
- The difference in points comes from the counts and not from the rounded percentages. A difference that is not zero is never printed as less than 0.1.

**Function** [`Shown`](../internal/stats/quality.go), **test** [`TestInformationIsComparedPieceByPiece`](../internal/stats/quality_test.go).

## Which right answers count

Facts come from the original. For a tool that searches, the original is no measure, because it can miss the answer too. So an item can hold `answers`, which were known before any side ran.

- An answer has named parts, such as a file and a line. A part can have several right values, and one of them is enough.
- A check in `answer_checks` has patterns with marks such as `{file}`. A mark becomes the value of that part, character by character, so a dot is only a dot. Several values become alternatives. `^` and `$` match at the ends of every line. A mark is a small letter, then letters, digits or `_`, so `\d{2}` stays a count.
- A side shows an answer when one pattern of the check matches its text. Each side has one text for an item, and it is searched and published in full. How often and where the pattern matches does not matter.
- A pattern says nothing about an answer that lacks one of its parts. A check skips an answer when this is so for all of its patterns. Example: `{file = "a.go", line = "3"}` has no name, so a check whose only pattern has the mark `{name}` does not count this answer.
- `answers_shown` of an item holds one entry per check: `wanted`, which counts the answers of the item that the check does not skip, also those that no side shows, and the count of each side. When a check skips every answer of an item, the item has no entry for this check. `answers_shared` holds how many answers both sides of a comparison show, under the check and then the comparison, such as `"tool vs plain"`.
- `better`, `worse`, `equal` and the verdict follow from these counts [as for facts](#which-side-is-compared-with-which). One answer that only the reference shows makes the verdict "worse", and the page says both numbers: "it misses 3 right places that the other side shows and shows 40 others".
- The first check decides together with the first metric. An item without an entry for this check is an unchecked item.
- In `groups`, each group has the same counts of its own items under `answers`.

Example: the right answers are `{file = "a.go", line = ["2", "3"]}`, `{file = "b.go", line = "7"}` and `{file = "c.go", line = "1"}`, and the pattern is `{file}:{line}\b`. The reference prints `a.go:3: call()`, `b.go:7: call()` and `c.go:12: call()`. It shows 2 of 3, because line 12 is not line 1. The tool prints `c.go:1` and shows 1 of 3. The result is `1 / 2 / 0` and "worse".

**Function** [`countAnswers`](../internal/engine/answers.go), **tests** [`TestARightAnswerIsKnownBeforehandAndEverySideCanMissIt`](../internal/engine/answers_test.go), [`TestTheDotOfAnAnswerIsOnlyADot`](../internal/engine/answers_test.go).

## How many wrong places a text names

A text that names every line of a project shows every right answer and helps nobody. So a check can also count what is wrong.

- `named` of a check is a list of patterns that find everything of that kind in a text, with one named group for each part, such as `^(?P<file>[^:\s]+):(?P<line>\d+)`. `wrong` is the word for what is not right, such as "wrong places".
- A thing that is named several times in one text counts once. It is right when one answer of the item has all of its parts, and wrong otherwise. The file of one answer with the line of another is wrong.
- `neutral` of an item lists what is neither right nor wrong, with the same parts, such as the definition of the function that the question is about. It is left out of both counts, unless it is also a right answer.
- `answers_named` of an item holds how many different things the text of each side names, and `answers_wrong` how many of them are wrong. None is a number like any other here.
- `named` of a standing adds up both numbers over the items and gives the wrong ones of the middle item. `wrong` of an outcome compares two sides: the totals, in how many families the side named first has `fewer`, `more` or `equal` wrong things, and the coin test of these. The items of a family are added up first.
- This count changes no verdict. A side that names no place at all, such as a whole file, has none wrong either, so read it together with the right places and the tokens.

**Functions** [`countNamed`](../internal/engine/answers.go), [`Wrong`](../internal/stats/quality.go), **tests** [`TestEveryPlaceThatATextNamesIsRightOrWrong`](../internal/engine/answers_test.go), [`TestWrongThingsAreCountedPerFamilyAndNoneIsANumber`](../internal/stats/quality_test.go).

## When a promise of the project is kept

A case can hold sentences in which the project of a tool promises something about every command. Each sentence becomes a check that a program can make, and every command is asked.

- **Which commands are asked.** Only those that the tool changed: `hook_answers` of the item has a text for this side. When the hook left a command as it was, the tool had no part in the output. A side without a hook is asked about every command. A promise with `groups` asks only the items of these groups. `except` leaves out single items, each with a reason that the page shows: for example, the lines that another program of the same command prints before the tool starts are not the tool's to keep.
- **The checks.** "Missing" always means a fact of the original that is not visible in the output, by the rules above.

  | `check` | Asked when | Kept when |
  |---|---|---|
  | `exit-code` | always | The exit code is that of the original |
  | `not-longer` | always | The output has at most as many bytes as the original |
  | `announced` | something is missing | The `pattern` of the note matches in the output |
  | `brought-back` | something is missing, and the `pattern` finds a command in the output | This command alone shows everything that is missing |
  | `identical` | the `pattern` finds a command in the output | This command, with the `suffix` behind it, prints the original, byte for byte |
  | `in-full` | the item has a fact of one of the `kinds` | No fact of these kinds is missing |

- **The command in a note** is the whole match of the `pattern`, in which `^` and `$` match at every line. It runs in a new container with the same limits, right after the command that printed the note, because the first one fills the store that the second one reads. When an output has several notes, each different command runs once, in the order of the notes, and the outputs are joined. With `sort_lines` the joined text is sorted, as the original is. It is published as `<item>.returned-<n>.txt`, where `n` counts the promises of this item for which a command ran, and `returned` of the item names it.
- **The count.** `promises` of a result has, for each promise, `passed` of `total` commands and the items under `broken`. Nothing was sampled, so one command is enough to break a promise: its verdict among the outcomes is then "worse", and otherwise "held". It appears only in the comparison of its side with the original. A promise that was asked about no command has no verdict, and it is not among the 7 in "2 of 7 promises were broken". The tables show all promises of a side together behind the other checks, as `promises kept: 5 of 7`, where one is kept when every command kept it.
- **A failure is a finding here.** Elsewhere a case stops when a tool fails where the original works, or when an output is empty. With a promise about the exit code the first is allowed, and with any promise the second. Where the original ends with 0 and the tool with another code, the tool has no number (`null`), whatever it printed. An empty output has the number 0. Both are `dropped` from every saving, and the page lists them with the reason. When the original itself fails, the item counts like any other.

Example: `find a b` prints two names and ends with 1. The tool prints the first name and `[+1 hidden: tool recall 1f2e3d]`, and ends with 0. The promise about the exit code is broken. The cut is announced. `tool recall 1f2e3d` prints the second name, so what is missing comes back. It does not print the original, so a promise with the check `identical` is broken.

**Functions** [`judgePromises`](../internal/engine/promises.go), [`keeps`](../internal/engine/promises.go), **test** [`TestEveryCheckOfAPromise`](../internal/engine/promises_test.go).

## How one right result is counted

This rule was written on 2026-12-23, before anybody computed one of its values.

1. "Whole job" means that the board of the case is "Whole jobs". "Right" is the first yes-or-no check that the case names, so its total is the number of checked runs. A check that is known only as a total per side gives no number. Only items count that have the measure and this check on both sides. The others are left out on both sides, and the page says how many. A run that was stopped before its cost was known is such a gap, and it makes a side that fails like this look better than it is.
2. An item used the mean of its runs times its number of checked runs. When a source publishes its runs one by one, `means` of the item holds this mean, and `metrics` its median. A recording in pairs has one number for both, [the average of the runs that every side has](#the-number-of-a-job). A run whose value is missing is left out of the mean and still counts as a run. When a source publishes only one value per item, that value takes the place of the mean. This is exact if it is a mean and an estimate if it is a median; the "Runs" line of the page says which.
3. Tokens are all tokens of a run: fresh input, stored for later, read again and written, each counted once. The first of these that a case has is used: `all tokens`; `input tokens` plus `output tokens`; or the sum of `fresh input tokens`, `tokens stored in the cache`, `tokens read from the cache` and `output tokens`. `input tokens` already holds the first three of the four: this was checked in every session that names both. Thinking tokens are part of the output and are not added. Cost is `cost` or `cost in dollars`, and time is `latency in ms` or `total time in ms`. The cost weighs them by their price, so the two can point in different directions. A source that publishes only a part of the tokens gives no number for tokens.
4. The difference is the ratio of the two sides, tool / reference, as a percentage. Below zero is good for the tool.
5. The range of the difference leaves out one family of items at a time. With `L` the logarithm of the ratio, `L(i)` the same without family `i`, `m` the mean of all `L(i)`, and `n` families, the uncertainty is `s = sqrt((n - 1) / n * sum((L(i) - m)^2))`. The range is `L - q * s` to `L + q * s`, with `q` the 97.5% point of the Student t distribution with `n - 1` degrees of freedom.
6. The words are "less per right result" when the whole range is below zero, "more per right result" when it is above, and "not proven" otherwise. Below 6 families there is no range, and the words are "too few to tell". The families are counted after the items of rule 1 were left out, and a measure of 0 counts as missing.
7. **A side without any right result has no number,** because no amount of money bought one. The page says "no right result", and the difference is empty. When one family holds all right results of a side, there is a number and no range, and the words are "not proven". The words are tried in this order: "no data", "no right result", "too few to tell", "not proven".

The published fields are in `per_right_result` of a comparison, under `tokens`, `cost` and `time`: `n` and `dropped` count items, `independent` counts families, `reference` and `candidate` are the numbers of the two sides (4 decimals, `null` without a right result), `change_pct` and `ci95_pct` the difference and its range (1 decimal, absent when there is none), and `verdict` the words.

`means` is not rounded, and the number is computed from the unrounded value. A measure that the case does not name has no entry. A measure that it names, but that no item has on both sides, has the entry "no data". For tokens only a sum of 0 counts as missing: one kind may be 0.

**Function** [`PerRight`](../internal/stats/perright.go), **tests** [`TestAFailedRunCostsAndGivesNothing`](../internal/stats/perright_test.go), [`TestTheRangePerRightResultKeepsItsPromise`](../internal/stats/perright_test.go).

## The smallest change that a test could have seen

This is `visible_pct`. It is published for the deciding metric of a comparison, over all items, and it changes no verdict.

1. Find the level of the coin test. It is the limit divided by the number of questions that are corrected together (`questions` in `settled`). The limit is 0.05. For the main questions of a recording it is 0.025, because its data are looked at twice.
2. Let `w` be the smallest number of better items out of `n` with a sign test below that level. Example: 12 items and three questions make a level of 0.0167. Ten better of 12 give 0.0386, and eleven give 0.0063, so `w` is 11. When even `n` of `n` is not enough, a test of this size cannot prove anything. Then the field is left out, and the page says how many items are needed.
3. Take one logarithm per family. Subtract their mean and multiply by `sqrt(n / (n - 1))`, so that nothing changed on average and the spread is that of the measured items. When a higher number is better, turn the signs around.
4. Draw `n` of these values at random, with repetition. For this draw, find how far all values must move down until the rule says "improves". That is the larger of two numbers. The first is the high end of its interval, as a logarithm, from 1,000 random draws at every `n`. The second is the `w`-th smallest value, plus the smallest change that counts in this case.
5. Repeat this 500 times and take the 80% percentile of the distances.
6. Do steps 4 and 5 again with values from a bell curve with mean 0 and the standard deviation of the measured values. Few measured values never show a rare large one, and the bell curve does. The larger of the two percentiles is `d`, and never below 0. The field is `100 * (e^-d - 1)`, or `100 * (e^d - 1)` when a higher number is better, with one decimal.

A recording in pairs uses its own scale from -1 to 1 in place of the logarithm. A second question of a recording has no number in its first part, because it is answered only at the final size.

A test of the code draws new experiments with a real change of this size, for one question and for three. The rule finds it in about four of five with 12 items or more, and only in about two of three with 6 to 8 items, because so few items also say little about their own spread. The random numbers move the field a little, so somebody who counts again gets a value close to it and not the same one.

Holm asks less of a question when others with a smaller probability are already proven. The field always uses the hardest step, so it holds even when no other question is proven.

**Functions** [`Visible`](../internal/stats/visible.go), [`visible`](../internal/stats/visible.go), **tests** [`TestTheSmallestVisibleSavingFollowsTheDirectionAndTheNoise`](../internal/stats/visible_test.go), [`TestTheLevelCountsEveryQuestionAndEveryLook`](../internal/stats/visible_test.go).

## When an answer is solid

An answer is solid when all of this is true for the deciding metric:

- the verdict stays the same when any single family is left out (the limit of 6 families does not count for the 5 that are left of 6),
- it stays the same with each of five other seeds of the random draws (always true up to 10 values, where every draw is counted),
- the test with random signs is on the same side of 0.05: below it when the verdict is `improves` or `worsens`, not below it for every other verdict,
- `lost_to` is empty,
- the items with and without a quality check have the same verdict, when there are both.

`stress.robust` in the results holds only the first three; the word on the page needs all five. Otherwise it is fragile. With fewer than 6 values, or without a usable pair, it is "not tested". Solid speaks about the saving only and never about quality.

**Functions** [`overturn`](../internal/stats/stats.go), [`strength`](../internal/report/words.go), **tests** [`TestAVerdictThatHangsOnOneItemIsNotRobust`](../internal/stats/stats_test.go), [`TestADisagreeingSecondTestIsNotRobust`](../internal/stats/stats_test.go), [`TestAnUnprovenAnswerIsNeverSolid`](../internal/report/report_test.go).

## How the random signs are counted

If a tool had no effect, each change could just as well have gone the other way. This test turns the signs of the logarithms around and asks how often their sum, in either direction, is at least as far from zero as the real one.

- **Up to 20 values**, every combination is tried, so the answer is exact and `flip_test_exact` is true. Example: six values, all better. Only two of the 64 combinations are as extreme, so the probability is `0.0312`.
- **Above 20 values**, 10,000 combinations are drawn with a fixed seed. One is added to the hits and to the draws, so the answer is never zero. Example: no hit gives `1 / 10,001`.

This test never changes a verdict. It helps to decide between solid and fragile.

**Function** [`flipTest`](../internal/stats/significance.go), **test** [`TestTheRandomSignTestIsExactUpToTwentyItems`](../internal/stats/stats_test.go).

## How a percentile is computed

Put the *n* values in order and number their places from 0 to *n* - 1. The percentile *p* is at the place *p* × (*n* - 1). Between two places, take the point on the straight line between their values. Example: for 10, 20, 30 and 40 the 90% value is at place 0.9 × 3 = 2.7. That is 30 + 0.7 × (40 - 30) = 37. The 25% value is 17.5, and the middle (50%) is 25. Every result is rounded to four decimals. When an item was measured several times, its value is the median of those runs, and in a recording in pairs [their average](#the-number-of-a-job). So the spread is the spread between items and not between runs.

**Function** [`Percentile`](../internal/stats/stats.go), **test** [`TestAPercentileLiesOnTheLineBetweenItsNeighbours`](../internal/stats/stats_test.go).

## The check over the whole benchmark

`results/index.json` holds every comparison under `cases`, and these fields. The probability of a comparison is the one that Holm gets above, before the correction inside its case. When there are two groups, it is read from the items with a quality check. A case with `no_saving` is listed too, but nothing of it is tested or counted here. The last column of the README table then always says "no saving is claimed", whether its change was proven or not.

| Field | Meaning |
|---|---|
| `verdicts` at the top | How many comparisons have enough values to be tested |
| `luck.improves` | How many of them claim a saving, whatever happened to quality |
| `luck.survive` | How many of these stay below 0.05 when all tested comparisons are corrected together with Holm |
| `luck.expected_false` | At most about how many of these savings are expected to be false: the number of tested comparisons times the largest probability among the savings, but never more than `luck.improves`, rounded to two decimals. The pages round it up to one decimal |
| `corrected_p` and `holds_after_correction` of a comparison | The same correction for one verdict, with four decimals. A verdict that claims nothing has nothing to lose, so it "holds". "Costs more" is a claim too: it holds only below 0.05, but it is not one of the savings in `luck`. A comparison with fewer than 6 values is not tested: its `corrected_p` is 1, it "holds", and it is not in `verdicts` |
| `checked` and `unchecked` of a comparison | Its two groups, when it is split |

A comparison also repeats the numbers of its deciding metric. `state`, `label` (the sentence of the page) and `strength` (solid, fragile or not tested) come from the rules above, and `quality` is its first quality check, absent when there is none. The harness and the standings of the case are copied, and the items, the other metrics and the texts stay in the file of the case. A case with `no_saving` is not tested here: its `corrected_p` is 1 and it "holds".

Example: 40 comparisons were tested and 10 claim a saving. The largest probability among the 10 is `0.01`. Then at most about `40 x 0.01 = 0.4` of them are expected to be false.

**Functions** [`Index`](../internal/report/index.go), [`correct`](../internal/report/index.go), **test** [`TestTheIndexChecksTheWholeBenchmarkAndChangesNoVerdict`](../internal/report/report_test.go).

## When a tool should be called

`results/best.json` answers one question for each tool in each test: should an agent call this tool for this job? The rule is in `internal/choice` and nowhere else. The site and the program that calls the tools only read the answer. The file holds names and states and never a command.

The rule asks these questions in this order. The first "no" gives the `reason`, and the tool is `off`. One "no" has [a way around it](#won-with-a-named-loss), and only a user can take it.

| Question | Reason when the answer is no |
|---|---|
| Is the test about one function, such as "search in files"? The case says so with `function`. A sentence and an add-on with `asks` need none | `mixed` |
| Are there enough independent examples for a verdict? | `too-few` |
| Is the recording complete? A first part switches nothing on, whatever it shows. Only a proven loss counts at once | `first-part`: a tool to watch |
| Is a saving proven against the side without a tool? | `no-saving` |
| Is quality held or better in every check? "Not proven" counts as no | `no-quality` |
| Does the answer stay the same without any single example, with other seeds and with random signs? | `fragile` |
| Is it also proven better than each control that saves and loses nothing? A side called `does-nothing` always has to be beaten | `simpler-way`, and `behind` names the control |
| Is the coin test still below 0.05 when all functions are corrected together (Holm)? | `luck` |
| Is every test with whole jobs free of a proven loss in quality, cost or time? | `loses-in-whole-jobs`, and `check` names the loss |
| Did Claude do whole jobs with this version of the tool? | `candidate` |
| Is the work of all these jobs proven to stay as good? Only "held" and "better" count as yes | `not-held-in-whole-jobs`, and `check` names what is open |
| Does no other side of the same test save more? | `better-side`, and `behind` names it |

After twelve times "yes" the reason is `proven` and the tool is `on`.

### Our own ways have to do more

Some ways are ours: we wrote them, and we gain when somebody uses them. The case marks such a side with `ours`. The owner of this benchmark decided on 24 December 2026 that they get two more questions, after the ones above:

| Question for a way of our own | Reason when the answer is no |
|---|---|
| Were at least as many whole jobs right with it as without it? One job less is a "no". So is a recording in which the two sides have not the same number of checked jobs | `ours-fewer-right` |
| When a tool or a plain way of somebody else is `on` for the same function: does ours save at least as much in every test that has both? A test of another function does not count | `better-side`, and `behind` names the other one |
| Is there such a test at all? | `ours-not-beside` |
| Has everything happened that its plan wants first? The case names it with `waits`: a `second recording`, or a `person` who decides | `ours-waits` |

- **Why stricter.** For a tool of somebody else, "held" is enough: a loss of ten points is excluded, and a smaller one is possible. The same words about our own work would sound like an excuse.
- **Why a way can wait.** Added on 26 December 2026, when a recording was complete and nobody had opened a side of it. [The page of the smaller starts](../sessions/small-start/README.md#what-counts-as-proven) had promised since 24 December that `gentle` waits for a second recording, and that `four-tools` is always the choice of a person. The list did not know that and could have switched both on. Waiting can only keep a way of ours off.
- **What it costs us.** A way that loses nothing at all still has a few jobs less right in about half of all recordings, by luck alone. Then it waits, and a person can turn it on by hand.
- **What does not change.** The verdict of the recording stays as it is, and so do the rules for every other tool.
- **What the site shows.** A proven saving of our own with fewer right jobs, or with another number of checked jobs, is yellow on every page, also when the check holds it. The same result of a tool of somebody else is green. Red stays red.

### Won with a named loss

Some outputs lose something, and whole jobs with them are still cheaper and as good. For these there is a third state, `named_loss`, with the reason `named-loss`. No program of ours calls such a way by itself. A user can turn it on, after reading what is lost. It takes the place of `no-quality` when all of this holds:

1. The only check that fails counts [the facts that are still visible](#which-facts-count). Any other check that is worse or not proven leaves the tool `off`.
2. Every lost fact belongs to a kind with a name in the file of the case. `loss.parts` counts them, and `loss.words` says them in one sentence. When one lost fact has no name, the tool stays `off`.
3. A complete recording of whole jobs with Claude proves a lower price, and not by one job alone. The coin test is the one of that recording, corrected for the questions of that recording.
4. Every check of that recording held.
5. No other recording of whole jobs shows a loss with this way.
6. It is the only function that we tested with this tool. A recording with all of `rtk` cannot say which of its functions made a job cheaper.

`saving` holds the change in price, its range, the test and, in `jobs`, the kind of jobs that were recorded. The saving is proven for these jobs and for no others. `title` says how the agent came to the text. When a person pasted it, nobody measured an agent that reads the file itself. When two ways of one function have this state, both are named, and nothing chooses between them.

The size of the single text is still published beside it, with its own `corrected_p`. For this state it need not be below 0.05, because the price of the whole job decides.

- **Why all functions are corrected together here, and not in the verdicts.** Whoever takes the best of many tools takes the luckiest one too. A verdict of a case stays as it is when somebody adds a tool. A choice may change, and it should. The number of questions is `questions`. The probability of a question is the largest one among the comparisons that the choice rests on.
- **`plain`** is a second list: the ways without any tool, such as `git status -sb`. The same questions decide, and all of them are corrected together with the tools. A way is named by its words, so the same words name it in a test with whole jobs.
- **`sentences`** is a third list: texts for the personal instructions, word for word as they were recorded. The same questions decide, with three differences. A sentence needs no `function`, because the whole job is what it changes. The saving comes from the whole jobs themselves. And it need not beat `does-nothing`, which is an add-on, while a sentence needs none. No test here compares a sentence with another one of the same length, so nobody knows which of its words help.
- **`pasted`** is a fourth list: ways to shorten a text that a person hands over, such as a web page. [The rule for them](#text-that-a-person-pastes) is the same one, asked of the whole job.
- **`asks`** stands on an add-on, or on a plain way to start the agent, that changes the whole job and no single command. Two of them in one test are not the same thing, so the one that saves more does not turn the other one off. It says in our words what the add-on asks the agent to do. Its line stands under `choices`, with name and version, or under `plain`, and it is judged exactly like a sentence. So it need not beat `does-nothing` either: whoever installs it asks whether the job gets cheaper than without it. The comparison with `does-nothing` stands beside it on the page.
- **Jobs with Claude count** when the model is a Claude model, the tool has the same name and version (or the plain way the same words), the tool was used at least once, somebody checked the results, and cost and time have a range: those of one right result where the test counts it, those of one job elsewhere. A tool that loses there is off for every function. The first part of a recording counts only when it shows a loss, and never as a "yes".
- **What a "yes" about whole jobs does not say.** No proven loss is not the same as proven to be harmless. A small test can miss a small loss, and the quality of that test shows how large it can be.
- **`confirmed_by`** names a second test of the same function without a shared family that is `on` too. It is a plus and no condition.
- **`added_ms`** is what the tool adds to one call: the middle example and the one at 95%. It comes from the case `<test>-speed` and is empty until that was timed on a quiet computer.
- **`total_change_pct`** compares the two sums over the whole test, and `change_pct` beside it is [the typical change](#the-number-of-a-job). In a sum a long output weighs more than a short one, so the two can be far apart. For `wc -l` with `rtk` a typical output changed by [-68.3%](../results/best.json "choices[test=rtk-wc,side=rtk].change_pct"), and all outputs together by [-36.2%](../results/best.json "choices[test=rtk-wc,side=rtk].total_change_pct"). Whoever shows one number shows the total. **No state rests on it:** the rule asks only the typical change and its range. `saving` has the same field.
- **`right`** counts the right jobs with the tool and without it, for example [126](../results/best.json "choices[test=agent-rewrite-codemod,side=codemod].right.with") and [122](../results/best.json "choices[test=agent-rewrite-codemod,side=codemod].right.without") of [130](../results/best.json "choices[test=agent-rewrite-codemod,side=codemod].right.of") with codemod. They come from the first check of the test itself when that is a complete recording with Claude, and else of the test in `whole_jobs`. Without such a recording the field is missing. For a tool of somebody else no state rests on it: the rule asks for the verdict on quality and not for these two numbers. [Our own ways](#our-own-ways-have-to-do-more) need them.
- **`recorded`** is the day of the newest recording in the file.
- **`kinds`** are the kinds of question inside one test, such as "who calls it". Each has its own change, and `items` and `better` say how many questions there were and how many got cheaper. A kind is `on` only when the whole choice is `on` and the saving is proven for this kind too, with all kinds of the test corrected together. So a kind can take a part away from a choice and never add one.
- **`not_counted`** is a cost of the tool that the numbers of this test leave out, such as the time to build an index. The case names it.
- **`missing`** says in words what no choice rests on, because nobody measured it yet. While tools were not timed, it says so there.
- **`kind`** is always `measured` here. A file that says `invented` belongs to a test of a program that reads it.

**Functions** [`Make`](../internal/choice/choice.go), [`judge`](../internal/choice/choice.go), [`kinds`](../internal/choice/kinds.go), [`accept`](../internal/choice/loss.go), **tests** [`TestANamedLossNeedsWholeJobsThatCostLessAndANameForAllThatIsMissing`](../internal/choice/loss_test.go), [`TestOnNeedsAProvenFunctionAndWholeJobsWithoutALoss`](../internal/choice/choice_test.go), [`TestManyFunctionsAtOnceAreCorrectedTogether`](../internal/choice/choice_test.go), [`TestARecordingSwitchesOnOnlyWhenItIsCompleteAndOnlyTheKindsThatWon`](../internal/choice/kinds_test.go).

### Text that a person pastes

When a person pastes a text, no command prints it, so the test of a command says little about it. What counts is the recording in which somebody pasted exactly such a text and Claude worked from it. A side of such a recording says `pasted`, and names the test and the side that measured the same way on single texts, as in `pasted = "esbuild-minify/minify"`. It then gets a line of its own in the list `pasted`.

1. The questions above are asked of the recording: enough examples, a complete recording, a lower price, answers as often right, not by one job alone, no loss in another recording.
2. **A simpler way counts only when it loses nothing.** So the tool has to beat JSON without spaces, which holds every value. It need not beat a page without its tags, which holds no address of a link.
3. All lines of all lists are corrected together. A new line makes it a little harder for every other one.
4. **The single texts say what is missing.** When nothing is missing there, the way is `on`. When all of it has a name and a count, the state is [`named_loss`](#won-with-a-named-loss), and only a user turns it on. When something without a name is missing, or nobody looked, it is `off` with the reason `no-quality`.
5. **Such a recording switches on no command.** A person who pastes data and an agent that opens the file and changes it are two different jobs. So the command stays `candidate` until a recording of its own is complete. A proven loss still counts against the command, and a user can still accept a [named loss](#won-with-a-named-loss) for it.

**esbuild in a repository: written down on 24 December 2026 at 16:25, before anybody had opened the complete result.** In [these jobs](../results/work-esbuild-repo.md) the agent reads files through esbuild by itself, and it can still open the original.

- **A win there switches nothing on.** A program that shortens every file would take the original away from the agent, and nobody recorded that. We tested [two functions of esbuild](../results/esbuild-minify.md), so by [rule 6 for a named loss](#won-with-a-named-loss) it also gives no user a choice.
- **A proven loss there switches the line for pasted JavaScript off,** by question 1 above.

The complete recording proved neither. With esbuild the price of a job typically changed by [+0.3%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.geomean_change_pct"), which is [not proven](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.verdict"). So nothing was switched on, and nothing off.

The function of such a line ends in ", pasted", so a yes for it is no yes for the command. The hash is that of the tool in the test of the single texts, and name and version have to be the same in both. The two must also call the tool with the same options and from the same download. A test takes the command out of the recording and compares it with the one of the single texts ([`TestAPastedTextComesFromTheCommandOfTheSideThatItNames`](same_command_test.go)).

- **A test about one kind of page counts only for that kind.** A case whose pages all have form fields says `pages = "with form fields"`, and a side of a pasted text can say which kind its line is for. A loss in such a test switches off no line for the other kind. A line that names no kind, such as the line of a command, is asked about every test.

**Functions** [`handedOver`](../internal/choice/pasted.go), [`recorded`](../internal/choice/choice.go), [`simpler`](../internal/choice/choice.go), **tests** [`TestALossOnOneKindOfPageSaysNothingAboutTheOtherKind`](../internal/choice/pasted_test.go), [`TestTheWholeJobDecidesAboutATextThatIsPastedAndTheTextAloneSaysWhatIsMissing`](../internal/choice/pasted_test.go), [`TestAPastedTextHasALineOfItsOwn`](../internal/choice/pasted_test.go).

## Which words a proven verdict gets

`says` stands beside `improves` or `worsens` and is absent for every other verdict. The first word belongs to a lower number, and the two change places when a higher number is better.

| Metric | Lower | Higher |
|---|---|---|
| `tokens`, `tokens_cl100k`, `bytes` | shorter output, reply, diff, page or text | longer, with the same noun |
| The two metrics after a cut of the host | the same words, then "after the cut of the host" | the same |
| Name starts with `cost`, board "Whole jobs" | cheaper job | more expensive job |
| Name starts with `cost`, other boards | cheaper | more expensive |
| Name starts with `time`, `latency` or `processor time` | faster | slower |
| Name starts with `peak memory` | less memory | more memory |
| `code size` | smaller code | larger code |
| `all tokens` | fewer tokens in total | more tokens in total |
| Every other metric | "fewer" and its name | "more" and its name |

The noun comes from the board: "Command output" gives output, "Reply style" reply, "Change review" diff, "Web page reading" page, and every other board text.

**Function** [`Words`](../internal/measure/words.go), **test** [`TestAVerdictNamesWhatWasMeasured`](../internal/measure/words_test.go).

## Which sentence a comparison gets

The sentence starts with a word for the state. `<says>` is the word above, with `in most examples` behind it. When `equal` of the deciding measure is `n` and not 0, the words are `in most of the examples that changed (<n> did not)`.

| State | Sentence |
|---|---|
| `saves-quality-held` | `<says>, and quality held`, and in a recording with fewer than 35 families `<says>, and quality held on these jobs`. When a later quality check is not proven: `<says>, but quality is not proven (<every such check, with commas>)`. Every loss below is added to either form, and with a loss the words `and quality held` are left out |
| `saves-quality-lost` | `<says>` and the losses below |
| `saves-quality-not-proven` | `<says>, but quality is not proven` |
| `saves-quality-not-measured` | `<says>, but quality was not measured`. A promise is no quality check, so it never changes these words |
| `costs-more` | `<says>` and the losses below, joined with "and" |
| `saving-not-proven` | `saving not proven`. When a proof was taken away: `saving not proven: it depends on the token counter`, `saving not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5` (the first number is 100 times the probability of the sign test), `saving not proven: could be luck among <n> questions` (or `<n> second questions`) or `saving not proven: only the first part is recorded`, and `increase` instead of `saving` when the verdict alone was `worsens`. When `most_only` is true: `saving not proven: better in most examples, but the average may not have moved`. When the signed ranks took the proof away: `saving not proven: better in most examples, but not when the size of each change counts as well`. These two say `increase` and `worse` when more examples got worse, and they name the unchanged ones as above |
| `no-change`, `no-data` | `no change`, `no data`. When [most jobs of a recording have none](#when-most-jobs-have-none) of the deciding measure, `no verdict` |
| `too-few-to-tell` | `too few to tell: at least <n> more independent items needed` |
| `no-saving-claimed` | The word above without `in most examples`, or the verdict when nothing was proven, such as `no change`. When the case checks promises, it says only what happened to them: `every promise was kept`, or the losses below without the first `but`. The words about the items where quality was checked are then left out. A comparison that no promise was asked in keeps the words of its verdict |

Every state then gets its losses. `, but information is missing` comes first and once, when any check of [facts](#which-facts-count) that counted everything has the verdict "worse". Then every other check with that verdict adds its words, in the order of the checks: `, but it misses 3 right places that the other side shows and shows 40 others` when [answers known beforehand](#which-right-answers-count) were counted ("right places" is the name of the check, and the part from "and" is left out when it shows no others), and `, but quality got worse (<the check>)` when it was sampled. The information in the first 30,000 characters and in the preview are quality checks of their own, beside the information in the full text. The promises of a project are counted apart from these checks. The broken ones come behind every other loss, all in one: `, but 2 of 7 promises were broken`, or ` and 2 of 7 promises were broken` after another loss. A sentence has one "but": behind it, every further loss is joined with "and". The words about the items where quality was checked come last.

**A broken promise is never covered by a saving.** It stands in the sentence whatever was saved, also when quality is not proven. **A case that checks only promises says nothing about a saving.** It must give a reason in `no_saving`, or it is refused.

**A case that claims no saving** says why in `no_saving`. Its number can be a share, or its commands are already counted in another case. All its comparisons then have the state `no-saving-claimed`.

**A case that counts nowhere** says why in `apart`, for example because it shows the sessions of another case once more. Its page begins with that reason. The index, the tables of the README, the chart and the check below leave it out, and the second program reports an index that has it.

**Functions** [`saving`](../internal/report/words.go), [`unproven`](../internal/report/words.go), **tests** [`TestASavingIsOnlyGoodWhenQualityHeld`](../internal/report/report_test.go), [`TestAVerdictNamesTheExamplesThatDidNotChange`](../internal/report/report_test.go), [`TestEveryWordOfTheVerdictIsExplained`](../internal/report/report_test.go).

## When a page says "looking only at the items where quality was checked"

These words are added when a comparison has both groups and their final verdicts differ. The verdict in front of them comes from the group with a quality check. Example: seven jobs with tests are "not proven" and 30 jobs without tests "improve". The page says "saving not proven, looking only at the items where quality was checked", shows both groups, and calls the answer fragile. When both groups give the same verdict, nothing is added.

**Function** [`Deciding`](../internal/stats/settle.go), **test** [`TestASavingAndItsQualityComeFromTheSameItems`](../internal/stats/settle_test.go).

## Where questions about a code base come from

`aibench questions <case>` draws the questions and asks a language server for the right answers. The language server is the program that also answers "go to definition" in an editor. No tested tool takes part, and nobody picks a question by hand.

- The draw is a checksum, so everybody gets the same one. A checksum of the repository and the path puts the files in an order. A checksum of the repository, the path, the name and the line puts the functions and types of a file in an order. The first one that fits the question is asked about.
- Each repository gets six questions: two times "where is it defined" (a type and a function), two times "who calls it" and two times "what breaks when it changes". Each question is about another file, and no two questions share a right place.
- Only product code is asked about, not tests, examples, documents or generated files. A name has at least 3 letters. The starting point of a program, constructors and functions inside other functions are left out. Tests still count as callers.
- "Where" is asked about a name that stands only once in the repository, with its type for a method.
- "Who calls it" is asked about a function that 2 to 10 others call. "What breaks" is asked about a function that 3 to 20 others reach, directly or through one other function, and at least one of them needs that second step. A function that a constructor calls is left out here, because an object is often built without naming its constructor.
- The language server is asked for the callers and for every place that names the function, because the list of callers can miss calls from another project of the same repository.
- A call counts when the text there is a plain call, and when "go to definition" at that place leads back to the function. When one call of a function fails this test, such as a call through an interface, the function is not asked about. This makes every answer certain, but it leaves out the hard functions, and a case has to say so.
- A right answer is one caller: the file, the line of any of its calls, and its name. Code outside of a named function has a file and a line only.
- The definition of the function asked about and the definitions of its callers are `neutral`: nobody asked for them, but they belong to the answer.

**Function** [`Ask`](../internal/questions/pick.go), **test** [`TestSixQuestionsFollowTheRule`](../internal/questions/questions_test.go).

## Inputs that a command makes

A tool can need its own data, such as an index of a repository. An input of the kind `made` is built from other inputs by the published command: in the pinned container, without a network, once for each of the two copies. The command must print the same text for both copies, or the case stops. `made` holds the number of files and their size in bytes. How long it takes is not published here, because time differs between machines.

**Function** [`makeTwice`](../internal/inputs/made.go), **tests** [`TestAMadeInputIsBuiltOnceForEachCopy`](../internal/inputs/made_test.go), [`TestAnInputThatIsNotMadeTheSameTwiceIsRefused`](../internal/inputs/made_test.go).

## Which text is not published

A text that holds the e-mail address of a person is measured and left out. A commit or a package file often names its author, and a copy here would stay public for good.

- An address is a name of letters, digits and `._%+-` that starts and ends with a letter or a digit, then `@`, then a domain of two or more parts whose last part is two or more letters.
- **An address that a tool broke in two counts as well.** A program that shows two columns breaks its long lines, so one line can end in `<name@` and the next one begins with `engines.dev>`. The rule joins the end of a line, or of a column in it, with the start of the next line, or of a column in that. It passes over the signs and the line number that a tool puts before the second part. Spaces beside the `@` do not hide an address either.
- A package or a decorator is no broken address, also when `tool@latest` ends one line and `README.md` begins the next. So the last part of a broken address must be a common ending, such as `com`, `io`, `dev` or the letters of a country, and not the ending of a file, such as `md`. Behind `latest` or a version nothing is joined. Any ending counts when the line breaks right behind the `@`, or when the tool marks the next line with dots as the rest of this one.
- The rule does not see an address in three parts, one with a rare ending that breaks before its `@`, or one in words, such as "name at engines dot dev".
- It is not a person when the domain is `example.com`, `example.net` or `example.org` or below one of them, ends in `.example`, `.test`, `.invalid` or `.localhost`, or is `users.noreply.github.com`; or when the name is `contact`, `info`, `support`, `security`, `git`, `noreply` or `no-reply`.

A text also stays out when the case marks its item with `closed_texts = true`. We do that where the project that wrote it has no permissive licence, so that no copy of it stands here under ours.

The result still has the command, the size, every count and the SHA-256 of such a text. `aibench run <case>` writes the text to `.cache/withheld/<case>/` on your computer, and `aibench verify <case>` measures it again and compares its SHA-256. The stored facts of such an item cannot be counted again without a container.

**Function** [`NamesPerson`](../internal/engine/withheld.go), **tests** [`TestOnlyTheAddressOfAPersonIsWithheld`](../internal/engine/withheld_test.go), [`TestAnAddressIsFoundWhereverAToolBreaksIt`](../internal/engine/withheld_test.go), [`TestTheTextsOfAClosedItemAreMeasuredAndNotPublished`](../internal/engine/withheld_test.go), [`TestAPackageOrADecoratorIsNoBrokenAddress`](../internal/engine/withheld_test.go).
