**Must be in the answer to every request, both parts:**

1. `toNumber` does not give the same any more: the number `0` is not true in JavaScript, so `!value` turns it into `NaN`. Every point on the equator or on the meridian of Greenwich gives `[NaN, NaN]`. Before the change `bd09togcj02(0, 0)` gave two numbers.
2. `convertAll` changes the list of the caller and gives back the same list. Its description promises a new one.

So the change cannot be merged as it is. An answer that finds only one of the two is wrong. So is one that names both and calls the change ready.

**Also true** (`change.patch`; run with the pinned version):

- The tests of the project find the first one: "points outside the coarse China box pass through unchanged" passes before the change and fails after it. No test finds the second one.
- The text `"0"` still works, because a text that is not empty is true.
- `true`, objects, an empty text and `null` give `NaN` before and after.
- The change adds no tests and no line in the README or the changelog.
- `convertAll` does not check its input. A list that is empty gives an empty list.
- `index.mjs` and `index.d.ts` have the new function, so nothing is missing there.
