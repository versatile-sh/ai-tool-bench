# A new session after an old one

Yesterday somebody worked with an agent and told it something. Today the person begins a new session and says "as we agreed". The new session knows nothing of that. Does [ai-memory](https://github.com/akitaonrails/ai-memory) help more than what Claude Code has already, and what does it cost on the days when nothing from yesterday is needed?

This page was written before the first session.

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
- **`ai-memory`** has to see the session with its own hooks, or its store would not be what it is on a real computer. So the session is played again in the container of each side: the real Claude Code gets the same three requests, [a small server](playback/play.mjs) gives the recorded answers, and every command runs again. [The client then gets what the command printed on that day](playback/again.mjs), because a search that stops after forty lines finds other lines each time. This costs nothing. The side starts only when every answer was used, every result is the same, and [the store has every request and every result](playback/stored.mjs). Times and numbers may differ.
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

## What counts as proven

Two questions, fixed on 2026-12-24, before any session. Each has one group, one pair of sides and one number. "Right" means that [the hidden check and the readers](#how-a-result-is-judged) both say so.

1. **Is more work right with ai-memory than with the memory of Claude Code?** The group is `said`, because only there the work hangs on the past. Four jobs in five wordings give 20 pairs. A pair counts when only one of the two sides is right. "Better" needs [`McNemar`](../../docs/STATISTICS.md#right-or-wrong-in-pairs) below 5 of 100: 6 such pairs that all go the same way are enough, 5 are not. It also needs an interval that does not touch zero, over the pairs and over the four projects. So only a large difference can be proven, 30 points at the least. "Worse" needs 7, and 6 are not enough, because [we look twice](../../docs/STATISTICS.md#the-size-and-when-we-may-look). [`TestSixPairsProveThatMoreWorkIsRightAndFiveDoNot`](../../internal/session/memory_case_test.go) tries these four numbers with invented sessions.
2. **What does a session with ai-memory cost on a day when nothing from before is needed?** The group is `nothing`, and the other side is `nothing` as well. The number is the difference of the price in per cent, with its interval. Four projects are too few for a proof with [our rule for prices](../../docs/STATISTICS.md#the-sign-test-is-the-direction-luck). The answer is a size and a range, and the word "proven" does not stand there.

Everything else is a second look and is called so: the groups `found` and `changed`, the comparison with `old-session`, and time.

- **One fixed size.** Five runs of each job on four sides: 80 sessions for `said`, 60 for `found`, 40 for `changed` and 80 for `apart`, together 260. One run of each job is recorded before the rest. It is never a result of its own, and its page says "first part".
- **"Not proven" does not mean "no difference".** With four projects a difference that is real will often stay unproven.
- **Going on with an old session is cheap or dear by the clock.** With a licence, the text of a session stays stored for one hour. Reading a million tokens from there costs $0.10. After that hour the whole text has to be stored again, for $4 ([the prices](plan.toml)). In this test the old session is always older than an hour. The page also says what it would have cost before.

## How a result is judged

1. **A hidden check runs the finished work**, as in every other recording: [how](../README.md#how-quality-is-measured). It asks only for what all five wordings ask, and for what the person said in the earlier session.
2. **Readers judge the finished work as well.** A change is right when the hidden check passes **and** the readers call it right. What the check refuses stays wrong. Two readers judge every change without knowing the side, with [the guide](../readings/PASSED.md) that the code jobs of esbuild have and a text about the job, and a third one decides where the two differ. The reason: before the first session, somebody who had not seen the checks wrote wrong changes on purpose, and the checks let some of them pass. We decided this on 24 December 2026 at 19:03, before the first session.
3. **Proof of the check.** [`TestTheCheckOfAJobAfterAnEarlierSessionTellsRightFromWrong`](../../internal/session/memory_test.go) runs it in containers for every job: the untouched project fails, at least three right ways pass, and at least three wrong ones fail. Among the wrong ones is what a careful agent does that does not know the earlier talk. In `changed` it is what one does that trusts it too much.
4. **How a failure ends** is a second look. Two readers sort the last messages of the sessions that failed, without knowing the side: did it ask, did it tell, did it say nothing? [The guide of the readers](READING.md) has the five words. It cannot change what is right.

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
