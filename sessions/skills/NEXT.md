# Which skills we can test next

**Two more skills can get a fair test now: `performance-optimization` and `typescript-best-practices`.** Three others need more than one session for each job. Our recorder can do that, but no test has used it yet. For one it still lacks something, for four we know no fair test, and for `tdd` too little is left to add.

On 23 December 2026 we chose fifteen skills, five each by Matt Pocock, Lauren Tan and Addy Osmani. Four have a test: [blast-radius](blast-radius/README.md), [code-review-and-quality](code-review-and-quality/README.md), [security-and-hardening](security-and-hardening/README.md) and [unslop](unslop/README.md). This page is about the other eleven. We wrote it on 24 December, before any session with one of them, and nothing here is built.

## The two

A program computes each number from the finished work. No model and no reader decides. A first part costs less than $15: every job once on [each of the three sides](README.md), 36 sessions with Claude Sonnet 5.6. Somebody with three years of practice would expect everything that we check, from the request and the project alone.

### `performance-optimization`: is the extra work gone?

- **The job:** a report has become slow. The request says how long it takes and how long it may take. It is fast enough only when four planted pieces of extra work are gone, for example one that asks the data again for every line.
- **The number:** how many of the four are gone. For each one we have an input on which only this piece is expensive. The program counts the instructions of the processor, because the time also depends on what else the computer does.
- **The second number:** outputs that are the same as before, byte for byte.
- **Not measured:** web pages and databases, a large part of [the skill](https://github.com/addyosmani/agent-skills/blob/702dac3bb2282d8c88c003acb15070e21331cd08/skills/performance-optimization/SKILL.md).
- **Price:** about $11.

### `typescript-best-practices`: does wrong data get through?

- **The job:** a program reads messages of another company, for example about payments, and one more kind has to be handled. Broken messages lie among the examples, and the README of the project says what has to happen with them.
- **The number:** hidden tests that pass. About half of them send broken messages: a field is missing, a number is a text, a kind is unknown.
- **The second number:** forgotten places that the compiler names. A program adds one more kind to the file of types, and every place that does not handle it should be an error.
- **Not measured:** about half of the sixteen rules of [the skill](https://github.com/cursor/plugins/blob/200f83121db39557df1aaed3bd11738d6b4f2eff/harness/pstack/claude-code/skills/typescript-best-practices/SKILL.md), for example one object in place of many arguments.
- **Price:** about $7.

**Before each recording comes a trial** of twelve sessions, for $2 to $4. It counts nowhere, and it shows whether the jobs are hard enough: with [more than 85 of 100](code-review-and-quality/README.md "**Too easy** is more than 85 of 100.") right, over all sides together, too little is left for a skill to add. All prices are estimates from the sessions of our other tests of skills, and each plan gets a stop at $15.

## Too little left to add: `tdd`

We would have counted planted mistakes that the agent's own tests notice. A program puts them into the finished code, one at a time, for example `<=` in place of `<`. A mistake counts only when our hidden tests notice it, too.

**Claude's own tests notice nearly all of them without the skill.** Before we built anything, we looked at work that was already there. In [our test of whole jobs](../../results/agent-sessions.md) Claude Sonnet 5.6 had written one more function for each of nine libraries. We took three finished versions of each, [27](tdd-look.json "sessions") in all, drawn by a checksum. Only two of their requests ask for tests, for example with ["Add some tests for it"](../tasks/build-argparse/requests.toml "Add some tests for it"). On 24 December a program planted mistakes in them:

- [117](tdd-look.json "counted") of the mistakes broke something that a hidden test of ours looks for.
- [112](tdd-look.json "noticed") of these made the tests of the finished project fail. That is 96 of 100. In [10](tdd-look.json "old_tests_notice") cases the tests that the project had before would have been enough.
- [More than 85 of 100](code-review-and-quality/README.md "**Too easy** is more than 85 of 100.") is too easy by our own rule. We said before the first mistake was planted that this limit decides here, too.

[One file](tdd-look.json) has every mistake with its line, the code before and after it, and whether a test noticed it. **What this look does not show:** the functions are small, and a program chose the mistakes. We did not ask whether a test came before the code, and that is what [the skill](https://github.com/mattpocock/skills/blob/688f28b1fffc493a91d0d92f4a41ec1a8a853194/skills/engineering/tdd/SKILL.md) is about.

## With more than one session for each job

These three write a text for somebody who comes later. What it is worth shows only when a second agent works with it. A plan names that second session as [`[[second]]`](../README.md "**A second session.** Each `[[second]]` in `task.toml` starts in a new container with an empty home folder:"): a new container, and in it [only the files that the plan hands over](../README.md "It gets what `keep` names below `/work`, and nothing else."). [`TestASecondSessionGetsOnlyWhatItsPlanNames`](../../internal/session/second_test.go) proves it with the real Claude Code and a scripted model, for three later sessions after one.

| Skill | What we would count | What a first part takes |
|---|---|---|
| `how` | right answers of a second agent that has read only the explanation | one more session after each of the 36, so 72 |
| `create-verification-skill` | right verdicts of a second agent about four versions of a program, two of them broken | four more sessions after each of the 36, so 180 and about $22. That is more than our stop at $15 |
| `handoff` | hidden tests that pass after a second agent has finished the job from the document alone | a talk for each of the 12 jobs that Claude has begun and we have saved, a session that [goes on with it](../README.md "Claude Code accepts `--resume` with the path of a saved talk, a `.jsonl` file."), and one more after that, so 84 |

For `handoff`, each of the two parts has a test with the real client ([`TestTheRealClientContinuesASavedTalk`](../../internal/session/second_test.go) is the other one). Nobody has tried both in one job yet.

## What our recorder cannot do yet

**`frontend-ui-engineering`** needs a browser in the container of the judge. We would count whether a page works with the mouse, with the keyboard alone, with a screen reader and on narrow screens.

## No fair test that we know

- **`grill-me`** and **`grill-with-docs`** ask a person until a plan is clear. Whether the questions are good shows only in the answers. A program that plays the person has to understand every question, so it would be a model itself, and we would test both at once.
- **`spec-driven-development`** writes down what will be built, and then it has to stop until a person agrees. What it is worth lies in what that person corrects. A program can look for words in such a text, but it cannot say whether the text is right.
- **`improve-codebase-architecture`** proposes which parts of a program should become one. When we are wrong about that, no test fails and nothing gets slower. We would have to plant weak places by our own taste, and the number would only say how far the skill shares it.
