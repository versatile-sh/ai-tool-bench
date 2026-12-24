# TOON 4.4.0 and YAML (yq 4.55.1) against JSON

**The idea.** Write the same data in another notation and compare what a model would have to read.

**Question.** Is JSON rewritten as TOON or as YAML smaller than the same JSON with the spacing removed, with the values still there?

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
| **Limits** | Every .json file of vega-datasets between 1,500 and 30,000 characters; the files were made by the Vega project and its sources, not by TOON. Each data set is one family; the two London borough files share their source and count once. All sit in one repository, so the result speaks for data of this sort. Values are searched as text: strings of four or more characters, decimals and whole numbers of three digits or more. yq writes very small decimals in exponent form, which counts as not visible although the value is the same. Trailing zeros of decimals are not counted: TOON writes 12.50 as 12.5, which is the same number. A short value, or the structure that ties a value to its key, is not checked. Decoding each TOON output gave back a JSON value equal to the original for all files (checked by hand, not by this case). It does not measure whether a model reads TOON correctly; see the test with pasted data. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 2,912 of 2,912 (100.0%) | 65,291 | the reference | 64,942 | the reference | 156,101 | the reference |
| jq-compact | information still visible: 2,912 of 2,912 (100.0%) | 55,139 | -19.3% (-29.0% to -10.7%) | 54,604 | -19.5% (-29.4% to -10.8%) | 138,952 | -12.0% (-20.1% to -6.2%) |
| toon | information still visible: 2,912 of 2,912 (100.0%) | 54,473 | -37.5% (-48.0% to -20.5%) | 54,509 | -37.2% (-47.8% to -19.7%) | 104,349 | -51.4% (-61.8% to -32.5%) |
| yaml | information still visible: 2,910 of 2,912 (99.9%) | 92,538 | +8.9% (-5.6% to +37.8%) | 92,587 | +9.1% (-5.6% to +38.5%) | 182,870 | -5.3% (-16.2% to +18.8%) |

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

### toon vs raw

**Thesis.** TOON makes JSON smaller than the file as published and keeps every value.

**Verdict: shorter text in most examples, and quality held.**

**Quality first**

- information still visible: 2,912 of 2,912 (100.0%), against 2,912 of 2,912 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -37.5%; 95% interval: -48.0% to -20.5%
- better in 14 items, worse in 2, equal in 0; a fair coin would split 16 items at least this unevenly with probability 0.0042
- same exit code as the original in 17 of 17
- tokens_cl100k: -37.2% (-47.8% to -19.7%), shorter text
- bytes: -51.4% (-61.8% to -32.5%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0005 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 5 questions of this test at once: the coin test becomes 0.0125

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -20.5%).

**What this test could have seen on tokens:** a real change of -50.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 5 questions at once.

### toon vs jq-compact

**Thesis.** TOON is smaller than JSON with only the spacing removed.

**Verdict: saving not proven.**

**Quality first**

- information still visible: 2,912 of 2,912 (100.0%), against 2,912 of 2,912 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -22.6%; 95% interval: -32.8% to -1.7%
- better in 12 items, worse in 4, equal in 0; a fair coin would split 16 items at least this unevenly with probability 0.0768
- same exit code as the original in 17 of 17
- bytes: -44.8% (-55.6% to -23.9%), shorter text

**Evidence against it, or that weakens it**

- tokens_cl100k: -22.0% (-32.4% to -0.9%), not proven

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0070 over every combination, which **disagrees**
- count tokens with a second counter: not proven
- ask all 5 questions of this test at once: the coin test becomes 0.1536

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -41.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 5 questions at once.

### jq-compact vs raw

**Thesis.** Removing the spacing alone makes these files smaller and keeps every value.

**Verdict: shorter text in most of the examples that changed (3 did not), and quality held.**

**Quality first**

- information still visible: 2,912 of 2,912 (100.0%), against 2,912 of 2,912 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -19.3%; 95% interval: -29.0% to -10.7%
- better in 13 items, worse in 0, equal in 3; a fair coin would split 13 items at least this unevenly with probability 0.0002
- same exit code as the original in 17 of 17
- tokens_cl100k: -19.5% (-29.4% to -10.8%), shorter text
- bytes: -12.0% (-20.1% to -6.2%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 5 questions of this test at once: the coin test becomes 0.0010

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -10.7%).

**What this test could have seen on tokens:** a real change of -23.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 5 questions at once.

### yaml vs raw

**Thesis.** YAML makes JSON smaller than the file as published and keeps every value.

**Verdict: saving not proven, but information is missing.**

**Quality first**

- information still visible: 2,910 of 2,912 (99.9%), against 2,912 of 2,912 (100.0%); difference -0.1 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically +8.9%; 95% interval: -5.6% to +37.8%
- better in 9 items, worse in 7, equal in 0; a fair coin would split 16 items at least this unevenly with probability 0.8036
- same exit code as the original in 17 of 17

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- tokens_cl100k: +9.1% (-5.6% to +38.5%), not proven
- bytes: -5.3% (-16.2% to +18.8%), not proven

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.3155 over every combination, which agrees
- count tokens with a second counter: not proven
- ask all 5 questions of this test at once: the coin test becomes 0.8036

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -33.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 5 questions at once.

### yaml vs jq-compact

**Thesis.** YAML is smaller than JSON with only the spacing removed.

**Verdict: longer text in most examples and information is missing.**

**Quality first**

- information still visible: 2,910 of 2,912 (99.9%), against 2,912 of 2,912 (100.0%); difference -0.1 points, everything counted: worse

**Evidence for the thesis**

- same exit code as the original in 17 of 17

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- tokens: typically +34.9%; 95% interval: +25.2% to +63.4%
- better in 0 items, worse in 16, equal in 0; a fair coin would split 16 items at least this unevenly with probability < 0.0001
- tokens_cl100k: +35.5% (+25.6% to +65.6%), longer text
- bytes: +7.5% (-0.6% to +61.1%), not proven

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees
- count tokens with a second counter: worsens
- ask all 5 questions of this test at once: the coin test becomes 0.0002

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at +25.2%).

**What this test could have seen on tokens:** a real change of -29.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 5 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| toon vs raw | information still visible | 2,912 of 2,912 (100.0%) | 2,912 of 2,912 (100.0%) | 0.0 points, everything counted | 0 / 0 / 2,912 | everything counted | **held** |
| toon vs jq-compact | information still visible | 2,912 of 2,912 (100.0%) | 2,912 of 2,912 (100.0%) | 0.0 points, everything counted | 0 / 0 / 2,912 | everything counted | **held** |
| jq-compact vs raw | information still visible | 2,912 of 2,912 (100.0%) | 2,912 of 2,912 (100.0%) | 0.0 points, everything counted | 0 / 0 / 2,912 | everything counted | **held** |
| yaml vs raw | information still visible | 2,912 of 2,912 (100.0%) | 2,910 of 2,912 (99.9%) | -0.1 points, everything counted | 0 / 2 / 2,910 | everything counted | **worse** |
| yaml vs jq-compact | information still visible | 2,912 of 2,912 (100.0%) | 2,910 of 2,912 (99.9%) | -0.1 points, everything counted | 0 / 2 / 2,910 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| toon vs raw | tokens | 65,291 | 54,473 | -16.6% | -36.8% | -37.5% | -48.0% to -20.5% | 14 / 2 / 0 | 0.0042 | 0 | shorter text |
| toon vs raw | tokens_cl100k | 64,942 | 54,509 | -16.1% | -35.9% | -37.2% | -47.8% to -19.7% | 14 / 2 / 0 | 0.0042 | 0 | shorter text |
| toon vs raw | bytes | 156,101 | 104,349 | -33.2% | -57.1% | -51.4% | -61.8% to -32.5% | 14 / 2 / 0 | 0.0042 | 0 | shorter text |
| toon vs jq-compact | tokens | 55,139 | 54,473 | -1.2% | -29.3% | -22.6% | -32.8% to -1.7% | 12 / 4 / 0 | 0.0768 | 0 | not proven |
| toon vs jq-compact | tokens_cl100k | 54,604 | 54,509 | -0.2% | -30.0% | -22.0% | -32.4% to -0.9% | 12 / 4 / 0 | 0.0768 | 0 | not proven |
| toon vs jq-compact | bytes | 138,952 | 104,349 | -24.9% | -53.7% | -44.8% | -55.6% to -23.9% | 13 / 3 / 0 | 0.0213 | 0 | shorter text |
| jq-compact vs raw | tokens | 65,291 | 55,139 | -15.5% | -18.0% | -19.3% | -29.0% to -10.7% | 13 / 0 / 3 | 0.0002 | 0 | shorter text |
| jq-compact vs raw | tokens_cl100k | 64,942 | 54,604 | -15.9% | -18.2% | -19.5% | -29.4% to -10.8% | 13 / 0 / 3 | 0.0002 | 0 | shorter text |
| jq-compact vs raw | bytes | 156,101 | 138,952 | -11.0% | -10.5% | -12.0% | -20.1% to -6.2% | 13 / 2 / 1 | 0.0074 | 0 | shorter text |
| yaml vs raw | tokens | 65,291 | 92,538 | +41.7% | -4.3% | +8.9% | -5.6% to +37.8% | 9 / 7 / 0 | 0.8036 | 0 | not proven |
| yaml vs raw | tokens_cl100k | 64,942 | 92,587 | +42.6% | -3.1% | +9.1% | -5.6% to +38.5% | 9 / 7 / 0 | 0.8036 | 0 | not proven |
| yaml vs raw | bytes | 156,101 | 182,870 | +17.1% | -10.8% | -5.3% | -16.2% to +18.8% | 12 / 4 / 0 | 0.0768 | 0 | not proven |
| yaml vs jq-compact | tokens | 55,139 | 92,538 | +67.8% | +27.5% | +34.9% | +25.2% to +63.4% | 0 / 16 / 0 | < 0.0001 | 0 | longer text |
| yaml vs jq-compact | tokens_cl100k | 54,604 | 92,587 | +69.6% | +28.1% | +35.5% | +25.6% to +65.6% | 0 / 16 / 0 | < 0.0001 | 0 | longer text |
| yaml vs jq-compact | bytes | 138,952 | 182,870 | +31.6% | +0.8% | +7.5% | -0.6% to +61.1% | 8 / 8 / 0 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | jq-compact | toon | yaml | raw: facts | jq-compact: facts | toon: facts | yaml: facts |
|---|---|---|---|---|---|---|---|---|
| `anscombe` | [885](evidence/toon-json/anscombe.raw.txt) | [706](evidence/toon-json/anscombe.jq-compact.txt) | [404](evidence/toon-json/anscombe.toon.txt) | [836](evidence/toon-json/anscombe.yaml.txt) | 44 of 44 | 44 of 44 | 44 of 44 | 44 of 44 |
| `barley` | [3,065](evidence/toon-json/barley.raw.txt) | [2,946](evidence/toon-json/barley.jq-compact.txt) | [2,035](evidence/toon-json/barley.toon.txt) | [3,479](evidence/toon-json/barley.yaml.txt) | 131 of 131 | 131 of 131 | 131 of 131 | 131 of 131 |
| `budgets` | [7,132](evidence/toon-json/budgets.raw.txt) | [4,312](evidence/toon-json/budgets.jq-compact.txt) | [2,771](evidence/toon-json/budgets.toon.txt) | [5,520](evidence/toon-json/budgets.yaml.txt) | 100 of 100 | 100 of 100 | 100 of 100 | 100 of 100 |
| `burtin` | [999](evidence/toon-json/burtin.raw.txt) | [728](evidence/toon-json/burtin.jq-compact.txt) | [379](evidence/toon-json/burtin.toon.txt) | [842](evidence/toon-json/burtin.yaml.txt) | 45 of 45 | 45 of 45 | 45 of 45 | 45 of 45 |
| `crimea` | [990](evidence/toon-json/crimea.raw.txt) | [702](evidence/toon-json/crimea.jq-compact.txt) | [451](evidence/toon-json/crimea.toon.txt) | [892](evidence/toon-json/crimea.yaml.txt) | 61 of 61 | 61 of 61 | 61 of 61 | 61 of 61 |
| `driving` | [1,652](evidence/toon-json/driving.raw.txt) | [1,157](evidence/toon-json/driving.jq-compact.txt) | [727](evidence/toon-json/driving.toon.txt) | [1,485](evidence/toon-json/driving.yaml.txt) | 162 of 162 | 162 of 162 | 162 of 162 | 162 of 162 |
| `flare` | [8,193](evidence/toon-json/flare.raw.txt) | [4,261](evidence/toon-json/flare.jq-compact.txt) | [6,218](evidence/toon-json/flare.toon.txt) | [5,963](evidence/toon-json/flare.yaml.txt) | 589 of 589 | 589 of 589 | 589 of 589 | 589 of 589 |
| `londonBoroughs` | [6,704](evidence/toon-json/londonBoroughs.raw.txt) | [6,704](evidence/toon-json/londonBoroughs.jq-compact.txt) | [14,343](evidence/toon-json/londonBoroughs.toon.txt) | [15,429](evidence/toon-json/londonBoroughs.yaml.txt) | 334 of 334 | 334 of 334 | 334 of 334 | 332 of 334 |
| `londonCentroids` | [912](evidence/toon-json/londonCentroids.raw.txt) | [912](evidence/toon-json/londonCentroids.jq-compact.txt) | [718](evidence/toon-json/londonCentroids.toon.txt) | [1,038](evidence/toon-json/londonCentroids.yaml.txt) | 74 of 74 | 74 of 74 | 74 of 74 | 74 of 74 |
| `miserables` | [4,146](evidence/toon-json/miserables.raw.txt) | [4,146](evidence/toon-json/miserables.jq-compact.txt) | [2,747](evidence/toon-json/miserables.toon.txt) | [6,373](evidence/toon-json/miserables.yaml.txt) | 85 of 85 | 85 of 85 | 85 of 85 | 85 of 85 |
| `obesity` | [1,059](evidence/toon-json/obesity.raw.txt) | [703](evidence/toon-json/obesity.jq-compact.txt) | [509](evidence/toon-json/obesity.toon.txt) | [950](evidence/toon-json/obesity.yaml.txt) | 40 of 40 | 40 of 40 | 40 of 40 | 40 of 40 |
| `ohlc` | [2,750](evidence/toon-json/ohlc.raw.txt) | [2,062](evidence/toon-json/ohlc.jq-compact.txt) | [1,515](evidence/toon-json/ohlc.toon.txt) | [2,616](evidence/toon-json/ohlc.yaml.txt) | 167 of 167 | 167 of 167 | 167 of 167 | 167 of 167 |
| `population` | [11,228](evidence/toon-json/population.raw.txt) | [10,659](evidence/toon-json/population.jq-compact.txt) | [7,249](evidence/toon-json/population.toon.txt) | [15,217](evidence/toon-json/population.yaml.txt) | 587 of 587 | 587 of 587 | 587 of 587 | 587 of 587 |
| `udistrict` | [2,322](evidence/toon-json/udistrict.raw.txt) | [2,322](evidence/toon-json/udistrict.jq-compact.txt) | [1,680](evidence/toon-json/udistrict.toon.txt) | [2,764](evidence/toon-json/udistrict.yaml.txt) | 144 of 144 | 144 of 144 | 144 of 144 | 144 of 144 |
| `us-state-capitals` | [1,583](evidence/toon-json/us-state-capitals.raw.txt) | [1,334](evidence/toon-json/us-state-capitals.jq-compact.txt) | [978](evidence/toon-json/us-state-capitals.toon.txt) | [1,523](evidence/toon-json/us-state-capitals.yaml.txt) | 152 of 152 | 152 of 152 | 152 of 152 | 152 of 152 |
| `volcano` | [10,759](evidence/toon-json/volcano.raw.txt) | [10,625](evidence/toon-json/volcano.jq-compact.txt) | [10,630](evidence/toon-json/volcano.toon.txt) | [26,547](evidence/toon-json/volcano.yaml.txt) | 99 of 99 | 99 of 99 | 99 of 99 | 99 of 99 |
| `wheat` | [912](evidence/toon-json/wheat.raw.txt) | [860](evidence/toon-json/wheat.jq-compact.txt) | [1,119](evidence/toon-json/wheat.toon.txt) | [1,064](evidence/toon-json/wheat.yaml.txt) | 98 of 98 | 98 of 98 | 98 of 98 | 98 of 98 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | jq-compact | toon | yaml |
|---|---|---|---|---|
| `anscombe` | <code>cat data/anscombe.json</code> | <code>jq -c . data/anscombe.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/anscombe.json</code> | <code>yq -p json -o yaml data/anscombe.json</code> |
| `barley` | <code>cat data/barley.json</code> | <code>jq -c . data/barley.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/barley.json</code> | <code>yq -p json -o yaml data/barley.json</code> |
| `budgets` | <code>cat data/budgets.json</code> | <code>jq -c . data/budgets.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/budgets.json</code> | <code>yq -p json -o yaml data/budgets.json</code> |
| `burtin` | <code>cat data/burtin.json</code> | <code>jq -c . data/burtin.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/burtin.json</code> | <code>yq -p json -o yaml data/burtin.json</code> |
| `crimea` | <code>cat data/crimea.json</code> | <code>jq -c . data/crimea.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/crimea.json</code> | <code>yq -p json -o yaml data/crimea.json</code> |
| `driving` | <code>cat data/driving.json</code> | <code>jq -c . data/driving.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/driving.json</code> | <code>yq -p json -o yaml data/driving.json</code> |
| `flare` | <code>cat data/flare.json</code> | <code>jq -c . data/flare.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/flare.json</code> | <code>yq -p json -o yaml data/flare.json</code> |
| `londonBoroughs` | <code>cat data/londonBoroughs.json</code> | <code>jq -c . data/londonBoroughs.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/londonBoroughs.json</code> | <code>yq -p json -o yaml data/londonBoroughs.json</code> |
| `londonCentroids` | <code>cat data/londonCentroids.json</code> | <code>jq -c . data/londonCentroids.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/londonCentroids.json</code> | <code>yq -p json -o yaml data/londonCentroids.json</code> |
| `miserables` | <code>cat data/miserables.json</code> | <code>jq -c . data/miserables.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/miserables.json</code> | <code>yq -p json -o yaml data/miserables.json</code> |
| `obesity` | <code>cat data/obesity.json</code> | <code>jq -c . data/obesity.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/obesity.json</code> | <code>yq -p json -o yaml data/obesity.json</code> |
| `ohlc` | <code>cat data/ohlc.json</code> | <code>jq -c . data/ohlc.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/ohlc.json</code> | <code>yq -p json -o yaml data/ohlc.json</code> |
| `population` | <code>cat data/population.json</code> | <code>jq -c . data/population.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/population.json</code> | <code>yq -p json -o yaml data/population.json</code> |
| `udistrict` | <code>cat data/udistrict.json</code> | <code>jq -c . data/udistrict.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/udistrict.json</code> | <code>yq -p json -o yaml data/udistrict.json</code> |
| `us-state-capitals` | <code>cat data/us-state-capitals.json</code> | <code>jq -c . data/us-state-capitals.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/us-state-capitals.json</code> | <code>yq -p json -o yaml data/us-state-capitals.json</code> |
| `volcano` | <code>cat data/volcano.json</code> | <code>jq -c . data/volcano.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/volcano.json</code> | <code>yq -p json -o yaml data/volcano.json</code> |
| `wheat` | <code>cat data/wheat.json</code> | <code>jq -c . data/wheat.json</code> | <code>node $INPUT_TOON/package/bin/toon.mjs data/wheat.json</code> | <code>yq -p json -o yaml data/wheat.json</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| toon | https://registry.npmjs.org/@toon-format/cli/-/cli-4.4.0.tgz | `d1840d9c07b108b97311498052ebb68b68e0414a3a84e6d04f4ea2588fb98064` |
| jq | https://github.com/jqlang/jq/releases/download/jq-1.8.1/jq-linux-amd64 | `020468de7539ce70ef1bceaf7cde2e8c4f2ca6c3afb84642aabc5c97d9fc2a0d` |
| yq | https://github.com/mikefarah/yq/releases/download/v4.55.1/yq_linux_amd64 | `6e92be74575f4a03255b0aff9f7fcba37071a26c955387d4f62ca21ed4e190e9` |
| vega | https://github.com/vega/vega-datasets | `5448e25297c8f705be78e879d5423d55d04dc6f1` |
