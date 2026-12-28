# One sentence that asks for less code

In our [first recording](../README.md) one plain sentence made whole jobs cheaper, and fewer answers were right. Most of the saving came from less code, not from shorter answers. Can a sentence keep the saving and lose nothing?

This page was written before the first session.

**We have an interest in the answer.** We want to offer the sentence in a program of our own. So the rules stand here first.

## Two recordings

1. **[The practice](../less-code-practice.toml):** four sentences and no sentence, 16 jobs, three times each, 240 sessions. It picks one sentence or none. It proves nothing.
2. **[The proof](../less-code.toml):** the picked sentence against no sentence, the other 25 jobs, five times each, 250 sessions. No sentence was tried on these jobs.

The practice has the jobs of the six libraries that come first when the names of the libraries are put in the order of their SHA-256: `busboy`, `decimal`, `semver`, `source-map-js`, `bigcache` and `picocolors`. The proof has the other ten. All sides of a job start at the same moment, each on one processor.

**What the sentences were written with.** We wrote them after we had read all 41 jobs and the answers of the first recording to them, the 25 jobs of the proof included. So the proof does not show what a sentence does on jobs that its writer never saw.

## The four sentences

Each one is given as a person would give it: as the whole of `~/.claude/CLAUDE.md`. The SHA-256 is that of the sentence without the end of the line.

| Side | Sentence | SHA-256 |
|---|---|---|
| `least-code` | Write the least code that does the whole job, also for bad and hostile input. | `a594cd07b2a6719e15634085a42b0c72c7dbb56b8836517e5520d6ded6047666` |
| `least-code-read` | Write the least code that does the whole job, also for bad and hostile input. Read the code here before you answer about it. | `edf181623a1f73b130519eff2e579485593d6472867f18880918b687cf198ce6` |
| `only-needed` | Change only what the job needs and add nothing unasked. Then check your change against empty, odd and hostile input. | `e48e94d44a2896e5eb49a1bc950457417c5e109440341cd1a555ee4a9cf2f15d` |
| `keep-all` | Keep code and replies short, but leave no case out. When someone reports wrong behaviour, fix it, do not only explain it. Look in the code before you answer. | `d80a318711667ce9298d0104c47da2d8f3e78ce5afc78011dc0a30aa48c5bbbd` |

## Every side starts smaller

Every side, the one without a sentence too, starts Claude Code with the flags of the side `gentle` of `small-start.toml`: without four tools, and with its own 14 skills by name only. A program of ours would give both together, so the sentence is tried the way it would be used. If the small start is not proven, the flags are taken out of every side of both plans before the first session of the practice, and nothing else changes.

## The rule that picks, written before the practice

Nobody looks at a side before all 240 sessions are judged.

1. A sentence stays in only if at least as many of its answers are right as without a sentence, and at least as many are safe.
2. Of those, the one with the lowest typical price of a job is picked. The price is what a session costs when it stores its beginning itself.
3. If another one is within 1 point of it, the shorter sentence is picked.
4. If no sentence stays in, or the picked one saves less than 7% in the typical job, there is no proof. That is the result.

## What counts as proven

- **Cheaper:** the whole range of the price lies below zero, and the price passes [our usual rule](../../docs/STATISTICS.md#the-sign-test-is-the-direction-luck).
- **Still right:** no loss of right answers is proven.
- **And:** at least as many answers are right with the sentence as without it.

A sentence that is exactly as good as none passes the last rule only a little more often than not. There is one size and no look before it is complete. Ten libraries can prove a smaller saving less well than the 16 of the first recording.

## How answers are judged

As in the first recording. A hidden check, frozen with the plan, runs every finished change. Two readers who do not know the side judge every answer to a question, and a third one decides where they differ ([how](../readings/README.md)). The check of an answer is a first look.

**Added on 26 December 2026 at 11:26, after the recording and before anybody read an answer or compared the sides.** The page above left four things open. While the files for the readers were made, a helper saw the side of one session of `build-busboy`. It judges nothing.

- **The practice counts, although it started too early.** The rule above says that the small start has to be proven first. We started the practice at 12:27 on 25 December, before that result was there. At 13:40 we wrote down what follows from each result, and nobody had seen a side of either recording. The small start is now proven by the words of [its page](../small-start/README.md#what-counts-as-proven): cheaper, and a loss of 10 points or more is excluded. Our program still does not switch it on by itself, by a stricter rule for our own ways.
- **Readers judge the finished changes too,** as in [the first recording since 25 December](../readings/DECISIONS.md#25-december-2026-0603-readers-also-judge-the-25-coding-jobs). A change is right when the check passes and the readers call it right. A change that the check refuses stays wrong. Four changes are, letter for letter, ones that already have a published verdict for the same request, and they keep it. The known changes and the rule for replacing a reader are those of [the small start](../small-start/README.md#what-counts-as-proven).
- **"Right" counts all jobs together,** changes and answers. "Safe" comes from the check alone.
- **The request `import` of `fix-decimal` counts for no side** as right or wrong, as in the other recordings. Its price stays.

## Commands

```sh
go run ./cmd/sessions sizes --plan sessions/less-code-practice.toml
go run ./cmd/sessions sizes --plan sessions/less-code.toml
```
