# How often our rules are right

Our rules are not always right, and this page counts how often they fail. The 95% range that we use held the truth in 88 to 98 of 100 experiments, and the two other ranges that we tried fell further short at their worst. With few examples, a verdict said "cheaper" or "dearer" in up to 25 of 100 tests although the average had not moved, because most of the examples had.

**On this page:** [which range keeps its promise](#which-95-range-keeps-its-promise) · [when the range is too wide](#known-limit-the-interval-can-reach-zero-although-every-item-improved) · [what the rule finds that is not there](#how-often-the-rule-finds-something-that-is-not-there) · [recordings of whole jobs](#recordings-in-pairs-how-often-the-rules-are-right)

## Which 95% range keeps its promise

A 95% interval, as statisticians call such a range, should contain the truth in 95 of 100 experiments. Here the truth is known, so the promise can be counted: 1,000 experiments per row are drawn from a bell curve, or from the changes really measured in one comparison of this benchmark. A row uses one change per independent item. The changes were taken once, on 2026-12-23, and are not renewed when a case grows, because the table needs realistic shapes and not the newest ones.

- **Plain redraw** draws the items again 1,000 times and keeps the middle 95% of the averages. This benchmark used it first.
- **t interval** is the textbook formula on the logarithms of the ratios.
- **Bootstrap-t** draws the items again and also measures how uncertain each draw is. This benchmark uses it.

| Shape of the changes | Items | Plain redraw | t interval | Bootstrap-t |
|---|---|---|---|---|
| bell curve | 6 | 83.9% | 94.3% | 93.7% |
| bell curve | 10 | 89.1% | 94.2% | 94.3% |
| bell curve | 12 | 91.7% | 95.0% | 94.7% |
| bell curve | 20 | 92.6% | 94.5% | 94.8% |
| bell curve | 39 | 93.2% | 94.9% | 94.4% |
| rtk-commands: rtk vs raw, tokens | 20 | 92.5% | 93.7% | 98.2% |
| rtk-scale: rtk vs raw, tokens | 15 | 92.2% | 94.1% | 98.1% |
| rtk-test-output: rtk vs raw, tokens | 30 | 87.2% | 88.8% | 88.1% |
| ast-grep-outline: outline vs grep-defs, tokens | 16 | 89.6% | 91.1% | 94.9% |
| difftastic-diff: difft-inline vs git-diff, tokens | 40 | 90.1% | 92.4% | 90.6% |
| esbuild-minify: minify vs strip-indent, tokens | 9 | 88.8% | 93.7% | 98.4% |
| html-to-markdown: html2markdown vs strip-tags, tokens | 7 | 85.6% | 94.1% | 92.1% |
| toon-json: toon vs jq-compact, tokens | 16 | 92.1% | 93.7% | 96.8% |
| toon-json: yaml vs jq-compact, tokens | 16 | 85.1% | 86.7% | 90.7% |
| yek-packer: yek vs cat-files, tokens | 17 | 87.8% | 88.6% | 87.9% |

No method reaches 95% in every row. The bootstrap-t falls short the least: its lowest row is 87.9%, against 83.9% for the plain redraw and 86.7% for the t interval, so it is the one in use. The price is an interval that is sometimes wider than needed (the rows near 98%). Where a few items change enormously and most change little, the real uncertainty is still larger than any of these intervals shows. A verdict therefore also needs the coin test, which does not depend on the shape.

Each number is itself uncertain by about 1.4 points. The test [`TestTheIntervalComparisonIsUpToDate`](../internal/stats/coverage_test.go) computes this table again and fails when it differs.

[How the bootstrap-t is computed](EXACT-RULES.md#the-range), step by step, stands with the exact rules.

## Known limit: the interval can reach zero although every item improved

Six invented items changed by -28%, -29%, -39%, -39%, -39%, -40%. All six improved, and the coin test gives 0.0312. The interval is still -39.5% to +24.4%, so the verdict is "not proven".

The reason is a draw that holds only the values near -39%. They lie so close together that the draw looks very certain, although its mean is far from the original one. Dividing by its tiny standard error gives a huge distance. When more than 2.5% of the draws are like this, they push one end of the interval far out.

It is rare. In 2,000 random trials with 6 items, each down by 26 to 40%, it happened 14 times. In 2,000 trials with 8 items it happened 0 times.

It can only make a verdict more careful. "Improves" and "worsens" both need the whole interval on one side of zero, so an interval that is too wide can take a proof away and never add one: it cannot turn anything into a saving. It works in both directions, though. A real increase can also be shown as "not proven", so read "not proven" as "we do not know" and not as "it costs nothing".

## How often the rule finds something that is not there

Here nothing changed on average: every shape is moved so that the mean of its logarithms is zero. Each cell counts how often in 100 trials the verdict was still "improves" or "worsens". A careful rule stays at or below 2.5 on each side. Each cell comes from 2,000 trials ([`falseAnswers`](../internal/stats/coverage_test.go)) and is uncertain by about 0.7 points.

| Shape of the changes | Items | Sign test (in use): improves | worsens | Random signs: improves | worsens |
|---|---|---|---|---|---|
| bell curve | 6 | 1.8 | 1.3 | 1.8 | 1.3 |
| bell curve | 8 | 0.3 | 0.3 | 1.6 | 1.9 |
| bell curve | 15 | 0.9 | 0.6 | 2.3 | 1.9 |
| bell curve | 40 | 0.9 | 0.9 | 1.9 | 2.2 |
| lopsided, invented | 6 | 5.5 | 0.2 | 5.5 | 0.2 |
| lopsided, invented | 8 | 2.4 | 0.1 | 4.8 | 0.4 |
| lopsided, invented | 15 | 2.9 | 0.0 | 3.9 | 0.3 |
| lopsided, invented | 40 | 2.8 | 0.0 | 3.0 | 1.4 |
| wild, invented | 6 | 1.5 | 1.1 | 1.5 | 1.1 |
| wild, invented | 8 | 0.3 | 0.2 | 2.0 | 1.6 |
| wild, invented | 15 | 1.0 | 1.1 | 2.9 | 3.0 |
| wild, invented | 40 | 1.2 | 0.6 | 3.0 | 2.1 |
| rtk-commands: rtk vs raw, tokens | 6 | 0.1 | 8.1 | 0.1 | 8.1 |
| rtk-commands: rtk vs raw, tokens | 8 | 0.0 | 5.0 | 0.1 | 5.0 |
| rtk-commands: rtk vs raw, tokens | 15 | 0.0 | 0.8 | 0.8 | 0.8 |
| rtk-commands: rtk vs raw, tokens | 40 | 0.0 | 1.1 | 1.3 | 1.1 |
| rtk-scale: rtk vs raw, tokens | 6 | 0.2 | 9.0 | 0.2 | 9.0 |
| rtk-scale: rtk vs raw, tokens | 8 | 0.1 | 4.1 | 0.6 | 4.5 |
| rtk-scale: rtk vs raw, tokens | 15 | 0.1 | 1.1 | 0.8 | 1.1 |
| rtk-scale: rtk vs raw, tokens | 40 | 0.0 | 0.9 | 1.4 | 0.9 |
| rtk-test-output: rtk vs raw, tokens | 6 | 0.1 | 6.5 | 0.1 | 6.5 |
| rtk-test-output: rtk vs raw, tokens | 8 | 0.0 | 3.8 | 0.2 | 5.2 |
| rtk-test-output: rtk vs raw, tokens | 15 | 0.1 | 5.7 | 0.2 | 6.2 |
| rtk-test-output: rtk vs raw, tokens | 40 | 0.0 | 5.3 | 0.3 | 6.0 |
| ast-grep-outline: outline vs grep-defs, tokens | 6 | 8.3 | 0.0 | 8.3 | 0.0 |
| ast-grep-outline: outline vs grep-defs, tokens | 8 | 4.7 | 0.0 | 8.7 | 0.1 |
| ast-grep-outline: outline vs grep-defs, tokens | 15 | 3.7 | 0.1 | 4.3 | 0.5 |
| ast-grep-outline: outline vs grep-defs, tokens | 40 | 2.4 | 0.0 | 2.4 | 1.6 |
| difftastic-diff: difft-inline vs git-diff, tokens | 6 | 3.6 | 0.6 | 3.6 | 0.6 |
| difftastic-diff: difft-inline vs git-diff, tokens | 8 | 0.9 | 0.1 | 3.7 | 1.1 |
| difftastic-diff: difft-inline vs git-diff, tokens | 15 | 3.5 | 0.2 | 6.2 | 0.8 |
| difftastic-diff: difft-inline vs git-diff, tokens | 40 | 4.8 | 0.1 | 7.4 | 0.8 |
| esbuild-minify: minify vs strip-indent, tokens | 6 | 1.8 | 1.1 | 1.8 | 1.1 |
| esbuild-minify: minify vs strip-indent, tokens | 8 | 0.7 | 0.2 | 0.8 | 1.5 |
| esbuild-minify: minify vs strip-indent, tokens | 15 | 1.4 | 0.2 | 1.4 | 1.5 |
| esbuild-minify: minify vs strip-indent, tokens | 40 | 1.9 | 0.1 | 2.2 | 1.9 |
| html-to-markdown: html2markdown vs strip-tags, tokens | 6 | 3.4 | 0.6 | 3.4 | 0.6 |
| html-to-markdown: html2markdown vs strip-tags, tokens | 8 | 1.1 | 0.2 | 3.0 | 1.1 |
| html-to-markdown: html2markdown vs strip-tags, tokens | 15 | 1.6 | 0.3 | 2.4 | 2.1 |
| html-to-markdown: html2markdown vs strip-tags, tokens | 40 | 1.0 | 0.1 | 1.2 | 2.4 |
| toon-json: toon vs jq-compact, tokens | 6 | 17.0 | 0.0 | 17.0 | 0.0 |
| toon-json: toon vs jq-compact, tokens | 8 | 10.8 | 0.0 | 10.8 | 0.1 |
| toon-json: toon vs jq-compact, tokens | 15 | 2.3 | 0.0 | 2.3 | 0.9 |
| toon-json: toon vs jq-compact, tokens | 40 | 1.3 | 0.0 | 1.3 | 1.4 |
| toon-json: yaml vs jq-compact, tokens | 6 | 4.7 | 0.1 | 4.7 | 0.1 |
| toon-json: yaml vs jq-compact, tokens | 8 | 2.4 | 0.0 | 8.4 | 0.1 |
| toon-json: yaml vs jq-compact, tokens | 15 | 4.7 | 0.0 | 7.5 | 0.1 |
| toon-json: yaml vs jq-compact, tokens | 40 | 3.5 | 0.0 | 4.5 | 0.8 |
| yek-packer: yek vs cat-files, tokens | 6 | 0.0 | 24.9 | 0.0 | 24.9 |
| yek-packer: yek vs cat-files, tokens | 8 | 0.0 | 20.6 | 0.0 | 28.8 |
| yek-packer: yek vs cat-files, tokens | 15 | 0.0 | 15.6 | 0.3 | 15.7 |
| yek-packer: yek vs cat-files, tokens | 40 | 0.0 | 0.4 | 0.5 | 0.4 |

**The sign test stays the deciding test.** On 2026-12-23 random signs were tried as its replacement. The condition was written down first: at most 2.5 false answers in 100 on each side, for every shape, from 6 to 40 values. Random signs break it in 32 of the 52 rows above, with up to 28.8 in 100.

**The rule in use breaks the same condition,** in 26 of the 52 rows, with up to 24.9 in 100. In the shapes measured here a false "improves" stays at or below 17.0 in 100, and a false "worsens" reaches 24.9. The reason is the shape: when a few items save very much and most cost a little, the average says "no change", while most items really are worse, and a small sample often misses the few that save.

**The mistake can also go the other way.** The invented lopsided shape is the mirror image: a few items get much worse, and most a little better. There the rule says "improves" falsely in up to 5.5 of 100 trials with 6 items, and in about 3 with 15 or 40. So read every verdict next to the median, the number of better and worse items, and the worst item. A verdict says what happens to most items, and it can be wrong for the sum.

<!-- pairs:start -->
## Recordings in pairs: how often the rules are right

Every recording of this chapter is invented. So the truth is known, and every answer of the rules can be checked. The tables were computed on 2026-12-24, when the results of some recordings had been opened. They use none of them, and [the row of each rule](CHANGES.md) says what was known when we wrote it.

[This code](../internal/stats/pairs_simulation_test.go) writes the text and the tables, and it keeps [the count behind every number](../internal/stats/testdata/simulated.json). The check of this repository compares the page with these counts and simulates every tenth cell of each table again. Each of its numbers must come out the same to a tenth of a point. This command simulates all of them and writes the page. With `-resume` behind it, an interrupted run goes on:

```sh
go test -tags simulation -run TestTheRulesForPairs -timeout 4h ./internal/stats -args -update # long: it simulates for hours and writes this page again
```

A pair is one run with the tool and one without it, for the same job in the same words. The first part is published while the recording goes on. The size at the end is fixed before the first run. These sizes are in use. The one with 11 projects is html-to-markdown, which was planned with 13 and lost two jobs:

| Projects | Jobs | Pairs in the first part | Pairs at the end |
|---|---|---|---|
| 16 | 41 | 41 | 144 |
| 15 | 67 | 67 | 134 |
| 13 | 13 | 65 | 130 |
| 13 | 13 | 52 | 130 |
| 11 | 11 | 55 | 110 |

**What is assumed.** Every project has its own share of right answers, drawn around the common one, and every job its own around that of its project. Two runs in one project resemble each other by 0.15, and two runs of one job by a further 0.20 (0 is not at all, 1 is always the same answer). For the price there are two worlds:

- **Alike and steady.** The effect of the tool differs by 5% from project to project, and again by 5% from job to job. Two equal runs differ by 15%.
- **Different and unsteady.** The same with 15%, 15% and 35%.

We chose these strengths before any recording could show them. If the real ones are larger, every answer below is less certain than it says. So the page of each recording computes from its own spread the smallest change that it could have seen, and does not use these tables.

Each number about right answers comes from 10,000 invented recordings and is uncertain by at most 1.0 point, and by 0.3 points near 2. The tables of real savings use 4,000 recordings (at most 1.6 points), the one of amounts with zeros too (0.7 points near 5), and the one of the shapes 20,000 (0.2 points near 2).

### How many projects have to agree

The coin test counts projects and nothing else, so it has few steps. The table shows how many projects must have become cheaper. A project that changed by less than 1% does not count. It is as if the recording had one project less.

| Projects | One main question | Each of two | Each of three | Each of nine other questions |
|---|---|---|---|---|
| 6 | not possible | not possible | not possible | not possible |
| 7 | 7 | not possible | not possible | not possible |
| 8 | 8 | 8 | 8 | not possible |
| 9 | 9 | 9 | 9 | 9 |
| 10 | 9 | 10 | 10 | 10 |
| 11 | 10 | 10 | 11 | 11 |
| 12 | 11 | 11 | 11 | 12 |
| 13 | 11 | 12 | 12 | 12 |
| 14 | 12 | 13 | 13 | 13 |
| 15 | 13 | 13 | 13 | 14 |
| 16 | 13 | 14 | 14 | 14 |

The first part and the end use the same limits for the main questions, 2.5% each. A case asks [ten questions at most](STATISTICS.md#several-questions-the-correction-of-holm). The other nine wait for the end and share 5%. With several questions the table shows the hardest step of [the correction](EXACT-RULES.md#which-questions-holm-corrects-together): the later steps need fewer projects.

### How often a real saving is proven

In these recordings the tool really makes every job cheaper, on average by the share above the column. The numbers say in how many of 100 recordings the whole rule proves it.

One main question:

| Recording | Alike and steady: 10% | 20% | 30% | Different and unsteady: 10% | 20% | 30% |
|---|---|---|---|---|---|---|
| 16 projects, 41 jobs, 144 pairs | 85 | 100 | 100 | 12 | 62 | 97 |
| its first part, 41 pairs | 39 | 98 | 100 | 6 | 30 | 72 |
| 15 projects, 67 jobs, 134 pairs | 79 | 100 | 100 | 10 | 55 | 95 |
| its first part, 67 pairs | 56 | 100 | 100 | 6 | 36 | 80 |
| 13 projects, 13 jobs, 130 pairs | 68 | 100 | 100 | 9 | 44 | 88 |
| its first part, 65 pairs | 48 | 99 | 100 | 6 | 34 | 75 |
| its first part, 52 pairs | 42 | 98 | 100 | 6 | 28 | 70 |
| 11 projects, 11 jobs, 110 pairs | 57 | 99 | 100 | 6 | 33 | 76 |
| its first part, 55 pairs | 40 | 97 | 100 | 5 | 23 | 60 |

Three main questions, the hardest step of the correction:

| Recording | Alike and steady: 10% | 20% | 30% | Different and unsteady: 10% | 20% | 30% |
|---|---|---|---|---|---|---|
| 16 projects, 41 jobs, 144 pairs | 73 | 100 | 100 | 6 | 45 | 91 |
| its first part, 41 pairs | 26 | 94 | 100 | 3 | 18 | 54 |
| 15 projects, 67 jobs, 134 pairs | 67 | 100 | 100 | 7 | 47 | 92 |
| its first part, 67 pairs | 42 | 99 | 100 | 4 | 29 | 75 |
| 13 projects, 13 jobs, 130 pairs | 48 | 100 | 100 | 4 | 25 | 71 |
| its first part, 65 pairs | 30 | 96 | 100 | 2 | 17 | 52 |
| its first part, 52 pairs | 25 | 93 | 100 | 2 | 13 | 47 |
| 11 projects, 11 jobs, 110 pairs | 23 | 91 | 100 | 1 | 10 | 38 |
| its first part, 55 pairs | 14 | 76 | 98 | 1 | 6 | 25 |

**A saving of 10% stays mostly unproven** unless projects are alike and runs are steady. "Not proven" then says nothing about it. The two worlds are the ends. In between, the first recording of the table proves a saving of 20% in 90 of 100 when only the runs are unsteady, and in 85 when only the projects are different.

### How often "quality held" is said

"Held" means that a loss of 10 points or more is excluded. Here nothing is lost, so "held" is right and should be frequent:

| Recording | 95% right | 90% right | 80% right |
|---|---|---|---|
| 10 projects, 10 jobs, 50 pairs | 55 | 39 | 23 |
| 50 projects, 50 jobs, 50 pairs | 51 | 42 | 30 |
| 16 projects, 41 jobs, 144 pairs | 95 | 84 | 62 |
| 15 projects, 67 jobs, 134 pairs | 94 | 82 | 59 |
| 13 projects, 13 jobs, 130 pairs | 93 | 80 | 59 |
| 11 projects, 11 jobs, 110 pairs | 90 | 74 | 50 |

**50 pairs are not enough.** With 90% right answers they say "held" in at most 42 of 100 recordings. The sizes in use say it in 74 to 84. When only 80% of the answers are right, even they say it in only 50 to 62.

Here something is lost. Each cell is the highest of the three shares of right answers:

| Recording | Every job loses 5 points | Every job loses 10 points | One kind of job in ten always fails | One kind of project in ten always fails |
|---|---|---|---|---|
| 10 projects, 10 jobs, 50 pairs | 8.7 | 1.2 | 17.7 | 17.7 |
| 50 projects, 50 jobs, 50 pairs | 11.8 | 2.4 | 2.5 | 2.5 |
| 16 projects, 41 jobs, 144 pairs | 30.6 | 1.5 | 4.8 | 15.9 |
| 15 projects, 67 jobs, 134 pairs | 28.9 | 1.4 | 3.6 | 18.4 |
| 13 projects, 13 jobs, 130 pairs | 28.0 | 1.3 | 21.9 | 22.6 |
| 11 projects, 11 jobs, 110 pairs | 24.6 | 1.3 | 27.2 | 26.8 |

In the first column "held" is no error, because it does not say "no loss". A reader must not take it for that: the sizes in use say it there in up to 30.6 of 100 recordings. In the other columns 10 points are lost on average, so "held" is wrong for jobs in general, and 2.5 of 100 is the most that we allow. When every job loses the same, the rule keeps that. When the loss sits in one kind of job or project, it does not: "held" is then said in up to 27.2 of 100 recordings.

**No test sees what is not there.** When a tool fails in one kind of project out of ten, many recordings hold no project of that kind. So a page says "held on these jobs" and names their number. It says "held" without these words only from 35 separate projects on, where 2.5% of recordings hold none of the kind. For its own jobs the answer is right: in at most 0.8 of 100 recordings of the sizes in use, "held" was said although these same jobs had really lost 10 points or more.

### The first part, and stopping early

All numbers are errors in 100 recordings, with 90% right answers. In the first two columns every job loses 10 points. In the others nothing is lost, and the price is the same on average. A saving is counted here with the coin test alone, as the only main question. That is the least strict case.

| Recording | "Held", said only at the end (in use) | "Held", if the first part could say it too | "Worse" at either look (in use) | "Saves" at either look (in use) | "Saves", when a bad first part ends the recording | "Saves", when a good one ends it |
|---|---|---|---|---|---|---|
| 16 projects, 41 jobs, 41 then 144 pairs | 1.2 | 2.6 | 0.5 | 2.0 | 2.0 | 1.1 |
| 15 projects, 67 jobs, 67 then 134 pairs | 1.6 | 3.1 | 0.7 | 0.7 | 0.7 | 0.4 |
| 13 projects, 13 jobs, 65 then 130 pairs | 1.3 | 2.3 | 0.5 | 1.9 | 1.9 | 1.0 |
| 13 projects, 13 jobs, 52 then 130 pairs | 1.2 | 2.6 | 0.3 | 2.0 | 2.0 | 1.0 |
| 11 projects, 11 jobs, 55 then 110 pairs | 1.3 | 2.2 | 0.3 | 1.0 | 1.0 | 0.6 |

**"Held" waits for the end, and "worse" does not.** If both looks could say "held", it would be wrong in up to 3.1 of 100 recordings, which is more than the 2.5 that we allow. A loss may be named after the first part, with a limit of 2.5% at each look.

**Stopping early makes no false claim, but it bends what is shown.** Suppose that a tool without any effect on the price is stopped because its first part looked more than 5% dearer. In the first recording of the table, the change that stays on the page is then +11.4% on average, and its range misses the truth in 8 of 100 cases instead of about 5. Quality bends too. When every job loses 10 points, "held" is said for 1.2 of 100 tools that started, and for 6.9 of 100 that went on because their first part showed no loss. So a stopped tool stays on the page as a first part.

### When the first part and the end disagree

[The last look decides](EXACT-RULES.md#when-the-two-looks-disagree). This table counts what that does. Each recording has 13 projects with one job each, 52 pairs in the first part and 130 at the end. The price is its only main question, and the whole rule judges it, in both directions. The numbers say how many of 100 recordings prove a change. We made this table on 2026-12-24, after the two looks at `comby` had disagreed, and 15% is close to the change that we had seen there.

| What really changes | Proven by the first part | Proven at the end | Proven by one of the two or by both | Proven by the first part and not at the end |
|---|---|---|---|---|
| nothing, alike and steady | 0.9 | 0.9 | 1.7 | 0.8 |
| nothing, different and unsteady | 1.1 | 1.1 | 2.0 | 0.9 |
| every job costs 15% more, alike and steady | 68.5 | 90.5 | 93.1 | 2.5 |
| every job costs 15% more, different and unsteady | 10.2 | 15.5 | 20.0 | 4.5 |

**A proof that goes away says neither yes nor no.** Over all sizes in use, the end takes back 81 of 100 false proofs of a first part. It takes back real ones too: 3 of 100 when projects are alike and runs are steady, and 42 of 100 when they are not. In that second world even the end proves a rise of 15% in at most 23 of 100 recordings.

**A proof of either look could stand as well.** Such a rule would keep the promise of 5 in 100: over all sizes it proves a change that is not there in up to 2.0 of 100 recordings, and the end alone does so in up to 1.1. It would also find up to 4.8 more real rises of 15% in 100 recordings. We chose the end alone, and [the rule](EXACT-RULES.md#when-the-two-looks-disagree) says why.

### Which test holds for amounts with many zeros and ties

Here nothing changes on average. Each cell says in how many of 100 recordings a test still finds a change, in either direction, at a limit of 5%. A test that holds stays at or below 5. All recordings have the first size of the table above.

| Amount | Signed ranks over all pairs | Mann-Whitney over all runs | Signed ranks over jobs | Random signs over projects | Signed ranks over projects | **Coin test over projects** | **The whole rule** |
|---|---|---|---|---|---|---|---|
| time or tokens, the same everywhere | 4.8 | 0.1 | 4.7 | 4.8 | 4.2 | 2.2 | 1.1 |
| time or tokens, another effect in each project | 20.6 | 5.8 | 13.0 | 4.8 | 4.3 | 2.1 | 0.9 |
| calls, many ties | 4.7 | 1.1 | 4.8 | 4.5 | 3.9 | 2.1 | 1.0 |
| calls, another effect in each project | 22.9 | 13.1 | 13.2 | 5.3 | 4.5 | 2.0 | 1.4 |
| reasoning calls, half are zero | 5.4 | 3.5 | 5.4 | 5.0 | 4.8 | 2.5 | 1.4 |
| reasoning calls, half are zero, another effect in each project | 14.9 | 12.1 | 9.1 | 4.8 | 4.8 | 2.2 | 1.1 |
| rare, nine of ten are zero | 3.4 | 4.4 | 4.2 | 4.0 | 4.1 | 2.4 | 1.0 |

**Every test that counts runs or jobs as separate proof fails as soon as the tool acts differently in each project.** The tests over projects hold within the error of this table, with zeros and ties too. They count every way in which the sides could have been exchanged, so equal values and zeros are part of the count and not an exception to it. The coin test decides. The interval and the signed ranks can only take a proof away. When more than half of the jobs have zero on both sides, [the whole rule gives no verdict at all](EXACT-RULES.md#when-most-jobs-have-none).

**Mann-Whitney errs in both directions here,** because it forgets which runs belong together. In the first row it finds 0.1 where luck alone should give 5, so it is nearly blind for real changes as well. When the calls change differently in each project, it finds 13.1. So [this program refuses it for runs in pairs](STATISTICS.md#why-we-do-not-use-mann-whitney-for-pairs).

### What the coin test does not say

The coin test answers "do most projects get cheaper?". That is not the same as "does the price fall on average?". Here the average does not change at all. But the changes have the shapes that we once measured in texts, and some of them are lopsided: many small changes on one side and a few large ones on the other. The numbers say in how many of 100 recordings the whole rule still says "cheaper" or "dearer", as the only main question.

| Shape of the changes | 13 projects, one job each: cheaper | dearer | 16 projects, three jobs each: cheaper | dearer |
|---|---|---|---|---|
| bell curve | 0.5 | 0.5 | 0.5 | 0.5 |
| lopsided, invented | 2.3 | 0.1 | 1.2 | 0.1 |
| wild, invented | 0.5 | 0.5 | 0.5 | 0.6 |
| rtk-commands: rtk vs raw, tokens | 0.0 | 1.0 | 0.2 | 0.6 |
| rtk-scale: rtk vs raw, tokens | 0.0 | 0.6 | 0.4 | 0.8 |
| rtk-test-output: rtk vs raw, tokens | 0.1 | 2.3 | 0.1 | 1.9 |
| ast-grep-outline: outline vs grep-defs, tokens | 4.4 | 0.0 | 1.1 | 0.2 |
| difftastic-diff: difft-inline vs git-diff, tokens | 2.1 | 0.1 | 1.5 | 0.1 |
| esbuild-minify: minify vs strip-indent, tokens | 0.5 | 0.3 | 0.5 | 0.4 |
| html-to-markdown: html2markdown vs strip-tags, tokens | 0.4 | 0.5 | 0.5 | 0.5 |
| toon-json: toon vs jq-compact, tokens | 4.2 | 0.0 | 0.6 | 0.5 |
| toon-json: yaml vs jq-compact, tokens | 4.0 | 0.0 | 2.1 | 0.0 |
| yek-packer: yek vs cat-files, tokens | 0.0 | 0.0 | 0.7 | 0.0 |

With a limit of 2.5% for both directions, 1.25 would be the most for each if every shape were even. "Cheaper" comes up to 4.4 times and "dearer" up to 2.3 times. In those recordings most projects really did become cheaper or dearer. So the page says "in most of the examples that changed", never "on average", and puts the average and its range beside it. If the signed ranks decided in place of the coin test, the highest numbers would be 6.6 and 2.7. Where these errors are frequent, several jobs in each project make them rarer, because the average of several changes is more even than one change.
