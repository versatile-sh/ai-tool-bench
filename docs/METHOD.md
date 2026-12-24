# The method

Each step below answers three questions: what is done, why, and what it does not prove. Every measured number quoted here comes from our own tests, in [`results/`](../results/). "Source" names somebody else who gives the same reason for a rule. No result of other people is used.

## What "deterministic" means here

Same inputs, same bytes out. Every command runs in one pinned Linux x86-64 container, and the inputs are downloaded without any git setting of the computer, because a personal setting once changed a result here. The check was repeated with files copied to another file system and created in another order, and with one processor instead of many. It is possible because **no AI model runs during a measurement**. A model gives a different answer each time, so a benchmark that calls one can be repeated but not checked exactly.

The price of this choice is that the benchmark does not run agents by itself. Where a model is needed, its work is recorded once, published, and measured from the recording.

One number is different: time. It changes from machine to machine, so it is recorded once, and only its arithmetic is checked again.

**Source.** Anthropic about its own models: "Even with temperature set to 0, the results will not be fully deterministic, and identical inputs might produce different outputs across API calls." ([Claude glossary](https://platform.claude.com/docs/en/about-claude/glossary)) The usual cause is that the load of the server changes ([Thinking Machines](https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/)).

## Quality comes first

A shorter text is worth nothing when the job then fails. So every page starts with quality and shows the saving after it, and a saving is called good only when quality **held**: a loss of 10 points or more is excluded, or, where everything was counted, nothing is missing. "Not measured" and "not proven" are written next to the saving and never left out.

Each board checks quality in its own way:

| Board | What counts as quality | How it is checked | What the check cannot see |
|---|---|---|---|
| **Command output** | The information of the original is still visible, and the exit code is the same | A program takes every fact of the original output, such as file names, line numbers, commit ids or names of failing tests, and looks for it in the shorter one | Whether an agent needed the missing fact, noticed the gap or asked for the full text |
| **Reply style** | The reply keeps the facts that it needs | A program looks for patterns that were fixed before the replies were recorded. Without them, the page says "not measured" | Tone, clarity, and a right answer in words that the patterns do not expect |
| **Whole jobs** | The finished work passes checks that the agent never sees | A program runs the finished code, or compares the answer with facts from the code | What the checks do not try |
| **Code reading, change review, web pages, packed folders** | The names, changed lines, links or lines of the original are still visible | A program looks for each one | Whether the reader could work from the shorter form. Each case lists what is not checked |
| **Data format** | The values are still visible | A program looks for each value | Whether a model reads the format equally well |
| **Waiting time** | The exit code is the same | A clock inside the container | Everything else; the information is checked in the case with the same commands |
| **Calibration** | The known answer comes out | See step 9 | It tests the instrument, not a product |

**Source.** The guide of the FDA for tests that must show "not worse": "the margin against which the confidence interval is to be judged should be justified in advance" ([FDA](https://www.fda.gov/media/78504/download)). That is why the limit of 10 points is fixed for all cases. The guide also asks for a reason for its size. Ours is a judgement and not a proof: one job in ten is a loss that most teams would notice.

## Whole jobs, or one piece at a time

Two kinds of test stand behind these boards, and they must not be confused.

- **Whole jobs.** An agent finishes a piece of work and tests judge the result. Only this shows whether a job still gets done, and what it costs in total.
- **One piece at a time.** One output, one reply or one file, with and without the tool. This shows exactly what a tool cuts and what gets lost. It does **not** show whether a job gets done: an agent may never need the missing line, or may spend three more commands to find it.

All results of the first release are of the second kind.

## Two kinds of evidence

Not all numbers deserve the same trust, so each case says which kind it has.

| Kind | What happens | What you have to trust |
|---|---|---|
| **Executed** | The tool runs here, on your machine | Nothing: you see it run |
| **Recorded** | Replies saved earlier are measured here | That the recording is honest |

We ran everything ourselves, and each page says so. A recording can be measured again by anybody, but not made again with the same bytes, because a model answers differently each time.

## Step 1: pin every input

**What.** Git inputs name a full 40-character commit. Downloads name a SHA-256. A branch or a tag is refused.

**Why.** Branches move, and tags can be moved. With a loose reference, a different result next month could mean a different tool, a different test file or a mistake, and nobody could tell which.

**Does not prove** that the pinned version is the best or the latest one. A result belongs to that version only.

**Source.** The definition of a reproducible build: "given the same source code, build environment and build instructions, any party can recreate bit-by-bit identical copies of all specified artifacts" ([Reproducible Builds](https://reproducible-builds.org/docs/definition/)). The inputs are this step, and the environment is step 4.

## Step 2: choose items by a rule

**What.** Where a set of files is used, a rule picks them, not a person:

- `calibration`: every JSON file at the top of rtk's fixture folder with 1,500 to 60,000 characters and more than 20 lines.
- `rtk-test-output`: every pytest capture in the same folder that names a failing test. The makers of rtk wrote these files, so they chose what is in them.
- `rtk-promises`: the commands of `rtk-commands`, the reports of `rtk-test-output`, and every pipe and every way to fail that public agent sessions show often enough. The limits are on its page.

`rtk-commands` and `rtk-scale` use the kinds of command that agents ran most often in public sessions; the exact share of each kind is on their pages. The files searched and read belong to Flask, Django and Kubernetes, which have nothing to do with any tool measured here.

**Why.** Picking examples by hand is the easiest way to reach the answer one hopes for.

**Does not prove** that the mix matches your day. If you mostly read files, rtk changes almost nothing; if you mostly run wide searches, it changes a lot. Read the table per item and weigh it by your own use.

## Step 3: use a control, not only the original

**What.** Besides the original ("no tool"), a case includes the cheapest thing that could do the same job. For rtk it is the same command with the flags that an expert would add. For a short data format it is JSON without spaces.

**Why.** "Better than nothing" is a low bar. The useful question is whether the tool beats what you could type yourself in five seconds. TOON is typically 37.5% shorter than formatted JSON, and JSON without spaces already reaches 19.3%.

**Whole jobs need one more control,** an add-on that does nothing. Installing anything changes what an agent reads, and that alone can move the cost.

## Step 4: run in an empty environment

**What.** Each command runs in a new container of one pinned image, without a network. It gets an empty home folder, a fixed user number, two processors, a fixed language and time zone, a fixed "today" for git, inputs it cannot change, and only the tools the case names. The inputs themselves are downloaded without any git setting of the computer.

**Why.** Personal settings leak into results. A skill that is installed on the machine would also work on the side that is called "no skill".

**Why the fixed date.** `rtk git log` writes "1 year, 4 months ago". Two runs in a row agree on that, and a run next month would not. Since repetition cannot catch this kind of drift, the public check also runs every week.

**Does not protect** your computer completely from a malicious case. The container has no network, no extra rights and cannot change the inputs, but a container is not a security sandbox.

**Source.** A container alone is not enough: "many details of the host OS and processor microarchitecture are directly visible inside the container" ([DetTrace](https://par.nsf.gov/servlets/purl/10175618)). So results are shown for x86-64 Linux only.

## Step 5: refuse what cannot be trusted

The case stops, with no number at all, when:

| Situation | Why it would mislead |
|---|---|
| The tool fails where the original worked | An error message is short, so a crash looks like a saving |
| An output is empty | Nothing is the shortest text there is |
| Two runs differ, each on its own copy of the files, created in opposite orders | The number would depend on luck or on the disk of one machine |
| The original has more than 30,000 characters | Agent hosts cut or store long output themselves, so the tool would get credit for a cut that happens anyway |
| The number of items is not the expected one | A pattern that silently skips rows changes the answer |

**The first rule comes from a real mistake.** While this benchmark was being built, `jq` failed to start in the empty environment. Its error message was counted as a 94% saving. The information check in step 6 showed 1 fact of 614, which exposed it. The refusal was added after that.

**The 30,000 limit also changes a conclusion.** One huge text can carry the whole total of a case. What an agent then receives depends on its host: some keep the first part, others show a short preview and the path of a file. `rtk-scale` allows longer texts on purpose and measures both models, because the saving can change its sign between them. Neither model is a copy of a real host.

**Source.** Why the files are created in two orders: "it is unlikely that the names will be sorted in any fashion" (the [Linux manual](https://man7.org/linux/man-pages/man3/readdir.3.html) about reading a folder). Why 30,000: Claude Code shows output "Inline up to roughly 30,000 characters by default." ([Claude Code](https://code.claude.com/docs/en/tools-reference#output-limits))

**Source, against us in part.** The same page gives about 10,000 characters for a command that fails, and other agents have other limits. One number does not fit all of them.

**One kind of text is measured and not published: a text that holds the e-mail address of a person.** A commit or a package file often names its author, and a copy here would stay public for good. One rule decides, so nobody has to remember it:

- An address is a name of letters, digits and `._%+-` that starts and ends with a letter or a digit, then `@`, then a domain of two or more parts whose last part is two or more letters.
- It is not a person when the domain is `example.com`, `example.net` or `example.org` or below one of them, ends in `.example`, `.test`, `.invalid` or `.localhost`, or is `users.noreply.github.com`; or when the name is `contact`, `info`, `support`, `security`, `git`, `noreply` or `no-reply`.

The result still has the command, the size, every count and the SHA-256 of such a text. `aibench run <case>` writes the text to `.cache/withheld/<case>/` on your computer, and `aibench verify <case>` measures it again and compares its SHA-256. The stored facts of such an item cannot be counted again without a container.

## Step 6: count what is still visible

**What.** For each executed item, a pattern extracts facts from the original: file names, line numbers, commit ids, test names, changed lines. The benchmark counts how many are still in the shorter text. A fact counts only as a whole word: `or.go` inside `migrator.go` is not a match.

- The pattern runs on each line alone, and a repeated fact counts once.
- A fact counts only as a whole word: `app.py` is not visible in `wsgi_app.py`. A word is made of letters, digits and `_`. A side of the fact that touches a word in the original itself (seven characters of a longer commit id) may touch one in the shorter text too.
- The same count is repeated on what an agent would see after its host shortens a long output. Above 30,000 characters, one kind of host keeps the first 30,000 and the other shows a notice, a file path and the first two thousand. Both the size and the facts are published for each kind the case asks for.
- [The exact rules](#which-facts-count) explain these points with examples.

**Why.** Size alone rewards deletion. In the calibration, keeping only the first 400 characters "saves" 92.8% and leaves 94 of 614 facts visible. A saving that hides information is labelled so in every table and drawn in orange.

**Does not prove** that a hidden fact mattered, or that it is lost forever. rtk prints a command that brings the full text back. It does mean the agent has to notice and ask, and that second read is not subtracted here.

**What is looked for decides the answer.** A test report can keep the name of every failing test and still lose the line that explains the failure. So a case names each kind of fact it looks for, and what it does not check.

**Not possible for every reply.** Judging whether a short explanation is as good as a long one needs a reader, or a checklist written before reading. Without either, the case says "not measured" instead of guessing.

## Step 7: compare in pairs, and doubt the result

**What.** Each item is compared with itself. Four numbers come out:

| Number | Why it is there |
|---|---|
| **Typical change** (geometric mean of the ratios) | Every item weighs the same, and halving and doubling cancel out |
| **Median change** | Shows what happens to the item in the middle. For rtk on commands it is -17.6% while the typical change is -26.6%: a few kinds of command shrink much more than the others |
| **Spread of each side** | Mean, lowest, 25%, middle, 75%, 90% and highest value over the items that every side has. See the rule below |
| **95% interval** | Every possible draw of the items up to 10 values, and 10,000 random draws with a fixed seed above that, show how much the answer depends on which items were chosen (bootstrap-t). [Why this one](INTERVALS.md): among three methods it keeps closest to its promise |
| **Sign test** | Asks whether "better" happened more often than a coin would give. It ignores size, so one spectacular item cannot carry the result |

**The rule for a percentile.** Put the *n* values in order and number their places from 0 to *n* - 1. The percentile *p* is at the place *p* × (*n* - 1). Between two places, take the point on the straight line between their values. Example: for 10, 20, 30 and 40 the 90% value is at place 0.9 × 3 = 2.7. That is 30 + 0.7 × (40 - 30) = 37. The 25% value is 17.5, and the middle (50%) is 25. Every result is rounded to four decimals. When an item was measured several times, its value is the median of those runs, so the spread is the spread between items and not between runs.

A result is proven only with the whole interval on the good side **and** a sign test below 0.05. Two tests with different weaknesses are harder to fool than one. The pages then name what was proven ("shorter output", "fewer lines", "cheaper job") and not only that something improved, because a shorter output does not show a cheaper job. The files in `results/` keep the short words `improves` and `worsens` beside it. Five more rules can only take a proof away:

- **The same items.** A saving is read only from the items whose quality was checked. When the other items give a different answer, the page shows both groups side by side.
- **Similar items count once.** Three searches in one project resemble each other. A case can put them in one family; the family then counts as one item, and the search for a fragile answer removes a whole family at a time.
- **Items that share their data are one family.** This is easy to miss, because the items look different. Ten questions about one table are not ten answers: if the table suits a tool, all ten do.
- **Enough items.** Below 6 independent items there is no verdict: with 5, even a perfect row happens by luck in 6% of tests. The page says how many are missing.
- **Both token counters.** A saving in tokens must be proven with both.
- **All questions of the case.** Each comparison is one more chance to be lucky, so the sign test is corrected for the number of deciding questions in the same case (Holm). A case can [name its main questions](#main-questions-and-second-questions) before anything is recorded.

**A verdict speaks about most examples.** The sign test counts how many examples got better and how many got worse. When a tool really helps one half and hurts the other half, a false "improves" comes in at most 2.5 of 100 tests, and a false "worsens" in at most 2.5 of 100. That is the arithmetic of a coin, and it holds for every shape of the changes. So every proven sentence ends with "in most examples".

**It promises nothing for the average, or for a bill.** One example in ten can save so much that it pays for nine small increases. A test with nine examples often misses it, and nothing in the data shows that. Stricter rules were tried and [did not repair this](INTERVALS.md). So read a verdict next to the typical change with its interval, the total and the worst item.

**The interval is not perfect.** With few items it can be far too wide and [reach zero although every item improved](INTERVALS.md#known-limit-the-interval-can-reach-zero-although-every-item-improved). That can take a proof away and never add one.

**Source, for us.** Comparing each item with itself: "conducting statistical inference on the question-level paired differences, rather than the population-level summary statistics" ([Miller](https://arxiv.org/abs/2411.00640)). The interval: "the common bootstrap percentile interval badly under-covers in small samples; there are better alternatives" ([Hesterberg](https://arxiv.org/abs/1411.5279)), and the bootstrap-t is one of them. The interval and the test together need no stricter limit, because both must hold ([Berger](https://errorstatistics.com/2014/07/31/roger-berger-on-senns-blood-simple-with-a-response-by-s-senn-guest-posts/)).

**Source, against us.**

- "The sign test, as the third alternative, is too weak to be generally useful" ([Demšar](https://www.jmlr.org/papers/volume7/demsar06a/demsar06a.pdf)). This is true: it misses real savings, so the page names what the test could have seen. Random signs, the usual replacement, were tried and refused, because "sign-change tests of mean zero require symmetry and need not control finite-sample size for non-symmetric mean-zero distributions" ([Dutz and Zhang](https://arxiv.org/abs/2512.07099)).
- "Avoid summarizing ratios; summarize the costs or rates that the ratios base on instead" ([Hoefler and Belli](https://htor.inf.ethz.ch/publications/img/hoefler-scientific-benchmarking.pdf)). The typical change describes a typical item and not a bill. That is why the total change stands beside it.
- About results that are not proven: "researchers often incorrectly conclude an effect is absent" ([Lakens](https://doi.org/10.1177/1948550617697177)). That is why "not proven" never reads "no effect" here.

**To count again yourself**, use [the exact rules](#the-exact-rules-for-somebody-who-counts-again).

**What changed in this step, and which verdicts moved.** A change of a rule is decided before its effect on our verdicts is known, and every move is listed.

| Date | Change | Verdicts that moved |
|---|---|---|
| 2026-12-23 | Random signs as the deciding test: tried and refused, [with the numbers](INTERVALS.md) | None |
| 2026-12-23 | Up to 10 values, every possible draw is counted for the interval, and below 6 values there is no interval. Before, luck in the draws could decide a verdict | None of the published ones |
| 2026-12-24 | Every proven verdict says "in most examples". The error was counted for the average before, and there it is much higher than 2.5 of 100 for some shapes. No rule that was tried repairs that, so the claim changed and not the rule | None. Only the words changed |
| 2026-12-24 | A case can name its main questions before it is recorded | None: no published case names any |

**Not proven depends on the size of the test.** The page of each case names the smallest real change that a test like this one proves in four of five repeats (`visible_pct`). A case with 8 very different tasks may only see savings of a half. Its "not proven" then says nothing about a saving of 10%.

### Main questions and second questions

A case with many comparisons corrects for all of them, and then hardly anything can be proven. So a case may mark some comparisons with `main = true`:

- The mark is written before the first recording. The case file is in the history of this repository, so anybody can check the dates. When a mark changes after the recording, the old correction over all questions counts, so the marks have to leave the case file again. The program cannot see such a change, and the results do not show it: only the history does.
- All main questions are asked against the same side. Otherwise somebody could mark every pair.
- The main questions are corrected among themselves. All others are the second family, with a correction of its own, and the page calls them "second question".

**What it costs.** A false find among the main questions comes in at most 5 of 100 cases, and the same again among the second ones. Together it can come near 10 of 100. That is weaker than one correction for all. In return, the page says which answer the test was made for, and a second question never proves that one.

**What it brings is small.** With 9 independent examples that all agree, the sign test is strong enough for three questions and also for nine. With one exception among the 9, it is too weak for both. The mark first helps with 12 examples and one exception.

**Why the correction stops at the case.** With 12 items the smallest possible sign test is about 0.0005. Corrected over every case, nothing could be proven after about 100 comparisons, one tool would lose its proof because somebody added another tool, and nobody could repeat one case alone. The check over the whole benchmark is therefore published next to the verdicts and changes none of them:

<!-- results:start -->
Over the whole benchmark, 28 comparisons were tested and 14 claim a saving, with or without quality. 6 of these also survive when all 28 questions are corrected together (Holm). At most about 0.6 of the 14 are expected to be false (Benjamini and Hochberg).
<!-- results:end -->

## Step 8: subtract what the tool itself costs

**What.** This step is not measured yet. A tool adds its own text to the conversation: rules, reminders, lists of skills. No case here counts these texts so far, so every saving on these pages is the one before the cost of the tool itself.

**Why it matters.** A tool can shorten every reply and still lose, because the model reads the text of the tool again with every request.

**Source.** The text of a skill is read again and again: "Claude Code sends your full conversation with every request, and each time Claude uses tools it sends another request carrying that batch of tool results." ([Claude Code](https://code.claude.com/docs/en/costs))

## What one right result takes

This rule was written on 2026-12-23, before anybody computed one of its values.

**What.** For every whole-job test with a check, three numbers per side: the tokens, the cost and the time that one right result takes. Each is everything that all runs of the side used, divided by the number of its right results. **A failed run counts above the line and not below it,** because somebody paid for it. Example: ten runs cost 20 cents each and eight are right. One right result costs 200 / 8 = 25 cents.

**How.**

1. "Whole job" means that the board of the case is "Whole jobs". "Right" is the first yes-or-no check that the case names, so its total is the number of checked runs. A check that is known only as a total per side gives no number. Only items count that have the measure and this check on both sides. The others are left out on both sides, and the page says how many. A run that was stopped before its cost was known is such a gap, and it makes a side that fails like this look better than it is.
2. An item used the mean of its runs times its number of checked runs. When a source publishes its runs one by one, `means` of the item holds this mean, and `metrics` its median. A run whose value is missing is left out of the mean and still counts as a run. When a source publishes only one value per item, that value takes the place of the mean. This is exact if it is a mean and an estimate if it is a median; the "Runs" line of the page says which.
3. Tokens are all tokens of a run: fresh input, stored for later, read again and written, each counted once. The first of these that a case has is used: `all tokens`; `input tokens` plus `output tokens`; or the sum of `fresh input tokens`, `tokens stored in the cache`, `tokens read from the cache` and `output tokens`. `input tokens` already holds the first three of the four: this was checked in every session that names both. Thinking tokens are part of the output and are not added. Cost is `cost` or `cost in dollars`, and time is `latency in ms` or `total time in ms`. The cost weighs them by their price, so the two can point in different directions. A source that publishes only a part of the tokens gives no number for tokens.
4. The difference is the ratio of the two sides, tool / reference, as a percentage. Below zero is good for the tool.
5. The range of the difference leaves out one family of items at a time. With `L` the logarithm of the ratio, `L(i)` the same without family `i`, `m` the mean of all `L(i)`, and `n` families, the uncertainty is `s = sqrt((n - 1) / n * sum((L(i) - m)^2))`. The range is `L - q * s` to `L + q * s`, with `q` the 97.5% point of the Student t distribution with `n - 1` degrees of freedom.
6. The words are "less per right result" when the whole range is below zero, "more per right result" when it is above, and "not proven" otherwise. Below 6 families there is no range, and the words are "too few to tell". The families are counted after the items of rule 1 were left out, and a measure of 0 counts as missing.
7. **A side without any right result has no number,** because no amount of money bought one. The page says "no right result", and the difference is empty. When one family holds all right results of a side, there is a number and no range, and the words are "not proven". The words are tried in this order: "no data", "no right result", "too few to tell", "not proven".

The published fields are in `per_right_result` of a comparison, under `tokens`, `cost` and `time`: `n` and `dropped` count items, `independent` counts families, `reference` and `candidate` are the numbers of the two sides (4 decimals, `null` without a right result), `change_pct` and `ci95_pct` the difference and its range (1 decimal, absent when there is none), and `verdict` the words.

`means` is not rounded, and the number is computed from the unrounded value. A measure that the case does not name has no entry. A measure that it names, but that no item has on both sides, has the entry "no data". For tokens only a sum of 0 counts as missing: one kind may be 0.

**Why.** A failed run is paid for and brings nothing, so a cheap failure does not look like a saving. One gap stays: a tool that gives up at once on the most expensive jobs can still improve this number. So the page also names the jobs that only one side ever got right.

**What it does not say.** It treats a wrong result as something that somebody notices and pays for again. A wrong result that nobody notices costs more than that, and no division shows it. So the quality verdict always stands beside this number. When quality is proven to be lost, the page says so first and does not call the tool efficient.

**How it fits with the other numbers.**

- The typical change counts every job the same. Here a large job weighs more, as on a bill. One can be below zero and the other above.
- For a tool against the agent alone, [one number](WEIGHTS.md) also joins quality, price and time with fixed weights. It stands beside its parts and changes no verdict.

## What is compared with what

**A tool is compared only with the same work without it. Tools that were tested on different jobs are never put in order.** An easy job leaves less to save than a hard one, so a difference between two percentages from different jobs can come from the jobs and not from the tools. Two tools can only be put in order when both did the same tasks, each against its own run without the tool, and a page that does so must say which tasks these are.

**Source.** The handbook for reviews of medical trials has the same rule: "If the A versus B and A versus C randomized trials differ with respect to their effect modifiers, then it would not be appropriate to make an indirect comparison" ([Cochrane](https://training.cochrane.org/handbook/current/chapter-11)). An effect modifier is anything that changes how much a treatment helps. Here that is the job.

## Which test stands in front

Decided on 2026-12-23. When a page has room for one test of a tool, it shows the first one by this order. A rule decides only when all rules before it leave a tie.

1. The tool was used in at least one run. A test where it was only installed says what the installation costs, and nothing about the tool. The count is `tool_runs` of the arm. When nobody counted, the test passes this rule, and for whole jobs the page says "use of the tool not counted". In a test of single pieces the tool runs on every piece.
2. The test can reach a verdict: at least 6 independent items, counted among the items with a quality check when some have none.
3. It has whole jobs that a program checked.
4. It tests a newer version of the tool.
5. It also tries the simplest alternative or a side that does nothing.
6. It has more independent items.
7. Its result is less favourable for the tool.

The version and the number of independent items always stand beside the result.

**Where this order alone would mislead, and what the page does then.**

- **A tool that the agent used in only some runs.** Such a test stays in the order, with all its runs, because it shows what a buyer gets. Picking out the runs that used the tool would compare easy jobs with hard ones. The count stands beside the result.
- **A tool that the agent never used.** Its test stays on the page with the words "installed, never used", and it is not shown as a win or a loss of the tool. When all tests of a tool are like this, no test stands in front. This rule was added on the same day, after a test in which the agent never called the tool came first.
- **Another subject in front.** A whole-job test about cost comes before a test of exactly what the tool promises, such as shorter output. The front test says whether the tool pays off. It does not say whether the promise is kept, so that answer stands apart.
- **The order looks at how a test was made and, until the last rule, never at its result.** So a test cannot be put in front because it looks good or bad. With two tests that are equal in everything else, for example on two models, the page shows the worse one and names the other.

## Step 9: calibrate the instrument

**What.** The `calibration` case measures tools whose answer is known before running.

| Tool | Expected | Measured |
|---|---|---|
| Copies the text | No change, everything visible | 0.0%, 614 of 614 |
| `jq -c`, which removes only spacing | Smaller, everything visible | -31.8%, 614 of 614 |
| Keeps the first 400 characters | Much smaller, most facts gone | -92.8%, 94 of 614 |

**Why.** A thermometer is tested in ice water before anyone trusts its reading. If this case is wrong, no other result counts.

## The exact rules, for somebody who counts again

The steps above give the reasons. This part gives the rules that somebody needs to get the same numbers from the published files. All examples are invented.

### Which facts count

- **Which appearance frees a side.** The two ends of a fact are judged one by one, and only by the places where the pattern of the case matched in the original. An end is free as soon as one of these matches touches a letter, a digit or `_` there. If no match does, that end must also stand alone in the shorter text. Example: the pattern finds `1a2b3c4` at the start of the commit id `1a2b3c4d5e`. The right end touched a `d`, so it is free, and the left end is not. The fact is visible in `1a2b3c4 fix` and in `1a2b3c4d fix`, but not in `x1a2b3c4 fix`. If the same characters stand somewhere the pattern does not match, that place frees nothing.
- **Two kinds of fact with the same value.** Repeats are removed inside one kind, not between kinds. If the kind "line numbers" and the kind "error codes" both find `404`, it counts twice in `facts`: `2` wanted, and `2` or `0` visible. `facts_by_kind` holds the count of each named kind.
- **A match of one kind frees nothing in another.** Each kind looks at its own matches only. Example: one kind finds `app` inside `app_id`, and another finds `app` alone. The first one may touch a word in the shorter text, the second may not.
- **An end that is no letter, digit or `_` cannot be glued to a word.** Such an end always counts as standing alone. Example: the fact `run()` is visible in `run()x`, because `)` and `x` do not make one word.
- **Facts after a cut.** `facts_after_cut` has one entry per model of a host, named like the metric that uses the same model. `tokens_after_host_cut` keeps the first 30,000 characters. `tokens_after_preview` is the preview below. The facts are always those of the full original, and the original side is cut too. Example: `"tokens_after_host_cut": {"wanted": 10, "raw": 6, "rtk": 10}` means that the host itself hides four of ten facts of the original, and that all ten are visible in what the host shows of the shorter text.
- **The preview.** A text of up to 30,000 characters stays as it is. A longer one is replaced by this notice, with its size in units of 1,024 bytes and its first 2,000 characters:

  ```text
  Output too large (39.1KB). Full output saved to: /home/user/.claude/projects/-home-user-project/0123456789abcdef/tool-results/output.txt

  Preview (first 2KB):
  <the first 2,000 characters>
  ...
  ```

  The path is invented and always the same, because its length also costs tokens. The size is that of the full text in bytes, with one decimal. A line break stands between the 2,000 characters and the three dots, and the notice ends with a line break. The size counts the whole notice, and the facts are looked for only in the 2,000 characters: a word of the notice is no information of the original.

- **Several replies to one item.** Facts are counted only where a command ran, so there is one text per side.
- **Large originals.** A case stops when an original has more than 30,000 characters. `allow_oversize = true` lifts only this limit, for a case that measures what a host does with long outputs.

### Which side is compared with which

- The two sides of a comparison are compared fact by fact, and the reference is not always the original. A control can lose facts too. `better` counts the facts that only the first side shows, `worse` those that only the reference shows, and `equal` all others: the facts that both show and the facts that both lost.
- One `worse` fact makes the verdict "worse", even when `better` is larger, because something that the reference shows is missing. Without a `worse` fact the verdict is "better" when `better` is above zero, and otherwise "held". Example: of 279 links, the tool shows 270 and the control 247. The tool shows 31 that the control lost and loses 8 that the control shows. The result is +8.2 points, `31 / 8 / 240`, and "worse". The page then says that information is missing.
- `facts_shared` of an item holds how many facts both sides of a comparison show, under `all` and under each model of a host. Then `better` is the count of the first side minus the shared ones, and `worse` the count of the reference minus the shared ones.
- The difference in points comes from the counts and not from the rounded percentages. A difference that is not zero is never printed as less than 0.1.

### When a promise of the project is kept

A case can hold sentences in which the project of a tool promises something about every command. Each sentence becomes a check that a program can make, and every command is asked.

- **Which commands are asked.** Only those that the tool changed: `hook_answers` of the item has a text for this side. When the hook left a command as it was, the tool had no part in the output. A side without a hook is asked about every command. A promise with `groups` asks only the items of these groups. `except` leaves out single items, each with a reason that the page shows: for example, the lines that another program of the same command prints before the tool starts are not the tool's to keep.
- **The checks.** "Missing" always means a fact of the original that is not visible in the output, by the rules above.

  | `check` | Asked when | Kept when |
  |---|---|---|
  | `exit-code` | always | The exit code is that of the original |
  | `not-longer` | always | The output has at most as many bytes as the original |
  | `announced` | something is missing | The `pattern` of the note matches in the output |
  | `brought-back` | something is missing, and the `pattern` finds a command in the output | This command alone shows everything that is missing |
  | `identical` | the `pattern` finds a command in the output | This command, with the `suffix` behind it, prints the original, byte for byte |
  | `in-full` | the item has a fact of one of the `kinds` | No fact of these kinds is missing |

- **The command in a note** is the whole match of the `pattern`, in which `^` and `$` match at every line. It runs in a new container with the same limits, right after the command that printed the note, because the first one fills the store that the second one reads. When an output has several notes, each different command runs once, in the order of the notes, and the outputs are joined. With `sort_lines` the joined text is sorted, as the original is. It is published as `<item>.returned-<n>.txt`, where `n` counts the promises of this item for which a command ran, and `returned` of the item names it.
- **The count.** `promises` of a result has, for each promise, `passed` of `total` commands and the items under `broken`. Nothing was sampled, so one command is enough to break a promise: its verdict among the outcomes is then "worse", and otherwise "held". It appears only in the comparison of its side with the original. A promise that was asked about no command has no verdict, and it is not among the 7 in "2 of 7 promises were broken". The tables show all promises of a side together behind the other checks, as `promises kept: 5 of 7`, where one is kept when every command kept it.
- **A failure is a finding here.** Elsewhere a case stops when a tool fails where the original works, or when an output is empty. With a promise about the exit code the first is allowed, and with any promise the second. Where the original ends with 0 and the tool with another code, the tool has no number (`null`), whatever it printed. An empty output has the number 0. Both are `dropped` from every saving, and the page lists them with the reason. When the original itself fails, the item counts like any other.

Example: `find a b` prints two names and ends with 1. The tool prints the first name and `[+1 hidden: tool recall 1f2e3d]`, and ends with 0. The promise about the exit code is broken. The cut is announced. `tool recall 1f2e3d` prints the second name, so what is missing comes back. It does not print the original, so a promise with the check `identical` is broken.

### When a score by runs is better, worse or held

The interval of the difference decides. "Better" means that it lies above zero, "worse" that it lies below zero, "held" that it lies above -10 points, and everything else is "not proven". They are tried in this order. So a loss that is certain is "worse" even when it is surely smaller than 10 points.

### What is counted in items, and what in families

- `n`, `dropped`, `reference_total`, `candidate_total` and the total change count **items**. An item is dropped when one side is missing or is not above zero. It stays a member of its groups and is counted as dropped there too, so the groups "with" and "without" add up to the whole.
- Everything else uses one value per **family**: the typical change, the median, better, worse, equal, the interval and every test. That value is the geometric mean of the items in the family. An item without a family is a family of its own. `independent` is the number of families.

Example: a family has two items. One changed by `-50%` and the other not at all. The family counts as one value of `-29.3%`, so it is one "better" and no "equal". If one item had halved and the other doubled, the family would be one "equal".

### How the random signs are counted

If a tool had no effect, each change could just as well have gone the other way. This test turns the signs of the logarithms around and asks how often their sum, in either direction, is at least as far from zero as the real one.

- **Up to 20 values**, every combination is tried, so the answer is exact and `flip_test_exact` is true. Example: six values, all better. Only two of the 64 combinations are as extreme, so the probability is `0.0312`.
- **Above 20 values**, 10,000 combinations are drawn with a fixed seed. One is added to the hits and to the draws, so the answer is never zero. Example: no hit gives `1 / 10,001`.

This test never changes a verdict. It helps to decide between solid and fragile.

### The smallest change that a test could have seen

This is `visible_pct`. It is published for the deciding metric of a comparison with at least 6 families, over all items, and it changes no verdict.

1. Take one logarithm per family. Subtract their mean and multiply by `sqrt(n / (n - 1))`, so that nothing changed on average and the spread is that of the measured items. When a higher number is better, turn the signs around.
2. Draw `n` of these values at random, with repetition. For this draw, find how far all values must move down until the rule says "improves". That is the larger of two numbers. The first is the high end of its interval, as a logarithm, from 1,000 random draws at every `n`. The second is the `w`-th smallest value, where `w` is the smallest number of better items out of `n` with a sign test below 0.05.
3. Repeat this 500 times and take the 80% percentile of the distances.
4. Do steps 2 and 3 again with values from a bell curve with mean 0 and the standard deviation of the measured values. Few measured values never show a rare large one, and the bell curve does. The larger of the two percentiles is `d`, and never below 0. The field is `100 * (e^-d - 1)`, or `100 * (e^d - 1)` when a higher number is better, with one decimal.

A test of the code draws new experiments with a real change of this size. The rule finds it in about four of five with 12 items or more, and only in about two of three with 6 to 8 items, because so few items also say little about their own spread. The random numbers move the field a little, so somebody who counts again gets a value close to it and not the same one.

The correction for several questions is not part of it, so with several comparisons in a case the real limit is a little further away.

### Which questions Holm corrects together

- Each comparison of the case asks one question with its deciding metric, the first one. When some of its items have a quality check and others have none, it asks two more: the same metric on the group `with ...` and on the group `without ...`. Other groups, such as "small" and "large", are tables only and ask nothing. Example: three comparisons, one of them split, are five questions.
- **A question with fewer than 6 independent values does not take part.** It has no verdict to correct, and it does not make the others harder. A question with enough values takes part even when its answer is "no change" or "not proven".
- **With two token counters, the larger probability is used.** This holds when the deciding metric is `tokens` and the case also has `tokens_cl100k`. Example: ten of ten items are better with the first counter (`0.0020`) and nine of ten with the second (`0.0215`). Holm gets `0.0215`. Both counters must also give the same verdict alone.
- When a case names main questions, all of this is done twice: once for the main ones and once for all others.
- Holm multiplies the smallest probability by the number of questions, the next one by one less, and so on, and never lets a later result be smaller than an earlier one. Example: `0.01`, `0.02` and `0.04` become `0.03`, `0.04` and `0.04`.

The published fields are in `settled`: `alone` is the verdict before this step, `other_counter` the verdict with the second counter, `questions` how many were corrected together, `second` whether this is a second question of a case that names main ones, `corrected_p` the result, and `lost_to` what took the proof away. It is there only when `alone` is `improves` or `worsens` and the final word is `not proven`, and it has two forms: `the other token counter` when that counter gives another verdict, and otherwise `the number of questions` when the corrected probability is 0.05 or more. When both apply, the counter is named. Limits are compared before anything is rounded.

### When a page says "looking only at the items where quality was checked"

These words are added when a comparison has both groups and their final verdicts differ. The verdict in front of them comes from the group with a quality check. Example: seven jobs with tests are "not proven" and 30 jobs without tests "improve". The page says "saving not proven, looking only at the items where quality was checked", shows both groups, and calls the answer fragile. When both groups give the same verdict, nothing is added.

### When an answer is solid

An answer is solid when all of this is true for the deciding metric:

- the verdict stays the same when any single family is left out,
- it stays the same with each of five other seeds of the random draws (always true up to 10 values, where every draw is counted),
- the test with random signs is on the same side of 0.05: below it when the verdict is `improves` or `worsens`, not below it for every other verdict,
- `lost_to` is empty,
- the items with and without a quality check have the same verdict, when there are both.

`stress.robust` in the results holds only the first three; the word on the page needs all five. Otherwise it is fragile. With fewer than 6 values, or without a usable pair, it is "not tested". Solid speaks about the saving only and never about quality.

### Which words a proven verdict gets

`says` stands beside `improves` or `worsens` and is absent for every other verdict. The first word belongs to a lower number, and the two change places when a higher number is better.

| Metric | Lower | Higher |
|---|---|---|
| `tokens`, `tokens_cl100k`, `bytes` | shorter output, reply, diff, page or text | longer, with the same noun |
| The two metrics after a cut of the host | the same words, then "after the cut of the host" | the same |
| Name starts with `cost`, board "Whole jobs" | cheaper job | more expensive job |
| Name starts with `cost`, other boards | cheaper | more expensive |
| Name starts with `time`, `latency` or `processor time` | faster | slower |
| Name starts with `peak memory` | less memory | more memory |
| `code size` | smaller code | larger code |
| `all tokens` | fewer tokens in total | more tokens in total |
| Every other metric | "fewer" and its name | "more" and its name |

The noun comes from the board: "Command output" gives output, "Reply style" reply, "Change review" diff, "Web page reading" page, and every other board text.

### Which sentence a comparison gets

The sentence starts with a word for the state. `<says>` is the word above, with `in most examples` behind it.

| State | Sentence |
|---|---|
| `saves-quality-held` | `<says>, and quality held`. When a later quality check is not proven: `<says>, but quality is not proven (<every such check, with commas>)`. Every loss below is added to either form, and with a loss the words `and quality held` are left out |
| `saves-quality-lost` | `<says>` and the losses below |
| `saves-quality-not-proven` | `<says>, but quality is not proven` |
| `saves-quality-not-measured` | `<says>, but quality was not measured`. A promise is no quality check, so it never changes these words |
| `costs-more` | `<says>` and the losses below, joined with "and" |
| `saving-not-proven` | `saving not proven`. When a proof was taken away: `saving not proven: it depends on the token counter` or `saving not proven: could be luck among <n> questions` (or `<n> second questions`), and `increase` instead of `saving` when the verdict alone was `worsens` |
| `no-change`, `no-data` | `no change`, `no data` |
| `too-few-to-tell` | `too few to tell: at least <n> more independent items needed` |
| `no-saving-claimed` | The word above without `in most examples`, or the verdict when nothing was proven, such as `no change`. When the case checks promises, it says only what happened to them: `every promise was kept`, or the losses below without the first `but`. The words about the items where quality was checked are then left out. A comparison that no promise was asked in keeps the words of its verdict |

Every state then gets its losses: `, but information is missing` once when any check that counted everything has the verdict "worse", and then `, but quality got worse (<the check>)` for each sampled check with that verdict. The information in the first 30,000 characters and in the preview are quality checks of their own, beside the information in the full text. The promises of a project are counted apart from these checks. The broken ones come behind every other loss, all in one: `, but 2 of 7 promises were broken`, or ` and 2 of 7 promises were broken` after another loss. A sentence has one "but": behind it, every further loss is joined with "and". The words about the items where quality was checked come last.

**A broken promise is never covered by a saving.** It stands in the sentence whatever was saved, also when quality is not proven. **A case that checks only promises says nothing about a saving.** It must give a reason in `no_saving`, or it is refused.

**A case that claims no saving** says why in `no_saving`. Its number can be a share, or its commands are already counted in another case. All its comparisons then have the state `no-saving-claimed`.

### The check over the whole benchmark

`results/index.json` holds every comparison under `cases`, and these fields. The probability of a comparison is the one that Holm gets above, before the correction inside its case. When there are two groups, it is read from the items with a quality check. A case with `no_saving` is listed too, but nothing of it is tested or counted here. The last column of the README table then always says "no saving is claimed", whether its change was proven or not.

| Field | Meaning |
|---|---|
| `verdicts` at the top | How many comparisons have enough values to be tested |
| `luck.improves` | How many of them claim a saving, whatever happened to quality |
| `luck.survive` | How many of these stay below 0.05 when all tested comparisons are corrected together with Holm |
| `luck.expected_false` | At most about how many of these savings are expected to be false: the number of tested comparisons times the largest probability among the savings, but never more than `luck.improves`, rounded to two decimals. The pages round it up to one decimal |
| `corrected_p` and `holds_after_correction` of a comparison | The same correction for one verdict, with four decimals. A verdict that claims nothing has nothing to lose, so it "holds". "Costs more" is a claim too: it holds only below 0.05, but it is not one of the savings in `luck`. A comparison with fewer than 6 values is not tested: its `corrected_p` is 1, it "holds", and it is not in `verdicts` |
| `checked` and `unchecked` of a comparison | Its two groups, when it is split |

A comparison also repeats the numbers of its deciding metric. `state`, `label` (the sentence of the page) and `strength` (solid, fragile or not tested) come from the rules above, and `quality` is its first quality check, absent when there is none. The harness and the standings of the case are copied, and the items, the other metrics and the texts stay in the file of the case. A case with `no_saving` is not tested here: its `corrected_p` is 1 and it "holds".

Example: 40 comparisons were tested and 10 claim a saving. The largest probability among the 10 is `0.01`. Then at most about `40 x 0.01 = 0.4` of them are expected to be false.

## How tokens are counted

The main count uses `o200k_base`, a public tokenizer from OpenAI, and `cl100k_base` as a second opinion. Anthropic does not publish a tokenizer for current Claude models that runs offline, so **absolute counts are not Claude's**. Ratios depend much less on the choice: rtk's typical change on commands is -26.6% with one, -26.3% with the other and -25.2% in plain bytes. They can still disagree about a verdict, and then nothing counts as proven. Each case page shows the three.

**Source.** Anthropic says that its newer models split the same text into more tokens than earlier ones ([Claude token counting](https://platform.claude.com/docs/en/build-with-claude/token-counting)). Its old public tokenizer says about itself: "As of the Claude 3 models, this algorithm is no longer accurate" ([anthropic-tokenizer-typescript](https://github.com/anthropics/anthropic-tokenizer-typescript)).
