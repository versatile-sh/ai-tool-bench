# The skill unslop against one plain sentence, a second test

In [the first test](../README.md) a typical text cost [4.0%](../../../../results/skill-unslop.json "comparisons[arm=unslop,against=plain-sentence].metrics.cost in dollars.geomean_change_pct") more with the skill unslop than with one plain sentence, and ten of twelve jobs went that way. That comparison asked nine questions about the same sessions, and for nine questions our rule wants more than that. So it ended as not proven. This page has a new test with 24 other texts and two questions.

**Published so far:**

<!-- table: published -->
- [Rewriting texts that a model wrote, with the skill unslop or with one plain sentence, in 24 new texts](../../../../results/skill-unslop-again.md)
<!-- /table -->

This page was written on 29 December 2026, before the first session. Only the result below came later, on the same day.

## The result

**The skill is proven to cost more than one plain sentence.** The price of a typical text changed by [+4.2%](../../../../results/skill-unslop-again.json "comparisons[arm=unslop,against=plain-sentence].metrics.cost in dollars.geomean_change_pct"), with a range from [+3.3%](../../../../results/skill-unslop-again.json "comparisons[arm=unslop,against=plain-sentence].metrics.cost in dollars.ci95_pct[0]") to [+5.2%](../../../../results/skill-unslop-again.json "comparisons[arm=unslop,against=plain-sentence].metrics.cost in dollars.ci95_pct[1]"). [22](../../../../results/skill-unslop-again.json "comparisons[arm=unslop,against=plain-sentence].metrics.cost in dollars.worse") of the 24 texts became dearer, [2](../../../../results/skill-unslop-again.json "comparisons[arm=unslop,against=plain-sentence].metrics.cost in dollars.equal") cost the same, and none became cheaper. That is a small sum: about 0.4 cents for each text.

**As many texts are right.** [59](../../../../results/skill-unslop-again.json "comparisons[arm=unslop,against=plain-sentence].outcomes.right answer.candidate.passed") of 72 were right with the skill and [56](../../../../results/skill-unslop-again.json "comparisons[arm=unslop,against=plain-sentence].outcomes.right answer.reference.passed") with the sentence. A loss of 10 points or more is excluded, and it is not proven that the skill does better.

- **Nobody read the texts.** In 25 of the 29 wrong ones the program did not find a fact. It can miss a fact that is said in an unusual way, so some of these texts may be right. The rule is the same for both sides, and [we had said before](#what-is-right) that no check is repaired after the first session.
- **It says nothing about how a text sounds.** The share of overused words that are left is shown on [the page with all numbers](../../../../results/skill-unslop-again.md), without a verdict, because this test did not ask for it.
- **The skill loaded in all 72 sessions of its side,** and all 144 sessions are in the result.
- **The case file was repaired before the first session of this recording,** [because our program refused it](../../../../docs/CHANGES.md#case-files-that-our-program-refused). No question and no limit changed.

## The question

**Does it cost more or less at list price to rewrite a text with the skill than with one plain sentence?** Beside it stands how many texts come out right. Nothing else is a question. The other numbers, such as the overused words that are left, are shown without a verdict.

| Side | What is added |
|---|---|
| plain-sentence | after the request: "Rewrite this so that it does not sound like a machine, and keep every fact." |
| unslop | the request begins with `/unslop`, and the file of the skill is there |

Sentence, skill and settings are those of the first test. The request alone is no side here. The first test proved that the skill costs more than that, and this price is not asked again.

## The texts

A model wrote them for this test from lists of facts, and the people and places are invented. None is in the first test. Each has one file, and each is asked in three wordings, one for each run.

| Job | What the agent rewrites | Files | Words | Facts | Overused words |
|---|---|---:|---:|---:|---:|
| `allotment-rules` | the rules of an allotment garden about water | 1 | 209 | 17 | 15 |
| `api-limits` | a page about the limits of a programming interface | 1 | 218 | 13 | 19 |
| `backup-tool` | the README of a small program for backups | 1 | 203 | 14 | 17 |
| `bakery-move` | a letter of a bakery to its customers | 1 | 197 | 17 | 16 |
| `bike-lockers` | a mail of a company about lockers for bicycles | 1 | 218 | 16 | 15 |
| `bus-stop` | a notice of a bus company about works in a street | 1 | 204 | 18 | 15 |
| `cat-shelter` | the yearly report of a shelter for cats | 1 | 222 | 21 | 17 |
| `chess-weekend` | a report about a chess tournament | 1 | 213 | 24 | 17 |
| `choir-concert` | an invitation to a concert of a choir | 1 | 203 | 20 | 20 |
| `code-guide` | a page for people who want to help with a program | 1 | 223 | 16 | 17 |
| `flat-handover` | a letter of a landlady to a tenant who moves out | 1 | 231 | 18 | 13 |
| `garden-soil` | a report about the soil of a school garden | 1 | 218 | 17 | 11 |
| `hiking-hut` | the rules of a hut in the mountains | 1 | 218 | 17 | 9 |
| `library-fines` | a page of a library about late books | 1 | 218 | 13 | 15 |
| `museum-night` | the programme of a night in a museum | 1 | 206 | 20 | 15 |
| `pancake-recipe` | a recipe for thin pancakes | 1 | 216 | 16 | 17 |
| `race-helpers` | a letter to the helpers of a running race | 1 | 212 | 18 | 13 |
| `release-notes` | the notes for a new version of a program | 1 | 217 | 17 | 19 |
| `roof-offer` | the offer of a roofer to the owner of a house | 1 | 208 | 22 | 15 |
| `school-trip` | a letter of a teacher about a trip of her class | 1 | 202 | 18 | 13 |
| `server-outage` | a report about a failure of a server | 1 | 216 | 18 | 13 |
| `street-survey` | the result of a survey in a street | 1 | 215 | 16 | 13 |
| `swim-course` | a notice of a pool about its courses for children | 1 | 223 | 16 | 19 |
| `water-meter` | a letter of a waterworks about new meters | 1 | 209 | 13 | 10 |

Together they have 415 facts and 363 overused words.

## What is right

A program decides alone, [the judge of the first test](../README.md#how-a-text-is-judged) with the same 301 words. A text is right when every fact is still there, nothing was added, and at least half of the overused words are gone.

- **The facts are above all numbers, dates, names and commands,** and one to four plain things for each text, such as "do not move the person". Something else that a new text leaves out is not seen.
- **Nobody reads.** In the first test the program called 23 facts lost, and 17 of them were still there, said in a way that it did not know. Readers found that, and the checks were repaired. Here a check is not repaired after the first session. So some texts will count as wrong and are not. The rule is the same for both sides.

## What counts as proven

- **Dearer or cheaper** is proven when the whole 95% range of the typical change is on one side of zero, and [the coin test](../../../../docs/EXACT-RULES.md#the-sign-test-over-the-families) is below 0.025. When all 24 texts differ, this takes 18 of them.
- **Everything else is "not proven".** Then the page says which saving and which extra cost the range excludes.
- **Independent pieces of evidence:** 24 texts, each with the average of its three runs.
- **One size, one look at the end.** The test is not made larger afterwards, whatever comes out. The twelve jobs of the first test are not added to it.
- A session in which the skill did not load stays in the comparison. The page says how many there were.

If the numbers of the first test hold, a test of this size proves the extra cost in about 89 of 100 recordings. If the true difference is smaller, it does so less often. The difference is about half a cent for each text, so even a proven one is small.

## What it costs

| Size | Sessions | Expected, list price | Stops at |
|---|---:|---:|---:|
| pilot | 4 | $0.4 | $10 |
| final | 144 | $15 | $30 |

The pilot shows only whether everything runs and whether the skill loads. It has a folder of its own, counts nowhere, and is compared with nothing. Its limit was $6 at first. On 29 December 2026, before any session, we raised it to $10, because the recorder sets aside the most that all running sessions could cost, and that is $8 for the two texts.

## What it cannot show

- Whether somebody likes the new text, or whether it sounds like a person.
- How it is with long texts, with several files, with texts of people, or in another language.
- What the other skills of the same plugin add, or how it is with another model or another effort.

## Checked without a model

[`judge/tasks_test.go`](../judge/tasks_test.go) gives every text to the judge in five forms. Two right ones pass, one of them with other signs for money, numbers as words, or a list in place of a paragraph. A text with one wrong number, a text with other overused words, and a short piece of the text all fail. It also changes the numbers of the right text one by one, and the judge has to see each change. [`TestTheJudgeOfTheSecondTestOfUnslop`](../../../../internal/session/unslop_again_test.go) does the same with the five forms in containers.

## What was fixed

| Part | SHA-256 |
|---|---|
| [`sessions/skills/unslop/again.toml`](../again.toml) | `bfcbc90f151ce98a18d0afe57499b9caf9ad4e3355e28af704201979a86db4e7` |
| [`sessions/skills/unslop/again-case.toml`](../again-case.toml) | `f6bb1666289d60b378dbca25bd3bf7a78b1944d250f79509d0472af96ab8f5fa` |
| [`sessions/skills/unslop/judge/marks.txt`](../judge/marks.txt) | `c00b2f49df4116b65e2a5935af6e6062e886a991bc30b9d56adcda6c211a3461` |
| [`sessions/skills/unslop/again/tasks`](tasks) | `f592206913b776296ec1208918c3c88f04157801b100c4b98a35daf73d120e93` |

A test compares them. For a folder it takes the name and the text of every file.

On 29 December 2026 the mark "main" at the only comparison was taken out of the case file, because our program refuses it. [Nothing is reckoned in another way](../../../../docs/CHANGES.md#case-files-that-our-program-refused).

## Commands

```sh
go test ./sessions/skills/unslop/judge                                 # free: the judge and every text
go run ./cmd/sessions sizes --plan sessions/skills/unslop/again.toml   # free: sessions and price
```
