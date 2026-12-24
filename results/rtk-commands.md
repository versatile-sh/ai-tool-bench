# rtk 1.4.0 on everyday repository commands

**The idea.** Run each command three ways (plain, with the flags an experienced developer would add, and through the tool) and compare what an agent would read.

**Question.** How much smaller is the output of the commands an agent runs all day, and is the information still there?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | 31 commands of 12 kinds, in the Flask repository. They are the commands that show files, folders or history and that agents ran in at least 1 in 100 of 8,880 public sessions of coding agents (4 agents and 14 models on 111 issues; which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md). 19 of the 31 are older than this rule: we had chosen them by hand and measured them before. Share of the sessions: grep 92%, git diff 91%, sed -n 82%, ls 81%, find 76%, cat 75%, git status 63%, head 32%, git log 31%, wc 27%, tail 17%, git show 16%, awk 5%, git branch 4%, diff 4%, nl 3%, git blame 2%. Two are left out: rg (17%), which the container does not have, and git tag (2%), because the pinned copy has no tags |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Information still visible, and the same exit code. Whether an agent still finishes its job with less information is not measured here. |
| **Who judges** | a program: it takes the facts of the original output and looks for each one in the shorter output. Each kind of fact is counted apart: commit ids, authors, commit messages, branches, files, folders with their full path, places (the file and line number of a match), line counts, and lines of text. A message counts from 7 characters and a line of text from 12, because a shorter one could be found by chance. Dates are not compared, because every form writes them in its own way |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Measures one command output at a time. It does not measure how often an agent runs each command, nor what an agent does when information is missing. When rtk shortens a listing it says how many entries it left out and prints a command that brings them back; here those entries count as hidden, and the second read is not counted. The README of rtk says that its hook does not touch the built-in Read, Grep and Glob tools of an agent. 16 of the 31 commands read, search or find files: an agent that uses its own tools for that gets nothing from rtk there. rtk also has an optional pipeline for those tools, which is off until the user sets it up and is not measured. This is rtk 1.4.0, the latest stable release on 2026-12-23, with its default settings. Its filters for cargo test, npm test, docker and linters are not measured here; failing pytest runs are in rtk-test-output. In the public sessions that the commands come from, 29% of the runs of such commands end in head or tail; none does here. ls -la is left out because the owners and sizes it prints depend on the computer. Version tested: rtk 1.4.0, the newest release on 23 December 2026. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 3,551 of 3,551 (100.0%) | 47,515 | the reference | 47,169 | the reference | 179,238 | the reference |
| expert-flags | information still visible: 3,551 of 3,551 (100.0%) | 45,073 | -11.7% (-27.6% to -3.3%) | 44,721 | -11.8% (-28.0% to -3.4%) | 169,014 | -13.5% (-36.4% to -3.2%) |
| rtk | information still visible: 2,895 of 3,551 (81.5%) | 38,634 | -26.6% (-49.4% to -10.9%) | 38,400 | -26.3% (-48.4% to -10.8%) | 148,010 | -25.2% (-46.3% to -9.8%) |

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

**Thesis.** rtk makes the output of everyday commands smaller without hiding information.

**Verdict: saving not proven: could be luck among 3 questions, but information is missing.**

**Quality first**

- information still visible: 2,895 of 3,551 (81.5%), against 3,551 of 3,551 (100.0%); difference -18.5 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -26.6%; 95% interval: -49.4% to -10.9%
- better in 8 items, worse in 1, equal in 3; a fair coin would split 9 items at least this unevenly with probability 0.0391
- same exit code as the original in 31 of 31
- tokens_cl100k: -26.3% (-48.4% to -10.8%), shorter output
- bytes: -25.2% (-46.3% to -9.8%), shorter output

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 4 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0078 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0938

**What would change the answer on tokens:** a coin test below 0.05 after correction for the questions of this test (now 0.0938).

**What this test could have seen on tokens:** a real change of -42.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### expert-flags vs raw

**Thesis.** Documented flags of the same programs make the output smaller without hiding information.

**Verdict: saving not proven: could be luck among 3 questions.**

**Quality first**

- information still visible: 3,551 of 3,551 (100.0%), against 3,551 of 3,551 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -11.7%; 95% interval: -27.6% to -3.3%
- better in 6 items, worse in 0, equal in 6; a fair coin would split 6 items at least this unevenly with probability 0.0312
- same exit code as the original in 31 of 31
- tokens_cl100k: -11.8% (-28.0% to -3.4%), shorter output
- bytes: -13.5% (-36.4% to -3.2%), shorter output

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: fragile**

- remove any single item: same verdict in 6 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0312 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0938

**What would change the answer on tokens:** a coin test below 0.05 after correction for the questions of this test (now 0.0938).

**What this test could have seen on tokens:** a real change of -23.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### rtk vs expert-flags

**Thesis.** rtk makes the output smaller than the flags an experienced developer already knows, without hiding information.

**Verdict: saving not proven, but information is missing.**

**Quality first**

- information still visible: 2,895 of 3,551 (81.5%), against 3,551 of 3,551 (100.0%); difference -18.5 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -16.9%; 95% interval: -46.3% to +1.4%
- better in 5 items, worse in 4, equal in 3; a fair coin would split 9 items at least this unevenly with probability 1.0000
- same exit code as the original in 31 of 31

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- tokens_cl100k: -16.4% (-44.8% to +1.5%), not proven
- bytes: -13.5% (-39.1% to +7.2%), not proven

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.1562 over every combination, which agrees
- count tokens with a second counter: not proven
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on tokens:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on tokens:** a real change of -43.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 3,551 of 3,551 (100.0%) | 2,895 of 3,551 (81.5%) | -18.5 points, everything counted | 0 / 656 / 2,895 | everything counted | **worse** |
| expert-flags vs raw | information still visible | 3,551 of 3,551 (100.0%) | 3,551 of 3,551 (100.0%) | 0.0 points, everything counted | 0 / 0 / 3,551 | everything counted | **held** |
| rtk vs expert-flags | information still visible | 3,551 of 3,551 (100.0%) | 2,895 of 3,551 (81.5%) | -18.5 points, everything counted | 0 / 656 / 2,895 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 47,515 | 38,634 | -18.7% | -17.6% | -26.6% | -49.4% to -10.9% | 8 / 1 / 3 | 0.0391 | 0 | not proven |
| rtk vs raw | tokens_cl100k | 47,169 | 38,400 | -18.6% | -17.6% | -26.3% | -48.4% to -10.8% | 8 / 1 / 3 | 0.0391 | 0 | shorter output |
| rtk vs raw | bytes | 179,238 | 148,010 | -17.4% | -14.6% | -25.2% | -46.3% to -9.8% | 8 / 1 / 3 | 0.0391 | 0 | shorter output |
| expert-flags vs raw | tokens | 47,515 | 45,073 | -5.1% | -1.0% | -11.7% | -27.6% to -3.3% | 6 / 0 / 6 | 0.0312 | 0 | not proven |
| expert-flags vs raw | tokens_cl100k | 47,169 | 44,721 | -5.2% | -1.0% | -11.8% | -28.0% to -3.4% | 6 / 0 / 6 | 0.0312 | 0 | shorter output |
| expert-flags vs raw | bytes | 179,238 | 169,014 | -5.7% | -0.6% | -13.5% | -36.4% to -3.2% | 6 / 0 / 6 | 0.0312 | 0 | shorter output |
| rtk vs expert-flags | tokens | 45,073 | 38,634 | -14.3% | 0.0% | -16.9% | -46.3% to +1.4% | 5 / 4 / 3 | 1.0000 | 0 | not proven |
| rtk vs expert-flags | tokens_cl100k | 44,721 | 38,400 | -14.1% | 0.0% | -16.4% | -44.8% to +1.5% | 5 / 4 / 3 | 1.0000 | 0 | not proven |
| rtk vs expert-flags | bytes | 169,014 | 148,010 | -12.4% | -0.1% | -13.5% | -39.1% to +7.2% | 6 / 4 / 2 | 0.7539 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | expert-flags | rtk | raw: facts | expert-flags: facts | rtk: facts |
|---|---|---|---|---|---|---|
| `git-log-20` | 1,466 | 1,125 | [559](evidence/rtk-commands/git-log-20.rtk.txt) | 45 of 45 | 45 of 45 | 45 of 45 |
| `git-log-stat-10` | 1,110 | 781 | 1,110 | 39 of 39 | 39 of 39 | 39 of 39 |
| `git-log-oneline-40` | [524](evidence/rtk-commands/git-log-oneline-40.raw.txt) | [524](evidence/rtk-commands/git-log-oneline-40.expert-flags.txt) | [524](evidence/rtk-commands/git-log-oneline-40.rtk.txt) | 76 of 76 | 76 of 76 | 76 of 76 |
| `git-diff-source` | [3,908](evidence/rtk-commands/git-diff-source.raw.txt) | [2,864](evidence/rtk-commands/git-diff-source.expert-flags.txt) | [3,325](evidence/rtk-commands/git-diff-source.rtk.txt) | 119 of 119 | 119 of 119 | 119 of 119 |
| `git-diff-stat` | [797](evidence/rtk-commands/git-diff-stat.raw.txt) | [636](evidence/rtk-commands/git-diff-stat.expert-flags.txt) | [797](evidence/rtk-commands/git-diff-stat.rtk.txt) | 64 of 64 | 64 of 64 | 64 of 64 |
| `git-diff-one-file` | [282](evidence/rtk-commands/git-diff-one-file.raw.txt) | [213](evidence/rtk-commands/git-diff-one-file.expert-flags.txt) | [244](evidence/rtk-commands/git-diff-one-file.rtk.txt) | 6 of 6 | 6 of 6 | 6 of 6 |
| `git-show-stat` | 117 | 75 | 117 | 6 of 6 | 6 of 6 | 6 of 6 |
| `git-show-file` | 1,181 | 1,020 | [1,103](evidence/rtk-commands/git-show-file.rtk.txt) | 55 of 55 | 55 of 55 | 55 of 55 |
| `git-blame-range` | [2,392](evidence/rtk-commands/git-blame-range.raw.txt) | [2,392](evidence/rtk-commands/git-blame-range.expert-flags.txt) | [2,392](evidence/rtk-commands/git-blame-range.rtk.txt) | 41 of 41 | 41 of 41 | 41 of 41 |
| `git-branch-all` | [14](evidence/rtk-commands/git-branch-all.raw.txt) | [14](evidence/rtk-commands/git-branch-all.expert-flags.txt) | [14](evidence/rtk-commands/git-branch-all.rtk.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `git-status-changed` | [250](evidence/rtk-commands/git-status-changed.raw.txt) | [140](evidence/rtk-commands/git-status-changed.expert-flags.txt) | [140](evidence/rtk-commands/git-status-changed.rtk.txt) | 17 of 17 | 17 of 17 | 17 of 17 |
| `grep-def` | [4,811](evidence/rtk-commands/grep-def.raw.txt) | [4,811](evidence/rtk-commands/grep-def.expert-flags.txt) | [4,015](evidence/rtk-commands/grep-def.rtk.txt) | 430 of 430 | 430 of 430 | 364 of 430 |
| `grep-import` | [6,522](evidence/rtk-commands/grep-import.raw.txt) | [6,522](evidence/rtk-commands/grep-import.expert-flags.txt) | [3,462](evidence/rtk-commands/grep-import.rtk.txt) | 619 of 619 | 619 of 619 | 334 of 619 |
| `grep-session` | [5,294](evidence/rtk-commands/grep-session.raw.txt) | [5,294](evidence/rtk-commands/grep-session.expert-flags.txt) | [3,055](evidence/rtk-commands/grep-session.rtk.txt) | 511 of 511 | 511 of 511 | 304 of 511 |
| `grep-rare` | [199](evidence/rtk-commands/grep-rare.raw.txt) | [199](evidence/rtk-commands/grep-rare.expert-flags.txt) | [199](evidence/rtk-commands/grep-rare.rtk.txt) | 18 of 18 | 18 of 18 | 18 of 18 |
| `grep-one-file` | [509](evidence/rtk-commands/grep-one-file.raw.txt) | [509](evidence/rtk-commands/grep-one-file.expert-flags.txt) | [339](evidence/rtk-commands/grep-one-file.rtk.txt) | 71 of 71 | 71 of 71 | 49 of 71 |
| `grep-files` | [118](evidence/rtk-commands/grep-files.raw.txt) | [118](evidence/rtk-commands/grep-files.expert-flags.txt) | [118](evidence/rtk-commands/grep-files.rtk.txt) | 19 of 19 | 19 of 19 | 19 of 19 |
| `ls-dir` | [71](evidence/rtk-commands/ls-dir.raw.txt) | [71](evidence/rtk-commands/ls-dir.expert-flags.txt) | [71](evidence/rtk-commands/ls-dir.rtk.txt) | 21 of 21 | 21 of 21 | 21 of 21 |
| `ls-recursive` | [490](evidence/rtk-commands/ls-recursive.raw.txt) | [490](evidence/rtk-commands/ls-recursive.expert-flags.txt) | [210](evidence/rtk-commands/ls-recursive.rtk.txt) | 71 of 71 | 71 of 71 | 29 of 71 |
| `find-python` | [754](evidence/rtk-commands/find-python.raw.txt) | [671](evidence/rtk-commands/find-python.expert-flags.txt) | [233](evidence/rtk-commands/find-python.rtk.txt) | 85 of 85 | 85 of 85 | 51 of 85 |
| `read-small` | [160](evidence/rtk-commands/read-small.raw.txt) | [160](evidence/rtk-commands/read-small.expert-flags.txt) | [160](evidence/rtk-commands/read-small.rtk.txt) | 14 of 14 | 14 of 14 | 14 of 14 |
| `read-medium` | [3,328](evidence/rtk-commands/read-medium.raw.txt) | [3,328](evidence/rtk-commands/read-medium.expert-flags.txt) | [3,328](evidence/rtk-commands/read-medium.rtk.txt) | 262 of 262 | 262 of 262 | 262 of 262 |
| `read-config` | [1,933](evidence/rtk-commands/read-config.raw.txt) | [1,933](evidence/rtk-commands/read-config.expert-flags.txt) | [1,933](evidence/rtk-commands/read-config.rtk.txt) | 169 of 169 | 169 of 169 | 169 of 169 |
| `read-range-61` | [490](evidence/rtk-commands/read-range-61.raw.txt) | [490](evidence/rtk-commands/read-range-61.expert-flags.txt) | [490](evidence/rtk-commands/read-range-61.rtk.txt) | 39 of 39 | 39 of 39 | 39 of 39 |
| `read-range-200` | [1,484](evidence/rtk-commands/read-range-200.raw.txt) | [1,484](evidence/rtk-commands/read-range-200.expert-flags.txt) | [1,484](evidence/rtk-commands/read-range-200.rtk.txt) | 121 of 121 | 121 of 121 | 121 of 121 |
| `read-range-awk` | [570](evidence/rtk-commands/read-range-awk.raw.txt) | [570](evidence/rtk-commands/read-range-awk.expert-flags.txt) | [570](evidence/rtk-commands/read-range-awk.rtk.txt) | 44 of 44 | 44 of 44 | 44 of 44 |
| `read-head-100` | [839](evidence/rtk-commands/read-head-100.raw.txt) | [839](evidence/rtk-commands/read-head-100.expert-flags.txt) | [839](evidence/rtk-commands/read-head-100.rtk.txt) | 71 of 71 | 71 of 71 | 71 of 71 |
| `read-tail-20` | [135](evidence/rtk-commands/read-tail-20.raw.txt) | [135](evidence/rtk-commands/read-tail-20.expert-flags.txt) | [135](evidence/rtk-commands/read-tail-20.rtk.txt) | 13 of 13 | 13 of 13 | 13 of 13 |
| `read-numbered` | [594](evidence/rtk-commands/read-numbered.raw.txt) | [492](evidence/rtk-commands/read-numbered.expert-flags.txt) | [594](evidence/rtk-commands/read-numbered.rtk.txt) | 34 of 34 | 34 of 34 | 34 of 34 |
| `diff-related-files` | [6,985](evidence/rtk-commands/diff-related-files.raw.txt) | [6,985](evidence/rtk-commands/diff-related-files.expert-flags.txt) | [6,988](evidence/rtk-commands/diff-related-files.rtk.txt) | 433 of 433 | 433 of 433 | 433 of 433 |
| `wc-lines` | [188](evidence/rtk-commands/wc-lines.raw.txt) | [188](evidence/rtk-commands/wc-lines.expert-flags.txt) | [86](evidence/rtk-commands/wc-lines.rtk.txt) | 37 of 37 | 37 of 37 | 37 of 37 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run rtk-commands` writes it to `.cache/withheld/rtk-commands/` on your computer.

## Exact commands

| Item | raw | expert-flags | rtk |
|---|---|---|---|
| `git-log-20` | <code>git log -n 20</code> | <code>git log --abbrev-commit -n 20</code> | <code>rtk git log -n 20</code> |
| `git-log-stat-10` | <code>git log --stat -n 10</code> | <code>git log --abbrev-commit --numstat -n 10</code> | <code>rtk git log --stat -n 10</code> |
| `git-log-oneline-40` | <code>git log --oneline -n 40</code> | <code>git log --oneline -n 40</code> | <code>rtk git log --oneline -n 40</code> |
| `git-diff-source` | <code>git diff HEAD~40 HEAD -- src</code> | <code>git diff -U0 HEAD~40 HEAD -- src</code> | <code>rtk git diff HEAD~40 HEAD -- src</code> |
| `git-diff-stat` | <code>git diff --stat HEAD~40 HEAD</code> | <code>git diff --numstat HEAD~40 HEAD</code> | <code>rtk git diff --stat HEAD~40 HEAD</code> |
| `git-diff-one-file` | <code>git diff HEAD~40 HEAD -- src/flask/sessions.py</code> | <code>git diff -U0 HEAD~40 HEAD -- src/flask/sessions.py</code> | <code>rtk git diff HEAD~40 HEAD -- src/flask/sessions.py</code> |
| `git-show-stat` | <code>git show 9822a03515 --stat</code> | <code>git show 9822a03515 --abbrev-commit --numstat</code> | <code>rtk git show 9822a03515 --stat</code> |
| `git-show-file` | <code>git show 9822a03515 -- src/flask/helpers.py</code> | <code>git show 9822a03515 --abbrev-commit -U0 -- src/flask/helpers.py</code> | <code>rtk git show 9822a03515 -- src/flask/helpers.py</code> |
| `git-blame-range` | <code>git blame -L 738,798 src/flask/app.py</code> | <code>git blame -L 738,798 src/flask/app.py</code> | <code>git blame -L 738,798 src/flask/app.py</code> |
| `git-branch-all` | <code>git branch -a</code> | <code>git branch -a</code> | <code>rtk git branch -a</code> |
| `git-status-changed` | <code>mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status -sb</code> | <code>mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `grep-def` | <code>grep -n "def " src/flask/&#42;.py</code> | <code>grep -n "def " src/flask/&#42;.py</code> | <code>rtk grep -n "def " src/flask/&#42;.py</code> |
| `grep-import` | <code>grep -n import src/flask/&#42;.py</code> | <code>grep -n import src/flask/&#42;.py</code> | <code>rtk grep -n import src/flask/&#42;.py</code> |
| `grep-session` | <code>grep -n session src/flask/&#42;.py tests/&#42;.py</code> | <code>grep -n session src/flask/&#42;.py tests/&#42;.py</code> | <code>rtk grep -n session src/flask/&#42;.py tests/&#42;.py</code> |
| `grep-rare` | <code>grep -n SecureCookie src/flask/&#42;.py</code> | <code>grep -n SecureCookie src/flask/&#42;.py</code> | <code>rtk grep -n SecureCookie src/flask/&#42;.py</code> |
| `grep-one-file` | <code>grep -n "def " src/flask/app.py</code> | <code>grep -n "def " src/flask/app.py</code> | <code>rtk grep -n "def " src/flask/app.py</code> |
| `grep-files` | <code>grep -l session src/flask/&#42;.py tests/&#42;.py</code> | <code>grep -l session src/flask/&#42;.py tests/&#42;.py</code> | <code>rtk grep -l session src/flask/&#42;.py tests/&#42;.py</code> |
| `ls-dir` | <code>ls src/flask</code> | <code>ls src/flask</code> | <code>rtk ls src/flask</code> |
| `ls-recursive` | <code>ls -R tests</code> | <code>ls -R tests</code> | <code>rtk ls -R tests</code> |
| `find-python` | <code>find . -name "&#42;.py" -not -path "./.git/&#42;"</code> | <code>find . -name "&#42;.py" -not -path "./.git/&#42;" -printf "%P\n"</code> | <code>rtk find . -name "&#42;.py" -not -path "./.git/&#42;"</code> |
| `read-small` | <code>cat src/flask/signals.py</code> | <code>cat src/flask/signals.py</code> | <code>rtk read src/flask/signals.py</code> |
| `read-medium` | <code>cat src/flask/ctx.py</code> | <code>cat src/flask/ctx.py</code> | <code>rtk read src/flask/ctx.py</code> |
| `read-config` | <code>cat pyproject.toml</code> | <code>cat pyproject.toml</code> | <code>rtk read pyproject.toml</code> |
| `read-range-61` | <code>sed -n '738,798p' src/flask/app.py</code> | <code>sed -n '738,798p' src/flask/app.py</code> | <code>sed -n '738,798p' src/flask/app.py</code> |
| `read-range-200` | <code>sed -n '1,200p' src/flask/helpers.py</code> | <code>sed -n '1,200p' src/flask/helpers.py</code> | <code>sed -n '1,200p' src/flask/helpers.py</code> |
| `read-range-awk` | <code>awk 'NR&gt;=300 &amp;&amp; NR&lt;=360' src/flask/sansio/app.py</code> | <code>awk 'NR&gt;=300 &amp;&amp; NR&lt;=360' src/flask/sansio/app.py</code> | <code>awk 'NR&gt;=300 &amp;&amp; NR&lt;=360' src/flask/sansio/app.py</code> |
| `read-head-100` | <code>head -100 src/flask/sansio/scaffold.py</code> | <code>head -100 src/flask/sansio/scaffold.py</code> | <code>rtk read src/flask/sansio/scaffold.py --head-lines 100</code> |
| `read-tail-20` | <code>tail -20 tests/test_basic.py</code> | <code>tail -20 tests/test_basic.py</code> | <code>rtk read tests/test_basic.py --tail-lines 20</code> |
| `read-numbered` | <code>nl -ba src/flask/globals.py</code> | <code>nl -ba -w1 src/flask/globals.py</code> | <code>nl -ba src/flask/globals.py</code> |
| `diff-related-files` | <code>diff src/flask/blueprints.py src/flask/sansio/blueprints.py</code> | <code>diff src/flask/blueprints.py src/flask/sansio/blueprints.py</code> | <code>rtk diff src/flask/blueprints.py src/flask/sansio/blueprints.py</code> |
| `wc-lines` | <code>wc -l src/flask/&#42;.py</code> | <code>wc -l src/flask/&#42;.py</code> | <code>rtk wc -l src/flask/&#42;.py</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| rtk | https://github.com/rtk-ai/rtk/releases/download/v1.4.0/rtk-oss-x86_64-unknown-linux-musl.tar.gz | `73a40ba6c7a1c4d2dc92f59976dfb043203e52d714d20efc906297a254a7a838` |
| flask | https://github.com/pallets/flask | `2c1b30d0503cfb064f1cb252e6614a06915a362a` |
