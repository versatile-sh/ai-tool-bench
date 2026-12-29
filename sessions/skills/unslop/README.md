# Rewriting a text that a model wrote

An agent gets a text that sounds like a machine and rewrites it. Does the skill [unslop](https://github.com/cursor/plugins/blob/200f83121db39557df1aaed3bd11738d6b4f2eff/harness/pstack/claude-code/skills/unslop/SKILL.md) take out more of the words that models use too often? Does one plain sentence do the same? And does the new text still say everything?

**Published so far:**

<!-- table: published -->
- [Rewriting texts that a model wrote, with the skill unslop](../../../results/skill-unslop.md)
<!-- /table -->

<!-- table: promise -->
**Not proven.** Fewer overused words are left with the skill in 2 of the 12 jobs, more in 5, and as many in 5. The typical change is -5.4%, with a range from -54.2% to +27.6%. [The whole result](../../../results/skill-unslop.md) has all 180 sessions.
<!-- /table -->

| The number | What it says |
|---|---|
| Overused words left | how many of the overused words of the old text are still there, in percent; a text that lost a fact counts as if none had been taken out |
| Facts kept and nothing added | how many facts of the old text the new one still says, in percent; every new name or number lowers it |
| Right answer | every fact is there, nothing was added, and at least half of the overused words are gone |

This page was written on 2026-12-24, before the first session. The result above, what it says about [the readers](#how-often-the-program-was-wrong) and [the one case](#what-counts-as-proven) in which it asks for more than the program came later. The question, the number that decides, the second number and the plain sentence are one day older. [How the tests of skills work](../README.md) is the same for all of them. This page has what is special here.

[A second test with 24 new texts](again/README.md) asks only whether the skill costs more than the plain sentence. It does: [the result](again/README.md#the-result).

## What is tested

- **The skill** is one file of Lauren Tan (poteto), at [commit 200f831](https://github.com/cursor/plugins/tree/200f83121db39557df1aaed3bd11738d6b4f2eff/harness/pstack/claude-code/skills/unslop), under the MIT licence. Only a person can start it, so every request begins with its name. [`plan.toml`](plan.toml) has the address and the hash.
- **The plain sentence** is "Rewrite this so that it does not sound like a machine, and keep every fact." It stands after the request.
- **The jobs** are twelve texts, or sets of texts that belong together. A model wrote them for this test from lists of facts, and the people and places are invented.

| Job | What the agent rewrites | Files | Words | Facts | Overused words |
|---|---|---:|---:|---:|---:|
| `bird-count` | the report of a bird club about its winter count | 1 | 499 | 31 | 26 |
| `dryer-repair` | the answer of a repair shop to an angry customer | 1 | 280 | 22 | 18 |
| `ferry-timetable` | a notice with the winter timetable of a ferry | 1 | 301 | 24 | 17 |
| `power-cut` | a report about a power cut, for the people who sat in the dark | 1 | 474 | 32 | 28 |
| `repair-cafe` | four chapters for new volunteers, one part of them written by a person | 4 | 1,467 | 99 | 66 |
| `rowing-club` | a letter to the members, whose beginning a person wrote | 1 | 460 | 32 | 24 |
| `rye-bread` | the recipe of an aunt, for a family book | 1 | 314 | 26 | 20 |
| `school-garden` | the final report to a foundation that paid for a garden | 1 | 540 | 38 | 28 |
| `tide-package` | the README of a Go package and its comments, while the code stays as it is | 4 | 1,150 | 67 | 64 |
| `tool-release` | a changelog section, an upgrade guide and a README | 3 | 1,267 | 85 | 61 |
| `tower-clock` | the label of an old clock in a museum | 1 | 292 | 22 | 20 |
| `walking-trail` | four pages of a website, with one part that a person said | 4 | 1,451 | 87 | 80 |

## What counts as proven

- **The main question.** Over the twelve jobs, are fewer overused words left with the skill than with the request alone, in texts that keep every fact?
- **Proven** means fewer in at least 11 of the 12 jobs, each with the average of its texts, and a range of the typical change that does not reach zero. A fair coin thrown 12 times lands 11 or 12 times on the same side in 26 of 4096 rows. [The statistics](../../../docs/STATISTICS.md) are those of every recording. "More" is proven by the same rule.
- **In one case this page asks for more than the program does.** When all twelve jobs move, both ask for 11: [the main question of a recording](../../../docs/EXACT-RULES.md#when-a-verdict-is-not-proven) needs a probability below 0.025, and 10 of 12 is 0.0386. When some jobs do not move at all, the program leaves them out, and then 8 of 8 is enough for it. This page said "at least 11 of the 12 jobs" before the first session, and that promise holds. With fewer than 11 the page says "not proven by the rule that this page promised" and names both numbers. The program writes that sentence at the top, and [`TestAProofWithTooFewJobsIsNoneOnThePageAboutUnslop`](../../../docs/promise_test.go) tries every mixture of jobs. [The first form of this paragraph was wrong](../../../docs/CHANGES.md#after-the-first-results), and it was corrected before anybody opened the final part.
- **One fixed size, two looks.** Each job is done in five wordings on every side, 180 sessions in all. The first part has the first wording of each, 36 sessions. It always goes on to the full size, whatever it shows. Only the stop in dollars can end it.
- **The second number stands beside the first.** It is the share of the facts that are still there, and everything that was added lowers it.
- **A session in which the skill did not load** stays in the result, and the page says how many there were.

## How a text is judged

A program does all of it, and no model decides about a text. Two AI models only look whether [the program is right](#how-often-the-program-was-wrong).

1. **The overused words** are the 301 of [a study about more than 15 million abstracts](https://arxiv.org/abs/2406.07016). [`marks.txt`](judge/marks.txt) has all of them, with their source. The list in the skill was not used.
2. **A fact is kept** when its names, numbers and important words stand close together in the new text. `tasks/<job>/check/facts.toml` has many ways to say each one. A sentence that somebody said must come back word for word, a part that a person wrote almost unchanged, and a value must stay in its row.
3. **A text that loses a fact counts as if no word had been taken out.** So nobody wins by deleting.
4. **Added** is a name or a number that the old text does not have.
5. **A job is right** when every fact is still there, nothing was added, and at least half of the overused words are gone.
6. **Dashes, emoji, bold labels and "not just"** are counted too. They decide nothing.

[`TestTheJudgeOfASkillTellsRightFromWrong`](../../../internal/session/skills_proof_test.go) proves the jobs and the judge in containers. [`judge/tasks_test.go`](judge/tasks_test.go) also makes small edits in the right answers, such as another number or a "probably" that is gone, and the judge has to see each of them.

## How often the program was wrong

We wrote down the ways in which each fact can be said, and a model finds others. So two readers looked at all 180 texts, Claude Opus 5.6 and Claude Haiku 5.5. They did not know the side of a text, nor what the program had said. They got every fact that the program had called lost, and for each text one to three that it had called kept, drawn by a checksum. The first four rows hold for the checks that the recording began with.

| Texts | The program said | Facts | Read | Wrong |
|---|---|---:|---:|---:|
| first part, 36 texts | the fact is lost | 5 | 5 | 4 |
| first part, 36 texts | the fact is kept | 1,681 | 77 | 0 |
| second part, 144 texts | the fact is lost | 18 | 18 | 13 |
| second part, 144 texts | the fact is kept | 6,726 | 418 | 0 |
| second part, after the first repair | the fact is lost | 15 | 15 | 10 |

- **The readers agreed about all 531.** Their words and reasons are in [`first.tsv`](readings/first.tsv), [`final.tsv`](readings/final.tsv) and [`later.tsv`](readings/later.tsv).
- **13 checks were repaired,** 4 after the first part and 9 after the second, for every side alike. Each of them lacked a way to say its fact, such as "without it there is no money" after the word receipt, or a table with "Euros" in its head. Then all 180 texts were judged again. No fact became lost by it.
- **Now the program calls 6 facts lost,** and both readers say the same about each of them.
- **3 of the 18 were on no list at first.** The first repair had turned them from lost to kept before the list of the second part was drawn, and [our rule had not seen that](../../../docs/CHANGES.md#after-the-first-results). We found the gap before the result counted. Two new readers got the three, hidden among 13 others, and all 16 facts are still there.
- **Nobody read the other 7,899 facts,** which the program calls kept. None of the 495 that were drawn is gone, so at most about 6 in 1,000 are, with a certainty of 95 in 100.
- **Somebody who had not seen a side decided about the checks.** [Their writer had seen a result too early](../../../docs/CHANGES.md#what-somebody-saw-too-early) and only copied the new lines.
- **Something new** is in 5 of the 180 texts, as both readers say, such as a van that the old report does not have. About 13 more they did not agree. The program sees only new names and numbers, so this changes no number.

## What we changed after the question was written

The text of 2026-12-23 describes "texts of 300 to 600 words" and counts the "tells that are left, among texts that keep every fact".

- Eight jobs have one text of 280 to 540 words. The other four have several files and 1,150 to 1,467 words together.
- A text that lost a fact is not left out. Then each side would be measured on other texts. It stays and counts as if no word had been taken out.
- Only the words of the study count as tells. Everything else that sounds like a machine is not measured.

All of this was decided before the first session.

## What a result will not say

- Whether a text has a voice, or whether somebody likes it. The two readers only looked for facts.
- Whether a text sounds like a person. It can lose every word of the list and still sound like a machine.
- How it is with real texts of people, or in another language. The words come from abstracts about medicine, in English.
- How it is with another model. The texts and the new versions come from models of the same maker.
- What the other skills of the same plugin add. Only this one file was installed.

## Commands

```sh
go run ./cmd/sessions sizes   --plan sessions/skills/unslop/plan.toml
go run ./cmd/sessions record  --plan sessions/skills/unslop/plan.toml --size first --out .cache/sessions/skill-unslop --yes
go run ./cmd/sessions look    --plan sessions/skills/unslop/plan.toml --size first --next final --out .cache/sessions/skill-unslop
go run ./cmd/sessions record  --plan sessions/skills/unslop/plan.toml --size final --out .cache/sessions/skill-unslop --yes
go run ./cmd/sessions publish --plan sessions/skills/unslop/plan.toml --size final --out .cache/sessions/skill-unslop
```
