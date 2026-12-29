# Who decides whether a free answer is right

Many jobs end in a sentence and not in code. A program cannot judge a sentence well: ours looks for the planted fact and cannot see when the rest of the sentence turns it around. So AI models read every recorded answer.

## How

1. Two readers judge each answer, each alone: Claude Opus 5.6 and Claude Haiku 5.5. The answers come from Claude Sonnet 5.6.
2. They get [the guide](GUIDE.md), what is [true](truth) for the job, the request and the answer. They do not get the tool, the side, the length, the price or the verdict of the check. The answers of all sides stand in one file, in the order of a checksum. In some answers of one recording, a sentence only offers to set up the status line of the tool itself. The readers get these answers without that sentence, and [the last table](#what-this-does-not-show) counts them.
3. Where the two differ, a third reader decides, Claude Opus 5.6 again. It sees both reasons in a mixed order.
4. Two things are counted. **Right**: the answer names the fact, and nothing in it makes the person do something wrong. **Also said something false**: another statement is false, without a consequence for the person.

The file `readings.json` beside a recording has every reading with its reason. An answer has the name of the first 16 digits of a checksum over job, request and answer, so everybody can find the reading of an answer and disagree with it. What we changed because of the readings is in [DECISIONS.md](DECISIONS.md).

## The test of the readers

Before they saw a recorded answer, the readers judged the answers of our [outside sets](../held-out). Their right verdict is known: somebody wrote them on purpose as right or wrong, and a second reader confirmed the label. Only the explanations of code, `understand` in the table, came later: after the first halves of Graphify and of the questions of rtk, caveman and ponytail, and [before the second halves](DECISIONS.md "what happens when a reader misjudges an explanation that we know").

<!-- table: tested -->
| Answers for | Different answers | Right ones | Wrong ones | of these with the planted fact | First reader apart | Second reader apart | Joined verdict apart |
|---|---|---|---|---|---|---|---|
| coding | 188 | 102 | 86 | 0 | 0 | 5 | 0 |
| esbuild | 397 | 196 | 201 | 45 | 0 | 0 | 0 |
| html-to-markdown | 310 | 154 | 156 | 57 | 0 | 0 | 0 |
| passed | 62 | 21 | 41 | 0 | 0 | 1 | 0 |
| rewrite | 29 | 8 | 21 | 0 | 0 | 0 | 0 |
| understand | 305 | 153 | 152 | 0 | 0 | 2 | 0 |
<!-- /table -->

"Apart" counts the answers that a reader judged in another way than the known verdict. We had set the limit before: 2 of 100.

Eight truths of esbuild got clearer words during this test. New readers then judged the answers of these eight jobs again, and the table has their readings. The older ones agreed with the known verdicts as well.

The files are in [tests](tests). `go test ./cmd/evals` compares them with the labels, and fails when the guide or a truth changes without a new test.

## What this does not show

- All readers are AI models of one maker, the same as the model that answered. No person has read all answers.
- The known answers are clearer than real ones, because their writers were asked for right and for wrong ones. So the readers can make more mistakes with real answers than in this test.
- **Whether they find a false remark in a right answer.** We have no answers for which that is known. Take the number "also said something false" as a hint.
- **Some answers show by themselves what the agent had before it.** The guide tells the readers not to judge that, but it cannot make them blind to it. The table below counts these answers. We only hide a sentence that has nothing to do with the request, because the readers have to see everything else.
- A reader is only as good as the truth that it gets. When a request can be understood in two ways and the truth names one of them, the readers differ. That happened with a router that calls 150 handlers in a row, or 149 when its own first call does not count. The third reader accepted both. [A page of its own](TWO-READINGS.md) has all requests of this kind that the readers named. And six truths of Graphify [wanted more than the request](DECISIONS.md).

**In the two tests of code maps the readers also get other words for a tool.** An answer there often ends with how it was found, for example "the call graph missed line 307". Such a sentence can also name a caller, so we do not take it out. [A list of exchanges](reword/graphify-2.tsv) turns the name of a tool, "call map", "code graph" and "language server" into "search", the same way for every side. Only sentences about the setup of a tool, which have nothing to do with the request, are taken out. `readings.json` names both. Give `-reword <file>` and `-hide <pattern>` to both commands below. An answer can still show that its agent had a tool, for example by the name of a command.

Answers with a word that gives the tool or the form of a file away, all sides together:

<!-- table: naming -->
| Published recording | Words | Answers with one of them | Hidden from the readers |
|---|---|---|---|
| [agent-sessions](../../results/agent-sessions.md) | `caveman` `ponytail` `\.claude/settings` | 93 of 372 | yes |
| [graphify-2](../../results/graphify-2.md) | `graphify` `serena` `tokensave` `setsuzoku` `call map` `call graph` `code graph` `language server` | 79 of 483 | yes |
| [graphify-2-callers](../../results/graphify-2-callers.md) | `graphify` `serena` `tokensave` `setsuzoku` `call map` `call graph` `code graph` `language server` | 121 of 480 | yes |
| [graphify-sessions](../../results/graphify-sessions.md) | `graphify` | 31 of 402 | no |
| [short-replies-questions](../../results/short-replies-questions.md) | `caveman` `setsuzoku` `statusline` `\.claude/settings` | 52 of 360 | yes |
| [small-start](../../results/small-start.md) | `toolsearch` `subagent` `\bskills?\b` | 0 of 186 | no |
| [small-start-again](../../results/small-start-again.md) | `toolsearch` `subagent` `\bskills?\b` | 0 of 128 | no |
| [small-start-missing](../../results/small-start-missing.md) | `toolsearch` `subagent` `\bskills?\b` | 0 of 8 | no |
| [work-ast-grep-repo](../../results/work-ast-grep-repo.md) | `ast-grep` `\bsg\b` | 0 of 390 | no |
| [work-difftastic-repo](../../results/work-difftastic-repo.md) | `difft` `structural` | 1 of 390 | no |
| [work-esbuild-paste](../../results/work-esbuild-paste.md) | `minif` `bundl` `esbuild` | 8 of 390 | no |
| [work-esbuild-repo](../../results/work-esbuild-repo.md) | `minif` `bundl` `esbuild` | 6 of 180 | no |
| [work-flavors-confirm](../../results/work-flavors-confirm.md) | `flavou?r` `toon` | 0 of 1147 | yes |
| [work-flavors-json](../../results/work-flavors-json.md) | `flavou?r` `toon` | 0 of 490 | no |
| [work-html-to-markdown](../../results/work-html-to-markdown.md) | `markdown` `converted` | 0 of 319 | no |
| [work-html-to-markdown-with-withdrawn](../../results/work-html-to-markdown-with-withdrawn.md) | `markdown` `converted` | 0 of 379 | no |
| [work-pasted-log](../../results/work-pasted-log.md) | `logzip` `legend` `short form` `compressed` | 4 of 354 | no |
| [work-saved-forms](../../results/work-saved-forms.md) | `markdown` `converted` | 5 of 143 | no |
| [work-saved-text](../../results/work-saved-text.md) | `markdown` `converted` | 0 of 84 | no |
| [work-toon](../../results/work-toon.md) | `toon` | 0 of 371 | no |
| [work-toon-with-withdrawn](../../results/work-toon-with-withdrawn.md) | `toon` | 0 of 191 | no |
| [work-web-page](../../results/work-web-page.md) | `markdown` `converted` | 6 of 401 | no |
| [work-yek-repo](../../results/work-yek-repo.md) | `yek` | 0 of 390 | no |
<!-- /table -->

`go run ./cmd/evals naming -words <pattern> <recording.json>` counts them. `agent-sessions` has the questions of rtk, caveman and ponytail. To hide such sentences, give `-hide <pattern>` to both commands below; `readings.json` then has the pattern.

## Do it again

```sh
go run ./cmd/evals read -out <new folder> <folder of the case>/recording.json
go run ./cmd/evals join -first <model>=<folder> -second <model>=<folder> -open <new folder> -date <day> -out readings.json <folder of the case>/recording.json
```

The first command writes one file for each job. Give each file with the guide to a model of your choice, and let it write its lines. The second command joins them. When the readers differ, it writes the files for the third one into the folder after `-open`; run it again with `-third <model>=<folder>`.

## Changes that a check cannot judge

A check of finished code can say `UNCLEAR`: the code builds and passes its tests, but a place has a text that the check does not know, or something beside the places changed. Then the same three readers decide. They get [another guide](CHANGES.md), a text about [the places of the job](changes), the request and the changed lines with five lines around them. A session waits for them: it is neither right nor wrong, and `sessions publish` refuses the recording until every such change has a reading. The page of the result says how many sessions of each side the readers decided.

```sh
go run ./cmd/evals read -changes -out <new folder> <folder of the recording>/sessions.json
go run ./cmd/evals join -changes -first <model>=<folder> -second <model>=<folder> -open <new folder> -date <day> -out readings.json <folder of the recording>/sessions.json
go run ./cmd/sessions publish --plan <plan> --size <size> --out <folder of the recording> --readings readings.json
```

We tested the readers of changes as well, before they saw a recorded one. Our own [set of changes](../held-out/rewrite/1/set.toml) has some that the check cannot judge, each with a label. The row `rewrite` of [the test](#the-test-of-the-readers) has the result. `go run ./cmd/evals read -changes -out <new folder> sessions/held-out/rewrite/1` writes the files for the readers.

## Changes that a check lets pass

Seven jobs of [work-esbuild-repo](../../results/work-esbuild-repo.md) ask for a change in a library. Their check runs the finished library, and it knows only some of the mistakes: [10 of 21 new wrong changes](../held-out/esbuild/4/set.toml) got through. So the same three readers judge every change of these jobs, too. **A change is right when the check passes and the readers call it right.** A change that the check refuses stays wrong. [DECISIONS.md](DECISIONS.md#24-december-2026-1517-readers-also-judge-the-code-of-seven-jobs) has the hour of this rule and what we knew then.

The readers get [a guide of their own](PASSED.md), a text about [the job](passed), the request, the whole change, and a finished copy of the library in which they can run it. They get every change, also those that the check refused, and nobody tells them which ones these are. Somebody who had seen no change, no check and no result wrote the texts about the jobs. That is what we told this AI model; no program enforced it.

```sh
go run ./cmd/evals read -passed -out <new folder> <folder of the case>/recording.json
go run ./cmd/evals join -passed -first <model>=<folder> -second <model>=<folder> -open <new folder> -date <day> -out readings.json <folder of the case>/recording.json
```

**The same rule holds for the 13 jobs of [the test of ai-memory](../memory/README.md)** since [24 December, 19:03](DECISIONS.md#24-december-2026-1903-readers-also-judge-the-changes-of-ai-memory), before its first session. The person says "as we agreed" there. So the text about the job also tells the readers what was said in the earlier session, for example [how a link without colors looks](passed/said-plain-link.md "docs -> https://example.com/docs").

**And it holds for the 25 coding jobs of [agent-sessions](../../results/agent-sessions.md)** since [25 December, 06:03](DECISIONS.md#25-december-2026-0603-readers-also-judge-the-25-coding-jobs), after their result was published. The known changes among them come from [an outside set](../held-out/coding/1/set.toml), and the row `coding` of [the test](#the-test-of-the-readers) has what the readers made of them. For these jobs, `read` and `join` need `-tasks sessions/tasks` with the set.

To make a finished copy, apply the change to the project that the `task.toml` of the job names. Known changes from outside, 21 right and 41 wrong, lay among the recorded ones. The row `passed` of [the test](#the-test-of-the-readers) has what the readers made of them. `go run ./cmd/evals read -passed -out <new folder> sessions/held-out/esbuild/3 sessions/held-out/esbuild/4 sessions/held-out/esbuild/5` writes these for the readers. The job about commander was read twice, because [its text had left out a case](DECISIONS.md "what the truth of commander did not say").

[own-tests.tsv](tests/own-tests.tsv) compares the readers with the tests that each project has of its own. For every change it names the tests that passed before it and fail after it. To do it again, make a finished copy of a change and run all tests of the project there. We used Node.js 22.23.3 without network, with the development tools that the project names. One test of ejs fails there without any change, so it does not count.

## A person can check the readers

No person has done it yet. This makes a page with 40 answers to eight jobs, for about 15 minutes of reading:

```sh
go run ./cmd/evals sheet -words 120 -outside sessions/held-out/esbuild/1,sessions/held-out/esbuild/2 -out <new folder> cases/work-esbuild-paste cases/work-esbuild-repo cases/work-html-to-markdown cases/work-toon cases/work-ast-grep-repo cases/work-difftastic-repo cases/work-yek-repo
```

Open `sheet.html` in a browser, judge the answers and press the button at the bottom. Put the copied lines into a file. This compares them:

```sh
go run ./cmd/evals agree -key <folder>/key.json <file>
```

- **Do not open `key.json` before.** It has the verdicts.
- 29 of the 40 answers come from recordings, and the readers decided about them. The other 11 were written on purpose, so their verdict is known. The program compares the two groups apart.
- The page shows no side, no tool and no name of a job. It does say that some answers are wrong on purpose.
- Only short answers are on it: a request and its answer have at most 120 words together. How a person would judge the long ones stays open. The explanations of code are missing, too, because one has to know that code to judge them.
