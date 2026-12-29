# How the projects, jobs and answers are picked

Written on 29 December 2026, before any session. `go run ./sessions/overall-maker overall-usual-start` follows this page. It needs git, `gh`, `curl` and the network, and it runs nothing of a project. No person picked a project, a file, a function or a question.

**The rule is that of [the first test](../overall/rule.md), word for word,** and the same program follows it. Kinds of jobs, limits, order, answers and check stand there. Only this differs:

- **`used.txt` is longer.** It also has every project of the first test, with the projects of its pasted files, and every project that we have found since in a plan, a job or a form of ours. Letters and digits only are compared.
- **The list of projects is the same,** [`search.json`](../overall/search.json) of 28 December 2026. The program begins at its top again and passes over what is used. So these projects have fewer stars than those of the first test.
- **The first 24 are the test, and the next one is the pilot.** What was left out stands in `skipped.tsv` with the reason.
- **No project may have files that Git changes when they are committed again.** One such project had to leave the first test. [A list](../../internal/session/testdata/same-tree.tsv) says that all 25 are free of that.
- **Two limits for the questions about commits are stricter.** The last commit of a file has to be the same one with and without the simpler history that `git log` shows for one file, and the commit that is asked for by its message has to be the only one with it. The second script found one job for each before the freeze. The program now passes over such files, and the jobs were made again. No job of the first test has either problem.

The files for `data` and `page` come from 50 other projects, one from each, and `handed.json` has their addresses and hashes. None of them was in the first test.

Every answer was worked out a second time by another script before the freeze, as in the first test: with `git grep`, `git log` and `git ls-files`, with the borders of functions in the text, and with the HTML and JSON readers of Python.
