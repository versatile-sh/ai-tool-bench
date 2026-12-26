# Our sources, and what in them speaks against us

We opened every source on this page and read the passage that we use, all of them on 2026-12-24. A source shows that somebody else gives the same reason for a rule; whether our program follows the rule, only [its tests](STATISTICS.md#which-function-computes-what) can show. For each one stands here what we take from it and what speaks against our use of it.

**On this page:** [statistics](#statistics) · [judging answers](#judging-answers) · [Claude: tokens, cache, price, time](#claude-tokens-cache-price-and-time) · [the computer](#the-computer) · [code and guides of the tools](#code-and-guides-of-the-tools) · [data of other people](#data-of-other-people) · [what we could not open](#what-we-could-not-open)

We use methods of others, and no result of another test of AI tools. The projects, tools and texts that our tests download are not listed here: each stands with its exact version and its checksum [in the file of its test](../cases). Every source that another page names [stands here too](sources_test.go).

## Statistics

**[Demšar, 2006: Statistical Comparisons of Classifiers over Multiple Data Sets](https://www.jmlr.org/papers/volume7/demsar06a/demsar06a.pdf "read 2026-12-24")**
- **We take:** the sign test is "applicable to any data (as long as the observations, i.e. the data sets, are independent)". It decides [the direction](STATISTICS.md#the-sign-test-is-the-direction-luck).
- **Against us:** he calls it "too weak to be generally useful" and prefers signed ranks. He also splits equal values between both sides ("we should not discount them but split them evenly"), and we leave them out.

**[NIST: Sign Test](https://www.itl.nist.gov/div898/software/dataplot/refman1/auxillar/signtest.htm "read 2026-12-24")**, a manual of the American office for standards
- **We take:** equal values are left out ("Ties are excluded from the analysis"), and the test "can be applied when distributional assumptions are suspect".
- **Against us:** "it is not as powerful as the t-test when the distributional assumptions are in fact valid". So it misses more real differences when the values have an even shape.

**[Wilcoxon, 1945: Individual Comparisons by Ranking Methods](https://sci2s.ugr.es/keel/pdf/algorithm/articulo/wilcoxon1945.pdf "read 2026-12-24")**
- **We take:** the test with [signed ranks](STATISTICS.md#signed-ranks-a-second-look-that-can-only-take-away), and the line between two cases: values that are "unpaired", and "paired comparisons leading to a series of differences".
- **Against us:** he offers it for "a rapid approximate idea of the significance", and not as the last word.

**SciPy, the manual of the program: [wilcoxon](https://docs.scipy.org/doc/scipy/reference/generated/scipy.stats.wilcoxon.html "read 2026-12-24") and [mannwhitneyu](https://docs.scipy.org/doc/scipy/reference/generated/scipy.stats.mannwhitneyu.html "read 2026-12-24")**
- **We take:** Mann-Whitney "is for independent samples. For related / paired samples, consider scipy.stats.wilcoxon". That is [why we do not use it for pairs](STATISTICS.md#why-we-do-not-use-mann-whitney-for-pairs).
- **Against us:** the test of Wilcoxon asks "whether the distribution of the differences x - y is symmetric about zero". Ours lean to one side, so we let it only take a proof away.

**[Fagerland, Lydersen and Laake, 2013: The McNemar test for binary matched-pairs data](https://doi.org/10.1186/1471-2288-13-91 "read 2026-12-24")**
- **We take:** the exact test of McNemar "is guaranteed to have type I error rates not exceeding the nominal level". In plain words: it does not call luck a proof more often than it promises. It decides [better or worse](STATISTICS.md#right-or-wrong-in-pairs).
- **Against us:** the paper advises against this very test. It is "highly conservative" and has "poor power", which means that it misses real differences.

**[Tango, 1998: Equivalence test and confidence interval for the difference in proportions for the paired-sample design](https://pubmed.ncbi.nlm.nih.gov/9595618/ "read 2026-12-24")**
- **We take:** the range of the difference between two sides, when each job is right or wrong.
- **Against us:** we could read only the summary. The formula is compared with [the numbers of another program](../internal/stats/pairs_test.go "TestTestsOfPairsMatchOtherPrograms"), and not with the paper.

**Newcombe, 1998, two papers: [one share](https://pubmed.ncbi.nlm.nih.gov/9595616/ "read 2026-12-24") and [the difference of two shares](https://pubmed.ncbi.nlm.nih.gov/9595617/ "read 2026-12-24")**
- **We take:** the interval of Wilson for one share ("the simpler score methods are recommended for use"), and the way to join two of them, which "also performs well".
- **Against us:** again only the summaries. And they are made for two groups without partners. We use them where a table has only a total for each side.

**[Hesterberg, 2014: What Teachers Should Know about the Bootstrap](https://arxiv.org/abs/1411.5279 "read 2026-12-24")**
- **We take:** "the bootstrap t does extremely well, even for very small samples", while the simple way "badly under-covers". That is [our interval](STATISTICS.md#the-interval-how-unsure-is-the-size).
- **Against us:** "Bootstrapping does not overcome the weakness of small samples as a basis for inference. Indeed, for the very smallest samples, you may not want to bootstrap". Our tests have small samples. That is why we [counted ourselves](INTERVALS.md) how often the range holds the truth.

**[Miller, 2024: Adding Error Bars to Evals](https://arxiv.org/abs/2411.00640 "read 2026-12-24")**
- **We take:** compare each question with itself: "We therefore recommend using the paired version of the standard error estimate wherever practicable".
- **Against us:** he thinks of questions "drawn from an unseen super-population". Ours were chosen. He also works at Anthropic, the maker of the agent that we test.

**[Hoefler and Belli, 2015: Scientific Benchmarking of Parallel Computing Systems](https://htor.inf.ethz.ch/publications/img/hoefler-scientific-benchmarking.pdf "read 2026-12-24")**
- **We take:** a warning: "the geometric mean has no simple interpretation and should thus be used with greatest care". So the total always stands beside our [typical change](STATISTICS.md#how-large-is-the-change).
- **Against us:** they allow it only when the values behind the ratios are not known. Ours are known, and we use it all the same, because otherwise one huge text would decide.

**[Manual of R: p.adjust](https://stat.ethz.ch/R-manual/R-devel/library/stats/html/p.adjust.html "read 2026-12-24")**
- **We take:** the way of Holm is "valid under arbitrary assumptions", and nothing speaks for the simpler one of Bonferroni. We use it for [several questions](STATISTICS.md#several-questions-the-correction-of-holm).
- **Against us:** it corrects only the questions that we give it. We chose to correct inside one test, and not over all tests together.

**[Benjamini and Hochberg, 1995: Controlling the False Discovery Rate](https://www.math.tau.ac.il/~ybenja/MyPapers/benjamini_hochberg1995.pdf "read 2026-12-24")**
- **We take:** the question how many of our findings may be false: "the expected proportion of falsely rejected hypotheses". It gives the number of savings that we expect to be false: at most about <!-- count: false -->2.6<!-- /count --> of <!-- count: savings -->60<!-- /count -->.
- **Against us:** the proof is "for independent test statistics". Several of our comparisons share the same texts.

**Two offices for medicines about conditions that must all hold: [Europe, 2002](https://www.ema.europa.eu/en/documents/scientific-guideline/points-consider-multiplicity-issues-clinical-trials_en.pdf "read 2026-12-24") and [United States, 2022](https://www.fda.gov/media/162416/download "read 2026-12-24")**
- **We take:** when every condition must hold, none needs a stricter limit: "Statistical significance is needed for all primary variables. Therefore, no formal adjustment is necessary". A saving of ours needs the sign test and the interval, both.
- **Against us:** the same text says that this misses more real effects, and that a test must be larger for it. Ours are small.

**[FDA, 2016: Non-Inferiority Clinical Trials to Establish Effectiveness](https://www.fda.gov/media/78504/download "read 2026-12-24")**
- **We take:** the limit for "not worse" is "specified in advance", and the whole interval is compared with it. That is our word ["held"](STATISTICS.md#right-or-wrong-in-pairs).
- **Against us:** it also wants the size of the limit "justified in advance". Our 10 points are a choice with a reason in one sentence, and not the result of a study.

**[Altman and Bland, 1995: Absence of evidence is not evidence of absence](https://doi.org/10.1136/bmj.311.7003.485 "read 2026-12-24")**
- **We take:** the title. "Not proven" never means "no difference".
- **Against us:** nothing in it. But we could read only the title and the summary.

**[Johari, Pekelis and Walsh, 2015: Always Valid Inference](https://arxiv.org/abs/1512.04922 "read 2026-12-24")**
- **We take:** a p-value is "wholly unreliable" when somebody looks again and again and stops when it looks good. So [we look twice](STATISTICS.md#the-size-and-when-we-may-look), and each look has half of the limit.
- **Against us:** the paper has a method that allows a look at any moment. We do not use it, because two looks are easier to explain and to check.

**[Dutz and Zhang, 2025: Limitations of Randomization Tests in Finite Samples](https://arxiv.org/abs/2512.07099 "read 2026-12-24")**
- **We take:** tests with random signs "require symmetry and need not control finite-sample size for non-symmetric mean-zero distributions". Our own [trial](INTERVALS.md "Random signs break it in 32 of the 52 rows") found the same, so they decide nothing here.
- **Against us:** we still use random signs for the word [solid](STATISTICS.md#what-each-word-of-a-verdict-means).

**[Cochrane Handbook, chapter 11: Undertaking network meta-analyses](https://training.cochrane.org/handbook/current/chapter-11 "read 2026-12-24")**
- **We take:** when two trials differ in what changes the effect, "it would not be appropriate to make an indirect comparison". So we [never rank tools](METHOD.md#what-is-compared-with-what) that did different jobs.
- **Against us:** the chapter also shows how to do it when the trials are alike enough. We do not try, and you lose that answer.

## Judging answers

**[Just and others, 2014: Are Mutants a Valid Substitute for Real Faults in Software Testing?](https://homes.cs.washington.edu/~mernst/pubs/mutation-effectiveness-fse2014.pdf "read 2026-12-24")**
- **We take:** tests that find [planted mistakes](RIGHT-ANSWERS.md#mistakes-that-we-plant-in-our-own-program) also find real ones more often: "a statistically significant correlation between mutant detection and real fault detection".
- **Against us:** their mistakes were planted by a program in Java code. Ours are written by hand in Go, so we only plant what we think of.

**[Wang and others, 2023: Large Language Models are not Fair Evaluators](https://arxiv.org/abs/2305.17926 "read 2026-12-24")**
- **We take:** a ranking by a model "can be easily hacked by simply altering their order of appearance". So [our readers](RIGHT-ANSWERS.md#two-ai-models-read-every-answer) judge each answer alone and compare nothing.
- **Against us:** the paper doubts models as judges as such, and we use two of them.

**[Carlini and others, 2022: Quantifying Memorization Across Neural Language Models](https://arxiv.org/abs/2202.07646 "read 2026-12-24")**
- **We take:** models "have been shown to memorize parts of their training data". So we [change the fact](RIGHT-ANSWERS.md#when-the-agent-answers-in-words) that a question asks for.
- **Against us:** our jobs are public. A later model can memorize them too, with the changed fact.

**[Chen, Zaharia and Zou, 2023: How is ChatGPT's behavior changing over time?](https://arxiv.org/abs/2307.09009 "read 2026-12-24")**
- **We take:** "when and how these models are updated over time is opaque". So all sides of a round start together.
- **Against us:** they studied models of another company. Whether the model that we use changes without a word, we do not know.

**[Needham and others, 2025: Large Language Models Often Know When They Are Being Evaluated](https://arxiv.org/abs/2505.23836 "read 2026-12-24")**
- **We take:** "If AI models can detect when they are being evaluated, the effectiveness of evaluations might be compromised".
- **Against us:** all of it. It is [a weakness](LIMITS.md#the-agent-can-notice-that-it-is-tested) that we did not solve.

## Claude: tokens, cache, price and time

These pages describe a product, and its maker writes them. Nobody outside can check most of it, and a page can change without a word. So we quote only what we need and compare it with what our own sessions show.

**Price: [the price list](https://platform.claude.com/docs/en/about-claude/pricing "read 2026-12-24") and [the price of reasoning](https://platform.claude.com/docs/en/build-with-claude/thinking/pricing "read 2026-12-24")**
- **We take:** the dollars for each kind of token, and that "Thinking has no separate price".
- **Against us:** we record with a subscription. Nobody paid [these amounts](TOKENS-AND-PRICE.md#with-a-subscription-or-with-an-api-key).

**Cache: [in Claude Code](https://code.claude.com/docs/en/prompt-caching "read 2026-12-24") and [in the service behind it](https://platform.claude.com/docs/en/build-with-claude/prompt-caching "read 2026-12-24")**
- **We take:** "The match is exact, so a change anywhere in the prefix recomputes everything after it", and that a subscription keeps the text for one hour.
- **Against us:** another version can store at other places. Then every price here changes, and the tool is not the reason.

**[The models of Claude Code](https://code.claude.com/docs/en/model-config "read 2026-12-24")**
- **We take:** that a second, small model can do work in the background.
- **Against us:** the page does not say which work that is, or when. We count what every model reports, so a small one would show up in the record.

**[Signing in to Claude Code](https://code.claude.com/docs/en/authentication "read 2026-12-24")**
- **We take:** a token for a recording "requires a Pro, Max, Ultra, Team, or Enterprise plan". A key in the variable `ANTHROPIC_API_KEY` comes before such a token, so the recorder hands over [only one of the two](../internal/session/record_test.go "func TestTheLicenceIsTheDefaultAndTheKeyNeedsItsFlag").
- **Against us:** the page offers the token for "CI pipelines, scripts, or other environments where interactive browser login isn't available", and says nothing about a benchmark. Nor does it say how to take a token back, and it is good for a year.

**[The rules for signing in](https://code.claude.com/docs/en/legal-and-compliance "read 2026-12-24")**
- **We take:** the sign-in with a subscription "is designed to support ordinary use of Claude Code and other native Anthropic applications", and Anthropic may enforce its rules "without prior notice". [Whoever records](RECORD-IT-YOURSELF.md#step-2-sign-in-without-your-ai-agent) should know that before.
- **Against us:** we made all our recordings with such a sign-in. The page does not say whether so many sessions in a row are ordinary use.

**[Usage credits](https://support.claude.com/en/articles/12429409-manage-usage-credits-for-paid-claude-plans "read 2026-12-24")**
- **We take:** how to make sure that [a recording](RECORD-IT-YOURSELF.md#step-2-sign-in-without-your-ai-agent) charges nothing beyond the plan: "Once disabled, you'll only have access to your plan's included usage."
- **Against us:** this is a setting of the account, and our program cannot see it. It only sees that a session has used credits, and then it is too late for that session.

**[What costs tokens in Claude Code](https://code.claude.com/docs/en/costs "read 2026-12-24")**
- **We take:** "Claude Code sends your full conversation with every request". So a text at the beginning is paid for [again and again](TOKENS-AND-PRICE.md#what-is-a-saved-token-worth).
- **Against us:** we cannot see the requests themselves in a recording, only the numbers that come back.

**[The cost that Claude Code reports](https://code.claude.com/docs/en/agent-sdk/cost-tracking "read 2026-12-24")**
- **We take:** its amounts are "client-side estimates, not authoritative billing data". We compare them with ours and never publish them as a result.
- **Against us:** both amounts come from the same counted tokens. When the count is wrong, both are wrong.

**[Counting tokens](https://platform.claude.com/docs/en/build-with-claude/token-counting "read 2026-12-24") and [the old public tokenizer](https://github.com/anthropics/anthropic-tokenizer-typescript "read 2026-12-24")**
- **We take:** the official count of a text "is an estimate", and the public program for it is "no longer accurate" since Claude 3.
- **Against us:** so nobody can say how many tokens of Claude [a single text](TOKENS-AND-PRICE.md#the-tokens-of-a-single-text) has. We use a vocabulary of another maker.

**[The fields of a session](https://code.claude.com/docs/en/agent-sdk/typescript "read 2026-12-24")**
- **We take:** the names of the times that the agent reports, and that `ttft_ms` is "measured when the first complete assistant message arrives".
- **Against us:** most of these fields have no description. What they mean, we [found out by experiments](TIME.md#who-measures-what).

**Reasoning: [notes for the person](https://platform.claude.com/docs/en/build-with-claude/thinking/progress-updates/reference "read 2026-12-24")**
- **We take:** "every `thinking` block that has text is a progress update", so such a block is [no reasoning](TIME.md#why-reasoning-has-no-time-of-its-own).
- **Against us:** the same page says that a note can be empty. Then nobody can tell it from reasoning.

**[Time to first token](https://platform.claude.com/docs/en/test-and-evaluate/strengthen-guardrails/reduce-latency "read 2026-12-24")**
- **We take:** the meaning of [the words](TIME.md#words-that-are-often-mixed-up).
- **Against us:** we see only when a piece reaches our computer, and not when the model made it.

**[Tools of Claude Code: how long an output may be](https://code.claude.com/docs/en/tools-reference#output-limits "read 2026-12-24")**
- **We take:** an output stands in the talk "up to roughly 30,000 characters by default". Longer ones are [refused or cut](METHOD.md#step-5-refuse-what-cannot-be-trusted) in our tests of single texts.
- **Against us:** the same page gives roughly 10,000 for a command that fails, and other agents have other limits.

**[Glossary of Anthropic](https://platform.claude.com/docs/en/about-claude/glossary "read 2026-12-24")**
- **We take:** "Even with temperature set to 0, the results will not be fully deterministic". So a recording can be counted again and never made again with the same bytes.
- **Against us:** that also holds for ours: whoever repeats a recording gets other sessions, and perhaps another verdict.

## The computer

**[The kernel of Linux: Pressure Stall Information](https://docs.kernel.org/accounting/psi.html "read 2026-12-24")**
- **We take:** "the share of time in which at least some tasks are stalled on a given resource". By it we see that programs of others [kept a session waiting](TIME.md#why-a-busy-computer-spoils-a-time).
- **Against us:** it does not see a processor that runs slower because it is hot, or a memory that others use.

**[Reproducible Builds: definition](https://reproducible-builds.org/docs/definition/ "read 2026-12-24")**
- **We take:** the bar: "any party can recreate bit-by-bit identical copies". Our tests of single texts [reach for it](CHECK-A-NUMBER.md).
- **Against us:** we have shown it on our own computers and on those of GitHub. We know of nobody else who did it.

**[Manual of Linux: readdir](https://man7.org/linux/man-pages/man3/readdir.3.html "read 2026-12-24")**
- **We take:** the names in a folder come in an order for which "it is unlikely that the names will be sorted in any fashion". So each command runs on [two copies](METHOD.md#step-5-refuse-what-cannot-be-trusted) of the files, made in opposite orders.
- **Against us:** two orders are not all orders.

**[Navarro Leija and others, 2020: Reproducible Containers](https://par.nsf.gov/servlets/purl/10175618 "read 2026-12-24")**
- **We take:** a container alone does not make a result repeatable: "many details of the host OS and processor microarchitecture are directly visible inside the container".
- **Against us:** we use ordinary containers all the same. So our results are for Linux on x86-64 processors only.

**Programs that our pages ask you for: [jq](https://jqlang.org/ "read 2026-12-24") and [Node.js](https://nodejs.org/en "read 2026-12-24")**
- **We take:** `jq` prints one number of a stored result, and Node.js runs the checks of the jobs in JavaScript.
- **Against us:** another version can print in another form. Then compare the number, and not the spaces.

## Code and guides of the tools

**[The guide of ast-grep, "Prompt AI Agents"](https://ast-grep.github.io/guide/outline-code.html#prompt-ai-agents "read 2026-12-24")**
- **We take:** the words of the instruction that the agent gets in [our test in a repository](../results/work-ast-grep-repo.md).
- **Against us:** its last sentence says "If your agent supports skills, use the `ast-grep-outline` skill for more detailed guidance." We left this sentence out and did not test the skill. [The agent hardly used the outline](LIMITS.md#the-agent-may-leave-the-tool-unused), and with the skill it might have used it more.

**Two tools, in the versions that we installed: [caveman](https://github.com/JuliusBrussee/caveman/blob/35c0b3066f039a5e49f07faec2585270da15e37f/src/hooks/caveman-activate.js "read 2026-12-24") and [ponytail](https://github.com/DietrichGebert/ponytail/blob/4b36f09c2754e7663f93afe1ee8b79b684e59356/hooks/ponytail-activate.js "read 2026-12-24")**
- **We take:** both offer their badge only once. The one says "a marker file gates it to the first session only", the other "Nudge at most once".
- **Against us:** [our sessions](LIMITS.md#two-tools-greet-a-new-user-each-time) never have such a file, so both tools say more there than they do with a person.

## Data of other people

We take counts from them, and no sentence of a person.

**[AgentLogs](https://huggingface.co/datasets/risenlab/agentlogs "read 2026-12-24")** by RISEN Lab, version 1.0-20261008, commit `26d873c4774c19038b3bfe53acf5931bf5d5798f`, license [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/ "read 2026-12-24")
- **We take:** how long and how rough [the requests of people](HUMAN-REQUESTS.md) are.
- **Against us:** these people write to a cloud agent on a web page, about public projects. At a terminal they may write in another way.

**[Public sessions of coding agents](https://huggingface.co/datasets/nebius/SWE-rebench-leaderboard-trajectories "read 2026-12-24")**, folder `multilingual_2026_07`, commit `ed7fa382d5a6bbdd1524a0fde184f76fc88982e8`, license [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/ "read 2026-12-24")
- **We take:** which commands agents run, and how these commands end, in [8,880](../internal/usage/commands.json "sessions") sessions. This count chose 12 of the 31 everyday commands, and every pipe and every way to fail that we ask `rtk` about. The other 19 commands are [older than the count](CHANGES.md#examples-that-came-and-went).
- **Against us:** [7,215](../internal/usage/commands.json "by_agent.swelike.sessions") of these sessions, 81%, come from one agent that the makers of the data wrote themselves ("our common agent scaffold"). So the shares are mostly those of that agent, and other agents work in other ways (see the table). The sessions were also made to compare models, on only [111](../internal/usage/commands.json "issues") different issues, so the same kind of work comes again and again.

<details><summary>In how many sessions of each agent a command ran at least once</summary>

<!-- table: agents -->
| Command | All | Claude Code | Codex | Cursor | The agent of the makers |
|---|---|---|---|---|---|
| `grep` | 92% | 77% | 97% | 3% | 99% |
| `git diff` | 91% | 65% | 100% | 19% | 98% |
| `sed -n` | 82% | 35% | 100% | 1% | 90% |
| `ls` | 81% | 88% | 37% | 13% | 90% |
| `find` | 76% | 28% | 95% | 9% | 84% |
| `cat` | 75% | 43% | 20% | 3% | 87% |
| `git status` | 63% | 44% | 100% | 13% | 65% |
| `head` | 32% | 26% | 3% | 1% | 37% |
| `git log` | 31% | 22% | 26% | 25% | 32% |
| `wc` | 27% | 25% | 4% | 3% | 30% |
| `rg` | 17% | 1% | 100% | 4% | 13% |
| `tail` | 17% | 28% | 9% | 3% | 17% |
| `git show` | 16% | 12% | 14% | 12% | 17% |
| `awk` | 5% | 3% | 1% | 0% | 6% |
| `git branch` | 4% | 3% | 6% | 4% | 4% |
| `diff` | 4% | 7% | 2% | 0% | 4% |
| `nl` | 3% | 0% | 27% | 0% | 2% |
| `git tag` | 2% | 2% | 3% | 3% | 2% |
| `git blame` | 2% | 0% | 8% | 0% | 2% |
<!-- /table -->

With the sessions of Claude Code alone, the limit of 1 in 100 would have chosen the same kinds without `nl` and `git blame`. Cursor searches and reads with tools of its own, so a tool that shortens the output of commands has little to do there. Two kinds are common and not in our tests: `rg`, which our container does not have, and `git tag`, because our copy of the project has no tags.

</details>

```sh
go run ./cmd/evals commands # long: it downloads 185 MB once and then counts for some minutes
```

## What we could not open

Their pages refused us, or show only the title. So no sentence here rests on them, and we know their methods from the sources above:

- Mann and Whitney, 1947: On a Test of Whether one of Two Random Variables is Stochastically Larger than the Other.
- McNemar, 1947: Note on the Sampling Error of the Difference between Correlated Proportions or Percentages.
- Holm, 1979: A Simple Sequentially Rejective Multiple Test Procedure.

A source that you cannot find, or that says something else than we claim, is a mistake of ours. [Tell us](https://github.com/versatile-sh/ai-tool-bench/issues).
