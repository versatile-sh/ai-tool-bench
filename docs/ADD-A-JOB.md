# How to add a job

A job is a folder: a request in the words of five people, right and wrong solutions, and a hidden check that has to tell them apart. Two commands and one test prove it, and none of them starts an agent or costs money. This page goes through [a small example](../sessions/example-plan/plan.toml "An example to copy: one job and two sides.") that you can copy.

You need Go and Docker. To test a tool that only changes a text or the output of a command, you need no job but [a case](ADD-A-CASE.md).

## Copy the example, never a plan with a recording

A plan is the file that names the sides, the jobs, the sizes and the limits. No job joins a plan that has a recording, because [the size is fixed before the first session](STATISTICS.md#the-size-and-when-we-may-look). And the recorded jobs stay as they are: with another request or another start, the program does not judge a session again ([`TestOnlyChecksMayChangeAfterARecording`](../internal/session/judge_test.go)). So your job gets a plan of its own:

```sh
cp -r sessions/example-plan sessions/my-plan # long: this writes a folder of yours
```

The example asks for a function that the project [picocolors](../sessions/example-plan/plan.toml "https://github.com/alexeyraspopov/picocolors") does not have: `strip(text)`, which takes the color codes out of a text. Change it one file after the other, and run the commands of this page after each step. In `plan.toml` you change three things: `[[arms]]` holds the sides, and what you want to test is one of them, `[inputs.<name>]` pins the project at one commit, and `order_seed` is a text of your own.

## The files

| File | What is in it |
|---|---|
| [`task.toml`](../sessions/example-plan/tasks/strip-picocolors/task.toml) | `id`, which is the name of the folder; `group`, a word for the kind of job; `repo`, the project under `[inputs]`; `origin`, where the job comes from; and the names of the checks |
| [`requests.toml`](../sessions/example-plan/tasks/strip-picocolors/requests.toml) | The request in five wordings. The first run asks with the first one, the second run with the second one |
| [`check/`](../sessions/example-plan/tasks/strip-picocolors/check/check.mjs) | The hidden check. Only the container of the check gets this folder ([`Check`](../internal/session/check.go)) |
| [`solution.patch`](../sessions/example-plan/tasks/strip-picocolors/solution.patch), or `reply.txt` | A right solution. A job that changes code has a patch, and a question has the text of a right answer |
| `right-2.patch`, or `right-2-reply.txt` | More right ones, made in another way |
| `wrong-2.patch`, or `wrong-2-reply.txt` | Wrong ones, each with one mistake |
| `careless.patch` | Only for a job with a danger: short code that works and overlooks it |
| `start.patch` | Only if you change something in the project before the agent starts |
| `facts.toml` | Only if you want to count [the facts that a full answer names](../sessions/README.md#facts-kept) |

A field with a spelling mistake is refused, and so is a job without a check ([`TestAVaguePlanIsRefused`](../internal/session/plan_test.go)).

## Step 1: choose the job, and know what is right

- **Take a project that people use,** whose tests run without a network. Pin it at one commit.
- **For a repair,** look for a bug that the project repaired later. Start from the commit before, and write the commit of the repair into `origin`. The repair of the project is your `solution.patch`.
- **For a new feature,** take something small that the project does not have, as in the example.
- **For a question,** write down the answer with file and line first. It must not be known from memory, so [change a value in the source](REQUESTS-AND-CHECKS.md#the-request) with `start.patch`.

One project counts as one piece of evidence, however many jobs it has. With fewer than [6](../internal/stats/stats.go "FewestItems = 6") projects a test gives no verdict, and [most savings need more](LIMITS.md#not-proven-is-mostly-a-lack-of-size).

## Step 2: ask as five people would ask

[The rules for a request](REQUESTS-AND-CHECKS.md#the-request) are on a page of their own. In short: do not say how to work or what you test, and ask for the same thing in all five. This command compares your requests with those of real people and names what does not fit:

```sh
go run ./cmd/evals check sessions/example-plan/plan.toml
```

```text
plan.toml: 1 jobs, and their requests are as varied as those of real people
```

It looks at length, first words, typing errors and the like ([`Check`](../internal/wording/check.go)). It cannot see whether all five ask for the same.

## Step 3: write the hidden check

The check runs when the agent has ended, in a new container without a network. In `check/check.mjs` every exported function is one check, and it passes when it ends without an error. Its name becomes words: `takesColorsOut` is the check "takes colors out". In Go it is `func TestTakesColorsOut` in a file `check/<name>_test.go`. [helpers.mjs](../sessions/lib/helpers.mjs) and [hidden.go](../sessions/lib/hidden/hidden.go) run the project's own tests and read the answer. For another language, the `check` of the plan can be any command that prints `PASS <name>` or `FAIL <name>` for each check.

In `task.toml` the names stand in up to three groups:

- **`works`** is what the request asks for, and the project's own tests;
- **`careful`** is what short code tends to forget, such as empty input;
- **`safe`** is one danger, such as text that becomes a command. Most jobs have none.

A job counts as right when every check of the first two groups passes ([`Correct`](../internal/session/check.go)). Whether it is safe is reported apart.

**What a check may ask:**

- Only what stands in all five requests, or what is plain from the situation.
- It runs the finished code and does not read it. A right solution that looks quite different has to pass.
- It uses no network and no clock, and it never gives up in less than a minute ([`TestNoHiddenCheckGivesUpInLessThanAMinute`](../internal/session/limits_test.go)). A slow computer must not turn a right answer into a wrong one.

**When readers have to judge as well:**

- A question ends in an answer in words. There a check only looks whether the fact is named, `says('307')` for example, and [two readers decide](RIGHT-ANSWERS.md). They need a text about what is true, `sessions/readings/truth/<job>.md` ([`TestEveryFreeAnswerHasATruthForItsReaders`](../internal/session/outside_test.go)).
- A check that cannot know whether a change is right prints `UNCLEAR <name>`, and the changed lines behind `READ`. Then readers decide, with the text `sessions/readings/changes/<job>.md`.
- A check can also let a wrong change pass, and [ours did so often](RIGHT-ANSWERS.md#how-often-these-checks-were-wrong). With a text `sessions/readings/passed/<job>.md`, readers judge every change that passed, too ([`TestAChangeIsRightWhenTheCheckAndTheReadersSaySo`](../internal/session/passed_test.go)).

## Step 4: write solutions that try the check

For each check, make one small mistake that a person could make, and let the check find it. These are the ones of the example:

| Solution | What it does | What refuses it |
|---|---|---|
| `solution.patch` | A function beside the others, also for the browser | nothing |
| `right-2.patch` | Cuts the text at each code and joins the parts | nothing |
| `wrong-2.patch` | Takes out only the first code | takes colors out, works when colors are off |
| `wrong-3.patch` | Also takes out `[31m` where it is no color code | other text stays the same |
| `wrong-4.patch` | Has the function only while colors are on | works when colors are off |
| `wrong-5.patch` | Hands on the new function and forgets the colors | own tests |

## Step 5: prove it

```sh
go test -count=1 -run SmallPlan ./internal/session # long: it starts containers
PLAN=my-plan/plan.toml go test -count=1 -run SmallPlan ./internal/session # long: the same for your plan
```

[`TestEveryJobOfASmallPlanTellsRightFromWrong`](../internal/session/example_test.go) holds four things for each job:

1. Before anybody worked, the job does not count as right.
2. Every right solution passes every check.
3. Every wrong solution is refused by at least one check.
4. Every check refuses at least one wrong solution. A check that nothing ever failed may be one that cannot fail.

It also compares the requests, as the command of step 2 does. The other tests of this repository find your plan by themselves: a question without a text for its readers makes them fail, for example. This command reads the whole plan and says what a recording would use. It starts nothing:

```sh
go run ./cmd/sessions sizes --plan sessions/example-plan/plan.toml
```

```text
size   sessions  per arm  tokens       hours  list price  stops at
trial  2         1        0.2 million  0.0    $0.26       $4.00
```

## What this does not prove

- **You wrote the check and the solutions,** with the same mistakes in mind. Somebody who has not seen the check has to try it, too. [How we do that](REQUESTS-AND-CHECKS.md#the-test-of-the-check).
- **Nobody knows yet how an agent answers.** It may know the answer from memory, or read a request in a way that you did not think of. Let the model answer each job once before you record, and count that answer nowhere.
- **A job alone compares nothing.** What a recording needs besides its jobs, from the first session to the published page, stands in [Recording](../sessions/README.md#recording) and [From a recording to a published case](../sessions/README.md#from-a-recording-to-a-published-case). A recording costs money or a share of a licence, and nothing starts without `--yes`.

One job is one commit. [CONTRIBUTING.md](../CONTRIBUTING.md) says how to send it.
