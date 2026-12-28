# How the projects, commands and questions are picked

Written on 2026-12-28, before any session. The program of [the first test](../short-outputs/rule.md) follows it: `go run ./sessions/short-outputs-maker again`. Its rule holds here, too, except for what this page says.

## Projects

- The same list of 1,163 repositories, in its order. It begins at number 232, because the first test looked at the 231 before.
- `used.txt` has the projects of the first test and all others that we found in a test, a case or a form of ours, in this repository or in Setsuzoku. Letters and digits only are compared.
- GitHub says that the project has at most 200 MB.
- The program finds an output with three questions for each of the four commands.

The first 34 are the test, and the next one is the pilot. What was left out stands in `skipped.tsv` with the reason.

## What each side finds in a project

The files, the 201 commits and the invented names are as in the first test. The times of the files are the same, too.

## Outputs and questions

An output has 3,000 to 28,000 characters in plain form; for `ls` it is 500 to 28,000. Our short forms are not looked at. A question never names a line that an earlier question about the same output named.

| Command | 1 | 2 | 3 |
| --- | --- | --- | --- |
| `find DIR -type f` | the whole path of a file whose name stands in several folders, told by the folder around it | the same for another name in another folder | the same once more |
| `ls DIR`, `ls -R DIR` or `ls -l DIR`, in turn from project to project, and the next one when none fits | the three questions of the first test about this command | | |
| `git diff OLD NEW` | the first and last line number of a removed block of at least 5 lines | the same for another block | the same once more |
| `git show COMMIT` | the first and last line number of a removed block of at least 5 lines | the same for an added block of at least 5 lines, in the new file | the line number of an added line that is not the first of its block |

The questions about a path and about a removed block have the words of the first test, in which the old short forms lost four answers. So "as printed" is still in the question about a path.

## Answers

As in the first test, no answer comes from our programs. Each is computed twice, once from the plain output and once from the project. A question whose two answers differ is not used. They ask Git and `find` in the project, or `awk` and `grep` over the output, and both commands stand in each `check/facts.json`.
