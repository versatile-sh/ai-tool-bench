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
| esbuild | 397 | 196 | 201 | 45 | 0 | 0 | 0 |
| html-to-markdown | 310 | 154 | 156 | 57 | 0 | 0 | 0 |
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
- A reader is only as good as the truth that it gets. When a request can be understood in two ways and the truth names one of them, the readers differ. That happened with a router that calls 150 handlers in a row, or 149 when its own first call does not count. The third reader accepted both. And six truths of Graphify [wanted more than the request](DECISIONS.md).

Answers with a word that gives the tool or the form of a file away, all sides together:

<!-- table: naming -->
| Published recording | Words | Answers with one of them | Hidden from the readers |
|---|---|---|---|
| [agent-sessions](../../results/agent-sessions.md) | `caveman` `ponytail` `\.claude/settings` | 93 of 372 | yes |
| [graphify-sessions](../../results/graphify-sessions.md) | `graphify` | 17 of 201 | no |
| [work-ast-grep-repo](../../results/work-ast-grep-repo.md) | `ast-grep` `\bsg\b` | 0 of 390 | no |
| [work-difftastic-repo](../../results/work-difftastic-repo.md) | `difft` | 0 of 195 | no |
| [work-esbuild-paste](../../results/work-esbuild-paste.md) | `minif` `bundl` `esbuild` | 5 of 195 | no |
| [work-esbuild-repo](../../results/work-esbuild-repo.md) | `minif` `bundl` `esbuild` | 1 of 90 | no |
| [work-html-to-markdown](../../results/work-html-to-markdown.md) | `markdown` `converted` | 0 of 319 | no |
| [work-html-to-markdown-with-withdrawn](../../results/work-html-to-markdown-with-withdrawn.md) | `markdown` `converted` | 0 of 379 | no |
| [work-toon](../../results/work-toon.md) | `toon` | 0 of 191 | no |
| [work-toon-with-withdrawn](../../results/work-toon-with-withdrawn.md) | `toon` | 0 of 191 | no |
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
go run ./cmd/sessions publish --plan <plan> --size <size> --case <case> --out <folder of the recording> --readings readings.json
```

We tested the readers of changes as well, before they saw a recorded one. Our own [set of changes](../held-out/rewrite/1/set.toml) has some that the check cannot judge, each with a label. The row `rewrite` of [the test](#the-test-of-the-readers) has the result. `go run ./cmd/evals read -changes -out <new folder> sessions/held-out/rewrite/1` writes the files for the readers.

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
- 28 of the 40 answers come from recordings, and the readers decided about them. The other 12 were written on purpose, so their verdict is known. The program compares the two groups apart.
- The page shows no side, no tool and no name of a job. It does say that some answers are wrong on purpose.
- Only short answers are on it: a request and its answer have at most 120 words together. How a person would judge the long ones stays open. The explanations of code are missing, too, because one has to know that code to judge them.
