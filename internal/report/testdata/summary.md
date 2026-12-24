**Every side of every test, quality first**

| Test | Side | Quality | Cost or size | Typical change against the reference | In plain words |
|---|---|---|---|---|---|
| Coding skill: [example](results/example.md) | plain | checks passed: 86 of 90 (95.6%, interval 89.1% to 98.3%) | cost: 1,234,568 | the reference | the reference |
| Coding skill: [example](results/example.md) | tool | checks passed: 87 of 90 (96.7%, interval 90.7% to 98.9%) | cost: 934,567 | -24.3% (-30.1% to -18.2%) | shorter output in most examples, and quality held |
| Command output: [warnings](results/warnings.md) | raw | information still visible: 614 of 614 (100.0%) | tokens: 100 | the reference | the reference |
| Command output: [warnings](results/warnings.md) | cut | information still visible: 94 of 614 (15.3%) | tokens: 10 | -90.0% (-95.0% to -80.0%) | saves in most examples, but information is missing |
| Command output: [warnings](results/warnings.md) | other | not measured | not measured | not measured | no verdict against the reference |
| Rules: [rules](results/rules.md) | plain | not measured | tokens: 3,800 | the reference | the reference |
| Rules: [rules](results/rules.md) | tool | not measured | tokens: 2,816 | -25.9% (-36.0% to -16.0%); -1.0% where quality was checked, -42.9% elsewhere | saving not proven, looking only at the items where quality was checked |

**Every verdict, and how well it survives**

| Test | Comparison | Quality | Measure | Typical change | 95% interval | Items better / worse / equal | Verdict | Solid or fragile | Survives all 9 questions |
|---|---|---|---|---|---|---|---|---|---|
| [example](results/example.md) | tool vs plain | held | cost | **-24.3%** | -30.1% to -18.2% | 14 / 1 / 5 | **shorter output in most examples, and quality held** | solid | yes |
| [warnings](results/warnings.md) | cut vs raw | worse | tokens | **-90.0%** | -95.0% to -80.0% | 10 / 0 / 0 | **saves in most examples, but information is missing** | fragile | yes |
| [warnings](results/warnings.md) | few vs raw | not proven | tokens | **-50.0%** | -60.0% to -40.0% | 27 / 11 / 0 | **saves in most examples, but quality is not proven** | fragile | **no** |
| [warnings](results/warnings.md) | blind vs raw | not measured | tokens | **-50.0%** | -60.0% to -40.0% | 31 / 2 / 5 | **saves in most examples, but quality was not measured** | solid | yes |
| [warnings](results/warnings.md) | bigger vs raw | not measured | tokens | **+30.0%** | +20.0% to +40.0% | 0 / 12 / 0 | **costs more in most examples** | fragile | yes |
| [warnings](results/warnings.md) | same vs raw | not measured | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 6 | **no change** | solid | nothing was proven |
| [warnings](results/warnings.md) | absent vs raw | not measured | tokens | no data | no data | no data | **no data** | not tested | nothing was proven |
| [rules](results/rules.md) | tool vs plain | held | tokens | **-25.9%**; -1.0% where quality was checked, -42.9% elsewhere | -36.0% to -16.0% | 30 / 8 / 0 | **saving not proven, looking only at the items where quality was checked** | fragile | nothing was proven |
| [rules](results/rules.md) | counter vs plain | not measured | tokens | **-15.4%** | -24.5% to -6.0% | 10 / 0 / 0 | **saving not proven: it depends on the token counter** | fragile | nothing was proven |
| [rules](results/rules.md) | lucky vs plain | not measured | tokens | **-5.0%** | -9.0% to -2.0% | 6 / 0 / 0 | **saving not proven: could be luck among 5 questions** | fragile | nothing was proven |
| [rules](results/rules.md) | short vs plain | not measured | tokens | **-50.0%** | too few items | 3 / 0 / 0 | **too few to tell: at least 3 more independent items needed** | not tested | nothing was proven |

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became one fifth smaller.
- **95% interval** is the range in which the typical change stays in 95 of 100 new random draws of the same items: a wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.
- **Survives all 9 questions** says whether the answer still counts after asking that many questions at once, because with many questions one can look proven by luck. It never changes a verdict, which depends on its own test only.

Over the whole benchmark, 9 comparisons were tested and 4 claim a saving, with or without quality. 3 of these also survive when all 9 questions are corrected together (Holm). At most about 0.2 of the 4 are expected to be false (Benjamini and Hochberg).
