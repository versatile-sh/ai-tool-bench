# rtk 1.4.0 on git diff, in 13 projects

**The idea.** Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.

**Question.** Does rtk make git diff shorter in most projects, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | Three commands per project: the main file and the second one over 40 commits, and git diff --stat over 5 commits. The main file of a project is the source file in a folder that most of its last 40 commits changed, of 1,500 to 30,000 characters; the first name in the alphabet wins a tie. The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript. A 14th, stablyai/orca, is left out because its history has 5.8 GB. |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. Each kind of fact is counted apart: file names and changed lines from 12 characters on, because a shorter one could be found by chance |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One command output at a time, in 13 projects. It does not measure what an agent does when information is missing. The outputs of one project count as one piece of evidence. When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden. A path may stand in the output as a folder and a name below it. Left out because the output is empty or longer than 30,000 characters: nanobot-stat. Version tested: rtk 1.4.0, with its default settings. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 3,301 of 3,301 (100.0%) | 77,233 | the reference | 76,476 | the reference | 301,967 | the reference |
| expert-flags | information still visible: 3,301 of 3,301 (100.0%) | 70,287 | -17.2% (-25.5% to -11.0%) | 69,241 | -17.3% (-27.0% to -10.8%) | 264,365 | -21.6% (-30.4% to -14.4%) |
| rtk | information still visible: 2,683 of 3,301 (81.3%) | 62,103 | -17.6% (-30.3% to -8.8%) | 61,627 | -17.5% (-30.0% to -8.8%) | 243,341 | -17.2% (-30.7% to -8.4%) |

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

**Thesis.** rtk makes git diff shorter without hiding information.

**Verdict: shorter output in most examples, but information is missing.**

**Quality first**

- information still visible: 2,683 of 3,301 (81.3%), against 3,301 of 3,301 (100.0%); difference -18.7 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -17.6%; 95% interval: -30.3% to -8.8%
- better in 13 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.0002
- same exit code as the original in 38 of 38
- tokens_cl100k: -17.5% (-30.0% to -8.8%), shorter output
- bytes: -17.2% (-30.7% to -8.4%), shorter output

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0002 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0007

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -8.8%).

**What this test could have seen on tokens:** a real change of -26.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same program make it shorter without hiding information.

**Verdict: shorter output in most of the examples that changed (1 did not), and quality held.**

**Quality first**

- information still visible: 3,301 of 3,301 (100.0%), against 3,301 of 3,301 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -17.2%; 95% interval: -25.5% to -11.0%
- better in 12 items, worse in 0, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0005
- same exit code as the original in 38 of 38
- tokens_cl100k: -17.3% (-27.0% to -10.8%), shorter output
- bytes: -21.6% (-30.4% to -14.4%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0005 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0068

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -11.0%).

**What this test could have seen on tokens:** a real change of -19.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes it shorter than the flags an experienced developer already knows, without hiding information.

**Verdict: saving not proven, but information is missing.**

**Quality first**

- information still visible: 2,683 of 3,301 (81.3%), against 3,301 of 3,301 (100.0%); difference -18.7 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -0.5%; 95% interval: -20.5% to +17.4%
- same exit code as the original in 38 of 38

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- better in 5 items, worse in 8, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 0.5811
- tokens_cl100k: -0.2% (-19.9% to +18.4%), not proven
- bytes: +5.7% (-17.2% to +26.5%), not proven

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.9551 over every combination, which agrees
- count tokens with a second counter: not proven
- ask all 3 questions of this test at once: the coin test becomes 0.5811

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -37.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 3,301 of 3,301 (100.0%) | 2,683 of 3,301 (81.3%) | -18.7 points, everything counted | 0 / 618 / 2,683 | everything counted | **worse** |
| expert-flags vs raw | information still visible | 3,301 of 3,301 (100.0%) | 3,301 of 3,301 (100.0%) | 0.0 points, everything counted | 0 / 0 / 3,301 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 3,301 of 3,301 (100.0%) | 2,683 of 3,301 (81.3%) | -18.7 points, everything counted | 0 / 618 / 2,683 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 77,233 | 62,103 | -19.6% | -10.1% | -17.6% | -30.3% to -8.8% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs raw | tokens_cl100k | 76,476 | 61,627 | -19.4% | -10.2% | -17.5% | -30.0% to -8.8% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| rtk vs raw | bytes | 301,967 | 243,341 | -19.4% | -10.0% | -17.2% | -30.7% to -8.4% | 13 / 0 / 0 | 0.0002 | 0 | shorter output |
| expert-flags vs raw | tokens | 77,233 | 70,287 | -9.0% | -14.1% | -17.2% | -25.5% to -11.0% | 12 / 0 / 1 | 0.0005 | 0 | shorter output |
| expert-flags vs raw | tokens_cl100k | 76,476 | 69,241 | -9.5% | -13.0% | -17.3% | -27.0% to -10.8% | 12 / 1 / 0 | 0.0034 | 0 | shorter output |
| expert-flags vs raw | bytes | 301,967 | 264,365 | -12.5% | -18.4% | -21.6% | -30.4% to -14.4% | 12 / 0 / 1 | 0.0005 | 0 | shorter output |
| rtk vs expert-flags | tokens | 70,287 | 62,103 | -11.6% | +11.2% | -0.5% | -20.5% to +17.4% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| rtk vs expert-flags | tokens_cl100k | 69,241 | 61,627 | -11.0% | +11.4% | -0.2% | -19.9% to +18.4% | 5 / 8 / 0 | 0.5811 | 0 | not proven |
| rtk vs expert-flags | bytes | 264,365 | 243,341 | -8.0% | +16.4% | +5.7% | -17.2% to +26.5% | 5 / 8 / 0 | 0.5811 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `floci-file` | [3,348](evidence/rtk-git-diff/floci-file.raw.txt) | [3,348](evidence/rtk-git-diff/floci-file.expert-flags.txt) | [1,120](evidence/rtk-git-diff/floci-file.rtk.txt) | 180 of 180 | 180 of 180 | 76 of 180 |
| `floci-second` | [2,882](evidence/rtk-git-diff/floci-second.raw.txt) | [2,882](evidence/rtk-git-diff/floci-second.expert-flags.txt) | [1,157](evidence/rtk-git-diff/floci-second.rtk.txt) | 184 of 184 | 184 of 184 | 75 of 184 |
| `floci-stat` | [887](evidence/rtk-git-diff/floci-stat.raw.txt) | [901](evidence/rtk-git-diff/floci-stat.expert-flags.txt) | [887](evidence/rtk-git-diff/floci-stat.rtk.txt) | 47 of 47 | 47 of 47 | 47 of 47 |
| `vize-file` | [3,699](evidence/rtk-git-diff/vize-file.raw.txt) | [3,699](evidence/rtk-git-diff/vize-file.expert-flags.txt) | [1,299](evidence/rtk-git-diff/vize-file.rtk.txt) | 140 of 140 | 140 of 140 | 53 of 140 |
| `vize-second` | [1,412](evidence/rtk-git-diff/vize-second.raw.txt) | [916](evidence/rtk-git-diff/vize-second.expert-flags.txt) | [1,352](evidence/rtk-git-diff/vize-second.rtk.txt) | 45 of 45 | 45 of 45 | 45 of 45 |
| `vize-stat` | [164](evidence/rtk-git-diff/vize-stat.raw.txt) | [127](evidence/rtk-git-diff/vize-stat.expert-flags.txt) | [164](evidence/rtk-git-diff/vize-stat.rtk.txt) | 8 of 8 | 8 of 8 | 8 of 8 |
| `fallow-file` | [5,618](evidence/rtk-git-diff/fallow-file.raw.txt) | [4,909](evidence/rtk-git-diff/fallow-file.expert-flags.txt) | [5,366](evidence/rtk-git-diff/fallow-file.rtk.txt) | 253 of 253 | 253 of 253 | 239 of 253 |
| `fallow-second` | [7,146](evidence/rtk-git-diff/fallow-second.raw.txt) | [6,017](evidence/rtk-git-diff/fallow-second.expert-flags.txt) | [5,326](evidence/rtk-git-diff/fallow-second.rtk.txt) | 322 of 322 | 322 of 322 | 265 of 322 |
| `fallow-stat` | [2,670](evidence/rtk-git-diff/fallow-stat.raw.txt) | [2,463](evidence/rtk-git-diff/fallow-stat.expert-flags.txt) | [2,670](evidence/rtk-git-diff/fallow-stat.rtk.txt) | 143 of 143 | 143 of 143 | 143 of 143 |
| `arcadedb-file` | [843](evidence/rtk-git-diff/arcadedb-file.raw.txt) | [598](evidence/rtk-git-diff/arcadedb-file.expert-flags.txt) | [771](evidence/rtk-git-diff/arcadedb-file.rtk.txt) | 19 of 19 | 19 of 19 | 19 of 19 |
| `arcadedb-second` | [3,537](evidence/rtk-git-diff/arcadedb-second.raw.txt) | [3,537](evidence/rtk-git-diff/arcadedb-second.expert-flags.txt) | [1,255](evidence/rtk-git-diff/arcadedb-second.rtk.txt) | 178 of 178 | 178 of 178 | 77 of 178 |
| `arcadedb-stat` | [655](evidence/rtk-git-diff/arcadedb-stat.raw.txt) | [795](evidence/rtk-git-diff/arcadedb-stat.expert-flags.txt) | [655](evidence/rtk-git-diff/arcadedb-stat.rtk.txt) | 31 of 31 | 31 of 31 | 31 of 31 |
| `nanobot-file` | [4,457](evidence/rtk-git-diff/nanobot-file.raw.txt) | [4,295](evidence/rtk-git-diff/nanobot-file.expert-flags.txt) | [4,415](evidence/rtk-git-diff/nanobot-file.rtk.txt) | 114 of 114 | 114 of 114 | 114 of 114 |
| `nanobot-second` | [907](evidence/rtk-git-diff/nanobot-second.raw.txt) | [389](evidence/rtk-git-diff/nanobot-second.expert-flags.txt) | [861](evidence/rtk-git-diff/nanobot-second.rtk.txt) | 7 of 7 | 7 of 7 | 7 of 7 |
| `pulsar-file` | [2,619](evidence/rtk-git-diff/pulsar-file.raw.txt) | [2,407](evidence/rtk-git-diff/pulsar-file.expert-flags.txt) | [1,638](evidence/rtk-git-diff/pulsar-file.rtk.txt) | 104 of 104 | 104 of 104 | 74 of 104 |
| `pulsar-second` | [250](evidence/rtk-git-diff/pulsar-second.raw.txt) | [166](evidence/rtk-git-diff/pulsar-second.expert-flags.txt) | [168](evidence/rtk-git-diff/pulsar-second.rtk.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `pulsar-stat` | [321](evidence/rtk-git-diff/pulsar-stat.raw.txt) | [384](evidence/rtk-git-diff/pulsar-stat.expert-flags.txt) | [321](evidence/rtk-git-diff/pulsar-stat.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `vinext-file` | [3,425](evidence/rtk-git-diff/vinext-file.raw.txt) | [3,425](evidence/rtk-git-diff/vinext-file.expert-flags.txt) | [1,138](evidence/rtk-git-diff/vinext-file.rtk.txt) | 189 of 189 | 189 of 189 | 73 of 189 |
| `vinext-second` | [2,652](evidence/rtk-git-diff/vinext-second.raw.txt) | [2,064](evidence/rtk-git-diff/vinext-second.expert-flags.txt) | [2,595](evidence/rtk-git-diff/vinext-second.rtk.txt) | 107 of 107 | 107 of 107 | 107 of 107 |
| `vinext-stat` | [2,180](evidence/rtk-git-diff/vinext-stat.raw.txt) | [2,302](evidence/rtk-git-diff/vinext-stat.expert-flags.txt) | [2,180](evidence/rtk-git-diff/vinext-stat.rtk.txt) | 124 of 124 | 124 of 124 | 124 of 124 |
| `lisette-file` | [3,814](evidence/rtk-git-diff/lisette-file.raw.txt) | [3,079](evidence/rtk-git-diff/lisette-file.expert-flags.txt) | [3,751](evidence/rtk-git-diff/lisette-file.rtk.txt) | 148 of 148 | 148 of 148 | 148 of 148 |
| `lisette-second` | [2,013](evidence/rtk-git-diff/lisette-second.raw.txt) | [1,533](evidence/rtk-git-diff/lisette-second.expert-flags.txt) | [1,958](evidence/rtk-git-diff/lisette-second.rtk.txt) | 66 of 66 | 66 of 66 | 66 of 66 |
| `lisette-stat` | [8,163](evidence/rtk-git-diff/lisette-stat.raw.txt) | [9,243](evidence/rtk-git-diff/lisette-stat.expert-flags.txt) | [8,163](evidence/rtk-git-diff/lisette-stat.rtk.txt) | 342 of 342 | 342 of 342 | 342 of 342 |
| `kestra-file` | [1,156](evidence/rtk-git-diff/kestra-file.raw.txt) | [914](evidence/rtk-git-diff/kestra-file.expert-flags.txt) | [1,091](evidence/rtk-git-diff/kestra-file.rtk.txt) | 38 of 38 | 38 of 38 | 38 of 38 |
| `kestra-second` | [1,601](evidence/rtk-git-diff/kestra-second.raw.txt) | [1,312](evidence/rtk-git-diff/kestra-second.expert-flags.txt) | [1,538](evidence/rtk-git-diff/kestra-second.rtk.txt) | 56 of 56 | 56 of 56 | 56 of 56 |
| `kestra-stat` | [1,139](evidence/rtk-git-diff/kestra-stat.raw.txt) | [1,026](evidence/rtk-git-diff/kestra-stat.expert-flags.txt) | [1,139](evidence/rtk-git-diff/kestra-stat.rtk.txt) | 72 of 72 | 72 of 72 | 72 of 72 |
| `langchain4j-file` | [1,160](evidence/rtk-git-diff/langchain4j-file.raw.txt) | [772](evidence/rtk-git-diff/langchain4j-file.expert-flags.txt) | [1,049](evidence/rtk-git-diff/langchain4j-file.rtk.txt) | 33 of 33 | 33 of 33 | 33 of 33 |
| `langchain4j-second` | [1,004](evidence/rtk-git-diff/langchain4j-second.raw.txt) | [604](evidence/rtk-git-diff/langchain4j-second.expert-flags.txt) | [894](evidence/rtk-git-diff/langchain4j-second.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `langchain4j-stat` | [92](evidence/rtk-git-diff/langchain4j-stat.raw.txt) | [60](evidence/rtk-git-diff/langchain4j-stat.expert-flags.txt) | [92](evidence/rtk-git-diff/langchain4j-stat.rtk.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `marimo-file` | [1,124](evidence/rtk-git-diff/marimo-file.raw.txt) | [989](evidence/rtk-git-diff/marimo-file.expert-flags.txt) | [1,061](evidence/rtk-git-diff/marimo-file.rtk.txt) | 55 of 55 | 55 of 55 | 55 of 55 |
| `marimo-second` | [1,141](evidence/rtk-git-diff/marimo-second.raw.txt) | [885](evidence/rtk-git-diff/marimo-second.expert-flags.txt) | [1,101](evidence/rtk-git-diff/marimo-second.rtk.txt) | 50 of 50 | 50 of 50 | 50 of 50 |
| `marimo-stat` | 527 | 490 | 527 | 29 of 29 | 29 of 29 | 29 of 29 |
| `cliprintingpress-file` | [168](evidence/rtk-git-diff/cliprintingpress-file.raw.txt) | [92](evidence/rtk-git-diff/cliprintingpress-file.expert-flags.txt) | [133](evidence/rtk-git-diff/cliprintingpress-file.rtk.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `cliprintingpress-second` | [1,038](evidence/rtk-git-diff/cliprintingpress-second.raw.txt) | [777](evidence/rtk-git-diff/cliprintingpress-second.expert-flags.txt) | [954](evidence/rtk-git-diff/cliprintingpress-second.rtk.txt) | 30 of 30 | 30 of 30 | 30 of 30 |
| `cliprintingpress-stat` | [1,103](evidence/rtk-git-diff/cliprintingpress-stat.raw.txt) | [1,163](evidence/rtk-git-diff/cliprintingpress-stat.expert-flags.txt) | [1,103](evidence/rtk-git-diff/cliprintingpress-stat.rtk.txt) | 66 of 66 | 66 of 66 | 66 of 66 |
| `coral-file` | [1,429](evidence/rtk-git-diff/coral-file.raw.txt) | [1,004](evidence/rtk-git-diff/coral-file.expert-flags.txt) | [1,379](evidence/rtk-git-diff/coral-file.rtk.txt) | 46 of 46 | 46 of 46 | 46 of 46 |
| `coral-second` | [602](evidence/rtk-git-diff/coral-second.raw.txt) | [484](evidence/rtk-git-diff/coral-second.expert-flags.txt) | [545](evidence/rtk-git-diff/coral-second.rtk.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `coral-stat` | [287](evidence/rtk-git-diff/coral-stat.raw.txt) | [236](evidence/rtk-git-diff/coral-stat.expert-flags.txt) | [287](evidence/rtk-git-diff/coral-stat.rtk.txt) | 16 of 16 | 16 of 16 | 16 of 16 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run rtk-git-diff` writes it to `.cache/withheld/rtk-git-diff/` on your computer.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `floci-file` | <code>cd /inputs/floci &amp;&amp; git diff HEAD~40 HEAD -- src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> | <code>cd /inputs/floci &amp;&amp; git diff -U0 HEAD~40 HEAD -- src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> | <code>cd /inputs/floci &amp;&amp; rtk git diff HEAD~40 HEAD -- src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> |
| `floci-second` | <code>cd /inputs/floci &amp;&amp; git diff HEAD~40 HEAD -- src/main/java/io/floci/aws/services/mwaa/MwaaIdentityCenter.java</code> | <code>cd /inputs/floci &amp;&amp; git diff -U0 HEAD~40 HEAD -- src/main/java/io/floci/aws/services/mwaa/MwaaIdentityCenter.java</code> | <code>cd /inputs/floci &amp;&amp; rtk git diff HEAD~40 HEAD -- src/main/java/io/floci/aws/services/mwaa/MwaaIdentityCenter.java</code> |
| `floci-stat` | <code>cd /inputs/floci &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/floci &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/floci &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `vize-file` | <code>cd /inputs/vize &amp;&amp; git diff HEAD~40 HEAD -- crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> | <code>cd /inputs/vize &amp;&amp; git diff -U0 HEAD~40 HEAD -- crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> | <code>cd /inputs/vize &amp;&amp; rtk git diff HEAD~40 HEAD -- crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> |
| `vize-second` | <code>cd /inputs/vize &amp;&amp; git diff HEAD~40 HEAD -- crates/vize_canon/src/batch/virtual_project/build.rs</code> | <code>cd /inputs/vize &amp;&amp; git diff -U0 HEAD~40 HEAD -- crates/vize_canon/src/batch/virtual_project/build.rs</code> | <code>cd /inputs/vize &amp;&amp; rtk git diff HEAD~40 HEAD -- crates/vize_canon/src/batch/virtual_project/build.rs</code> |
| `vize-stat` | <code>cd /inputs/vize &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/vize &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/vize &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `fallow-file` | <code>cd /inputs/fallow &amp;&amp; git diff HEAD~40 HEAD -- crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; git diff -U0 HEAD~40 HEAD -- crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; rtk git diff HEAD~40 HEAD -- crates/cli/src/migrate/v4_support.rs</code> |
| `fallow-second` | <code>cd /inputs/fallow &amp;&amp; git diff HEAD~40 HEAD -- crates/cli/src/migrate/v4/mod.rs</code> | <code>cd /inputs/fallow &amp;&amp; git diff -U0 HEAD~40 HEAD -- crates/cli/src/migrate/v4/mod.rs</code> | <code>cd /inputs/fallow &amp;&amp; rtk git diff HEAD~40 HEAD -- crates/cli/src/migrate/v4/mod.rs</code> |
| `fallow-stat` | <code>cd /inputs/fallow &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/fallow &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/fallow &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `arcadedb-file` | <code>cd /inputs/arcadedb &amp;&amp; git diff HEAD~40 HEAD -- engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; git diff -U0 HEAD~40 HEAD -- engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk git diff HEAD~40 HEAD -- engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> |
| `arcadedb-second` | <code>cd /inputs/arcadedb &amp;&amp; git diff HEAD~40 HEAD -- engine/src/test/java/com/arcadedb/index/vector/VectorGraphBuildPhasesTest.java</code> | <code>cd /inputs/arcadedb &amp;&amp; git diff -U0 HEAD~40 HEAD -- engine/src/test/java/com/arcadedb/index/vector/VectorGraphBuildPhasesTest.java</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk git diff HEAD~40 HEAD -- engine/src/test/java/com/arcadedb/index/vector/VectorGraphBuildPhasesTest.java</code> |
| `arcadedb-stat` | <code>cd /inputs/arcadedb &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/arcadedb &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `nanobot-file` | <code>cd /inputs/nanobot &amp;&amp; git diff HEAD~40 HEAD -- webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; git diff -U0 HEAD~40 HEAD -- webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; rtk git diff HEAD~40 HEAD -- webui/browser/gallery-language.spec.ts</code> |
| `nanobot-second` | <code>cd /inputs/nanobot &amp;&amp; git diff HEAD~40 HEAD -- packages/client-events/turn-failure.ts</code> | <code>cd /inputs/nanobot &amp;&amp; git diff -U0 HEAD~40 HEAD -- packages/client-events/turn-failure.ts</code> | <code>cd /inputs/nanobot &amp;&amp; rtk git diff HEAD~40 HEAD -- packages/client-events/turn-failure.ts</code> |
| `pulsar-file` | <code>cd /inputs/pulsar &amp;&amp; git diff HEAD~40 HEAD -- pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; git diff -U0 HEAD~40 HEAD -- pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; rtk git diff HEAD~40 HEAD -- pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> |
| `pulsar-second` | <code>cd /inputs/pulsar &amp;&amp; git diff HEAD~40 HEAD -- managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/OpAddEntry.java</code> | <code>cd /inputs/pulsar &amp;&amp; git diff -U0 HEAD~40 HEAD -- managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/OpAddEntry.java</code> | <code>cd /inputs/pulsar &amp;&amp; rtk git diff HEAD~40 HEAD -- managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/OpAddEntry.java</code> |
| `pulsar-stat` | <code>cd /inputs/pulsar &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/pulsar &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/pulsar &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `vinext-file` | <code>cd /inputs/vinext &amp;&amp; git diff HEAD~40 HEAD -- tests/image-route-source-worker.test.ts</code> | <code>cd /inputs/vinext &amp;&amp; git diff -U0 HEAD~40 HEAD -- tests/image-route-source-worker.test.ts</code> | <code>cd /inputs/vinext &amp;&amp; rtk git diff HEAD~40 HEAD -- tests/image-route-source-worker.test.ts</code> |
| `vinext-second` | <code>cd /inputs/vinext &amp;&amp; git diff HEAD~40 HEAD -- packages/vinext/src/server/app-fallback-renderer.ts</code> | <code>cd /inputs/vinext &amp;&amp; git diff -U0 HEAD~40 HEAD -- packages/vinext/src/server/app-fallback-renderer.ts</code> | <code>cd /inputs/vinext &amp;&amp; rtk git diff HEAD~40 HEAD -- packages/vinext/src/server/app-fallback-renderer.ts</code> |
| `vinext-stat` | <code>cd /inputs/vinext &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/vinext &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/vinext &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `lisette-file` | <code>cd /inputs/lisette &amp;&amp; git diff HEAD~40 HEAD -- crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; git diff -U0 HEAD~40 HEAD -- crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; rtk git diff HEAD~40 HEAD -- crates/emit/src/lookup/facts/emit_facts.rs</code> |
| `lisette-second` | <code>cd /inputs/lisette &amp;&amp; git diff HEAD~40 HEAD -- crates/emit/src/target/names/go_name.rs</code> | <code>cd /inputs/lisette &amp;&amp; git diff -U0 HEAD~40 HEAD -- crates/emit/src/target/names/go_name.rs</code> | <code>cd /inputs/lisette &amp;&amp; rtk git diff HEAD~40 HEAD -- crates/emit/src/target/names/go_name.rs</code> |
| `lisette-stat` | <code>cd /inputs/lisette &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/lisette &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/lisette &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `kestra-file` | <code>cd /inputs/kestra &amp;&amp; git diff HEAD~40 HEAD -- core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; git diff -U0 HEAD~40 HEAD -- core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; rtk git diff HEAD~40 HEAD -- core/src/main/java/io/kestra/core/storages/StorageContext.java</code> |
| `kestra-second` | <code>cd /inputs/kestra &amp;&amp; git diff HEAD~40 HEAD -- core/src/main/java/io/kestra/core/storages/InternalStorage.java</code> | <code>cd /inputs/kestra &amp;&amp; git diff -U0 HEAD~40 HEAD -- core/src/main/java/io/kestra/core/storages/InternalStorage.java</code> | <code>cd /inputs/kestra &amp;&amp; rtk git diff HEAD~40 HEAD -- core/src/main/java/io/kestra/core/storages/InternalStorage.java</code> |
| `kestra-stat` | <code>cd /inputs/kestra &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/kestra &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/kestra &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `langchain4j-file` | <code>cd /inputs/langchain4j &amp;&amp; git diff HEAD~40 HEAD -- langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; git diff -U0 HEAD~40 HEAD -- langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk git diff HEAD~40 HEAD -- langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> |
| `langchain4j-second` | <code>cd /inputs/langchain4j &amp;&amp; git diff HEAD~40 HEAD -- langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/blackboard/BlackboardPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; git diff -U0 HEAD~40 HEAD -- langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/blackboard/BlackboardPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk git diff HEAD~40 HEAD -- langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/blackboard/BlackboardPlanner.java</code> |
| `langchain4j-stat` | <code>cd /inputs/langchain4j &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/langchain4j &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `marimo-file` | <code>cd /inputs/marimo &amp;&amp; git diff HEAD~40 HEAD -- marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; git diff -U0 HEAD~40 HEAD -- marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; rtk git diff HEAD~40 HEAD -- marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> |
| `marimo-second` | <code>cd /inputs/marimo &amp;&amp; git diff HEAD~40 HEAD -- marimo/_loggers.py</code> | <code>cd /inputs/marimo &amp;&amp; git diff -U0 HEAD~40 HEAD -- marimo/_loggers.py</code> | <code>cd /inputs/marimo &amp;&amp; rtk git diff HEAD~40 HEAD -- marimo/_loggers.py</code> |
| `marimo-stat` | <code>cd /inputs/marimo &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/marimo &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/marimo &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `cliprintingpress-file` | <code>cd /inputs/cliprintingpress &amp;&amp; git diff HEAD~40 HEAD -- internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; git diff -U0 HEAD~40 HEAD -- internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk git diff HEAD~40 HEAD -- internal/version/version.go</code> |
| `cliprintingpress-second` | <code>cd /inputs/cliprintingpress &amp;&amp; git diff HEAD~40 HEAD -- testdata/golden/expected/generate-learn-disabled-api/learn-disabled-example/internal/cli/root.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; git diff -U0 HEAD~40 HEAD -- testdata/golden/expected/generate-learn-disabled-api/learn-disabled-example/internal/cli/root.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk git diff HEAD~40 HEAD -- testdata/golden/expected/generate-learn-disabled-api/learn-disabled-example/internal/cli/root.go</code> |
| `cliprintingpress-stat` | <code>cd /inputs/cliprintingpress &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/cliprintingpress &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |
| `coral-file` | <code>cd /inputs/coral &amp;&amp; git diff HEAD~40 HEAD -- apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; git diff -U0 HEAD~40 HEAD -- apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; rtk git diff HEAD~40 HEAD -- apps/reef/app/components/sidebar/sidebar.test.tsx</code> |
| `coral-second` | <code>cd /inputs/coral &amp;&amp; git diff HEAD~40 HEAD -- apps/reef/app/lib/provider-recipes/client-config-hints.ts</code> | <code>cd /inputs/coral &amp;&amp; git diff -U0 HEAD~40 HEAD -- apps/reef/app/lib/provider-recipes/client-config-hints.ts</code> | <code>cd /inputs/coral &amp;&amp; rtk git diff HEAD~40 HEAD -- apps/reef/app/lib/provider-recipes/client-config-hints.ts</code> |
| `coral-stat` | <code>cd /inputs/coral &amp;&amp; git diff --stat HEAD~5 HEAD</code> | <code>cd /inputs/coral &amp;&amp; git diff --numstat HEAD~5 HEAD</code> | <code>cd /inputs/coral &amp;&amp; rtk git diff --stat HEAD~5 HEAD</code> |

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
