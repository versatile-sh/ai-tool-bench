# The rule of the whole job test of a pasted log

Written on 2026-12-29, after the logs and the questions were fixed and before the first session. It does not change
afterwards.

## What was known

`log` is a form of Setsuzoku for a pasted log. A line says only what is new in its time, a start that many lines share
gets a name, and the first line explains both. The same bytes can be made again from it. On 96 pasted logs that were not
used to make it, a typical one had 32% fewer tokens, counted with o200k, which is not the count of Claude. Nobody had
tested whether Claude answers as well from it, or whether a whole job gets cheaper. Times are its weak spot: a reader has
to take the hour from an earlier line.

## The logs

24 logs of 24 public server programs, one each. We started the official images in containers without a network, let
clients of ours talk to them, and let something go wrong on purpose: a wrong password, a receiver that is away, a
folder that nobody may write to, a broken setting. `make/` holds everything that is needed to do it again, and
`make/images.txt` the exact images. A second run gives other times, ids and ports, so the logs of this test lie in `logs/`.

None of the 24 programs is among the logs of the design or of the exam of `log`. No text of a real person is in them. The
names, the shops and the addresses are invented.

- 27 programs were started. The scripts of five were repaired after a first try, because the program did not
  start or wrote next to nothing. Tomcat and Prometheus were run again to leave out the kernel name below.
- Of each log the last 30,000 bytes were kept, in whole lines.
- A log takes part when it has at least 3,000 bytes, is valid UTF-8, and has a time in at least half of its lines.
  Solr, Tomcat and WireMock dropped out by that (`skipped.tsv`).
- One thing in the logs was changed: the name of the Linux kernel of our computer, which Prometheus prints, was replaced
  by `6.12.0`.

`chosen.json` names each log, its image, its size and its SHA-256.

## Questions

In the order of the alphabet the logs got these kinds in turn, four of each: why something failed, when something
happened exactly, how long it took from one line to another, how often, which name or number stands there, and one value
in one line. Eight jobs need a time or a difference of two times. Four need a name, an id or an address without one wrong
character.

Each job has five requests in the words of people, checked by `internal/wording`. The answer of each job is computed by
`truth.mjs` and again by `second/<job>.mjs`, a program of another design. Both read only the plain log, and both agree
before the first session. No program of ours that makes a text shorter computes an answer.

The questions were fixed before `log` or logzip had run on any of these logs. No question and no log was changed after
that. A rehearsal without a model then showed that three checks refused a right answer that was written another way (Gotify,
Kafka and the registry). The patterns of
these three were repaired, and the pattern of a fourth, the proxy whose shop does not answer, was made simpler. The same
patterns hold for every side.

## Sides

| Side | What the person pastes |
|---|---|
| `plain` | the log |
| `log` | the log through `log` of Setsuzoku |
| `logzip` | the log through logzip 2.2.0, with `--quality balanced --bpe-passes 2 --preamble`: the mode that its manual marks, with its explanation for the model |

logzip leaves out colours and some spaces, and `log` keeps every byte. In both, some times no longer stand there as they
were written: four in the questions of `log`, on three logs, and three on two logs with logzip.

**The agent reaches the model and nothing else,** and on every side the plain log is emptied before the agent starts. So
an answer can only come from the text that was pasted.

## Size and price

The same agent, model and effort as in the confirmation of flavors. 5 runs for each job and side: 360 sessions, about
40 dollars at list price, and the recording stops at 50. Run n uses wording n. A pilot of 6 sessions, two jobs on the
three sides, counts nowhere. When 360 times the mean price of the pilot is above 50 dollars, the test does not start as
it is: then every job gets 4 runs, and nothing else changes.

No look at any result before all sessions are done. No log, job or run is added afterwards. A session that the recorder
refuses for a fault of the machine is run again by the recorder's own rule.

**What this size can find.** We drew 2,000 invented tests with the spread of the published test of web pages. With 5 runs
a saving of 12% to 15% against the plain log, as the tokens let us expect, was found in all of them. Against logzip the
tokens let us expect 3% to 4%, and that was found in only 28 to 48 of 100. So "not proven" is the likely answer to the
second question, and it does not say that both cost the same.

## Files that are not out yet

The release of Setsuzoku with this form is not out, and the logs are not on the main branch yet. Until then each file has
to lie at `.cache/inputs/v2/local/<SHA-256>`, with the SHA-256 of `pasted-log.toml`, before the first command.

## The rule

The test is a case of its own. Its sessions are never pooled with older sessions.

The main comparison is `log` against the plain log, in dollars for a job. The second is `log` against logzip, the third
logzip against the plain log. Each question of the test is corrected with all others by the Holm correction, and the
limit is 0.05. "As good" needs fewer than 10 in 100 right answers lost, as `docs/METHOD.md` says for every test. The
result is published also when the form fails.

Whatever comes out, `log` stays off in Setsuzoku until a person decides, and only this program with this SHA-256 has
been tested.
