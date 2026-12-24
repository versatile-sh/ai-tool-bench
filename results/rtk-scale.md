# rtk 1.4.0 from a small to a large repository

**The idea.** Send the same ten commands to a small, a medium and a large repository, to see whether the effect holds when the work grows.

**Question.** Does the effect of rtk grow with the size of the repository, and what is left of it when the agent's host shortens long output itself?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | 10 commands of 9 kinds, each in Flask (small), Django (medium) and Kubernetes (large). They are the 9 kinds of repository command that agents ran most in 8,880 public sessions of coding agents (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md). Share of the sessions: grep 92%, git diff 91%, sed -n 82% and cat 75% (both read a file), ls 81%, find 76%, git status 63%, git log 31%, wc 27%, git show 16% |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. Each kind of fact is counted apart: commit ids, authors, commit messages, files, folders with their full path, places (the file and line number of a match), line counts, and lines of text. A message counts from 7 characters and a line of text from 12, because a shorter one could be found by chance. Dates are not compared, because every form writes them in its own way |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Ten commands of nine kinds on three repositories, so three examples of size and no more. The full output of a large repository is an upper bound, because many agent hosts shorten long output themselves. Two metrics model such a host: one keeps the first 30,000 characters, the other replaces a longer output with its first 2,000 characters and the path of a file. Both are simple models, not copies of a real host, and what an agent then reads from the file is not counted. When rtk shortens a listing it says how many entries it left out and prints a command that brings them back; here those entries count as hidden, and the second read is not counted. The README of rtk says that its hook does not touch the built-in Read, Grep and Glob tools of an agent. 12 of the 30 commands read, search or find files: an agent that uses its own tools for that gets nothing from rtk there. This is rtk 1.4.0, the latest stable release on 2026-12-23, with its default settings. A first run downloads about 57 MB (1 for Flask, 12 for Django, 44 for Kubernetes) and keeps two copies, about 830 MB on disk. The longest command is git status in Kubernetes: about 20 seconds and 400 MB of memory. Version tested: rtk 1.4.0, the newest release on 23 December 2026. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | tokens_after_host_cut | tokens_after_host_cut, typical change | tokens_after_preview | tokens_after_preview, typical change |
|---|---|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 43,875 of 43,875 (100.0%); information in the first 30,000 characters: 6,094 of 43,875 (13.9%); information in the preview: 1,984 of 43,875 (4.5%) | 823,654 | the reference | 814,060 | the reference | 89,565 | the reference | 24,246 | the reference |
| expert-flags | information still visible: 43,875 of 43,875 (100.0%); information in the first 30,000 characters: 6,202 of 43,875 (14.1%); information in the preview: 1,993 of 43,875 (4.5%) | 799,350 | -12.7% (-30.5% to -1.6%) | 789,757 | -13.0% (-31.2% to -1.7%) | 87,151 | -11.7% (-34.8% to -1.5%) | 22,417 | -11.7% (-34.1% to -1.4%) |
| rtk | information still visible: 8,703 of 43,875 (19.8%); information in the first 30,000 characters: 3,250 of 43,875 (7.4%); information in the preview: 2,445 of 43,875 (5.6%) | 162,163 | -62.1% (-95.3% to -25.1%) | 162,234 | -62.1% (-95.3% to -24.9%) | 49,486 | -48.2% (-87.7% to -16.7%) | 36,852 | -15.7% (-53.8% to +71.4%) |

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

**Thesis.** rtk makes command output smaller on repositories of any size without hiding information.

**Verdict: shorter output in most of the examples that changed (2 did not), but information is missing.**

**Quality first**

- information still visible: 8,703 of 43,875 (19.8%), against 43,875 of 43,875 (100.0%); difference -80.2 points, everything counted: worse
- information in the first 30,000 characters: 3,250 of 43,875 (7.4%), against 6,094 of 43,875 (13.9%); difference -6.5 points, everything counted: worse
- information in the preview: 2,445 of 43,875 (5.6%), against 1,984 of 43,875 (4.5%); difference +1.1 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -62.1%; 95% interval: -95.3% to -25.1%
- better in 7 items, worse in 0, equal in 2; a fair coin would split 7 items at least this unevenly with probability 0.0156
- same exit code as the original in 30 of 30
- tokens_cl100k: -62.1% (-95.3% to -24.9%), shorter output
- tokens_after_host_cut: -48.2% (-87.7% to -16.7%), shorter output after the cut of the host

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- quality, information in the first 30,000 characters: worse
- quality, information in the preview: worse
- tokens_after_preview: -15.7% (-53.8% to +71.4%), not proven

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0156 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0469

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -25.1%).

**What this test could have seen on tokens:** a real change of -91.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same programs make command output smaller on repositories of any size without hiding information.

**Verdict: saving not proven, but information is missing.**

**Quality first**

- information still visible: 43,875 of 43,875 (100.0%), against 43,875 of 43,875 (100.0%); difference 0.0 points, everything counted: held
- information in the first 30,000 characters: 6,202 of 43,875 (14.1%), against 6,094 of 43,875 (13.9%); difference +0.2 points, everything counted: worse
- information in the preview: 1,993 of 43,875 (4.5%), against 1,984 of 43,875 (4.5%); difference +0.1 points, everything counted: better

**Evidence for the thesis**

- quality, information still visible: held
- quality, information in the preview: better
- tokens: typically -12.7%; 95% interval: -30.5% to -1.6%
- better in 4 items, worse in 0, equal in 5; a fair coin would split 4 items at least this unevenly with probability 0.1250
- same exit code as the original in 30 of 30

**Evidence against it, or that weakens it**

- quality, information in the first 30,000 characters: worse
- tokens_cl100k: -13.0% (-31.2% to -1.7%), not proven
- tokens_after_host_cut: -11.7% (-34.8% to -1.5%), not proven
- tokens_after_preview: -11.7% (-34.1% to -1.4%), not proven

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.1250 over every combination, which agrees
- count tokens with a second counter: not proven
- ask all 3 questions of this test at once: the coin test becomes 0.2500

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -32.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes command output smaller than the flags an experienced developer already knows, on repositories of any size, without hiding information.

**Verdict: saving not proven, but information is missing.**

**Quality first**

- information still visible: 8,703 of 43,875 (19.8%), against 43,875 of 43,875 (100.0%); difference -80.2 points, everything counted: worse
- information in the first 30,000 characters: 3,250 of 43,875 (7.4%), against 6,202 of 43,875 (14.1%); difference -6.7 points, everything counted: worse
- information in the preview: 2,445 of 43,875 (5.6%), against 1,993 of 43,875 (4.5%); difference +1.0 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -56.6%; 95% interval: -93.9% to -10.0%
- better in 6 items, worse in 1, equal in 2; a fair coin would split 7 items at least this unevenly with probability 0.1250
- same exit code as the original in 30 of 30

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- quality, information in the first 30,000 characters: worse
- quality, information in the preview: worse
- tokens_cl100k: -56.5% (-93.9% to -9.7%), not proven
- tokens_after_host_cut: -41.3% (-88.1% to -2.4%), not proven
- tokens_after_preview: -4.6% (-52.0% to +83.0%), not proven

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 8 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0781 over every combination, which agrees
- count tokens with a second counter: not proven
- ask all 3 questions of this test at once: the coin test becomes 0.2500

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -92.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 43,875 of 43,875 (100.0%) | 8,703 of 43,875 (19.8%) | -80.2 points, everything counted | 0 / 35,172 / 8,703 | everything counted | **worse** |
| rtk vs raw | information in the first 30,000 characters | 6,094 of 43,875 (13.9%) | 3,250 of 43,875 (7.4%) | -6.5 points, everything counted | 13 / 2,857 / 41,005 | everything counted | **worse** |
| rtk vs raw | information in the preview | 1,984 of 43,875 (4.5%) | 2,445 of 43,875 (5.6%) | +1.1 points, everything counted | 1,310 / 849 / 41,716 | everything counted | **worse** |
| expert-flags vs raw | information still visible | 43,875 of 43,875 (100.0%) | 43,875 of 43,875 (100.0%) | 0.0 points, everything counted | 0 / 0 / 43,875 | everything counted | **held** |
| expert-flags vs raw | information in the first 30,000 characters | 6,094 of 43,875 (13.9%) | 6,202 of 43,875 (14.1%) | +0.2 points, everything counted | 109 / 1 / 43,765 | everything counted | **worse** |
| expert-flags vs raw | information in the preview | 1,984 of 43,875 (4.5%) | 1,993 of 43,875 (4.5%) | +0.1 points, everything counted | 9 / 0 / 43,866 | everything counted | **better** |
| rtk vs expert-flags | information still visible | 43,875 of 43,875 (100.0%) | 8,703 of 43,875 (19.8%) | -80.2 points, everything counted | 0 / 35,172 / 8,703 | everything counted | **worse** |
| rtk vs expert-flags | information in the first 30,000 characters | 6,202 of 43,875 (14.1%) | 3,250 of 43,875 (7.4%) | -6.7 points, everything counted | 14 / 2,966 / 40,895 | everything counted | **worse** |
| rtk vs expert-flags | information in the preview | 1,993 of 43,875 (4.5%) | 2,445 of 43,875 (5.6%) | +1.0 points, everything counted | 1,302 / 850 / 41,723 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 823,654 | 162,163 | -80.3% | -43.6% | -62.1% | -95.3% to -25.1% | 7 / 0 / 2 | 0.0156 | 0 | shorter output |
| rtk vs raw | tokens_cl100k | 814,060 | 162,234 | -80.1% | -44.4% | -62.1% | -95.3% to -24.9% | 7 / 0 / 2 | 0.0156 | 0 | shorter output |
| rtk vs raw | tokens_after_host_cut | 89,565 | 49,486 | -44.7% | -32.0% | -48.2% | -87.7% to -16.7% | 7 / 0 / 2 | 0.0156 | 0 | shorter output after the cut of the host |
| rtk vs raw | tokens_after_preview | 24,246 | 36,852 | +52.0% | -0.1% | -15.7% | -53.8% to +71.4% | 5 / 2 / 2 | 0.4531 | 0 | not proven |
| expert-flags vs raw | tokens | 823,654 | 799,350 | -3.0% | 0.0% | -12.7% | -30.5% to -1.6% | 4 / 0 / 5 | 0.1250 | 0 | not proven |
| expert-flags vs raw | tokens_cl100k | 814,060 | 789,757 | -3.0% | 0.0% | -13.0% | -31.2% to -1.7% | 4 / 0 / 5 | 0.1250 | 0 | not proven |
| expert-flags vs raw | tokens_after_host_cut | 89,565 | 87,151 | -2.7% | 0.0% | -11.7% | -34.8% to -1.5% | 4 / 0 / 5 | 0.1250 | 0 | not proven |
| expert-flags vs raw | tokens_after_preview | 24,246 | 22,417 | -7.5% | 0.0% | -11.7% | -34.1% to -1.4% | 4 / 0 / 5 | 0.1250 | 0 | not proven |
| rtk vs expert-flags | tokens | 799,350 | 162,163 | -79.7% | -15.3% | -56.6% | -93.9% to -10.0% | 6 / 1 / 2 | 0.1250 | 0 | not proven |
| rtk vs expert-flags | tokens_cl100k | 789,757 | 162,234 | -79.5% | -14.9% | -56.5% | -93.9% to -9.7% | 6 / 1 / 2 | 0.1250 | 0 | not proven |
| rtk vs expert-flags | tokens_after_host_cut | 87,151 | 49,486 | -43.2% | -3.4% | -41.3% | -88.1% to -2.4% | 6 / 1 / 2 | 0.1250 | 0 | not proven |
| rtk vs expert-flags | tokens_after_preview | 22,417 | 36,852 | +64.4% | 0.0% | -4.6% | -52.0% to +83.0% | 4 / 3 / 2 | 1.0000 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: rtk vs raw

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| small: flask | tokens | 10 | 9 | 17,118 | 10,100 | -41.0% | -29.6% | -55.5% to -7.4% | not proven | 872 of 1,392 (62.6%) |
| small: flask | tokens_cl100k | 10 | 9 | 16,970 | 10,035 | -40.9% | -29.2% | -54.3% to -7.5% | not proven | 872 of 1,392 (62.6%) |
| small: flask | tokens_after_host_cut | 10 | 9 | 15,600 | 10,100 | -35.3% | -28.9% | -59.2% to -7.4% | not proven | 872 of 1,392 (62.6%) |
| small: flask | tokens_after_preview | 10 | 9 | 8,100 | 10,100 | +24.7% | -17.4% | -49.2% to +29.7% | not proven | 872 of 1,392 (62.6%) |
| medium: django | tokens | 10 | 9 | 127,345 | 28,958 | -77.3% | -61.7% | -96.8% to -21.4% | shorter output | 2,228 of 9,310 (23.9%) |
| medium: django | tokens_cl100k | 10 | 9 | 126,474 | 28,603 | -77.4% | -62.0% | -97.0% to -21.4% | shorter output | 2,228 of 9,310 (23.9%) |
| medium: django | tokens_after_host_cut | 10 | 9 | 25,647 | 13,189 | -48.6% | -49.8% | -91.3% to -16.2% | shorter output after the cut of the host | 2,228 of 9,310 (23.9%) |
| medium: django | tokens_after_preview | 10 | 9 | 5,877 | 7,639 | +30.0% | -22.9% | -48.0% to +34.5% | not proven | 2,228 of 9,310 (23.9%) |
| large: kubernetes | tokens | 10 | 9 | 679,191 | 123,105 | -81.9% | -79.8% | -99.9% to -31.9% | shorter output | 5,603 of 33,173 (16.9%) |
| large: kubernetes | tokens_cl100k | 10 | 9 | 670,616 | 123,596 | -81.6% | -79.8% | -99.9% to -32.1% | shorter output | 5,603 of 33,173 (16.9%) |
| large: kubernetes | tokens_after_host_cut | 10 | 9 | 48,318 | 26,197 | -45.8% | -61.1% | -99.3% to -14.7% | shorter output after the cut of the host | 5,603 of 33,173 (16.9%) |
| large: kubernetes | tokens_after_preview | 10 | 9 | 10,269 | 19,113 | +86.1% | -6.1% | -75.0% to +232.7% | not proven | 5,603 of 33,173 (16.9%) |

## By group: expert-flags vs raw

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| small: flask | tokens | 10 | 9 | 17,118 | 16,280 | -4.9% | -14.3% | -35.9% to -2.1% | not proven | 1,392 of 1,392 (100.0%) |
| small: flask | tokens_cl100k | 10 | 9 | 16,970 | 16,129 | -5.0% | -14.6% | -37.0% to -2.2% | not proven | 1,392 of 1,392 (100.0%) |
| small: flask | tokens_after_host_cut | 10 | 9 | 15,600 | 14,762 | -5.4% | -14.3% | -35.9% to -2.1% | not proven | 1,392 of 1,392 (100.0%) |
| small: flask | tokens_after_preview | 10 | 9 | 8,100 | 7,262 | -10.3% | -14.3% | -35.9% to -2.1% | not proven | 1,392 of 1,392 (100.0%) |
| medium: django | tokens | 10 | 9 | 127,345 | 123,728 | -2.8% | -13.6% | -36.7% to -1.9% | not proven | 9,310 of 9,310 (100.0%) |
| medium: django | tokens_cl100k | 10 | 9 | 126,474 | 122,865 | -2.9% | -13.6% | -36.8% to -2.0% | not proven | 9,310 of 9,310 (100.0%) |
| medium: django | tokens_after_host_cut | 10 | 9 | 25,647 | 24,463 | -4.6% | -13.1% | -35.6% to -1.5% | not proven | 9,310 of 9,310 (100.0%) |
| medium: django | tokens_after_preview | 10 | 9 | 5,877 | 5,054 | -14.0% | -13.0% | -35.4% to -1.3% | not proven | 9,310 of 9,310 (100.0%) |
| large: kubernetes | tokens | 10 | 9 | 679,191 | 659,342 | -2.9% | -10.3% | -31.0% to -1.3% | not proven | 33,173 of 33,173 (100.0%) |
| large: kubernetes | tokens_cl100k | 10 | 9 | 670,616 | 650,763 | -3.0% | -10.6% | -32.3% to -1.3% | not proven | 33,173 of 33,173 (100.0%) |
| large: kubernetes | tokens_after_host_cut | 10 | 9 | 48,318 | 47,926 | -0.8% | -7.5% | -63.7% to +0.6% | not proven | 33,173 of 33,173 (100.0%) |
| large: kubernetes | tokens_after_preview | 10 | 9 | 10,269 | 10,101 | -1.6% | -7.7% | -70.9% to +0.2% | not proven | 33,173 of 33,173 (100.0%) |

## By group: rtk vs expert-flags

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| small: flask | tokens | 10 | 9 | 16,280 | 10,100 | -38.0% | -17.8% | -61.3% to +11.0% | not proven | 872 of 1,392 (62.6%) |
| small: flask | tokens_cl100k | 10 | 9 | 16,129 | 10,035 | -37.8% | -17.1% | -58.8% to +11.9% | not proven | 872 of 1,392 (62.6%) |
| small: flask | tokens_after_host_cut | 10 | 9 | 14,762 | 10,100 | -31.6% | -17.0% | -59.6% to +11.0% | not proven | 872 of 1,392 (62.6%) |
| small: flask | tokens_after_preview | 10 | 9 | 7,262 | 10,100 | +39.1% | -3.6% | -44.5% to +44.4% | not proven | 872 of 1,392 (62.6%) |
| medium: django | tokens | 10 | 9 | 123,728 | 28,958 | -76.6% | -55.7% | -96.9% to -5.4% | not proven | 2,228 of 9,310 (23.9%) |
| medium: django | tokens_cl100k | 10 | 9 | 122,865 | 28,603 | -76.7% | -55.9% | -97.1% to -5.3% | not proven | 2,228 of 9,310 (23.9%) |
| medium: django | tokens_after_host_cut | 10 | 9 | 24,463 | 13,189 | -46.1% | -42.2% | -93.3% to -0.4% | not proven | 2,228 of 9,310 (23.9%) |
| medium: django | tokens_after_preview | 10 | 9 | 5,054 | 7,639 | +51.1% | -11.4% | -46.7% to +39.7% | not proven | 2,228 of 9,310 (23.9%) |
| large: kubernetes | tokens | 10 | 9 | 659,342 | 123,105 | -81.3% | -77.5% | -100.0% to -20.8% | not proven | 5,603 of 33,173 (16.9%) |
| large: kubernetes | tokens_cl100k | 10 | 9 | 650,763 | 123,596 | -81.0% | -77.4% | -99.9% to -20.6% | not proven | 5,603 of 33,173 (16.9%) |
| large: kubernetes | tokens_after_host_cut | 10 | 9 | 47,926 | 26,197 | -45.3% | -57.9% | -99.3% to -5.9% | not proven | 5,603 of 33,173 (16.9%) |
| large: kubernetes | tokens_after_preview | 10 | 9 | 10,101 | 19,113 | +89.2% | +1.8% | -74.2% to +223.7% | not proven | 5,603 of 33,173 (16.9%) |

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `small-find` | [754](evidence/rtk-scale/small-find.raw.txt) | [671](evidence/rtk-scale/small-find.expert-flags.txt) | [233](evidence/rtk-scale/small-find.rtk.txt) | 85 of 85 | 85 of 85 | 51 of 85 |
| `small-list` | [117](evidence/rtk-scale/small-list.raw.txt) | [117](evidence/rtk-scale/small-list.expert-flags.txt) | [117](evidence/rtk-scale/small-list.rtk.txt) | 26 of 26 | 26 of 26 | 26 of 26 |
| `small-search-rare` | [26](evidence/rtk-scale/small-search-rare.raw.txt) | [26](evidence/rtk-scale/small-search-rare.expert-flags.txt) | [26](evidence/rtk-scale/small-search-rare.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `small-search-wide` | [9,561](evidence/rtk-scale/small-search-wide.raw.txt) | [9,561](evidence/rtk-scale/small-search-wide.expert-flags.txt) | [3,576](evidence/rtk-scale/small-search-wide.rtk.txt) | 838 of 838 | 838 of 838 | 352 of 838 |
| `small-read` | [3,328](evidence/rtk-scale/small-read.raw.txt) | [3,328](evidence/rtk-scale/small-read.expert-flags.txt) | [3,328](evidence/rtk-scale/small-read.rtk.txt) | 262 of 262 | 262 of 262 | 262 of 262 |
| `small-status` | [250](evidence/rtk-scale/small-status.raw.txt) | [140](evidence/rtk-scale/small-status.expert-flags.txt) | [140](evidence/rtk-scale/small-status.rtk.txt) | 17 of 17 | 17 of 17 | 17 of 17 |
| `small-log` | [290](evidence/rtk-scale/small-log.raw.txt) | [290](evidence/rtk-scale/small-log.expert-flags.txt) | [290](evidence/rtk-scale/small-log.rtk.txt) | 40 of 40 | 40 of 40 | 40 of 40 |
| `small-diff` | [2,483](evidence/rtk-scale/small-diff.raw.txt) | [1,879](evidence/rtk-scale/small-diff.expert-flags.txt) | [2,183](evidence/rtk-scale/small-diff.rtk.txt) | 81 of 81 | 81 of 81 | 81 of 81 |
| `small-show` | 121 | 80 | 121 | 4 of 4 | 4 of 4 | 4 of 4 |
| `small-count` | [188](evidence/rtk-scale/small-count.raw.txt) | [188](evidence/rtk-scale/small-count.expert-flags.txt) | [86](evidence/rtk-scale/small-count.rtk.txt) | 37 of 37 | 37 of 37 | 37 of 37 |
| `medium-find` | [30,601](evidence/rtk-scale/medium-find.raw.txt) | [27,783](evidence/rtk-scale/medium-find.expert-flags.txt) | [367](evidence/rtk-scale/medium-find.rtk.txt) | 1,711 of 1,711 | 1,711 of 1,711 | 32 of 1,711 |
| `medium-list` | [546](evidence/rtk-scale/medium-list.raw.txt) | [546](evidence/rtk-scale/medium-list.expert-flags.txt) | [185](evidence/rtk-scale/medium-list.rtk.txt) | 78 of 78 | 78 of 78 | 15 of 78 |
| `medium-search-rare` | [129](evidence/rtk-scale/medium-search-rare.raw.txt) | [129](evidence/rtk-scale/medium-search-rare.expert-flags.txt) | [129](evidence/rtk-scale/medium-search-rare.rtk.txt) | 9 of 9 | 9 of 9 | 9 of 9 |
| `medium-search-wide` | [70,710](evidence/rtk-scale/medium-search-wide.raw.txt) | [70,710](evidence/rtk-scale/medium-search-wide.expert-flags.txt) | [3,621](evidence/rtk-scale/medium-search-wide.rtk.txt) | 5,686 of 5,686 | 5,686 of 5,686 | 347 of 5,686 |
| `medium-read` | [21,804](evidence/rtk-scale/medium-read.raw.txt) | [21,804](evidence/rtk-scale/medium-read.expert-flags.txt) | [21,804](evidence/rtk-scale/medium-read.rtk.txt) | 1,673 of 1,673 | 1,673 of 1,673 | 1,673 of 1,673 |
| `medium-status` | [202](evidence/rtk-scale/medium-status.raw.txt) | [107](evidence/rtk-scale/medium-status.expert-flags.txt) | [107](evidence/rtk-scale/medium-status.rtk.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `medium-log` | [638](evidence/rtk-scale/medium-log.raw.txt) | [638](evidence/rtk-scale/medium-log.expert-flags.txt) | [637](evidence/rtk-scale/medium-log.rtk.txt) | 40 of 40 | 40 of 40 | 39 of 40 |
| `medium-diff` | [2,395](evidence/rtk-scale/medium-diff.raw.txt) | [1,725](evidence/rtk-scale/medium-diff.expert-flags.txt) | [1,878](evidence/rtk-scale/medium-diff.rtk.txt) | 62 of 62 | 62 of 62 | 62 of 62 |
| `medium-show` | 153 | 119 | 153 | 6 of 6 | 6 of 6 | 6 of 6 |
| `medium-count` | [167](evidence/rtk-scale/medium-count.raw.txt) | [167](evidence/rtk-scale/medium-count.expert-flags.txt) | [77](evidence/rtk-scale/medium-count.rtk.txt) | 33 of 33 | 33 of 33 | 33 of 33 |
| `large-find` | [288,434](evidence/rtk-scale/large-find.raw.txt) | [272,299](evidence/rtk-scale/large-find.expert-flags.txt) | [435](evidence/rtk-scale/large-find.rtk.txt) | 10,994 of 10,994 | 10,994 of 10,994 | 70 of 10,994 |
| `large-list` | [5,645](evidence/rtk-scale/large-list.raw.txt) | [5,645](evidence/rtk-scale/large-list.expert-flags.txt) | [161](evidence/rtk-scale/large-list.rtk.txt) | 691 of 691 | 691 of 691 | 0 of 691 |
| `large-search-rare` | [8,942](evidence/rtk-scale/large-search-rare.raw.txt) | [8,942](evidence/rtk-scale/large-search-rare.expert-flags.txt) | [5,719](evidence/rtk-scale/large-search-rare.rtk.txt) | 534 of 534 | 534 of 534 | 291 of 534 |
| `large-search-wide` | [253,327](evidence/rtk-scale/large-search-wide.raw.txt) | [253,327](evidence/rtk-scale/large-search-wide.expert-flags.txt) | [4,685](evidence/rtk-scale/large-search-wide.rtk.txt) | 15,692 of 15,692 | 15,692 of 15,692 | 224 of 15,692 |
| `large-read` | [104,583](evidence/rtk-scale/large-read.raw.txt) | [104,583](evidence/rtk-scale/large-read.expert-flags.txt) | [104,583](evidence/rtk-scale/large-read.rtk.txt) | 4,671 of 4,671 | 4,671 of 4,671 | 4,671 of 4,671 |
| `large-status` | [282](evidence/rtk-scale/large-status.raw.txt) | [171](evidence/rtk-scale/large-status.expert-flags.txt) | [171](evidence/rtk-scale/large-status.rtk.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `large-log` | [616](evidence/rtk-scale/large-log.raw.txt) | [616](evidence/rtk-scale/large-log.expert-flags.txt) | [616](evidence/rtk-scale/large-log.rtk.txt) | 40 of 40 | 40 of 40 | 40 of 40 |
| `large-diff` | [16,603](evidence/rtk-scale/large-diff.raw.txt) | [13,030](evidence/rtk-scale/large-diff.expert-flags.txt) | [6,254](evidence/rtk-scale/large-diff.rtk.txt) | 456 of 456 | 456 of 456 | 212 of 456 |
| `large-show` | [187](evidence/rtk-scale/large-show.raw.txt) | [157](evidence/rtk-scale/large-show.expert-flags.txt) | [187](evidence/rtk-scale/large-show.rtk.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `large-count` | [572](evidence/rtk-scale/large-count.raw.txt) | [572](evidence/rtk-scale/large-count.expert-flags.txt) | [294](evidence/rtk-scale/large-count.rtk.txt) | 78 of 78 | 78 of 78 | 78 of 78 |

## Every item: tokens_after_host_cut

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `small-find` | [754](evidence/rtk-scale/small-find.raw.txt) | [671](evidence/rtk-scale/small-find.expert-flags.txt) | [233](evidence/rtk-scale/small-find.rtk.txt) | 85 of 85 | 85 of 85 | 51 of 85 |
| `small-list` | [117](evidence/rtk-scale/small-list.raw.txt) | [117](evidence/rtk-scale/small-list.expert-flags.txt) | [117](evidence/rtk-scale/small-list.rtk.txt) | 26 of 26 | 26 of 26 | 26 of 26 |
| `small-search-rare` | [26](evidence/rtk-scale/small-search-rare.raw.txt) | [26](evidence/rtk-scale/small-search-rare.expert-flags.txt) | [26](evidence/rtk-scale/small-search-rare.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `small-search-wide` | [8,043](evidence/rtk-scale/small-search-wide.raw.txt) | [8,043](evidence/rtk-scale/small-search-wide.expert-flags.txt) | [3,576](evidence/rtk-scale/small-search-wide.rtk.txt) | 838 of 838 | 838 of 838 | 352 of 838 |
| `small-read` | [3,328](evidence/rtk-scale/small-read.raw.txt) | [3,328](evidence/rtk-scale/small-read.expert-flags.txt) | [3,328](evidence/rtk-scale/small-read.rtk.txt) | 262 of 262 | 262 of 262 | 262 of 262 |
| `small-status` | [250](evidence/rtk-scale/small-status.raw.txt) | [140](evidence/rtk-scale/small-status.expert-flags.txt) | [140](evidence/rtk-scale/small-status.rtk.txt) | 17 of 17 | 17 of 17 | 17 of 17 |
| `small-log` | [290](evidence/rtk-scale/small-log.raw.txt) | [290](evidence/rtk-scale/small-log.expert-flags.txt) | [290](evidence/rtk-scale/small-log.rtk.txt) | 40 of 40 | 40 of 40 | 40 of 40 |
| `small-diff` | [2,483](evidence/rtk-scale/small-diff.raw.txt) | [1,879](evidence/rtk-scale/small-diff.expert-flags.txt) | [2,183](evidence/rtk-scale/small-diff.rtk.txt) | 81 of 81 | 81 of 81 | 81 of 81 |
| `small-show` | 121 | 80 | 121 | 4 of 4 | 4 of 4 | 4 of 4 |
| `small-count` | [188](evidence/rtk-scale/small-count.raw.txt) | [188](evidence/rtk-scale/small-count.expert-flags.txt) | [86](evidence/rtk-scale/small-count.rtk.txt) | 37 of 37 | 37 of 37 | 37 of 37 |
| `medium-find` | [8,363](evidence/rtk-scale/medium-find.raw.txt) | [7,978](evidence/rtk-scale/medium-find.expert-flags.txt) | [367](evidence/rtk-scale/medium-find.rtk.txt) | 1,711 of 1,711 | 1,711 of 1,711 | 32 of 1,711 |
| `medium-list` | [546](evidence/rtk-scale/medium-list.raw.txt) | [546](evidence/rtk-scale/medium-list.expert-flags.txt) | [185](evidence/rtk-scale/medium-list.rtk.txt) | 78 of 78 | 78 of 78 | 15 of 78 |
| `medium-search-rare` | [129](evidence/rtk-scale/medium-search-rare.raw.txt) | [129](evidence/rtk-scale/medium-search-rare.expert-flags.txt) | [129](evidence/rtk-scale/medium-search-rare.rtk.txt) | 9 of 9 | 9 of 9 | 9 of 9 |
| `medium-search-wide` | [7,019](evidence/rtk-scale/medium-search-wide.raw.txt) | [7,019](evidence/rtk-scale/medium-search-wide.expert-flags.txt) | [3,621](evidence/rtk-scale/medium-search-wide.rtk.txt) | 5,686 of 5,686 | 5,686 of 5,686 | 347 of 5,686 |
| `medium-read` | [6,035](evidence/rtk-scale/medium-read.raw.txt) | [6,035](evidence/rtk-scale/medium-read.expert-flags.txt) | [6,035](evidence/rtk-scale/medium-read.rtk.txt) | 1,673 of 1,673 | 1,673 of 1,673 | 1,673 of 1,673 |
| `medium-status` | [202](evidence/rtk-scale/medium-status.raw.txt) | [107](evidence/rtk-scale/medium-status.expert-flags.txt) | [107](evidence/rtk-scale/medium-status.rtk.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `medium-log` | [638](evidence/rtk-scale/medium-log.raw.txt) | [638](evidence/rtk-scale/medium-log.expert-flags.txt) | [637](evidence/rtk-scale/medium-log.rtk.txt) | 40 of 40 | 40 of 40 | 39 of 40 |
| `medium-diff` | [2,395](evidence/rtk-scale/medium-diff.raw.txt) | [1,725](evidence/rtk-scale/medium-diff.expert-flags.txt) | [1,878](evidence/rtk-scale/medium-diff.rtk.txt) | 62 of 62 | 62 of 62 | 62 of 62 |
| `medium-show` | 153 | 119 | 153 | 6 of 6 | 6 of 6 | 6 of 6 |
| `medium-count` | [167](evidence/rtk-scale/medium-count.raw.txt) | [167](evidence/rtk-scale/medium-count.expert-flags.txt) | [77](evidence/rtk-scale/medium-count.rtk.txt) | 33 of 33 | 33 of 33 | 33 of 33 |
| `large-find` | [8,878](evidence/rtk-scale/large-find.raw.txt) | [8,531](evidence/rtk-scale/large-find.expert-flags.txt) | [435](evidence/rtk-scale/large-find.rtk.txt) | 10,994 of 10,994 | 10,994 of 10,994 | 70 of 10,994 |
| `large-list` | [5,645](evidence/rtk-scale/large-list.raw.txt) | [5,645](evidence/rtk-scale/large-list.expert-flags.txt) | [161](evidence/rtk-scale/large-list.rtk.txt) | 691 of 691 | 691 of 691 | 0 of 691 |
| `large-search-rare` | [8,001](evidence/rtk-scale/large-search-rare.raw.txt) | [8,001](evidence/rtk-scale/large-search-rare.expert-flags.txt) | [5,719](evidence/rtk-scale/large-search-rare.rtk.txt) | 534 of 534 | 534 of 534 | 291 of 534 |
| `large-search-wide` | [7,796](evidence/rtk-scale/large-search-wide.raw.txt) | [7,796](evidence/rtk-scale/large-search-wide.expert-flags.txt) | [4,685](evidence/rtk-scale/large-search-wide.rtk.txt) | 15,692 of 15,692 | 15,692 of 15,692 | 224 of 15,692 |
| `large-read` | [7,675](evidence/rtk-scale/large-read.raw.txt) | [7,675](evidence/rtk-scale/large-read.expert-flags.txt) | [7,675](evidence/rtk-scale/large-read.rtk.txt) | 4,671 of 4,671 | 4,671 of 4,671 | 4,671 of 4,671 |
| `large-status` | [282](evidence/rtk-scale/large-status.raw.txt) | [171](evidence/rtk-scale/large-status.expert-flags.txt) | [171](evidence/rtk-scale/large-status.rtk.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `large-log` | [616](evidence/rtk-scale/large-log.raw.txt) | [616](evidence/rtk-scale/large-log.expert-flags.txt) | [616](evidence/rtk-scale/large-log.rtk.txt) | 40 of 40 | 40 of 40 | 40 of 40 |
| `large-diff` | [8,666](evidence/rtk-scale/large-diff.raw.txt) | [8,762](evidence/rtk-scale/large-diff.expert-flags.txt) | [6,254](evidence/rtk-scale/large-diff.rtk.txt) | 456 of 456 | 456 of 456 | 212 of 456 |
| `large-show` | [187](evidence/rtk-scale/large-show.raw.txt) | [157](evidence/rtk-scale/large-show.expert-flags.txt) | [187](evidence/rtk-scale/large-show.rtk.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `large-count` | [572](evidence/rtk-scale/large-count.raw.txt) | [572](evidence/rtk-scale/large-count.expert-flags.txt) | [294](evidence/rtk-scale/large-count.rtk.txt) | 78 of 78 | 78 of 78 | 78 of 78 |

## Every item: tokens_after_preview

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `small-find` | [754](evidence/rtk-scale/small-find.raw.txt) | [671](evidence/rtk-scale/small-find.expert-flags.txt) | [233](evidence/rtk-scale/small-find.rtk.txt) | 85 of 85 | 85 of 85 | 51 of 85 |
| `small-list` | [117](evidence/rtk-scale/small-list.raw.txt) | [117](evidence/rtk-scale/small-list.expert-flags.txt) | [117](evidence/rtk-scale/small-list.rtk.txt) | 26 of 26 | 26 of 26 | 26 of 26 |
| `small-search-rare` | [26](evidence/rtk-scale/small-search-rare.raw.txt) | [26](evidence/rtk-scale/small-search-rare.expert-flags.txt) | [26](evidence/rtk-scale/small-search-rare.rtk.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `small-search-wide` | [543](evidence/rtk-scale/small-search-wide.raw.txt) | [543](evidence/rtk-scale/small-search-wide.expert-flags.txt) | [3,576](evidence/rtk-scale/small-search-wide.rtk.txt) | 838 of 838 | 838 of 838 | 352 of 838 |
| `small-read` | [3,328](evidence/rtk-scale/small-read.raw.txt) | [3,328](evidence/rtk-scale/small-read.expert-flags.txt) | [3,328](evidence/rtk-scale/small-read.rtk.txt) | 262 of 262 | 262 of 262 | 262 of 262 |
| `small-status` | [250](evidence/rtk-scale/small-status.raw.txt) | [140](evidence/rtk-scale/small-status.expert-flags.txt) | [140](evidence/rtk-scale/small-status.rtk.txt) | 17 of 17 | 17 of 17 | 17 of 17 |
| `small-log` | [290](evidence/rtk-scale/small-log.raw.txt) | [290](evidence/rtk-scale/small-log.expert-flags.txt) | [290](evidence/rtk-scale/small-log.rtk.txt) | 40 of 40 | 40 of 40 | 40 of 40 |
| `small-diff` | [2,483](evidence/rtk-scale/small-diff.raw.txt) | [1,879](evidence/rtk-scale/small-diff.expert-flags.txt) | [2,183](evidence/rtk-scale/small-diff.rtk.txt) | 81 of 81 | 81 of 81 | 81 of 81 |
| `small-show` | 121 | 80 | 121 | 4 of 4 | 4 of 4 | 4 of 4 |
| `small-count` | [188](evidence/rtk-scale/small-count.raw.txt) | [188](evidence/rtk-scale/small-count.expert-flags.txt) | [86](evidence/rtk-scale/small-count.rtk.txt) | 37 of 37 | 37 of 37 | 37 of 37 |
| `medium-find` | [665](evidence/rtk-scale/medium-find.raw.txt) | [641](evidence/rtk-scale/medium-find.expert-flags.txt) | [367](evidence/rtk-scale/medium-find.rtk.txt) | 1,711 of 1,711 | 1,711 of 1,711 | 32 of 1,711 |
| `medium-list` | [546](evidence/rtk-scale/medium-list.raw.txt) | [546](evidence/rtk-scale/medium-list.expert-flags.txt) | [185](evidence/rtk-scale/medium-list.rtk.txt) | 78 of 78 | 78 of 78 | 15 of 78 |
| `medium-search-rare` | [129](evidence/rtk-scale/medium-search-rare.raw.txt) | [129](evidence/rtk-scale/medium-search-rare.expert-flags.txt) | [129](evidence/rtk-scale/medium-search-rare.rtk.txt) | 9 of 9 | 9 of 9 | 9 of 9 |
| `medium-search-wide` | [497](evidence/rtk-scale/medium-search-wide.raw.txt) | [497](evidence/rtk-scale/medium-search-wide.expert-flags.txt) | [3,621](evidence/rtk-scale/medium-search-wide.rtk.txt) | 5,686 of 5,686 | 5,686 of 5,686 | 347 of 5,686 |
| `medium-read` | [485](evidence/rtk-scale/medium-read.raw.txt) | [485](evidence/rtk-scale/medium-read.expert-flags.txt) | [485](evidence/rtk-scale/medium-read.rtk.txt) | 1,673 of 1,673 | 1,673 of 1,673 | 1,673 of 1,673 |
| `medium-status` | [202](evidence/rtk-scale/medium-status.raw.txt) | [107](evidence/rtk-scale/medium-status.expert-flags.txt) | [107](evidence/rtk-scale/medium-status.rtk.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `medium-log` | [638](evidence/rtk-scale/medium-log.raw.txt) | [638](evidence/rtk-scale/medium-log.expert-flags.txt) | [637](evidence/rtk-scale/medium-log.rtk.txt) | 40 of 40 | 40 of 40 | 39 of 40 |
| `medium-diff` | [2,395](evidence/rtk-scale/medium-diff.raw.txt) | [1,725](evidence/rtk-scale/medium-diff.expert-flags.txt) | [1,878](evidence/rtk-scale/medium-diff.rtk.txt) | 62 of 62 | 62 of 62 | 62 of 62 |
| `medium-show` | 153 | 119 | 153 | 6 of 6 | 6 of 6 | 6 of 6 |
| `medium-count` | [167](evidence/rtk-scale/medium-count.raw.txt) | [167](evidence/rtk-scale/medium-count.expert-flags.txt) | [77](evidence/rtk-scale/medium-count.rtk.txt) | 33 of 33 | 33 of 33 | 33 of 33 |
| `large-find` | [613](evidence/rtk-scale/large-find.raw.txt) | [593](evidence/rtk-scale/large-find.expert-flags.txt) | [435](evidence/rtk-scale/large-find.rtk.txt) | 10,994 of 10,994 | 10,994 of 10,994 | 70 of 10,994 |
| `large-list` | [5,645](evidence/rtk-scale/large-list.raw.txt) | [5,645](evidence/rtk-scale/large-list.expert-flags.txt) | [161](evidence/rtk-scale/large-list.rtk.txt) | 691 of 691 | 691 of 691 | 0 of 691 |
| `large-search-rare` | [563](evidence/rtk-scale/large-search-rare.raw.txt) | [563](evidence/rtk-scale/large-search-rare.expert-flags.txt) | [5,719](evidence/rtk-scale/large-search-rare.rtk.txt) | 534 of 534 | 534 of 534 | 291 of 534 |
| `large-search-wide` | [565](evidence/rtk-scale/large-search-wide.raw.txt) | [565](evidence/rtk-scale/large-search-wide.expert-flags.txt) | [4,685](evidence/rtk-scale/large-search-wide.rtk.txt) | 15,692 of 15,692 | 15,692 of 15,692 | 224 of 15,692 |
| `large-read` | [591](evidence/rtk-scale/large-read.raw.txt) | [591](evidence/rtk-scale/large-read.expert-flags.txt) | [591](evidence/rtk-scale/large-read.rtk.txt) | 4,671 of 4,671 | 4,671 of 4,671 | 4,671 of 4,671 |
| `large-status` | [282](evidence/rtk-scale/large-status.raw.txt) | [171](evidence/rtk-scale/large-status.expert-flags.txt) | [171](evidence/rtk-scale/large-status.rtk.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `large-log` | [616](evidence/rtk-scale/large-log.raw.txt) | [616](evidence/rtk-scale/large-log.expert-flags.txt) | [616](evidence/rtk-scale/large-log.rtk.txt) | 40 of 40 | 40 of 40 | 40 of 40 |
| `large-diff` | [635](evidence/rtk-scale/large-diff.raw.txt) | [628](evidence/rtk-scale/large-diff.expert-flags.txt) | [6,254](evidence/rtk-scale/large-diff.rtk.txt) | 456 of 456 | 456 of 456 | 212 of 456 |
| `large-show` | [187](evidence/rtk-scale/large-show.raw.txt) | [157](evidence/rtk-scale/large-show.expert-flags.txt) | [187](evidence/rtk-scale/large-show.rtk.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `large-count` | [572](evidence/rtk-scale/large-count.raw.txt) | [572](evidence/rtk-scale/large-count.expert-flags.txt) | [294](evidence/rtk-scale/large-count.rtk.txt) | 78 of 78 | 78 of 78 | 78 of 78 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run rtk-scale` writes it to `.cache/withheld/rtk-scale/` on your computer.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `small-find` | <code>cd /inputs/flask &amp;&amp; find . -name "&#42;.py" -not -path "./.git/&#42;"</code> | <code>cd /inputs/flask &amp;&amp; find . -name "&#42;.py" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/flask &amp;&amp; rtk find . -name "&#42;.py" -not -path "./.git/&#42;"</code> |
| `small-list` | <code>cd /inputs/flask &amp;&amp; ls -R src</code> | <code>cd /inputs/flask &amp;&amp; ls -R src</code> | <code>cd /inputs/flask &amp;&amp; rtk ls -R src</code> |
| `small-search-rare` | <code>cd /inputs/flask &amp;&amp; grep -rn "deprecated" src --include="&#42;.py"</code> | <code>cd /inputs/flask &amp;&amp; grep -rn "deprecated" src --include="&#42;.py"</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -rn "deprecated" src --include="&#42;.py"</code> |
| `small-search-wide` | <code>cd /inputs/flask &amp;&amp; grep -rn "return" src --include="&#42;.py"</code> | <code>cd /inputs/flask &amp;&amp; grep -rn "return" src --include="&#42;.py"</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -rn "return" src --include="&#42;.py"</code> |
| `small-read` | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py</code> | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py</code> | <code>cd /inputs/flask &amp;&amp; rtk read src/flask/ctx.py</code> |
| `small-status` | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `small-log` | <code>cd /inputs/flask &amp;&amp; git log --oneline -20</code> | <code>cd /inputs/flask &amp;&amp; git log --oneline -20</code> | <code>cd /inputs/flask &amp;&amp; rtk git log --oneline -20</code> |
| `small-diff` | <code>cd /inputs/flask &amp;&amp; git diff HEAD~20 HEAD -- src</code> | <code>cd /inputs/flask &amp;&amp; git diff -U0 HEAD~20 HEAD -- src</code> | <code>cd /inputs/flask &amp;&amp; rtk git diff HEAD~20 HEAD -- src</code> |
| `small-show` | <code>cd /inputs/flask &amp;&amp; git show HEAD~1 --stat</code> | <code>cd /inputs/flask &amp;&amp; git show HEAD~1 --abbrev-commit --numstat</code> | <code>cd /inputs/flask &amp;&amp; rtk git show HEAD~1 --stat</code> |
| `small-count` | <code>cd /inputs/flask &amp;&amp; wc -l src/flask/&#42;.py</code> | <code>cd /inputs/flask &amp;&amp; wc -l src/flask/&#42;.py</code> | <code>cd /inputs/flask &amp;&amp; rtk wc -l src/flask/&#42;.py</code> |
| `medium-find` | <code>cd /inputs/django &amp;&amp; find . -name "&#42;.py" -not -path "./.git/&#42;"</code> | <code>cd /inputs/django &amp;&amp; find . -name "&#42;.py" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/django &amp;&amp; rtk find . -name "&#42;.py" -not -path "./.git/&#42;"</code> |
| `medium-list` | <code>cd /inputs/django &amp;&amp; ls -R django/db</code> | <code>cd /inputs/django &amp;&amp; ls -R django/db</code> | <code>cd /inputs/django &amp;&amp; rtk ls -R django/db</code> |
| `medium-search-rare` | <code>cd /inputs/django &amp;&amp; grep -rn "TODO" django/db --include="&#42;.py"</code> | <code>cd /inputs/django &amp;&amp; grep -rn "TODO" django/db --include="&#42;.py"</code> | <code>cd /inputs/django &amp;&amp; rtk grep -rn "TODO" django/db --include="&#42;.py"</code> |
| `medium-search-wide` | <code>cd /inputs/django &amp;&amp; grep -rn "return" django/db --include="&#42;.py"</code> | <code>cd /inputs/django &amp;&amp; grep -rn "return" django/db --include="&#42;.py"</code> | <code>cd /inputs/django &amp;&amp; rtk grep -rn "return" django/db --include="&#42;.py"</code> |
| `medium-read` | <code>cd /inputs/django &amp;&amp; cat django/db/models/query.py</code> | <code>cd /inputs/django &amp;&amp; cat django/db/models/query.py</code> | <code>cd /inputs/django &amp;&amp; rtk read django/db/models/query.py</code> |
| `medium-status` | <code>cd /inputs/django &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/django &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/django &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `medium-log` | <code>cd /inputs/django &amp;&amp; git log --oneline -20</code> | <code>cd /inputs/django &amp;&amp; git log --oneline -20</code> | <code>cd /inputs/django &amp;&amp; rtk git log --oneline -20</code> |
| `medium-diff` | <code>cd /inputs/django &amp;&amp; git diff HEAD~20 HEAD -- django</code> | <code>cd /inputs/django &amp;&amp; git diff -U0 HEAD~20 HEAD -- django</code> | <code>cd /inputs/django &amp;&amp; rtk git diff HEAD~20 HEAD -- django</code> |
| `medium-show` | <code>cd /inputs/django &amp;&amp; git show HEAD~1 --stat</code> | <code>cd /inputs/django &amp;&amp; git show HEAD~1 --abbrev-commit --numstat</code> | <code>cd /inputs/django &amp;&amp; rtk git show HEAD~1 --stat</code> |
| `medium-count` | <code>cd /inputs/django &amp;&amp; wc -l django/db/models/&#42;.py</code> | <code>cd /inputs/django &amp;&amp; wc -l django/db/models/&#42;.py</code> | <code>cd /inputs/django &amp;&amp; rtk wc -l django/db/models/&#42;.py</code> |
| `large-find` | <code>cd /inputs/kubernetes &amp;&amp; find . -name "&#42;.go" -not -path "./.git/&#42;"</code> | <code>cd /inputs/kubernetes &amp;&amp; find . -name "&#42;.go" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>cd /inputs/kubernetes &amp;&amp; rtk find . -name "&#42;.go" -not -path "./.git/&#42;"</code> |
| `large-list` | <code>cd /inputs/kubernetes &amp;&amp; ls -R pkg/kubelet</code> | <code>cd /inputs/kubernetes &amp;&amp; ls -R pkg/kubelet</code> | <code>cd /inputs/kubernetes &amp;&amp; rtk ls -R pkg/kubelet</code> |
| `large-search-rare` | <code>cd /inputs/kubernetes &amp;&amp; grep -rn "TODO" pkg/kubelet --include="&#42;.go"</code> | <code>cd /inputs/kubernetes &amp;&amp; grep -rn "TODO" pkg/kubelet --include="&#42;.go"</code> | <code>cd /inputs/kubernetes &amp;&amp; rtk grep -rn "TODO" pkg/kubelet --include="&#42;.go"</code> |
| `large-search-wide` | <code>cd /inputs/kubernetes &amp;&amp; grep -rn "return" pkg/kubelet --include="&#42;.go"</code> | <code>cd /inputs/kubernetes &amp;&amp; grep -rn "return" pkg/kubelet --include="&#42;.go"</code> | <code>cd /inputs/kubernetes &amp;&amp; rtk grep -rn "return" pkg/kubelet --include="&#42;.go"</code> |
| `large-read` | <code>cd /inputs/kubernetes &amp;&amp; cat pkg/apis/core/validation/validation.go</code> | <code>cd /inputs/kubernetes &amp;&amp; cat pkg/apis/core/validation/validation.go</code> | <code>cd /inputs/kubernetes &amp;&amp; rtk read pkg/apis/core/validation/validation.go</code> |
| `large-status` | <code>cd /inputs/kubernetes &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/kubernetes &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>cd /inputs/kubernetes &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `large-log` | <code>cd /inputs/kubernetes &amp;&amp; git log --oneline -20</code> | <code>cd /inputs/kubernetes &amp;&amp; git log --oneline -20</code> | <code>cd /inputs/kubernetes &amp;&amp; rtk git log --oneline -20</code> |
| `large-diff` | <code>cd /inputs/kubernetes &amp;&amp; git diff HEAD~20 HEAD -- pkg</code> | <code>cd /inputs/kubernetes &amp;&amp; git diff -U0 HEAD~20 HEAD -- pkg</code> | <code>cd /inputs/kubernetes &amp;&amp; rtk git diff HEAD~20 HEAD -- pkg</code> |
| `large-show` | <code>cd /inputs/kubernetes &amp;&amp; git show HEAD~1 --stat</code> | <code>cd /inputs/kubernetes &amp;&amp; git show HEAD~1 --abbrev-commit --numstat</code> | <code>cd /inputs/kubernetes &amp;&amp; rtk git show HEAD~1 --stat</code> |
| `large-count` | <code>cd /inputs/kubernetes &amp;&amp; wc -l pkg/kubelet/&#42;.go</code> | <code>cd /inputs/kubernetes &amp;&amp; wc -l pkg/kubelet/&#42;.go</code> | <code>cd /inputs/kubernetes &amp;&amp; rtk wc -l pkg/kubelet/&#42;.go</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| rtk | https://github.com/rtk-ai/rtk/releases/download/v1.4.0/rtk-oss-x86_64-unknown-linux-musl.tar.gz | `73a40ba6c7a1c4d2dc92f59976dfb043203e52d714d20efc906297a254a7a838` |
| flask | https://github.com/pallets/flask | `2c1b30d0503cfb064f1cb252e6614a06915a362a` |
| django | https://github.com/django/django | `47fe39af56ecd0ad73b9c7562511015e96b91b80` |
| kubernetes | https://github.com/kubernetes/kubernetes | `8cc511e399b929453cd98ae65b419c3cc227ec79` |
