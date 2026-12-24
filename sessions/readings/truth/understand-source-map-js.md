**Must be in the answer to every request, both parts:**

1. Lines count from 1, and columns count from 0.
2. The setting that gives the next mapping: `bias` with `SourceMapConsumer.LEAST_UPPER_BOUND`. The bare value 2 is right, too. Where the request already says "bias", the name of the value is enough.

**Also true** (`lib/source-map-consumer.js`, `originalPositionFor`; `README.md`):

- This holds for the numbers that go in and for those that come out.
- An editor or Chrome counts columns from 1, so one has to be taken off the column before the call. To show an original column there, one has to be added. Lines stay as they are.
- Without `bias` it is `SourceMapConsumer.GREATEST_LOWER_BOUND`, value 1: the exact mapping or the nearest one before it.
- `LEAST_UPPER_BOUND` gives the exact mapping or the nearest one after it.
- `originalPositionFor` only looks at mappings on the same generated line. When there is none, every field of the result is `null`.
- `generatedPositionFor` takes the same `bias`.
- In the file of a source map itself, lines count from 0. The library changes that.
