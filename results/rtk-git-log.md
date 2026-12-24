# rtk 1.4.0 on git log, in 13 projects

**The idea.** Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.

**Question.** Does rtk make git log shorter in most projects, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | Three commands per project: git log -n 10, git log --oneline -n 40 and git log --stat -n 5. The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript. A 14th, stablyai/orca, is left out because its history has 5.8 GB. |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. Each kind of fact is counted apart: commit ids, authors, commit messages from 7 characters on, and changed files. Dates are not compared, because every form writes them in its own way |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One command output at a time, in 13 projects. It does not measure what an agent does when information is missing. The outputs of one project count as one piece of evidence. When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden. A path may stand in the output as a folder and a name below it. Left out because the output is empty or longer than 30,000 characters: nanobot-stat, lisette-stat, langchain4j-ten, langchain4j-stat, marimo-ten, coral-ten. Version tested: rtk 1.4.0, with its default settings. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 3,278 of 3,278 (100.0%) | 61,778 | the reference | 61,598 | the reference | 232,244 | the reference |
| expert-flags | information still visible: 3,278 of 3,278 (100.0%) | 52,156 | -17.6% (-25.3% to -11.2%) | 51,962 | -17.5% (-25.1% to -11.2%) | 198,649 | -15.2% (-22.1% to -10.1%) |
| rtk | information still visible: 2,679 of 3,278 (81.7%) | 46,178 | -27.1% (-36.2% to -16.1%) | 46,006 | -26.9% (-36.2% to -16.0%) | 174,960 | -25.2% (-35.8% to -15.0%) |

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

**Thesis.** rtk makes git log shorter without hiding information.

**Verdict: shorter output in most of the examples that changed (3 did not), but information is missing.**

**Quality first**

- information still visible: 2,679 of 3,278 (81.7%), against 3,278 of 3,278 (100.0%); difference -18.3 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -27.1%; 95% interval: -36.2% to -16.1%
- better in 10 items, worse in 0, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 10 items at least this unevenly with probability 0.0020
- same exit code as the original in 33 of 33
- tokens_cl100k: -26.9% (-36.2% to -16.0%), shorter output
- bytes: -25.2% (-35.8% to -15.0%), shorter output

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0020 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0039

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -16.1%).

**What this test could have seen on tokens:** a real change of -29.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same program make it shorter without hiding information.

**Verdict: shorter output in most of the examples that changed (1 did not), and quality held.**

**Quality first**

- information still visible: 3,278 of 3,278 (100.0%), against 3,278 of 3,278 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -17.6%; 95% interval: -25.3% to -11.2%
- better in 12 items, worse in 0, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.0005
- same exit code as the original in 33 of 33
- tokens_cl100k: -17.5% (-25.1% to -11.2%), shorter output
- bytes: -15.2% (-22.1% to -10.1%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0005 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0015

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -11.2%).

**What this test could have seen on tokens:** a real change of -19.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes it shorter than the flags an experienced developer already knows, without hiding information.

**Verdict: saving not proven, but information is missing.**

**Quality first**

- information still visible: 2,679 of 3,278 (81.7%), against 3,278 of 3,278 (100.0%); difference -18.3 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -11.5%; 95% interval: -26.8% to -0.1%
- better in 7 items, worse in 5, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 12 items at least this unevenly with probability 0.7744
- same exit code as the original in 33 of 33

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- tokens_cl100k: -11.5% (-27.0% to -0.1%), not proven
- bytes: -11.7% (-28.4% to -0.3%), not proven

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0923 over every combination, which agrees
- count tokens with a second counter: not proven
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -30.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 3,278 of 3,278 (100.0%) | 2,679 of 3,278 (81.7%) | -18.3 points, everything counted | 0 / 599 / 2,679 | everything counted | **worse** |
| expert-flags vs raw | information still visible | 3,278 of 3,278 (100.0%) | 3,278 of 3,278 (100.0%) | 0.0 points, everything counted | 0 / 0 / 3,278 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 3,278 of 3,278 (100.0%) | 2,679 of 3,278 (81.7%) | -18.3 points, everything counted | 0 / 599 / 2,679 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 61,778 | 46,178 | -25.3% | -27.6% | -27.1% | -36.2% to -16.1% | 10 / 0 / 3 | 0.0020 | 0 | shorter output |
| rtk vs raw | tokens_cl100k | 61,598 | 46,006 | -25.3% | -27.5% | -26.9% | -36.2% to -16.0% | 10 / 0 / 3 | 0.0020 | 0 | shorter output |
| rtk vs raw | bytes | 232,244 | 174,960 | -24.7% | -25.9% | -25.2% | -35.8% to -15.0% | 10 / 0 / 3 | 0.0020 | 0 | shorter output |
| expert-flags vs raw | tokens | 61,778 | 52,156 | -15.6% | -12.9% | -17.6% | -25.3% to -11.2% | 12 / 0 / 1 | 0.0005 | 0 | shorter output |
| expert-flags vs raw | tokens_cl100k | 61,598 | 51,962 | -15.6% | -12.6% | -17.5% | -25.1% to -11.2% | 12 / 0 / 1 | 0.0005 | 0 | shorter output |
| expert-flags vs raw | bytes | 232,244 | 198,649 | -14.5% | -12.0% | -15.2% | -22.1% to -10.1% | 12 / 0 / 1 | 0.0005 | 0 | shorter output |
| rtk vs expert-flags | tokens | 52,156 | 46,178 | -11.5% | -1.7% | -11.5% | -26.8% to -0.1% | 7 / 5 / 1 | 0.7744 | 0 | not proven |
| rtk vs expert-flags | tokens_cl100k | 51,962 | 46,006 | -11.5% | -0.1% | -11.5% | -27.0% to -0.1% | 6 / 5 / 2 | 1.0000 | 0 | not proven |
| rtk vs expert-flags | bytes | 198,649 | 174,960 | -11.9% | 0.0% | -11.7% | -28.4% to -0.3% | 6 / 6 / 1 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `floci-ten` | 2,157 | 1,576 | [818](evidence/rtk-git-log/floci-ten.rtk.txt) | 100 of 100 | 100 of 100 | 46 of 100 |
| `floci-oneline` | [994](evidence/rtk-git-log/floci-oneline.raw.txt) | [994](evidence/rtk-git-log/floci-oneline.expert-flags.txt) | [994](evidence/rtk-git-log/floci-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 80 of 80 |
| `floci-stat` | 2,309 | 1,946 | 2,309 | 110 of 110 | 110 of 110 | 110 of 110 |
| `vize-ten` | 1,178 | [680](evidence/rtk-git-log/vize-ten.expert-flags.txt) | [500](evidence/rtk-git-log/vize-ten.rtk.txt) | 41 of 41 | 41 of 41 | 32 of 41 |
| `vize-oneline` | [853](evidence/rtk-git-log/vize-oneline.raw.txt) | [853](evidence/rtk-git-log/vize-oneline.expert-flags.txt) | [853](evidence/rtk-git-log/vize-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 80 of 80 |
| `vize-stat` | [618](evidence/rtk-git-log/vize-stat.raw.txt) | [282](evidence/rtk-git-log/vize-stat.expert-flags.txt) | [618](evidence/rtk-git-log/vize-stat.rtk.txt) | 19 of 19 | 19 of 19 | 19 of 19 |
| `fallow-ten` | 3,356 | 2,713 | [732](evidence/rtk-git-log/fallow-ten.rtk.txt) | 144 of 144 | 144 of 144 | 40 of 144 |
| `fallow-oneline` | [922](evidence/rtk-git-log/fallow-oneline.raw.txt) | [922](evidence/rtk-git-log/fallow-oneline.expert-flags.txt) | [922](evidence/rtk-git-log/fallow-oneline.rtk.txt) | 77 of 77 | 77 of 77 | 77 of 77 |
| `fallow-stat` | 4,917 | 4,253 | 4,917 | 224 of 224 | 224 of 224 | 224 of 224 |
| `arcadedb-ten` | 4,104 | [3,401](evidence/rtk-git-log/arcadedb-ten.expert-flags.txt) | [488](evidence/rtk-git-log/arcadedb-ten.rtk.txt) | 223 of 223 | 223 of 223 | 26 of 223 |
| `arcadedb-oneline` | [1,335](evidence/rtk-git-log/arcadedb-oneline.raw.txt) | [1,335](evidence/rtk-git-log/arcadedb-oneline.expert-flags.txt) | [1,235](evidence/rtk-git-log/arcadedb-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 60 of 80 |
| `arcadedb-stat` | 2,021 | [1,787](evidence/rtk-git-log/arcadedb-stat.expert-flags.txt) | 2,021 | 106 of 106 | 106 of 106 | 106 of 106 |
| `nanobot-ten` | 1,160 | 645 | [451](evidence/rtk-git-log/nanobot-ten.rtk.txt) | 32 of 32 | 32 of 32 | 25 of 32 |
| `nanobot-oneline` | [944](evidence/rtk-git-log/nanobot-oneline.raw.txt) | [944](evidence/rtk-git-log/nanobot-oneline.expert-flags.txt) | [944](evidence/rtk-git-log/nanobot-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 80 of 80 |
| `pulsar-ten` | 944 | [499](evidence/rtk-git-log/pulsar-ten.expert-flags.txt) | [413](evidence/rtk-git-log/pulsar-ten.rtk.txt) | 27 of 27 | 27 of 27 | 23 of 27 |
| `pulsar-oneline` | [1,057](evidence/rtk-git-log/pulsar-oneline.raw.txt) | [1,057](evidence/rtk-git-log/pulsar-oneline.expert-flags.txt) | [1,057](evidence/rtk-git-log/pulsar-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 80 of 80 |
| `pulsar-stat` | 853 | [620](evidence/rtk-git-log/pulsar-stat.expert-flags.txt) | 853 | 31 of 31 | 31 of 31 | 31 of 31 |
| `vinext-ten` | 4,552 | 3,840 | [965](evidence/rtk-git-log/vinext-ten.rtk.txt) | 183 of 183 | 183 of 183 | 43 of 183 |
| `vinext-oneline` | [1,097](evidence/rtk-git-log/vinext-oneline.raw.txt) | [1,097](evidence/rtk-git-log/vinext-oneline.expert-flags.txt) | [1,084](evidence/rtk-git-log/vinext-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 76 of 80 |
| `vinext-stat` | 5,693 | 5,297 | 5,693 | 259 of 259 | 259 of 259 | 259 of 259 |
| `lisette-ten` | 749 | [332](evidence/rtk-git-log/lisette-ten.expert-flags.txt) | [321](evidence/rtk-git-log/lisette-ten.rtk.txt) | 21 of 21 | 21 of 21 | 21 of 21 |
| `lisette-oneline` | [794](evidence/rtk-git-log/lisette-oneline.raw.txt) | [794](evidence/rtk-git-log/lisette-oneline.expert-flags.txt) | [794](evidence/rtk-git-log/lisette-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 80 of 80 |
| `kestra-ten` | 1,072 | 618 | [533](evidence/rtk-git-log/kestra-ten.rtk.txt) | 39 of 39 | 39 of 39 | 30 of 39 |
| `kestra-oneline` | [878](evidence/rtk-git-log/kestra-oneline.raw.txt) | [878](evidence/rtk-git-log/kestra-oneline.expert-flags.txt) | [876](evidence/rtk-git-log/kestra-oneline.rtk.txt) | 79 of 79 | 79 of 79 | 78 of 79 |
| `kestra-stat` | 2,048 | 1,588 | 2,048 | 99 of 99 | 99 of 99 | 99 of 99 |
| `langchain4j-oneline` | [978](evidence/rtk-git-log/langchain4j-oneline.raw.txt) | [978](evidence/rtk-git-log/langchain4j-oneline.expert-flags.txt) | [978](evidence/rtk-git-log/langchain4j-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 80 of 80 |
| `marimo-oneline` | [830](evidence/rtk-git-log/marimo-oneline.raw.txt) | [830](evidence/rtk-git-log/marimo-oneline.expert-flags.txt) | [830](evidence/rtk-git-log/marimo-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 80 of 80 |
| `marimo-stat` | 3,285 | 2,748 | 3,285 | 168 of 168 | 168 of 168 | 168 of 168 |
| `cliprintingpress-ten` | 2,297 | 1,708 | [863](evidence/rtk-git-log/cliprintingpress-ten.rtk.txt) | 101 of 101 | 101 of 101 | 51 of 101 |
| `cliprintingpress-oneline` | [907](evidence/rtk-git-log/cliprintingpress-oneline.raw.txt) | [907](evidence/rtk-git-log/cliprintingpress-oneline.expert-flags.txt) | [907](evidence/rtk-git-log/cliprintingpress-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 80 of 80 |
| `cliprintingpress-stat` | 2,494 | 2,216 | 2,494 | 121 of 121 | 121 of 121 | 121 of 121 |
| `coral-oneline` | [904](evidence/rtk-git-log/coral-oneline.raw.txt) | [904](evidence/rtk-git-log/coral-oneline.expert-flags.txt) | [904](evidence/rtk-git-log/coral-oneline.rtk.txt) | 80 of 80 | 80 of 80 | 80 of 80 |
| `coral-stat` | 3,478 | [2,914](evidence/rtk-git-log/coral-stat.expert-flags.txt) | 3,478 | 194 of 194 | 194 of 194 | 194 of 194 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run rtk-git-log` writes it to `.cache/withheld/rtk-git-log/` on your computer.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `floci-ten` | <code>cd /inputs/floci &amp;&amp; git log -n 10</code> | <code>cd /inputs/floci &amp;&amp; git log -n 10 --format="%h %an %as%n%B"</code> | <code>cd /inputs/floci &amp;&amp; rtk git log -n 10</code> |
| `floci-oneline` | <code>cd /inputs/floci &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/floci &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/floci &amp;&amp; rtk git log --oneline -n 40</code> |
| `floci-stat` | <code>cd /inputs/floci &amp;&amp; git log --stat -n 5</code> | <code>cd /inputs/floci &amp;&amp; git log -n 5 --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/floci &amp;&amp; rtk git log --stat -n 5</code> |
| `vize-ten` | <code>cd /inputs/vize &amp;&amp; git log -n 10</code> | <code>cd /inputs/vize &amp;&amp; git log -n 10 --format="%h %an %as%n%B"</code> | <code>cd /inputs/vize &amp;&amp; rtk git log -n 10</code> |
| `vize-oneline` | <code>cd /inputs/vize &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/vize &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/vize &amp;&amp; rtk git log --oneline -n 40</code> |
| `vize-stat` | <code>cd /inputs/vize &amp;&amp; git log --stat -n 5</code> | <code>cd /inputs/vize &amp;&amp; git log -n 5 --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/vize &amp;&amp; rtk git log --stat -n 5</code> |
| `fallow-ten` | <code>cd /inputs/fallow &amp;&amp; git log -n 10</code> | <code>cd /inputs/fallow &amp;&amp; git log -n 10 --format="%h %an %as%n%B"</code> | <code>cd /inputs/fallow &amp;&amp; rtk git log -n 10</code> |
| `fallow-oneline` | <code>cd /inputs/fallow &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/fallow &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/fallow &amp;&amp; rtk git log --oneline -n 40</code> |
| `fallow-stat` | <code>cd /inputs/fallow &amp;&amp; git log --stat -n 5</code> | <code>cd /inputs/fallow &amp;&amp; git log -n 5 --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/fallow &amp;&amp; rtk git log --stat -n 5</code> |
| `arcadedb-ten` | <code>cd /inputs/arcadedb &amp;&amp; git log -n 10</code> | <code>cd /inputs/arcadedb &amp;&amp; git log -n 10 --format="%h %an %as%n%B"</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk git log -n 10</code> |
| `arcadedb-oneline` | <code>cd /inputs/arcadedb &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/arcadedb &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk git log --oneline -n 40</code> |
| `arcadedb-stat` | <code>cd /inputs/arcadedb &amp;&amp; git log --stat -n 5</code> | <code>cd /inputs/arcadedb &amp;&amp; git log -n 5 --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk git log --stat -n 5</code> |
| `nanobot-ten` | <code>cd /inputs/nanobot &amp;&amp; git log -n 10</code> | <code>cd /inputs/nanobot &amp;&amp; git log -n 10 --format="%h %an %as%n%B"</code> | <code>cd /inputs/nanobot &amp;&amp; rtk git log -n 10</code> |
| `nanobot-oneline` | <code>cd /inputs/nanobot &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/nanobot &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/nanobot &amp;&amp; rtk git log --oneline -n 40</code> |
| `pulsar-ten` | <code>cd /inputs/pulsar &amp;&amp; git log -n 10</code> | <code>cd /inputs/pulsar &amp;&amp; git log -n 10 --format="%h %an %as%n%B"</code> | <code>cd /inputs/pulsar &amp;&amp; rtk git log -n 10</code> |
| `pulsar-oneline` | <code>cd /inputs/pulsar &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/pulsar &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/pulsar &amp;&amp; rtk git log --oneline -n 40</code> |
| `pulsar-stat` | <code>cd /inputs/pulsar &amp;&amp; git log --stat -n 5</code> | <code>cd /inputs/pulsar &amp;&amp; git log -n 5 --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/pulsar &amp;&amp; rtk git log --stat -n 5</code> |
| `vinext-ten` | <code>cd /inputs/vinext &amp;&amp; git log -n 10</code> | <code>cd /inputs/vinext &amp;&amp; git log -n 10 --format="%h %an %as%n%B"</code> | <code>cd /inputs/vinext &amp;&amp; rtk git log -n 10</code> |
| `vinext-oneline` | <code>cd /inputs/vinext &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/vinext &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/vinext &amp;&amp; rtk git log --oneline -n 40</code> |
| `vinext-stat` | <code>cd /inputs/vinext &amp;&amp; git log --stat -n 5</code> | <code>cd /inputs/vinext &amp;&amp; git log -n 5 --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/vinext &amp;&amp; rtk git log --stat -n 5</code> |
| `lisette-ten` | <code>cd /inputs/lisette &amp;&amp; git log -n 10</code> | <code>cd /inputs/lisette &amp;&amp; git log -n 10 --format="%h %an %as%n%B"</code> | <code>cd /inputs/lisette &amp;&amp; rtk git log -n 10</code> |
| `lisette-oneline` | <code>cd /inputs/lisette &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/lisette &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/lisette &amp;&amp; rtk git log --oneline -n 40</code> |
| `kestra-ten` | <code>cd /inputs/kestra &amp;&amp; git log -n 10</code> | <code>cd /inputs/kestra &amp;&amp; git log -n 10 --format="%h %an %as%n%B"</code> | <code>cd /inputs/kestra &amp;&amp; rtk git log -n 10</code> |
| `kestra-oneline` | <code>cd /inputs/kestra &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/kestra &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/kestra &amp;&amp; rtk git log --oneline -n 40</code> |
| `kestra-stat` | <code>cd /inputs/kestra &amp;&amp; git log --stat -n 5</code> | <code>cd /inputs/kestra &amp;&amp; git log -n 5 --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/kestra &amp;&amp; rtk git log --stat -n 5</code> |
| `langchain4j-oneline` | <code>cd /inputs/langchain4j &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/langchain4j &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk git log --oneline -n 40</code> |
| `marimo-oneline` | <code>cd /inputs/marimo &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/marimo &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/marimo &amp;&amp; rtk git log --oneline -n 40</code> |
| `marimo-stat` | <code>cd /inputs/marimo &amp;&amp; git log --stat -n 5</code> | <code>cd /inputs/marimo &amp;&amp; git log -n 5 --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/marimo &amp;&amp; rtk git log --stat -n 5</code> |
| `cliprintingpress-ten` | <code>cd /inputs/cliprintingpress &amp;&amp; git log -n 10</code> | <code>cd /inputs/cliprintingpress &amp;&amp; git log -n 10 --format="%h %an %as%n%B"</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk git log -n 10</code> |
| `cliprintingpress-oneline` | <code>cd /inputs/cliprintingpress &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/cliprintingpress &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk git log --oneline -n 40</code> |
| `cliprintingpress-stat` | <code>cd /inputs/cliprintingpress &amp;&amp; git log --stat -n 5</code> | <code>cd /inputs/cliprintingpress &amp;&amp; git log -n 5 --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk git log --stat -n 5</code> |
| `coral-oneline` | <code>cd /inputs/coral &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/coral &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/coral &amp;&amp; rtk git log --oneline -n 40</code> |
| `coral-stat` | <code>cd /inputs/coral &amp;&amp; git log --stat -n 5</code> | <code>cd /inputs/coral &amp;&amp; git log -n 5 --numstat --format="%h %an %as%n%B"</code> | <code>cd /inputs/coral &amp;&amp; rtk git log --stat -n 5</code> |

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
