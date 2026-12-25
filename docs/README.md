# Why you can trust these results, and where you should not

Each page answers one question, begins with the answer, and puts the proof beside the sentence that needs it. Begin with the job that we follow from its request to its verdict. If you have only a minute, read what the results do not say.

| Your question | The page |
|---|---|
| What happens between a request and a verdict? | [From a request to a verdict](FROM-REQUEST-TO-VERDICT.md) |
| How do you know that an answer is right? | [Right answers](RIGHT-ANSWERS.md) |
| How do you tell a real difference from luck? | [Statistics](STATISTICS.md) |
| What does "time" mean here, and who measures it? | [Time](TIME.md) |
| What does a session cost, and what does the cache change? | [Tokens and price](TOKENS-AND-PRICE.md) |
| Do your requests sound like those of people? | [How people ask](HUMAN-REQUESTS.md) |
| **What do the results not say?** | [**The limits**](LIMITS.md) |
| Can I check a number myself? | [From a number to its raw record](CHECK-A-NUMBER.md) |
| Which rules did you change after you had seen a result? | [Every change, with what we knew then](CHANGES.md) |
| Where do your rules come from, and who disagrees with them? | [The sources](SOURCES.md) |
| What does a word mean? | [The words](WORDS.md) |

**For more detail:** [the method for single texts](METHOD.md), step by step · [the exact rules](EXACT-RULES.md), for somebody who counts again · [how good our ranges are](INTERVALS.md), counted · [one number for each tool](WEIGHTS.md) and its weights · [a test for each function of a tool](FUNCTIONS.md) · [an audit of our requests, answers and checks](EVALS-AUDIT.md) · [published numbers that were wrong](CORRECTIONS.md).

**What came out so far:** [one row for each test](../README.md#results), [the findings](FINDINGS.md), [every comparison in one chart](CHART.md) and [all results](../results).

**To take part:** [let your coding agent do it](../AGENTS.md) · [test a tool that changes a text](ADD-A-CASE.md) · [test a skill, a plugin or a prompt](TEST-A-SKILL.md) · [add a job](ADD-A-JOB.md) · [write its requests and checks](REQUESTS-AND-CHECKS.md) · [record it yourself](RECORD-IT-YOURSELF.md).

## How we prove a sentence

| The sentence is about | Beside it stands | Example |
|---|---|---|
| A result of ours | A link to the stored number | The typical change of a command through rtk is [-26.6%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct") |
| Our program | The function that does it, and the test that fails when it stops | [`SignTest`](../internal/stats/significance.go), [`TestStatisticsMatchSciPy`](../internal/stats/stats_test.go) |
| A fact from outside | The first source of it, and the day on which we read it | ["The match is exact"](https://code.claude.com/docs/en/prompt-caching "read 2026-12-24") |
| A choice of ours | "We chose", the reason, and what speaks against it | [How we look for a busy computer](TIME.md#why-a-busy-computer-spoils-a-time) |

**A program checks this in every test run.** Every link must lead somewhere ([`TestEveryLinkInsideTheRepositoryLeadsSomewhere`](links_test.go)). Every number with a link must be the stored one, and every address outside needs its day ([`TestEveryStatementOfAPageHasItsProof`](proof_test.go)). Every calculation is computed again ([`TestEveryCalculationIsRight`](calc_test.go)), and every short command is run ([`TestEveryQuotedCommandRuns`](commands_test.go)). A command that is too long for that must at least exist, with every flag that the page gives it ([`TestEveryCommandOfOursThatAPageNamesExists`](guides_test.go)).

**What the program cannot check:** whether a source really says what we take from it, and whether a sentence without a link should have one. For that, somebody has to read. If you find such a sentence, [tell us](https://github.com/versatile-sh/ai-tool-bench/issues).
