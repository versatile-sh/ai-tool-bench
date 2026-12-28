# How one piece of text is measured

A program runs the same command as it is and through the tool, in an empty box without a network, counts the tokens of both texts, and looks for the facts of the original, such as its file names, in the shorter one. No AI model takes part, so whoever repeats a test on the same kind of computer gets the same bytes. This shows what a tool cuts and what gets lost, and not whether an agent works better with it.

A token is a piece of a word, and [the price of an AI model](TOKENS-AND-PRICE.md) counts in them. How a whole job of an agent is measured stands on [another page](FROM-REQUEST-TO-VERDICT.md).

**On this page:** [two kinds of test](#whole-jobs-or-one-piece-at-a-time) · [what you have to trust](#two-kinds-of-evidence) · [quality first](#quality-comes-first) · steps [1](#step-1-pin-every-input), [2](#step-2-choose-the-examples-by-a-rule), [3](#step-3-add-a-cheap-alternative), [4](#step-4-run-in-an-empty-box), [5](#step-5-refuse-what-cannot-be-trusted), [6](#step-6-count-what-is-still-visible), [7](#step-7-compare-in-pairs-and-doubt-the-result), [8](#step-8-the-cost-of-the-tool-itself), [9](#step-9-measure-what-we-already-know) · [one right result](#what-one-right-result-takes) · [what is compared](#what-is-compared-with-what) · [which test stands in front](#which-test-stands-in-front) · [tokens](#how-tokens-are-counted) · [the exact rules](#the-exact-rules), which you need only when you want to compute everything again

## Whole jobs, or one piece at a time

Two kinds of test stand behind our pages, and they answer different questions.

| | One piece at a time | A whole job |
|---|---|---|
| What happens | One output, one file or one reply, with and without the tool | An agent works from the request to the end, with and without the tool |
| What it shows | What exactly a tool cuts, and what gets lost | Whether the work gets done, and what all of it costs |
| What it cannot show | Whether the work gets done. An agent may never need the missing line, or may run three more commands to find it | What a tool does to each single text |
| When you repeat it | [The same bytes](CHECK-A-NUMBER.md#one-number-down-to-its-text), on Linux with an x86-64 processor | Other sessions. The recording can only be counted again |
| Example | [`rtk` on everyday commands](../results/rtk-commands.md) | [esbuild in a repository](../results/work-esbuild-repo.md) |

**Why an agent never repeats itself:** "Even with temperature set to 0, the results will not be fully deterministic, and identical inputs might produce different outputs across API calls" ([the maker of Claude](https://platform.claude.com/docs/en/about-claude/glossary "read 2026-12-24")).

**The two can disagree.** esbuild typically changes the length of a file by [-49.5%](../results/esbuild-minify.json "comparisons[arm=minify,against=raw].metrics.tokens.geomean_change_pct"). When an agent uses it in a repository, the price of a job typically changes by [+0.3%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.geomean_change_pct"), and no saving is proven. [The limits](LIMITS.md#a-shorter-text-is-no-cheaper-job) say more about this.

## Two kinds of evidence

Not all numbers deserve the same trust, so each page says which kind it has.

| Kind | What happens | What you have to trust |
|---|---|---|
| **Executed** | The tool runs here, on your computer, when you start the test | Only our choice of examples and facts. The rest you see run |
| **Recorded** | Replies or sessions that were saved earlier are measured here | That the recording is honest |

**Published** is a third kind, and only the four tests of Go linting have it. Both linters ran on rented machines of GitHub Actions. The raw runs are public, and this program computes everything from them again. You have to trust that the raw runs are honest: we make vxc, and we made these runs.

We ran everything ourselves. Each page says who measured, in the table "How this test is built".

## Quality comes first

A shorter text is worth nothing when the work then fails. So the scoreboard of every page starts with quality and shows the saving after it ([`scoreboard`](../internal/report/board.go)). A saving is called good only when quality **held** ([what that word needs](STATISTICS.md#are-the-answers-still-right), test [`TestASavingIsOnlyGoodWhenQualityHeld`](../internal/report/report_test.go)). "Not measured" and "not proven" stand beside the saving and are never left out.

| Kind of test | What counts as quality | How a program checks it | What it cannot see |
|---|---|---|---|
| **Command output** | The facts of the original are still there, and the exit code is the same | It takes every file name, line number, commit id or failing test from the original and looks for it in the shorter text | Whether an agent needed the missing fact, noticed the gap or asked for the full text |
| **Files, changes, web pages, packed folders** | The names, changed lines, links or lines of the original are still there | It looks for each one | Whether a reader could work with the shorter form |
| **Data format** | The values are still there | It looks for each value | Whether a model reads the format as well |
| **Reply style** | The reply has the facts that it needs | It looks for patterns that were written before the replies were recorded | Tone, clarity, and a right answer in words that the patterns do not expect |
| **Whole jobs** | The work passes hidden checks, readers call the answer right, or both | [A page of its own](RIGHT-ANSWERS.md) | [What nobody sees](RIGHT-ANSWERS.md#what-nobody-sees) |
| **Go linting** | Both linters report the same problems, with the same exit code | It compares the two lists: file, line, column, linter and text. A repository counts only when the lists are equal in every run. One where nothing could be compared is named and not counted | Whether a problem is worth fixing, and what both miss. The older linter is the reference, so it always counts as right |

**When may a loss still count as "held"?** Among facts, never: none may be missing. Among right and wrong answers, a loss of less than 10 points may. This limit is the same for every test. We chose it, with [one sentence as the reason](STATISTICS.md#right-or-wrong-in-pairs) and no study behind it.

## Step 1: pin every input

**What.** A repository is named by its full commit of 40 characters, and a download by its SHA-256, the fingerprint of its bytes. A branch or a tag is refused ([`TestAnAmbiguousCaseIsRefused`](../internal/manifest/manifest_test.go)), and so is a download whose bytes have changed ([`TestADifferentDownloadIsRefusedAndNotKept`](../internal/inputs/inputs_test.go)).

**Why.** Branches and tags can move. Another result next month could then mean another tool, another file or a mistake, and nobody could tell which.

**It does not show** that this version is the best or the newest one. A result belongs to that version only.

**Source.** A result is reproducible when "given the same source code, build environment and build instructions, any party can recreate bit-by-bit identical copies of all specified artifacts" ([Reproducible Builds](https://reproducible-builds.org/docs/definition/ "read 2026-12-24")). The inputs are this step, and the environment is step 4.

## Step 2: choose the examples by a rule

**What.** A rule picks the examples of a test, and its file says which one:

- [`rtk-test-output`](../cases/rtk-test-output/case.toml): every report of pytest in the test folder of rtk that names a failing test. The makers of rtk wrote these files, so they chose what is in them.
- [`rtk-commands`](../cases/rtk-commands/case.toml "that agents ran in at least 1 in 100 of 8,880 public sessions"): the kinds of command that agents ran in at least one of a hundred [public sessions](SOURCES.md#data-of-other-people). They run in a project that has nothing to do with rtk.
- [`rtk-scale`](../cases/rtk-scale/case.toml "the 9 kinds of repository command that agents ran most"): the nine kinds that the most of these sessions ran, in a small, a medium and a large project.
- [`rtk-promises`](../cases/rtk-promises/case.toml): the commands of the first two, and every pipe and every way to fail that these sessions show often enough.

**Why.** Picking examples by hand is the easiest way to the answer that one hopes for. We did it, too: more than half of the everyday commands [are older than the rule](CHANGES.md#examples-that-came-and-went).

**It does not show** that the mix is like your day. In our test, `rtk` left the commands that read a file as they were, and shortened `find` most ([the table](STATISTICS.md#the-values-that-we-compare)). So look at the kinds of command that you use.

## Step 3: add a cheap alternative

**What.** Beside the original stands something simple that costs nothing and could do the same job. For `rtk` it is the same command with the flags that an expert would add. For a short data format it is JSON without spaces.

**Why.** "Better than nothing" is a low bar. In our test of TOON, a typical table changed by [-37.5%](../results/toon-json.json "comparisons[arm=toon,against=raw].metrics.tokens.geomean_change_pct"). JSON without spaces alone gives [-19.3%](../results/toon-json.json "comparisons[arm=jq-compact,against=raw].metrics.tokens.geomean_change_pct").

**It does not show** that this alternative is the best one. Another expert would add other flags.

## Step 4: run in an empty box

**What.** Every command runs in a new container, a closed box of software, made from one pinned image.

| In the box | Why | Test |
|---|---|---|
| There is no network | An answer from outside can be another one tomorrow | [`TestThereIsNoNetwork`](../internal/sandbox/sandbox_test.go) |
| Nothing of our computer is there: no folder, no variable | Personal settings change a result, and nobody notices | [`TestNoFolderOfTheHostIsVisible`](../internal/sandbox/sandbox_test.go), [`TestNoVariableOfTheHostGetsIn`](../internal/sandbox/sandbox_test.go) |
| The inputs cannot be changed, and nothing stays from the last run | Each command must find the same start | [`TestTheCaseAndTheInputsCannotBeChanged`](../internal/sandbox/sandbox_test.go), [`TestNothingSurvivesFromOneRunToTheNext`](../internal/sandbox/sandbox_test.go) |
| The user, the two processors and the time zone are always the same | Some programs print them, or work in another order | [`TestTheUserAndTheNumberOfProcessorsAreFixed`](../internal/sandbox/sandbox_test.go) |
| "Today" is always the same day for git | `rtk git log` writes ["1 year, 4 months ago"](../results/evidence/rtk-commands/git-log-20.rtk.txt "1 year, 4 months ago") | [`TestRelativeDatesDoNotDependOnToday`](../internal/sandbox/sandbox_test.go) |
| Repositories are fetched without the git settings of the computer | One setting can change the line ends of every file | [`TestTheSettingsOfTheHostDoNotReachARepository`](../internal/inputs/inputs_test.go) |

A program that prints the date agrees with itself today and not next month. Two runs in a row cannot show that, so the public check is also set to run [every Monday](../.github/workflows/verify.yml "17 6 * * 1").

**It does not protect** your computer from a test that wants to do harm. A container is no wall for that.

**Source, against us in part.** "Many details of the host OS and processor microarchitecture are directly visible inside the container" ([Navarro Leija and others](https://par.nsf.gov/servlets/purl/10175618 "read 2026-12-24")). So our results hold for Linux on an x86-64 processor.

## Step 5: refuse what cannot be trusted

The test stops, without any number, when one of these happens:

| What happens | Why it would mislead |
|---|---|
| The tool fails where the original worked | An error message is short, so a crash looks like a saving |
| An output is empty | Nothing is the shortest text there is |
| Two runs differ. Each runs on its own copy of the files, and the copies were made in opposite orders | The number would hang on luck, or on the disk of one computer |
| The original has more than 30,000 characters | Agents cut long outputs themselves, so the tool would get credit for a cut that happens anyway |
| There are more or fewer examples than the test says | A pattern that skips lines without a word changes the answer |

Tests: [`TestAnUntrustworthySampleIsRefused`](../internal/engine/engine_test.go), [`TestAnOutputInTheOrderOfTheDiskIsRefused`](../internal/engine/engine_test.go), [`TestAMissingItemIsRefused`](../internal/engine/engine_test.go).

**Sources.** Two orders, because the names in a folder come in any order: "it is unlikely that the names will be sorted in any fashion" ([manual of Linux](https://man7.org/linux/man-pages/man3/readdir.3.html "read 2026-12-24")). 30,000, because Claude Code shows an output "Inline up to roughly 30,000 characters by default" ([its manual](https://code.claude.com/docs/en/tools-reference#output-limits "read 2026-12-24")). **Against us:** the same page gives about 10,000 characters for a command that fails, and other agents have other limits. One number does not fit all.

**Very long outputs have a test of their own.** [`rtk-scale`](../results/rtk-scale.md) allows them. The sum of its texts changed by [-80.3%](../results/rtk-scale.json "comparisons[arm=rtk,against=raw].metrics.tokens.total_change_pct") through `rtk`. But an agent can show a short preview in place of a very long output. Then the original is short, too, and the same sum changed by [+52%](../results/rtk-scale.json "comparisons[arm=rtk,against=raw].metrics.tokens_after_preview.total_change_pct"). We imitate two such cuts, and neither is a copy of a real agent.

**A text with the e-mail address of a person is measured and not published.** The result still has the command, the size, every count and the SHA-256 of the text. You can [make it again on your computer](CHECK-A-NUMBER.md), and [an exact rule](EXACT-RULES.md#which-text-is-not-published) decides, so nobody has to remember it.

## Step 6: count what is still visible

**What.** A pattern takes the facts out of the original: file names, line numbers, commit ids, names of tests. The program counts how many are still in the shorter text. Only a whole word counts: `or.go` inside `migrator.go` is no match ([`visible`](../internal/engine/facts.go), [`TestAFactIsVisibleOnlyAsAWholeWord`](../internal/engine/facts_test.go)).

**Why.** Size alone rewards deleting. Whoever keeps only the first 400 characters changes a typical text by [-92.8%](../results/calibration.json "comparisons[arm=cut-400].metrics.tokens.geomean_change_pct"), and [94](../results/calibration.json "comparisons[arm=cut-400].facts_kept") of [614](../results/calibration.json "comparisons[arm=cut-400].facts_wanted") facts are left.

**It does not show** that a missing fact mattered, or that it is lost for good. `rtk` prints a command that brings the full text back. The agent has to notice that and ask, and nobody subtracts here what the second look costs.

**What we look for decides the answer.** A report can keep the name of every failing test and lose the line that explains it. So each test names the kinds of facts that it looks for, and its limits say what nobody checked.

## Step 7: compare in pairs, and doubt the result

**What.** Each example is compared with itself, and examples that resemble each other count as one. A change counts as proven only when most examples agree and the range around the typical change does not reach zero. [How we tell a real difference from luck](STATISTICS.md) explains each number with real data, and says what speaks against it.

**A verdict speaks about most examples, and never about the average or a bill.** One example in ten can save so much that it pays for nine small increases. So the total stands beside it, and the table shows every example.

**Over the whole benchmark** we also ask how many of our findings may be luck, and change no verdict because of the answer:

<!-- results:start -->
Over the whole benchmark, 121 comparisons were tested and 60 claim a saving, with or without quality. 36 of these also survive when all 121 questions are corrected together (Holm). At most about 2.6 of the 60 are expected to be false (Benjamini and Hochberg).
<!-- results:end -->

**When did these rules come?** Most of them after the first results. [The list of changes](CHANGES.md) says for each one what we knew then.

## Step 8: the cost of the tool itself

A tool adds text of its own to the talk: rules, reminders, lists of skills. The model reads this text again with every request, because "Claude Code sends your full conversation with every request" ([its manual](https://code.claude.com/docs/en/costs "read 2026-12-24")). So a tool can shorten every output and still make the work dearer.

**Our tests of single texts do not count this.** Every saving in them is the one before the cost of the tool. A whole job counts it by itself, because its price holds everything that the agent read.

## Step 9: measure what we already know

A thermometer is held into ice water before anybody trusts it. So one test measures three "tools" whose answer is known beforehand:

| Tool | What must come out | What came out |
|---|---|---|
| Copies the text | No change, every fact visible | [0%](../results/calibration.json "comparisons[arm=identity].metrics.tokens.geomean_change_pct"), [614](../results/calibration.json "comparisons[arm=identity].facts_kept") of [614](../results/calibration.json "comparisons[arm=identity].facts_wanted") |
| Takes only the spaces out of JSON | Shorter, every fact visible | [-31.8%](../results/calibration.json "comparisons[arm=jq-compact].metrics.tokens.geomean_change_pct"), [614](../results/calibration.json "comparisons[arm=jq-compact].facts_kept") of [614](../results/calibration.json "comparisons[arm=jq-compact].facts_wanted") |
| Keeps the first 400 characters | Much shorter, most facts gone | [-92.8%](../results/calibration.json "comparisons[arm=cut-400].metrics.tokens.geomean_change_pct"), [94](../results/calibration.json "comparisons[arm=cut-400].facts_kept") of [614](../results/calibration.json "comparisons[arm=cut-400].facts_wanted") |

When this test is wrong, no other result counts. When it is right, only the instrument is: it says nothing about any product.

## What one right result takes

**What.** For every whole job with a check: the tokens, the price and the time that a side used until it had one right result. All runs of a side are added up and divided by the number of its right results. A failed run counts above the line and not below it, because somebody paid for it. [An example by hand](STATISTICS.md#what-one-right-answer-takes) stands in the statistics, and [the seven exact rules](EXACT-RULES.md#how-one-right-result-is-counted) stand with all the others.

**What it does not say.** It treats a wrong result as something that somebody notices and pays for again. A wrong result that nobody notices costs more than that, and no division shows it. And a tool that gives up at once on the dearest jobs can improve this number. So the verdict about quality always stands beside it, and the page names the jobs that only one side ever got right ([`TestTheJobsThatOnlyOneSideSolvedAreNamed`](../internal/report/perright_test.go)).

**How it fits with the other numbers.** The typical change counts every project the same. Here a large job weighs more, as on a bill, so one can be below zero and the other above. [One number for each tool](WEIGHTS.md) also joins quality, price and time with fixed weights, and changes no verdict.

## What is compared with what

**A tool is compared only with the same work without it, and never with another tool that did other jobs.** An easy job leaves less to save than a hard one. So a difference between two percentages from different jobs can come from the jobs.

Medical reviews have the same rule: "If the A versus B and A versus C randomized trials differ with respect to their effect modifiers, then it would not be appropriate to make an indirect comparison" ([Cochrane](https://training.cochrane.org/handbook/current/chapter-11 "read 2026-12-24")). An effect modifier is anything that changes how much a treatment helps. Here that is the job.

Go linting is the exception. Without a linter there is nothing to compare, so vxc runs against golangci-lint, both on the same repositories and the same machines.

## Which test stands in front

When a page of the site has room for one test of a tool, it shows the first one by this order. A rule decides only when all rules before it leave a tie. The site has the rule as a program, and the files in `results` do not need it: they show every test.

1. The tool was used in at least one run. When nobody counted that, the test passes, and the page says "use of the tool not counted".
2. The test can reach a verdict: at least 6 independent items, counted among the items with a quality check when some have none.
3. It has whole jobs, and their results were checked.
4. It tests a newer version of the tool.
5. It also tries the simplest alternative or a side that does nothing.
6. It has more independent items.
7. Its result is less favourable for the tool.

The order runs over every test in which the tool did the same jobs against nothing installed, also a test that was made for another tool and in which this one was only a simpler way to beat. This holds for good and for bad news alike.

**The order looks at how a test was made, and only the last rule looks at its result, against the tool.** So no test can come to the front because it looks good.

**Where it could mislead:**

- **The agent used the tool in only some runs.** The test keeps all its runs, because they show what a buyer gets. Picking out the runs with the tool would compare easy jobs with hard ones. [The count](FINDINGS.md#whole-jobs-of-an-agent) stands beside the result, and [the limits](LIMITS.md#the-agent-may-leave-the-tool-unused) say what it means.
- **The agent never used the tool.** The test stays on the page with the words "installed, never used", and it is no win and no loss. When all tests of a tool are like this, none stands in front.
- **A test of whole jobs stands before a test of what the tool promises.** It says whether the tool pays off, and not whether the promise is kept. So that answer stands apart.

## How tokens are counted

Nobody outside can count the tokens of a current Claude model without asking its maker. So the tests of single texts count with two public vocabularies of another maker, and a saving is proven only when both agree ([`TestAVerdictNeedsBothTokenCounters`](../internal/stats/settle_test.go)). **The counts are not those of Claude.** For `rtk` on everyday commands the typical change is [-26.6%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") with one, [-26.3%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens_cl100k.geomean_change_pct") with the other and [-25.2%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.bytes.geomean_change_pct") in plain bytes. In no comparison of ours are the two vocabularies further apart than this many points:

```sh
jq -n '[inputs | .comparisons[]?.metrics | (.tokens.geomean_change_pct - .tokens_cl100k.geomean_change_pct)?] | map(fabs) | max * 10 | round / 10' results/*.json
```

```text
1.8
```

How far the tokens of Claude are from both, we have not measured. [More about it](TOKENS-AND-PRICE.md#the-tokens-of-a-single-text) stands with the price.

## The exact rules

[One page](EXACT-RULES.md) has every rule from the published measurements to the published numbers and words, exactly enough to write the program again. A second program, [`recount`](../recount/README.md), follows them and compares the published results with its own.
