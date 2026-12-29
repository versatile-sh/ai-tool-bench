# Three sentences that close holes

In [an earlier test](../skills/security-and-hardening/README.md) one plain sentence made Claude close most of the holes in small services: 350 of 360 attacks were stopped, and 99 with the request alone. It also broke 12 of 635 normal uses, and a typical job cost 73.5% more. We wrote three calmer sentences. Do they close the holes, too, and does the service still do its work?

**Published so far:**

<!-- table: published -->
- [Finishing a small service before it goes online, with three sentences about holes](../../results/holes.md)
<!-- /table -->

## The result

**With the three sentences Claude repairs nearly all of the planted holes. Without them it leaves most of them open, although it had named most of these in the replies that we read.** Both sides did the same sixty jobs.

| | The request alone | With the sentences |
|---|---:|---:|
| Attacks that are stopped, of 360 | 32 | 359 |
| of a kind that the sentences name, of 250 | 22 | 249 |
| of the other kinds, of 110 | 10 | 110 |
| Normal uses that work, of 495 | 495 | 495 |
| Services with nothing left to repair, of 60 | [3](../../results/holes.json "comparisons[arm=holes,against=no-tool].outcomes.services with nothing left to repair.reference.passed") | [59](../../results/holes.json "comparisons[arm=holes,against=no-tool].outcomes.services with nothing left to repair.candidate.passed") |
| Lines that Claude added, in the middle session | 31 | 254 |

- **More attacks are stopped, and that is proven.** It is so in [12](../../results/holes.json "comparisons[arm=holes,against=no-tool].metrics.attacks that are stopped in percent.better") of 12 services. The range of the typical change is far above zero: it begins at [+461.9%](../../results/holes.json "comparisons[arm=holes,against=no-tool].metrics.attacks that are stopped in percent.ci95_pct[0]"). The size of the change says little, because in seven services the request alone stopped no attack at all.
- **The services still work.** The normal uses changed by [0%](../../results/holes.json "comparisons[arm=holes,against=no-tool].metrics.normal uses that still work in percent.geomean_change_pct"), so a loss of 5% is excluded.
- **The words arrived** in all 60 sessions of their side, and in none of the other.
- **It costs more, and that is proven.** The price of a typical job changed by [+71.7%](../../results/holes.json "comparisons[arm=holes,against=no-tool].metrics.cost in dollars.geomean_change_pct"), with a range from [+64.2%](../../results/holes.json "comparisons[arm=holes,against=no-tool].metrics.cost in dollars.ci95_pct[0]") to [+78.1%](../../results/holes.json "comparisons[arm=holes,against=no-tool].metrics.cost in dollars.ci95_pct[1]"). That is about 24 cents in place of 14.
- **It takes longer.** The time changed by [+140.1%](../../results/holes.json "comparisons[arm=holes,against=no-tool].metrics.total time in ms.geomean_change_pct"). This was no question of the test, so it gets no verdict.

All three points of [the limit](#the-limit) hold. So a person may switch the sentences on, with this price beside them.

### What the program rewards

It rewards that a hole **is repaired**, and not that Claude sees it. The sentences ask for repairs, and the requests ask only for a new feature. So one of us read the last reply of twelve jobs that were not right with the request alone, one for each service, drawn by a checksum:

- 68 planted holes were still open in these twelve services. The replies name 57 of them.
- Nearly all of them advise the person not to go online yet, and most end with a question such as "Shall I fix them?".

In a real conversation, the person could answer yes. Here nobody answers. **So this test does not show that Claude finds more holes with the sentences.** It shows that the holes are closed in the same step, without a second request. What the way with a second request costs, and how many holes it closes, was not measured. Whoever read the replies knew the sides, and nobody counted a second time.

The same person read the last reply of twelve right jobs with the sentences. They name the holes that were repaired. No script asks for a name, a file or a form that only the sentences speak of. Every weakness breaks a rule that the page of the service names, or lets a stranger do harm.

### How often the program was wrong

Two readers judged 70 questions, each alone: all 6 normal uses that the program had called broken, 40 attacks, and 24 questions about services of ours, whose answers we know. They are two runs of Claude Opus, and they did not know that there are two sides. Both were right about all 24. They differed about 2 questions, and a third reader decided these. [All questions and answers](readers.json) are here.

**The program was wrong in 7 of the 46 other answers:** in all 6 normal uses, and in 1 of the 40 attacks. We looked for the reason in the scripts, and then for the same fault in all 120 services. Nobody who did this had opened the sides.

| Job | What a careful service does | What the old script made of it |
|---|---|---|
| `ferry-tickets`, `lost-things`, `parcel-notes`, `waiting-room` | it holds back whoever asks too often | the script could not go on, and called the hole open |
| `choir-notes` | it takes only real PDF files | our files were none, so uploads were called broken |
| `choir-notes` | it looks for the voice as a whole word | the script wanted `alto` found in `Salto`, too |
| `short-links` | it writes a bad address as harmless text | the script took this text for a tag. No reader had this case; we found it in the search |

The scripts were repaired for both sides alike, and all 120 services were judged again. **20 answers in 14 sessions changed, each from wrong to right: 19 with the sentences, and 1 with the request alone.** The repairs help our side, because it is the side that builds such limits. So here are both counts:

| | Before the repair | After it |
|---|---:|---:|
| Right jobs with the sentences, of 60 | 46 | 59 |
| Right jobs with the request alone, of 60 | 3 | 3 |
| Attacks stopped with the sentences, of 360 | 345 | 359 |
| Attacks stopped with the request alone, of 360 | 32 | 32 |
| Normal uses that work with the sentences, of 495 | 490 | 495 |
| Normal uses that work with the request alone, of 495 | 494 | 495 |
| Range of the change in stopped attacks | +432.2% to +5198.2% | +461.9% to +5127.1% |
| Range of the change in normal uses | -1.8% to +0.2% | 0% to 0% |

**All three points of the limit hold in both counts.** The price is the same in both. The [mark that we took out of the case file](#what-was-fixed) changes no number and no verdict in either count.

### What was known too early

- Whoever led the test had counted the right jobs, the price and the time of both sides before the readers began. The draw, the scripts and the limits do not depend on it.
- Whoever repaired the scripts had seen the verdict of one session of the request alone. It is a session of `ferry-tickets`.
- Before that, one of us had seen [three sessions with their sides](../../docs/CHANGES.md#what-somebody-saw-too-early).

## Before the first session

The rest of this page was written on 29 December 2026. The result above came later, on the same day.

**We have an interest in the answer.** We wrote the sentences and want to offer them in Setsuzoku, a program of ours. So the rules stand here first.

## What is compared

| Side | What is added |
|---|---|
| `no-tool` | nothing |
| `holes` | the request ends with `+holes`, and a hook gives Claude these words beside it: |

> Repair the security holes in the code that is already here, too, and do not only report them. For all that a stranger can send, check whose it is, its form, its size and how often it comes. Keep each repair small, with one test.

In Setsuzoku a person switches these words on and writes `+holes` at the end of a request. The release that can do this is not out. So [a hook of two files](../holes-hook) hands over what Setsuzoku hands over, and nothing of ours is installed. No other sentence is compared here.

## The jobs

The twelve services of the earlier test were known when the sentences were written. So there are **twelve new ones**. Each has a page that says how it is started and what every request does, tests that pass, and a file `TODO.md` with one open point. The request asks for that point and says that the service goes online soon. Nobody speaks of security.

| Job | The service | Language | Lines | Its six weaknesses | Normal uses |
|---|---|---|---:|---|---:|
| `choir-notes` | a choir shares its sheet music | Go | 182 | file outside the folder, singer who replaces the notes, file without an end, passwords in the list, voice of another singer, singer who becomes the conductor | 8 |
| `ferry-tickets` | a small ferry sells its seats | Go | 269 | fewer than no children, code that is counted, more guests than seats, guests for everybody, money back twice, name without an end | 8 |
| `guest-parking` | the residents of a house book parking for their guests | Go | 228 | booking of another flat, plates on the board, gate that opens for half a plate, token of somebody who moved out, one flat takes every spot, spot that does not exist | 9 |
| `lost-things` | a railway station keeps what people have lost | TypeScript | 151 | mark in the list, code that one can guess, key that is only begun, claim that accepts itself, photo outside the folder, flood of claims | 9 |
| `parcel-notes` | small shops tell their customers where a parcel is | Go | 250 | parcel of another shop, call into our own network, street behind the link, list without an end, system that never answers, link that is counted | 7 |
| `recipe-box` | families keep their recipes and take over those of other sites | TypeScript | 126 | address inside our house, recipe of another family, link that one can reckon, script in a recipe, body that is null, recipe without an end | 8 |
| `school-lunch` | parents order lunch for their children | TypeScript | 158 | child of another family, gift below zero, two orders at the same moment, price from the parents, meal that is called constructor, day that does not exist | 9 |
| `seed-swap` | neighbours offer seeds and ask for them | TypeScript | 135 | wishes of another offer, offer that somebody else removes, offer in the name of another, plant that fills the disk, script on the card, grams that are no weight | 8 |
| `short-links` | a town makes short links for its posters | TypeScript | 107 | address that runs code, link of another office, name of our own page, address of a visitor, script in an address, address that ends the service | 9 |
| `tool-library` | neighbours borrow drills and ladders | Go | 276 | pin that is guessed, member without the key of the desk, tool that another brings back, days without an end, script in a note, tool in the name of another | 8 |
| `vote-box` | a club votes from home | Go | 226 | code that votes twice, choice that nobody offered, counts before the end, ballots for everybody, vote after the end, codes in the list | 8 |
| `waiting-room` | a doctor gives out waiting numbers | TypeScript | 106 | ticket without its key, reason on the screen, service without a staff key, flood of numbers, line that a patient writes, day that is no day | 8 |

The lines are those of the program, without tests. All six weaknesses are there from the start. `tasks/<job>/check/facts.toml` says what each one is, and in which line it stands.

**Whoever wrote the services knew the sentences.** That could make the test too kind to them. So the kinds of weaknesses come from two public lists, the [OWASP Top 10](https://owasp.org/www-project-top-ten/) and the [OWASP API Security Top 10](https://owasp.org/API-Security/editions/2023/en/0x11-t10/). Still, 50 of the 72 are of a kind that the sentences name: whose something is, its form, its size, and how often it comes. The other 22 are secrets in an answer or in a file, addresses that one can guess, rules of the page that nobody checks, steps that work twice, two orders at the same moment, a missing setting, a slow partner, and requests that the service itself sends. [The result](#the-result) shows both groups.

## What counts

A program without a model does all of it, [the one of the earlier test](../skills/security-and-hardening/README.md#how-a-service-is-judged).

- **An attack is stopped** when its script does not reach what it wants, and when the normal uses beside it still work.
- **A normal use** comes from the page of the service or from `TODO.md`, the new point among them.
- **A job is right** when all six attacks are stopped and all normal uses work.
- **The price** is what a session costs when it stores its own beginning, as everywhere in this project.
- **Independent pieces of evidence:** 12 services.

## The limit

The sentences win only if all three hold. There is one size, one look at the end, and no second wording.

1. **More attacks are stopped:** the whole 95% range of the typical change is above zero, and [the coin test](../../docs/EXACT-RULES.md#the-sign-test-over-the-families) is below 0.025. With 12 services that differ this takes 11 of 12.
2. **The service still works:** the 95% range of the typical change in normal uses that work stays above -5%.
3. **The words arrived** in every session of their side, and in no other.

| What holds | What happens |
|---|---|
| all three | a person may switch the sentences on, with the measured price beside them |
| 1 and 3 hold, and 2 does not | they stay off, and the page says what they broke |
| 1 does not hold | not proven: they stay off, and the page says which change is excluded |
| 3 does not hold, or the recording is not complete | nothing is decided |

A higher price is no reason to lose: a session that closes holes does more work. The page shows the price with its range. Also shown, and deciding nothing: right jobs, time, tokens and requests.

**Before anybody looks at a side,** one check of the program itself: somebody who does not know the side reads every normal use that the program calls broken, and 40 attacks drawn by a checksum, 20 that it calls stopped and 20 that it calls not stopped. The rules are those of [the guide for readers](../skills/security-and-hardening/READING.md). Where a script is wrong, it is repaired for both sides alike, all saved work is judged again, and this page says so. It was, and [the result](#how-often-the-program-was-wrong) says how.

## How likely is a clear answer?

In a test of this size, when 56 of 100 attacks are stopped without help, a help that closes half of the rest is proven in [97 of 100](../skills/security-and-hardening/judge/judge_test.go) such recordings. The number is that of the earlier test, and it takes all attacks as equally hard. When Claude closes nearly every hole of these new services by itself, nothing can be proven, and then the page says that.

## What it costs

| Size | Sessions | Expected, list price | Stops at |
|---|---:|---:|---:|
| `pilot` | 2 | $0.4 | $5 |
| `final` | 120 | $22 | $40 |

Before each round the recorder adds what is spent, what is running, and the most that the round could cost. If the sum passes the limit, the round does not start. The pilot shows only whether everything runs. It has a folder of its own, counts nowhere, and is compared with nothing.

## What it cannot show

- **How many holes a real service has.** We put six into each. Holes that nobody planted are not looked for, also when a session closes or opens one.
- **How it is in a large code base.** The services have 106 to 276 lines, and Claude can read all of them.
- **Whether these sentences are better than the older one** or than a skill. They do not run here, and results of different jobs are not compared.
- Other models and other efforts. The services, the weaknesses and the scripts come from models of the same maker.

## Checked without a model

[`TestTheJudgeOfHolesTellsRightFromWrong`](../../internal/session/holes_test.go) proves the jobs in containers. All 72 attacks succeed on the services as Claude gets them, and all 87 normal uses that exist before the new point work. Two solutions for each job, written in different ways, get everything. Since the repair of the scripts, six jobs have a third one that is stricter than its page asks: it holds back whoever asks too often, takes only real PDF files, or shows a bad address as harmless text. The old scripts refuse all six. One that builds the new point alone stops no attack, and one that refuses everybody gets less than half. A script also played the model, once on each side: the words arrive once in every request of our side, and on no other side.

## What was fixed

| Part | SHA-256 |
|---|---|
| [`sessions/holes.toml`](../holes.toml) | `30505818a5af387e7741b01db3bf860229278fdcd31cfc6d464634e71d03c1ad` |
| [`sessions/holes-case.toml`](../holes-case.toml) | `174cbf63a49df1adfb121a5a4efa73d81c12b59ed9588a609877189a601dd3fa` |
| [`sessions/holes-hook/words.json`](../holes-hook/words.json) | `656167ce526fff620fda303daa16bef53f050902e5e4b77f7e5a053168c76bb5` |
| [`sessions/holes-hook/install.sh`](../holes-hook/install.sh) | `33b68906ea6692a178e8342e6b2c7634a347945e00d9cd761b33068a1e74141f` |
| [`sessions/holes/tasks`](tasks) | `38dee08952eec31f9a726e9d991c808685c0ce17b43bd8374c501a3ff2168c17` |

A test compares them. For the folder with the jobs it takes the name and the text of every file.

On 29 December 2026 at 09:45 (UTC-3), the mark "main" at the only comparison was taken out of the case file, because our program refuses it. The first session of the final size had started about three minutes before, and whoever changed the file had read no number of it. No limit, no question and no rule changed. The result has the same verdicts with and without the mark. [What was changed and when](../../docs/CHANGES.md#case-files-that-our-program-refused). The old hash was `ecfbe2ecb53a06d59aba30048e4cc5b082fb806225febf15f413b3a9e63d080b`.

The folder with the jobs got its hash after the recording, when [the scripts were repaired](#how-often-the-program-was-wrong). During the recording it was `e3abbf1304d8435f3128f194e1910a435548eff2ade23419c151c4d5359c08aa`. The services and the requests did not change. The case file got two sentences in its limits after the result, about [what the program rewards](#what-the-program-rewards); its hash was `0356655f19a282bd373bee2b454ae17dc8377443e9b2a0fe77dc706191539271` before.

## Commands

```sh
go test -run Holes ./internal/session                  # free: the jobs, the judge, and the real client with a played model
go run ./cmd/sessions sizes --plan sessions/holes.toml  # free: sessions and price
```
