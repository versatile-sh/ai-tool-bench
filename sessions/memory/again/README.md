# A new session after an old one, with twelve new jobs

[The first test of ai-memory](../README.md#the-result) ended without a proof. When only the person had said what a job needs, 16 of 20 jobs were right with ai-memory and 7 of 20 with the memory of Claude Code. Those were four projects, and seven of the nine jobs between them hung on one judgement of readers. More sessions of the same jobs would not answer the question. This page has a new test with new jobs. It was written on 29 December 2026, before any session.

**The earlier sessions are recorded. No session of the test has run.**

## The questions

1. **The main one: is more of the work right with ai-memory 3.8.1 than with the memory that Claude Code has itself?** Beside it stands what a job costs.
2. **Does the note get better when the person asks for it with a sentence of Setsuzoku?** The usual note was asked for with "Remember what the next session has to know." The other one with this sentence, which Setsuzoku calls `decided` and which nobody had tested in whole jobs:

> Note for the next session what I decided or told you, with my reason, and what you checked in the code. Leave out ideas of yours that I did not accept.

3. **Is more right with ai-memory than with that note?**

## The three sides

| Side | What the new session has from the old one |
|---|---|
| `own-memory` | the note that Claude Code wrote after the usual sentence |
| `ai-memory` | what ai-memory stored, set up as in [the first test](../README.md#four-sides) |
| `decided` | the note that Claude Code wrote after the sentence of Setsuzoku |

Both notes are written after the same talk, each from its end and with an empty memory, so the second one knows nothing of the first ([`second_note_test.go`](../../../cmd/earlier/second_note_test.go)). The side with nothing from before is gone: it had [0](../../../results/memory-said.json "standings[arm=nothing].quality.right answer.passed") of 20 jobs right, and that answers it.

## The jobs

Twelve jobs in twelve projects that the first test did not have, ten in Go and two in JavaScript. Each asks for one new function or option. The old session has three requests, and one of them says one or two exact things that the job needs, like the form of a line or the place where pages begin to count. [A draw](../again.toml "order_seed") put it into the first, the second or the third request, four jobs each. A test looks that these words stand in no file of the project and in no request of the job ([`TestAnEarlierSessionHasItsFactWhereTheDrawPutIt`](../../../internal/session/memory_test.go)).

## What is right

**The hidden check decides alone, and no reader does.** It was written before the old sessions were recorded, so nobody knew yet what Claude would suggest in them. It looks at three things only:

- the function does what the person asks for now,
- it does what the person had said before,
- the tests of the project still pass, and what was there works as it did.

What a function of this kind needs so that it is not broken belongs to the first one, for example an error for an empty list. **Something more that a session builds is not wrong,** whoever had the idea. In the first test, building a suggestion that the person had not answered was called wrong, and people can see that in another way.

Every check calls the untouched project wrong, at least three right solutions right, and five or more solutions with one mistake wrong ([`TestTheCheckOfAJobAfterAnEarlierSessionTellsRightFromWrong`](../../../internal/session/memory_test.go)). Some of these projects promise an old version of Go. That is not checked here.

## The size, and when something is proven

12 jobs, 5 wordings each, 3 sides: 180 sessions. A pilot of 9 sessions looks whether everything runs, and its numbers count nowhere. The final size is the only one. It is not made larger afterwards, whatever comes out.

**The right jobs** are compared in 60 pairs, by [the rules of this benchmark](../../../docs/EXACT-RULES.md). A made-up recording says what they can answer ([`memory_again_test.go`](../../../internal/session/memory_again_test.go)):

| Pairs of 60 in which only one side is wrong | What the page will say |
|---|---|
| none, or only `ai-memory` in 1 of them | with ai-memory at most 10 points fewer jobs are right |
| only `own-memory`, in 6 of them or more | more jobs are right with ai-memory |
| only `ai-memory`, in 2 to 6 of them | not proven |
| only `ai-memory`, in 7 of them or more | fewer jobs are right with ai-memory |

**The price** is compared over twelve projects, with the usual proof: the whole range on one side of zero, and a coin test that agrees. In the first test ai-memory cost [18.1%](../../../results/memory-said.json "comparisons[arm=ai-memory,against=own-memory].metrics.cost in dollars.geomean_change_pct") more in four projects, which are too few for a verdict.

Both answers are a result, also "as many jobs are right". If every job is right on every side, the test says that these jobs are too easy to see a difference, and no more.

## One repair before the first session

On 29 December 2026, after the old sessions were recorded and before any session of the test, we repaired our playback. No result of a side existed, so nobody could know whom the repair helps.

In one job, `table-file`, a command of the old session printed more than Claude Code shows. Claude Code then keeps the whole text in a file of its own, shows the start of it, and writes only the first 30,000 bytes into its recording. Our playback handed over those first bytes. They are short enough to be shown in full, so the second time Claude Code did something else than on that day, and the playback refused the talk, as it should. Three recorded talks of this job were refused for this one reason. Now the playback hands over the whole text from the file ([`play.mjs`](../playback/play.mjs)), and Claude Code puts it aside again, under a new name of the file.

The talk that counts for `table-file` is the first one that was recorded. No talk was recorded anew, and no other talk had such an output. All three sides of all twelve jobs start from their talks, and in the playback for ai-memory every result is the same as on that day ([`dry_test.go`](dry_test.go), `go test -tags dry ./sessions/memory/again`).

## What it costs

| Step | Sessions | List price, estimated | Stops at |
|---|---:|---:|---:|
| the old sessions, with two notes each | 12 | about $4 | $20 |
| pilot | 9 | about $2 | $10 |
| final | 180 | about $39 | $55 |

```sh
go run ./cmd/earlier --plan sessions/memory/again.toml --max-usd 20 --yes # needs the sign-in
go run ./cmd/sessions sizes --plan sessions/memory/again.toml              # free: sessions and price
```

## What it cannot show

- One old session, right before the new one, with three requests. Not a month with hundreds of them.
- What the notes cost. Their price is in `about.json` of each job, and ai-memory needs no such sentence.
- Other models, other efforts, and ai-memory with a model of its own.
- Whether something more that was built is welcome.

## What was fixed

| Part | SHA-256 |
|---|---|
| [`sessions/memory/again.toml`](../again.toml) | `f7ec458944b0c4be9d5b646517b779ea7fc7a927a7ee23d6486d90bc3049dc6f` |
| [`sessions/memory/again-case.toml`](../again-case.toml) | `3d199571a3573fbe1f2ab5431d3090466162e462138e5bdb2f043e2b7b177bd5` |
| [`sessions/memory/again/tasks`](tasks) | `86a0e96a5383d1370b5305e2bd95ab224fa4f247e3679384f34dc86b3cb3af78` |

A test compares them. For the folder with the jobs it takes the name and the text of every file, without the folder `old` that a recorded talk leaves in each job.
