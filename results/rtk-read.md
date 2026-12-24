# rtk 1.4.0 on cat, in 13 projects

**The idea.** Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.

**Question.** Does rtk make cat shorter in most projects, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | The three source files per project that most of its last 40 commits changed, of 1,500 to 30,000 characters. The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript. A 14th, stablyai/orca, is left out because its history has 5.8 GB. |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. The facts are the lines of text from 12 characters on |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | One command output at a time, in 13 projects. It does not measure what an agent does when information is missing. The outputs of one project count as one piece of evidence. When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden. A path may stand in the output as a folder and a name below it. Version tested: rtk 1.4.0, with its default settings. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 9,474 of 9,474 (100.0%) | 149,103 | the reference | 147,377 | the reference | 647,507 | the reference |
| expert-flags | information still visible: 9,474 of 9,474 (100.0%) | 149,103 | 0.0% (0.0% to 0.0%) | 147,377 | 0.0% (0.0% to 0.0%) | 647,507 | 0.0% (0.0% to 0.0%) |
| rtk | information still visible: 9,474 of 9,474 (100.0%) | 149,103 | 0.0% (0.0% to 0.0%) | 147,377 | 0.0% (0.0% to 0.0%) | 647,507 | 0.0% (0.0% to 0.0%) |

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

**Thesis.** rtk makes cat shorter without hiding information.

**Verdict: no change.**

**Quality first**

- information still visible: 9,474 of 9,474 (100.0%), against 9,474 of 9,474 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically 0.0%; 95% interval: 0.0% to 0.0%
- same exit code as the original in 39 of 39

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 13 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 13 of 39 items changed by less than that; the median change is 0.0%
- tokens_cl100k: 0.0% (0.0% to 0.0%), no change
- bytes: 0.0% (0.0% to 0.0%), no change

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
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

- information still visible: 9,474 of 9,474 (100.0%), against 9,474 of 9,474 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically 0.0%; 95% interval: 0.0% to 0.0%
- same exit code as the original in 39 of 39

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 13 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 13 of 39 items changed by less than that; the median change is 0.0%
- tokens_cl100k: 0.0% (0.0% to 0.0%), no change
- bytes: 0.0% (0.0% to 0.0%), no change

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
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

- information still visible: 9,474 of 9,474 (100.0%), against 9,474 of 9,474 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically 0.0%; 95% interval: 0.0% to 0.0%
- same exit code as the original in 39 of 39

**Evidence against it, or that weakens it**

- better in 0 items, worse in 0, equal in 13 (a change of less than 1% counts as equal); a fair coin would split 0 items at least this unevenly with probability 1.0000
- 13 of 39 items changed by less than that; the median change is 0.0%
- tokens_cl100k: 0.0% (0.0% to 0.0%), no change
- bytes: 0.0% (0.0% to 0.0%), no change

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 13 of 13 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 over every combination, which agrees
- count tokens with a second counter: no change
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -1.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 9,474 of 9,474 (100.0%) | 9,474 of 9,474 (100.0%) | 0.0 points, everything counted | 0 / 0 / 9,474 | everything counted | **held** |
| expert-flags vs raw | information still visible | 9,474 of 9,474 (100.0%) | 9,474 of 9,474 (100.0%) | 0.0 points, everything counted | 0 / 0 / 9,474 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 9,474 of 9,474 (100.0%) | 9,474 of 9,474 (100.0%) | 0.0 points, everything counted | 0 / 0 / 9,474 | everything counted | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 149,103 | 149,103 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| rtk vs raw | tokens_cl100k | 147,377 | 147,377 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| rtk vs raw | bytes | 647,507 | 647,507 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| expert-flags vs raw | tokens | 149,103 | 149,103 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| expert-flags vs raw | tokens_cl100k | 147,377 | 147,377 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| expert-flags vs raw | bytes | 647,507 | 647,507 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| rtk vs expert-flags | tokens | 149,103 | 149,103 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| rtk vs expert-flags | tokens_cl100k | 147,377 | 147,377 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |
| rtk vs expert-flags | bytes | 647,507 | 647,507 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 13 | 1.0000 | 0 | no change |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `floci-file-1` | [2,961](evidence/rtk-read/floci-file-1.raw.txt) | [2,961](evidence/rtk-read/floci-file-1.expert-flags.txt) | [2,961](evidence/rtk-read/floci-file-1.rtk.txt) | 181 of 181 | 181 of 181 | 181 of 181 |
| `floci-file-2` | [2,521](evidence/rtk-read/floci-file-2.raw.txt) | [2,521](evidence/rtk-read/floci-file-2.expert-flags.txt) | [2,521](evidence/rtk-read/floci-file-2.rtk.txt) | 188 of 188 | 188 of 188 | 188 of 188 |
| `floci-file-3` | [2,848](evidence/rtk-read/floci-file-3.raw.txt) | [2,848](evidence/rtk-read/floci-file-3.expert-flags.txt) | [2,848](evidence/rtk-read/floci-file-3.rtk.txt) | 190 of 190 | 190 of 190 | 190 of 190 |
| `vize-file-1` | [3,301](evidence/rtk-read/vize-file-1.raw.txt) | [3,301](evidence/rtk-read/vize-file-1.expert-flags.txt) | [3,301](evidence/rtk-read/vize-file-1.rtk.txt) | 139 of 139 | 139 of 139 | 139 of 139 |
| `vize-file-2` | [4,425](evidence/rtk-read/vize-file-2.raw.txt) | [4,425](evidence/rtk-read/vize-file-2.expert-flags.txt) | [4,425](evidence/rtk-read/vize-file-2.rtk.txt) | 357 of 357 | 357 of 357 | 357 of 357 |
| `vize-file-3` | [4,221](evidence/rtk-read/vize-file-3.raw.txt) | [4,221](evidence/rtk-read/vize-file-3.expert-flags.txt) | [4,221](evidence/rtk-read/vize-file-3.rtk.txt) | 245 of 245 | 245 of 245 | 245 of 245 |
| `fallow-file-1` | [6,875](evidence/rtk-read/fallow-file-1.raw.txt) | [6,875](evidence/rtk-read/fallow-file-1.expert-flags.txt) | [6,875](evidence/rtk-read/fallow-file-1.rtk.txt) | 448 of 448 | 448 of 448 | 448 of 448 |
| `fallow-file-2` | [7,181](evidence/rtk-read/fallow-file-2.raw.txt) | [7,181](evidence/rtk-read/fallow-file-2.expert-flags.txt) | [7,181](evidence/rtk-read/fallow-file-2.rtk.txt) | 515 of 515 | 515 of 515 | 515 of 515 |
| `fallow-file-3` | [5,641](evidence/rtk-read/fallow-file-3.raw.txt) | [5,641](evidence/rtk-read/fallow-file-3.expert-flags.txt) | [5,641](evidence/rtk-read/fallow-file-3.rtk.txt) | 392 of 392 | 392 of 392 | 392 of 392 |
| `arcadedb-file-1` | 5,493 | 5,493 | 5,493 | 287 of 287 | 287 of 287 | 287 of 287 |
| `arcadedb-file-2` | [3,151](evidence/rtk-read/arcadedb-file-2.raw.txt) | [3,151](evidence/rtk-read/arcadedb-file-2.expert-flags.txt) | [3,151](evidence/rtk-read/arcadedb-file-2.rtk.txt) | 178 of 178 | 178 of 178 | 178 of 178 |
| `arcadedb-file-3` | [2,686](evidence/rtk-read/arcadedb-file-3.raw.txt) | [2,686](evidence/rtk-read/arcadedb-file-3.expert-flags.txt) | [2,686](evidence/rtk-read/arcadedb-file-3.rtk.txt) | 145 of 145 | 145 of 145 | 145 of 145 |
| `nanobot-file-1` | [3,904](evidence/rtk-read/nanobot-file-1.raw.txt) | [3,904](evidence/rtk-read/nanobot-file-1.expert-flags.txt) | [3,904](evidence/rtk-read/nanobot-file-1.rtk.txt) | 160 of 160 | 160 of 160 | 160 of 160 |
| `nanobot-file-2` | [1,127](evidence/rtk-read/nanobot-file-2.raw.txt) | [1,127](evidence/rtk-read/nanobot-file-2.expert-flags.txt) | [1,127](evidence/rtk-read/nanobot-file-2.rtk.txt) | 38 of 38 | 38 of 38 | 38 of 38 |
| `nanobot-file-3` | [3,833](evidence/rtk-read/nanobot-file-3.raw.txt) | [3,833](evidence/rtk-read/nanobot-file-3.expert-flags.txt) | [3,833](evidence/rtk-read/nanobot-file-3.rtk.txt) | 183 of 183 | 183 of 183 | 183 of 183 |
| `pulsar-file-1` | [5,638](evidence/rtk-read/pulsar-file-1.raw.txt) | [5,638](evidence/rtk-read/pulsar-file-1.expert-flags.txt) | [5,638](evidence/rtk-read/pulsar-file-1.rtk.txt) | 337 of 337 | 337 of 337 | 337 of 337 |
| `pulsar-file-2` | [5,052](evidence/rtk-read/pulsar-file-2.raw.txt) | [5,052](evidence/rtk-read/pulsar-file-2.expert-flags.txt) | [5,052](evidence/rtk-read/pulsar-file-2.rtk.txt) | 362 of 362 | 362 of 362 | 362 of 362 |
| `pulsar-file-3` | [5,302](evidence/rtk-read/pulsar-file-3.raw.txt) | [5,302](evidence/rtk-read/pulsar-file-3.expert-flags.txt) | [5,302](evidence/rtk-read/pulsar-file-3.rtk.txt) | 330 of 330 | 330 of 330 | 330 of 330 |
| `vinext-file-1` | [3,070](evidence/rtk-read/vinext-file-1.raw.txt) | [3,070](evidence/rtk-read/vinext-file-1.expert-flags.txt) | [3,070](evidence/rtk-read/vinext-file-1.rtk.txt) | 188 of 188 | 188 of 188 | 188 of 188 |
| `vinext-file-2` | [5,984](evidence/rtk-read/vinext-file-2.raw.txt) | [5,984](evidence/rtk-read/vinext-file-2.expert-flags.txt) | [5,984](evidence/rtk-read/vinext-file-2.rtk.txt) | 404 of 404 | 404 of 404 | 404 of 404 |
| `vinext-file-3` | [2,163](evidence/rtk-read/vinext-file-3.raw.txt) | [2,163](evidence/rtk-read/vinext-file-3.expert-flags.txt) | [2,163](evidence/rtk-read/vinext-file-3.rtk.txt) | 158 of 158 | 158 of 158 | 158 of 158 |
| `lisette-file-1` | [6,794](evidence/rtk-read/lisette-file-1.raw.txt) | [6,794](evidence/rtk-read/lisette-file-1.expert-flags.txt) | [6,794](evidence/rtk-read/lisette-file-1.rtk.txt) | 429 of 429 | 429 of 429 | 429 of 429 |
| `lisette-file-2` | [3,191](evidence/rtk-read/lisette-file-2.raw.txt) | [3,191](evidence/rtk-read/lisette-file-2.expert-flags.txt) | [3,191](evidence/rtk-read/lisette-file-2.rtk.txt) | 223 of 223 | 223 of 223 | 223 of 223 |
| `lisette-file-3` | [4,454](evidence/rtk-read/lisette-file-3.raw.txt) | [4,454](evidence/rtk-read/lisette-file-3.expert-flags.txt) | [4,454](evidence/rtk-read/lisette-file-3.rtk.txt) | 310 of 310 | 310 of 310 | 310 of 310 |
| `kestra-file-1` | [4,863](evidence/rtk-read/kestra-file-1.raw.txt) | [4,863](evidence/rtk-read/kestra-file-1.expert-flags.txt) | [4,863](evidence/rtk-read/kestra-file-1.rtk.txt) | 309 of 309 | 309 of 309 | 309 of 309 |
| `kestra-file-2` | [4,719](evidence/rtk-read/kestra-file-2.raw.txt) | [4,719](evidence/rtk-read/kestra-file-2.expert-flags.txt) | [4,719](evidence/rtk-read/kestra-file-2.rtk.txt) | 272 of 272 | 272 of 272 | 272 of 272 |
| `kestra-file-3` | [4,443](evidence/rtk-read/kestra-file-3.raw.txt) | [4,443](evidence/rtk-read/kestra-file-3.expert-flags.txt) | [4,443](evidence/rtk-read/kestra-file-3.rtk.txt) | 217 of 217 | 217 of 217 | 217 of 217 |
| `langchain4j-file-1` | [2,114](evidence/rtk-read/langchain4j-file-1.raw.txt) | [2,114](evidence/rtk-read/langchain4j-file-1.expert-flags.txt) | [2,114](evidence/rtk-read/langchain4j-file-1.rtk.txt) | 149 of 149 | 149 of 149 | 149 of 149 |
| `langchain4j-file-2` | [2,373](evidence/rtk-read/langchain4j-file-2.raw.txt) | [2,373](evidence/rtk-read/langchain4j-file-2.expert-flags.txt) | [2,373](evidence/rtk-read/langchain4j-file-2.rtk.txt) | 167 of 167 | 167 of 167 | 167 of 167 |
| `langchain4j-file-3` | [1,919](evidence/rtk-read/langchain4j-file-3.raw.txt) | [1,919](evidence/rtk-read/langchain4j-file-3.expert-flags.txt) | [1,919](evidence/rtk-read/langchain4j-file-3.rtk.txt) | 105 of 105 | 105 of 105 | 105 of 105 |
| `marimo-file-1` | [3,189](evidence/rtk-read/marimo-file-1.raw.txt) | [3,189](evidence/rtk-read/marimo-file-1.expert-flags.txt) | [3,189](evidence/rtk-read/marimo-file-1.rtk.txt) | 254 of 254 | 254 of 254 | 254 of 254 |
| `marimo-file-2` | [2,279](evidence/rtk-read/marimo-file-2.raw.txt) | [2,279](evidence/rtk-read/marimo-file-2.expert-flags.txt) | [2,279](evidence/rtk-read/marimo-file-2.rtk.txt) | 206 of 206 | 206 of 206 | 206 of 206 |
| `marimo-file-3` | [3,304](evidence/rtk-read/marimo-file-3.raw.txt) | [3,304](evidence/rtk-read/marimo-file-3.expert-flags.txt) | [3,304](evidence/rtk-read/marimo-file-3.rtk.txt) | 261 of 261 | 261 of 261 | 261 of 261 |
| `cliprintingpress-file-1` | [429](evidence/rtk-read/cliprintingpress-file-1.raw.txt) | [429](evidence/rtk-read/cliprintingpress-file-1.expert-flags.txt) | [429](evidence/rtk-read/cliprintingpress-file-1.rtk.txt) | 29 of 29 | 29 of 29 | 29 of 29 |
| `cliprintingpress-file-2` | [6,065](evidence/rtk-read/cliprintingpress-file-2.raw.txt) | [6,065](evidence/rtk-read/cliprintingpress-file-2.expert-flags.txt) | [6,065](evidence/rtk-read/cliprintingpress-file-2.rtk.txt) | 413 of 413 | 413 of 413 | 413 of 413 |
| `cliprintingpress-file-3` | [3,331](evidence/rtk-read/cliprintingpress-file-3.raw.txt) | [3,331](evidence/rtk-read/cliprintingpress-file-3.expert-flags.txt) | [3,331](evidence/rtk-read/cliprintingpress-file-3.rtk.txt) | 193 of 193 | 193 of 193 | 193 of 193 |
| `coral-file-1` | [6,974](evidence/rtk-read/coral-file-1.raw.txt) | [6,974](evidence/rtk-read/coral-file-1.expert-flags.txt) | [6,974](evidence/rtk-read/coral-file-1.rtk.txt) | 432 of 432 | 432 of 432 | 432 of 432 |
| `coral-file-2` | [534](evidence/rtk-read/coral-file-2.raw.txt) | [534](evidence/rtk-read/coral-file-2.expert-flags.txt) | [534](evidence/rtk-read/coral-file-2.rtk.txt) | 29 of 29 | 29 of 29 | 29 of 29 |
| `coral-file-3` | [751](evidence/rtk-read/coral-file-3.raw.txt) | [751](evidence/rtk-read/coral-file-3.expert-flags.txt) | [751](evidence/rtk-read/coral-file-3.rtk.txt) | 51 of 51 | 51 of 51 | 51 of 51 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run rtk-read` writes it to `.cache/withheld/rtk-read/` on your computer.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `floci-file-1` | <code>cd /inputs/floci &amp;&amp; cat src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> | <code>cd /inputs/floci &amp;&amp; cat src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> | <code>cd /inputs/floci &amp;&amp; rtk read src/test/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLoginTest.java</code> |
| `floci-file-2` | <code>cd /inputs/floci &amp;&amp; cat src/main/java/io/floci/aws/services/mwaa/MwaaIdentityCenter.java</code> | <code>cd /inputs/floci &amp;&amp; cat src/main/java/io/floci/aws/services/mwaa/MwaaIdentityCenter.java</code> | <code>cd /inputs/floci &amp;&amp; rtk read src/main/java/io/floci/aws/services/mwaa/MwaaIdentityCenter.java</code> |
| `floci-file-3` | <code>cd /inputs/floci &amp;&amp; cat src/main/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLogin.java</code> | <code>cd /inputs/floci &amp;&amp; cat src/main/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLogin.java</code> | <code>cd /inputs/floci &amp;&amp; rtk read src/main/java/io/floci/aws/services/mwaa/proxy/IdentityCenterLogin.java</code> |
| `vize-file-1` | <code>cd /inputs/vize &amp;&amp; cat crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> | <code>cd /inputs/vize &amp;&amp; cat crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> | <code>cd /inputs/vize &amp;&amp; rtk read crates/vize_canon/src/batch/virtual_project/vue_codegen/javascript_syntax/tests.rs</code> |
| `vize-file-2` | <code>cd /inputs/vize &amp;&amp; cat crates/vize_canon/src/batch/virtual_project/build.rs</code> | <code>cd /inputs/vize &amp;&amp; cat crates/vize_canon/src/batch/virtual_project/build.rs</code> | <code>cd /inputs/vize &amp;&amp; rtk read crates/vize_canon/src/batch/virtual_project/build.rs</code> |
| `vize-file-3` | <code>cd /inputs/vize &amp;&amp; cat crates/vize_canon/src/batch/virtual_project/javascript_sfc.rs</code> | <code>cd /inputs/vize &amp;&amp; cat crates/vize_canon/src/batch/virtual_project/javascript_sfc.rs</code> | <code>cd /inputs/vize &amp;&amp; rtk read crates/vize_canon/src/batch/virtual_project/javascript_sfc.rs</code> |
| `fallow-file-1` | <code>cd /inputs/fallow &amp;&amp; cat crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; cat crates/cli/src/migrate/v4_support.rs</code> | <code>cd /inputs/fallow &amp;&amp; rtk read crates/cli/src/migrate/v4_support.rs</code> |
| `fallow-file-2` | <code>cd /inputs/fallow &amp;&amp; cat crates/cli/src/migrate/v4/mod.rs</code> | <code>cd /inputs/fallow &amp;&amp; cat crates/cli/src/migrate/v4/mod.rs</code> | <code>cd /inputs/fallow &amp;&amp; rtk read crates/cli/src/migrate/v4/mod.rs</code> |
| `fallow-file-3` | <code>cd /inputs/fallow &amp;&amp; cat crates/extract/src/cache/types.rs</code> | <code>cd /inputs/fallow &amp;&amp; cat crates/extract/src/cache/types.rs</code> | <code>cd /inputs/fallow &amp;&amp; rtk read crates/extract/src/cache/types.rs</code> |
| `arcadedb-file-1` | <code>cd /inputs/arcadedb &amp;&amp; cat engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; cat engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk read engine/src/main/java/com/arcadedb/engine/PaginatedComponent.java</code> |
| `arcadedb-file-2` | <code>cd /inputs/arcadedb &amp;&amp; cat engine/src/test/java/com/arcadedb/index/vector/VectorGraphBuildPhasesTest.java</code> | <code>cd /inputs/arcadedb &amp;&amp; cat engine/src/test/java/com/arcadedb/index/vector/VectorGraphBuildPhasesTest.java</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk read engine/src/test/java/com/arcadedb/index/vector/VectorGraphBuildPhasesTest.java</code> |
| `arcadedb-file-3` | <code>cd /inputs/arcadedb &amp;&amp; cat engine/src/test/java/com/arcadedb/index/vector/VectorGraphHeapReleaseTest.java</code> | <code>cd /inputs/arcadedb &amp;&amp; cat engine/src/test/java/com/arcadedb/index/vector/VectorGraphHeapReleaseTest.java</code> | <code>cd /inputs/arcadedb &amp;&amp; rtk read engine/src/test/java/com/arcadedb/index/vector/VectorGraphHeapReleaseTest.java</code> |
| `nanobot-file-1` | <code>cd /inputs/nanobot &amp;&amp; cat webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; cat webui/browser/gallery-language.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; rtk read webui/browser/gallery-language.spec.ts</code> |
| `nanobot-file-2` | <code>cd /inputs/nanobot &amp;&amp; cat packages/client-events/turn-failure.ts</code> | <code>cd /inputs/nanobot &amp;&amp; cat packages/client-events/turn-failure.ts</code> | <code>cd /inputs/nanobot &amp;&amp; rtk read packages/client-events/turn-failure.ts</code> |
| `nanobot-file-3` | <code>cd /inputs/nanobot &amp;&amp; cat webui/browser/context-graph.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; cat webui/browser/context-graph.spec.ts</code> | <code>cd /inputs/nanobot &amp;&amp; rtk read webui/browser/context-graph.spec.ts</code> |
| `pulsar-file-1` | <code>cd /inputs/pulsar &amp;&amp; cat pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; cat pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> | <code>cd /inputs/pulsar &amp;&amp; rtk read pulsar-functions/worker/src/test/java/org/apache/pulsar/functions/worker/rest/api/v3/FunctionApiV3ResourceTest.java</code> |
| `pulsar-file-2` | <code>cd /inputs/pulsar &amp;&amp; cat managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/OpAddEntry.java</code> | <code>cd /inputs/pulsar &amp;&amp; cat managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/OpAddEntry.java</code> | <code>cd /inputs/pulsar &amp;&amp; rtk read managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/OpAddEntry.java</code> |
| `pulsar-file-3` | <code>cd /inputs/pulsar &amp;&amp; cat managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/PositionRangeSet.java</code> | <code>cd /inputs/pulsar &amp;&amp; cat managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/PositionRangeSet.java</code> | <code>cd /inputs/pulsar &amp;&amp; rtk read managed-ledger/src/main/java/org/apache/bookkeeper/mledger/impl/PositionRangeSet.java</code> |
| `vinext-file-1` | <code>cd /inputs/vinext &amp;&amp; cat tests/image-route-source-worker.test.ts</code> | <code>cd /inputs/vinext &amp;&amp; cat tests/image-route-source-worker.test.ts</code> | <code>cd /inputs/vinext &amp;&amp; rtk read tests/image-route-source-worker.test.ts</code> |
| `vinext-file-2` | <code>cd /inputs/vinext &amp;&amp; cat packages/vinext/src/server/app-fallback-renderer.ts</code> | <code>cd /inputs/vinext &amp;&amp; cat packages/vinext/src/server/app-fallback-renderer.ts</code> | <code>cd /inputs/vinext &amp;&amp; rtk read packages/vinext/src/server/app-fallback-renderer.ts</code> |
| `vinext-file-3` | <code>cd /inputs/vinext &amp;&amp; cat packages/vinext/src/server/app-prerender-endpoints.ts</code> | <code>cd /inputs/vinext &amp;&amp; cat packages/vinext/src/server/app-prerender-endpoints.ts</code> | <code>cd /inputs/vinext &amp;&amp; rtk read packages/vinext/src/server/app-prerender-endpoints.ts</code> |
| `lisette-file-1` | <code>cd /inputs/lisette &amp;&amp; cat crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; cat crates/emit/src/lookup/facts/emit_facts.rs</code> | <code>cd /inputs/lisette &amp;&amp; rtk read crates/emit/src/lookup/facts/emit_facts.rs</code> |
| `lisette-file-2` | <code>cd /inputs/lisette &amp;&amp; cat crates/emit/src/target/names/go_name.rs</code> | <code>cd /inputs/lisette &amp;&amp; cat crates/emit/src/target/names/go_name.rs</code> | <code>cd /inputs/lisette &amp;&amp; rtk read crates/emit/src/target/names/go_name.rs</code> |
| `lisette-file-3` | <code>cd /inputs/lisette &amp;&amp; cat crates/emit/src/lookup/facts/queries.rs</code> | <code>cd /inputs/lisette &amp;&amp; cat crates/emit/src/lookup/facts/queries.rs</code> | <code>cd /inputs/lisette &amp;&amp; rtk read crates/emit/src/lookup/facts/queries.rs</code> |
| `kestra-file-1` | <code>cd /inputs/kestra &amp;&amp; cat core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; cat core/src/main/java/io/kestra/core/storages/StorageContext.java</code> | <code>cd /inputs/kestra &amp;&amp; rtk read core/src/main/java/io/kestra/core/storages/StorageContext.java</code> |
| `kestra-file-2` | <code>cd /inputs/kestra &amp;&amp; cat core/src/main/java/io/kestra/core/storages/InternalStorage.java</code> | <code>cd /inputs/kestra &amp;&amp; cat core/src/main/java/io/kestra/core/storages/InternalStorage.java</code> | <code>cd /inputs/kestra &amp;&amp; rtk read core/src/main/java/io/kestra/core/storages/InternalStorage.java</code> |
| `kestra-file-3` | <code>cd /inputs/kestra &amp;&amp; cat core/src/test/java/io/kestra/core/storages/InternalStorageTest.java</code> | <code>cd /inputs/kestra &amp;&amp; cat core/src/test/java/io/kestra/core/storages/InternalStorageTest.java</code> | <code>cd /inputs/kestra &amp;&amp; rtk read core/src/test/java/io/kestra/core/storages/InternalStorageTest.java</code> |
| `langchain4j-file-1` | <code>cd /inputs/langchain4j &amp;&amp; cat langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; cat langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk read langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/bdi/BDIPlanner.java</code> |
| `langchain4j-file-2` | <code>cd /inputs/langchain4j &amp;&amp; cat langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/blackboard/BlackboardPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; cat langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/blackboard/BlackboardPlanner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk read langchain4j-agentic-patterns/src/main/java/dev/langchain4j/agentic/patterns/blackboard/BlackboardPlanner.java</code> |
| `langchain4j-file-3` | <code>cd /inputs/langchain4j &amp;&amp; cat langchain4j-agentic/src/main/java/dev/langchain4j/agentic/planner/Planner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; cat langchain4j-agentic/src/main/java/dev/langchain4j/agentic/planner/Planner.java</code> | <code>cd /inputs/langchain4j &amp;&amp; rtk read langchain4j-agentic/src/main/java/dev/langchain4j/agentic/planner/Planner.java</code> |
| `marimo-file-1` | <code>cd /inputs/marimo &amp;&amp; cat marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; cat marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> | <code>cd /inputs/marimo &amp;&amp; rtk read marimo/_plugins/ui/_impl/dataframes/transforms/types.py</code> |
| `marimo-file-2` | <code>cd /inputs/marimo &amp;&amp; cat marimo/_loggers.py</code> | <code>cd /inputs/marimo &amp;&amp; cat marimo/_loggers.py</code> | <code>cd /inputs/marimo &amp;&amp; rtk read marimo/_loggers.py</code> |
| `marimo-file-3` | <code>cd /inputs/marimo &amp;&amp; cat marimo/_plugins/ui/_impl/charts/altair_transformer.py</code> | <code>cd /inputs/marimo &amp;&amp; cat marimo/_plugins/ui/_impl/charts/altair_transformer.py</code> | <code>cd /inputs/marimo &amp;&amp; rtk read marimo/_plugins/ui/_impl/charts/altair_transformer.py</code> |
| `cliprintingpress-file-1` | <code>cd /inputs/cliprintingpress &amp;&amp; cat internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; cat internal/version/version.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk read internal/version/version.go</code> |
| `cliprintingpress-file-2` | <code>cd /inputs/cliprintingpress &amp;&amp; cat testdata/golden/expected/generate-learn-disabled-api/learn-disabled-example/internal/cli/root.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; cat testdata/golden/expected/generate-learn-disabled-api/learn-disabled-example/internal/cli/root.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk read testdata/golden/expected/generate-learn-disabled-api/learn-disabled-example/internal/cli/root.go</code> |
| `cliprintingpress-file-3` | <code>cd /inputs/cliprintingpress &amp;&amp; cat internal/cli/release_test.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; cat internal/cli/release_test.go</code> | <code>cd /inputs/cliprintingpress &amp;&amp; rtk read internal/cli/release_test.go</code> |
| `coral-file-1` | <code>cd /inputs/coral &amp;&amp; cat apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; cat apps/reef/app/components/sidebar/sidebar.test.tsx</code> | <code>cd /inputs/coral &amp;&amp; rtk read apps/reef/app/components/sidebar/sidebar.test.tsx</code> |
| `coral-file-2` | <code>cd /inputs/coral &amp;&amp; cat apps/reef/app/lib/provider-recipes/client-config-hints.ts</code> | <code>cd /inputs/coral &amp;&amp; cat apps/reef/app/lib/provider-recipes/client-config-hints.ts</code> | <code>cd /inputs/coral &amp;&amp; rtk read apps/reef/app/lib/provider-recipes/client-config-hints.ts</code> |
| `coral-file-3` | <code>cd /inputs/coral &amp;&amp; cat apps/reef/app/components/settings/settings-nav.test.ts</code> | <code>cd /inputs/coral &amp;&amp; cat apps/reef/app/components/settings/settings-nav.test.ts</code> | <code>cd /inputs/coral &amp;&amp; rtk read apps/reef/app/components/settings/settings-nav.test.ts</code> |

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
