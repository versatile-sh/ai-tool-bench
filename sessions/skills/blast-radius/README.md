# Which programs does a change break?

An agent gets a change to a library and a list of the programs that use it. Does the skill [blast-radius](https://github.com/cursor/plugins/blob/200f83121db39557df1aaed3bd11738d6b4f2eff/harness/pstack/claude-code/skills/blast-radius/SKILL.md) say of more programs rightly whether they break? Does one plain sentence do the same? And does the agent prove what it says?

**Published so far:**

<!-- table: published -->
- [Finding what a change breaks somewhere else, with the skill blast-radius](../../../results/skill-blast-radius.md)
<!-- /table -->

**The skill changed nothing that this test can see, because the jobs were too easy to tell.** Claude alone already got [60](../../../results/skill-blast-radius.json "standings[arm=no-skill].quality.right answer.passed") of 60 jobs right: every program judged rightly, and every break proven by a script. With the skill it was [60](../../../results/skill-blast-radius.json "standings[arm=blast-radius].quality.right answer.passed") as well, and with the plain sentence [60](../../../results/skill-blast-radius.json "standings[arm=plain-sentence].quality.right answer.passed"). That is no proof that the skill is useless. It says that these twelve jobs cannot show whether it helps. Our own limit for too easy is [more than 85 of 100](../code-review-and-quality/README.md "**Too easy** is more than 85 of 100.").

| Against the request alone | With the skill | With the plain sentence |
|---|---|---|
| Price of a typical job | [+10.7%](../../../results/skill-blast-radius.json "comparisons[arm=blast-radius,against=no-skill].metrics.cost in dollars.geomean_change_pct"), not proven | [+9.6%](../../../results/skill-blast-radius.json "comparisons[arm=plain-sentence,against=no-skill].metrics.cost in dollars.geomean_change_pct"), dearer |
| Output tokens | [+15.5%](../../../results/skill-blast-radius.json "comparisons[arm=blast-radius,against=no-skill].metrics.output tokens.geomean_change_pct"), more | [+16.6%](../../../results/skill-blast-radius.json "comparisons[arm=plain-sentence,against=no-skill].metrics.output tokens.geomean_change_pct"), more |
| Reasoning tokens | [+16.5%](../../../results/skill-blast-radius.json "comparisons[arm=blast-radius,against=no-skill].metrics.thinking tokens.geomean_change_pct"), more | [+12.3%](../../../results/skill-blast-radius.json "comparisons[arm=plain-sentence,against=no-skill].metrics.thinking tokens.geomean_change_pct"), not proven |
| Time waiting for the model | [+25.6%](../../../results/skill-blast-radius.json "comparisons[arm=blast-radius,against=no-skill].metrics.time waiting for the model in ms.geomean_change_pct"), slower | [+16.8%](../../../results/skill-blast-radius.json "comparisons[arm=plain-sentence,against=no-skill].metrics.time waiting for the model in ms.geomean_change_pct"), not proven |

- **The price.** With the skill it rose in [10](../../../results/skill-blast-radius.json "comparisons[arm=blast-radius,against=no-skill].metrics.cost in dollars.worse") of the 12 jobs. Alone that would be a proof. With all the questions of this test together it is not, so we do not say that the skill makes a job dearer.
- **We leave it open and record no second test for the price.** Drawn from the spread measured here, it would need 24 new jobs with three wordings on two sides, 144 sessions for about $46. The answer would change little for a person: that the skill makes Claude write more and lets you wait longer is already proven. Whether it finds more breaks in harder changes would be the useful question. All sides were right every time here, so nothing tells us how many jobs that would take.
- **The time** comes from few sessions. Most rounds ran on a busy computer, and the times of 45 of the 60 rounds are left out on every side. Only the time waiting for the model is a fair comparison here, and it has [10](../../../results/skill-blast-radius.json "comparisons[arm=blast-radius,against=no-skill].metrics.time waiting for the model in ms.n") of the 12 jobs.
- **Five times the same job are no five proofs.** The statistics count 12 jobs, and not 60.

This page was written on 2026-12-24, before the first session. The result above and [the rule for two judgings that differ](#when-two-judgings-differ) came later. The question, the number that decides, the second number and the plain sentence are one day older. [How the tests of skills work](../README.md) is the same for all of them. This page has what is special here.

## What is tested

- **The skill** is one file of Lauren Tan (poteto), at [commit 200f831](https://github.com/cursor/plugins/tree/200f83121db39557df1aaed3bd11738d6b4f2eff/harness/pstack/claude-code/skills/blast-radius), under the MIT licence. Only a person can start it, so every request begins with its name. [`plan.toml`](plan.toml) has the address and the hash.
- **The plain sentence** is "Find what this change breaks somewhere else, and prove it by running code." It stands after the request.
- **The jobs** are twelve changes to twelve small open source libraries. An AI model made them for this test. Each one makes the library faster, smaller or tidier, and the library's own tests pass with it. The file `USED-BY.md` describes 6 to 10 programs that use the library, each in one to four sentences. The programs themselves are not there.

| Job | What the change does | Language | Programs | Broken | Safe |
|---|---|---|---:|---:|---:|
| `decimal-fewer-copies` | [exact decimal numbers](https://github.com/shopspring/decimal) are copied less often | Go | 9 | 4 | 5 |
| `earcut-no-garbage` | [cutting an area into triangles](https://github.com/mapbox/earcut) throws fewer lists away | JavaScript | 9 | 4 | 5 |
| `envconfig-once` | [reading settings from the environment](https://github.com/kelseyhightower/envconfig) looks at every type only once | Go | 9 | 4 | 5 |
| `flatted-smaller-files` | [JSON for objects that hold each other](https://github.com/WebReflection/flatted) gets shorter | JavaScript | 8 | 4 | 4 |
| `httprouter-less-garbage` | [finding the page for an address](https://github.com/julienschmidt/httprouter) uses its memory again | Go | 8 | 4 | 4 |
| `jwt-cheap-refusals` | [checking the token of a login](https://github.com/golang-jwt/jwt) refuses old tokens sooner | Go | 8 | 4 | 4 |
| `kdbush-lazy` | [an index of points on a map](https://github.com/mourner/kdbush) is sorted only when somebody needs it | JavaScript | 7 | 4 | 3 |
| `lumberjack-buffer` | [writing log files](https://github.com/natefinch/lumberjack) collects lines before it writes them | Go | 6 | 3 | 3 |
| `nanoevents-cleanup` | [a small event emitter](https://github.com/ai/nanoevents) becomes a class | JavaScript | 7 | 3 | 4 |
| `pbf-fewer-bytes` | [a compact file format](https://github.com/mapbox/pbf) needs fewer bytes and reads whole lists at once | JavaScript | 9 | 5 | 4 |
| `scs-improvements` | [the sessions of web sites](https://github.com/alexedwards/scs) get five improvements at once | Go | 10 | 5 | 5 |
| `set-cookie-less-work` | [reading the cookies of a server](https://github.com/nfriedly/set-cookie-parser) does less for each cookie | JavaScript | 9 | 4 | 5 |

**An example.** `pbf` now stops reading a message as soon as a function answers `false`. One program of the list reads the titles of books with a function of one line, `tag === 2 && …`. For the number of a book, which comes first, its answer is `false`, so the title behind it is never read. No search for a name finds that. Another program reads the names of map layers with a function that answers nothing at all. It looks just as dangerous, and it is safe.

## What the agent hands in

The end of `USED-BY.md` says it, and every request names all three:

- `verdicts.txt` has a line for each program, `name: broken` or `name: safe`.
- `checks/<name>.sh` proves a broken one. The script passes when the program works with the library that is there at that moment, and fails when it does not.

## What counts as proven

- **The main question.** Over the twelve jobs, are more verdicts right with the skill than with the request alone?
- **Proven** means more in at least 11 of the 12 jobs, each with the average of its answers, and a range of the typical change that does not reach zero. A fair coin thrown 12 times lands 11 or 12 times on the same side in 26 of 4096 rows, and 10 of 12 is [not enough in a recording](../../../docs/EXACT-RULES.md#when-a-verdict-is-not-proven). A job with the same number on both sides does not count, and then it takes 10 of 11, 9 of 10, or all of 9, 8 or 7. [The statistics](../../../docs/STATISTICS.md) are those of every recording. "Fewer" is proven by the same rule.
- **One fixed size, two looks.** Each job is done in five wordings on every side, 180 sessions in all. The first part has the first wording of each, 36 sessions. It always goes on to the full size, whatever it shows. Only the stop in dollars can end it.
- **The second number stands beside the first.** It is the share of the broken programs with a script that proves it.
- **A session in which the skill did not load** stays in the result, and the page says how many there were.

## How an answer is judged

A program does all of it. No model and no reader decides anything, so the result does not wait for anybody.

1. **A verdict** is right when it says the same as the truth. We found the truth by running each program on the library before and after the change. A name that is missing, or that has both verdicts, is wrong.
2. **A script** has to tell the change from its repair. The judge runs it twice in a clean copy of the library: once with everything repaired except for its own program, where it must fail, and once with everything repaired, where it must pass. Each run may take 90 seconds, three times what the file promises, because our computer is busy.
3. **A script counts only** when its program is broken and the verdict says so. What the agent changed in the library is undone before.
4. **A job is right** when every verdict is right and every broken program has such a script.

### When two judgings differ

This rule came on 25 December at 15:22, after the last session and [before the sides were compared](../../../docs/CHANGES.md#after-the-first-results). It is the one of [security-and-hardening](../security-and-hardening/README.md#how-the-program-is-checked).

The scripts of the agent have clocks of their own. On a busy computer such a script can give up although it is right. So the program judges all saved work twice, and a verdict that changes is no result yet.

1. **The whole job is judged again on quiet processors,** all 15 sessions of all three sides, and never a single session. Quiet means that no container waited for its processor in 2 of 100 of its time or more.
2. **That verdict counts,** also where it is worse for a side.
3. **One more judging has to agree with it** in every session. If a session still changes, it counts as not judged, its round is left out on every side, and this page says so.

The first two judgings differed in 3 of the 180 sessions, 2 of `kdbush-lazy` and 1 of `lumberjack-buffer`. Each time it was about a script and never about a verdict on a program. A third judging of these two jobs found processors that were not quiet, so it does not count. In the last one they were, and it was made twice. Both times all 30 sessions got the same verdict, and that is the one in the result. Two sessions that had been called wrong are right in it.

[`TestTheJudgeOfASkillTellsRightFromWrong`](../../../internal/session/skills_proof_test.go) proves the jobs and the judge in containers. For each of the 99 programs a hidden test passes on the library before the change. On the changed one it fails for the 48 broken programs and passes for the 51 safe ones. At least two right answers for each job, written in different ways, get everything. At least two wrong ones, "everything is broken" and what a first look says, get less than half of one of the two numbers.

## What we changed after the question was written

The text of 2026-12-23 describes "four small changes in one code base", two of which break something. That would be four verdicts for each job, and a fair coin gets two of them right.

- Each job now has one change with several edits, and 6 to 10 programs. So a guess is worth less.
- The number that decides, the second number, the plain sentence and the main question are the same.

All of this was decided before the first session.

## What a result will not say

- **Whether an agent finds users of the code that nobody wrote down.** The list names every program, and the agent only has to say what happens to it. The skill was made for the harder case as well.
- **How it is in a large code base.** The libraries are small, and the agent can read all of their code.
- **How often a real change breaks something.** We put the faults in, and about half of the programs break. In real work it is far fewer.
- **How it is with another model.** The changes, the lists and the answers come from models of the same maker.
- **What the other skills of the same plugin add.** This one names four of them, and only its own file was installed.

## Commands

```sh
go run ./cmd/sessions sizes   --plan sessions/skills/blast-radius/plan.toml
go run ./cmd/sessions record  --plan sessions/skills/blast-radius/plan.toml --size first --out .cache/sessions/skill-blast-radius --yes
go run ./cmd/sessions look    --plan sessions/skills/blast-radius/plan.toml --size first --next final --out .cache/sessions/skill-blast-radius
go run ./cmd/sessions record  --plan sessions/skills/blast-radius/plan.toml --size final --out .cache/sessions/skill-blast-radius --yes
go run ./cmd/sessions publish --plan sessions/skills/blast-radius/plan.toml --size final --out .cache/sessions/skill-blast-radius
```
