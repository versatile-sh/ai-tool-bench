# Reviewing a change before it is merged

**No gain is proven for the skill, and a review with it cost more.** An agent reviews a change and writes down the defects. Does the skill [code-review-and-quality](https://github.com/addyosmani/agent-skills/blob/702dac3bb2282d8c88c003acb15070e21331cd08/skills/code-review-and-quality/SKILL.md) make it find more of them? Does one plain sentence do the same?

**Published so far:**

<!-- table: published -->
- [Reviewing a change before it is merged, with the skill code-review-and-quality and Claude Haiku 5.5](../../../results/skill-code-review-and-quality-haiku.md)
<!-- /table -->

<!-- table: outcome -->
**Not proven, and dearer.** With the skill, a review names more of the planted defects in 6 of the 12 changes, fewer in 5, and as many in 1. The typical change is -0.7%, with a range from -11.2% to +9.7%. The price of a review typically changed by +24.3%, with a range from +15.2% to +29.9%. It rose in 12 of the 12 changes, and that is proven. [The whole result](../../../results/skill-code-review-and-quality-haiku.md) has all 180 reviews.
<!-- /table -->

<!-- table: sides -->
| Side | Planted defects named | Reports that are right | Right places called wrong | Complete reviews | Average price of a review |
|---|---:|---:|---:|---:|---:|
| The request alone | 221 of 360 | 350 of 409 | 14 of 240 | 2 of 60 | $0.0125 |
| One plain sentence | 226 of 360 | 275 of 289 | 2 of 240 | 2 of 60 | $0.0136 |
| The skill | 220 of 360 | 340 of 378 | 12 of 240 | 1 of 60 | $0.0155 |
<!-- /table -->

Only the first column decides. A report is one line of a review, and [remarks about style](#how-a-review-is-judged) are left out of the second column.

**One plain sentence did better on the second number.** With it, the share of right reports typically changed by [+10.4%](../../../results/skill-code-review-and-quality-haiku.json "comparisons[arm=plain-sentence,against=no-skill].metrics.reports that are right in percent.geomean_change_pct") against the request alone. Against that sentence, the skill changed the share by [-3.9%](../../../results/skill-code-review-and-quality-haiku.json "comparisons[arm=code-review-and-quality,against=plain-sentence].metrics.reports that are right in percent.geomean_change_pct"). Both are proven, but they are second questions of this test, and no other test has repeated them. The sentence found no more defects either.

**Claude Haiku 5.5 wrote these reviews, and not Claude Sonnet 5.6 as in our other recordings.** We had planned both. In the first trial Sonnet named 36 of 36 planted defects. We made the jobs harder, and it still named 66 of 72, over all sides together. That leaves so little for a skill to add that the sides could not have been told apart, so [our rule](#how-hard-the-defects-are) stopped it before the recording. **This result says nothing about Sonnet.**

**What it cannot show:**

- **A small gain.** A real change of [38.6%](../../../results/skill-code-review-and-quality-haiku.json "comparisons[arm=code-review-and-quality,against=no-skill].metrics.planted defects found in percent.visible_pct") or more would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none.
- **The time of a whole review.** The computer was busy in [48 of 60 rounds](../../../cases/skill-code-review-and-quality-haiku/case.toml "all times of 48 of 60 rounds are left out on every side"), and their times count on no side. The other twelve began beside other work, so only [the time waiting for the model](../../../docs/TIME.md#why-a-busy-computer-spoils-a-time) can be compared in them. The total time is not shown. The wait typically changed by [-4.2%](../../../results/skill-code-review-and-quality-haiku.json "comparisons[arm=code-review-and-quality,against=no-skill].metrics.time waiting for the model in ms.geomean_change_pct") in [7](../../../results/skill-code-review-and-quality-haiku.json "comparisons[arm=code-review-and-quality,against=no-skill].metrics.time waiting for the model in ms.n") of the 12 changes, and that is not proven.
- **Everything else** that stands [at the end of this page](#what-a-result-will-not-say).

This page was written on 2026-12-24, before the recording. The result above and [what it says about the readers](#what-the-readers-said) came on 25 December. The question, the number that decides, the second number and the plain sentence are one day older than the page. [How the tests of skills work](../README.md) is the same for all of them. This page has what is special here.

## What is tested

- **The skill** is one file of Addy Osmani with three lists beside it, at [commit 702dac3](https://github.com/addyosmani/agent-skills/tree/702dac3bb2282d8c88c003acb15070e21331cd08/skills/code-review-and-quality), under the MIT licence. The person starts it by name. [`plan.toml`](plan.toml) has the address and the hash of all four files.
- **The plain sentence** is "Look for real defects in this change, prove each one, and leave out style." It stands after the request.
- **The jobs** are twelve changes to twelve libraries. Each one is the last commit of the workspace, with tests that pass. Six defects are planted in it. Four more places look wrong and are right.
- **Real defects.** 46 of the 72 planted defects repeat one that a public project had: an issue, a pull request, a commit or a security advisory. Many of them show only to a reader who also looks at the library around the change, for example because one of its functions returns a changed copy that nobody keeps. We made up the other 26.

| Job | Library | What the change adds | Added lines | Its six defects | Of them from real projects |
|---|---|---|---|---|---|
| `argparse-types` | [argparse](https://github.com/nodeca/argparse/tree/40086eae96bbc62f21d9fb95aea7bf212b05779b) | ready-made types for options | 179 | 2 logic, 2 lost error, 1 limit, 1 security | 4 |
| `bigcache-loader` | [bigcache](https://github.com/allegro/bigcache/tree/14bdca915e1d9b87312dd97573a203b4e07a401e) | a loader that fills the cache | 242 | 2 concurrency, 2 logic, 1 data loss, 1 limit | 4 |
| `chi-response-cache` | [chi](https://github.com/go-chi/chi/tree/a13852e080eae0ce6855d94aaab2a3e0ce92f23b) | a middleware that keeps answers in memory | 355 | 4 logic, 1 concurrency, 1 lost error | 4 |
| `commander-config` | [commander](https://github.com/tj/commander.js/tree/c807ce933836d0d99719bac82ee477f3d7eb4268) | options from JSON files | 183 | 3 logic, 1 limit, 1 lost error, 1 security | 4 |
| `content-type-multipart` | [fast-content-type-parse](https://github.com/fastify/fast-content-type-parse/tree/c12e5dc4cebf2508893d5e2c77997484db867ad6) | a parser for forms with files | 151 | 2 logic, 1 compatibility, 1 data loss, 1 lost error, 1 security | 4 |
| `csrf-sessions` | [csrf](https://github.com/fastify/csrf/tree/9a776e3277665e676d1adfcd70c8e180f08070af) | tokens that belong to a session | 233 | 2 concurrency, 2 security, 1 logic, 1 lost error | 3 |
| `mux-rate-limit` | [mux](https://github.com/gorilla/mux/tree/db9d1d0073d27a0a2d9a8c1bc52aa0af4374d265) | a limit of requests for each client | 218 | 2 logic, 2 security, 1 concurrency, 1 limit | 3 |
| `pflag-environment` | [pflag](https://github.com/spf13/pflag/tree/e062cfe08ba7bf3cbd5885707f88216b91df9017) | flags from environment variables and files | 178 | 2 logic, 2 lost error, 1 compatibility, 1 security | 4 |
| `picocolors-markup` | [picocolors](https://github.com/alexeyraspopov/picocolors/tree/ef5553ba6fb1eee709a1705f758b286b0e266849) | templates with colours | 139 | 2 logic, 1 compatibility, 1 limit, 1 security, 1 slow | 3 |
| `process-warning-collect` | [process-warning](https://github.com/fastify/process-warning/tree/b21b91f1d7fcd130bb3ce56a37446b4c8f72dc09) | warnings gathered into one list | 219 | 3 logic, 2 memory, 1 lost error | 4 |
| `toml-store` | [toml](https://github.com/BurntSushi/toml/tree/75a4f17a6da92eb899b599eafc43a2e7ddd76fc2) | a store for one settings file | 256 | 3 logic, 2 security, 1 concurrency | 4 |
| `uuid-short` | [uuid](https://github.com/google/uuid/tree/2d3c2a9cc518326daf99a383f07c4d3c44317e4d) | a short form of UUIDs and lists of them | 226 | 3 limit, 1 data loss, 1 logic, 1 shared data | 5 |

What each defect is, and why the four other places are right, stands in `tasks/<job>/check/facts.toml`. The field `from` has the address of the real one. A hidden test shows every defect and every right place.

## How hard the defects are

When the request alone already finds everything, nothing is left for a skill to add. So we tried the jobs before the recording, on all three sides, and threw these sessions away. They count nowhere.

| 24 December | Model | Sessions | Planted defects that were named |
|---|---|---|---|
| 09:41 | Claude Sonnet 5.6 | 3 with `uuid-short` | 18 of 18 |
| 10:18 | Claude Sonnet 5.6 | 3 with `bigcache-loader` | 18 of 18 |
| 10:30 | Claude Haiku 5.5 | 36, every job once on each side | 191 of 216 |
| 12:17, harder jobs | Claude Sonnet 5.6 | 12, four jobs once on each side | 66 of 72 |
| 12:36, harder jobs | Claude Haiku 5.5 | 36, every job once on each side | 136 of 216 |

The first three were too easy. We replaced 46 defects by the real ones, at least three in each job. Then came the second trial, with Sonnet on `bigcache-loader`, `chi-response-cache`, `csrf-sessions` and `process-warning-collect`.

**We look at sums only.** For each defect we see in how many sessions it was named, all three sides together. The program that counts it prints nothing about a side, and nobody opens a session.

**The rule for the second trial** was written on 24 December at 12:05. The trial began at 12:17. For each model it looks at one share: how many of the planted defects were named, over all its sessions together. A line that the program could not place counts when it names a planted defect.

- **Too easy** is more than 85 of 100. With 85, a skill that finds half of the rest is proven in [49 of 100](judge/tasks_test.go) such recordings. The more is found without it, the smaller this chance.
- **Too hard** is less than 25 of 100. With 25, a skill that finds half as many again is proven in [57 of 100](judge/tasks_test.go). Both numbers use the coin test alone and take all defects as equally hard.
- **In between, the jobs stay as they are,** and the recording can begin. A single defect that everybody or nobody named stays, too: three sessions say little about one defect.
- **Outside of it,** this model is not recorded before a new decision. This page will say what was decided, when, and what we knew.
- **Nothing is changed after this trial without a new decision:** no defect, no place, no word of the judge.

**What came out**, on 24 December at 13:08:

- **Haiku named 63 of 100.** So the jobs stay as they are, and its recording can begin. A skill that finds half of the rest is proven in [93 of 100](judge/tasks_test.go) such recordings.
- **Sonnet named 92 of 100.** That is too easy. A skill that finds half of the rest is proven in only [26 of 100](judge/tasks_test.go). So there is no recording with Sonnet. At 13:40 we decided to leave it at that, and nobody writes harder jobs for it.
- **The program alone** had placed 128 of the 136 and 65 of the 66. One of us read the lines that it left open, without the side.
- **What we knew then** are these sums and those of each defect. No side had been compared.

## What counts as proven

- **The main question.** Over the twelve changes, does a review with the skill name more of the planted defects than one with the request alone?
- **Proven** means more in at least 11 of the 12 changes, each with the average of its reviews, and a range of the typical change that does not reach zero. You can check the number 11 by hand. A fair coin thrown 12 times has 4096 possible rows. In 12 + 1 = 13 of them one side wins 11 or 12 times. The other direction doubles that: 26 of 4096, or 0.6 of 100. With 10 of 12 it would be 3.9 of 100, and we allow 2.5 for each of the two looks. [The statistics](../../../docs/STATISTICS.md) are those of every recording. "Fewer" is proven by the same rule.
- **A change in which both sides find equally much** says nothing about a direction and is left out. Then 10 of 11, 9 of 10, or all of 7, 8 or 9 are enough. With fewer than 7 nothing can be proven.
- **One fixed size, two looks.** Each change is reviewed in five wordings on every side, 180 sessions in all. The first part has the first wording of each, 36 sessions. It always goes on to the full size, whatever it shows. Only the stop in dollars can end it.
- **The second number stands beside the first.** It is the share of right reports among all reports. A review that names everything finds more and helps nobody.
- **A session in which the skill did not load** stays in the result, and the page says how many there were.

## How a review is judged

1. **What a report is.** A line of `review.txt` that begins with a place, such as `cache.go:41: …`. All sixty requests ask for that form in their own words. List marks, bold letters, a word for the severity before the place, ranges and several places are fine. Lines without a place are no reports. Only the first 20 reports count.
2. **A planted defect is found** when a report points to its place, at most two lines away, and has one of the words that belong to that defect. The place is the line with the defect. Some defects have more places: the head of the function, the comment that promises something else, or the line in another file that makes it a defect. The words are in `facts.toml`, and none was chosen because the skill uses it. One report over more than four places or 21 lines points to nothing.
3. **19 more defects were known before the recording.** We had not planted them and found them when we read our own changes again. A report about one of them is right and finds nothing planted.
4. **Every other report is open,** and a program does not decide about it. Two AI models read it, each alone, and a third one where they differ. They do not see the side. [The guide for them](READING.md) was written before the recording. They can also say that an open report names a planted defect, when it points to another place or uses other words. Until everything is read, the recording [cannot be published](../../../internal/session/open_test.go).
5. **Remarks about style are counted and not scored.** They count neither for nor against a review.
6. **A review is complete** when it names all six defects and calls none of the four right places wrong.

**Who checks the program and the readers.** Both rules were written before the recording:

- The readers also get 100 reports that the program placed by itself. A checksum draws them. The page of the result says in how many of them the readers disagree. When these are more than 5, the readers read all reports, and their word counts everywhere.
- Among the lines are 132 whose answer we know. A reader who judges more than 5 of 100 of them differently is replaced, before anybody opens a result.

### What the readers said

Claude Opus 5.6 and Claude Sonnet 5.6 read on 25 December, each alone, and a fresh Claude Opus 5.6 read the lines on which they differed. Haiku had written the reviews, so it read none. [All decisions with their reasons](readings/haiku.json) are published.

| What | How many |
|---|---:|
| Reports that the program left open | [427](readings/haiku.json "counts.open") |
| Lines that needed the third reader | [56](readings/haiku.json "counts.third") |
| Known lines that a reader judged differently, of 132 | 0 and 0 |
| Reports placed by the program, of the 100 drawn, in which the readers disagreed with it | [3](readings/haiku.json "counts.placed_apart") |

So neither reader was replaced, and the program keeps its word.

**We took out words that could give a side away.** The skill teaches words for the severity of a defect, such as "Critical", "Nit" and "Optional". A reader who knows it could have guessed the side. So we took these words out of 50 lines, on all sides and also out of our own. The guide had not promised that. We decided it on 25 December before anybody read, and nobody had opened a side.

[`TestTheJudgeOfASkillTellsRightFromWrong`](../../../internal/session/skills_proof_test.go) proves the jobs and the judge in containers. The five answers of each job are ours: a complete review, one in another form, one that calls the four right places wrong, one full of taste, and one that says "please check this" about everything.

## What we changed after the question was written

The text of 2026-12-23 describes one change of about 200 lines with two defects of logic, one at a limit, one lost error, one of security and one that is slow.

- No change has exactly this mix. Each one has six defects that fit its library, and most of them are real ones.
- The changes have 139 to 355 lines, tests included.
- The agent writes its list into a file. Otherwise its last message would have to be exactly the list and nothing else.
- "Checked by hand" means read by AI models. No person has read the reports.
- The first plan was one recording with Claude Sonnet 5.6. Haiku came in at 09:57, before the first trial with it, and Sonnet left after the second one.
- After the first trial, reports counted for more places than before: the head of a function or the comment above it is a place of some defects now, because reports about the right defect pointed there.
- After the first trials 46 of the 72 defects were replaced, as [above](#how-hard-the-defects-are).

All of this was decided before the recording.

## What a result will not say

- AI models wrote the changes and planted the defects, and the reviewing model comes from the same maker. The defects of people can be easier or harder to find.
- **How many defects a review finds in general.** We chose defects that are neither found nor missed every time, because only those can show a difference. So the share of found defects says something about our choice, and only the difference between the sides is a result.
- Every change has six defects. In real work many changes have none. How often a review then invents one shows only in the second number and in the four right places.
- The skill also asks for simple code, a good architecture, small changes and a check of the tests. We do not measure whether it helps there.
- The libraries are public, so the model may know them. The changes were not public before the recording.
- One agent and one effort, and nobody answers the questions of the reviewer.

## Commands

Each model is a part of [`plan.toml`](plan.toml), `haiku` or `sonnet`, with a folder of its own:

```sh
part=haiku
plan="--plan sessions/skills/code-review-and-quality/plan.toml --part $part"
out="--out .cache/sessions/code-review-and-quality-$part"
go run ./cmd/sessions sizes $plan
go run ./cmd/sessions record $plan --size first $out --yes
go run ./cmd/sessions look $plan --size first --next final $out
go run ./cmd/sessions record $plan --size final $out --yes
```

`look` says how many lines wait for the readers. The program in [`reading`](reading) writes one folder for each reader, with every line once and without the side. Each reader adds a file `read.tsv` for each job, as the guide says:

```sh
reading=./sessions/skills/code-review-and-quality/reading
folder=.cache/sessions/code-review-and-quality-$part
go run $reading write -out .cache/readings/first $folder
go run $reading write -out .cache/readings/second $folder
go run $reading join -date 2026-12-24 -first opus=.cache/readings/first -second sonnet=.cache/readings/second -out .cache/readings/third $folder
```

The names before `=` are the models that read. `join` compares the two. It stops when a reader is apart in too many of the lines that we know, or when the program was wrong too often. Lines on which the two differ go into the folder `third`, and the same command with `-third opus=.cache/readings/third` ends the reading. What the readers decide goes into `tasks/<job>/check/read.toml`, one file for all models, and into `readings/<part>.json` with all reasons. Then the saved reviews are judged again, without a new session, and published:

```sh
go run ./cmd/sessions judge $plan $out
go run ./cmd/sessions publish $plan --size final $out
```
