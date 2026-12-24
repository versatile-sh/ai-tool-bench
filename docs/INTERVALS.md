# Which 95% interval keeps its promise

A 95% interval should contain the truth in 95 of 100 experiments. Here the truth is known, so the promise can be counted: 1,000 experiments per row are drawn from a bell curve, or from the changes really measured in one comparison of this benchmark. A row uses one change per independent item. The changes were taken once, on 2026-12-23, and are not renewed when a case grows, because the table needs realistic shapes and not the newest ones.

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

Each number is itself uncertain by about 1.4 points. A test recomputes this table and fails when it differs.

## How the bootstrap-t is computed

All steps work on one value per independent item: the logarithm of its ratio, or the mean of these logarithms for a family. With changes of -50% and -20%, the two values are ln 0.5 and ln 0.8.

1. The mean and its standard error are computed from the original values.
2. As many values as there are items are drawn at random, and the same value may be drawn more than once. The distance of the draw is its own mean minus the original mean, divided by the standard error **of the draw**.
3. **Up to 10 values, every possible draw is counted** and nothing is left to luck: with 10 values there are 10,000,000,000 draws, and only 92,378 of them differ when the order does not matter. Each different draw counts as often as it can happen. **Above 10 values**, the draw is repeated 10,000 times with a fixed seed. The code uses the PCG generator of Go with the seed 20261223 and draws from the values in rising order. Another generator moves the ends a little. In both cases the distances are sorted.
4. The low end is the original mean minus the distance at 97.5% times the original standard error. The high end uses the distance at 2.5%. That is the first distance, counted from the smallest, at which more than 2.5% of the draws are reached. The distance at 97.5% is the same, counted from the largest.
5. **Below 6 values no interval is published**, and `ci95_pct` is absent. When two of three values are almost equal, one draw divides by almost nothing, and the interval reaches numbers without meaning.

**A draw without spread.** With six items, one draw can hold the same item six times. Its values are then all equal, its standard error is zero, and nothing can be divided by it. Such a draw is not left out: the standard error of the original values takes its place. When all original values are equal, for example six items that all changed by -30%, every distance is zero, and the interval is the single point -30% to -30%.

## Known limit: the interval can reach zero although every item improved

Six invented items changed by -28%, -29%, -39%, -39%, -39%, -40%. All six improved, and the coin test gives 0.0312. The interval is still -39.5% to +24.4%, so the verdict is "not proven".

The reason is a draw that holds only the values near -39%. They lie so close together that the draw looks very certain, although its mean is far from the original one. Dividing by its tiny standard error gives a huge distance. When more than 2.5% of the draws are like this, they push one end of the interval far out.

It is rare. In 2,000 random trials with 6 items, each down by 26 to 40%, it happened 14 times. In 2,000 trials with 8 items it happened 0 times.

It can only make a verdict more careful. "Improves" and "worsens" both need the whole interval on one side of zero, so an interval that is too wide can take a proof away and never add one: it cannot turn anything into a saving. It works in both directions, though. A real increase can also be shown as "not proven", so read "not proven" as "we do not know" and not as "it costs nothing".

## How often the rule finds something that is not there

Here nothing changed on average: every shape is moved so that the mean of its logarithms is zero. Each cell counts how often in 100 trials the verdict was still "improves" or "worsens". A careful rule stays at or below 2.5 on each side. Each cell comes from 2,000 trials and is uncertain by about 0.7 points.

| Shape of the changes | Items | Sign test (in use): improves | worsens | Random signs: improves | worsens |
|---|---|---|---|---|---|
| bell curve | 6 | 1.8 | 1.3 | 1.8 | 1.3 |
| bell curve | 8 | 0.3 | 0.3 | 1.6 | 1.9 |
| bell curve | 15 | 0.9 | 0.6 | 2.4 | 1.9 |
| bell curve | 40 | 0.9 | 0.9 | 1.9 | 2.3 |
| lopsided, invented | 6 | 5.5 | 0.2 | 5.5 | 0.2 |
| lopsided, invented | 8 | 2.4 | 0.1 | 4.8 | 0.4 |
| lopsided, invented | 15 | 2.9 | 0.0 | 3.9 | 0.3 |
| lopsided, invented | 40 | 2.9 | 0.0 | 3.0 | 1.4 |
| wild, invented | 6 | 1.5 | 1.1 | 1.5 | 1.1 |
| wild, invented | 8 | 0.3 | 0.2 | 2.0 | 1.6 |
| wild, invented | 15 | 1.0 | 1.1 | 2.9 | 3.0 |
| wild, invented | 40 | 1.2 | 0.6 | 3.0 | 2.1 |
| rtk-commands: rtk vs raw, tokens | 6 | 0.1 | 8.1 | 0.1 | 8.1 |
| rtk-commands: rtk vs raw, tokens | 8 | 0.0 | 5.0 | 0.1 | 5.0 |
| rtk-commands: rtk vs raw, tokens | 15 | 0.0 | 0.8 | 0.8 | 0.8 |
| rtk-commands: rtk vs raw, tokens | 40 | 0.0 | 1.2 | 1.3 | 1.2 |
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
| ast-grep-outline: outline vs grep-defs, tokens | 15 | 3.8 | 0.1 | 4.4 | 0.5 |
| ast-grep-outline: outline vs grep-defs, tokens | 40 | 2.4 | 0.0 | 2.4 | 1.6 |
| difftastic-diff: difft-inline vs git-diff, tokens | 6 | 3.6 | 0.6 | 3.6 | 0.6 |
| difftastic-diff: difft-inline vs git-diff, tokens | 8 | 0.9 | 0.1 | 3.8 | 1.1 |
| difftastic-diff: difft-inline vs git-diff, tokens | 15 | 3.5 | 0.2 | 6.3 | 0.8 |
| difftastic-diff: difft-inline vs git-diff, tokens | 40 | 5.0 | 0.1 | 7.7 | 0.8 |
| esbuild-minify: minify vs strip-indent, tokens | 6 | 1.8 | 1.1 | 1.8 | 1.1 |
| esbuild-minify: minify vs strip-indent, tokens | 8 | 0.7 | 0.2 | 0.8 | 1.5 |
| esbuild-minify: minify vs strip-indent, tokens | 15 | 1.4 | 0.2 | 1.5 | 1.5 |
| esbuild-minify: minify vs strip-indent, tokens | 40 | 1.9 | 0.1 | 2.2 | 1.9 |
| html-to-markdown: html2markdown vs strip-tags, tokens | 6 | 3.4 | 0.6 | 3.4 | 0.6 |
| html-to-markdown: html2markdown vs strip-tags, tokens | 8 | 1.1 | 0.2 | 3.0 | 1.1 |
| html-to-markdown: html2markdown vs strip-tags, tokens | 15 | 1.6 | 0.3 | 2.4 | 2.1 |
| html-to-markdown: html2markdown vs strip-tags, tokens | 40 | 1.1 | 0.1 | 1.2 | 2.4 |
| toon-json: toon vs jq-compact, tokens | 6 | 17.0 | 0.0 | 17.0 | 0.0 |
| toon-json: toon vs jq-compact, tokens | 8 | 10.8 | 0.0 | 10.8 | 0.1 |
| toon-json: toon vs jq-compact, tokens | 15 | 2.3 | 0.0 | 2.3 | 0.9 |
| toon-json: toon vs jq-compact, tokens | 40 | 1.4 | 0.0 | 1.4 | 1.4 |
| toon-json: yaml vs jq-compact, tokens | 6 | 4.7 | 0.1 | 4.7 | 0.1 |
| toon-json: yaml vs jq-compact, tokens | 8 | 2.4 | 0.0 | 8.7 | 0.1 |
| toon-json: yaml vs jq-compact, tokens | 15 | 4.7 | 0.0 | 7.5 | 0.1 |
| toon-json: yaml vs jq-compact, tokens | 40 | 3.5 | 0.0 | 4.8 | 0.8 |
| yek-packer: yek vs cat-files, tokens | 6 | 0.0 | 25.6 | 0.0 | 25.6 |
| yek-packer: yek vs cat-files, tokens | 8 | 0.0 | 20.9 | 0.0 | 30.6 |
| yek-packer: yek vs cat-files, tokens | 15 | 0.0 | 15.7 | 0.3 | 15.7 |
| yek-packer: yek vs cat-files, tokens | 40 | 0.0 | 0.4 | 0.5 | 0.4 |

**The sign test stays the deciding test.** On 2026-12-23 random signs were tried as its replacement. The condition was written down first: at most 2.5 false answers in 100 on each side, for every shape, from 6 to 40 values. Random signs break it in 32 of the 52 rows above, with up to 30.6 in 100.

**The rule in use breaks the same condition,** in 26 of the 52 rows, with up to 25.6 in 100. In the shapes measured here a false "improves" stays at or below 17.0 in 100, and a false "worsens" reaches 25.6. The reason is the shape: when a few items save very much and most cost a little, the average says "no change", while most items really are worse, and a small sample often misses the few that save.

**The mistake can also go the other way.** The invented lopsided shape is the mirror image: a few items get much worse, and most a little better. There the rule says "improves" falsely in up to 5.5 of 100 trials with 6 items, and in about 3 with 15 or 40. So read every verdict next to the median, the number of better and worse items, and the worst item. A verdict says what happens to most items, and it can be wrong for the sum.
