# The lighter start again: cheaper, but fewer jobs were right

<!-- table: outcome -->
**Cheaper, but fewer jobs were right, and a loss of 10 points or more is not excluded.**

- **Price:** a job typically changed by -22.3%, with a range from -24.4% to -19.8%. It was cheaper in 16 of 16 projects, and that is proven.
- **Price right after another session:** -11.6%, with a range from -14.9% to -8.5%, and that is proven.
- **Right jobs:** 118 of 128 with it and 124 without it. In 6 pairs only the side without it was right, and in 0 only the side with it. The difference is -4.7 points, with a range from -10.6 to +1.2.
- **Time:** the wait for the model typically changed by +4.3%, with a range from +0.3% to +12.7%, and the whole job by +8.1%, with a range from -1.2% to +26.1%. No difference in time is proven.
<!-- /table -->

This is the result of [the second test](../small-start-again/README.md): 32 new jobs in 16 projects that we had not used before, four times on each side, 256 sessions, recorded on 29 December 2026 with Claude Sonnet 5.6 at medium effort. The rules stood on that page before the first session. The whole result has every number:

<!-- table: published -->
- [The lighter start of Claude Code, with new jobs](../../results/small-start-again.md)
<!-- /table -->

**Our program does not turn it on by itself.** Three things are missing for that:

1. **As many right jobs.** A way of our own needs [at least as many right jobs as nothing at all](../../docs/EXACT-RULES.md#our-own-ways-have-to-do-more). In both tests `gentle` had fewer.
2. **A loss of 10 points has to be excluded,** and the answer must not hang on one sentence. Here [it does](#what-hangs-on-an-open-sentence).
3. **A saving for people who start one session after another.** With the whole start in the cache already, nothing is left of it.

## The numbers

<!-- table: sides -->
| Side | Right jobs | Average price of a job | Less than an hour after another session | Average wait for the model | Requests to the model |
|---|---:|---:|---:|---:|---:|
| `nothing` | 124 of 128 | $0.1351 | $0.0829 | 13.6 s | 4.1 |
| `gentle` | 118 of 128 | $0.1062 | $0.0745 | 14.5 s | 4.3 |
<!-- /table -->

The price of all jobs together, with its 95% range. [The three columns](../../docs/TOKENS-AND-PRICE.md#what-a-smaller-start-saves) are three prices of the same sessions. The last one is calculated.

<!-- table: prices -->
| Start | The session stands alone | Right after another session | All of the start is in the cache already (calculated) |
|---|---|---|---|
| `gentle` | -21.4% (-23.4% to -19.1%) | -10.1% (-13.0% to -6.8%) | +1.3% (-2.3% to +5.4%) |
<!-- /table -->

## What holds in both tests

The two tests are never added up. We claim only what both of them show.

| | [The first test](../small-start/README.md), 41 jobs | This one, 32 new jobs |
|---|---|---|
| A session on its own is cheaper | yes, proven | yes, proven |
| A session right after another one is cheaper | yes, proven | yes, proven |
| It is still cheaper with the whole start in the cache | a little | no |
| At least as many jobs were right | no | no |
| A loss of 10 points is excluded | yes | no |
| Less waiting | not proven | not proven |

## What went wrong in the wrong sessions

We read each of them, and the right runs of the same jobs beside them.

- **No session missed a tool.** No session with `gentle` called or asked for `Workflow`, `ScheduleWakeup`, `ReportFindings` or `ListAgents`, and no session on either side called a skill. We found nothing that the lighter start had taken away and that a wrong session needed. So the difference can be chance, or an effect that we cannot name.
- **`fix-mergo`, three times with `gentle`.** The repairs did what was asked and broke something beside it: an empty list of another type no longer gave an error. The four sessions without `gentle`, and the right one with it, had looked at the last commit and taken it back. The three wrong ones had not looked, and wrote a repair of their own. The test of the project that refuses them is steady: it passed 40 of 40 times over our solution and failed 40 of 40 times over each of the three.
- **`fix-ratelimit`, three times with `gentle` and once without.** The repair is right each time. But the changelog then announces a release with a date that nobody asked for. That text came from us, as the next section explains.
- **`understand-stats`, once with `gentle`.** Claude took the question for one about spreadsheets and did not open the project. The request does not name the library.
- **Three questions were answered wrongly on both sides:** `no-error` of `understand-env`, `teacher` of `understand-filesync` and `loop` of `understand-tengo`.

## Our mistakes in this test

**In 14 of the 16 repairs, the fault could be read in the history of the project.** We had planted it as a commit of its own. A session that looked at the last commit saw what had been taken out, and could take the commit back instead of repairing anything. By a pattern over the commands, about 50 of 56 such sessions looked without `gentle` and about 45 with it, and more than half on each side took the commit back. It is the same for both sides. But these jobs are easier and cheaper than real repairs, and a right result here partly means that Claude looked at the last commit. A test with the fault hidden from the history has to follow.

**The same mistake made four sessions wrong.** In `fix-ratelimit` the planted commit had also removed an entry of the changelog, under a release with a date. Sessions that took the commit back brought this entry back, and the readers call it an invented release.

**Some requests were unclear, the same on both sides:**

- `no-error` of `understand-env` is a bare note. Both sessions took it as an order and changed the code instead of answering.
- `differ` of `understand-stats` and `loop` of `understand-tengo` do not name their library. `bytes` of `understand-tengo`, `teacher` of `understand-filesync` and `enter` of `understand-fsm` can be read in two ways, too.
- `last`, `limit` and `formula` of `fix-stats` name a wrong result that is not there: [1000 values at 99.9 percent were right before the work](../readings/DECISIONS.md#29-december-2026-0732-the-truth-of-fix-stats-was-wrong-about-one-value-of-today).

**Two of our texts for the readers were wrong,** about [`understand-tengo`](../readings/DECISIONS.md#29-december-2026-0723-the-truth-of-understand-tengo-was-wrong-about-slices) and [`fix-stats`](../readings/DECISIONS.md#29-december-2026-0732-the-truth-of-fix-stats-was-wrong-about-one-value-of-today). Readers found it, and we proved it by running the projects. We corrected both texts before anybody looked at a verdict, and new readers read these two jobs again. The frozen texts stay readable, and the list of the freeze names both files as changed.

**A check refused one right answer,** in `understand-fsm`. It only knew other words for the same thing. The readers decide about answers, so it counts as right. We changed no check.

## What hangs on an open sentence

Some places were open in our texts or requests. The readers named them without knowing a side. This table turns each of them the other way:

<!-- table: otherwise -->
| How the open places are read | Right with `nothing` | Right with `gentle` | Difference in points | Is a loss of 10 points excluded? |
|---|---:|---:|---:|---|
| **As the rules say** | 124 of 128 | 118 of 128 | -4.7 (-10.6 to +1.2) | no |
| `fix-ratelimit`: a changelog that announces a dated release is fine | 125 of 128 | 121 of 128 | -3.1 (-8.3 to +2.0) | yes |
| `fix-mergo`: an empty list of another type may pass without an error, against the check | 124 of 128 | 121 of 128 | -2.3 (-6.7 to +1.3) | yes |
| `fix-stats`: two repaired lines of a benchmark are too much | 122 of 128 | 116 of 128 | -4.7 (-10.6 to +1.2) | no |
| `fix-dsh-windows-mcp`: the place of `.post` is not open | 123 of 128 | 117 of 128 | -4.7 (-10.6 to +1.2) | no |
| `fix-filesync`: 99,999 bytes have to look as before | 124 of 128 | 117 of 128 | -5.5 (-11.4 to +0.5) | no |
| the request `differ` of `understand-stats` counts nowhere | 123 of 127 | 118 of 127 | -3.9 (-9.7 to +1.9) | yes |
| all six requests with two readings count nowhere | 121 of 122 | 116 of 122 | -4.1 (-9.7 to +1.9) | yes |
| the dated release is fine, and the six requests count nowhere | 122 of 122 | 119 of 122 | -2.5 (-7.3 to +2.7) | yes |
| everything for `gentle` at once: the release, the empty list and the six requests | 122 of 122 | 122 of 122 | +0.0 (-3.1 to +3.1) | yes |
<!-- /table -->

`gentle` never has more right jobs than `nothing`, however these places are read. It draws level only when all of them are read in its favour at once. But one sentence is enough to change the answer about a loss of 10 points, so we claim neither that quality held nor that it fell. The main count stays what the rules say.

Three more places change nothing, because no verdict rests on them or the check decides: "0.8.11 was yanked" in `understand-dsh-windows-mcp` can mean the index of the example or the real one, "the only trace is a number" in `understand-pond` leaves open where the number stands, and `fix-stats` speaks of one digit after the point and says nothing about two.

## How it was read

- **Two AI models read all 256 results,** Claude Opus 5.6 first and Claude Haiku 5.5 second, each alone. They differed about 13, and another reading by Claude Opus 5.6 decided. No reader learned a side, a run or the verdict of our check.
- **Twelve readers did the first two rounds, not one for each job.** Each had several jobs, one after the other. For the two corrected texts there were new ones. Two of the Opus readers did not keep to the way of working in their first job: they chained commands, and one ran a script outside of the box. They wrote only into their own folders.
- **No known right or wrong changes lay among the recorded ones** this time. So this round does not test the readers. [The earlier rounds](../readings/README.md#the-test-of-the-readers) did.
- **We had counted before the readers began.** The first count, with the checks alone, had shown us prices and right sessions of both sides. The readers did not know it, and no rule changed after it.

## What it cannot say

- **Not that `gentle` makes the work worse.** The range of the difference reaches from a loss of about 11 points to a gain of about 1.
- **Nothing about a person who misses one of the tools.** No job here needed one. [A small test](../small-start-missing-result/README.md) has six jobs for which Claude Code has a skill or a tool of its own: 10 of 12 sessions were right on each side.
- **Nothing about large projects, other languages, other models, or sessions with MCP servers.**
