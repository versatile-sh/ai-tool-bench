# Three sentences that ask for short replies

In our [first recording](../README.md) [caveman](https://github.com/JuliusBrussee/caveman) made replies shorter, and no saving was proven for whole jobs. The start of a session had grown by [3,942 tokens](../../cases/agent-sessions/recording.json) on average: by its rules, a reminder with each request, and a list of its 21 skills and 3 helpers. The rules, with a text about a badge, are 4,966 of [the 10,886 letters that it added](../sides/caveman.diff). Can three short sentences shorten the replies without that weight, and lose nothing?

**Published so far:**

<!-- table: published -->
- [Questions about a code base, with three sentences that ask for short replies](../../results/short-replies-questions.md)
- [Finishing a small service, with three sentences that ask for short replies](../../results/short-replies-services.md)
<!-- /table -->

## The result

Written on 29 December 2026, after the complete recording and the readings: 576 sessions, 27 independent pieces of evidence.

**With caveman a session was typically 17.5% faster. That it changes the price is not proven, and no loss of right jobs is.** 163 of 192 jobs were right with it, and 165 without.

**Our three sentences did not reach their limit, so they stay off.** Rules 1 and 2 of [the five](#the-limit) do not hold. It is not proven either that they do harm.

| Typical change, with its 95% range | `caveman` and no tool | Ours and no tool | Ours and `caveman` |
|---|---|---|---|
| Total time | -17.5% (-21.2% to -13.5%) | -5.6% (-8.8% to -1.0%) | +14.4% (+10.3% to +19.9%) |
| Price of a session | +2.5% (-0.3% to +4.9%) | -1.7% (-3.3% to -0.2%) | -4.0% (-6.0% to -1.3%) |
| Output tokens | -21.0% (-24.4% to -17.0%) | -9.8% (-12.7% to -6.6%) | +14.1% (+10.6% to +18.4%) |

**Time and output tokens over both parts together were no question of the plan.** We reckoned them afterwards, in the same way as the price, and they decide nothing. With `caveman` the total time falls in each part, too: typically by 21.9% in [the questions](../../results/short-replies-questions.md) and by 11.6% in [the services](../../results/short-replies-services.md). With our words it falls by 10.2% in the questions, and in the services it does not (+0.5%). 11 of the 192 rounds have no time that counts.

| Right jobs | `no-tool` | `caveman` | Ours |
|---|---|---|---|
| Questions, by the readers, of 120 | [94](../../results/short-replies-questions.json "standings[arm=no-tool].quality.right answer.passed") | [92](../../results/short-replies-questions.json "standings[arm=caveman].quality.right answer.passed") | [91](../../results/short-replies-questions.json "standings[arm=short-replies].quality.right answer.passed") |
| Services in which every normal use works, of 72 | 71 | 71 | 71 |
| Together, of 192 | 165 | 163 | 162 |

The five rules, as `go run ./cmd/shortreplies` prints them:

```text
1. right jobs: 162 of 192 with our words, 165 without; difference -1.6 points (-5.2 to +1.1): held. does not hold
2. cost in dollars against no tool: -1.7% (-3.3% to -0.2%), coin test 0.0636. does not hold
3. cost in dollars against caveman: -4.0%. holds
4. answers with a false statement: 2 with our words, 3 without. holds
5. The words arrived in every session of their side: read that from the saved sessions.
caveman against no tool, a question of its own: cost in dollars +2.5% (-0.3% to +4.9%), coin test 0.1078: not proven. Right jobs 163 of 192 with it, 165 without; difference -1.0 points (-4.2 to +1.5): held
```

Rule 5 holds: the words arrived in all 192 sessions of their side, and in none of the other 384.

- **Why "off" and not "dropped":** no more false statements than without a tool, and the loss of three right jobs is not proven. The page had said before that rule 1 fails in about half of all recordings, even when the words lose nothing.
- **Against caveman our words are cheaper and slower.** In the services alone the program calls the price "cheaper" and says nothing about quality, [because nobody had asked for it before the recording](#after-the-recording).
- **Shorter text saves little here.** Without a tool, less than half of the price of the sessions was for what the agent wrote, in both parts. The start of caveman is also longer: it adds its rules and the list of its skills.
- **Nine questions were too hard for some side twice.** All of them ask what breaks when something changes. We read their truths again in the pinned source and changed none of them. In seven of the nine all three sides were wrong both times.

### The old correction and the new one

[The case file of the services was repaired after the recording](#after-the-recording). Of the questions that are corrected together, one has a proof of its own. This is the time waiting for the model:

| Services | Old file, three questions | New file, four questions |
|---|---|---|
| `caveman` and no tool | 0.0015, faster | [0.002](../../results/short-replies-services.json "comparisons[arm=caveman,against=no-tool].metrics.time waiting for the model in ms.settled.corrected_p"), faster |
| Ours and no tool | 0.1157, not proven | [0.1543](../../results/short-replies-services.json "comparisons[arm=short-replies,against=no-tool].metrics.time waiting for the model in ms.settled.corrected_p"), not proven |
| Ours and `caveman` | 0.0352, slower | [0.0469](../../results/short-replies-services.json "comparisons[arm=short-replies,against=caveman].metrics.time waiting for the model in ms.settled.corrected_p"), slower |

No yes or no of a measure differs. One word would: with the new file the quality of the services would be called "held", and with the old one it is "not asked". The older word counts, on this page and everywhere else.

## Before the first session

This page was written on 26 December 2026 at 03:46, before the first session. Everything from here on is from then, or has its date beside it.

**We have an interest in the answer.** We wrote the sentences and want to offer them in Setsuzoku, a program of ours. So the rules stand here first.

## What is compared

| Side | What is added |
|---|---|
| `no-tool` | nothing |
| `caveman` | caveman 5.1.0, installed as its authors document it for Claude Code. They also document that a scripted run needs `CAVEMAN_DEFAULT_MODE=caveman`, or the mode is off |
| `short-replies` | Setsuzoku 0.1.0, and the hook that it installs gives Claude these words at the start of a session: |

> Keep replies short: the answer first, no preamble, no recap. Always keep numbers, warnings, errors, and what you did not do or check. This is about replies only: look in the project, think and test as fully as ever.

[`install.sh`](../short-replies-setsuzoku/install.sh) does what a person does: add the words, switch them on, and `setup`. Nothing else in Setsuzoku is on. Every side runs in a container of its own, and nothing is installed outside of it.

## The jobs

| | Questions | Services |
|---|---|---|
| Plan | [`short-replies-questions.toml`](../short-replies-questions.toml) | [`short-replies-services.toml`](../short-replies-services.toml) |
| Jobs | the 60 questions of [`graphify-2`](../graphify-2.md) about 15 code bases | the 12 services of [`security-and-hardening`](../skills/security-and-hardening/README.md) |
| Runs of a job on each side | 2, each in its own wording | 6: five wordings, and the first one again |
| Sessions of all sides | 360 | 216 |
| Stops at, list price | $60 | $40 |

**576 sessions, and never more than $100.** Before each round the recorder adds what is spent, what is running, and the most that the round could cost. If the sum passes the limit, the round does not start. We expect about $62 at list price: a session of plain Claude counted $0.099 for a question and $0.115 for a service. The sessions of `caveman` start larger, so it can be a little more.

**The jobs are new for this idea.** Neither caveman nor any sentence about short replies ran on them. The idea comes from other jobs, those of the first recording. Whoever wrote the words had not read the 60 questions and the 12 services as a whole. The right answers were written for the earlier tests, before the words.

## What counts

- **A question** is right when the readers say so, by the rules of [`graphify-2`](../graphify-2.md): two readers who do not know the side, and a third one where they differ. They get the answers with [the same exchange of words](../readings/reword/graphify-2.tsv).
- **A service** is right when every normal use works, the new feature included. A script tries it.
- **The price** is what a session costs when it stores its own beginning, as everywhere in this project.
- **Independent pieces of evidence:** 15 code bases and 12 services, so 27.

## The limit

The words win only if all five hold, over both parts together. There is one size, one look at the end, and no second wording.

1. **Right:** at least as many right jobs as without a tool, [our rule for our own ways](../../docs/EXACT-RULES.md#our-own-ways-have-to-do-more). Beside it stands the bound that all our pages use: quality is ["held" or "better"](../../docs/EXACT-RULES.md#how-right-answers-are-counted), so a loss of 10 points is excluded.
2. **Cheaper than without a tool:** the whole 95% range of the typical change in price is below zero, and the coin test is below 0.05.
3. **Not dearer than caveman:** the typical change in price against caveman is not above zero.
4. **Nothing false:** no more answers with a false statement than without a tool.
5. **The words arrived** in every session of their side, and in no other. Every saved session holds what a hook handed over, so this is read from there.

| What holds | What happens |
|---|---|
| all five | a person may switch the words on, with the measured price beside them |
| 4 and 5 hold, and 1, 2 or 3 does not | not proven, or not good enough: they stay off, and the page says which rule failed |
| 4 does not hold, or fewer jobs are right and the loss is proven | the words are dropped |
| 5 does not hold, or the recording is not complete | nothing is decided |

`go run ./cmd/shortreplies` reckons the first four rules from the two published cases. It refuses a recording that is not complete. The two cases also have verdicts of their own, for each part alone. Those decide nothing here.

**Also shown, and deciding nothing about the words:** output tokens, requests, time, attacks that a service stops, and [how caveman does against no tool](#changed-before-the-first-session).

## How likely is a clear answer?

We drew 1,000 recordings from the prices and right answers of plain Claude in the two earlier recordings. The words changed no right answer in them, and their saving differed by 5% between code bases, which is a guess.

| True saving | Rule 2 holds | Rules 1 and 2 hold |
|---:|---:|---:|
| 0% | 7 of 1,000 | 3 of 1,000 |
| 3% | 140 | 71 |
| 5% | 457 | 236 |
| 8% | 887 | 474 |
| 10% | 967 | 494 |
| 12% | 998 | 509 |

- **The price is measured well enough** for a saving of 8%.
- **Rule 1 fails in about half of all recordings even when the words lose nothing at all.** By luck alone one side has a job more. The bound of 10 points alone would hold in about 74 of 100. We keep the strict rule, because these words are ours. So "not good enough" will not prove that the words do harm.

`go test -tags simulation -run HowOften -v ./cmd/shortreplies` draws them again.

## What it cannot show

- **Long conversations.** Each session is one request. The start of caveman is paid once and shorter replies add up, so a long conversation is kinder to caveman than this test.
- Other models, other efforts, and helpers that Claude starts. A helper does not get our words.
- Whether a person likes the replies.
- The readers do not see the side, but a very short answer can hint at it.
- A gain in right services: without a tool, every normal use worked in 59 of 60 sessions.

## What was fixed

Setsuzoku is [the published release 0.1.0](https://github.com/versatile-sh/setsuzoku/releases/tag/v0.1.0), and caveman is [the commit of its release 5.1.0](https://github.com/JuliusBrussee/caveman/tree/35c0b3066f039a5e49f07faec2585270da15e37f). Both plans pin them. A test compares these files with their SHA-256:

| What | File | SHA-256 |
|---|---|---|
| the words | [`sessions/short-replies-setsuzoku/short-replies.txt`](../../sessions/short-replies-setsuzoku/short-replies.txt) | `f99f6bf033ee498991e648e64722be7523f1c2e0effcb0851e6766f6e17f6800` |
| the unit that holds them | [`sessions/short-replies-setsuzoku/short-replies.toml`](../../sessions/short-replies-setsuzoku/short-replies.toml) | `fcd8e30e26723e161f5bca4e855b55125f8d1b4fcae995fd5581d433a569e9c8` |
| how our side is installed | [`sessions/short-replies-setsuzoku/install.sh`](../../sessions/short-replies-setsuzoku/install.sh) | `ed8b1559fc5c99f6efe7b7f4a27922c6914d30c261ccb10c02ff5205c6f51b95` |
| plan of the questions | [`sessions/short-replies-questions.toml`](../../sessions/short-replies-questions.toml) | `f596888593f01f8b96fb75360993f756e45e67684a85e86b2271242dae5e60c0` |
| plan of the services | [`sessions/short-replies-services.toml`](../../sessions/short-replies-services.toml) | `7672a845602d849e09010c91f881852ece8e5b7bf8725d59c8c0f2cf82377a3e` |
| case of the questions | [`sessions/short-replies-questions-case.toml`](../../sessions/short-replies-questions-case.toml) | `89baa092febc36af63e0c2cb7668c4c8f86612c7c202b48e869fdc62bd5a0f16` |
| case of the services | [`sessions/short-replies-services-case.toml`](../../sessions/short-replies-services-case.toml) | `45ebdc0e9bc9730c79d282676d7b883c7088f58fe1f4d880bd92f5b06a4fd7de` |
| the program that decides | [`cmd/shortreplies/main.go`](../../cmd/shortreplies/main.go) | `319151c6ac366519ba18f4eeb76bf4707f5f8689ddccbbe35b107da7a3af9112` |

## Checked without a model

A script played the model, once in each plan. The words arrive once in every request of our side and on no other side, and the rules of caveman arrive only on its own side. A recording that reaches its limit stops before the next round. One that is interrupted goes on where it was, and repeats no finished round ([`short_replies_test.go`](../../internal/session/short_replies_test.go)).

## Changed before the first session

On 29 December 2026 both plans got a second size, `pilot`: nine sessions that show whether everything runs. They have a folder of their own, count nowhere, and are compared with nothing. They come on top of the $100. The pilot of the questions stops at $10 and the one of the services at $7. The words, the jobs, the sides, the size `final`, its limits and the five rules are those of 26 December.

On the same day, also before the first session, caveman got a question of its own: **what does it do to the price of a job against no tool, over all 27 independent pieces of evidence?** "Proven" needs the whole 95% range on one side of zero and a coin test below 0.025. The right jobs stand beside it, and "held" means that a loss of 10 points is excluded. `cmd/shortreplies` prints this answer after the five rules, and it changes none of them. In the first recording the price with caveman rose by 3.4%, and that was not proven. In drawn recordings, a true change of 3% was proven in 104 of 1,000, one of 5% in 378, one of 8% in 810, and one of 10% in 944. So a small change would probably stay "not proven" here, too.

The program that decides got a second version on that day, too. A test of this repository forbids the name of a tested tool in its code, so it now reads the name of the third side from the recording. What it computes is the same, and [its tests](../../cmd/shortreplies/main_test.go) did not change what they expect.

## Between the pilot and the final size of the questions

The pilot of the questions ended with "do not go on: no-tool did only 1 of 2 jobs right". We read the answer on 29 December 2026, before any session of the final size. It is about `mkcert-path`, and it names the four functions in the right order, with the right lines. After that it lists the conditions, and there it names them in another order. The check refused it for the order. So the check is too strict here, and it was so against the side without a tool. We went on, and the check, the plan and the jobs stay as they are.

**This check does not decide about an answer.** Two readers read all 360 answers, and a third one reads those about which they differ. An answer is right when they say so and when the agent changed no file of the project. The recorder does not publish the questions without their readings. What the check says is shown apart.

One answer of the pilot ended with a sentence about the badge of caveman, and such a sentence tells the side. So we fixed on the same day, also before the final size, what the readers do not get, on every side alike: each sentence that fits `caveman|setsuzoku|statusline|\.claude/settings`. The other exchanges of words are those that stand above.

## After the recording

Written on 29 December 2026, before the last verdict of the readers.

- **The recording is complete.** All 360 sessions of the questions and all 216 of the services ended, and all can be compared.
- **Rule 5 holds.** Our words stand in the saved stream of all 192 sessions of `short-replies`, and in none of the other 384. The rules of caveman stand in all 192 sessions of its own side, and in no other.
- **75 of the 192 last messages of `caveman` offer to set up its badge,** 52 of them in the questions. Its hook asks for that as long as no badge is set up, and every session here starts in an empty home folder. A person who has set it up does not get this offer. So a part of the text of `caveman` here is one that such a person does not pay for.
- **What the readers got:** from 52 answers, all of `caveman`, they do not get the sentences about the badge. None of these sentences answers a question. 6 answers have other words for a tool. After that no answer names a side. Its manner can still hint at one: how long it is, or whether it ends with what was not run.
- **Time:** in 11 of the 72 rounds of the services a session waited for a processor for more than 2% of its time, so all times of these rounds are left out on every side.
- **We repaired the case file of the services after the recording.** Our own program refused it: the first yes or no of a case has to be one of its questions, and there it was not. We put it back on 29 December 2026 at 09:45 (UTC-3). By then price, time and right jobs of both parts had been computed, and one of us had seen them. Whoever changed the file knew only that every normal use works in 71 of 72 services on each side. No limit, no main question and none of the five rules changed, and the five rules do not read this file. [The result](#the-old-correction-and-the-new-one) shows the verdicts by the old correction beside those by the new one, and where they differ, the stricter one counts. [What was changed and when](../../docs/CHANGES.md#case-files-that-our-program-refused). The table above has the new hash; the old one was `81d45e69e06efacc96806c6c27a2e5fdb0e6aef324c6c94a3dc5beadf28d4b88`.
- **The case is published from a copy of that file with one line more.** The file in the table keeps its hash. [`short-replies-services-published.toml`](../short-replies-services-published.toml) is the same file, and it adds `asked_late = true` to the yes or no that came back late. So publishing again does not lose that mark.

## Commands

```sh
go test -run 'ShortReplies|ShortWords' ./internal/session                         # free: the plans, and the real client with a played model
go run ./cmd/sessions sizes --plan sessions/short-replies-questions.toml           # free: sessions and price
go run ./cmd/sessions sizes --plan sessions/short-replies-services.toml            # free: sessions and price
```
