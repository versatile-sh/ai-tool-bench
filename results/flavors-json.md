# Our flavors 0.1.0 against JSON, jq -c and TOON, as text

**The idea.** Write the same data as our flavour and compare what a model would have to read.

**Question.** Is JSON rewritten as our flavour smaller than the same JSON with the spacing removed and than TOON, with the values still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Data format |
| **Jobs** | 17 public JSON data sets from vega-datasets |
| **Runs** | 3 per item and side; one different byte stops the case |
| **Agent** | none: the tool runs directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Values still visible. Whether a model reads the notation correctly is in the test with pasted data, not here. |
| **Who judges** | a program: it looks for every string, key and longer number of the original in the rewritten text |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | The 17 files of the test toon-json: every .json file of vega-datasets between 1,500 and 30,000 characters. The program is ours, so we tested our own tool. Its exam without a model had already used these files, so this test is no new evidence about other files. Values are searched as text, as in toon-json. It does not measure whether a model reads our flavour correctly; see the test with pasted data. The release is 0.1.0, and the program says 1.0.0 when asked. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 2,912 of 2,912 (100.0%) | 65,291 | the reference | 64,942 | the reference | 156,101 | the reference |
| jq-compact | information still visible: 2,912 of 2,912 (100.0%) | 55,139 | -19.3% (-29.0% to -10.7%) | 54,604 | -19.5% (-29.4% to -10.8%) | 138,952 | -12.0% (-20.1% to -6.2%) |
| toon | information still visible: 2,912 of 2,912 (100.0%) | 54,473 | -37.5% (-48.0% to -20.5%) | 54,509 | -37.2% (-47.8% to -19.7%) | 104,349 | -51.4% (-61.8% to -32.5%) |
| flavors | information still visible: 2,912 of 2,912 (100.0%) | 39,235 | -49.4% (-57.5% to -38.9%) | 38,900 | -49.3% (-57.4% to -38.4%) | 75,864 | -60.8% (-67.6% to -47.7%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, raw. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

## How to read the numbers

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became one fifth smaller.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.

## Verdicts and their proof

### flavors vs raw

**Thesis.** Our flavour makes JSON smaller than the file as published and keeps every value.

**Verdict: shorter text in most examples, and quality held.**

**Quality first**

- information still visible: 2,912 of 2,912 (100.0%), against 2,912 of 2,912 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -49.4%; 95% interval: -57.5% to -38.9%
- better in 16 items, worse in 0, equal in 0; a fair coin would split 16 items at least this unevenly with probability < 0.0001
- same exit code as the original in 17 of 17
- tokens_cl100k: -49.3% (-57.4% to -38.4%), shorter text
- bytes: -60.8% (-67.6% to -47.7%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -38.9%).

**What this test could have seen on tokens:** a real change of -42.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### flavors vs jq-compact

**Thesis.** Our flavour is smaller than JSON with only the spacing removed.

**Verdict: shorter text in most of the examples that changed (1 did not), and quality held.**

**Quality first**

- information still visible: 2,912 of 2,912 (100.0%), against 2,912 of 2,912 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -37.3%; 95% interval: -42.2% to -27.4%
- better in 15 items, worse in 0, equal in 1; a fair coin would split 15 items at least this unevenly with probability 0.0001
- same exit code as the original in 17 of 17
- tokens_cl100k: -37.0% (-41.8% to -26.6%), shorter text
- bytes: -55.4% (-61.8% to -43.0%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -27.4%).

**What this test could have seen on tokens:** a real change of -27.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### flavors vs toon

**Thesis.** Our flavour is smaller than TOON.

**Verdict: shorter text in most examples, and quality held.**

**Quality first**

- information still visible: 2,912 of 2,912 (100.0%), against 2,912 of 2,912 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -19.1%; 95% interval: -43.0% to -8.7%
- better in 15 items, worse in 1, equal in 0; a fair coin would split 16 items at least this unevenly with probability 0.0005
- same exit code as the original in 17 of 17
- tokens_cl100k: -19.2% (-43.3% to -8.7%), shorter text
- bytes: -19.3% (-64.6% to -7.5%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0006 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0005

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -8.7%).

**What this test could have seen on tokens:** a real change of -31.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| flavors vs raw | information still visible | 2,912 of 2,912 (100.0%) | 2,912 of 2,912 (100.0%) | 0.0 points, everything counted | 0 / 0 / 2,912 | everything counted | **held** |
| flavors vs jq-compact | information still visible | 2,912 of 2,912 (100.0%) | 2,912 of 2,912 (100.0%) | 0.0 points, everything counted | 0 / 0 / 2,912 | everything counted | **held** |
| flavors vs toon | information still visible | 2,912 of 2,912 (100.0%) | 2,912 of 2,912 (100.0%) | 0.0 points, everything counted | 0 / 0 / 2,912 | everything counted | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| flavors vs raw | tokens | 65,291 | 39,235 | -39.9% | -47.8% | -49.4% | -57.5% to -38.9% | 16 / 0 / 0 | < 0.0001 | 0 | shorter text |
| flavors vs raw | tokens_cl100k | 64,942 | 38,900 | -40.1% | -47.7% | -49.3% | -57.4% to -38.4% | 16 / 0 / 0 | < 0.0001 | 0 | shorter text |
| flavors vs raw | bytes | 156,101 | 75,864 | -51.4% | -64.9% | -60.8% | -67.6% to -47.7% | 16 / 0 / 0 | < 0.0001 | 0 | shorter text |
| flavors vs jq-compact | tokens | 55,139 | 39,235 | -28.8% | -40.9% | -37.3% | -42.2% to -27.4% | 15 / 0 / 1 | 0.0001 | 0 | shorter text |
| flavors vs jq-compact | tokens_cl100k | 54,604 | 38,900 | -28.8% | -41.1% | -37.0% | -41.8% to -26.6% | 15 / 0 / 1 | 0.0001 | 0 | shorter text |
| flavors vs jq-compact | bytes | 138,952 | 75,864 | -45.4% | -59.0% | -55.4% | -61.8% to -43.0% | 16 / 0 / 0 | < 0.0001 | 0 | shorter text |
| flavors vs toon | tokens | 54,473 | 39,235 | -28.0% | -11.2% | -19.1% | -43.0% to -8.7% | 15 / 1 / 0 | 0.0005 | 0 | shorter text |
| flavors vs toon | tokens_cl100k | 54,509 | 38,900 | -28.6% | -11.3% | -19.2% | -43.3% to -8.7% | 15 / 1 / 0 | 0.0005 | 0 | shorter text |
| flavors vs toon | bytes | 104,349 | 75,864 | -27.3% | -8.7% | -19.3% | -64.6% to -7.5% | 14 / 1 / 1 | 0.0010 | 0 | shorter text |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | jq-compact | toon | flavors | raw: facts | jq-compact: facts | toon: facts | flavors: facts |
|---|---|---|---|---|---|---|---|---|
| `anscombe` | [885](evidence/flavors-json/anscombe.raw.txt) | [706](evidence/flavors-json/anscombe.jq-compact.txt) | [404](evidence/flavors-json/anscombe.toon.txt) | [448](evidence/flavors-json/anscombe.flavors.txt) | 44 of 44 | 44 of 44 | 44 of 44 | 44 of 44 |
| `barley` | [3,065](evidence/flavors-json/barley.raw.txt) | [2,946](evidence/flavors-json/barley.jq-compact.txt) | [2,035](evidence/flavors-json/barley.toon.txt) | [1,795](evidence/flavors-json/barley.flavors.txt) | 131 of 131 | 131 of 131 | 131 of 131 | 131 of 131 |
| `budgets` | [7,132](evidence/flavors-json/budgets.raw.txt) | [4,312](evidence/flavors-json/budgets.jq-compact.txt) | [2,771](evidence/flavors-json/budgets.toon.txt) | [2,311](evidence/flavors-json/budgets.flavors.txt) | 100 of 100 | 100 of 100 | 100 of 100 | 100 of 100 |
| `burtin` | [999](evidence/flavors-json/burtin.raw.txt) | [728](evidence/flavors-json/burtin.jq-compact.txt) | [379](evidence/flavors-json/burtin.toon.txt) | [369](evidence/flavors-json/burtin.flavors.txt) | 45 of 45 | 45 of 45 | 45 of 45 | 45 of 45 |
| `crimea` | [990](evidence/flavors-json/crimea.raw.txt) | [702](evidence/flavors-json/crimea.jq-compact.txt) | [451](evidence/flavors-json/crimea.toon.txt) | [403](evidence/flavors-json/crimea.flavors.txt) | 61 of 61 | 61 of 61 | 61 of 61 | 61 of 61 |
| `driving` | [1,652](evidence/flavors-json/driving.raw.txt) | [1,157](evidence/flavors-json/driving.jq-compact.txt) | [727](evidence/flavors-json/driving.toon.txt) | [672](evidence/flavors-json/driving.flavors.txt) | 162 of 162 | 162 of 162 | 162 of 162 | 162 of 162 |
| `flare` | [8,193](evidence/flavors-json/flare.raw.txt) | [4,261](evidence/flavors-json/flare.jq-compact.txt) | [6,218](evidence/flavors-json/flare.toon.txt) | [2,302](evidence/flavors-json/flare.flavors.txt) | 589 of 589 | 589 of 589 | 589 of 589 | 589 of 589 |
| `londonBoroughs` | [6,704](evidence/flavors-json/londonBoroughs.raw.txt) | [6,704](evidence/flavors-json/londonBoroughs.jq-compact.txt) | [14,343](evidence/flavors-json/londonBoroughs.toon.txt) | [6,452](evidence/flavors-json/londonBoroughs.flavors.txt) | 334 of 334 | 334 of 334 | 334 of 334 | 334 of 334 |
| `londonCentroids` | [912](evidence/flavors-json/londonCentroids.raw.txt) | [912](evidence/flavors-json/londonCentroids.jq-compact.txt) | [718](evidence/flavors-json/londonCentroids.toon.txt) | [696](evidence/flavors-json/londonCentroids.flavors.txt) | 74 of 74 | 74 of 74 | 74 of 74 | 74 of 74 |
| `miserables` | [4,146](evidence/flavors-json/miserables.raw.txt) | [4,146](evidence/flavors-json/miserables.jq-compact.txt) | [2,747](evidence/flavors-json/miserables.toon.txt) | [2,173](evidence/flavors-json/miserables.flavors.txt) | 85 of 85 | 85 of 85 | 85 of 85 | 85 of 85 |
| `obesity` | [1,059](evidence/flavors-json/obesity.raw.txt) | [703](evidence/flavors-json/obesity.jq-compact.txt) | [509](evidence/flavors-json/obesity.toon.txt) | [409](evidence/flavors-json/obesity.flavors.txt) | 40 of 40 | 40 of 40 | 40 of 40 | 40 of 40 |
| `ohlc` | [2,750](evidence/flavors-json/ohlc.raw.txt) | [2,062](evidence/flavors-json/ohlc.jq-compact.txt) | [1,515](evidence/flavors-json/ohlc.toon.txt) | [1,427](evidence/flavors-json/ohlc.flavors.txt) | 167 of 167 | 167 of 167 | 167 of 167 | 167 of 167 |
| `population` | [11,228](evidence/flavors-json/population.raw.txt) | [10,659](evidence/flavors-json/population.jq-compact.txt) | [7,249](evidence/flavors-json/population.toon.txt) | [6,109](evidence/flavors-json/population.flavors.txt) | 587 of 587 | 587 of 587 | 587 of 587 | 587 of 587 |
| `udistrict` | [2,322](evidence/flavors-json/udistrict.raw.txt) | [2,322](evidence/flavors-json/udistrict.jq-compact.txt) | [1,680](evidence/flavors-json/udistrict.toon.txt) | [1,600](evidence/flavors-json/udistrict.flavors.txt) | 144 of 144 | 144 of 144 | 144 of 144 | 144 of 144 |
| `us-state-capitals` | [1,583](evidence/flavors-json/us-state-capitals.raw.txt) | [1,334](evidence/flavors-json/us-state-capitals.jq-compact.txt) | [978](evidence/flavors-json/us-state-capitals.toon.txt) | [928](evidence/flavors-json/us-state-capitals.flavors.txt) | 152 of 152 | 152 of 152 | 152 of 152 | 152 of 152 |
| `volcano` | [10,759](evidence/flavors-json/volcano.raw.txt) | [10,625](evidence/flavors-json/volcano.jq-compact.txt) | [10,630](evidence/flavors-json/volcano.toon.txt) | [10,625](evidence/flavors-json/volcano.flavors.txt) | 99 of 99 | 99 of 99 | 99 of 99 | 99 of 99 |
| `wheat` | [912](evidence/flavors-json/wheat.raw.txt) | [860](evidence/flavors-json/wheat.jq-compact.txt) | [1,119](evidence/flavors-json/wheat.toon.txt) | [516](evidence/flavors-json/wheat.flavors.txt) | 98 of 98 | 98 of 98 | 98 of 98 | 98 of 98 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | jq-compact | toon | flavors |
|---|---|---|---|---|
| `anscombe` | <code>cat data/anscombe.json</code> | <code>jq -c . data/anscombe.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/anscombe.json</code> | <code>flavors json &lt; data/anscombe.json</code> |
| `barley` | <code>cat data/barley.json</code> | <code>jq -c . data/barley.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/barley.json</code> | <code>flavors json &lt; data/barley.json</code> |
| `budgets` | <code>cat data/budgets.json</code> | <code>jq -c . data/budgets.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/budgets.json</code> | <code>flavors json &lt; data/budgets.json</code> |
| `burtin` | <code>cat data/burtin.json</code> | <code>jq -c . data/burtin.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/burtin.json</code> | <code>flavors json &lt; data/burtin.json</code> |
| `crimea` | <code>cat data/crimea.json</code> | <code>jq -c . data/crimea.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/crimea.json</code> | <code>flavors json &lt; data/crimea.json</code> |
| `driving` | <code>cat data/driving.json</code> | <code>jq -c . data/driving.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/driving.json</code> | <code>flavors json &lt; data/driving.json</code> |
| `flare` | <code>cat data/flare.json</code> | <code>jq -c . data/flare.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/flare.json</code> | <code>flavors json &lt; data/flare.json</code> |
| `londonBoroughs` | <code>cat data/londonBoroughs.json</code> | <code>jq -c . data/londonBoroughs.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/londonBoroughs.json</code> | <code>flavors json &lt; data/londonBoroughs.json</code> |
| `londonCentroids` | <code>cat data/londonCentroids.json</code> | <code>jq -c . data/londonCentroids.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/londonCentroids.json</code> | <code>flavors json &lt; data/londonCentroids.json</code> |
| `miserables` | <code>cat data/miserables.json</code> | <code>jq -c . data/miserables.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/miserables.json</code> | <code>flavors json &lt; data/miserables.json</code> |
| `obesity` | <code>cat data/obesity.json</code> | <code>jq -c . data/obesity.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/obesity.json</code> | <code>flavors json &lt; data/obesity.json</code> |
| `ohlc` | <code>cat data/ohlc.json</code> | <code>jq -c . data/ohlc.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/ohlc.json</code> | <code>flavors json &lt; data/ohlc.json</code> |
| `population` | <code>cat data/population.json</code> | <code>jq -c . data/population.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/population.json</code> | <code>flavors json &lt; data/population.json</code> |
| `udistrict` | <code>cat data/udistrict.json</code> | <code>jq -c . data/udistrict.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/udistrict.json</code> | <code>flavors json &lt; data/udistrict.json</code> |
| `us-state-capitals` | <code>cat data/us-state-capitals.json</code> | <code>jq -c . data/us-state-capitals.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/us-state-capitals.json</code> | <code>flavors json &lt; data/us-state-capitals.json</code> |
| `volcano` | <code>cat data/volcano.json</code> | <code>jq -c . data/volcano.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/volcano.json</code> | <code>flavors json &lt; data/volcano.json</code> |
| `wheat` | <code>cat data/wheat.json</code> | <code>jq -c . data/wheat.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/wheat.json</code> | <code>flavors json &lt; data/wheat.json</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| toon | https://registry.npmjs.org/@toon-format/cli/-/cli-4.4.0.tgz | `d1840d9c07b108b97311498052ebb68b68e0414a3a84e6d04f4ea2588fb98064` |
| flavors | https://github.com/versatile-sh/setsuzoku/releases/download/v0.1.0/setsuzoku-flavors-linux-x86_64 | `6fbfa2cafa333f8608f0dc754ec827585708324636c9c5e61cb054076e19abe4` |
| jq | https://github.com/jqlang/jq/releases/download/jq-1.8.1/jq-linux-amd64 | `020468de7539ce70ef1bceaf7cde2e8c4f2ca6c3afb84642aabc5c97d9fc2a0d` |
| vega | https://github.com/vega/vega-datasets | `5448e25297c8f705be78e879d5423d55d04dc6f1` |
