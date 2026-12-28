# How the projects, commands and questions are picked

Written on 2026-12-26, before any project of this test was downloaded. A program follows it: `sessions/short-outputs-maker`.

## Projects

The list is `sessions/flavors-confirm/search.json`, in its order: 1,163 repositories of GitHub with a permissive licence, most stars first, saved on 2026-12-25. A repository is taken when all of this holds:

1. Its name is not in `used.txt`. That file has the projects with which our short forms of these commands were made or examined. Letters only are compared, so `go` also bars `golang/go`.
2. GitHub says that it has at most 300 MB. Every session works on a copy of its own.
3. Its default branch has more than 200 commits.
4. Its newest commit has more than 200 files of code, counted by the endings that the program names.
5. At its top there is no `CLAUDE.md`, no `.claude` and no `.mcp.json`. Those would give Claude orders or start programs, and neither belongs to this question.
6. It has no parts from other repositories (submodules of Git), because the recorder cannot rebuild its history then.
7. The program finds an output with three questions for each of the seven commands.

The first 20 are the test. The next one is the pilot, which counts nowhere. Each project is pinned at the newest commit of its default branch at the hour of the choice, with its last 201 commits. What was left out stands in `skipped.tsv` with the reason.

## What both sides find in a project

- The files of the pinned commit, as one commit, and the 201 real commits in the branch `upstream`.
- Every author has an invented name and an address at example.com, through a file of Git that maps names. An output that still has a real address is not used.
- All files have the time 2026-12-21 09:14 UTC. Those that the last 50 commits changed have 2026-12-23 16:40 UTC. So a long list has a time that most files share, and others.

## Outputs

An output has 3,000 to 28,000 characters in plain form; for `ls` it is 500 to 28,000. It is ASCII, has no address of a person, and no name with a space. Its last line has a word, because Claude Code cuts empty lines at the end and neither side would get the whole output. The folders, files and commits of a project are sorted by the SHA-256 of `short outputs 1`, the command and their name. The first that fits and gives three questions is taken. Our short form is not looked at.

| Command | What is tried |
| --- | --- |
| `find DIR -type f` | every folder |
| `ls DIR` | every folder |
| `ls -R DIR` | every folder |
| `ls -l DIR` | every folder |
| `git diff OLD NEW` | each commit without a merge, against the one before it |
| `git show COMMIT` | the same commits, and not the one of `git diff` |
| `git blame COMMIT -- FILE` | every file |

Folder means a folder below the top of the project.

## Questions

Three for each output, 21 for each project. The things that a question asks about are sorted in the same way, and the first that fits is taken. A question about a change never names a line that an earlier question of the same output named, because that would give its answer away.

| Command | 1 | 2 | 3 |
| --- | --- | --- | --- |
| `find` | the whole path of a file whose name stands in several folders, told by the folder around it | how many files stand directly in one folder that also has folders with files | which files stand directly in one deeper folder |
| `ls` | is a name there; in every second project one that is almost there and is not | how many entries have one ending | the entry after a given one |
| `ls -R` | in which folders a name stands | what stands in one deeper folder | which of three folders has the fewest entries |
| `ls -l` | size and time of a file that has the shared time | the same for a file with the other time | which of three can be executed; without such a file, which one is a link or a folder |
| `git diff` | the old line numbers of a block of three or more removed lines | the new line number of an added line that is not the first of its block | which of three lines was added, and in which file |
| `git show` | who wrote the commit, and on which day | the new line number of an added line that is not the first of its block | was a line that is not the first of its block added or removed; in every second project it was removed |
| `git blame` | commit and author of a line that is not the first of its run, of a commit that stood above before | which lines of a range belong to one commit | the oldest line of a range |

## Answers

No answer comes from our programs. Each is computed twice, and a question whose two answers differ is not used:

- from the plain output, by `awk`, `grep`, `sort` and `date` of the image;
- from the project itself, by `find`, `stat`, `test` and Git.

Both commands stand beside each answer in `<job>/check/facts.json`.
