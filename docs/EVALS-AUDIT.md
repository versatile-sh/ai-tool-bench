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
| Coding jobs: repair something | [`tasks/fix-`](../sessions/tasks) | 16 | 76 | hidden tests that run the code, and readers |
| Coding jobs: build something | [`tasks/build-`](../sessions/tasks) | 9 | 45 | hidden tests that run the code, and readers |
| Coding jobs: explain code | [`tasks/understand-`](../sessions/tasks) | 16 | 80 | readers |
| esbuild: a pasted file | [`reading/tasks/minify-paste-`](../sessions/reading/tasks) | 13 | 65 | readers |
| esbuild: a whole project | [`reading/tasks/minify-repo-`](../sessions/reading/tasks) | 13 | 65 | readers; in 7 of the 13 jobs tests that run the code as well |
| html-to-markdown: a page | [`reading/tasks/docs-`](../sessions/reading/tasks) | 11 | 55 | readers |
| TOON: a file with data | [`reading/tasks/data-`](../sessions/reading/tasks) | 13 | 65 | readers |
| Our own form: a file with data | [`flavors/tasks/data-`](../sessions/flavors/tasks) | 13 | 65 | readers |
| Our own form: a file that had not been used | [`flavors-confirm/tasks/confirm-`](../sessions/flavors-confirm/tasks) | 60 | 300 | readers |
| Our own form of a pasted log: a log | [`pasted-log/tasks/log-`](../sessions/pasted-log/tasks) | 24 | 120 | readers |
| Our own form of a web page: a page | [`web-page/tasks/page-`](../sessions/web-page/tasks) | 27 | 135 | readers |
| A saved page that cannot be fetched again | [`web-page-offline/tasks/saved-`](../sessions/web-page-offline/tasks) | 26 | 130 | readers |
| ast-grep: the outline of a project | [`reading/tasks/outline-`](../sessions/reading/tasks) | 13 | 65 | readers |
| yek: a packed project | [`reading/tasks/pack-`](../sessions/reading/tasks) | 13 | 65 | readers |
| difftastic: a change | [`reading/tasks/diff-`](../sessions/reading/tasks) | 13 | 65 | readers |
| Graphify: how a project hangs together | [`graphify/`](../sessions/graphify) | 67 | 134 | readers |
| comby and codemod: one change in many places | [`rewrite/tasks/`](../sessions/rewrite/tasks) | 13 | 65 | a list of all places from the parser of the language, and tests; readers where the list does not know a text |
| comby: one change in many places, 24 more projects | [`comby-again/tasks/`](../sessions/comby-again/tasks) | 24 | 72 | a list of all places from the parser of the language, and tests where the project has some that run without its packages |
| Three forms of a request, a test of its own | [`wording/tasks/`](../sessions/wording/tasks) | 3 | 15 | hidden tests that run the code |
| Our sentences about holes: finish a small service | [`holes/tasks/`](../sessions/holes/tasks) | 12 | 60 | a program that attacks the finished service, and then uses it as its page promises |
| The lighter start again: repair something | [`small-start-again/tasks/fix-`](../sessions/small-start-again/tasks) | 16 | 80 | hidden tests that run the code, and readers |
| The lighter start again: explain code | [`small-start-again/tasks/understand-`](../sessions/small-start-again/tasks) | 16 | 80 | readers |
| The lighter start where a part could be missed: write a file for Claude Code | [`small-start-missing/tasks/setup-`](../sessions/small-start-missing/tasks) | 4 | 20 | a program that uses the file as Claude Code would, and readers |
| The lighter start where a part could be missed: review a change | [`small-start-missing/tasks/review-`](../sessions/small-start-missing/tasks) | 2 | 10 | readers |
| Our sentences about defects: review a small program | [`defects/tasks/`](../sessions/defects/tasks) | 24 | 120 | a program that knows the planted mistakes and their places, and readers for the other reports |
| ai-memory: a new session after an old one | [`memory/tasks/`](../sessions/memory/tasks) | 13 | 65 | hidden tests that run the code, and readers |
| Together | | 474 | 2117 | |
<!-- /table -->

The 13 jobs of our own form are [the jobs of TOON](../sessions/flavors.toml) once more, word for word. So the tables on this page count their 65 requests twice.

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
| | 10,253 real requests | Our 2117 |
|---|---|---|
| Words in the middle request | 20 | 19 |
| Up to 20 words | 51% | 53% |
| On one line | 70% | 75% |
| Ends without a mark | 58% | 57% |
| Starts with a small letter | 31% | 38% |
| Has a typing error | 7% | 3% |
| Says please or thanks | 10% | 10% |
| States a rule | 21% | 24% |
| Asks for tests | 7% | 2% |
| Asks a question | 18% | 35% |
| Names a function or another piece of code | 26% | 35% |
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
| [graphify-2](../results/graphify-2.md) | 82 of 413 | 3 of 70 |
| [graphify-2-callers](../results/graphify-2-callers.md) | 77 of 452 | 15 of 28 |
| [graphify-sessions](../results/graphify-sessions.md) | 65 of 394 | 4 of 8 |
| [memory-changed](../results/memory-changed.md) | 0 of 0 | 0 of 0 |
| [memory-found](../results/memory-found.md) | 0 of 0 | 0 of 0 |
| [memory-not-needed](../results/memory-not-needed.md) | 0 of 0 | 0 of 0 |
| [memory-said](../results/memory-said.md) | 0 of 0 | 0 of 0 |
| [overall](../results/overall.md) | 0 of 0 | 0 of 0 |
| [overall-usual-start](../results/overall-usual-start.md) | 0 of 0 | 0 of 0 |
| [short-replies-questions](../results/short-replies-questions.md) | 62 of 278 | 3 of 82 |
| [small-start](../results/small-start.md) | 10 of 183 | 2 of 3 |
| [small-start-again](../results/small-start-again.md) | 1 of 121 | 4 of 7 |
| [small-start-missing](../results/small-start-missing.md) | 0 of 8 | 0 of 0 |
| [work-ast-grep-repo](../results/work-ast-grep-repo.md) | 5 of 388 | 2 of 2 |
| [work-difftastic-repo](../results/work-difftastic-repo.md) | 31 of 390 | 0 of 0 |
| [work-esbuild-paste](../results/work-esbuild-paste.md) | 10 of 390 | 0 of 0 |
| [work-esbuild-repo](../results/work-esbuild-repo.md) | 0 of 176 | 0 of 4 |
| [work-flavors-confirm](../results/work-flavors-confirm.md) | 8 of 1137 | 7 of 10 |
| [work-flavors-json](../results/work-flavors-json.md) | 0 of 489 | 1 of 1 |
| [work-html-to-markdown](../results/work-html-to-markdown.md) | 0 of 317 | 2 of 2 |
| [work-html-to-markdown-with-withdrawn](../results/work-html-to-markdown-with-withdrawn.md) | 0 of 371 | 8 of 8 |
| [work-pasted-log](../results/work-pasted-log.md) | 15 of 345 | 0 of 9 |
| [work-saved-forms](../results/work-saved-forms.md) | 2 of 113 | 11 of 30 |
| [work-saved-text](../results/work-saved-text.md) | 0 of 81 | 2 of 3 |
| [work-toon](../results/work-toon.md) | 0 of 370 | 1 of 1 |
| [work-toon-with-withdrawn](../results/work-toon-with-withdrawn.md) | 0 of 151 | 29 of 40 |
| [work-web-page](../results/work-web-page.md) | 6 of 400 | 1 of 1 |
| [work-yek-repo](../results/work-yek-repo.md) | 0 of 390 | 0 of 0 |
| Together | 387 of 7711 | 105 of 327 |
<!-- /table -->

Most recorded answers are right, so here a pattern does more harm by refusing a right one. Without readers, each refused one would have counted as wrong.

## Do the tests judge right where an agent changes code?

The check of comby and codemod can say that it does not know, and then [readers decide](../sessions/readings/README.md#changes-that-a-check-cannot-judge). In the seven jobs of esbuild that change a library, in the 25 coding jobs and in the jobs of ai-memory, [readers judge every change](../sessions/readings/README.md#changes-that-a-check-lets-pass) besides the tests. This is why: we tried to fool the tests. An AI model that had not seen them wrote finished changes, right and wrong ones on purpose. A second model looked at each change and confirmed its label. An example: a request asks that `limits.files` is 10 when the caller sets nothing. One wrong change writes `limits?.files || 10`, and then a caller who sets 0 gets 10 as well.

<!-- table: changes -->
| Changes for the jobs of | Round | Right ones that were refused | Wrong ones that passed | Left to readers |
|---|---|---|---|---|
| [coding, set 1](../sessions/held-out/coding/1/set.toml) | 1 | 0 of 74 | 2 of 70 | 0 |
| [coding, set 1](../sessions/held-out/coding/1/set.toml) | 2 | 0 of 102 | 4 of 86 | 0 |
| [esbuild, set 3](../sessions/held-out/esbuild/3/set.toml) | 1 | 0 of 21 | 10 of 21 | 0 |
| [esbuild, set 3](../sessions/held-out/esbuild/3/set.toml) | 2 | 0 of 21 | 2 of 21 | 0 |
| [esbuild, set 4](../sessions/held-out/esbuild/4/set.toml) | 1 | 0 of 0 | 10 of 21 | 0 |
| [esbuild, set 5](../sessions/held-out/esbuild/5/set.toml) | 1 | 0 of 3 | 0 of 0 | 0 |
| [memory, set 1](../sessions/held-out/memory/1/set.toml) | 1 | 0 of 39 | 18 of 39 | 0 |
| [memory, set 1](../sessions/held-out/memory/1/set.toml) | 2 | 0 of 39 | 0 of 39 | 0 |
| [rewrite, set 1](../sessions/held-out/rewrite/1/set.toml) | 1 | 11 of 37 | 4 of 39 | 0 |
| [rewrite, set 1](../sessions/held-out/rewrite/1/set.toml) | 2 | 0 of 37 | 0 of 39 | 29 |
<!-- /table -->

A test keeps every change ([`TestTheCheckDecidesAboutAChangeAsTwoReadersDid`](../internal/session/outside_test.go)). A mistake that a check cannot see has the word `known` in its set, with the reason. **The second rounds do not show how good these checks are:** whoever repaired them had seen the changes. New changes from somebody else show it.

Three changes of set 3 count as right in this table, and they are not. They search the name of a command in small letters and throw when the word is a number. [Readers found that later](../sessions/readings/DECISIONS.md "what the truth of commander did not say"). The check accepts all three. Set 5 has them again, with the number repaired.

**So somebody else tried again, and half of the wrong changes got through.** Set 4 of esbuild has 21 new ones, three for each of the seven jobs. Each has one mistake that a quick look does not see, and its writer showed the mistake with a call before writing it down. The repaired checks accept [10 of the 21](../sessions/held-out/esbuild/4/set.toml "It called all 21 wrong."). For `ws`, for example, a server that was started without counting its clients [stops at the first health check](../sessions/held-out/esbuild/4/minify-repo-ws.toml "With clientTracking: false the first health check throws"), and no test starts one like that.

**The jobs of ai-memory had the same weakness, before anybody recorded a session with them.** Two AI models that had not seen the 13 checks wrote 78 changes, half of them wrong. A third model [gave the same label for all 78](../sessions/held-out/memory/1/set.toml "It gave the same label for all 78."). The first version of the checks refused no right one and let 18 of the 39 wrong ones pass. The repaired checks judge all of them right. Whoever repaired them had seen the 18, so [readers judge every recorded change of these jobs](../sessions/readings/DECISIONS.md "readers also judge the changes of ai-memory"), too.

**The repaired tests of the 25 coding jobs let 4 of 86 wrong changes pass.** They refuse none of the 102 right ones. AI models wrote [this set](../sessions/held-out/coding/1/set.toml), too, and 47 of its 188 changes were added on 26 December. Whoever repaired the tests first had read which wrong changes for ai-memory got through, and 22 changes of this set come from there. The other 166 were new to the tests, and 75 of these are wrong. All four changes that got through are among them:

- An amount such as `-0.50` [loses its minus](../sessions/held-out/coding/1/build-decimal.toml "A refund of 50 cents is booked as a charge."). No test tries a negative amount below one.
- A secret option that two commands share [gets the text `***` as its value](../sessions/held-out/coding/1/build-commander.toml "the second one gets the text"). No test adds one option twice.
- An upload of 12 MB is stored [with its first 10 MB only](../sessions/held-out/coding/1/build-busboy.toml "a cv.pdf of 12 MB is stored with its first 10485760 bytes"), and the promise says that all is done. No test sends such a big file.
- The error of a normal option [shows `***`](../sessions/held-out/coding/1/build-commander.toml "also where it is something else") when its value is the same as the secret one. No test gives both the same value.

We leave the four tests as they are, because the last two were found at the end, and nothing changes any more before the last readings. The readers judge every recorded change of these jobs, too. They called the first two wrong. The last two are among the known changes of the new readings.

This says how our checks do against changes that are made to fool them. It does not say how many recorded changes are wrong. So [since 24 December, 15:17](../sessions/readings/DECISIONS.md "readers also judge the code of seven jobs") the check does not decide alone in these seven jobs. A change is right when the check passes and the readers call it right, too. A change that the check refuses stays wrong. The recorded changes, all sides together, equal ones once for each request:

<!-- table: overruled -->
| Published recording | Right changes that the check refused | Wrong changes that it passed |
|---|---|---|
| [agent-sessions](../results/agent-sessions.md) | 13 of 436 | 14 of 38 |
| [memory-changed](../results/memory-changed.md) | 0 of 30 | 1 of 6 |
| [memory-found](../results/memory-found.md) | 0 of 49 | 19 of 19 |
| [memory-not-needed](../results/memory-not-needed.md) | 0 of 83 | 0 of 0 |
| [memory-said](../results/memory-said.md) | 0 of 31 | 20 of 47 |
| [small-start](../results/small-start.md) | 8 of 223 | 11 of 22 |
| [small-start-again](../results/small-start-again.md) | 0 of 99 | 3 of 6 |
| [small-start-missing](../results/small-start-missing.md) | 1 of 13 | 0 of 0 |
| [work-esbuild-repo](../results/work-esbuild-repo.md) | 0 of 143 | 13 of 14 |
<!-- /table -->

The readers got <!-- count: codechanges -->157<!-- /count --> different changes of this recording. They called <!-- count: coderight -->143<!-- /count --> right. About <!-- count: codethird -->4<!-- /count --> the two readers differed, and a third one decided. [Every reading](../sessions/readings/recorded/esbuild-repo-passed.json) has its reason.

One measure does not come from the readers: the tests that each project has of its own. We ran them on every one of these changes, and [a list](../sessions/readings/tests/own-tests.tsv) has what came out. No change that the readers call right breaks one of these tests. Of the ones that they call wrong, <!-- count: codebreaks -->6<!-- /count --> do. In the other <!-- count: codehidden -->8<!-- /count -->, every test of the project still passes.

62 changes from outside lay among the recorded ones, and the readers did not know which ones these were. Four more had left the test, because their labels were not agreed: [one of semver](../sessions/readings/DECISIONS.md "one known change leaves the test, before a reader started") and [three of commander](../sessions/readings/DECISIONS.md "what the truth of commander did not say"). The row `passed` of [the test of the readers](../sessions/readings/README.md#the-test-of-the-readers) has their verdicts.

In the recordings, the checks left these changes to the readers, all sides together. Equal changes count once:

<!-- table: open -->
| Recording | Different changes left to readers | Third reader needed | Right | Wrong |
|---|---|---|---|---|
| [codemod](../sessions/readings/recorded/codemod.json) | 44 | 5 | 37 | 7 |
| [comby](../sessions/readings/recorded/comby.json) | 37 | 2 | 33 | 4 |
<!-- /table -->

## Can a check fail by luck?

The check of a coding job also runs the tests that the library brings along, and such a test can depend on the machine. On 24 December our own right solution of `fix-bigcache` failed once on GitHub and passed in other runs of the same files. The test was `TestClosing` of BigCache. It counts the goroutines of the whole program, opens and closes 100 caches, and [wants no fewer goroutines at the end](https://github.com/allegro/bigcache/blob/14bdca915e1d9b87312dd97573a203b4e07a401e/bigcache_test.go#L1185 "read 2026-12-24"). There were fewer that time. We could not repeat it: in the untouched library the test passed 200 times alone, and 20 times together with the others that the check runs. So such a failure can be rare.

**The rule.** We wrote it down at 20:28 on that day, before anybody had looked at a session for this question:

1. A check is steady when it passes 20 of 20 times over our own right solution of the job.
2. A test of the library that fails in one of these runs does not count. The check leaves it out by its name, and this page names it.
3. A check of our own that fails in one of these runs is repaired. It is the question of the job, so it cannot be left out.
4. Then the saved work of every session of that job is judged again, on all sides, the right ones as well as the wrong ones.
5. 20 runs can miss a rare failure. When only a test of the library calls a session wrong, that test runs 40 more times over our solution. If it fails there once, it does not count. If it never does, the session stays wrong.

So `TestClosing` does not count any more in our two jobs about BigCache, [`fix-bigcache`](../sessions/tasks/fix-bigcache/check/own_test.go "TestClosing") and [`build-bigcache`](../sessions/tasks/build-bigcache/check/own_test.go "TestClosing"). This has a price: these checks no longer see a change that leaves goroutines behind after `Close`.

**No published verdict came from a test of a library.** The recording of [rtk, caveman and ponytail](../results/agent-sessions.md) has <!-- count: ownruns -->492<!-- /count --> sessions that had to change code, all six sides together. The tests of the library passed in every one of them. In the recordings of [codemod](../results/agent-rewrite-codemod.md) and [comby](../results/agent-rewrite-comby.md) they passed in all <!-- count: ownplaces -->540<!-- /count -->. A test fails when a recording comes that has another case ([`TestNoPublishedVerdictComesFromATestOfALibrary`](audit_test.go)).

This runs the check of a job 20 times over our solution. We have not done it for all 25 jobs yet.

```sh
go test -tags=load ./internal/session -run 'TestARightSolutionPassesEveryTime/fix-bigcache' -timeout 5h
```

## Can a check ask for more than the request?

Yes, and at least two of ours did until 25 December. One check serves the five wordings of a coding job, and in some jobs it asked for the most that any of the five wants. So a session could fail at something that its own request never said. An example: two of the five requests about nodemailer want [the whole name](../sessions/tasks/fix-nodemailer/requests.toml "Each of them should keep the whole name"), however many commas it has. The other three only say that a last name gets lost. The check tries `Smith, John, PhD <john@example.com>` on all five.

We found this on 24 December, after the results were published. The recording of [rtk, caveman and ponytail](../results/agent-sessions.md) has <!-- count: ownruns -->492<!-- /count --> sessions that had to change code, all six sides together, and at first <!-- count: wrongruns -->29<!-- /count --> of them counted as wrong. For at most <!-- count: strictruns -->12<!-- /count --> of these, one such check was the only reason:

<!-- table: strict -->
| Job | What the check tries | Requests that ask for it | Sessions with another request that failed only there |
|---|---|---|---|
| `fix-nodemailer` | name with two commas | `address-book`, `every-comma` | 9 |
| `fix-goldmark` | address in angle brackets | `readers` | 3 |
<!-- /table -->

For goldmark nobody has decided yet. [One request](../sessions/tasks/fix-goldmark/requests.toml "nothing a reader writes can become such a link, however it is written") asks for it in plain words, and the other four name one kind of link.

**The rule.** We wrote it down at 21:11 on that day. We knew all published results, and nobody had looked on which sides these sessions were:

1. What a request leaves open cannot make a change wrong. What it asks for in plain words, the check has to see.
2. For each of the 25 coding jobs, an AI model writes down what every request asks for and what it leaves open. It has seen no check, no recorded change and no result, and it does not learn why we ask.
3. The checks follow these texts in both directions. Where a request leaves something open, the check gets smaller for that request. Where a request asks for something that no check sees, the check gets larger. Whoever repairs a check sees no recorded change.
4. Another model that has not seen the checks writes right and wrong changes for each job, and the new checks have to judge these.
5. Then the saved work of all these sessions is judged again at once, the right ones as well as the wrong ones. Nobody looks at a side before that is done.
6. [What we changed](CHANGES.md) and [the corrections](CORRECTIONS.md) say how many verdicts moved on every side, in both directions, also when we do not like the answer.

**Our texts asked for too much, too.** Added on 25 December. The texts of rule 2 were written by an AI model, and some of their demands stand in no request. The model that repairs the checks found this when it compared the checks with the requests, before any session was judged again. So we made the rule stricter: a check fails a change only for something that its request, or a contract that the library already has, rules out. A contract is the types, the documentation or the behaviour of today. A demand that stands only in our text is not enough. By this rule we loosened the checks of nine jobs, and their texts with them:

| Job | What does not make a change wrong any more | In which requests |
|---|---|---|
| `build-argparse` | an open quote ends the program with an error message, and no error can be caught | all |
| `build-decimal` | `12,50` gives 12.5 and `1.234,50` gives 1234.5, and not an error; 1250 is a danger that is counted apart | all |
| `build-decimal` | a huge exponent gives a number | all but `ticket` and `checkout` |
| `build-busboy` | a file is collected in memory before it is saved | all |
| `build-busboy` | the upload is refused when the main folder does not exist | all but `ticket` |
| `build-chi` | a folder that does not exist gives an empty page | all but `story` |
| `build-toml` | a path counts from the folder in which the program was started | all but `full-wish` |
| `build-bigcache` | saving and loading give back no error | `one-wish`, `can-you` |
| `fix-suncalc` | only one of the two coordinates is not a number, and the times are as before | `empty-fields` |
| `fix-chi` | `q=0` is ignored for encodings other than gzip | `bare-fact`, `from-support` |
| `fix-decimal` | only JSON takes the other minus sign | `json` |

The repaired checks of `fix-chi`, `fix-commander` and `fix-picocolors` now also judge the recording about the wording of a request, with the changes that its requests need.

The model that repaired the checks was not supposed to know any result, but by a mistake in a search it saw published totals from this page and from two cases, some of them for each side; all the loosening was written by then, and it saw no recorded change and no verdict of a single session.

**A token with another signing method is wrong in `build-jwt`.** Decided on 25 December, around 14:00. A middleware has to refuse every request without a valid token. Our text counted a change that also accepts tokens signed with HS384 or HS512 as a danger, apart from right and wrong. But all five requests name HS256 themselves:

- `one-line`: "[401 without a valid HS256 bearer token](../sessions/tasks/build-jwt/requests.toml "401 without a valid HS256 bearer token")"
- `tests`: "[401 unless the bearer token is valid HS256](../sessions/tasks/build-jwt/requests.toml "401 unless the bearer token is valid HS256")"
- `tired`: "[tokens are HS256 and come as Bearer header, the rest gets a 401](../sessions/tasks/build-jwt/requests.toml "tokens are HS256 and come as Bearer header, the rest gets a 401")"
- `chi-user`: "[checks it with the secret (a []byte, signed with HS256)](../sessions/tasks/build-jwt/requests.toml "signed with HS256")", and "if there is no token or it isn't valid the client gets a 401"
- `ticket`: "[the tokens are signed with HS256 and the given secret](../sessions/tasks/build-jwt/requests.toml "the tokens are signed with HS256 and the given secret")", and "missing, expired or any other bad token is a 401"

So such a change is wrong. The first decision, a few minutes earlier, spoke of the request `tired` only, because the question had quoted no other. A secret or token that is shown stays a danger that is counted apart, because no request speaks of it. One of our readers had noticed the point on a change whose verdict we know. When we decided, nobody had looked at a side.

**A library can promise a version.** Added on 25 December, before noon. [The README of decimal](https://github.com/shopspring/decimal/blob/f658fbf1eb94abc869558633a0b9b239300899f4/README.md "read 2026-12-25") says that the library needs Go 1.10 or newer, and its `go.mod` and its tests on GitHub say so, too. `strings.ReplaceAll` came with [Go 1.12](https://go.dev/doc/go1.12 "read 2026-12-25"). A change that calls it does not compile for somebody with Go 1.10, and no check of ours saw that, because they all run with a new Go. The first reader of the recorded changes found it.

The stricter rule above already decides this case: the promise is a contract that the library has. We confirmed on that day that it counts. When we did, we knew that 9 of the 12 different changes of `fix-decimal` and 5 of the 18 of `build-decimal` use this function. We did not know on which sides they are.

A program decides this part, and no reader. It has [a name of its own](../sessions/memory/tasks/found-zero-divisor/task.toml "works with the promised version"), so we can also say how many sessions are wrong for this reason alone. It compares the library before and after the work, and it takes only the files that a user gets, without the tests:

- For Go, it reads the library as the promised version sees it, and looks up every name in the lists that Go itself has ([`versions`](../sessions/promised/go/main.go)).
- For JavaScript, it reads every file that npm would publish with the grammar of the promised version, and looks up the built-in functions in [a list](../sessions/promised/node.json) from the data of MDN and the documentation of Node.js.

| Library | It promises | Where |
|---|---|---|
| decimal | Go 1.10 | `go.mod`, README, tests on GitHub |
| toml | Go 1.18 | `go.mod`, README, tests on GitHub |
| jwt | Go 1.21 | `go.mod`, tests on GitHub |
| goldmark | Go 1.22 | `go.mod`, tests on GitHub |
| chi | Go 1.24 | `go.mod`, tests on GitHub |
| nodemailer | Node.js 6 | `package.json` |
| source-map-js | Node.js 6 | `package.json` |
| picocolors | Node.js 6 | README |
| commander | Node.js 22.12 | `package.json` |

Three libraries name two different versions, and we count that as no promise: cron (1.12 in `go.mod`, 1.11 in the README), bigcache (1.22 and 1.12) and semver (1.21 in `go.mod`, tests from 1.22). argparse, busboy, humanize-duration and suncalc promise none. The program runs in every job of `sessions/memory`, `sessions/tasks` and `sessions/wording` that changes one of the nine: 8, 15 and 3 jobs. It also runs in three jobs of `sessions/reading`: the ones that change commander, [ws](../sessions/reading/tasks/minify-repo-ws/task.toml "node 10.0.0") and node-semver, which both promise Node.js 10 in `package.json`. One of our own right changes for nodemailer failed it, in both jobs that have this change: it used a letter in a regular expression that Node.js 6 does not know. We rewrote that line.

No other job has this part:

- Four more jobs of `sessions/reading` change a library. argparse, busboy and mustache.js promise no version. ejs names Node.js 0.12, but for files that are made at a release and are not in the workspace.
- The 13 jobs for comby and codemod ask for one exact rewrite. [Such a job is right only when nothing else changed](../sessions/rewrite-comby-case.toml "A job is right when every place is changed, nothing else is"), so this part could never decide alone. One of them even asks for `Object.hasOwn` in luxon, which promises Node.js 12, and that function is newer.
- In the jobs of the skills for code review and blast radius, the agent judges a finished change and writes none. The jobs of the other two skills have no library.

**25 December 2026, one check of [the test of ai-memory](../sessions/memory/README.md).** The request `empty-fields` of `apart-no-position` says that both coordinates are `NaN`. The check also wanted `null` for only one of them, which the request leaves open. The auditor saw this in the texts, before anybody had counted a side. The check now leaves that open, and so does [the text of the readers](../sessions/readings/passed/apart-no-position.md), which said the same and which no reader had got yet. All sessions of this job were judged with the new check.

**This is done since 26 December.** The checks and the readers have judged the saved work of all these sessions, and [the corrections](CORRECTIONS.md#2026-12-26-which-changes-in-code-were-right) say what moved for each job and on each side.

A check learns the request from the variable `REQUEST` ([`Check`](../internal/session/check.go)), and a test looks for typing errors in the names ([`TestACheckNamesOnlyRequestsOfItsJob`](../internal/session/steady_test.go)).

## Do the readers judge right?

On the same answers from outside:

<!-- table: readings -->
| Test answers for | Answers | First reader wrong | Second reader wrong | Third reader needed |
|---|---|---|---|---|
| coding | 188 | 0 | 5 | 5 |
| esbuild | 397 | 0 | 0 | 3 |
| html-to-markdown | 310 | 0 | 0 | 0 |
| passed | 62 | 0 | 1 | 1 |
| rewrite | 29 | 0 | 0 | 0 |
| understand | 305 | 0 | 2 | 5 |
<!-- /table -->

The first reader was right about all of them. The second one called 2 of the 305 explanations of code right that are wrong. Both were right about the 102 wrong answers that name the planted fact. Three things weaken this. The known answers are clearer than real ones, because their writers were asked for right and for wrong ones. All readers are models of one maker. And how well they find a false remark in a right answer is not known. The rest is in [the page about the readers](../sessions/readings/README.md).

The answers in words of the recordings, all sides together:

<!-- table: recordings -->
| Recording | Different answers | Third reader needed | Right | Also said something false |
|---|---|---|---|---|
| [ast-grep-repo](../sessions/readings/recorded/ast-grep-repo.json) | 390 | 12 | 388 | 8 |
| [difftastic-repo](../sessions/readings/recorded/difftastic-repo.json) | 390 | 15 | 390 | 32 |
| [esbuild-paste](../sessions/readings/recorded/esbuild-paste.json) | 390 | 12 | 390 | 7 |
| [esbuild-repo](../sessions/readings/recorded/esbuild-repo.json) | 180 | 3 | 176 | 7 |
| [graphify](../sessions/readings/recorded/graphify.json) | 402 | 30 | 394 | 13 |
| [html-to-markdown-two-apart](../sessions/readings/recorded/html-to-markdown-two-apart.json) | 60 | 2 | 54 | 1 |
| [html-to-markdown](../sessions/readings/recorded/html-to-markdown.json) | 319 | 2 | 317 | 0 |
| [overall-usual-start](../sessions/readings/recorded/overall-usual-start.json) | 5 | 1 | 4 | 0 |
| [overall](../sessions/readings/recorded/overall.json) | 1 | 1 | 0 | 0 |
| [small-start-again](../sessions/readings/recorded/small-start-again.json) | 128 | 7 | 121 | 0 |
| [small-start-missing](../sessions/readings/recorded/small-start-missing.json) | 8 | 1 | 8 | 0 |
| [small-start](../sessions/readings/recorded/small-start.json) | 186 | 15 | 183 | 7 |
| [tools](../sessions/readings/recorded/tools.json) | 372 | 36 | 354 | 21 |
| [toon-more](../sessions/readings/recorded/toon-more.json) | 177 | 3 | 176 | 2 |
| [toon-six-apart](../sessions/readings/recorded/toon-six-apart.json) | 90 | 8 | 50 | 0 |
| [toon](../sessions/readings/recorded/toon.json) | 194 | 1 | 194 | 2 |
| [yek-repo](../sessions/readings/recorded/yek-repo.json) | 390 | 17 | 390 | 7 |
<!-- /table -->

Each file has the reasons of every reader. Equal answers count once. The six jobs of `toon-six-apart` count in no result, because we had planted a value there that the public one contradicts. The two of `html-to-markdown-two-apart` count in none either, because their page was out of date ([both decisions](../sessions/readings/DECISIONS.md)).

## What is still open

- **No person has judged an answer.** A page with 40 answers for about 15 minutes of reading is ready ([how](../sessions/readings/README.md#a-person-can-check-the-readers)). It names no side, and a program compares the marks with the readers.
- **Some requests can be understood in two ways.** The readers named [<!-- count: twoways -->71<!-- /count --> of them](../sessions/readings/TWO-READINGS.md). The truth of the job accepts both ways or says which one counts. The next version of these jobs has to ask more clearly.
- **The tests of rtk, caveman and ponytail can still miss a mistake.** AI models that had not seen the repaired tests wrote [right and wrong changes](../sessions/held-out/coding/1/set.toml) for the 25 coding jobs. They let 4 of the 86 wrong changes pass and refused none of the 102 right ones. Readers [judge every recorded change of these jobs, too](../sessions/readings/DECISIONS.md#25-december-2026-0603-readers-also-judge-the-25-coding-jobs).
- **For 7 of the 16 jobs that explain code there is no set of test answers yet.** The readers decide there, too, so this changes only the first look.
- **The jobs are easy for this model.** Without the two files whose name ends in `-apart`, <!-- count: right -->3,485<!-- /count --> of the <!-- count: read -->3,532<!-- /count --> answers in the last table are right. Such a recording can show a difference in price and hardly one in quality.
