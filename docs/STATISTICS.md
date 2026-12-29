# How we tell a real difference from luck

We compare each job with itself, once with the tool and once without it, and join jobs that resemble each other to one value. A difference counts as proven only when most of these values point the same way more often than a coin would, and when the range around the typical change does not reach zero. "Not proven" never means "no difference".

**When were these rules made?** For recordings, the limits, the sizes and the main questions were fixed before anybody compared two sides. For the tests of single texts most rules are younger than the first results. [The list of changes](CHANGES.md) says for each rule what we knew when we made it.

The examples use three published tests. [`rtk` on everyday commands](../results/rtk-commands.md) compares texts. Two recordings compare whole jobs of an agent with esbuild, a program that shortens code: [the file pasted into the request](../results/work-esbuild-paste.md), and [the agent in a repository](../results/work-esbuild-repo.md). One small example is invented and says so.

**On this page:** [the values](#the-values-that-we-compare) · [whole jobs](#the-values-of-a-recording) · [how large](#how-large-is-the-change) · [sign test](#the-sign-test-is-the-direction-luck) · [interval](#the-interval-how-unsure-is-the-size) · [signed ranks](#signed-ranks-a-second-look-that-can-only-take-away) · [why not Mann-Whitney](#why-we-do-not-use-mann-whitney-for-pairs) · [several questions](#several-questions-the-correction-of-holm) · [right answers](#are-the-answers-still-right) · [the size](#the-size-and-when-we-may-look) · [one right answer](#what-one-right-answer-takes) · [words](#what-each-word-of-a-verdict-means) · [against us](#what-speaks-against-our-rules)

## The values that we compare

- A **side** is one way of working. Here "raw" is the command as it is, and "rtk" is the same command through the tool.
- An **item** is one thing that both sides did: here one command, in a recording one job.
- A **pair** is the same item on both sides. For a recording it is the same job with the same request in the same minute.
- A **family** is a group of items that resemble each other. Three searches in one project are not three proofs. They are joined to one value.

Each item gives one ratio: with the tool divided by without it. We take its natural logarithm (ln), because then halving and doubling are equally far from "no change". The value of a family is the mean of the logarithms of its items.

**By hand:** the family `ls` has two commands. One stayed at 71 tokens, the other went from 490 to 210.

```calc
ln(71 / 71) = 0
ln(210 / 490) = -0.8473
(0 - 0.8473) / 2 = -0.4236
e^(-0.4236) - 1 = -34.5%
```

These are the twelve families of the test. A reader can compute each from the [31 stored items](../results/rtk-commands.json).

<!-- table: families -->
| Family | Commands | Tokens, raw | Tokens, rtk | Mean of the logarithms | As a percentage |
|---|---|---|---|---|---|
| find | 1 | 754 | 233 | -1.1744 | -69.1% |
| wc | 1 | 188 | 86 | -0.7821 | -54.3% |
| git-status | 1 | 250 | 140 | -0.5798 | -44.0% |
| ls | 2 | 561 | 281 | -0.4236 | -34.5% |
| git-log | 3 | 3,100 | 2,193 | -0.3214 | -27.5% |
| grep | 6 | 17,453 | 11,188 | -0.2951 | -25.6% |
| git-diff | 3 | 4,987 | 4,366 | -0.1021 | -9.7% |
| git-show | 2 | 1,298 | 1,220 | -0.0342 | -3.4% |
| git-blame | 1 | 2,392 | 2,392 | 0.0000 | 0.0% |
| git-branch | 1 | 14 | 14 | 0.0000 | 0.0% |
| read | 9 | 9,533 | 9,533 | 0.0000 | 0.0% |
| diff | 1 | 6,985 | 6,988 | 0.0004 | 0.0% |
<!-- /table -->

**Why pairs.** Commands differ from each other far more than a tool changes them: here from 14 to 17,453 tokens. Compared with itself, each command is its own measure. A paper about tests of language models recommends the same: "We therefore recommend using the paired version of the standard error estimate wherever practicable" ([Miller](https://arxiv.org/abs/2411.00640 "read 2026-12-24")).

**Not for this:** items that share their data. Ten questions about one table are one proof and not ten. Which items form a family is written in the file of the test before it runs, and it is our choice. A wrong choice makes every number below too sure.

**Function** [`independent`](../internal/stats/stats.go), **tests** [`TestAFamilyCountsOnce`](../internal/stats/stats_test.go), [`TestSimilarItemsAreNoIndependentEvidence`](../internal/stats/stats_test.go).

### The values of a recording

A recording has several sessions for each job, and an amount can be zero: some sessions run no command at all. Zero has no logarithm. So here we use another scale, the **balance** of a job. We add up all its sessions on each side and divide the difference by the sum:

`balance = (with - without) / (with + without)`

It is 0 when nothing changed. It is -1 when only the side without the tool needed something, and 1 when only the side with the tool did.

**By hand:** in the job Commander, ten sessions with the original file cost $2.0738 and ten with the shortened file $1.3192.

```calc
(1.3192 - 2.0738) / (1.3192 + 2.0738) = -0.2224
```

Each project gives one balance, and we take their mean. To read it as a percentage we turn it back:

```calc
-1.8245 / 13 = -0.1403
(1 - 0.1403) / (1 + 0.1403) - 1 = -24.6%
```

That is the published typical change, [-24.6%](../results/work-esbuild-paste.json "comparisons[arm=esbuild,against=original].metrics.cost in dollars.geomean_change_pct").

<details>
<summary>All 13 projects</summary>

<!-- table: balances -->
| Project | Its sessions with the original | Its sessions with the shortened text | Balance | As a percentage |
|---|---|---|---|---|
| argparse | $2.4594 | $1.6666 | -0.1922 | -32.2% |
| busboy | $1.7118 | $1.4091 | -0.0970 | -17.7% |
| commander | $2.0738 | $1.3192 | -0.2224 | -36.4% |
| ejs | $1.2765 | $0.9900 | -0.1264 | -22.4% |
| express | $1.5746 | $1.0518 | -0.1991 | -33.2% |
| koa | $1.5876 | $1.1155 | -0.1746 | -29.7% |
| multer | $1.3591 | $1.2342 | -0.0482 | -9.2% |
| mustache | $1.0911 | $0.8853 | -0.1041 | -18.9% |
| qs | $1.7630 | $1.3756 | -0.1234 | -22.0% |
| router | $1.3985 | $1.1276 | -0.1072 | -19.4% |
| semver | $1.7621 | $1.2784 | -0.1591 | -27.4% |
| session | $1.1857 | $0.9702 | -0.1000 | -18.2% |
| ws | $2.0237 | $1.4330 | -0.1709 | -29.2% |
| **Mean of the 13** | | | **-0.1403** | **-24.6%** |
<!-- /table -->

The logarithms of the same 13 projects give -24.7%. The two scales hardly differ as long as nothing doubles.

</details>

**When we publish no typical change.** The same recording counted the commands of the agent. Nine of 13 jobs needed none on either side. In two jobs the original needed two commands and the short file none, and in one it was two against one. In the last job it went from 1 to 16. With ten sessions for each job, the averages add up to [0.7](../results/work-esbuild-paste.json "comparisons[arm=esbuild,against=original].metrics.tool calls.reference_total") commands without the tool and to [1.7](../results/work-esbuild-paste.json "comparisons[arm=esbuild,against=original].metrics.tool calls.candidate_total") with it. Still the typical change would be a saving:

```calc
(-1 - 1 + (1 - 2) / (1 + 2) + (16 - 1) / (16 + 1)) / 13 = -0.1116
(1 - 0.1116) / (1 + 0.1116) - 1 = -20.1%
```

Both are right, and together they mislead. **So when more than half of the jobs have zero on both sides, we show the two sums and the number of jobs, and no typical change.** Here [4](../results/work-esbuild-paste.json "comparisons[arm=esbuild,against=original].metrics.tool calls.jobs_with_any") of 13 jobs have any. The rule looks at both sides together, so it helps none of them. We chose it on 2026-12-24, after we had seen the first half of this example.

**In the tables** of a recording, each job shows the average of its sessions. A session counts only when every side has this number, so all sides are measured in the same sessions. Two averages have the same balance as the two sums, so the table is enough to compute the typical change again. [Every step of this rule](EXACT-RULES.md#the-number-of-a-job) stands with the exact rules.

**Functions** [`CompareRuns`](../internal/stats/amounts.go), [`balance`](../internal/stats/amounts.go), **tests** [`TestAmountsOfRuns`](../internal/stats/pairs_test.go), [`TestAMissingRunLeavesOutItsPartner`](../internal/stats/pairs_test.go), [`TestAMeasureThatMostJobsDoNotHaveKeepsOnlyItsTotals`](../internal/stats/pairs_test.go).

## How large is the change?

Three numbers answer three questions. All three stand on every page, because one alone misleads.

| Number | Question | Here |
|---|---|---|
| Change of the total | What happened to the sum of all items, as on a bill? | [-18.7%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.total_change_pct") |
| Typical change | What happens to a typical family? | [-26.6%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") |
| Median change | What happens to the family in the middle? | [-17.6%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.median_change_pct") |

**By hand:** the sum of the twelve logarithms is -3.7122.

```calc
38634 / 47515 - 1 = -18.7%
-3.7122 / 12 = -0.30935
e^(-0.30935) - 1 = -26.6%
((1 - 0.2555) + (1 - 0.0971)) / 2 - 1 = -17.6%
```

For texts the typical change is the **geometric mean** of the ratios, for recordings the mean balance from above. In both every family weighs the same, so one huge output does not decide.

**What speaks against it.** "Avoid summarizing ratios; summarize the costs or rates that the ratios base on instead" ([Hoefler and Belli](https://htor.inf.ethz.ch/publications/img/hoefler-scientific-benchmarking.pdf "read 2026-12-24")). They are right for a bill: the typical change says nothing about a sum of money. That is why the total stands beside it.

**Function** [`Compare`](../internal/stats/stats.go), **test** [`TestOneHugeItemDoesNotDecide`](../internal/stats/stats_test.go).

## The sign test: is the direction luck?

**Question.** If the tool changed nothing in most families, how often would luck still split them this unevenly?

**By hand.** Nine families changed: [8](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.better") got shorter and [1](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.worse") got longer. [3](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.equal") stayed equal and say nothing about a direction. Throw a fair coin nine times. There are 2^9 = 512 equally likely rows. In 9 of them exactly one throw is the odd one, and in 1 of them none is. We count both directions, because a tool can also make things worse:

```calc
2 * (1 + 9) / 2^9 = 0.0391
```

The result is called **p**. Below 0.05 we say that luck alone is a bad explanation. The published value is [0.0391](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.sign_test_p").

**Why this one.** It asks nothing about the shape of the changes, and ours have wild shapes: most are small and a few are huge. It is "applicable to any data (as long as the observations, i.e. the data sets, are independent)" ([Demšar](https://www.jmlr.org/papers/volume7/demsar06a/demsar06a.pdf "read 2026-12-24")).

**What it cannot see: size.** `diff` grew by 3 tokens of 6,985, and that counts as much as `find`, which lost 69%. Without these 3 tokens, 8 of 8 families would point the same way:

```calc
2 * 1 / 2^8 = 0.0078
3 * 0.0078 = 0.0234
```

That would pass even after the correction for three questions, and the page would say "proven". **We keep "not proven", because we had seen the result before we noticed this.**

**For new tests a change below 1% counts as no change,** in both directions, so a tiny saving is no saving either. We chose this on 2026-12-24. The two recordings already follow it. In the repository, the ten sessions of commander cost $1.7947 without a tool and $1.8142 without indentation, and that counts. Those of ws cost $1.3601 and $1.3496, and that does not:

```calc
1.8142 / 1.7947 - 1 = 1.1%
1.3496 / 1.3601 - 1 = -0.8%
```

For the tests whose results we had seen before, [the limit stays 0](EXACT-RULES.md#which-change-is-too-small-to-count). Value and test: [`SmallestChange`](../internal/manifest/manifest.go), [`TestAnExampleThatHardlyMovesDidNotChange`](../internal/stats/pairs_test.go).

**So a verdict speaks about most of the examples that changed, and never about the average or a bill.** Equal families are not counted by the test, so their number always stands beside it.

**What speaks against it.** "The sign test, as the third alternative, is too weak to be generally useful" (Demšar, in the same paper). That is true: it misses real savings that a stronger test would find. We accept this, because the stronger one that we tried gave more false proofs. [The interval page](INTERVALS.md) has the trial: the condition was written first, and random signs broke it in [32 of the 52 rows](INTERVALS.md "Random signs break it in 32 of the 52 rows").

**Function** [`SignTest`](../internal/stats/significance.go), **tests** [`TestStatisticsMatchSciPy`](../internal/stats/stats_test.go), [`TestTheCoinRarelyCallsAnEvenSplitProven`](../internal/stats/settle_test.go).

## The interval: how unsure is the size?

**Question.** Which typical changes are still possible, given these data?

The published answer is [-49.4%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.ci95_pct[0]") to [-10.9%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.ci95_pct[1]"). **What "95%" means:** if the whole test were repeated many times with other families of the same kind, about 95 of 100 such ranges would hold the true typical change. It does not mean that 95% of the families lie in it.

**How it is made.** We draw twelve families from our twelve, and the same one may come twice. For this draw we compute how far its mean lies from the real mean, measured in its own uncertainty. We do that 10,000 times. The distances that only 2.5% of the draws pass on each side give the two ends. This is called the **bootstrap-t**. Up to ten values we do not draw at all: we count every possible draw. For a recording it is the same with the balances of the projects in place of the logarithms.

**By hand,** from the two distances that our program found, -1.784 and 3.421, and the uncertainty of the mean. That uncertainty is the spread of the twelve logarithms, 0.37659, divided by the root of their number:

```calc
0.37659 / sqrt(12) = 0.10871
e^(-0.30935 - 3.421 * 0.10871) - 1 = -49.4%
e^(-0.30935 + 1.784 * 0.10871) - 1 = -10.9%
```

**Why this one.** The simple way takes the draws themselves as the range. "The common bootstrap percentile interval badly under-covers in small samples", while "the bootstrap t does extremely well, even for very small samples" ([Hesterberg](https://arxiv.org/abs/1411.5279 "read 2026-12-24")). We did not rely on that. We drew thousands of tests from the shapes that we had really measured, where the truth is known, and counted. In the worst shape the simple way held the truth in [83.9%](INTERVALS.md "83.9% for the plain redraw"), the interval of the textbooks in [86.7%](INTERVALS.md "86.7% for the t interval") and the bootstrap-t in [87.9%](INTERVALS.md "its lowest row is 87.9%"). **So for wild shapes our 95% is really about 88%.**

**When not.** With fewer than 6 families we publish no interval at all: with 5, even a perfect row happens by luck in 6 of 100 tests.

```calc
2 * 1 / 2^5 = 0.0625
```

**What speaks against it.** "Bootstrapping does not overcome the weakness of small samples as a basis for inference" (Hesterberg, in the same paper). And with few families the interval can [reach zero although every one improved](INTERVALS.md#known-limit-the-interval-can-reach-zero-although-every-item-improved). Then it takes a proof away. It can never add one, because the sign test must agree. An end that is shown as 0.0% counts as zero, because [every limit meets the rounded number](EXACT-RULES.md#a-number-is-rounded-first-and-then-compared).

**Function** [`bootstrapT`](../internal/stats/significance.go), **tests** [`TestCompareMatchesThePythonVersion`](../internal/stats/stats_test.go), [`TestTheIntervalComparisonIsUpToDate`](../internal/stats/coverage_test.go).

## Signed ranks: a second look that can only take away

**Question.** Do the large changes point the same way as the many?

The test of **Wilcoxon** for pairs orders the changes by their size, from 1 for the smallest. Then it adds the places of all changes that go against the majority. Few and small ones give a small sum.

**By hand:** nine families changed. The only one that grew is `diff`, and its change is the smallest of all, so its place is 1. The sum is 1. Of the 512 ways to give the places 1 to 9 a direction, only two have a sum of at most 1: no place, or only place 1.

```calc
2 * (1 + 1) / 2^9 = 0.0078
```

This is five times smaller than the 0.0391 of the sign test, because this test sees that the 3 tokens are almost nothing.

**Why it does not decide.** It assumes that without an effect the changes spread evenly to both sides: "it tests whether the distribution of the differences x - y is symmetric about zero" ([SciPy](https://docs.scipy.org/doc/scipy/reference/generated/scipy.stats.wilcoxon.html "read 2026-12-24")). Ours do not: a tool that adds a fixed text costs every job a little and saves much in a few. In invented recordings with the shapes that we measured, it would falsely say "cheaper" in up to [6.6](INTERVALS.md "the highest numbers would be 6.6 and 2.7") of 100, and our rule in up to [4.4](INTERVALS.md "comes up to 4.4 times"). So in a recording, signed ranks may take a proof away and never give one. In the tests of single texts its place is taken by its sister, random signs, which uses the sizes themselves. It decides only whether a result is called solid.

**What speaks against us.** The paper that compared these tests prefers signed ranks: the sign test "is much weaker than the Wilcoxon signed-ranks test" ([Demšar](https://www.jmlr.org/papers/volume7/demsar06a/demsar06a.pdf "read 2026-12-24")). With changes of an even shape, ours misses savings that this one would find.

**Function** [`SignedRank`](../internal/stats/ranks.go), **tests** [`TestTestsOfPairsMatchOtherPrograms`](../internal/stats/pairs_test.go), [`TestTheSignedRanksOnlyTakeAProofAway`](../internal/stats/pairs_test.go).

## Why we do not use Mann-Whitney for pairs

Mann-Whitney compares two groups that have **nothing in common**, such as the answers of two different groups of people. Our two sides did the same jobs. The test would forget which values belong together, and the difference between easy and hard jobs would drown the difference that the tool makes.

**The same twelve families, three tests:**

| Test | Knows the pairs | Knows the size | p |
|---|---|---|---|
| Sign test | yes | no | 0.0391 |
| Signed ranks | yes | yes | 0.0078 |
| Mann-Whitney, on the tokens of both sides | **no** | yes | 0.68 |

Nothing about the data changed. The third one only sees two heaps of numbers between 14 and 17,453. The manual of the most used program says it too: "mannwhitneyu is for independent samples. For related / paired samples, consider scipy.stats.wilcoxon" ([SciPy](https://docs.scipy.org/doc/scipy/reference/generated/scipy.stats.mannwhitneyu.html "read 2026-12-24")).

**It can also err the other way.** We invented recordings in which nothing changes on average, but every project reacts to the tool in its own way. There it called [13.1](INTERVALS.md "in each project, it finds 13.1") of 100 a change, and 5 are allowed. [The table](INTERVALS.md#which-test-holds-for-amounts-with-many-zeros-and-ties) has all tests that we tried.

Our function [`MannWhitney`](../internal/stats/ranks.go) exists for data without partners, and it refuses pairs with an error. The test [`TestMannWhitneyRefusesPairs`](../internal/stats/pairs_test.go) holds that. No published number uses it.

## Several questions: the correction of Holm

**Question.** A test with three comparisons gives luck three chances. What is left of a proof then?

**By hand.** The test of rtk asks three questions. We put their p in order. The smallest is multiplied by 3, the next by 2, the last by 1, and none may be smaller than the one before it.

| Question | p | Times | Corrected |
|---|---|---|---|
| More careful flags against raw, 6 of 6 | 0.03125 | 3 | [0.0938](../results/rtk-commands.json "comparisons[arm=expert-flags,against=raw].metrics.tokens.settled.corrected_p") |
| rtk against raw, 8 of 9 | 0.0391 | 2 | 0.0781, raised to [0.0938](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.settled.corrected_p") |
| rtk against the flags, 5 of 9 | 1 | 1 | [1](../results/rtk-commands.json "comparisons[arm=rtk,against=expert-flags].metrics.tokens.settled.corrected_p") |

```calc
2 * 1 / 2^6 = 0.03125
3 * 0.03125 = 0.0938
2 * 0.0390625 = 0.0781
```

0.0938 is above 0.05. **So the saving of rtk is "not proven" in this test,** although it is proven when it is the only question.

**Why this one.** "There seems no reason to use the unmodified Bonferroni correction because it is dominated by Holm's method, which is also valid under arbitrary assumptions" ([manual of R](https://stat.ethz.ch/R-manual/R-devel/library/stats/html/p.adjust.html "read 2026-12-24")). Bonferroni would multiply all three by 3.

**Main questions.** A test may name some questions as the main ones before it runs. They are corrected among themselves, and all others apart. That is weaker than one correction for all: a false proof comes in at most 5 of 100 tests among the main ones, and in at most 5 of 100 among the others.

**A recording of whole jobs asks ten questions at most.** The first one is the price, and the other nine are corrected together. With 13 projects, 12 that agree are then always enough for a proof. From 16 questions on it could take all 13, so everything else that we measure there is shown without a verdict ([`TestARecordingAsksTenQuestionsAtMost`](../internal/manifest/manifest_test.go)).

```calc
9 * 2 * (13 + 1) / 2^13 = 0.0308
15 * 2 * (13 + 1) / 2^13 = 0.0513
15 * 2 * 1 / 2^13 = 0.0037
```

**What it does not cover: the other tests of this benchmark.** Of <!-- count: comparisons -->152<!-- /count --> comparisons, <!-- count: savings -->78<!-- /count --> show a saving. Corrected for all of them together, <!-- count: survivors -->51<!-- /count --> are left. We publish this number and let it change no verdict. Otherwise a tool would lose its proof because somebody added another tool.

**Functions** [`Holm`](../internal/stats/significance.go), [`Settle`](../internal/stats/settle.go), **tests** [`TestSettleCorrectsForTheQuestionsOfOneCase`](../internal/stats/settle_test.go), [`TestMainQuestionsAreCorrectedApart`](../internal/stats/settle_test.go).

## Are the answers still right?

A saving is only good when the work stays right. There are two kinds of this question.

### Everything was counted

A text has a fixed number of facts, such as file names and line numbers. We look for each of them. Here the original shows all [3,551](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].outcomes.information still visible.reference.passed"), and through rtk [2,895](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].outcomes.information still visible.candidate.passed") are left.

```calc
2895 / 3551 = 81.5%
3551 - 2895 = 656
```

Nothing was drawn, so there is no luck and no interval. **One missing fact is enough for the word "worse".** That a missing fact also harms the work is another question, and this test does not answer it.

**Function** [`Shown`](../internal/stats/quality.go), **test** [`TestInformationIsComparedPieceByPiece`](../internal/stats/quality_test.go).

### Right or wrong, in pairs

In a recording each session is right or wrong. These are the 130 pairs of esbuild in a repository. A pair is one job with one request, done at the same time without and with the tool:

| | right with the tool | wrong with the tool |
|---|---|---|
| **right without it** | 117 | [5](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.only_reference_right") |
| **wrong without it** | [6](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.only_candidate_right") | 2 |

**McNemar: did one side win more of the pairs that differ?** Pairs in which both were right, or both wrong, say nothing about a difference. Of the other 11, the tool won 6. This is the sign test again. Luck gives a split of 5 to 6, or a more uneven one, every time:

```calc
2 * (1 + 11 + 55 + 165 + 330 + 462) / 2^11 = 1
```

The published value is [1](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.mcnemar_p"). So there is no proof that the tool harms the answers.

**The interval: how much worse could it be?** We compute it three times and publish the widest, because sessions of one project resemble each other.

| Over | Values | Interval in points |
|---|---|---|
| Pairs | 130 | [-4.8](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.ci95_over_pairs[0]") to [6.5](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.ci95_over_pairs[1]") |
| Jobs | 13 | [-7.6](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.ci95_over_jobs[0]") to [9.1](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.ci95_over_jobs[1]") |
| Projects | 13 | [-7.6](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.ci95_over_families[0]") to [9.1](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.ci95_over_families[1]") |

**By hand, over projects.** In multer, 6 of 10 answers were right with the tool and 10 without it, which is -40 points. In mustache the tool had two right ones more, which is 20 points, and in commander, semver and ws one more each. The other 8 projects did not change. The spread of the 13 values is 13.821, and 2.179 is the number of the Student table for 13 values:

```calc
(-40 + 20 + 3 * 10) / 13 = 0.769
13.821 / sqrt(13) = 3.833
0.769 - 2.179 * 3.833 = -7.6
0.769 + 2.179 * 3.833 = 9.1
```

**"Held" needs a limit that was fixed before.** We chose [10 points](../internal/stats/quality.go "MarginPoints = 10"): one more failed job in ten, a loss that a user would notice. When the whole interval lies above -10, a loss of 10 points or more is excluded, and the page says "held". Medical trials do the same: the interval is compared "with the NI margin, M, which is specified in advance" ([FDA](https://www.fda.gov/media/78504/download "read 2026-12-24")). **"Held" does not mean "equal".** A loss of 5 points can still be there. In invented recordings where every job really loses 5 points, the sizes in use said "held" in up to [30.6](INTERVALS.md "say it there in up to 30.6 of 100 recordings") of 100.

**In the example the page says "held on these jobs".** The whole interval lies above -10, and the recording is complete. After [a first part](#the-size-and-when-we-may-look) the page would say "not proven", even with these numbers.

**An average can hide one project, and here it does.** In multer the tool took away the very remark that the answer needed ([the story](RIGHT-ANSWERS.md#facts-what-was-seen-and-what-was-said)). Four other projects had more right answers with the tool, so the average does not show the loss. This "held" is no comfort to somebody who works on a project like multer. So beside the verdict, the page names the project with the largest loss: multer, with [10](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.largest_loss.reference.passed") right answers without the tool and [6](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.pairs.largest_loss.candidate.passed") with it.

**"Better" and "worse" need more:** the whole interval on one side of zero, and McNemar below the limit.

<details>
<summary>The interval over pairs, for people who want the formula</summary>

It is the score interval of [Tango](https://pubmed.ncbi.nlm.nih.gov/9595618/ "read 2026-12-24") for paired yes-or-no data. With `n` pairs, `b` won and `c` lost, a difference `d` stays in the interval as long as

`|b - c - n·d| / sqrt(n · (2·q + d·(1 - d))) ≤ 1.96`

where `q` is the most likely share of lost pairs if `d` were true: `q = (sqrt(B² + 8·n·c·d·(1 - d)) - B) / (4·n)` with `B = (2·n - b + c)·d - b - c`. The function [`tango`](../internal/stats/tango.go) finds the two ends by halving.

For older tables that publish only a total for each side, pairs are unknown. There we use the interval of [Wilson](https://pubmed.ncbi.nlm.nih.gov/9595617/ "read 2026-12-24") for each side and the way of Newcombe to join them.

</details>

**What speaks against us.** A paper that compared these tests advises against the exact form of McNemar that we use: "Because the asymptotic test with CC and the exact conditional test are highly conservative and have poor power, we do not recommend reporting the results of these two tests in any situation" ([Fagerland and others](https://doi.org/10.1186/1471-2288-13-91 "read 2026-12-24")). Conservative means that it misses real differences. We chose it for the other sentence in the same paper: it "is guaranteed to have type I error rates not exceeding the nominal level". In plain words, it does not call luck a proof more often than it promises.

**Function** [`OutcomeOfPairs`](../internal/stats/judged.go), **tests** [`TestQualityOfPairs`](../internal/stats/pairs_test.go), [`TestJobsOfOneLibraryDoNotCountAsSeparateProof`](../internal/stats/pairs_test.go), [`TestTheGroupWithTheLargestLossIsNamedBesideHeld`](../internal/stats/pairs_test.go).

## The size, and when we may look

**The size is fixed before the first session, and nothing that a recording shows changes it.** Whoever looks again and again and stops when the numbers look good will find a "proof" for anything: such p-values are "wholly unreliable if users endogenously choose samples sizes by continuously monitoring their tests" ([Johari and others](https://arxiv.org/abs/1512.04922 "read 2026-12-24")).

**We look twice.** Once after the first part, once at the end. Each look has half of the 5 in 100, so both together are at most 5:

```calc
2 * 2.5% = 5%
```

So a change that luck alone makes in 3.9 of 100 tries would be proven in a test of single texts, and in a recording it is not. The page then names [both numbers](../results/agent-rewrite-comby.md "chance alone does this in 3.9 of 100 tries, our limit is 2.5").

**The last look decides.** When the complete recording says something else than its first part, [only the complete one counts](EXACT-RULES.md#when-the-two-looks-disagree).

After the first part the page may say that the main saving is proven or that a tool loses quality. It never says "held" or "better", and all other questions wait, because the size for them is not reached yet. Of our <!-- count: counting -->36<!-- /count --> published recordings that count, <!-- count: parts -->0<!-- /count --> is still a first part ([their sizes](LIMITS.md#what-was-tested)).

**How many projects must agree?** With 16 projects, 13 against 3 is just enough at 2.5%. With 13 projects it takes 11 against 2.

```calc
2 * (1 + 16 + 120 + 560) / 2^16 = 0.0213
2 * (1 + 13 + 78) / 2^13 = 0.0225
```

**What such a size cannot see.** Suppose that a tool makes 8 of 10 projects cheaper. Then 13 or more of 16 agree in only 60 of 100 recordings, as the line below shows. So a real saving can easily stay "not proven". [We counted that](INTERVALS.md#how-often-a-real-saving-is-proven) with invented recordings of the sizes in use. When projects differ and runs are unsteady, 16 projects prove a real saving of 20% in [62](INTERVALS.md "| 16 projects, 41 jobs, 144 pairs | 85 | 100 | 100 | 12 | 62 | 97 |") of 100 recordings, and 13 projects in [44](INTERVALS.md "| 13 projects, 13 jobs, 130 pairs | 68 | 100 | 100 | 9 | 44 | 88 |"). The page of a comparison names the smallest change that a test like this one proves in 80 of 100 repeats, with all its questions and both looks counted ([`Visible`](../internal/stats/visible.go), test [`TestTheLevelCountsEveryQuestionAndEveryLook`](../internal/stats/visible_test.go)). For the price of esbuild in a repository it is [-11.4%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.visible_pct"). A smaller real saving would have stayed "not proven" there more often.

```calc
560 * 0.8^13 * 0.2^3 + 120 * 0.8^14 * 0.2^2 + 16 * 0.8^15 * 0.2 + 0.8^16 = 0.598
```

**When may we speak about jobs in general?** Only with [35](../internal/stats/judged.go "JobsForAll = 35") separate projects. Suppose that a tool always fails in one kind of project out of ten. Then 35 projects drawn at random miss that kind in less than 3 of 100 recordings:

```calc
0.9^35 = 0.025
```

With fewer, the page says "held on these jobs" and never "held". And our projects are not drawn at random. We chose them. That weakens even 35, and [the limits](LIMITS.md) says so.

**Test** [`TestAMainSavingOfARecordingUsesHalfTheLimit`](../internal/stats/pairs_test.go).

## What one right answer takes

**Question.** What does a side pay until it has one right answer?

A failed session is paid for and gives nothing. So we divide everything that a side used by its number of right answers.

**By hand, with invented numbers:** ten sessions cost 20 cents each, and eight are right.

```calc
10 * 20 / 8 = 25
```

**Function** [`PerRight`](../internal/stats/perright.go), **tests** [`TestAFailedRunCostsAndGivesNothing`](../internal/stats/perright_test.go), [`TestTheRangePerRightResultKeepsItsPromise`](../internal/stats/perright_test.go). The range of the difference comes from leaving out one project at a time (jackknife). [The exact rule](METHOD.md#what-one-right-result-takes) is in the method.

## What each word of a verdict means

| Word | Exactly when |
|---|---|
| **Saves** or **costs more**, "in most examples" | The sign test is below its limit after the correction, and the whole interval is on that side of zero. For single texts both counters of tokens must agree, too, and for recordings the signed ranks must not object. When some examples did not change, it says "in most of the examples that changed", with the number of the others |
| **Not proven** | Anything less, and in a first part also "held" and every second question. It means "we do not know", and never "no difference". When most examples moved one way and the average may still not have moved, the sentence says both |
| **No change** | Every family is equal, or moved by less than the smallest change that counts |
| **No verdict** | In more than half of the jobs of a recording, both sides have none. Only the two totals stand there |
| **Too few to tell** | Fewer than [6](../internal/stats/stats.go "FewestItems = 6") families |
| **Held** | A loss of 10 points or more is excluded, or nothing is missing where everything was counted |
| **Held on these jobs** | The same, with fewer than 35 projects |
| **Worse**, **better** | The whole interval on one side of zero, and McNemar below its limit. Where everything was counted: one missing fact is enough for "worse" |
| **Solid** | The answer stayed the same without any single family, with five other series of random draws, and with random signs |
| **Fragile** | One of these attempts changed the answer |

### The labels on the pages

"Not proven" is the word of the rule, and it stands in every file with numbers. It hides how much was tested and what came out, so no page about a result shows it. Such a page shows one label for the whole result, how many jobs and sessions stand behind it, and the interval in plain words. The label changes no verdict and no colour.

| Label | Exactly when |
|---|---|
| **No clear difference** | Not proven, and no other line of this table fits |
| **Probably saves**, **probably costs more** | Not proven, but the result leans: at most [a tenth](site/src/data/situation.ts "LEAN = 0.1") of the length of the interval lies on the other side of zero. The total change, the typical change and, where the verdict names it, the side of most examples point the same way, the total change is at least 1%, and no part of the recording is missing. For "probably saves" the answers must also be held |
| **Saves, but may make more mistakes** | The saving is proven, and that the answers stay as good is not |
| **Saves, but loses something** | The saving is proven, and so is a loss that is more than small |
| **Too few tests to say** | Too few families for a verdict, so there is no interval |
| **Almost no change** | The total change is below 1% |
| **Shorter output, whole job not tested yet** | The shorter output is proven, and no agent has done a whole job with it |
| **Not tested yet** | There is no result at all |

**An example.** Our map changed the price of [the questions about callers](../results/graphify-2-callers.md) by [-3.8%](../results/graphify-2-callers.json "comparisons[arm=setsuzoku,against=no-tool].metrics.cost in dollars.total_change_pct"), and the interval of a typical job goes from [-7.5%](../results/graphify-2-callers.json "comparisons[arm=setsuzoku,against=no-tool].metrics.cost in dollars.ci95_pct[0]") to [-0.6%](../results/graphify-2-callers.json "comparisons[arm=setsuzoku,against=no-tool].metrics.cost in dollars.ci95_pct[1]"). It lies wholly below zero, but [the signed ranks](#signed-ranks-a-second-look-that-can-only-take-away) took the proof away, with [0.0833](../results/graphify-2-callers.json "comparisons[arm=setsuzoku,against=no-tool].metrics.cost in dollars.checks.signed_rank_p"). So the page says "Probably saves" in yellow, and that more tests are needed. It names no probability, because none of our numbers is the chance that a tool saves. The same tenth decides about a single measure, such as the waiting: there the page says "leans one way, more tests needed".

**What a test without a verdict still rules out.** Not proven is no word for "the same". But an interval with an end near zero says something: a larger change on that side does not fit what we saw. So where an end lies at most [10%](site/src/data/excluded.ts "NEAR = 10") from no change, the page says it in words, such as "no saving above", with the end of the interval. This is the same 95% interval of a typical example as everywhere. The label stays yellow, and nothing is said where the test is a first part, has too few families or has a verdict. Where both ends are far from zero, nothing is ruled out, and the page gives the interval alone. **Function** [`excludedOf`](site/src/data/excluded.ts), **tests** [`excluded.test.ts`](site/src/data/excluded.test.ts).

**Function** [`leanOf` and `situationOf`](site/src/data/situation.ts), **tests** [`situation.test.ts`](site/src/data/situation.test.ts).

"Absence of evidence is not evidence of absence" is the title of a [note by two statisticians](https://doi.org/10.1136/bmj.311.7003.485 "read 2026-12-24") about exactly this mistake.

## Which function computes what

A second program in the folder [`recount`](../recount) computes the published numbers again from the stored items and names those that it cannot check. It shares no code with the first one.

| Number | Function | Compared with another program |
|---|---|---|
| Sign test, McNemar | [`SignTest`](../internal/stats/significance.go), [`McNemar`](../internal/stats/judged.go) | [`TestStatisticsMatchSciPy`](../internal/stats/stats_test.go) |
| Signed ranks, Mann-Whitney, Tango | [`SignedRank`](../internal/stats/ranks.go), [`MannWhitney`](../internal/stats/ranks.go), [`tango`](../internal/stats/tango.go) | [`TestTestsOfPairsMatchOtherPrograms`](../internal/stats/pairs_test.go) |
| Wilson, Newcombe | [`Wilson`](../internal/stats/quality.go), [`Outcome`](../internal/stats/quality.go) | [`TestProportionsMatchStatsmodels`](../internal/stats/quality_test.go) |
| Student table | [`StudentT`](../internal/stats/student.go) | [`TestStudentTMatchesSciPy`](../internal/stats/student_test.go) |
| Typical change, median, interval | [`Compare`](../internal/stats/stats.go) | [`TestCompareMatchesThePythonVersion`](../internal/stats/stats_test.go) |

## What speaks against our rules

- **The families are our choice and no random draw.** Every p and every interval assumes that they are like one. Nothing in the numbers can show whether that is true.
- **A false proof can be more frequent than 5 in 100,** when you ask about the average. We drew tests without any effect on average from the shapes that we had measured. A false "costs more" came in up to [24.9](INTERVALS.md "a false \"worsens\" reaches 24.9") of 100. In recordings of whole jobs with these shapes, a false answer came in up to [4.4](INTERVALS.md "comes up to 4.4 times") of 100, and there we allow 1.25 on each side. For the question that we ask, "in most examples", the 5 in 100 hold ([`TestTheCoinRarelyCallsAnEvenSplitProven`](../internal/stats/settle_test.go)).
- **The sign test is weak,** and with 9 to 16 projects it is very weak. Many real savings will stay "not proven".
- **The limits of 0.05, 10 points and 35 projects are conventions or choices.** Other limits give other words. The numbers behind the words are published, so everybody can use their own.
- **All comparisons of one recording share the same sessions without a tool.** When these happen to be expensive, every tool looks cheap at the same time.
