# How to record it yourself

The recorder starts real sessions of Claude Code in containers, keeps what each one did, and goes on where it stopped. The smallest size of our test of the skill `unslop` has 3 sessions and costs about $0.38 at list price, and the whole test has 180 and costs about $23. As far as we know, nobody but us has recorded with this program yet, so [tell us](https://github.com/versatile-sh/ai-tool-bench/issues) what fails.

This page goes through that test, because a program judges all of it ([its page](../sessions/skills/unslop/README.md#how-a-text-is-judged "A program does all of it, and no model decides about a text.")). In our other recordings, two more AI models [read the answers or some of the changes](../sessions/readings/README.md#do-it-again), and you would have to ask them yourself. For a test of your own, [write and rehearse its plan first](TEST-A-SKILL.md). Then use the same commands with it.

## What it takes

```sh
go run ./cmd/sessions sizes --plan sessions/skills/unslop/plan.toml
```

```text
size   sessions  per arm  tokens        hours  list price  stops at
trial  3         1        0.3 million   0.0    $0.38       $3.00
first  36        12       3.8 million   0.4    $4.60       $12.00
final  180       60       19.2 million  2.0    $23.00      $45.00
```

- **A computer** with Linux on x86-64, Docker, git and Go. [The front page](../README.md#run-it) says which versions.
- **A Claude subscription or an API key.** With a subscription nobody pays these dollars. What you use up is its limit, and [nobody can say before which share of it](../cmd/sessions/main.go "No one knows yet which share of the limits of a licence this is").
- **Time.** The hours count one round after the other, and no wait for a quiet computer. A round is one job, done once on every side.

**What you risk.** Each session has your sign-in and the internet, because Claude Code needs both, and Claude runs [every command without asking](../sessions/skills/unslop/plan.toml "--permission-mode bypassPermissions"). It sees no folder of yours ([`TestNothingOfTheMachineReachesTheSession`](../internal/session/isolation_test.go)). But a command in the container can read the token: [`TestATokenThatTheAgentPrintsIsHeldBack`](../internal/session/client_test.go) does exactly that. So test only what you would also run without a container. And [read a plan of somebody else like a script](../SECURITY.md "Treat a case or a plan from a stranger like a script: read it before you run it.") before you record it.

## Step 1: look at your computer

```sh
go run ./cmd/aibench doctor --plan sessions/skills/unslop/plan.toml # long: it starts two containers
```

It names each fault with its repair: Docker, room on the disk, processors, the sign-in of step 2. All sides of a job start together, so three sides want six processors. With three to five, add `--processors-each 1` to `record`. With fewer, sessions share a processor. Then [the recorder leaves most times out](../cmd/sessions/main.go "so sessions share them and most times will be left out"), and tokens, prices and answers still count.

## Step 2: sign in, without your AI agent

If an AI agent helps you, do this step alone, in a terminal of your own. What an agent reads goes to the maker of its model and into its log.

With a subscription, in bash or zsh:

```sh
claude setup-token # long: it opens your browser and prints a token
read -rs CLAUDE_CODE_OAUTH_TOKEN && export CLAUDE_CODE_OAUTH_TOKEN # long: paste the token here; it does not appear on the screen
```

Only the first line needs Claude Code on your computer. The recorder brings [a pinned one of its own](../sessions/skills/unslop/plan.toml "[inputs.claude]") into each container.

- **The token** lasts one year and ["requires a Pro, Max, Ultra, Team, or Enterprise plan"](https://code.claude.com/docs/en/authentication#generate-a-long-lived-token "read 2026-12-24"). That page does not say how to take it back, so keep it like a password.
- **Ask whether your use is allowed.** Anthropic writes that this sign-in "is designed to support ordinary use of Claude Code", and that it may act against other use "without prior notice" ([its rules](https://code.claude.com/docs/en/legal-and-compliance "read 2026-12-24")). Whether 180 sessions in two hours are ordinary, the page does not say, and we do not know.
- **Turn off usage credits** in your account, under Settings and Usage. ["Once disabled, you'll only have access to your plan's included usage."](https://support.claude.com/en/articles/12429409-manage-usage-credits-for-paid-claude-plans "read 2026-12-24") The recorder also stops when Claude Code says that credits are in use, but the sessions of that moment have used some already.

With an API key you pay for each token. Read it into `ANTHROPIC_API_KEY` in the same way, give it a low limit in your account, and add `--api-key` to `record`. All our published recordings used a subscription, which our files call a [licence](../cases/skill-unslop/recording.json "sign_in"). With a key we tried only [a small server without a model](../internal/session/client_test.go "func TestTheRealClientUsesTheKeyOnlyWhenAsked").

The recorder hands the sign-in to the container of the agent and to nothing else. It looks for it in every file before it writes one ([`TestTheSignInNeverReachesAFileALogOrACommand`](../internal/session/record_test.go)).

## Step 3: three sessions first

In the same terminal:

```sh
go run ./cmd/sessions record --plan sessions/skills/unslop/plan.toml --size trial --out .cache/sessions/unslop-trial --yes # long: it starts 3 sessions with a model
go run ./cmd/sessions look --plan sessions/skills/unslop/plan.toml --size trial --next first --out .cache/sessions/unslop-trial # long: it reads what the line above recorded
```

Without `--yes` nothing starts. `look` says whether the sessions are sound, what one costs, and whether the next size fits below its limit. It says nothing about which side is better. With a subscription, look at `/usage` in Claude Code before and after. So you learn what a session takes from your limit.

Then wait an hour. The cache of the API still has the text of these three sessions, and [the next ones would find it](../sessions/README.md#how-the-dollars-are-counted "So leave an hour between a trial and a recording that asks the same words.").

## Step 4: the whole test

```sh
go run ./cmd/sessions record --plan sessions/skills/unslop/plan.toml --size first --out .cache/sessions/unslop-again --yes # long: it starts 36 sessions with a model
go run ./cmd/sessions look --plan sessions/skills/unslop/plan.toml --size first --next final --out .cache/sessions/unslop-again # long: it reads what the line above recorded
go run ./cmd/sessions record --plan sessions/skills/unslop/plan.toml --size final --out .cache/sessions/unslop-again --yes # long: it starts 144 more sessions with a model
```

**It can stop, and the same command goes on.** Finished rounds stay, and only what is missing starts.

| What happens | What the recorder does |
|---|---|
| Your subscription reaches a limit | It stops. Start it again when the limit is back ([`TestALimitOfTheAccountStopsCleanlyAndTheRestFollowsLater`](../internal/session/record_test.go)) |
| The next round could pass the amount under `stops at` | It does not start this round ([`TestTheBudgetStopsBeforeItCouldBePassed`](../internal/session/record_test.go)) |
| The computer goes down | The sessions at work are lost, and their highest possible price counts as spent ([`TestMoneyOfSessionsLostInACrashIsNotForgotten`](../internal/session/record_test.go)) |
| The API breaks off a session | The next start repeats the whole round, so that every side has the same moment ([`TestAContinuedRecordingRepeatsTheWholeBlockThatTheAPIBroke`](../internal/session/record_test.go)) |
| The plan has changed since the start | It refuses, and asks for a new folder (the same test) |
| The computer is busy | A round waits for quiet processors, [five minutes at the most](../cmd/sessions/main.go "how long a round waits for a quiet computer; then it starts anyway and loses the times of its commands"). Then it starts anyway, and the times of its commands are left out |

## Step 5: from the recording to a page

```sh
go run ./cmd/sessions publish --plan sessions/skills/unslop/plan.toml --size final --out .cache/sessions/unslop-again --as unslop-again # long: it reads your recording
go run ./cmd/aibench run unslop-again # long: the case exists only after the line above
```

The first line writes the folder `cases/unslop-again`. The second one writes the page `results/unslop-again.md`, with the same tables as [ours](../results/skill-unslop.md). Nothing leaves your computer. `--as` gives your recording a name of its own, so that ours stays beside it ([`TestASecondRecordingStandsBesideThePublishedOneAndCountsNowhere`](../internal/session/publish_test.go)). For a test of your own, leave it out.

While sessions are missing, `publish` only says how many there are, and names no side ([`TestAnUnfinishedRecordingShowsNoSide`](../internal/session/publish_test.go)).

## Your numbers and ours

- **They will differ.** A model answers differently each time. So compare the verdicts and the ranges, and not the digits.
- **Do not add them up.** Both recordings have the same jobs, and more runs of the same jobs [are no new evidence about other ones](STATISTICS.md#the-values-of-a-recording).
- **We have no rule for how far apart they may be.** None of our tests has a second recording on these pages, so we do not know how much luck alone moves them. When your range and ours do not even touch, luck is a poor explanation. Then something else has changed, for example [the model behind the same name](LIMITS.md#the-model-can-change-without-a-word), or one of us made a mistake. Either way, [we want to know it](https://github.com/versatile-sh/ai-tool-bench/issues).

## What nobody has tried yet

- **Another computer or another account.** All our recordings come from [one of each](LIMITS.md#one-computer-one-account-a-few-hours-the-prices-of-one-day).
- **A job after an earlier session.** The recorder can do it ([A second session](../sessions/README.md#a-skill-a-person-and-a-second-session)), and no published recording has one.
- **Long work.** [All our jobs are small](LIMITS.md#the-jobs-are-small-and-nobody-answers-back), and no plan of ours gives a session more than an hour.
- **Another agent than Claude Code.** Besides Claude Code, the recorder understands one simple format ([`Generic`](../internal/session/adapter.go)). Only our tests use it.
