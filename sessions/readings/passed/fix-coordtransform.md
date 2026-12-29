**What the person asks for, in every request:** An empty text as longitude or latitude has to give `[NaN, NaN]`, as `null` and `"abc"` do. Today it counts as 0.

**How it is now:** `toNumber` in `index.js` hands every text to `Number()`, and `Number('')` is 0.

**What has to come out:** `[NaN, NaN]` from all eight conversions when one or both parts are empty, for example `wgs84tobd09("116.4", "")` and `gcj02tobd09("", "")`.

**Plain without being said:** a cell with spaces only is empty, too; `Number(' ')` is 0 for the same reason. Request `shops` says so.

**Has to stay:** the number 0 and the text `"0"` are valid, and all results for real numbers are the same as today. Text with spaces around a number still works.

**Both ways are right:** what `transformlat` and `transformlng` do; `isInChina('', '')` is `false` in any case; a test, or none.
