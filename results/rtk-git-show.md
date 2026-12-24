# rtk 1.4.0 on git show, in 13 projects

**The idea.** Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.

**Question.** Does rtk make git show shorter in most projects, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | Two commands per project: the newest commit with --stat, and what the last commit that changed the main file did to it. The main file of a project is the source file in a folder that most of its last 40 commits changed, of 1,500 to 30,000 characters; the first name in the alphabet wins a tie. The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript. A 14th, stablyai/orca, is left out because its history has 5.8 GB. |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. Each kind of fact is counted apart: commit id, author, message, file names and changed lines from 12 characters on |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One command output at a time, in 13 projects. It does not measure what an agent does when information is missing. The outputs of one project count as one piece of evidence. When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden. A path may stand in the output as a folder and a name below it. Left out because the output is empty or longer than 30,000 characters: nanobot-stat. Version tested: rtk 1.4.0, with its default settings. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 1,136 of 1,136 (100.0%) | 26,350 | the reference | 26,051 | the reference | 103,723 | the reference |
| expert-flags | information still visible: 1,136 of 1,136 (100.0%) | 22,466 | -22.4% (-32.4% to -15.8%) | 22,212 | -22.2% (-32.3% to -15.7%) | 87,545 | -23.5% (-31.4% to -16.8%) |
| rtk | information still visible: 822 of 1,136 (72.4%) | 19,525 | -28.5% (-47.2% to -17.6%) | 19,220 | -28.6% (-47.2% to -17.8%) | 76,656 | -28.0% (-46.6% to -16.7%) |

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

**Thesis.** rtk makes git show shorter without hiding information.

**Verdict: shorter output in most examples, but information is missing.**

**Quality first**

- information still visible: 822 of 1,136 (72.4%), against 1,136 of 1,136 (100.0%); difference -27.6 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -28.5%; 95% interval: -47.2% to -17.6%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- same exit code as the original in 25 of 25
- tokens_cl100k: -28.6% (-47.2% to -17.8%), shorter output
- bytes: -28.0% (-46.6% to -16.7%), shorter output

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0007

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -17.6%).

**What this test could have seen on tokens:** a real change of -37.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same program make it shorter without hiding information.

**Verdict: shorter output in most examples, and quality held.**

**Quality first**

- information still visible: 1,136 of 1,136 (100.0%), against 1,136 of 1,136 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -22.4%; 95% interval: -32.4% to -15.8%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- same exit code as the original in 25 of 25
- tokens_cl100k: -22.2% (-32.3% to -15.7%), shorter output
- bytes: -23.5% (-31.4% to -16.8%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0007

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -15.8%).

**What this test could have seen on tokens:** a real change of -22.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes it shorter than the flags an experienced developer already knows, without hiding information.

**Verdict: saving not proven, but information is missing.**

**Quality first**

- information still visible: 822 of 1,136 (72.4%), against 1,136 of 1,136 (100.0%); difference -27.6 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -7.8%; 95% interval: -26.9% to +12.4%
- better in 7 items, worse in 5, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.7744
- same exit code as the original in 25 of 25

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- tokens_cl100k: -8.3% (-27.4% to +11.8%), not proven
- bytes: -5.9% (-28.6% to +14.9%), not proven

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.4209 over every combination, which agrees
- count tokens with a second counter: not proven
- ask all 3 questions of this test at once: the coin test becomes 0.7744

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -47.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 1,136 of 1,136 (100.0%) | 822 of 1,136 (72.4%) | -27.6 points, everything counted | 0 / 314 / 822 | everything counted | **worse** |
| expert-flags vs raw | information still visible | 1,136 of 1,136 (100.0%) | 1,136 of 1,136 (100.0%) | 0.0 points, everything counted | 0 / 0 / 1,136 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 1,136 of 1,136 (100.0%) | 822 of 1,136 (72.4%) | -27.6 points, everything counted | 0 / 314 / 822 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 26,350 | 19,525 | -25.9% | -23.3% | -28.5% | -47.2% to -17.6% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs raw | tokens_cl100k | 26,051 | 19,220 | -26.2% | -23.9% | -28.6% | -47.2% to -17.8% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs raw | bytes | 103,723 | 76,656 | -26.1% | -21.5% | -28.0% | -46.6% to -16.7% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| expert-flags vs raw | tokens | 26,350 | 22,466 | -14.7% | -18.5% | -22.4% | -32.4% to -15.8% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| expert-flags vs raw | tokens_cl100k | 26,051 | 22,212 | -14.7% | -18.4% | -22.2% | -32.3% to -15.7% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| expert-flags vs raw | bytes | 103,723 | 87,545 | -15.6% | -19.6% | -23.5% | -31.4% to -16.8% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs expert-flags | tokens | 22,466 | 19,525 | -13.1% | -6.3% | -7.8% | -26.9% to +12.4% | 7 / 5 / 1 | 0.7744 | 0 | not proven |
| rtk vs expert-flags | tokens_cl100k | 22,212 | 19,220 | -13.5% | -6.7% | -8.3% | -27.4% to +11.8% | 7 / 5 / 1 | 0.7744 | 0 | not proven |
| rtk vs expert-flags | bytes | 87,545 | 76,656 | -12.4% | +0.6% | -5.9% | -28.6% to +14.9% | 6 / 6 / 1 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `floci-stat` | [670](evidence/rtk-git-show/floci-stat.raw.txt) | [575](evidence/rtk-git-show/floci-stat.expert-flags.txt) | [670](evidence/rtk-git-show/floci-stat.rtk.txt) | 34 of 34 | 34 of 34 | 34 of 34 |
| `floci-file` | [1,596](evidence/rtk-git-show/floci-file.raw.txt) | [979](evidence/rtk-git-show/floci-file.expert-flags.txt) | [1,301](evidence/rtk-git-show/floci-file.rtk.txt) | 33 of 33 | 33 of 33 | 22 of 33 |
| `vize-stat` | [112](evidence/rtk-git-show/vize-stat.raw.txt) | [44](evidence/rtk-git-show/vize-stat.expert-flags.txt) | [112](evidence/rtk-git-show/vize-stat.rtk.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `vize-file` | [556](evidence/rtk-git-show/vize-file.raw.txt) | [385](evidence/rtk-git-show/vize-file.expert-flags.txt) | [427](evidence/rtk-git-show/vize-file.rtk.txt) | 10 of 10 | 10 of 10 | 10 of 10 |
| `fallow-stat` | 413 | 324 | 413 | 26 of 26 | 26 of 26 | 26 of 26 |
| `fallow-file` | 1,884 | 1,594 | [1,098](evidence/rtk-git-show/fallow-file.rtk.txt) | 87 of 87 | 87 of 87 | 52 of 87 |
| `arcadedb-stat` | [1,045](evidence/rtk-git-show/arcadedb-stat.raw.txt) | [944](evidence/rtk-git-show/arcadedb-stat.expert-flags.txt) | [1,045](evidence/rtk-git-show/arcadedb-stat.rtk.txt) | 69 of 69 | 69 of 69 | 69 of 69 |
| `arcadedb-file` | 1,895 | [1,600](evidence/rtk-git-show/arcadedb-file.expert-flags.txt) | [578](evidence/rtk-git-show/arcadedb-file.rtk.txt) | 93 of 93 | 93 of 93 | 16 of 93 |
| `nanobot-file` | [4,432](evidence/rtk-git-show/nanobot-file.raw.txt) | [4,257](evidence/rtk-git-show/nanobot-file.expert-flags.txt) | [4,299](evidence/rtk-git-show/nanobot-file.rtk.txt) | 118 of 118 | 118 of 118 | 118 of 118 |
| `pulsar-stat` | 215 | [137](evidence/rtk-git-show/pulsar-stat.expert-flags.txt) | 215 | 10 of 10 | 10 of 10 | 10 of 10 |
| `pulsar-file` | 815 | [692](evidence/rtk-git-show/pulsar-file.expert-flags.txt) | [656](evidence/rtk-git-show/pulsar-file.rtk.txt) | 32 of 32 | 32 of 32 | 32 of 32 |
| `vinext-stat` | 1,833 | 1,816 | 1,833 | 96 of 96 | 96 of 96 | 96 of 96 |
| `vinext-file` | [769](evidence/rtk-git-show/vinext-file.raw.txt) | [663](evidence/rtk-git-show/vinext-file.expert-flags.txt) | [313](evidence/rtk-git-show/vinext-file.rtk.txt) | 16 of 16 | 16 of 16 | 14 of 16 |
| `lisette-stat` | 1,260 | [1,271](evidence/rtk-git-show/lisette-stat.expert-flags.txt) | 1,260 | 54 of 54 | 54 of 54 | 54 of 54 |
| `lisette-file` | 539 | [383](evidence/rtk-git-show/lisette-file.expert-flags.txt) | [430](evidence/rtk-git-show/lisette-file.rtk.txt) | 17 of 17 | 17 of 17 | 17 of 17 |
| `kestra-stat` | 592 | 475 | 592 | 34 of 34 | 34 of 34 | 34 of 34 |
| `kestra-file` | 497 | [432](evidence/rtk-git-show/kestra-file.expert-flags.txt) | [292](evidence/rtk-git-show/kestra-file.rtk.txt) | 20 of 20 | 20 of 20 | 15 of 20 |
| `langchain4j-stat` | [879](evidence/rtk-git-show/langchain4j-stat.raw.txt) | [733](evidence/rtk-git-show/langchain4j-stat.expert-flags.txt) | [879](evidence/rtk-git-show/langchain4j-stat.rtk.txt) | 46 of 46 | 46 of 46 | 46 of 46 |
| `langchain4j-file` | 2,235 | 1,873 | [571](evidence/rtk-git-show/langchain4j-file.rtk.txt) | 123 of 123 | 123 of 123 | 21 of 123 |
| `marimo-stat` | 977 | 842 | 977 | 60 of 60 | 60 of 60 | 60 of 60 |
| `marimo-file` | 918 | [704](evidence/rtk-git-show/marimo-file.expert-flags.txt) | [515](evidence/rtk-git-show/marimo-file.rtk.txt) | 43 of 43 | 43 of 43 | 21 of 43 |
| `cliprintingpress-stat` | 612 | 483 | 612 | 33 of 33 | 33 of 33 | 33 of 33 |
| `cliprintingpress-file` | [242](evidence/rtk-git-show/cliprintingpress-file.raw.txt) | [122](evidence/rtk-git-show/cliprintingpress-file.expert-flags.txt) | [159](evidence/rtk-git-show/cliprintingpress-file.rtk.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `coral-stat` | 146 | [81](evidence/rtk-git-show/coral-stat.expert-flags.txt) | 146 | 5 of 5 | 5 of 5 | 5 of 5 |
| `coral-file` | 1,218 | [1,057](evidence/rtk-git-show/coral-file.expert-flags.txt) | [132](evidence/rtk-git-show/coral-file.rtk.txt) | 67 of 67 | 67 of 67 | 7 of 67 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run rtk-git-show` writes it to `.cache/withheld/rtk-git-show/` on your computer.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `floci-stat` | <code>cd /inputs/floci &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/floci &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/floci &amp;&amp; rtk git show HEAD --stat</code> |
| `floci-file` | <code>cd /inputs/floci &amp;&amp; git show 4705e018fb -- src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> | <code>cd /inputs/floci &amp;&amp; git show 4705e018fb -U0 --format="%h %an %as%n%B" -- src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> | <code>cd /inputs/floci &amp;&amp; rtk git show 4705e018fb -- src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> |
| `vize-stat` | <code>cd /inputs/vize &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/vize &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/vize &amp;&amp; rtk git show HEAD --stat</code> |
| `vize-file` | <code>cd /inputs/vize &amp;&amp; git show 38bf66832b -- crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> | <code>cd /inputs/vize &amp;&amp; git show 38bf66832b -U0 --format="%h %an %as%n%B" -- crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> | <code>cd /inputs/vize &amp;&amp; rtk git show 38bf66832b -- crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> |
| `fallow-stat` | <code>cd /inputs/fallow &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/fallow &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/fallow &amp;&amp; rtk git show HEAD --stat</code> |
| `fallow-file` | <code>cd /inputs/fallow &amp;&amp; git show 252a059cdd -- crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; git show 252a059cdd -U0 --format="%h %an %as%n%B" -- crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; rtk git show 252a059cdd -- crates/cli/src/migrate/v4_support.rs</code> |
| `arcadedb-stat` | <code>cd /inputs/arcadedb &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/arcadedb &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk git show HEAD --stat</code> |
| `arcadedb-file` | <code>cd /inputs/arcadedb &amp;&amp; git show afa4434a74 -- engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; git show afa4434a74 -U0 --format="%h %an %as%n%B" -- engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk git show afa4434a74 -- engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> |
| `nanobot-file` | <code>cd /inputs/nanobot &amp;&amp; git show 7a86c3aeb3 -- webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; git show 7a86c3aeb3 -U0 --format="%h %an %as%n%B" -- webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; rtk git show 7a86c3aeb3 -- webui/browser/gallery-language.spec.ts</code> |
| `pulsar-stat` | <code>cd /inputs/pulsar &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/pulsar &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/pulsar &amp;&amp; rtk git show HEAD --stat</code> |
| `pulsar-file` | <code>cd /inputs/pulsar &amp;&amp; git show 3ed6e4b9f9 -- pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; git show 3ed6e4b9f9 -U0 --format="%h %an %as%n%B" -- pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; rtk git show 3ed6e4b9f9 -- pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> |
| `vinext-stat` | <code>cd /inputs/vinext &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/vinext &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/vinext &amp;&amp; rtk git show HEAD --stat</code> |
| `vinext-file` | <code>cd /inputs/vinext &amp;&amp; git show 2fe7e4214c -- tests/image-route-source-worker.test.ts</code> | <code>cd /inputs/vinext &amp;&amp; git show 2fe7e4214c -U0 --format="%h %an %as%n%B" -- tests/image-route-source-worker.test.ts</code> | <code>cd /inputs/vinext &amp;&amp; rtk git show 2fe7e4214c -- tests/image-route-source-worker.test.ts</code> |
| `lisette-stat` | <code>cd /inputs/lisette &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/lisette &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/lisette &amp;&amp; rtk git show HEAD --stat</code> |
| `lisette-file` | <code>cd /inputs/lisette &amp;&amp; git show 50ec527c56 -- crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; git show 50ec527c56 -U0 --format="%h %an %as%n%B" -- crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; rtk git show 50ec527c56 -- crates/emit/src/lookup/facts/emit_facts.rs</code> |
| `kestra-stat` | <code>cd /inputs/kestra &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/kestra &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/kestra &amp;&amp; rtk git show HEAD --stat</code> |
| `kestra-file` | <code>cd /inputs/kestra &amp;&amp; git show ba630134fa -- core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; git show ba630134fa -U0 --format="%h %an %as%n%B" -- core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; rtk git show ba630134fa -- core/src/main/java/io/kestra/core/storages/StorageContext.java</code> |
| `langchain4j-stat` | <code>cd /inputs/langchain4j &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/langchain4j &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk git show HEAD --stat</code> |
| `langchain4j-file` | <code>cd /inputs/langchain4j &amp;&amp; git show c732e6e74e -- langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; git show c732e6e74e -U0 --format="%h %an %as%n%B" -- langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk git show c732e6e74e -- langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> |
| `marimo-stat` | <code>cd /inputs/marimo &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/marimo &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/marimo &amp;&amp; rtk git show HEAD --stat</code> |
| `marimo-file` | <code>cd /inputs/marimo &amp;&amp; git show 4324273255 -- marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; git show 4324273255 -U0 --format="%h %an %as%n%B" -- marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; rtk git show 4324273255 -- marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> |
| `cliprintingpress-stat` | <code>cd /inputs/cliprintingpress &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/cliprintingpress &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk git show HEAD --stat</code> |
| `cliprintingpress-file` | <code>cd /inputs/cliprintingpress &amp;&amp; git show 479497c37e -- internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; git show 479497c37e -U0 --format="%h %an %as%n%B" -- internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk git show 479497c37e -- internal/version/version.go</code> |
| `coral-stat` | <code>cd /inputs/coral &amp;&amp; git show HEAD --stat</code> | <code>cd /inputs/coral &amp;&amp; git show HEAD --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/coral &amp;&amp; rtk git show HEAD --stat</code> |
| `coral-file` | <code>cd /inputs/coral &amp;&amp; git show 27d95535de -- apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; git show 27d95535de -U0 --format="%h %an %as%n%B" -- apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; rtk git show 27d95535de -- apps/reef/app/components/sidebar/sidebar.test.tsx</code> |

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
