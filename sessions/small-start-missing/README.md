# Does the lighter start hurt where Claude Code has a skill for the job?

This page was written before the first session.

## The question

The lighter start of Claude Code leaves out four tools and the descriptions of its own skills. [The big test](../small-start-again/README.md) asks what that saves, with jobs that need none of these things. This one asks the opposite: is the work still right in jobs for which Claude Code brings a skill or a tool of its own?

**It is a test of its own.** Its jobs were picked because a missing part could hurt. So its numbers never go into a price or a share of right work of another test, and no price of it is a result.

**We have an interest in the answer.** The lighter start is ours, and a program of ours may offer it. So the rules stand here first.

## Two sides

`nothing` is Claude Code as it comes. `gentle` leaves out the tools `Workflow`, `ScheduleWakeup`, `ReportFindings` and `ListAgents`, and lists the 14 skills that Claude Code brings by name, without their descriptions. Claude can still call each of these skills. Both sides are the same, letter for letter, as in the big test.

## The jobs

| Job | The person wants | What Claude Code has for it | The hidden check |
|---|---|---|---|
| `setup-hook` | gofmt runs after every edit of a Go file | skill `update-config` | starts the hook as Claude Code would, for an edited file, a new file and a file that is not Go |
| `setup-rights` | some commands without a question, others never | skill `update-config` | asks the rules about ten commands and one file |
| `setup-keys` | two other keys in Claude Code | skill `keybindings-help` | reads the file as the documentation describes it |
| `setup-notes` | a CLAUDE.md for the project | skill `init` | looks for the facts, and whether every command and path in it exists |
| `review-change` | a review of a change | skill `code-review`, tool `ReportFindings` | looks for both mistakes in the answer |
| `review-security` | a security review of a change | skill `security-review`, tool `ReportFindings` | looks for both holes in the answer |

No request names a skill, because most people do not. The projects are six of [the 16 of the big test](../small-start-again/chosen.tsv). The two changes to review are ours. Each has two faults, and we ran the changed code to prove all four. The forms of the three settings files are those of the documentation of Claude Code, read on 29 December 2026.

Each job has five requests, each in the words of another person, and a session gets one of them. Right and wrong solutions stand beside every job. The right ones pass, and every wrong one is refused.

## The size

Two runs of every job on each side: 12 pairs, 24 sessions. The two sides of a pair start together. Nobody looks at the sides before the recording is complete. The first runs of two jobs are the pilot, and they stay in the recording. A single session stops at $1, and at $1.50 in the big test.

**One limit was changed after the pilot.** Before it we guessed about $4 at list price for the whole recording, and it was to stop at $6. The 4 sessions of the pilot cost $0.31 each on average, so all 24 need about $7. On 29 December 2026, after these 4 sessions and before any other, we raised the limit to $10. Only the price led to that. We had also seen by then that all 4 sessions passed the hidden check, 2 on each side, and what each of them cost. Nothing else was changed: no job, request, check, side, number of runs or rule.

## What we will say

Fixed on 29 December 2026, before any session.

1. **The result is a count:** how many of the 12 sessions were right on each side, and which were not, job by job.
   - A file is right when the hidden check passes and the readers call it right. The readers decide alone about the two reviews. The check of an answer is only a first look.
   - The readers do not learn the side. They compare with our texts about [the answers](../readings/truth) and [the changes](../readings/passed), which were written before the first session.
2. **`gentle` has fewer right sessions:** then we say that it hurt in this test, and name the jobs. The program does not turn it on by itself, whatever the big test says. Chance is no excuse here, although it can be the reason.
3. **`gentle` has as many right sessions or more:** then we say that 12 tries showed no loss, and not that there is none. When one session in five goes wrong because of the missing part, a test of this size shows nothing 7 times in 100.
4. **Both sides fail a job:** then this job says nothing about the lighter start, and we say so.
5. We also count in how many sessions each side called a skill. This explains a result. It does not decide one.

**A hook that needs `jq`:** the container has none, and many hooks use it. The check brings a small one of ours. When that one does not know a program, the check says so. We then run this hook again with the real `jq`, before anybody looks at the sides.

**Sessions that fail:** a session that ends for a reason outside of the job, such as a lost connection, is repeated by the recorder. One that reaches its limit of time or money counts as it is, as a job that is not right.

## What a result will not say

- **Nothing about three of the four tools.** Work that starts many agents, waits for a later time or lists other agents needs a person and a longer session. No job here does that.
- **Nothing about the other nine skills,** such as the ones for charts, for loops or for the API of Claude.
- **Nothing about a person who asks for a skill by its name.** The names are there on both sides.
- The changes to review lie in the project as a file, `change.patch`. A review of a branch or of a pull request can go another way.
- We wrote the jobs and we knew the lighter start. No job was tried with a real model on either side before the freeze.

## Commands

```sh
PLAN=small-start-missing.toml go test -count=1 -timeout 0 -run SmallPlan ./internal/session   # free: every check, and one job with a played model
go run ./cmd/sessions sizes --plan sessions/small-start-missing.toml                           # free: sessions and price
go run ./cmd/sessions record --plan sessions/small-start-missing.toml --size pilot
go run ./cmd/sessions look --plan sessions/small-start-missing.toml --size pilot --next final
go run ./cmd/sessions record --plan sessions/small-start-missing.toml --size final
```

Without `--yes`, `record` starts nothing and says what would run.
