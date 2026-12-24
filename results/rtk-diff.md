# rtk 1.4.0 on diff, in 13 projects

**The idea.** Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.

**Question.** Does rtk make diff shorter in most projects, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | One command per project: the main file as it was 40 commits ago against the main file of today. The main file of a project is the source file in a folder that most of its last 40 commits changed, of 1,500 to 30,000 characters; the first name in the alphabet wins a tie. The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript. A 14th, stablyai/orca, is left out because its history has 5.8 GB. |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. The facts are the lines that differ, from 12 characters on |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One command output at a time, in 13 projects. It does not measure what an agent does when information is missing. The outputs of one project count as one piece of evidence. When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden. A path may stand in the output as a folder and a name below it. Left out because the output is empty or longer than 30,000 characters: floci-before, vize-before, vinext-before. Version tested: rtk 1.4.0, with its default settings. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 803 of 803 (100.0%) | 16,385 | the reference | 16,091 | the reference | 65,662 | the reference |
| expert-flags | information still visible: 803 of 803 (100.0%) | 16,385 | 0.0% (0.0% to 0.0%) | 16,091 | 0.0% (0.0% to 0.0%) | 65,662 | 0.0% (0.0% to 0.0%) |
| rtk | information still visible: 803 of 803 (100.0%) | 16,385 | 0.0% (0.0% to 0.0%) | 16,091 | 0.0% (0.0% to 0.0%) | 65,662 | 0.0% (0.0% to 0.0%) |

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

**Thesis.** rtk makes diff shorter without hiding information.

**Verdict: no change.**

**Quality first**

- information still visible: 803 of 803 (100.0%), against 803 of 803 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically 0.0%; 95% interval: 0.0% to 0.0%
- same exit code as the original in 10 of 10

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 10 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 10 of 10 items changed by less than that; the median change is 0.0%
- tokens_cl100k: 0.0% (0.0% to 0.0%), no change
- bytes: 0.0% (0.0% to 0.0%), no change

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- count tokens with a second counter: no change
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -1.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same program make it shorter without hiding information.

**Verdict: no change.**

**Quality first**

- information still visible: 803 of 803 (100.0%), against 803 of 803 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically 0.0%; 95% interval: 0.0% to 0.0%
- same exit code as the original in 10 of 10

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 10 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 10 of 10 items changed by less than that; the median change is 0.0%
- tokens_cl100k: 0.0% (0.0% to 0.0%), no change
- bytes: 0.0% (0.0% to 0.0%), no change

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- count tokens with a second counter: no change
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -1.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes it shorter than the flags an experienced developer already knows, without hiding information.

**Verdict: no change.**

**Quality first**

- information still visible: 803 of 803 (100.0%), against 803 of 803 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically 0.0%; 95% interval: 0.0% to 0.0%
- same exit code as the original in 10 of 10

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 10 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 10 of 10 items changed by less than that; the median change is 0.0%
- tokens_cl100k: 0.0% (0.0% to 0.0%), no change
- bytes: 0.0% (0.0% to 0.0%), no change

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- count tokens with a second counter: no change
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -1.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 803 of 803 (100.0%) | 803 of 803 (100.0%) | 0.0 points, everything counted | 0 / 0 / 803 | everything counted | **held** |
| expert-flags vs raw | information still visible | 803 of 803 (100.0%) | 803 of 803 (100.0%) | 0.0 points, everything counted | 0 / 0 / 803 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 803 of 803 (100.0%) | 803 of 803 (100.0%) | 0.0 points, everything counted | 0 / 0 / 803 | everything counted | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 16,385 | 16,385 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| rtk vs raw | tokens_cl100k | 16,091 | 16,091 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| rtk vs raw | bytes | 65,662 | 65,662 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| expert-flags vs raw | tokens | 16,385 | 16,385 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| expert-flags vs raw | tokens_cl100k | 16,091 | 16,091 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| expert-flags vs raw | bytes | 65,662 | 65,662 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| rtk vs expert-flags | tokens | 16,385 | 16,385 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| rtk vs expert-flags | tokens_cl100k | 16,091 | 16,091 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |
| rtk vs expert-flags | bytes | 65,662 | 65,662 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 10 | 1.0000 | 0 | no change |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `fallow-before` | [4,421](evidence/rtk-diff/fallow-before.raw.txt) | [4,421](evidence/rtk-diff/fallow-before.expert-flags.txt) | [4,421](evidence/rtk-diff/fallow-before.rtk.txt) | 252 of 252 | 252 of 252 | 252 of 252 |
| `arcadedb-before` | [412](evidence/rtk-diff/arcadedb-before.raw.txt) | [412](evidence/rtk-diff/arcadedb-before.expert-flags.txt) | [412](evidence/rtk-diff/arcadedb-before.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `nanobot-before` | [3,775](evidence/rtk-diff/nanobot-before.raw.txt) | [3,775](evidence/rtk-diff/nanobot-before.expert-flags.txt) | [3,775](evidence/rtk-diff/nanobot-before.rtk.txt) | 113 of 113 | 113 of 113 | 113 of 113 |
| `pulsar-before` | [2,198](evidence/rtk-diff/pulsar-before.raw.txt) | [2,198](evidence/rtk-diff/pulsar-before.expert-flags.txt) | [2,198](evidence/rtk-diff/pulsar-before.rtk.txt) | 103 of 103 | 103 of 103 | 103 of 103 |
| `lisette-before` | [2,636](evidence/rtk-diff/lisette-before.raw.txt) | [2,636](evidence/rtk-diff/lisette-before.expert-flags.txt) | [2,636](evidence/rtk-diff/lisette-before.rtk.txt) | 147 of 147 | 147 of 147 | 147 of 147 |
| `kestra-before` | [797](evidence/rtk-diff/kestra-before.raw.txt) | [797](evidence/rtk-diff/kestra-before.expert-flags.txt) | [797](evidence/rtk-diff/kestra-before.rtk.txt) | 37 of 37 | 37 of 37 | 37 of 37 |
| `langchain4j-before` | [514](evidence/rtk-diff/langchain4j-before.raw.txt) | [514](evidence/rtk-diff/langchain4j-before.expert-flags.txt) | [514](evidence/rtk-diff/langchain4j-before.rtk.txt) | 32 of 32 | 32 of 32 | 32 of 32 |
| `marimo-before` | [815](evidence/rtk-diff/marimo-before.raw.txt) | [815](evidence/rtk-diff/marimo-before.expert-flags.txt) | [815](evidence/rtk-diff/marimo-before.rtk.txt) | 54 of 54 | 54 of 54 | 54 of 54 |
| `cliprintingpress-before` | [41](evidence/rtk-diff/cliprintingpress-before.raw.txt) | [41](evidence/rtk-diff/cliprintingpress-before.expert-flags.txt) | [41](evidence/rtk-diff/cliprintingpress-before.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `coral-before` | [776](evidence/rtk-diff/coral-before.raw.txt) | [776](evidence/rtk-diff/coral-before.expert-flags.txt) | [776](evidence/rtk-diff/coral-before.rtk.txt) | 45 of 45 | 45 of 45 | 45 of 45 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `fallow-before` | <code>cd /inputs/fallow &amp;&amp; git show HEAD~40:crates/cli/src/migrate/v4_support.rs &gt; /tmp/before.rs &amp;&amp; diff /tmp/before.rs crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; git show HEAD~40:crates/cli/src/migrate/v4_support.rs &gt; /tmp/before.rs &amp;&amp; diff /tmp/before.rs crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; git show HEAD~40:crates/cli/src/migrate/v4_support.rs &gt; /tmp/before.rs &amp;&amp; diff /tmp/before.rs crates/cli/src/migrate/v4_support.rs</code> |
| `arcadedb-before` | <code>cd /inputs/arcadedb &amp;&amp; git show HEAD~40:engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; git show HEAD~40:engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; git show HEAD~40:engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> |
| `nanobot-before` | <code>cd /inputs/nanobot &amp;&amp; git show HEAD~40:webui/browser/gallery-language.spec.ts &gt; /tmp/before.ts &amp;&amp; diff /tmp/before.ts webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; git show HEAD~40:webui/browser/gallery-language.spec.ts &gt; /tmp/before.ts &amp;&amp; diff /tmp/before.ts webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; git show HEAD~40:webui/browser/gallery-language.spec.ts &gt; /tmp/before.ts &amp;&amp; diff /tmp/before.ts webui/browser/gallery-language.spec.ts</code> |
| `pulsar-before` | <code>cd /inputs/pulsar &amp;&amp; git show HEAD~40:pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; git show HEAD~40:pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; git show HEAD~40:pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> |
| `lisette-before` | <code>cd /inputs/lisette &amp;&amp; git show HEAD~40:crates/emit/src/lookup/facts/emit_facts.rs &gt; /tmp/before.rs &amp;&amp; diff /tmp/before.rs crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; git show HEAD~40:crates/emit/src/lookup/facts/emit_facts.rs &gt; /tmp/before.rs &amp;&amp; diff /tmp/before.rs crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; git show HEAD~40:crates/emit/src/lookup/facts/emit_facts.rs &gt; /tmp/before.rs &amp;&amp; diff /tmp/before.rs crates/emit/src/lookup/facts/emit_facts.rs</code> |
| `kestra-before` | <code>cd /inputs/kestra &amp;&amp; git show HEAD~40:core/src/main/java/io/kestra/core/storages/StorageContext.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; git show HEAD~40:core/src/main/java/io/kestra/core/storages/StorageContext.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; git show HEAD~40:core/src/main/java/io/kestra/core/storages/StorageContext.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java core/src/main/java/io/kestra/core/storages/StorageContext.java</code> |
| `langchain4j-before` | <code>cd /inputs/langchain4j &amp;&amp; git show HEAD~40:langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; git show HEAD~40:langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; git show HEAD~40:langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java &gt; /tmp/before.java &amp;&amp; diff /tmp/before.java langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> |
| `marimo-before` | <code>cd /inputs/marimo &amp;&amp; git show HEAD~40:marimo/_plugins/ui/_impl/dataframes/transforms/types.py &gt; /tmp/before.py &amp;&amp; diff /tmp/before.py marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; git show HEAD~40:marimo/_plugins/ui/_impl/dataframes/transforms/types.py &gt; /tmp/before.py &amp;&amp; diff /tmp/before.py marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; git show HEAD~40:marimo/_plugins/ui/_impl/dataframes/transforms/types.py &gt; /tmp/before.py &amp;&amp; diff /tmp/before.py marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> |
| `cliprintingpress-before` | <code>cd /inputs/cliprintingpress &amp;&amp; git show HEAD~40:internal/version/version.go &gt; /tmp/before.go &amp;&amp; diff /tmp/before.go internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; git show HEAD~40:internal/version/version.go &gt; /tmp/before.go &amp;&amp; diff /tmp/before.go internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; git show HEAD~40:internal/version/version.go &gt; /tmp/before.go &amp;&amp; diff /tmp/before.go internal/version/version.go</code> |
| `coral-before` | <code>cd /inputs/coral &amp;&amp; git show HEAD~40:apps/reef/app/components/sidebar/sidebar.test.tsx &gt; /tmp/before.tsx &amp;&amp; diff /tmp/before.tsx apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; git show HEAD~40:apps/reef/app/components/sidebar/sidebar.test.tsx &gt; /tmp/before.tsx &amp;&amp; diff /tmp/before.tsx apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; git show HEAD~40:apps/reef/app/components/sidebar/sidebar.test.tsx &gt; /tmp/before.tsx &amp;&amp; diff /tmp/before.tsx apps/reef/app/components/sidebar/sidebar.test.tsx</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| rtk | https://github.com/rtk-ai/rtk/releases/download/v1.4.0/rtk-oss-x86_64-unknown-linux-musl.tar.gz | `73a40ba6c7a1c4d2dc92f59976dfb043203e52d714d20efc906297a254a7a838` |
| fallow | https://github.com/fallow-rs/fallow | `3378684aca41d3248103fc624ccf29ab9953df48` |
| arcadedb | https://github.com/ArcadeData/arcadedb | `2c9b9485bdf098d10abb1f2b241dbbf7bba7ad83` |
| nanobot | https://github.com/HKUDS/nanobot | `7a86c3aeb38634ec5c8e375439d879ff58824182` |
| pulsar | https://github.com/apache/pulsar | `1f0c8f87df29fd209a7ab8494d6e2884656ddba3` |
| lisette | https://github.com/ivov/lisette | `f989c25b35dace519604ffc58fea35d31aa67b10` |
| kestra | https://github.com/kestra-io/kestra | `60d7f8611c806bc19fd9764e5bc91d8b210d7a81` |
| langchain4j | https://github.com/langchain4j/langchain4j | `98f6254ec5077df1ac3145b312fde06a7b855a01` |
| marimo | https://github.com/marimo-team/marimo | `ac497c139e89cf8eb579cba346959c21897da8f4` |
| cliprintingpress | https://github.com/mvanhorn/cli-printing-press | `75c60ce394d65f872367017ab4772e172390b635` |
| coral | https://github.com/withcoral/coral | `f03618d07aafc437efa4d74b0dd4f8a1e58930f9` |
