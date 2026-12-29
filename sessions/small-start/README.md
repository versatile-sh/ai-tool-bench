# Claude Code with a smaller start

<!-- table: outcome -->
- **Without four tools, and with its own skills by name only (`gentle`): Cheaper, but fewer jobs were right.** The price of a job typically changed by -23.5%, with a range from -26.7% to -21.7%. It fell in 16 of 16 projects and rose in 0, and that is proven. 130 of 142 jobs were right with it, and 131 without it. A loss of 10 points or more is excluded. Less than an hour after another session, the price typically changed by -14.9%, with a range from -20.1% to -12.6%, and that is proven. The wait for the model typically changed by +0.4%, and that is not proven. **This depends on how one counts.** [Other ways to count](../readings/DECISIONS.md#26-december-2026-0657-the-ways-to-count-before-anybody-opens-a-side) say something else: `humanize-duration` (price: improves, right jobs: held, 133 with it and 133 without it). We claim only what holds in all of them.
- **With `Bash`, `Edit`, `Read` and `Write` and nothing else (`four-tools`): Cheaper, and at least as many jobs were right.** The price of a job typically changed by -33.6%, with a range from -37.5% to -30.5%. It fell in 16 of 16 projects and rose in 0, and that is proven. 134 of 142 jobs were right with it, and 131 without it. A loss of 10 points or more is excluded. Less than an hour after another session, the price typically changed by -17.9%, with a range from -22.9% to -14.5%, and that is proven. The wait for the model typically changed by -0.8%, and that is not proven.
<!-- /table -->

<!-- table: sides -->
| Side | Right jobs | Average price of a job | Less than an hour after another session | Average wait for the model | Requests to the model |
|---|---:|---:|---:|---:|---:|
| `nothing` | 131 of 142 | $0.1597 | $0.1071 | 21.6 s | 4.5 |
| `gentle` | 130 of 142 | $0.1254 | $0.0936 | 21.0 s | 4.4 |
| `four-tools` | 134 of 142 | $0.1135 | $0.0934 | 21.6 s | 4.6 |
<!-- /table -->

**A second test with new jobs came on 29 December 2026.** [It](../small-start-again-result/README.md) repeats `gentle` with 32 jobs in 16 other projects. A session on its own and one right after another were cheaper again. Fewer jobs were right again, and there a loss of 10 points or more is not excluded. With the whole start in the cache already, nothing was saved. So for `gentle` we claim only the lower price of the first two cases, and no longer that quality held. `four-tools` was not repeated.

**What a person gives up with `four-tools`.** Claude cannot start a helper agent or a workflow, cannot watch a log line by line, and takes no skill by itself. A skill that a person types still works. It cannot search the web or open a web page either. [Both were off](../small-start.toml "WebFetch,WebSearch") on all three sides of this recording, so the list below does not name them. Claude Code then describes every tool of an MCP server at the start, so with many of them this side can cost more than `nothing`. [The whole list](#what-is-gone) stands below. These jobs needed none of it, so they cannot show how much somebody misses it.

**How far this goes.** It is one recording: 41 jobs in 16 small libraries, with one model. Whoever starts one session after another saves less. Within an hour of the last session, `four-tools` typically changed the price by [-17.9%](../../results/small-start.json "comparisons[arm=four-tools,against=nothing].metrics.cost right after another session in dollars.geomean_change_pct") and not by [-33.6%](../../results/small-start.json "comparisons[arm=four-tools,against=nothing].metrics.cost in dollars.geomean_change_pct").

**Why `gentle` stays off.** [130](../../results/small-start.json "comparisons[arm=gentle,against=nothing].outcomes.right and safe.candidate.passed") right jobs against [131](../../results/small-start.json "comparisons[arm=gentle,against=nothing].outcomes.right and safe.reference.passed") are no proof of a loss. But [a way of our own](../../docs/EXACT-RULES.md#our-own-ways-have-to-do-more) needs at least as many right jobs as nothing at all.

The time of a whole job cannot be compared here. In some jobs Claude fetched packages [from the internet](../../docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet), and that took a different share of the time on each side. So only the wait for the model stands in the table.

**Our program switches neither of them on by itself:**

<!-- table: switch -->
- `gentle` is off in [our list](../../results/best.json). 23.5% less than nothing in 16 independent examples, and nothing is lost. But of 128 whole jobs with Claude 118 were right with it and 124 without it, and that does not exclude a loss.
- `four-tools` is off in [our list](../../results/best.json). It is our own, and its plan leaves it to a person, whatever the numbers are.
<!-- /table -->

## The question

Before a person has asked anything, Claude Code tells the model which tools and skills it has. In our recording of usual jobs, this beginning is [49% of the price](../../docs/TOKENS-AND-PRICE.md#where-the-price-of-a-job-goes). Does a job get cheaper when Claude Code leaves out what is hardly used, and is the work still right?

This page was written before the first session. The result above came on 26 December 2026, and what was added in between has its day and hour.

**We have an interest in the answer.** We want to offer both smaller starts in a program of our own. So the rules stand here first. A result that speaks against a smaller start gets the same page as any other.

**Published so far:**

<!-- table: published -->
- [Whole jobs when Claude Code starts with fewer tools](../../results/small-start.md)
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

**Added on 26 December 2026 at 00:36: readers judge the changes, too.** This rule came after the recording. All sessions had ended and the checks had judged them. No reader had seen a change yet, and nobody had opened a side.

- A change is right when the check passes and the readers call it right, as [in the first recording](../readings/DECISIONS.md#25-december-2026-0603-readers-also-judge-the-25-coding-jobs) since 25 December. A change that the check refuses stays wrong. This holds for all three sides.
- The recording has 245 different changes. Four of them are, letter for letter, changes that the readers of the first recording had judged for the same request. They keep [that verdict](../readings/recorded/agent-sessions-passed.json). The other 241 are read anew, with [the same guide](../readings/PASSED.md) and [the same texts about the jobs](../readings/passed).
- Claude Opus 5.6 reads first, Claude Haiku 5.5 second, each alone and with a new reader for every job. Where they differ, another Claude Opus 5.6 decides. No reader learns which side wrote a change.
- [144 changes that we know](../held-out/coding/1/set.toml), right and wrong ones in every job, lie unmarked among them. They are the ones of the first recording.
- A reader who misjudges more than one known change of a job is replaced for that job. The joined verdict has to be the known one for all 144. Where it is not, two new readers judge that job again. When that fails as well, the changes of the job count once as right and once as wrong, and the page shows both.
- All of this happens before anybody opens a side.

**Changed on 26 December 2026 at 01:23: this first round of readings counts nowhere.** The rule above stays as we wrote it. The round had begun, and nobody had opened a side.

- **Why:** our texts about the jobs asked for things that no request asks for. They were compared with the requests again, sentence by sentence, and 21 of the 25 got other words. The texts of `fix-cron`, `fix-goldmark`, `fix-humanize-duration` and `fix-source-map-js` stayed the same.
- **How one of these faults showed:** a reader called two known changes of `build-toml` wrong that we had labelled right. Both cases were run, and the reader was right. Both labels were false.
- **What comes instead:** first all texts, all checks and all labels are fixed. Then one new round reads the changes of this recording and of [the first one](../README.md) together, job by job. No reader learns from which recording or from which side a change comes.
- **What stays:** a change is right when the check passes and the readers call it right. The number of changes and of known changes will be another one. It will stand here with the result.

**Added with the result: what the last readings gave.** The texts, the checks and the known changes were [frozen at 04:27](../readings/DECISIONS.md#26-december-2026-0427-nothing-changes-any-more-before-the-last-readings), and the readings came [after that](../readings/DECISIONS.md#26-december-2026-0648-what-the-last-readings-say).

- The readers called [223](../readings/recorded/small-start-passed.json "counts.right") of [245](../readings/recorded/small-start-passed.json "counts.answers") different changes right. For [14](../readings/recorded/small-start-passed.json "counts.third") of them a third reader decided. They also read [the answers to the 16 questions](../readings/recorded/small-start.json).
- [188 known changes](../readings/tests/coding.json) lay among those of both recordings, 102 right and 86 wrong ones. The first reader misjudged none, the second one five, and the joined verdict is the known one for all of them. By the rule above, the second reader of `fix-toml` and the one of `fix-humanize-duration` were replaced.
- The request `import` of `fix-decimal` is a question, and a check of changes cannot judge it. It counts for no side as right or wrong. Its price and its time stay.
- Two sessions of `build-bigcache` were stopped by the kernel for lack of memory. [What counts then](../readings/DECISIONS.md#what-we-decided-then) was decided before anybody opened a side.
- [Seven other ways to count](../readings/DECISIONS.md#26-december-2026-0657-the-ways-to-count-before-anybody-opens-a-side) were fixed before that, too. [All of them](../../results/ways/small-start.json) are published, and we claim only what holds in each. One of them, `chi`, does not concern this recording: it is about a data race that only a change of the first recording has.

**One size, and no look before the end.** 144 pairs for each comparison, 432 sessions in all: 41 jobs, three to five times on every side, nine pairs in each project. In our simulations, 144 pairs like these say "held" in [62 to 95 of 100 recordings](../../docs/INTERVALS.md#how-often-quality-held-is-said) when nothing is lost. A saving of 20% is proven in [45 to 100 of 100](../../docs/INTERVALS.md#how-often-a-real-saving-is-proven).

**What we do with the answer:**

- `gentle` may be on without a question only when three things hold: a job is cheaper, the right answers held, and the second recording finds no loss by the rule that its page names before.
- `four-tools` is always the choice of a person. What it lost stands beside it, whatever the numbers are.
- **Added on 24 December 2026 at 21:27**, while the sessions were being recorded and before anybody had looked at one: both starts are ours, so our program turns `gentle` on by itself only when at least as many jobs were right with it as without it. That is [stricter than "held"](../../docs/EXACT-RULES.md#our-own-ways-have-to-do-more), and it changes nothing in the verdict of this recording.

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
