# The lighter start of Claude Code, tested again with new jobs

This page was written before the first session.

## The question

Claude Code describes all its tools and skills to the model before a person asks anything. In [our first test](../small-start/README.md) a job was cheaper when it left out four tools and the descriptions of its own skills. Does this hold with 32 new jobs in 16 projects that we had not used before, and is the work still right?

**We have an interest in the answer.** The lighter start is ours, and a program of ours may offer it. So the rules stand here first. A result that speaks against it gets the same page as any other.

What the first test gave, over all jobs together: the whole price changed by [-21.5%](../../docs/whole-start.json "[test=small-start,side=gentle].alone.total_change_pct") for a session on its own, by [-12.6%](../../docs/whole-start.json "[test=small-start,side=gentle].right_after_another.total_change_pct") for one that follows another within an hour, and by [-5.1%](../../docs/whole-start.json "[test=small-start,side=gentle].start_in_the_cache.total_change_pct") when the whole start is already in the cache.

## Two sides

| Side | What Claude Code starts with |
|---|---|
| `nothing` | everything, as it comes |
| `gentle` | the same without the tools `Workflow`, `ScheduleWakeup`, `ReportFindings` and `ListAgents`. Its own 14 skills are there by name, without their descriptions |

Both are the sides of the first test, letter for letter, with the same version of Claude Code, the same model and the same effort. The third side of that test, with four tools, is not repeated.

## The jobs

Each of [the 16 projects](chosen.tsv) has two jobs. [A written rule](rule.md) chose the projects before any job was written.

- **`understand`:** a question about the project. Its answer has two parts, and most of them are surprising, so that a guess is not enough. We ran the project to find each right answer. No opinion of a model is in it.
- **`fix`:** a repair. In 14 of them we took out something that the project itself had repaired, together with the tests that show it. In the other two, `fix-filesync` and `fix-dsh-windows-mcp`, we found the fault in the present version.

Each job has five requests, each in the words of another person. A session gets one of them. The hidden check of a repair runs the tests of the project and tests of ours. Right and wrong solutions stand beside every job. The right ones pass, and every wrong one is refused.

## The size

Four runs of every job on each side: 128 pairs, 256 sessions. The two sides of a pair start together. There is one recording, and nobody looks at the sides before it is complete. The first runs of four jobs are the pilot. They only show that the recorder works and what a session costs, and they stay in the recording.

The recording is expected to cost about $32 at list price, and it stops at $39.

## What counts as proven

Fixed on 29 December 2026, before any session. On the same day at 04:42 UTC, still before the first session, the form of a link in this file was changed, so that a test can compare its three numbers with the results; no job, side, size or rule was changed.

1. **Is a job cheaper?** The price of a session on its own decides, as [in the first test](../small-start/README.md#what-counts-as-proven). `gentle` has to be cheaper in [14 of the 16 projects](../../docs/INTERVALS.md#how-many-projects-have-to-agree), and its whole range has to lie below zero.
2. **What is left right after another session?** The second price of the same sessions stands beside the first. So does the third one, the most careful, in which the whole start is already in the cache. Neither replaces the first.
3. **Is the work still right?** "Held" means that [a loss of 10 points or more is excluded](../../docs/STATISTICS.md#right-or-wrong-in-pairs).
   - A change is right when the hidden check passes and the readers call it right. A change that the check refuses stays wrong.
   - An answer is right when the readers call it right. The check of an answer is only a first look.
   - Two readers judge each on their own, and a third one decides where they differ. No reader learns the side. They compare with our texts about [the answers](../readings/truth) and [the changes](../readings/passed), which were written and frozen before the first session.
4. **What does it change?** The program may turn `gentle` on by itself only when a job is cheaper, the right answers held, and [at least as many jobs were right with it](../../docs/EXACT-RULES.md#our-own-ways-have-to-do-more) as without it.

The two tests are never added up. Each stands on its own page. When this one says something else than the first, the claim of the first is corrected to what holds in both.

**Sessions that fail:** a session that ends for a reason outside of the job, such as a lost connection, is repeated by the recorder. One that reaches its limit of time or money counts as it is, as a job that is not right.

## What a result will not say

- **Nothing about what a person misses.** None of these jobs needs one of the missing things. Jobs in which a missing tool could hurt are a test of their own with a plan of its own. It is not part of this one, and its numbers never go into this price.
- **Nothing about building something new.** The first test had such jobs, this one has none. So the average price of a job here is not comparable with the one there. The change in percent is.
- **Nothing about large projects or other languages.** The projects are small, public, and need no packages. Twelve are in Go and four in JavaScript.
- **Nothing about a session with a person in it,** about MCP servers, plugins or skills of your own, another version of Claude Code or another model.
- We wrote the jobs and we knew the lighter start. No job was tried with a real model on either side before the freeze.

## Commands

```sh
PLAN=small-start-again.toml go test -count=1 -timeout 0 -run SmallPlan ./internal/session   # free: every check, and one job with a played model
go run ./cmd/sessions sizes --plan sessions/small-start-again.toml                           # free: sessions and price
go run ./cmd/sessions record --plan sessions/small-start-again.toml --size pilot
go run ./cmd/sessions look --plan sessions/small-start-again.toml --size pilot --next final
go run ./cmd/sessions record --plan sessions/small-start-again.toml --size final
```

Without `--yes`, `record` starts nothing and says what would run.
