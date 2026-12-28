# How the projects, commands and questions are picked

Written on 2026-12-28, before any session. A program follows it: `go run ./sessions/short-outputs-maker new forms`. [The rule of the first test](../short-outputs/rule.md) holds here, too, except for what this page says.

## Projects

- The same list of 1,163 repositories, in its order. It begins at number 583, because the two tests before looked at the 582 before.
- `used.txt` has the projects of both tests before, the 91 projects with which these forms were made, the 55 of their two exams, and all others that we found in a test, a case or a form of ours, in this repository or in Setsuzoku. Letters and digits only are compared.
- GitHub says that the project has at most 200 MB.
- The program finds an output with three questions for each of the four messages.

The first 34 are the test, and the next one is the pilot. What was left out stands in `skipped.tsv` with the reason.

## What each side finds in a project

- The files, the 201 commits and the invented names are as in the first test. All files have the same time.
- The last changes of the project are staged and not committed yet: as many of its last commits as it takes for 25 files or more. So `git status --short` has something to say. The files themselves are those of the pinned commit.
- `rg` is there under its usual name on both sides. It is the ripgrep inside Claude Code.

## Commands

A project has a number, from 0 on, in the order of the choice. Where the command in turn has no fitting output, the next one is tried. An output that begins with an empty line, or that ends in an empty line or space, is not used, because Claude Code cuts those.

| Message | Commands, in turn | Characters of the plain output |
| --- | --- | --- |
| 1, search | `grep -rn WORD DIR`, `git grep -n WORD -- DIR`, `rg -n WORD DIR` | 3,000 to 28,000 |
| 2, history | two times `git log -n 10 COMMIT`, then `git log -n 6 --stat COMMIT` | 3,000 to 28,000 |
| 3, paths | `git ls-files DIR`, `grep -rl WORD DIR` | 1,500 to 28,000, and for `grep -rl` from 800 on |
| 4, joined | a line of three commands, and in every third project of four | 2,000 to 28,000 |

- WORD is a name from the code of the folder that is made of two words or more, such as `useCache` or `max_size`.
- The joined line always has `cat FILE`, or `sed -n 'FIRST,LASTp' FILE` for 60 lines from the middle of a file with more than 120. It has `git status --short` in one project and `wc -l DIR/*.ENDING` in the next. It has `grep -rn WORD DIR` in two projects and `git log -n 4 COMMIT` in the next two. The fourth command is `git ls-files DIR`. The file stands last, in the middle or first. `&&` joins the commands in three projects, and `; echo ---;` in the next three.
- What fits is tried in the order of SHA-256, as in the first test. **Our short forms are not looked at.**

## Questions

Last time most questions asked for just what the short form printed and the plain output did not. So this time the kinds of questions were fixed before a short form was run on any of these projects, and they did not change after it. Each question belongs to one of three groups:

- **words**: the answer is text that the command found, a line of a file, the message of a commit, its id and its author, or the name of a file or folder. Both forms print it letter by letter. What can go wrong is to take it from the wrong file or commit.
- **number**: a line number, a count of lines, a day, or the letter of a change.
- **whole path**: the plain output prints it in one piece, and the short form does not. It has to be put together.

**Two of the three questions of each message are about words, so 8 of 12.** No question asks for something that only the short form prints.

| Message | 1, words | 2, words | 3 |
| --- | --- | --- | --- |
| search | what a given line of a file says; it is not the first one found in this file | the file that has a given line | number: on which lines of a file the word stands |
| history | the first line of the message of a commit | id and author of the commit with a given message | number: the day of a commit; with `--stat`, how many lines it changed in a file |
| paths | which files stand directly in a folder | the folder of a file | whole path of a file whose name stands in several folders |
| joined | the line of the file after a given one | what a found line says, the message of a commit, or the folder of a file | number: the letter of a changed file in `git status`, or how many lines a file has |

- A question never asks about a file, folder or commit that an earlier question about the same output asked about.
- In the joined line, no answer that is text stood in one of the three outputs before.
- A line in a question or an answer has 12 to 90 characters, and no quotation mark and no backtick, because the judge takes those away.

## Answers

As in the first test, no answer comes from our programs or from a short form. Each is computed twice: once from the plain output, with `awk`, and once from the project, with Git, `find`, `sed` or `awk` over the files. A question whose two answers differ is not used. Both commands stand in each `check/facts.json`.

An answer that is a line of text counts as right by the program only when it is the same line. Any other text goes to two readers.
