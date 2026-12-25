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
| esbuild: a whole project | [`reading/tasks/minify-repo-`](../sessions/reading/tasks) | 13 | 65 | readers; in 7 of the 13 jobs tests that run the code as well |
| html-to-markdown: a page | [`reading/tasks/docs-`](../sessions/reading/tasks) | 11 | 55 | readers |
| TOON: a file with data | [`reading/tasks/data-`](../sessions/reading/tasks) | 13 | 65 | readers |
| ast-grep: the outline of a project | [`reading/tasks/outline-`](../sessions/reading/tasks) | 13 | 65 | readers |
| yek: a packed project | [`reading/tasks/pack-`](../sessions/reading/tasks) | 13 | 65 | readers |
| difftastic: a change | [`reading/tasks/diff-`](../sessions/reading/tasks) | 13 | 65 | readers |
| Graphify: how a project hangs together | [`graphify/`](../sessions/graphify) | 67 | 134 | readers |
| comby and codemod: one change in many places | [`rewrite/tasks/`](../sessions/rewrite/tasks) | 13 | 65 | a list of all places from the parser of the language, and tests; readers where the list does not know a text |
| Three forms of a request, a test of its own | [`wording/tasks/`](../sessions/wording/tasks) | 3 | 15 | hidden tests that run the code |
| ai-memory: a new session after an old one | [`memory/tasks/`](../sessions/memory/tasks) | 13 | 65 | hidden tests that run the code, and readers |
| Together | | 226 | 925 | |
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
| | 10,253 real requests | Our 925 |
|---|---|---|
| Words in the middle request | 20 | 19 |
| Up to 20 words | 51% | 52% |
| On one line | 70% | 81% |
| Ends without a mark | 58% | 55% |
| Starts with a small letter | 31% | 38% |
| Has a typing error | 7% | 3% |
| Says please or thanks | 10% | 11% |
| States a rule | 21% | 27% |
| Asks for tests | 7% | 3% |
| Asks a question | 18% | 40% |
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
| [graphify-sessions](../results/graphify-sessions.md) | 65 of 394 | 4 of 8 |
| [work-ast-grep-repo](../results/work-ast-grep-repo.md) | 5 of 388 | 2 of 2 |
| [work-difftastic-repo](../results/work-difftastic-repo.md) | 31 of 390 | 0 of 0 |
| [work-esbuild-paste](../results/work-esbuild-paste.md) | 10 of 390 | 0 of 0 |
| [work-esbuild-repo](../results/work-esbuild-repo.md) | 0 of 176 | 0 of 4 |
| [work-html-to-markdown](../results/work-html-to-markdown.md) | 0 of 317 | 2 of 2 |
| [work-html-to-markdown-with-withdrawn](../results/work-html-to-markdown-with-withdrawn.md) | 0 of 371 | 8 of 8 |
| [work-toon](../results/work-toon.md) | 0 of 370 | 1 of 1 |
| [work-toon-with-withdrawn](../results/work-toon-with-withdrawn.md) | 0 of 151 | 29 of 40 |
| [work-yek-repo](../results/work-yek-repo.md) | 0 of 390 | 0 of 0 |
| Together | 124 of 3691 | 56 of 83 |
<!-- /table -->

Most recorded answers are right, so here a pattern does more harm by refusing a right one. Without readers, each refused one would have counted as wrong.

## Do the tests judge right where an agent changes code?

The tests decide alone in most of these jobs. The check of comby and codemod can say that it does not know, and then [readers decide](../sessions/readings/README.md#changes-that-a-check-cannot-judge). In the seven jobs of esbuild that change a library, [readers judge every change](../sessions/readings/README.md#changes-that-a-check-lets-pass) besides the tests. This is why: we tried to fool the tests. An AI model that had not seen them wrote finished changes, right and wrong ones on purpose. A second model looked at each change and confirmed its label. An example: a request asks that `limits.files` is 10 when the caller sets nothing. One wrong change writes `limits?.files || 10`, and then a caller who sets 0 gets 10 as well.

<!-- table: changes -->
| Changes for the jobs of | Round | Right ones that were refused | Wrong ones that passed | Left to readers |
|---|---|---|---|---|
| [esbuild, set 3](../sessions/held-out/esbuild/3/set.toml) | 1 | 0 of 21 | 10 of 21 | 0 |
| [esbuild, set 3](../sessions/held-out/esbuild/3/set.toml) | 2 | 0 of 21 | 2 of 21 | 0 |
| [esbuild, set 4](../sessions/held-out/esbuild/4/set.toml) | 1 | 0 of 0 | 10 of 21 | 0 |
| [esbuild, set 5](../sessions/held-out/esbuild/5/set.toml) | 1 | 0 of 3 | 0 of 0 | 0 |
| [rewrite, set 1](../sessions/held-out/rewrite/1/set.toml) | 1 | 11 of 37 | 4 of 39 | 0 |
| [rewrite, set 1](../sessions/held-out/rewrite/1/set.toml) | 2 | 0 of 37 | 0 of 39 | 29 |
<!-- /table -->

A test keeps every change ([`TestTheCheckDecidesAboutAChangeAsTwoReadersDid`](../internal/session/outside_test.go)). A mistake that a check cannot see has the word `known` in its set, with the reason. **The second rounds do not show how good these checks are:** whoever repaired them had seen the changes. New changes from somebody else show it.

Three changes of set 3 count as right in this table, and they are not. They search the name of a command in small letters and throw when the word is a number. [Readers found that later](../sessions/readings/DECISIONS.md "what the truth of commander did not say"). The check accepts all three. Set 5 has them again, with the number repaired.

**So somebody else tried again, and half of the wrong changes got through.** Set 4 of esbuild has 21 new ones, three for each of the seven jobs. Each has one mistake that a quick look does not see, and its writer showed the mistake with a call before writing it down. The repaired checks accept [10 of the 21](../sessions/held-out/esbuild/4/set.toml "It called all 21 wrong."). For `ws`, for example, a server that was started without counting its clients [stops at the first health check](../sessions/held-out/esbuild/4/minify-repo-ws.toml "With clientTracking: false the first health check throws"), and no test starts one like that.

This says how our checks do against changes that are made to fool them. It does not say how many recorded changes are wrong. So [since 24 December, 15:17](../sessions/readings/DECISIONS.md "readers also judge the code of seven jobs") the check does not decide alone in these seven jobs. A change is right when the check passes and the readers call it right, too. A change that the check refuses stays wrong. The recorded changes, all sides together, equal ones once for each request:

<!-- table: overruled -->
| Published recording | Right changes that the check refused | Wrong changes that it passed |
|---|---|---|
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
STEADY_RUNS=20 go test ./internal/session -run 'TestARightSolutionPassesEveryTime/fix-bigcache' -timeout 5h
```

## Can a check ask for more than the request?

Yes, and at least two of ours do. One check serves the five wordings of a coding job, and in some jobs it asks for the most that any of the five wants. So a session could fail at something that its own request never said. An example: two of the five requests about nodemailer want [the whole name](../sessions/tasks/fix-nodemailer/requests.toml "Each of them should keep the whole name"), however many commas it has. The other three only say that a last name gets lost. The check tries `Smith, John, PhD <john@example.com>` on all five.

We found this on 24 December, after the results were published. The recording of [rtk, caveman and ponytail](../results/agent-sessions.md) has <!-- count: ownruns -->492<!-- /count --> sessions that had to change code, all six sides together, and <!-- count: wrongruns -->29<!-- /count --> of them count as wrong. For at most <!-- count: strictruns -->12<!-- /count --> of these, one such check is the only reason:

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

**This is not done yet.** Until then the published numbers stay as they are, and a small difference in the number of right coding jobs says little.

A check learns the request from the variable `REQUEST` ([`Check`](../internal/session/check.go)), and a test looks for typing errors in the names ([`TestACheckNamesOnlyRequestsOfItsJob`](../internal/session/steady_test.go)).

## Do the readers judge right?

On the same answers from outside:

<!-- table: readings -->
| Test answers for | Answers | First reader wrong | Second reader wrong | Third reader needed |
|---|---|---|---|---|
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
- **In the coding jobs of rtk, caveman and ponytail the tests decide alone.** For rtk, caveman and ponytail nobody has tried to fool the tests yet.
- **For 7 of the 16 jobs that explain code there is no set of test answers yet.** The readers decide there, too, so this changes only the first look.
- **The jobs are easy for this model.** Without the two files whose name ends in `-apart`, <!-- count: right -->3,169<!-- /count --> of the <!-- count: read -->3,204<!-- /count --> answers in the last table are right. Such a recording can show a difference in price and hardly one in quality.
