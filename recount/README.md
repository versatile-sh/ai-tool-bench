# recount

A second, independent implementation of the arithmetic of this benchmark. It reads the published texts, the case files and the results, computes every number again and lists each difference. It was written from the documents, without opening the engine.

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
- The command that a hook of a tool chooses, and the preview of a text that is published cut when the case does not measure its bytes: the notice states the full size.
- The pages in `results/*.md`, except the sentence of each verdict. In the README of the benchmark, the two tables and the totals below them are checked.

## Random numbers

Above 10 values the 95% interval, and above 20 values the random-sign test, come from 10,000 random draws. This program does not copy the generator. It computes the true value and accepts what 10,000 draws can give:

- **Interval.** It is the bootstrap-t of [INTERVALS.md](../docs/INTERVALS.md). Up to 10 independent values, every possible draw is counted, and the published ends must be exactly these. Above that, 200,000 draws: the published end must lie between the values at rank 2.5% (or 97.5%) plus or minus five standard errors of that rank, which is 0.8 points. Below 6 values a published interval is a difference. When only the older plain redraw gives the published numbers, the difference says so.
- **Random signs.** Up to 20 values the published probability must be the exact one. Above that, this program still counts every choice of signs up to 40 changed values, and the published value must be within five standard errors.

- **Smallest visible change.** `visible_pct` comes from 500 invented experiments. This program does the same with its own draws, and accepts a value within 10% on the logarithmic scale. When it is further away, 4,000 experiments decide, and then 20% is accepted: with 8 or 9 very uneven values, two honest runs of 500 can be that far apart.

Five standard errors means a correct result is refused about once in two million values.

## How it is tested

`testdata/bench` holds four invented cases, their index and their tables: one whose sessions hold counts such as `4/5`, one with texts, facts, families and groups, one with repeated sessions, and one that claims no saving. Their expected numbers came from another separate calculation, not from this program. The tests change one number, text or word at a time and expect exit 1. The examples of METHOD.md and INTERVALS.md are tests too.

## Readings

"The exact rules, for somebody who counts again" in [METHOD.md](../docs/METHOD.md) decides most questions, and this program follows it. The table holds what it does not decide, and the reading used here. When two readings give the same number, the number is checked. When they differ and the published number is one of them, it is listed as "not checkable" with the open question. When it is neither, it is a difference.

| Topic | Reading used |
|---|---|
| Sessions of a source | Several sessions of one item and side become their median. For a yes-or-no score every session counts, a count such as `4/5` adds 4 of 5, and a session without a value is left out |
| Fewer than 6 values | "too few to tell" comes before every other word, also when nothing changed |
| Verdict of a metric | The first metric of a comparison carries the final word: both token counters, then Holm. Every other metric keeps the word it has alone |
| Questions of a case | The groups "with" and "without" the first outcome exist only when both have data for the first metric |
| State | Read from the first metric on the items with the first outcome, after Holm. "worsens" gives `costs-more`, whatever the quality; better quality counts as held |
| Index | Every repeated field must equal the case file. A split comparison is tested when its group with a quality check has 6 values |
| Pairs left out | A pair needs two numbers above zero. The documents mention only cells that are not numbers, but one 0 is left out too |
| Median change | The median of the percentages, one per family; the mean of the two middle ones when the count is even |
| Rounding | Percentages and tokens: 1 decimal. Totals and probabilities: 4. An exact tie goes to the even digit |
| Sign test | Exact, two-sided, without the equal items |
| Random signs | "Up to 20 values" counts the values that did not change too |
| "no change" | No value changed |
| Promises of a project | Each one is judged again from the published texts. The exit codes and the answer of the hook are taken from the results, because they need a new run |
| Several losses | The first loss follows ", but" and every later one "and", because the sentence then already has a "but" |
| Promises and no saving | The sentence says only what happened to the promises, without the words about the items where quality was checked |
| Main questions | That a mark was set before the recording cannot be read from the results. The mark of the case file is used |
| Tables of the README | The total is rounded to the digits shown |
| Special tokens | Text such as `<\|endoftext\|>` is counted as plain text. No published text has one |
| `lines` of a text | A last line without a line break counts. No case uses it yet |
| Cut texts | The note at the end is not part of the text; the first 30,000 characters are exact |
