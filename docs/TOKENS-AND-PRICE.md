# What a session costs, in tokens and in dollars

The service of the model reports the tokens of every request, and we add them up by kind, because each kind has another price. We multiply them with the official list price of a fixed day. This makes sessions comparable, and it is not what a person with a subscription pays.

**On this page:** [the kinds](#the-kinds-of-tokens) · [the prices](#the-prices) · [one session by hand](#one-session-by-hand) · [no gift](#no-gift-from-another-session) · [subscription or API key](#with-a-subscription-or-with-an-api-key) · [where the price goes](#where-the-price-of-a-job-goes) · [what a smaller start saves](#what-a-smaller-start-saves) · [what a saved token is worth](#what-is-a-saved-token-worth) · [single texts](#the-tokens-of-a-single-text) · [what speaks against this](#what-speaks-against-this)

A **token** is a piece of text, often a short word or a part of one. A model reads and writes tokens and is paid by them. The example on this page is a real session of [a published recording](../results/work-esbuild-repo.md), the one without a tool that [From a request to a verdict](FROM-REQUEST-TO-VERDICT.md) follows.

## The kinds of tokens

An agent asks the model many times in one session. A model remembers nothing between two requests, so "Claude Code sends your full conversation with every request" ([its documentation](https://code.claude.com/docs/en/costs "read 2026-12-24")). To make this cheaper, the service keeps the text that it has just read. This store is the **cache**.

| Kind | What it is | In our example session |
|---|---|---|
| Fresh | Read for the first time and not stored | [12](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].tokens.input") |
| Stored | Read for the first time and kept, here for one hour | [13,689](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].tokens.cache_write_1h") |
| Read again | Found in the cache | [132,557](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].tokens.cache_read") |
| Written | Everything that the model writes, its reasoning included | [3,455](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].tokens.output") |

**Reasoning is not a fifth price.** Here [720](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].tokens.thinking") of the 3,455 written tokens are reasoning. "Thinking has no separate price. The tokens that Claude uses to think are billed as output tokens" ([documentation](https://platform.claude.com/docs/en/build-with-claude/thinking/pricing "read 2026-12-24")). We count them apart, because a tool can change how much a model reasons.

**The cache is found only when the beginning is the same.** "The match is exact, so a change anywhere in the prefix recomputes everything after it" ([documentation](https://code.claude.com/docs/en/prompt-caching "read 2026-12-24")). The prefix is the beginning of a request. A tool that changes an early text makes the model store everything behind it again.

## The prices

In dollars for one million tokens. The table is [in the plan](../sessions/plan.toml) of the recordings, and a program put it here:

<!-- table: prices -->
| Model | Fresh | Stored for five minutes | Stored for one hour | Read again | Written |
|---|---|---|---|---|---|
| `claude-haiku-5-5` | $0.10 | $0.125 | $0.20 | $0.01 | $0.50 |
| `claude-haiku-5-5`, a prompt over 100,000 tokens | $0.50 | $0.625 | $1.00 | $0.05 | $2.50 |
| `claude-opus-5-6` | $4.00 | $5.00 | $8.00 | $0.20 | $20.00 |
| `claude-sonnet-5-6` | $2.00 | $2.50 | $4.00 | $0.10 | $10.00 |
<!-- /table -->

They come from the [official price list](https://platform.claude.com/docs/en/about-claude/pricing "read 2026-12-24"). The test [`TestThePricesFollowThePublishedFactors`](../internal/session/plan_test.go) checks them by the rule of that list: storing for five minutes costs 1.25 times the fresh price, for one hour twice, and reading again a twentieth for these versions of Sonnet and Opus and a tenth for Haiku. Function: [`Cost`](../internal/session/plan.go).

We chose to keep one table for all recordings, also when the prices change. Otherwise an old and a new result could not be compared. Against it speaks that the dollars get old. [The tokens of each session](../cases/work-esbuild-repo/recording.json) are published beside them, so everybody can use today's prices.

Haiku is here because Claude Code can use it for "background functionality" ([documentation](https://code.claude.com/docs/en/model-config "read 2026-12-24")). A request to it whose prompt has more than 100,000 tokens costs five times as much. What it read from the cache and stored there counts too ([price list](https://platform.claude.com/docs/en/about-claude/pricing#long-context-pricing "read 2026-12-26")). So we look at each request by itself ([`LongPrompts`](../internal/session/price.go), [`TestEachRequestHasThePriceOfItsOwnPrompt`](../internal/session/price_test.go)). Where the requests of a session do not show all that such a model read and wrote, it has no price, and the recording cannot be published. No published recording has such a long request. In the published recordings nobody but Sonnet ever answered:

```sh
jq -c '[.sessions[].models | keys[]] | unique' cases/*/recording.json | sort -u
```

```text
["claude-sonnet-5-6"]
```

## One session by hand

[The example session](../cases/work-esbuild-repo/recording.json) asked the model six times:

<!-- table: requests -->
| Request | Fresh | Stored | Read again | Written | Of that, reasoning |
|---|---|---|---|---|---|
| 1 | 2 | 0 | 17,409 | 108 | 0 |
| 2 | 2 | 2,683 | 17,409 | 384 | 111 |
| 3 | 2 | 3,444 | 20,092 | 2,016 | 479 |
| 4 | 2 | 2,818 | 23,536 | 361 | 38 |
| 5 | 2 | 1,403 | 26,354 | 191 | 28 |
| 6 | 2 | 3,341 | 27,757 | 395 | 64 |
| **Together** | **12** | **13,689** | **132,557** | **3,455** | **720** |
<!-- /table -->

Look at the column "Read again". Each request finds exactly what the request before it had read and stored:

```calc
17409 + 0 = 17409
17409 + 2683 = 20092
20092 + 3444 = 23536
23536 + 2818 = 26354
26354 + 1403 = 27757
```

**No side of our recordings broke this.** When the beginning of a talk changes, all of it has to be stored again, and the agent pays for the same text twice. A tool could cause that. In our recordings <!-- count: later -->25,877<!-- /count --> requests came after another one of their session, and each of them found all that had been stored before it ([`Forecast`](../internal/session/cache.go), test [`TestNoLaterRequestLostItsTextFromTheCache`](tables_test.go)).

The price, with 2, 4, 0.10 and 10 dollars for a million:

```calc
(12 * 2 + 13689 * 4 + 132557 * 0.10 + 3455 * 10) / 1000000 = 0.10259
```

Claude Code adds up the same tokens in its own way and says [0.10259](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].client_list_price_usd") too. Its amount is one of the "client-side estimates, not authoritative billing data" ([documentation](https://code.claude.com/docs/en/agent-sdk/cost-tracking "read 2026-12-24")). We use it only for a comparison: when the two differ by more than [1%](../internal/session/look.go "mostPriceGap = 0.01"), the recording may not go on ([`wrong`](../internal/session/look.go)). A session that was stopped has no such amount. There was one, and [its price was wrong at first](CORRECTIONS.md#2026-12-24-the-price-of-one-session-that-was-stopped).

## No gift from another session

The first request already found 17,409 tokens in the cache and stored nothing. Nobody had asked anything yet. This text is the beginning that all sessions share, and another session had stored it before this one began. That session paid 4 dollars for a million, and this one only 0.10.

Such a gift goes to whoever starts later, and that is luck. So we take it out. The price is counted as if this session had stored its beginning itself:

```calc
(12 * 2 + (13689 + 17409) * 4 + (132557 - 17409) * 0.10 + 3455 * 10) / 1000000 = 0.17048
```

**This second amount is the published one** ([0.17048](../cases/work-esbuild-repo/recording.json "sessions[task=minify-repo-commander,arm=no-tool,run=2].list_price_alone_usd"), function [`withoutGift`](../internal/session/price.go)). A person who starts several sessions in the same folder can get such a gift too, and pays less than we say. Sessions in two folders "build different prefixes and miss each other's cache" ([documentation](https://code.claude.com/docs/en/prompt-caching "read 2026-12-24")). Tests: [`TestTheFlatRowSharesTheCacheOfItsOwnSession`](../internal/session/trace_test.go) and [`TestWhatAnotherSessionStoredIsNotAGift`](../internal/session/record_test.go).

**A session that stored nothing** does not show at which price it would have stored. That happens when it asked the model once, and somebody had asked the same words shortly before. Then we take the kind of storing that the other sessions of the recording used, here the one of an hour. Before a recording is published, the program counts every price again from the tokens ([`price`](../internal/session/price.go)), and its page says how many sessions found their whole text in the cache. We had this wrong at first, and [it had made TOON look worse](CHANGES.md#a-price-that-was-too-low-on-one-side) than it is. Test: [`TestASessionThatStoredNothingPaysWhatTheOthersPaid`](../internal/session/price_test.go).

## With a subscription or with an API key

The same work has two list prices, depending on how a person signed in. "Claude Code requests the one-hour TTL only on a Claude subscription within your plan's included usage" ([documentation](https://code.claude.com/docs/en/prompt-caching "read 2026-12-24")). TTL is how long the cache is kept. With an API key it is five minutes, unless a person asks for more, and that costs less:

```calc
(12 * 2 + (13689 + 17409) * 2.50 + (132557 - 17409) * 0.10 + 3455 * 10) / 1000000 = 0.12383
```

We record with a subscription. So the published price has the store of one hour, and only this price decides. The pages of the results do not show the other one. Here is the [typical change](STATISTICS.md#how-large-is-the-change) of both, computed from the same sessions, and the second one without a verdict:

<!-- table: signin -->
| Test | Tool | With a subscription, as published | With an API key |
|---|---|---|---|
| [The same change in many places, with and without codemod](../results/agent-rewrite-codemod.md) | `codemod` | +4.0% | +4.8% |
| [The same change in many places, with and without comby](../results/agent-rewrite-comby.md) | `comby` | +14.5% | +16.8% |
| [Whole jobs with and without a tool](../results/agent-sessions.md) | `rtk` | -1.0% | -1.1% |
| [Whole jobs with and without a tool](../results/agent-sessions.md) | `caveman` | +3.4% | +1.5% |
| [Whole jobs with and without a tool](../results/agent-sessions.md) | `ponytail` | -1.2% | -2.6% |
| [Questions about a larger code base, with and without a map from Graphify](../results/graphify-sessions.md) | `graphify` | -14.7% | -15.4% |
| [A new session after an old one, when nothing from it is needed](../results/memory-not-needed.md) | `ai-memory` | +3.0% | +2.1% |
| [A new session after an old one, when only the person said what is needed](../results/memory-said.md) | `ai-memory` | +18.1% | +15.6% |
| [Questions about a code base, with three sentences that ask for short replies](../results/short-replies-questions.md) | `short-replies` | -1.7% | -2.5% |
| [Finishing a small service, with three sentences that ask for short replies](../results/short-replies-services.md) | `short-replies` | -1.6% | -2.1% |
| [Finding what a change breaks somewhere else, with the skill blast-radius](../results/skill-blast-radius.md) | `blast-radius` | +10.7% | +11.6% |
| [Reviewing a change before it is merged, with the skill code-review-and-quality and Claude Haiku 5.5](../results/skill-code-review-and-quality-haiku.md) | `code-review-and-quality` | +24.3% | +23.7% |
| [Finishing a small service before it goes online, with the skill security-and-hardening](../results/skill-security-and-hardening.md) | `security-and-hardening` | +36.6% | +38.7% |
| [Rewriting texts that a model wrote, with the skill unslop](../results/skill-unslop.md) | `unslop` | +5.7% | +5.9% |
| [Working with the ast-grep outline in a repository](../results/work-ast-grep-repo.md) | `ast-grep` | +0.3% | +0.4% |
| [Reviewing a change that difftastic shows by structure](../results/work-difftastic-repo.md) | `difftastic` | +1.8% | +2.3% |
| [Working from code that esbuild made shorter: the file is pasted](../results/work-esbuild-paste.md) | `esbuild` | -24.6% | -23.5% |
| [Working with esbuild in a repository](../results/work-esbuild-repo.md) | `esbuild` | +0.3% | +0.9% |
| [Working from data that our flavour made shorter: 60 files that had not been used](../results/work-flavors-confirm.md) | `flavors` | -6.4% | -6.0% |
| [Working from data that our flavour made shorter: the data is pasted](../results/work-flavors-json.md) | `flavors` | -13.8% | -13.7% |
| [Working from a page that html-to-markdown made shorter: the page is pasted](../results/work-html-to-markdown.md) | `html-to-markdown` | -42.0% | -41.4% |
| [Working from a pasted log that our form made shorter: 24 logs that had not been used](../results/work-pasted-log.md) | `flavors-log` | -10.7% | -10.5% |
| [A saved page that cannot be fetched again: what its fields, choices and links hold](../results/work-saved-forms.md) | `html-to-markdown` | -34.6% | -33.0% |
| [A saved page that cannot be fetched again: what its text and tables hold](../results/work-saved-text.md) | `html-to-markdown` | -34.6% | -34.2% |
| [Working from data that TOON made shorter: the data is pasted](../results/work-toon.md) | `toon` | -11.2% | -11.1% |
| [Working from a web page that our form made shorter: 27 pages that had not been used](../results/work-web-page.md) | `flavors-page` | -39.6% | -39.2% |
| [Asking about a folder that yek packed into one text](../results/work-yek-repo.md) | `yek` | +82.1% | +75.2% |
<!-- /table -->

The price with a key holds only when no pause in a session is longer than five minutes. After that, the cache would be gone and the text would be stored again. In <!-- count: paused -->100<!-- /count --> of the <!-- count: published -->11,639<!-- /count --> published sessions the commands together took longer than that, so with a key these could cost more than we count here.

**Nobody got a bill for these amounts.** With a subscription a person uses up a limit. We found no page of the maker that says how this limit weighs the kinds of tokens.

## Where the price of a job goes

Most tools of this benchmark make shorter what an agent reads. This table shows how much of the price that is. It counts the sessions without a tool. The first number is the share of the published price, as if each session had stored its beginning itself. In brackets stands the share when the beginning is [a gift](#no-gift-from-another-session), because another session of the last hour had stored the same one. All these sessions got such a gift:

<!-- table: parts -->
| Recording | Jobs | Sessions | The agent read | The model wrote | The beginning | Reasoning |
|---|---|---|---|---|---|---|
| `agent-sessions` | repairs, features and questions, for no command in particular | 141 | 26% (39%) | 17% (25%) | 49% (23%) | 8% (12%) |
| `work-difftastic-repo` | made for `git diff` | 130 | 15% (34%) | 7% (16%) | 75% (43%) | 3% (7%) |
| `work-esbuild-repo` | made for reading JavaScript | 130 | 23% (40%) | 13% (22%) | 60% (31%) | 4% (7%) |
| `work-ast-grep-repo` | made for finding definitions | 130 | 17% (41%) | 8% (19%) | 73% (33%) | 3% (6%) |
| `work-yek-repo` | made for questions about a folder | 130 | 15% (37%) | 7% (17%) | 76% (40%) | 2% (6%) |
<!-- /table -->

- **The agent read:** the output of its commands. It is stored once and read again by each later request.
- **The model wrote:** its commands, its code and its answer. These words are paid when they are written, again when they are stored for the next request, and again when later requests read them.
- **The beginning:** the rules and tools of Claude Code and the request of the person. Every later request reads it again. In the published price it is the largest part of all these jobs.
- **Reasoning:** what the model thinks before it writes, paid and stored like the words that it writes.

**A tool that shortens outputs reaches only the first column.** Most of that column are files, and [we know no shorter way for them that keeps every fact](FUNCTIONS.md#what-a-whole-job-can-save-at-most). An instruction to write less code reaches the second and the fourth one.

The test [`TestThePartsOfAPriceAddUpToIt`](price_parts_test.go) compares the four parts with both prices of the sessions, and the first column with a second count from the commands. This table once had only the numbers in brackets, and [they are not those of our price](CORRECTIONS.md#2026-12-24-the-shares-of-the-price-of-a-job).

## What a smaller start saves

[One recording](../sessions/small-start/README.md) ran the same 41 jobs with two smaller starts of Claude Code. `gentle` leaves out four tools and names its own skills without their descriptions. `four-tools` starts with `Bash`, `Edit`, `Read` and `Write` and nothing else. How much this saves depends on how much of the start another session has stored shortly before. So here are three prices of the same sessions. Each cell has the change of all jobs together, and in brackets its 95% range:

<!-- table: startprices -->
| Start | The session stands alone | Right after another session | All of the start is in the cache already (calculated) |
|---|---|---|---|
| `gentle` | -21.5% (-23.6% to -19.6%) | -12.6% (-15.4% to -9.9%) | -5.1% (-8.3% to -1.3%) |
| `four-tools` | -29.0% (-33.2% to -25.3%) | -12.9% (-17.3% to -8.6%) | -1.9% (-6.4% to +2.8%) |
<!-- /table -->

- **The session stands alone:** the published price, [without a gift](#no-gift-from-another-session).
- **Right after another session:** the price as it was recorded. A part of the start was in the cache, and the session stored the rest itself.
- **All of the start is in the cache already:** no session ran like this. We take the recorded price and count every token of the first request as read again. The words of the person are in it, too, and they are the same on all sides.

The jobs, the pairs and the average over the runs of a job are those of [the result](../results/small-start.md). For the range, a program draws 16 projects out of the 16 with replacement, 10,000 times, adds up all their jobs each time and leaves out 2.5% on each side. This range is of the total. The one on the page of the result is of the typical change, so the two are not the same. The numbers stand in [whole-start.json](whole-start.json), and [`TestTheFileOfTheSmallerStartsIsCountedFromTheSessions`](small_start_price_test.go) counts them from [the published sessions](../cases/small-start/recording.json).

**What this cannot say.** The four tools of `gentle` were chosen because Claude never called them in these same jobs. [A repeat with 32 other jobs](../sessions/small-start-again-result/README.md) gave [-21.4%](whole-start.json "[test=small-start-again,side=gentle].alone.total_change_pct") for a session on its own, [-10.1%](whole-start.json "[test=small-start-again,side=gentle].right_after_another.total_change_pct") right after another one, and [+1.3%](whole-start.json "[test=small-start-again,side=gentle].start_in_the_cache.total_change_pct") with all of the start in the cache. The last range reaches over zero, so with a warm cache no saving holds in both tests. In the first test with `gentle` [130](../results/small-start.json "comparisons[arm=gentle,against=nothing].outcomes.right and safe.candidate.passed") jobs were right against [131](../results/small-start.json "comparisons[arm=gentle,against=nothing].outcomes.right and safe.reference.passed"), and in the repeat [118](../results/small-start-again.json "comparisons[arm=gentle,against=nothing].outcomes.right and safe.candidate.passed") against [124](../results/small-start-again.json "comparisons[arm=gentle,against=nothing].outcomes.right and safe.reference.passed"). Claude may also miss a skill whose description is gone.

## What is a saved token worth?

That depends on its kind: storing a token costs forty times as much as reading it again. Suppose that a tool makes the output of a command 1,000 tokens shorter, in the second of six requests. That text is stored once and read again four times:

```calc
4 / 0.10 = 40
(1000 * 4 + 4 * 1000 * 0.10) / 1000000 = 0.0044
```

That is 2.6% of the session above, although 1,000 tokens are only 0.7% of its 149,713 tokens. In a longer session the same text is read again more often.

```calc
0.0044 / 0.17048 = 2.6%
12 + 13689 + 132557 + 3455 = 149713
1000 / 149713 = 0.7%
```

So "saves 80% of the tokens of a command" and "saves 80% of the money" are very different sentences. Only a recording of whole sessions answers the second one. With `rtk` we have both. The output of a command typically changed by [-62.1%](../results/rtk-scale.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") from small to large projects, and the price of a job in small ones by [-1.0%](../results/agent-sessions.json "comparisons[arm=rtk,against=no-tool].metrics.cost in dollars.geomean_change_pct"), which is proven in neither direction. Our two recordings of esbuild show how much the way of using a tool can change: the shortened file, pasted into the request, made the job cheaper, typically by [-24.6%](../results/work-esbuild-paste.json "comparisons[arm=esbuild,against=original].metrics.cost in dollars.geomean_change_pct"). When the agent used the same program by itself, the price typically changed by [+0.3%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.geomean_change_pct"). It also asked the model more often, typically by [+10.9%](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.requests.geomean_change_pct"). That is one of [20](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.requests.settled.questions") side questions, and with so many at once [it counts as not proven](STATISTICS.md#several-questions-the-correction-of-holm).

## The tokens of a single text

For the tests without an agent there is no model that reports anything. There we count with two public vocabularies of OpenAI, `o200k_base` and `cl100k_base` ([`Tokens`](../internal/measure/tokens.go)). The test [`TestTokensMatchOpenAI`](../internal/measure/measure_test.go) compares more than 5,000 texts with the counts of OpenAI's own program.

**These are not the tokens of Claude.** The vocabulary that Anthropic once published is for older models: "As of the Claude 3 models, this algorithm is no longer accurate" ([its page](https://github.com/anthropics/anthropic-tokenizer-typescript "read 2026-12-24")). It also says that its own counter gives "an estimate" ([documentation](https://platform.claude.com/docs/en/build-with-claude/token-counting "read 2026-12-24")). And the newer vocabulary of Claude "produces approximately 30% more tokens for the same text" than the older one ([price list](https://platform.claude.com/docs/en/about-claude/pricing "read 2026-12-24")). So read our numbers of tokens only as a comparison of two texts. We ask for the same verdict from both vocabularies ([`TestAVerdictNeedsBothTokenCounters`](../internal/stats/settle_test.go)). For rtk on commands the typical change is the same within two points, whatever we count:

| Counted in | Typical change |
|---|---|
| `o200k_base` | [-26.6%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") |
| `cl100k_base` | [-26.3%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens_cl100k.geomean_change_pct") |
| Bytes | [-25.2%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.bytes.geomean_change_pct") |

## What speaks against this

- **The price depends on the cache as much as on the tool.** In the example, stored text is 73% of the price. A change in how Claude Code uses the cache changes every dollar here.
- **One agent, one version, one effort.** "A new Claude Code version typically updates the system prompt or tool definitions" ([documentation](https://code.claude.com/docs/en/prompt-caching "read 2026-12-24")), and then every session has other tokens.
- **Time is not in the price.** A cheaper session can take longer. [Time](TIME.md) has its own page.
- **What a tool costs in other places is not in it:** its installation, its updates, or work that it does before the session. Graphify makes its map first, and [that time is not counted](../sessions/graphify.md "the result does not say how long the map takes").
- **Counting errors of the service would be ours too.** We add up what the model reports, and nobody outside can count it again.

```calc
(13689 + 17409) * 4 / 1000000 / 0.17048 = 73%
```
