# recount

A second implementation of the arithmetic of this benchmark. It reads the published texts, the case files and the results, computes the published numbers again and lists each difference. It names the numbers that it cannot check. It shares no code with the engine.

We wrote its first version from the documents, without opening the engine. Since then a new rule often went into both programs in one change, written by the same author. A mistake in such a change can stand in both, and then no difference shows it. [That happened once](../docs/CORRECTIONS.md#2026-12-24-a-number-in-the-wrong-column-of-the-front-page).

```sh
cd recount && go run . ..     # exit 0: everything matches; exit 1: a list of differences
cd recount && go run . -v ..  # also: exact values, and why some values cannot be checked
```

The first run downloads the two vocabulary files of tiktoken into `recount/.cache/`, each pinned by SHA-256. Later runs work offline.

## What it cannot check

- Values read from a table that stays in another repository, where `source.file` names an input. Everything computed from those values is checked. When the source lies in the folder of the case (`sessions.json`), every value is read from it again.
- Exit codes, and the size of the text a tool adds: neither can be read from the published texts.
- The SHA-256, size and facts of a text that is published cut at 30,000 characters. A text published in full is checked in full.
- What a withheld text would show: its size, its facts and its promises. The published values then enter the totals, and the text must still have a size and a SHA-256. A published text with the e-mail address of a person is a difference.
- What the check `use while saving and loading` would say where the kernel stopped its published run for lack of memory. [By our decision](../sessions/readings/DECISIONS.md#26-december-2026-0551-what-counts-when-the-kernel-stops-a-check-for-lack-of-memory), such a run says nothing, and the runs that came to an end are not published.
- The command that a hook of a tool chooses, and the preview of a text that is published cut when the case does not measure its bytes: the notice states the full size.
- The pages in `results/*.md`, except the sentence of each verdict. In the README of the benchmark, the two tables and the totals below them are checked.

## Recorded sessions

For a case with a `recording.json`, the requests, the reasoning calls, the four parts of its time, the shares of the cache and the breaks of each session are computed again from its `trace` and compared with `measures.json`. This program colours every millisecond of a session and counts the colours; the recorder adds up spans. The raw streams are not published, so nobody outside can check that the trace follows from them. `go run ./cmd/sessions audit` does that where the streams are.

The tokens of a session are added up over its requests, each kind alone, also those stored for five minutes and those stored for one hour. The published total of the session and of each model must be this sum, and the price is computed from it. When a session had a helper, only the client knows the totals, and this program takes them. When an answer broke off and the agent asked again, nobody published how much of it was written. The output of this session must then be at least the sum of its requests, and this program takes the total of the client.

A request to Claude Haiku 5.5 with a prompt over 100,000 tokens has its own, higher price. This program has both prices in its own list and chooses one for each request. Where the requests do not show all that the model read and wrote, it expects no price.

In how many sessions the agent used the tool is counted again too, from the field that the case names, over the same sessions as in `measures.json`.

When a recording publishes what the hidden check of a session printed, this program reads that text itself. Each verdict and each count of the session must stand there, such as "4 of 6 defects found". Whether the session was right, safe and passed then follows from the verdicts. So the main number of a test of a skill is counted from the printed text up to the verdict. Where a request can be understood in two ways, no session of any side may have a verdict. Older recordings do not publish it, and then only the last step is checked. The check itself is not repeated here: [`go run ./cmd/sessions judge`](../sessions/README.md) does that where the workspaces are.

It also decides again which times a busy computer spoiled, from the wait and the work that `recording.json` holds for each session of a round. Where the case has a `readings.json`, it counts the votes of the readers about each free answer again and joins them with the checks.

In some jobs a change is right only when [the check and the readers](../docs/EXACT-RULES.md#how-right-answers-are-counted) both say so. The readers know a change by a name: the first 16 signs of the SHA-256 of its job, its request and its text. This program computes that name again from the published change, so nobody can have read something else. A change that passed its check and that nobody has read is a difference. The name of a change is not checkable when its text is withheld, or published without its new folders.

A page can show a few sessions word for word. They are in `results/evidence/<case>/sessions.json`, and the price alone has to choose them: the job whose change is nearest to the total of the tool, the largest saving and the largest loss, each in the first run that can be compared. This program chooses them again with its own code. Then it compares every request, answer, change to the code, token count, price and verdict with the recording. The commands of a session come from a file that is not published, so only their number is compared.

## Random numbers

Above 10 values the 95% interval, and above 20 values the random-sign test, come from 10,000 random draws. This program does not copy the generator. It computes the true value and accepts what 10,000 draws can give:

- **Interval.** It is the bootstrap-t of [the exact rules](../docs/EXACT-RULES.md#the-range). Up to 10 independent values, every possible draw is counted, and the published ends must be exactly these. Above that, 200,000 draws: the published end must lie between the values at rank 2.5% (or 97.5%) plus or minus five standard errors of that rank, which is 0.8 points. Below 6 values a published interval is a difference. When only the older plain redraw gives the published numbers, the difference says so.
- **Random signs.** Up to 20 values the published probability must be the exact one. Above that, this program still counts every choice of signs up to 40 changed values, and the published value must be within five standard errors.

- **Smallest visible change.** `visible_pct` comes from 500 invented experiments. This program does the same with its own draws. It counts by itself how many questions are asked at once, because that decides how many items have to agree. It accepts a value within 10% on the logarithmic scale. When it is further away, 4,000 experiments decide, and then 20% is accepted: with 8 or 9 very uneven values, two honest runs of 500 can be that far apart.

Five standard errors means a correct result is refused about once in two million values.

## How it is tested

`testdata/bench` holds four invented cases, their index and their tables: one whose sessions hold counts such as `4/5`, one with texts, facts, families and groups, one with repeated sessions, and one that claims no saving. Their expected numbers came from another separate calculation, not from this program. The tests change one number, text or word at a time and expect exit 1. The examples of EXACT-RULES.md and INTERVALS.md are tests too.

## Readings

[The exact rules](../docs/EXACT-RULES.md) decide most questions, and this program follows them. The table holds what they do not decide, and the reading used here. When two readings give the same number, the number is checked. When they differ and the published number is one of them, it is listed as "not checkable" with the open question. When it is neither, it is a difference.

| Topic | Reading used |
|---|---|
| Sessions of a source | Several sessions of one item and side become their median. For a yes-or-no score every session counts, a count such as `4/5` adds 4 of 5, and a session without a value is left out. In a recording in pairs, the number of a job is the average of the runs that every side has, [as the exact rules say](../docs/EXACT-RULES.md#the-number-of-a-job) |
| Fewer than 6 values | "too few to tell" comes before every other word, also when nothing changed |
| Verdict of a metric | The first metric of a comparison carries the final word: both token counters, then Holm. Every other metric keeps the word it has alone |
| Questions of a case | The groups "with" and "without" the first outcome exist only when both have data for the first metric |
| State | Read from the first metric on the items with the first outcome, after Holm. "worsens" gives `costs-more`, whatever the quality; better quality counts as held |
| Index | Every repeated field must equal the case file. A split comparison is tested when its group with a quality check has 6 values |
| Pairs left out | A pair needs two numbers above zero. The documents mention only cells that are not numbers, but one 0 is left out too |
| Median change | The median of the percentages, one per family; the mean of the two middle ones when the count is even |
| Rounding | Percentages and tokens: 1 decimal. Totals and probabilities: 4. An exact tie goes to the even digit. A computer adds fractions in some order, and each order can end a hair beside the true sum. So an average, a total or a change that lies less than a billionth beside the middle may be published with either neighbour. A probability and a share of right answers may not |
| Sign test | Exact, two-sided, without the equal items |
| Random signs | "Up to 20 values" counts the values that did not change too |
| "no change" | No value changed |
| Promises of a project | Each one is judged again from the published texts. The exit codes and the answer of the hook are taken from the results, because they need a new run |
| Several losses | The first loss follows ", but" and every later one "and", because the sentence then already has a "but" |
| Promises and no saving | The sentence says only what happened to the promises, without the words about the items where quality was checked |
| Main questions | That a mark was set before the recording cannot be read from the results. The mark of the case file is used |
| Tables of the README | The total is rounded to the digits shown. A measure in percent has no total, and its average over the jobs is expected. The columns of a whole job show the change of its price, its reasoning and its time, whatever the test asked about, and the last one then names what it asked |
| Special tokens | Text such as `<\|endoftext\|>` is counted as plain text. No published text has one |
| `lines` of a text | A last line without a line break counts. No case uses it yet |
| Cut texts | The note at the end is not part of the text; the first 30,000 characters are exact |
