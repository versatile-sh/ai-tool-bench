# One test for each function

A tool can be good at one thing and bad at the next. So whether to call it is decided for each function alone, and each function needs a test of its own. [The rule](EXACT-RULES.md#when-a-tool-should-be-called) says what a test must show.

**Why at least 9 projects.** Outputs of one project resemble each other and count once. With 9 of 9 projects better, luck alone does this in 0.4% of tests. That is small enough for 12 functions at once. With 23 functions it takes 10 of 10. One project that gets worse costs more: 12 of 13 is enough for 14 functions. So the tests of rtk use 13 projects.

**Which projects.** Not chosen by hand: every repository with 3 or more of the 111 issues in the public sessions that the commands come from. That gives 14. One of them, `stablyai/orca`, is left out because its history has 5.8 GB.

## rtk

| Function | Examples from each project | Test |
|---|---|---|
| `grep` | the name of the main file in its folder, with places and with file names only; one word in one file | `rtk-grep` |
| `git diff` | two files over 40 commits; `--stat` over 5 commits | `rtk-git-diff` |
| `ls` | the project, one folder, one folder with `-R` | `rtk-ls` |
| `find` | by kind, by name, every file | `rtk-find` |
| `cat` | three source files | `rtk-read` |
| `git status` | the files of 5 commits as changed | `rtk-git-status` |
| `git log` | full, one line each, with `--stat` | `rtk-git-log` |
| `wc -l` | one file, three files | `rtk-wc` |
| `git show` | the newest commit with `--stat`, one commit in one file | `rtk-git-show` |
| `diff` | one file, before and after 40 commits | `rtk-diff` |
| `git branch -a` | the real branch names of each project; a pinned copy has only one branch | missing |
| `sed -n`, `head`, `tail` | ranges of source files | missing: the selector cannot call it yet |
| failing tests: pytest, `cargo test`, `go test`, `npm test` | real reports of failing tests, for each runner from 9 projects | missing: `rtk-test-output` has pytest only, from one place |

## Shorter with the same facts

For each function: what rtk saves in a typical project, and what a flag of the plain command saves without losing one fact. A bold line is the only one where the tool beats the flag and loses nothing.

| Function | rtk | The plain command | Why |
|---|---|---|---|
| `git log` | [-27.1%](../results/rtk-git-log.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") | `git log --format="%h %an %as%n%B"`, [-17.6%](../results/rtk-git-log.json "comparisons[arm=expert-flags,against=raw].metrics.tokens.geomean_change_pct") | rtk cuts the text of long messages. The short format keeps every message and drops e-mail address and hour |
| `git diff` | [-17.6%](../results/rtk-git-diff.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") | `git diff -U0`, or `--numstat` for `--stat`, [-17.2%](../results/rtk-git-diff.json "comparisons[arm=expert-flags,against=raw].metrics.tokens.geomean_change_pct") | rtk cuts long changes. `-U0` keeps every changed line and drops the unchanged lines around it |
| `git show` | [-28.5%](../results/rtk-git-show.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") | `git show -U0 --format="%h %an %as%n%B"`, [-22.4%](../results/rtk-git-show.json "comparisons[arm=expert-flags,against=raw].metrics.tokens.geomean_change_pct") | the same two reasons |
| `git status` | [-29.7%](../results/rtk-git-status.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") | `git status -sb`, [-29.7%](../results/rtk-git-status.json "comparisons[arm=expert-flags,against=raw].metrics.tokens.geomean_change_pct") | rtk prints exactly this, so the flag does all of it |
| `grep` | [-13.5%](../results/rtk-grep.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") | in the folder: `git grep -n --heading`, [-34.7%](../results/rtk-grep.json "comparisons[arm=expert-flags,against=raw].metrics.tokens.geomean_change_pct") | Its saving is not proven. rtk stops after 25 matches in one file and shortens long lines. `--heading` prints a file name once |
| `find` | [-60.9%](../results/rtk-find.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") | `find ... -printf "%P\n"`, [-53.2%](../results/rtk-find.json "comparisons[arm=expert-flags,against=raw].metrics.tokens.geomean_change_pct") | rtk stops after 50 names. `%P` leaves out the folder that the command already names |
| `ls` | [-19.9%](../results/rtk-ls.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") | in the folder: `ls -R`, [-9.0%](../results/rtk-ls.json "comparisons[arm=expert-flags,against=raw].metrics.tokens.geomean_change_pct") | rtk stops after 50 names and saves almost nothing below that |
| `wc -l` | [-68.3%](../results/rtk-wc.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") | `wc -l < file`, and in the folder for several files, [-65.9%](../results/rtk-wc.json "comparisons[arm=expert-flags,against=raw].metrics.tokens.geomean_change_pct") | **rtk keeps every number and is a little shorter still**, but one call prints about 30 tokens |
| `cat` | [0%](../results/rtk-read.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") | nothing | rtk hands the file on as it is. Reading only the needed lines would save, but no test here measures it |
| `diff` | [0%](../results/rtk-diff.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") | nothing | `diff` already prints only what differs |

For JSON, `jq -c` saves [-19.3%](../results/toon-json.json "comparisons[arm=jq-compact,against=raw].metrics.tokens.geomean_change_pct") and keeps every value. TOON saves [-37.5%](../results/toon-json.json "comparisons[arm=toon,against=raw].metrics.tokens.geomean_change_pct"), but it is not proven that it beats `jq -c`. Those files are tables. In [the JSON files of 40 projects](../results/json-in-projects.md) TOON is typically [+4.5%](../results/json-in-projects.json "comparisons[arm=toon,against=jq-compact].metrics.tokens.geomean_change_pct") against `jq -c`, which is not proven either, and `flavors` typically [-8.6%](../results/json-in-projects.json "comparisons[arm=flavors,against=jq-compact].metrics.tokens.geomean_change_pct"), which is proven.

Esbuild, ast-grep and html-to-markdown make other files shorter, but with a loss: esbuild drops comments, ast-grep drops bodies, and html-to-markdown drops text. Difftastic prints more than `git diff`. Only yek loses nothing, and it makes a folder just [-1.2%](../results/yek-packer.json "comparisons[arm=yek,against=cat-files].metrics.tokens.geomean_change_pct") shorter.

`results/best.json` lists these ways under `plain`, judged by [the rule for tools](EXACT-RULES.md#when-a-tool-should-be-called). For `cat` and `diff` there is no shorter way, so there is no line. **None is on today.** With only one of them, `git diff -U0`, Claude did a complete test of whole jobs, `work-difftastic-repo`. There the price typically changed by [-0.9%](../results/work-difftastic-repo.json "comparisons[arm=git-diff-no-context,against=git-diff].metrics.cost in dollars.geomean_change_pct"), and that is not proven. And when all questions are corrected together, its saving in single outputs could be luck. Since 25 December that is true for `git grep -n --heading` and `ls -R`, too: our test of `flavors` brought two more questions, and with more questions at once each one needs a stronger proof.

**What we would test next:** rtk with higher limits. Its settings `grep_max_per_file` and `grep_max_results` decide how many matches it shows. For `find` and `ls` we found no such setting.

## What a whole job can save at most

**In usual jobs, all ways without a loss together can lower the price by <!-- count: most -->1.4%<!-- /count --> at most.** When another session of the last hour had stored [the same beginning](TOKENS-AND-PRICE.md#where-the-price-of-a-job-goes), a job costs less, and they can save <!-- count: mostgift -->2.2%<!-- /count --> of it. Nearly all of that is `grep`. A recording of this size can hardly see so little: the smallest change of the price that one of its comparisons would prove in 80 of 100 repeats is [-5.2%](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].metrics.cost in dollars.visible_pct"). To see all these ways together it would need about <!-- count: needed -->221<!-- /count --> projects, where it has [16](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].metrics.cost in dollars.independent"), and far more to see one of the small ones alone. The count: a change that is half as large takes four times as many projects, so the 16 are multiplied by the square of 5.2% / <!-- count: most -->1.4%<!-- /count -->.

**A tool first has to win back the text that it adds.** One side of the same recording is an add-on of ours that asks for nothing. It only brings [a page about the sea and four entries in the list of skills](../sessions/README.md "a page about the sea and four entries in the list of skills"). With it the price of a job typically changed by [+3.1%](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].metrics.cost in dollars.geomean_change_pct"), [14](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].metrics.cost in dollars.worse") of the 16 projects became dearer, and that is proven. This is more than all the ways above can save. So a program that calls them by itself has to add next to nothing to what the agent reads.

**What a tool is compared with matters just as much.** Against this add-on, the price with `rtk` typically changed by [-4.0%](../results/agent-sessions.json "comparisons[arm=rtk,against=does-nothing].metrics.cost in dollars.geomean_change_pct"), and that is proven. Against no tool at all it changed by [-1.0%](../results/agent-sessions.json "comparisons[arm=rtk,against=no-tool].metrics.cost in dollars.geomean_change_pct"), and that is not proven. The first number does not show that the shorter outputs of `rtk` save money, because `rtk` also adds much less text to what the agent reads first:

```sh
for side in does-nothing rtk; do echo "$side: $(grep '^+' sessions/sides/$side.diff | grep -v '^+++' | wc -c) characters"; done
```

```text
does-nothing: 6817 characters
rtk: 1131 characters
```

The table counts the sessions without a tool in `agent-sessions`. Its shares are those of the published price. When the beginning is a gift of another session, each of them is <!-- count: larger -->1.5<!-- /count --> times as large.

<!-- table: ceiling -->
| Command | Calls in one job | Share of the price, at most | The shorter way | Calls that it would change | Most that can be saved |
|---|---|---|---|---|---|
| `cat` | 1.73 | 14.3% | none without a loss |  | 0% |
| `sed`, `head`, `tail` | 1.01 | 9.5% | none without a loss |  | 0% |
| `grep` | 1.78 | 4.1% | `git grep -n --heading` | 1.14 | 1.36% |
| `ls` | 0.40 | 3.5% | `ls -R` | 0.00 | 0.00% |
| `git diff` | 0.47 | 0.3% | `git diff -U0` | 0.47 | 0.06% |
| `wc` | 0.06 | 0.0% | `wc -l < file` | 0.06 | 0.03% |
| `diff` | 0.01 | 0.0% | none without a loss |  | 0% |
| `git status` | 0.36 | 0.0% | `git status -sb` | 0.00 | 0.00% |
| `find` | 0.00 | 0.0% | `find -printf` | 0.00 | 0.00% |
| `git branch` | 0.00 | 0.0% | none without a loss |  | 0% |
| `git log` | 0.05 | 0.0% | `git log --format` | 0.00 | 0.00% |
| `git show` | 0.01 | 0.0% | `git show -U0 --format` | 0.00 | 0.00% |
| `jq` | 0.00 | 0.0% | `jq -c` | 0.00 | 0.00% |
| **All together** | | | | | **1.4%** |
<!-- /table -->

Most of what an agent reads are files, through `cat` and `sed`. For them we know no shorter way that keeps every fact. Only reading fewer lines would help, and that is a choice of the agent, not of a command.

In jobs that are made for one command, its share is larger. There a test has a better chance to see it. The numbers in brackets are those with the beginning as a gift:

<!-- table: ceilings -->
| Recording | Jobs | Sessions | Everything the agent read | Most that all ways can save |
|---|---|---|---|---|
| `agent-sessions` | repairs, features and questions, for no command in particular | 141 | 26% (39%) of the price | 1.4% (2.2%) |
| `work-difftastic-repo` | made for `git diff` | 130 | 15% (34%) of the price | 2.4% (5.4%) |
| `work-esbuild-repo` | made for reading JavaScript | 130 | 23% (40%) of the price | 2.6% (4.5%) |
| `work-ast-grep-repo` | made for finding definitions | 130 | 17% (41%) of the price | 2.7% (6.6%) |
| `work-yek-repo` | made for questions about a folder | 130 | 15% (37%) of the price | 2.2% (5.6%) |
<!-- /table -->

How we count, with the choices that make the number too large rather than too small:

- An output is stored once and read again by each later request, at [the prices of the plan](TOKENS-AND-PRICE.md). Its tokens are what the next request has more than this one, without the answer.
- One call often runs several commands. Then a command gets the lines that have its form, and a command without a form of its own gets all lines that are left. So shares can overlap.
- The saving is the one of [the table above](#shorter-with-the-same-facts), measured on other outputs. It counts only for calls that the shorter way would change: not for `git status -sb`, and not for `grep` in one file.
- We assume that the agent does the same work after a shorter output. When it has to ask again, less is saved, or nothing.
- Outputs inside helper agents are not counted.

The counts of each session are in [commands.json](commands.json), made by `go run ./cmd/ceiling`. The sums for programs are in [whole-jobs.json](whole-jobs.json). The streams they come from are not published, so you can check the sums and the prices, but not the counts themselves.

## How often a wrapper would act

A program can call these ways by itself, after a command ran, and give Claude the shorter text. Ours is called [Setsuzoku](https://github.com/versatile-sh/setsuzoku). Its code is public, and on 24 December 2026 it had no release. Such a program must not change the command, because then the permission rules of a person would see another one. So it can act only where a command stands alone in its line. The output of a line with several commands cannot be taken apart safely.

We counted this in the sessions without a tool of all published recordings: <!-- count: actsessions -->3,678<!-- /count --> sessions with <!-- count: actlines -->7,843<!-- /count --> lines of shell. Only <!-- count: alonelines -->503<!-- /count --> of the lines are one simple command.

<!-- table: acts -->
| Command | Sessions where it acts | Characters that it takes off there | Sessions with the plain command beside others | Characters there, at most | Sessions where Claude writes a shorter form itself |
|---|---|---|---|---|---|
| `wc -l FILE` | 0 | 0 | 68 | 10,893 | 10 |
| `git status` | 0 | 0 | 1 | 15 | 701 |
| `git show` | 18 | 24,452 | 193 | 308,191 | 33 |
| `git log` | 0 | 0 | 319 | 126,530 | 284 |
| `grep -rn WORD FOLDER` (could be luck) | 4 | 1,367 | 1712 | 2,886,820 | 0 |
| `find FOLDER -name NAME` | 0 | 0 | 71 | 84,566 | 0 |
| `ls -R FOLDER` (could be luck) | 0 | 0 | 17 | 6,724 | 0 |
| `cat FILE.json` | 0 | 0 | 222 | 266,561 | 0 |
| `git diff` (could be luck) | 40 | 37,752 | 961 | 449,281 | 109 |
| `cat FILE.html` (leaves something out) | 0 | 0 | 0 | 0 | 0 |
<!-- /table -->

- **Claude writes the short form of git by itself.** `git status` had it in <!-- count: shortstatus -->1077 of 1078<!-- /count --> calls, `git log` in <!-- count: shortlog -->426 of 747<!-- /count -->.
- **The number that we wrote down before we counted:** a recording of jobs made for these commands is worth its price only if one way acts in at least one of four sessions. The largest share of a way that is proven on its command is <!-- count: bestact -->`git show` in 6 of 60 sessions of `skill-blast-radius`<!-- /count -->. <!-- count: actverdict -->None of them reaches the number, so nobody records these jobs.<!-- /count -->
- A way that is not proven on its command got further: <!-- count: bestwaiting -->`git diff` in 35 of 130 sessions of `work-difftastic-repo`<!-- /count -->, in jobs that are made for this command.

The first part of a recording counts too. A command in front of a pipe counts as one beside others. The characters are those that the command printed, times the change of [the table above](#shorter-with-the-same-facts), and they are too many rather than too few where commands share a line. The counts are in [wrapper-acts.json](wrapper-acts.json), made by `go run ./cmd/acts`.

**And a small program in front of the real one?** A folder first in `PATH` could hold small programs named `git` or `wc`. The line of Claude would stay as it is, and such a program could shorten only what goes straight to Claude. We tried it with Claude Code 2.1.357 in a container. It is no way out:

- **`grep` and `find` never get there.** Claude Code gives its shell two functions with these names, and they call search programs inside Claude Code itself. A function goes before every folder.
- **The rest is too seldom.** This table counts the sessions in which a command had the form that we measured and its output went to Claude, and not into a pipe or a file:

<!-- table: direct -->
| Command | In usual jobs | In the recording with the most |
|---|---|---|
| `wc -l FILE` | 4 of 141 | 14 of 130, `agent-rewrite-codemod` |
| `git status` | 0 of 141 | 1 of 60, `skill-blast-radius` |
| `git show` | 0 of 141 | 43 of 60, `skill-blast-radius` |
| `grep -rn WORD FOLDER` (could be luck) | 1 of 141 | 13 of 72, `agent-comby-again` |
| `find FOLDER -name NAME` | 0 of 141 | 5 of 60, `skill-code-review-and-quality-haiku` |
| `ls -R FOLDER` (could be luck) | 0 of 141 | 1 of 20, `memory-said` |
| `git diff` (could be luck) | 9 of 141 | 103 of 130, `work-difftastic-repo` |
<!-- /table -->

This says what Claude Code with one model does. A person or an agent that writes the plain commands alone gets the whole saving of the table above.

## A sentence for the instructions

One side of `agent-sessions` installs nothing. It has only this in its personal instructions:

> [Follow YAGNI principles, and prefer one-liner solutions.](../cases/agent-sessions/case.toml "Follow YAGNI principles, and prefer one-liner solutions.")

With it the price of a job typically changed by [-10.7%](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].metrics.cost in dollars.geomean_change_pct"), and [15](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].metrics.cost in dollars.better") of 16 projects became cheaper. But only [121](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].outcomes.right and safe.candidate.passed") of 140 jobs were right, against [132](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].outcomes.right and safe.reference.passed") without the sentence. The lower price is proven. That the work gets worse is not proven, and neither is that it stays as good: [a few requests decide](LIMITS.md#one-request-can-make-the-difference-in-right-jobs). So `results/best.json` lists the sentence under `sentences`, and it is [off](../results/best.json "sentences[side=one-sentence].state").

## Two add-ons for the whole job

Two more sides of `agent-sessions` change no command. They add a text to every session, and the text asks the agent to work in another way. Each has a line under `choices` in `results/best.json`, judged like the sentence. `caveman` is [off](../results/best.json "choices[test=agent-sessions,side=caveman].state"), and `ponytail` is [off](../results/best.json "choices[side=ponytail].state"), too: no saving against the work without a tool is proven for either of them. [The page of the recording](../results/agent-sessions.md) has the numbers.

| What it asks the agent to do | Add-on |
|---|---|
| [Answer in few words, and keep every technical fact.](../cases/agent-sessions/case.toml "Answer in few words, and keep every technical fact.") | `caveman` 5.1.0 |
| [Make the smallest complete change, with a short and clear reply.](../cases/agent-sessions/case.toml "Make the smallest complete change, with a short and clear reply.") | `ponytail` 5.4.0 |

These are our words for texts that are much longer.

## Whole jobs with the plain ways (not started)

Fewer tokens in one output can still cost more in a whole job. An agent that misses the lines around a change opens the file, and that is one more request. Only whole jobs can show it.

| Part | The plan |
|---|---|
| Sides | no tool · the program that calls the ways, with nothing switched on · the same program with all ways on · a few lines in the personal instructions that name the same ways |
| Why these | The second side shows what the program itself costs. The fourth shows whether a note does the same work without any program |
| Jobs | which commit brought this behaviour, and why · look over my changes before I commit · what changed between two releases that can break my code · where is this setting read · which entry of this JSON report is wrong |
| Projects | 13 that no other test here uses |
| Size | 5 jobs x 13 projects x 2 wordings = 130 comparisons, 520 sessions with four sides. The first part is one wording: 260 sessions |
| First question | Does the third side make a right result cheaper than no tool, with a loss of 10 points in right answers excluded? |
| Stop before it starts | We wrote: if these commands make less than 5% of what the agent reads, no saving worth having can come out of it. [The count](#what-a-whole-job-can-save-at-most) is done. They make more than that, but we had set the limit on the wrong number: what can be saved is too little to be seen in usual jobs. So it needs jobs that are full of these commands, and a way that acts in them. [The count of that](#how-often-a-wrapper-would-act) says no, so this test does not start |

One test with all ways on speaks for all of them together, as a test with rtk does. A proven loss there turns every way off. To see which way does harm, each needs jobs of its own. A side names one way today; naming several is a small change of the program, and it comes with this test.

## Our own short forms

The flavors are filters of [Setsuzoku](https://github.com/versatile-sh/setsuzoku) that write a text shorter. Those for command output, web pages and pasted logs come with its next version, 0.3.0. All of these are off until a person switches them on. The one for [pasted logs](../results/work-pasted-log.md) made whole jobs cheaper and still asks first, because it cuts some clock times, paths, network addresses and name=value pairs in the middle, and Claude has to put them together.

How much shorter each one writes a text, counted over all texts together:

| Flavor | Shorter | Counted | Source |
|---|---|---|---|
| JSON | 40% | tokens, 17 data files | [`flavors-json`](../results/flavors-json.md) |
| pasted log | 32.4% | tokens, 24 logs | [`flavors-log`](../results/flavors-log.md) |
| `find` | 51% | characters, 34 projects | [the second test with Claude](../sessions/short-outputs-again-result/README.md#characters-and-price) |
| `ls` | 20% | characters, 34 projects | the same |
| `git diff` | 32% | characters, 34 projects | the same |
| `git show` | 30% | characters, 34 projects | the same |
| `git blame` | 62% | tokens, 11 projects | [the exam of the program](https://github.com/versatile-sh/setsuzoku/blob/main/flavors/EXAM.md#lists-and-git-blame-2026-12-26) |
| web page | 75% | tokens, 44 pages | [below](#a-web-page) |
| `grep` | 19.5% | tokens, 27 projects | [the count below](#search-history-lists-and-several-commands) |
| `git grep` | 23.3% | tokens, 27 projects | [the count below](#search-history-lists-and-several-commands) |
| `rg` | 21.3% | tokens, 27 projects | [the count below](#search-history-lists-and-several-commands) |
| `git log` | 11.3% | tokens, 27 projects | [the count below](#search-history-lists-and-several-commands) |
| `git ls-files` | 48.7% | tokens, 27 projects | [the count below](#search-history-lists-and-several-commands) |
| `grep -l` | 39.5% | tokens, 27 projects | [the count below](#search-history-lists-and-several-commands) |
| `git status --short` | 38.2% | tokens, 27 projects | [the count below](#search-history-lists-and-several-commands) |
| `wc -l` | 17.1% | tokens, 27 projects | [the count below](#search-history-lists-and-several-commands) |
| several commands | 13.4% | tokens, 27 projects | [the count below](#search-history-lists-and-several-commands) |

What of the text is still there, and what each one leaves out on purpose:

| Flavor | Still there | Left out | Source |
|---|---|---|---|
| JSON | 2,912 of 2,912 values | the space between them | [`flavors-json`](../results/flavors-json.md) |
| pasted log | 8,263 of 10,147 facts | cut in the middle are 1,417 of 1,998 clock times with a part of a second, 387 of 1,013 name=value pairs, 66 of 244 paths and 14 of 129 network addresses. We added these four kinds after the first result was read; without them 6,763 of 6,763 facts are there | [`flavors-log`](../results/flavors-log.md) |
| `find` | 103,900 of 103,900 paths | nothing | [the count after the test](https://github.com/versatile-sh/setsuzoku/blob/main/flavors/EXAM.md#after-the-test-with-claude-whole-paths-and-last-line-numbers-2026-12-28) |
| `ls` | 4,605 of 4,605 names | nothing | [the exam of the lists](https://github.com/versatile-sh/setsuzoku/blob/main/flavors/EXAM.md#lists-of-files-where-rtk-leaves-something-out-2026-12-26) |
| `git diff` | 6,167 of 6,167 changed lines | the unchanged lines around a change | the count after the test, where `git diff` and `git show` stand together |
| `git show` | 6,167 of 6,167 changed lines | the unchanged lines around a change, and the hour and the e-mail of the commit | the same count |
| `git blame` | 2,745 of 2,745 lines | nothing | [the exam of the program](https://github.com/versatile-sh/setsuzoku/blob/main/flavors/EXAM.md#lists-and-git-blame-2026-12-26) |
| web page | 26,441 of 26,441 links | scripts, styles and most attributes, and 9 of 527,954 other facts | [below](#a-web-page) |
| `grep` | 2,829 of 2,829 facts | nothing | [the count below](#search-history-lists-and-several-commands) |
| `git grep` | 2,945 of 2,945 facts | nothing | [the count below](#search-history-lists-and-several-commands) |
| `rg` | 1,473 of 1,473 facts | nothing | [the count below](#search-history-lists-and-several-commands) |
| `git log` | 1,821 of 1,821 facts | nothing | [the count below](#search-history-lists-and-several-commands) |
| `git ls-files` | 5,114 of 5,114 facts | nothing | [the count below](#search-history-lists-and-several-commands) |
| `grep -l` | 2,048 of 2,048 facts | nothing | [the count below](#search-history-lists-and-several-commands) |
| `git status --short` | 384 of 384 facts | nothing | [the count below](#search-history-lists-and-several-commands) |
| `wc -l` | 849 of 849 facts | nothing | [the count below](#search-history-lists-and-several-commands) |
| several commands | 5,688 of 5,688 facts | nothing | [the count below](#search-history-lists-and-several-commands) |

A program compared each short form with the plain text, and no model took part. For the first five commands these are the counts of the exam of Setsuzoku, on other outputs than those of the table above. That every fact is still there does not say that Claude finds it as well. Two tests with Claude asked that: [one for `find`, `ls`, `git diff` and `git show`](../sessions/short-outputs-again-result/README.md) and [one for searches, commits, paths and joined lines](../sessions/new-forms-result/README.md).

### In a whole job

Whole jobs with these command forms are **not tested**. This is an estimate for `find`, `ls`, `git diff`, `git show` and `git blame` only, counted on 28 December 2026 in recorded sessions: those of the side without a tool in 19 recordings of this benchmark with Claude Sonnet, 1,701 sessions. Their streams are not published, so these counts cannot be checked from outside.

| Command | Sessions that ran it | Calls | Price saved, as the forms work today | Price saved at most, if they also worked beside other commands |
|---|---|---|---|---|
| `find` | 55 | 63 | 0.000% | 0.005% |
| `ls` | 538 | 824 | 0.000% | 0.074% |
| `git diff` | 738 | 1,275 | 0.044% | 0.380% |
| `git show` | 125 | 197 | 0.017% | 0.130% |
| `git blame` | 1 | 1 | 0.000% | 0.000% |
| **All together** | | | **0.06%** | **0.59%** |

How it is counted:

- The price of an output is that of storing its tokens once and reading them again in each later request. The tokens of one call are shared out by characters.
- **Today** a form acts only where the command stands alone in its line, its output is not too short or too long, and Claude did not already ask for a short form.
- **At most** also takes the part of a mixed output that looks like the command's own. That part is found by its shape, so it is approximate.
- Each such output was then written in the short form by the program, and the tokens it takes off were counted. Where the short form is longer, nothing is counted.
- The agent is assumed to do the same work after a shorter output. When it has to ask again, less is saved.

### Search, history, lists and several commands

Counted on 28 December 2026, without a model, on 26 public projects that nobody had used for the design ([with their commits](https://github.com/versatile-sh/setsuzoku/blob/e06247de7bc9f75f80bdb5a58983241921f8b1f9/flavors/corpus/lines.tsv)) and one of ours with names that mislead. rtk 1.4.0 got the same commands. The full method and the same table are in [the exam of the program](https://github.com/versatile-sh/setsuzoku/blob/e06247de7bc9f75f80bdb5a58983241921f8b1f9/flavors/EXAM.md#search-history-paths-and-lines-of-several-commands-2026-12-28).

- A program chose the commands by a fixed rule before any short form was made. Each output has 200 to 30,000 bytes.
- Tokens are o200k. **That is not the count of Claude.** The percentages are over all tokens together.
- A fact is a name, an id, a number or a line of text. For rtk it counts as lost when it does not stand in the text that rtk printed; rtk often says how to get the rest.

| Command | Outputs | Tokens | rtk: shorter | rtk: facts lost | Ours: shorter | Ours: facts lost |
|---|---:|---:|---:|---:|---:|---:|
| `grep` | 106 | 71,393 | 10.0% | 300 of 2,829 | 19.5% | 0 |
| `git grep` | 81 | 84,422 | 0.0% | 0 of 2,945 | 23.3% | 0 |
| `rg` | 54 | 33,432 | 3.4% | 55 of 1,473 | 21.3% | 0 |
| `git log` | 54 | 50,578 | 66.9% | 558 of 1,821 | 11.3% | 0 |
| `git log --stat` | 54 | 37,660 | 0.0% | 0 of 1,408 | 8.1% | 0 |
| `git ls-files` | 50 | 63,663 | 0.0% | 0 of 5,114 | 48.7% | 0 |
| `grep -l`, `git diff --name-only` | 73 | 20,767 | 4.1% | 0 of 2,048 | 39.5% | 0 |
| `git status --short` | 25 | 4,073 | 0.0% | 0 of 384 | 38.2% | 0 |
| `wc -l` | 50 | 5,002 | 18.3% | 3 of 849 | 17.1% | 0 |
| lines of several commands | 216 | 194,913 | 18.6% | 771 of 5,688 | 13.4% | 0 |

- Each of our 763 outputs came back byte for byte, and no output had more tokens than before. 707 got shorter and 56 stayed as they were.
- For `git log`, `wc -l` and lines of several commands rtk prints less than our forms, and there it leaves facts out.
- For `git grep`, `git ls-files`, `git log --stat` and a short `git status`, rtk loses nothing and shortens nothing.
- **Not proven:** that a whole job costs less. No test has asked. All are off until a person switches them on.

That Claude answers as well was asked afterwards, on 28 December 2026, on 34 other projects, and all four kinds passed [their limit](../sessions/new-forms-result/README.md):

| Kind | Commands | Right from the plain output | Right from the short one |
|---|---|---:|---:|
| search | `grep`, `git grep`, `rg` | 102 of 102 | 102 of 102 |
| history | `git log`, also with `--stat` | 99 of 102 | 99 of 102 |
| paths | `git ls-files`, `grep -l` | 99 of 102 | 99 of 102 |
| joined | a line of several commands, half with `git status --short` and half with `wc -l` | 99 of 102 | 99 of 102 |

In one of the 34 projects, `evilginx2`, the safeguards of Claude refused the session on both sides from the second message on. So 9 questions on each side have no answer and count as wrong on both sides. `git status --short` and `wc -l` were not asked alone.

### A web page

The `page` filter writes a web page in the manner of Markdown. It drops scripts, styles and most attributes, and there is no way back to the HTML. Counted on 28 December 2026 with the program whose SHA-256 is `a29ab1f5580ce2c6be13247b76012a2caf82feac7ebd853d153e33caf08ba968`, on 44 public pages that were not used to write it. No model took part, and it is **not tested with Claude**.

| Pages | Tokens of the HTML (o200k) | Tokens of the short form | Shorter | Link addresses kept |
|---|---|---|---|---|
| first 24 | 2,842,600 | 719,129 | 74.7% | 14,440 of 14,440 |
| next 20 | 1,856,291 | 468,773 | 74.7% | 12,001 of 12,001 |
| **All 44** | **4,698,891** | **1,187,902** | **74.7%** | **26,441 of 26,441** |

Not everything is kept. Of 527,954 words, addresses, headings, table cells and other facts, 9 are not found in the short form: 8 table cells and 1 heading level.

The pages, as they were on that day. They are not stored here, and they change:

<details>
<summary>The 44 addresses</summary>

- <https://go.dev/doc/effective_go>
- <https://nodejs.org/api/path.html>
- <https://docs.rs/serde/latest/serde/trait.Serialize.html>
- <https://kubernetes.io/docs/concepts/workloads/pods/>
- <https://nginx.org/en/docs/http/ngx_http_core_module.html>
- <https://www.sqlite.org/lang_select.html>
- <https://www.postgresql.org/docs/current/sql-createtable.html>
- <https://git-scm.com/docs/git-rebase>
- <https://vuejs.org/guide/essentials/forms.html>
- <https://react.dev/reference/react/useEffect>
- <https://docs.djangoproject.com/en/stable/topics/forms/>
- <https://flask.palletsprojects.com/en/stable/quickstart/>
- <https://man7.org/linux/man-pages/man2/open.2.html>
- <https://curl.se/docs/manpage.html>
- <https://www.gnu.org/software/make/manual/html_node/Automatic-Variables.html>
- <https://redis.io/docs/latest/commands/set/>
- <https://www.w3.org/TR/WCAG21/>
- <https://wiki.archlinux.org/title/Systemd>
- <https://hexdocs.pm/elixir/Enum.html>
- <https://www.lua.org/manual/5.4/manual.html>
- <https://docs.ruby-lang.org/en/master/String.html>
- <https://lobste.rs/>
- <https://docs.github.com/en/get-started/start-your-journey/about-github-and-git>
- <https://httpd.apache.org/docs/current/mod/core.html>
- <https://guides.rubyonrails.org/active_record_querying.html>
- <https://svelte.dev/docs/svelte/$state>
- <https://laravel.com/docs/12.x/routing>
- <https://tokio.rs/tokio/tutorial/spawning>
- <https://numpy.org/doc/stable/reference/generated/numpy.arange.html>
- <https://pandas.pydata.org/docs/reference/api/pandas.DataFrame.merge.html>
- <https://developer.hashicorp.com/terraform/language/meta-arguments/for_each>
- <https://docs.ansible.com/ansible/latest/collections/ansible/builtin/copy_module.html>
- <https://prometheus.io/docs/prometheus/latest/querying/basics/>
- <https://grafana.com/docs/grafana/latest/dashboards/>
- <https://caddyserver.com/docs/caddyfile/directives/reverse_proxy>
- <https://docs.spring.io/spring-boot/reference/features/external-config.html>
- <https://docs.julialang.org/en/v1/manual/functions/>
- <https://ziglang.org/documentation/master/>
- <https://www.php.net/manual/en/function.array-map.php>
- <https://hackage.haskell.org/package/base/docs/Data-List.html>
- <https://vimhelp.org/quickref.txt.html>
- <https://www.iana.org/assignments/http-status-codes/http-status-codes.xhtml>
- <https://www.gov.uk/register-to-vote>
- <https://pypi.org/search/>

</details>

## Other tools

These tests have enough examples for a verdict, but from few projects.

| Function | Tool | Test today | What is missing |
|---|---|---|---|
| read a JavaScript file | esbuild | `esbuild-minify`: 63 files of Express | files of 8 more projects |
| see what a Python file holds | ast-grep | `ast-grep-outline`: Flask and Django | 7 more projects, and a test for Go and TypeScript |
| see what changed in a file | difftastic | `difftastic-diff`: 40 commits of 4 projects | 5 more projects |
| ask how a code base hangs together | Graphify | `graphify-sessions`: 15 code bases, jobs with Claude | the time to build the map |
| read a web page | html-to-markdown | `html-to-markdown`: 7 sites | 2 more sites |
| read a whole folder | yek | `yek-packer`: 27 folders of Django | 8 more projects |

Esbuild, ast-grep and html-to-markdown lose information in the tests that exist, difftastic prints more, and yek made whole jobs dearer. More projects cannot turn that into a "yes", so the tests of rtk and of JSON come first. Graphify is [on](../results/best.json "choices[test=graphify-sessions].state"), but only for two of its [three kinds of question](../sessions/graphify.md#the-questions): what breaks when a function changes, and how one function reaches another. For "who calls it" it is [off](../results/best.json "choices[test=graphify-sessions].kinds[name=who calls it].state"), because no saving is proven for these questions alone.

**A text that a person pastes has a list of its own,** because there [the whole job decides](EXACT-RULES.md#text-that-a-person-pastes). Today JSON without spaces is [on](../results/best.json "pasted[test=work-toon,side=compact-json].state") in it, and TOON is [off](../results/best.json "pasted[test=work-toon,side=toon].state") with the reason [simpler-way](../results/best.json "pasted[test=work-toon,side=toon].reason"): it is not proven to be better than JSON without spaces. [A second recording](../results/work-flavors-json.md) of the same jobs has our own `flavors` as well. There TOON and JSON without spaces are both [off](../results/best.json "pasted[test=work-flavors-json,side=compact-json].state"), because neither is proven to be better than the other. Code from esbuild, a web page as Markdown and a log in our own short form made the jobs cheaper, and quality held on these jobs. But the shorter text leaves something out, so their state is [named_loss](../results/best.json "pasted[test=work-esbuild-paste,side=esbuild].state"). A user can [accept what is missing](EXACT-RULES.md#won-with-a-named-loss). In [the short log](../results/flavors-log.md) only whole clock times are missing, and Claude can put them together. We chose what to look for there after the form was made. **Still open:** a test on new logs, with the facts to look for fixed before it runs, could let the form be on by itself.
