# rtk 1.4.0 on find, in 13 projects

**The idea.** Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.

**Question.** Does rtk make find shorter in most projects, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | Three commands per project: files of the main kind in the folder of the main file, every file there, and every file of the project whose name starts like the main file. The main file of a project is the source file in a folder that most of its last 40 commits changed, of 1,500 to 30,000 characters; the first name in the alphabet wins a tie. The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript. A 14th, stablyai/orca, is left out because its history has 5.8 GB. |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. Each kind of fact is counted apart: folders below the one that was searched, and names |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One command output at a time, in 13 projects. It does not measure what an agent does when information is missing. The outputs of one project count as one piece of evidence. When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden. A path may stand in the output as a folder and a name below it. Left out because the output is empty or longer than 30,000 characters: vize-name, vinext-kind, vinext-files. Version tested: rtk 1.4.0, with its default settings. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 876 of 876 (100.0%) | 12,511 | the reference | 12,124 | the reference | 46,114 | the reference |
| expert-flags | information still visible: 876 of 876 (100.0%) | 5,902 | -53.2% (-65.8% to -41.7%) | 5,869 | -52.8% (-64.5% to -41.3%) | 22,805 | -52.8% (-65.5% to -41.4%) |
| rtk | information still visible: 577 of 876 (65.9%) | 3,241 | -60.9% (-71.5% to -48.0%) | 3,241 | -60.5% (-70.6% to -48.0%) | 13,667 | -59.9% (-70.3% to -48.0%) |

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

**Thesis.** rtk makes find shorter without hiding information.

**Verdict: shorter output in most examples, but information is missing.**

**Quality first**

- information still visible: 577 of 876 (65.9%), against 876 of 876 (100.0%); difference -34.1 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -60.9%; 95% interval: -71.5% to -48.0%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- same exit code as the original in 36 of 36
- tokens_cl100k: -60.5% (-70.6% to -48.0%), shorter output
- bytes: -59.9% (-70.3% to -48.0%), shorter output

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0007

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -48.0%).

**What this test could have seen on tokens:** a real change of -57.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same program make it shorter without hiding information.

**Verdict: shorter output in most examples, and quality held.**

**Quality first**

- information still visible: 876 of 876 (100.0%), against 876 of 876 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -53.2%; 95% interval: -65.8% to -41.7%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- same exit code as the original in 36 of 36
- tokens_cl100k: -52.8% (-64.5% to -41.3%), shorter output
- bytes: -52.8% (-65.5% to -41.4%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0007

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -41.7%).

**What this test could have seen on tokens:** a real change of -48.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes it shorter than the flags an experienced developer already knows, without hiding information.

**Verdict: saving not proven, but information is missing.**

**Quality first**

- information still visible: 577 of 876 (65.9%), against 876 of 876 (100.0%); difference -34.1 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -16.5%; 95% interval: -54.0% to -4.2%
- better in 7 items, worse in 1, equal in 5 (a change of less than 1% counts as equal); a fair coin would split 8 items at least this unevenly with probability 0.0703
- same exit code as the original in 36 of 36
- bytes: -15.0% (-45.1% to -4.7%), shorter output

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- tokens_cl100k: -16.4% (-54.5% to -4.2%), not proven

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 12 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0156 over every combination, which **disagrees**
- count tokens with a second counter: not proven
- ask all 3 questions of this test at once: the coin test becomes 0.0703

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -37.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 876 of 876 (100.0%) | 577 of 876 (65.9%) | -34.1 points, everything counted | 0 / 299 / 577 | everything counted | **worse** |
| expert-flags vs raw | information still visible | 876 of 876 (100.0%) | 876 of 876 (100.0%) | 0.0 points, everything counted | 0 / 0 / 876 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 876 of 876 (100.0%) | 577 of 876 (65.9%) | -34.1 points, everything counted | 0 / 299 / 577 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 12,511 | 3,241 | -74.1% | -60.7% | -60.9% | -71.5% to -48.0% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs raw | tokens_cl100k | 12,124 | 3,241 | -73.3% | -60.7% | -60.5% | -70.6% to -48.0% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs raw | bytes | 46,114 | 13,667 | -70.4% | -51.1% | -59.9% | -70.3% to -48.0% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| expert-flags vs raw | tokens | 12,511 | 5,902 | -52.8% | -49.5% | -53.2% | -65.8% to -41.7% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| expert-flags vs raw | tokens_cl100k | 12,124 | 5,869 | -51.6% | -48.0% | -52.8% | -64.5% to -41.3% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| expert-flags vs raw | bytes | 46,114 | 22,805 | -50.5% | -49.8% | -52.8% | -65.5% to -41.4% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs expert-flags | tokens | 5,902 | 3,241 | -45.1% | -5.6% | -16.5% | -54.0% to -4.2% | 7 / 1 / 5 | 0.0703 | 0 | not proven |
| rtk vs expert-flags | tokens_cl100k | 5,869 | 3,241 | -44.8% | -5.6% | -16.4% | -54.5% to -4.2% | 7 / 1 / 5 | 0.0703 | 0 | not proven |
| rtk vs expert-flags | bytes | 22,805 | 13,667 | -40.1% | -4.9% | -15.0% | -45.1% to -4.7% | 8 / 0 / 5 | 0.0078 | 0 | shorter output |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `floci-kind` | [120](evidence/rtk-find/floci-kind.raw.txt) | [47](evidence/rtk-find/floci-kind.expert-flags.txt) | [47](evidence/rtk-find/floci-kind.rtk.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `floci-name` | [19](evidence/rtk-find/floci-name.raw.txt) | [18](evidence/rtk-find/floci-name.expert-flags.txt) | [18](evidence/rtk-find/floci-name.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `floci-files` | [120](evidence/rtk-find/floci-files.raw.txt) | [47](evidence/rtk-find/floci-files.expert-flags.txt) | [47](evidence/rtk-find/floci-files.rtk.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `vize-kind` | [154](evidence/rtk-find/vize-kind.raw.txt) | [29](evidence/rtk-find/vize-kind.expert-flags.txt) | [25](evidence/rtk-find/vize-kind.rtk.txt) | 8 of 8 | 8 of 8 | 8 of 8 |
| `vize-files` | [154](evidence/rtk-find/vize-files.raw.txt) | [29](evidence/rtk-find/vize-files.expert-flags.txt) | [25](evidence/rtk-find/vize-files.rtk.txt) | 8 of 8 | 8 of 8 | 8 of 8 |
| `fallow-kind` | [863](evidence/rtk-find/fallow-kind.raw.txt) | [403](evidence/rtk-find/fallow-kind.expert-flags.txt) | [200](evidence/rtk-find/fallow-kind.rtk.txt) | 64 of 64 | 64 of 64 | 50 of 64 |
| `fallow-name` | [12](evidence/rtk-find/fallow-name.raw.txt) | [11](evidence/rtk-find/fallow-name.expert-flags.txt) | [11](evidence/rtk-find/fallow-name.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `fallow-files` | [1,920](evidence/rtk-find/fallow-files.raw.txt) | [1,033](evidence/rtk-find/fallow-files.expert-flags.txt) | [213](evidence/rtk-find/fallow-files.rtk.txt) | 126 of 126 | 126 of 126 | 50 of 126 |
| `arcadedb-kind` | [2,041](evidence/rtk-find/arcadedb-kind.raw.txt) | [751](evidence/rtk-find/arcadedb-kind.expert-flags.txt) | [257](evidence/rtk-find/arcadedb-kind.rtk.txt) | 116 of 116 | 116 of 116 | 51 of 116 |
| `arcadedb-name` | [193](evidence/rtk-find/arcadedb-name.raw.txt) | [184](evidence/rtk-find/arcadedb-name.expert-flags.txt) | [100](evidence/rtk-find/arcadedb-name.rtk.txt) | 11 of 11 | 11 of 11 | 11 of 11 |
| `arcadedb-files` | [2,041](evidence/rtk-find/arcadedb-files.raw.txt) | [751](evidence/rtk-find/arcadedb-files.expert-flags.txt) | [257](evidence/rtk-find/arcadedb-files.rtk.txt) | 116 of 116 | 116 of 116 | 51 of 116 |
| `nanobot-kind` | [519](evidence/rtk-find/nanobot-kind.raw.txt) | [326](evidence/rtk-find/nanobot-kind.expert-flags.txt) | [312](evidence/rtk-find/nanobot-kind.rtk.txt) | 56 of 56 | 56 of 56 | 50 of 56 |
| `nanobot-name` | [8](evidence/rtk-find/nanobot-name.raw.txt) | [7](evidence/rtk-find/nanobot-name.expert-flags.txt) | [7](evidence/rtk-find/nanobot-name.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `nanobot-files` | [1,069](evidence/rtk-find/nanobot-files.raw.txt) | [698](evidence/rtk-find/nanobot-files.expert-flags.txt) | [345](evidence/rtk-find/nanobot-files.rtk.txt) | 107 of 107 | 107 of 107 | 51 of 107 |
| `pulsar-kind` | [146](evidence/rtk-find/pulsar-kind.raw.txt) | [36](evidence/rtk-find/pulsar-kind.expert-flags.txt) | [36](evidence/rtk-find/pulsar-kind.rtk.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `pulsar-name` | [30](evidence/rtk-find/pulsar-name.raw.txt) | [29](evidence/rtk-find/pulsar-name.expert-flags.txt) | [30](evidence/rtk-find/pulsar-name.rtk.txt) | 2 of 2 | 2 of 2 | 1 of 2 |
| `pulsar-files` | [146](evidence/rtk-find/pulsar-files.raw.txt) | [36](evidence/rtk-find/pulsar-files.expert-flags.txt) | [36](evidence/rtk-find/pulsar-files.rtk.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `vinext-name` | [8](evidence/rtk-find/vinext-name.raw.txt) | [7](evidence/rtk-find/vinext-name.expert-flags.txt) | [7](evidence/rtk-find/vinext-name.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `lisette-kind` | [247](evidence/rtk-find/lisette-kind.raw.txt) | [78](evidence/rtk-find/lisette-kind.expert-flags.txt) | [78](evidence/rtk-find/lisette-kind.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `lisette-name` | [15](evidence/rtk-find/lisette-name.raw.txt) | [14](evidence/rtk-find/lisette-name.expert-flags.txt) | [14](evidence/rtk-find/lisette-name.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `lisette-files` | [247](evidence/rtk-find/lisette-files.raw.txt) | [78](evidence/rtk-find/lisette-files.expert-flags.txt) | [78](evidence/rtk-find/lisette-files.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `kestra-kind` | [571](evidence/rtk-find/kestra-kind.raw.txt) | [178](evidence/rtk-find/kestra-kind.expert-flags.txt) | [140](evidence/rtk-find/kestra-kind.rtk.txt) | 36 of 36 | 36 of 36 | 36 of 36 |
| `kestra-name` | [34](evidence/rtk-find/kestra-name.raw.txt) | [32](evidence/rtk-find/kestra-name.expert-flags.txt) | [32](evidence/rtk-find/kestra-name.rtk.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `kestra-files` | [571](evidence/rtk-find/kestra-files.raw.txt) | [178](evidence/rtk-find/kestra-files.expert-flags.txt) | [140](evidence/rtk-find/kestra-files.rtk.txt) | 36 of 36 | 36 of 36 | 36 of 36 |
| `langchain4j-kind` | [58](evidence/rtk-find/langchain4j-kind.raw.txt) | [8](evidence/rtk-find/langchain4j-kind.expert-flags.txt) | [8](evidence/rtk-find/langchain4j-kind.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `langchain4j-name` | [97](evidence/rtk-find/langchain4j-name.raw.txt) | [94](evidence/rtk-find/langchain4j-name.expert-flags.txt) | [79](evidence/rtk-find/langchain4j-name.rtk.txt) | 6 of 6 | 6 of 6 | 3 of 6 |
| `langchain4j-files` | [58](evidence/rtk-find/langchain4j-files.raw.txt) | [8](evidence/rtk-find/langchain4j-files.expert-flags.txt) | [8](evidence/rtk-find/langchain4j-files.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `marimo-kind` | [59](evidence/rtk-find/marimo-kind.raw.txt) | [12](evidence/rtk-find/marimo-kind.expert-flags.txt) | [12](evidence/rtk-find/marimo-kind.rtk.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `marimo-name` | [684](evidence/rtk-find/marimo-name.raw.txt) | [621](evidence/rtk-find/marimo-name.expert-flags.txt) | [520](evidence/rtk-find/marimo-name.rtk.txt) | 66 of 66 | 66 of 66 | 53 of 66 |
| `marimo-files` | [59](evidence/rtk-find/marimo-files.raw.txt) | [12](evidence/rtk-find/marimo-files.expert-flags.txt) | [12](evidence/rtk-find/marimo-files.rtk.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `cliprintingpress-kind` | [10](evidence/rtk-find/cliprintingpress-kind.raw.txt) | [6](evidence/rtk-find/cliprintingpress-kind.expert-flags.txt) | [6](evidence/rtk-find/cliprintingpress-kind.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `cliprintingpress-name` | [65](evidence/rtk-find/cliprintingpress-name.raw.txt) | [57](evidence/rtk-find/cliprintingpress-name.expert-flags.txt) | [57](evidence/rtk-find/cliprintingpress-name.rtk.txt) | 14 of 14 | 14 of 14 | 14 of 14 |
| `cliprintingpress-files` | [10](evidence/rtk-find/cliprintingpress-files.raw.txt) | [6](evidence/rtk-find/cliprintingpress-files.expert-flags.txt) | [6](evidence/rtk-find/cliprintingpress-files.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `coral-kind` | [56](evidence/rtk-find/coral-kind.raw.txt) | [26](evidence/rtk-find/coral-kind.expert-flags.txt) | [26](evidence/rtk-find/coral-kind.rtk.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `coral-name` | [11](evidence/rtk-find/coral-name.raw.txt) | [10](evidence/rtk-find/coral-name.expert-flags.txt) | [10](evidence/rtk-find/coral-name.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `coral-files` | [96](evidence/rtk-find/coral-files.raw.txt) | [42](evidence/rtk-find/coral-files.expert-flags.txt) | [42](evidence/rtk-find/coral-files.rtk.txt) | 9 of 9 | 9 of 9 | 9 of 9 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `floci-kind` | <code>cd /inputs/floci &amp;&amp; find src/test/java/io/floci/aws/services/mwaa/proxy -name "&#42;.java"</code> | <code>cd /inputs/floci &amp;&amp; find src/test/java/io/floci/aws/services/mwaa/proxy -name "&#42;.java" -printf "%P\n"</code> | <code>cd /inputs/floci &amp;&amp; rtk find src/test/java/io/floci/aws/services/mwaa/proxy -name "&#42;.java"</code> |
| `floci-name` | <code>cd /inputs/floci &amp;&amp; find . -name "IdentityCenterLoginTest&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/floci &amp;&amp; find . -name "IdentityCenterLoginTest&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/floci &amp;&amp; rtk find . -name "IdentityCenterLoginTest&#42;" -not -path "./.git/&#42;"</code> |
| `floci-files` | <code>cd /inputs/floci &amp;&amp; find src/test/java/io/floci/aws/services/mwaa/proxy -type f</code> | <code>cd /inputs/floci &amp;&amp; find src/test/java/io/floci/aws/services/mwaa/proxy -type f -printf "%P\n"</code> | <code>cd /inputs/floci &amp;&amp; rtk find src/test/java/io/floci/aws/services/mwaa/proxy -type f</code> |
| `vize-kind` | <code>cd /inputs/vize &amp;&amp; find crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax -name "&#42;.rs"</code> | <code>cd /inputs/vize &amp;&amp; find crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax -name "&#42;.rs" -printf "%P\n"</code> | <code>cd /inputs/vize &amp;&amp; rtk find crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax -name "&#42;.rs"</code> |
| `vize-files` | <code>cd /inputs/vize &amp;&amp; find crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax -type f</code> | <code>cd /inputs/vize &amp;&amp; find crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax -type f -printf "%P\n"</code> | <code>cd /inputs/vize &amp;&amp; rtk find crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax -type f</code> |
| `fallow-kind` | <code>cd /inputs/fallow &amp;&amp; find crates/cli/src/migrate -name "&#42;.rs"</code> | <code>cd /inputs/fallow &amp;&amp; find crates/cli/src/migrate -name "&#42;.rs" -printf "%P\n"</code> | <code>cd /inputs/fallow &amp;&amp; rtk find crates/cli/src/migrate -name "&#42;.rs"</code> |
| `fallow-name` | <code>cd /inputs/fallow &amp;&amp; find . -name "v4_support&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/fallow &amp;&amp; find . -name "v4_support&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/fallow &amp;&amp; rtk find . -name "v4_support&#42;" -not -path "./.git/&#42;"</code> |
| `fallow-files` | <code>cd /inputs/fallow &amp;&amp; find crates/cli/src/migrate -type f</code> | <code>cd /inputs/fallow &amp;&amp; find crates/cli/src/migrate -type f -printf "%P\n"</code> | <code>cd /inputs/fallow &amp;&amp; rtk find crates/cli/src/migrate -type f</code> |
| `arcadedb-kind` | <code>cd /inputs/arcadedb &amp;&amp; find engine/src/main/java/com/arcadedb/engine -name "&#42;.java"</code> | <code>cd /inputs/arcadedb &amp;&amp; find engine/src/main/java/com/arcadedb/engine -name "&#42;.java" -printf "%P\n"</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk find engine/src/main/java/com/arcadedb/engine -name "&#42;.java"</code> |
| `arcadedb-name` | <code>cd /inputs/arcadedb &amp;&amp; find . -name "PaginatedComponent&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/arcadedb &amp;&amp; find . -name "PaginatedComponent&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk find . -name "PaginatedComponent&#42;" -not -path "./.git/&#42;"</code> |
| `arcadedb-files` | <code>cd /inputs/arcadedb &amp;&amp; find engine/src/main/java/com/arcadedb/engine -type f</code> | <code>cd /inputs/arcadedb &amp;&amp; find engine/src/main/java/com/arcadedb/engine -type f -printf "%P\n"</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk find engine/src/main/java/com/arcadedb/engine -type f</code> |
| `nanobot-kind` | <code>cd /inputs/nanobot &amp;&amp; find webui/browser -name "&#42;.ts"</code> | <code>cd /inputs/nanobot &amp;&amp; find webui/browser -name "&#42;.ts" -printf "%P\n"</code> | <code>cd /inputs/nanobot &amp;&amp; rtk find webui/browser -name "&#42;.ts"</code> |
| `nanobot-name` | <code>cd /inputs/nanobot &amp;&amp; find . -name "gallery-language.spec&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/nanobot &amp;&amp; find . -name "gallery-language.spec&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/nanobot &amp;&amp; rtk find . -name "gallery-language.spec&#42;" -not -path "./.git/&#42;"</code> |
| `nanobot-files` | <code>cd /inputs/nanobot &amp;&amp; find webui/browser -type f</code> | <code>cd /inputs/nanobot &amp;&amp; find webui/browser -type f -printf "%P\n"</code> | <code>cd /inputs/nanobot &amp;&amp; rtk find webui/browser -type f</code> |
| `pulsar-kind` | <code>cd /inputs/pulsar &amp;&amp; find pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3 -name "&#42;.java"</code> | <code>cd /inputs/pulsar &amp;&amp; find pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3 -name "&#42;.java" -printf "%P\n"</code> | <code>cd /inputs/pulsar &amp;&amp; rtk find pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3 -name "&#42;.java"</code> |
| `pulsar-name` | <code>cd /inputs/pulsar &amp;&amp; find . -name "FunctionApiV3ResourceTest&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/pulsar &amp;&amp; find . -name "FunctionApiV3ResourceTest&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/pulsar &amp;&amp; rtk find . -name "FunctionApiV3ResourceTest&#42;" -not -path "./.git/&#42;"</code> |
| `pulsar-files` | <code>cd /inputs/pulsar &amp;&amp; find pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3 -type f</code> | <code>cd /inputs/pulsar &amp;&amp; find pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3 -type f -printf "%P\n"</code> | <code>cd /inputs/pulsar &amp;&amp; rtk find pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3 -type f</code> |
| `vinext-name` | <code>cd /inputs/vinext &amp;&amp; find . -name "image-route-source-worker.test&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/vinext &amp;&amp; find . -name "image-route-source-worker.test&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/vinext &amp;&amp; rtk find . -name "image-route-source-worker.test&#42;" -not -path "./.git/&#42;"</code> |
| `lisette-kind` | <code>cd /inputs/lisette &amp;&amp; find crates/emit/src/lookup/facts -name "&#42;.rs"</code> | <code>cd /inputs/lisette &amp;&amp; find crates/emit/src/lookup/facts -name "&#42;.rs" -printf "%P\n"</code> | <code>cd /inputs/lisette &amp;&amp; rtk find crates/emit/src/lookup/facts -name "&#42;.rs"</code> |
| `lisette-name` | <code>cd /inputs/lisette &amp;&amp; find . -name "emit_facts&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/lisette &amp;&amp; find . -name "emit_facts&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/lisette &amp;&amp; rtk find . -name "emit_facts&#42;" -not -path "./.git/&#42;"</code> |
| `lisette-files` | <code>cd /inputs/lisette &amp;&amp; find crates/emit/src/lookup/facts -type f</code> | <code>cd /inputs/lisette &amp;&amp; find crates/emit/src/lookup/facts -type f -printf "%P\n"</code> | <code>cd /inputs/lisette &amp;&amp; rtk find crates/emit/src/lookup/facts -type f</code> |
| `kestra-kind` | <code>cd /inputs/kestra &amp;&amp; find core/src/main/java/io/kestra/core/storages -name "&#42;.java"</code> | <code>cd /inputs/kestra &amp;&amp; find core/src/main/java/io/kestra/core/storages -name "&#42;.java" -printf "%P\n"</code> | <code>cd /inputs/kestra &amp;&amp; rtk find core/src/main/java/io/kestra/core/storages -name "&#42;.java"</code> |
| `kestra-name` | <code>cd /inputs/kestra &amp;&amp; find . -name "StorageContext&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/kestra &amp;&amp; find . -name "StorageContext&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/kestra &amp;&amp; rtk find . -name "StorageContext&#42;" -not -path "./.git/&#42;"</code> |
| `kestra-files` | <code>cd /inputs/kestra &amp;&amp; find core/src/main/java/io/kestra/core/storages -type f</code> | <code>cd /inputs/kestra &amp;&amp; find core/src/main/java/io/kestra/core/storages -type f -printf "%P\n"</code> | <code>cd /inputs/kestra &amp;&amp; rtk find core/src/main/java/io/kestra/core/storages -type f</code> |
| `langchain4j-kind` | <code>cd /inputs/langchain4j &amp;&amp; find langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi -name "&#42;.java"</code> | <code>cd /inputs/langchain4j &amp;&amp; find langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi -name "&#42;.java" -printf "%P\n"</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk find langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi -name "&#42;.java"</code> |
| `langchain4j-name` | <code>cd /inputs/langchain4j &amp;&amp; find . -name "BDIPlanner&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/langchain4j &amp;&amp; find . -name "BDIPlanner&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk find . -name "BDIPlanner&#42;" -not -path "./.git/&#42;"</code> |
| `langchain4j-files` | <code>cd /inputs/langchain4j &amp;&amp; find langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi -type f</code> | <code>cd /inputs/langchain4j &amp;&amp; find langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi -type f -printf "%P\n"</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk find langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi -type f</code> |
| `marimo-kind` | <code>cd /inputs/marimo &amp;&amp; find marimo/_plugins/ui/_impl/dataframes/transforms -name "&#42;.py"</code> | <code>cd /inputs/marimo &amp;&amp; find marimo/_plugins/ui/_impl/dataframes/transforms -name "&#42;.py" -printf "%P\n"</code> | <code>cd /inputs/marimo &amp;&amp; rtk find marimo/_plugins/ui/_impl/dataframes/transforms -name "&#42;.py"</code> |
| `marimo-name` | <code>cd /inputs/marimo &amp;&amp; find . -name "types&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/marimo &amp;&amp; find . -name "types&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/marimo &amp;&amp; rtk find . -name "types&#42;" -not -path "./.git/&#42;"</code> |
| `marimo-files` | <code>cd /inputs/marimo &amp;&amp; find marimo/_plugins/ui/_impl/dataframes/transforms -type f</code> | <code>cd /inputs/marimo &amp;&amp; find marimo/_plugins/ui/_impl/dataframes/transforms -type f -printf "%P\n"</code> | <code>cd /inputs/marimo &amp;&amp; rtk find marimo/_plugins/ui/_impl/dataframes/transforms -type f</code> |
| `cliprintingpress-kind` | <code>cd /inputs/cliprintingpress &amp;&amp; find internal/version -name "&#42;.go"</code> | <code>cd /inputs/cliprintingpress &amp;&amp; find internal/version -name "&#42;.go" -printf "%P\n"</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk find internal/version -name "&#42;.go"</code> |
| `cliprintingpress-name` | <code>cd /inputs/cliprintingpress &amp;&amp; find . -name "version&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/cliprintingpress &amp;&amp; find . -name "version&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk find . -name "version&#42;" -not -path "./.git/&#42;"</code> |
| `cliprintingpress-files` | <code>cd /inputs/cliprintingpress &amp;&amp; find internal/version -type f</code> | <code>cd /inputs/cliprintingpress &amp;&amp; find internal/version -type f -printf "%P\n"</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk find internal/version -type f</code> |
| `coral-kind` | <code>cd /inputs/coral &amp;&amp; find apps/reef/app/components/sidebar -name "&#42;.tsx"</code> | <code>cd /inputs/coral &amp;&amp; find apps/reef/app/components/sidebar -name "&#42;.tsx" -printf "%P\n"</code> | <code>cd /inputs/coral &amp;&amp; rtk find apps/reef/app/components/sidebar -name "&#42;.tsx"</code> |
| `coral-name` | <code>cd /inputs/coral &amp;&amp; find . -name "sidebar.test&#42;" -not -path "./.git/&#42;"</code> | <code>cd /inputs/coral &amp;&amp; find . -name "sidebar.test&#42;" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/coral &amp;&amp; rtk find . -name "sidebar.test&#42;" -not -path "./.git/&#42;"</code> |
| `coral-files` | <code>cd /inputs/coral &amp;&amp; find apps/reef/app/components/sidebar -type f</code> | <code>cd /inputs/coral &amp;&amp; find apps/reef/app/components/sidebar -type f -printf "%P\n"</code> | <code>cd /inputs/coral &amp;&amp; rtk find apps/reef/app/components/sidebar -type f</code> |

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
