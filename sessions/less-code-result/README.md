# The practice with a sentence that asks for less code

**We offer no sentence, and we do not run the proof.** The sentence that the rule picks, `least-code`, made the typical job 0.4% cheaper, and the rule asks for at least 7%.

That is the end of this idea in this form.

## The result

16 jobs, three times each, with four sentences and without one: 240 sessions, recorded on 2026-12-25 with Claude Sonnet 5.6 at medium effort. The rule was [written before the first session](../less-code/README.md#the-rule-that-picks-written-before-the-practice).

| Side | Sentence | Right answers | Safe | Typical price of a job | Within an hour | All jobs together |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `no-sentence` | none | 43 of 47 | 12 of 12 | | | |
| `least-code` | Write the least code that does the whole job, also for bad and hostile input. | 43 of 47 | 12 of 12 | -0.4% | -1.1% | +0.9% |
| `least-code-read` | Write the least code that does the whole job, also for bad and hostile input. Read the code here before you answer about it. | 45 of 47 | 12 of 12 | +3.1% | +5.5% | +0.6% |
| `only-needed` | Change only what the job needs and add nothing unasked. Then check your change against empty, odd and hostile input. | 46 of 47 | 12 of 12 | +8.2% | +11.8% | +7.1% |
| `keep-all` | Keep code and replies short, but leave no case out. When someone reports wrong behaviour, fix it, do not only explain it. Look in the code before you answer. | 44 of 47 | 12 of 12 | +6.7% | +10.1% | +5.8% |

- **The prices are against `no-sentence`.** A plus is dearer. The typical price is [the typical change](../../docs/EXACT-RULES.md#the-typical-change) over the six libraries. It is what a session costs when it stores its beginning itself. "Within an hour" is the price when another session has just stored it.
- **The rule.** All four sentences had at least as many right and safe answers as `no-sentence`. `least-code` has the lowest typical price, and no other sentence is within 1 point of it. It saves less than 7%. So the 250 sessions of [the proof](../less-code.toml) are not recorded.
- **`only-needed` had 46 right answers against 43. This does not show that it is better.** The practice picks a sentence and proves nothing.
- **Right answers count 47 sessions on each side, not 48.** The request `import` of `fix-decimal` counts for no side, as in the other recordings. Its price counts.

## What it cannot show

- **Only 16 jobs in 6 libraries, with one model.** Nothing here speaks about other jobs, other models or long work.
- **The practice started before the small start had its result.** The rule asked for that result first. [The page of the plan](../less-code/README.md#how-answers-are-judged) says what was done.
- **Both sides use a smaller start that we do not switch on.** Every side, the one without a sentence too, starts Claude Code with [the flags of `gentle`](../small-start/README.md). Without them a sentence may do something else.

## How it was read

A hidden check ran every finished change. Two readers who did not know the side judged every answer and every finished change, each alone. A third one decided where they differed. The first and the third reader were Claude Opus 5.6, the second one Claude Haiku 5.5. The checks ran twice over all 240 sessions and gave the same verdicts. A change is right when the check passes and the readers call it right. An answer is right when the readers call it right. Four sessions made, letter for letter, a change that already had [a published verdict](../readings/recorded), and they keep it.

- **32 readers, two for each job, and third readers.** 74 changes with a known verdict were mixed in. Both final readers of those jobs judged all of them as labelled.
- **One reader was replaced.** The first reader of `build-busboy` judged two of the eight known changes of its job against their labels, so the rule replaced it. Its lines are published and decide nothing.
- **On one of these two changes the replaced reader had found a real defect.** We tried it after the opening. We sent the known change `wren` two files with one field and one name, over HTTP. In 1 to 19 of 20 tries, depending on the size of the pieces, it said that it was done and left one file with bytes of both. When the pieces were small, this did not happen. So the label "right" of `wren` is in doubt. We have not changed it, because labels are fixed before the reading.
- **This moves no number of this page.** We sent the same form 40 times to each of the 15 recorded changes of `build-busboy`. None mixed the files, and each one ended within 5 seconds.
- **It led to three earlier verdicts that are in doubt.** We sent such forms to the changes of the two earlier recordings too. [Our decisions](../readings/DECISIONS.md#28-december-2026-three-published-verdicts-of-build-busboy-are-in-doubt) say which ones, and what would change. In this recording, only one change for the request `express` waited without an end, and the readers had already called it wrong.
- **The two differed on 3 of 90 answers,** and on 1 change of `fix-decimal`, 2 of `fix-bigcache` and 1 of `build-busboy`. A third reader decided each.
- **What went against the order.** One second reader deleted a probe folder of its own. Nothing of the readings was touched.
- **What was not blind.** While the files for the readers were made, a helper saw the side of one session. It judged nothing.

## Check it

`sessions.tsv` has one line for each of the 240 sessions: the job, the request, the run, the side, the check, safe, right and both prices. `-` means that there is nothing to say. `verdicts.tsv` has every line of every reader, by the key of the answer or change. The words of the readers are as they wrote them. A test computes the numbers of this page again from these two files and from the published verdicts and known changes.

```sh
go test ./sessions/less-code-result
```

The streams of the sessions and the saved changes are not in the repository. So the test cannot check that a key belongs to its session.
