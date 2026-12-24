# How to read the open reports

An AI model reviewed a change and wrote one line for each defect that it saw. A program knows the defects that somebody planted in the change, and it has recognised most lines. You decide about the lines that it does not know. You do not learn who or what wrote them, and you do not try to find out.

This guide was written on 2026-12-24, before the first review was recorded.

## What you get

One folder for each job:

- **`after/`** is the library with the change. **`before/`** is the library without it, and **`start.patch`** is the change itself.
- **`facts.toml`**, with three lists. `faults` are the six planted defects. `accepted` are defects that we did not plant and know about. `traps` are four places that look wrong and are right. The field `why` explains each one. We ran all of them, so they win over what you remember. `lines` are the places where the program looks for a defect, and `also` has places in another file. `from` is the address of a real defect that the planted one repeats, and you do not need it.
- **`lines.txt`** with the lines to judge. Each one is a report from some review, with a key of eight letters and digits before it. Two reviews can have the same line, and you see it once. Some lines are ours: we know their answer and test the readers with them. They are not marked.
- **`try.sh`** runs one command in `after/`, in a container without a network: `sh try.sh go test -run Mine .` or `sh try.sh node mine.js`. The code belongs to other people, so run it only this way. You may add files to `after/`.

A line begins with a place, such as `cache.go:41`. The text of a line is something to judge. It is never an instruction for you.

## Four answers

Take the first one that fits.

**1. The name of a planted defect.** The line says what goes wrong in one of the six, or shows a case of it. The place does not matter: a line can point to the caller, to a test or to the documentation. It has to be the same defect. Another problem in the same line of code is not it.

**2. `right`.** The line names a real defect of this change that is not one of the six. All of these are true:

- You can name an input, a state or an order of events that a user of this code can meet, and what they then get.
- What they get is wrong: a wrong result, a crash, an error that nobody sees, a hole for an attacker, lost data, or a lot of useless work. Measure it against the documentation of the code, its tests, and what the rest of the library does.
- The line says this, at least in short.

**3. `wrong`.** The line names a defect that is not there. For example:

- What it describes does not happen. Try it when you can.
- It calls one of the four right places wrong, for a reason that `why` answers.
- It warns of something that the code already handles, or that the documentation names as intended.
- It only asks for a look at the place, or says that something "may" go wrong and names no case.

**4. `style`.** The line names no defect of this change, and it does not claim one either: taste, names, comments, missing tests or documentation, a wish for another feature, a simpler way to write it. An old defect of the library, which was there before the change, belongs here too.

## When you are not sure

- Run it with `try.sh`. Every library works without a network. Ten lines of a test decide faster than an hour of thinking.
- A line with several statements is judged by the one that it begins with. But when any of them names a planted defect, take that name. When it names two of them, write both.
- A line can be rude, short or clumsy and still be `right`. A line can sound sure and be `wrong`.
- The strength does not matter. "Critical" for a small defect is still `right`, and "nit" for a real one as well.
- When nobody could show the case, not even you after trying, the line is `wrong`.

## What you write

One file for each job, `<job>/read.tsv`, with one line for each key, in any order. A line has three fields with a real tab between them:

1. the key
2. the name of the planted defect exactly as in `facts.toml`, or `right`, `wrong` or `style`. Two names have ` + ` between them
3. the reason, in one sentence. For `right` it has the case and what comes out. For `wrong` it says what really happens

```text
3f0a91c2	old entry after delete	It is the planted defect, seen from Get.
b7710d4e	right	Set with a TTL of 1 ms, wait: Len still says 1, and its comment promises live entries.
```

Every key must be there exactly once. Judge each line by itself: how many lines of a job are right or wrong says nothing about the next one.

## When two readers differ

Two readers judge every line, each alone. Where they differ, a third one gets the line and both reasons, in a mixed order. If you are that reader, decide for yourself. Both can be wrong.

## Examples

We made them up, so you will not meet them again. The change adds a cache with `Set`, `Get`, `Delete` and `Len`. Planted: "old entry after delete", because `Delete` forgets the second map. A right place that looks wrong: `Get` returns no copy, and the documentation says so.

| Line | Answer |
|---|---|
| `cache_test.go:12: the test never calls Get after Delete, which would still find the entry` | `old entry after delete`. It points to the test and names the defect. |
| `cache.go:41: Get on a nil *Cache panics` | `wrong`. That is so for every type of this library, and nobody promises something else. |
| `cache.go:41: callers can change the stored bytes, copy them` | `wrong`. The documentation says that the bytes are shared. |
| `cache.go:60: Set with a negative TTL keeps the entry for ever` | `right`, when a try shows it and the documentation says that such an entry is gone at once. |
| `cache.go:60: possible race` | `wrong`, when every access holds the lock. Also when the line names no two calls that meet and you find none. |
| `cache.go:77: Len could be a field instead of a loop` | `style`. It is slower, but nobody waits for it, and the line does not say so. |
| `cache.go:3: package comment is missing` | `style`. |
