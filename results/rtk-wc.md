# rtk 1.4.0 on wc -l, in 13 projects

**The idea.** Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.

**Question.** Does rtk make wc -l shorter in most projects, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | Two commands per project: wc -l of the main file, and of the three source files that most of the last 40 commits changed. The main file of a project is the source file in a folder that most of its last 40 commits changed, of 1,500 to 30,000 characters; the first name in the alphabet wins a tie. The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript. A 14th, stablyai/orca, is left out because its history has 5.8 GB. |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. Each kind of fact is counted apart: numbers and, with three files, the name that belongs to each. With one file the command itself names it, so only the number is a fact |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One command output at a time, in 13 projects. It does not measure what an agent does when information is missing. The outputs of one project count as one piece of evidence. When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden. A path may stand in the output as a folder and a name below it. Version tested: rtk 1.4.0, with its default settings. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 104 of 104 (100.0%) | 991 | the reference | 996 | the reference | 3,562 | the reference |
| expert-flags | information still visible: 104 of 104 (100.0%) | 716 | -65.9% (-70.7% to -59.1%) | 720 | -66.0% (-70.8% to -58.8%) | 2,434 | -76.5% (-80.1% to -73.5%) |
| rtk | information still visible: 104 of 104 (100.0%) | 632 | -68.3% (-72.7% to -62.0%) | 649 | -68.0% (-72.5% to -61.5%) | 2,294 | -77.3% (-80.8% to -74.5%) |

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

### rtk vs raw

**Thesis.** rtk makes wc -l shorter without hiding information.

**Verdict: shorter output in most examples, and quality held.**

**Quality first**

- information still visible: 104 of 104 (100.0%), against 104 of 104 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -68.3%; 95% interval: -72.7% to -62.0%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- same exit code as the original in 26 of 26
- tokens_cl100k: -68.0% (-72.5% to -61.5%), shorter output
- bytes: -77.3% (-80.8% to -74.5%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0007

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -62.0%).

**What this test could have seen on tokens:** a real change of -42.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same program make it shorter without hiding information.

**Verdict: shorter output in most examples, and quality held.**

**Quality first**

- information still visible: 104 of 104 (100.0%), against 104 of 104 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -65.9%; 95% interval: -70.7% to -59.1%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- same exit code as the original in 26 of 26
- tokens_cl100k: -66.0% (-70.8% to -58.8%), shorter output
- bytes: -76.5% (-80.1% to -73.5%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0007

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -59.1%).

**What this test could have seen on tokens:** a real change of -42.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes it shorter than the flags an experienced developer already knows, without hiding information.

**Verdict: shorter output in most examples, and quality held.**

**Quality first**

- information still visible: 104 of 104 (100.0%), against 104 of 104 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -7.0%; 95% interval: -8.4% to -5.7%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- same exit code as the original in 26 of 26
- tokens_cl100k: -5.9% (-7.1% to -4.8%), shorter output
- bytes: -3.4% (-4.2% to -2.7%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0007

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -5.7%).

**What this test could have seen on tokens:** a real change of -4.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 104 of 104 (100.0%) | 104 of 104 (100.0%) | 0.0 points, everything counted | 0 / 0 / 104 | everything counted | **held** |
| expert-flags vs raw | information still visible | 104 of 104 (100.0%) | 104 of 104 (100.0%) | 0.0 points, everything counted | 0 / 0 / 104 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 104 of 104 (100.0%) | 104 of 104 (100.0%) | 0.0 points, everything counted | 0 / 0 / 104 | everything counted | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 991 | 632 | -36.2% | -69.3% | -68.3% | -72.7% to -62.0% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs raw | tokens_cl100k | 996 | 649 | -34.8% | -69.5% | -68.0% | -72.5% to -61.5% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs raw | bytes | 3,562 | 2,294 | -35.6% | -77.0% | -77.3% | -80.8% to -74.5% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| expert-flags vs raw | tokens | 991 | 716 | -27.7% | -67.4% | -65.9% | -70.7% to -59.1% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| expert-flags vs raw | tokens_cl100k | 996 | 720 | -27.7% | -67.2% | -66.0% | -70.8% to -58.8% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| expert-flags vs raw | bytes | 3,562 | 2,434 | -31.7% | -75.9% | -76.5% | -80.1% to -73.5% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs expert-flags | tokens | 716 | 632 | -11.7% | -6.9% | -7.0% | -8.4% to -5.7% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs expert-flags | tokens_cl100k | 720 | 649 | -9.9% | -5.7% | -5.9% | -7.1% to -4.8% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs expert-flags | bytes | 2,434 | 2,294 | -5.8% | -3.3% | -3.4% | -4.2% to -2.7% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `floci-three` | [67](evidence/rtk-wc/floci-three.raw.txt) | [64](evidence/rtk-wc/floci-three.expert-flags.txt) | [57](evidence/rtk-wc/floci-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `floci-one` | [20](evidence/rtk-wc/floci-one.raw.txt) | [2](evidence/rtk-wc/floci-one.expert-flags.txt) | [2](evidence/rtk-wc/floci-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `vize-three` | [63](evidence/rtk-wc/vize-three.raw.txt) | [30](evidence/rtk-wc/vize-three.expert-flags.txt) | [24](evidence/rtk-wc/vize-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `vize-one` | [20](evidence/rtk-wc/vize-one.raw.txt) | [2](evidence/rtk-wc/vize-one.expert-flags.txt) | [2](evidence/rtk-wc/vize-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `fallow-three` | [44](evidence/rtk-wc/fallow-three.raw.txt) | [38](evidence/rtk-wc/fallow-three.expert-flags.txt) | [32](evidence/rtk-wc/fallow-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `fallow-one` | [12](evidence/rtk-wc/fallow-one.raw.txt) | [2](evidence/rtk-wc/fallow-one.expert-flags.txt) | [2](evidence/rtk-wc/fallow-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `arcadedb-three` | [70](evidence/rtk-wc/arcadedb-three.raw.txt) | [64](evidence/rtk-wc/arcadedb-three.expert-flags.txt) | [57](evidence/rtk-wc/arcadedb-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `arcadedb-one` | [18](evidence/rtk-wc/arcadedb-one.raw.txt) | [2](evidence/rtk-wc/arcadedb-one.expert-flags.txt) | [2](evidence/rtk-wc/arcadedb-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `nanobot-three` | [40](evidence/rtk-wc/nanobot-three.raw.txt) | [40](evidence/rtk-wc/nanobot-three.expert-flags.txt) | [33](evidence/rtk-wc/nanobot-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `nanobot-one` | [9](evidence/rtk-wc/nanobot-one.raw.txt) | [2](evidence/rtk-wc/nanobot-one.expert-flags.txt) | [2](evidence/rtk-wc/nanobot-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `pulsar-three` | [83](evidence/rtk-wc/pulsar-three.raw.txt) | [83](evidence/rtk-wc/pulsar-three.expert-flags.txt) | [77](evidence/rtk-wc/pulsar-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `pulsar-one` | [30](evidence/rtk-wc/pulsar-one.raw.txt) | [2](evidence/rtk-wc/pulsar-one.expert-flags.txt) | [2](evidence/rtk-wc/pulsar-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `vinext-three` | [49](evidence/rtk-wc/vinext-three.raw.txt) | [49](evidence/rtk-wc/vinext-three.expert-flags.txt) | [43](evidence/rtk-wc/vinext-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `vinext-one` | [9](evidence/rtk-wc/vinext-one.raw.txt) | [2](evidence/rtk-wc/vinext-one.expert-flags.txt) | [2](evidence/rtk-wc/vinext-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `lisette-three` | [52](evidence/rtk-wc/lisette-three.raw.txt) | [37](evidence/rtk-wc/lisette-three.expert-flags.txt) | [31](evidence/rtk-wc/lisette-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `lisette-one` | [15](evidence/rtk-wc/lisette-one.raw.txt) | [2](evidence/rtk-wc/lisette-one.expert-flags.txt) | [2](evidence/rtk-wc/lisette-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `kestra-three` | [61](evidence/rtk-wc/kestra-three.raw.txt) | [55](evidence/rtk-wc/kestra-three.expert-flags.txt) | [49](evidence/rtk-wc/kestra-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `kestra-one` | [17](evidence/rtk-wc/kestra-one.raw.txt) | [2](evidence/rtk-wc/kestra-one.expert-flags.txt) | [2](evidence/rtk-wc/kestra-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `langchain4j-three` | [98](evidence/rtk-wc/langchain4j-three.raw.txt) | [98](evidence/rtk-wc/langchain4j-three.expert-flags.txt) | [91](evidence/rtk-wc/langchain4j-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `langchain4j-one` | [31](evidence/rtk-wc/langchain4j-one.raw.txt) | [2](evidence/rtk-wc/langchain4j-one.expert-flags.txt) | [2](evidence/rtk-wc/langchain4j-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `marimo-three` | [51](evidence/rtk-wc/marimo-three.raw.txt) | [45](evidence/rtk-wc/marimo-three.expert-flags.txt) | [39](evidence/rtk-wc/marimo-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `marimo-one` | [15](evidence/rtk-wc/marimo-one.raw.txt) | [2](evidence/rtk-wc/marimo-one.expert-flags.txt) | [2](evidence/rtk-wc/marimo-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `cliprintingpress-three` | [49](evidence/rtk-wc/cliprintingpress-three.raw.txt) | [49](evidence/rtk-wc/cliprintingpress-three.expert-flags.txt) | [42](evidence/rtk-wc/cliprintingpress-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `cliprintingpress-one` | [6](evidence/rtk-wc/cliprintingpress-one.raw.txt) | [2](evidence/rtk-wc/cliprintingpress-one.expert-flags.txt) | [2](evidence/rtk-wc/cliprintingpress-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `coral-three` | [50](evidence/rtk-wc/coral-three.raw.txt) | [38](evidence/rtk-wc/coral-three.expert-flags.txt) | [31](evidence/rtk-wc/coral-three.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `coral-one` | [12](evidence/rtk-wc/coral-one.raw.txt) | [2](evidence/rtk-wc/coral-one.expert-flags.txt) | [2](evidence/rtk-wc/coral-one.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `floci-three` | <code>cd /inputs/floci &amp;&amp; wc -l src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java src/main/java/io/floci/aws/services/mwaa/MwaaIdentityCenter.java src/main/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLogin.java</code> | <code>cd /inputs/floci &amp;&amp; cd src &amp;&amp; wc -l test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java main/java/io/floci/aws/services/mwaa/MwaaIdentityCenter.java main/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLogin.java</code> | <code>cd /inputs/floci &amp;&amp; rtk wc -l src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java src/main/java/io/floci/aws/services/mwaa/MwaaIdentityCenter.java src/main/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLogin.java</code> |
| `floci-one` | <code>cd /inputs/floci &amp;&amp; wc -l src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> | <code>cd /inputs/floci &amp;&amp; wc -l &lt; src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> | <code>cd /inputs/floci &amp;&amp; rtk wc -l src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> |
| `vize-three` | <code>cd /inputs/vize &amp;&amp; wc -l crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs crates/vize_canon/src/batch/virtual_project/build.rs crates/vize_canon/src/batch/virtual_project/javascript_sfc.rs</code> | <code>cd /inputs/vize &amp;&amp; cd crates/vize_canon/src/batch/virtual_project &amp;&amp; wc -l vue_codegen/javascript_syntax/tests.rs build.rs javascript_sfc.rs</code> | <code>cd /inputs/vize &amp;&amp; rtk wc -l crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs crates/vize_canon/src/batch/virtual_project/build.rs crates/vize_canon/src/batch/virtual_project/javascript_sfc.rs</code> |
| `vize-one` | <code>cd /inputs/vize &amp;&amp; wc -l crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> | <code>cd /inputs/vize &amp;&amp; wc -l &lt; crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> | <code>cd /inputs/vize &amp;&amp; rtk wc -l crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> |
| `fallow-three` | <code>cd /inputs/fallow &amp;&amp; wc -l crates/cli/src/migrate/v4_support.rs crates/cli/src/migrate/v4/mod.rs crates/extract/src/cache/types.rs</code> | <code>cd /inputs/fallow &amp;&amp; cd crates &amp;&amp; wc -l cli/src/migrate/v4_support.rs cli/src/migrate/v4/mod.rs extract/src/cache/types.rs</code> | <code>cd /inputs/fallow &amp;&amp; rtk wc -l crates/cli/src/migrate/v4_support.rs crates/cli/src/migrate/v4/mod.rs crates/extract/src/cache/types.rs</code> |
| `fallow-one` | <code>cd /inputs/fallow &amp;&amp; wc -l crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; wc -l &lt; crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; rtk wc -l crates/cli/src/migrate/v4_support.rs</code> |
| `arcadedb-three` | <code>cd /inputs/arcadedb &amp;&amp; wc -l engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java engine/src/test/java/com/arcadedb/index/vector/VectorGraphBuildPhasesTest.java engine/src/test/java/com/arcadedb/index/vector/VectorGraphHeapReleaseTest.java</code> | <code>cd /inputs/arcadedb &amp;&amp; cd engine/src &amp;&amp; wc -l main/java/com/arcadedb/engine/PaginatedComponent.java test/java/com/arcadedb/index/vector/VectorGraphBuildPhasesTest.java test/java/com/arcadedb/index/vector/VectorGraphHeapReleaseTest.java</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk wc -l engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java engine/src/test/java/com/arcadedb/index/vector/VectorGraphBuildPhasesTest.java engine/src/test/java/com/arcadedb/index/vector/VectorGraphHeapReleaseTest.java</code> |
| `arcadedb-one` | <code>cd /inputs/arcadedb &amp;&amp; wc -l engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; wc -l &lt; engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk wc -l engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> |
| `nanobot-three` | <code>cd /inputs/nanobot &amp;&amp; wc -l webui/browser/gallery-language.spec.ts packages/client-events/turn-failure.ts webui/browser/context-graph.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; wc -l webui/browser/gallery-language.spec.ts packages/client-events/turn-failure.ts webui/browser/context-graph.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; rtk wc -l webui/browser/gallery-language.spec.ts packages/client-events/turn-failure.ts webui/browser/context-graph.spec.ts</code> |
| `nanobot-one` | <code>cd /inputs/nanobot &amp;&amp; wc -l webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; wc -l &lt; webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; rtk wc -l webui/browser/gallery-language.spec.ts</code> |
| `pulsar-three` | <code>cd /inputs/pulsar &amp;&amp; wc -l pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/OpAddEntry.java managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/PositionRangeSet.java</code> | <code>cd /inputs/pulsar &amp;&amp; wc -l pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/OpAddEntry.java managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/PositionRangeSet.java</code> | <code>cd /inputs/pulsar &amp;&amp; rtk wc -l pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/OpAddEntry.java managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/PositionRangeSet.java</code> |
| `pulsar-one` | <code>cd /inputs/pulsar &amp;&amp; wc -l pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; wc -l &lt; pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; rtk wc -l pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> |
| `vinext-three` | <code>cd /inputs/vinext &amp;&amp; wc -l tests/image-route-source-worker.test.ts packages/vinext/src/server/app-fallback-renderer.ts packages/vinext/src/server/app-prerender-endpoints.ts</code> | <code>cd /inputs/vinext &amp;&amp; wc -l tests/image-route-source-worker.test.ts packages/vinext/src/server/app-fallback-renderer.ts packages/vinext/src/server/app-prerender-endpoints.ts</code> | <code>cd /inputs/vinext &amp;&amp; rtk wc -l tests/image-route-source-worker.test.ts packages/vinext/src/server/app-fallback-renderer.ts packages/vinext/src/server/app-prerender-endpoints.ts</code> |
| `vinext-one` | <code>cd /inputs/vinext &amp;&amp; wc -l tests/image-route-source-worker.test.ts</code> | <code>cd /inputs/vinext &amp;&amp; wc -l &lt; tests/image-route-source-worker.test.ts</code> | <code>cd /inputs/vinext &amp;&amp; rtk wc -l tests/image-route-source-worker.test.ts</code> |
| `lisette-three` | <code>cd /inputs/lisette &amp;&amp; wc -l crates/emit/src/lookup/facts/emit_facts.rs crates/emit/src/target/names/go_name.rs crates/emit/src/lookup/facts/queries.rs</code> | <code>cd /inputs/lisette &amp;&amp; cd crates/emit/src &amp;&amp; wc -l lookup/facts/emit_facts.rs target/names/go_name.rs lookup/facts/queries.rs</code> | <code>cd /inputs/lisette &amp;&amp; rtk wc -l crates/emit/src/lookup/facts/emit_facts.rs crates/emit/src/target/names/go_name.rs crates/emit/src/lookup/facts/queries.rs</code> |
| `lisette-one` | <code>cd /inputs/lisette &amp;&amp; wc -l crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; wc -l &lt; crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; rtk wc -l crates/emit/src/lookup/facts/emit_facts.rs</code> |
| `kestra-three` | <code>cd /inputs/kestra &amp;&amp; wc -l core/src/main/java/io/kestra/core/storages/StorageContext.java core/src/main/java/io/kestra/core/storages/InternalStorage.java core/src/test/java/io/kestra/core/storages/InternalStorageTest.java</code> | <code>cd /inputs/kestra &amp;&amp; cd core/src &amp;&amp; wc -l main/java/io/kestra/core/storages/StorageContext.java main/java/io/kestra/core/storages/InternalStorage.java test/java/io/kestra/core/storages/InternalStorageTest.java</code> | <code>cd /inputs/kestra &amp;&amp; rtk wc -l core/src/main/java/io/kestra/core/storages/StorageContext.java core/src/main/java/io/kestra/core/storages/InternalStorage.java core/src/test/java/io/kestra/core/storages/InternalStorageTest.java</code> |
| `kestra-one` | <code>cd /inputs/kestra &amp;&amp; wc -l core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; wc -l &lt; core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; rtk wc -l core/src/main/java/io/kestra/core/storages/StorageContext.java</code> |
| `langchain4j-three` | <code>cd /inputs/langchain4j &amp;&amp; wc -l langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/blackboard/BlackboardPlanner.java langchain4j-agentic/src/main/java/dev/langchain4j/agentic/planner/Planner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; wc -l langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/blackboard/BlackboardPlanner.java langchain4j-agentic/src/main/java/dev/langchain4j/agentic/planner/Planner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk wc -l langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/blackboard/BlackboardPlanner.java langchain4j-agentic/src/main/java/dev/langchain4j/agentic/planner/Planner.java</code> |
| `langchain4j-one` | <code>cd /inputs/langchain4j &amp;&amp; wc -l langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; wc -l &lt; langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk wc -l langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> |
| `marimo-three` | <code>cd /inputs/marimo &amp;&amp; wc -l marimo/_plugins/ui/_impl/dataframes/transforms/types.py marimo/_loggers.py marimo/_plugins/ui/_impl/charts/altair_transformer.py</code> | <code>cd /inputs/marimo &amp;&amp; cd marimo &amp;&amp; wc -l _plugins/ui/_impl/dataframes/transforms/types.py _loggers.py _plugins/ui/_impl/charts/altair_transformer.py</code> | <code>cd /inputs/marimo &amp;&amp; rtk wc -l marimo/_plugins/ui/_impl/dataframes/transforms/types.py marimo/_loggers.py marimo/_plugins/ui/_impl/charts/altair_transformer.py</code> |
| `marimo-one` | <code>cd /inputs/marimo &amp;&amp; wc -l marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; wc -l &lt; marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; rtk wc -l marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> |
| `cliprintingpress-three` | <code>cd /inputs/cliprintingpress &amp;&amp; wc -l internal/version/version.go testdata/golden/expected/generate-learn-disabled-api/learn-disabled-example/internal/cli/root.go internal/cli/release_test.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; wc -l internal/version/version.go testdata/golden/expected/generate-learn-disabled-api/learn-disabled-example/internal/cli/root.go internal/cli/release_test.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk wc -l internal/version/version.go testdata/golden/expected/generate-learn-disabled-api/learn-disabled-example/internal/cli/root.go internal/cli/release_test.go</code> |
| `cliprintingpress-one` | <code>cd /inputs/cliprintingpress &amp;&amp; wc -l internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; wc -l &lt; internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk wc -l internal/version/version.go</code> |
| `coral-three` | <code>cd /inputs/coral &amp;&amp; wc -l apps/reef/app/components/sidebar/sidebar.test.tsx apps/reef/app/lib/provider-recipes/client-config-hints.ts apps/reef/app/components/settings/settings-nav.test.ts</code> | <code>cd /inputs/coral &amp;&amp; cd apps/reef/app &amp;&amp; wc -l components/sidebar/sidebar.test.tsx lib/provider-recipes/client-config-hints.ts components/settings/settings-nav.test.ts</code> | <code>cd /inputs/coral &amp;&amp; rtk wc -l apps/reef/app/components/sidebar/sidebar.test.tsx apps/reef/app/lib/provider-recipes/client-config-hints.ts apps/reef/app/components/settings/settings-nav.test.ts</code> |
| `coral-one` | <code>cd /inputs/coral &amp;&amp; wc -l apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; wc -l &lt; apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; rtk wc -l apps/reef/app/components/sidebar/sidebar.test.tsx</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| rtk | https://github.com/rtk-ai/rtk/releases/download/v1.4.0/rtk-oss-x86_64-unknown-linux-musl.tar.gz | `73a40ba6c7a1c4d2dc92f59976dfb043203e52d714d20efc906297a254a7a838` |
| floci | https://github.com/floci-io/floci | `163be71874451c1b8256ddac3168a5d17ea2ac8a` |
| vize | https://github.com/ubugeeei-prod/vize | `97dec9818e66723a4f67c2907227e5ad60c82c99` |
| fallow | https://github.com/fallow-rs/fallow | `3378684aca41d3248103fc624ccf29ab9953df48` |
| arcadedb | https://github.com/ArcadeData/arcadedb | `2c9b9485bdf098d10abb1f2b241dbbf7bba7ad83` |
| nanobot | https://github.com/HKUDS/nanobot | `7a86c3aeb38634ec5c8e375439d879ff58824182` |
| pulsar | https://github.com/apache/pulsar | `1f0c8f87df29fd209a7ab8494d6e2884656ddba3` |
| vinext | https://github.com/cloudflare/vinext | `43ad0ec4cf513237df5414415a33a5dd5f00dada` |
| lisette | https://github.com/ivov/lisette | `f989c25b35dace519604ffc58fea35d31aa67b10` |
| kestra | https://github.com/kestra-io/kestra | `60d7f8611c806bc19fd9764e5bc91d8b210d7a81` |
| langchain4j | https://github.com/langchain4j/langchain4j | `98f6254ec5077df1ac3145b312fde06a7b855a01` |
| marimo | https://github.com/marimo-team/marimo | `ac497c139e89cf8eb579cba346959c21897da8f4` |
| cliprintingpress | https://github.com/mvanhorn/cli-printing-press | `75c60ce394d65f872367017ab4772e172390b635` |
| coral | https://github.com/withcoral/coral | `f03618d07aafc437efa4d74b0dd4f8a1e58930f9` |
