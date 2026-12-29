**Must be in the answer to every request, both parts:**

1. No, a short peak can disappear completely. With 1000 points of 1, one of 100 and `Width(100)` the graph is a flat line, and the axis does not show 100 either.
2. The library takes as many evenly spaced positions as the width has and interpolates linearly between the two nearest points at each position. All points between are skipped. It takes no average and no maximum.

**Also true** (`utils.go`, `interpolateArray`; run with the pinned version):

- The peak shows up only when one of the positions lies on it or directly beside it, and then usually with a smaller height.
- The first and the last point are always kept.
- Without `Width` every point has a column of its own, and the peak is there.
- The way out is to reduce the data before, with the maximum of each group.
- Minimum and maximum of the axis come from the reduced points.
