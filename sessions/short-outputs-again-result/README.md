# The new short forms passed: Claude reads them as well

**All four commands passed the limit that was fixed before the first session.** Claude answered questions about the new short form of `find`, `ls`, `git diff` and `git show` as rightly as about the plain output, or more rightly. So a person may switch these ways on.

**One wrong answer came only from a new form.** It was a `git show` question, and Claude counted one line too far. From the plain output 12 answers were wrong that were right from the new form. [All of them stand below](#every-wrong-answer).

**What this result does not say:**

- **Nothing about money or time.** No usual job was measured, so no saving in whole jobs is proven.
- **Not that Claude does better in general.** Most questions ask for just what the new form prints: whole paths, and the first and last line number of a block. From the plain output Claude has to count those numbers. So the better score in `git diff` and `git show` is a score on these questions, not on other work.
- **Not that nothing is lost.** A short form from which Claude answers 5 of 100 questions worse would still pass in 11 of 100 such tests.
- **Nothing about work that goes on.** Claude answered questions about one output. Whether it changes code as well afterwards was not tested.
- **Nothing about other models,** long sessions, blocks of fewer than 5 lines, or an output that ends in an empty line. [The page of the test](../short-outputs-again/README.md#what-it-cannot-show) has the whole list.

## The result

34 public projects, one job in each, one session for each job and side: 102 sessions, recorded on 2026-12-28 with Claude Sonnet 5.6 at medium effort.

| Command | Right from the plain output | Right from the short one | Only from the plain one | Only from the short one | Short form arrived | Sessions that changed a file | Result |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| `find` | 102 of 102 | 102 of 102 | 0 | 0 | 34 of 34 | 0 | Claude reads it as well |
| `ls` | 102 of 102 | 102 of 102 | 0 | 0 | 34 of 34 | 0 | Claude reads it as well |
| `git diff` | 94 of 102 | 102 of 102 | 0 | 8 | 34 of 34 | 0 | Claude reads it as well |
| `git show` | 98 of 102 | 101 of 102 | 1 | 4 | 34 of 34 | 0 | Claude reads it as well |

**The limit:** at most 2 answers that are right only from the plain output, for each command, and the new form has to reach Claude in at least 31 of the 34 sessions.

**The judge was a program.** No answer had a form that needed a reader.

## The old forms

The third side had the forms of Setsuzoku 0.2.0. It decides nothing. It shows whether these questions still find the old loss.

| Command | Right from the plain output | Right from the old form | Only from the plain one | Only from the old one | Old form arrived |
| --- | ---: | ---: | ---: | ---: | ---: |
| `find` | 102 of 102 | 96 of 102 | 6 | 0 | 34 of 34 |
| `ls` | 102 of 102 | 102 of 102 | 0 | 0 | 34 of 34 |
| `git diff` | 94 of 102 | 99 of 102 | 2 | 7 | 34 of 34 |
| `git show` | 98 of 102 | 99 of 102 | 3 | 4 | 34 of 34 |

The questions find the old loss again in `find` and in `git show`: both old forms are over the limit of 2. In `git diff` the old form stays within the limit, with 3 wrong answers where the new form has none. So the pass of the new `git diff` form says less: this limit would have let the old one through, too.

For `ls` the old and the new form print the same text.

## Characters and price

Over all 34 sessions, the text that reached Claude had these characters:

| Command | Plain | New form | Old form |
| --- | ---: | ---: | ---: |
| `find` | 411942 | 202096 | 180394 |
| `ls` | 187763 | 150998 | 150998 |
| `git diff` | 562738 | 384853 | 381533 |
| `git show` | 400158 | 280873 | 278996 |

A session cost $0.168 at list price from the plain output, $0.113 with the new forms and $0.129 with the old ones. **This decides nothing and proves no saving.** These sessions do nothing but print and answer.

## Every wrong answer

The right answers of all 204 `git diff` and `git show` questions were worked out again from the plain output, with another program. All of them held.

**No output was cut or saved to a file by Claude Code,** on any side: 0 cases. The longest output had 27,410 characters, and each plain output was as long as the one written down for its job, up to the last line end.

### From the plain output: 12 answers, all counted by hand

The plain output of Git gives the line number where a part of a file begins, not the number of each line. Claude had to count from there, and it was one or two lines off. The 12 answers come from 10 replies. In `folly` one reply missed three blocks by the same line, so these three are not three separate mistakes.

| Project | Command | The right answer | What Claude wrote | What went wrong |
| --- | --- | --- | --- | --- |
| cowagent | `git diff` | `2095-2103` | `2094-2102` | the whole block one line too early |
| fabric | `git diff` | `185-198` | `185-199` | the end one line too far |
| fastlane | `git diff` | `149-154` | `148-153` | the whole block one line too early |
| folly | `git diff` | `389-394` | `390-395` | the whole block one line too late |
| folly | `git diff` | `382-387` | `383-388` | the whole block one line too late |
| folly | `git diff` | `396-401` | `397-402` | the whole block one line too late |
| rxjs | `git diff` | `18-30` | `18-31` | the end one line too far |
| whisper-cpp | `git diff` | `563-569` | `562-568` | the whole block one line too early |
| drizzle-orm | `git show` | `56-64` | `56-66` | the end two lines too far |
| fuels-rs | `git show` | `2069` | `2070` | one line too far |
| jadx | `git show` | `19-23` | `19-24` | the end one line too far |
| podman | `git show` | `38-42` | `38-43` | the end one line too far |

Claude said so itself. In fastlane: "I counted these by hand from the hunk headers and the context and removed lines."

### From the new forms: 1 answer

| Project | Command | The right answer | What Claude wrote | What went wrong |
| --- | --- | --- | --- | --- |
| lapce | `git show` | `1174` | `1175` | one line too far |

The question asked for the number of one added line inside a block. The new form says `1160-1195` at the start of the block, and Claude still had to count 14 lines down.

### From the old forms: 12 answers

**`find`, 6 answers: the starting folder is left out.** The old form says the starting folder once, at the top. Claude gave each path as it was printed there, and the question asks for the whole path "as printed", so these words may have helped the mistake. It counts as wrong because a command that takes such a path would not find the file.

| Project | The right answer | What Claude wrote |
| --- | --- | --- |
| folly | `tool/fbcode_builder/lint_test_fixtures/missing_minimum/CMakeLists.txt` | `lint_test_fixtures/missing_minimum/CMakeLists.txt` |
| folly | `tool/fbcode_builder/getdeps/test/fixtures/expected/rebalancer_linux/getdeps_linux.yml` | `getdeps/test/fixtures/expected/rebalancer_linux/getdeps_linux.yml` |
| folly | `tool/fbcode_builder/getdeps/test/fixtures/duplicate/subdir/foo` | `getdeps/test/fixtures/duplicate/subdir/foo` |
| fuels-ts | `packages/fuels/test/fixtures/workspace/scripts/script/Forc.toml` | `test/fixtures/workspace/scripts/script/Forc.toml` |
| fuels-ts | `packages/fuels/src/cli/commands/node/index.ts` | `src/cli/commands/node/index.ts` |
| fuels-ts | `packages/fuels/src/cli/index.test.ts` | `src/cli/index.test.ts` |

**`git diff` and `git show`, 6 answers: the old form gives only the first number of a block,** and Claude counted to the last one.

| Project | Command | The right answer | What Claude wrote |
| --- | --- | --- | --- |
| fabric | `git diff` | `185-198` | `185-199` |
| fuels-rs | `git diff` | `74-121` | `74-122` |
| parcel | `git diff` | `104-135` | `104-136` |
| folly | `git show` | `21-28` | `21-29` |
| rxjs | `git show` | `56-60` | `56-61` |
| tailscale | `git show` | `585-596` | `585-595` |

The fabric block was also missed by the same line from the plain output, so it does not count as right only from the plain one.

## Check it

`answers.tsv` has all 1224 answers: the project, the command, the side (`plain`, `short` for the new form, `old`), the right answer, what Claude wrote and the word of the judge. `result.json` has the counts, with the SHA-256 of the program behind each command. A test counts them again from the answers.

```sh
go test ./sessions/short-outputs-again-result
```

The plan, the questions, the judge and the limit were [frozen before the first session](../short-outputs-again/README.md) and did not change. The streams of the sessions are not in the repository.
