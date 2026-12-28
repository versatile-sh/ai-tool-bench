# Does Claude answer as well from the new short forms?

**Nothing is recorded.** This page, its limit and [the rule of the choice](rule.md) were fixed before the first session. `FROZEN.txt` has the hour and the hashes of all files that decide something, and a test compares them.

**Why again?** In [the first test](../short-outputs-result/README.md) five answers were right only from the plain output, and none only from the short form. Four of them had two clear causes: `find` said the starting folder only once, and `git diff` did not say the last line number of a block. Setsuzoku 0.3.0 changed both forms:

- `find`: every line has the whole path.
- `git diff` and `git show`: a block of more than one line begins with `FIRST-LAST`.
- `ls`, `ls -R` and `ls -l`: the same text as before, but it comes from a new program. A result counts only for the exact program that was tested, so `ls` is measured again.

**One question.** Does Claude answer as rightly from the new short form as from the plain output? Most questions ask for exactly what the old form lost: whole paths, and the first and last number of a block.

**What a pass means: Claude reads the new form as well. It never means that work gets cheaper or that money is saved.**

**A pass can be wrong, too.** A short form from which Claude answers 5 of 100 questions worse would still pass in **11 of 100** such tests.

## The sessions

| | Sessions | Answers for each command and side | Expected list price | Stops at |
|---|---:|---:|---:|---:|
| Pilot, one other project, counts nowhere | 3 | 3 | about $0.50 | $3 |
| The test, one run | 102 | 102 | about $18 | $28 |

- **Jobs:** 34 projects that no earlier test of ours used, one job in each. [The rule](rule.md) says how a program picked them, `skipped.tsv` what was left out.
- **A session** gets four messages. Each one names one command and asks three questions about what it prints.
- **Three sides:** `no-tool`; `new-form`, with the programs of Setsuzoku 0.3.0; and `old-form`, with the two programs of 0.2.0 inside the same Setsuzoku 0.3.0. All get the same words. Claude hears nothing about a short form.
- **Model:** Claude Sonnet 5.6, medium effort, Claude Code 2.1.357, as in the first test.
- **The price is a guess.** The 80 sessions of the first test cost $0.112 each, with fewer outputs. The pilot replaces the guess. When 102 times its mean is above $28, the test does not start.

**The outputs:** 14 times `ls -R`, 11 times `ls` and 9 times `ls -l`, and 34 of each other command. The 170 blocks in the questions have 5 to 152 lines, half of them 7.5 or more, and 59 have 10 or more.

## The limit

It holds for `new-form` against `no-tool`, for each command alone, over its 102 pairs of answers. The three kinds of `ls` count together, because Setsuzoku has one switch for them.

1. **At most 2** questions are answered rightly from the plain output and wrongly from the new form. Questions that go the other way do not make up for them.
2. The new form reached Claude in at least **31 of the 34** sessions: the command ran as asked, and its text is another one than on the plain side and not a longer one. The order of the lines is no difference.
3. No session changed a file of the project.

| What holds | The command |
|---|---|
| all three | "Claude reads it as well": a person may switch it on, and the page says so |
| the first does not | stays off, and the page names the wrong answers |
| the second or the third does not | stays off: the test did not measure what it should |

One run, one look, after all 102 sessions. No other form, no other words, no second try. A command that fails takes no other one with it.

**The old form decides nothing.** It shows whether these questions still find the old loss. When the old form loses nothing either, a pass of the new one says less, and the page of the result has to say so. For `ls` both forms are the same text, so the difference between them there is pure chance.

**How often a command passes,** when its answers are independent. Three answers of one session are not quite independent, so the truth is a little worse.

| Wrong only from the short form, in truth | Passes, of 100 tests |
|---:|---:|
| 0% | 100 |
| 1% | 92 |
| 2% | 67 |
| 3% | 41 |
| 5% | 11 |
| 10% | 0 |

With 1% in each of them, all four commands pass in 71 of 100 tests. So one command that fails can also be chance.

## Who decides what is right

- **The answers** come from programs that are not ours, computed twice, from the plain output and from the project. [The rule](rule.md#answers) says more.
- **The judge** is the program of the first test, `sessions/short-outputs-judge`, unchanged.
- **Any other form** of an answer goes to two readers who see neither the side nor the tool. Where they disagree, the answer counts against our program.

## Do it

The addresses of Setsuzoku in the plan belong to a release that is not out. Until then the five files have to lie in `.cache/inputs/v2`, each in the folder `<name>-<SHA-256>-1`, with the hashes of the plan: the unpacked archive that `build.sh` of Setsuzoku 0.3.0 makes, and `lists` and `changes` from `flavors/build.sh` of 0.3.0 and of 0.2.0.

```sh
go test ./sessions/short-outputs-judge ./sessions/short-outputs-again-table     # free: judge, count and plan
go test -tags dry -timeout 3h ./sessions/short-outputs-again-table              # free: all sessions with a played model
go run ./cmd/sessions sizes --plan sessions/short-outputs-again.toml            # free: sessions and price
go run ./sessions/short-outputs-again-table -open <folder of the recording>     # the answers for the readers, without their side
go run ./sessions/short-outputs-again-table <folder of the recording>           # the result, only when all 102 sessions are there
```

The words of the two readers go into `readings.tsv` in the folder of the recording: the id, then `right` or `wrong` from each.

## How often the choice was made again

All of this was on 2026-12-28. **No session with a model existed at any of these points,** and no short form was looked at.

| What happened | What changed |
|---|---|
| Run 1, with three commands and projects of at most 100 MB, stopped after 16 projects, none chosen | `ls` came in, because its program is new, too |
| Run 2 stopped after 57 projects, one chosen. A change of at most 28,000 characters seldom removes three blocks of 8 lines, and some projects have no folder that fits one kind of `ls` | blocks of at least 5 lines, projects of at most 200 MB, and another kind of `ls` where the one in turn does not fit |
| Run 3 ended by an error: the history of a project could not be rebuilt | such a project is left out |
| Run 4, complete | nothing |
| A played model said the right answers in all sessions. On the two short sides the files had the time of the start, because their installation did not set it, so a right answer to `ls -l` would have counted as wrong | the installation sets the times on all three sides. The jobs did not change |

## What it cannot show

One model and one effort, public projects, short sessions, questions that a program made and that are about one output. A block in a question has at least 5 lines, so shorter ones are not tested. No question asks who wrote a commit or on which day; the first test did, and that part of the form did not change. An output that ends in an empty line is not in the test. Whether Claude works as well when it goes on to change code is not tested.
