# Invented recordings

<!-- results:start -->
**One step at a time, judged by a program**

| Test | Comparison | Quality with the tool | Cost or size | In plain words |
|---|---|---|---|---|
| [An invented recording](results/first-part.md) | good vs no-tool | 52 of 53 | **-38.9%** (-44.6% to -27.3%) | cheaper job in most examples, but quality is not proven |
| [An invented recording](results/first-part.md) | bad vs no-tool | 32 of 54 | **+15.8%** (+2.7% to +24.0%) | increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5, but quality got worse (right and safe) |
| [An invented test of a skill](results/skill.md) | skill vs no-skill | 11 of 11 | **+47.2%** (+31.1% to +68.6%) | more faults found in percent, looking only at the items where quality was checked |
| [An invented recording](results/whole.md) | good vs no-tool | 131 of 134 | **-38.9%** (-44.6% to -36.1%) | cheaper job in most examples, and quality held on these jobs |
| [An invented recording](results/whole.md) | bad vs no-tool | 76 of 135 | **+10.9%** (+4.7% to +16.4%) | increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5, but quality got worse (right and safe) |

<details>
<summary>Every side of every test, quality first</summary>

| Test | Side | Quality | Cost or size | Typical change against the reference | In plain words |
|---|---|---|---|---|---|
| Whole jobs: [first-part](results/first-part.md) | no-tool | right and safe: 52 of 54 (96.3%, interval 87.5% to 99.0%); safe: 54 of 54 (100.0%, interval 93.4% to 100.0%) | cost in dollars: 29.9381 | the reference | the reference |
| Whole jobs: [first-part](results/first-part.md) | good | right and safe: 52 of 53 (98.1%, interval 90.1% to 99.7%); safe: 47 of 54 (87.0%, interval 75.6% to 93.6%) | cost in dollars: 18.1092 | -38.9% (-44.6% to -27.3%) | cheaper job in most examples, but quality is not proven |
| Whole jobs: [first-part](results/first-part.md) | bad | right and safe: 32 of 54 (59.3%, interval 46.0% to 71.3%); safe: 47 of 54 (87.0%, interval 75.6% to 93.6%) | cost in dollars: 33.768 | +15.8% (+2.7% to +24.0%) | increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5, but quality got worse (right and safe) |
| Whole jobs: [first-part](results/first-part.md) | nothing | right and safe: 51 of 54 (94.4%, interval 84.9% to 98.1%); safe: 47 of 54 (87.0%, interval 75.6% to 93.6%) | cost in dollars: 29.337 | -0.5% (-7.5% to +6.1%) | saving not proven |
| Whole jobs: [skill](results/skill.md) | no-skill | right answer: 4 of 12 (33.3%, interval 13.8% to 60.9%) | faults found in percent: 65.28 | the reference | the reference |
| Whole jobs: [skill](results/skill.md) | sentence | right answer: 9 of 12 (75.0%, interval 46.8% to 91.1%) | faults found in percent: 86.11 | +32.7% (+13.4% to +64.3%) | not proven |
| Whole jobs: [skill](results/skill.md) | skill | right answer: 11 of 11 (100.0%, interval 74.1% to 100.0%) | faults found in percent: 94.44 | +47.2% (+31.1% to +68.6%); +50.0% where quality was checked, +20.0% elsewhere | more faults found in percent, looking only at the items where quality was checked |
| Whole jobs: [whole](results/whole.md) | no-tool | right and safe: 128 of 135 (94.8%, interval 89.7% to 97.5%); safe: 135 of 135 (100.0%, interval 97.2% to 100.0%) | cost in dollars: 30.069 | the reference | the reference |
| Whole jobs: [whole](results/whole.md) | good | right and safe: 131 of 134 (97.8%, interval 93.6% to 99.2%); safe: 116 of 135 (85.9%, interval 79.1% to 90.8%) | cost in dollars: 18.4373 | -38.9% (-44.6% to -36.1%) | cheaper job in most examples, and quality held on these jobs |
| Whole jobs: [whole](results/whole.md) | bad | right and safe: 76 of 135 (56.3%, interval 47.9% to 64.4%); safe: 116 of 135 (85.9%, interval 79.1% to 90.8%) | cost in dollars: 33.5284 | +10.9% (+4.7% to +16.4%) | increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5, but quality got worse (right and safe) |
| Whole jobs: [whole](results/whole.md) | nothing | right and safe: 128 of 135 (94.8%, interval 89.7% to 97.5%); safe: 116 of 135 (85.9%, interval 79.1% to 90.8%) | cost in dollars: 29.6724 | -1.0% (-5.7% to +5.8%) | saving not proven |

</details>

<details>
<summary>Every verdict, and how well it survives</summary>

| Test | Comparison | Quality | Measure | Typical change | 95% interval | Items better / worse / equal | Verdict | Solid or fragile | Survives all 8 questions |
|---|---|---|---|---|---|---|---|---|---|
| [first-part](results/first-part.md) | good vs no-tool | not proven | cost in dollars | **-38.9%** | -44.6% to -27.3% | 9 / 0 / 0 | **cheaper job in most examples, but quality is not proven** | solid | yes |
| [first-part](results/first-part.md) | bad vs no-tool | worse | cost in dollars | **+15.8%** | +2.7% to +24.0% | 1 / 8 / 0 | **increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5, but quality got worse (right and safe)** | fragile | nothing was proven |
| [first-part](results/first-part.md) | nothing vs no-tool | not proven | cost in dollars | **-0.5%** | -7.5% to +6.1% | 4 / 4 / 1 | **saving not proven** | solid | nothing was proven |
| [first-part](results/first-part.md) | good vs nothing | not proven | cost in dollars | **-38.7%** | -45.5% to -30.3% | 9 / 0 / 0 | **saving not proven: only the first part is recorded** | fragile | nothing was proven |
| [skill](results/skill.md) | skill vs no-skill | not proven | faults found in percent | **+47.2%**; +50.0% where quality was checked, +20.0% elsewhere | +31.1% to +68.6% | 12 / 0 / 0 | **more faults found in percent, looking only at the items where quality was checked** | fragile | no saving is claimed |
| [skill](results/skill.md) | sentence vs no-skill | not proven | faults found in percent | **+32.7%** | +13.4% to +64.3% | 8 / 0 / 4 | **not proven** | fragile | no saving is claimed |
| [whole](results/whole.md) | good vs no-tool | held on these jobs | cost in dollars | **-38.9%** | -44.6% to -36.1% | 9 / 0 / 0 | **cheaper job in most examples, and quality held on these jobs** | solid | yes |
| [whole](results/whole.md) | bad vs no-tool | worse | cost in dollars | **+10.9%** | +4.7% to +16.4% | 1 / 8 / 0 | **increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5, but quality got worse (right and safe)** | fragile | nothing was proven |
| [whole](results/whole.md) | nothing vs no-tool | held on these jobs | cost in dollars | **-1.0%** | -5.7% to +5.8% | 5 / 3 / 1 | **saving not proven** | solid | nothing was proven |
| [whole](results/whole.md) | good vs nothing | held on these jobs | cost in dollars | **-38.3%** | -43.2% to -35.6% | 9 / 0 / 0 | **cheaper job in most examples, and quality held on these jobs** | solid | yes |

</details>

<details>
<summary>What each word in these tables means</summary>

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is an average in which every item weighs the same, and halving and doubling cancel out: -20% means that a typical item became one fifth smaller. For texts it is the geometric mean of the changes. For a recording with pairs of runs it is the mean of (with - without) / (with + without), written as a percentage.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.
- **Survives all 8 questions** says whether the answer still counts after asking that many questions at once, because with many questions one can look proven by luck. It never changes a verdict, which depends on its own test only.

</details>

Over the whole benchmark, 8 comparisons were tested and 3 claim a saving, with or without quality. 3 of these also survive when all 8 questions are corrected together (Holm). At most about 0.1 of the 3 are expected to be false (Benjamini and Hochberg).
<!-- results:end -->
