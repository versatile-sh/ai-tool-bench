# The whole job test of a pasted log

**The same question about the same pasted log cost 10.7% less in our short form, and the answer was as often right.** The
range of the typical job is 12.9% to 8.7% less. logzip saved about as much, was slower, and lost an exact time.
[The result](../../results/work-pasted-log.md) has every number.

| 24 jobs, 120 sessions a side | The log itself | Our form | logzip |
|---|---:|---:|---:|
| Right answers | 118 of 120 | 118 of 120 | 114 of 120 |
| Price of a typical job, against the log itself | | -10.7% (-12.9% to -8.7%) | -9.8% (-12.1% to -7.4%) |
| Time waiting for the model, against the log itself | | +4.7% (-4.7% to +12.8%), not proven | +27.2% (+18.3% to +36.9%) |

- **Our form against logzip:** no difference in price is proven, -0.9% (-3.3% to +2.2%). The wait for the model was 17.6%
  shorter with ours.
- **The right answers part at one log.** From logzip's text of etcd all 5 answers were wrong, because it cuts the last
  digits of the time that was asked for. In the other 23 jobs all three sides have the same number of right answers.
- **Our form is not faster than the log itself.** The first words even came 13.9% later (+5.9% to +19.8%). We had not made
  that a question of the test, so it carries no verdict.

[The rule](rule.md) was fixed before the first session. [`FROZEN.sha256`](FROZEN.sha256) has the hash of every file that
decides something, as it was before the first session.

| Folder or file | What it holds |
|---|---|
| [`logs`](logs) | the 24 logs |
| [`make`](make) | how they were made: public server programs in containers without a network |
| [`tasks`](tasks) | the requests, the check and the first program that computes the answer |
| [`second`](second) | the second program for each answer |
| [`cases`](cases) | what will be compared |

```sh
go test -tags dry ./sessions/pasted-log                                          # free: both answers of each job, and every side with a played model
go run ./cmd/sessions sizes --plan sessions/pasted-log.toml                      # free: sessions and price
```

## What changed after the start

- **The limit of the pilot went from 3 to 6 dollars.** The pilot stopped at its limit after its first round of 3
  sessions, and ran its other 3 with the new one. The pilot counts nowhere. The size and the limit of the test itself
  stayed as they were.
- **The limits in [the declaration of the case](cases/pasted-log.toml) got two more sentences** after we had read answers
  with their sides: what logzip does to the times, and questions that were not clear.
- **The declaration also got two lines for [the list of what is on](../../results/best.json),** after the test was read:
  [the test of the single texts](../../results/flavors-log.md) that says what our form leaves out, and that the form is
  ours. They change no number of this test.
- **Whole clock times, paths, network addresses and name=value pairs count as facts in the test of the single texts,**
  since its first result was read. Without them 6,763 of 6,763 facts are there, with them 8,263 of 10,147. So the form asks a person first and is not on by itself.
- **Still open:** a test on new logs, with the facts to look for fixed before it runs. It could earn "on by itself".
- **Two texts for the readers were corrected,** about Authelia and about the registry, because they were false.
- Logs, requests, checks and the other 22 texts for the readers are the frozen ones.

So four files no longer have the hash of the frozen list: the plan, the declaration, `log-authelia.md` and
`log-registry.md`.

## What we learned about the forms and the questions

- **logzip cuts digits.** The rule says that it leaves out colours and some spaces. It also turns `04:51:23.010784` in the
  log of etcd into `04:51:23.010`. The question about that log asks for every digit, and no reader of that text can know
  them.
- **Two of our texts for the readers were false, and they are corrected.** One said that Authelia banned a person 6 seconds
  after the first wrong password. The ban began after 3 seconds, and the log names it only after 6. The other one took a
  message of the registry for the cause: it says that a digest did not match, but our manifest had none.
  [What we changed, and the proof](../readings/DECISIONS.md#29-december-2026-0510-two-truths-of-the-pasted-logs-were-false).
  The frozen texts [about Authelia](proof/log-authelia-frozen.md) and [about the registry](proof/log-registry-frozen.md)
  stay readable.
- **Two requests can be understood in two ways.** In the log of Telegraf, one of five requests says only "the first error",
  and another plugin failed earlier. In the log of etcd, one of five asks when the node "became a follower again", and the
  next line says that in these words, a few microseconds later. All sides got the same questions.

## What this test cannot say

- The logs come from our containers, last for one or two minutes, and are at most 30,000 bytes long. A log of days, with
  many machines, is another thing.
- We chose what went wrong, and we chose the questions. The program that is tested is ours.
- One question for each log. In a long talk about one log the text is read again with every request, and that is not
  measured here.
- One agent, one model, one effort.
