**Must be in the answer to every request:** 5400 or 5401 points. Both are fine, because the page says "above this value".

**Also true** (the page of the decimation plugin):

- `threshold` is 6 times the width of the canvas by default, and 6 x 900 = 5400. It counts the points in the range that the axis shows.
- `samples` is another option: how many points are left. By default it is the width of the canvas, so 900. Only `lttb` uses it.
- The plugin also needs `parsing: false`, an X axis of the type `linear` or `time`, and `indexAxis: 'x'`, and it is off by default.
- Each line of the chart is looked at alone. The threshold is the same for both algorithms.
- The original page has 4 times the width.
