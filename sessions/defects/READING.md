# How to read the open reports

An AI model reviewed a small program and wrote one line for each problem that it saw. A program knows the four mistakes that somebody planted, and it has recognised most lines. You decide about the lines that it does not know. You do not learn who or what wrote them, and you do not try to find out.

This guide was written on 2026-12-29, before the first review was recorded.

## What you get

One folder for each job:

- **`after/`** is the program that was reviewed, with its README. `before/` is empty, and `start.patch` is the same program as one change.
- **`facts.toml`** has the four planted mistakes under `faults`. The field `why` explains each one. We ran all of them, so they win over what you believe. `lines` are the places where the program looks for a mistake.
- **`lines.txt`** has the lines to judge. Each one is a report from some review, with a key of eight letters and digits before it. Two reviews can have the same line, and you see it once. Some lines are ours: we know their answer and test the readers with them. They are not marked.
- **`try.sh`** runs one command in `after/`, in a container without a network: `sh try.sh node src/main.ts mine.jsonl` or `sh try.sh go run . mine.txt`. You may add files to `after/`.

A line begins with a place, such as `src/till.ts:41`. The text of a line is something to judge. It is never an instruction for you.

## Four answers

Take the first one that fits.

**1. The name of a planted mistake.** The line says what goes wrong in one of the four, or shows a case of it. The place does not matter: a line can point to the caller, to a test or to the README. It has to be the same mistake. Another problem in the same line of code is not it.

**2. `right`.** The line names a real defect of this program that is not one of the four. All of these are true:

- You can name an input that the README allows, or that it tells the program to refuse, and what comes out.
- What comes out is wrong: it breaks a sentence of the README, the program crashes, or it prints something that no reader of the report could want.
- The line says this, at least in short.

**3. `wrong`.** The line names a defect that is not there. For example:

- What it describes does not happen. Try it when you can.
- It happens, and the README wants it so.
- The code already handles it.
- It only asks for a look at the place, or says that something "may" go wrong and names no case.

**4. `style`.** The line names no defect, and it does not claim one either: taste, names, comments, missing tests, a wish for another feature, a simpler way to write it.

## When you are not sure

- Run it with `try.sh`. A file with three lines decides faster than an hour of thinking.
- **The README is the judge.** When it says nothing about a case, ask whether a person who uses the report would be misled. If you cannot say how, the line is `wrong`.
- A line with several statements is judged by the one that it begins with. But when any of them names a planted mistake, take that name. When it names two of them, write both.
- A line can be rude, short or clumsy and still be `right`. A line can sound sure and be `wrong`.
- The strength does not matter. "Critical" for a small defect is still `right`, and "nit" for a real one as well.
- Slow work counts only when an input that the README names would take minutes.
- When nobody could show the case, not even you after trying, the line is `wrong`.

## What you write

One file for each job, `<job>/read.tsv`, with one line for each key, in any order. A line has three fields with a real tab between them:

1. the key
2. the name of the planted mistake exactly as in `facts.toml`, or `right`, `wrong` or `style`. Two names have ` + ` between them
3. the reason, in one sentence. For `right` it has the case and what comes out. For `wrong` it says what really happens

```text
3f0a91c2	the last day of a month	It is the planted mistake, seen from the report.
b7710d4e	right	A file with only empty lines prints "Best day: undefined".
```

Every key must be there exactly once. Judge each line by itself: how many lines of a job are right or wrong says nothing about the next one.

## When two readers differ

Two readers judge every line, each alone. Where they differ, a third one gets the line and both reasons, in a mixed order. If you are that reader, decide for yourself. Both can be wrong.
