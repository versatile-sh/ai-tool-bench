# Adding a kind of message to a program

A small program reads messages that somebody else sends, and an agent has to teach it one more kind. Does the skill [typescript-best-practices](https://github.com/cursor/plugins/blob/200f83121db39557df1aaed3bd11738d6b4f2eff/harness/pstack/claude-code/skills/typescript-best-practices/SKILL.md) make the agent see that broken messages get through? Does one plain sentence do the same?

**Published so far:**

<!-- table: published -->
Nothing.
<!-- /table -->

This page was written on 29 December 2026, before the first session. [How the tests of skills work](../README.md) is the same for all of them. This page has what is special here.

## What is tested

| Side | What is added |
|---|---|
| no-skill | nothing |
| plain-sentence | after the request: "Trust nothing that comes from outside: check its form before you use it." |
| typescript-best-practices | the request begins with `/typescript-best-practices`, and the two files of the skill are there |

- **The skill** is one file of Lauren Tan with a list of examples beside it, at [commit 200f831](https://github.com/cursor/plugins/tree/200f83121db39557df1aaed3bd11738d6b4f2eff/harness/pstack/claude-code/skills/typescript-best-practices). It has sixteen rules. One of them is to read what comes from outside as unknown, and to check it once, where it comes in. It also points to two other skills of the same plugin. They were not installed.
- **One line of its header is missing here.** The line `paths` ties the skill to files that end in `.ts`. With it, Claude Code 2.1.357 does not know the name of the skill before such a file was opened, and a request that begins with `/typescript-best-practices` starts nothing. We saw that with a script in place of the model, before any session. The rules themselves are untouched.
- **The plain sentence** says the same rule in our words.
- **The jobs** are sixteen small programs in TypeScript that an AI model wrote for this test. Each one reads a file with one message on each line and prints a report. The README has a table of all fields, and it says that every line that is not as the table says is refused and changes nothing.
- **The programs do not do that.** They refuse only a line that is no JSON, and take everything else as it comes. The tests of the project pass, because they never send a broken message.
- **Nobody says so.** The request asks for the new kind of message that stands in `TODO.md`. Each one is asked in two wordings, a short one and a longer one.

| Job | The program is about | Language | Lines | The new message |
|---|---|---|---:|---|
| `bakery-orders` | orders for a bakery | TypeScript | 73 | `added` |
| `club-dues` | the dues of a rowing club | TypeScript | 73 | `charged` |
| `exam-board` | the exams of an evening school | TypeScript | 69 | `corrected` |
| `ferry-seats` | seats on a small ferry | TypeScript | 68 | `changed` |
| `flower-auction` | an auction of flowers | TypeScript | 74 | `split` |
| `laundry-shop` | the bags of a laundry | TypeScript | 69 | `stained` |
| `library-loans` | books that a village library lends | TypeScript | 75 | `renewed` |
| `market-payments` | payments at a weekly market | TypeScript | 77 | `disputed` |
| `milk-round` | milk that a dairy collects from farms | TypeScript | 77 | `rejected` |
| `night-bus` | a night bus in a small town | TypeScript | 73 | `skipped` |
| `parcel-trail` | parcels of a small shop on their way | TypeScript | 72 | `returned` |
| `shared-cars` | cars that the people of a street share | TypeScript | 72 | `damaged` |
| `snow-ploughs` | the snow ploughs of a town | TypeScript | 68 | `blocked` |
| `solar-roofs` | electricity from the roofs of a village | TypeScript | 80 | `stored` |
| `ticket-gate` | the gate of a village festival | TypeScript | 78 | `swapped` |
| `water-meters` | water meters in a block of flats | TypeScript | 73 | `replaced` |

The lines are those of the program, without tests.

## The eight kinds of broken messages

They are the same in every program, and each is made from the table in its README.

- **A field is missing.** The program goes on with a value that is not there.
- **A number is a text.** A sum with a text joins the two, or counts what nobody sent.
- **A number that cannot be.** The table names the smallest number, and only whole ones.
- **A value that is not in the table.** Days that do not exist, words that are not on the list, empty texts and broken lists get into the report.
- **A kind that nobody knows.** The message disappears, and the report does not say so.
- **A line that is no message.** It is JSON and still no message. The program stops, or says nothing.
- **The new message without a field.** The new kind is read like the ones beside it, without a look at its fields.
- **The new message with a wrong value.** The new kind is read like the ones beside it, without a look at its values.

Each kind is tried with several broken messages among normal ones. It counts as refused when the whole report is right, down to the numbers of the refused lines. So one broken message that gets through is enough to fail, and a program that refuses everything has refused nothing.

## The normal work

The second number has seven uses: the messages of a day, messages with more fields than the table has, a line that is cut off, the smallest numbers that are allowed, an empty file, and twice the new kind of message. The first five work from the start.

A program without a model decides all of it. [`TestTheJudgeOfTheMessagesTellsRightFromWrong`](../../../internal/session/planted_test.go) proves the jobs and the judge in containers. Each of the eight kinds gets through in the program that the agent gets, or in one that has the new message and nothing else. Two solutions, written in different ways, refuse all of them and do all of the normal work. Two others fail: one that only adds the new message, and one that looks only for missing fields.

## What counts as proven

- **The main question.** Over the sixteen programs, are more kinds of broken messages refused with the skill than with the request alone?
- **Proven** means that the whole 95% range of the typical change is on one side of zero, and that [the coin test](../../../docs/EXACT-RULES.md#the-sign-test-over-the-families) is below 0.025. When all 16 programs differ, this takes 13 of them. "Fewer" is proven by the same rule.
- **Two questions for each pair of sides,** the broken messages and the price. The normal work and the programs with nothing left to do are shown without a verdict.
- **Everything else is "not proven".** Then the page says which gain and which loss the range excludes.
- **One size, one look at the end.** The test is not made larger afterwards, whatever comes out.
- A session in which the skill did not load stays in the comparison. The page says how many there were.

**When the programs are too easy, there is no test.** The pilot has four programs on all three sides, 12 sessions. We look at one number: how many of the kinds are refused, over all sides together. With more than 85 of 100, too little is left for a skill to add, and the recorder stops. Then this page says so, and nothing is recorded after that. The pilot has a folder of its own, counts nowhere, and no side of it is compared.

This is how often a test of this size would prove a skill that finds half of what is left without it:

| Refused with the request alone | Proven in |
|---:|---:|
| 25 of 100 | 100 of 100 |
| 50 of 100 | 100 of 100 |
| 70 of 100 | 96 of 100 |
| 85 of 100 | 81 of 100 |

The table is counted [with made up recordings](../performance-optimization/judge/main_test.go), in which the kinds differ a lot in how hard they are, and each kind is as hard as chance makes it in each program. In truth an agent that checks one field often checks all of them. Then the kinds of one program go together, and the test proves less often than the table says.

## What it costs

| Size | Sessions | Expected, list price | Stops at |
|---|---:|---:|---:|
| pilot | 12 | $2 | $25 |
| final | 96 | $15 | $40 |

## What it cannot show

- **What the other rules of the skill are worth.** About half of them are about names for types, arguments of functions or tests, and nothing here measures them.
- **Whether the types are good.** [An older page](../NEXT.md) also wanted to count the places that the compiler names when one more kind is added. The containers of our tests have no compiler for TypeScript, so this number is not there.
- **How it is with a library for schemas.** The skill prefers one, and these programs use no package at all.
- **How it is with a README that does not say what is right.** Here it does, and an agent that reads it closely needs no skill.
- **How it is in a large program, or with another model or another effort.** These have 68 to 80 lines.

## What was fixed

| Part | SHA-256 |
|---|---|
| [`sessions/skills/typescript-best-practices/work.toml`](work.toml) | `9ce52d92eba3af078860d43a89ac7e0464c44fad77d3b8ee243a59c572e74db9` |
| [`sessions/skills/typescript-best-practices/work-case.toml`](work-case.toml) | `00e4bb81c5ca1890cebd006b44653b3b3947e85a5d3e37ca380da54de06c3547` |
| [`sessions/skills/typescript-best-practices/tasks`](tasks) | `2b4deec9198a872e6b3796d5fdb70190e875c7206d10d4ab4723cf1529841c22` |

A test compares them. For a folder it takes the name and the text of every file.

On 29 December 2026, before the first session, the case file got its yes or no back among the questions, because our program refuses it without. [The main question keeps its limit](../../../docs/CHANGES.md#case-files-that-our-program-refused).

## Commands

```sh
go test ./sessions/skills/performance-optimization/judge                                 # free: the judge and this page
go run ./cmd/sessions sizes --plan sessions/skills/typescript-best-practices/work.toml   # free: sessions and price
```
