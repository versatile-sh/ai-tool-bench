# Fixture

Invented cases for the tests of the recount.

<!-- results:start -->
| Test | Comparison | Quality with the tool | Cost or size | In plain words |
|---|---|---|---|---|
| [Sessions that hold a count](results/counts.md) | tool vs plain | 352 of 425 | **-39.4%** (-45.3% to -27.4%) | shorter text in most examples, and quality held |
| [Families, texts and facts](results/families.md) | short vs raw | 70 of 76 | **-76.1%** (-79.5% to -71.7%) | shorter text in most examples, but information is missing, looking only at the items where quality was checked |
| [Sessions of a source](results/sessions.md) | after vs before | 20 of 23 | **-62.4%** (-65.3% to -57.7%) | cheaper job in most examples, but quality is not proven |
| [A share of a whole](results/shares.md) | part vs whole | not measured | **-52.5%** (-54.0% to -50.7%) | shorter output |

| Test | Side | Quality | Cost or size | Typical change against the reference | In plain words |
|---|---|---|---|---|---|
| Fixture: [counts](results/counts.md) | plain | tasks passed: 358 of 425 (84.2%, interval 80.5% to 87.4%) | tokens: 14,506 | the reference | the reference |
| Fixture: [counts](results/counts.md) | control | tasks passed: 316 of 445 (71.0%, interval 66.6% to 75.0%) | tokens: 14,382 | -1.3% (-4.9% to +1.1%) | no verdict against the reference |
| Fixture: [counts](results/counts.md) | tool | tasks passed: 352 of 425 (82.8%, interval 78.9% to 86.1%) | tokens: 9,034 | -39.4% (-45.3% to -27.4%) | shorter text in most examples, and quality held |
| Fixture: [counts](results/counts.md) | other | tasks passed: 309 of 445 (69.4%, interval 65.0% to 73.5%) | tokens: 9,914 | -31.5% (-36.2% to -28.1%) | no verdict against the reference |
| Fixture: [families](results/families.md) | raw | information still visible: 76 of 76 (100.0%) | bytes: 5,360 | the reference | the reference |
| Fixture: [families](results/families.md) | short | information still visible: 70 of 76 (92.1%) | bytes: 1,257 | -76.1% (-79.5% to -71.7%); -77.0% where quality was checked, -73.2% elsewhere | shorter text in most examples, but information is missing, looking only at the items where quality was checked |
| Fixture: [families](results/families.md) | lossy | information still visible: 22 of 76 (28.9%) | bytes: 474 | -90.7% (-92.3% to -88.8%); -91.1% where quality was checked, -89.5% elsewhere | shorter text in most examples, but information is missing, looking only at the items where quality was checked |
| Whole jobs: [sessions](results/sessions.md) | before | done: 20 of 23 (87.0%, interval 67.9% to 95.5%) | cost: 4,297 | the reference | the reference |
| Whole jobs: [sessions](results/sessions.md) | after | done: 20 of 23 (87.0%, interval 67.9% to 95.5%) | cost: 1,633 | -62.4% (-65.3% to -57.7%) | cheaper job in most examples, but quality is not proven |
| Command output: [shares](results/shares.md) | whole | not measured | tokens: 1,610 | the reference | the reference |
| Command output: [shares](results/shares.md) | part | not measured | tokens: 763 | -52.5% (-54.0% to -50.7%) | shorter output |

| Test | Comparison | Quality | Measure | Typical change | 95% interval | Items better / worse / equal | Verdict | Solid or fragile | Survives |
|---|---|---|---|---|---|---|---|---|---|
| [counts](results/counts.md) | tool vs plain | held | tokens | **-39.4%** | -45.3% to -27.4% | 8 / 0 / 0 | **shorter text in most examples, and quality held** | solid | yes |
| [counts](results/counts.md) | other vs control | held | tokens | **-30.6%** | -34.9% to -27.6% | 8 / 0 / 0 | **saving not proven: it depends on the token counter** | fragile | nothing was proven |
| [families](results/families.md) | short vs raw | worse | bytes | **-76.1%**; -77.0% where quality was checked, -73.2% elsewhere | -79.5% to -71.7% | 12 / 0 / 0 | **shorter text in most examples, but information is missing, looking only at the items where quality was checked** | fragile | yes |
| [families](results/families.md) | lossy vs raw | worse | bytes | **-90.7%**; -91.1% where quality was checked, -89.5% elsewhere | -92.3% to -88.8% | 12 / 0 / 0 | **shorter text in most examples, but information is missing, looking only at the items where quality was checked** | fragile | yes |
| [sessions](results/sessions.md) | after vs before | not proven | cost | **-62.4%** | -65.3% to -57.7% | 6 / 0 / 0 | **cheaper job in most examples, but quality is not proven** | fragile | **no** |
| [shares](results/shares.md) | part vs whole | not measured | tokens | **-52.5%** | -54.0% to -50.7% | 7 / 0 / 0 | **shorter output** | solid | no saving is claimed |

Over the whole benchmark, 5 comparisons were tested and 4 claim a saving, with or without quality. 3 of these also survive when all 5 questions are corrected together (Holm). At most about 0.2 of the 4 are expected to be false (Benjamini and Hochberg).
<!-- results:end -->
