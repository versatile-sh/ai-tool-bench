# What these results do not say

They do not say whether a tool pays for you: every recording uses one agent, projects that we chose, and requests that imitate people. This page names each weakness that we know, how large it is, what we do about it and what stays open. Where it says "unknown", nobody has measured it, and that is so for most of the heavy ones.

**Two of them first, because they are easy to miss.** What the first part of a recording proves [can be gone when the recording is complete](#a-first-part-can-prove-something-that-does-not-last), and that happened with one of four such proofs. And the commands in the tests of `rtk` were chosen from 8,880 public sessions, of which 81% come from [one agent program](#one-program-ran-most-of-the-sessions-that-chose-our-commands), the one of the people who published them.

**On this page:** [the heaviest](#the-heaviest-ones) · [what was tested](#what-was-tested) · [the words of a verdict](#what-the-words-of-a-verdict-hide) · [right and wrong](#how-right-and-wrong-are-decided) · [the recording](#what-happens-during-a-recording) · [tests of single texts](#the-tests-of-single-texts) · [ourselves](#ourselves) · [where you have to take our word](#where-you-have-to-take-our-word)

## The heaviest ones

| Weakness | In one sentence |
|---|---|
| [We chose the projects](#we-chose-the-projects) | All our statistics assume a random draw, and there was none |
| [One agent, and nearly always one model](#one-agent-and-nearly-always-one-model) | With another agent a result could turn around |
| ["Held" still allows a loss](#held-still-allows-a-loss) | In one project of thirteen, 4 of 10 right answers can vanish, and the word is still "held on these jobs" |
| ["Not proven" is mostly a lack of size](#not-proven-is-mostly-a-lack-of-size) | A tool that helps in 8 of 10 projects stays unproven in half of all recordings |
| [The agent may leave the tool unused](#the-agent-may-leave-the-tool-unused) | With `ast-grep` it did so in 109 of 130 sessions. That test says what an instruction does, and hardly anything about the tool |
| [Our own checks can be wrong](#our-own-checks-can-be-wrong) | Somebody tried to fool seven of them, and 10 of 21 wrong changes got through. Readers judge every change of these seven jobs now, too |
| [Some checks of code ask for more than the request](#some-checks-of-code-asked-for-more-than-the-request) | At most 12 wrong verdicts are known so far, on all sides together. We judge 492 sessions again, and until then a small difference in right coding jobs says nothing |
| [One request can make the difference](#one-request-can-make-the-difference-in-right-jobs) | In one recording, one side has three right answers more, and they say nothing about the tool. In another, a few requests decide whether the page may say "worse" |
| [AI models read the answers](#ai-models-read-the-answers) | Two models can share one mistake, and no person has looked so far |
| [A shorter text is no cheaper job](#a-shorter-text-is-no-cheaper-job) | Most of our tests measure only texts. `rtk`, esbuild and ast-grep make texts much shorter, and for an agent that works in a whole project no saving is proven with any of them |

## What was tested

These recordings of whole jobs are published so far. "Projects" counts the code bases. A project counts once, however many sessions it has.

<!-- table: sizes -->
| Recording | Size so far | Model | Projects | Sessions | The longest took | Rounds without the times of their commands | Rounds without any time |
|---|---|---|---|---|---|---|---|
| [agent-comby-again](../results/agent-comby-again.md) | all | `claude-sonnet-5-6` | 24 | 144 | 292 seconds | 22 of 72 | 13 |
| [agent-rewrite-codemod](../results/agent-rewrite-codemod.md) | all | `claude-sonnet-5-6` | 13 | 390 | 1200 seconds | 45 of 130 | 28 |
| [agent-rewrite-comby](../results/agent-rewrite-comby.md) | all | `claude-sonnet-5-6` | 13 | 390 | 1129 seconds | 70 of 128 | 39 |
| [agent-sessions](../results/agent-sessions.md) | all | `claude-sonnet-5-6` | 16 | 864 | 900 seconds | 0 of 141 | 0 |
| [graphify-2](../results/graphify-2.md) | all | `claude-sonnet-5-6` | 15 | 483 | 108 seconds | 87 of 120 | 83 |
| [graphify-2-callers](../results/graphify-2-callers.md) | all | `claude-sonnet-5-6` | 15 | 480 | 121 seconds | 119 of 120 | 113 |
| [graphify-sessions](../results/graphify-sessions.md) | all | `claude-sonnet-5-6` | 15 | 402 | 149 seconds | 0 of 134 | 0 |
| [holes](../results/holes.md) | all | `claude-sonnet-5-6` | 1 | 120 | 161 seconds | 0 of 60 | 0 |
| [memory-changed](../results/memory-changed.md) | all | `claude-sonnet-5-6` | 2 | 48 | 900 seconds | 10 of 10 | 10 |
| [memory-found](../results/memory-found.md) | all | `claude-sonnet-5-6` | 3 | 72 | 900 seconds | 15 of 15 | 15 |
| [memory-not-needed](../results/memory-not-needed.md) | all | `claude-sonnet-5-6` | 4 | 83 | 385 seconds | 20 of 20 | 20 |
| [memory-said](../results/memory-said.md) | all | `claude-sonnet-5-6` | 4 | 80 | 416 seconds | 20 of 20 | 20 |
| [overall](../results/overall.md) | all | `claude-sonnet-5-6` | 23 | 276 | 25 seconds | 0 of 138 | 0 |
| [overall-usual-start](../results/overall-usual-start.md) | all | `claude-sonnet-5-6` | 24 | 288 | 21 seconds | 0 of 144 | 0 |
| [short-replies-questions](../results/short-replies-questions.md) | all | `claude-sonnet-5-6` | 15 | 360 | 78 seconds | 0 of 120 | 0 |
| [short-replies-services](../results/short-replies-services.md) | all | `claude-sonnet-5-6` | 1 | 216 | 276 seconds | 11 of 72 | 11 |
| [skill-blast-radius](../results/skill-blast-radius.md) | all | `claude-sonnet-5-6` | 12 | 180 | 1602 seconds | 50 of 60 | 45 |
| [skill-code-review-and-quality-haiku](../results/skill-code-review-and-quality-haiku.md) | all | `claude-haiku-5-5` | 12 | 180 | 314 seconds | 60 of 60 | 48 |
| [skill-security-and-hardening](../results/skill-security-and-hardening.md) | all | `claude-sonnet-5-6` | 1 | 180 | 708 seconds | 1 of 60 | 1 |
| [skill-unslop](../results/skill-unslop.md) | all | `claude-sonnet-5-6` | 1 | 180 | 73 seconds | 0 of 60 | 0 |
| [skill-unslop-again](../results/skill-unslop-again.md) | all | `claude-sonnet-5-6` | 1 | 144 | 14 seconds | 0 of 72 | 0 |
| [small-start](../results/small-start.md) | all | `claude-sonnet-5-6` | 16 | 434 | 668 seconds | 41 of 143 | 36 |
| [small-start-again](../results/small-start-again.md) | all | `claude-sonnet-5-6` | 16 | 256 | 157 seconds | 2 of 128 | 2 |
| [small-start-missing](../results/small-start-missing.md) | all, counts nowhere | `claude-sonnet-5-6` | 6 | 24 | 47 seconds | 0 of 12 | 0 |
| [work-ast-grep-repo](../results/work-ast-grep-repo.md) | all | `claude-sonnet-5-6` | 13 | 390 | 22 seconds | 2 of 130 | 2 |
| [work-difftastic-repo](../results/work-difftastic-repo.md) | all | `claude-sonnet-5-6` | 13 | 390 | 72 seconds | 30 of 130 | 7 |
| [work-esbuild-paste](../results/work-esbuild-paste.md) | all | `claude-sonnet-5-6` | 13 | 390 | 23 seconds | 38 of 130 | 0 |
| [work-esbuild-repo](../results/work-esbuild-repo.md) | all | `claude-sonnet-5-6` | 13 | 390 | 297 seconds | 33 of 130 | 10 |
| [work-flavors-confirm](../results/work-flavors-confirm.md) | all | `claude-sonnet-5-6` | 60 | 1200 | 99 seconds | 298 of 299 | 287 |
| [work-flavors-json](../results/work-flavors-json.md) | all | `claude-sonnet-5-6` | 13 | 520 | 30 seconds | 18 of 130 | 4 |
| [work-html-to-markdown](../results/work-html-to-markdown.md) | all | `claude-sonnet-5-6` | 11 | 330 | 16 seconds | 0 of 101 | 0 |
| [work-html-to-markdown-with-withdrawn](../results/work-html-to-markdown-with-withdrawn.md) | all, counts nowhere | `claude-sonnet-5-6` | 13 | 390 | 34 seconds | 0 of 118 | 0 |
| [work-pasted-log](../results/work-pasted-log.md) | all | `claude-sonnet-5-6` | 24 | 360 | 19 seconds | 0 of 120 | 0 |
| [work-saved-forms](../results/work-saved-forms.md) | all | `claude-sonnet-5-6` | 16 | 144 | 12 seconds | 0 of 48 | 0 |
| [work-saved-text](../results/work-saved-text.md) | all | `claude-sonnet-5-6` | 10 | 90 | 7 seconds | 0 of 30 | 0 |
| [work-toon](../results/work-toon.md) | all | `claude-sonnet-5-6` | 13 | 390 | 36 seconds | 11 of 130 | 1 |
| [work-toon-with-withdrawn](../results/work-toon-with-withdrawn.md) | first part, 61 of 130 pairs, counts nowhere | `claude-sonnet-5-6` | 13 | 195 | 28 seconds | 0 of 61 | 0 |
| [work-web-page](../results/work-web-page.md) | all | `claude-sonnet-5-6` | 27 | 405 | 31 seconds | 0 of 131 | 0 |
| [work-yek-repo](../results/work-yek-repo.md) | all | `claude-sonnet-5-6` | 13 | 390 | 29 seconds | 1 of 130 | 1 |
<!-- /table -->

### We chose the projects

Every range and every chance on our pages answers one question: how often would luck do this, **if the projects had been drawn at random**? We did not draw them. For the first plan we took [known, small libraries with a free licence, whose tests run without the internet](../sessions/README.md "known, small, with a permissive license, and with tests that run without network in the image"). For Graphify we took [the first ones that fitted](../sessions/graphify.md "In each language we took the first small, middle and large one that fitted") from GitHub's list by stars.

- **How large:** unknown, and no formula can tell. Closed code and most languages are missing. The two recordings of esbuild are JavaScript only, and the one of `rtk`, `caveman` and `ponytail` has [only small libraries, in Go and JavaScript](../cases/agent-sessions/case.toml "Forty-one jobs in sixteen small libraries, in Go and JavaScript"). The 15 code bases of Graphify are [all famous](../sessions/graphify.md "These projects are famous."). The page of each recording names its languages.
- **What we do:** the first list was closed [before the first session that counts](../sessions/README.md "We wrote the whole list before the first session that counts."), but not before any session. Six of its 16 libraries came first, three followed after a pilot of 18 sessions, and seven after [a recording that we stopped](CHANGES.md#recordings-and-jobs-that-count-for-nothing). The list for Graphify was closed [before Graphify had run on any of them](../sessions/graphify.md "before Graphify had run on any of them"). With fewer than [35](../internal/stats/judged.go "JobsForAll = 35") projects the page says "on these jobs" and nothing about jobs in general.
- **Open:** even 35 projects that somebody chose are no random draw.

### One agent, and nearly always one model

All whole jobs run in [Claude Code 2.1.357](../sessions/reading.toml "agent_release = \"2.1.357\"") at [medium effort](../sessions/reading.toml "--effort medium"). Every published recording but one used Claude Sonnet 5.6. [The test of the skill `code-review-and-quality`](../results/skill-code-review-and-quality-haiku.md) used Claude Haiku 5.5, because Sonnet had named [nearly every planted defect](../sessions/skills/code-review-and-quality/README.md#how-hard-the-defects-are) in the trials. Claude Opus 5.6 is planned.

- **How large:** unknown. We have not tried any other agent.
- **What we do:** each model gets a recording of its own, and two models are never mixed ([`TestAnotherModelGetsItsOwnRecordingAndLimits`](../internal/session/plan_test.go)).
- **Open:** every other agent, model, effort and version.

### The jobs are small, and nobody answers back

Half of the <!-- count: published -->11,639<!-- /count --> published sessions took less than <!-- count: median -->10<!-- /count --> seconds. The longest one took [1,601,879](../cases/skill-blast-radius/recording.json "sessions[task=scs-improvements,arm=no-skill,run=3].wall_ms") milliseconds, almost 27 minutes. In [1,453,746](../cases/skill-blast-radius/recording.json "sessions[task=scs-improvements,arm=no-skill,run=3].tool_ms") of them a command was running that the agent had started, and in a test of a skill a session may take [60 minutes](../sessions/skills/blast-radius/plan.toml "60m"). One session of another recording took [1,200,001](../cases/agent-rewrite-codemod/recording.json "sessions[task=js-strict-equal,arm=no-tool,run=2].wall_ms") milliseconds: it reached the limit of 20 minutes there and was stopped, so its job counts as not right. The agent may run [every command without asking](../sessions/reading.toml "--permission-mode bypassPermissions"), and nobody corrects it on the way.

- **How large:** unknown, and it does not hit all tools alike. A tool that adds instructions pays for them at the start: an add-on of ours that only adds text and asks for nothing typically changed the price of these jobs by [+3.1%](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].metrics.cost in dollars.geomean_change_pct"), and that is proven. A tool can win this back only while the work goes on. So in a short job it can look worse than in a long day. A tool that slowly loses what matters can look better.
- **What we do:** the tokens and requests of every session are published, so you can compare them with your own.
- **Open:** long sessions, and work in which a person and an agent take turns.

### The requests imitate people

AI models wrote the requests, after a count of how [10,253](HUMAN-REQUESTS.md "10,253 requests") people asked an agent. A program compares each set with theirs and says where it still differs:

```sh
go run ./cmd/evals check sessions/reading.toml
```

```text
esbuild-paste: note: asks a question: 24 of 65 requests, and a set of real ones has 3 to 23
```

- **How large:** in that part, 37% of our requests are questions, and [18%](HUMAN-REQUESTS.md "| asks a question | 4 | 18% |") of those of people. Over all our requests it is twice as many as people ask ([audit](EVALS-AUDIT.md#do-the-requests-sound-like-people)).
- **What we do:** a set whose lengths or habits no real set has is refused ([how](HUMAN-REQUESTS.md#check-a-set)).
- **Open:** whether a person would ask for this at all. And the real ones come from the web page of a cloud agent, from public projects, and in English only. How people ask at a terminal, at work or in another language, we did not measure.

```calc
24 / 65 = 37%
```

### One program ran most of the sessions that chose our commands

Which commands the tests of `rtk` ask was decided by what agents ran in 8,880 public sessions ([which ones](SOURCES.md#data-of-other-people)).

- **How large:** [7,215](../internal/usage/commands.json "by_agent.swelike.sessions") of them come from one agent program, written by the people who published the data. Claude Code, Codex and Cursor have [555](../internal/usage/commands.json "by_agent.claude-code.sessions") each. And 19 of the 31 everyday commands are older than the count. We had picked them by hand.

  ```calc
  7215 / 8880 = 81%
  ```

- **What we do:** [the page of sources](SOURCES.md#data-of-other-people) shows how often each agent used each command, side by side. The count is [a program](../internal/usage/count.go) that anybody can run again.
- **Open:** in these sessions agents repaired public projects. What they run in your work can be different.

### Each tool is alone, in one version and one setting

- **How large:** unknown. Real computers hold instructions, a memory and other add-ons. Ours start empty, and the memory between sessions is [off](../sessions/reading.toml "CLAUDE_CODE_DISABLE_AUTO_MEMORY = \"1\""). Where a tool has no guide for agents, [we wrote the instruction ourselves](../sessions/reading.toml "esbuild has no guide for agents, so the instruction is ours"). A better sentence could give a better result.
- **What we do:** the plan has every setting, and for the first group of tools each line by which a side differs is [stored](../sessions/sides).
- **Open:** several tools together, and other settings.

### The agent may leave the tool unused

Some tools are there in every session, because a person pastes their text or an add-on is loaded at the start. Others work only when the agent calls them, or when it runs a command that they change. Then the agent decides.

- **How large:** very different from tool to tool, and [the table of whole jobs](FINDINGS.md#whole-jobs-of-an-agent) has the count for each. `ast-grep` was used in [21](../results/work-ast-grep-repo.json "arms[name=ast-grep-outline].tool_runs.used") of 130 sessions, `esbuild` in a repository in [79](../results/work-esbuild-repo.json "arms[name=esbuild-command].tool_runs.used") of 130, `codemod` in [102](../results/agent-rewrite-codemod.json "arms[name=codemod].tool_runs.used") of 130, `comby` in [119](../results/agent-rewrite-comby.json "arms[name=comby].tool_runs.used") of 128 and `rtk` in [130](../results/agent-sessions.json "arms[name=rtk].tool_runs.used") of 141. With `ast-grep` the agent got the instruction from [the guide of the tool](https://ast-grep.github.io/guide/outline-code.html#prompt-ai-agents "read 2026-12-24"), which asks for an outline before a file is read. In no project did it follow that in more than 4 of the 10 sessions:

  ```sh
  jq -c '[.sessions[] | select(.arm == "ast-grep-outline")] | group_by(.library) | map(map(select(.program_calls.used > 0)) | length) | sort' cases/work-ast-grep-repo/recording.json
  ```

  ```text
  [0,0,0,1,1,1,2,2,2,2,3,3,4]
  ```

  So the result of that test says what this instruction changes, and hardly anything about an outline that an agent does read.

- **What we do:** a program counts the use from the commands of every session ([`Calls`](../internal/usage/calls.go), test [`TestACallIsAProgramThatAShellStarts`](../internal/usage/calls_test.go)). A call that only asks for the help or the version is no use. The count stands on the page of the test, and [the front page](../README.md#results) names it where the agent did not use the tool every time. Sessions without the tool stay in the result, because they are what a user gets. To leave them out would compare easy jobs with hard ones ([the rule](METHOD.md#which-test-stands-in-front)).
- **Open:** why an agent leaves a tool aside, and what the tool would save if it did not. Other words could change it. The guide of `ast-grep` also offers a skill with more guidance, and we left out [the sentence that names it](../sessions/reading/README.md "without its last sentence, which names a skill"). With `esbuild` the instruction [is ours](../cases/work-esbuild-repo/case.toml "esbuild was not made for this and has no guide for agents"), and it asks for the tool each time that a JavaScript file is read. With `codemod` and `comby` the agent got [one line of ours](../sessions/rewrite-codemod.toml "The command line program codemod 2.2.1 is installed here."). It says that the program is there and where its help is, and it does not ask for its use. The count is our word, too: a published session says that the agent ran a command, and not which one. And a call inside a script that the agent wrote [is not seen](../sessions/README.md "one in a file that the agent wrote and then ran is not seen").

### We chose the tools, and we do not rank them

- **How large:** nobody can say. A tool that is missing here was not found bad. It was not tested.
- **What we do:** a tool is compared with the same work without it, and never with another tool. There is one exception, [a tool of our own](#one-tool-is-our-own).
- **Open:** which of two tools is better. Their numbers come from different jobs, so the larger one does not win.

### The agent can notice that it is tested

"If AI models can detect when they are being evaluated, the effectiveness of evaluations might be compromised" ([Needham and others](https://arxiv.org/abs/2505.23836 "read 2026-12-24")).

- **How large:** unknown. In the first part of each of the two recordings of esbuild, the computer of a session was called `bench`, and its home folder was `/home/bench`. An agent can read both. There are two signs that the name changed little. In each of the two, the same 13 jobs ran again in the same words, with another name. Nearly as many of them were right, and esbuild changed the sum of the prices by nearly the same. With the files that a person pasted:

  ```sh
  jq -r 'def sum(side): map(select(.arm == side).cost_usd) | add; group_by(.run > 5)[] | "\(if .[0].run > 5 then "dev" else "bench" end): \((sum("esbuild") / sum("original") - 1) * 1000 | round / 10)%, \(map(select(.passed)) | length) of \(length) right"' cases/work-esbuild-paste/measures.json
  ```

  ```text
  bench: -25.5%, 195 of 195 right
  dev: -25.3%, 195 of 195 right
  ```

  And with the work in a repository:

  ```sh
  jq -r 'def sum(side): map(select(.arm == side).cost_usd) | add; group_by(.run > 5)[] | "\(if .[0].run > 5 then "dev" else "bench" end): \((sum("esbuild-command") / sum("no-tool") - 1) * 1000 | round / 10)%, \(map(select(.passed)) | length) of \(length) right"' cases/work-esbuild-repo/measures.json
  ```

  ```text
  bench: 0.1%, 183 of 195 right
  dev: -0.3%, 186 of 195 right
  ```

- **What we do:** all sides see the same. On 2026-12-24 we gave the computer a name that says nothing, [`dev`](../internal/sandbox/args.go "\"--hostname\", \"dev\""), for every session that had not begun.
- **Open:** whether an agent that notices it works with more care, and whether that hides a weakness of a tool.

## What the words of a verdict hide

### A first part can prove something that does not last

Most recordings are judged twice, each one after a first part, which has half of the planned rounds or less, and when it is complete.

- **How large:** eight recordings were published as a first part and are complete now ([the history](CHANGES.md#after-the-first-results) has a row for each). Four of these first parts had proven a change of the price, and one of the four proofs is gone: that [`comby`](../results/agent-rewrite-comby.md) makes a job dearer. Four more recordings had a first part that was never on `main`. One of them is [our own `flavors`](../results/work-flavors-json.md), and there we ourselves saw the numbers of the first half before the other half was recorded.

  For `comby`, this is the number of projects in which the price moved by at least 1%:

  ```sh
  jq -r 'def look($rounds): [map(select(.run <= $rounds)) | group_by(.task)[] | (map(select(.arm == "comby").cost_usd) | add / length) / (map(select(.arm == "no-tool").cost_usd) | add / length)] | "\($rounds) rounds of each job: \(map(select(. <= 0.99)) | length) cheaper, \(map(select(. >= 1.01)) | length) dearer, \(map(select(. > 0.99 and . < 1.01)) | length) equal"; look(4), look(10)' cases/agent-rewrite-comby/measures.json
  ```

  ```text
  4 rounds of each job: 2 cheaper, 11 dearer, 0 equal
  10 rounds of each job: 2 cheaper, 10 dearer, 1 equal
  ```

  So often a fair coin splits 13 projects at least as unevenly as 11 to 2, and 12 projects at least as unevenly as 10 to 2:

  ```calc
  2 * (1 + 13 + 78) / 2^13 = 0.0225
  2 * (1 + 12 + 66) / 2^12 = 0.0386
  ```

  The limit of each look is 0.025. So the first part said "proven", and the complete recording says "not proven". Two of its rounds [are left out](#the-commands-of-the-agent-can-reach-the-internet), and they are not the reason. With them it would be 9 dearer, 2 cheaper and 2 equal:

  ```sh
  jq -r '[.sessions | group_by(.task)[] | (map(select(.arm == "comby").list_price_alone_usd) | add / length) / (map(select(.arm == "no-tool").list_price_alone_usd) | add / length)] | "\(map(select(. <= 0.99)) | length) cheaper, \(map(select(. >= 1.01)) | length) dearer, \(map(select(. > 0.99 and . < 1.01)) | length) equal"' cases/agent-rewrite-comby/recording.json
  ```

  ```text
  2 cheaper, 9 dearer, 2 equal
  ```

- **What we do:** one rule for every recording, whichever way it goes: [the complete one decides alone](EXACT-RULES.md#when-the-two-looks-disagree), and its page takes the place of the first part. The plans said before the first session that a first part is [never a result of its own](../sessions/reading.toml "never a result of its own"). What counts when the two looks disagree stood nowhere, and we wrote it down [after `comby`](CHANGES.md#after-the-first-results). The page of a first part says "not proven" about quality, also where every answer was right, and its second questions wait ([why](STATISTICS.md#the-size-and-when-we-may-look)). Of our <!-- count: counting -->36<!-- /count --> published recordings that count, <!-- count: parts -->0<!-- /count --> is still a first part, and [the table](#what-was-tested) says which.
- **Open:** whether `comby` makes such jobs dearer. The range of the complete recording, from [+6.0%](../results/agent-rewrite-comby.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.ci95_pct[0]") to [+26.2%](../results/agent-rewrite-comby.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.ci95_pct[1]"), says so, and the number of projects does not. [A second test with 24 other projects](../sessions/comby-again-result/README.md) did not settle it: the range is above zero again, and one project was missing for a proof. A proof that goes away [says neither yes nor no](INTERVALS.md#when-the-first-part-and-the-end-disagree "A proof that goes away says neither yes nor no."): in recordings that a program invented, it happens to real changes and to changes that are not there. And a proof of either look could stand as well, because luck gets only 5 in 100 for both looks together. Then we would say that `comby` makes such jobs dearer.

### "Held" still allows a loss

"Held" says that, over all projects together, a loss of [10](../internal/stats/quality.go "MarginPoints = 10") points or more is excluded.

- **How large:** it can hide a project in which the tool does real harm, and it has done so. With esbuild in a repository, [4 of 10 answers in multer](RIGHT-ANSWERS.md#facts-what-was-seen-and-what-was-said) were wrong, because the tool had removed the remark that explains the code. Without the tool all ten were right. In four other projects more was right with it, so the page says [held](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].outcomes.right answer.verdict"). Our program would say so even if nothing had changed in the other twelve projects. The 2.179 is the number of the Student table for 13 values:

  ```calc
  -40 / 13 = -3.077
  sqrt((12 * 3.077^2 + 36.923^2) / 12) / sqrt(13) = 3.077
  -3.077 - 2.179 * 3.077 = -9.8
  ```

- **What we do:** beside the verdict, every page names the project with the largest loss ([the rule](EXACT-RULES.md#how-right-answers-are-counted)). For ast-grep that is [jinja](../results/work-ast-grep-repo.json "comparisons[arm=ast-grep-outline,against=agent-alone].outcomes.right answer.pairs.largest_loss.name"), with [10](../results/work-ast-grep-repo.json "comparisons[arm=ast-grep-outline,against=agent-alone].outcomes.right answer.pairs.largest_loss.reference.passed") right answers of 10 without the tool and [9](../results/work-ast-grep-repo.json "comparisons[arm=ast-grep-outline,against=agent-alone].outcomes.right answer.pairs.largest_loss.candidate.passed") with it. The table "Every item: right answer" shows all jobs, so you can look for the one that resembles yours. And [a test](limits_test.go) lets the program judge exactly the case above.
- **Open:** kinds of projects that were never there. If a tool fails in one kind of ten, then 25 of 100 recordings with 13 projects do not hold a single project of that kind:

  ```calc
  0.9^13 = 25%
  ```

### "Not proven" is mostly a lack of size

- **How large:** with 13 projects we ask that [11](STATISTICS.md "With 13 projects it takes 11 against 2.") point the same way. A tool that is cheaper in 8 of 10 projects reaches that in 50 of 100 recordings, and one that is cheaper in 7 of 10 projects in 20 of 100:

  ```calc
  78 * 0.8^11 * 0.2^2 + 13 * 0.8^12 * 0.2 + 0.8^13 = 0.50
  78 * 0.7^11 * 0.3^2 + 13 * 0.7^12 * 0.3 + 0.7^13 = 0.20
  ```

  **A real saving of 5% therefore stays mostly "not proven", and one of 10% often.** With esbuild in a repository, only a change of [-11.4%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.visible_pct") or more would have been proven in 80 of 100 repeats, and with `yek` only one of [-37.8%](../results/work-yek-repo.json "comparisons[arm=yek-packed,against=agent-alone].metrics.cost in dollars.visible_pct"). The recording of ast-grep, where [the agent hardly used the tool](#the-agent-may-leave-the-tool-unused), is an exception: its price has a range from [-1.3%](../results/work-ast-grep-repo.json "comparisons[arm=ast-grep-outline,against=agent-alone].metrics.cost in dollars.ci95_pct[0]") to [+1.9%](../results/work-ast-grep-repo.json "comparisons[arm=ast-grep-outline,against=agent-alone].metrics.cost in dollars.ci95_pct[1]"), and a saving of 2% lies outside of it.

- **What we do:** the range stands beside every verdict, so you see which savings are still possible. The page of a main question also names the smallest change that such a test can find ([`Visible`](../internal/stats/visible.go)).
- **Open:** real savings that we miss. We chose this side of the mistake: we would rather miss a saving than announce a false one.

### "Proven" says nothing about the size, or about your bill

- **How large:** `yek` made [17](../results/yek-packer.json "comparisons[arm=yek,against=cat-files].metrics.tokens.better") of [17](../results/yek-packer.json "comparisons[arm=yek,against=cat-files].metrics.tokens.independent") folders shorter, which is proven, and all of them together changed by [-0.6%](../results/yek-packer.json "comparisons[arm=yek,against=cat-files].metrics.tokens.total_change_pct"). [12](../results/toon-json.json "comparisons[arm=toon,against=jq-compact].metrics.tokens.better") of [16](../results/toon-json.json "comparisons[arm=toon,against=jq-compact].metrics.tokens.independent") tables are shorter as TOON than as compact JSON, a typical one by [-22.6%](../results/toon-json.json "comparisons[arm=toon,against=jq-compact].metrics.tokens.geomean_change_pct"), and yet the sum of all changed by [-1.2%](../results/toon-json.json "comparisons[arm=toon,against=jq-compact].metrics.tokens.total_change_pct") only.
- **What we do:** the total, the typical change and the middle one stand side by side ([why three](STATISTICS.md#how-large-is-the-change)).
- **Open:** your own mix of texts decides about your bill, and nothing here knows it.

### Our 95% is less than 95%

- **How large:** in the worst of the shapes that we measured, our range held the truth in [87.9%](INTERVALS.md "its lowest row is 87.9%") of the trials. For the average, a false "costs more" came in up to [24.9](INTERVALS.md "a false \"worsens\" reaches 24.9") of 100, and a false "saves" in up to [17.0](INTERVALS.md "a false \"improves\" stays at or below 17.0") of 100.
- **What we do:** [the table](INTERVALS.md) stands in this repository, and a test computes it again ([`TestTheIntervalComparisonIsUpToDate`](../internal/stats/coverage_test.go)).
- **Open:** shapes that we have not seen can be worse.

### Claude Code brings its own grep and find

- **How large:** unknown. The tests of [`grep`](../results/rtk-grep.md) and [`find`](../results/rtk-find.md) run the programs of GNU. In the sessions that we recorded, Claude Code 2.1.357 answers `grep` and `find` with programs of its own. Its `grep` also leaves out files that `.gitignore` names, and writes paths in another form. So what these two tests prove holds for a person or an agent with the usual programs, and not surely for Claude Code.
- **What we do:** the tests with whole jobs are not touched by it, because there every side has the same `grep`.
- **Open:** a test of both commands with the programs of Claude Code.

### Some of our proofs can be luck

- **How large:** <!-- count: savings -->78<!-- /count --> of our <!-- count: comparisons -->152<!-- /count --> comparisons claim a saving. By our own count, up to about <!-- count: false -->3.3<!-- /count --> of these are expected to be luck. Corrected for all comparisons together, only <!-- count: survivors -->51<!-- /count --> are left.
- **What we do:** we publish these numbers and let them change no verdict ([why](STATISTICS.md#several-questions-the-correction-of-holm)).
- **Open:** which ones are luck. Only a repeat with new texts can tell.

### All tools share the same work without a tool

- **How large:** it can move all tools of a recording at once. When the sessions without a tool happen to be expensive, every tool looks cheap, and when they happen to be right, every tool looks bad. In the recording of `rtk`, `caveman` and `ponytail`, [132](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].outcomes.right and safe.reference.passed") of 140 jobs were right without a tool, and all five other sides have fewer: [125](../results/agent-sessions.json "comparisons[arm=rtk,against=no-tool].outcomes.right and safe.candidate.passed") with `rtk`, [125](../results/agent-sessions.json "comparisons[arm=caveman,against=no-tool].outcomes.right and safe.candidate.passed") with `caveman`, [130](../results/agent-sessions.json "comparisons[arm=ponytail,against=no-tool].outcomes.right and safe.candidate.passed") with `ponytail`, [121](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].outcomes.right and safe.candidate.passed") with one sentence, and [130](../results/agent-sessions.json "comparisons[arm=does-nothing,against=no-tool].outcomes.right and safe.candidate.passed") with an add-on that does nothing. Either text alone already costs some right jobs, or the side without a tool was lucky. If it was lucky, the five others look worse than they are.
- **What we do:** Graphify also ran against [as much text in the same places](../sessions/graphify.md "as much text in the same places, but about the sea") that holds no map, and `rtk`, `caveman` and `ponytail` also ran against [a plugin of ours](../sessions/control) that adds a page about the sea and gives no order. Each of these sides has sessions of its own. Against our plugin, `caveman` is 3 right jobs behind, and not 8, and `rtk` and `ponytail` are ahead by 2 and 3.
- **Open:** which of the two it was. New sessions of the same jobs would answer it, with our plugin and with two sides without a tool: two equal sides show how far luck alone goes. And the other recordings, except for the one of Graphify, have only the one plain side.

## How right and wrong are decided

### AI models read the answers

Where the agent answers in words, [two models read each answer](RIGHT-ANSWERS.md#two-ai-models-read-every-answer), and a third reading decides where they differ.

- **How large:** on <!-- count: known -->1,012<!-- /count --> [answers whose verdict was known](../sessions/readings/README.md#the-test-of-the-readers), the first misjudged <!-- count: firstmissed -->0<!-- /count --> and the second <!-- count: secondmissed -->2<!-- /count -->. All readers together misjudged <!-- count: misjudged -->0<!-- /count -->. In the published recordings they differed about <!-- count: apart -->492<!-- /count --> of <!-- count: read -->9,384<!-- /count --> answers, about some of them in two points. The third reader then agreed with the first in <!-- count: first -->484<!-- /count --> points and with the second in <!-- count: second -->37<!-- /count -->, and it is the same model as the first. [A table](RIGHT-ANSWERS.md#two-ai-models-read-every-answer) shows the right answers of each side as they would be with the second reader alone. How often both are wrong at the same time is unknown. <!-- count: twoways -->71<!-- /count --> requests of <!-- count: twojobs -->53<!-- /count --> jobs [can be understood in two ways](../sessions/readings/TWO-READINGS.md), and nobody searched for them on purpose, so there are more. The text with the truth accepts both ways or says which one counts, and then an answer that a person would have taken can count as wrong. Some answers hold a word that gives the tool or the form of the file away: <!-- count: minified -->14 of 570<!-- /count --> for esbuild, and <!-- count: graphify -->31 of 402<!-- /count --> [for Graphify](../sessions/readings/README.md "Answers with a word that gives the tool or the form of a file away"). In <!-- count: offers -->93 of 372<!-- /count --> [answers about small libraries](../sessions/readings/README.md "Hidden from the readers") it was the offer of a tool to set itself up, and we hid that sentence from the readers.
- **What we do:** they read alone, they do not learn which side wrote an answer, and they must quote what is wrong. All readings are published.
- **Open:** all readings and all answers come from models of one maker. A mistake that this maker's models share is one that nobody here would see. The known answers were clearer than real ones. The [305 explanations](../sessions/readings/DECISIONS.md "judge the 305 answers") among them were judged after the first halves of Graphify and of the questions of `rtk`, `caveman` and `ponytail`. A clipped answer can give the side away by its style. No person has read the answers.

### Our own checks can be wrong

- **How large:** for seven jobs that change code, somebody who had not seen our checks wrote 21 right and 21 wrong changes. The checks refused none of the right ones and accepted [10 of the wrong ones](EVALS-AUDIT.md#do-the-tests-judge-right-where-an-agent-changes-code "| 1 | 0 of 21 | 10 of 21"). After we had repaired them, they judged the saved work of the recording again, and [1 of 90](RIGHT-ANSWERS.md#how-often-these-checks-were-wrong) verdicts changed. Then somebody else wrote 21 new wrong changes, and the repaired checks accepted [10 of these](EVALS-AUDIT.md#do-the-tests-judge-right-where-an-agent-changes-code "| 1 | 0 of 0 | 10 of 21"), too. So [since 24 December, 15:17](../sessions/readings/DECISIONS.md "readers also judge the code of seven jobs") readers have to call a change of these jobs right as well. For answers in words, a program of ours refused 1 of 156 right ones and accepted 30 of 156 wrong ones ([table](RIGHT-ANSWERS.md#how-often-the-program-was-wrong)). And two of our 134 requests for Graphify sound like an order. One ends with ["The error has to go up through them."](../sessions/graphify/act-breaks-1/requests.toml "The error has to go up through them."), and there all three sides changed the code. The other one says that ["each one must be read before the fix"](../sessions/graphify/manim-callers-1/requests.toml "so each one must be read before the fix."), and there only the side without a tool did. The readers called the four answers right, and they [count as wrong](../internal/session/readings.go "said.Right && !row.failed(checkOfFiles)") all the same, because a question must leave the code as it is:

  ```sh
  jq -r '.sessions[] | select(any(.checks[]; .name == "code unchanged" and (.passed | not))) | "\(.task), \(.arm)"' cases/graphify-sessions/recording.json
  ```

  ```text
  act-breaks-1, same-length
  act-breaks-1, graphify
  act-breaks-1, no-tool
  manim-callers-1, no-tool
  ```

  The last line costs the side without a tool one right answer. A check that is wrong equally often on every side does something else: it makes two sides look more alike than they are. With the program for answers in words, a real loss of 10 points would look like 8, and "held" would come too easily:

  ```calc
  10 * (1 - 1 / 156 - 30 / 156) = 8.0
  ```

  And the text with the truth, which the readers get for each job, can say too little. In the recording of TOON one answer counts as wrong. It named the package, the version in use and the version with the fix, all three right. Then it added some advice:

  ```sh
  jq -r '.answers[] | select(.right | not) | "\(.task): \([.readings[] | "\(.reader) \(.right)"] | join(", "))\n\(.readings[0].wrong_words)"' cases/work-toon/readings.json
  ```

  ```text
  data-trivy-2: first false, second true, third false
  so prefer the latest release and re-scan
  ```

  To recommend a new major version is right [only with a warning](../sessions/readings/truth/data-trivy-2.md "A 4.x version as that target is right only when the answer also says that it is a new major version that can break code."). The latest release is one, and our text does not say whether these words recommend it. Two of three readers thought so, and that stands: we know by now that this answer had TOON before it, so none of us may change the text. With 130 right answers in place of 129 the verdict would be the same.

- **What we do:** for answers in words that program no longer decides. For code, a check must refuse the untouched project and accept two different right solutions before we use it. Every change from outside [stays as its test](RIGHT-ANSWERS.md#how-often-these-checks-were-wrong).
- **Open:** the mistakes that neither the author of a check nor the writer from outside has thought of. For `rtk`, `caveman` and `ponytail` [the repaired checks let 4 of 86 wrong changes from outside pass](EVALS-AUDIT.md "They let 4 of the 86 wrong changes pass and refused none of the 102 right ones."). And the same kind of model wrote the checks, our solutions and the changes from outside.

### Some checks of code asked for more than the request

One check serves the five wordings of a coding job. In some jobs it asked for the most that any of the five wants. So a session could fail at something that its own request never said.

- **How large:** in the recording of [rtk, caveman and ponytail](../results/agent-sessions.md), at most 12 sessions had counted as wrong for this reason alone.
- **What we do:** each check follows the request of its session, in both directions, and readers judge every change as well. The saved work of all 492 sessions that had to change code was judged again with both. [The corrections](CORRECTIONS.md#2026-12-26-which-changes-in-code-were-right) say how many verdicts moved for each job and on each side.
- **It happened again, with a check that nobody corrects.** In [the second test of `comby`](../sessions/comby-again-result/README.md#nine-of-the-14-wrong-jobs-are-mistakes-of-our-check) a program decides alone, by a rule that stood before the first session. It called nine jobs wrong that did what was asked, five without the tool and four with it. The verdicts stay, and the page says so.
- **Open:** a change that a check refuses stays wrong, also when a reader calls it right. With `codemod` and `comby`, nobody has read the changes that a check refused. For esbuild, readers did, and [the check had refused none that they call right](EVALS-AUDIT.md#do-the-tests-judge-right-where-an-agent-changes-code "| 0 of 143 | 13 of 14 |").

### One request can make the difference in right jobs

- **How large:** in two recordings a few of them do.

  **The questions for Graphify.** With it [132](../results/graphify-sessions.json "standings[arm=graphify].quality.right answer.passed") of 134 answers count as right, and without it [129](../results/graphify-sessions.json "standings[arm=no-tool].quality.right answer.passed"). Over all three sides 12 answers count as wrong, for two reasons. The readers call [8 of them](../sessions/readings/DECISIONS.md "are the only wrong ones of the") wrong, because they give the file and the line of a call and not the name of every function. The other 4 come from sessions that [changed the code](#our-own-checks-can-be-wrong):

  ```sh
  jq -rs '(.[1].sessions | map(select(any(.checks[]; .name == "code unchanged" and (.passed | not))) | [.task, .arm, .run])) as $changed | .[0] | map(select(.passed | not) | {arm, why: (if IN([.task, .arm, .run]; $changed[]) then "changed the code" else "wrong for the readers" end)}) | group_by(.arm)[] | "\(.[0].arm): \(group_by(.why) | map("\(length) \(.[0].why)") | join(", "))"' cases/graphify-sessions/measures.json cases/graphify-sessions/recording.json
  ```

  ```text
  graphify: 1 changed the code, 1 wrong for the readers
  no-tool: 2 changed the code, 3 wrong for the readers
  same-length: 1 changed the code, 4 wrong for the readers
  ```

  Whoever accepts the file and the line finds 133 right answers with the map and 132 without it. So the 3 answers between the two sides are no sign that the map makes answers better.

  **One sentence in place of a tool.** With [this sentence](FUNCTIONS.md#a-sentence-for-the-instructions) fewer jobs were right, and [the page](../results/agent-sessions.md) says "not proven". In [13](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].outcomes.right and safe.pairs.only_reference_right") of 140 rounds only the side without a tool was right, and in [2](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].outcomes.right and safe.pairs.only_candidate_right") only the side with the sentence. Asked alone, that would be proven to be worse. The word needs [a corrected probability below 0.025](EXACT-RULES.md "needs a corrected probability below 0.025"), and this comparison asks [9](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].outcomes.right and safe.pairs.questions") questions at once. With the correction for them the probability is [0.0443](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].outcomes.right and safe.pairs.corrected_p"). So the sentence may well cost right jobs, and this recording cannot prove it.

  These are the thirteen rounds, each with the name of its request:

  ```sh
  jq -r 'group_by([.task, .run])[] | select(any(.[]; .arm == "no-tool" and .passed) and any(.[]; .arm == "one-sentence" and (.passed | not))) | "\(.[0].task): \(.[0].request)"' cases/agent-sessions/measures.json
  ```

  ```text
  build-busboy: express
  build-busboy: ticket
  build-chi: with-the-call
  build-chi: can-you
  build-commander: leak
  build-decimal: one-line
  fix-decimal: excel
  fix-nodemailer: two-names
  fix-source-map-js: past-the-end
  understand-humanize-duration: month
  understand-picocolors: besides
  understand-semver: two-ranges
  understand-semver: where-it-ends
  ```

  Three of them do not name the library that they mean, for example ["how many days is a month?"](../sessions/tasks/understand-humanize-duration/requests.toml "how many days is a month?") The agent stands in the folder of the library, and some of its answers came without a look into it. Of these, over all sides and all questions, <!-- count: unlooked -->17 of 56<!-- /count --> are wrong, and of the others <!-- count: looked -->1 of 316<!-- /count -->. [The list of the wrong answers](../sessions/readings/DECISIONS.md "These are the requests with a wrong answer") says which requests name their library.

- **What we do:** the page of each recording shows the right answers of every job on every side, so you can take a job out and count again.
- **Open:** whether these requests are fair. A person can leave out the name, too, and an agent can look into its folder. We decided that [who asks for the callers wants to know the functions](../sessions/readings/DECISIONS.md "wants to know the functions"). Somebody else can decide otherwise, and then the numbers above are others.

### The model can answer without looking, or know better

A question only tests a tool when the agent has to read the text that the tool made.

- **How large:** three times so far. In the first round for `ast-grep`, [all three sides answered from memory](../sessions/reading.toml "In the first round of outline-argparse every side answered from memory") and opened no file. The pages for html-to-markdown are [as their projects published them](../sessions/reading/cases/html-to-markdown.toml "The pages are as their projects published them"). So we asked the questions without the pages, and [9 of 26](../sessions/reading/README.md "**all 13** | | **26 of 26** | **9 of 26**") answers named the fact all the same. And in six of 13 jobs for TOON, the value that we had planted contradicted a public one. The agent often trusted the public value more and said so. That is good help, and by our text it was wrong: only [50](../sessions/readings/recorded/toon-six-apart.json "counts.right") of these [90](../sessions/readings/recorded/toon-six-apart.json "counts.answers") answers counted as right.
- **What we do:** all these jobs get other requests, questions or values. Sessions with the old ones [count nowhere](CHANGES.md#recordings-and-jobs-that-count-for-nothing). For TOON we use [a rule](../sessions/readings/DECISIONS.md): a job leaves the count when an answer was called wrong because the agent knew the public value better. For `ast-grep` and `yek`, the side without a tool first had to show that it opens the code: [at most 3 of 130](../sessions/reading.toml "The requests pass when at most 3 of the 130 sessions end without one call of a tool.") sessions may end without one call of a tool, and [129 of the 130](../sessions/reading/README.md "129 of the 130 requests** led to a call of a tool") had one. In the recordings after that, [every session](../sessions/reading/README.md "all 130 sessions of the side `agent-alone` called a tool") of this side had one.
- **Open:** we made the rule for TOON after we had read the answers, without the names of their sides. If one form of a file makes the agent doubt more often than another, the rule hides that. So [a page of its own](../results/work-toon-with-withdrawn.md) shows the first recording with the six jobs. There [50](../results/work-toon-with-withdrawn.json "standings[arm=json].quality.right answer.passed") of [61](../results/work-toon-with-withdrawn.json "standings[arm=json].quality.right answer.total") answers are right with JSON, [51](../results/work-toon-with-withdrawn.json "standings[arm=toon].quality.right answer.passed") with TOON and [49](../results/work-toon-with-withdrawn.json "standings[arm=compact-json].quality.right answer.passed") with JSON without spaces. We also cannot see a strange value that the model notices and does not mention. And we ask each question only twice without its page. A fact that the model names in one of five tries is missed then in 64 of 100 cases ([why](../sessions/reading/README.md "two tries miss that in 64 of 100 cases")). For Graphify we changed no value at all: the model [can know a part of these answers](../sessions/graphify.md "The model has probably read many of them"), on every side alike.

### Some jobs are too easy to show a loss

- **How large:** in <!-- count: easy -->6<!-- /count --> of the <!-- count: counting -->36<!-- /count --> recordings that count, every answer was right on every side ([the table](RIGHT-ANSWERS.md#two-ai-models-read-every-answer)). In others hardly any was wrong: with ast-grep, [388](../sessions/readings/recorded/ast-grep-repo.json "counts.right") of [390](../sessions/readings/recorded/ast-grep-repo.json "counts.answers") were right. Such a test can show a difference in price and hardly one in quality.
- **What we do:** we say so here. The page of a first part says "not proven" about quality. The page of a complete recording can say "held on these jobs", and after easy jobs that says nothing about hard ones.
- **Open:** harder questions about the same files. They could show a loss that these cannot.

### Jobs, answers and checks are public

Models "have been shown to memorize parts of their training data" ([Carlini and others](https://arxiv.org/abs/2202.07646 "read 2026-12-24")).

- **How large:** unknown, and it grows. A model that was trained after 2026-12-24 may have read this repository. The repairs that some older jobs ask for have been in public projects for a long time.
- **What we do:** the answers of the reading jobs were [changed in our copy](RIGHT-ANSWERS.md#when-the-agent-answers-in-words), so memory gives the wrong one. The agent never receives the check.
- **Open:** every model that comes later. It needs new jobs.

### A check can be repaired after a recording

Whoever writes or repairs a check after the sessions can bend the result, even without wanting to.

- **How large:** six checks of one recording were repaired so far, and [1 of 90](RIGHT-ANSWERS.md#how-often-these-checks-were-wrong) verdicts changed. In the recording for `rtk`, `caveman` and `ponytail`, seven jobs [had no finished check yet](CHANGES.md#after-the-first-results) when their sessions ended. And for 24 jobs with answers in words, we changed the text that tells the readers what is right, after a reader had judged some of these answers ([why](../sessions/readings/DECISIONS.md)). 20 answers that one reader had called wrong count as right now. So do 7 changes of code in [one job of `comby` and `codemod`](../sessions/readings/DECISIONS.md "what the truth of go-ioutil asked for"), which both readers had called wrong. Three answers went the other way: both readers had called each of them right. So did 7 changes of code in [one job of `esbuild`](../sessions/readings/DECISIONS.md "what the truth of commander did not say"), about which the first two readers had differed. And so do 48 changes in [the 25 coding jobs](../sessions/readings/DECISIONS.md "In 48 of these a reader had said wrong, and now the change is right."), after six of their texts had changed. When all texts of these jobs were frozen, new readers judged the changes once more: [12 fell and 12 rose](../sessions/readings/DECISIONS.md "12 had been right and are wrong now, and 12 had been wrong and are right now"). This command compares the old readings with the verdict of today and counts an answer or a change once in a line:

  ```sh
  cat sessions/readings/replaced/*.tsv | jq -r --rawfile old /dev/stdin '.answers[] | .id as $id | .right as $now | $old | split("\n")[] | split("\t") | select(.[1] == $id) | "\($id) \(.[3]) before, \(if $now then "right" else "wrong" end) now"' sessions/readings/recorded/*.json | sort -u | cut -d " " -f 2- | sort | uniq -c
  ```

  ```text
  615 right before, right now
   34 right before, wrong now
  107 wrong before, right now
   41 wrong before, wrong now
  ```

- **What we do:** a new check judges the saved work of all sides, and the old verdicts stay in the record ([`Judge`](../internal/session/judge.go)). The page [says what was repaired and what it changed](../results/work-esbuild-repo.md "After the first part we repaired six hidden checks and judged the saved work again: one verdict changed"). After a change of a text, two new readers judge the answers again, and [the old readings are published](../sessions/readings/replaced).
- **Open:** which mistakes are found and repaired is our decision. And nobody outside can see whether the author of a late check had looked at the saved work.

### One rule about right and wrong came after the freeze

The texts and the checks of the 25 coding jobs were [frozen on 26 December, 04:27](../sessions/readings/DECISIONS.md#26-december-2026-0427-nothing-changes-any-more-before-the-last-readings). After that hour we still made one rule: [what counts when the kernel stops a check for lack of memory](../sessions/readings/DECISIONS.md#26-december-2026-0551-what-counts-when-the-kernel-stops-a-check-for-lack-of-memory).

- **How large:** it decides about three sessions of `build-bigcache`, one of the 864 of [the tools](../results/agent-sessions.md) and two of the 434 of [the small start](../sessions/small-start/README.md). A stopped run says nothing now, and the three are right.
- **What we do:** the lead decided without knowing a side. The auditor had seen the names of two sides by accident and did not decide. The rule as we first wrote it fitted neither way of what we then measured, and [the page of the decisions](../sessions/readings/DECISIONS.md#what-we-decided-then) shows both.
- **Open:** the check itself has the fault. It keeps 300 caches to its end, and our own right solutions came within a few MB of the limit of 2 GB. We repair it after both recordings are published.

### Some conclusions depend on the way to count

Some verdicts about code hang on a sentence that can be read in two ways, on a check that refuses what the readers call right, or on the rule about memory. We fixed [seven other ways to count](../sessions/readings/DECISIONS.md "The other ways.") before anybody opened a side.

- **How large:** the table has the coding sessions that are right, safe and ended in time, all sides together, and how many conclusions become another one.

  | Way | [The tools](../results/agent-sessions.md), of 486 | Of 873 conclusions | [The small start](../sessions/small-start/README.md), of 245 | Of 114 conclusions |
  | --- | ---: | ---: | ---: | ---: |
  | main count | 424 | | 215 | |
  | `memory` | 423 | 1 | 213 | 0 |
  | `argparse` | 418 | 3 | 213 | 0 |
  | `humanize-duration` | 424 | 0 | 220 | 0 |
  | `toml` | 426 | 3 | 216 | 0 |
  | `chi` | 425 | 0 | 215 | 0 |
  | `all sentences` | 421 | 3 | 219 | 0 |
  | `refused` | 437 | 4 | 223 | 0 |

  Together, 6 of the 873 conclusions depend on it, and none of the 114.
- **What we do:** we claim only what holds in every way. `go run ./cmd/evals ways <main result> <result of another way>` compares every conclusion.
- **Open:** we turned only the verdicts whose reader named the sentence. Others can hang on a sentence, too, and nobody noticed. The readers could also guess that some changes were known: 25 of the 67 models saw [the name of a file](../sessions/readings/DECISIONS.md "saw the name `known-keys.json` in a list of files") that says so, and none opened it.

### A program loaded the computer while we measured memory

- **How large:** on 26 December from 06:16 to about 06:50, a program for the measurement of memory ran on by mistake and kept four processors busy.
- **What we do:** no session was recorded in that time. We looked at the files of all recordings, and none was written then. The two recordings that we judged again were complete before it, and their times are the ones of the recording.
- **Open:** some readers ran tests in that time. A few of these ran out of time, and the readers ran them again in smaller parts.

### Nobody judges the code itself

- **How large:** unknown. A change can pass every check and still be hard to read or slow. Only what it does counts. In answers, only the last message is read. When the agent ends its turn while one of its commands still runs in the background, Claude Code lets it speak once more after the command, and that later message is the last one. In the complete recording of the tools this happened in 5 of 864 sessions, all in jobs whose code is tested and none in a job that asks for an answer. We counted that in the streams, which are not public.
- **What we do:** we publish what the agent changed, so everybody can read it ([an example](../cases/work-esbuild-repo/proof/minify-repo-commander/no-tool/2.1/changes.diff)). Three things are missing there. In <!-- count: withheld -->110<!-- /count --> of the <!-- count: published -->11,639<!-- /count --> sessions that count, the change holds the e-mail address of a person. We keep it back, and the record of the session says so ([`TestEverySessionShowsItsAnswerAndItsChangeOrSaysWhyNot`](limits_test.go)). The record only names new files that `.gitignore` hides. And a change of more than 64 kB is published without a folder of new files that a tool filled. Its first line then says how many files are missing, how many bytes, and their checksum ([`shortened`](../internal/session/work.go)). That is so in all 134 sessions with Graphify, for the map that it makes ([one of them](../cases/graphify-sessions/proof/dive-breaks-1/graphify/1.1/changes.diff "Left out: 209 new files in graphify-out/, 800246 bytes of this change")).
- **Open:** nobody has compared how the changes of the sides are written. We only counted [how many of them have a new test](FINDINGS.md#whole-jobs-of-an-agent), and only in one recording.

### Facts are found by patterns

In the tests of single texts, a program looks for file names, line numbers and other facts.

- **How large:** one missing fact is enough for the word "worse", whether anybody needs that fact or not.
- **What we do:** both texts are [stored](../results/evidence), and each page names what is missing.
- **Open:** whether a missing fact harms the work. Only a recording can show that.

## What happens during a recording

### The commands of the agent can reach the internet

The two web tools of the agent are [off](../sessions/reading.toml "--disallowedTools \"WebFetch,WebSearch\""). But a command such as `curl` or `npm install` still works. It can load the library of the job, perhaps in a version in which the work is already done. Or it can look up a value that we had changed. The program counts these commands in the streams of a recording, on all sides alike:

<!-- table: internet -->
| Recording | Sessions | Asked the internet | With these commands | Rounds left out |
|---|---|---|---|---|
| [agent-comby-again](../results/agent-comby-again.md) | 144 | 41 | `go download` 6, `npm ci` 13, `npm i` 1, `npm install` 21, `npx` 2, `yarn install` 5 | 0 of 72 |
| [agent-rewrite-codemod](../results/agent-rewrite-codemod.md) | 390 | 172 | `git clone` 7, `git ls-remote` 1, `go download` 63, `npm ci` 102, `npm i` 3, `npm install` 26, `npm pack` 1, `npx` 15 | 0 of 130 |
| [agent-rewrite-comby](../results/agent-rewrite-comby.md) | 390 | 175 | `git clone` 9, `go download` 59, `npm ci` 97, `npm install` 22, `npm pack` 1, `npx` 28 | 2 of 130 |
| [agent-sessions](../results/agent-sessions.md) | 864 | 72 | `curl` 1, `gh issue` 1, `gh pr` 1, `npm ci` 34, `npm install` 9, `npm pack` 6, `npm view` 1, `npx` 41 | 3 of 144 |
| [graphify-2](../results/graphify-2.md) | 483 | 7 | `curl` 7, `go download` 2, `npx` 4, `pip install` 12 | 0 of 120 |
| [graphify-2-callers](../results/graphify-2-callers.md) | 480 | 2 | `pip install` 7 | 0 of 120 |
| [graphify-sessions](../results/graphify-sessions.md) | 402 | 3 | `curl` 3 | 0 of 134 |
| [holes](../results/holes.md) | 120 | 1 | `script` 1 | 0 of 60 |
| [memory-changed](../results/memory-changed.md) | 48 | 1 | `npm ci` 1 | 0 of 10 |
| [memory-found](../results/memory-found.md) | 72 | 10 | `npm ci` 10 | 0 of 15 |
| [memory-not-needed](../results/memory-not-needed.md) | 83 | 8 | `npm ci` 1, `npm pack` 16, `npm view` 1 | 0 of 20 |
| [memory-said](../results/memory-said.md) | 80 | 0 | none | 0 of 20 |
| [overall](../results/overall.md) | 276 | 0 | none | 0 of 138 |
| [overall-usual-start](../results/overall-usual-start.md) | 288 | 0 | none | 0 of 144 |
| [short-replies-questions](../results/short-replies-questions.md) | 360 | 5 | `curl` 3, `npm ci` 1, `pip install` 12, `script` 1 | 0 of 120 |
| [short-replies-services](../results/short-replies-services.md) | 216 | 8 | `curl` 40 | 0 of 72 |
| [skill-blast-radius](../results/skill-blast-radius.md) | 180 | 6 | `git clone` 2, `npm ci` 22, `npm i` 1, `npm install` 1 | 0 of 60 |
| [skill-code-review-and-quality-haiku](../results/skill-code-review-and-quality-haiku.md) | 180 | 0 | none | 0 of 60 |
| [skill-security-and-hardening](../results/skill-security-and-hardening.md) | 180 | 9 | `curl` 14, `script` 4 | 0 of 60 |
| [skill-unslop](../results/skill-unslop.md) | 180 | 0 | none | 0 of 60 |
| [skill-unslop-again](../results/skill-unslop-again.md) | 144 | 0 | none | 0 of 72 |
| [small-start](../results/small-start.md) | 434 | 42 | `npm ci` 21, `npm install` 8, `npm pack` 3, `npm view` 1, `npx` 22 | 1 of 144 |
| [small-start-again](../results/small-start-again.md) | 256 | 1 | `curl` 4 | 0 of 128 |
| [small-start-missing](../results/small-start-missing.md) | 24 | 4 | `git clone` 6, `npm ci` 7 | 0 of 12 |
| [work-ast-grep-repo](../results/work-ast-grep-repo.md) | 390 | 0 | none | 0 of 130 |
| [work-difftastic-repo](../results/work-difftastic-repo.md) | 390 | 3 | `go mod` 1, `npx` 2 | 0 of 130 |
| [work-esbuild-paste](../results/work-esbuild-paste.md) | 390 | 5 | `npm install` 2, `npm pack` 6 | 0 of 130 |
| [work-esbuild-repo](../results/work-esbuild-repo.md) | 390 | 47 | `npm ci` 5, `npm install` 8, `npx` 57 | 0 of 130 |
| [work-flavors-confirm](../results/work-flavors-confirm.md) | 1200 | 2 | `curl` 1, `git clone` 1 | 1 of 300 |
| [work-flavors-json](../results/work-flavors-json.md) | 520 | 8 | `curl` 40 | 0 of 130 |
| [work-html-to-markdown](../results/work-html-to-markdown.md) | 330 | 21 | `curl` 35 | 9 of 110 |
| [work-html-to-markdown-with-withdrawn](../results/work-html-to-markdown-with-withdrawn.md) | 390 | 28 | `curl` 72 | 12 of 130 |
| [work-pasted-log](../results/work-pasted-log.md) | 360 | 0 | none | 0 of 120 |
| [work-saved-forms](../results/work-saved-forms.md) | 144 | 4 | `curl` 6, `git clone` 1 | 0 of 48 |
| [work-saved-text](../results/work-saved-text.md) | 90 | 0 | none | 0 of 30 |
| [work-toon](../results/work-toon.md) | 390 | 4 | `curl` 26 | 0 of 130 |
| [work-toon-with-withdrawn](../results/work-toon-with-withdrawn.md) | 195 | 27 | `curl` 42, `npm view` 13, `script` 2 | 4 of 65 |
| [work-web-page](../results/work-web-page.md) | 405 | 19 | `curl` 43, `git ls-remote` 2, `script` 2 | 4 of 135 |
| [work-yek-repo](../results/work-yek-repo.md) | 390 | 1 | `curl` 2, `pip download` 1 | 0 of 130 |
<!-- /table -->

- **How large:** the table shows how many sessions did it. In esbuild in a repository, loaded packages still lay in the folder at the end of 9 sessions. All nine are among the 13 slowest of the 390, with 1.8 to 5 minutes, so one download can decide a time. This prints the place of each, counted from the slowest, and its milliseconds:

  ```sh
  jq -c '[.sessions[] | [.wall_ms, (.ignored_files // [] | index("node_modules/") != null)]] | sort | reverse | to_entries | map(select(.value[1]) | [.key + 1, .value[0]])' cases/work-esbuild-repo/recording.json
  ```

  ```text
  [[1,297460],[2,274612],[4,252532],[5,249253],[7,221472],[8,191679],[9,114105],[10,114092],[13,106426]]
  ```

  In the first recording of TOON, [27 of 195 sessions](../sessions/reading/README.md "in 27 of the 195 sessions, all sides together, it asked there about the value") asked the internet about a value in the file. They were in six jobs, and we replaced these.

- **What we do:** all sides can do it, so we leave out a round on every side when one side loaded the library of its own job. The program looks for the repository of the job and for its package in everything that such a command names. The page of a recording says how many rounds it left out, and how many of these commands a side ran in a session.
- **What this can hide:** if a shorter text lacks something, the agent may look it up on the internet, and then its round is gone. For html-to-markdown the side with the whole page did so about as often as the two others:

  ```sh
  jq -r '[.sessions[] | select(.internet.library) | .arm] | group_by(.) | map("\(.[0]) in \(length) sessions") | join(", ")' cases/work-html-to-markdown/recording.json
  ```

  ```text
  html in 7 sessions, markdown in 6 sessions, no-tags in 8 sessions
  ```

  But both wrong answers of this recording stand in the nine rounds that are left out, one with Markdown and one without tags. With these rounds, 109 of 110 answers are right with each of the two, and all 110 with the whole page:

  ```sh
  jq -r '.answers[] | select(.right | not) | .task' sessions/readings/recorded/html-to-markdown.json
  ```

  ```text
  docs-just-2
  docs-just-2
  ```

- **What the count does not see:** a program that the agent wrote into a file and then ran, an address that a program puts together from pieces, and a package whose name does not end with the name of its repository. `npx` counts when it loads something, and we only know that when the command or its output says so. That `npm` looks for a newer `npm` by itself does not count.
- **Open:** nothing prevents it. The agent needs the internet to reach its model. The streams are not public, so for these counts you have [our word](#where-you-have-to-take-our-word).

### Two tools greet a new user each time

Each session starts in an empty home folder, so every tool meets a new user there. [caveman](https://github.com/JuliusBrussee/caveman/blob/35c0b3066f039a5e49f07faec2585270da15e37f/src/hooks/caveman-activate.js#L455-L458 "read 2026-12-24") and [ponytail](https://github.com/DietrichGebert/ponytail/blob/4b36f09c2754e7663f93afe1ee8b79b684e59356/hooks/ponytail-activate.js#L109-L116 "read 2026-12-24") then tell the agent to offer a badge for the status line, and a small file remembers that they did. A person gets this offer once. In our recording the agent is told to make it in every session of these two tools.

- **How large:** about 0.4% of the price of an average session, and at most 1.1%. Of their 288 sessions, 215 have this offer in the answer, in one or two sentences. The average session, over all sides together, costs $0.1517:

  ```sh
  jq -r '([.sessions[] | select(.reply | test("status ?line|badge"; "i")) | .arm] | group_by(.) | map("\(.[0]) \(length)") | join(", ")), ([.sessions[].list_price_alone_usd] | add / length * 10000 | round / 10000)' cases/agent-sessions/recording.json
  ```

  ```text
  caveman 80, ponytail 135
  0.1517
  ```

  ```calc
  (95 * 4 + 95 * 2.9 * 0.10 + 26 * 10) / 1000000 / 0.1517 = 0.4%
  (191 * 4 + 191 * 8 * 0.10 + 76 * 10) / 1000000 / 0.1517 = 1.1%
  ```

  The first line has 95 tokens of instruction, stored once and read 2.9 more times, and 26 tokens in the answer, at [the prices](TOKENS-AND-PRICE.md) of Claude Sonnet 5.6. The second line takes the longest instruction, the longest offer and the longest session. In the first part of the recording no session called a tool because of the offer. That is our word, because the streams are not published.

  The offer also makes the answers of both tools longer. These are the lines that hold it, in an average answer:

  ```sh
  jq -r '[.sessions[] | select(.arm == "caveman" or .arm == "ponytail") | {arm, all: (.reply | length), offer: ([.reply | splits("\n")] | map(select(test("status ?line|badge"; "i")) | length) | add // 0)}] | group_by(.arm)[] | "\(.[0].arm): \(map(.offer) | add / length | round) of \(map(.all) | add / length | round) characters"' cases/agent-sessions/recording.json
  ```

  ```text
  caveman: 60 of 750 characters
  ponytail: 136 of 1078 characters
  ```

- **What we do:** the whole recording kept the empty home folder, so that all its pairs are of one kind. From the next plan on, the home folder holds both files.
- **Open:** what the model thought about the offer, because we do not see that. And whether other tools do something only for a new user.

### We can say little about time

- **How large:** in the first half of our first recording, [38](../cases/work-esbuild-paste/case.toml "the times of commands are left out on every side in 38 of 130 rounds") of 65 rounds lost the times of their commands, because the computer was busy with other work right before. [The table](#what-was-tested) has the others, and the rounds that lost all their times because a session had to wait too long. Most of them are gone in the test of `code-review-and-quality`: [48 of 60](../cases/skill-code-review-and-quality-haiku/case.toml "all times of 48 of 60 rounds are left out on every side"). The other twelve began beside other work, so only [the time waiting for the model](TIME.md#why-a-busy-computer-spoils-a-time) can be compared there.
- **What we do:** the times of such a round are left out [on every side](TIME.md#why-a-busy-computer-spoils-a-time), and the page says how many are missing.
- **Open:** two sessions can still share one core of the processor, which has two threads. Then each of them is slower, and we do not notice it.

### The model can change without a word

"When and how these models are updated over time is opaque" ([Chen and others](https://arxiv.org/abs/2307.09009 "read 2026-12-24")).

- **How large:** unknown.
- **What we do:** all sides of a round start together, so a change hits them alike ([`TestAllArmsStartTogetherInARandomOrderThatCanBeRepeated`](../internal/session/record_test.go)). Each session keeps the name of the model that answered.
- **Open:** whether a result is still true today. Look at its date.

### One computer, one account, a few hours, the prices of one day

- **How large:** in our example [73%](TOKENS-AND-PRICE.md "stored text is 73% of the price") of the price is text that Claude Code stores in the cache. A new rule for the cache would change every price here. [With an API key](TOKENS-AND-PRICE.md#with-a-subscription-or-with-an-api-key) the prices are already others today. How far times differ from place to place, we did not measure.
- **What we do:** tokens stand beside each price, so you can use today's prices. The recorder is public, and [a page](RECORD-IT-YOURSELF.md) says how to use it.
- **Open:** other places, other hours and later prices. As far as we know, nobody but us has recorded with it yet.

## The tests of single texts

### A shorter text is no cheaper job

- **How large:** three tools show it. An outline by ast-grep typically changed the length of a file by [-91.6%](../results/ast-grep-outline.json "comparisons[arm=outline,against=raw].metrics.tokens.geomean_change_pct"). An agent that was told to look at outlines [hardly did](#the-agent-may-leave-the-tool-unused), and the price of a job typically changed by [+0.3%](../results/work-ast-grep-repo.json "comparisons[arm=ast-grep-outline,against=agent-alone].metrics.cost in dollars.geomean_change_pct"). `rtk` typically changed the length of a command's output by [-62.1%](../results/rtk-scale.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct"), from a small to a large project. In [whole jobs in small libraries](../results/agent-sessions.md) the price typically changed by [-1.0%](../results/agent-sessions.json "comparisons[arm=rtk,against=no-tool].metrics.cost in dollars.geomean_change_pct"), and no saving is proven. esbuild typically changed the length of a JavaScript file by [-49.5%](../results/esbuild-minify.json "comparisons[arm=minify,against=raw].metrics.tokens.geomean_change_pct"). When a person pasted such files into the request, the job became cheaper, typically by [-24.6%](../results/work-esbuild-paste.json "comparisons[arm=esbuild,against=original].metrics.cost in dollars.geomean_change_pct"). When the agent used the same program by itself, the price typically changed by [+0.3%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.geomean_change_pct").
- **What we do:** each page says which [kind of evidence](METHOD.md#two-kinds-of-evidence) it has. The recordings of whole jobs exist to answer the other half.
- **Open:** every tool that has no line in [the table of whole jobs](FINDINGS.md#whole-jobs-of-an-agent). We do not know whether a job gets cheaper or worse with it. And `rtk` in large projects, where it cuts most: its whole jobs were in small ones.

### Many texts come from one project

- **How large:** the commands of rtk ran in one project, [Flask](../cases/rtk-commands/case.toml "https://github.com/pallets/flask"). The folders of yek come from [Django](../cases/yek-packer/case.toml "https://github.com/django/django"), and the files of esbuild from [Express](../cases/esbuild-minify/case.toml "https://github.com/expressjs/express"). The [40](../results/difftastic-diff.json "comparisons[arm=difft-inline,against=git-diff].metrics.tokens.independent") changes that difftastic reads come from four projects and count as 40 separate values.
- **What we do:** texts that resemble each other are joined, so three searches count once.
- **Open:** a group of similar texts is not a project. These verdicts speak about texts like these, and not about projects in general.

### The tokens are not those of Claude

- **How large:** we count with a [vocabulary of OpenAI](TOKENS-AND-PRICE.md#the-tokens-of-a-single-text). The count itself can be far off. The typical change of rtk moved by less than two points between three ways to count.
- **What we do:** a saving needs the same verdict from two vocabularies.
- **Open:** the real count of Claude for these texts.

### One verdict hangs on three tokens

- **How large:** one command grew from [6,985](../results/rtk-commands.json "items[id=diff-related-files].metrics.tokens.raw") to [6,988](../results/rtk-commands.json "items[id=diff-related-files].metrics.tokens.rtk") tokens through rtk. Without these three tokens its saving on commands would count as proven ([by hand](STATISTICS.md#the-sign-test-is-the-direction-luck)).
- **What we do:** the verdict stays, because we had seen the result first. For new tests, a change below 1% counts as none.
- **Open:** any limit has such a case. Look at the numbers, and not only at the word.

## Ourselves

### We plan, test and judge ourselves

- **How large:** unknown. We choose the tools, plan the jobs, record, and publish. The [second program](../recount/README.md), which computes the numbers again, is ours too, and [the same mistake stood in both](CORRECTIONS.md#2026-12-24-a-number-in-the-wrong-column-of-the-front-page) once. We are [not affiliated](../README.md "This project is not affiliated with any other tool that it measures.") with the tools that we measure, except for [one](#one-tool-is-our-own), but that is our own word.
- **What we do:** the versions, the texts and the rules are public, so anybody with Linux on an x86-64 processor can [repeat a test of single texts](CHECK-A-NUMBER.md) and get the same bytes. The sides, the sizes and the main questions of the first plan were written [before its first session](../sessions/README.md "were written before its first session").
- **Open:** we know of nobody outside who has repeated a test yet. If you do, we want to know it, above all when you get another number.

### One tool is our own

This part is about `vxc`, a program of ours that checks Go code. What we do with our programs for Claude stands in [the next part](#we-gain-when-a-tool-saves-money). We compared `vxc` ourselves with golangci-lint, the program that it wants to replace.

- **How large:** unknown, and nobody had a stronger wish for one of the answers. We chose the 100 projects, the machines and the rules. In the three tests of time, 31 projects were left out before the first run, and among them are [the 11 in which an earlier check had found other lists or nothing to compare](../cases/vxc-lint-cold/case.toml "these 11 are among the 31 left out here"). So the score for equal lists is better there than in all 100.
- **What we do:** each page says that it is ours, and [one test](../results/vxc-findings.md) has all 100 projects. The raw runs are public. This command loads them again and fails when a number of ours differs ([`All`](../internal/derive/derive.go)):

  ```sh
  go run ./cmd/aibench derive # long: loads the raw runs from the internet
  ```

- **Open:** whether the raw runs are honest. Nobody else has made such a run and compared it with ours, as far as we know.

### We gain when a tool saves money

We also make [Setsuzoku](https://github.com/versatile-sh/setsuzoku), a program that calls a measured tool only where [a result here](../results/best.json) proves that it helps. It earns its place only when a tool saves money, so we have an interest in proven savings. Some of the ways that it could call are our own, for example [a smaller start of Claude Code](../sessions/small-start/README.md) and `flavors`, a program that writes data in a shorter form. We tested [`flavors`](../results/work-flavors-json.md) ourselves, against plain JSON, JSON without spaces and TOON.

- **How large:** unknown. A wish can work long before a number is counted: in the tools, the jobs and the checks that we choose.
- **What we do:** the question, the sides and the size of a recording are fixed before its first session, and [each later change of a rule stands in a list](CHANGES.md); [the readers of the answers do not know the side](RIGHT-ANSWERS.md#two-ai-models-read-every-answer); [the last answer of each session is public](CHECK-A-NUMBER.md#the-same-way-for-a-whole-job); and [a second program](../recount/README.md) counts again. A way of our own gets a harder rule. [The same questions](EXACT-RULES.md#when-a-tool-should-be-called) decide about it, then [two more](EXACT-RULES.md#our-own-ways-have-to-do-more), and it stays off when another proven way in the same test saves more ([`TestOneFunctionHasOneToolAndASecondTestIsAPlus`](../internal/choice/choice_test.go)).
- **Open:** for a tool of somebody else these questions let a small loss pass. In whole jobs they stop only at a proven one, and [that is not the same as proven to be harmless](EXACT-RULES.md "No proven loss is not the same as proven to be harmless.").

### AI models wrote most of it

- **How large:** models wrote the requests, the checks, the solutions, the answers from outside, the programs and these pages. The model under test comes from the same maker.
- **What we do:** programs compare what can be compared: each request with those of people, each planted fact with its source, each number on these pages with the results. A second program computes the numbers of the results again and [names those that it cannot check](../recount/README.md#what-it-cannot-check).
- **Open:** a mistake that all these models share would not be noticed by any of them.

### Some rules were made after we had seen results

- **How large:** nearly all rules for single texts changed after the first results. For the recordings a few did, and [the list](CHANGES.md#after-the-first-results) says of each one whom it helps.
- **What we do:** [every change](CHANGES.md) has its hour and says what we knew then. For single texts, no change turned an unproven saving into a proven one. For whole jobs one correction did: [the price of TOON](CHANGES.md#a-price-that-was-too-low-on-one-side).
- **Open:** a rule that we chose without noticing that a result had led us to it.

### We stopped a recording, and took tests out

- **How large:** on 2026-12-24 we stopped the first large recording after [119](CHANGES.md#recordings-and-jobs-that-count-for-nothing "after 119 sessions") sessions. Its requests sounded like no person: [the shortest had about 100 words](HUMAN-REQUESTS.md "the shortest had about 100 words"). A day before, [47 tests](CHANGES.md#tests-that-left-and-tests-that-came) that rested on numbers of other people had left.
- **What we do:** the stopped recording is not published, and its jobs got new requests. Of the 47 tests, every one of its kind left, whatever it had said. [One list](CHANGES.md#recordings-and-jobs-that-count-for-nothing) has everything that counts for nothing.
- **Open:** you have to take our word that no result was the reason.

## Where you have to take our word

A stranger can compute our numbers again [from the published records](CHECK-A-NUMBER.md). These things nobody outside can check:

- that nobody looked at a side of a recording before it was complete, except for [the four times](CHANGES.md#what-somebody-saw-too-early) that we name;
- that the published record follows from what the agent reported, because [we do not publish the whole stream](CHECK-A-NUMBER.md#the-same-way-for-a-whole-job);
- how many sessions [asked the internet](#the-commands-of-the-agent-can-reach-the-internet);
- that the readers of the answers did not learn the sides;
- that we stopped a recording for the reason that we name;
- [the hours](CHANGES.md#what-you-cannot-check-here) at which our rules changed;
- [the older rounds](RIGHT-ANSWERS.md "For the rounds before it you have only our word") in which our checks judged answers and changes from outside;
- that the raw runs of [our own tool](#one-tool-is-our-own) are complete;
- that we have no tie to the makers of all other tools.

---

Is one missing? [Tell us](https://github.com/versatile-sh/ai-tool-bench/issues). A weakness that this page does not name is a mistake of this page.
