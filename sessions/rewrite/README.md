# One change in many places

An agent has to change the same thing in many places. Does a program that rewrites code by one rule make the whole job cheaper, and do more places come out right?

This page was written before the first session. What the programs do without a model is another test, and its two cases stand ready in [`cases`](cases).

**Published so far:**

<!-- table: published -->
- [The same change in many places, with and without comby](../../results/agent-rewrite-comby.md), first part, 52 of 130 pairs
- [The same change in many places, with and without codemod](../../results/agent-rewrite-codemod.md), first part, 52 of 130 pairs
<!-- /table -->

## What is tested

Each program is compared with the same agent without it, never with the other program. Each has its own plan and its own recording.

| | [comby](https://comby.dev) | [codemod](https://codemod.com) |
|---|---|---|
| Version | [1.9.0](https://github.com/comby-tools/comby/releases/tag/1.9.0) of 2026-12-21 | [2.2.1](https://registry.npmjs.org/@codemod.com%2fcli-linux-x64-gnu/2.2.1) of 2026-12-11 |
| Licence | [Apache 2.0](https://github.com/comby-tools/comby/blob/1.9.0/LICENSE) | Apache 2.0, named at the same link |
| One rule is | a template of the code | a script in JavaScript |
| Plan | [`rewrite-comby.toml`](../rewrite-comby.toml) | [`rewrite-codemod.toml`](../rewrite-codemod.toml) |

We read versions, dates and licences at these links on 2026-12-24. The plans hold the address and the hash of every file. Both programs work without a network and without an account: [`cmd/rewrites`](../../cmd/rewrites/main.go) runs every rule in a container that has neither. The older program `codemod` of Facebook, written in Python, has the same name and is not tested.

## What counts as proven

Written on 2026-12-24, before the first session. Two things changed on the same day, while sessions were being recorded and before anybody saw a side. A repository counts with the average of its runs, and no longer with the middle one, [as in every table](../../docs/CHANGES.md#after-the-first-results). And [the checks were repaired](#how-a-result-is-judged).

- **The main question.** Over the 13 jobs, does a session with the program cost less at list price than one with nothing added?
- **Proven** means: cheaper in at least 11 of the 13 repositories. Each one counts with the average of the runs that every side has. You can check this rule by hand. A fair coin thrown 13 times has 8192 possible rows. In 78 + 13 + 1 = 92 of them one side wins 11, 12 or 13 times. The other direction doubles that: 184 of 8192, or 2.2 of 100 ([`SignTest`](../../internal/stats/significance.go)). With 10 of 13 it would be 9.2 of 100. "Dearer" is proven by the same rule.
- **One fixed size, two looks.** We chose 130 pairs before any session: every job ten times on every side. The first part, `stage1`, has 52 of them. We look at the price after each part, each time at 2.5 of 100, so luck wins in fewer than 5 of 100 recordings. What speaks against this size: a saving below about 11% will probably stay unproven, as `sessions sizes` computes. "Not proven" never means "no saving".
- **The first part is never a result of its own.** The page marks it "first part, 52 of 130 pairs". Jobs, wordings and checks do not change between the two parts.
- **Cheaper is not better.** The right jobs stand beside the price, and so do two numbers of the check. One is the share of the places that were forgotten. The other is the number of changes in other places. It is no share, because nobody asked for such a change at all. And it is no number of mistakes: two readers can call such a change right. The page has four words for the right jobs. "Held" means that a loss of 10 points or more is ruled out at 95%. "Better" and "worse" mean a proven difference. Everything else is "not proven". A word holds for these 13 jobs in 13 projects, and for no others.
- **From how many places does it pay?** That is a second question. The page shows the difference of each job against its number of places. It is a description and no proof, because each number of places has one repository.
- **Did the agent use the program?** The saved stream of a session holds every command of the agent. `go run ./cmd/rewrites -calls <folder of the recording>` counts the calls in it, and the sessions with at least one ([`TestTheCallsOfAProgramAreCountedInTheSavedStreams`](../../cmd/rewrites/calls_test.go)). It does not see a call inside a script file. A session in which the agent did not use the program stays in the comparison: that is part of what a program is worth.
- **Facts kept** does not apply: no job ends in an answer, and neither program shortens what the agent reads.

## The three sides

| Side | What is added |
|---|---|
| `no-tool` | nothing |
| `other-note` | a note of the same length about a program that every side has and that does not help here |
| `comby` or `codemod` | the program, and a note of the same length: its name, its version, one sentence and where its help is |

The note does not ask the agent to use the program. We chose this because it is what an installed program looks like to an agent. What speaks against it: an agent may overlook the program, and then we measure the note and not the program. The count of calls shows this.

Every session may cost at most $3 and last at most 20 minutes, on every side. One that reaches a limit counts as not right.

## The jobs

One job for each repository, at the commit of the link. A place is one piece of code that has to change.

| Job | Repository | Places | What must stay |
|---|---|---|---|
| `js-has-own` | [luxon](https://github.com/moment/luxon/tree/f427515a38f6a671f8de663e6bcc040ed81f114e) | 6 | a helper with a similar name |
| `go-ioutil` | [pflag](https://github.com/spf13/pflag/tree/e062cfe08ba7bf3cbd5885707f88216b91df9017) | 7 | nothing: this job has no trap |
| `go-replace-all` | [markdown](https://github.com/gomarkdown/markdown/tree/297190593a16103bd8ea81197cb1f59856d0ac17) | 8, and 3 that may change | a call with another count |
| `js-includes` | [markdown-it](https://github.com/markdown-it/markdown-it/tree/3bd0cd70eb915e955b7270f41d60676a2f88cbcd) | 13, and 1 that may change | `indexOf` where the position is needed |
| `go-test-first` | [goldmark](https://github.com/yuin/goldmark/tree/f882e9566eae7e6a4919d028eefe8a1c676d626f) | 46 | two helpers with a similar name |
| `js-throw-error` | [js-yaml](https://github.com/nodeca/js-yaml/tree/18af21fa17262d41e4209fcf7c873d61c6c8425e) | 75 | the messages |
| `go-insert-route` | [chi](https://github.com/go-chi/chi/tree/7a71d40988a63728d8a700c0667325ed29fd3933) | 76 | everything else in the tree |
| `js-on-error` | [yaml](https://github.com/eemeli/yaml/tree/528ef30d6ded4bd9f2c3521b670eb2b29d503c5c) | 76, and 7 that may change | callbacks of the same name with another signature |
| `go-new-request` | [mux](https://github.com/gorilla/mux/tree/db9d1d0073d27a0a2d9a8c1bc52aa0af4374d265) | 181 | helpers with a similar name |
| `go-any` | [expr](https://github.com/expr-lang/expr/tree/473635e3c1c4fe64e5eef113a461b50c0ab47748) | 307, and 15 that may change | the same words in the texts that tests expect |
| `go-expected-first` | [esbuild](https://github.com/evanw/esbuild/tree/f6058f8364fe7ab91ca57a83e02577ed74c9cae4) | 388 | helpers with a similar name, code in strings |
| `js-strict-equal` | [undici](https://github.com/nodejs/undici/tree/b4bb79874b7f76de92a4df1e61b480da5aa087ab) | 425, and 356 that may change | other asserts |
| `js-test-fail` | [acorn](https://github.com/acornjs/acorn/tree/9e3a9ebf2e4d94bb74dc8fcbd3804654c59c85a8) | 1607 | two helpers beside it, code in strings |

**The requests** follow the standard that we measured on real requests: five wordings for each job, half of them with 20 words or fewer. Run 1 uses the first wording on every side, run 2 the second one.

## How a result is judged

1. **Where the places are.** [`right`](right) finds them with the parser of the language: the one of Go, and the one of TypeScript. No program under test decides what is right. The list of each job is `tasks/<job>/check/places.jsonl`, and [`TestEveryListIsWhatTheParserOfTheLanguageFinds`](../../cmd/rewrites/main_test.go) holds it to the parser. `go-ioutil` has a second list, `imports.jsonl`, with the import lines that have to follow.
2. **What became of them.** [`lib/judge`](lib/judge/judge.go) compares the finished code with that list, piece by piece. A place is right when it has a text of the list, and missed when it was left alone. A `free` place may change or stay. An `open` one must change, and only the tests say whether it is right. Spaces, line breaks, trailing commas, comments and the imports of Go are not judged; a wrong import stops the build. In a file that is not Go, JavaScript or TypeScript every letter counts. A file that is new or gone is a change beside the places, whatever is in it. So a script that somebody forgot ends in the same way in Python and in JavaScript ([`TestAForgottenFileEndsTheSameInEveryRewrite`](../../internal/session/rewrite_test.go)). Only files that the project tells Git to ignore stay out, because the stored changes do not have them. Nobody asked for a file that is printed again from top to bottom. So a file with more than 30 lines that only got another layout is refused. That limit is a choice. Three of the wrong changes in [the set from outside](../held-out/rewrite/1/set.toml) fail by it, and no right one does.
3. **What a program cannot know.** An agent can write a place in a way that the list does not have, change something beside the places, or add a file. That can be right. When no check refuses the work, the check says "unclear" and not "wrong". Then two readers decide, each alone, and a third one where they differ. They see the request, [what is true about the job](../readings/changes) and the changed lines. They do not see the side, the price or a word of the agent. Until they have decided, the session counts neither as right nor as wrong, and the recording cannot be published ([`TestReadersDecideAboutAnUnclearSessionBeforeItIsPublished`](../../internal/session/unclear_test.go)). The page says how many sessions of each side they decided. One request for `js-includes` names only 6 of its 13 places, so the other 7 are unclear when they stay as they were.
4. **Whether the code still works.** It has to build, without a new type error in TypeScript and without a new name that nobody declares in JavaScript, and its tests have to pass. Four projects are weaker here, because their own tests need packages that are not there. For markdown-it only the types are checked. For luxon, js-yaml and yaml a small program of ours, `check/works.mjs`, gives the library many texts and expects the same answers as before the work. undici runs the twelve of its test files that need no package. A busy computer must not fail right code. So a failed run of the tests gets a second one, goldmark runs with `-short`, which leaves out [its ten tests of speed](https://github.com/yuin/goldmark/blob/f882e9566eae7e6a4919d028eefe8a1c676d626f/extra_test.go), and three test files of markdown get a minute where they allow two seconds. [`TestABusyComputerDoesNotFailARewrite`](../../internal/session/rewrite_test.go) adds slow tests to three projects, and right code still passes.

**Proof of the judge.** [`TestTheCheckOfEachRewriteTellsRightFromMissedAndFromUnclear`](../../internal/session/rewrite_test.go) runs the whole check of every job in containers: the untouched code fails, the right result passes, one missed place fails, and one change too many never passes. Where a job has more than one right result, the others have to pass as well. In undici, for example, an agent may also change the `equal` that six files take out of `node:assert`, in two ways. The rules of `sed`, `gofmt`, comby and codemod are in [`rules`](rules).

**What changes from outside showed.** An AI model that had not seen the check wrote 76 changes, right and wrong ones, and two others confirmed the labels ([how](../held-out/rewrite/1/set.toml)). [The audit](../../docs/EVALS-AUDIT.md#do-the-tests-judge-right-where-an-agent-changes-code) has the counts of both rounds:

- The first check refused 11 of 37 right ones and let 4 of 39 wrong ones pass. Most right ones failed because of a new comment, and everything behind an address such as `http://localhost/a` counted as a comment. Now the judge reads the text like the parser of the language does, and [`TestTheJudgeSeesTheCommentsThatTheParserSees`](../../cmd/rewrites/comments_test.go) compares the two in every file of the 13 projects.
- The repaired check refuses 0 of the 37 right ones and lets 0 of the 39 wrong ones pass. It leaves 29 of the 76 to readers, 8 right ones and 21 wrong ones. Whoever repaired it had seen these changes. So they guard against going back, and they do not show how good the check is.

## What a result will not say

- All 13 jobs are changes that one rule can describe. They say nothing about changes that need a new thought at each place.
- The JavaScript projects come without `node_modules`, on every side. So an agent cannot run their own test commands there.
- Each number of places has one repository. A difference between two jobs can come from the repository.
- The projects are public, so the model may know them.

## Commands

The same for codemod, with `rewrite-codemod.toml`.

```sh
go run ./cmd/sessions sizes  --plan sessions/rewrite-comby.toml
go run ./cmd/sessions record --plan sessions/rewrite-comby.toml --size pilot  --out .cache/sessions/rewrite-comby-pilot --yes
go run ./cmd/sessions record --plan sessions/rewrite-comby.toml --size stage1 --out .cache/sessions/rewrite-comby --yes
go run ./cmd/sessions record --plan sessions/rewrite-comby.toml --size final  --out .cache/sessions/rewrite-comby --yes    # keeps the sessions of stage1
go run ./cmd/rewrites -calls .cache/sessions/rewrite-comby    # how often the agent ran the program
```

A recording made with `--judge later` gets its verdicts afterwards. The first line judges it. The next two are for the readers of the unclear changes, and [the page of the readings](../readings/README.md) explains them.

```sh
go run ./cmd/sessions judge --plan sessions/rewrite-comby.toml --out .cache/sessions/rewrite-comby
go run ./cmd/evals read -changes -out <new folder> .cache/sessions/rewrite-comby/sessions.json
go run ./cmd/evals join -changes -first <model>=<folder> -second <model>=<folder> -open <new folder> -date <day> -out readings.json .cache/sessions/rewrite-comby/sessions.json
```

Without a model, for both programs at once; one job alone with `-job go-any`. The first line puts the two cases where the benchmark looks for them:

```sh
cp -r sessions/rewrite/cases/. cases/
go run ./cmd/rewrites
go run ./cmd/aibench run comby-rewrite
go run ./cmd/aibench run codemod-rewrite
```
