# TOON 4.4.0, our flavors 0.1.0 and YAML (yq 4.55.1) against JSON from 40 projects

**The idea.** Write the same file in another notation and compare what a model would have to read.

**Question.** Is a JSON file as agents meet it, from the best known projects on GitHub, smaller as TOON or as our flavour than the same JSON with the spacing removed, with the values still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Data format |
| **Jobs** | 40 JSON files, one from each of 40 well known projects |
| **Runs** | 3 per item and side; one different byte stops the case |
| **Agent** | none: the tool runs directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Values still visible. Whether a model reads the notation correctly is in the test with pasted data, not here. |
| **Who judges** | a program: it looks for every string, key and longer number of the original in the rewritten text |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One file from each of 40 projects, chosen by this rule: the 100 repositories with most stars on GitHub on 29 December 2026, in that order, and one for each owner. In each, every .json file from 1,500 to 30,000 bytes at its newest commit, in the order of SHA-256 of the line 'ai-tool-bench json in projects 1', the repository and the path. The first one that is strict JSON is taken, among three, until 40 are found. Most are settings, packages, test data and texts of a program, and few are tables of data. The rule, the sides and the main questions were written before the first run. One thing was repaired after it: the search for values had taken the word null together with the blank behind it, and so it called one of 3,119 values lost on every side but the first. The lengths did not change. The program flavors is ours. Values are searched as text: strings of four or more characters that begin with a letter, decimals, and whole numbers of three digits or more. A tool that writes a value in another form loses it by this count, although the value is the same. It does not measure whether a model reads a notation correctly. The release of flavors is 0.1.0, and the program says 1.0.0 when asked. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 3,097 of 3,097 (100.0%) | 65,996 | the reference | 66,415 | the reference | 211,855 | the reference |
| jq-compact | information still visible: 3,097 of 3,097 (100.0%) | 48,687 | -27.1% (-31.4% to -23.4%) | 48,632 | -28.0% (-32.5% to -24.1%) | 164,100 | -25.2% (-35.0% to -19.7%) |
| toon | information still visible: 3,097 of 3,097 (100.0%) | 50,532 | -23.8% (-28.2% to -19.7%) | 50,951 | -23.8% (-28.4% to -19.5%) | 162,815 | -27.1% (-33.7% to -21.7%) |
| yaml | information still visible: 3,097 of 3,097 (100.0%) | 53,993 | -18.1% (-22.1% to -14.5%) | 54,405 | -17.9% (-22.0% to -14.3%) | 177,917 | -19.9% (-25.6% to -15.4%) |
| flavors | information still visible: 3,097 of 3,097 (100.0%) | 48,240 | -33.4% (-38.7% to -28.1%) | 48,253 | -34.0% (-39.4% to -28.7%) | 153,475 | -35.5% (-44.6% to -28.3%) |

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

**Main questions and second questions.** This case named its main questions before anything was recorded. A false find among them comes in at most 5 of 100 cases like this one. The second questions are corrected apart and have the same limit again, so together the two can come near 10 of 100. A second question never proves what this case set out to prove.

### toon vs jq-compact

**Main question**, named before the recording.

**Thesis.** TOON is smaller than JSON with only the spacing removed, and keeps every value.

**Verdict: increase not proven: worse in most of the examples that changed (6 did not), but the average may not have moved.**

**Quality first**

- information still visible: 3,097 of 3,097 (100.0%), against 3,097 of 3,097 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically +4.5%; 95% interval: -0.4% to +8.1%
- same exit code as the original in 40 of 40

**Evidence against it, or that weakens it**

- better in 7 items, worse in 27, equal in 6 (a change of less than 1% counts as equal); a fair coin would split 34 items at least this unevenly with probability 0.0008
- tokens_cl100k: +6.0% (+0.8% to +10.1%), longer text
- bytes: -2.6% (-8.3% to +1.7%), not proven

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 38 of 40 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0272 in 10,000 random draws, which **disagrees**
- count tokens with a second counter: worsens
- ask all 2 questions of this test at once: the coin test becomes 0.0008

**What would change the answer on tokens:** an interval entirely on one side of 0%.

**What this test could have seen on tokens:** a real change of -8.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once.

### toon vs raw

**Second question.**

**Thesis.** TOON makes the file smaller than it is in the project, and keeps every value.

**Verdict: shorter text in most of the examples that changed (1 did not), and quality held.**

**Quality first**

- information still visible: 3,097 of 3,097 (100.0%), against 3,097 of 3,097 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -23.8%; 95% interval: -28.2% to -19.7%
- better in 39 items, worse in 0, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 39 items at least this unevenly with probability < 0.0001
- same exit code as the original in 40 of 40
- tokens_cl100k: -23.8% (-28.4% to -19.5%), shorter text
- bytes: -27.1% (-33.7% to -21.7%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 40 of 40 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- count tokens with a second counter: improves
- ask all 3 second questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -19.7%).

**What this test could have seen on tokens:** a real change of -14.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 second questions at once.

### flavors vs jq-compact

**Main question**, named before the recording.

**Thesis.** Our flavour is smaller than JSON with only the spacing removed, and keeps every value.

**Verdict: shorter text in most of the examples that changed (14 did not), and quality held.**

**Quality first**

- information still visible: 3,097 of 3,097 (100.0%), against 3,097 of 3,097 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -8.6%; 95% interval: -13.6% to -3.0%
- better in 24 items, worse in 2, equal in 14 (a change of less than 1% counts as equal); a fair coin would split 26 items at least this unevenly with probability < 0.0001
- same exit code as the original in 40 of 40
- tokens_cl100k: -8.3% (-13.3% to -2.9%), shorter text
- bytes: -13.9% (-20.0% to -8.1%), shorter text

**Evidence against it, or that weakens it**

- 14 of 40 items changed by less than that; the median change is -5.1%

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 40 of 40 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0016 in 10,000 random draws, which agrees
- count tokens with a second counter: improves
- ask all 2 questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -3.0%).

**What this test could have seen on tokens:** a real change of -12.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once.

### flavors vs toon

**Second question.**

**Thesis.** Our flavour is smaller than TOON, and keeps every value.

**Verdict: shorter text in most of the examples that changed (7 did not), and quality held.**

**Quality first**

- information still visible: 3,097 of 3,097 (100.0%), against 3,097 of 3,097 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -12.6%; 95% interval: -18.3% to -6.7%
- better in 31 items, worse in 2, equal in 7 (a change of less than 1% counts as equal); a fair coin would split 33 items at least this unevenly with probability < 0.0001
- same exit code as the original in 40 of 40
- tokens_cl100k: -13.5% (-19.1% to -7.5%), shorter text
- bytes: -11.5% (-19.3% to -5.1%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 40 of 40 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- count tokens with a second counter: improves
- ask all 3 second questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -6.7%).

**What this test could have seen on tokens:** a real change of -14.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 second questions at once.

### yaml vs raw

**Second question.**

**Thesis.** YAML makes the file smaller than it is in the project, and keeps every value.

**Verdict: shorter text in most of the examples that changed (1 did not), and quality held.**

**Quality first**

- information still visible: 3,097 of 3,097 (100.0%), against 3,097 of 3,097 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -18.1%; 95% interval: -22.1% to -14.5%
- better in 38 items, worse in 1, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 39 items at least this unevenly with probability < 0.0001
- same exit code as the original in 40 of 40
- tokens_cl100k: -17.9% (-22.0% to -14.3%), shorter text
- bytes: -19.9% (-25.6% to -15.4%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 40 of 40 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- count tokens with a second counter: improves
- ask all 3 second questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -14.5%).

**What this test could have seen on tokens:** a real change of -10.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| toon vs jq-compact | information still visible | 3,097 of 3,097 (100.0%) | 3,097 of 3,097 (100.0%) | 0.0 points, everything counted | 0 / 0 / 3,097 | everything counted | **held** |
| toon vs raw | information still visible | 3,097 of 3,097 (100.0%) | 3,097 of 3,097 (100.0%) | 0.0 points, everything counted | 0 / 0 / 3,097 | everything counted | **held** |
| flavors vs jq-compact | information still visible | 3,097 of 3,097 (100.0%) | 3,097 of 3,097 (100.0%) | 0.0 points, everything counted | 0 / 0 / 3,097 | everything counted | **held** |
| flavors vs toon | information still visible | 3,097 of 3,097 (100.0%) | 3,097 of 3,097 (100.0%) | 0.0 points, everything counted | 0 / 0 / 3,097 | everything counted | **held** |
| yaml vs raw | information still visible | 3,097 of 3,097 (100.0%) | 3,097 of 3,097 (100.0%) | 0.0 points, everything counted | 0 / 0 / 3,097 | everything counted | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| toon vs jq-compact | tokens | 48,687 | 50,532 | +3.8% | +8.0% | +4.5% | -0.4% to +8.1% | 7 / 27 / 6 | 0.0008 | 0 | not proven |
| toon vs jq-compact | tokens_cl100k | 48,632 | 50,951 | +4.8% | +10.1% | +6.0% | +0.8% to +10.1% | 7 / 30 / 3 | 0.0002 | 0 | longer text |
| toon vs jq-compact | bytes | 164,100 | 162,815 | -0.8% | -0.2% | -2.6% | -8.3% to +1.7% | 15 / 16 / 9 | 1.0000 | 0 | not proven |
| toon vs raw | tokens | 65,996 | 50,532 | -23.4% | -20.0% | -23.8% | -28.2% to -19.7% | 39 / 0 / 1 | < 0.0001 | 0 | shorter text |
| toon vs raw | tokens_cl100k | 66,415 | 50,951 | -23.3% | -19.7% | -23.8% | -28.4% to -19.5% | 39 / 0 / 1 | < 0.0001 | 0 | shorter text |
| toon vs raw | bytes | 211,855 | 162,815 | -23.1% | -22.1% | -27.1% | -33.7% to -21.7% | 39 / 0 / 1 | < 0.0001 | 0 | shorter text |
| flavors vs jq-compact | tokens | 48,687 | 48,240 | -0.9% | -5.1% | -8.6% | -13.6% to -3.0% | 24 / 2 / 14 | < 0.0001 | 0 | shorter text |
| flavors vs jq-compact | tokens_cl100k | 48,632 | 48,253 | -0.8% | -4.8% | -8.3% | -13.3% to -2.9% | 24 / 2 / 14 | < 0.0001 | 0 | shorter text |
| flavors vs jq-compact | bytes | 164,100 | 153,475 | -6.5% | -6.6% | -13.9% | -20.0% to -8.1% | 26 / 1 / 13 | < 0.0001 | 0 | shorter text |
| flavors vs toon | tokens | 50,532 | 48,240 | -4.5% | -10.5% | -12.6% | -18.3% to -6.7% | 31 / 2 / 7 | < 0.0001 | 0 | shorter text |
| flavors vs toon | tokens_cl100k | 50,951 | 48,253 | -5.3% | -10.6% | -13.5% | -19.1% to -7.5% | 33 / 2 / 5 | < 0.0001 | 0 | shorter text |
| flavors vs toon | bytes | 162,815 | 153,475 | -5.7% | -3.4% | -11.5% | -19.3% to -5.1% | 24 / 9 / 7 | 0.0135 | 0 | shorter text |
| yaml vs raw | tokens | 65,996 | 53,993 | -18.2% | -17.6% | -18.1% | -22.1% to -14.5% | 38 / 1 / 1 | < 0.0001 | 0 | shorter text |
| yaml vs raw | tokens_cl100k | 66,415 | 54,405 | -18.1% | -17.3% | -17.9% | -22.0% to -14.3% | 38 / 1 / 1 | < 0.0001 | 0 | shorter text |
| yaml vs raw | bytes | 211,855 | 177,917 | -16.0% | -17.7% | -19.9% | -25.6% to -15.4% | 37 / 2 / 1 | < 0.0001 | 0 | shorter text |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | jq-compact | toon | yaml | flavors | raw: facts | jq-compact: facts | toon: facts | yaml: facts | flavors: facts |
|---|---|---|---|---|---|---|---|---|---|---|
| `morluto_rea` | [1,128](evidence/json-in-projects/morluto_rea.raw.txt) | [788](evidence/json-in-projects/morluto_rea.jq-compact.txt) | [888](evidence/json-in-projects/morluto_rea.toon.txt) | [906](evidence/json-in-projects/morluto_rea.yaml.txt) | [594](evidence/json-in-projects/morluto_rea.flavors.txt) | 57 of 57 | 57 of 57 | 57 of 57 | 57 of 57 | 57 of 57 |
| `freecodecamp_freecodecamp` | [1,732](evidence/json-in-projects/freecodecamp_freecodecamp.raw.txt) | [1,207](evidence/json-in-projects/freecodecamp_freecodecamp.jq-compact.txt) | [1,107](evidence/json-in-projects/freecodecamp_freecodecamp.toon.txt) | [1,410](evidence/json-in-projects/freecodecamp_freecodecamp.yaml.txt) | [1,008](evidence/json-in-projects/freecodecamp_freecodecamp.flavors.txt) | 64 of 64 | 64 of 64 | 64 of 64 | 64 of 64 | 64 of 64 |
| `openclaw_openclaw` | [660](evidence/json-in-projects/openclaw_openclaw.raw.txt) | [434](evidence/json-in-projects/openclaw_openclaw.jq-compact.txt) | [482](evidence/json-in-projects/openclaw_openclaw.toon.txt) | [479](evidence/json-in-projects/openclaw_openclaw.yaml.txt) | [412](evidence/json-in-projects/openclaw_openclaw.flavors.txt) | 67 of 67 | 67 of 67 | 67 of 67 | 67 of 67 | 67 of 67 |
| `mattpocock_skills` | [430](evidence/json-in-projects/mattpocock_skills.raw.txt) | [351](evidence/json-in-projects/mattpocock_skills.jq-compact.txt) | [357](evidence/json-in-projects/mattpocock_skills.toon.txt) | [418](evidence/json-in-projects/mattpocock_skills.yaml.txt) | [352](evidence/json-in-projects/mattpocock_skills.flavors.txt) | 22 of 22 | 22 of 22 | 22 of 22 | 22 of 22 | 22 of 22 |
| `obra_superpowers` | 785 | 699 | 705 | 715 | 698 | 57 of 57 | 57 of 57 | 57 of 57 | 57 of 57 | 57 of 57 |
| `vinta_awesome_python` | 1,496 | 1,155 | 1,265 | 1,225 | 847 | 105 of 105 | 105 of 105 | 105 of 105 | 105 of 105 | 105 of 105 |
| `affaan_m_ecc` | [384](evidence/json-in-projects/affaan_m_ecc.raw.txt) | [289](evidence/json-in-projects/affaan_m_ecc.jq-compact.txt) | [306](evidence/json-in-projects/affaan_m_ecc.toon.txt) | [306](evidence/json-in-projects/affaan_m_ecc.yaml.txt) | [269](evidence/json-in-projects/affaan_m_ecc.flavors.txt) | 34 of 34 | 34 of 34 | 34 of 34 | 34 of 34 | 34 of 34 |
| `deepseek_ai_deepseek_harness` | [516](evidence/json-in-projects/deepseek_ai_deepseek_harness.raw.txt) | [309](evidence/json-in-projects/deepseek_ai_deepseek_harness.jq-compact.txt) | [284](evidence/json-in-projects/deepseek_ai_deepseek_harness.toon.txt) | [373](evidence/json-in-projects/deepseek_ai_deepseek_harness.yaml.txt) | [253](evidence/json-in-projects/deepseek_ai_deepseek_harness.flavors.txt) | 13 of 13 | 13 of 13 | 13 of 13 | 13 of 13 | 13 of 13 |
| `nousresearch_hermes_agent` | 1,246 | 918 | 991 | 1,026 | 881 | 82 of 82 | 82 of 82 | 82 of 82 | 82 of 82 | 82 of 82 |
| `torvalds_linux` | 2,506 | 1,903 | 2,187 | 2,162 | 1,451 | 49 of 49 | 49 of 49 | 49 of 49 | 49 of 49 | 49 of 49 |
| `react_react` | [527](evidence/json-in-projects/react_react.raw.txt) | [406](evidence/json-in-projects/react_react.jq-compact.txt) | [449](evidence/json-in-projects/react_react.toon.txt) | [428](evidence/json-in-projects/react_react.yaml.txt) | [406](evidence/json-in-projects/react_react.flavors.txt) | 48 of 48 | 48 of 48 | 48 of 48 | 48 of 48 | 48 of 48 |
| `anomalyco_opencode` | [1,619](evidence/json-in-projects/anomalyco_opencode.raw.txt) | [1,459](evidence/json-in-projects/anomalyco_opencode.jq-compact.txt) | [1,499](evidence/json-in-projects/anomalyco_opencode.toon.txt) | [1,493](evidence/json-in-projects/anomalyco_opencode.yaml.txt) | [1,459](evidence/json-in-projects/anomalyco_opencode.flavors.txt) | 75 of 75 | 75 of 75 | 75 of 75 | 75 of 75 | 75 of 75 |
| `firecrawl_firecrawl` | 1,196 | 962 | 1,085 | 1,049 | 797 | 25 of 25 | 25 of 25 | 25 of 25 | 25 of 25 | 25 of 25 |
| `stablyai_orca` | [2,409](evidence/json-in-projects/stablyai_orca.raw.txt) | [2,226](evidence/json-in-projects/stablyai_orca.jq-compact.txt) | [2,119](evidence/json-in-projects/stablyai_orca.toon.txt) | [2,295](evidence/json-in-projects/stablyai_orca.yaml.txt) | [2,110](evidence/json-in-projects/stablyai_orca.flavors.txt) | 20 of 20 | 20 of 20 | 20 of 20 | 20 of 20 | 20 of 20 |
| `yt_dlp_yt_dlp` | [530](evidence/json-in-projects/yt_dlp_yt_dlp.raw.txt) | [313](evidence/json-in-projects/yt_dlp_yt_dlp.jq-compact.txt) | [362](evidence/json-in-projects/yt_dlp_yt_dlp.toon.txt) | [360](evidence/json-in-projects/yt_dlp_yt_dlp.yaml.txt) | [264](evidence/json-in-projects/yt_dlp_yt_dlp.flavors.txt) | 20 of 20 | 20 of 20 | 20 of 20 | 20 of 20 | 20 of 20 |
| `n8n_io_n8n` | 860 | 427 | 476 | 497 | 380 | 41 of 41 | 41 of 41 | 41 of 41 | 41 of 41 | 41 of 41 |
| `anthropics_skills` | 522 | 384 | 424 | 446 | 346 | 40 of 40 | 40 of 40 | 40 of 40 | 40 of 40 | 40 of 40 |
| `vuejs_vue` | [1,518](evidence/json-in-projects/vuejs_vue.raw.txt) | [1,227](evidence/json-in-projects/vuejs_vue.jq-compact.txt) | [1,340](evidence/json-in-projects/vuejs_vue.toon.txt) | [1,301](evidence/json-in-projects/vuejs_vue.yaml.txt) | [1,226](evidence/json-in-projects/vuejs_vue.flavors.txt) | 112 of 112 | 112 of 112 | 112 of 112 | 112 of 112 | 112 of 112 |
| `microsoft_markitdown` | [2,623](evidence/json-in-projects/microsoft_markitdown.raw.txt) | [2,596](evidence/json-in-projects/microsoft_markitdown.jq-compact.txt) | [2,600](evidence/json-in-projects/microsoft_markitdown.toon.txt) | [2,607](evidence/json-in-projects/microsoft_markitdown.yaml.txt) | [2,596](evidence/json-in-projects/microsoft_markitdown.flavors.txt) | 14 of 14 | 14 of 14 | 14 of 14 | 14 of 14 | 14 of 14 |
| `tensorflow_tensorflow` | [486](evidence/json-in-projects/tensorflow_tensorflow.raw.txt) | [211](evidence/json-in-projects/tensorflow_tensorflow.jq-compact.txt) | [294](evidence/json-in-projects/tensorflow_tensorflow.toon.txt) | [372](evidence/json-in-projects/tensorflow_tensorflow.yaml.txt) | [175](evidence/json-in-projects/tensorflow_tensorflow.flavors.txt) | 14 of 14 | 14 of 14 | 14 of 14 | 14 of 14 | 14 of 14 |
| `ultraworkers_claw_code` | [876](evidence/json-in-projects/ultraworkers_claw_code.raw.txt) | [590](evidence/json-in-projects/ultraworkers_claw_code.jq-compact.txt) | [643](evidence/json-in-projects/ultraworkers_claw_code.toon.txt) | [652](evidence/json-in-projects/ultraworkers_claw_code.yaml.txt) | [521](evidence/json-in-projects/ultraworkers_claw_code.flavors.txt) | 47 of 47 | 47 of 47 | 47 of 47 | 47 of 47 | 47 of 47 |
| `ollama_ollama` | [6,786](evidence/json-in-projects/ollama_ollama.raw.txt) | [3,653](evidence/json-in-projects/ollama_ollama.jq-compact.txt) | [3,652](evidence/json-in-projects/ollama_ollama.toon.txt) | [3,571](evidence/json-in-projects/ollama_ollama.yaml.txt) | [6,729](evidence/json-in-projects/ollama_ollama.flavors.txt) | 39 of 39 | 39 of 39 | 39 of 39 | 39 of 39 | 39 of 39 |
| `significant_gravitas_autogpt` | 1,257 | 880 | 1,022 | 1,016 | 442 | 47 of 47 | 47 of 47 | 47 of 47 | 47 of 47 | 47 of 47 |
| `cyc2018_cs_notes` | 6,528 | 3,529 | 4,003 | 4,045 | 3,529 | 423 of 423 | 423 of 423 | 423 of 423 | 423 of 423 | 423 of 423 |
| `flutter_flutter` | [1,045](evidence/json-in-projects/flutter_flutter.raw.txt) | [811](evidence/json-in-projects/flutter_flutter.jq-compact.txt) | [935](evidence/json-in-projects/flutter_flutter.toon.txt) | [935](evidence/json-in-projects/flutter_flutter.yaml.txt) | [812](evidence/json-in-projects/flutter_flutter.flavors.txt) | 143 of 143 | 143 of 143 | 143 of 143 | 143 of 143 | 143 of 143 |
| `f_prompts_chat` | 806 | 599 | 601 | 659 | 565 | 64 of 64 | 64 of 64 | 64 of 64 | 64 of 64 | 64 of 64 |
| `msitarzewski_agency_agents` | [1,458](evidence/json-in-projects/msitarzewski_agency_agents.raw.txt) | [1,070](evidence/json-in-projects/msitarzewski_agency_agents.jq-compact.txt) | [1,157](evidence/json-in-projects/msitarzewski_agency_agents.toon.txt) | [1,250](evidence/json-in-projects/msitarzewski_agency_agents.yaml.txt) | [1,035](evidence/json-in-projects/msitarzewski_agency_agents.flavors.txt) | 94 of 94 | 94 of 94 | 94 of 94 | 94 of 94 | 94 of 94 |
| `twbs_bootstrap` | [1,132](evidence/json-in-projects/twbs_bootstrap.raw.txt) | [722](evidence/json-in-projects/twbs_bootstrap.jq-compact.txt) | [681](evidence/json-in-projects/twbs_bootstrap.toon.txt) | [1,090](evidence/json-in-projects/twbs_bootstrap.yaml.txt) | [722](evidence/json-in-projects/twbs_bootstrap.flavors.txt) | 202 of 202 | 202 of 202 | 202 of 202 | 202 of 202 | 202 of 202 |
| `nextlevelbuilder_ui_ux_pro_max_skill` | [1,959](evidence/json-in-projects/nextlevelbuilder_ui_ux_pro_max_skill.raw.txt) | [1,321](evidence/json-in-projects/nextlevelbuilder_ui_ux_pro_max_skill.jq-compact.txt) | [1,215](evidence/json-in-projects/nextlevelbuilder_ui_ux_pro_max_skill.toon.txt) | [1,555](evidence/json-in-projects/nextlevelbuilder_ui_ux_pro_max_skill.yaml.txt) | [1,097](evidence/json-in-projects/nextlevelbuilder_ui_ux_pro_max_skill.flavors.txt) | 99 of 99 | 99 of 99 | 99 of 99 | 99 of 99 | 99 of 99 |
| `huggingface_transformers` | [5,217](evidence/json-in-projects/huggingface_transformers.raw.txt) | [4,692](evidence/json-in-projects/huggingface_transformers.jq-compact.txt) | [4,733](evidence/json-in-projects/huggingface_transformers.toon.txt) | [6,235](evidence/json-in-projects/huggingface_transformers.yaml.txt) | [4,692](evidence/json-in-projects/huggingface_transformers.flavors.txt) | 175 of 175 | 175 of 175 | 175 of 175 | 175 of 175 | 175 of 175 |
| `clash_verge_rev_clash_verge_rev` | 733 | 542 | 588 | 581 | 557 | 99 of 99 | 99 of 99 | 99 of 99 | 99 of 99 | 99 of 99 |
| `graphify_labs_graphify` | [831](evidence/json-in-projects/graphify_labs_graphify.raw.txt) | [667](evidence/json-in-projects/graphify_labs_graphify.jq-compact.txt) | [436](evidence/json-in-projects/graphify_labs_graphify.toon.txt) | [761](evidence/json-in-projects/graphify_labs_graphify.yaml.txt) | [438](evidence/json-in-projects/graphify_labs_graphify.flavors.txt) | 30 of 30 | 30 of 30 | 30 of 30 | 30 of 30 | 30 of 30 |
| `farion1231_cc_switch` | 742 | 562 | 587 | 620 | 562 | 77 of 77 | 77 of 77 | 77 of 77 | 77 of 77 | 77 of 77 |
| `langgenius_dify` | [363](evidence/json-in-projects/langgenius_dify.raw.txt) | [296](evidence/json-in-projects/langgenius_dify.jq-compact.txt) | [297](evidence/json-in-projects/langgenius_dify.toon.txt) | [291](evidence/json-in-projects/langgenius_dify.yaml.txt) | [296](evidence/json-in-projects/langgenius_dify.flavors.txt) | 27 of 27 | 27 of 27 | 27 of 27 | 27 of 27 | 27 of 27 |
| `open_webui_open_webui` | 2,789 | 2,231 | 2,467 | 2,392 | 2,230 | 145 of 145 | 145 of 145 | 145 of 145 | 145 of 145 | 145 of 145 |
| `snailclimb_javaguide` | 965 | 777 | 867 | 838 | 777 | 82 of 82 | 82 of 82 | 82 of 82 | 82 of 82 | 82 of 82 |
| `langflow_ai_langflow` | [4,431](evidence/json-in-projects/langflow_ai_langflow.raw.txt) | [3,810](evidence/json-in-projects/langflow_ai_langflow.jq-compact.txt) | [4,044](evidence/json-in-projects/langflow_ai_langflow.toon.txt) | [3,683](evidence/json-in-projects/langflow_ai_langflow.yaml.txt) | [3,594](evidence/json-in-projects/langflow_ai_langflow.flavors.txt) | 121 of 121 | 121 of 121 | 121 of 121 | 121 of 121 | 121 of 121 |
| `github_spec_kit` | [490](evidence/json-in-projects/github_spec_kit.raw.txt) | [352](evidence/json-in-projects/github_spec_kit.jq-compact.txt) | [396](evidence/json-in-projects/github_spec_kit.toon.txt) | [404](evidence/json-in-projects/github_spec_kit.yaml.txt) | [308](evidence/json-in-projects/github_spec_kit.flavors.txt) | 46 of 46 | 46 of 46 | 46 of 46 | 46 of 46 | 46 of 46 |
| `comfy_org_comfyui` | 2,355 | 1,901 | 1,459 | 1,987 | 1,450 | 58 of 58 | 58 of 58 | 58 of 58 | 58 of 58 | 58 of 58 |
| `langchain_ai_langchain` | [2,060](evidence/json-in-projects/langchain_ai_langchain.raw.txt) | [1,418](evidence/json-in-projects/langchain_ai_langchain.jq-compact.txt) | [1,529](evidence/json-in-projects/langchain_ai_langchain.toon.txt) | [1,560](evidence/json-in-projects/langchain_ai_langchain.yaml.txt) | [1,360](evidence/json-in-projects/langchain_ai_langchain.flavors.txt) | 120 of 120 | 120 of 120 | 120 of 120 | 120 of 120 | 120 of 120 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, or that comes from a project without a permissive licence, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run json-in-projects` writes it to `.cache/withheld/json-in-projects/` on your computer.

## Exact commands

| Item | raw | jq-compact | toon | yaml | flavors |
|---|---|---|---|---|---|
| `morluto_rea` | <code>cat /inputs/morluto_rea/morluto_rea</code> | <code>jq -c . /inputs/morluto_rea/morluto_rea</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/morluto_rea/morluto_rea</code> | <code>yq -p json -o yaml /inputs/morluto_rea/morluto_rea</code> | <code>flavors json &lt; /inputs/morluto_rea/morluto_rea</code> |
| `freecodecamp_freecodecamp` | <code>cat /inputs/freecodecamp_freecodecamp/freecodecamp_freecodecamp</code> | <code>jq -c . /inputs/freecodecamp_freecodecamp/freecodecamp_freecodecamp</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/freecodecamp_freecodecamp/freecodecamp_freecodecamp</code> | <code>yq -p json -o yaml /inputs/freecodecamp_freecodecamp/freecodecamp_freecodecamp</code> | <code>flavors json &lt; /inputs/freecodecamp_freecodecamp/freecodecamp_freecodecamp</code> |
| `openclaw_openclaw` | <code>cat /inputs/openclaw_openclaw/openclaw_openclaw</code> | <code>jq -c . /inputs/openclaw_openclaw/openclaw_openclaw</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/openclaw_openclaw/openclaw_openclaw</code> | <code>yq -p json -o yaml /inputs/openclaw_openclaw/openclaw_openclaw</code> | <code>flavors json &lt; /inputs/openclaw_openclaw/openclaw_openclaw</code> |
| `mattpocock_skills` | <code>cat /inputs/mattpocock_skills/mattpocock_skills</code> | <code>jq -c . /inputs/mattpocock_skills/mattpocock_skills</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/mattpocock_skills/mattpocock_skills</code> | <code>yq -p json -o yaml /inputs/mattpocock_skills/mattpocock_skills</code> | <code>flavors json &lt; /inputs/mattpocock_skills/mattpocock_skills</code> |
| `obra_superpowers` | <code>cat /inputs/obra_superpowers/obra_superpowers</code> | <code>jq -c . /inputs/obra_superpowers/obra_superpowers</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/obra_superpowers/obra_superpowers</code> | <code>yq -p json -o yaml /inputs/obra_superpowers/obra_superpowers</code> | <code>flavors json &lt; /inputs/obra_superpowers/obra_superpowers</code> |
| `vinta_awesome_python` | <code>cat /inputs/vinta_awesome_python/vinta_awesome_python</code> | <code>jq -c . /inputs/vinta_awesome_python/vinta_awesome_python</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/vinta_awesome_python/vinta_awesome_python</code> | <code>yq -p json -o yaml /inputs/vinta_awesome_python/vinta_awesome_python</code> | <code>flavors json &lt; /inputs/vinta_awesome_python/vinta_awesome_python</code> |
| `affaan_m_ecc` | <code>cat /inputs/affaan_m_ecc/affaan_m_ecc</code> | <code>jq -c . /inputs/affaan_m_ecc/affaan_m_ecc</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/affaan_m_ecc/affaan_m_ecc</code> | <code>yq -p json -o yaml /inputs/affaan_m_ecc/affaan_m_ecc</code> | <code>flavors json &lt; /inputs/affaan_m_ecc/affaan_m_ecc</code> |
| `deepseek_ai_deepseek_harness` | <code>cat /inputs/deepseek_ai_deepseek_harness/deepseek_ai_deepseek_harness</code> | <code>jq -c . /inputs/deepseek_ai_deepseek_harness/deepseek_ai_deepseek_harness</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/deepseek_ai_deepseek_harness/deepseek_ai_deepseek_harness</code> | <code>yq -p json -o yaml /inputs/deepseek_ai_deepseek_harness/deepseek_ai_deepseek_harness</code> | <code>flavors json &lt; /inputs/deepseek_ai_deepseek_harness/deepseek_ai_deepseek_harness</code> |
| `nousresearch_hermes_agent` | <code>cat /inputs/nousresearch_hermes_agent/nousresearch_hermes_agent</code> | <code>jq -c . /inputs/nousresearch_hermes_agent/nousresearch_hermes_agent</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/nousresearch_hermes_agent/nousresearch_hermes_agent</code> | <code>yq -p json -o yaml /inputs/nousresearch_hermes_agent/nousresearch_hermes_agent</code> | <code>flavors json &lt; /inputs/nousresearch_hermes_agent/nousresearch_hermes_agent</code> |
| `torvalds_linux` | <code>cat /inputs/torvalds_linux/torvalds_linux</code> | <code>jq -c . /inputs/torvalds_linux/torvalds_linux</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/torvalds_linux/torvalds_linux</code> | <code>yq -p json -o yaml /inputs/torvalds_linux/torvalds_linux</code> | <code>flavors json &lt; /inputs/torvalds_linux/torvalds_linux</code> |
| `react_react` | <code>cat /inputs/react_react/react_react</code> | <code>jq -c . /inputs/react_react/react_react</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/react_react/react_react</code> | <code>yq -p json -o yaml /inputs/react_react/react_react</code> | <code>flavors json &lt; /inputs/react_react/react_react</code> |
| `anomalyco_opencode` | <code>cat /inputs/anomalyco_opencode/anomalyco_opencode</code> | <code>jq -c . /inputs/anomalyco_opencode/anomalyco_opencode</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/anomalyco_opencode/anomalyco_opencode</code> | <code>yq -p json -o yaml /inputs/anomalyco_opencode/anomalyco_opencode</code> | <code>flavors json &lt; /inputs/anomalyco_opencode/anomalyco_opencode</code> |
| `firecrawl_firecrawl` | <code>cat /inputs/firecrawl_firecrawl/firecrawl_firecrawl</code> | <code>jq -c . /inputs/firecrawl_firecrawl/firecrawl_firecrawl</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/firecrawl_firecrawl/firecrawl_firecrawl</code> | <code>yq -p json -o yaml /inputs/firecrawl_firecrawl/firecrawl_firecrawl</code> | <code>flavors json &lt; /inputs/firecrawl_firecrawl/firecrawl_firecrawl</code> |
| `stablyai_orca` | <code>cat /inputs/stablyai_orca/stablyai_orca</code> | <code>jq -c . /inputs/stablyai_orca/stablyai_orca</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/stablyai_orca/stablyai_orca</code> | <code>yq -p json -o yaml /inputs/stablyai_orca/stablyai_orca</code> | <code>flavors json &lt; /inputs/stablyai_orca/stablyai_orca</code> |
| `yt_dlp_yt_dlp` | <code>cat /inputs/yt_dlp_yt_dlp/yt_dlp_yt_dlp</code> | <code>jq -c . /inputs/yt_dlp_yt_dlp/yt_dlp_yt_dlp</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/yt_dlp_yt_dlp/yt_dlp_yt_dlp</code> | <code>yq -p json -o yaml /inputs/yt_dlp_yt_dlp/yt_dlp_yt_dlp</code> | <code>flavors json &lt; /inputs/yt_dlp_yt_dlp/yt_dlp_yt_dlp</code> |
| `n8n_io_n8n` | <code>cat /inputs/n8n_io_n8n/n8n_io_n8n</code> | <code>jq -c . /inputs/n8n_io_n8n/n8n_io_n8n</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/n8n_io_n8n/n8n_io_n8n</code> | <code>yq -p json -o yaml /inputs/n8n_io_n8n/n8n_io_n8n</code> | <code>flavors json &lt; /inputs/n8n_io_n8n/n8n_io_n8n</code> |
| `anthropics_skills` | <code>cat /inputs/anthropics_skills/anthropics_skills</code> | <code>jq -c . /inputs/anthropics_skills/anthropics_skills</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/anthropics_skills/anthropics_skills</code> | <code>yq -p json -o yaml /inputs/anthropics_skills/anthropics_skills</code> | <code>flavors json &lt; /inputs/anthropics_skills/anthropics_skills</code> |
| `vuejs_vue` | <code>cat /inputs/vuejs_vue/vuejs_vue</code> | <code>jq -c . /inputs/vuejs_vue/vuejs_vue</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/vuejs_vue/vuejs_vue</code> | <code>yq -p json -o yaml /inputs/vuejs_vue/vuejs_vue</code> | <code>flavors json &lt; /inputs/vuejs_vue/vuejs_vue</code> |
| `microsoft_markitdown` | <code>cat /inputs/microsoft_markitdown/microsoft_markitdown</code> | <code>jq -c . /inputs/microsoft_markitdown/microsoft_markitdown</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/microsoft_markitdown/microsoft_markitdown</code> | <code>yq -p json -o yaml /inputs/microsoft_markitdown/microsoft_markitdown</code> | <code>flavors json &lt; /inputs/microsoft_markitdown/microsoft_markitdown</code> |
| `tensorflow_tensorflow` | <code>cat /inputs/tensorflow_tensorflow/tensorflow_tensorflow</code> | <code>jq -c . /inputs/tensorflow_tensorflow/tensorflow_tensorflow</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/tensorflow_tensorflow/tensorflow_tensorflow</code> | <code>yq -p json -o yaml /inputs/tensorflow_tensorflow/tensorflow_tensorflow</code> | <code>flavors json &lt; /inputs/tensorflow_tensorflow/tensorflow_tensorflow</code> |
| `ultraworkers_claw_code` | <code>cat /inputs/ultraworkers_claw_code/ultraworkers_claw_code</code> | <code>jq -c . /inputs/ultraworkers_claw_code/ultraworkers_claw_code</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/ultraworkers_claw_code/ultraworkers_claw_code</code> | <code>yq -p json -o yaml /inputs/ultraworkers_claw_code/ultraworkers_claw_code</code> | <code>flavors json &lt; /inputs/ultraworkers_claw_code/ultraworkers_claw_code</code> |
| `ollama_ollama` | <code>cat /inputs/ollama_ollama/ollama_ollama</code> | <code>jq -c . /inputs/ollama_ollama/ollama_ollama</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/ollama_ollama/ollama_ollama</code> | <code>yq -p json -o yaml /inputs/ollama_ollama/ollama_ollama</code> | <code>flavors json &lt; /inputs/ollama_ollama/ollama_ollama</code> |
| `significant_gravitas_autogpt` | <code>cat /inputs/significant_gravitas_autogpt/significant_gravitas_autogpt</code> | <code>jq -c . /inputs/significant_gravitas_autogpt/significant_gravitas_autogpt</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/significant_gravitas_autogpt/significant_gravitas_autogpt</code> | <code>yq -p json -o yaml /inputs/significant_gravitas_autogpt/significant_gravitas_autogpt</code> | <code>flavors json &lt; /inputs/significant_gravitas_autogpt/significant_gravitas_autogpt</code> |
| `cyc2018_cs_notes` | <code>cat /inputs/cyc2018_cs_notes/cyc2018_cs_notes</code> | <code>jq -c . /inputs/cyc2018_cs_notes/cyc2018_cs_notes</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/cyc2018_cs_notes/cyc2018_cs_notes</code> | <code>yq -p json -o yaml /inputs/cyc2018_cs_notes/cyc2018_cs_notes</code> | <code>flavors json &lt; /inputs/cyc2018_cs_notes/cyc2018_cs_notes</code> |
| `flutter_flutter` | <code>cat /inputs/flutter_flutter/flutter_flutter</code> | <code>jq -c . /inputs/flutter_flutter/flutter_flutter</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/flutter_flutter/flutter_flutter</code> | <code>yq -p json -o yaml /inputs/flutter_flutter/flutter_flutter</code> | <code>flavors json &lt; /inputs/flutter_flutter/flutter_flutter</code> |
| `f_prompts_chat` | <code>cat /inputs/f_prompts_chat/f_prompts_chat</code> | <code>jq -c . /inputs/f_prompts_chat/f_prompts_chat</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/f_prompts_chat/f_prompts_chat</code> | <code>yq -p json -o yaml /inputs/f_prompts_chat/f_prompts_chat</code> | <code>flavors json &lt; /inputs/f_prompts_chat/f_prompts_chat</code> |
| `msitarzewski_agency_agents` | <code>cat /inputs/msitarzewski_agency_agents/msitarzewski_agency_agents</code> | <code>jq -c . /inputs/msitarzewski_agency_agents/msitarzewski_agency_agents</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/msitarzewski_agency_agents/msitarzewski_agency_agents</code> | <code>yq -p json -o yaml /inputs/msitarzewski_agency_agents/msitarzewski_agency_agents</code> | <code>flavors json &lt; /inputs/msitarzewski_agency_agents/msitarzewski_agency_agents</code> |
| `twbs_bootstrap` | <code>cat /inputs/twbs_bootstrap/twbs_bootstrap</code> | <code>jq -c . /inputs/twbs_bootstrap/twbs_bootstrap</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/twbs_bootstrap/twbs_bootstrap</code> | <code>yq -p json -o yaml /inputs/twbs_bootstrap/twbs_bootstrap</code> | <code>flavors json &lt; /inputs/twbs_bootstrap/twbs_bootstrap</code> |
| `nextlevelbuilder_ui_ux_pro_max_skill` | <code>cat /inputs/nextlevelbuilder_ui_ux_pro_max_skill/nextlevelbuilder_ui_ux_pro_max_skill</code> | <code>jq -c . /inputs/nextlevelbuilder_ui_ux_pro_max_skill/nextlevelbuilder_ui_ux_pro_max_skill</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/nextlevelbuilder_ui_ux_pro_max_skill/nextlevelbuilder_ui_ux_pro_max_skill</code> | <code>yq -p json -o yaml /inputs/nextlevelbuilder_ui_ux_pro_max_skill/nextlevelbuilder_ui_ux_pro_max_skill</code> | <code>flavors json &lt; /inputs/nextlevelbuilder_ui_ux_pro_max_skill/nextlevelbuilder_ui_ux_pro_max_skill</code> |
| `huggingface_transformers` | <code>cat /inputs/huggingface_transformers/huggingface_transformers</code> | <code>jq -c . /inputs/huggingface_transformers/huggingface_transformers</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/huggingface_transformers/huggingface_transformers</code> | <code>yq -p json -o yaml /inputs/huggingface_transformers/huggingface_transformers</code> | <code>flavors json &lt; /inputs/huggingface_transformers/huggingface_transformers</code> |
| `clash_verge_rev_clash_verge_rev` | <code>cat /inputs/clash_verge_rev_clash_verge_rev/clash_verge_rev_clash_verge_rev</code> | <code>jq -c . /inputs/clash_verge_rev_clash_verge_rev/clash_verge_rev_clash_verge_rev</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/clash_verge_rev_clash_verge_rev/clash_verge_rev_clash_verge_rev</code> | <code>yq -p json -o yaml /inputs/clash_verge_rev_clash_verge_rev/clash_verge_rev_clash_verge_rev</code> | <code>flavors json &lt; /inputs/clash_verge_rev_clash_verge_rev/clash_verge_rev_clash_verge_rev</code> |
| `graphify_labs_graphify` | <code>cat /inputs/graphify_labs_graphify/graphify_labs_graphify</code> | <code>jq -c . /inputs/graphify_labs_graphify/graphify_labs_graphify</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/graphify_labs_graphify/graphify_labs_graphify</code> | <code>yq -p json -o yaml /inputs/graphify_labs_graphify/graphify_labs_graphify</code> | <code>flavors json &lt; /inputs/graphify_labs_graphify/graphify_labs_graphify</code> |
| `farion1231_cc_switch` | <code>cat /inputs/farion1231_cc_switch/farion1231_cc_switch</code> | <code>jq -c . /inputs/farion1231_cc_switch/farion1231_cc_switch</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/farion1231_cc_switch/farion1231_cc_switch</code> | <code>yq -p json -o yaml /inputs/farion1231_cc_switch/farion1231_cc_switch</code> | <code>flavors json &lt; /inputs/farion1231_cc_switch/farion1231_cc_switch</code> |
| `langgenius_dify` | <code>cat /inputs/langgenius_dify/langgenius_dify</code> | <code>jq -c . /inputs/langgenius_dify/langgenius_dify</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/langgenius_dify/langgenius_dify</code> | <code>yq -p json -o yaml /inputs/langgenius_dify/langgenius_dify</code> | <code>flavors json &lt; /inputs/langgenius_dify/langgenius_dify</code> |
| `open_webui_open_webui` | <code>cat /inputs/open_webui_open_webui/open_webui_open_webui</code> | <code>jq -c . /inputs/open_webui_open_webui/open_webui_open_webui</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/open_webui_open_webui/open_webui_open_webui</code> | <code>yq -p json -o yaml /inputs/open_webui_open_webui/open_webui_open_webui</code> | <code>flavors json &lt; /inputs/open_webui_open_webui/open_webui_open_webui</code> |
| `snailclimb_javaguide` | <code>cat /inputs/snailclimb_javaguide/snailclimb_javaguide</code> | <code>jq -c . /inputs/snailclimb_javaguide/snailclimb_javaguide</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/snailclimb_javaguide/snailclimb_javaguide</code> | <code>yq -p json -o yaml /inputs/snailclimb_javaguide/snailclimb_javaguide</code> | <code>flavors json &lt; /inputs/snailclimb_javaguide/snailclimb_javaguide</code> |
| `langflow_ai_langflow` | <code>cat /inputs/langflow_ai_langflow/langflow_ai_langflow</code> | <code>jq -c . /inputs/langflow_ai_langflow/langflow_ai_langflow</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/langflow_ai_langflow/langflow_ai_langflow</code> | <code>yq -p json -o yaml /inputs/langflow_ai_langflow/langflow_ai_langflow</code> | <code>flavors json &lt; /inputs/langflow_ai_langflow/langflow_ai_langflow</code> |
| `github_spec_kit` | <code>cat /inputs/github_spec_kit/github_spec_kit</code> | <code>jq -c . /inputs/github_spec_kit/github_spec_kit</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/github_spec_kit/github_spec_kit</code> | <code>yq -p json -o yaml /inputs/github_spec_kit/github_spec_kit</code> | <code>flavors json &lt; /inputs/github_spec_kit/github_spec_kit</code> |
| `comfy_org_comfyui` | <code>cat /inputs/comfy_org_comfyui/comfy_org_comfyui</code> | <code>jq -c . /inputs/comfy_org_comfyui/comfy_org_comfyui</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/comfy_org_comfyui/comfy_org_comfyui</code> | <code>yq -p json -o yaml /inputs/comfy_org_comfyui/comfy_org_comfyui</code> | <code>flavors json &lt; /inputs/comfy_org_comfyui/comfy_org_comfyui</code> |
| `langchain_ai_langchain` | <code>cat /inputs/langchain_ai_langchain/langchain_ai_langchain</code> | <code>jq -c . /inputs/langchain_ai_langchain/langchain_ai_langchain</code> | <code>node $INPUT_TOON/package/bin/toon.mjs /inputs/langchain_ai_langchain/langchain_ai_langchain</code> | <code>yq -p json -o yaml /inputs/langchain_ai_langchain/langchain_ai_langchain</code> | <code>flavors json &lt; /inputs/langchain_ai_langchain/langchain_ai_langchain</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| toon | https://registry.npmjs.org/@toon-format/cli/-/cli-4.4.0.tgz | `d1840d9c07b108b97311498052ebb68b68e0414a3a84e6d04f4ea2588fb98064` |
| flavors | https://github.com/versatile-sh/setsuzoku/releases/download/v0.1.0/setsuzoku-flavors-linux-x86_64 | `6fbfa2cafa333f8608f0dc754ec827585708324636c9c5e61cb054076e19abe4` |
| jq | https://github.com/jqlang/jq/releases/download/jq-1.8.1/jq-linux-amd64 | `020468de7539ce70ef1bceaf7cde2e8c4f2ca6c3afb84642aabc5c97d9fc2a0d` |
| yq | https://github.com/mikefarah/yq/releases/download/v4.55.1/yq_linux_amd64 | `6e92be74575f4a03255b0aff9f7fcba37071a26c955387d4f62ca21ed4e190e9` |
| morluto_rea | https://raw.githubusercontent.com/morluto/rea/d0e42b8fae0eb10e1bff46e26feec812fcb0bd83/tests/fixtures/android/jni-bindings/source-expectations.json | `f9f2594b74d5a59c2aa2aee592cd7c280a9399cc066978542365bc1b6109687b` |
| freecodecamp_freecodecamp | https://raw.githubusercontent.com/freeCodeCamp/freeCodeCamp/404d82bc2f0ec05b9e0a6568a01daaf6afca9ef2/curriculum/structure/blocks/learn-how-to-document-code-for-a-project.json | `a8c0e4d29b690f75fdb5f7e8f852bd2f699c261dd288557df23f044b9916da8f` |
| openclaw_openclaw | https://raw.githubusercontent.com/openclaw/openclaw/15af45c26c248c828911b03df719f1be73eb1475/extensions/buzz/package.json | `bfdc0128915269ac1fd9a97049b4e59170cd45c2d2e3fa029f2d64ec1099dcf8` |
| mattpocock_skills | https://raw.githubusercontent.com/mattpocock/skills/558baad362af1352fb24c7998d758ba15ed8d581/.claude-plugin/plugin.json | `5ac658336404c0b09a7c3f6d754a649fd7721cf1b5c604c36c6d62a96e8c81f7` |
| obra_superpowers | https://raw.githubusercontent.com/obra/superpowers/522986dabe61efd8bee711a6ffe30df679cf6195/.kimi-plugin/plugin.json | `97376b0dedbc1fd9e26b44db604ad80b982c15ee08fa835bbd14384f1111fcaf` |
| vinta_awesome_python | https://raw.githubusercontent.com/vinta/awesome-python/e222ecca8361bc2d6fa75d85df803ea027ec3548/website/data/pypi_name_overrides.json | `5230d0fce206c117f2ea38cb27bf5bb30a1fee0035efa8b50153aed17d4612a6` |
| affaan_m_ecc | https://raw.githubusercontent.com/affaan-m/ECC/b5aa19e15c8fd370319ea22f8d1104d42aa0af34/examples/evaluator-rag-prototype/connector-diagnostics-gap/trace.json | `6c5ee090308826848fcbcea3421a27e9dd78265b6f2b9d1eebd42c1863770491` |
| deepseek_ai_deepseek_harness | https://raw.githubusercontent.com/deepseek-ai/deepseek-harness/a27af8b2726eccfcbdbffc1c79b5100248bb81bc/packages/api/remotes/tsconfig.host.json | `5766cfb0dab4cea86b23b6fd01cf48075e016bccc0c6fd7cb243214579ac24eb` |
| nousresearch_hermes_agent | https://raw.githubusercontent.com/NousResearch/hermes-agent/afd768e2654b02726da750842cea222334fff0b7/tests/fixtures/prompt_surface/tools/manage_connections.json | `8481ca371f12debf5ff167cf89b2bf14add89a3620f10cc1c54d47b0ca7c9e8f` |
| torvalds_linux | https://raw.githubusercontent.com/torvalds/linux/ec4bfec84a86f7dc056c3d44d7bf27e394e2c2d7/tools/perf/pmu-events/arch/x86/diamondrapids/uncore-interconnect.json | `9846c30dbbd1fd4885a47a2d85196d6dc0fd2f13a83c9421e77945b53ac6f910` |
| react_react | https://raw.githubusercontent.com/react/react/599f5cd016e136d27f191af4312be13d20284397/fixtures/fizz/package.json | `a7f383d2b069ea41f14b69dc5719c16998d145b589dbaa0084f5cb86fb262d4c` |
| anomalyco_opencode | https://raw.githubusercontent.com/anomalyco/opencode/0d4c90b8b99a983b9ea9699309ca524640086a3e/packages/desktop/plugins/file/locales/dz.json | `1d75cbb72c34fe5a0f06cdd19160c16d3a1cdb73bf6969d67019e0e56e311e1c` |
| firecrawl_firecrawl | https://raw.githubusercontent.com/firecrawl/firecrawl/dc89231329ee47833ef13ef96e6f4bf87066a900/apps/api/src/__tests__/snips/mocks/map-redirect.json | `442e6c9e23de7cecb6e2d28ad26e355055d191e269ba842971486323a9d79726` |
| stablyai_orca | https://raw.githubusercontent.com/stablyai/orca/79229aa712aa90d10a229679f2868f7a7120b663/mobile/modules/orca-gzip-utf8-codec/tests/gunzip-vectors.json | `7e7c10a5085320d1f8e672c3de3d1ed58bd18540a033052f59d426d131a399e0` |
| yt_dlp_yt_dlp | https://raw.githubusercontent.com/yt-dlp/yt-dlp/526601c4a3910b18638c9def33cb677dfa901317/devscripts/changelog_override.schema.json | `969c9d5b0475603c1179ccad26d4b8b7274c610e2401c421f3544ad33b40e262` |
| n8n_io_n8n | https://raw.githubusercontent.com/n8n-io/n8n/77c90d8db076d1ff29a07b41fc11e7e55035a1c3/packages/nodes-base/nodes/Microsoft/OneDrive/__schema__/v1.0.0/folder/create.json | `29891acc39e083eea9962d65316e696be91bed1c56c46fb63c5dd2355be52136` |
| anthropics_skills | https://raw.githubusercontent.com/anthropics/skills/719bc4d770751e89b8937629f83a2f87bcdef070/.claude-plugin/marketplace.json | `9bafecba8a8fd0a4d73670cc442504fcb27394d3f8960a5171f570d443b81936` |
| vuejs_vue | https://raw.githubusercontent.com/vuejs/vue/9e88707940088cb1f4cd7dd210c9168a50dc347c/package.json | `74f5053e223f3e947498ea9011d5853cae5bb4dfa576b21105b946b7b1f26a03` |
| microsoft_markitdown | https://raw.githubusercontent.com/microsoft/markitdown/3ad018d01cdd2227f8e0942c18b199df547503b5/packages/markitdown/tests/test_files/json_late_non_ascii.json | `089c09ee98fc95a732fd454f905ffe8a5f808692d4b7975afc7662159d914d1f` |
| tensorflow_tensorflow | https://raw.githubusercontent.com/tensorflow/tensorflow/8762ccd0a6a28a04e73a9fc7df258f99ac271c57/tensorflow/lite/testdata/multi_add.json | `c4f6465533baa88550a73f3e6d97f862003c1ed2e4462cf8a8b6ceb34586db49` |
| ultraworkers_claw_code | https://raw.githubusercontent.com/ultraworkers/claw-code/96467ebd5c4fb6e6f50c625c24fcf83910d9f678/rust/mock_parity_scenarios.json | `12e72a191a91be784d4e46e5f209c57002f64b85ad8772cf280861900cf39348` |
| ollama_ollama | https://raw.githubusercontent.com/ollama/ollama/58d821d7b20f41fdc3f53c5e80f0d0eb7f8c4258/model/renderers/testdata/glm-4.7-publisher-prompts.json | `0486d19e37cf2f114c216aa793ae7e530e00f25bc86d0acd3d56fa51bc2209da` |
| significant_gravitas_autogpt | https://raw.githubusercontent.com/Significant-Gravitas/AutoGPT/0de156f0ccd2f84cda08ad979c37db78a2aa5fc0/autogpt_platform/backend/test/fixtures/copilot_stream/baseline-drain-turn/rows.json | `4da6018e6673c833d8dc922f0d51832094f7a6041a969f5bd00a8858cb8d6249` |
| cyc2018_cs_notes | https://raw.githubusercontent.com/CyC2018/CS-Notes/fee5d2f7394c75bd5fb61b110c05a12a1b64c30c/docs/_style/prism-master/components.json | `a720872c51d127400638aadc4ab49754e05442089d4446bed52215d1ff516762` |
| flutter_flutter | https://raw.githubusercontent.com/flutter/flutter/ad4bea0614b9616c0949e604e400f166f4576310/dev/tools/gen_keycodes/data/glfw_key_name_to_name.json | `d9d0ccae9e294be2267296d4be7686646cae6a17cf86785552965be46c026581` |
| f_prompts_chat | https://raw.githubusercontent.com/f/prompts.chat/64bdd6e5c32ed6ebf7b0b21eb71b42a7308f49b9/packages/prompts.chat/package.json | `57879c3df1b7de3ffbafa5bdc3e7ea0f7ab2bcb6805870c5f2b700ed28bbb659` |
| msitarzewski_agency_agents | https://raw.githubusercontent.com/msitarzewski/agency-agents/fd23acfd643df79c208da537d94a2ba7afc1fe6a/strategy/runbooks.json | `2d0372782460694bddcbdb5ec04ff28ae6284a2c751888f8010e16033024ac49` |
| twbs_bootstrap | https://raw.githubusercontent.com/twbs/bootstrap/1ad03a13b2e7d34cee40289282ddbfe941108d06/.cspell.json | `f8afd61d8ce56e0e5c77da32b7495db5357cbb9b3600770df4362cbdbc60cbd8` |
| nextlevelbuilder_ui_ux_pro_max_skill | https://raw.githubusercontent.com/nextlevelbuilder/ui-ux-pro-max-skill/c5bf3c9af7498dd38ffc0cf74b3c244208d42ea6/cli/assets/scripts/tests/fixtures/relevance-thresholds.json | `5a5289df85dde3f8736a1a4ae1849e75c297d1f2e054a6dcedb946c96effb63d` |
| huggingface_transformers | https://raw.githubusercontent.com/huggingface/transformers/4c65d3e7283797846c02152f6fcec1d8bc86823c/tests/fixtures/yue2_acoustic_tokenizer/expected_results_encode_decode.json | `894bb940c71038146725ad9523462674a36a0f44fab6bc1798611007448b7eb0` |
| clash_verge_rev_clash_verge_rev | https://raw.githubusercontent.com/clash-verge-rev/clash-verge-rev/117bfb56d5e36635400dad21df295837b06a7c6e/src/locales/fa/connections.json | `2293f025f47bf59bff491e2327c0366999559202f87dea35308367c622365ad3` |
| graphify_labs_graphify | https://raw.githubusercontent.com/Graphify-Labs/graphify/1ecd1cd3829bd02332ef0f11e3ea66ded9602560/tests/fixtures/graphify-out/cache/6a640d202b5f9a6d68f7b5eb2c05e708d85ba9ee43ad0ff271badfc966a1c06c.json | `a9eb45da6bee333cf3f0809f18018008f85ef50ea539510e0e8d66be2abc0d5e` |
| farion1231_cc_switch | https://raw.githubusercontent.com/farion1231/cc-switch/ff6503909063e290f2c41bfca6eeed2ffd078963/src-tauri/tauri.conf.json | `85faf9cb6358ec85e4beaa40880e9f9925324b544c952da197fd67000048d692` |
| langgenius_dify | https://raw.githubusercontent.com/langgenius/dify/891082e9f696b961ae0e4baf75db30470ee23e16/web/i18n/locales/ru-RU/dataset-hit-testing.json | `94f4c992f1195b5bf97f7fb1aeb0f236589c068c650909c3f6d188472f132db9` |
| open_webui_open_webui | https://raw.githubusercontent.com/open-webui/open-webui/8f8ff29b4c6e869049ccc915b2d73ab5ff3f03d4/package.json | `e8f10b6632dd47fe9b7c55d338541bb0c5a5cb5c4cb9515689c47f2278f6b857` |
| snailclimb_javaguide | https://raw.githubusercontent.com/Snailclimb/JavaGuide/bd6e40051cc8d6213a579db0c31f17ddaed75d3e/package.json | `01a5fdf954b9f10fad87342c85519254aa2569f9361a9e43c0a835554189b041` |
| langflow_ai_langflow | https://raw.githubusercontent.com/langflow-ai/langflow/f34206cffebd6b63451631dd6329fe91d1ca3a6f/src/bundles/google/tests/fixtures/flows/gmail_loader_1.12.json | `39be550c8225c1945a9529b37139af45bfa26d3d4c6ac4c0f161e8347fef0ee3` |
| github_spec_kit | https://raw.githubusercontent.com/github/spec-kit/571736d35db0f0611f2faf90bc0703f2eb632670/bundles/catalog.json | `a80bb5bc84287666db98db91aa7b878f02e45a88311fbc58817c4dd4b07ae313` |
| comfy_org_comfyui | https://raw.githubusercontent.com/Comfy-Org/ComfyUI/cf82f2ac9899a04303c1b7cdbbfb17e5c74d0733/comfy/text_encoders/qwen25_tokenizer/tokenizer_config.json | `49292bd4a58a43382bf01311bc3ed7a151a7f16fe07d155e900ea1af281555db` |
| langchain_ai_langchain | https://raw.githubusercontent.com/langchain-ai/langchain/a561b67a812d4c5d4fb6fc2a108e7da8d6a1c68e/libs/langchain/tests/integration_tests/examples/brandfetch-brandfetch-2.0.0-resolved.json | `4d4288ae37d7daa1bdf094506f2bf35266b5f29ad35b0c10948dccba1a5b6dd0` |
