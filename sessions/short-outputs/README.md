# Does Claude answer as well from the short output?

**Nothing is recorded.** The owner decides whether it starts, the pilot included. This page and its limit were fixed before the first session: `FROZEN.txt` has the hour and the hashes of all files that decide something, and a test compares them.

**One question.** Setsuzoku can shorten what `find`, `ls`, `ls -R`, `ls -l`, `git diff`, `git show` and `git blame` print. Does Claude answer questions as rightly from the short form as from the plain output?

**What a pass means: Claude reads the short form as well. It never means that work gets cheaper or that money is saved.** This test asks questions about one output. It has no usual jobs, so it can say nothing about their price. The price of a session is reported and decides nothing.

**A pass can be wrong, too.** A short form from which Claude answers 5 of 100 questions worse would still pass in **42 of 100** such tests. A pass says that a loss of 10 points or more is unlikely, not that there is none.

## The sessions

| | Sessions | Answers for each command and side | Expected list price | Stops at |
|---|---:|---:|---:|---:|
| Pilot, one other project, counts nowhere | 4 | 3 | about $1 | $3 |
| The test, one run | 80 | 60 | about $17 | $30 |

- **Jobs:** 20 projects with two jobs each. One job runs `find`, `ls`, `ls -R` and `ls -l`, the other `git diff`, `git show` and `git blame`. `rule.md` says how a program picked them, `skipped.tsv` what was left out.
- **A message** names one command, asks three questions about what it prints, and comes after the answer to the one before.
- **Sides:** `no-tool`, and Setsuzoku 0.2.0 installed as a person does it, with these ways switched on. Both get the same words. Claude hears nothing about a short form.
- **Model:** Claude Sonnet 5.6, medium effort, Claude Code 2.1.357.
- **The price is a guess:** $0.21 for a session. The pilot replaces it. When 80 times the mean of the pilot is above $30, the test does not start and the owner is asked again.

## The limit

For each command alone, over its 60 pairs of answers:

1. **At most 2** questions are answered rightly from the plain output and wrongly from the short one. Questions that go the other way do not make up for them.
2. The short form reached Claude in at least **18 of the 20** sessions. The saved streams show it: the command ran as asked, and its text is another one than on the other side and not a longer one. The order of the lines is no difference.
3. No session changed a file of the project.

| What holds | The command |
|---|---|
| all three | "Claude reads it as well": a person may switch it on, and the page says so. It is not on by itself, because no saving in whole jobs is proven |
| the first does not | stays off, and the page names the wrong answers |
| the second or the third does not | stays off: the test did not measure what it should |

One run, one look, after all 80 sessions. No other form, no other words, no second try. A command that fails takes no other one with it.

**How often a command passes,** when its answers are independent. Three answers of one session are not quite independent, so the truth is a little worse.

| Wrong only from the short form, in truth | Passes, of 100 tests |
|---:|---:|
| 1% | 98 |
| 2% | 88 |
| 5% | 42 |
| 10% | 5 |

With 2% in each of them, all seven commands pass in 41 of 100 tests. So one command that fails can also be chance.

## Who decides what is right

- **The answers** come from `awk`, `grep`, `sort` and `date` over the plain output, and a second time from `find`, `stat`, `test` and Git in the project. Both agree in all questions. The commands stand in each `check/facts.json`. We wrote these commands; none of our programs is in them.
- **The judge** is a program, `sessions/short-outputs-judge`. It passes the right answer in every usual spelling and refuses another answer in the form that was asked for. Its test has answers that were written beforehand, among them a wrong folder, a wrong size, the number of the first line of a block and a wrong commit.
- **Any other form** goes to two readers who see neither the side nor the tool. Where they disagree, the answer counts against our program.

## Do it

The addresses of `setsuzoku` in the plan belong to a release that is not out. Until then the four files have to lie in `.cache/inputs/v2`, each in the folder `<name>-<SHA-256>-1`, with the hashes of the plan: the unpacked archive that `build.sh` of Setsuzoku makes, and the three programs of `flavors/build.sh`.

```sh
go test ./sessions/short-outputs-judge ./sessions/short-outputs-table      # free: judge, count and plan
go test -tags dry -timeout 3h ./sessions/short-outputs-table               # free: all sessions with a played model
go run ./cmd/sessions sizes --plan sessions/short-outputs.toml             # free: sessions and price
go run ./sessions/short-outputs-table -open <folder of the recording>      # the answers for the readers, without their side
go run ./sessions/short-outputs-table <folder of the recording>            # the result, only when all 80 sessions are there
```

The words of the two readers go into `readings.tsv` in the folder of the recording: the id, then `right` or `wrong` from each.

## How often the choice was made again

The projects and questions were chosen in six runs of the program, all on 2026-12-26. **No session with a model existed at any of these points.** We did read questions and right answers of the earlier runs, and that is how the faults of the rule were found. Before run 6 there were dry runs, in which a played model runs the commands and says the right answers. They showed us which short forms reach Claude Code, and we looked at three of them.

| Hour (UTC) | What happened | What changed |
|---|---|---|
| 07:08 | The rule was written | |
| 07:09 | Before the first download, we saw that files changed by the last 5 commits would be missing in most long lists | the second time stands on files of the last 50 commits |
| 07:12 | Run 1, stopped at 6 projects. Two questions about one change could name the same line, so the second gave the answer of the first away or the other way round | a question names no line that an earlier one named; all questions were made again |
| 07:19 | Run 2, ended by an error at 11 projects: the history of a project with submodules cannot be rebuilt | such a project is left out (condition 6) |
| 07:26 | Run 3, ended by an error: a project with fewer commits than we fetch was refused by mistake. Meanwhile we read the answers of run 2: "is this name there" was yes in 8 of 11 projects, and "added or removed" was added in 9 of 11, so a guess would often be right | the program was repaired; these two answers now change from project to project, and the questions were made again |
| 07:31 | Run 4, stopped at once, because the fault of run 3 was still in it | |
| 07:32 | Run 5, complete. The dry runs after it showed that 7 of the 42 outputs of `git diff` and `git show`, the pilot included, end in an empty line. Claude Code cuts it, Setsuzoku then takes the output for a broken one and hands it on as it is, and both sides would read the same text | an output that ends in an empty line is not used; projects and commits stay |
| 08:38 | Run 6, complete. It changed only the jobs in which such an output stood | nothing |

Runs 1 to 3 chose the same projects as far as they came. From run 3 on, a chosen project kept its commit. `FROZEN.txt` was written after run 6.

**The programs changed once after that, and the jobs did not.** At 10:32 UTC the same day Setsuzoku 0.2.0 was built anew, because the dry runs had shown two faults of ours. It left a change that ends in an empty line as it was, and in 12 of the 42 changes of the test and the pilot Claude Code cut an empty line at the end of the short form. Now such a change gets shorter, too, and a short form that would end in an empty line says `\ End of the change` after it. The rule of the choice stayed as it was. It still leaves out an output that ends in an empty line, so the seven outputs that run 6 replaced, in six jobs, did not come back. The program of the choice ran once more with the frozen rule and gave the same jobs, letter by letter. All dry runs were made again with the new programs, `FROZEN.txt` was written again, and there was still no session with a model.

## What it cannot show

An output that ends in an empty line is not in the test, and 7 of the 42 changes of run 5 did. Setsuzoku shortens them, too, so a pass says nothing about them. No question asks about an empty line.

One model and one effort, public projects, short sessions, questions that a program made and that are about one output. Whether Claude works as well when it goes on to change code is not tested. The authors have invented names, and the files have two invented times. Setsuzoku shortens only a command that stands alone on its line, and here every command does.
