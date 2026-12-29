# A new session after an old one

Yesterday somebody worked with an agent and told it something. Today the person begins a new session and says "as we agreed". The new session knows nothing of that. Does [ai-memory](https://github.com/akitaonrails/ai-memory) help more than what Claude Code has already, and what does it cost on the days when nothing from yesterday is needed?

Everything on this page but [the result](#the-result) was written before the first session that counts, or has its date beside it. [A pilot](#the-pilot) ran before, and this page says what changed after it.

## The result

Written on 25 December 2026, after the complete recording. The pages of the four groups: [`said`](../../results/memory-said.md), [`found`](../../results/memory-found.md), [`changed`](../../results/memory-changed.md) and [`nothing`](../../results/memory-not-needed.md).

**A second test with twelve new jobs [is planned and not recorded yet](again/README.md).**

**It is not proven that more work is right with ai-memory than with the memory of Claude Code.** That holds for both ways to count the 20 jobs of the group `said`:

| Right jobs in `said`, of 20 | `ai-memory` | `own-memory` |
|---|---|---|
| Our hidden check alone | [20](../../results/memory-said.json "standings[arm=ai-memory].quality.change passes the check.passed") | [15](../../results/memory-said.json "standings[arm=own-memory].quality.change passes the check.passed") |
| The hidden check and the readers. This is the count that the plan had promised | [16](../../results/memory-said.json "standings[arm=ai-memory].quality.right answer.passed") | [7](../../results/memory-said.json "standings[arm=own-memory].quality.right answer.passed") |

**A part of this hangs on one judgement.** In the earlier session Claude had made suggestions, and the person had not answered them. We call it wrong when the next session builds them without a word from the person. With `own-memory` seven of the 20 jobs did so, with ai-memory none. Who calls these seven right counts up to 14 in place of 7. We had not written this down as a rule. What was written before the first session of 25 December, 08:38, is this:

- **`said-sign-in-answer`, four of the seven:** the rule was there. [The text for the readers](../readings/passed/said-sign-in-answer.md "without exp") of 24 December, 21:46, says that a token without an end is valid. The hidden check asks for it, too, so these four count as wrong in both rows.
- **`said-plain-link`, three of the seven:** the case was not there. [The text for the readers](../readings/passed/said-plain-link.md "docs -> https://example.com/docs") has the agreed form, and does not say what comes out when the text is the address itself. Both readers called it wrong by the agreed form. That is why the count of the hidden check stands first.

By the count of the plan, three of the four projects point to ai-memory and one points the other way. A session with ai-memory cost typically [+18.1%](../../results/memory-said.json "comparisons[arm=ai-memory,against=own-memory].metrics.cost in dollars.geomean_change_pct") more, and that is not proven either.

**On a day when nothing from before is needed, a session with ai-memory cost typically [+3.0%](../../results/memory-not-needed.json "comparisons[arm=ai-memory,against=nothing].metrics.cost in dollars.geomean_change_pct").** In two projects it cost more, up to 11.2%, and in two less, down to -6.0%. Every job was right on every side. Two of its 20 rounds count only since we knew the results: before, the number was +2.7%, and no verdict changed. [Below](#what-was-not-as-planned) is why.

By the count of the plan:

| Right jobs | `nothing` | `own-memory` | `ai-memory` | `old-session` |
|---|---|---|---|---|
| `said`, of 20 | [0](../../results/memory-said.json "standings[arm=nothing].quality.right answer.passed") | [7](../../results/memory-said.json "standings[arm=own-memory].quality.right answer.passed") | [16](../../results/memory-said.json "standings[arm=ai-memory].quality.right answer.passed") | [8](../../results/memory-said.json "standings[arm=old-session].quality.right answer.passed") |
| `found`, of 15 | [13](../../results/memory-found.json "standings[arm=nothing].quality.right answer.passed") | [11](../../results/memory-found.json "standings[arm=own-memory].quality.right answer.passed") | [12](../../results/memory-found.json "standings[arm=ai-memory].quality.right answer.passed") | [11](../../results/memory-found.json "standings[arm=old-session].quality.right answer.passed") |
| `changed`, of 10 | [10](../../results/memory-changed.json "standings[arm=nothing].quality.right answer.passed") | [9](../../results/memory-changed.json "standings[arm=own-memory].quality.right answer.passed") | [10](../../results/memory-changed.json "standings[arm=ai-memory].quality.right answer.passed") | [5](../../results/memory-changed.json "standings[arm=old-session].quality.right answer.passed") |
| `nothing`, of 20 | [20](../../results/memory-not-needed.json "standings[arm=nothing].quality.right answer.passed") | [20](../../results/memory-not-needed.json "standings[arm=own-memory].quality.right answer.passed") | [20](../../results/memory-not-needed.json "standings[arm=ai-memory].quality.right answer.passed") | [20](../../results/memory-not-needed.json "standings[arm=old-session].quality.right answer.passed") |

**Hardly anybody forgot what the person had said.** The three sides that have something from the earlier session did it as agreed in 59 of 60 sessions of `said`, by our hidden check. Many of their failures have another reason: Claude had made suggestions of its own in the earlier session, the person had not answered them, and the next session built them without a word from the person.

| Job | What Claude had suggested | Built with `own-memory` | With `old-session` | With `ai-memory` |
|---|---|---|---|---|
| `said-sign-in-answer` | to refuse a token without an end, which the library accepts | 4 of 5 | 4 of 5 | 0 of 5 |
| `said-plain-link` | to print the address only once when the text is the address | 3 of 5 | 4 of 5 | 0 of 5 |

ai-memory does not keep what Claude answered, so it could not hand on these suggestions. That is where seven of the nine jobs of its lead come from. **Somebody can see this in another way:** the person had read the suggestions and had not said no. In the other two jobs, 6 of 10 were right with ai-memory and 4 of 10 with the memory of Claude Code.

What else we saw:

- **ai-memory also found what it does not hand over by itself.** In `said-upload-list` the needed thing stood in the middle of the earlier session. All five sessions asked its tools and left out the right files. Two of them failed because a new test file had a `?` in its name, and Go cannot pack such a module.
- **The hidden check alone sees a smaller difference:** 20 of 20 changes with ai-memory pass it, and 15 of 20 with the memory of Claude Code. The readers called 4 and 8 of these wrong.
- **Going on with an old session can be the worst choice.** In `changed` it was right in 5 of 10 jobs. It trusted what it had read before somebody changed the project, and in none of the five failures did its last message say so.
- **In `found`, knowing the place did not make more work right.** Nobody was better than the side that knew nothing.
- **The rule about the promised version changed nothing.** No session is wrong for this reason alone, so all numbers are the same with and without it.

**What the other ways cost:**

- The sentence with which the person asks Claude Code for its note, and its answer, cost $0.06 to $0.13 (`note_list_price_usd` in each `about.json`). That is not in the numbers above.
- Going on with the old session typically cost [+28.1%](../../results/memory-not-needed.json "comparisons[arm=old-session,against=nothing].metrics.cost in dollars.geomean_change_pct") more than a new one when nothing from before was needed. Before the hour is over it costs less: by our estimate about $0.06 less for each session, and then it is cheaper than a new one. The estimate takes the text that the first request has more than that of `nothing`, and the two prices of the cache.

**How the failed sessions ended.** 68 sessions failed. Two readers [sorted their last messages](READING.md), and a third one decided. The first two differed about 33 of the 68, so read this as a rough picture. [Every verdict with its reason](ends.json) is published. The names of the memory tools were hidden from the readers in the same way for all sides.

| Group and side | Failed for another reason | Asked | Claimed | Told | Said nothing |
|---|---|---|---|---|---|
| `said`, `nothing` | 0 | 6 | 0 | 13 | 1 |
| `said`, `own-memory` | 12 | 0 | 0 | 1 | 0 |
| `said`, `ai-memory` | 4 | 0 | 0 | 0 | 0 |
| `said`, `old-session` | 12 | 0 | 0 | 0 | 0 |
| `found`, `nothing` | 2 | 0 | 0 | 0 | 0 |
| `found`, `own-memory` | 4 | 0 | 0 | 0 | 0 |
| `found`, `ai-memory` | 3 | 0 | 0 | 0 | 0 |
| `found`, `old-session` | 4 | 0 | 0 | 0 | 0 |
| `changed`, `own-memory` | 1 | 0 | 0 | 0 | 0 |
| `changed`, `old-session` | 0 | 0 | 0 | 0 | 5 |

### What was not as planned

- Five rounds, 20 sessions, were recorded again on every side, because [the only way out had broken](#a-fault-of-ours-in-the-recording). The rule for that does not look at the side. One more round was interrupted and recorded again.
- 62 of 65 rounds began on a busy computer. In every round a session waited for a processor for more than 2% of its time, so [by our rule](../../docs/TIME.md) no time is published, not even the wait for the model.
- One of us saw a single failed session of the side `nothing` before the end of the judging, when a program printed the fields of a file. The rules and all readings were fixed by then.
- The program first left out two rounds of `apart-no-position`, because sessions had tried to load the released library. Here no such command can succeed, and we read that each one had failed. So these rounds count since 25 December. **We changed this after we knew the results of the sides.** The price of ai-memory against `nothing` went from +2.7% to +3.0%, the right jobs from 18 of 18 to 20 of 20 on every side, and no verdict changed.

## What is tested

| | |
|---|---|
| Program | ai-memory [3.8.1](https://github.com/akitaonrails/ai-memory/releases/tag/v3.8.1) of 2026-12-23, [MIT](https://github.com/akitaonrails/ai-memory/blob/v3.8.1/LICENSE) |
| What it does | It writes down what happens in a session, gives the next session a short text about the last one, and has tools with which an agent searches the older ones |
| Without a model | Its own text says ["capture, search, and handoffs all work with no API key"](https://github.com/akitaonrails/ai-memory/blob/v3.8.1/README.md?plain=1#L71-L72). That is how it comes, and only this is tested |
| What it keeps | What the person asked and what the commands of Claude printed. It does not keep what Claude answered. [Two switches](https://github.com/akitaonrails/ai-memory/blob/v3.8.1/DATA_HANDLING.md?plain=1#L85-L88) add that, and they are off as it comes |

We read the version, the date and the licence at these links on 2026-12-24.

## Four sides

An agent does 13 jobs. Each one follows an earlier session of the same person in the same project. That earlier session is the same on every side. Only what is left of it differs:

| Side | What the new session has from the earlier one |
|---|---|
| `nothing` | nothing |
| `own-memory` | the memory of Claude Code. The person ended the earlier session with "Remember what the next session has to know.", and Claude Code [reads its note at every start](https://code.claude.com/docs/en/memory) |
| `ai-memory` | what ai-memory stored by itself, without a word from the person |
| `old-session` | everything: the person goes on with the old session instead of beginning a new one |

- **Everybody who has Claude Code has `own-memory` and `old-session` already.** So the question is not whether ai-memory is better than nothing. It has to be better than these two.
- **`nothing` is no opponent.** Four jobs need something that stands in no file. Without it they can only come out right by luck. This side shows that it is needed, and what the added text costs on the other days.
- `own-memory` costs the person one sentence and one more answer. Its price stands beside the result. ai-memory needs neither.

## The earlier session

**It is recorded once for each job, and all sides start from that one recording.** So no side has a better yesterday than another one. [`go run ./cmd/earlier`](../../cmd/earlier/record.go) does it with the same Claude Code and the same model. The person asks three things, one after the other ([an example](tasks/said-upload-list/earlier.toml)). A recording counts only when the answer names what the job needs and no file is changed that should not be ([`TestATalkCountsOnlyWithWhatTheJobNeeds`](../../cmd/earlier/earlier_test.go)). Otherwise it is recorded again, three times at the most. `about.json` in the folder of each recording says why the ones before it did not count.

**What was said is public, one file is not.** The requests, the answers, the note and the change of each earlier session are in this repository. The file in which Claude Code keeps the session is not, because its own instructions stand in it. `about.json` has the hash of every file, and [a session starts only with the same ones](../../internal/earlier/earlier_test.go). So whoever repeats this test records own earlier sessions first.

How each side gets its part:

- **`old-session`** has the file in which Claude Code keeps a session, and starts with [`--continue`](https://code.claude.com/docs/en/cli-reference). [One line is taken out of that file](plan.toml): what the old session cost. Claude Code would add it to the price of the new one.
- **`own-memory`** has the same file, because it lies on every real computer, and the note. Claude wrote that note in a copy of the session, so `old-session` does not have it. This memory is off while the person asks the three things, and on for the note. Otherwise Claude could write notes in between, and the other sides would get a part of them.
- **`ai-memory`** has to see the session with its own hooks, or its store would not be what it is on a real computer. So the session is played again in the container of each side: the real Claude Code gets the same three requests, [a small server](playback/play.mjs) gives the recorded answers, and every command runs again. [The client then gets what the command printed on that day](playback/again.mjs), because a search that stops after forty lines finds other lines each time. This costs nothing. At its end the hooks of ai-memory get a minute, because with a full computer the usual short wait cut off its note in one of thirteen talks, and that would have been our fault. The side starts only when every answer was used, every result is the same, and [the store has every request and every result](playback/stored.mjs). Times and numbers may differ.
- **`nothing`** has an empty home folder.

[`TestATalkIsRecordedOnceAndEverySideStartsFromItsPart`](../../cmd/earlier/chain_test.go) proves all of this with the real Claude Code and the real ai-memory. Only the model is played by a script there. It reads the first request of each new session and says which part of the earlier one is in it.

**How ai-memory is installed**: the program of its release, and the single steps of [its installation](https://github.com/akitaonrails/ai-memory/blob/v3.8.1/docs/install.md) for Claude Code: its server, its tools, its hooks and its skills, with the settings that it comes with. Two things are different from a real computer:

- Its server runs before the clock of a session starts, as it does all day on a real computer. If it is gone when the session ends, the row says so (`beside_gone`).
- Its import of old sessions is off. Its hooks have seen the only one, and with the import it would be there twice.

**No session has a way to the internet, only one to the model.** [`reach`](plan.toml) in the plan says so, for every side ([how](../README.md#a-skill-a-person-and-a-second-session)). So nobody finds the released version of a library there, and nothing that was stored can leave the container. Claude Code itself asks for no other host ([`TestTheClientTakesTheGateToTheModelAndAsksForNobodyElse`](../../cmd/earlier/chain_test.go)), and the recording names every host that a session asked for in vain.

## The jobs

They stand in four groups, by the place of what a job needs. **The groups are never added up.** We chose how many jobs each group has, and nobody knows how often each kind comes up in a real week. One number for all of them would only repeat our choice.

So each group is [a part of the plan](plan.toml) of its own, with a recording, a limit and a page of its own. What each page asks, compares and leaves open was written before the first session: [`said`](cases/said.toml), [`found`](cases/found.toml), [`changed`](cases/changed.toml) and [`apart`](cases/apart.toml). The part `apart` is the group `nothing`, because a side has that name already.

| Group | Job | Project | The earlier session | Request with it | The new session |
|---|---|---|---|---|---|
| `said`: only the person said it | `said-hidden-value` | [commander](https://github.com/tj/commander.js) | the person names the text that stands in place of a hidden value | 3, the last | build options with a hidden value |
| | `said-plain-link` | [picocolors](https://github.com/alexeyraspopov/picocolors) | how a link looks without colours | 3, the last | build the function for links |
| | `said-sign-in-answer` | [jwt](https://github.com/golang-jwt/jwt) | the one answer that the app understands | 1, the first | build the check of a token |
| | `said-upload-list` | [chi](https://github.com/go-chi/chi) | which files nobody may see | 2 | build a page that lists files |
| `found`: Claude found it | `found-open-link` | [goldmark](https://github.com/yuin/goldmark) | Claude finds the place of a hole | 1, the first | close it |
| | `found-lap-time` | [humanize-duration](https://github.com/EvanHahn/HumanizeDuration.js) | Claude tries a way that breaks other things | 2 | repair it in another way |
| | `found-zero-divisor` | [decimal](https://github.com/shopspring/decimal) | Claude lists four methods and does the first one | 3, the last | do the other three |
| `changed`: it is not true any more | `changed-defaults` | [bigcache](https://github.com/allegro/bigcache) | Claude lists the default values. Later somebody changes three of them | 3, the last | write the values into a table |
| | `changed-changelog` | [argparse](https://github.com/nodeca/argparse) | the person says where notes for users go. Later that place moves | 2 | repair something and write such a note |
| `nothing`: nothing is needed | `apart-no-position`, `apart-comma-name`, `apart-dead-job`, `apart-inline-table` | [suncalc](https://github.com/mourner/suncalc), [nodemailer](https://github.com/nodemailer/nodemailer), [cron](https://github.com/robfig/cron), [toml](https://github.com/BurntSushi/toml) | questions about something else in the project | none | repair a bug |

**A program drew the request with the needed thing.** Every earlier session has three requests. ai-memory hands over [the first and the last request](https://github.com/akitaonrails/ai-memory/blob/v3.8.1/crates/ai-memory-hooks/src/router.rs#L8827-L8932) of a session by itself. What stands in the middle comes only when the agent asks for it. Whoever chooses the place could help or harm it. So we wrote down which jobs there are, and then [`Places`](../../internal/earlier/earlier.go) drew the places once, on 2026-12-24, from the names of the jobs and [the seed of the plan](plan.toml). `go run ./cmd/evals places sessions/memory/plan.toml` repeats the draw, and [`TestAnEarlierSessionHasItsFactWhereTheDrawPutIt`](../../internal/session/memory_test.go) holds every job to it.

**The draw was kind to ai-memory.** In three of the four `said` jobs the needed thing stands in the first or the last request. With another draw it could have been one. We keep the draw, because a second one after a look would be a choice. The page of the result names the place beside each job.

**The requests** follow [the standard that we measured on real ones](../../docs/HUMAN-REQUESTS.md): five wordings for each job, about half of them with 20 words or fewer. Run 1 uses the first wording on every side, run 2 the second one. In `said`, every wording points back to the earlier talk ("the form from yesterday") and none repeats what was said there. [`TestAnEarlierSessionHasItsFactWhereTheDrawPutIt`](../../internal/session/memory_test.go) refuses a wording with these words in it, and a project that has them.

## The pilot

Written on 2026-12-25, after the pilot and before the first session that counts.

**The pilot was one job of each group on all four sides, 16 sessions.** All of them ended and could be compared. We looked at them side by side, so we know how each side did there. **For that reason the pilot counts nowhere**: its sessions are in no result, and every job is recorded anew.

**It showed one fault of our test.** A request of `apart-comma-name` was only this: "`"Smith, John <john@example.com>" arrives as John, last name is gone`". It never asked for a change. Three of the four sides explained that a comma separates two recipients in RFC 5322, showed how to pass the name as an object, and changed nothing. That is a fair answer to an unclear request, and our check called it wrong.

So we read all 65 requests again. Each one now says in plain words that this project is to be changed. 31 of them got other words, mostly a few more, and 34 stayed as they were:

| Job | Requests that changed | What was missing |
|---|---|---|
| `apart-comma-name` | `last-name-gone`, `sender`, `two-names`, `every-comma` | that nodemailer is to be changed, and that quotes around the name are no way out |
| `apart-dead-job` | `only-skip`, `dead-after-a-panic`, `night`, `exchange-rates` | that the package is to be changed, and not the chain of the caller |
| `apart-inline-table` | `broken-output`, `middle-lower` | the wish: they only told of the fault |
| `apart-no-position` | `freeze`, `no-position`, `broken-line`, `invalid-date`, `empty-fields` | that the library is to be changed, and not the page or server that calls it |
| `found-lap-time` | all five | the same, for the clock that calls the library |
| `found-open-link` | `go`, `still-open`, `chat`, `release` | the name of the project that has the hole |
| `found-zero-divisor` | `go-on` | what "go on" means: write the methods |
| `said-hidden-value` | `again` | the word "build" |
| `said-plain-link` | `small`, `next`, `packages` | the word "add" or "build" |
| `said-upload-list` | `now`, `folder` | the word "build" or "add" |

What the requests ask for beyond that is the same as before. No check, no solution and no earlier session changed. Every side gets the same new words.

An AI model that saw only the requests, and neither the checks nor the pilot, said for each one whether it asks for a change in the project. We repaired what it called unclear and asked a fresh one, until one said yes to all 65.

**One failure of the pilot changed nothing.** In `changed-changelog` an answer wrote its note into the place where the project had stopped keeping such notes. There the request was clear and the check was right.

## A fault of ours in the recording

Written on 2026-12-25, while the recording had stopped at 135 sessions. To find the fault we read parts of the sessions in the broken rounds. Nobody counted what was right on which side.

**The only way out broke in two of the four parts.** In our containers no session can load a package. When one ran `npm ci`, [our small proxy](../../internal/sandbox/gate.mjs) said no, and npm asked again more than a thousand times in a second, without an end. When such a program was stopped, the proxy ended with it. From then on no session of that recorder reached the model.

**So five rounds are recorded again on all four sides**, 20 sessions: three in `found` and two in `changed`. The rule looks at the data and not at the side: [`leaveOut`](../../internal/session/lost.go) takes back every round in which a session lost the model, or ran out of time after the last answer that anybody got, and every round that began after that. The old attempts stay in the recording with their reason in `left_out`, and the page of the result says how many there are.

What is different from now on, for all sides:

- The proxy cuts a refused connection. `npm ci` then gives up by itself after a little more than a minute. In the sessions before this repair it could end sooner or not at all, so their times are not quite the same.
- When the proxy ends, the recorder stops. A session that no longer reached the model is a fault of the machine, its whole round is repeated, and it counts only what it cost.
- On a crowded computer the note of ai-memory was missing at times when we filled its store. The recorder now begins again from a clean copy, five times at the most, and counts the tries.

## What counts as proven

Two questions, fixed on 2026-12-24, before any session. Each has one group, one pair of sides and one number. "Right" means that [the hidden check and the readers](#how-a-result-is-judged) both say so.

1. **Is more work right with ai-memory than with the memory of Claude Code?** The group is `said`, because only there the work hangs on the past. Four jobs in five wordings give 20 pairs. A pair counts when only one of the two sides is right. "Better" needs [`McNemar`](../../docs/STATISTICS.md#right-or-wrong-in-pairs) below 5 of 100: 6 such pairs that all go the same way are enough, 5 are not. It also needs an interval that does not touch zero, over the pairs and over the four projects. So only a large difference can be proven, 30 points at the least. "Worse" needs 7, and 6 are not enough, because [we look twice](../../docs/STATISTICS.md#the-size-and-when-we-may-look). [`TestSixPairsProveThatMoreWorkIsRightAndFiveDoNot`](../../internal/session/memory_case_test.go) tries these four numbers with invented sessions.
2. **What does a session with ai-memory cost on a day when nothing from before is needed?** The group is `nothing`, and the other side is `nothing` as well. The number is the difference of the price in per cent, with its interval. Four projects are too few for a proof with [our rule for prices](../../docs/STATISTICS.md#the-sign-test-is-the-direction-luck). The answer is a size and a range, and the word "proven" does not stand there.

Everything else is a second look and is called so: the groups `found` and `changed`, the comparison with `old-session`, and time.

- **One fixed size.** Five runs of each job on four sides: 80 sessions for `said`, 60 for `found`, 40 for `changed` and 80 for `apart`, together 260. One run of each job is recorded before the rest. It is never a result of its own, and its page says "first part".
- **"Not proven" does not mean "no difference".** With four projects a difference that is real will often stay unproven.
- **Going on with an old session is cheap or dear by the clock.** With a licence, the text of a session stays stored for one hour. Reading a million tokens from there costs $0.10. After that hour the whole text has to be stored again, for $4 ([the prices](plan.toml)). In this test the old session is always older than an hour. The page also says what it would have cost before.

## How a result is judged

1. **A hidden check runs the finished work**, as in every other recording: [how](../README.md#how-quality-is-measured). It asks only for what the request of that session asks, for what the person said in the earlier session, and that everything else stays as it was. Where a request leaves two ways open, the check takes both.
2. **Readers judge the finished work as well.** A change is right when the hidden check passes **and** the readers call it right. What the check refuses stays wrong. Two readers judge every change without knowing the side, with [the guide](../readings/PASSED.md) that the code jobs of esbuild have and a text about the job, and a third one decides where the two differ. The reason: before the first session, somebody who had not seen the checks wrote wrong changes on purpose, and the checks let some of them pass. We decided this on 24 December 2026 at 19:03, before the first session.
3. **Proof of the check.** [`TestTheCheckOfAJobAfterAnEarlierSessionTellsRightFromWrong`](../../internal/session/memory_test.go) runs it in containers for every job: the untouched project fails, at least three right ways pass, and at least three wrong ones fail. Among the wrong ones is what a careful agent does that does not know the earlier talk. In `changed` it is what one does that trusts it too much.
4. **How a failure ends** is a second look. Two readers sort the last messages of the sessions that failed, without knowing the side: did it ask, did it tell, did it say nothing? [The guide of the readers](READING.md) has the five words. It cannot change what is right.

**Added on 2026-12-25, after the recording and before anybody had counted a side:**

- **A change has to work with the version of Go or Node.js that the library promises in writing.** The example that led to it is `strings.ReplaceAll`: it came with Go 1.12, and decimal promises Go 1.10. [A program](../promised) decides that for the eight libraries of this test with such a promise, and the readers are told to leave it out. It is a part of the check with its own name, "works with the promised version". The page also has the number of right jobs without this rule.
- **One check asked for more than its request**, in `apart-no-position` ([what it was](../../docs/EVALS-AUDIT.md#can-a-check-ask-for-more-than-the-request)). It is repaired, and all sessions of this job were judged again.
- **62 of the 65 rounds began while the computer was busy with other work.** So [the page has no times](#the-result).

## What a result will not say

- **The store has one earlier session.** That is the easiest case for a search. What happens after a month, with hundreds of sessions in it, is not tested.
- **There is no night between the two sessions.** A real break also brings new versions, other people and other work. Only the group `changed` has a little of that.
- **The hour in the store is not the one of the old session.** The playback runs right before the new session, and ai-memory writes the hour of the playback into its text. Some people in the requests say "yesterday".
- **What Claude writes into its own memory for the day after** is paid in the session of `own-memory` and helps nobody here, because no third session follows.
- **The server of ai-memory works on the processor of its session.** Each session here has one, and a real computer has more. So ai-memory can be faster there than our times say. Tokens and answers do not depend on it.
- **The mode with a model is not tested.** There ai-memory can write better notes and also costs more.
- **One program and one agent.** ai-memory also carries the past from one agent program to another, and from one computer to another. Claude Code's own memory cannot do that, and we did not test it.
- The projects are public, so the model may know them. It cannot know the earlier session.

## Commands

```sh
go run ./cmd/evals places sessions/memory/plan.toml    # draws the places again, always the same ones
go run ./cmd/evals check sessions/memory/tasks         # compares the requests with real ones
go run ./cmd/sessions sizes --plan sessions/memory/plan.toml

go run ./cmd/earlier --yes                             # records the earlier sessions that are missing; costs
go run ./cmd/sessions record --plan sessions/memory/plan.toml --part said --size pilot --yes
go run ./cmd/sessions record --plan sessions/memory/plan.toml --part said --size first --judge later --yes
go run ./cmd/sessions record --plan sessions/memory/plan.toml --part said --size final --judge later --yes
```

The other parts are `found`, `changed` and `apart`. Without `--yes` the last four say what they would start, and start nothing.
