# Tests of skills

A skill is a text that tells an agent how to work. A test of it gives real jobs to the same agent in three ways, all at the same moment, and a program that uses no model judges the result. To test a skill of your own, begin with [a small example](../../docs/TEST-A-SKILL.md). This page is about ours.

| Side | What it gets |
|---|---|
| `no-skill` | the request alone |
| `plain-sentence` | the request and one short sentence that asks for the same as the skill |
| the name of the skill | the request with `/name` before it, as a person starts a skill |

The text of a skill belongs to its author. It is downloaded at a pinned commit, checked by its hash, and exists only inside the container of its side. It is never copied into this repository.

What each test asks, the number that decides and the plain sentence were written before any test ran. They stay as they are.

Which skills we can test next, and for which we know no fair test, stands on [a page of its own](NEXT.md).

## The files

```text
sessions/skills/<skill>/
  plan.toml          the sides, the sizes and the limits; ../README.md explains every field
  case.toml          the question, the thesis and the limits of the result, written before the recording
  cases/<part>.toml  the same for each part, when the plan has parts, for example one for each model
  judge/main.go      the judge
  tasks/go.mod       keeps Go files of the tasks out of our packages
  tasks/<id>/
    task.toml        the id, the library, and the names of the checks
    requests.toml    the same request in the words of five people
    start.patch      what the agent finds in its workspace
    solution.patch   what repairs the planted faults, if there are any
    check/           hidden from the agent
      facts.toml     what the judge looks for
      own-tests.sh   starts the tests of the project, if it has any
      read.toml      what readers decided about open lines, written after the recording
    answers/         answers that prove the judge: folders that are copied over the workspace, or patches
      right*         at least two
      wrong*         at least two
```

Two tests have the plan and the case in `work.toml` and `work-case.toml`, [performance-optimization](performance-optimization/README.md) and [typescript-best-practices](typescript-best-practices/README.md). One judge serves both.

## The judge

A judge is a function that looks at the workspace and returns counts and checks, started by `judge.Main`. [internal/judge](../../internal/judge) has what judges share.

- **Counts** are so many right ones of so many. The first one decides, and the second one is the other half of the quality.
- **Checks** are a yes or no, under the names that `task.toml` lists. They say whether a person would call the job done.
- An answer that is missing gets 0. An error means that the judge itself is broken.
- No judge looks for favourite words of the skill, and none asks a model.
- Sometimes a judge cannot decide about a line of a free answer. Then it prints `OPEN <job> <line>` and not a guess. The recorder counts these lines, and [`Recording.Read`](../../internal/session/readings.go) refuses to publish the recording while one is left ([`TestWhatAJudgeLeavesOpenWaitsForAReader`](../../internal/session/open_test.go)). Readers who do not know the side decide, their answers go into `check/read.toml`, and `sessions judge` lets the judge look again. [code-review-and-quality](code-review-and-quality/README.md#how-a-review-is-judged) works like that.

## The proof

[`TestTheJudgeOfASkillTellsRightFromWrong`](../../internal/session/skills_proof_test.go) runs over every folder here, in containers without network:

1. The tests of the project pass before the agent starts.
2. For every planted fault a hidden test fails at the start and passes on `solution.patch`. This part does not ask the judge.
3. For everything that looks wrong and is right, a hidden test passes at the start.
4. An empty answer gets 0 in the first count.
5. Every right answer gets everything in both counts, and the job counts as done.
6. Every wrong answer gets less than half in one of the two counts, and the job does not count as done.
7. A fault that comes only with the new work, marked `new` in `facts.toml`, is there in a wrong answer in which everything else works.
8. For every answer the judge counts every number that the case compares.

[`TestTheCaseOfASkillCanBePublishedBeforeAnythingIsRecorded`](../../internal/session/skills_case_test.go) fills a whole recording with invented numbers and publishes it into a temporary folder. So a mistake in the case shows before the sessions and not after them.

[`TestTheRealClientGivesEachSideOfASkillWhatItsPlanSays`](../../internal/session/skills_client_test.go) starts the real client on all three sides, with a scripted server in place of the model. It reads what the model would get: the skill is loaded on its own side and on no other one, and all three sides get the same request.
