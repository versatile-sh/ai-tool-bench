# How people ask a coding agent

Half of the requests that people typed to a cloud agent have 20 words or fewer, most stand on one line, and most name no file, state no rule and ask for no test. We counted 10,253 requests of as many people in public data, and a program compares our sets of requests with them. Ours still differ from them in some habits: they [ask questions more often](EVALS-AUDIT.md#do-the-requests-sound-like-people).

AI models wrote our requests, and no person ever sent one of them. Real requests are only counted here and not quoted. We counted on 2026-12-24, and [one command](#where-the-numbers-come-from) counts again.

## In short

- **Half of all requests have 20 words or fewer.** One in six has more than 60.
- **People write roughly.** 58% end without a mark, 31% start with a small letter, and in 7% the program sees a typing error. It [misses some](#how-far-to-trust-it).
- **They leave most things open.** 21% name a file, 21% state a rule, 7% ask for tests, 7% give an example, and 1% say how the answer must look.
- **Our first 18 jobs were not like this.** Every request began with "This repository is", and the shortest had about 100 words. The recording with them [was stopped and counts nowhere](CHANGES.md#recordings-and-jobs-that-count-for-nothing). We did not publish these requests, so this is only our word.

## One job, asked in five ways

These are the five requests of [the job that we follow](FROM-REQUEST-TO-VERDICT.md) from its request to its verdict. All five ask for the same change, so one check can judge it. The first run of a job sends the first request on every side, the second run the second one, and so on.

<!-- table: wordings -->
1. **short:** make command names case insensitive, Build should run build
2. **short:** users type Deploy and get unknown command, upper and lower case shouldnt matter.
3. **short:** Ignore case when lib/command.js looks up a subcommand, aliases too
4. **middle:** Can you make it so that MYCLI BUILD works the same as build?
   names and aliases. options should stay as they are, -v and -V are different things
5. **detailed:** A lot of our people use the tool on a tablet, and the keyboard there makes the first letter big. So they type Build and get an error about an unknown command, although build exists. I'd like the search for a command to ignore upper and lower case, for the name of the command and also for its alias. Options have to stay exactly as they are now, because we have some where the big and the small letter mean different things. An unknown command should still give the same error.
<!-- /table -->

## Copy this: how to mix the requests of one job

| Of every ten requests | Words | What it says |
|---|---|---|
| 5 short | 4 to 20 | one wish, on one line |
| 3 middle | 21 to 60 | the wish, and one more thing: a reason, a place or a limit |
| 2 detailed | 61 to 200 | several sentences or a list, with a name from the code |

**A job with five requests:** 3 short, 1 middle and 1 detailed in one job, and 2, 2 and 1 in the next. Together that is 50%, 30% and 20%, close to the real shares (51%, 32%, 17%).

**Over every twenty requests of a set**, about this many:

| Trait | Of 20 | Real share |
|---|---|---|
| on one single line | 14 | 70% |
| ends without a full stop, question mark or exclamation mark | 12 | 58% |
| says I, we, my or our | 6 | 32% |
| starts with a small letter | 6 | 31% |
| names a function, a type or another piece of code | 5 | 26% |
| gives a reason or tells what went wrong | 4 | 22% |
| names a file or a folder | 4 | 21% |
| states a rule (must, never, only, do not, make sure) | 4 | 21% |
| asks a question | 4 | 18% |
| says please or thanks | 2 | 10% |
| has a typing error or a missing apostrophe | 1 or 2 | 7% |
| gives an example | 1 or 2 | 7% |
| has a list | 1 or 2 | 7% |
| asks for tests, or to run them | 1 or 2 | 7% |
| has pasted code or a log | 1 | 6% |
| has a heading | 0 or 1 | 2% |
| has no verb at all | 0 | 2% |
| says how the answer must look | 0 | 1% |

A link stands in 23% of the real requests. Leave links out, because our agent [may not open web pages](../sessions/plan.toml "WebFetch,WebSearch").

## Check a set

```sh
go run ./cmd/evals check sessions/plan.toml
```

It reads every `requests.toml` of the plan, each part of the plan apart, and refuses a set when

- a job has fewer requests than the plan has runs (five are enough), or two that are nearly the same;
- a `style` does not fit the number of words: up to 20 is `short`, up to 60 `middle`, more is `detailed`;
- the lengths or a trait leave the range that 999 of 1,000 random sets of real requests keep;
- too many requests begin with the same words, or the jobs share too many pairs of words.

**What the check lets pass.** Some traits follow from the topic: naming code or a file, asking a question, giving a reason, an example or tests. Outside of the range they only give a note. And a set may have fewer links, logs, lists, headings, requests without a verb and wishes for the form of the answer than people have.

[`TestEverySetOfRequestsLooksLikeThoseOfPeople`](../internal/wording/check_test.go) runs the same check on every set in the repository but one. In [that one](../sessions/wording.toml "here only the form changes"), the five requests of a job differ on purpose in one habit each.

**Does the check refuse real people?** This command draws 450 random sets of real requests, of 4, 10 and 27 jobs with five requests each. We ran it on 2026-12-24, and the check refused 11 of them (2%):

```sh
go run ./cmd/evals draws # long: it needs the files from below
```

## What each length looks like

The examples are invented.

**Short.** A verb and a thing. Few give a reason, and most have no mark at the end. One in three is rough: it has at least two of a small letter at the start, no mark at the end and a typing error.

> fix the empty color variables
>
> can you add a secret option to the help

**Middle.** One or two sentences: the wish, and then what goes wrong or where to look. One in four has a rule, and one in five names a file.

> Our bot gets one line of text and we need the arguments from it, quotes included. Add something to the parser for that, and please don't pull in a new package

**Detailed.** A story or a list. Two of three name something from the code, 61% have a rule, and 28% give an example. Only 17% ask for tests and 4% say how the answer must look, even here.

> We keep login sessions in the cache and lose all of them when we deploy. I'd like to save it to a file on shutdown and load it when the service starts. Sessions that are too old should not come back. If the file is broken it shouldn't crash, just start empty. Look at how the iterator does it, that's probably the easiest way to get everything out

| Share in % | Short | Middle | Detailed |
|---|---|---|---|
| on one line | 90 | 64 | 20 |
| starts with a small letter | 40 | 23 | 18 |
| ends without a mark | 69 | 48 | 42 |
| typing error | 4 | 8 | 12 |
| names a file | 11 | 22 | 50 |
| names a piece of code | 11 | 29 | 66 |
| states a rule | 5 | 25 | 61 |
| gives an example | 1 | 5 | 28 |
| asks for tests | 3 | 8 | 17 |
| says how the answer must look | 0.2 | 1 | 4 |
| gives a reason or an error | 8 | 26 | 54 |
| has a list | 0.3 | 4 | 33 |
| says please | 6 | 12 | 18 |

**Length in words**

| 5% | 10% | 25% | 50% | 75% | 90% | 95% |
|---|---|---|---|---|---|---|
| 4 | 6 | 10 | 20 | 43 | 100 | 200 |

So 5% have 4 words at most, half have 20 at most, and 5% have more than 200.

**First word.** The most common ones are can (6%), I (6%), create (6%), please (4%), add (4%), fix (4%), update (3%), the, review, in, how, check, this (1%). On 2026-12-24 this command counted 1,184 different ones:

```sh
go run ./cmd/evals openings -least 1 | wc -l # long: it needs the files from below
```

## Where the numbers come from

```sh
go run ./cmd/evals people # long: it downloads 243 MB once and then counts for half a minute
```

This draws the requests by the rules below and prints the numbers. They are stored in [people.json](../internal/wording/people.json), and a test compares every table of this page with that file ([`TestThePageShowsTheMeasuredNumbers`](../internal/wording/page_test.go)).

**The data:** [AgentLogs](https://huggingface.co/datasets/risenlab/agentlogs "read 2026-12-24") by RISEN Lab, version 1.0-20261008, commit `26d873c4774c19038b3bfe53acf5931bf5d5798f`, licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/ "read 2026-12-24"). It holds public tasks for the cloud agents of GitHub, from repositories with at least ten stars. "Nearly all sessions are by the Copilot cloud agent".

**What we took:**

1. The first request of a task (`session_index` 0).
2. Only where a person types into a box: the agents page and panel, the dashboard, the buttons in a repository, and the phone apps. 84,193 requests. We left out issues, comments on pull requests, buttons with a fixed text, and tasks that another program or model had written.
3. No accounts of programs, and no text that three or more people sent word for word.
4. **One request for each person**, drawn by a fixed rule, so that nobody counts twice: 12,163 people.
5. Only what [a program](../internal/wording/text.go) takes for English: **10,253 requests**. That leaves out 16%:

   ```calc
   (12163 - 10253) / 12163 = 16%
   ```

**What counts as a word:** only what a person typed. Blocks of code, logs, stack traces and links do not count. 6% of the requests have pasted code or a log.

## How far to trust it

- The traits are found by patterns, not by reading. We looked at 75 requests beside their traits. "Typing error" is too low: it sees one wrong letter in a common word, and misses "youare". "Tests" and "rule" depend on key words.
- "Names a file" and "states a rule" say that it occurs, not that it matters.
- A text that a person copied from a model counts as theirs. We cannot tell them apart.
- A guess of the language can be wrong for very short requests.

**How this differs from somebody who uses Claude Code in a repository.** This is reasoning, not a measurement:

- A cloud agent gets one message and comes back with a pull request. At a terminal people talk back and forth, so a first message there can leave even more open. **Our lengths are more likely too long than too short.**
- "Create a pull request" belongs to the cloud agent. At a terminal few say it.
- These are public projects, and many of the writers maintain them. At work there are more private words and names.
- At a terminal the agent sees the files at hand. On the web page people paste links instead.
