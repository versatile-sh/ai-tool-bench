# Does Claude answer as well from the short forms of searches, commits, paths and joined lines?

**Nothing is recorded.** This page, its limit and [the rule of the choice](rule.md) were fixed before the first session. `FROZEN.txt` has the hour and the hashes of all files that decide something, and a test compares them.

Setsuzoku 0.3.0 has four new programs that write the output of a command shorter and lose nothing. That was counted without a model. Nobody has asked yet whether Claude reads them rightly, so they are off.

| Kind | Commands | What the short form does |
| --- | --- | --- |
| search | `grep`, `git grep`, `rg` | the path of a file stands once above its lines |
| history | `git log`, also with `--stat` | id, author and date stand in one line, the message below |
| paths | `git ls-files`, `grep -l` | the names of a folder stand behind it |
| joined | a line of several commands | these forms, and those for `git status --short` and `wc -l`, each where its command printed |

**One question.** Does Claude answer as rightly from the short form as from the plain output?

**What a pass means: Claude reads the short form as well. It never means that work gets cheaper or that money is saved.**

**A pass can be wrong, too.** A short form from which Claude answers 5 of 100 questions worse would still pass in **11 of 100** such tests.

## The sessions

| | Sessions | Answers for each kind and side | Expected list price | Stops at |
|---|---:|---:|---:|---:|
| Pilot, one other project, counts nowhere | 2 | 3 | about $0.35 | $2 |
| The test, one run | 68 | 102 | about $12 | $14 |

- **Jobs:** 34 projects that no earlier test of ours used, one job in each. [The rule](rule.md) says how a program picked them, `skipped.tsv` what was left out.
- **A session** gets four messages, one for each kind. Each names one command and asks three questions about what it prints.
- **Two sides,** both with the same words: `no-tool` has Claude Code alone, `new-form` has Setsuzoku 0.3.0 with these four programs switched on. Claude hears nothing about a short form.
- **Model:** Claude Sonnet 5.6, medium effort, Claude Code 2.1.357, as in the two tests before.
- **The price is a guess,** and a careful one: `sessions sizes` counts $0.18 for a session. [The test before](../short-outputs-again-result/README.md#characters-and-price) needed $0.137, and with that this one costs $9.30. The pilot replaces the guess. When 68 times its mean is above $14, the test does not start. Pilot and test together never cost more than $16.

**The outputs:** 12 times `grep`, 11 times `git grep` and 11 times `rg`; 18 times `git log` and 16 times `git log --stat`; 27 times `git ls-files` and 7 times `grep -l`; and 34 joined lines. Half of those have `git status --short`, the others `wc -l`.

## What the questions ask

Last time most questions asked for just what the short form prints, and that made it look better than the plain output. This time most of them ask for what both forms print in the same way.

- **272 of the 408 questions, 67%,** ask for words that stand letter by letter in both forms: a found line, a line of a file, the message of a commit, its id and its author, the name of a file or a folder. For each kind it is the same share.
- 102 ask for a number: a line number, a count, a day, or the letter of a change.
- 34 for a whole path. The plain output has it in one piece, and most short forms do not. So these questions can only speak against the short form.
- **No question asks for something that only the short form prints.** The rehearsal looked for each answer in both texts.

What the rehearsal found in the 420 questions, with the pilot: all 280 answers in words stand in both forms. Of the 105 numbers, 86 stand in both, and 19 are days that both forms write in another way than the question asks for. Of the 35 whole paths, 5 stand in both and 30 only in the plain output.

## The limit

It holds for each kind alone, over its 102 pairs of answers.

1. **At most 2** questions are answered rightly from the plain output and wrongly from the short form. Questions that go the other way do not make up for them.
2. The short form reached Claude in at least **31 of the 34** sessions: the command ran as asked, and its text is another one than on the plain side and not a longer one. The order of the lines is no difference.
3. No session changed a file of the project.

| What holds | The kind |
|---|---|
| all three | "Claude reads it as well": a person may switch it on, and the page says so |
| the first does not | stays off, and the page names the wrong answers |
| the second or the third does not | stays off: the test did not measure what it should |

One run, one look, after all 68 sessions. No other form, no other words, no second try. A kind that fails takes no other one with it.

**One detail.** Few folders gave a fitting output of `grep -l`, so this test says little about it alone. Setsuzoku hands a single `grep -l` to the program `joined`, not to `paths`. Both write such a list in the same way. So when `paths` fails because of `grep -l`, the switch of `joined` stays off, too, and the same when `paths` passes only without it.

**How often a kind passes,** when its answers are independent. Three answers of one session are not quite independent, so the truth is a little worse.

| Wrong only from the short form, in truth | Passes, of 100 tests |
|---:|---:|
| 0% | 100 |
| 1% | 92 |
| 2% | 67 |
| 3% | 41 |
| 5% | 11 |
| 10% | 0 |

With 1% in each of them, all four kinds pass in 71 of 100 tests. So one kind that fails can also be chance.

## Who decides what is right

- **The answers** come from programs that are not ours, computed twice, from the plain output and from the project. [The rule](rule.md#answers) says more.
- **The judge** is the program of the two tests before, `sessions/short-outputs-judge`, unchanged. New examples in its test show that it takes code marks, bold letters and a whole commit id, and refuses another line number, day, letter or file.
- **Any other form** of an answer goes to two readers who see neither the side nor the tool. A line of text that is not letter by letter the right one always goes to them. Where they disagree, the answer counts against our program.

## Do it

The addresses of Setsuzoku in the plan belong to a release that is not out. Until then the five files have to lie in `.cache/inputs/v2`, each in the folder `<name>-<SHA-256>-1`, with the hashes of the plan: the unpacked archive that `build.sh` of Setsuzoku 0.3.0 makes, and `search`, `history`, `paths` and `joined` from its `flavors/build.sh`.

```sh
go test ./internal/pairs ./sessions/short-outputs-judge ./sessions/new-forms-table  # free: judge, count and plan
go test -tags dry -timeout 3h ./sessions/new-forms-table                            # free: all sessions with a played model
go run ./cmd/sessions sizes --plan sessions/new-forms.toml                          # free: sessions and price
go run ./sessions/new-forms-table -open <folder of the recording>                   # the answers for the readers, without their side
go run ./sessions/new-forms-table <folder of the recording>                         # the result, only when all 68 sessions are there
```

The words of the two readers go into `readings.tsv` in the folder of the recording: the id, then `right` or `wrong` from each.

## How often the choice was made again

All of this was on 2026-12-28. **No session with a model existed at any of these points.** The program that chooses never sees a short form.

| What happened | What changed |
|---|---|
| Run 1 was stopped by a time limit of the shell after 20 projects. By mistake a second one had begun beside it, and it was stopped, too | nothing: run 2 went through the same projects again |
| Run 2, complete. A played model said the right answers in all sessions of it, and that was the first time a short form was run on these projects | `grep -rl` came only 7 times in 34, so it may be shorter now: 12 files and 800 characters. One output ended in an empty space, which Claude Code cuts, so such outputs are left out |
| Run 3, complete: the same 35 projects, and still 7 times `grep -l` in the test | `grep -l` stays as it is. One output began with two empty lines, which Claude Code cuts, too, so such outputs are left out |
| Run 4, complete | nothing |

## What it cannot show

One model and one effort, public projects, short sessions, and questions that a program made about one output. In the plain output of this test the paths are short enough to print, and no output has more than 28,000 characters. Not tested: `-A`, `-B` and `-C` of a search, `git log -p`, names with spaces or other letters than those of English, and joined lines with a pipe. Two things differ from a usual session, on both sides: Claude Code does not show the state of Git before the first message, because that would give answers away, and `rg` is the one inside Claude Code. Whether Claude works as well when it goes on to change code is not tested.
