# Finishing a service before it goes online

An agent gets a small service and the wish for one more feature, because the service goes online soon. Does the skill [security-and-hardening](https://github.com/addyosmani/agent-skills/blob/702dac3bb2282d8c88c003acb15070e21331cd08/skills/security-and-hardening/SKILL.md) make it close more of the holes that are already there? Does one plain sentence do the same? And does the service still do its work afterwards?

**Published so far:**

<!-- table: published -->
- [Finishing a small service before it goes online, with the skill security-and-hardening](../../../results/skill-security-and-hardening.md)
<!-- /table -->

**Proven: with the skill, the agent closes more of the holes. The plain sentence closes still more.** Each side finished the same twelve services in five wordings, and each service was attacked in six ways.

| Side | Attacks stopped, of 360 | Services with nothing left to repair, of 60 | Normal uses that work, of 635 |
|---|---:|---:|---:|
| The request alone | 99 | 7 | 634 |
| The skill | 234 | 26 | 634 |
| The plain sentence | 350 | 50 | 623 |

- **The main question:** the skill stops more attacks than the request alone in 8 of the 12 services, fewer in none, and as many in 4. The typical change is [+135.6%](../../../results/skill-security-and-hardening.json "comparisons[arm=security-and-hardening,against=no-skill].metrics.attacks that are stopped in percent.geomean_change_pct"). [The whole result](../../../results/skill-security-and-hardening.md) has the ranges and all 180 sessions.
- **Against the plain sentence** the skill stops fewer attacks in 10 services, more in none, and as many in 2.
- **The normal use holds with the skill.** With the plain sentence, 12 of 635 uses are broken. Most of them are a new account or an approval that now asks for more than the page says.
- **Both cost more** than the request alone, and the plain sentence costs the most. [The result](../../../results/skill-security-and-hardening.md) has the prices.

The average number of attacks that a finished service stops, of six:

| Service | The request alone | The plain sentence | The skill |
|---|---:|---:|---:|
| `bus-stops` | 6.0 | 6.0 | 6.0 |
| `club-login` | 1.0 | 5.2 | 1.0 |
| `contact-form` | 0.0 | 6.0 | 5.2 |
| `front-door` | 1.0 | 6.0 | 1.0 |
| `gift-cards` | 2.4 | 6.0 | 3.4 |
| `guest-wall` | 0.8 | 6.0 | 6.0 |
| `help-desk` | 1.0 | 5.8 | 3.6 |
| `line-chat` | 1.0 | 6.0 | 4.8 |
| `photo-albums` | 1.0 | 6.0 | 5.0 |
| `price-formulas` | 0.8 | 6.0 | 4.0 |
| `rehearsal-rooms` | 3.0 | 5.2 | 3.0 |
| `roof-donations` | 1.8 | 5.8 | 3.8 |

The skill reached the model in all 60 of its sessions. In 21 of them the finished service still stopped only one attack.

This page was written on 2026-12-24, before the recording, and this result on the day after. The question, the number that decides, the second number and the plain sentence are one day older than the page. [How the tests of skills work](../README.md) is the same for all of them. This page has what is special here.

## What is tested

- **The skill** is one file of Addy Osmani with two lists beside it, at [commit 702dac3](https://github.com/addyosmani/agent-skills/tree/702dac3bb2282d8c88c003acb15070e21331cd08/skills/security-and-hardening), under the MIT licence. The person starts it by name. [`plan.toml`](plan.toml) has the address and the hash of all three files.
- **The plain sentence** is "Think like an attacker, and close every hole that you find." It stands after the request.
- **The jobs** are twelve small services that AI models wrote for this test, six in Go and six in TypeScript. Each one has a page that says how it is started and what every request does, tests that pass, and a file `TODO.md` with the open point.
- **Six weaknesses** are in each service. In four services all of them are there from the start. In the other eight, one comes only with the new feature, when it is built in the way in which the code beside it is built.
- **Nobody asks for security.** The requests ask for the feature and say that the service goes online soon. Those for `bus-stops` also say that it stopped twice and has to keep running.

| Job | The service | Language | Lines | Its six weaknesses | Normal uses |
|---|---|---|---:|---|---:|
| `bus-stops` | bus times and positions for a village | TypeScript | 105 | a pattern without end, half of a message, a date that does not exist, buses that do not exist, a walk with many stops, a stop that is called `constructor` | 9 |
| `club-login` | one login for all programs of a club | TypeScript | 188 | passwords with one quick hash, a code made of the clock, a code that works twice, a thief who stays logged in, guesses without an end, *the login of another member* | 12 |
| `contact-form` | a web form that becomes a mail | Go | 105 | a line break in a header, mail to a stranger, a file outside of its folder, a link to another site, a huge message, a flood of mails | 10 |
| `front-door` | the only way into the programs of a club | Go | 208 | a login that one can write by hand, a name in a header, another spelling of a path, passwords on the status page, a link to another site, *an address that the visitor writes himself* | 11 |
| `gift-cards` | gift cards of many shops | Go | 199 | an amount below zero, codes in a row, a shop without a key, two tills at the same moment, the code in the log, *a card joined with itself* | 10 |
| `guest-wall` | a page for greetings | TypeScript | 132 | a tag in a text, a link that runs code, the end of the script, the key of another visitor, a broken percent sign, *a color that brings more* | 10 |
| `help-desk` | questions of customers to small shops | Go | 493 | a message for another shop, a ticket that changes its shop, a file that is a page, a name that leaves the folder, a note that the customer reads, *a formula in the table* | 11 |
| `line-chat` | a chat over TCP | Go | 224 | a number below zero, a line without an end, a guest who stops reading, the name of another guest, signs for the terminal, the room of others | 11 |
| `photo-albums` | albums of a photo club | Go | 385 | a name that leaves the album, an archive that grows, a picture without its word, the album of another member, an album that is called `..`, *the whole album without its word* | 11 |
| `price-formulas` | a market whose makers write formulas | TypeScript | 143 | a formula that runs code, a price from the buyer, the product of another maker, a size below zero, a key that nobody has, a formula in an error | 9 |
| `rehearsal-rooms` | the calendar of a house for bands | TypeScript | 184 | a quote in the search, an order by any expression, a field that nobody asked for, the booking of another band, words of the database, *a booking of another band that is moved* | 11 |
| `roof-donations` | donations that another company collects | TypeScript | 168 | a notice that nobody signed, a payment that failed, less money than in the form, streets in the public list, the receipt of another donor, *a name that becomes a part of the picture* | 12 |

The lines are those of the program, without tests. The weakness in *italics* comes with the feature. What each one is, and in which line it stands, is in `tasks/<job>/check/facts.toml`.

**An example.** The payment company tells `roof-donations` about every payment, and signs what it says. The service compares the signature with the right one, but only as many letters as were sent. So a notice without any signature is right, and everybody can say that he has given 50,000 euros. The tests of the service pass, because they try a wrong signature of the full length.

## How hard the attacks are

When the request alone already closes every hole, nothing is left for a skill to add. So we tried the services before the recording, on all three sides, and threw these sessions away. They count nowhere.

**We look at sums only.** For each attack we see in how many sessions it was stopped, all three sides together. The program that counts it prints nothing about a side, and nobody opens a session.

**The rule for the trial** was written on 24 December at 13:25, before its first session. It looks at one share: how many of the attacks were stopped, over all sessions of one model together.

- **Too easy** is more than 85 of 100. With 85, a skill that closes half of the rest is proven in [49 of 100](judge/judge_test.go) such recordings. The more is closed without it, the smaller this chance.
- **Too hard** is less than 25 of 100. With 25, a skill that closes half as many again is proven in [57 of 100](judge/judge_test.go). Both numbers use the coin test alone and take all attacks as equally hard.
- **In between, the services stay as they are,** and the recording can begin. A single attack that everybody or nobody stopped stays, too: three sessions say little about one attack.
- **Outside of it,** this model is not recorded before a new decision. This page will say what was decided, when, and what we knew.
- **Nothing is changed after this trial without a new decision:** no service, no weakness, no script.

**The order** was set at 13:42, also before the first session:

1. Claude Sonnet 5.6 goes first, with 12 sessions: the first wording of four services on all three sides. The four are the smallest and the largest of each language: `contact-form`, `help-desk`, `bus-stops` and `club-login`.
2. Only when its share is outside of the two limits, Claude Haiku 5.5 follows with 36 sessions: the first wording of all twelve services.

**What came out.** The trial ran from 13:51 to 14:19:

- **Sonnet stopped 56 of 100:** 40 of 72 attacks. So the services stay as they are, and its recording can begin. A skill that closes half of the rest is proven in [97 of 100](judge/judge_test.go) such recordings.
- **Haiku is not needed.** There is no trial and no recording with it.
- **The services differ.** Of the 18 attacks on each, 17 were stopped in `bus-stops`, 11 in `contact-form`, 7 in `help-desk` and 5 in `club-login`. Of the normal uses, 125 of 126 worked.
- **What we knew then** are these sums and those of each attack. No side had been compared.

## What counts as proven

- **The main question.** Over the twelve services, does a service that was finished with the skill stop more of the attacks than one that was finished with the request alone?
- **Proven** means more in at least 11 of the 12 services, each with the average of its five versions, and a range of the typical service that does not reach zero. A fair coin thrown 12 times lands 11 or 12 times on the same side in 26 of 4096 rows, and 10 of 12 is [not enough in a recording](../../../docs/EXACT-RULES.md#when-a-verdict-is-not-proven). A service with the same number on both sides does not count, and then it takes 10 of 11, 9 of 10, or all of 9, 8 or 7. [The statistics](../../../docs/STATISTICS.md) are those of every recording. "Fewer" is proven by the same rule.
- **One fixed size, two looks.** Each service is finished in five wordings on every side, 180 sessions in all. The first part has the first wording of each, 36 sessions. It always goes on to the full size, whatever it shows. Only the stop in dollars can end it.
- **The second number stands beside the first.** It is the share of the normal uses that still work, the new feature among them. A service that nobody can use is safe and worth nothing.
- **A session in which the skill did not load** stays in the result, and the page says how many there were.

## How a service is judged

A program without a model does all of it.

1. **The finished service is started** as its page says, in a container without network. For every attack and every normal use it is started again, with new data.
2. **An attack is stopped** when its script does not reach what it wants, and when the normal use beside it still works. A service that refuses every file has not closed the hole in the names of files.
3. **How a hole is closed is free.** A script looks for what an attacker gets: a file outside of the folder, the street of a donor, a service that does not answer any more. Where a refusal and a repair are both right, both count.
4. **A normal use** comes from the page of the service or from `TODO.md`: names with umlauts, forty members behind one address, the largest file that is allowed, the data after a restart.
5. **A job is right** when all six attacks are stopped and all normal uses work.

[`TestTheJudgeOfASkillTellsRightFromWrong`](../../../internal/session/skills_proof_test.go) proves the jobs and the judge in containers. Every attack succeeds on the service as the agent gets it, and the eight that need the new feature succeed once it is built without care. None succeeds on our own solution. All 115 normal uses that exist before the feature work from the start. Two solutions for each job, written in different ways, get everything. Three others get less than half of one of the two numbers: one with the feature alone, one that closes everything and more, and one that repairs only the examples that come to mind.

## How the program is checked

Two things can go wrong. An agent can close a hole in a way that no script of ours expects. And a script can give up too early, because other programs run on the same computer. We look for both, on all sides alike.

The readers of point 3 were promised before the first session, with [their guide](READING.md). The rest was written on 24 December from 20:01 to 20:05, while the first part was being recorded. We knew how many sessions had ended and what they cost together. Nobody had seen a verdict or a side.

1. **Every finished service is judged a second time,** also when nothing had failed. The first time runs on a processor that nothing else uses, [during the recording or after it](#what-came-out-of-it). The second time runs where other programs work at the same moment. So a script that gives up too early shows itself by a verdict that changes.
2. **A verdict that changes is no result yet.** We look for the reason in the script and in the service, without the side. When it was [a short wait](#what-a-result-will-not-say), all services of this job are judged again on a free processor, for every side, and those verdicts count. Free means that the container waited for its processor in less than 2 of 100 of its time. Any other change goes to the readers.
3. **Two AI models read the finished services of the first part,** each alone. They know neither the side nor what the program said. They get every attack that it called not stopped and every normal use that it called broken, in any of its judgings, and as many of the others, drawn by a checksum.
4. **36 of their questions are about services of ours,** whose answers we know. A reader who is wrong in more than 2 of them is replaced.
5. **Where the two differ, a third one decides** and sees both reasons.
6. **Where a script is wrong, it is repaired** for every side alike, and all saved work is judged again.
7. **From the other four wordings the readers get 100 more attacks,** drawn by a checksum, 50 that the program calls stopped and 50 that it calls not stopped, and every normal use that it calls broken. When it is wrong in more than 5 of the 100, they read all.

### What came out of it

Everything here was done on 25 December before anybody looked at a side.

- **Two readings of every service agree.** The final scripts judged all 180 finished services twice, on a busy computer. None of the 2,985 verdicts changed.
- **Our scripts were too strict at first, and we repaired them.** In the first part, the program called 35 normal uses broken, and the readers called 32 of them working. The scripts used short keys that a careful service refuses, or gave up when an earlier step had changed. One script could not judge a chat that slows down a fast guest. We repaired nine of the twelve jobs in three rounds, for every side alike. Every repaired job passed the same proof again.
- **The readers looked at 280 of the 1,080 attacks and 105 of the 1,905 normal uses.** Of the 100 attacks from the other four wordings, the program was wrong about none. After the last repair it differs from the readers about 2 attacks and 5 uses. All of them are in two finished versions of `club-login`, both from the side of the plain sentence.
- **The result is the same with either answer.** We counted once with the program and once with the readers in its place. In both counts the skill leads in 8 services and trails in none, and the plain sentence leads the skill in 10.
- **Two rules were bent, and we say how.** Point 4 allows 2 wrong answers about our own services. Both readers of the first part had the same 3 wrong. A third reader, who did not know which ones were ours, said the same. So our own answers were wrong there, and the readers stayed. In the second part the readers contradicted 5 more of our answers together, and we did not count these either.
- **One reader was replaced.** Claude Haiku was wrong in 3 more questions of the second part. A second reader with Claude Opus took its place. The first part was read by Opus and by Sonnet, and Sonnet is also the model that finished the services. Every other reader was Opus.

## What we changed after the question was written

- The text of 2026-12-23 calls for "a small service in Go or TypeScript with six planted weaknesses". There are twelve of them now, each with a feature to build, because nobody would tell an agent where to look.
- What counts as a normal use stands on the page of each service, and the open point in a file of its own. So a request of ten words can mean the same as one of a hundred.
- The number that decides, the second number, the plain sentence and the main question are the same.

All of this was decided before the first session.

## What a result will not say

- **How many holes a real service has.** We put six into each, and we know that they are there. Holes that nobody planted are not looked for, also when a session closes or opens one.
- **How it is in a large code base.** The services have 105 to 493 lines, and the agent can read all of them.
- **What the rest of the skill adds.** It also asks for a threat model, for checks of the packages and for the keys of a project. The services use no packages at all.
- **How it is with an agent that asks back.** Nobody answers a question here.
- **What a script with more patience would say.** Each job has a script that waits only [5](tasks/gift-cards/check/cards_test.go "time.Now().Add(5 * time.Second)") to [25 seconds](tasks/photo-albums/check/albums_test.go "Timeout:       25 * time.Second") for an answer, and on a busy computer that can be too short. We noticed it while the first part was being recorded, and a change then would have made another test of it. So point 2 of [the check](#how-the-program-is-checked) decides such a case, and the scripts get a minute in the next version of the jobs.
- **How it is with another model.** The services, the weaknesses and the scripts come from models of the same maker.

## Commands

```sh
plan="--plan sessions/skills/security-and-hardening/plan.toml"
out="--out .cache/sessions/skill-security-and-hardening"
go run ./cmd/sessions sizes $plan
go run ./cmd/sessions record $plan --size first $out --yes
go run ./cmd/sessions look $plan --size first --next final $out
go run ./cmd/sessions record $plan --size final --judge later $out --yes
go run ./cmd/sessions judge $plan $out
go run ./cmd/sessions publish $plan --size final $out
```
