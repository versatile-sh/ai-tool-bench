# How to test a skill, a plugin or a prompt

Copy [a small plan](../sessions/example-plan/plan.toml "An example to copy: one job and three sides."), put your tool on one of its sides, and write down your question before the first session. A rehearsal without a model then shows for free whether everything fits together. After that, a recording gives the same jobs to Claude on every side, and it costs money or a share of a licence.

## Is this the right kind of test?

**A tool that only changes a text or the output of a command does not need it.** [A case](ADD-A-CASE.md) tests that without a model, for free. This page is for what changes how an agent works: a skill, a plugin, a sentence in the instructions, a program that the agent has to call.

**It needs several projects.** One project counts as one piece of evidence, however often its jobs are done. With fewer than [6](../internal/stats/stats.go "FewestItems = 6") a test gives no verdict. Our test of the skill `unslop` has [12 jobs](../sessions/skills/unslop/case.toml "expect_items = 12"). [What such a recording uses](RECORD-IT-YOURSELF.md#what-it-takes) stands on the page about recording.

## Step 1: copy the example

```sh
cp -r sessions/example-plan sessions/my-plan # long: this writes a folder of yours
```

| File | What is in it |
|---|---|
| [`plan.toml`](../sessions/example-plan/plan.toml) | the sides, the projects, the sizes, and the amount at which a recording stops |
| [`case.toml`](../sessions/example-plan/case.toml) | your question, and what an answer to it cannot say |
| [`skill/`](../sessions/example-plan/skill/SKILL.md) | what is tested: here a skill of a few lines that we wrote for this page |
| [`tasks/`](../sessions/example-plan/tasks/strip-picocolors/task.toml) | the jobs, each with its hidden check |

In `plan.toml`, `order_seed` gets a text of your own. The random order of the sides is drawn from it.

## Step 2: put your tool on a side

A side is one block `[[arms]]` in `plan.toml`. All sides get the same request and start together, in a random order ([`TestAllArmsStartTogetherInARandomOrderThatCanBeRepeated`](../internal/session/record_test.go)). Each one has a container of its own, in which nothing of an earlier session is left ([`TestNothingOfAnEarlierSessionIsLeft`](../internal/session/isolation_test.go)). The example has three:

| Side | What it gets | Why it is there |
|---|---|---|
| `no-skill`, the baseline | the request alone | everything is compared with it |
| `plain-sentence`, the control | the request, and one sentence that asks for the same as the skill | without it, nobody knows whether the skill did it, or whether any sentence would have |
| `short-answer`, the tool | the request with `/short-answer` before it | it is what you test |

We chose a third side for [every test of a skill](../sessions/skills/README.md "the request and one short sentence that asks for the same as the skill"). It speaks against it that every recording gets half as large again. A plugin with hooks needs another control: [one that does nothing](../sessions/plan.toml "Without this side, the weight of any added text would look like the effect of a tool.").

**These fields say what your side is:**

| You test | The fields | One of ours |
|---|---|---|
| a skill in a folder of yours | `folder`, an `install` that copies it to `~/.claude/skills/<name>/`, and `skill = "<name>"` | [the example](../sessions/example-plan/plan.toml) |
| a skill that somebody published | the same, with `inputs` in place of `folder` | [`unslop`](../sessions/skills/unslop/plan.toml "cp /inputs/skill/skill ~/.claude/skills/unslop/SKILL.md") |
| a plugin | `inputs`, and `install = "claude plugin marketplace add /inputs/<name> && claude plugin install <plugin>@<marketplace>"` | [`caveman`](../sessions/plan.toml "claude plugin marketplace add /inputs/caveman && claude plugin install caveman@caveman") |
| a program with a hook | `inputs`, `path`, and the command with which it installs itself | [`rtk`](../sessions/plan.toml "rtk init -g --agent claude --auto-patch") |
| a program that the agent has to call | `inputs`, `path`, `program = "<command>"`, and a line in `~/.claude/CLAUDE.md` that tells the agent about it | [`comby`](../sessions/rewrite-comby.toml "The command line program comby 1.9.0 is installed here.") |
| a sentence in the instructions | `install = "mkdir -p ~/.claude && echo '<sentence>' >~/.claude/CLAUDE.md"` | [`one-sentence`](../sessions/plan.toml "echo 'Follow YAGNI principles, and prefer one-liner solutions.' >~/.claude/CLAUDE.md") |
| a sentence after the request | `prompt_suffix` | [the example](../sessions/example-plan/plan.toml "prompt_suffix =") |
| a server for tools (MCP) | take `--strict-mcp-config` out of `agent`, for every side | [a plan without a result yet](../sessions/memory/plan.toml) |

- **The installation has no network.** Only the container of the agent has one ([`TestTheSignInNeverReachesAFileALogOrACommand`](../internal/session/record_test.go) looks at every container). So whatever your tool needs is an input of the plan, `[inputs.<name>]`: a file or an archive with its address and its hash, or a repository with its commit. `curl -fsSL <address> | sha256sum` prints the hash. Other bytes are refused ([`TestADifferentDownloadIsRefusedAndNotKept`](../internal/inputs/inputs_test.go)).
- **Decide who starts the skill.** With `prompt_prefix = "/<name> "` every request starts it, as a person would. Without that line the agent decides, and a session in which it leaves the skill alone still counts. These are two different questions. Every page says how often the tool was used, for example in [60](../results/skill-unslop.json "arms[name=unslop].tool_runs.used") of [60](../results/skill-unslop.json "arms[name=unslop].tool_runs.of") sessions of `unslop`.
- **`version` prints what was installed.** With `release` beside it, a tool of another version never starts ([`TestAnotherReleaseThanThePinnedOneNeverStarts`](../internal/session/record_test.go)).
- **After the first session your tool stays as it is.** Its files and settings belong to the fingerprint of the recording ([`TestTheFingerprintCoversWhatCanChangeANumber`](../internal/session/plan_test.go)). With another word in the skill, the recorder asks for a new folder.

## Step 3: write the question before you record

`case.toml` becomes the page of your result. Somebody who writes it after the first number will find a question that fits the number. So write it now, and change it no more.

- **`[[arms]]`** has the same names as the plan. What the plan calls a `tool` is a `candidate` here.
- **`[[comparisons]]`** has one question in each block: `arm` against `against`. `thesis` is what you expect, so that the result can say no. The question for which you make this test gets `main = true`, and [the others are corrected apart from it](EXACT-RULES.md#main-questions-and-second-questions).
- **`[[metrics]]`**: the first number decides, and the first yes or no says whether the work stayed right. [Ten questions are the most](EXACT-RULES.md#which-questions-holm-corrects-together). A number with `question = false` is only shown.
- **`limits`** says what your test cannot show.
- **`expect_items`** is the number of jobs in the folder `tasks`.

## Step 4: write the jobs

[How to add a job](ADD-A-JOB.md) goes through the one of the example: the request in five wordings, solutions, and the hidden check. It is the longest part of the work.

## Step 5: rehearse it without a model

```sh
go test -count=1 -run SmallPlan ./internal/session # long: it starts containers
PLAN=my-plan/plan.toml go test -count=1 -run SmallPlan ./internal/session # long: the same for your plan
```

Two tests run. [`TestEveryJobOfASmallPlanTellsRightFromWrong`](../internal/session/example_test.go) proves [the check of each job](ADD-A-JOB.md#step-5-prove-it). [`TestASmallPlanGoesFromItsSessionsToAPage`](../internal/session/example_test.go) is the rehearsal. The real Claude Code does your first job on every side, and a small server stands in place of the model: it only sends your `solution.patch` as the work. Then the programs that judge a recording, look at it and publish it make a page from these sessions, in a temporary folder.

It fails when

- your tool cannot be installed, or wants the network for it;
- Claude Code does not know the skill of a side, or knows it on another side too;
- the request starts the skill, and its text does not reach the model;
- the hidden check refuses your right solution;
- `case.toml` has another number of jobs than the plan, or other sides.

It cannot show whether an agent uses your tool by itself, how well it works with it, or what a session costs. Only a model shows that.

## Step 6: record the smallest size

[How to record it yourself](RECORD-IT-YOURSELF.md) goes from the sign-in to your page.

## What this does not prove

- **You want one side to win.** You chose the jobs and wrote the checks and the plain sentence. Before the first session, show them to somebody who does not care which side wins. [We have the same weakness](LIMITS.md#we-plan-test-and-judge-ourselves).
- **A result holds for what was tested:** this version of your tool, [this agent and this model](LIMITS.md#one-agent-and-nearly-always-one-model), in these projects.
