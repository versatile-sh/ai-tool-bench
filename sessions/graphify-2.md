# Graphify as Setsuzoku calls it

**Result, added after the recording.** On what breaks when a function changes, an answer with Setsuzoku was typically 14.7% cheaper than without a tool, and 109 of 120 answers were right against 96. On who calls a function, its saving is not proven. Setsuzoku is ours: we wrote it, and we measured it here.

[Graphify](https://github.com/Graphify-Labs/graphify) makes a map of a code base, and [it made answers cheaper](../results/graphify-sessions.md) in our first recording. There it wrote 1,700 characters of its own into the project and spoke at every search. [Setsuzoku](https://github.com/versatile-sh/setsuzoku) calls the same map in another way: two short sentences at the start of a session. So this way has to win by itself before Setsuzoku may switch it on.

**Published so far:**

<!-- table: published -->
- [What breaks when a function changes, and how one function reaches another, with a map of the code](../results/graphify-2.md)
- [Who calls a function, with a map of the code](../results/graphify-2-callers.md)
<!-- /table -->

**The result in numbers.** Where the questions fit, an answer with Setsuzoku was typically 14.7% cheaper than without a tool (95% range 11.5% to 18.6%), in all 15 code bases, and 109 of 120 answers were right against 96. With Serena an answer was 20.8% dearer and with tokensave 26.8% dearer. Where the questions do not fit, who calls a function, the price with Setsuzoku changed by -4.0% (-7.5% to -0.6%) with 112 right answers against 113: no harm is shown, and no saving is proven. So every condition below for switching the map on holds. The pages of the two cases have the rest: [what breaks and how one function reaches another](../results/graphify-2.md), [who calls a function](../results/graphify-2-callers.md).

This page was written before the first session. [`graphify-2.toml`](graphify-2.toml) and [`graphify-2-callers.toml`](graphify-2-callers.toml) are the two plans.

**Setsuzoku is ours.** We wrote it, we wrote the two sentences, and we measure them. Therefore the limits below are fixed now, and the author of the sentences read none of the questions.

## What is compared

| Side | What is added |
|---|---|
| `no-tool` | nothing |
| `setsuzoku` | Setsuzoku 0.1.0 with Graphify 0.9.133, its map of the code, and this text at the start of the session |
| `serena` | Serena 2.1.0 as a server beside Claude, with its index of the code. It asks a language server |
| `tokensave` | tokensave 7.19.1 as a server beside Claude, with its index of the code |

> This code has a map of its calls. Ask it before you search, but only for what breaks when a function changes, so its callers and theirs (`graphify callers NAME --depth 2`), and how one function reaches another (`graphify chain FROM TO`). For everything else search as usual.

**Claude decides whether a question fits.** No program looks at the question.

**Serena and tokensave are other tools with an index of the code.** They get the same questions at the same moment, and they share the side without a tool. Each is compared only with that side, never with another tool, and by the same limits. Only [Setsuzoku has to do more](#setsuzoku-has-to-do-more). [Serena](graphify-serena/side.toml) and [tokensave](graphify-tokensave/side.toml) say in their files how they are installed. We checked both without a model: the agent sees their tools, one call gets its answer from the index, and no file of the project changes. Serena is GPL, so the saved sessions hold the length and the SHA-256 of its own texts in place of the texts.

## The two plans

| | First plan | Second plan |
|---|---|---|
| File | `graphify-2.toml` | `graphify-2-callers.toml` |
| Questions | 60: what breaks when a function changes, and how one function reaches another | 60: who calls a function |
| **What they are for `setsuzoku`** | **they fit:** the text tells Claude to ask the map | **harm:** the text tells Claude to search as usual |
| **What they are for `serena`** | **they fit:** it finds the places that use a function, and Claude can repeat that level by level | **they fit:** it is the same call, once |
| **What they are for `tokensave`** | **they fit:** it has tools for what a change breaks and for callers in depth | **they fit:** it has a tool for exactly that |
| Code bases | 15, with 4 questions each | the same 15, with 4 questions each |
| Wordings of a question | 2 | 2 |
| Sessions of all 4 sides | 480 | 480 |
| In the first part of the recording | 240 | 240 |
| List price of all 4 sides | about $58 | about $48 |

**What a question is for another side** has to stand in this table before the first session: it fits, or it shows harm. Nobody may choose that after a result.

The prices come from the sessions of the same kinds of question in the first recording: 12.1 and 10.1 cents, without the help of a cache that another session had filled.

## What counts as proven

**The saving is proven in a plan whose questions fit** when an answer is cheaper in at least 13 of the 15 code bases, the whole range of the typical change is below zero, and no loss of right answers is proven.

**No harm is shown in a plan whose questions do not fit** when the whole range of the price change stays below +5%, and no loss of right answers is proven.

**One fixed size, two looks.** The first look comes after the first wording of all 120 questions, 480 sessions. The second one comes at the end, after all 960. There is none between them, and at each look both plans are read together. The first part always goes on to the full size, whatever it shows. Each look has the limit of 2.5 of 100, [as in all our recordings](../docs/EXACT-RULES.md#when-the-two-looks-disagree).

**What the first look can say:** that a saving is proven for questions that fit, or that a tool loses right answers. It never says "no harm", and it never says that the answers stayed as often right. So it switches nothing on. [The complete recording decides alone](../docs/EXACT-RULES.md#when-the-two-looks-disagree), and its page takes the place of the first one.

**Setsuzoku switches the map on only when both hold** in the complete recording. If one of them does not hold, the map stays off, and we do not look for a better text and try again.

### Setsuzoku has to do more

Written on 25 December 2026 at 07:15, before the first session. The files of both cases mark Setsuzoku with `ours`, and [our own ways have to do more](../docs/EXACT-RULES.md#our-own-ways-have-to-do-more) than tools of other people. So two more things have to hold in the first plan, or the map stays off:

1. **At least as many right answers with Setsuzoku as without a tool.** One less is a "no", even when no loss is proven.
2. **At least the saving of the best other tool.** If the saving of Serena or tokensave is proven there and it is larger, Setsuzoku is not switched on.

**Why, when Graphify is not ours.** The map is the work of other people, and we changed nothing in it. But we wrote the two sentences at the start of a session, and we chose when they tell Claude to call the map. So Setsuzoku is judged as our own work, and nobody has to wonder whether we judge ourselves more gently.

**What stays the same.** The verdict of each plan follows the limits above for every tool. In the second plan the question for Setsuzoku is still harm, with the limit above.

### Why these limits

**Why 13.** It is [the limit of the first recording](graphify.md#what-counts-as-proven): a fair coin gives 13 or more of 15 to one of the two sides in 0.7 of 100 recordings, and with 12 it would be 3.5. Our limit for a main question is 2.5. A code base that moves by less than 1% counts for neither side, and then the number is another one.

**More tools do not change the 13.** Every tool is compared only with the side without a tool, and each comparison is a main question. [Our correction](../docs/EXACT-RULES.md#which-questions-holm-corrects-together) multiplies the 0.7 by the number of tools: with three it is 2.2 of 100, still below 2.5. With four it would be 3.0, so a fourth tool does not fit into this recording. A tool for which the questions of both plans fit gets two answers, one for each plan, and each stands for its own kinds of question only.

**Why two wordings for the harm.** We calculated it from the first recording: with one wording, a tool that does no harm at all stays below +5% in about 63 of 100 recordings, and with two in about 90. That uses how much the prices of two equal sides moved there, and it is a rough estimate.

**Right or wrong** is decided by readers who see no side, [as in the first recording](graphify.md#who-decides-whether-an-answer-is-right).

## The questions

**The code bases** are the next ones of GitHub's list by stars that fit the rule of the first recording. None was used for Graphify before. [Every one that was passed over](graphify-2-draw/chosen.md) stands there with its reason.

**A program drew the questions, and a language server gave the right functions,** as in the first recording.

**The wordings** come from an author who knew neither the two sentences nor how Setsuzoku works. Nobody else reads them before the recording, except the two people who check the answers.

**An earlier way failed on them.** Setsuzoku first had a list of phrases, such as "who calls it, and who calls those", and handed over the map when a question fitted. We counted that with the program alone, without a session: it found 9 of the first 64 wordings. Nobody read them for that, and we gave the list up in place of making it longer. So the wordings are still unknown to the author of the two sentences.

## How a session gets Setsuzoku

[`install.sh`](graphify-setsuzoku/install.sh) does what a person does: add Graphify, switch the two kinds of question on, and `setup`. Setsuzoku checks the hash of every download itself.

- **The map is ready before the clock starts.** A person does not have that: the first question in a project waits for three seconds, and then Claude often has to search as usual. So this recording is about the second question in a project. The first one can gain nothing.
- **No container inside the container.** Setsuzoku starts Graphify with Docker, and a session is a container already. [A stand-in for `docker`](graphify-setsuzoku/bin/docker) runs the same call with the same Python and the same files, without a network. What is missing is the start of a container, and that the project cannot be written. So nobody may read a time from this recording as the time of a person. After each answer we look whether the code changed.
- **We checked the way without a model.** In [`TestSetsuzokuSaysWhenToAskTheMapAndTheMapAnswers`](../cmd/graphify/setsuzoku_test.go) a script plays the model. The two sentences arrive, both commands get their answer from the map, no file changes, and the side without a tool has neither.

## What the readers got

An answer often ends with how it was found, for example "the call graph missed line 307". That tells which side wrote it. So the readers got other words for it: [a list of exchanges](readings/reword/graphify-2.tsv) turns the name of a tool, "call map", "code graph" and "language server" into "search", the same way for every side. Sentences about the setup of a tool, which answer nothing that was asked, were left out. **The published answers stay as they were written.** `readings.json` of each case names the list and the pattern. Of the 963 recorded answers of both plans, 271 reached the readers with such a change, all sides counted together.

Three of the recorded answers are a second attempt at a round, and [the recorder's rule](../docs/EXACT-RULES.md) says which attempt counts.

An answer can still show that its agent had a tool, for example by the name of a command. We made this list after the recording and before anybody had seen a side, a price or a verdict.

## What this does not say

- Nothing about changes of code. Every job is a question. A recording with Setsuzoku as one more side of all our jobs comes after this one.
- Nothing about the first question in a project, or about the time to make the map.
- Nothing about other kinds of question than these three.
- Nothing about other models. One agent, one model and one effort are used.
- Nothing about private code. These projects are famous, and the model can answer a part from memory, on both sides alike.
