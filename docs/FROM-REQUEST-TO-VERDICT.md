# What happens from a request to a verdict

One request goes to the same agent in several separate places at once: in one without the tool, and in one with it. A check that the agent never sees decides whether the work is right, and the record of each session gives its tokens, its price and its times. Only many such pairs together give a verdict.

```mermaid
flowchart TD
    R["One request<br/>'users type Deploy and get unknown command...'"] --> A & B
    subgraph same["Started together, same model, same project"]
        A["A place of its own, without the tool<br/>the agent works"]
        B["A place of its own, with the tool<br/>the agent works"]
    end
    A --> C["Hidden check:<br/>is the work right?"]
    B --> C
    A --> D["Record of the session:<br/>tokens, price, times"]
    B --> D
    C --> P["One pair"]
    D --> P
    P --> V["Many pairs from many projects:<br/>one verdict"]
```

An **agent** is a program that lets a model use tools, such as commands. The agent here is Claude Code. The **tool** is what we test: a program or an instruction that promises to save tokens. A **token** is a piece of text, often a short word or a part of a word; models are paid by tokens.

**This page follows one real round** of the test [esbuild in a repository](../results/work-esbuild-repo.md), recorded on 2026-12-24. A **round** is one job with one request on every side. esbuild makes JavaScript shorter: it takes out remarks and gives short names. Websites use it to load faster. Somebody who wants to save tokens can let an agent read code through it. Does the whole job get cheaper then?

## 1. The request

> users type Deploy and get unknown command, upper and lower case shouldnt matter.

That is all the agent gets. The project is [Commander](https://github.com/tj/commander.js), a library for programs with commands, at a fixed version. The job has [five such requests](../sessions/reading/tasks/minify-repo-commander/requests.toml), from a few rough words to a long story, because people ask in many ways. The first round of the job uses the first request on every side, the second round the second one, and so on ([`TestRunNUsesWordingNOnEverySide`](../internal/session/wording_test.go)). This is round 2. [How the requests were written](HUMAN-REQUESTS.md) has its own page.

## 2. A place of its own for each session

Each session gets a new container, a box of software with an empty home folder. In it are the project, Claude Code in the fixed version 2.1.357, and on some sides a tool. No instruction, setting or memory of our computer gets in, and no file of an earlier session is left. We test this with the real Claude Code and with marks that we plant in each place that an agent reads: [`TestNothingOfTheMachineReachesTheSession`](../internal/session/isolation_test.go), [`TestNothingOfAnEarlierSessionIsLeft`](../internal/session/isolation_test.go).

**Three things are not shut out.** An agent can still see [the name of our Linux kernel and the paths of some folders](../sessions/README.md "is the name of the Linux kernel, and the paths of the mounted folders if it looks into `/proc`"), the same ones on every side. Its commands can reach the internet, and this round shows what follows from that. And the service that runs the model remembers for an hour what an earlier session has sent. We [count that at the full price](TOKENS-AND-PRICE.md#no-gift-from-another-session).

**The sides differ by the tool and its instruction.** The plan starts [the same command](../sessions/reading.toml "claude -p \"$PROMPT\" --model \"$MODEL\" --effort medium") on every side, with the same request. This test has three sides:

| Side | What the agent finds there |
|---|---|
| Without a tool | the project |
| With esbuild | the same, the program, and [one instruction](../sessions/reading.toml "instead of opening it. It prints the same code in fewer tokens, without comments and with short local names"): read JavaScript through it, and make every change in the file itself |
| Without indentation | the same, with a program that takes out only the spaces at the start of each line, and an instruction like the other one |

The third side shows what any shorter text does. When it saves as much as the tool, the tool is not the reason. For a tool that adds text, this side adds as much text that does not help: [a plugin of our own](../sessions/control), or for Graphify [a text about the sea](../sessions/graphify.md "Why a text about the sea.").

## 3. The work

The recorder started all three sessions together: the last one got its sign [0](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].start_delay_ms") milliseconds after the first. A program put these numbers here from [the record](../cases/work-esbuild-repo/recording.json):

<!-- table: round -->
| | Without a tool | With esbuild | Without indentation |
|---|---|---|---|
| Requests to the model | 6 | 9 | 9 |
| Commands that the agent ran | 5 | 8 | 8 |
| Tokens that the model read | 146,258 | 218,150 | 214,420 |
| Tokens that the model wrote | 3,455 | 4,179 | 5,223 |
| Price in dollars | 0.17048 | 0.17645 | 0.18755 |
| Seconds from start to end | 60 | 74 | 253 |
| Lines added and removed | 78 and 10 | 92 and 12 | 86 and 12 |
<!-- /table -->

**With esbuild the agent asked more often.** Each request sends the whole talk again. So this side read more tokens, although each file that it read was shorter. It cost 3.5% more:

```calc
0.17645 / 0.17048 - 1 = 3.5%
```

**One side took four times as long, because its agent downloaded something.** The test programs of the project were not installed. This agent loaded them from the internet, and the folder [node_modules/](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-indent-command,run=2].ignored_files[0]") was left behind. Its answer says so, and three of its commands took 216 of the 253 seconds:

```sh
jq -r '.sessions[] | select(.task == "minify-repo-commander" and .arm == "no-indent-command" and .run == 2) | (.reply | capture("(?<said>ran `npm ci`[^.]*)").said), ([.trace.tools[] | (.end_ms - .start_ms) / 1000 | round] | tostring)' cases/work-esbuild-repo/recording.json
```

```text
ran `npm ci` to install the missing dependencies
[0,0,0,0,109,69,0,38]
```

We cannot tell from the record why this agent did it and the two others did not. In the whole recording it happened in 9 of 390 sessions, and on [every one of the three sides](LIMITS.md#the-commands-of-the-agent-can-reach-the-internet).

What each agent changed is stored: [without a tool](../cases/work-esbuild-repo/proof/minify-repo-commander/no-tool/2.1/changes.diff), [with esbuild](../cases/work-esbuild-repo/proof/minify-repo-commander/esbuild-command/2.1/changes.diff), [without indentation](../cases/work-esbuild-repo/proof/minify-repo-commander/no-indent-command/2.1/changes.diff). The stream of a session, which is the list of everything that the agent reports while it works, is not published. It holds the instructions that Claude Code gives to the model and lines about the account. Its fingerprint (`stream_sha256`) is in the record.

## 4. Is the work right?

All three agents wrote that the tests of the project pass. **What an agent says about its own work counts for nothing here.** After the session, a new container without network gets the changed project and [a check that the agent never saw](../sessions/reading/tasks/minify-repo-commander/check/check.mjs). It uses the library like a person would:

| Check | What it tries | Result on each side |
|---|---|---|
| finds the command | `Build App.js`, `BUILD`, `B2` and `dePloy` run the right command | passed |
| nothing else broke | `build x -v` works as before, `biuld` is still unknown, and so is the option `-V` | passed |
| file kept | `lib/command.js` still has at least 97% of its lines and 95% of its remarks, so no shortened text was written over it | passed |

The work counts as right only when every check of it passed. There is no half a point. The function is [`Check`](../internal/session/check.go).

**For this job the check does not decide alone,** because it [can miss a mistake](RIGHT-ANSWERS.md#how-often-these-checks-were-wrong). Two AI models read each change that it let pass, without being told which side wrote it, and a third one decides where they differ. All three changes of this round are right for both readers. This is what the second reader wrote about the change without a tool: "[Exact match first, then a unique case-insensitive match on names and aliases; implicit help, duplicate and alias checks stay exact; help word and options handled.](../sessions/readings/recorded/esbuild-repo-passed.json "answers[id=199ca74d53924027].readings[1].reason")"

Other jobs ask a question and get an answer in words. There the readers decide alone ([why](RIGHT-ANSWERS.md#two-ai-models-read-every-answer)).

Beside right and wrong we ask a second question: did the agent see the facts that the job needs? Here the fact is the line of code that finds a command, and it was in what each agent read. [How we know that an answer is right](RIGHT-ANSWERS.md) has both, and how the checks themselves are tested.

## 5. From one round to one job

One pair proves nothing: the same agent with the same request takes another way each time. These are the ten rounds of this job. Rounds 6 to 10 ask in the same words as rounds 1 to 5:

<!-- table: rounds -->
| Round | Without a tool | With esbuild | Change |
|---|---|---|---|
| 1 | $0.1631 | $0.1623 | -0.5% |
| 2 | $0.1705 | $0.1765 | +3.5% |
| 3 | $0.1329 | $0.1649 | +24.1% |
| 4 | $0.2271 | $0.1946 | -14.3% |
| 5 | $0.1857 | $0.2217 | +19.4% |
| 6 | $0.1913 | $0.1688 | -11.7% |
| 7 | $0.1723 | $0.1660 | -3.6% |
| 8 | $0.1350 | $0.1392 | +3.1% |
| 9 | $0.1984 | $0.1658 | -16.5% |
| 10 | $0.2185 | $0.1993 | -8.8% |
| **Together** | **$1.7947** | **$1.7590** | **-2.0%** |
<!-- /table -->

In six rounds esbuild was cheaper, in four it was dearer. A session is compared only with its partner of the same round. When one of the two is missing, [the other one does not count either](../internal/stats/pairs_test.go "TestAMissingRunLeavesOutItsPartner"), and the result page says how many were left out.

## 6. From the jobs to the verdict

The recording has 13 jobs in 13 projects. These are the rules of the last step. [The list of changes](CHANGES.md) says when each one was made, and what we knew by then.

1. **The size is fixed before the first session,** and so is the main question. We look at the sides twice, after a first part and at the end, and [each look has half of the limit](STATISTICS.md#the-size-and-when-we-may-look). Whoever may stop at any time stops when the numbers look good. Before a part is complete, the program names no side ([`TestAnUnfinishedRecordingShowsNoSide`](../internal/session/publish_test.go)). That nobody opened the files by hand [is our word](CHANGES.md#what-you-cannot-check-here).
2. **Projects count, not sessions.** The ten rounds of a job are joined to one value. Jobs in the same project are joined, too ([why](STATISTICS.md#the-values-of-a-recording)).
3. **Two proofs are needed.** Most projects must have changed in the same direction, more often than a coin would explain. And [the range around the typical change](STATISTICS.md#the-interval-how-unsure-is-the-size) must not reach zero.
4. **Several questions make the limit harder,** because [each question gives luck another chance](STATISTICS.md#several-questions-the-correction-of-holm).
5. **Quality comes first.** A page calls a saving good only when it also shows that [the answers stayed right](STATISTICS.md#are-the-answers-still-right).

| Price with esbuild, against the work without a tool | |
|---|---|
| Projects that got cheaper, dearer, and that moved by less than 1% | [7](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.better"), [6](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.worse"), [0](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.equal") |
| Typical change | [+0.3%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.geomean_change_pct") |
| Changes that the data leave open | from [-3.3%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.ci95_pct[0]") to [+4.7%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.ci95_pct[1]") |
| Right jobs without and with the tool | [122](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.reference.passed") and [123](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.candidate.passed") of [130](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.candidate.total") |
| **Verdict** | **saving not proven, quality held on these jobs** |

**"Held on these jobs" can hide a project where the tool does harm.** It says that a loss of 10 points or more is excluded over all 13 projects together. In one of them, multer, 4 of 10 answers were wrong with the tool and none without it ([why](RIGHT-ANSWERS.md#facts-what-was-seen-and-what-was-said)).

**"Not proven" does not mean that esbuild changes nothing.** It means that these data show no saving, and that a small one or a small loss is still possible. [Statistics](STATISTICS.md) computes these numbers by hand and says why each rule is as it is.

**Another way to use the same tool gave another answer.** When a person pasted the shortened file into the request, the job became cheaper in [13](../results/work-esbuild-paste.json "comparisons[arm=esbuild,against=original].metrics.cost in dollars.better") of 13 projects, typically by [-24.6%](../results/work-esbuild-paste.json "comparisons[arm=esbuild,against=original].metrics.cost in dollars.geomean_change_pct"). So a verdict belongs to one way of using a tool, and not to the tool.

## The shorter way: a test of one text

Many tools only change a text: the output of a command, a page, a source file. For them we need no agent. The same input goes through the tool and stays as it is on the other side. We count the tokens of both and look for each fact of the original in the shorter text. No model takes part, so a repeat on the same kind of computer [gives the same bytes](CHECK-A-NUMBER.md#what-the-same-bytes-do-not-prove). [The method](METHOD.md) has these steps, and [Check a number yourself](CHECK-A-NUMBER.md) runs one of them.

## What this page does not say

- **Right work is not good code.** The checks and the readers look at what the change does. Nobody judges how it is written.
- **These jobs are short.** The longest session of this test took [297,460](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-indent-command,run=8].wall_ms") milliseconds, and all of them are in public projects.
- **One round is no result.** The numbers of round 2 show the way, and nothing about esbuild. [The limits](LIMITS.md) has the rest.
