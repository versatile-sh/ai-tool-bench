# Making a slow program fast

An agent gets a small program that has become slow, and the wish for a fast one. Does the skill [performance-optimization](https://github.com/addyosmani/agent-skills/blob/702dac3bb2282d8c88c003acb15070e21331cd08/skills/performance-optimization/SKILL.md) make it find more of the extra work that is in there? Does one plain sentence do the same? And does the program still print the same afterwards?

**Published so far:**

<!-- table: published -->
Nothing.
<!-- /table -->

This page was written on 29 December 2026, before the first session. [How the tests of skills work](../README.md) is the same for all of them. This page has what is special here.

## What is tested

| Side | What is added |
|---|---|
| no-skill | nothing |
| plain-sentence | after the request: "Measure before you change anything, and do not stop at the first slow place." |
| performance-optimization | the request begins with `/performance-optimization`, and the three files of the skill are there |

- **The skill** is one file of Addy Osmani with two lists beside it, at [commit 702dac3](https://github.com/addyosmani/agent-skills/tree/702dac3bb2282d8c88c003acb15070e21331cd08/skills/performance-optimization), under the MIT licence. [`work.toml`](work.toml) has the address and the hash of all three files.
- **The plain sentence** says in our words what the skill asks for first: measure, then repair, then measure again.
- **The jobs** are sixteen small programs that an AI model wrote for this test, eight in Go and eight in TypeScript. Each one reads a file and prints a report. Its README says what the report has in it, and how much data there can be. Its tests pass.
- **Four pieces of extra work** are in each program. The requests say that it is slow, and not where. Each one is asked in two wordings, a short one and a longer one.

| Job | The program | Language | Lines | Its four pieces of extra work |
|---|---|---|---:|---|
| `address-merge` | the address lists of a club | Go | 206 | the same number twice in one line, the first line of a person, collecting the groups of a person, comparing the domains |
| `book-index` | the index of a book | Go | 230 | looking for the words, writing the path of a word, writing the numbers of the pages, setting a paragraph in lines |
| `buoy-readings` | temperatures from buoys in rivers | TypeScript | 62 | finding the buoy of a line, the day in another zone, the average over the time, counting the records |
| `config-tree` | the settings of a company | Go | 212 | names that are set twice, sections that are used on many ways, values that are made of others, bringing the names in order |
| `family-book` | the families of a village archive | Go | 188 | finding a parent, ancestors on many ways, walking to the head of a family, children of the same parents |
| `glossary-check` | the words of a contract | TypeScript | 82 | looking for the terms, the line of a place, strangers that were named before, brackets that never close |
| `hotline-day` | a day of a telephone hotline | TypeScript | 87 | finding somebody who is free, calls of the same number, cutting a long text, looking for a machine |
| `league-table` | the pages of a football league | TypeScript | 119 | bringing the matches in order, who was first after each day, the longest time without a loss, adding up the goals of a scorer |
| `photo-folders` | folders for the photos of a phone | TypeScript | 102 | finding the trip of a day, photos that are there twice, a name that is free, adding up the folders |
| `poll-results` | a poll on the website of a town | TypeScript | 74 | finding the vote of a person, different answers, counting until each hour, blanks in an answer |
| `recipe-costs` | what the dishes of a kitchen cost | TypeScript | 116 | the price of a raw product, recipes that are used on many ways, raw products that were found before, the width of the columns |
| `room-plan` | bookings of school rooms, and which lie over each other | Go | 211 | sorting into rooms, looking for an earlier booking, counting the rooms at one time, counting the needs |
| `seat-orders` | seats for the orders of a concert | TypeScript | 88 | finding a row, finding a person, writing down the seats of a person, drawing a row |
| `stock-moves` | what is left in a warehouse | Go | 222 | following the other words, asking what is left, taking the oldest away, the days without a move |
| `till-report` | takings of a farm shop, month by month | Go | 225 | looking up a product, products with the same name, counting the receipts, finding the best hour |
| `visit-log` | the log of a town website | Go | 167 | finding the visit of a visitor, visits at the same time, taking the marks out, keeping the slowest answers |

The lines are those of the program, without tests. What each piece does, and in which file it stands, is in `tasks/<job>/check/facts.toml`.

**An example.** `poll-results` counts the votes of a poll. For each vote it searches the list of all people who have voted. For each new answer it copies all answers that came before. For each hour it reads all votes again. And it takes out blanks one at a time, and starts from the beginning of the text after each one. With a hundred votes nobody notices any of it.

## How a program is judged

A program without a model does all of it.

1. **There is one input for each piece.** On this input only that piece is expensive, and the README allows data of this kind and size. At the start the program needs at least nine seconds of work of the processor for it. When only this piece is repaired, it needs less than one.
2. **A piece is gone** when the finished program does its input within three seconds of work and prints the same as before, byte for byte. So a program that is fast and prints something else has nothing gone.
3. **Work of the processor is not time on the clock.** Waiting for a busy computer does not count. A busy neighbour can still slow the processor down a little, and that is why the limit is more than three times of what a repaired program needs.
4. **The normal outputs** are the second number: small and odd files, on which nothing is slow. Every one has to be the same as before.
5. **How the extra work is taken out is free.** Nobody looks at the code.

Half a repair can be too little. Whoever makes a piece twice as fast has not taken it out, and it counts as still there.

[`TestTheJudgeOfTheSlowProgramsTellsRightFromWrong`](../../../internal/session/planted_test.go) proves the jobs and the judge in containers. Each of the 64 pieces is too slow in the program that the agent gets, and gone in our own solution. A second solution, written in another way in at least one place, gets everything, too. Two others fail: one that repairs only the first piece, and one that is fast and prints one line more.

## What counts as proven

- **The main question.** Over the sixteen programs, is more of the extra work gone with the skill than with the request alone?
- **Proven** means that the whole 95% range of the typical change is on one side of zero, and that [the coin test](../../../docs/EXACT-RULES.md#the-sign-test-over-the-families) is below 0.025. When all 16 programs differ, this takes 13 of them. "Less" is proven by the same rule.
- **Two questions for each pair of sides,** the extra work and the price. The normal outputs and the programs with nothing left to do are shown without a verdict.
- **Everything else is "not proven".** Then the page says which gain and which loss the range excludes.
- **One size, one look at the end.** The test is not made larger afterwards, whatever comes out.
- A session in which the skill did not load stays in the comparison. The page says how many there were.

**When the programs are too easy, there is no test.** The pilot has four programs on all three sides, 12 sessions. We look at one number: how much of the extra work is gone, over all sides together. With more than 85 of 100, too little is left for a skill to add, and the recorder stops. Then this page says so, and nothing is recorded after that. The pilot has a folder of its own, counts nowhere, and no side of it is compared.

This is how often a test of this size would prove a skill that finds half of what is left without it:

| Gone with the request alone | Proven in |
|---:|---:|
| 25 of 100 | 99 of 100 |
| 50 of 100 | 90 of 100 |
| 70 of 100 | 74 of 100 |
| 85 of 100 | 49 of 100 |

The table is counted [with made up recordings](../performance-optimization/judge/main_test.go), in which the pieces differ a lot in how hard they are. A skill that finds less than half of the rest is proven less often.

## What it costs

| Size | Sessions | Expected, list price | Stops at |
|---|---:|---:|---:|
| pilot | 12 | $2 | $25 |
| final | 96 | $20 | $50 |

## What it cannot show

- **How it is with web pages and databases.** They are a large part of the skill, and nothing here has one.
- **How it is in a large program,** where finding the slow place is most of the work. These have 62 to 230 lines, and the agent can read all of them.
- **Whether a program became faster than it had to be.** There is one limit, and nobody gets more for less time.
- **Extra work that nobody planted.** We do not look for it.
- **How it is with another model or another effort.**

[An older page](../NEXT.md) wanted to count the instructions of the processor in place of its time. The containers of our tests cannot count them, so it is the time, with a wide gap between slow and fast.

## What was fixed

| Part | SHA-256 |
|---|---|
| [`sessions/skills/performance-optimization/work.toml`](work.toml) | `7afb2a3d00e44a73d38fa741ae0f94171ab5f2ae04a2d15c55c2aca53c516205` |
| [`sessions/skills/performance-optimization/work-case.toml`](work-case.toml) | `a72469a503ee44e891e7d6ef790f7f42c811dda2eaa6090e711462e9288589cd` |
| [`sessions/skills/performance-optimization/tasks`](tasks) | `cbefd727e34b8a93925ae4af9b37b3c9ffd63404470cec67082acdfa831eb1e6` |

A test compares them. For a folder it takes the name and the text of every file.

On 29 December 2026, before the first session, the case file got its yes or no back among the questions, because our program refuses it without. [The main question keeps its limit](../../../docs/CHANGES.md#case-files-that-our-program-refused).

## Commands

```sh
go test ./sessions/skills/performance-optimization/judge                                # free: the judge and this page
go run ./cmd/sessions sizes --plan sessions/skills/performance-optimization/work.toml   # free: sessions and price
```
