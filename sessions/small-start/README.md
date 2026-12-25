# Claude Code with a smaller start

Before a person has asked anything, Claude Code tells the model which tools and skills it has. In our recording of usual jobs, this beginning is [49% of the price](../../docs/TOKENS-AND-PRICE.md#where-the-price-of-a-job-goes). Does a job get cheaper when Claude Code leaves out what is hardly used, and is the work still right?

This page was written before the first session.

**We have an interest in the answer.** We want to offer both smaller starts in a program of our own. So the rules stand here first. A result that speaks against a smaller start gets the same page as any other.

**Published so far:**

<!-- table: published -->
Nothing.
<!-- /table -->

## Three sides

| Side | What Claude Code starts with | Its first request |
|---|---|---|
| `nothing` | everything, as it comes | about 51,000 characters |
| `gentle` | the same without four tools. Its own 14 skills are there by name, without their descriptions | about 29,000 |
| `four-tools` | `Bash`, `Edit`, `Read` and `Write`, and nothing else | about 18,000 |

**Each side is one line of flags in [the plan](../small-start.toml).** The recording has no other program in it, so everybody can repeat it with Claude Code alone. [`TestTheRealClientStartsSmallerOnTwoSidesOfTheSmallStart`](../../internal/session/small_start_test.go) starts the real Claude Code on every side with a played model. It compares the tools and the skills of the first request, and it holds this table to the sizes.

**Why these four tools.** We chose them by counting. In the 864 published sessions with these jobs Claude called `Bash` in 808 sessions, `Read` in 77, `ToolSearch` in 5, `TaskStop` in 4 and `Edit` in 1 ([`TestTheUsualJobsNeededFiveTools`](../../docs/small_start_test.go)). Helper agents and skills were never called either. They stay on the gentle side, because a person can ask for them.

## What is gone

Known before any session, from the documentation of Claude Code, read on 2026-12-24, and from the real program with a played model:

| | `gentle` | `four-tools` |
|---|---|---|
| Workflows: ["a script that orchestrates many subagents in the background"](https://code.claude.com/docs/en/tools-reference "read 2026-12-24") | gone | gone |
| [A `/loop` that chooses its own pace](https://code.claude.com/docs/en/scheduled-tasks#let-claude-choose-the-interval "read 2026-12-24") | gone | gone |
| The findings of a code review as a list that Claude Code draws | gone | gone |
| Seeing which other sessions Claude can write to | gone | gone |
| A helper agent | there | gone |
| Watching a log, line by line | there | gone |
| A skill that Claude takes by itself | Claude sees its name only | gone |
| A skill that a person types, such as `/code-review` | there | there |
| The tools of an MCP server | named at the start, described when Claude looks for one | [all described at the start](https://code.claude.com/docs/en/mcp#configure-tool-search "read 2026-12-24") |
| Waiting for a long command in the background | there | there |

A skill without its description is harder to find. The documentation says of a list that had to be cut that this ["removes the keywords Claude needs to match your request"](https://code.claude.com/docs/en/skills#skill-descriptions-are-cut-short "read 2026-12-24").

## The jobs, and why old ones may be used

These are the 41 jobs of [our first recording](../README.md#the-tasks), with the same words in the same order. Every side is recorded anew, `nothing` included. A job that is used again can favour a side that was made with it in view, so this needs an answer:

- **For the price and for usual work they may be used.** A smaller start has no text of ours in it. Nothing in it was written or changed to do well in these jobs.
- **For what a person misses they may not be used.** We chose the four tools because Claude never called them in exactly these jobs. So these jobs cannot show that anybody needs them. A second recording has other jobs for that, in which one of the missing things could help. Its rules stand here before its own first session. The two recordings are never added up.

## What counts as proven

Fixed on 24 December 2026, before any session.

1. **Is a job cheaper?** Each smaller start is compared with `nothing`. The published price decides: what a session costs [when it stores its beginning itself](../../docs/TOKENS-AND-PRICE.md#no-gift-from-another-session). These are two questions, and both have to pass [our usual rule](../../docs/STATISTICS.md#the-sign-test-is-the-direction-luck) together. So a side has to be cheaper in [14 of the 16 projects](../../docs/INTERVALS.md#how-many-projects-have-to-agree), and its whole range has to lie below zero.
2. **What is left of the saving for somebody who works all day?** Whoever starts a session less than an hour after another one gets its beginning from the cache. That is much cheaper, so a smaller beginning saves less. The page shows this second price of the same sessions beside the first. It has a word of its own, and it never replaces the first.
3. **Is the work still right?** A hidden check runs every finished change, and two readers read every answer, [as in the first recording](../README.md#how-quality-is-measured). "Held" means that [a loss of 10 points or more is excluded](../../docs/STATISTICS.md#right-or-wrong-in-pairs).

**One size, and no look before the end.** 144 pairs for each comparison, 432 sessions in all: 41 jobs, three to five times on every side, nine pairs in each project. In our simulations, 144 pairs like these say "held" in [62 to 95 of 100 recordings](../../docs/INTERVALS.md#how-often-quality-held-is-said) when nothing is lost. A saving of 20% is proven in [45 to 100 of 100](../../docs/INTERVALS.md#how-often-a-real-saving-is-proven).

**What we do with the answer:**

- `gentle` may be on without a question only when three things hold: a job is cheaper, the right answers held, and the second recording finds no loss by the rule that its page names before.
- `four-tools` is always the choice of a person. What it lost stands beside it, whatever the numbers are.

## What a result will not say

- **Nothing about what a person misses.** See above.
- **Nothing about a session with a person in it.** Each session is one request without anybody who answers. In a terminal Claude Code has more tools, for example [one that asks questions](https://code.claude.com/docs/en/tools-reference "read 2026-12-24"). Both the saving and the loss can be others there.
- **Nothing about MCP servers, plugins or skills of your own.** The home folder is empty. With MCP servers `four-tools` saves less, and with many of them it can cost more than `nothing`.
- **Nothing about another version.** All sessions run with Claude Code 2.1.357. Another one can have other tools.
- **Nothing about other kinds of work.** The projects are small libraries in Go and JavaScript, and we chose them.

## Commands

```sh
go run ./cmd/sessions sizes --plan sessions/small-start.toml
```

```text
final  432       144
```

```sh
go run ./cmd/sessions record --plan sessions/small-start.toml --size pilot
go run ./cmd/sessions record --plan sessions/small-start.toml --size final
```

Without `--yes`, `record` starts nothing and says what would run. The pilot comes right before the recording, in the same hour. Then every beginning is in the cache already, and the second price is the same for all sessions.
