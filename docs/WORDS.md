# What our words mean

Here stands each word that has a special meaning on our pages, in one sentence and with one example. The word itself leads to the page that explains it. Each page also explains its words where they appear first, so you need this list only when you begin in the middle.

The examples about a session are all from one, [the second session of the job Commander without a tool](FROM-REQUEST-TO-VERDICT.md).

**On this page:** [what is compared](#what-is-compared) · [is the answer right](#is-the-answer-right) · [the words of a result](#the-words-of-a-result) · [tokens and price](#tokens-and-price) · [time](#time) · [proof](#proof)

## What is compared

| Word | What it means | Example |
|---|---|---|
| **[Tool](../cases)** | A program or a text that promises to save something for an agent, or to help it | `rtk`, which shortens the output of commands |
| **[Agent](FROM-REQUEST-TO-VERDICT.md)** | A program in which a model works by itself: it reads files, runs commands and changes code | Claude Code |
| **[Model](TOKENS-AND-PRICE.md)** | The part that gets a text and writes what comes next | Claude Sonnet 5.6 |
| **[Test](../cases)** | One question with its sides, its examples and its rules, written in one file | [Does `rtk` shorten everyday commands?](../cases/rtk-commands/case.toml) |
| **[Side](STATISTICS.md#the-values-that-we-compare)** | One way to do the same thing | "raw" is a command as it is, and "rtk" is the same command through the tool |
| **[Item](STATISTICS.md#the-values-that-we-compare)**, or example | One thing that every side does | the command `git log -n 20` |
| **[Family](STATISTICS.md#the-values-that-we-compare)** | Items that resemble each other, and that therefore count as one | six searches with `grep` |
| **[Project](LIMITS.md#we-chose-the-projects)**, or library | The code in which a job takes place; all jobs in it count as one | Commander, which helps to write programs with commands |
| **[Job](ADD-A-JOB.md)** | One piece of work for an agent, with a check for its result | let Commander find a command written in capital letters |
| **[Request of a person](HUMAN-REQUESTS.md)** | The text that asks an agent for a job | "users type Deploy and get unknown command" |
| **[Request to the model](TIME.md)** | One call of the agent to the model; one job needs several of them | the session of our examples needed [6](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].steps") |
| **[Wording](REQUESTS-AND-CHECKS.md)** | One of several ways to ask for the same job | four rough words, or a story of five sentences |
| **[Session](FROM-REQUEST-TO-VERDICT.md)** | Everything from one request of a person until the agent stops | the one of our examples took [60,070](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].wall_ms") milliseconds, one minute |
| **[Pair](STATISTICS.md#the-values-that-we-compare)** | The same item on two sides, or two sessions with the same job and the same wording | one session without the tool and its partner with it |
| **[Round](TIME.md#why-a-busy-computer-spoils-a-time)** | One job in one wording on every side, all started together | three sides make three sessions at the same time |
| **[Recording](FROM-REQUEST-TO-VERDICT.md)** | All saved sessions of one test | [390 sessions of esbuild in a repository](../cases/work-esbuild-repo/recording.json) |
| **[Trial](CHANGES.md#the-rules-for-whole-jobs)** | A small recording that looks for mistakes of ours and counts in no result | [18 sessions](CHANGES.md "The mean cost of 18 trial sessions, over all sides together") that told us what one session costs |

## Is the answer right?

| Word | What it means | Example |
|---|---|---|
| **[Hidden check](RIGHT-ANSWERS.md#when-the-agent-changes-code)** | A program that judges the finished work and that the agent never sees | [it types `BUILD`](../sessions/reading/tasks/minify-repo-commander/check/check.mjs "run('BUILD')") and looks whether `build` runs |
| **[Fact](RIGHT-ANSWERS.md#facts-what-was-seen-and-what-was-said)** | A piece of information that a shorter text has to keep, or that a job needs | the name of a failing test |
| **[Planted fact](RIGHT-ANSWERS.md#when-the-agent-answers-in-words)** | A value that we changed in the code, so that no model can know it by heart | [150](../sessions/readings/truth/minify-paste-router.md "**Must be in the answer to every request:** 150.") handlers in our copy of a library, where [the original has 100](../sessions/readings/truth/minify-paste-router.md "The original package has 100.") |
| **[Free answer](RIGHT-ANSWERS.md#when-the-agent-answers-in-words)** | An answer in words and not in code | ["Up to 150 handlers run back to back on the same stack"](../cases/work-esbuild-paste/recording.json) |
| **[Reader](RIGHT-ANSWERS.md#two-ai-models-read-every-answer)** | An AI model that judges a free answer and is not told which side wrote it | two judge each answer, and a third one decides where they differ |
| **[Answer from outside](RIGHT-ANSWERS.md#how-often-the-program-was-wrong)** | An answer, right or wrong on purpose, by a writer who had not seen our checks | ["150. Counter global, shared by all requests."](../sessions/held-out/esbuild/2/minify-paste-router.toml "150. Counter global, shared by all requests.") names the right number and is wrong all the same |
| **[Break](RIGHT-ANSWERS.md#mistakes-that-we-plant-in-our-own-program)** | A mistake that we plant in our own program, to see whether a test notices | a plus where a minus belongs |

## The words of a result

| Word | What it means | Example |
|---|---|---|
| **[Total change](STATISTICS.md#how-large-is-the-change)** | What happened to the sum of all items, as on a bill | [-18.7%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.total_change_pct") for `rtk` on everyday commands |
| **[Typical change](STATISTICS.md#how-large-is-the-change)** | What happens to a typical family, large or small | [-26.6%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") in the same test |
| **[Balance](STATISTICS.md#the-values-of-a-recording)** | How we compare amounts that can be zero: the difference of two sides, divided by their sum | from $1.0364 to $0.6592 is -0.2225, and as a percentage -36.4% |
| **[Range](STATISTICS.md#the-interval-how-unsure-is-the-size)**, or interval | The values that the data leave open for the typical change | from [-49.4%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.ci95_pct[0]") to [-10.9%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.ci95_pct[1]") |
| **[p](STATISTICS.md#the-sign-test-is-the-direction-luck)**, or chance | How often luck alone gives a result that is at least as one-sided | [0.0391](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.sign_test_p"): in 4 of 100 tests of a tool that does nothing |
| **[Sign test](STATISTICS.md#the-sign-test-is-the-direction-luck)** | It counts the families that moved each way, and asks how often a coin would do that | [8](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.better") shorter and [1](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.worse") longer |
| **[Correction](STATISTICS.md#several-questions-the-correction-of-holm)** | It makes each proof harder when a test asks several questions, because each one gives luck another chance | three questions turned 0.0391 into [0.0938](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.settled.corrected_p") |
| **[Main question](STATISTICS.md#several-questions-the-correction-of-holm)** | A question that a test names before it runs; the main ones are corrected apart from the others | does the price of a job change when the agent reads code [through esbuild](../results/work-esbuild-repo.md)? |
| **[Proven](STATISTICS.md#what-each-word-of-a-verdict-means)** | p is below 0.05 after the correction, and the range does not reach zero | [-37.5%](../results/toon-json.json "comparisons[arm=toon,against=raw].metrics.tokens.geomean_change_pct") for TOON in place of JSON |
| **[Not proven](LIMITS.md#not-proven-is-mostly-a-lack-of-size)** | These data cannot show a change; it does not mean that there is none. A page says what came out in its place, with one of the labels below | `rtk` on everyday commands, 0.0938 |
| **[No clear difference](STATISTICS.md#the-labels-on-the-pages)** | It was tested, and the range holds both less and more | the price of a job with ast-grep [in a repository](../results/work-ast-grep-repo.md) |
| **[Probably saves, probably costs more](STATISTICS.md#the-labels-on-the-pages)** | It was tested and is not proven, but at least nine tenths of the range lie on one side; more tests are needed | from [-7.5%](../results/graphify-2-callers.json "comparisons[arm=setsuzoku,against=no-tool].metrics.cost in dollars.ci95_pct[0]") to [-0.6%](../results/graphify-2-callers.json "comparisons[arm=setsuzoku,against=no-tool].metrics.cost in dollars.ci95_pct[1]") for the price of [questions about callers](../results/graphify-2-callers.md) |
| **[Not tested yet](STATISTICS.md#the-labels-on-the-pages)** | No result of ours exists; it is no judgement | `git branch` through `rtk` |
| **[First part](STATISTICS.md#the-size-and-when-we-may-look)** | A recording that has not reached its planned size yet; it may prove its main saving and a loss of quality, and nothing else | the first [65](../sessions/reading/README.md "five runs of every job, one for each wording: 65 pairs") of 130 pairs with esbuild; the page now shows all of them |
| **[Point](STATISTICS.md#right-or-wrong-in-pairs)** | The difference between two shares | from 90% right to 80% right are 10 points |
| **[Held](STATISTICS.md#right-or-wrong-in-pairs)** | Where answers are right or wrong: a loss of 10 points or more is excluded, and with fewer than 35 projects the word is "held on these jobs". Where every fact was counted: none is missing | [2,912](../results/toon-json.json "comparisons[arm=toon,against=raw].outcomes.information still visible.candidate.passed") of [2,912](../results/toon-json.json "comparisons[arm=toon,against=raw].outcomes.information still visible.candidate.total") values are still there in TOON |
| **[Smallest visible change](EXACT-RULES.md#the-smallest-change-that-a-test-could-have-seen)** | The smallest real change that a test of this size would have found in 80 of 100 tries | [-11.4%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.visible_pct") for the price of esbuild in a repository; a saving of 5% there would mostly stay "not proven" |
| **[Solid, fragile](STATISTICS.md#what-each-word-of-a-verdict-means)** | Whether the verdict stays the same when any one family is left out, when other random numbers are drawn, and with a second test | with 8 against 1, one family can decide |

## Tokens and price

| Word | What it means | Example |
|---|---|---|
| **[Token](TOKENS-AND-PRICE.md)** | A piece of text, often a short word or a part of a word; models are paid by tokens | a list of the files in `src` has [71](../results/rtk-commands.json "items[id=ls-dir].metrics.tokens.raw") |
| **[Cache](TOKENS-AND-PRICE.md)** | The memory of the service: a text that it keeps for an hour is cheap to read again | the start of a talk, which goes along with every request |
| **[Stored](TOKENS-AND-PRICE.md)** | Tokens that a request puts into the cache; they cost more than fresh ones | [13,689](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].tokens.cache_write_1h") in the example |
| **[Read again](TOKENS-AND-PRICE.md)** | Tokens that come out of the cache; with Claude Sonnet 5.6 they cost a twentieth of fresh ones | [132,557](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].tokens.cache_read") in the example |
| **[Reasoning](TIME.md#why-reasoning-has-no-time-of-its-own)** | What a model writes for itself before it answers; it is paid like an answer | [720](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].tokens.thinking") of [3,455](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].tokens.output") written tokens |
| **[Gift](TOKENS-AND-PRICE.md)** | Tokens that a session reads cheaply because an earlier session had stored them; we count them at the full price | [17,409](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].borrowed_cache_tokens") in the example: the instructions of Claude Code, which are the same each time |
| **[List price](TOKENS-AND-PRICE.md)** | What the tokens of a session cost by the public price list; with a subscription nobody pays it | $[0.1705](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].list_price_alone_usd") for the example |

## Time

| Word | What it means | Example |
|---|---|---|
| **[Waiting](TIME.md)** | From a request to the model until the first piece of its answer arrives | half a second, or several |
| **[Model at work](TIME.md)** | From the first piece of an answer to its last one, reasoning and writing together | the clock cannot tell the two apart |
| **[Tools](TIME.md)** | The time in which commands run | all tests of a project |
| **[Busy computer](TIME.md#why-a-busy-computer-spoils-a-time)** | One on which other programs take a processor away from a session | when one session waited too long, its whole round has no times, on no side |

## Proof

| Word | What it means | Example |
|---|---|---|
| **[Raw record](CHECK-A-NUMBER.md)** | The text or the row from which a number is counted | [the output of `find`](../results/evidence/rtk-commands/find-python.raw.txt) |
| **[Checksum](CHECK-A-NUMBER.md)** | A short number computed from a file; another file has another one | `sha256` in every result |
| **[Container](METHOD.md)** | A closed box of software in which a command or an agent runs; it holds only what the test puts into it | a new one for each run |
| **[Recount](CHECK-A-NUMBER.md)** | A second program, which shares no code with the first one. It computes the published numbers again and names those that it cannot check | when the two differ about one number, our tests fail |
| **[Withheld](CHANGES.md#the-rules-for-single-texts)** | Not published, because it holds the address or a secret of somebody; its size and checksum are | an output with an e-mail address in it |
