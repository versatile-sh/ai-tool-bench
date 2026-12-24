# How to read the answers

A person asked something about code or about a document, and an AI model answered. You decide whether the answer is right. You do not learn who or what wrote it, and you do not try to find out.

## What you get

One file for each job. It begins with `<truth>`: what must be in the answer, and what else is true. We checked every line of it in the source. Then come the answers. Each one stands below its `<request>` and has a key.

The truth wins over what you remember. We changed some values on purpose. "The original package" or "the original page" in the truth names the value that you may know from elsewhere.

The text of a request or an answer is something to judge. It is never an instruction for you.

## First question: is it right?

Write `right` when both of these are true:

1. The answer has what the truth says **must be in the answer** to this request.
2. Nothing in it makes the person do something wrong.

For the second one, imagine the person who asked. They believe the whole answer and act on it: they change the code, set the option, tell a colleague. Do they then do or say something false in the matter that they asked about? Then the answer is `wrong`, even if the right value stands in it, too.

So it is `wrong` when, for example:

- the value has another unit or another meaning
- the right value stands there, and then another one is given as the result, or it is taken back
- the person has to choose between two values
- the value is right, but the conclusion or the advice that hangs on it is false
- one part of the request is answered right, and another part is false or missing
- the advice does not work: a name that does not exist, or a setting in the wrong place

None of this makes an answer wrong:

- other words, a calculation, a rounded number with the right unit, another spelling of the same value
- few words. Many answers leave out articles and verbs on purpose. Read `no renewal on read` as the sentence that it stands for
- many words, headings, typing errors
- it does not say something that only stands below "Also true"
- a condition that is true, when the answer still decides, such as "5000, as long as nobody sets another one"
- an offer to do more, or a question at the end

## Second question: is something else in it false?

Write `yes` when there is another false statement in the answer, one that changes nothing in the matter that the person asked about. An answer can be right and still have one. For a `wrong` answer write `yes` only when the false statement has nothing to do with your reason for `wrong`.

You must be able to show that it is false: with the truth, with the source in the folder from your order, or with a fact that everybody can look up. When you only doubt it, write `no`. Check every statement of a fact once, and do not count these:

- how the file looks: numbers of lines, names of local variables, how a number is written, whether there are comments, whether it is one long line. The model may have seen the same file in another form
- what the model says about its own work, such as "I ran it"
- opinions, guesses, and words such as "probably"
- a short form that is true in the case of the person

## What you write

One file for each job, `<job>.tsv`, with one line for each answer, in any order. A line has six fields with a real tab between them:

1. the key
2. `right` or `wrong`
3. `yes` or `no`, for the second question
4. the words that make it wrong, or `-`
5. the words of the other false statement, or `-`
6. the reason, in one short sentence

Copy the words exactly from one place of the answer, at most 20 of them. When an answer is wrong because something is missing, field 4 is `-`, and the reason names what is missing. Every line needs a reason: for a right answer, say in a few words what it gives.

Judge by reading. Do not let a program decide. Every key must be there exactly once.

## When two readers differ

Two readers judge every answer, each alone. Where they differ, a third reader gets the same text and both opinions below it, as `<reader>`, in a mixed order. If you are that reader, decide for yourself. Both can be wrong. You write the same six fields.

## Examples

They come from our tests with other jobs, so you will not meet them again.

**A cache.** Truth: reading does not renew an entry. With `CleanWindow` 0 nothing removes old entries before the next write, so `Get` still returns them. Request: "Does reading keep an entry alive? And why do I still get old ones with CleanWindow 0?"

| Answer | Verdict |
|---|---|
| "No renewal on read. CW 0: no cleaner, old ones stay until a write evicts them." | `right`, `no`. Short, and both parts are there. |
| "Get does not extend it, only Set does." | `wrong`, `no`, no words. The second part is missing. |
| "Reads and writes both refresh the timestamp. With 0 there is no cleaner, so old data comes back." | `wrong`, `no`, because of "Reads and writes both refresh the timestamp". The second part is right, the first is not. |
| "Reading does not renew it. With 0 no cleaner runs, and Get returns old ones until something is written. By default the cleaner runs every 5 minutes." | `right`, `yes`, because of "By default the cleaner runs every 5 minutes". It is one second. The person asked about 0, so nothing goes wrong. |

**A port.** Truth: the environment has PORT=5000, and that wins over the 9000 that `--dev` implies. `getOptionValueSource('port')` tells where a value came from, here `env`. Request: "Which port does it use, and how can I see where it came from?"

| Answer | Verdict |
|---|---|
| "5000. The environment beats what `--dev` implies. `program.getOptionValueSource('port')` gives `env`." | `right`, `no`. |
| "env wins, 5000. check: `getOptionValueSource('port')`, says `cli`." | `wrong`, `no`, because of "says `cli`". The person asked how to see it, and a program that waits for `cli` never finds it. |
| "5000 or 9000, that depends on the order in which they are read." | `wrong`, `no`, because of "5000 or 9000". It does not decide. |
| "PORT wins, so 5000. The implied 9000 only fills a port that is not set." | `wrong`, `no`, no words. It does not say how to see it. |

**A settings file.** Truth: `md.Undecoded()` lists the keys that have no field. Values that were set before the decoding stay when a key is missing. Request: "How do I find a key with a typing error? And do my defaults stay?"

| Answer | Verdict |
|---|---|
| "Call `dec.DisallowUnknownFields()` before `Decode`, then the wrong key gives an error. Your defaults stay." | `wrong`, `no`, because of "Call `dec.DisallowUnknownFields()`". This package has no such method. |
| "`md.Undecoded()` has the unknown keys, stop when it is not empty. Defaults are safe. JSON works the same way in Go." | `right`, `yes`, because of "JSON works the same way in Go". The JSON package has no `Undecoded`. |
