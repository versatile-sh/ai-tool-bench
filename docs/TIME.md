# Where the time of a session goes, and who measures it

We cut the time of a session into four parts that add up to its whole length: waiting for the model, the model at work, tools, and the rest. The clocks run on the computer that records, so when that computer is too busy, times are left out, and always on all sides. What happens inside the company that runs the model cannot be seen from outside.

**This page is about whole jobs.** There an agent, a program that lets a model use tools, works on a request. The tests of a single text have no model and none of these times.

## The four parts

```mermaid
sequenceDiagram
    participant A as Agent
    participant M as Model
    participant T as Tool
    A->>M: request
    Note over A,M: 1. waiting
    M-->>A: the answer begins
    Note over A,M: 2. model at work: reasoning and writing
    M-->>A: please run this command
    A->>T: command
    Note over A,T: 3. tools
    T-->>A: its output
    A->>M: next request, with the output
```

| Part | It begins when | It ends when |
|---|---|---|
| 1. Waiting | the agent sends a request | the first piece of the answer begins |
| 2. Model at work | the first piece of the answer begins | the answer is complete |
| 3. Tools | the model has asked for a tool and is not answering | the output of the tool is back |
| 4. The rest | everything else: the start of the agent, its own work between two requests, its end | |

Each moment belongs to one part only. Two tools that run at once count once. A tool that runs while the model still writes counts as the model at work, because the person waits for the model anyway. The function is [`Phases`](../internal/session/phases.go), and [`TestEachMomentBelongsToOnePhase`](../internal/session/trace_test.go) holds these rules with small sessions written by hand.

## One session, cut by hand

A person asks for a change in [Commander](https://github.com/tj/commander.js), a library for programs with commands. The whole job is in [From a request to a verdict](FROM-REQUEST-TO-VERDICT.md). This is its session without a tool, from [a published recording](../cases/work-esbuild-repo/recording.json). **It shows how the time is cut, and not how fast anything is.**

The agent asked the model six times. All moments are milliseconds from the start of the stream, which is the list of everything that the agent reports while it works.

<!-- table: times -->
| Request | Sent | First piece begins | Answer complete | Output of the tool back | Waiting | Model at work | Tools |
|---|---|---|---|---|---|---|---|
| 1 | 5 | 664 | 1,198 | 1,243 | 659 | 534 | 45 |
| 2 | 1,246 | 2,255 | 4,551 | 4,591 | 1,009 | 2,296 | 40 |
| 3 | 4,594 | 5,513 | 16,439 | 28,758 | 919 | 10,926 | 12,319 |
| 4 | 28,763 | 29,676 | 31,294 | 43,137 | 913 | 1,618 | 11,843 |
| 5 | 43,139 | 44,027 | 44,840 | 56,594 | 888 | 813 | 11,754 |
| 6 | 56,597 | 57,586 | 59,622 | | 989 | 2,036 | 0 |
| **Together** | | | | | **5,377** | **18,223** | **36,001** |
<!-- /table -->

The whole session took [60,070](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].wall_ms") ms, so 469 ms are left for the rest:

```calc
5377 + 18223 + 36001 + 469 = 60070
36001 / 60070 = 60%
```

**60% of this session was tools.** Three commands took about 12 seconds each. The record says when a command ran and not which one it was. The agent tells us at the end that it ran the tests of the project.

**How we find the first piece.** The stream gives a time only when a piece is complete. So a first piece of reasoning begins at its end minus the length that the agent reports for it. For any other first piece we take the first sign of the answer, which the agent reports too.

## Why reasoning has no time of its own

A model such as Claude Sonnet 5.6 can think before it answers. Its answer then begins with a block of reasoning. We see how many tokens this block cost, but not what is in it. A token is a piece of text, often a short word or a part of a word.

**So we measure reasoning by two numbers that are exact:** its tokens, and how many requests had any reasoning. In the example that is [720](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].tokens.thinking") tokens in 5 of 6 requests.

The agent also reports how long each block of reasoning took. **We found that this time cannot be trusted.** Look at the last answer of the example:

| Piece of the answer | Tokens | Time that the stream shows |
|---|---|---|
| Reasoning | [64](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].trace.requests[5].tokens.thinking") | [2,033](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].trace.requests[5].blocks[0].thinking_ms") ms |
| Text for the person | 331 | 3 ms |

```calc
395 - 64 = 331
59622 - 59619 = 3
```

No model writes 331 tokens in 3 milliseconds. The text was written while the block of reasoning still counted as open, and then it arrived all at once.

It is not one strange case. These are the answers of our first two recordings, over all sides together:

<!-- table: follows -->
| What follows the reasoning | Answers | It came at once, within 35 ms |
|---|---|---|
| Text, after the output of a tool | 453 | 445 |
| Text, in the first answer of a session | 363 | 0 |
| A note for the person | 17 | 17 |
| A call of a tool | 660 | 0 |
<!-- /table -->

If we published the time of reasoning, a tool that only shortens the replies would seem to make the model think less. So reasoning and writing are one part, "model at work". Beside it stands "at most this much reasoning", 6,706 ms in the example, and it never carries a verdict. We changed this on 2026-12-24, before the first recording was published.

**What we do not know: who holds the text back, and why.** The official pages that we read do not mention it.

**A note for the person is no reasoning either.** Between two tools the model can write a short note about what it does next. Claude Code receives it as a block of the same kind, but with text in it, while its reasoning comes empty: "every `thinking` block that has text is a progress update" ([Anthropic](https://platform.claude.com/docs/en/build-with-claude/thinking/progress-updates/reference "read 2026-12-24")). A request with such a note alone does not count as one with reasoning. A note can also come empty. Then nobody can tell the two apart.

## Words that are often mixed up

- **Latency** is any time between asking and getting. The word alone says too little, so we always say which time we mean.
- **Time to first token** is the time from sending the prompt until the model gives its first token ([Anthropic](https://platform.claude.com/docs/en/test-and-evaluate/strengthen-guardrails/reduce-latency "read 2026-12-24")). In the example it lies between 580 and 737 ms. It is never longer than our waiting, which goes on until the first piece begins.
- **Time to the first word** is what a person feels: how long until the first words of an answer. In the example it is 60 seconds, the whole session, because the agent wrote its first sentence when the work was done.
- **Time with the model** is a number that Claude Code adds up for all its requests (`duration_api_ms`). In the example it is [23,635](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].model_ms") ms, and our waiting and model at work together are 23,600 ms. [The official list of fields](https://code.claude.com/docs/en/agent-sdk/typescript "read 2026-12-24") names it without a word about its meaning. So we compared it with our two parts in every session that counts and has all three. In <!-- count: sametime -->5,598<!-- /count --> of <!-- count: bothtimes -->5,887<!-- /count --> the difference is 2% or less. In <!-- count: lesstime -->276<!-- /count --> the agent reports less than our two parts, in <!-- count: moretime -->13<!-- /count --> more. We do not know why.

**One name, two meanings.** The last line of a session has a field `ttft_ms`, which sounds like the time to first token. There it is "measured when the first complete assistant message arrives" ([the same list](https://code.claude.com/docs/en/agent-sdk/typescript "read 2026-12-24")). That is another moment. We never use it.

## Who measures what

| Time | Whose clock | What it holds besides the model |
|---|---|---|
| Waiting | the agent, on our computer | the way through the internet, and any queue |
| Model at work | the agent, on our computer | gaps in the internet connection |
| Tools | the agent, on our computer | the tool, and the agent that starts it |
| The whole session | the recorder, on our computer | everything |

No time comes from the company that runs the model.

**How we know that the agent tells the truth.** We let the real Claude Code talk to a server of our own. It plays the model with fixed times and keeps a log. Then we compare what the agent reports with that log. [`TestTheRealClientShowsHelpersParallelToolsAndRepeatedTries`](../internal/session/trace_client_test.go) does this with two tools at once, a helper agent, and a request that fails twice.

## Why a busy computer spoils a time

A program that is ready but finds no free processor has to wait, and its clock goes on. So a session on a busy computer looks slower, and the tool on that side would get the blame.

We look twice. The rules are in [`busy.go`](../internal/session/busy.go).

1. **Before a round.** A round is one run of one job on all sides. The busiest processor that it will use must have worked less than [25%](../internal/session/busy.go "mostBusy = 25.0") of the last two seconds. When nobody names the processors, we look at the whole computer: programs must have waited for one in less than 25% of the last minute. After five minutes of waiting the round starts anyway.
2. **During a session.** The kernel of Linux knows how long programs stood ready without a processor: "The “some” line indicates the share of time in which at least some tasks are stalled on a given resource" ([kernel documentation](https://docs.kernel.org/accounting/psi.html "read 2026-12-24")). The programs of others may keep a session waiting for at most [2%](../internal/session/busy.go "mostWait = 0.02") of its length.

There are two kinds of time, and each has its own rule:

| Times | What they need | Left out when |
|---|---|---|
| Waiting, model at work, the whole session | almost no processor: the agent waits for the model | a session waited for more than 2% of its length |
| Tools and the rest | a processor, all the time | the same, or a processor was at 25% or more before the round |

**When one side loses a time, all sides of that round lose it.** Otherwise the slow sessions of one side would vanish, and that side would look faster. Tokens, price and answers stay. The rule looks only at the load and never at a result, and the page of each result says how many rounds lost their times. [`TestOneBadSessionTakesTheTimesOfItsWholeRound`](../internal/session/busy_test.go) holds this.

**In the example the computer was quiet enough.** Before the round, the busiest of its processors had worked [16%](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].busy_before_pct") of the time. During the session, others kept it waiting for [285,492](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].processor_wait.others_us") microseconds, a small part:

```calc
285492 / 60070000 = 0.5%
```

**In our first recording it was not.** There [38 of 130 rounds](../cases/work-esbuild-paste/case.toml "the times of commands are left out on every side in 38 of 130 rounds") began beside other work, all of them in its first half, so the times of their tools count nowhere. No session waited too long, so the times with the model stay, and [its page](../results/work-esbuild-paste.md) shows them. How it was in each recording since then stands in [a table](LIMITS.md#what-was-tested).

We chose both limits; they are not measured. What speaks for them: a program that works all the time fills one processor, so 25% still shows it, and a smaller one that stays shows in the wait during the session. What speaks against them: a hotter processor or a slower memory shows in none of these figures. A long test measures how far each kind of load moves each time ([`TestHowFarLoadMovesTheTimes`](../internal/session/load_client_test.go)). Its result may change the limits before a recording, never after one.

## All sides share the same minute

The model may answer faster at one hour than at another, for reasons that we cannot see. So all sides of a round start together, in a random order that a fixed number decides ([`TestAllArmsStartTogetherInARandomOrderThatCanBeRepeated`](../internal/session/record_test.go)). We compare a session only with its partner of the same minute, and never with one of another day.

## What nobody can see from outside

- **Why the waiting took so long.** The internet, a queue, the reading of the request: from outside it is one number.
- **What the model thought,** and how long. We know only the number of tokens.
- **Which computer answered, and how busy it was.**
- **Whether the model was changed.** The answer names the model, and we check the name for each session. A silent change under the same name would not be seen.

## What these times do not say

- **They come from one computer, one place, one internet connection and one account.** Another place can see other times. The difference between two sides may travel better than the seconds themselves, but that is not proven.
- **A shorter time is no better answer.** A side that gives up early is fast. So the time stands behind the [right answers](RIGHT-ANSWERS.md) on every page.
- **Time and tokens are two results.** A tool can save tokens and cost time, and the page shows both.
