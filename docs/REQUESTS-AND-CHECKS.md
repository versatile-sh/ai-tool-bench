# Requests and checks of a new job

One page. How people ask is in [HUMAN-REQUESTS.md](HUMAN-REQUESTS.md), the files of a job are in [ADD-A-JOB.md](ADD-A-JOB.md).

AI models wrote the requests, the checks and the answers from outside that are in this repository so far. They followed these rules, which hold for people just as well. [What that weakens](LIMITS.md#ai-models-wrote-most-of-it) stands in the limits.

## The request

1. **Write down the one thing that you want to know**, and its answer in the pinned source with file and line. Then write the request.
2. **Write five requests, each as another person.** Somebody in a hurry, somebody who tells the story first, somebody who is annoyed. Three short, one middle, one detailed; the next job two, two and one.
3. **Do not say where the agent is.** No "This repository is". No instruction about how to work or how the answer must look.
4. **All five have the same right answer.** What a check expects must be asked in every one of them. When one request says more than the others, the check wants that only from this one ([`REQUEST`](../sessions/README.md "The variable `REQUEST` has the `id` of the request")). [At least two of our checks wanted it from all five](EVALS-AUDIT.md#can-a-check-ask-for-more-than-the-request). When a request does not name the library, the same word can mean a better known one: four of six answers to such a request about `semver` [explained the one of npm](../sessions/readings/DECISIONS.md), and we call them wrong.
5. **The answer must not be known from memory.** Change a value in the source, or ask for something that no documentation says. Then change every other place that states it: comments, documentation, tests, types. No side may see two truths. **Plant nothing that the world outside contradicts**, such as a version that never came out, a number that a public registry gives otherwise, or another licence. A careful agent knows better and says so, and its answer counts as wrong. The same happens with a published page that is out of date, so ask for nothing that changes from week to week, such as the newest snapshot. [Eight of our jobs](../sessions/readings/DECISIONS.md) had one of these two faults. Before a recording, let the model answer each job once and read whether it doubts the value.
6. **Do not give the answer away**, and do not ask a question that yes or no can answer by luck. Ask for a name, a number, a place, or yes or no with its reason.

`go run ./cmd/evals check sessions/<your plan>.toml` refuses a set that is too alike or unlike real requests.

## The check

7. **Run it when you can.** The behaviour of the code beats any pattern over text. But a check can let a wrong change pass: ours missed [10 of 21](EVALS-AUDIT.md#do-the-tests-judge-right-where-an-agent-changes-code "| 1 | 0 of 0 | 10 of 21") that somebody had written to fool them. So write down what a right change does, in `sessions/readings/passed/<job>.md`. Then readers judge every change that passed, and it is right only when both say so. A change that the check refuses stays wrong. Without that text the check decides alone, and only a change that it calls `UNCLEAR` goes to readers. When the library promises an old version of its language in writing, name it as [`promised`](../sessions/memory/tasks/found-zero-divisor/task.toml "promised = ") in `task.toml`. Then [a program](../sessions/promised/check.sh "still works with the version of its language that it promises in writing") looks whether the change still works there.
8. **The check of a free answer is only a first look.** It looks for the planted fact and for nothing else. It accepts a number in words, code instead of prose, missing articles, another order, typing errors. The page shows its word as "names the planted fact". Whether the answer is right, the readers decide.
9. **No patterns against false remarks.** We tried them for esbuild: 19 of 45 wrong answers that name the fact still passed, and 7 of 196 right ones were refused. Without them it is 3 of 196. A pattern cannot see that a sentence says the opposite of the source. Readers can.

## The test of the check

10. **Your own examples only show that the check can pass and can fail.** You wrote both with the same words in mind, so they do not show what it makes of the work of somebody else. Run it 20 times over your own right solution all the same, because a test of the library [can fail by luck](EVALS-AUDIT.md#can-a-check-fail-by-luck).
11. **Somebody who has not seen the check writes at least 12 answers for each job**: right and wrong ones, half of them clipped. A second person labels them again without seeing the first label. Where the two differ, the answer leaves the set. A wrong answer that names the fact all the same gets `names_fact = true`. The file goes to `sessions/held-out/<tool>/<round>/<job>.toml`.
12. **No limit accepts the check of a free answer.** The set shows where it refuses a right answer, and where it lets one through that lacks the fact. Repair what is plainly wrong and stop there, because the readers decide.
13. **The check of a job that changes code meets changes from outside**, at least three right and three wrong ones, and it has to judge every one of them rightly or call it `UNCLEAR`. A mistake that it cannot see stays in the set, under `known`, with the reason. A second person decides about each change, too, without seeing the first label.
14. **Publish the counts as they are.** Say "N of M test answers were judged wrongly", never "our checks are wrong in 2% of cases".

**Not every job has such a set.** The jobs of ast-grep, yek, difftastic, TOON, `flavors` and Graphify have none, and the set for html-to-markdown belongs to pages that we no longer ask about. For these jobs, [a table](EVALS-AUDIT.md#do-the-patterns-judge-right) counts how often the check and the readers differ about the recorded answers. The jobs that change code for `rtk`, `caveman` and `ponytail` [have one](../sessions/held-out/coding/1/set.toml), and [their checks let 4 of 86 wrong changes pass](EVALS-AUDIT.md "They let 4 of the 86 wrong changes pass and refused none of the 102 right ones.").

**Three tests hold these rules:**

- `TestEveryFreeAnswerHasATruthForItsReaders` refuses a job with a free answer when no text tells the readers what is true.
- `TestASetSaysWhatTheChecksMakeOfItsAnswers` runs every set in containers. It fails when the checks judge other answers wrongly than the last round in `set.toml` says.
- `TestTheCheckDecidesAboutAChangeAsTwoReadersDid` does the same for finished changes.

This prints the counts:

```sh
go run ./cmd/evals outside sessions/held-out/*/*
```

## The readings

15. **The published number of right answers comes from readers, not from the check.** Two AI models read every recorded answer, each alone, and a third reader decides where they differ. None of them is the model that answered, and none learns the tool, the side, the length or the price. The page says all of this and publishes every reading with its reason.
16. **Write what is true into `sessions/readings/truth/<job>.md`**: what must be in the answer, and what else is true. When a request can be understood in two ways, name both. Want no more than the request does: a list of places answers the question where a function is called. Prove every sentence, also those that are only "also true": [two of ours were false](../sessions/readings/DECISIONS.md). The readers see the source from before the answer, so tell them that an answer may say what it changed. They get this file and [the guide](../sessions/readings/GUIDE.md).
17. **The guide passes a test first.** On the sets from outside, the readers agree with the known verdict in at least 98 of 100 answers.

```sh
go run ./cmd/evals read -out <new folder> <sessions.json>
go run ./cmd/evals join -first <model>=<folder> -second <model>=<folder> -open <new folder> -date <day> -out readings.json <sessions.json>
```

When the two differ, `join` writes the files for the third reader into the folder after `-open`. Run it again with `-third <model>=<folder>`.
