# Two sentences for a review that reports only defects

In [an earlier test](../skills/code-review-and-quality/README.md) Claude Haiku 5.5 reviewed twelve changes. With one plain sentence after the request, a larger share of its reports was right: 95 of 100 in an average review, and 83 with the request alone. It found no more of the planted defects. That was the second question of that test, and it was not our sentence that ran. We have written two sentences of our own. Do they do the same?

**Published so far:**

<!-- table: published -->
Nothing.
<!-- /table -->

This page was written on 29 December 2026, before the first session.

**We have an interest in the answer.** We wrote the sentences and want to offer them in Setsuzoku, a program of ours. So the rules stand here first.

**The reviews come from Claude Haiku 5.5.** Most of our recordings use Claude Sonnet 5.6. In the earlier test Sonnet had named nearly every defect, and too little was left for a sentence to add. **So nothing here says anything about Sonnet.**

## What is compared

| Side | What is added |
|---|---|
| `no-tool` | nothing |
| `defects` | the request ends with `+defects`, and a hook gives Claude these words beside it: |

> Only defects: for each, name an input and the wrong result that it gives, and look first whether the project wants it so. Nothing about style.

In Setsuzoku a person writes `+defects` at the end of a request. [A hook of two files](../defects-hook) hands over what Setsuzoku hands over, and nothing of ours is installed. No other sentence and no skill is compared here.

## The jobs

Twenty-four small programs, sixteen in TypeScript and eight in Go. Each one reads a file and prints a report, and its README says what the report has to say. The programs come from two other tests of ours, [one about messages](../skills/typescript-best-practices/README.md) and [one about slow programs](../skills/performance-optimization/README.md). There they are unfinished or slow. Here each one is finished and fast, and **four mistakes were planted in it** for this test. In each of them the program prints something that its README does not allow. The tests of the project pass all the same.

Each program is reviewed in five wordings. All 120 requests ask for a file `review.txt` with one line for each problem, and for the file and the line of code in front of it.

| Job | The program is about | Language | Lines | Its four mistakes |
|---|---|---|---:|---|
| `address-merge` | the address lists of a club | Go | 215 | people who are joined by a later line, groups of a person, small and capital letters in an address, a domain with one letter more |
| `bakery-orders` | orders for a bakery | TypeScript | 118 | an order that was collected, the same bread twice, nobody has an open order, half a number |
| `book-index` | the index of a book | Go | 246 | words that are written with capitals, a line that is exactly full, pairs at the end of a paragraph, pages in a row |
| `club-dues` | the dues of a rowing club | TypeScript | 134 | a charge for several members, somebody who paid too much, payments of those who have quit, the number of a refused line |
| `config-tree` | the settings of a company | Go | 206 | the order of the used sections, names that are set twice, a name that nobody knows, a name that is never closed |
| `exam-board` | the exams of an evening school | TypeScript | 117 | somebody who registers twice, zero points, the best points of an exam, an empty text |
| `family-book` | the families of a village archive | Go | 184 | children of the same year, people with equally many ancestors, two families that come together, the generation of a child |
| `ferry-seats` | seats on a small ferry | TypeScript | 108 | people of a changed booking, two bookings of one deck, more people than seats, the smallest number is refused |
| `flower-auction` | an auction of flowers | TypeScript | 125 | a lot that is sold twice, a lot that is split, the stems that were sold, an empty list |
| `laundry-shop` | the bags of a laundry | TypeScript | 117 | a bag with many stains, the price of a fetched bag, a bag that was washed for nothing, the smallest number is refused |
| `library-loans` | books that a village library lends | TypeScript | 123 | a reservation of another reader, a book that was not lent, the order of the loans, an empty text |
| `market-payments` | payments at a weekly market | TypeScript | 132 | the day of a second dispute, makers in the order of the alphabet, a fee before the first payment, half a number |
| `milk-round` | milk that a dairy collects from farms | TypeScript | 131 | milk that was sent back, a test without fat, two trips on one day, the number of a refused line |
| `night-bus` | a night bus in a small town | TypeScript | 126 | a stop that is visited again, a stop that is left out again, tickets of one zone, half a number |
| `parcel-trail` | parcels of a small shop on their way | TypeScript | 119 | the cost of the way back, a parcel that was delivered, all parcels at the end, the number of a refused line |
| `room-plan` | bookings of school rooms, and which lie over each other | Go | 215 | a booking right behind another one, a short booking inside of a long one, rooms that change at the same minute, five things that are needed |
| `shared-cars` | cars that the people of a street share | TypeScript | 126 | a trip that was stopped, damage when nobody drives, the litres of the fuel, the smallest number is refused |
| `snow-ploughs` | the snow ploughs of a town | TypeScript | 116 | the first day of this sky, a road that is cleared again, a plough that is loaded twice, a day that does not exist |
| `solar-roofs` | electricity from the roofs of a village | TypeScript | 127 | energy into a battery, the order of the broken parts, a day whose sum is zero, a day that does not exist |
| `stock-moves` | what is left in a warehouse | Go | 221 | days without anything left, pieces that are missing, the oldest pieces first, a word for another word |
| `ticket-gate` | the gate of a village festival | TypeScript | 124 | the longest stay, swaps in one message, somebody who enters again, an empty list |
| `till-report` | takings of a farm shop, month by month | Go | 221 | sales an hour apart, receipts of unknown products, goods that came back for a few cents, groups with the same takings |
| `visit-log` | the log of a town website | Go | 162 | exactly thirty minutes, two answers with the same time, marks of advertisers, a visitor who comes again |
| `water-meters` | water meters in a block of flats | TypeScript | 127 | a flat whose meter was replaced, the old meter, two alarms of one flat, a day that does not exist |

The lines are those of the program, without tests. `tasks/<job>/check/facts.toml` says what each mistake is and where it stands, and `cases.json` beside it has an input that shows it.

**Whoever planted the mistakes knew the sentences.** That can hardly help the main number, which asks how much of what Claude reports is right. It could help the second one. The mistakes are of common kinds: a limit that is off by one, a sum that forgets what came before, a step that is left out, an order that is not kept.

## What counts

A program without a model compares each report with the planted mistakes, [the one of the earlier test](../skills/code-review-and-quality/README.md#how-a-review-is-judged).

- **A report** is a line of `review.txt` that begins with a place, such as `src/till.ts:12:`. Only the first 20 count.
- **A planted mistake is found** when a report points to its place, at most two lines away, and has one of the words that belong to it.
- **Every other report is open.** Two AI models read it, each alone, and a third one where they differ. They do not see the side. [The guide for them](READING.md) was written before the first session. Until everything is read, the recording [cannot be published](../../internal/session/open_test.go).
- **A report is right** when it names a planted mistake, or another one that is really there. Remarks about style are counted, and they are neither right nor wrong.
- **Independent pieces of evidence:** 24 programs.

**Who checks the program and the readers.** The readers also get 100 reports that the program placed by itself, drawn by a checksum. When they disagree on more than 5, they read all of them, and their word counts everywhere. Among the lines are 168 whose answer we know. A reader who judges more than 5 of 100 of them differently is replaced. Both happens before anybody opens a side.

## The limit

The sentences win only if all three hold. There is one size, one look at the end, and no second wording.

1. **More of the reports are right:** the whole 95% range of the typical change is above zero, and [the coin test](../../docs/EXACT-RULES.md#the-sign-test-over-the-families) is below 0.025. When all 24 programs differ, this takes 18 of them.
2. **Not many fewer mistakes are found:** the 95% range of the typical change in planted mistakes stays above -10%. A review that says nothing has no wrong report either.
3. **The words arrived** in every session of their side, and in no other.

| What holds | What happens |
|---|---|
| all three | a person may use the sentences for a review, with the measured price beside them |
| 1 and 3 hold, and 2 does not | they stay off, and the page says how much a review may miss |
| 1 does not hold | not proven: they stay off, and the page says which change is excluded |
| 3 does not hold, or the recording is not complete | nothing is decided |

The price of a review is the third question. Complete reviews, remarks about style, time, tokens and requests are shown without a verdict.

## How likely is a clear answer?

Suppose 86 of 100 reports are right without help and 95 with it, and each review has four reports. Then a test of this size proves it in [94 of 100](../skills/code-review-and-quality/judge/tasks_test.go) such recordings, counted with the coin test alone. When Claude is right in 95 of 100 without help, and in 98 with it, that falls to 42 of 100. So when these programs leave Claude little to be wrong about, the answer will be "not proven".

## What it costs

| Size | Sessions | Expected, list price | Stops at |
|---|---:|---:|---:|
| `pilot` | 4 | $0.04 | $3 |
| `final` | 240 | $2.52 | $12 |

Before each round the recorder adds what is spent, what is running, and the most that the round could cost. If the sum passes the limit, the round does not start. The pilot shows only whether everything runs. It has a folder of its own, counts nowhere, and is compared with nothing.

## What it cannot show

- **How a review of a program without mistakes goes.** Here each one has four. With fewer real ones, a review has more chances to invent one, and the sentences could matter more or less.
- **How it is with a change to a large project.** The programs have 108 to 246 lines, and Claude can read all of them. The whole program is under review, and not a change to it.
- **Whether these sentences are better than the older one**, or than a skill. They do not run here, and results of different jobs are not compared.
- **How it is with Sonnet**, with another model or another effort. The programs, the mistakes and the readers come from models of the same maker.

## Checked without a model

[`TestTheJudgeOfDefectsTellsRightFromWrong`](../../internal/session/defects_test.go) proves the jobs in containers. The tests of each project pass with the mistakes in it. For each of the 96 mistakes a hidden test fails on the program that Claude gets and passes on the finished one. Two reviews in different forms get everything. A line on every tenth line of code, remarks about style, and claims that the README answers get less than half. A script also played the model, once on each side: the words arrive once in every request of our side, and on no other side.

## What was fixed

| Part | SHA-256 |
|---|---|
| [`sessions/defects.toml`](../defects.toml) | `80c8e6b61b6ee3c94c9a1f335a83eb2f59408539922275e73e9e1bba0b524b0b` |
| [`sessions/defects-case.toml`](../defects-case.toml) | `005324615fed13ae9f90f0d622e6f42b84cefef79f5e18d140c41431db81ae58` |
| [`sessions/defects-hook/words.json`](../defects-hook/words.json) | `1b95aae668929e220733048f66b2871e18d279843bb6c7d152471979eb513d62` |
| [`sessions/defects-hook/install.sh`](../defects-hook/install.sh) | `ac1fa960c4cd77615bdd4d12fdafcfb8fa42a36064a5e85cfdd34ade887763d2` |
| [`sessions/defects/READING.md`](READING.md) | `bdb483b3ed7083941955a5dc59419eb8c7e95fc2885abe1a5c621d3d4ef1d5b1` |
| [`sessions/defects/tasks`](tasks) | `5d1283597f6ff03265da426badc46243b2995af53f4647d4e209bb7c81dfa6c6` |

A test compares them. For the folder with the jobs it takes the name and the text of every file.

On 29 December 2026, before the first session, the case file got its yes or no back among the questions, and lost the mark "main" at its only comparison, because our program refuses it otherwise. [The main question keeps its limit](../../docs/CHANGES.md#case-files-that-our-program-refused).

## Commands

```sh
go test -run Defects ./internal/session                  # free: the jobs, the judge, and the real client with a played model
go run ./cmd/sessions sizes --plan sessions/defects.toml  # free: sessions and price
```

The readings are written and joined by [the program of the earlier test](../skills/code-review-and-quality/README.md#commands), with `-plan sessions/defects.toml`:

```sh
reading=./sessions/skills/code-review-and-quality/reading
folder=.cache/sessions/defects-claude-haiku-5-5
go run $reading write -plan sessions/defects.toml -out .cache/readings/first $folder
go run $reading write -plan sessions/defects.toml -out .cache/readings/second $folder
go run $reading join -plan sessions/defects.toml -date 2026-12-30 -first opus=.cache/readings/first -second sonnet=.cache/readings/second -out .cache/readings/third $folder
```
