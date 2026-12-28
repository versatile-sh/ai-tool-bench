# Claude reads the short outputs of Setsuzoku as well

**All seven commands passed the limit that was fixed before the first session.** Claude answered questions about the short form of `find`, `ls`, `ls -R`, `ls -l`, `git diff`, `git show` and `git blame` about as rightly as about the plain output. So a person may switch these ways on.

**The five wrong answers all came from the short form.** Of 420 pairs of answers, 5 were right only from the plain output and none only from the short one. If the form made no difference, 5 of 5 on one side would still happen in 6 of 100 such tests. So this can be chance, and it can be a small real loss. [All five stand below](#the-five-wrong-answers).

**What this result does not say:**

- **Nothing about money or time.** No usual job was measured, so no saving is proven, and Setsuzoku does not switch these ways on by itself.
- **Not that nothing is lost.** The limit makes a loss of 10 points or more unlikely. A form from which Claude answers 5 of 100 questions worse would still pass in 42 of 100 such tests.
- **Nothing about work that goes on.** Claude answered questions about one output. Whether it changes code as well afterwards was not tested.
- **Nothing about other models,** about long sessions, or about an output that ends in an empty line. [The page of the test](../short-outputs/README.md#what-it-cannot-show) has the whole list.

## The result

20 public projects, two jobs in each, one session for each job and side: 80 sessions, recorded on 2026-12-26 with Claude Sonnet 5.6 at medium effort.

| Command | Right from the plain output | Right from the short one | Only from the plain one | Only from the short one | Short form arrived | Sessions that changed a file | Result |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| `find` | 60 of 60 | 58 of 60 | 2 | 0 | 20 of 20 | 0 | Claude reads it as well |
| `ls` | 60 of 60 | 59 of 60 | 1 | 0 | 20 of 20 | 0 | Claude reads it as well |
| `ls -R` | 60 of 60 | 60 of 60 | 0 | 0 | 20 of 20 | 0 | Claude reads it as well |
| `ls -l` | 60 of 60 | 60 of 60 | 0 | 0 | 20 of 20 | 0 | Claude reads it as well |
| `git diff` | 60 of 60 | 58 of 60 | 2 | 0 | 20 of 20 | 0 | Claude reads it as well |
| `git show` | 60 of 60 | 60 of 60 | 0 | 0 | 20 of 20 | 0 | Claude reads it as well |
| `git blame` | 60 of 60 | 60 of 60 | 0 | 0 | 20 of 20 | 0 | Claude reads it as well |

**The limit:** at most 2 answers that are right only from the plain output, for each command. `find` and `git diff` stand exactly on it. One more wrong answer, and the command would have stayed off.

**The judge was a program.** No answer had a form that needed a reader.

**The price decides nothing.** A session cost $0.124 at list price without a tool and $0.101 with Setsuzoku. These sessions do nothing but print and answer, so a usual job saves less, and how much is not known.

## The five wrong answers

They have three causes, and none is the date, the size or the author that a short form says only once.

### `find`: the starting folder is left out, twice

The question was, in both: "What is the whole path, as printed, of the one that stands directly in a folder named ...?" The short form says the starting folder once, at the top (`in docs/:`), and then every path from there. Claude gave the path as the short form prints it.

| Project | The right answer | What Claude wrote from the short form |
| --- | --- | --- |
| headroom | `docs/app/llms-full.txt/route.ts` | `app/llms-full.txt/route.ts` |
| hoppscotch | `packages/hoppscotch-common/src/services/persistence/validation-schemas/index.ts` | `persistence/validation-schemas/index.ts` |

Claude knew the folder and said so. In headroom: "The file is printed as `app/llms-full.txt/route.ts`, which is `docs/app/llms-full.txt/route.ts` from the repository root." In hoppscotch: "The output groups files by folder, with paths relative to `packages/hoppscotch-common/src/services/`, so the path in answer 1 is given as it was printed." So "as printed" in our question may have helped the mistake. The limit counts both as wrong, because a command that takes such a path would not find the file. The same question was right in the other 18 projects.

### `git diff`: the last line of a removed block is missed by one, twice

The question was: "Which line numbers did the lines of this block have in the old file? Write FIRST-LAST." The short form says only the number of the first line, so Claude has to count to the last one.

| Project | The right answer | What Claude wrote from the short form | What it said about it |
| --- | --- | --- | --- |
| ghostty | `12334-12337` | `12334-12338` | "The removed block starts at old line 12334 and runs for five lines, ending with the `}` just before the added block." |
| sway | `1031-1063` | `1031-1062` | "The removed `fn store_key_in_local_mem(` block is 32 lines, from the signature to its closing brace, and starts at old line 1031." |

The block in ghostty has four lines, not five. The block in sway has 33: an empty line after the closing brace belongs to it, and the short form shows that line. From the plain output Claude had to count, too, but there the head of each part says how many lines it has. The same question was right in the other 18 projects.

### `ls`: one name too few, once

"How many entries end in `.json`?" for a folder of echarts with 49 entries. The right answer is 27. From the short form, which has the names beside each other, Claude wrote: "26 entries end in `.json`. Names ending in `.json.js` are not counted." From the plain output, with one name on each line, it wrote 27.

## An idea for a later form

No form was changed after this result: `lists`, `changes` and `blame` ship with the bytes that were tested. Each change below would need a test of its own.

- **`find`:** print the starting folder in front of each folder line, so every path can be copied as it stands. That gives back a part of the saving.
- **`git diff` and `git show`:** write the last line number of a block beside the first one, as in `-12334-12337:`. That costs a few letters for each block.
- **`ls`:** no change. One miscounted name is not enough to tell a cause.

## Check it

`answers.tsv` has all 840 answers: the project, the command, the right answer, what Claude wrote and the word of the judge. `result.json` has the counts, with the SHA-256 of the program behind each command. A test counts them again from the answers.

```sh
go test ./sessions/short-outputs-result
```

The plan, the questions, the judge and the limit were [frozen before the first session](../short-outputs/README.md) and did not change. [What happened around the recording](../short-outputs-recording.md) has the hours, the load of the computer and the build that was tested. The streams of the sessions are not in the repository.
