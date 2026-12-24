# Corrections

Four things that we had published were wrong: a number in the wrong column of the front page, three probabilities in the list of what to call, four marks in a chart, and 18 numbers that say how small a change a test could have seen. No verdict changed by any of them.

## 2026-12-24: a number in the wrong column of the front page

The first table of the front page has a column "Cost". In the row of [`unslop`](../results/skill-unslop.md) it showed -5.4%, and that is not a price. It is the change in the share of [overused words](../sessions/skills/unslop/README.md#how-a-text-is-judged). The price of a job rose by [+5.7%](../results/skill-unslop.json "comparisons[arm=unslop,against=no-skill].metrics.cost in dollars.geomean_change_pct"), and that is proven. So a reader saw a saving where we had proven a loss. [The page about the results](FINDINGS.md) and the page of the test had the right numbers.

The program put the answer to the main question of a test into this column. The main question of this one test is about words. In all others it is the price, so no other row was wrong. Now the column takes the price in every row, and the last column says what the test asked about. [`TestTheColumnCostHoldsThePriceWhateverTheTestAskedAbout`](../internal/report/minute_test.go) fails when the column shows another measure.

[The second program](../recount/README.md), which computes our numbers again, had called -5.4% right. We had written this table into both programs in one change, so the same mistake stood in both. We found it when we read the page like a stranger. Now the second program compares the price, the reasoning and the time of each row with the result file, whose numbers it computes again. [`TestTheColumnCostHoldsThePriceOfAWholeJob`](../recount/internal/audit/audit_test.go) holds it to that.

| Row | Column | Old | New |
|---|---|---|---|
| unslop vs no-skill | Cost | -5.4% (-54.2% to +27.6%) | +5.7% (+3.8% to +7.8%) |

## 2026-12-24: three probabilities in the list of what to call

Three probabilities in [`results/best.json`](../results/best.json) were 0.0001 too high. The list corrects 35 questions together, the strongest proof first. 18 of them were left when the turn came to two proofs of 2/128 each:

```calc
18 * 2 / 128 = 0.28125
```

That is exactly in the middle between two numbers with four decimals. [Our rule](EXACT-RULES.md#two-kinds-of-cases) takes the even digit there, and the program behind the list had rounded up. The third probability is that of a weaker proof, and [a weaker proof never gets a smaller number](EXACT-RULES.md#which-questions-holm-corrects-together). [The second program](../recount/README.md) found the mistake, and our own tests had not. Now [`TestAProbabilityExactlyInTheMiddleGetsTheEvenDigit`](../internal/choice/choice_test.go) fails when it comes back.

| Case | Side | Old | New |
|---|---|---|---|
| [html-to-markdown](../results/html-to-markdown.md) | html2markdown | 0.2813 | [0.2812](../results/best.json "choices[test=html-to-markdown,side=html2markdown].corrected_p") |
| [html-to-markdown](../results/html-to-markdown.md) | strip-tags | 0.2813 | [0.2812](../results/best.json "plain[test=html-to-markdown,side=strip-tags].corrected_p") |
| [difftastic-diff](../results/difftastic-diff.md) | difft-inline | 0.2813 | [0.2812](../results/best.json "choices[test=difftastic-diff,side=difft-inline].corrected_p") |

## 2026-12-24: four marks in the chart of the front page

The chart ended at +20% and drew every larger change at that edge. So four marks stood at the wrong place, and longer bars were cut there. The numbers printed beside the marks were right, and no table came from the chart. Now the axis reaches as far as the data, and [`TestNoMarkOfAChartStandsAtAWrongPlace`](../internal/report/minute_test.go) fails when a mark stands elsewhere. The chart is [on a page of its own](CHART.md) now.

| Case | Comparison | Drawn at | The change |
|---|---|---|---|
| [difftastic-diff](../results/difftastic-diff.md) | difft-default vs git-diff | +20% | [+27.0%](../results/difftastic-diff.json "comparisons[arm=difft-default,against=git-diff].metrics.tokens.geomean_change_pct") |
| [difftastic-diff](../results/difftastic-diff.md) | difft-inline vs git-diff-u0 | +20% | [+52.3%](../results/difftastic-diff.json "comparisons[arm=difft-inline,against=git-diff-u0].metrics.tokens.geomean_change_pct") |
| [html-to-markdown](../results/html-to-markdown.md) | html2markdown vs strip-tags | +20% | [+84.1%](../results/html-to-markdown.json "comparisons[arm=html2markdown,against=strip-tags].metrics.tokens.geomean_change_pct") |
| [toon-json](../results/toon-json.md) | yaml vs jq-compact | +20% | [+34.9%](../results/toon-json.json "comparisons[arm=yaml,against=jq-compact].metrics.tokens.geomean_change_pct") |

## 2026-12-24: the smallest change that a test could have seen

Each result page names the smallest real change that a test like this one proves in 80 of 100 repeats (`visible_pct`). [The rule](EXACT-RULES.md#the-smallest-change-that-a-test-could-have-seen) ignored that a case asks several questions at once, which makes each proof harder, so 18 of the 29 published numbers promised too much. No verdict changed, because this number decides none.

| Case | Comparison | Questions asked at once | Old | New |
|---|---|---|---|---|
| [calibration](../results/calibration.md) | jq-compact vs raw | 3 | -17.7% | -21.9% |
| [calibration](../results/calibration.md) | cut-400 vs raw | 3 | -70.4% | -80.5% |
| [difftastic-diff](../results/difftastic-diff.md) | difft-inline vs git-diff-u0 | 3 | -17.1% | -17.4% |
| [difftastic-diff](../results/difftastic-diff.md) | difft-default vs git-diff | 3 | -15.1% | -16.7% |
| [esbuild-minify](../results/esbuild-minify.md) | minify vs raw | 3 | -35.9% | -36.8% |
| [esbuild-minify](../results/esbuild-minify.md) | minify-whitespace vs raw | 3 | -33.4% | -35.4% |
| [rtk-commands](../results/rtk-commands.md) | rtk vs raw | 3 | -35.8% | -42.1% |
| [rtk-commands](../results/rtk-commands.md) | expert-flags vs raw | 3 | -19.4% | -23.3% |
| [rtk-commands](../results/rtk-commands.md) | rtk vs expert-flags | 3 | -37.0% | -43.4% |
| [rtk-scale](../results/rtk-scale.md) | rtk vs raw | 3 | -82.3% | -91.9% |
| [rtk-scale](../results/rtk-scale.md) | expert-flags vs raw | 3 | -23.9% | -32.7% |
| [rtk-scale](../results/rtk-scale.md) | rtk vs expert-flags | 3 | -83.5% | -92.7% |
| [toon-json](../results/toon-json.md) | toon vs raw | 5 | -37.7% | -50.2% |
| [toon-json](../results/toon-json.md) | toon vs jq-compact | 5 | -41.3% | -41.5% |
| [toon-json](../results/toon-json.md) | jq-compact vs raw | 5 | -19.9% | -23.2% |
| [toon-json](../results/toon-json.md) | yaml vs raw | 5 | -33.1% | -33.6% |
| [yek-packer](../results/yek-packer.md) | yek vs cat-files | 2 | -1.7% | -2.0% |
| [yek-packer](../results/yek-packer.md) | yek vs cat-squeeze | 2 | -1.7% | -2.0% |
