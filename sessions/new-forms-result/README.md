# Claude reads the short forms of searches, commits, paths and joined lines as well

**All four kinds passed the limit that was fixed before the first session.** No answer was right only from the plain output, and none only from the short form. So a person may switch these ways on.

**One project gave no answer for three of the kinds, on either side.** In `evilginx2`, a tool for phishing tests, the safeguards of Claude refused the session from the second message on, with the plain output and with the short form. So 9 answers on each side are missing. They count as wrong on both sides. That is why history, paths and joined lines stand at 99 of 102, and have an answer from 33 projects only. Nothing was recorded again.

**What this result does not say:**

- **Nothing about money or time.** No usual job was measured, so no saving in whole jobs is proven.
- **Not that nothing is lost.** A short form from which Claude answers 5 of 100 questions worse would still pass in 11 of 100 such tests.
- **Nothing about work that goes on.** Claude answered questions about one output. Whether it changes code as well afterwards was not tested.
- **`git status --short` and `wc -l` were asked only inside a line of several commands,** each in half of those lines, never alone.
- **Little about `grep -l` alone.** It is 7 of the 34 outputs of paths.
- **Nothing about other models,** long sessions, `-A`, `-B` and `-C` of a search, `git log -p`, names with spaces or joined lines with a pipe. [The page of the test](../new-forms/README.md#what-it-cannot-show) has the whole list.

## The result

34 public projects, one job in each, one session for each job and side: 68 sessions, recorded on 2026-12-28 with Claude Sonnet 5.6 at medium effort. Each session had four messages, one for each kind.

| Kind | Commands | Right from the plain output | Right from the short one | Only from the plain one | Only from the short one | Short form arrived | Sessions that changed a file | Result |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| search | `grep`, `git grep`, `rg` | 102 of 102 | 102 of 102 | 0 | 0 | 34 of 34 | 0 | Claude reads it as well |
| history | `git log`, also with `--stat` | 99 of 102 | 99 of 102 | 0 | 0 | 34 of 34 | 0 | Claude reads it as well |
| paths | `git ls-files`, `grep -l` | 99 of 102 | 99 of 102 | 0 | 0 | 33 of 34 | 0 | Claude reads it as well |
| joined | a line of several commands | 99 of 102 | 99 of 102 | 0 | 0 | 33 of 34 | 0 | Claude reads it as well |

**The limit:** at most 2 answers that are right only from the plain output, for each kind, and the short form has to reach Claude in at least 31 of the 34 sessions.

## The refusal

In the second message of `evilginx2`, Claude Code ran `git log --stat` and Claude got its output. Then the safeguards stopped the reply, with the category `cyber`, once on each side. Claude Code tried once more and was stopped again, and the session ended. So the third and fourth message were never sent. This is why the short form of paths and of joined lines arrived in 33 of 34 sessions.

The first message, a search, was answered on both sides, and its 3 answers count like all others.

The 18 missing answers, 9 on each side, were marked wrong by the person who ran the test, without the two readers of the plan, because there was no answer to read. All other answers were judged by the program.

## Characters and price

Over all 34 sessions, the text that reached Claude had these characters:

| Kind | Plain | Short form |
| --- | ---: | ---: |
| search | 232891 | 150920 |
| history | 191634 | 169305 |
| paths | 184319 | 94721 |
| joined | 173596 | 143340 |

In paths and joined lines, the plain side and the short side of `evilginx2` have no text, because the message was never sent.

A session cost $0.095 at list price from the plain output and $0.082 with the short forms. **This decides nothing and proves no saving.** These sessions do nothing but print and answer, and two of them stopped early.

## Check it

`answers.tsv` has all 816 answers: the project, the kind, the command, the question, the side (`plain` or `short`), the word of the judge, the right answer and what Claude wrote. `result.json` has the counts, with the SHA-256 of the program behind each kind. Its list `commands` names each way that a session ran, in the form that Setsuzoku reads. `git status --short` and `wc -l` are not in it: alone, other programs write them. A test counts them again from the answers.

```sh
go test ./sessions/new-forms-result
```

The plan, the questions, the judge and the limit were [frozen before the first session](../new-forms/README.md) and did not change. The streams of the sessions are not in the repository.
