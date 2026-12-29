# How the projects, jobs and answers are picked

Written on 28 December 2026, before any session. `go run ./sessions/overall-maker` follows this page, and it needs git, `gh`, `curl` and the network. It runs nothing of a project. No person picked a project, a file, a function or a question.

## Projects

- `search.json` has the 1,000 projects in Go with the most stars, as GitHub listed them on 28 December 2026. The program goes through them in this order.
- `used.txt` has every project that we found in a test, a case or a form of ours, in this repository or in Setsuzoku. Letters and digits only are compared.
- The licence is MIT, Apache 2.0, BSD or ISC, and GitHub gives a size of 3 to 100 MB.
- A project has at least 100 files in Go, no instructions for an AI agent, no parts from other repositories, and no links or names with a space.
- It is not about attacks or holes in security. In an earlier test Claude refused to go on with such a project, on both sides, and the sessions were lost.
- The program finds a job of each kind `code`, `change`, `commands` and `plain` in it.

The first 24 were the test, and the next one is the pilot. One of the 24, `iris`, [left during the recording](README.md#one-project-left-during-the-recording), before any session of it. What was left out stands in `skipped.tsv` with the reason.

Each session finds the files of the project at the chosen commit. Its last 201 commits are on the branch `upstream`, where every author has an invented name.

## Order

Wherever several names fit, the program takes the first one in the order of their hash. So nobody chose, and running it again gives the same.

## Jobs

| Kind | What the program takes |
|---|---|
| `code` | A function whose name occurs once as a declaration, everywhere else as a call, and in no other role. It has two to six callers outside tests. In every second project the question goes one step further, and then the callers are as clear and there are at most twelve names in all. |
| `change` | Such a function in two to six files with 4 to 25 places. No other word contains its name, and the new name is not there yet. |
| `data` | A JSON file of 4,000 to 60,000 characters with a list of at least six records, each with a text of its own. Two questions ask for a value of a record, and one for the number of records. |
| `page` | An HTML file of 6,000 to 90,000 characters without the marks of a template, with at least four links and four headings. Two questions ask for the address of a link, and one for the heading after another one. |
| `commands` | A file with 4 to 15 commits; a word of at least seven letters in 4 to 10 Go files on 20 to 120 lines; a folder with 30 to 400 files. Each is one message, sent after the answer to the one before. |
| `plain` | A Go file of 40 to 400 lines and two of its constants. |

The files for `data` and `page` come from 50 other projects with the same licences, one from each. Those projects come from [the list of an earlier test](../flavors-confirm/search.json), in the order of a hash, and `handed.json` has their addresses and hashes. The agent gets such a file as pasted text and starts in an empty folder.

Each kind has several openings for its request, and they take turns from project to project.

## Answers

The program reads the syntax of the Go files, the JSON, the HTML and the commits itself. It uses no program that is on in the test. Before the freeze, a second script worked out every answer again in another way: `git grep`, `git log` and `git ls-files` for searches, commits and lists, the borders of functions in the text for callers, and the HTML parser of Python for pages. Where the two differed, the kind was repaired or its rule made stricter, and all jobs were made again.

## Check

- An answer that is a number or a list of names is right or wrong. Backticks, a dot at the end, `./` before a path and a type before the name of a method do not count.
- Another text that differs from the right one goes to two AI models that do not see the side. So does a reply that does not end in the lines that were asked for.
- A new name is right when each file that had the old one is the same as before but for the name and white space, and no place is left.
- In every job, no other file of the project may have changed.
