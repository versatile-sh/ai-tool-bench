# Every comparison in one chart

Each row below is one comparison: what one side changes against another one, and the range that the data leave open. All our tests are in it, the whole jobs and the single texts. The tools do different work, so a row says nothing about any other row.

- **The mark** is the [typical change](STATISTICS.md#how-large-is-the-change). Left of the line is less: fewer tokens, less time or a lower price. The grey words beside the name of a test say what was measured.
- **The bar** is [the range in which we expect the true change](STATISTICS.md#the-interval-how-unsure-is-the-size). Where you see no bar, the range is shorter than the mark. With fewer than six independent examples we draw none.
- **The colour** is the verdict. Green: it saves, and quality held. A green ring: it saves, but quality is not proven or was not measured. A red square: it costs more, or quality got worse, or information is missing. Grey: nothing is proven. [What each word means](STATISTICS.md#what-each-word-of-a-verdict-means).

[`Chart`](../internal/report/chart.go) draws it from [the results](../results), each time when a result changes. [`TestNoMarkOfAChartStandsAtAWrongPlace`](../internal/report/minute_test.go) fails when a mark stands at a wrong place, as [four of them did](CORRECTIONS.md#2026-12-24-four-marks-in-the-chart-of-the-front-page) until 24 December 2026. The same numbers stand as tables on [the front page](../README.md#results).

![Typical change of each comparison with its 95% interval. Left of the line is less.](results-all.svg)
