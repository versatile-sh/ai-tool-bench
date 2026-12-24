# Audit of the requests, the answers and the checks

2026-12-24. The question was: do we ask what people ask, is what we call right really right, and does a judge of ours judge as a careful person would? How to write a new job is in [REQUESTS-AND-CHECKS.md](REQUESTS-AND-CHECKS.md).

## In short

- **The first 18 jobs did not sound like people.** The shortest request had 100 words, and all began with the same words. Of the new ones, half have 20 words or fewer.
- **Few facts were false. The way we asked was the weak part.** Some requests could be answered in two ways, some gave the answer away, and some jobs held an older value beside the planted one.
- **No pattern can judge a sentence.** Three versions of our patterns met answers that others had written. The last one still let 30 of 45 wrong answers pass that name the right value and then say something false. So two readers judge every free answer now, and a third one decides where they differ.
- **Those readers are AI models.** Together they misjudged <!-- count: misjudged -->0<!-- /count --> of <!-- count: known -->1,012<!-- /count --> test answers whose verdict we know. No person has judged an answer yet.

## What there is

<!-- table: jobs -->
| Jobs | Folder | Number | Requests | Who decides |
|---|---|---|---|---|
| Coding jobs: repair something | [`tasks/fix-`](../sessions/tasks) | 16 | 76 | hidden tests that run the code |
| Coding jobs: build something | [`tasks/build-`](../sessions/tasks) | 9 | 45 | hidden tests that run the code |
| Coding jobs: explain code | [`tasks/understand-`](../sessions/tasks) | 16 | 80 | readers |
| esbuild: a pasted file | [`reading/tasks/minify-paste-`](../sessions/reading/tasks) | 13 | 65 | readers |
| esbuild: a whole project | [`reading/tasks/minify-repo-`](../sessions/reading/tasks) | 13 | 65 | tests that run the code, or readers |
| html-to-markdown: a page | [`reading/tasks/docs-`](../sessions/reading/tasks) | 11 | 55 | readers |
| TOON: a file with data | [`reading/tasks/data-`](../sessions/reading/tasks) | 13 | 65 | readers |
| ast-grep: the outline of a project | [`reading/tasks/outline-`](../sessions/reading/tasks) | 13 | 65 | readers |
| yek: a packed project | [`reading/tasks/pack-`](../sessions/reading/tasks) | 13 | 65 | readers |
| difftastic: a change | [`reading/tasks/diff-`](../sessions/reading/tasks) | 13 | 65 | readers |
| Graphify: how a project hangs together | [`graphify/`](../sessions/graphify) | 67 | 134 | readers |
| comby and codemod: one change in many places | [`rewrite/tasks/`](../sessions/rewrite/tasks) | 13 | 65 | a list of all places from the parser of the language, and tests; readers where the list does not know a text |
| Three forms of a request, a test of its own | [`wording/tasks/`](../sessions/wording/tasks) | 3 | 15 | hidden tests that run the code |
| Together | | 213 | 860 | |
<!-- /table -->

"Readers" means two AI models that read blind, and a third one where they differ ([how](../sessions/readings/README.md)). Patterns give a first look at these answers, and their word is published beside the one of the readers.

The jobs for [skills](../sessions/skills/README.md) are not in this table: twelve for each skill, with five requests each. The [tests of single texts](../cases) ask no agent.

## Are the expected answers true?

Most free answers rest on a **planted fact**: a value that we changed in our copy of the source, so that nobody can know it by heart. What is true for a job, and what else is true around it, stands in [`sessions/readings/truth`](../sessions/readings/truth), one page for each job. The readers get this page.

- **We looked up every expected answer again**, in the source as the agent gets it, for each job that has such a page. Four of them we also ran in a container: the width of argparse (22), the port of commander (9330), the length of a name in ejs (14) and the longest text of semver (174). All of them were as the job said.
- **A test holds this now.** [`TestAPlantedFactIsTheOnlyTruthThatASideReceives`](../internal/session/reading_test.go) searches everything that a side receives for an older value.

What was wrong, and is repaired:

| Fault | Where | How we found it |
|---|---|---|
| An older value stood beside the planted one, in a comment, in the documentation or in a second file | four jobs, for example 100 beside 150 in `router` | reading the whole source and not only the changed line |
| A request could be answered in two ways, and only one was called right | eleven requests | the two readers of the outside answers did not agree |
| The request gave the answer away, as the "example" of a format: `kept: 5`, `source: implied`, `lines: Ada Lovelace` | three of the first 18 jobs | reading the request without the source |
| Yes or no was enough, so luck gives half of the points | the first jobs that explain code | the same |
| "Code unchanged" did not see a new file, or looked only into one folder | the first jobs that explain code | planting such a change |
| An answer with a true second reason was called wrong | `koa` of esbuild | answers from outside |
| The planted value contradicts a public one, so a careful agent corrects our file and its answer counts as wrong | six of the 13 jobs with data | [reading the reasons](../sessions/readings/DECISIONS.md) of the readers after the recording |
| A page, unchanged, says what is no longer so in public, and a careful agent looks there | two of the 13 pages of documentation | the same |

## Do the requests sound like people?

Every request that is in this repository today, beside the [real ones](HUMAN-REQUESTS.md):

<!-- table: habits -->
| | 10,253 real requests | Our 860 |
|---|---|---|
| Words in the middle request | 20 | 19 |
| Up to 20 words | 51% | 53% |
| On one line | 70% | 81% |
| Ends without a mark | 58% | 55% |
| Starts with a small letter | 31% | 39% |
| Has a typing error | 7% | 3% |
| Says please or thanks | 10% | 11% |
| States a rule | 21% | 27% |
| Asks for tests | 7% | 3% |
| Asks a question | 18% | 42% |
| Names a function or another piece of code | 26% | 51% |
<!-- /table -->

**Ours ask twice as many questions and name twice as much code as people do.** That follows from the jobs: most of them have to end in one clear answer that somebody can check.

**What the numbers cannot see:** AI models wrote all of our requests, and nobody typed them in the middle of real work. The program compares length and habits. It does not know whether a person would ask for this at all.

**The jobs for skills were long and alike, too.** Of the first 38 none had 20 words or fewer, 82% said please, and the 12 of `code-review` followed one sentence. Their requests were written again before anybody recorded them. [`go run ./cmd/evals check sessions/skills/<skill>/plan.toml`](../cmd/evals/main.go) says how varied they are now.

## Do the patterns judge right?

Others wrote answers for our jobs, right and wrong ones on purpose, without seeing a check, and a second reader confirmed each label. `go run ./cmd/evals outside sessions/held-out/*/*` prints every round, and the table of all rounds is in [RIGHT-ANSWERS.md](RIGHT-ANSWERS.md#how-often-the-program-was-wrong). For the finished patterns of esbuild, both sets together:

| Answers from outside | Judged wrongly |
|---|---|
| Right, in full sentences | 2 of 100 were refused |
| Right, clipped | 1 of 96 was refused |
| Wrong, without the planted fact | 0 of 156 passed |
| Wrong, and the planted fact is named | 30 of 45 passed |

A pattern sees that a value is there. It does not see that the sentence turns it around. That is why its word is shown as "names the planted fact" and not as "right".

Nothing is planted in the jobs that explain code, so their patterns look for the parts of an explanation. For 9 of the 16 jobs we have test answers as well ([set 2](../sessions/held-out/understand/2/set.toml)). The last patterns refused 19 of 153 right ones, and 28 of 152 wrong ones passed.

**What the patterns said about the answers in the recordings**, beside the word of the readers and all sides together:

<!-- table: looks -->
| Published recording | Right answers that the patterns refused | Wrong answers that they passed |
|---|---|---|
| [agent-rewrite-codemod](../results/agent-rewrite-codemod.md) | 0 of 0 | 0 of 0 |
| [agent-rewrite-comby](../results/agent-rewrite-comby.md) | 0 of 0 | 0 of 0 |
| [agent-sessions](../results/agent-sessions.md) | 13 of 354 | 10 of 18 |
| [graphify-sessions](../results/graphify-sessions.md) | 31 of 197 | 3 of 4 |
| [work-ast-grep-repo](../results/work-ast-grep-repo.md) | 5 of 388 | 2 of 2 |
| [work-difftastic-repo](../results/work-difftastic-repo.md) | 16 of 195 | 0 of 0 |
| [work-esbuild-paste](../results/work-esbuild-paste.md) | 5 of 195 | 0 of 0 |
| [work-esbuild-repo](../results/work-esbuild-repo.md) | 0 of 88 | 0 of 2 |
| [work-html-to-markdown](../results/work-html-to-markdown.md) | 0 of 317 | 2 of 2 |
| [work-html-to-markdown-with-withdrawn](../results/work-html-to-markdown-with-withdrawn.md) | 0 of 371 | 8 of 8 |
| [work-toon](../results/work-toon.md) | 0 of 191 | 0 of 0 |
| [work-toon-with-withdrawn](../results/work-toon-with-withdrawn.md) | 0 of 151 | 29 of 40 |
| [work-yek-repo](../results/work-yek-repo.md) | 0 of 390 | 0 of 0 |
| Together | 70 of 2837 | 54 of 76 |
<!-- /table -->

Most recorded answers are right, so here a pattern does more harm by refusing a right one. Without readers, each refused one would have counted as wrong.

## Do the tests judge right where an agent changes code?

The tests decide alone here. Only the check of comby and codemod can say that it does not know, and then [readers decide](../sessions/readings/README.md#changes-that-a-check-cannot-judge). We tried to fool the tests: an AI model that had not seen them wrote finished changes, right and wrong ones on purpose. A second model looked at each change and confirmed its label. An example: a request asks that `limits.files` is 10 when the caller sets nothing. One wrong change writes `limits?.files || 10`, and then a caller who sets 0 gets 10 as well.

<!-- table: changes -->
| Changes for the jobs of | Round | Right ones that were refused | Wrong ones that passed | Left to readers |
|---|---|---|---|---|
| [esbuild, set 3](../sessions/held-out/esbuild/3/set.toml) | 1 | 0 of 21 | 10 of 21 | 0 |
| [esbuild, set 3](../sessions/held-out/esbuild/3/set.toml) | 2 | 0 of 21 | 2 of 21 | 0 |
| [rewrite, set 1](../sessions/held-out/rewrite/1/set.toml) | 1 | 11 of 37 | 4 of 39 | 0 |
| [rewrite, set 1](../sessions/held-out/rewrite/1/set.toml) | 2 | 0 of 37 | 0 of 39 | 29 |
<!-- /table -->

A test keeps every change ([`TestTheCheckDecidesAboutAChangeAsTwoReadersDid`](../internal/session/outside_test.go)). A mistake that a check cannot see has the word `known` in its set, with the reason. **The second rounds do not show how good these checks are:** whoever repaired them had seen the changes. New changes from somebody else would show that.

In the recordings, the checks left these changes to the readers, all sides together. Equal changes count once:

<!-- table: open -->
| Recording | Different changes left to readers | Third reader needed | Right | Wrong |
|---|---|---|---|---|
| [codemod](../sessions/readings/recorded/codemod.json) | 22 | 0 | 15 | 7 |
| [comby](../sessions/readings/recorded/comby.json) | 22 | 0 | 16 | 6 |
<!-- /table -->

## Do the readers judge right?

On the same answers from outside:

<!-- table: readings -->
| Test answers for | Answers | First reader wrong | Second reader wrong | Third reader needed |
|---|---|---|---|---|
| esbuild | 397 | 0 | 0 | 3 |
| html-to-markdown | 310 | 0 | 0 | 0 |
| rewrite | 29 | 0 | 0 | 0 |
| understand | 305 | 0 | 2 | 5 |
<!-- /table -->

The first reader was right about all of them. The second one called 2 of the 305 explanations of code right that are wrong. Both were right about the 102 wrong answers that name the planted fact. Three things weaken this. The known answers are clearer than real ones, because their writers were asked for right and for wrong ones. All readers are models of one maker. And how well they find a false remark in a right answer is not known. The rest is in [the page about the readers](../sessions/readings/README.md).

The answers in words of the recordings, all sides together:

<!-- table: recordings -->
| Recording | Different answers | Third reader needed | Right | Also said something false |
|---|---|---|---|---|
| [ast-grep-repo](../sessions/readings/recorded/ast-grep-repo.json) | 390 | 12 | 388 | 8 |
| [difftastic-repo](../sessions/readings/recorded/difftastic-repo.json) | 195 | 7 | 195 | 15 |
| [esbuild-paste](../sessions/readings/recorded/esbuild-paste.json) | 195 | 6 | 195 | 1 |
| [esbuild-repo](../sessions/readings/recorded/esbuild-repo.json) | 90 | 1 | 88 | 4 |
| [graphify](../sessions/readings/recorded/graphify.json) | 402 | 30 | 394 | 13 |
| [html-to-markdown-two-apart](../sessions/readings/recorded/html-to-markdown-two-apart.json) | 60 | 2 | 54 | 1 |
| [html-to-markdown](../sessions/readings/recorded/html-to-markdown.json) | 319 | 2 | 317 | 0 |
| [tools](../sessions/readings/recorded/tools.json) | 372 | 36 | 354 | 21 |
| [toon-more](../sessions/readings/recorded/toon-more.json) | 90 | 1 | 90 | 1 |
| [toon-six-apart](../sessions/readings/recorded/toon-six-apart.json) | 90 | 8 | 50 | 0 |
| [toon](../sessions/readings/recorded/toon.json) | 101 | 1 | 101 | 2 |
| [yek-repo](../sessions/readings/recorded/yek-repo.json) | 390 | 17 | 390 | 7 |
<!-- /table -->

Each file has the reasons of every reader. Equal answers count once. The six jobs of `toon-six-apart` count in no result, because we had planted a value there that the public one contradicts. The two of `html-to-markdown-two-apart` count in none either, because their page was out of date ([both decisions](../sessions/readings/DECISIONS.md)).

## What is still open

- **No person has judged an answer.** A page with 40 answers for about 15 minutes of reading is ready ([how](../sessions/readings/README.md#a-person-can-check-the-readers)). It names no side, and a program compares the marks with the readers.
- **Jobs that change code have no readers**, except for the unclear changes of comby and codemod. For rtk, caveman and ponytail nobody has tried to fool the tests yet.
- **For 7 of the 16 jobs that explain code there is no set of test answers yet.** The readers decide there, too, so this changes only the first look.
- **The jobs are easy for this model.** Without the two files whose name ends in `-apart`, <!-- count: right -->2,512<!-- /count --> of the <!-- count: read -->2,544<!-- /count --> answers in the last table are right. Such a recording can show a difference in price and hardly one in quality.
