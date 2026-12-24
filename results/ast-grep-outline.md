# ast-grep 0.51.4 outline of a Python file

**The idea.** Show the outline of a file instead of the file, and compare with grep for definition lines.

**Question.** Before opening a file, how much smaller is its outline than the file, and than a one-line grep for definitions?

## How this test is built

|  |  |
|---|---|
| **Test** | Code reading |
| **Jobs** | Python modules of Flask and of Django |
| **Runs** | 3 per item and side; one different byte stops the case |
| **Agent** | none: the tool runs directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Names still visible. Line numbers, signatures and docstrings are not checked. |
| **Who judges** | a program: it looks for the name of every class and function of the file |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Every .py file between 1,500 and 30,000 characters with at least one class or function, under src/flask of Flask and in the Django folders that yek-packer uses. The Django files were added after the first run, because Flask alone gives only three independent folders. Items of one folder or Django app are one family. An outline is meant to choose what to read next, so it is not a replacement for the file. Checked: the names after class and def, nested ones included, which an outline may leave out by design. Line numbers, signatures and docstrings are not checked, and an agent has to decide to run it. Run with no options. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 695 of 695 (100.0%) | 85,210 | the reference | 84,709 | the reference | 402,482 | the reference |
| grep-defs | information still visible: 695 of 695 (100.0%) | 9,752 | -90.1% (-93.5% to -87.2%) | 9,617 | -90.2% (-93.8% to -87.4%) | 36,194 | -92.3% (-95.3% to -90.0%) |
| outline | information still visible: 641 of 695 (92.2%) | 7,181 | -91.6% (-93.4% to -89.2%) | 7,175 | -91.6% (-93.3% to -89.2%) | 28,176 | -93.3% (-94.8% to -91.3%) |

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

### outline vs raw

**Thesis.** The outline is a small part of the file and names every class and function in it.

**Verdict: shorter text in most examples, but information is missing.**

**Quality first**

- information still visible: 641 of 695 (92.2%), against 695 of 695 (100.0%); difference -7.8 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -91.6%; 95% interval: -93.4% to -89.2%
- better in 16 items, worse in 0, equal in 0; a fair coin would split 16 items at least this unevenly with probability < 0.0001
- same exit code as the original in 68 of 68
- tokens_cl100k: -91.6% (-93.3% to -89.2%), shorter text
- bytes: -93.3% (-94.8% to -91.3%), shorter text

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 2 questions of this test at once: the coin test becomes 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -89.2%).

**What this test could have seen on tokens:** a real change of -37.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once.

### outline vs grep-defs

**Thesis.** The outline is smaller than grep for definition lines.

**Verdict: saving not proven: better in most examples, but the average may not have moved and information is missing.**

**Quality first**

- information still visible: 641 of 695 (92.2%), against 695 of 695 (100.0%); difference -7.8 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -15.9%; 95% interval: -34.0% to +39.9%
- better in 13 items, worse in 3, equal in 0; a fair coin would split 16 items at least this unevenly with probability 0.0213
- same exit code as the original in 68 of 68

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- tokens_cl100k: -14.1% (-33.1% to +46.3%), not proven
- bytes: -13.9% (-32.4% to +28.9%), not proven

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2420 over every combination, which agrees
- count tokens with a second counter: not proven
- ask all 2 questions of this test at once: the coin test becomes 0.2101

**What would change the answer on tokens:** an interval entirely on one side of 0%.

**What this test could have seen on tokens:** a real change of -58.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| outline vs raw | information still visible | 695 of 695 (100.0%) | 641 of 695 (92.2%) | -7.8 points, everything counted | 0 / 54 / 641 | everything counted | **worse** |
| outline vs grep-defs | information still visible | 695 of 695 (100.0%) | 641 of 695 (92.2%) | -7.8 points, everything counted | 0 / 54 / 641 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| outline vs raw | tokens | 85,210 | 7,181 | -91.6% | -91.5% | -91.6% | -93.4% to -89.2% | 16 / 0 / 0 | < 0.0001 | 0 | shorter text |
| outline vs raw | tokens_cl100k | 84,709 | 7,175 | -91.5% | -91.5% | -91.6% | -93.3% to -89.2% | 16 / 0 / 0 | < 0.0001 | 0 | shorter text |
| outline vs raw | bytes | 402,482 | 28,176 | -93.0% | -93.8% | -93.3% | -94.8% to -91.3% | 16 / 0 / 0 | < 0.0001 | 0 | shorter text |
| outline vs grep-defs | tokens | 9,752 | 7,181 | -26.4% | -31.4% | -15.9% | -34.0% to +39.9% | 13 / 3 / 0 | 0.0213 | 0 | not proven |
| outline vs grep-defs | tokens_cl100k | 9,617 | 7,175 | -25.4% | -30.4% | -14.1% | -33.1% to +46.3% | 11 / 5 / 0 | 0.2101 | 0 | not proven |
| outline vs grep-defs | bytes | 36,194 | 28,176 | -22.2% | -28.3% | -13.9% | -32.4% to +28.9% | 11 / 5 / 0 | 0.2101 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | grep-defs | outline | raw: facts | grep-defs: facts | outline: facts |
|---|---|---|---|---|---|---|
| `src-flask-__init__-py` | [551](evidence/ast-grep-outline/src-flask-__init__-py.raw.txt) | [16](evidence/ast-grep-outline/src-flask-__init__-py.grep-defs.txt) | [23](evidence/ast-grep-outline/src-flask-__init__-py.outline.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `src-flask-blueprints-py` | [1,032](evidence/ast-grep-outline/src-flask-blueprints-py.raw.txt) | [61](evidence/ast-grep-outline/src-flask-blueprints-py.grep-defs.txt) | [37](evidence/ast-grep-outline/src-flask-blueprints-py.outline.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `src-flask-config-py` | [2,841](evidence/ast-grep-outline/src-flask-config-py.raw.txt) | [245](evidence/ast-grep-outline/src-flask-config-py.grep-defs.txt) | [92](evidence/ast-grep-outline/src-flask-config-py.outline.txt) | 14 of 14 | 14 of 14 | 13 of 14 |
| `src-flask-ctx-py` | [3,328](evidence/ast-grep-outline/src-flask-ctx-py.raw.txt) | [493](evidence/ast-grep-outline/src-flask-ctx-py.grep-defs.txt) | [167](evidence/ast-grep-outline/src-flask-ctx-py.outline.txt) | 27 of 27 | 27 of 27 | 22 of 27 |
| `src-flask-debughelpers-py` | [1,378](evidence/ast-grep-outline/src-flask-debughelpers-py.raw.txt) | [162](evidence/ast-grep-outline/src-flask-debughelpers-py.grep-defs.txt) | [106](evidence/ast-grep-outline/src-flask-debughelpers-py.outline.txt) | 10 of 10 | 10 of 10 | 8 of 10 |
| `src-flask-helpers-py` | [5,421](evidence/ast-grep-outline/src-flask-helpers-py.raw.txt) | [273](evidence/ast-grep-outline/src-flask-helpers-py.grep-defs.txt) | [221](evidence/ast-grep-outline/src-flask-helpers-py.outline.txt) | 21 of 21 | 21 of 21 | 15 of 21 |
| `src-flask-json-__init__-py` | [1,402](evidence/ast-grep-outline/src-flask-json-__init__-py.raw.txt) | [98](evidence/ast-grep-outline/src-flask-json-__init__-py.grep-defs.txt) | [115](evidence/ast-grep-outline/src-flask-json-__init__-py.outline.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `src-flask-json-provider-py` | [1,833](evidence/ast-grep-outline/src-flask-json-provider-py.raw.txt) | [259](evidence/ast-grep-outline/src-flask-json-provider-py.grep-defs.txt) | [83](evidence/ast-grep-outline/src-flask-json-provider-py.outline.txt) | 11 of 11 | 11 of 11 | 10 of 11 |
| `src-flask-json-tag-py` | [2,231](evidence/ast-grep-outline/src-flask-json-tag-py.raw.txt) | [664](evidence/ast-grep-outline/src-flask-json-tag-py.grep-defs.txt) | [288](evidence/ast-grep-outline/src-flask-json-tag-py.outline.txt) | 21 of 21 | 21 of 21 | 20 of 21 |
| `src-flask-logging-py` | [566](evidence/ast-grep-outline/src-flask-logging-py.raw.txt) | [37](evidence/ast-grep-outline/src-flask-logging-py.grep-defs.txt) | [60](evidence/ast-grep-outline/src-flask-logging-py.outline.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `src-flask-sansio-blueprints-py` | [5,254](evidence/ast-grep-outline/src-flask-sansio-blueprints-py.raw.txt) | [472](evidence/ast-grep-outline/src-flask-sansio-blueprints-py.grep-defs.txt) | [359](evidence/ast-grep-outline/src-flask-sansio-blueprints-py.outline.txt) | 29 of 29 | 29 of 29 | 24 of 29 |
| `src-flask-sessions-py` | [3,432](evidence/ast-grep-outline/src-flask-sessions-py.raw.txt) | [497](evidence/ast-grep-outline/src-flask-sessions-py.grep-defs.txt) | [245](evidence/ast-grep-outline/src-flask-sessions-py.outline.txt) | 28 of 28 | 28 of 28 | 26 of 28 |
| `src-flask-templating-py` | [1,706](evidence/ast-grep-outline/src-flask-templating-py.raw.txt) | [223](evidence/ast-grep-outline/src-flask-templating-py.grep-defs.txt) | [162](evidence/ast-grep-outline/src-flask-templating-py.outline.txt) | 16 of 16 | 16 of 16 | 15 of 16 |
| `src-flask-testing-py` | [2,277](evidence/ast-grep-outline/src-flask-testing-py.raw.txt) | [197](evidence/ast-grep-outline/src-flask-testing-py.grep-defs.txt) | [111](evidence/ast-grep-outline/src-flask-testing-py.outline.txt) | 13 of 13 | 13 of 13 | 13 of 13 |
| `src-flask-views-py` | [1,589](evidence/ast-grep-outline/src-flask-views-py.raw.txt) | [147](evidence/ast-grep-outline/src-flask-views-py.grep-defs.txt) | [86](evidence/ast-grep-outline/src-flask-views-py.outline.txt) | 10 of 10 | 10 of 10 | 5 of 10 |
| `src-flask-wrappers-py` | [2,132](evidence/ast-grep-outline/src-flask-wrappers-py.raw.txt) | [200](evidence/ast-grep-outline/src-flask-wrappers-py.grep-defs.txt) | [115](evidence/ast-grep-outline/src-flask-wrappers-py.outline.txt) | 11 of 11 | 11 of 11 | 11 of 11 |
| `django-contrib-admin-migrations-0001_initial-py` | [373](evidence/ast-grep-outline/django-contrib-admin-migrations-0001_initial-py.raw.txt) | [9](evidence/ast-grep-outline/django-contrib-admin-migrations-0001_initial-py.grep-defs.txt) | [34](evidence/ast-grep-outline/django-contrib-admin-migrations-0001_initial-py.outline.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `django-contrib-auth-management-commands-changepassword-py` | [560](evidence/ast-grep-outline/django-contrib-auth-management-commands-changepassword-py.raw.txt) | [45](evidence/ast-grep-outline/django-contrib-auth-management-commands-changepassword-py.grep-defs.txt) | [61](evidence/ast-grep-outline/django-contrib-auth-management-commands-changepassword-py.outline.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `django-contrib-auth-management-commands-createsuperuser-py` | [2,351](evidence/ast-grep-outline/django-contrib-auth-management-commands-createsuperuser-py.raw.txt) | [125](evidence/ast-grep-outline/django-contrib-auth-management-commands-createsuperuser-py.grep-defs.txt) | [90](evidence/ast-grep-outline/django-contrib-auth-management-commands-createsuperuser-py.outline.txt) | 10 of 10 | 10 of 10 | 10 of 10 |
| `django-contrib-auth-migrations-0001_initial-py` | [1,042](evidence/ast-grep-outline/django-contrib-auth-migrations-0001_initial-py.raw.txt) | [9](evidence/ast-grep-outline/django-contrib-auth-migrations-0001_initial-py.grep-defs.txt) | [34](evidence/ast-grep-outline/django-contrib-auth-migrations-0001_initial-py.outline.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `django-contrib-auth-migrations-0011_update_proxy_permissions-py` | [573](evidence/ast-grep-outline/django-contrib-auth-migrations-0011_update_proxy_permissions-py.raw.txt) | [36](evidence/ast-grep-outline/django-contrib-auth-migrations-0011_update_proxy_permissions-py.grep-defs.txt) | [70](evidence/ast-grep-outline/django-contrib-auth-migrations-0011_update_proxy_permissions-py.outline.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `django-contrib-gis-db-backends-base-features-py` | [825](evidence/ast-grep-outline/django-contrib-gis-db-backends-base-features-py.raw.txt) | [132](evidence/ast-grep-outline/django-contrib-gis-db-backends-base-features-py.grep-defs.txt) | [215](evidence/ast-grep-outline/django-contrib-gis-db-backends-base-features-py.outline.txt) | 13 of 13 | 13 of 13 | 13 of 13 |
| `django-contrib-gis-db-backends-base-models-py` | [892](evidence/ast-grep-outline/django-contrib-gis-db-backends-base-models-py.raw.txt) | [142](evidence/ast-grep-outline/django-contrib-gis-db-backends-base-models-py.grep-defs.txt) | [74](evidence/ast-grep-outline/django-contrib-gis-db-backends-base-models-py.outline.txt) | 17 of 17 | 17 of 17 | 17 of 17 |
| `django-contrib-gis-db-backends-base-operations-py` | [1,382](evidence/ast-grep-outline/django-contrib-gis-db-backends-base-operations-py.raw.txt) | [207](evidence/ast-grep-outline/django-contrib-gis-db-backends-base-operations-py.grep-defs.txt) | [142](evidence/ast-grep-outline/django-contrib-gis-db-backends-base-operations-py.outline.txt) | 18 of 18 | 18 of 18 | 17 of 18 |
| `django-contrib-gis-db-backends-mysql-introspection-py` | [333](evidence/ast-grep-outline/django-contrib-gis-db-backends-mysql-introspection-py.raw.txt) | [40](evidence/ast-grep-outline/django-contrib-gis-db-backends-mysql-introspection-py.grep-defs.txt) | [49](evidence/ast-grep-outline/django-contrib-gis-db-backends-mysql-introspection-py.outline.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `django-contrib-gis-db-backends-mysql-operations-py` | [1,051](evidence/ast-grep-outline/django-contrib-gis-db-backends-mysql-operations-py.raw.txt) | [141](evidence/ast-grep-outline/django-contrib-gis-db-backends-mysql-operations-py.grep-defs.txt) | [92](evidence/ast-grep-outline/django-contrib-gis-db-backends-mysql-operations-py.outline.txt) | 14 of 14 | 14 of 14 | 13 of 14 |
| `django-contrib-gis-db-backends-mysql-schema-py` | [804](evidence/ast-grep-outline/django-contrib-gis-db-backends-mysql-schema-py.raw.txt) | [114](evidence/ast-grep-outline/django-contrib-gis-db-backends-mysql-schema-py.grep-defs.txt) | [96](evidence/ast-grep-outline/django-contrib-gis-db-backends-mysql-schema-py.outline.txt) | 9 of 9 | 9 of 9 | 9 of 9 |
| `django-contrib-gis-db-backends-oracle-adapter-py` | [443](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-adapter-py.raw.txt) | [59](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-adapter-py.grep-defs.txt) | [58](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-adapter-py.outline.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `django-contrib-gis-db-backends-oracle-introspection-py` | [400](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-introspection-py.raw.txt) | [33](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-introspection-py.grep-defs.txt) | [41](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-introspection-py.outline.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `django-contrib-gis-db-backends-oracle-models-py` | [492](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-models-py.raw.txt) | [71](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-models-py.grep-defs.txt) | [106](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-models-py.outline.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `django-contrib-gis-db-backends-oracle-operations-py` | [2,168](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-operations-py.raw.txt) | [224](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-operations-py.grep-defs.txt) | [208](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-operations-py.outline.txt) | 19 of 19 | 19 of 19 | 18 of 19 |
| `django-contrib-gis-db-backends-oracle-schema-py` | [1,151](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-schema-py.raw.txt) | [186](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-schema-py.grep-defs.txt) | [119](evidence/ast-grep-outline/django-contrib-gis-db-backends-oracle-schema-py.outline.txt) | 15 of 15 | 15 of 15 | 15 of 15 |
| `django-contrib-gis-forms-fields-py` | [946](evidence/ast-grep-outline/django-contrib-gis-forms-fields-py.raw.txt) | [129](evidence/ast-grep-outline/django-contrib-gis-forms-fields-py.grep-defs.txt) | [161](evidence/ast-grep-outline/django-contrib-gis-forms-fields-py.outline.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `django-contrib-gis-forms-widgets-py` | [867](evidence/ast-grep-outline/django-contrib-gis-forms-widgets-py.raw.txt) | [109](evidence/ast-grep-outline/django-contrib-gis-forms-widgets-py.grep-defs.txt) | [136](evidence/ast-grep-outline/django-contrib-gis-forms-widgets-py.outline.txt) | 8 of 8 | 8 of 8 | 8 of 8 |
| `django-contrib-gis-management-commands-ogrinspect-py` | [1,254](evidence/ast-grep-outline/django-contrib-gis-management-commands-ogrinspect-py.raw.txt) | [88](evidence/ast-grep-outline/django-contrib-gis-management-commands-ogrinspect-py.grep-defs.txt) | [79](evidence/ast-grep-outline/django-contrib-gis-management-commands-ogrinspect-py.outline.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `django-contrib-gis-sitemaps-kml-py` | [514](evidence/ast-grep-outline/django-contrib-gis-sitemaps-kml-py.raw.txt) | [78](evidence/ast-grep-outline/django-contrib-gis-sitemaps-kml-py.grep-defs.txt) | [68](evidence/ast-grep-outline/django-contrib-gis-sitemaps-kml-py.outline.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `django-contrib-gis-sitemaps-views-py` | [540](evidence/ast-grep-outline/django-contrib-gis-sitemaps-views-py.raw.txt) | [43](evidence/ast-grep-outline/django-contrib-gis-sitemaps-views-py.grep-defs.txt) | [61](evidence/ast-grep-outline/django-contrib-gis-sitemaps-views-py.outline.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `django-contrib-messages-storage-base-py` | [1,308](evidence/ast-grep-outline/django-contrib-messages-storage-base-py.raw.txt) | [232](evidence/ast-grep-outline/django-contrib-messages-storage-base-py.grep-defs.txt) | [115](evidence/ast-grep-outline/django-contrib-messages-storage-base-py.outline.txt) | 20 of 20 | 20 of 20 | 20 of 20 |
| `django-contrib-messages-storage-cookie-py` | [1,799](evidence/ast-grep-outline/django-contrib-messages-storage-cookie-py.raw.txt) | [254](evidence/ast-grep-outline/django-contrib-messages-storage-cookie-py.grep-defs.txt) | [170](evidence/ast-grep-outline/django-contrib-messages-storage-cookie-py.outline.txt) | 22 of 22 | 22 of 22 | 20 of 22 |
| `django-contrib-messages-storage-fallback-py` | [417](evidence/ast-grep-outline/django-contrib-messages-storage-fallback-py.raw.txt) | [56](evidence/ast-grep-outline/django-contrib-messages-storage-fallback-py.grep-defs.txt) | [42](evidence/ast-grep-outline/django-contrib-messages-storage-fallback-py.outline.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `django-contrib-messages-storage-session-py` | [338](evidence/ast-grep-outline/django-contrib-messages-storage-session-py.raw.txt) | [77](evidence/ast-grep-outline/django-contrib-messages-storage-session-py.grep-defs.txt) | [46](evidence/ast-grep-outline/django-contrib-messages-storage-session-py.outline.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `django-contrib-postgres-aggregates-mixins-py` | [454](evidence/ast-grep-outline/django-contrib-postgres-aggregates-mixins-py.raw.txt) | [66](evidence/ast-grep-outline/django-contrib-postgres-aggregates-mixins-py.grep-defs.txt) | [46](evidence/ast-grep-outline/django-contrib-postgres-aggregates-mixins-py.outline.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `django-contrib-postgres-aggregates-statistics-py` | [429](evidence/ast-grep-outline/django-contrib-postgres-aggregates-statistics-py.raw.txt) | [168](evidence/ast-grep-outline/django-contrib-postgres-aggregates-statistics-py.grep-defs.txt) | [224](evidence/ast-grep-outline/django-contrib-postgres-aggregates-statistics-py.outline.txt) | 13 of 13 | 13 of 13 | 13 of 13 |
| `django-contrib-postgres-forms-array-py` | [1,645](evidence/ast-grep-outline/django-contrib-postgres-forms-array-py.raw.txt) | [281](evidence/ast-grep-outline/django-contrib-postgres-forms-array-py.grep-defs.txt) | [148](evidence/ast-grep-outline/django-contrib-postgres-forms-array-py.outline.txt) | 19 of 19 | 19 of 19 | 19 of 19 |
| `django-contrib-postgres-forms-hstore-py` | [349](evidence/ast-grep-outline/django-contrib-postgres-forms-hstore-py.raw.txt) | [42](evidence/ast-grep-outline/django-contrib-postgres-forms-hstore-py.grep-defs.txt) | [58](evidence/ast-grep-outline/django-contrib-postgres-forms-hstore-py.outline.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `django-contrib-postgres-forms-ranges-py` | [749](evidence/ast-grep-outline/django-contrib-postgres-forms-ranges-py.raw.txt) | [138](evidence/ast-grep-outline/django-contrib-postgres-forms-ranges-py.grep-defs.txt) | [185](evidence/ast-grep-outline/django-contrib-postgres-forms-ranges-py.outline.txt) | 11 of 11 | 11 of 11 | 11 of 11 |
| `django-contrib-staticfiles-management-commands-collectstatic-py` | [2,874](evidence/ast-grep-outline/django-contrib-staticfiles-management-commands-collectstatic-py.raw.txt) | [150](evidence/ast-grep-outline/django-contrib-staticfiles-management-commands-collectstatic-py.grep-defs.txt) | [72](evidence/ast-grep-outline/django-contrib-staticfiles-management-commands-collectstatic-py.outline.txt) | 13 of 13 | 13 of 13 | 13 of 13 |
| `django-contrib-staticfiles-management-commands-findstatic-py` | [334](evidence/ast-grep-outline/django-contrib-staticfiles-management-commands-findstatic-py.raw.txt) | [30](evidence/ast-grep-outline/django-contrib-staticfiles-management-commands-findstatic-py.grep-defs.txt) | [42](evidence/ast-grep-outline/django-contrib-staticfiles-management-commands-findstatic-py.outline.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `django-contrib-syndication-views-py` | [1,885](evidence/ast-grep-outline/django-contrib-syndication-views-py.raw.txt) | [166](evidence/ast-grep-outline/django-contrib-syndication-views-py.grep-defs.txt) | [102](evidence/ast-grep-outline/django-contrib-syndication-views-py.outline.txt) | 14 of 14 | 14 of 14 | 14 of 14 |
| `django-core-checks-security-base-py` | [2,208](evidence/ast-grep-outline/django-core-checks-security-base-py.raw.txt) | [199](evidence/ast-grep-outline/django-core-checks-security-base-py.grep-defs.txt) | [427](evidence/ast-grep-outline/django-core-checks-security-base-py.outline.txt) | 17 of 17 | 17 of 17 | 17 of 17 |
| `django-core-checks-security-csrf-py` | [481](evidence/ast-grep-outline/django-core-checks-security-csrf-py.raw.txt) | [46](evidence/ast-grep-outline/django-core-checks-security-csrf-py.grep-defs.txt) | [80](evidence/ast-grep-outline/django-core-checks-security-csrf-py.outline.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `django-core-checks-security-sessions-py` | [590](evidence/ast-grep-outline/django-core-checks-security-sessions-py.raw.txt) | [58](evidence/ast-grep-outline/django-core-checks-security-sessions-py.grep-defs.txt) | [121](evidence/ast-grep-outline/django-core-checks-security-sessions-py.outline.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `django-core-mail-backends-base-py` | [327](evidence/ast-grep-outline/django-core-mail-backends-base-py.raw.txt) | [76](evidence/ast-grep-outline/django-core-mail-backends-base-py.grep-defs.txt) | [40](evidence/ast-grep-outline/django-core-mail-backends-base-py.outline.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `django-core-mail-backends-filebased-py` | [504](evidence/ast-grep-outline/django-core-mail-backends-filebased-py.raw.txt) | [61](evidence/ast-grep-outline/django-core-mail-backends-filebased-py.grep-defs.txt) | [40](evidence/ast-grep-outline/django-core-mail-backends-filebased-py.outline.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `django-core-mail-backends-smtp-py` | [1,130](evidence/ast-grep-outline/django-core-mail-backends-smtp-py.raw.txt) | [68](evidence/ast-grep-outline/django-core-mail-backends-smtp-py.grep-defs.txt) | [46](evidence/ast-grep-outline/django-core-mail-backends-smtp-py.outline.txt) | 8 of 8 | 8 of 8 | 8 of 8 |
| `django-dispatch-dispatcher-py` | [3,339](evidence/ast-grep-outline/django-dispatch-dispatcher-py.raw.txt) | [292](evidence/ast-grep-outline/django-dispatch-dispatcher-py.grep-defs.txt) | [120](evidence/ast-grep-outline/django-dispatch-dispatcher-py.outline.txt) | 20 of 20 | 20 of 20 | 15 of 20 |
| `django-template-backends-base-py` | [528](evidence/ast-grep-outline/django-template-backends-base-py.raw.txt) | [79](evidence/ast-grep-outline/django-template-backends-base-py.grep-defs.txt) | [45](evidence/ast-grep-outline/django-template-backends-base-py.outline.txt) | 8 of 8 | 8 of 8 | 8 of 8 |
| `django-template-backends-django-py` | [1,203](evidence/ast-grep-outline/django-template-backends-django-py.raw.txt) | [175](evidence/ast-grep-outline/django-template-backends-django-py.grep-defs.txt) | [131](evidence/ast-grep-outline/django-template-backends-django-py.outline.txt) | 16 of 16 | 16 of 16 | 16 of 16 |
| `django-template-backends-dummy-py` | [331](evidence/ast-grep-outline/django-template-backends-dummy-py.raw.txt) | [61](evidence/ast-grep-outline/django-template-backends-dummy-py.grep-defs.txt) | [52](evidence/ast-grep-outline/django-template-backends-dummy-py.outline.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `django-template-backends-jinja2-py` | [825](evidence/ast-grep-outline/django-template-backends-jinja2-py.raw.txt) | [108](evidence/ast-grep-outline/django-template-backends-jinja2-py.grep-defs.txt) | [78](evidence/ast-grep-outline/django-template-backends-jinja2-py.outline.txt) | 9 of 9 | 9 of 9 | 9 of 9 |
| `django-template-loaders-base-py` | [291](evidence/ast-grep-outline/django-template-loaders-base-py.raw.txt) | [49](evidence/ast-grep-outline/django-template-loaders-base-py.grep-defs.txt) | [33](evidence/ast-grep-outline/django-template-loaders-base-py.outline.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `django-template-loaders-cached-py` | [733](evidence/ast-grep-outline/django-template-loaders-cached-py.raw.txt) | [95](evidence/ast-grep-outline/django-template-loaders-cached-py.grep-defs.txt) | [47](evidence/ast-grep-outline/django-template-loaders-cached-py.outline.txt) | 9 of 9 | 9 of 9 | 9 of 9 |
| `django-template-loaders-filesystem-py` | [290](evidence/ast-grep-outline/django-template-loaders-filesystem-py.raw.txt) | [51](evidence/ast-grep-outline/django-template-loaders-filesystem-py.grep-defs.txt) | [36](evidence/ast-grep-outline/django-template-loaders-filesystem-py.outline.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `django-views-decorators-cache-py` | [577](evidence/ast-grep-outline/django-views-decorators-cache-py.raw.txt) | [110](evidence/ast-grep-outline/django-views-decorators-cache-py.grep-defs.txt) | [55](evidence/ast-grep-outline/django-views-decorators-cache-py.outline.txt) | 6 of 6 | 6 of 6 | 4 of 6 |
| `django-views-decorators-clickjacking-py` | [582](evidence/ast-grep-outline/django-views-decorators-clickjacking-py.raw.txt) | [135](evidence/ast-grep-outline/django-views-decorators-clickjacking-py.grep-defs.txt) | [50](evidence/ast-grep-outline/django-views-decorators-clickjacking-py.outline.txt) | 5 of 5 | 5 of 5 | 3 of 5 |
| `django-views-decorators-csrf-py` | [525](evidence/ast-grep-outline/django-views-decorators-csrf-py.raw.txt) | [107](evidence/ast-grep-outline/django-views-decorators-csrf-py.grep-defs.txt) | [115](evidence/ast-grep-outline/django-views-decorators-csrf-py.outline.txt) | 6 of 6 | 6 of 6 | 5 of 6 |
| `django-views-decorators-debug-py` | [964](evidence/ast-grep-outline/django-views-decorators-debug-py.raw.txt) | [108](evidence/ast-grep-outline/django-views-decorators-debug-py.grep-defs.txt) | [40](evidence/ast-grep-outline/django-views-decorators-debug-py.outline.txt) | 7 of 7 | 7 of 7 | 2 of 7 |
| `django-views-decorators-http-py` | [1,267](evidence/ast-grep-outline/django-views-decorators-http-py.raw.txt) | [150](evidence/ast-grep-outline/django-views-decorators-http-py.grep-defs.txt) | [111](evidence/ast-grep-outline/django-views-decorators-http-py.outline.txt) | 9 of 9 | 9 of 9 | 4 of 9 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | grep-defs | outline |
|---|---|---|---|
| `src-flask-__init__-py` | <code>cat src/flask/__init__.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/__init__.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/__init__.py</code> |
| `src-flask-blueprints-py` | <code>cat src/flask/blueprints.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/blueprints.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/blueprints.py</code> |
| `src-flask-config-py` | <code>cat src/flask/config.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/config.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/config.py</code> |
| `src-flask-ctx-py` | <code>cat src/flask/ctx.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/ctx.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/ctx.py</code> |
| `src-flask-debughelpers-py` | <code>cat src/flask/debughelpers.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/debughelpers.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/debughelpers.py</code> |
| `src-flask-helpers-py` | <code>cat src/flask/helpers.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/helpers.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/helpers.py</code> |
| `src-flask-json-__init__-py` | <code>cat src/flask/json/__init__.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/json/__init__.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/json/__init__.py</code> |
| `src-flask-json-provider-py` | <code>cat src/flask/json/provider.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/json/provider.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/json/provider.py</code> |
| `src-flask-json-tag-py` | <code>cat src/flask/json/tag.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/json/tag.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/json/tag.py</code> |
| `src-flask-logging-py` | <code>cat src/flask/logging.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/logging.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/logging.py</code> |
| `src-flask-sansio-blueprints-py` | <code>cat src/flask/sansio/blueprints.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/sansio/blueprints.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/sansio/blueprints.py</code> |
| `src-flask-sessions-py` | <code>cat src/flask/sessions.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/sessions.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/sessions.py</code> |
| `src-flask-templating-py` | <code>cat src/flask/templating.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/templating.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/templating.py</code> |
| `src-flask-testing-py` | <code>cat src/flask/testing.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/testing.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/testing.py</code> |
| `src-flask-views-py` | <code>cat src/flask/views.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/views.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/views.py</code> |
| `src-flask-wrappers-py` | <code>cat src/flask/wrappers.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " src/flask/wrappers.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline src/flask/wrappers.py</code> |
| `django-contrib-admin-migrations-0001_initial-py` | <code>cat /inputs/django/django/contrib/admin/migrations/0001_initial.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/admin/migrations/0001_initial.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/admin/migrations/0001_initial.py</code> |
| `django-contrib-auth-management-commands-changepassword-py` | <code>cat /inputs/django/django/contrib/auth/management/commands/changepassword.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/auth/management/commands/changepassword.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/auth/management/commands/changepassword.py</code> |
| `django-contrib-auth-management-commands-createsuperuser-py` | <code>cat /inputs/django/django/contrib/auth/management/commands/createsuperuser.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/auth/management/commands/createsuperuser.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/auth/management/commands/createsuperuser.py</code> |
| `django-contrib-auth-migrations-0001_initial-py` | <code>cat /inputs/django/django/contrib/auth/migrations/0001_initial.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/auth/migrations/0001_initial.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/auth/migrations/0001_initial.py</code> |
| `django-contrib-auth-migrations-0011_update_proxy_permissions-py` | <code>cat /inputs/django/django/contrib/auth/migrations/0011_update_proxy_permissions.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/auth/migrations/0011_update_proxy_permissions.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/auth/migrations/0011_update_proxy_permissions.py</code> |
| `django-contrib-gis-db-backends-base-features-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/base/features.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/base/features.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/base/features.py</code> |
| `django-contrib-gis-db-backends-base-models-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/base/models.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/base/models.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/base/models.py</code> |
| `django-contrib-gis-db-backends-base-operations-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/base/operations.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/base/operations.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/base/operations.py</code> |
| `django-contrib-gis-db-backends-mysql-introspection-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/mysql/introspection.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/mysql/introspection.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/mysql/introspection.py</code> |
| `django-contrib-gis-db-backends-mysql-operations-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/mysql/operations.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/mysql/operations.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/mysql/operations.py</code> |
| `django-contrib-gis-db-backends-mysql-schema-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/mysql/schema.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/mysql/schema.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/mysql/schema.py</code> |
| `django-contrib-gis-db-backends-oracle-adapter-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/oracle/adapter.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/oracle/adapter.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/oracle/adapter.py</code> |
| `django-contrib-gis-db-backends-oracle-introspection-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/oracle/introspection.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/oracle/introspection.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/oracle/introspection.py</code> |
| `django-contrib-gis-db-backends-oracle-models-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/oracle/models.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/oracle/models.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/oracle/models.py</code> |
| `django-contrib-gis-db-backends-oracle-operations-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/oracle/operations.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/oracle/operations.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/oracle/operations.py</code> |
| `django-contrib-gis-db-backends-oracle-schema-py` | <code>cat /inputs/django/django/contrib/gis/db/backends/oracle/schema.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/db/backends/oracle/schema.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/db/backends/oracle/schema.py</code> |
| `django-contrib-gis-forms-fields-py` | <code>cat /inputs/django/django/contrib/gis/forms/fields.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/forms/fields.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/forms/fields.py</code> |
| `django-contrib-gis-forms-widgets-py` | <code>cat /inputs/django/django/contrib/gis/forms/widgets.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/forms/widgets.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/forms/widgets.py</code> |
| `django-contrib-gis-management-commands-ogrinspect-py` | <code>cat /inputs/django/django/contrib/gis/management/commands/ogrinspect.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/management/commands/ogrinspect.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/management/commands/ogrinspect.py</code> |
| `django-contrib-gis-sitemaps-kml-py` | <code>cat /inputs/django/django/contrib/gis/sitemaps/kml.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/sitemaps/kml.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/sitemaps/kml.py</code> |
| `django-contrib-gis-sitemaps-views-py` | <code>cat /inputs/django/django/contrib/gis/sitemaps/views.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/gis/sitemaps/views.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/gis/sitemaps/views.py</code> |
| `django-contrib-messages-storage-base-py` | <code>cat /inputs/django/django/contrib/messages/storage/base.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/messages/storage/base.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/messages/storage/base.py</code> |
| `django-contrib-messages-storage-cookie-py` | <code>cat /inputs/django/django/contrib/messages/storage/cookie.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/messages/storage/cookie.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/messages/storage/cookie.py</code> |
| `django-contrib-messages-storage-fallback-py` | <code>cat /inputs/django/django/contrib/messages/storage/fallback.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/messages/storage/fallback.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/messages/storage/fallback.py</code> |
| `django-contrib-messages-storage-session-py` | <code>cat /inputs/django/django/contrib/messages/storage/session.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/messages/storage/session.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/messages/storage/session.py</code> |
| `django-contrib-postgres-aggregates-mixins-py` | <code>cat /inputs/django/django/contrib/postgres/aggregates/mixins.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/postgres/aggregates/mixins.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/postgres/aggregates/mixins.py</code> |
| `django-contrib-postgres-aggregates-statistics-py` | <code>cat /inputs/django/django/contrib/postgres/aggregates/statistics.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/postgres/aggregates/statistics.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/postgres/aggregates/statistics.py</code> |
| `django-contrib-postgres-forms-array-py` | <code>cat /inputs/django/django/contrib/postgres/forms/array.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/postgres/forms/array.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/postgres/forms/array.py</code> |
| `django-contrib-postgres-forms-hstore-py` | <code>cat /inputs/django/django/contrib/postgres/forms/hstore.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/postgres/forms/hstore.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/postgres/forms/hstore.py</code> |
| `django-contrib-postgres-forms-ranges-py` | <code>cat /inputs/django/django/contrib/postgres/forms/ranges.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/postgres/forms/ranges.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/postgres/forms/ranges.py</code> |
| `django-contrib-staticfiles-management-commands-collectstatic-py` | <code>cat /inputs/django/django/contrib/staticfiles/management/commands/collectstatic.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/staticfiles/management/commands/collectstatic.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/staticfiles/management/commands/collectstatic.py</code> |
| `django-contrib-staticfiles-management-commands-findstatic-py` | <code>cat /inputs/django/django/contrib/staticfiles/management/commands/findstatic.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/staticfiles/management/commands/findstatic.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/staticfiles/management/commands/findstatic.py</code> |
| `django-contrib-syndication-views-py` | <code>cat /inputs/django/django/contrib/syndication/views.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/contrib/syndication/views.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/contrib/syndication/views.py</code> |
| `django-core-checks-security-base-py` | <code>cat /inputs/django/django/core/checks/security/base.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/core/checks/security/base.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/core/checks/security/base.py</code> |
| `django-core-checks-security-csrf-py` | <code>cat /inputs/django/django/core/checks/security/csrf.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/core/checks/security/csrf.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/core/checks/security/csrf.py</code> |
| `django-core-checks-security-sessions-py` | <code>cat /inputs/django/django/core/checks/security/sessions.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/core/checks/security/sessions.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/core/checks/security/sessions.py</code> |
| `django-core-mail-backends-base-py` | <code>cat /inputs/django/django/core/mail/backends/base.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/core/mail/backends/base.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/core/mail/backends/base.py</code> |
| `django-core-mail-backends-filebased-py` | <code>cat /inputs/django/django/core/mail/backends/filebased.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/core/mail/backends/filebased.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/core/mail/backends/filebased.py</code> |
| `django-core-mail-backends-smtp-py` | <code>cat /inputs/django/django/core/mail/backends/smtp.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/core/mail/backends/smtp.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/core/mail/backends/smtp.py</code> |
| `django-dispatch-dispatcher-py` | <code>cat /inputs/django/django/dispatch/dispatcher.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/dispatch/dispatcher.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/dispatch/dispatcher.py</code> |
| `django-template-backends-base-py` | <code>cat /inputs/django/django/template/backends/base.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/template/backends/base.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/template/backends/base.py</code> |
| `django-template-backends-django-py` | <code>cat /inputs/django/django/template/backends/django.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/template/backends/django.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/template/backends/django.py</code> |
| `django-template-backends-dummy-py` | <code>cat /inputs/django/django/template/backends/dummy.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/template/backends/dummy.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/template/backends/dummy.py</code> |
| `django-template-backends-jinja2-py` | <code>cat /inputs/django/django/template/backends/jinja2.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/template/backends/jinja2.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/template/backends/jinja2.py</code> |
| `django-template-loaders-base-py` | <code>cat /inputs/django/django/template/loaders/base.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/template/loaders/base.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/template/loaders/base.py</code> |
| `django-template-loaders-cached-py` | <code>cat /inputs/django/django/template/loaders/cached.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/template/loaders/cached.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/template/loaders/cached.py</code> |
| `django-template-loaders-filesystem-py` | <code>cat /inputs/django/django/template/loaders/filesystem.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/template/loaders/filesystem.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/template/loaders/filesystem.py</code> |
| `django-views-decorators-cache-py` | <code>cat /inputs/django/django/views/decorators/cache.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/views/decorators/cache.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/views/decorators/cache.py</code> |
| `django-views-decorators-clickjacking-py` | <code>cat /inputs/django/django/views/decorators/clickjacking.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/views/decorators/clickjacking.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/views/decorators/clickjacking.py</code> |
| `django-views-decorators-csrf-py` | <code>cat /inputs/django/django/views/decorators/csrf.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/views/decorators/csrf.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/views/decorators/csrf.py</code> |
| `django-views-decorators-debug-py` | <code>cat /inputs/django/django/views/decorators/debug.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/views/decorators/debug.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/views/decorators/debug.py</code> |
| `django-views-decorators-http-py` | <code>cat /inputs/django/django/views/decorators/http.py</code> | <code>grep -nE "^[[:space:]]&#42;(class&#124;def&#124;async def) " /inputs/django/django/views/decorators/http.py</code> | <code>$INPUT_ASTGREP/package/ast-grep outline /inputs/django/django/views/decorators/http.py</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| astgrep | https://registry.npmjs.org/@ast-grep/cli-linux-x64-gnu/-/cli-linux-x64-gnu-0.51.4.tgz | `a2030b4b2751ae86be87c8943ae8d136c0ca4756b5ebf47e9fd23f5a5f386826` |
| django | https://github.com/django/django | `47fe39af56ecd0ad73b9c7562511015e96b91b80` |
| flask | https://github.com/pallets/flask | `2c1b30d0503cfb064f1cb252e6614a06915a362a` |
