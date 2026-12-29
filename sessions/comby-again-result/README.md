# comby on 24 new projects: dearer in 16 of them, and that is not proven

This is the result of [the second test of comby](../comby-again/README.md), recorded on 29 December 2026. The question and the rules stood on that page before the first session.

**The answer to the question is "not proven".** A whole job typically cost [10.2%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.geomean_change_pct") more with comby 1.9.0 than without it. The price rose in [16](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.worse") projects, fell in [6](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.better") and stayed the same in [2](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.equal"). Our rule asks for two things. The whole range has to be on one side of zero, and it is. And 17 of the 22 projects that moved have to agree, and one is missing. A fair coin splits 22 projects at least as unevenly with a chance of [0.0525](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.sign_test_p"), and our limit is 0.025.

**What the range excludes:** any saving, and an extra cost above [19.6%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.ci95_pct[1]").

| | Without a tool | With comby | Typical change and its 95% range |
|---|---:|---:|---|
| Right jobs | [64](../../results/agent-comby-again.json "standings[arm=no-tool].quality.right.passed") of 72 | [66](../../results/agent-comby-again.json "standings[arm=comby].quality.right.passed") of 72 | held: a loss of 10 points is excluded |
| Price of all 24 jobs, one run of each | [$3.41](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.reference_total") | [$3.80](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.candidate_total") | [+10.2%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.geomean_change_pct") ([+3.7%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.ci95_pct[0]") to [+19.6%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.ci95_pct[1]")) |

The other numbers had no question, so they get no verdict:

| | Typical change with comby and its 95% range |
|---|---|
| Whole time | [+14.4%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.total time in ms.geomean_change_pct") ([-6.4%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.total time in ms.ci95_pct[0]") to [+33.0%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.total time in ms.ci95_pct[1]")) |
| Waiting for the model | [+29.0%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.time waiting for the model in ms.geomean_change_pct") ([+16.5%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.time waiting for the model in ms.ci95_pct[0]") to [+51.7%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.time waiting for the model in ms.ci95_pct[1]")) |
| Tokens that the model wrote | [+23.8%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.output tokens.geomean_change_pct") ([+10.2%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.output tokens.ci95_pct[0]") to [+46.7%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.output tokens.ci95_pct[1]")) |
| Of these, for thinking | [+60.6%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.thinking tokens.geomean_change_pct") ([+36.3%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.thinking tokens.ci95_pct[0]") to [+100.4%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.thinking tokens.ci95_pct[1]")) |
| New tokens that it read | [+7.2%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.fresh input tokens.geomean_change_pct") ([+2.2%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.fresh input tokens.ci95_pct[0]") to [+13.5%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.fresh input tokens.ci95_pct[1]")) |
| Tokens that it read from the cache | [+16.2%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cached input tokens.geomean_change_pct") ([+1.6%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cached input tokens.ci95_pct[0]") to [+39.0%](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cached input tokens.ci95_pct[1]")) |

The agent used comby in [69](../../results/agent-comby-again.json "arms[name=comby].tool_runs.used") of 72 sessions. The other three stay in the comparison. The 13 projects of the first test are not added, as the plan says.

## Times of a busy computer

Other work ran on the same computer. A round waits at most five minutes for a quiet moment and then starts anyway. [Our rule for such rounds](../../docs/EXACT-RULES.md#what-a-round-without-times-does) looks only at the load:

- In 13 of 72 rounds a session had to wait for a processor during more than 2% of its time. All times of these rounds are left out, on both sides.
- In 9 of 72 rounds the processors had been at work right before. There only the times of commands are left out, on both sides.
- Price, tokens and right jobs of all 72 rounds count. They do not depend on the load.

So the whole time rests on [59](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.total time in ms.checks.pairs") pairs, and the price on [72](../../results/agent-comby-again.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.checks.pairs").

## Nine of the 14 wrong jobs are mistakes of our check

We read all 14 sessions that count as wrong, eight without a tool and six with comby.

| Job | Without a tool | With comby | What happened |
|---|---:|---:|---|
| `js-actual-first` | 3 | 3 | our mistake: the list of places is wrong |
| `js-own-showdown` | 2 | 1 | our mistake: the check of the names depends on a folder that is not part of the work |
| `js-includes-validator` | 2 | 2 | by our rule: another right way that the list does not have |
| `go-t-first-copier` | 1 | 0 | a real failure |

- **`js-actual-first`.** The request wants `assertEqual(actual, expected)`. We believed that every call in the file had the expected value first, and our list turns all of them around. That is not so: 115 of the 246 calls had the actual value first already. All six sessions saw this and left these calls alone. [One of them](../../cases/agent-comby-again/recording.json) wrote (`no-tool`, run 3): "Swapping every call would have turned those backwards." We looked at the 115 calls, and none of them has a fixed value first. The sessions did what was asked, and our list asks for something else.
- **`js-own-showdown`.** All six sessions made the same change, letter for letter, and our check called three of them right and three wrong. The three wrong ones had installed the packages of the project to run its tests. With these packages in the folder, our check of the names knows more types and reports a name that was in the code before. When we judged all 144 saved changes again in a clean folder, these three were right, and no other verdict moved.
- **`js-includes-validator`.** Two short requests say "make them includes". Four sessions used the two helpers of the project, `includesString` and `includesArray`, because the project promises to run on very old versions of Node.js. The check knows only the call `.includes()`. The rule said that a place with another text is not right, even if it works. So this is no mistake of the check, and it is strict.
- **`go-t-first-copier`.** The request says to leave `checkEmployee2` as it is, and this function calls the one that changes. The session left that call alone, said that the tests do not compile, and asked. The same test passed 40 of 40 times over a right change, and 0 of 40 times over this one.

**We changed no verdict.** The plan says that a program decides alone and that nobody reads. Without our nine mistakes, 69 of 72 jobs would be right without a tool and 70 of 72 with comby. The price does not change with that, because every session counts for it, right or wrong.

## What follows

- **comby stays off.** [The list of what to call](../../results/best.json) switches a tool on only when a saving is proven, and here a saving is excluded.
- **We do not say that comby makes such jobs dearer.** Two tests with 37 different projects have a range above zero, and by our rule neither of them proves it.
- **What this test cannot show** stands on [the page of the plan](../comby-again/README.md#what-it-cannot-show). [Every session](../../results/agent-comby-again.md) can be looked up.
