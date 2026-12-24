# rtk 1.4.0 on git status, in 13 projects

**The idea.** Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.

**Question.** Does rtk make git status shorter in most projects, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | One command per project: git status after the index went back 5 commits, so that all files of these commits are changed. One hint of git is off on every side, because it appears only when the computer is slow. The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript. A 14th, stablyai/orca, is left out because its history has 5.8 GB. |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. The facts are the names of the files with their full path |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One command output at a time, in 13 projects. It does not measure what an agent does when information is missing. The outputs of one project count as one piece of evidence. When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden. A path may stand in the output as a folder and a name below it. Left out because the output is empty or longer than 30,000 characters: nanobot-changed, lisette-changed. Version tested: rtk 1.4.0, with its default settings. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 511 of 511 (100.0%) | 9,280 | the reference | 9,226 | the reference | 35,398 | the reference |
| expert-flags | information still visible: 511 of 511 (100.0%) | 7,167 | -29.7% (-48.6% to -22.3%) | 7,118 | -29.6% (-47.3% to -22.3%) | 27,782 | -28.8% (-52.8% to -20.9%) |
| rtk | information still visible: 511 of 511 (100.0%) | 7,167 | -29.7% (-48.6% to -22.3%) | 7,118 | -29.6% (-47.3% to -22.3%) | 27,771 | -28.9% (-53.0% to -20.9%) |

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

**Thesis.** rtk makes git status shorter without hiding information.

**Verdict: shorter output in most examples, and quality held.**

**Quality first**

- information still visible: 511 of 511 (100.0%), against 511 of 511 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -29.7%; 95% interval: -48.6% to -22.3%
- better in 11 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.0010
- same exit code as the original in 11 of 11
- tokens_cl100k: -29.6% (-47.3% to -22.3%), shorter output
- bytes: -28.9% (-53.0% to -20.9%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 11 of 11 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0029

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -22.3%).

**What this test could have seen on tokens:** a real change of -25.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same program make it shorter without hiding information.

**Verdict: shorter output in most examples, and quality held.**

**Quality first**

- information still visible: 511 of 511 (100.0%), against 511 of 511 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -29.7%; 95% interval: -48.6% to -22.3%
- better in 11 items, worse in 0, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.0010
- same exit code as the original in 11 of 11
- tokens_cl100k: -29.6% (-47.3% to -22.3%), shorter output
- bytes: -28.8% (-52.8% to -20.9%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 11 of 11 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0029

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -22.3%).

**What this test could have seen on tokens:** a real change of -25.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes it shorter than the flags an experienced developer already knows, without hiding information.

**Verdict: no change.**

**Quality first**

- information still visible: 511 of 511 (100.0%), against 511 of 511 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically 0.0%; 95% interval: 0.0% to 0.0%
- same exit code as the original in 11 of 11

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 11 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 11 of 11 items changed by less than that; the median change is 0.0%
- tokens_cl100k: 0.0% (0.0% to 0.0%), no change
- bytes: -0.1% (-0.6% to 0.0%), no change

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 11 of 11 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- count tokens with a second counter: no change
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -1.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 511 of 511 (100.0%) | 511 of 511 (100.0%) | 0.0 points, everything counted | 0 / 0 / 511 | everything counted | **held** |
| expert-flags vs raw | information still visible | 511 of 511 (100.0%) | 511 of 511 (100.0%) | 0.0 points, everything counted | 0 / 0 / 511 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 511 of 511 (100.0%) | 511 of 511 (100.0%) | 0.0 points, everything counted | 0 / 0 / 511 | everything counted | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 9,280 | 7,167 | -22.8% | -22.2% | -29.7% | -48.6% to -22.3% | 11 / 0 / 0 | 0.0010 | 0 | shorter output |
| rtk vs raw | tokens_cl100k | 9,226 | 7,118 | -22.8% | -22.6% | -29.6% | -47.3% to -22.3% | 11 / 0 / 0 | 0.0010 | 0 | shorter output |
| rtk vs raw | bytes | 35,398 | 27,771 | -21.5% | -22.0% | -28.9% | -53.0% to -20.9% | 11 / 0 / 0 | 0.0010 | 0 | shorter output |
| expert-flags vs raw | tokens | 9,280 | 7,167 | -22.8% | -22.2% | -29.7% | -48.6% to -22.3% | 11 / 0 / 0 | 0.0010 | 0 | shorter output |
| expert-flags vs raw | tokens_cl100k | 9,226 | 7,118 | -22.8% | -22.6% | -29.6% | -47.3% to -22.3% | 11 / 0 / 0 | 0.0010 | 0 | shorter output |
| expert-flags vs raw | bytes | 35,398 | 27,782 | -21.5% | -22.0% | -28.8% | -52.8% to -20.9% | 11 / 0 / 0 | 0.0010 | 0 | shorter output |
| rtk vs expert-flags | tokens | 7,167 | 7,167 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 11 | 1.0000 | 0 | no change |
| rtk vs expert-flags | tokens_cl100k | 7,118 | 7,118 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 11 | 1.0000 | 0 | no change |
| rtk vs expert-flags | bytes | 27,782 | 27,771 | 0.0% | 0.0% | -0.1% | -0.6% to 0.0% | 0 / 0 / 11 | 1.0000 | 0 | no change |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `floci-changed` | [972](evidence/rtk-git-status/floci-changed.raw.txt) | [792](evidence/rtk-git-status/floci-changed.expert-flags.txt) | [792](evidence/rtk-git-status/floci-changed.rtk.txt) | 50 of 50 | 50 of 50 | 50 of 50 |
| `vize-changed` | [194](evidence/rtk-git-status/vize-changed.raw.txt) | [111](evidence/rtk-git-status/vize-changed.expert-flags.txt) | [111](evidence/rtk-git-status/vize-changed.rtk.txt) | 8 of 8 | 8 of 8 | 8 of 8 |
| `fallow-changed` | [2,172](evidence/rtk-git-status/fallow-changed.raw.txt) | [1,696](evidence/rtk-git-status/fallow-changed.expert-flags.txt) | [1,696](evidence/rtk-git-status/fallow-changed.rtk.txt) | 132 of 132 | 132 of 132 | 132 of 132 |
| `arcadedb-changed` | [893](evidence/rtk-git-status/arcadedb-changed.raw.txt) | [724](evidence/rtk-git-status/arcadedb-changed.expert-flags.txt) | [724](evidence/rtk-git-status/arcadedb-changed.rtk.txt) | 34 of 34 | 34 of 34 | 34 of 34 |
| `pulsar-changed` | [470](evidence/rtk-git-status/pulsar-changed.raw.txt) | [338](evidence/rtk-git-status/pulsar-changed.expert-flags.txt) | [338](evidence/rtk-git-status/pulsar-changed.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `vinext-changed` | [1,259](evidence/rtk-git-status/vinext-changed.raw.txt) | [1,018](evidence/rtk-git-status/vinext-changed.expert-flags.txt) | [1,018](evidence/rtk-git-status/vinext-changed.rtk.txt) | 84 of 84 | 84 of 84 | 84 of 84 |
| `kestra-changed` | [1,026](evidence/rtk-git-status/kestra-changed.raw.txt) | [798](evidence/rtk-git-status/kestra-changed.expert-flags.txt) | [798](evidence/rtk-git-status/kestra-changed.rtk.txt) | 65 of 65 | 65 of 65 | 65 of 65 |
| `langchain4j-changed` | [128](evidence/rtk-git-status/langchain4j-changed.raw.txt) | [54](evidence/rtk-git-status/langchain4j-changed.expert-flags.txt) | [54](evidence/rtk-git-status/langchain4j-changed.rtk.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `marimo-changed` | 590 | 418 | 418 | 33 of 33 | 33 of 33 | 33 of 33 |
| `cliprintingpress-changed` | [1,275](evidence/rtk-git-status/cliprintingpress-changed.raw.txt) | [1,024](evidence/rtk-git-status/cliprintingpress-changed.expert-flags.txt) | [1,024](evidence/rtk-git-status/cliprintingpress-changed.rtk.txt) | 66 of 66 | 66 of 66 | 66 of 66 |
| `coral-changed` | [301](evidence/rtk-git-status/coral-changed.raw.txt) | [194](evidence/rtk-git-status/coral-changed.expert-flags.txt) | [194](evidence/rtk-git-status/coral-changed.rtk.txt) | 16 of 16 | 16 of 16 | 16 of 16 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run rtk-git-status` writes it to `.cache/withheld/rtk-git-status/` on your computer.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `floci-changed` | <code>cd /inputs/floci &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/floci &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/floci &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `vize-changed` | <code>cd /inputs/vize &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/vize &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/vize &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `fallow-changed` | <code>cd /inputs/fallow &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/fallow &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/fallow &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `arcadedb-changed` | <code>cd /inputs/arcadedb &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/arcadedb &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/arcadedb &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `pulsar-changed` | <code>cd /inputs/pulsar &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/pulsar &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/pulsar &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `vinext-changed` | <code>cd /inputs/vinext &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/vinext &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/vinext &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `kestra-changed` | <code>cd /inputs/kestra &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/kestra &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/kestra &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `langchain4j-changed` | <code>cd /inputs/langchain4j &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/langchain4j &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/langchain4j &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `marimo-changed` | <code>cd /inputs/marimo &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/marimo &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/marimo &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `cliprintingpress-changed` | <code>cd /inputs/cliprintingpress &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/cliprintingpress &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/cliprintingpress &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `coral-changed` | <code>cd /inputs/coral &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/coral &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/coral &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=advice.statusUoption GIT_CONFIG_VALUE_0=false &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| rtk | https://github.com/rtk-ai/rtk/releases/download/v1.4.0/rtk-oss-x86_64-unknown-linux-musl.tar.gz | `73a40ba6c7a1c4d2dc92f59976dfb043203e52d714d20efc906297a254a7a838` |
| floci | https://github.com/floci-io/floci | `163be71874451c1b8256ddac3168a5d17ea2ac8a` |
| vize | https://github.com/ubugeeei-prod/vize | `97dec9818e66723a4f67c2907227e5ad60c82c99` |
| fallow | https://github.com/fallow-rs/fallow | `3378684aca41d3248103fc624ccf29ab9953df48` |
| arcadedb | https://github.com/ArcadeData/arcadedb | `2c9b9485bdf098d10abb1f2b241dbbf7bba7ad83` |
| pulsar | https://github.com/apache/pulsar | `1f0c8f87df29fd209a7ab8494d6e2884656ddba3` |
| vinext | https://github.com/cloudflare/vinext | `43ad0ec4cf513237df5414415a33a5dd5f00dada` |
| kestra | https://github.com/kestra-io/kestra | `60d7f8611c806bc19fd9764e5bc91d8b210d7a81` |
| langchain4j | https://github.com/langchain4j/langchain4j | `98f6254ec5077df1ac3145b312fde06a7b855a01` |
| marimo | https://github.com/marimo-team/marimo | `ac497c139e89cf8eb579cba346959c21897da8f4` |
| cliprintingpress | https://github.com/mvanhorn/cli-printing-press | `75c60ce394d65f872367017ab4772e172390b635` |
| coral | https://github.com/withcoral/coral | `f03618d07aafc437efa4d74b0dd4f8a1e58930f9` |
