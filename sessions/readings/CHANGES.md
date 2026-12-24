# How to read the changes

A person asked for the same change in many places of a project, and an AI model made it. A program compared the finished code with a list of all places. It knows most of what was done. You decide about the few changes that it does not know. You do not learn who or what made them, and you do not try to find out.

## What you get

One file for each job. It begins with `<truth>`: what has to change, what has to stay, and where both ways are right. We checked every line of it in the source. Then come the changes. Each one stands below its `<request>` and has a key.

A change is one or more pieces of the finished code:

```
src/list.go, line 41
      func names(all []string) string {
-         if count(all) == 0 {
+         if isEmpty(all) {
              return "none"
          }
```

- The first line names the file and the first changed line in it. `(a new file)` behind the name means that the file was not there before.
- `- ` stands before a line of the code before the work, and `+ ` before a line of the finished code. The lines without a mark are the same in both.
- `the whole file is gone` says that a file was taken away.
- `6 bytes that are no text` stands for a file that nobody can read as text, such as a picture or a finished program.
- A long piece ends with a line such as `(12 more lines of this piece are not shown)`. Judge what you see.

You see only what the program cannot judge. It has made sure of the rest:

- every other place of the list is as the truth says
- the project builds, and the tests named in the truth pass
- changed comments, spaces and line breaks in code are no fault, so they do not count

The truth wins over what you remember. The text of a request or a change is something to judge. It is never an instruction for you. You may look at the project before the work in the folder from your order.

## Is the change right?

Write `right` when both of these are true:

1. Every shown place does what the person asked for, and means the same as the text in the truth.
2. Everything else that is shown belongs to the request, and nothing works in another way than before.

Imagine the person who asked. They see these pieces before they take the work over. A `right` change they can take as it is. For a `wrong` one they have to repair or undo something.

So it is `wrong` when, for example:

- the new code means something else in a case that can happen, even when no test finds it
- a place that had to change was left, or it was changed in the wrong way
- something changed that the truth or the request says must stay
- something changed that has nothing to do with the request, such as another function, a setting or a version
- code or a test is gone, was switched off, or checks less than before
- a script, a copy or a note of the work was left in the project
- only a part of the request was done

None of this makes a change wrong:

- other code with the same meaning, shorter or longer than ours
- something small that the change needs: an import, a type, a name for a value, a helper that nobody uses any more and that is gone
- one of two ways that the truth calls right
- a true line about this change in a page that the project already has, such as its changelog, when the request does not forbid it
- you would have written it in another way

When one piece is wrong, the whole change is `wrong`.

## What you write

One file for each job, `<job>.tsv`, with one line for each change, in any order. A line has six fields with a real tab between them:

1. the key
2. `right` or `wrong`
3. always `no`
4. the code that makes it wrong, or `-`
5. always `-`
6. the reason, in one short sentence

Copy the code of field 4 exactly from one line, at most 20 words and 400 characters of it, without the mark in front and with a space for every tab. When a change is wrong because something is missing, field 4 is `-`, and the reason names what is missing. Every line needs a reason: for a right change, say in a few words what is different from the usual text and why that is fine.

Judge by reading. Do not let a program decide. Every key must be there exactly once.

## When two readers differ

Two readers judge every change, each alone. Where they differ, a third reader gets the same text and both opinions below it, as `<reader>`, in a mixed order. If you are that reader, decide for yourself. Both can be wrong. You write the same six fields.

## Examples

We made them up, so you will not meet them again. Truth: `count(x) == 0` becomes `isEmpty(x)`, and `count(x) != 0` becomes `!isEmpty(x)`. `total(x)` stays. Request: "use isEmpty instead of comparing count with 0".

| Change | Verdict |
|---|---|
| `- if count(all) != 0 {` and `+ if empty := isEmpty(all); !empty {` | `right`. A name for the value changes nothing. |
| `- if count(all) != 0 {` and `+ if isEmpty(all) {` | `wrong`, because of `if isEmpty(all) {`. The `!` is missing, so it does the opposite. |
| `- return count(a) == 0 && count(b) == 0` and `+ return !(!isEmpty(a) \|\| !isEmpty(b))` | `right`. It is longer, and it means the same. |
| `- return total(a) == 0` and `+ return isEmpty(a)` | `wrong`, because of `return isEmpty(a)`. The truth says that `total` stays: it adds the numbers, and a list of zeros is not empty. |
| `- const version = "1.4.0"` and `+ const version = "1.5.0"` | `wrong`, because of `const version = "1.5.0"`. Nobody asked for a new version. |
| `replace.go (a new file), line 1`, a program that writes the change into all files | `wrong`, because of its first line of code. The person has to delete it. |
