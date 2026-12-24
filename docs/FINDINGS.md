# What the results mean

Of seven tools that we tried on single texts, six made them shorter, and only one of these six, TOON, lost nothing that we had looked for. In whole jobs of an agent we tried <!-- count: tried -->13<!-- /count --> tools: four made the work cheaper (Graphify with its map of the code, and esbuild, html-to-markdown and TOON when a person pastes the shortened text), two made it dearer (`yek`, when somebody hands over a whole folder, and `comby`, when the agent makes the same change in many places), and for the other <!-- count: unproven -->7<!-- /count --> no change of the price is proven. Of the four, only html-to-markdown is proven to have lost fewer than 10 in 100 right answers in our jobs, and there one line of Perl did the same for less.

This page has one line for each test of a tool, and its numbers lead to the files in which they are stored. [The table on the front page](../README.md#results) has all tests side by side.

**On this page:** [before you read a number](#before-you-read-a-number) · [whole jobs](#whole-jobs-of-an-agent) · [`rtk`](#command-output-rtk-140) · [data](#data-toon-json-without-spaces-and-yaml) · [code and web pages](#code-and-web-pages) · [two that saved hardly anything](#two-tools-that-saved-hardly-anything) · [our own tool](#go-linting-a-tool-of-our-own) · [what is open](#what-is-still-open)

## Before you read a number

- **Look which kind of test it is.** A test of single texts shows what a tool takes out and what gets lost. It does not show whether an agent still does its job, and it is no cut in your bill. When a text is 5% of your cost and gets 40% shorter, your bill gets 2% smaller:

  ```calc
  5% * 40% = 2%
  ```

- **"Not proven" is not "no effect".** It means that luck could have made the difference ([what each word means](STATISTICS.md#what-each-word-of-a-verdict-means)).
- **A verdict speaks about most examples.** Single ones can go the other way, and strongly.
- **Two tools that did different things are not compared.** A cut in a log and a cut in a web page answer different questions ([why](METHOD.md#what-is-compared-with-what)).

## Whole jobs of an agent

The same agent did the same jobs at the same time, with the tool and without it. The table has the [typical change](STATISTICS.md#how-large-is-the-change) of price and time, and behind it the range in which we expect the true one. **A change in bold is proven. Every other change can be luck,** also when its range stays on one side of zero: enough projects have to point the same way, and all questions of a recording [are corrected together](STATISTICS.md#several-questions-the-correction-of-holm). The last column says how much of a recording exists so far. A [first part](LIMITS.md#some-recordings-are-only-a-first-part) answers less than a whole one.

<!-- table: whole -->
| Test | Tool | Price | Time | Right jobs, with the tool and without | Size so far |
|---|---|---|---|---|---|
| [The same change in many places, with and without codemod](../results/agent-rewrite-codemod.md) | `codemod` | +3.8% (-7.1% to +9.3%) | -7.2% (-27.4% to +12.9%) | 49 and 46 of 52 | first part, 52 of 130 pairs |
| [The same change in many places, with and without comby](../results/agent-rewrite-comby.md) | `comby` | **+15.5%** (+5.2% to +29.3%) | -4.0% (-29.5% to +20.3%) | 51 and 49 of 52 | first part, 52 of 130 pairs |
| [Whole jobs with and without a tool](../results/agent-sessions.md) | `rtk` | +1.9% (-1.7% to +6.6%) | +4.5% (-3.6% to +17.7%) | 38 and 40 of 41 | first part, 41 of 144 pairs |
| [Whole jobs with and without a tool](../results/agent-sessions.md) | `caveman` | +2.7% (-6.4% to +7.3%) | -16.7% (-31.1% to -8.0%) | 38 and 40 of 41 | first part, 41 of 144 pairs |
| [Whole jobs with and without a tool](../results/agent-sessions.md) | `ponytail` | -1.1% (-5.5% to +3.6%) | -9.2% (-20.0% to +0.5%) | 41 and 40 of 41 | first part, 41 of 144 pairs |
| [Questions about a larger code base, with and without a map from Graphify](../results/graphify-sessions.md) | `graphify` | **-13.7%** (-20.2% to -7.4%) | -5.4% (-16.6% to +10.1%) | 66 and 64 of 67 | first part, 67 of 134 pairs |
| [Rewriting texts that a model wrote, with the skill unslop](../results/skill-unslop.md) | `unslop` | +5.8% (+0.9% to +9.5%) | +3.4% (-7.6% to +12.2%) | 11 and 12 of 12 | first part, 12 of 60 pairs |
| [Working with the ast-grep outline in a repository](../results/work-ast-grep-repo.md) | `ast-grep` | +0.3% (-1.3% to +1.9%) | +0.6% (-3.2% to +4.2%) | 129 and 130 of 130 | all |
| [Reviewing a change that difftastic shows by structure](../results/work-difftastic-repo.md) | `difftastic` | +1.9% (-1.2% to +5.5%) | +15.4% (+4.3% to +31.4%) | 65 and 65 of 65 | first part, 65 of 130 pairs |
| [Working from code that esbuild made shorter: the file is pasted](../results/work-esbuild-paste.md) | `esbuild` | **-24.7%** (-29.2% to -20.2%) | +12.4% (+2.6% to +41.4%) | 65 and 65 of 65 | first part, 65 of 130 pairs |
| [Working with esbuild in a repository](../results/work-esbuild-repo.md) | `esbuild` | +0.5% (-4.5% to +6.7%) | +13.7% (-0.7% to +52.2%) | 63 and 64 of 65 | first part, 65 of 130 pairs |
| [Working from a page that html-to-markdown made shorter: the page is pasted](../results/work-html-to-markdown.md) | `html-to-markdown` | **-42.0%** (-50.6% to -27.8%) | -2.3% (-8.5% to +6.6%) | 101 and 101 of 101 | all |
| [Working from data that TOON made shorter: the data is pasted](../results/work-toon.md) | `toon` | **-11.1%** (-33.9% to -4.7%) | +0.4% (-5.8% to +7.9%) | 65 and 65 of 65 | first part, 65 of 130 pairs |
| [Asking about a folder that yek packed into one text](../results/work-yek-repo.md) | `yek` | **+82.1%** (+59.2% to +140.2%) | -22.0% (-28.7% to -16.2%) | 130 and 130 of 130 | all |
<!-- /table -->

- **Most changes are small, because a tool reaches only a part of the price.** What an agent reads through its commands was [34%](TOKENS-AND-PRICE.md#where-the-price-of-a-job-goes "made for `git diff` | 65 | 34%") to [41%](TOKENS-AND-PRICE.md#where-the-price-of-a-job-goes "made for finding definitions | 130 | 41%") of the price of a job without a tool. Suppose a tool halves every output, as `rtk` nearly does with [reports of failing tests](#command-output-rtk-140). When nothing else changes, a job becomes a fifth cheaper, and not half:

  ```calc
  41% * 50% = 20.5%
  ```

  But most of what an agent reads [are files](FUNCTIONS.md#what-a-whole-job-can-save-at-most "Most of what an agent reads are files"), and `rtk` [leaves them as they are](../results/rtk-read.md).

- **A map from Graphify made answers cheaper** in [13](../results/graphify-sessions.json "comparisons[arm=graphify,against=no-tool].metrics.cost in dollars.better") of 15 code bases. [The time to make the map is not counted](../sessions/graphify.md "the result does not say how long the map takes").
- **A web page as Markdown made answers cheaper** in all [11](../results/work-html-to-markdown.json "comparisons[arm=markdown,against=html].metrics.cost in dollars.better") projects. All [101](../results/work-html-to-markdown.json "standings[arm=markdown].quality.right answer.passed") answers that count were right, and so were those with the HTML. But one line of [Perl](../sessions/reading.toml "perl -0777 -pe") that takes out the tags had [101](../results/work-html-to-markdown.json "standings[arm=no-tags].quality.right answer.passed") right answers as well, and it was cheaper still: against it, the price with Markdown typically changed by [+7.3%](../results/work-html-to-markdown.json "comparisons[arm=markdown,against=no-tags].metrics.cost in dollars.geomean_change_pct"), and that is proven. [Nine rounds are left out](LIMITS.md#the-commands-of-the-agent-can-reach-the-internet): in them, one answer with Markdown and one without the tags was wrong, and none with the HTML.
- **The outline of ast-grep made a file much shorter, and the job no cheaper.** With an outline in place of the file, the length typically changed by [-91.6%](../results/ast-grep-outline.json "comparisons[arm=outline,against=raw].metrics.tokens.geomean_change_pct"), and that is proven. The price of a job typically changed by [+0.3%](../results/work-ast-grep-repo.json "comparisons[arm=ast-grep-outline,against=agent-alone].metrics.cost in dollars.geomean_change_pct"), and a real saving of 2% or more does not fit to what we saw: the range ends at [-1.3%](../results/work-ast-grep-repo.json "comparisons[arm=ast-grep-outline,against=agent-alone].metrics.cost in dollars.ci95_pct[0]"). So here "not proven" does not come from a lack of size.
- **A whole folder as one text made answers faster, and dearer.** `yek` packed a folder, and the text came together with the question. The wait for the model typically changed by [-22.9%](../results/work-yek-repo.json "comparisons[arm=yek-packed,against=agent-alone].metrics.time waiting for the model in ms.geomean_change_pct") and the price by [+82.1%](../results/work-yek-repo.json "comparisons[arm=yek-packed,against=agent-alone].metrics.cost in dollars.geomean_change_pct"), each in the same direction in all [13](../results/work-yek-repo.json "comparisons[arm=yek-packed,against=agent-alone].metrics.cost in dollars.worse") projects, and both are proven. The agent pays for [the whole folder](../cases/work-yek-repo/case.toml "also for the files that it never needs"), also for files that it does not need. That is the price of the folder, and not of `yek`: against [the same files printed one after the other](../sessions/reading.toml "the control cat-squeeze of cases/yek-packer"), nothing is proven, and the price typically changed by [+0.2%](../results/work-yek-repo.json "comparisons[arm=yek-packed,against=cat-packed].metrics.cost in dollars.geomean_change_pct").
- **A tool made for the job made the job dearer.** `comby` changes many places in code by one pattern, and the jobs ask for exactly that. The price typically changed by [+15.5%](../results/agent-rewrite-comby.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.geomean_change_pct"), it rose in [11](../results/agent-rewrite-comby.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.worse") of 13 projects, and that is proven. The agent wrote and thought more: the tokens it wrote typically changed by [+30.3%](../results/agent-rewrite-comby.json "comparisons[arm=comby,against=no-tool].metrics.output tokens.geomean_change_pct"), and that number is not proven. [51](../results/agent-rewrite-comby.json "standings[arm=comby].quality.right.passed") of 52 jobs were right with it and [49](../results/agent-rewrite-comby.json "standings[arm=no-tool].quality.right.passed") without. With `codemod`, on the same jobs, the price typically changed by [+3.8%](../results/agent-rewrite-codemod.json "comparisons[arm=codemod,against=no-tool].metrics.cost in dollars.geomean_change_pct"), which is not proven, and [49](../results/agent-rewrite-codemod.json "standings[arm=codemod].quality.right.passed") of 52 jobs were right, against [46](../results/agent-rewrite-codemod.json "standings[arm=no-tool].quality.right.passed"). Both are first parts.
- **It matters how a tool is used.** When a person pasted a file that esbuild had made shorter, the job became cheaper in all [13](../results/work-esbuild-paste.json "comparisons[arm=esbuild,against=original].metrics.cost in dollars.better") projects. When the agent read a project through esbuild, the price fell in [6](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.better") projects and rose in [6](../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.worse").
- **`ponytail` has one more right job than the work without a tool,** and [this one job](LIMITS.md#our-own-checks-can-be-wrong) has a check that asks for more than its request says.
- **One sentence in place of a tool** was tried in the same recording: ["Follow YAGNI principles, and prefer one-liner solutions."](../sessions/plan.toml "Follow YAGNI principles, and prefer one-liner solutions.") The price typically changed by [-10.6%](../results/agent-sessions.json "comparisons[arm=one-sentence,against=no-tool].metrics.cost in dollars.geomean_change_pct"). This is a second question, and a first part answers none, so it is not proven.
- **Where every job was done right on every side,** the jobs were [too easy](LIMITS.md#some-jobs-are-too-easy-to-show-a-loss) to show a loss.

**They do not show** what a tool does in long work, with another agent or with another model ([the limits](LIMITS.md#what-was-tested)).

## Command output: rtk 1.4.0

Here the text gets shorter. In [whole jobs](#whole-jobs-of-an-agent) with the same version no saving is proven.

- **[Everyday commands](../results/rtk-commands.md).** The text typically changed by [-26.6%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct"), and that is not proven. Of 12 kinds of command, [8](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.better") got shorter, [1](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.worse") got longer and [3](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.equal") stayed the same. [2,895](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].facts_kept") of [3,551](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].facts_wanted") facts are still there. The missing ones stood in long lists: four searches with `grep`, one with `find` and one `ls -R`.
- **[Small and large projects](../results/rtk-scale.md).** Typically [-62.1%](../results/rtk-scale.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct"), and that is proven. [8,703](../results/rtk-scale.json "comparisons[arm=rtk,against=raw].facts_kept") of [43,875](../results/rtk-scale.json "comparisons[arm=rtk,against=raw].facts_wanted") facts are still there. The larger the project, the smaller the part that is left:

  ```sh
  jq -r '[.items[] | [.group, .facts.rtk, .facts.wanted]] | group_by(.[0])[] | "\(.[0][0]): \(map(.[1]) | add) of \(map(.[2]) | add)"' results/rtk-scale.json
  ```

  ```text
  large: kubernetes: 5603 of 33173
  medium: django: 2228 of 9310
  small: flask: 872 of 1392
  ```

- **[Ten commands, each in a test of its own](FUNCTIONS.md#shorter-with-the-same-facts),** in up to 13 projects. Two became shorter and lost nothing: `git status`, typically [-29.7%](../results/rtk-git-status.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct"), and `wc -l`, typically [-68.3%](../results/rtk-wc.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct"), both proven. Two stayed as they were: `cat` and `diff`. The other six lost facts: `grep`, `find`, `ls`, `git diff`, `git log` and `git show`. The plain command with a flag of its own, `git status -sb`, is just as short: between the two the change is [0%](../results/rtk-git-status.json "comparisons[arm=rtk,against=expert-flags].metrics.tokens.geomean_change_pct"), and nothing is proven.
- **[Reports of failing tests](../results/rtk-test-output.md).** Typically [-49.3%](../results/rtk-test-output.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct"), and that is proven. All [45](../results/rtk-test-output.json "comparisons[arm=rtk,against=raw].facts_by_kind.test.facts_kept") names of failing tests are there, and [101](../results/rtk-test-output.json "comparisons[arm=rtk,against=raw].facts_by_kind.error.facts_kept") of [110](../results/rtk-test-output.json "comparisons[arm=rtk,against=raw].facts_by_kind.error.facts_wanted") facts about the error. What the test itself had printed is gone: [0](../results/rtk-test-output.json "comparisons[arm=rtk,against=raw].facts_by_kind.output.facts_kept") of [14](../results/rtk-test-output.json "comparisons[arm=rtk,against=raw].facts_by_kind.output.facts_wanted").
- **[What its project promises](../results/rtk-promises.md).** We tested seven promises. One held each time: the exit code stayed the same in [106](../results/rtk-promises.json "comparisons[arm=rtk,against=raw].outcomes.the exit code stays.candidate.passed") of [106](../results/rtk-promises.json "comparisons[arm=rtk,against=raw].outcomes.the exit code stays.candidate.total") commands. The other six were broken at least once. "Never longer than the original" held in [85](../results/rtk-promises.json "comparisons[arm=rtk,against=raw].outcomes.never longer.candidate.passed") of [94](../results/rtk-promises.json "comparisons[arm=rtk,against=raw].outcomes.never longer.candidate.total") cases, and `rtk` said that something was missing in [20](../results/rtk-promises.json "comparisons[arm=rtk,against=raw].outcomes.every cut is announced.candidate.passed") of [22](../results/rtk-promises.json "comparisons[arm=rtk,against=raw].outcomes.every cut is announced.candidate.total") cuts.

**They do not show** how often an agent notices that something is missing and asks for it.

## Data: TOON, JSON without spaces, and YAML

[17 files](../results/toon-json.md), against JSON with line breaks and spaces.

- **TOON** typically changed the length by [-37.5%](../results/toon-json.json "comparisons[arm=toon,against=raw].metrics.tokens.geomean_change_pct"). That it is shorter is proven. No value is lost: [2,912](../results/toon-json.json "comparisons[arm=toon,against=raw].facts_kept") of [2,912](../results/toon-json.json "comparisons[arm=toon,against=raw].facts_wanted").
- **JSON without spaces** needs no special tool. It gives [-19.3%](../results/toon-json.json "comparisons[arm=jq-compact,against=raw].metrics.tokens.geomean_change_pct"), also proven and also without a loss. That TOON is shorter than this is not proven.
- **YAML** is longer than JSON without spaces, typically [+34.9%](../results/toon-json.json "comparisons[arm=yaml,against=jq-compact].metrics.tokens.geomean_change_pct"), and that is proven. Against JSON with spaces nothing is proven.

**They do not show** whether a model reads these forms as well as JSON. We tried that for TOON and for JSON without spaces [in whole jobs](../results/work-toon.md). All [65](../results/work-toon.json "standings[arm=toon].quality.right answer.passed") answers were right with every form. With TOON the price of a job typically changed by [-11.1%](../results/work-toon.json "comparisons[arm=toon,against=json].metrics.cost in dollars.geomean_change_pct"), and that is proven. With JSON without spaces it typically changed by [-6.6%](../results/work-toon.json "comparisons[arm=compact-json,against=json].metrics.cost in dollars.geomean_change_pct"), and that is not proven. It is a second question, and a first part answers none.

## Code and web pages

- **[The outline of a file, by ast-grep](../results/ast-grep-outline.md)** typically changed the length by [-91.6%](../results/ast-grep-outline.json "comparisons[arm=outline,against=raw].metrics.tokens.geomean_change_pct"), and that it is shorter than the file is proven. [641](../results/ast-grep-outline.json "comparisons[arm=outline,against=raw].facts_kept") of [695](../results/ast-grep-outline.json "comparisons[arm=outline,against=raw].facts_wanted") names are still there. A plain `grep` for definitions keeps all of them. That the outline is shorter than the output of this `grep` is not proven.
- **[Code that esbuild made shorter](../results/esbuild-minify.md)** typically changed by [-49.5%](../results/esbuild-minify.json "comparisons[arm=minify,against=raw].metrics.tokens.geomean_change_pct"), and that is proven. [1,758](../results/esbuild-minify.json "comparisons[arm=minify,against=raw].facts_kept") of [2,333](../results/esbuild-minify.json "comparisons[arm=minify,against=raw].facts_wanted") facts are still there.
- **[A web page, by html-to-markdown](../results/html-to-markdown.md)** typically changed by [-74.6%](../results/html-to-markdown.json "comparisons[arm=html2markdown,against=raw].metrics.tokens.geomean_change_pct"), and that is proven. [1,685](../results/html-to-markdown.json "comparisons[arm=html2markdown,against=raw].facts_kept") of [1,705](../results/html-to-markdown.json "comparisons[arm=html2markdown,against=raw].facts_wanted") facts are still there. Throwing all tags away gives an even shorter text and keeps only [1,097](../results/html-to-markdown.json "comparisons[arm=strip-tags,against=raw].facts_kept").

**They do not show** whether an agent works as well with the shorter form. We tried that [in whole jobs](#whole-jobs-of-an-agent). A saving is proven where a person pasted the shortened text, from esbuild or from html-to-markdown. It is not proven where the agent itself read the code through esbuild or ast-grep.

## Two tools that saved hardly anything

- **[difftastic](../results/difftastic-diff.md)** shows a change in a way of its own. Compared with `git diff`, both of its views are longer, and that is proven: typically [+10.0%](../results/difftastic-diff.json "comparisons[arm=difft-inline,against=git-diff].metrics.tokens.geomean_change_pct") for the inline view and [+27.0%](../results/difftastic-diff.json "comparisons[arm=difft-default,against=git-diff].metrics.tokens.geomean_change_pct") for the default one.
- **[yek](../results/yek-packer.md)** packs a folder into one text. Compared with printing the files one after the other, the length typically changed by [-1.2%](../results/yek-packer.json "comparisons[arm=yek,against=cat-files].metrics.tokens.geomean_change_pct"). That it is shorter is proven, and it is hardly a saving. Handing such a text to an agent [made its work dearer](#whole-jobs-of-an-agent). [4,816](../results/yek-packer.json "comparisons[arm=yek,against=cat-files].facts_kept") of [4,819](../results/yek-packer.json "comparisons[arm=yek,against=cat-files].facts_wanted") facts are still there.

## Go linting: a tool of our own

We make `vxc` and measured it ourselves ([what that means](LIMITS.md#one-tool-is-our-own)). It is compared with golangci-lint on the same projects.

- **[The same problems?](../results/vxc-findings.md)** In [89](../results/vxc-findings.json "comparisons[arm=vxc,against=golangci-lint].outcomes.same findings.candidate.passed") of [98](../results/vxc-findings.json "comparisons[arm=vxc,against=golangci-lint].outcomes.same findings.candidate.total") projects both report exactly the same list. In the other nine [the build errors differ](../cases/vxc-lint-cold/case.toml "found equal lists of findings in 89, other build errors in 9 and nothing to compare in 2"), so the verdict says that quality got worse.
- **Less time?** Typically [-85.6%](../results/vxc-lint-cold.json "comparisons[arm=vxc,against=golangci-lint].metrics.time in ms.geomean_change_pct") [with nothing cached](../results/vxc-lint-cold.md), [-69.3%](../results/vxc-lint-edit.json "comparisons[arm=vxc,against=golangci-lint].metrics.time in ms.geomean_change_pct") [after a small edit](../results/vxc-lint-edit.md) and [-74.7%](../results/vxc-lint-rerun.json "comparisons[arm=vxc,against=golangci-lint].metrics.time in ms.geomean_change_pct") [when nothing changed](../results/vxc-lint-rerun.md). All three are proven, on 69 projects. Those nine had [been left out before](../cases/vxc-lint-cold/case.toml "these 11 are among the 31 left out here").

## What is still open

- **Whether the work stays right with the tools whose recording is only a first part.** The second halves can show it.
- **Whether the tools without a line in [the table](#whole-jobs-of-an-agent) make a whole job cheaper.** For more of them [the plans](../sessions/reading.toml) are written.
- **Everything on [the page of limits](LIMITS.md).**
