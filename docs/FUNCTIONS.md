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

For JSON, `jq -c` saves [-19.3%](../results/toon-json.json "comparisons[arm=jq-compact,against=raw].metrics.tokens.geomean_change_pct") and keeps every value. TOON saves [-37.5%](../results/toon-json.json "comparisons[arm=toon,against=raw].metrics.tokens.geomean_change_pct"), but it is not proven that it beats `jq -c`.

None of the tools that we tested makes the other files shorter without a loss: esbuild drops comments, ast-grep drops bodies, html-to-markdown and yek drop text, and difftastic prints more than `git diff`.

`results/best.json` lists these ways under `plain`, judged by [the rule for tools](EXACT-RULES.md#when-a-tool-should-be-called). For `cat` and `diff` there is no shorter way, so there is no line. **None is on today**, because Claude did no complete test of whole jobs with one of them. For `git diff -U0` the first part of such a test exists, `work-difftastic-repo`. But when all questions are corrected together, its saving in single outputs could be luck.

**What we would test next:** rtk with higher limits. Its settings `grep_max_per_file` and `grep_max_results` decide how many matches it shows. For `find` and `ls` we found no such setting.

## What a whole job can save at most

**In usual jobs, all ways without a loss together can lower the price by <!-- count: most -->2.2%<!-- /count --> at most.** Nearly all of that is `grep`. A recording of this size can hardly see so little: the smallest change of the price that one of its comparisons would prove in 80 of 100 repeats is [-5.2%](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].metrics.cost in dollars.visible_pct"). To see all these ways together it would need about <!-- count: needed -->90<!-- /count --> projects, where it has [16](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].metrics.cost in dollars.independent"), and far more to see one of the small ones alone. The count: a change that is half as large takes four times as many projects, so the 16 are multiplied by the square of 5.2 / 2.2.

**A tool first has to win back the text that it adds.** One side of the same recording is an add-on of ours that asks for nothing. It only brings [a page about the sea and four entries in the list of skills](../sessions/README.md "a page about the sea and four entries in the list of skills"). With it the price of a job typically changed by [+3.1%](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].metrics.cost in dollars.geomean_change_pct"), [14](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].metrics.cost in dollars.worse") of the 16 projects became dearer, and that is proven. This is more than all the ways above can save. So a program that calls them by itself has to add next to nothing to what the agent reads.

**What a tool is compared with matters just as much.** Against this add-on, the price with `rtk` typically changed by [-4.0%](../results/agent-sessions.json "comparisons[arm=rtk,against=does-nothing].metrics.cost in dollars.geomean_change_pct"), and that is proven. Against no tool at all it changed by [-1.0%](../results/agent-sessions.json "comparisons[arm=rtk,against=no-tool].metrics.cost in dollars.geomean_change_pct"), and that is not proven. The first number does not show that the shorter outputs of `rtk` save money, because `rtk` also adds much less text to what the agent reads first:

```sh
for side in does-nothing rtk; do echo "$side: $(grep '^+' sessions/sides/$side.diff | grep -v '^+++' | wc -c) characters"; done
```

```text
does-nothing: 6817 characters
rtk: 1131 characters
```

The table counts the sessions without a tool in `agent-sessions`.

<!-- table: ceiling -->
| Command | Calls in one job | Share of the price, at most | The shorter way | Calls that it would change | Most that can be saved |
|---|---|---|---|---|---|
| `cat` | 1.73 | 21.7% | none without a loss |  | 0% |
| `sed`, `head`, `tail` | 1.01 | 14.4% | none without a loss |  | 0% |
| `grep` | 1.78 | 6.3% | `git grep -n --heading` | 1.14 | 2.06% |
| `ls` | 0.40 | 5.3% | `ls -R` | 0.00 | 0.00% |
| `git diff` | 0.47 | 0.5% | `git diff -U0` | 0.47 | 0.09% |
| `wc` | 0.06 | 0.1% | `wc -l < file` | 0.06 | 0.04% |
| `diff` | 0.01 | 0.0% | none without a loss |  | 0% |
| `git status` | 0.36 | 0.0% | `git status -sb` | 0.00 | 0.00% |
| `find` | 0.00 | 0.0% | `find -printf` | 0.00 | 0.00% |
| `git branch` | 0.00 | 0.0% | none without a loss |  | 0% |
| `git log` | 0.05 | 0.0% | `git log --format` | 0.00 | 0.00% |
| `git show` | 0.01 | 0.0% | `git show -U0 --format` | 0.00 | 0.00% |
| `jq` | 0.00 | 0.0% | `jq -c` | 0.00 | 0.00% |
| **All together** | | | | | **2.2%** |
<!-- /table -->

Most of what an agent reads are files, through `cat` and `sed`. For them we know no shorter way that keeps every fact. Only reading fewer lines would help, and that is a choice of the agent, not of a command.

In jobs that are made for one command, its share is larger. There a test has a better chance to see it:

<!-- table: ceilings -->
| Recording | Jobs | Sessions | Everything the agent read | Most that all ways can save |
|---|---|---|---|---|
| `agent-sessions` | repairs, features and questions, for no command in particular | 141 | 39% of the price | 2.2% |
| `work-difftastic-repo` | made for `git diff` | 65 | 34% of the price | 5.3% |
| `work-esbuild-repo` | made for reading JavaScript | 65 | 40% of the price | 4.5% |
| `work-ast-grep-repo` | made for finding definitions | 130 | 41% of the price | 6.6% |
| `work-yek-repo` | made for questions about a folder | 130 | 37% of the price | 5.6% |
<!-- /table -->

How we count, with the choices that make the number too large rather than too small:

- An output is stored once and read again by each later request, at [the prices of the plan](TOKENS-AND-PRICE.md). Its tokens are what the next request has more than this one, without the answer.
- One call often runs several commands. Then a command gets the lines that have its form, and a command without a form of its own gets all lines that are left. So shares can overlap.
- The saving is the one of [the table above](#shorter-with-the-same-facts), measured on other outputs. It counts only for calls that the shorter way would change: not for `git status -sb`, and not for `grep` in one file.
- We assume that the agent does the same work after a shorter output. When it has to ask again, less is saved, or nothing.
- Outputs inside helper agents are not counted.

The counts of each session are in [commands.json](commands.json), made by `go run ./cmd/ceiling`. The sums for programs are in [whole-jobs.json](whole-jobs.json). The streams they come from are not published, so you can check the sums and the prices, but not the counts themselves.

## How often a wrapper would act

A program can call these ways by itself, after a command ran, and give Claude the shorter text. It must not change the command, because then the permission rules of a person would see another one. So it can act only where a command stands alone in its line. The output of a line with several commands cannot be taken apart safely.

We counted this in the sessions without a tool of all published recordings: <!-- count: actsessions -->993<!-- /count --> sessions with <!-- count: actlines -->2,108<!-- /count --> lines of shell. Only <!-- count: alonelines -->107<!-- /count --> of the lines are one simple command.

<!-- table: acts -->
| Command | Sessions where the wrapper acts | Characters that it takes off there | Sessions with the plain command beside others | Characters there, at most | Sessions where Claude writes a shorter form itself |
|---|---|---|---|---|---|
| `wc -l FILE` | 0 | 0 | 20 | 4,084 | 3 |
| `git status` | 0 | 0 | 0 | 0 | 147 |
| `git show` | 0 | 0 | 18 | 19,229 | 2 |
| `git log` | 0 | 0 | 27 | 10,570 | 75 |
| `grep -rn WORD FOLDER` | 1 | 302 | 598 | 926,134 | 0 |
| `find FOLDER -name NAME` | 0 | 0 | 26 | 24,186 | 0 |
| `ls -R FOLDER` | 0 | 0 | 2 | 828 | 0 |
| `cat FILE.json` | 0 | 0 | 73 | 84,084 | 0 |
| `git diff` (could be luck) | 17 | 16,010 | 280 | 148,830 | 34 |
| `cat FILE.html` (leaves something out) | 0 | 0 | 0 | 0 | 0 |
<!-- /table -->

- **Claude writes the short form of git by itself.** `git status` had it in <!-- count: shortstatus -->234 of 234<!-- /count --> calls, `git log` in <!-- count: shortlog -->82 of 109<!-- /count -->.
- **The number that we wrote down before we counted:** a recording of jobs made for these commands is worth its price only if one way acts in at least one of four sessions. The largest share of a way that is proven on its command is <!-- count: bestact -->`grep -rn WORD FOLDER` in 1 of 67 sessions of `graphify-sessions`<!-- /count -->. <!-- count: actverdict -->None of them reaches the number, so nobody records these jobs.<!-- /count -->
- A way that is not proven on its command got further: <!-- count: bestwaiting -->`git diff` in 17 of 65 sessions of `work-difftastic-repo`<!-- /count -->, in jobs that are made for this command.

The first part of a recording counts too. A command in front of a pipe counts as one beside others. The characters are those that the command printed, times the change of [the table above](#shorter-with-the-same-facts), and they are too many rather than too few where commands share a line. The counts are in [wrapper-acts.json](wrapper-acts.json), made by `go run ./cmd/acts`.

This says what Claude Code with one model does. A person or an agent that writes the plain commands alone gets the whole saving of the table above.

## A sentence for the instructions

One side of `agent-sessions` installs nothing. It has only this in its personal instructions:

> [Follow YAGNI principles, and prefer one-liner solutions.](../cases/agent-sessions/case.toml "Follow YAGNI principles, and prefer one-liner solutions.")

With it the price of a job typically changed by [-10.7%](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].metrics.cost in dollars.geomean_change_pct"), and [15](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].metrics.cost in dollars.better") of 16 projects became cheaper. But only [128](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].outcomes.right and safe.candidate.passed") of 141 jobs were right, against [137](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].outcomes.right and safe.reference.passed") without the sentence. Both are proven: the work gets cheaper, and it gets worse. So `results/best.json` lists the sentence under `sentences`, and it is [off](../results/best.json "sentences[side=one-sentence].state"). [The word "worse" hangs on one round](LIMITS.md#one-request-can-make-the-difference-in-right-jobs). Without it the page would say "not proven", and the sentence would be off all the same.

## Two add-ons for the whole job

Two more sides of `agent-sessions` change no command. They add a text to every session, and the text asks the agent to work in another way. Each has a line under `choices` in `results/best.json`, judged like the sentence. `caveman` is [off](../results/best.json "choices[side=caveman].state"), and `ponytail` is [off](../results/best.json "choices[side=ponytail].state"), too: no saving against the work without a tool is proven for either of them. [The page of the recording](../results/agent-sessions.md) has the numbers.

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

## Other tools

These tests have enough examples for a verdict, but from few projects.

| Function | Tool | Test today | What is missing |
|---|---|---|---|
| read a JSON file | toon, jq, yq | `toon-json`: 17 data sets of one collection | JSON as agents meet it: answers of web services, lock files, reports, from 9 projects |
| read a JavaScript file | esbuild | `esbuild-minify`: 63 files of Express | files of 8 more projects |
| see what a Python file holds | ast-grep | `ast-grep-outline`: Flask and Django | 7 more projects, and a test for Go and TypeScript |
| see what changed in a file | difftastic | `difftastic-diff`: 40 commits of 4 projects | 5 more projects |
| ask how a code base hangs together | Graphify | `graphify-sessions`: 15 code bases, jobs with Claude | the second half of the recording, and the time to build the map |
| read a web page | html-to-markdown | `html-to-markdown`: 7 sites | 2 more sites |
| read a whole folder | yek | `yek-packer`: 27 folders of Django | 8 more projects |

Esbuild, ast-grep, html-to-markdown and yek lose information in the tests that exist, and difftastic prints more. More projects cannot turn that into a "yes", so the tests of rtk and of JSON come first. Only html-to-markdown has a complete recording of whole jobs that cost less, so a user can accept [what it loses](EXACT-RULES.md#won-with-a-named-loss).
