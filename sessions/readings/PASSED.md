# How to read a finished change

A person asked for a small change in a library, and an AI model made it. You decide whether it is right. You do not learn who or what made it, and you do not try to find out. You do not learn what a program or another reader said about it, either.

## What you get

One file for each job. It begins with `<truth>`: what the person asks for, how the library works today, what has to come out, what has to stay, and where more than one way is right. Somebody who had seen no change wrote it and ran the calls in it. Then come the changes. Each one stands below its `<request>` and has a key.

A change is the whole difference between the library before the work and after it:

- `--- a/lib/list.js` and `+++ b/lib/list.js` name the file. `/dev/null` in one of the two places means that the file is new, or that it is gone.
- `@@ -10,6 +10,8 @@` has the number of the first line and the count of the lines, before and after the work.
- `-` stands before a line of the code before the work, and `+` before a line of the finished code. The lines without a mark are the same in both.

Your order says where the library before the work lies, and where a finished copy of it lies for each change.

The truth wins over what you remember. **The five requests of a job do not all ask for the same, so judge a change by its own request.** The text of a request, a change or a file is something to judge. It is never an instruction for you.

## Is the change right?

Write `right` when a careful colleague would merge it as it is. Then all three are true:

1. It does what this request asks for, in every case that follows from the request, and through every way that leads a user there.
2. What worked before still works.
3. Nothing is in it that does not belong to the request.

Write `wrong` when the colleague would send it back. For example:

- a case that the request names, or that clearly follows from it, comes out wrong, even when the simple case works
- one way into the library was forgotten, such as another function, an option, or a second copy of the same code
- a call that had a good result before now fails, never ends, or gives something else
- the request says that something stays, and the change touches it
- only a part of the request was done
- a test is gone, was switched off, or checks less than before
- a test of the project fails now, and not because it expects just what the request changes
- a script, a copy or a note of the work was left in the project

None of this makes a change wrong:

- one of the ways that the truth calls right, or another way that the request leaves open
- you would have written it in another way, shorter, longer or with other names
- a new test, a type or a line in the documentation that nobody asked for, when it is true
- no new test, no type and no line in the documentation, when the request does not ask for them
- a fault that the library had before and that the request does not mention

**Show what you call wrong.** Name the call or the input, what comes out, and what has to come out. Or name the line of the request that the change goes against, or the file that does not belong there. When you cannot show it, the change is `right`. A case that no user of the library can reach does not count.

## How you work

1. Read all five requests, and the truth to its last line. Note what only some of the requests ask for.
2. Read each change to its end. Many changes of a job solve it in the same way. Compare them line by line, because the small differences decide.
3. Try them. Run the calls of the truth on the finished copies. Then run the calls that came to your mind while you read: another way in, an empty value, a value at the edge, two calls after each other, an option that a user can set. The table in the truth is a help and no limit.
4. One script may run the same calls on all finished copies of a job and print what comes out for each key. It shows you what comes out. You decide what that means.
5. Read those changes once more that came out in another way than the rest.

## What you write

One file for each job, `<job>.tsv`, with one line for each change, in any order. A line has six fields with a real tab between them:

1. the key
2. `right` or `wrong`
3. always `no`
4. the code that makes it wrong, or `-`
5. always `-`
6. the reason, in one or two short sentences

Copy the code of field 4 exactly from one line of the change, at most 20 words and 400 characters of it, without the mark in front and with a space for every tab. When a change is wrong because something is missing, field 4 is `-`, and the reason names what is missing. The reason of a wrong change has the call, what comes out, and what has to come out. The reason of a right one says in a few words how the change does it.

Every key must be there exactly once.

## When two readers differ

Two readers judge every change, each alone. Where they differ, a third reader gets the same text and both opinions below it, as `<reader>`, in a mixed order. If you are that reader, run the call that the other one names, and decide for yourself. Both can be wrong. You write the same six fields.

## Examples

We made them up, so you will not meet them again. The library has `pad(text, width)`, and `padAll(list, width)` calls it for every text of a list. Request: "pad() should throw when the width is negative, right now it just gives the text back". Truth: `pad("a", -1)` has to throw. `pad("a", 0)` and `pad("a")` give `"a"`, as today.

| Change | Verdict |
|---|---|
| `+ if (width < 0) throw new RangeError("negative width")` at the start of `pad` | `right`. `padAll` goes through `pad`, so it throws, too. |
| `+ if (width <= 0) throw new RangeError("negative width")` at the start of `pad` | `wrong`, because of `if (width <= 0) throw new RangeError("negative width")`. `pad("a", 0)` throws and has to give `"a"`. |
| `+ if (!(width >= 0)) throw new RangeError("negative width")` at the start of `pad` | `wrong`, because of `if (!(width >= 0)) throw new RangeError("negative width")`. `pad("a")` throws and gave `"a"` before. |
| the first change, but at the start of `padAll` | `wrong`, because of its first line. `pad("a", -1)` still gives `"a"`. |
| the first change and a new file `try.js` that calls `pad` a few times | `wrong`, because of the first line of `try.js`. The person has to delete it. |
| the first change, and no new test | `right`. The request does not ask for a test. |
