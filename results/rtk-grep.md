# rtk 1.4.0 on grep, in 13 projects

**The idea.** Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.

**Question.** Does rtk make grep shorter in most projects, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | Three commands per project: grep -rn and grep -rl for the name of the main file in its folder, and grep -n for the word return in the main file. The main file of a project is the source file in a folder that most of its last 40 commits changed, of 1,500 to 30,000 characters; the first name in the alphabet wins a tie. The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript. A 14th, stablyai/orca, is left out because its history has 5.8 GB. |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. Each kind of fact is counted apart: line numbers, lines from 12 characters on, folders below the one that was searched, and file names |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One command output at a time, in 13 projects. It does not measure what an agent does when information is missing. The outputs of one project count as one piece of evidence. When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden. A path may stand in the output as a folder and a name below it. Left out because the output is empty or longer than 30,000 characters: vize-name, vize-files, nanobot-name, nanobot-files, coral-name, coral-files. Version tested: rtk 1.4.0, with its default settings. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 893 of 893 (100.0%) | 12,250 | the reference | 12,109 | the reference | 50,632 | the reference |
| expert-flags | information still visible: 893 of 893 (100.0%) | 8,115 | -34.7% (-46.1% to -19.1%) | 8,033 | -34.5% (-46.0% to -18.7%) | 34,908 | -33.4% (-43.8% to -18.5%) |
| rtk | information still visible: 770 of 893 (86.2%) | 10,456 | -13.5% (-29.5% to -4.1%) | 10,341 | -13.2% (-30.3% to -3.8%) | 42,521 | -14.7% (-30.9% to -5.9%) |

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

**Thesis.** rtk makes grep shorter without hiding information.

**Verdict: saving not proven, but information is missing.**

**Quality first**

- information still visible: 770 of 893 (86.2%), against 893 of 893 (100.0%); difference -13.8 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -13.5%; 95% interval: -29.5% to -4.1%
- better in 7 items, worse in 1, equal in 5 (a change of less than 1% counts as equal); a fair coin would split 8 items at least this unevenly with probability 0.0703
- same exit code as the original in 33 of 33
- bytes: -14.7% (-30.9% to -5.9%), shorter output

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- tokens_cl100k: -13.2% (-30.3% to -3.8%), not proven

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 12 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0234 over every combination, which **disagrees**
- count tokens with a second counter: not proven
- ask all 3 questions of this test at once: the coin test becomes 0.0781

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -28.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same program make it shorter without hiding information.

**Verdict: shorter output in most of the examples that changed (3 did not), and quality held.**

**Quality first**

- information still visible: 893 of 893 (100.0%), against 893 of 893 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -34.7%; 95% interval: -46.1% to -19.1%
- better in 10 items, worse in 0, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 10 items at least this unevenly with probability 0.0020
- same exit code as the original in 33 of 33
- tokens_cl100k: -34.5% (-46.0% to -18.7%), shorter output
- bytes: -33.4% (-43.8% to -18.5%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0020 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0059

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -19.1%).

**What this test could have seen on tokens:** a real change of -39.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes it shorter than the flags an experienced developer already knows, without hiding information.

**Verdict: increase not proven: could be luck among 3 questions, but information is missing.**

**Quality first**

- information still visible: 770 of 893 (86.2%), against 893 of 893 (100.0%); difference -13.8 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically +32.5%; 95% interval: +12.4% to +65.5%
- same exit code as the original in 33 of 33

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- better in 1 items, worse in 8, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 9 items at least this unevenly with probability 0.0391
- tokens_cl100k: +32.4% (+12.2% to +65.9%), longer output
- bytes: +28.0% (+9.6% to +55.7%), not proven

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 5 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0078 over every combination, which agrees
- count tokens with a second counter: worsens
- ask all 3 questions of this test at once: the coin test becomes 0.0781

**What would change the answer on tokens:** a coin test below 0.05 after correction for the questions of this test (now 0.0781).

**What this test could have seen on tokens:** a real change of -43.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 893 of 893 (100.0%) | 770 of 893 (86.2%) | -13.8 points, everything counted | 0 / 123 / 770 | everything counted | **worse** |
| expert-flags vs raw | information still visible | 893 of 893 (100.0%) | 893 of 893 (100.0%) | 0.0 points, everything counted | 0 / 0 / 893 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 893 of 893 (100.0%) | 770 of 893 (86.2%) | -13.8 points, everything counted | 0 / 123 / 770 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 12,250 | 10,456 | -14.6% | -6.6% | -13.5% | -29.5% to -4.1% | 7 / 1 / 5 | 0.0703 | 0 | not proven |
| rtk vs raw | tokens_cl100k | 12,109 | 10,341 | -14.6% | -5.0% | -13.2% | -30.3% to -3.8% | 7 / 1 / 5 | 0.0703 | 0 | not proven |
| rtk vs raw | bytes | 50,632 | 42,521 | -16.0% | -6.3% | -14.7% | -30.9% to -5.9% | 8 / 0 / 5 | 0.0078 | 0 | shorter output |
| expert-flags vs raw | tokens | 12,250 | 8,115 | -33.8% | -40.4% | -34.7% | -46.1% to -19.1% | 10 / 0 / 3 | 0.0020 | 0 | shorter output |
| expert-flags vs raw | tokens_cl100k | 12,109 | 8,033 | -33.7% | -40.8% | -34.5% | -46.0% to -18.7% | 10 / 0 / 3 | 0.0020 | 0 | shorter output |
| expert-flags vs raw | bytes | 50,632 | 34,908 | -31.1% | -38.5% | -33.4% | -43.8% to -18.5% | 10 / 0 / 3 | 0.0020 | 0 | shorter output |
| rtk vs expert-flags | tokens | 8,115 | 10,456 | +28.8% | +24.9% | +32.5% | +12.4% to +65.5% | 1 / 8 / 4 | 0.0391 | 0 | not proven |
| rtk vs expert-flags | tokens_cl100k | 8,033 | 10,341 | +28.7% | +23.9% | +32.4% | +12.2% to +65.9% | 1 / 8 / 4 | 0.0391 | 0 | longer output |
| rtk vs expert-flags | bytes | 34,908 | 42,521 | +21.8% | +21.1% | +28.0% | +9.6% to +55.7% | 2 / 8 / 3 | 0.1094 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `floci-name` | [27](evidence/rtk-grep/floci-name.raw.txt) | [13](evidence/rtk-grep/floci-name.expert-flags.txt) | [27](evidence/rtk-grep/floci-name.rtk.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `floci-return` | [212](evidence/rtk-grep/floci-return.raw.txt) | [212](evidence/rtk-grep/floci-return.expert-flags.txt) | [212](evidence/rtk-grep/floci-return.rtk.txt) | 19 of 19 | 19 of 19 | 19 of 19 |
| `floci-files` | [18](evidence/rtk-grep/floci-files.raw.txt) | [5](evidence/rtk-grep/floci-files.expert-flags.txt) | [18](evidence/rtk-grep/floci-files.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `vize-return` | [280](evidence/rtk-grep/vize-return.raw.txt) | [280](evidence/rtk-grep/vize-return.expert-flags.txt) | [280](evidence/rtk-grep/vize-return.rtk.txt) | 14 of 14 | 14 of 14 | 14 of 14 |
| `fallow-name` | [67](evidence/rtk-grep/fallow-name.raw.txt) | [45](evidence/rtk-grep/fallow-name.expert-flags.txt) | [67](evidence/rtk-grep/fallow-name.rtk.txt) | 9 of 9 | 9 of 9 | 9 of 9 |
| `fallow-return` | [63](evidence/rtk-grep/fallow-return.raw.txt) | [63](evidence/rtk-grep/fallow-return.expert-flags.txt) | [63](evidence/rtk-grep/fallow-return.rtk.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `fallow-files` | [35](evidence/rtk-grep/fallow-files.raw.txt) | [14](evidence/rtk-grep/fallow-files.expert-flags.txt) | [26](evidence/rtk-grep/fallow-files.rtk.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `arcadedb-name` | [4,183](evidence/rtk-grep/arcadedb-name.raw.txt) | [2,484](evidence/rtk-grep/arcadedb-name.expert-flags.txt) | [4,183](evidence/rtk-grep/arcadedb-name.rtk.txt) | 215 of 215 | 215 of 215 | 215 of 215 |
| `arcadedb-return` | [102](evidence/rtk-grep/arcadedb-return.raw.txt) | [102](evidence/rtk-grep/arcadedb-return.expert-flags.txt) | [102](evidence/rtk-grep/arcadedb-return.rtk.txt) | 21 of 21 | 21 of 21 | 21 of 21 |
| `arcadedb-files` | [311](evidence/rtk-grep/arcadedb-files.raw.txt) | [101](evidence/rtk-grep/arcadedb-files.expert-flags.txt) | [117](evidence/rtk-grep/arcadedb-files.rtk.txt) | 19 of 19 | 19 of 19 | 19 of 19 |
| `nanobot-return` | [29](evidence/rtk-grep/nanobot-return.raw.txt) | [29](evidence/rtk-grep/nanobot-return.expert-flags.txt) | [29](evidence/rtk-grep/nanobot-return.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `pulsar-name` | [47](evidence/rtk-grep/pulsar-name.raw.txt) | [24](evidence/rtk-grep/pulsar-name.expert-flags.txt) | [47](evidence/rtk-grep/pulsar-name.rtk.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `pulsar-return` | [109](evidence/rtk-grep/pulsar-return.raw.txt) | [109](evidence/rtk-grep/pulsar-return.expert-flags.txt) | [109](evidence/rtk-grep/pulsar-return.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `pulsar-files` | [29](evidence/rtk-grep/pulsar-files.raw.txt) | [7](evidence/rtk-grep/pulsar-files.expert-flags.txt) | [29](evidence/rtk-grep/pulsar-files.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `vinext-name` | [324](evidence/rtk-grep/vinext-name.raw.txt) | [303](evidence/rtk-grep/vinext-name.expert-flags.txt) | [324](evidence/rtk-grep/vinext-name.rtk.txt) | 13 of 13 | 13 of 13 | 13 of 13 |
| `vinext-return` | [61](evidence/rtk-grep/vinext-return.raw.txt) | [61](evidence/rtk-grep/vinext-return.expert-flags.txt) | [61](evidence/rtk-grep/vinext-return.rtk.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `vinext-files` | [167](evidence/rtk-grep/vinext-files.raw.txt) | [147](evidence/rtk-grep/vinext-files.expert-flags.txt) | [136](evidence/rtk-grep/vinext-files.rtk.txt) | 17 of 17 | 17 of 17 | 17 of 17 |
| `lisette-name` | [265](evidence/rtk-grep/lisette-name.raw.txt) | [175](evidence/rtk-grep/lisette-name.expert-flags.txt) | [265](evidence/rtk-grep/lisette-name.rtk.txt) | 15 of 15 | 15 of 15 | 15 of 15 |
| `lisette-return` | [429](evidence/rtk-grep/lisette-return.raw.txt) | [429](evidence/rtk-grep/lisette-return.expert-flags.txt) | [262](evidence/rtk-grep/lisette-return.rtk.txt) | 64 of 64 | 64 of 64 | 43 of 64 |
| `lisette-files` | [109](evidence/rtk-grep/lisette-files.raw.txt) | [35](evidence/rtk-grep/lisette-files.expert-flags.txt) | [49](evidence/rtk-grep/lisette-files.rtk.txt) | 8 of 8 | 8 of 8 | 8 of 8 |
| `kestra-name` | [2,659](evidence/rtk-grep/kestra-name.raw.txt) | [1,501](evidence/rtk-grep/kestra-name.expert-flags.txt) | [1,770](evidence/rtk-grep/kestra-name.rtk.txt) | 153 of 153 | 153 of 153 | 99 of 153 |
| `kestra-return` | [688](evidence/rtk-grep/kestra-return.raw.txt) | [688](evidence/rtk-grep/kestra-return.expert-flags.txt) | [370](evidence/rtk-grep/kestra-return.rtk.txt) | 88 of 88 | 88 of 88 | 40 of 88 |
| `kestra-files` | [128](evidence/rtk-grep/kestra-files.raw.txt) | [34](evidence/rtk-grep/kestra-files.expert-flags.txt) | [50](evidence/rtk-grep/kestra-files.rtk.txt) | 9 of 9 | 9 of 9 | 9 of 9 |
| `langchain4j-name` | [283](evidence/rtk-grep/langchain4j-name.raw.txt) | [113](evidence/rtk-grep/langchain4j-name.expert-flags.txt) | [283](evidence/rtk-grep/langchain4j-name.rtk.txt) | 14 of 14 | 14 of 14 | 14 of 14 |
| `langchain4j-return` | [96](evidence/rtk-grep/langchain4j-return.raw.txt) | [96](evidence/rtk-grep/langchain4j-return.expert-flags.txt) | [96](evidence/rtk-grep/langchain4j-return.rtk.txt) | 20 of 20 | 20 of 20 | 20 of 20 |
| `langchain4j-files` | [58](evidence/rtk-grep/langchain4j-files.raw.txt) | [8](evidence/rtk-grep/langchain4j-files.expert-flags.txt) | [38](evidence/rtk-grep/langchain4j-files.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `marimo-name` | [661](evidence/rtk-grep/marimo-name.raw.txt) | [357](evidence/rtk-grep/marimo-name.expert-flags.txt) | [661](evidence/rtk-grep/marimo-name.rtk.txt) | 42 of 42 | 42 of 42 | 42 of 42 |
| `marimo-return` | [161](evidence/rtk-grep/marimo-return.raw.txt) | [161](evidence/rtk-grep/marimo-return.expert-flags.txt) | [161](evidence/rtk-grep/marimo-return.rtk.txt) | 32 of 32 | 32 of 32 | 32 of 32 |
| `marimo-files` | [59](evidence/rtk-grep/marimo-files.raw.txt) | [12](evidence/rtk-grep/marimo-files.expert-flags.txt) | [28](evidence/rtk-grep/marimo-files.rtk.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `cliprintingpress-name` | [320](evidence/rtk-grep/cliprintingpress-name.raw.txt) | [241](evidence/rtk-grep/cliprintingpress-name.expert-flags.txt) | [320](evidence/rtk-grep/cliprintingpress-name.rtk.txt) | 30 of 30 | 30 of 30 | 30 of 30 |
| `cliprintingpress-return` | [73](evidence/rtk-grep/cliprintingpress-return.raw.txt) | [73](evidence/rtk-grep/cliprintingpress-return.expert-flags.txt) | [73](evidence/rtk-grep/cliprintingpress-return.rtk.txt) | 13 of 13 | 13 of 13 | 13 of 13 |
| `cliprintingpress-files` | [10](evidence/rtk-grep/cliprintingpress-files.raw.txt) | [6](evidence/rtk-grep/cliprintingpress-files.expert-flags.txt) | [13](evidence/rtk-grep/cliprintingpress-files.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `coral-return` | [187](evidence/rtk-grep/coral-return.raw.txt) | [187](evidence/rtk-grep/coral-return.expert-flags.txt) | [187](evidence/rtk-grep/coral-return.rtk.txt) | 21 of 21 | 21 of 21 | 21 of 21 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `floci-name` | <code>cd /inputs/floci &amp;&amp; grep -rn "IdentityCenterLoginTest" src/test/java/io/floci/aws/services/mwaa/proxy</code> | <code>cd /inputs/floci &amp;&amp; cd src/test/java/io/floci/aws/services/mwaa/proxy &amp;&amp; git grep -n --heading "IdentityCenterLoginTest"</code> | <code>cd /inputs/floci &amp;&amp; rtk grep -rn "IdentityCenterLoginTest" src/test/java/io/floci/aws/services/mwaa/proxy</code> |
| `floci-return` | <code>cd /inputs/floci &amp;&amp; grep -n "return" src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> | <code>cd /inputs/floci &amp;&amp; grep -n "return" src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> | <code>cd /inputs/floci &amp;&amp; rtk grep -n "return" src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> |
| `floci-files` | <code>cd /inputs/floci &amp;&amp; grep -rl "IdentityCenterLoginTest" src/test/java/io/floci/aws/services/mwaa/proxy</code> | <code>cd /inputs/floci &amp;&amp; cd src/test/java/io/floci/aws/services/mwaa/proxy &amp;&amp; grep -rl "IdentityCenterLoginTest"</code> | <code>cd /inputs/floci &amp;&amp; rtk grep -rl "IdentityCenterLoginTest" src/test/java/io/floci/aws/services/mwaa/proxy</code> |
| `vize-return` | <code>cd /inputs/vize &amp;&amp; grep -n "return" crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> | <code>cd /inputs/vize &amp;&amp; grep -n "return" crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> | <code>cd /inputs/vize &amp;&amp; rtk grep -n "return" crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> |
| `fallow-name` | <code>cd /inputs/fallow &amp;&amp; grep -rn "v4_support" crates/cli/src/migrate</code> | <code>cd /inputs/fallow &amp;&amp; cd crates/cli/src/migrate &amp;&amp; git grep -n --heading "v4_support"</code> | <code>cd /inputs/fallow &amp;&amp; rtk grep -rn "v4_support" crates/cli/src/migrate</code> |
| `fallow-return` | <code>cd /inputs/fallow &amp;&amp; grep -n "return" crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; grep -n "return" crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; rtk grep -n "return" crates/cli/src/migrate/v4_support.rs</code> |
| `fallow-files` | <code>cd /inputs/fallow &amp;&amp; grep -rl "v4_support" crates/cli/src/migrate</code> | <code>cd /inputs/fallow &amp;&amp; cd crates/cli/src/migrate &amp;&amp; grep -rl "v4_support"</code> | <code>cd /inputs/fallow &amp;&amp; rtk grep -rl "v4_support" crates/cli/src/migrate</code> |
| `arcadedb-name` | <code>cd /inputs/arcadedb &amp;&amp; grep -rn "PaginatedComponent" engine/src/main/java/com/arcadedb/engine</code> | <code>cd /inputs/arcadedb &amp;&amp; cd engine/src/main/java/com/arcadedb/engine &amp;&amp; git grep -n --heading "PaginatedComponent"</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk grep -rn "PaginatedComponent" engine/src/main/java/com/arcadedb/engine</code> |
| `arcadedb-return` | <code>cd /inputs/arcadedb &amp;&amp; grep -n "return" engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; grep -n "return" engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk grep -n "return" engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> |
| `arcadedb-files` | <code>cd /inputs/arcadedb &amp;&amp; grep -rl "PaginatedComponent" engine/src/main/java/com/arcadedb/engine</code> | <code>cd /inputs/arcadedb &amp;&amp; cd engine/src/main/java/com/arcadedb/engine &amp;&amp; grep -rl "PaginatedComponent"</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk grep -rl "PaginatedComponent" engine/src/main/java/com/arcadedb/engine</code> |
| `nanobot-return` | <code>cd /inputs/nanobot &amp;&amp; grep -n "return" webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; grep -n "return" webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; rtk grep -n "return" webui/browser/gallery-language.spec.ts</code> |
| `pulsar-name` | <code>cd /inputs/pulsar &amp;&amp; grep -rn "FunctionApiV3ResourceTest" pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3</code> | <code>cd /inputs/pulsar &amp;&amp; cd pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3 &amp;&amp; git grep -n --heading "FunctionApiV3ResourceTest"</code> | <code>cd /inputs/pulsar &amp;&amp; rtk grep -rn "FunctionApiV3ResourceTest" pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3</code> |
| `pulsar-return` | <code>cd /inputs/pulsar &amp;&amp; grep -n "return" pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; grep -n "return" pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; rtk grep -n "return" pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> |
| `pulsar-files` | <code>cd /inputs/pulsar &amp;&amp; grep -rl "FunctionApiV3ResourceTest" pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3</code> | <code>cd /inputs/pulsar &amp;&amp; cd pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3 &amp;&amp; grep -rl "FunctionApiV3ResourceTest"</code> | <code>cd /inputs/pulsar &amp;&amp; rtk grep -rl "FunctionApiV3ResourceTest" pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3</code> |
| `vinext-name` | <code>cd /inputs/vinext &amp;&amp; grep -rn "image-route-source-worker.test" tests</code> | <code>cd /inputs/vinext &amp;&amp; cd tests &amp;&amp; git grep -n --heading "image-route-source-worker.test"</code> | <code>cd /inputs/vinext &amp;&amp; rtk grep -rn "image-route-source-worker.test" tests</code> |
| `vinext-return` | <code>cd /inputs/vinext &amp;&amp; grep -n "return" tests/image-route-source-worker.test.ts</code> | <code>cd /inputs/vinext &amp;&amp; grep -n "return" tests/image-route-source-worker.test.ts</code> | <code>cd /inputs/vinext &amp;&amp; rtk grep -n "return" tests/image-route-source-worker.test.ts</code> |
| `vinext-files` | <code>cd /inputs/vinext &amp;&amp; grep -rl "image-route-source-worker.test" tests</code> | <code>cd /inputs/vinext &amp;&amp; cd tests &amp;&amp; grep -rl "image-route-source-worker.test"</code> | <code>cd /inputs/vinext &amp;&amp; rtk grep -rl "image-route-source-worker.test" tests</code> |
| `lisette-name` | <code>cd /inputs/lisette &amp;&amp; grep -rn "emit_facts" crates/emit/src/lookup/facts</code> | <code>cd /inputs/lisette &amp;&amp; cd crates/emit/src/lookup/facts &amp;&amp; git grep -n --heading "emit_facts"</code> | <code>cd /inputs/lisette &amp;&amp; rtk grep -rn "emit_facts" crates/emit/src/lookup/facts</code> |
| `lisette-return` | <code>cd /inputs/lisette &amp;&amp; grep -n "return" crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; grep -n "return" crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; rtk grep -n "return" crates/emit/src/lookup/facts/emit_facts.rs</code> |
| `lisette-files` | <code>cd /inputs/lisette &amp;&amp; grep -rl "emit_facts" crates/emit/src/lookup/facts</code> | <code>cd /inputs/lisette &amp;&amp; cd crates/emit/src/lookup/facts &amp;&amp; grep -rl "emit_facts"</code> | <code>cd /inputs/lisette &amp;&amp; rtk grep -rl "emit_facts" crates/emit/src/lookup/facts</code> |
| `kestra-name` | <code>cd /inputs/kestra &amp;&amp; grep -rn "StorageContext" core/src/main/java/io/kestra/core/storages</code> | <code>cd /inputs/kestra &amp;&amp; cd core/src/main/java/io/kestra/core/storages &amp;&amp; git grep -n --heading "StorageContext"</code> | <code>cd /inputs/kestra &amp;&amp; rtk grep -rn "StorageContext" core/src/main/java/io/kestra/core/storages</code> |
| `kestra-return` | <code>cd /inputs/kestra &amp;&amp; grep -n "return" core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; grep -n "return" core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; rtk grep -n "return" core/src/main/java/io/kestra/core/storages/StorageContext.java</code> |
| `kestra-files` | <code>cd /inputs/kestra &amp;&amp; grep -rl "StorageContext" core/src/main/java/io/kestra/core/storages</code> | <code>cd /inputs/kestra &amp;&amp; cd core/src/main/java/io/kestra/core/storages &amp;&amp; grep -rl "StorageContext"</code> | <code>cd /inputs/kestra &amp;&amp; rtk grep -rl "StorageContext" core/src/main/java/io/kestra/core/storages</code> |
| `langchain4j-name` | <code>cd /inputs/langchain4j &amp;&amp; grep -rn "BDIPlanner" langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi</code> | <code>cd /inputs/langchain4j &amp;&amp; cd langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi &amp;&amp; git grep -n --heading "BDIPlanner"</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk grep -rn "BDIPlanner" langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi</code> |
| `langchain4j-return` | <code>cd /inputs/langchain4j &amp;&amp; grep -n "return" langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; grep -n "return" langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk grep -n "return" langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> |
| `langchain4j-files` | <code>cd /inputs/langchain4j &amp;&amp; grep -rl "BDIPlanner" langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi</code> | <code>cd /inputs/langchain4j &amp;&amp; cd langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi &amp;&amp; grep -rl "BDIPlanner"</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk grep -rl "BDIPlanner" langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi</code> |
| `marimo-name` | <code>cd /inputs/marimo &amp;&amp; grep -rn "types" marimo/_plugins/ui/_impl/dataframes/transforms</code> | <code>cd /inputs/marimo &amp;&amp; cd marimo/_plugins/ui/_impl/dataframes/transforms &amp;&amp; git grep -n --heading "types"</code> | <code>cd /inputs/marimo &amp;&amp; rtk grep -rn "types" marimo/_plugins/ui/_impl/dataframes/transforms</code> |
| `marimo-return` | <code>cd /inputs/marimo &amp;&amp; grep -n "return" marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; grep -n "return" marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; rtk grep -n "return" marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> |
| `marimo-files` | <code>cd /inputs/marimo &amp;&amp; grep -rl "types" marimo/_plugins/ui/_impl/dataframes/transforms</code> | <code>cd /inputs/marimo &amp;&amp; cd marimo/_plugins/ui/_impl/dataframes/transforms &amp;&amp; grep -rl "types"</code> | <code>cd /inputs/marimo &amp;&amp; rtk grep -rl "types" marimo/_plugins/ui/_impl/dataframes/transforms</code> |
| `cliprintingpress-name` | <code>cd /inputs/cliprintingpress &amp;&amp; grep -rn "version" internal/version</code> | <code>cd /inputs/cliprintingpress &amp;&amp; cd internal/version &amp;&amp; git grep -n --heading "version"</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk grep -rn "version" internal/version</code> |
| `cliprintingpress-return` | <code>cd /inputs/cliprintingpress &amp;&amp; grep -n "return" internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; grep -n "return" internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk grep -n "return" internal/version/version.go</code> |
| `cliprintingpress-files` | <code>cd /inputs/cliprintingpress &amp;&amp; grep -rl "version" internal/version</code> | <code>cd /inputs/cliprintingpress &amp;&amp; cd internal/version &amp;&amp; grep -rl "version"</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk grep -rl "version" internal/version</code> |
| `coral-return` | <code>cd /inputs/coral &amp;&amp; grep -n "return" apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; grep -n "return" apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; rtk grep -n "return" apps/reef/app/components/sidebar/sidebar.test.tsx</code> |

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
