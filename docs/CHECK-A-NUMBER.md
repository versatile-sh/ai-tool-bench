# Check a number yourself

Every number on a result page stands in a stored file, and that file names the texts from which it was counted. This page follows one number down to its text, with commands that do not use our program. A second program counts all published numbers again in about a minute, and one command makes the texts again in a container.

You need a copy of this repository and [jq](https://jqlang.org/ "read 2026-12-24"), a program that reads such files. The last two steps also need Go, and the very last one needs Docker.

## One number, down to its text

[The page about `rtk` on everyday commands](../results/rtk-commands.md) says that all outputs together became 18.7% smaller. Is that so?

**1. Find the number.** Each page `results/<name>.md` has a file `results/<name>.json` beside it, with the same numbers.

```sh
jq '.comparisons[] | select(.arm == "rtk" and .against == "raw") | .metrics.tokens | {reference_total, candidate_total, total_change_pct}' results/rtk-commands.json
```

```text
"reference_total": 47515,
"candidate_total": 38634,
"total_change_pct": -18.7
```

```calc
38634 / 47515 - 1 = -18.7%
```

**2. Add up the items.** An item is one command with its outputs. The 31 items must give the same two sums.

```sh
jq -c '[.items[].metrics.tokens | [.raw, .rtk]] | transpose | map(add)' results/rtk-commands.json
```

```text
[47515,38634]
```

**3. Take one item.** Here is the command that looks for Python files. A fact is a piece of information that the original shows, here a file name or a folder.

```sh
jq -c '.items[] | select(.id == "find-python") | .commands.rtk, .metrics.tokens, .facts, .texts.rtk[0].sha256' results/rtk-commands.json
```

```text
"rtk find . -name \"*.py\" -not -path \"./.git/*\""
{"raw":754,"expert-flags":671,"rtk":233}
{"wanted":85,"raw":85,"expert-flags":85,"rtk":51}
"3d3662cdc3e462e96dc65984ef3e3034238b7f0b20adb1d3dff1fd069412241f"
```

**4. Is the stored text the one that was counted?** The last line above is its fingerprint. It changes when a single letter of the text changes.

```sh
sha256sum results/evidence/rtk-commands/find-python.rtk.txt
```

```text
3d3662cdc3e462e96dc65984ef3e3034238b7f0b20adb1d3dff1fd069412241f
```

**5. Read both texts.** [The original](../results/evidence/rtk-commands/find-python.raw.txt) lists 83 files. [The text through rtk](../results/evidence/rtk-commands/find-python.rtk.txt) says "+33 more" and leaves them out. That is where the missing facts come from: 51 of 85 are left.

```sh
grep -c '\.py$' results/evidence/rtk-commands/find-python.raw.txt
```

```text
83
```

```sh
grep more results/evidence/rtk-commands/find-python.rtk.txt
```

```text
+33 more
```

The same text names a command that brings the hidden part back. An agent may use it, and then pays for a second reading, which this test does not count. Which facts we look for is written [in the case](../cases/rtk-commands/case.toml "id = 'find-python'") before the test runs.

**6. Count the tokens.** Any program that counts with the public vocabulary `o200k_base` must say 754 for the first text and 233 for the second. [Tokens and price](TOKENS-AND-PRICE.md#the-tokens-of-a-single-text) says why we use it.

**7. Compute everything again.** A second program does that for all tests. It [shares no code with the first one](../recount/README.md "It shares no code with the engine."), and it ends with an error when one number differs. A mistake that stands in both programs stays unseen like that, and [that happened once](CORRECTIONS.md#2026-12-24-a-number-in-the-wrong-column-of-the-front-page).

```sh
cd recount && go run . .. # long: about a minute, for all published tests together
```

**8. Make the texts again.** This loads rtk and the pinned project, runs all 31 commands on three sides, twice each, and fails on any different byte.

```sh
go run ./cmd/aibench verify rtk-commands # long: it needs Docker and a few minutes
```

We ran it on 2026-12-24. Its last line was "85 of 85 files identical to the published ones".

## Where each kind of number lives

| Number on the page | Where it stands | How to compute it |
|---|---|---|
| Tokens or bytes of a side | `comparisons[].metrics` | the sum over the items, as above |
| Typical change and its range | `geomean_change_pct`, `ci95_pct` | [by hand](STATISTICS.md#how-large-is-the-change) |
| Better, worse, equal, and the chance | `better`, `worse`, `equal`, `sign_test_p` | [by hand](STATISTICS.md#the-sign-test-is-the-direction-luck) |
| The chance after the correction | `settled.corrected_p` | [by hand](STATISTICS.md#several-questions-the-correction-of-holm) |
| Information still visible | `items[].facts`, `outcomes` | the patterns of the case, searched in both texts |
| The word of the verdict | `state` | [what each word means](STATISTICS.md#what-each-word-of-a-verdict-means) |

The numbers on our explaining pages follow the same files. A test compares each of them and fails when one differs ([`TestEveryStatementOfAPageHasItsProof`](proof_test.go)). It also runs the short commands above and compares what they print ([`TestEveryQuotedCommandRuns`](commands_test.go)).

## The same way for a whole job

[The page about esbuild in a repository](../results/work-esbuild-repo.md) says that the price of a job typically changed by +0.5%. From there it is five steps down to the work of one session.

**1. Find the sums.** They stand beside the page, first without a tool and then with it.

```sh
jq -c '.comparisons[] | select(.arm == "esbuild-command" and .against == "no-tool") | .metrics["cost in dollars"] | [.reference_total, .candidate_total, .geomean_change_pct]' results/work-esbuild-repo.json
```

```text
[1.6415,1.6436,0.5]
```

**2. Add up the sessions.** Each job counts with the average of its five sessions, and the sums above add up these 13 averages. The record of the recording has one row for each session. 65 of them worked without a tool.

```sh
jq -c '[.sessions[] | select(.arm == "no-tool") | .list_price_alone_usd] | [length, (add * 10000 | round / 10000)]' cases/work-esbuild-repo/recording.json
```

```text
[65,8.2076]
```

A fifth of 8.2076 is 1.6415. The list of jobs has the 13 averages, and they add up to the same number:

```sh
jq '[.items[].metrics["cost in dollars"]["no-tool"]] | add * 10000 | round / 10000' results/work-esbuild-repo.json
```

```text
1.6415
```

**3. Take one session:** the second one of the job Commander.

```sh
jq -c '.sessions[] | select(.task == "minify-repo-commander" and .arm == "no-tool" and .run == 2) | .correct, .list_price_alone_usd, .wall_ms' cases/work-esbuild-repo/recording.json
```

```text
true
0.1704808
60070
```

| Its number | What lies below it in the same row | Counted by hand |
|---|---|---|
| The price | the tokens of its six requests, `trace.requests[].tokens` | [the price](TOKENS-AND-PRICE.md#one-session-by-hand) |
| The time | the moments of each request, `trace.requests[]` | [the time](TIME.md#one-session-cut-by-hand) |
| The word "right" | the answer of each check, `checks` | [the whole job](FROM-REQUEST-TO-VERDICT.md) |

**4. Look at its work.** Here is [what this session changed](../cases/work-esbuild-repo/proof/minify-repo-commander/no-tool/2.1/changes.diff). Its last message stands in the same row under `reply`. Where the agent answered in words, [the readings](../sessions/readings) hold what each reader said about the answer.

**5. Let the check judge the work again.** This builds the finished work of all 195 sessions from the published changes, runs the hidden checks and says how many verdicts differ. It starts no agent.

```sh
go run ./cmd/sessions judge --plan sessions/reading.toml --part esbuild-repo --out cases/work-esbuild-repo --compare # long: it needs Docker and many minutes
```

**What you cannot check from outside.** The stream of a session is the list of everything that the agent reported while it worked. We do not publish it, because it holds the instructions of Claude Code and lines about the account. Its fingerprint is in the record. So you have to trust that the record follows from the stream. On the computer that has the streams, `go run ./cmd/sessions audit` counts the records again.

## What the same bytes do not prove

- **They show that nobody changed a number.** They do not show that we chose the right commands, facts or rules. [What these results do not say](LIMITS.md) is about that.
- **They hold for Linux on an x86-64 processor.** On another kind of computer a program may print another text.
- **They say nothing about time.** Two runs never take equally long, so no time is part of this comparison.

## You get another number?

Then we want to know it. [Open an issue](https://github.com/versatile-sh/ai-tool-bench/issues) with the command, what it printed, and what `go run ./cmd/aibench doctor` says about your computer.
