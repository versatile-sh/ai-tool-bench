# rtk 1.4.0 on ls, in 13 projects

**The idea.** Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.

**Question.** Does rtk make ls shorter in most projects, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | Three commands per project: ls of the project, ls and ls -R of the folder of the main file. The main file of a project is the source file in a folder that most of its last 40 commits changed, of 1,500 to 30,000 characters; the first name in the alphabet wins a tie. The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript. A 14th, stablyai/orca, is left out because its history has 5.8 GB. |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. Each kind of fact is counted apart: folders below the one that was listed, and names |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One command output at a time, in 13 projects. It does not measure what an agent does when information is missing. The outputs of one project count as one piece of evidence. When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden. A path may stand in the output as a folder and a name below it. Left out because the output is empty or longer than 30,000 characters: vinext-all. Version tested: rtk 1.4.0, with its default settings. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 1,912 of 1,912 (100.0%) | 11,506 | the reference | 11,458 | the reference | 43,520 | the reference |
| expert-flags | information still visible: 1,912 of 1,912 (100.0%) | 11,246 | -9.0% (-20.0% to -4.1%) | 11,206 | -8.8% (-18.5% to -4.2%) | 42,501 | -10.7% (-21.5% to -5.2%) |
| rtk | information still visible: 944 of 1,912 (49.4%) | 4,816 | -19.9% (-49.1% to -7.0%) | 4,821 | -19.8% (-49.5% to -6.8%) | 16,978 | -21.4% (-47.7% to -8.5%) |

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

**Thesis.** rtk makes ls shorter without hiding information.

**Verdict: shorter output in most of the examples that changed (5 did not), but information is missing.**

**Quality first**

- information still visible: 944 of 1,912 (49.4%), against 1,912 of 1,912 (100.0%); difference -50.6 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -19.9%; 95% interval: -49.1% to -7.0%
- better in 8 items, worse in 0, equal in 5 (a change of less than 1% counts as equal); a fair coin would split 8 items at least this unevenly with probability 0.0078
- same exit code as the original in 38 of 38
- tokens_cl100k: -19.8% (-49.5% to -6.8%), shorter output
- bytes: -21.4% (-47.7% to -8.5%), shorter output

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0078 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0156

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -7.0%).

**What this test could have seen on tokens:** a real change of -41.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same program make it shorter without hiding information.

**Verdict: shorter output in most of the examples that changed (3 did not), and quality held.**

**Quality first**

- information still visible: 1,912 of 1,912 (100.0%), against 1,912 of 1,912 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -9.0%; 95% interval: -20.0% to -4.1%
- better in 10 items, worse in 0, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 10 items at least this unevenly with probability 0.0020
- same exit code as the original in 38 of 38
- tokens_cl100k: -8.8% (-18.5% to -4.2%), shorter output
- bytes: -10.7% (-21.5% to -5.2%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0005 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0059

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -4.1%).

**What this test could have seen on tokens:** a real change of -16.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes it shorter than the flags an experienced developer already knows, without hiding information.

**Verdict: saving not proven, but information is missing.**

**Quality first**

- information still visible: 944 of 1,912 (49.4%), against 1,912 of 1,912 (100.0%); difference -50.6 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -12.0%; 95% interval: -49.1% to +4.6%
- same exit code as the original in 38 of 38

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- better in 4 items, worse in 9, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.2668
- tokens_cl100k: -12.0% (-49.7% to +4.7%), not proven
- bytes: -12.0% (-46.7% to +5.2%), not proven

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.3025 over every combination, which agrees
- count tokens with a second counter: not proven
- ask all 3 questions of this test at once: the coin test becomes 0.2668

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -45.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 1,912 of 1,912 (100.0%) | 944 of 1,912 (49.4%) | -50.6 points, everything counted | 0 / 968 / 944 | everything counted | **worse** |
| expert-flags vs raw | information still visible | 1,912 of 1,912 (100.0%) | 1,912 of 1,912 (100.0%) | 0.0 points, everything counted | 0 / 0 / 1,912 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 1,912 of 1,912 (100.0%) | 944 of 1,912 (49.4%) | -50.6 points, everything counted | 0 / 968 / 944 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 11,506 | 4,816 | -58.1% | -8.7% | -19.9% | -49.1% to -7.0% | 8 / 0 / 5 | 0.0078 | 0 | shorter output |
| rtk vs raw | tokens_cl100k | 11,458 | 4,821 | -57.9% | -7.8% | -19.8% | -49.5% to -6.8% | 8 / 0 / 5 | 0.0078 | 0 | shorter output |
| rtk vs raw | bytes | 43,520 | 16,978 | -61.0% | -13.9% | -21.4% | -47.7% to -8.5% | 8 / 0 / 5 | 0.0078 | 0 | shorter output |
| expert-flags vs raw | tokens | 11,506 | 11,246 | -2.3% | -4.3% | -9.0% | -20.0% to -4.1% | 10 / 0 / 3 | 0.0020 | 0 | shorter output |
| expert-flags vs raw | tokens_cl100k | 11,458 | 11,206 | -2.2% | -4.1% | -8.8% | -18.5% to -4.2% | 10 / 0 / 3 | 0.0020 | 0 | shorter output |
| expert-flags vs raw | bytes | 43,520 | 42,501 | -2.3% | -6.0% | -10.7% | -21.5% to -5.2% | 10 / 0 / 3 | 0.0020 | 0 | shorter output |
| rtk vs expert-flags | tokens | 11,246 | 4,816 | -57.2% | +3.2% | -12.0% | -49.1% to +4.6% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| rtk vs expert-flags | tokens_cl100k | 11,206 | 4,821 | -57.0% | +3.3% | -12.0% | -49.7% to +4.7% | 4 / 9 / 0 | 0.2668 | 0 | not proven |
| rtk vs expert-flags | bytes | 42,501 | 16,978 | -60.1% | +3.1% | -12.0% | -46.7% to +5.2% | 5 / 7 / 1 | 0.7744 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `floci-root` | [79](evidence/rtk-ls/floci-root.raw.txt) | [79](evidence/rtk-ls/floci-root.expert-flags.txt) | [79](evidence/rtk-ls/floci-root.rtk.txt) | 23 of 23 | 23 of 23 | 23 of 23 |
| `floci-folder` | [48](evidence/rtk-ls/floci-folder.raw.txt) | [48](evidence/rtk-ls/floci-folder.expert-flags.txt) | [48](evidence/rtk-ls/floci-folder.rtk.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `floci-all` | [61](evidence/rtk-ls/floci-all.raw.txt) | [50](evidence/rtk-ls/floci-all.expert-flags.txt) | [61](evidence/rtk-ls/floci-all.rtk.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `vize-root` | [92](evidence/rtk-ls/vize-root.raw.txt) | [92](evidence/rtk-ls/vize-root.expert-flags.txt) | [92](evidence/rtk-ls/vize-root.rtk.txt) | 28 of 28 | 28 of 28 | 28 of 28 |
| `vize-folder` | [8](evidence/rtk-ls/vize-folder.raw.txt) | [8](evidence/rtk-ls/vize-folder.expert-flags.txt) | [8](evidence/rtk-ls/vize-folder.rtk.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `vize-all` | [63](evidence/rtk-ls/vize-all.raw.txt) | [30](evidence/rtk-ls/vize-all.expert-flags.txt) | [48](evidence/rtk-ls/vize-all.rtk.txt) | 8 of 8 | 8 of 8 | 8 of 8 |
| `fallow-root` | [175](evidence/rtk-ls/fallow-root.raw.txt) | [175](evidence/rtk-ls/fallow-root.expert-flags.txt) | [175](evidence/rtk-ls/fallow-root.rtk.txt) | 47 of 47 | 47 of 47 | 47 of 47 |
| `fallow-folder` | [81](evidence/rtk-ls/fallow-folder.raw.txt) | [81](evidence/rtk-ls/fallow-folder.expert-flags.txt) | [81](evidence/rtk-ls/fallow-folder.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `fallow-all` | [681](evidence/rtk-ls/fallow-all.raw.txt) | [663](evidence/rtk-ls/fallow-all.expert-flags.txt) | [252](evidence/rtk-ls/fallow-all.rtk.txt) | 126 of 126 | 126 of 126 | 48 of 126 |
| `arcadedb-root` | [205](evidence/rtk-ls/arcadedb-root.raw.txt) | [205](evidence/rtk-ls/arcadedb-root.expert-flags.txt) | [205](evidence/rtk-ls/arcadedb-root.rtk.txt) | 59 of 59 | 59 of 59 | 59 of 59 |
| `arcadedb-folder` | [237](evidence/rtk-ls/arcadedb-folder.raw.txt) | [237](evidence/rtk-ls/arcadedb-folder.expert-flags.txt) | [237](evidence/rtk-ls/arcadedb-folder.rtk.txt) | 52 of 52 | 52 of 52 | 52 of 52 |
| `arcadedb-all` | [701](evidence/rtk-ls/arcadedb-all.raw.txt) | [615](evidence/rtk-ls/arcadedb-all.expert-flags.txt) | [242](evidence/rtk-ls/arcadedb-all.rtk.txt) | 116 of 116 | 116 of 116 | 46 of 116 |
| `nanobot-root` | [81](evidence/rtk-ls/nanobot-root.raw.txt) | [81](evidence/rtk-ls/nanobot-root.expert-flags.txt) | [81](evidence/rtk-ls/nanobot-root.rtk.txt) | 23 of 23 | 23 of 23 | 23 of 23 |
| `nanobot-folder` | [699](evidence/rtk-ls/nanobot-folder.raw.txt) | [699](evidence/rtk-ls/nanobot-folder.expert-flags.txt) | [346](evidence/rtk-ls/nanobot-folder.rtk.txt) | 107 of 107 | 107 of 107 | 51 of 107 |
| `nanobot-all` | [703](evidence/rtk-ls/nanobot-all.raw.txt) | [701](evidence/rtk-ls/nanobot-all.expert-flags.txt) | [351](evidence/rtk-ls/nanobot-all.rtk.txt) | 107 of 107 | 107 of 107 | 51 of 107 |
| `pulsar-root` | [480](evidence/rtk-ls/pulsar-root.raw.txt) | [480](evidence/rtk-ls/pulsar-root.expert-flags.txt) | [325](evidence/rtk-ls/pulsar-root.rtk.txt) | 87 of 87 | 87 of 87 | 50 of 87 |
| `pulsar-folder` | [37](evidence/rtk-ls/pulsar-folder.raw.txt) | [37](evidence/rtk-ls/pulsar-folder.expert-flags.txt) | [37](evidence/rtk-ls/pulsar-folder.rtk.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `pulsar-all` | [59](evidence/rtk-ls/pulsar-all.raw.txt) | [39](evidence/rtk-ls/pulsar-all.expert-flags.txt) | [61](evidence/rtk-ls/pulsar-all.rtk.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `vinext-root` | [93](evidence/rtk-ls/vinext-root.raw.txt) | [93](evidence/rtk-ls/vinext-root.expert-flags.txt) | [93](evidence/rtk-ls/vinext-root.rtk.txt) | 23 of 23 | 23 of 23 | 23 of 23 |
| `vinext-folder` | [4,983](evidence/rtk-ls/vinext-folder.raw.txt) | [4,983](evidence/rtk-ls/vinext-folder.expert-flags.txt) | [390](evidence/rtk-ls/vinext-folder.rtk.txt) | 675 of 675 | 675 of 675 | 52 of 675 |
| `lisette-root` | [87](evidence/rtk-ls/lisette-root.raw.txt) | [87](evidence/rtk-ls/lisette-root.expert-flags.txt) | [87](evidence/rtk-ls/lisette-root.rtk.txt) | 24 of 24 | 24 of 24 | 24 of 24 |
| `lisette-folder` | [79](evidence/rtk-ls/lisette-folder.raw.txt) | [79](evidence/rtk-ls/lisette-folder.expert-flags.txt) | [79](evidence/rtk-ls/lisette-folder.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `lisette-all` | [89](evidence/rtk-ls/lisette-all.raw.txt) | [81](evidence/rtk-ls/lisette-all.expert-flags.txt) | [89](evidence/rtk-ls/lisette-all.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `kestra-root` | [167](evidence/rtk-ls/kestra-root.raw.txt) | [167](evidence/rtk-ls/kestra-root.expert-flags.txt) | [167](evidence/rtk-ls/kestra-root.rtk.txt) | 51 of 51 | 51 of 51 | 51 of 51 |
| `kestra-folder` | [93](evidence/rtk-ls/kestra-folder.raw.txt) | [93](evidence/rtk-ls/kestra-folder.expert-flags.txt) | [93](evidence/rtk-ls/kestra-folder.rtk.txt) | 22 of 22 | 22 of 22 | 22 of 22 |
| `kestra-all` | [216](evidence/rtk-ls/kestra-all.raw.txt) | [173](evidence/rtk-ls/kestra-all.expert-flags.txt) | [187](evidence/rtk-ls/kestra-all.rtk.txt) | 36 of 36 | 36 of 36 | 35 of 36 |
| `langchain4j-root` | [690](evidence/rtk-ls/langchain4j-root.raw.txt) | [690](evidence/rtk-ls/langchain4j-root.expert-flags.txt) | [384](evidence/rtk-ls/langchain4j-root.rtk.txt) | 97 of 97 | 97 of 97 | 50 of 97 |
| `langchain4j-folder` | [9](evidence/rtk-ls/langchain4j-folder.raw.txt) | [9](evidence/rtk-ls/langchain4j-folder.expert-flags.txt) | [9](evidence/rtk-ls/langchain4j-folder.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `langchain4j-all` | [34](evidence/rtk-ls/langchain4j-all.raw.txt) | [11](evidence/rtk-ls/langchain4j-all.expert-flags.txt) | [33](evidence/rtk-ls/langchain4j-all.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `marimo-root` | [147](evidence/rtk-ls/marimo-root.raw.txt) | [147](evidence/rtk-ls/marimo-root.expert-flags.txt) | [147](evidence/rtk-ls/marimo-root.rtk.txt) | 38 of 38 | 38 of 38 | 38 of 38 |
| `marimo-folder` | [13](evidence/rtk-ls/marimo-folder.raw.txt) | [13](evidence/rtk-ls/marimo-folder.expert-flags.txt) | [13](evidence/rtk-ls/marimo-folder.rtk.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `marimo-all` | [25](evidence/rtk-ls/marimo-all.raw.txt) | [15](evidence/rtk-ls/marimo-all.expert-flags.txt) | [25](evidence/rtk-ls/marimo-all.rtk.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `cliprintingpress-root` | [96](evidence/rtk-ls/cliprintingpress-root.raw.txt) | [96](evidence/rtk-ls/cliprintingpress-root.expert-flags.txt) | [96](evidence/rtk-ls/cliprintingpress-root.rtk.txt) | 25 of 25 | 25 of 25 | 25 of 25 |
| `cliprintingpress-folder` | [7](evidence/rtk-ls/cliprintingpress-folder.raw.txt) | [7](evidence/rtk-ls/cliprintingpress-folder.expert-flags.txt) | [7](evidence/rtk-ls/cliprintingpress-folder.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `cliprintingpress-all` | [10](evidence/rtk-ls/cliprintingpress-all.raw.txt) | [9](evidence/rtk-ls/cliprintingpress-all.expert-flags.txt) | [10](evidence/rtk-ls/cliprintingpress-all.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `coral-root` | [85](evidence/rtk-ls/coral-root.raw.txt) | [85](evidence/rtk-ls/coral-root.expert-flags.txt) | [85](evidence/rtk-ls/coral-root.rtk.txt) | 25 of 25 | 25 of 25 | 25 of 25 |
| `coral-folder` | [43](evidence/rtk-ls/coral-folder.raw.txt) | [43](evidence/rtk-ls/coral-folder.expert-flags.txt) | [43](evidence/rtk-ls/coral-folder.rtk.txt) | 9 of 9 | 9 of 9 | 9 of 9 |
| `coral-all` | [50](evidence/rtk-ls/coral-all.raw.txt) | [45](evidence/rtk-ls/coral-all.expert-flags.txt) | [50](evidence/rtk-ls/coral-all.rtk.txt) | 9 of 9 | 9 of 9 | 9 of 9 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `floci-root` | <code>cd /inputs/floci &amp;&amp; ls</code> | <code>cd /inputs/floci &amp;&amp; ls</code> | <code>cd /inputs/floci &amp;&amp; rtk ls</code> |
| `floci-folder` | <code>cd /inputs/floci &amp;&amp; ls src/test/java/io/floci/aws/services/mwaa/proxy</code> | <code>cd /inputs/floci &amp;&amp; ls src/test/java/io/floci/aws/services/mwaa/proxy</code> | <code>cd /inputs/floci &amp;&amp; rtk ls src/test/java/io/floci/aws/services/mwaa/proxy</code> |
| `floci-all` | <code>cd /inputs/floci &amp;&amp; ls -R src/test/java/io/floci/aws/services/mwaa/proxy</code> | <code>cd /inputs/floci &amp;&amp; cd src/test/java/io/floci/aws/services/mwaa/proxy &amp;&amp; ls -R</code> | <code>cd /inputs/floci &amp;&amp; rtk ls -R src/test/java/io/floci/aws/services/mwaa/proxy</code> |
| `vize-root` | <code>cd /inputs/vize &amp;&amp; ls</code> | <code>cd /inputs/vize &amp;&amp; ls</code> | <code>cd /inputs/vize &amp;&amp; rtk ls</code> |
| `vize-folder` | <code>cd /inputs/vize &amp;&amp; ls crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax</code> | <code>cd /inputs/vize &amp;&amp; ls crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax</code> | <code>cd /inputs/vize &amp;&amp; rtk ls crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax</code> |
| `vize-all` | <code>cd /inputs/vize &amp;&amp; ls -R crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax</code> | <code>cd /inputs/vize &amp;&amp; cd crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax &amp;&amp; ls -R</code> | <code>cd /inputs/vize &amp;&amp; rtk ls -R crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax</code> |
| `fallow-root` | <code>cd /inputs/fallow &amp;&amp; ls</code> | <code>cd /inputs/fallow &amp;&amp; ls</code> | <code>cd /inputs/fallow &amp;&amp; rtk ls</code> |
| `fallow-folder` | <code>cd /inputs/fallow &amp;&amp; ls crates/cli/src/migrate</code> | <code>cd /inputs/fallow &amp;&amp; ls crates/cli/src/migrate</code> | <code>cd /inputs/fallow &amp;&amp; rtk ls crates/cli/src/migrate</code> |
| `fallow-all` | <code>cd /inputs/fallow &amp;&amp; ls -R crates/cli/src/migrate</code> | <code>cd /inputs/fallow &amp;&amp; cd crates/cli/src/migrate &amp;&amp; ls -R</code> | <code>cd /inputs/fallow &amp;&amp; rtk ls -R crates/cli/src/migrate</code> |
| `arcadedb-root` | <code>cd /inputs/arcadedb &amp;&amp; ls</code> | <code>cd /inputs/arcadedb &amp;&amp; ls</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk ls</code> |
| `arcadedb-folder` | <code>cd /inputs/arcadedb &amp;&amp; ls engine/src/main/java/com/arcadedb/engine</code> | <code>cd /inputs/arcadedb &amp;&amp; ls engine/src/main/java/com/arcadedb/engine</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk ls engine/src/main/java/com/arcadedb/engine</code> |
| `arcadedb-all` | <code>cd /inputs/arcadedb &amp;&amp; ls -R engine/src/main/java/com/arcadedb/engine</code> | <code>cd /inputs/arcadedb &amp;&amp; cd engine/src/main/java/com/arcadedb/engine &amp;&amp; ls -R</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk ls -R engine/src/main/java/com/arcadedb/engine</code> |
| `nanobot-root` | <code>cd /inputs/nanobot &amp;&amp; ls</code> | <code>cd /inputs/nanobot &amp;&amp; ls</code> | <code>cd /inputs/nanobot &amp;&amp; rtk ls</code> |
| `nanobot-folder` | <code>cd /inputs/nanobot &amp;&amp; ls webui/browser</code> | <code>cd /inputs/nanobot &amp;&amp; ls webui/browser</code> | <code>cd /inputs/nanobot &amp;&amp; rtk ls webui/browser</code> |
| `nanobot-all` | <code>cd /inputs/nanobot &amp;&amp; ls -R webui/browser</code> | <code>cd /inputs/nanobot &amp;&amp; cd webui/browser &amp;&amp; ls -R</code> | <code>cd /inputs/nanobot &amp;&amp; rtk ls -R webui/browser</code> |
| `pulsar-root` | <code>cd /inputs/pulsar &amp;&amp; ls</code> | <code>cd /inputs/pulsar &amp;&amp; ls</code> | <code>cd /inputs/pulsar &amp;&amp; rtk ls</code> |
| `pulsar-folder` | <code>cd /inputs/pulsar &amp;&amp; ls pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3</code> | <code>cd /inputs/pulsar &amp;&amp; ls pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3</code> | <code>cd /inputs/pulsar &amp;&amp; rtk ls pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3</code> |
| `pulsar-all` | <code>cd /inputs/pulsar &amp;&amp; ls -R pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3</code> | <code>cd /inputs/pulsar &amp;&amp; cd pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3 &amp;&amp; ls -R</code> | <code>cd /inputs/pulsar &amp;&amp; rtk ls -R pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3</code> |
| `vinext-root` | <code>cd /inputs/vinext &amp;&amp; ls</code> | <code>cd /inputs/vinext &amp;&amp; ls</code> | <code>cd /inputs/vinext &amp;&amp; rtk ls</code> |
| `vinext-folder` | <code>cd /inputs/vinext &amp;&amp; ls tests</code> | <code>cd /inputs/vinext &amp;&amp; ls tests</code> | <code>cd /inputs/vinext &amp;&amp; rtk ls tests</code> |
| `lisette-root` | <code>cd /inputs/lisette &amp;&amp; ls</code> | <code>cd /inputs/lisette &amp;&amp; ls</code> | <code>cd /inputs/lisette &amp;&amp; rtk ls</code> |
| `lisette-folder` | <code>cd /inputs/lisette &amp;&amp; ls crates/emit/src/lookup/facts</code> | <code>cd /inputs/lisette &amp;&amp; ls crates/emit/src/lookup/facts</code> | <code>cd /inputs/lisette &amp;&amp; rtk ls crates/emit/src/lookup/facts</code> |
| `lisette-all` | <code>cd /inputs/lisette &amp;&amp; ls -R crates/emit/src/lookup/facts</code> | <code>cd /inputs/lisette &amp;&amp; cd crates/emit/src/lookup/facts &amp;&amp; ls -R</code> | <code>cd /inputs/lisette &amp;&amp; rtk ls -R crates/emit/src/lookup/facts</code> |
| `kestra-root` | <code>cd /inputs/kestra &amp;&amp; ls</code> | <code>cd /inputs/kestra &amp;&amp; ls</code> | <code>cd /inputs/kestra &amp;&amp; rtk ls</code> |
| `kestra-folder` | <code>cd /inputs/kestra &amp;&amp; ls core/src/main/java/io/kestra/core/storages</code> | <code>cd /inputs/kestra &amp;&amp; ls core/src/main/java/io/kestra/core/storages</code> | <code>cd /inputs/kestra &amp;&amp; rtk ls core/src/main/java/io/kestra/core/storages</code> |
| `kestra-all` | <code>cd /inputs/kestra &amp;&amp; ls -R core/src/main/java/io/kestra/core/storages</code> | <code>cd /inputs/kestra &amp;&amp; cd core/src/main/java/io/kestra/core/storages &amp;&amp; ls -R</code> | <code>cd /inputs/kestra &amp;&amp; rtk ls -R core/src/main/java/io/kestra/core/storages</code> |
| `langchain4j-root` | <code>cd /inputs/langchain4j &amp;&amp; ls</code> | <code>cd /inputs/langchain4j &amp;&amp; ls</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk ls</code> |
| `langchain4j-folder` | <code>cd /inputs/langchain4j &amp;&amp; ls langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi</code> | <code>cd /inputs/langchain4j &amp;&amp; ls langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk ls langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi</code> |
| `langchain4j-all` | <code>cd /inputs/langchain4j &amp;&amp; ls -R langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi</code> | <code>cd /inputs/langchain4j &amp;&amp; cd langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi &amp;&amp; ls -R</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk ls -R langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi</code> |
| `marimo-root` | <code>cd /inputs/marimo &amp;&amp; ls</code> | <code>cd /inputs/marimo &amp;&amp; ls</code> | <code>cd /inputs/marimo &amp;&amp; rtk ls</code> |
| `marimo-folder` | <code>cd /inputs/marimo &amp;&amp; ls marimo/_plugins/ui/_impl/dataframes/transforms</code> | <code>cd /inputs/marimo &amp;&amp; ls marimo/_plugins/ui/_impl/dataframes/transforms</code> | <code>cd /inputs/marimo &amp;&amp; rtk ls marimo/_plugins/ui/_impl/dataframes/transforms</code> |
| `marimo-all` | <code>cd /inputs/marimo &amp;&amp; ls -R marimo/_plugins/ui/_impl/dataframes/transforms</code> | <code>cd /inputs/marimo &amp;&amp; cd marimo/_plugins/ui/_impl/dataframes/transforms &amp;&amp; ls -R</code> | <code>cd /inputs/marimo &amp;&amp; rtk ls -R marimo/_plugins/ui/_impl/dataframes/transforms</code> |
| `cliprintingpress-root` | <code>cd /inputs/cliprintingpress &amp;&amp; ls</code> | <code>cd /inputs/cliprintingpress &amp;&amp; ls</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk ls</code> |
| `cliprintingpress-folder` | <code>cd /inputs/cliprintingpress &amp;&amp; ls internal/version</code> | <code>cd /inputs/cliprintingpress &amp;&amp; ls internal/version</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk ls internal/version</code> |
| `cliprintingpress-all` | <code>cd /inputs/cliprintingpress &amp;&amp; ls -R internal/version</code> | <code>cd /inputs/cliprintingpress &amp;&amp; cd internal/version &amp;&amp; ls -R</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk ls -R internal/version</code> |
| `coral-root` | <code>cd /inputs/coral &amp;&amp; ls</code> | <code>cd /inputs/coral &amp;&amp; ls</code> | <code>cd /inputs/coral &amp;&amp; rtk ls</code> |
| `coral-folder` | <code>cd /inputs/coral &amp;&amp; ls apps/reef/app/components/sidebar</code> | <code>cd /inputs/coral &amp;&amp; ls apps/reef/app/components/sidebar</code> | <code>cd /inputs/coral &amp;&amp; rtk ls apps/reef/app/components/sidebar</code> |
| `coral-all` | <code>cd /inputs/coral &amp;&amp; ls -R apps/reef/app/components/sidebar</code> | <code>cd /inputs/coral &amp;&amp; cd apps/reef/app/components/sidebar &amp;&amp; ls -R</code> | <code>cd /inputs/coral &amp;&amp; rtk ls -R apps/reef/app/components/sidebar</code> |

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
