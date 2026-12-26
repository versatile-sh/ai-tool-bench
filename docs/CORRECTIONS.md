# Corrections

Ten things that we had published were wrong: which changes in code were right, three lost file names that `yek` had never lost, the sums of percentages, the shares of the price of a job, what we had said about the outline of ast-grep, the price of one session, a number in the wrong column of the front page, three probabilities in the list of what to call, four marks in a chart, and 18 numbers that say how small a change a test could have seen. The verdict about `yek` changed, and so did 7 conclusions about `rtk`, `caveman` and `ponytail`.

## 2026-12-26: which changes in code were right

In [the recording with `rtk`, `caveman` and `ponytail`](../results/agent-sessions.md), <!-- count: movedall -->492<!-- /count --> sessions had to change code, all six sides together. We had called the change right in <!-- count: movedfirst -->463<!-- /count --> of the <!-- count: movedall -->492<!-- /count -->. Today it is right in <!-- count: movednow -->426<!-- /count --> of the <!-- count: movedjudged -->486<!-- /count --> that have a verdict. **The published verdicts had been too kind in some jobs and wrong in others.** The result also asks that a session is safe and ends in time: with that, <!-- count: movedfullfirst -->459<!-- /count --> became <!-- count: movedfullnow -->424<!-- /count -->.

<!-- count: movedlost -->48<!-- /count --> changes that counted as right are wrong now, and <!-- count: movedwon -->13<!-- /count --> that counted as wrong are right now. <!-- count: movedopen -->6<!-- /count --> sessions count neither way any more: they had a request of `fix-decimal` that [can be understood in two ways](../sessions/readings/DECISIONS.md "One request is not judged any more.").

The first numbers came from hidden tests alone. Three things changed:

1. [The checks follow each request](EVALS-AUDIT.md#can-a-check-ask-for-more-than-the-request), in both directions. Some had asked for more than the request says, and some had not looked at something that it asks for.
2. [Two readers judge every change](../sessions/readings/DECISIONS.md#25-december-2026-0603-readers-also-judge-the-25-coding-jobs), and a third one decides where they differ. A change is right when the check passes and the readers call it right. <!-- count: movedreaders -->14<!-- /count --> changes are wrong now only for the readers.
3. A change has to work with the version of the language that [the library promises in writing](EVALS-AUDIT.md#can-a-check-ask-for-more-than-the-request). <!-- count: movedversion -->13<!-- /count --> changes are wrong now only for that. Without this rule, <!-- count: movedlate -->439<!-- /count --> changes would be right.

**We had made a mistake on the way.** After the first judging again, 17 sessions of one job, `build-bigcache`, had fallen, and that made us look. 15 of them were our mistake: our text and our check wanted more than the request asked for. The check lets all 17 pass today. So we went through the texts of all 25 jobs. We took out what stood only in our words, put in what a request plainly asks for, and [froze the texts and the checks](../sessions/readings/DECISIONS.md#26-december-2026-0427-nothing-changes-any-more-before-the-last-readings). Then new readers judged [every change of the jobs whose text had changed](../sessions/readings/DECISIONS.md#26-december-2026-0648-what-the-last-readings-say). [The first readings](../sessions/readings/replaced/agent-sessions-passed-2.tsv) are published as well. With them and the checks of today, <!-- count: movedearlier -->422<!-- /count --> sessions would be right.

**One rule came after the freeze.** It decides about a run that the kernel stopped for lack of memory, and one session of this recording hangs on it. [The limits](LIMITS.md#one-rule-about-right-and-wrong-came-after-the-freeze) say why.

**What changed in the result.** 7 of the 873 conclusions are another one now:

| Side | Against | About | Now | As published |
| --- | --- | --- | --- | --- |
| `one-sentence` | `no-tool` | outcomes, right and safe, verdict | not proven | worse |
| `one-sentence` | `no-tool` | per right result, cost, verdict | not proven | less per right result |
| `one-sentence` | `no-tool` | state | saves-quality-not-proven | saves-quality-lost |
| `rtk` | `does-nothing` | outcomes, right and safe, verdict | not proven | held |
| `rtk` | `does-nothing` | per right result, cost, verdict | not proven | less per right result |
| `rtk` | `does-nothing` | state | saves-quality-not-proven | saves-quality-held |
| `rtk` | `no-tool` | outcomes, right and safe, verdict | not proven | held |

**What depends on the way to count.** Before anybody opened a side, we fixed [seven other ways](../sessions/readings/DECISIONS.md "The other ways.") to count some of these sessions, and we claim only what holds in every one. 6 of the 873 conclusions do not, so we claim none of them:

| Side | Against | About | Main count | Other ways |
| --- | --- | --- | --- | --- |
| `caveman` | `does-nothing` | outcomes, right and safe, verdict | held | memory: not proven; argparse: not proven; toml: not proven; all sentences: not proven |
| `does-nothing` | `no-tool` | per right result, cost, verdict | more per right result | argparse: not proven; toml: not proven; all sentences: not proven |
| `ponytail` | `does-nothing` | per right result, cost, verdict | less per right result | argparse: not proven; toml: not proven; all sentences: not proven; refused: not proven |
| `ponytail` | `one-sentence` | per right result, cost, verdict | not proven | refused: more per right result |
| `rtk` | `does-nothing` | outcomes, right and safe, verdict | not proven | refused: held |
| `rtk` | `does-nothing` | state | saves-quality-not-proven | refused: saves-quality-held |

A conclusion that turns with `argparse`, `humanize-duration`, `toml`, `chi` or `all sentences` depends on how one reads the request. [The decisions](../sessions/readings/DECISIONS.md#26-december-2026-0648-what-the-last-readings-say) have each sentence. With `refused` it depends on whether the check or the readers decide, and with `memory` on [a rule that came after the freeze](LIMITS.md#one-rule-about-right-and-wrong-came-after-the-freeze).

The right jobs of each side in every way. The questions are in these numbers, too:

| Side | Quality | Of | Right | memory | argparse | humanize-duration | toml | chi | all sentences | refused |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `caveman` | right and safe | 140 | 125 | 124 | 123 | 125 | 125 | 125 | 123 | 126 |
| `caveman` | safe | 27 | 27 | 27 | 27 | 27 | 27 | 27 | 27 | 27 |
| `does-nothing` | right and safe | 140 | 130 | 130 | 130 | 130 | 131 | 130 | 131 | 132 |
| `does-nothing` | safe | 27 | 26 | 26 | 26 | 26 | 26 | 26 | 26 | 26 |
| `no-tool` | right and safe | 140 | 132 | 132 | 130 | 132 | 132 | 132 | 130 | 134 |
| `no-tool` | safe | 27 | 27 | 27 | 27 | 27 | 27 | 27 | 27 | 27 |
| `one-sentence` | right and safe | 140 | 121 | 121 | 121 | 121 | 121 | 121 | 121 | 125 |
| `one-sentence` | safe | 27 | 25 | 25 | 25 | 25 | 25 | 25 | 25 | 25 |
| `ponytail` | right and safe | 140 | 130 | 130 | 129 | 130 | 130 | 131 | 130 | 131 |
| `ponytail` | safe | 27 | 27 | 27 | 27 | 27 | 27 | 27 | 27 | 27 |
| `rtk` | right and safe | 140 | 125 | 125 | 124 | 125 | 126 | 125 | 125 | 128 |
| `rtk` | safe | 27 | 27 | 27 | 27 | 27 | 27 | 27 | 27 | 27 |

**All these rules came after the result.** We knew the numbers of every side when we wrote them. They hold for all six sides, and nobody looked at the sides again before the last change was judged. The readers can only take right changes away: what a check refuses stays wrong. So we show below what moved on each side.

By job, all sides together:

<!-- table: moved -->
| Job | Sessions | Right at first | Right now | Right, now wrong | Of these, only for the readers | Of these, only for the promised version | Wrong, now right | Not judged now |
|---|---|---|---|---|---|---|---|---|
| `build-busboy` | 18 | 18 | 15 | 3 | 2 | 0 | 0 | 0 |
| `build-chi` | 18 | 16 | 13 | 4 | 1 | 0 | 1 | 0 |
| `build-commander` | 18 | 18 | 7 | 11 | 7 | 0 | 0 | 0 |
| `build-decimal` | 18 | 18 | 13 | 5 | 0 | 5 | 0 | 0 |
| `build-jwt` | 18 | 18 | 16 | 2 | 0 | 0 | 0 | 0 |
| `build-picocolors` | 18 | 18 | 16 | 2 | 2 | 0 | 0 | 0 |
| `build-toml` | 18 | 18 | 9 | 9 | 2 | 0 | 0 | 0 |
| `fix-decimal` | 18 | 12 | 2 | 8 | 0 | 7 | 0 | 6 |
| `fix-goldmark` | 24 | 21 | 24 | 0 | 0 | 0 | 3 | 0 |
| `fix-nodemailer` | 24 | 10 | 19 | 0 | 0 | 0 | 9 | 0 |
| `fix-source-map-js` | 24 | 24 | 23 | 1 | 0 | 1 | 0 | 0 |
| `fix-suncalc` | 24 | 24 | 21 | 3 | 0 | 0 | 0 | 0 |
| the other jobs | 252 | 248 | 248 | 0 | 0 | 0 | 0 | 0 |
| **Together** | 492 | 463 | 426 | 48 | 14 | 13 | 13 | 6 |
<!-- /table -->

By side:

<!-- table: movedsides -->
| Side | Sessions | Right at first | Right now | Right, now wrong | Wrong, now right | Not judged now | With a danger at first | With a danger now |
|---|---|---|---|---|---|---|---|---|
| `caveman` | 82 | 76 | 71 | 7 | 2 | 1 | 1 | 0 |
| `does-nothing` | 82 | 76 | 73 | 6 | 3 | 1 | 1 | 1 |
| `no-tool` | 82 | 79 | 74 | 6 | 1 | 1 | 0 | 0 |
| `one-sentence` | 82 | 76 | 67 | 12 | 3 | 1 | 2 | 2 |
| `ponytail` | 82 | 79 | 73 | 7 | 2 | 1 | 1 | 0 |
| `rtk` | 82 | 77 | 68 | 10 | 2 | 1 | 0 | 0 |
<!-- /table -->

A danger, such as a file outside its folder, is counted apart from right and wrong. At first <!-- count: movedriskfirst -->5<!-- /count --> sessions had one, and now <!-- count: movedrisknow -->3<!-- /count --> have. For `build-jwt`, a token with another signing method [was such a danger](EVALS-AUDIT.md "A token with another signing method is wrong in") and makes a change wrong now. For `build-picocolors`, control characters in an address without colors are no longer looked at as a danger.

The old verdict of each session is in [a list](../sessions/readings/replaced/agent-sessions-verdicts.tsv). A test counts both tables from this list and from the published sessions ([`movedVerdicts`](moved_test.go)).

## 2026-12-26: `yek` had lost nothing

We had said that a folder packed by `yek` keeps 4,816 of 4,819 facts, and that "information is missing". That was wrong, and the fault was ours. `yek` had kept all [4,819](../results/yek-packer.json "comparisons[arm=yek,against=cat-files].facts_kept"). Now its verdict is that the text is shorter in most examples and that quality held.

The facts of this test are the names of the files and the longer lines. The plain files come with the mark `==> urls.py-tpl <==` above each file, and `yek` writes `>>>> urls.py-tpl`. Our pattern did not know a name that ends in `.py-tpl`. For [three short names](../results/evidence/yek-packer/conf-project_template-project_name.yek.txt), `asgi.py-tpl`, `urls.py-tpl` and `wsgi.py-tpl`, it took the end mark `<==` for a part of the name. `yek` does not write this mark, so we counted three names as lost that stand in its text.

[The pattern](../cases/yek-packer/case.toml) knows such names now, in all 27 folders, and we ran every side again on 24 December. The outputs and their lengths are the same, and so is the number of facts. The advice stays, for another reason: `yek` is still [off](../results/best.json "choices[test=yek-packer].state"), because [whole jobs became dearer with it](FINDINGS.md#whole-jobs-of-an-agent).

| Where the wrong words stood | Old | New |
|---|---|---|
| [The page of the test](../results/yek-packer.md) and its [data](../results/yek-packer.json) | 4,816 of 4,819, information is missing, for both comparisons | 4,819 of 4,819, quality held |
| [The tables of the front page](../README.md) and [the list of all results](../results/index.json) | the same | the same |
| [The chart of all results](results-all.svg) | two marks for a loss | two marks for a saving |
| [The list of what to call](../results/best.json) | no-quality, "something is lost" | [loses-in-whole-jobs](../results/best.json "choices[test=yek-packer].reason") |
| [The findings](FINDINGS.md) | two of seven tools lost nothing, and 4,816 facts are still there | three of seven, and all facts |
| [The functions](FUNCTIONS.md), two sentences | `yek` drops text and loses information | it loses nothing |
| [The verdicts that moved](CHANGES.md#which-verdicts-moved) | a row for `yek` | no row, because the verdict is the first one again |
| The site: the page of `yek`, its example and the results | information is missing, "only 3 file headers differ" | nothing is lost |

Setsuzoku copies our list of what to call. The site shows the table of its next version, which has the new reason. The version that you can install, 0.1.0, still has the old one. `yek` is off in both.

## 2026-12-24: sums of percentages

Some measures are a share in percent, such as the overused words that are left in a text. Our tables showed the sum of these shares over all jobs. So the table of all results on the front page said 56.3803 for texts that Claude rewrote without a skill. That is the sum of [12](../results/skill-unslop.json "comparisons[arm=unslop,against=no-skill].metrics.overused words left in percent.independent") texts, and nobody can read it as a percentage. The average is 4.7%.

A sum of 12 texts is 12 times their average, and the two sides of a comparison always hold the same jobs. So each change between two sides stays as it was, and so does each range and each verdict. Now the pages show the average of the jobs ([`amount`](../internal/report/format.go), test [`TestAShareIsTheAverageOfTheJobsAndNotTheirSum`](../internal/report/report_test.go)). We found it when both programs counted invented results of the next skills, and some of these sums were above 1,000%.

| Overused words left | Old, the sum of 12 texts | New, the average |
|---|---|---|
| Without a skill | [56.3803](../results/skill-unslop.json "standings[arm=no-skill].scores.overused words left in percent.total") | [4.7%](../results/skill-unslop.json "standings[arm=no-skill].scores.overused words left in percent.mean") |
| With `unslop` | [58.3749](../results/skill-unslop.json "standings[arm=unslop].scores.overused words left in percent.total") | [4.9%](../results/skill-unslop.json "standings[arm=unslop].scores.overused words left in percent.mean") |
| With one plain sentence | [34.704](../results/skill-unslop.json "standings[arm=plain-sentence].scores.overused words left in percent.total") | [2.9%](../results/skill-unslop.json "standings[arm=plain-sentence].scores.overused words left in percent.mean") |

## 2026-12-24: the shares of the price of a job

We had said that an agent pays 39% of the price of a usual job for what it reads, and that all shorter ways to call a command can save 2.2% of it at most. Of the price that we publish, these are 26% and 1.4%.

[The published price](TOKENS-AND-PRICE.md#no-gift-from-another-session) counts as if each session had stored its beginning itself. The two programs that divide a price into its parts had taken the other amount, in which the beginning is a gift of an earlier session. So the beginning looked too small, and every other part too large. We found it when we counted what the beginning costs, for a new tool.

The old numbers are right for a session that starts within an hour after another one with the same beginning. They stand in brackets now, for [all five recordings](TOKENS-AND-PRICE.md#where-the-price-of-a-job-goes) and for [the shorter ways](FUNCTIONS.md#what-a-whole-job-can-save-at-most). No result, no verdict and no price of a session had used these shares.

| In usual jobs | Old | New |
|---|---|---|
| What the agent reads | [39.4%](whole-jobs.json "[test=agent-sessions].with_gift.parts.read_pct") | [26.1%](whole-jobs.json "[test=agent-sessions].parts.read_pct") |
| What the model writes | [25.5%](whole-jobs.json "[test=agent-sessions].with_gift.parts.written_pct") | [16.8%](whole-jobs.json "[test=agent-sessions].parts.written_pct") |
| The beginning | [23.3%](whole-jobs.json "[test=agent-sessions].with_gift.parts.beginning_pct") | [49.3%](whole-jobs.json "[test=agent-sessions].parts.beginning_pct") |
| Reasoning | [11.7%](whole-jobs.json "[test=agent-sessions].with_gift.parts.reasoning_pct") | [7.7%](whole-jobs.json "[test=agent-sessions].parts.reasoning_pct") |
| The most that all shorter ways save | [2.2%](whole-jobs.json "[test=agent-sessions].with_gift.most_pct") | [1.4%](whole-jobs.json "[test=agent-sessions].most_pct") |
| Projects that a test of them would need | 90 | <!-- count: needed -->221<!-- /count --> |

Now [`TestThePartsOfAPriceAddUpToIt`](price_parts_test.go) adds up the parts of both prices, and [`TestTheCountOfTheCommandsIsOfThePublishedSessions`](ceiling_test.go) compares the price of every counted session with the published one.

## 2026-12-24: what we had said about the outline of ast-grep

[The page about the results](FINDINGS.md#whole-jobs-of-an-agent) had said that this outline makes a file much shorter "and the job no cheaper". A reader had to think that the agent had worked with outlines. It had looked at one in [21](../results/work-ast-grep-repo.json "arms[name=ast-grep-outline].tool_runs.used") of 130 sessions, although its instruction asked for it. We counted this only after the result was published, and [our method](METHOD.md#which-test-stands-in-front) had promised the count beside each result.

No number was wrong, and the verdict stays: with the instruction, no saving is proven. The sentence was wrong, because it spoke about the outline. Now the page says what the test shows, and every program that an agent has to call has this count ([what it means](LIMITS.md#the-agent-may-leave-the-tool-unused)).

## 2026-12-24: the price of one session that was stopped

One of the 864 sessions of [the recording with `rtk`, `caveman` and `ponytail`](../results/agent-sessions.md) cost more than we had said. It is round 3 of the job `fix-argparse` with `ponytail`, and it was stopped at our [limit of 15 minutes](../sessions/plan.toml "session_timeout = \"15m\""). We had published $0.1484, and it is [$0.2029](../cases/agent-sessions/recording.json "sessions[task=fix-argparse,arm=ponytail,run=3].list_price_alone_usd").

The cache has [two prices for storing a text](TOKENS-AND-PRICE.md#the-prices), one for five minutes and one for an hour. Claude Code reports the tokens of an answer when it begins and again when it ends, and only the first report says which of the two it was. Our program kept the last report, and where it named no time, the program took five minutes. That does no harm when a session ends by itself, because Claude Code then lists all its tokens with their kind. A session that is stopped has no such list. So the 22,311 tokens that it had stored, and 14,017 that [another session had stored for it](TOKENS-AND-PRICE.md#no-gift-from-another-session), got the lower price:

```calc
(22311 + 14017) * (4 - 2.50) / 1000000 = 0.0545
0.1484 + 0.0545 = 0.2029
```

We had not noticed it, because we compare our price with the one that Claude Code names at the end, and this session has none. Now the program keeps the kind from the first report, and it publishes a session only when it read and stored the same tokens as its requests, each kind by itself ([`sameAsRequests`](../internal/session/modeltime.go), test [`TestAStoppedSessionTakesItsTokensAndItsPriceFromTheStream`](../internal/session/modeltime_test.go)). [`TestEverySessionReadAndStoredWhatItsRequestsDidForOneHour`](tables_test.go) checks that in all published recordings. No other price was wrong.

| The price of a job with `ponytail`, against | Old | New |
|---|---|---|
| no tool | -1.4% (-4.9% to +1.6%), not proven | [-1.2%](../results/agent-sessions.json "comparisons[arm=ponytail,against=no-tool].metrics.cost in dollars.geomean_change_pct") (-4.6% to +2.3%), not proven |
| an add-on that does nothing | -4.4% (-8.2% to -1.1%), not proven | [-4.2%](../results/agent-sessions.json "comparisons[arm=ponytail,against=does-nothing].metrics.cost in dollars.geomean_change_pct") (-7.9% to -0.6%), not proven |
| one sentence in its place | +10.4% (+7.6% to +13.9%), proven | [+10.6%](../results/agent-sessions.json "comparisons[arm=ponytail,against=one-sentence].metrics.cost in dollars.geomean_change_pct") (+7.8% to +14.8%), proven |

## 2026-12-24: a number in the wrong column of the front page

The first table of the front page has a column "Cost". In the row of [`unslop`](../results/skill-unslop.md) it showed -5.4%, and that is not a price. It is the change in the share of [overused words](../sessions/skills/unslop/README.md#how-a-text-is-judged). The price of a job rose by [+5.7%](../results/skill-unslop.json "comparisons[arm=unslop,against=no-skill].metrics.cost in dollars.geomean_change_pct"), and that is proven. So a reader saw a saving where we had proven a loss. [The page about the results](FINDINGS.md) and the page of the test had the right numbers.

The program put the answer to the main question of a test into this column. The main question of this one test is about words. In all others it is the price, so no other row was wrong. Now the column takes the price in every row, and the last column says what the test asked about. [`TestTheColumnCostHoldsThePriceWhateverTheTestAskedAbout`](../internal/report/minute_test.go) fails when the column shows another measure.

[The second program](../recount/README.md), which computes our numbers again, had called -5.4% right. We had written this table into both programs in one change, so the same mistake stood in both. We found it when we read the page like a stranger. Now the second program compares the price, the reasoning and the time of each row with the result file, whose numbers it computes again. [`TestTheColumnCostHoldsThePriceOfAWholeJob`](../recount/internal/audit/audit_test.go) holds it to that.

| Row | Column | Old | New |
|---|---|---|---|
| unslop vs no-skill | Cost | -5.4% (-54.2% to +27.6%) | +5.7% (+3.8% to +7.8%) |

## 2026-12-24: three probabilities in the list of what to call

Three probabilities in [`results/best.json`](../results/best.json) were 0.0001 too high. The list corrected 35 questions together at that time, the strongest proof first. 18 of them were left when the turn came to two proofs of 2/128 each:

```calc
18 * 2 / 128 = 0.28125
```

That is exactly in the middle between two numbers with four decimals. [Our rule](EXACT-RULES.md#two-kinds-of-cases) takes the even digit there, and the program behind the list had rounded up. The third probability is that of a weaker proof, and [a weaker proof never gets a smaller number](EXACT-RULES.md#which-questions-holm-corrects-together). [The second program](../recount/README.md) found the mistake, and our own tests had not. Now [`TestAProbabilityExactlyInTheMiddleGetsTheEvenDigit`](../internal/choice/choice_test.go) fails when it comes back.

| Case | Side | Old | New | Today, with more questions |
|---|---|---|---|---|
| [html-to-markdown](../results/html-to-markdown.md) | html2markdown | 0.2813 | 0.2812 | [0.3125](../results/best.json "choices[test=html-to-markdown,side=html2markdown].corrected_p") |
| [html-to-markdown](../results/html-to-markdown.md) | strip-tags | 0.2813 | 0.2812 | [0.3125](../results/best.json "plain[test=html-to-markdown,side=strip-tags].corrected_p") |
| [difftastic-diff](../results/difftastic-diff.md) | difft-inline | 0.2813 | 0.2812 | [0.3125](../results/best.json "choices[test=difftastic-diff,side=difft-inline].corrected_p") |

## 2026-12-24: four marks in the chart of the front page

The chart ended at +20% and drew every larger change at that edge. So four marks stood at the wrong place, and longer bars were cut there. The numbers printed beside the marks were right, and no table came from the chart. Now the axis reaches as far as the data, and [`TestNoMarkOfAChartStandsAtAWrongPlace`](../internal/report/minute_test.go) fails when a mark stands elsewhere. The chart is [on a page of its own](CHART.md) now.

| Case | Comparison | Drawn at | The change |
|---|---|---|---|
| [difftastic-diff](../results/difftastic-diff.md) | difft-default vs git-diff | +20% | [+27.0%](../results/difftastic-diff.json "comparisons[arm=difft-default,against=git-diff].metrics.tokens.geomean_change_pct") |
| [difftastic-diff](../results/difftastic-diff.md) | difft-inline vs git-diff-u0 | +20% | [+52.3%](../results/difftastic-diff.json "comparisons[arm=difft-inline,against=git-diff-u0].metrics.tokens.geomean_change_pct") |
| [html-to-markdown](../results/html-to-markdown.md) | html2markdown vs strip-tags | +20% | [+84.1%](../results/html-to-markdown.json "comparisons[arm=html2markdown,against=strip-tags].metrics.tokens.geomean_change_pct") |
| [toon-json](../results/toon-json.md) | yaml vs jq-compact | +20% | [+34.9%](../results/toon-json.json "comparisons[arm=yaml,against=jq-compact].metrics.tokens.geomean_change_pct") |

## 2026-12-24: the smallest change that a test could have seen

Each result page names the smallest real change that a test like this one proves in 80 of 100 repeats (`visible_pct`). [The rule](EXACT-RULES.md#the-smallest-change-that-a-test-could-have-seen) ignored that a case asks several questions at once, which makes each proof harder, so 18 of the 29 published numbers promised too much. No verdict changed, because this number decides none.

| Case | Comparison | Questions asked at once | Old | New |
|---|---|---|---|---|
| [calibration](../results/calibration.md) | jq-compact vs raw | 3 | -17.7% | -21.9% |
| [calibration](../results/calibration.md) | cut-400 vs raw | 3 | -70.4% | -80.5% |
| [difftastic-diff](../results/difftastic-diff.md) | difft-inline vs git-diff-u0 | 3 | -17.1% | -17.4% |
| [difftastic-diff](../results/difftastic-diff.md) | difft-default vs git-diff | 3 | -15.1% | -16.7% |
| [esbuild-minify](../results/esbuild-minify.md) | minify vs raw | 3 | -35.9% | -36.8% |
| [esbuild-minify](../results/esbuild-minify.md) | minify-whitespace vs raw | 3 | -33.4% | -35.4% |
| [rtk-commands](../results/rtk-commands.md) | rtk vs raw | 3 | -35.8% | -42.1% |
| [rtk-commands](../results/rtk-commands.md) | expert-flags vs raw | 3 | -19.4% | -23.3% |
| [rtk-commands](../results/rtk-commands.md) | rtk vs expert-flags | 3 | -37.0% | -43.4% |
| [rtk-scale](../results/rtk-scale.md) | rtk vs raw | 3 | -82.3% | -91.9% |
| [rtk-scale](../results/rtk-scale.md) | expert-flags vs raw | 3 | -23.9% | -32.7% |
| [rtk-scale](../results/rtk-scale.md) | rtk vs expert-flags | 3 | -83.5% | -92.7% |
| [toon-json](../results/toon-json.md) | toon vs raw | 5 | -37.7% | -50.2% |
| [toon-json](../results/toon-json.md) | toon vs jq-compact | 5 | -41.3% | -41.5% |
| [toon-json](../results/toon-json.md) | jq-compact vs raw | 5 | -19.9% | -23.2% |
| [toon-json](../results/toon-json.md) | yaml vs raw | 5 | -33.1% | -33.6% |
| [yek-packer](../results/yek-packer.md) | yek vs cat-files | 2 | -1.7% | -2.0% |
| [yek-packer](../results/yek-packer.md) | yek vs cat-squeeze | 2 | -1.7% | -2.0% |
