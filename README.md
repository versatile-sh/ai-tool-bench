<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/banner-hero-dark.svg">
    <img src="docs/assets/banner-hero-light.svg" alt="ai-tool-bench: does it really save anything, and what does it hide to do it?" width="100%">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/versatile-sh/ai-tool-bench/actions/workflows/verify.yml"><img src="https://github.com/versatile-sh/ai-tool-bench/actions/workflows/verify.yml/badge.svg" alt="verify"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License: MIT"></a>
</p>

<p align="center">
  <b><a href="#results">Results</a></b> &nbsp;·&nbsp;
  <b><a href="#run-it">Run it</a></b> &nbsp;·&nbsp;
  <a href="#test-your-own-tool">Test your own tool</a> &nbsp;·&nbsp;
  <a href="#how-it-works">How it works</a> &nbsp;·&nbsp;
  <a href="docs/METHOD.md">Why each step exists</a> &nbsp;·&nbsp;
  <a href="docs/FINDINGS.md">What the results mean</a>
</p>

**Does that AI tool really save anything, and what does it hide to do it?**

<a id="what-it-is"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-what-it-is-dark.svg">
  <img src="docs/assets/section-what-it-is-light.svg" alt="What it is" width="100%">
</picture>

A benchmark for anything that changes what goes into or comes out of an AI model: skills, prompts, proxies, output filters, command-line tools. The engine knows no tool by name. Each test is one text file, and anyone can run it again and get the same bytes.

**Quality comes first.** A tool that makes a text shorter has saved nothing if the job then fails. Every table here starts with quality, and no saving is called good when its quality got worse, is not proven or was not measured.

**There are two kinds of evidence here, and they answer different questions.**

| | What is measured | What it can tell you | What it cannot |
|---|---|---|---|
| **Whole jobs** | An agent finishes a piece of work, and tests that it never saw judge the result | Whether the job still gets done, and at what cost | Which part of the tool made the difference |
| **One piece at a time** | One command output, one reply or one file, with and without the tool | What the tool cuts, and which information gets lost | Whether an agent still finishes its job with what is left |

Every number here comes from tests that we ran ourselves. So far these are tests of one piece at a time. Whole jobs are next.

This project is not affiliated with any tool that it measures. If a result about your tool is wrong or unfair, open an issue with the item and the command: the fix is one line in a case file and everyone can check it.

<a id="results"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-results-dark.svg">
  <img src="docs/assets/section-results-light.svg" alt="Results" width="100%">
</picture>

![Typical change of each comparison, with its 95% interval](docs/results.svg)

<!-- results:start -->
**Every side of every test, quality first**

| Test | Side | Quality | Cost or size | Typical change against the reference | In plain words |
|---|---|---|---|---|---|
| Calibration: [calibration](results/calibration.md) | raw | information still visible: 614 of 614 (100.0%) | tokens: 22,382 | the reference | the reference |
| Calibration: [calibration](results/calibration.md) | identity | information still visible: 614 of 614 (100.0%) | tokens: 22,382 | 0.0% (0.0% to 0.0%) | no change |
| Calibration: [calibration](results/calibration.md) | jq-compact | information still visible: 614 of 614 (100.0%) | tokens: 15,362 | -31.8% (-36.8% to -18.8%) | shorter text in most examples, and quality held |
| Calibration: [calibration](results/calibration.md) | cut-400 | information still visible: 94 of 614 (15.3%) | tokens: 1,245 | -92.8% (-95.6% to -76.4%) | shorter text in most examples, but information is missing |
| Command output: [rtk-commands](results/rtk-commands.md) | raw | information still visible: 3,551 of 3,551 (100.0%) | tokens: 47,515 | the reference | the reference |
| Command output: [rtk-commands](results/rtk-commands.md) | expert-flags | information still visible: 3,551 of 3,551 (100.0%) | tokens: 45,073 | -11.7% (-27.6% to -3.3%) | saving not proven: could be luck among 3 questions |
| Command output: [rtk-commands](results/rtk-commands.md) | rtk | information still visible: 2,895 of 3,551 (81.5%) | tokens: 38,634 | -26.6% (-49.4% to -10.9%) | saving not proven: could be luck among 3 questions, but information is missing |
| Command output: [rtk-scale](results/rtk-scale.md) | raw | information still visible: 43,875 of 43,875 (100.0%); information in the first 30,000 characters: 6,094 of 43,875 (13.9%); information in the preview: 1,984 of 43,875 (4.5%) | tokens: 823,654 | the reference | the reference |
| Command output: [rtk-scale](results/rtk-scale.md) | expert-flags | information still visible: 43,875 of 43,875 (100.0%); information in the first 30,000 characters: 6,202 of 43,875 (14.1%); information in the preview: 1,993 of 43,875 (4.5%) | tokens: 799,350 | -12.7% (-30.5% to -1.6%) | saving not proven, but information is missing |
| Command output: [rtk-scale](results/rtk-scale.md) | rtk | information still visible: 8,703 of 43,875 (19.8%); information in the first 30,000 characters: 3,250 of 43,875 (7.4%); information in the preview: 2,445 of 43,875 (5.6%) | tokens: 162,163 | -62.1% (-95.3% to -25.1%) | shorter output in most examples, but information is missing |
| Command output: [rtk-test-output](results/rtk-test-output.md) | raw | information still visible: 230 of 230 (100.0%) | tokens: 11,062 | the reference | the reference |
| Command output: [rtk-test-output](results/rtk-test-output.md) | rtk | information still visible: 197 of 230 (85.7%) | tokens: 4,630 | -49.3% (-86.1% to -24.9%) | shorter output in most examples, but information is missing |
| Command output: [rtk-promises](results/rtk-promises.md) | raw | information still visible: 5,520 of 5,520 (100.0%) | tokens: 80,435 | the reference | the reference |
| Command output: [rtk-promises](results/rtk-promises.md) | rtk | information still visible: 4,681 of 5,520 (84.8%); promises kept: 1 of 7 | tokens: 63,178 | -32.4% (-61.4% to -17.6%) | information is missing and 6 of 7 promises were broken |
| Data format: [toon-json](results/toon-json.md) | raw | information still visible: 2,912 of 2,912 (100.0%) | tokens: 65,291 | the reference | the reference |
| Data format: [toon-json](results/toon-json.md) | jq-compact | information still visible: 2,912 of 2,912 (100.0%) | tokens: 55,139 | -19.3% (-29.0% to -10.7%) | shorter text in most examples, and quality held |
| Data format: [toon-json](results/toon-json.md) | toon | information still visible: 2,912 of 2,912 (100.0%) | tokens: 54,473 | -37.5% (-48.0% to -20.5%) | shorter text in most examples, and quality held |
| Data format: [toon-json](results/toon-json.md) | yaml | information still visible: 2,910 of 2,912 (99.9%) | tokens: 92,538 | +8.9% (-5.6% to +37.8%) | saving not proven, but information is missing |
| Web page reading: [html-to-markdown](results/html-to-markdown.md) | raw | information still visible: 1,690 of 1,690 (100.0%) | tokens: 495,775 | the reference | the reference |
| Web page reading: [html-to-markdown](results/html-to-markdown.md) | strip-tags | information still visible: 1,097 of 1,690 (64.9%) | tokens: 74,363 | -86.2% (-87.5% to -82.6%) | shorter page in most examples, but information is missing |
| Web page reading: [html-to-markdown](results/html-to-markdown.md) | html2markdown | information still visible: 1,671 of 1,690 (98.9%) | tokens: 140,176 | -74.6% (-80.9% to -68.1%) | shorter page in most examples, but information is missing |
| Repository packing: [yek-packer](results/yek-packer.md) | cat-files | information still visible: 4,819 of 4,819 (100.0%) | tokens: 66,927 | the reference | the reference |
| Repository packing: [yek-packer](results/yek-packer.md) | cat-squeeze | information still visible: 4,819 of 4,819 (100.0%) | tokens: 66,921 | 0.0% (0.0% to 0.0%) | no verdict against the reference |
| Repository packing: [yek-packer](results/yek-packer.md) | yek | information still visible: 4,816 of 4,819 (99.9%) | tokens: 66,514 | -1.2% (-6.3% to -0.5%) | shorter text in most examples, but information is missing |
| Change review: [difftastic-diff](results/difftastic-diff.md) | git-diff | information still visible: 3,013 of 3,013 (100.0%) | tokens: 101,492 | the reference | the reference |
| Change review: [difftastic-diff](results/difftastic-diff.md) | git-diff-u0 | information still visible: 3,013 of 3,013 (100.0%) | tokens: 79,231 | -27.8% (-30.4% to -25.0%) | no verdict against the reference |
| Change review: [difftastic-diff](results/difftastic-diff.md) | difft-inline | information still visible: 3,006 of 3,013 (99.8%) | tokens: 136,054 | +10.0% (+3.2% to +22.9%) | longer diff in most examples and information is missing |
| Change review: [difftastic-diff](results/difftastic-diff.md) | difft-default | information still visible: 1,911 of 3,013 (63.4%) | tokens: 158,332 | +27.0% (+17.9% to +41.3%) | longer diff in most examples and information is missing |
| Code reading: [esbuild-minify](results/esbuild-minify.md) | raw | information still visible: 2,333 of 2,333 (100.0%) | tokens: 114,402 | the reference | the reference |
| Code reading: [esbuild-minify](results/esbuild-minify.md) | strip-indent | information still visible: 2,333 of 2,333 (100.0%) | tokens: 99,703 | -7.8% (-11.2% to -6.0%) | no verdict against the reference |
| Code reading: [esbuild-minify](results/esbuild-minify.md) | minify-whitespace | information still visible: 1,785 of 2,333 (76.5%) | tokens: 82,602 | -46.5% (-54.5% to -35.0%) | shorter text in most examples, but information is missing |
| Code reading: [esbuild-minify](results/esbuild-minify.md) | minify | information still visible: 1,758 of 2,333 (75.4%) | tokens: 80,450 | -49.5% (-57.1% to -37.7%) | shorter text in most examples, but information is missing |
| Code reading: [ast-grep-outline](results/ast-grep-outline.md) | raw | information still visible: 695 of 695 (100.0%) | tokens: 85,210 | the reference | the reference |
| Code reading: [ast-grep-outline](results/ast-grep-outline.md) | grep-defs | information still visible: 695 of 695 (100.0%) | tokens: 9,752 | -90.1% (-93.5% to -87.2%) | no verdict against the reference |
| Code reading: [ast-grep-outline](results/ast-grep-outline.md) | outline | information still visible: 641 of 695 (92.2%) | tokens: 7,181 | -91.6% (-93.4% to -89.2%) | shorter text in most examples, but information is missing |

**Every verdict, and how well it survives**

| Test | Comparison | Quality | Measure | Typical change | 95% interval | Items better / worse / equal | Verdict | Solid or fragile | Survives all 28 questions |
|---|---|---|---|---|---|---|---|---|---|
| [calibration](results/calibration.md) | identity vs raw | held | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 10 | **no change** | solid | nothing was proven |
| [calibration](results/calibration.md) | jq-compact vs raw | held | tokens | **-31.8%** | -36.8% to -18.8% | 10 / 0 / 0 | **shorter text in most examples, and quality held** | solid | yes |
| [calibration](results/calibration.md) | cut-400 vs raw | worse | tokens | **-92.8%** | -95.6% to -76.4% | 10 / 0 / 0 | **shorter text in most examples, but information is missing** | solid | yes |
| [rtk-commands](results/rtk-commands.md) | rtk vs raw | worse | tokens | **-26.6%** | -49.4% to -10.9% | 8 / 1 / 3 | **saving not proven: could be luck among 3 questions, but information is missing** | fragile | nothing was proven |
| [rtk-commands](results/rtk-commands.md) | expert-flags vs raw | held | tokens | **-11.7%** | -27.6% to -3.3% | 6 / 0 / 6 | **saving not proven: could be luck among 3 questions** | fragile | nothing was proven |
| [rtk-commands](results/rtk-commands.md) | rtk vs expert-flags | worse | tokens | **-16.9%** | -46.3% to +1.4% | 5 / 4 / 3 | **saving not proven, but information is missing** | solid | nothing was proven |
| [rtk-scale](results/rtk-scale.md) | rtk vs raw | worse | tokens | **-62.1%** | -95.3% to -25.1% | 7 / 0 / 2 | **shorter output in most examples, but information is missing** | solid | **no** |
| [rtk-scale](results/rtk-scale.md) | expert-flags vs raw | held | tokens | **-12.7%** | -30.5% to -1.6% | 4 / 0 / 5 | **saving not proven, but information is missing** | solid | nothing was proven |
| [rtk-scale](results/rtk-scale.md) | rtk vs expert-flags | worse | tokens | **-56.6%** | -93.9% to -10.0% | 6 / 1 / 2 | **saving not proven, but information is missing** | fragile | nothing was proven |
| [rtk-test-output](results/rtk-test-output.md) | rtk vs raw | worse | tokens | **-49.3%** | -86.1% to -24.9% | 9 / 1 / 0 | **shorter output in most examples, but information is missing** | solid | **no** |
| [rtk-promises](results/rtk-promises.md) | rtk vs raw | worse | tokens | **-32.4%** | -61.4% to -17.6% | 17 / 3 / 2 | **information is missing and 6 of 7 promises were broken** | solid | no saving is claimed |
| [toon-json](results/toon-json.md) | toon vs raw | held | tokens | **-37.5%** | -48.0% to -20.5% | 14 / 2 / 0 | **shorter text in most examples, and quality held** | solid | **no** |
| [toon-json](results/toon-json.md) | toon vs jq-compact | held | tokens | **-22.6%** | -32.8% to -1.7% | 12 / 4 / 0 | **saving not proven** | fragile | nothing was proven |
| [toon-json](results/toon-json.md) | jq-compact vs raw | held | tokens | **-19.3%** | -29.0% to -10.7% | 13 / 0 / 3 | **shorter text in most examples, and quality held** | solid | yes |
| [toon-json](results/toon-json.md) | yaml vs raw | worse | tokens | **+8.9%** | -5.6% to +37.8% | 9 / 7 / 0 | **saving not proven, but information is missing** | solid | nothing was proven |
| [toon-json](results/toon-json.md) | yaml vs jq-compact | worse | tokens | **+34.9%** | +25.2% to +63.4% | 0 / 16 / 0 | **longer text in most examples and information is missing** | solid | yes |
| [html-to-markdown](results/html-to-markdown.md) | html2markdown vs raw | worse | tokens | **-74.6%** | -80.9% to -68.1% | 7 / 0 / 0 | **shorter page in most examples, but information is missing** | solid | **no** |
| [html-to-markdown](results/html-to-markdown.md) | html2markdown vs strip-tags | worse | tokens | **+84.1%** | +43.8% to +145.9% | 0 / 7 / 0 | **longer page in most examples and information is missing** | solid | **no** |
| [html-to-markdown](results/html-to-markdown.md) | strip-tags vs raw | worse | tokens | **-86.2%** | -87.5% to -82.6% | 7 / 0 / 0 | **shorter page in most examples, but information is missing** | solid | **no** |
| [yek-packer](results/yek-packer.md) | yek vs cat-files | worse | tokens | **-1.2%** | -6.3% to -0.5% | 17 / 0 / 0 | **shorter text in most examples, but information is missing** | solid | yes |
| [yek-packer](results/yek-packer.md) | yek vs cat-squeeze | worse | tokens | **-1.1%** | -6.4% to -0.5% | 17 / 0 / 0 | **shorter text in most examples, but information is missing** | solid | yes |
| [difftastic-diff](results/difftastic-diff.md) | difft-inline vs git-diff | worse | tokens | **+10.0%** | +3.2% to +22.9% | 12 / 28 / 0 | **longer diff in most examples and information is missing** | solid | **no** |
| [difftastic-diff](results/difftastic-diff.md) | difft-inline vs git-diff-u0 | worse | tokens | **+52.3%** | +41.2% to +72.4% | 1 / 39 / 0 | **longer diff in most examples and information is missing** | solid | yes |
| [difftastic-diff](results/difftastic-diff.md) | difft-default vs git-diff | worse | tokens | **+27.0%** | +17.9% to +41.3% | 5 / 35 / 0 | **longer diff in most examples and information is missing** | solid | yes |
| [esbuild-minify](results/esbuild-minify.md) | minify vs raw | worse | tokens | **-49.5%** | -57.1% to -37.7% | 9 / 0 / 0 | **shorter text in most examples, but information is missing** | solid | **no** |
| [esbuild-minify](results/esbuild-minify.md) | minify-whitespace vs raw | worse | tokens | **-46.5%** | -54.5% to -35.0% | 9 / 0 / 0 | **shorter text in most examples, but information is missing** | solid | **no** |
| [esbuild-minify](results/esbuild-minify.md) | minify vs strip-indent | worse | tokens | **-45.2%** | -54.1% to -29.9% | 9 / 0 / 0 | **shorter text in most examples, but information is missing** | solid | **no** |
| [ast-grep-outline](results/ast-grep-outline.md) | outline vs raw | worse | tokens | **-91.6%** | -93.4% to -89.2% | 16 / 0 / 0 | **shorter text in most examples, but information is missing** | solid | yes |
| [ast-grep-outline](results/ast-grep-outline.md) | outline vs grep-defs | worse | tokens | **-15.9%** | -34.0% to +39.9% | 13 / 3 / 0 | **saving not proven, but information is missing** | solid | nothing was proven |

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became one fifth smaller.
- **95% interval** is the range in which the typical change stays in 95 of 100 new random draws of the same items: a wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.
- **Survives all 28 questions** says whether the answer still counts after asking that many questions at once, because with many questions one can look proven by luck. It never changes a verdict, which depends on its own test only.

Over the whole benchmark, 28 comparisons were tested and 14 claim a saving, with or without quality. 6 of these also survive when all 28 questions are corrected together (Holm). At most about 0.6 of the 14 are expected to be false (Benjamini and Hochberg).
<!-- results:end -->

**How to read a row.** "Typical change" is a geometric mean, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became a fifth smaller. A saving counts as proven only when the whole interval is on the good side of zero, more items got better than chance explains, both token counters agree, and it still holds after all questions of that test are counted. "In most examples" is what a proven verdict claims. It is no promise for the average or for your bill.

**In plain words**

- **rtk** makes command output shorter, and part of that comes from leaving lines out. On everyday commands the saving is not proven. On large repositories and on failing test reports it is, but information is missing: all names of failing tests stay, and what a test printed does not.
- **TOON** makes JSON shorter and keeps every value. JSON without spaces already gives about half of that, and TOON is not proven to beat it.
- **ast-grep**, **esbuild** and **html-to-markdown** cut code and pages to a small part, and each loses some information on the way.
- **difftastic** makes most changes longer than `git diff` does. **yek** saves about one token in a hundred.

**What quality means depends on the test.**

| What the tool shortens | What counts as quality | What this check cannot see |
|---|---|---|
| Command output (rtk) | Facts of the original that are still visible: file names, line numbers, commit ids, names of failing tests | Whether the agent needed the missing ones, or asked for them |
| Files, pages and data in a shorter form | Names, changed lines, links or values that are still visible | Whether a model reads the shorter form equally well |
| Whole jobs of an agent (next) | Checks that the agent never sees: the finished code runs, or the answer has the right facts | Anything the checks do not try |

[The method](docs/METHOD.md#quality-comes-first) says how each check works.

These tools act on different things. Their percentages cannot be ranked against each other, and none of them is a cut in the total bill. [What the results mean](docs/FINDINGS.md) explains both points.

<a id="how-it-works"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-how-it-works-dark.svg">
  <img src="docs/assets/section-how-it-works-light.svg" alt="How it works" width="100%">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/diagram-flow-dark.svg">
  <img src="docs/assets/diagram-flow-light.svg" alt="How one case is measured. The case file pins its inputs. The text then comes from commands that are executed or from recordings that are read. A step refuses anything broken or unstable. Then everything is compared pair by pair, and the comparison writes the results and the chart." width="100%">
</picture>

1. **Pin.** Every input has a full commit or a SHA-256, so it cannot change after publication.
2. **Collect.** The same item goes through every arm: the original, a control and the tool.
3. **Refuse.** A command that fails, prints nothing or varies between runs stops the case. A crash would otherwise look like a great saving.
4. **Measure.** First quality: is the job done, or how many facts of the original are still there? Then size and cost.
5. **Compare.** Pair by pair, with an interval and a sign test, against the original and against the cheapest alternative. A saving counts only on the items whose quality was checked.
6. **Check the instrument.** The `calibration` case runs tools whose answer is known: one that does nothing, one that loses nothing and one that throws text away.

[The method](docs/METHOD.md) gives the reason for each step, the mistake it prevents and what it cannot prove.

<a id="run-it"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-run-it-dark.svg">
  <img src="docs/assets/section-run-it-light.svg" alt="Run it" width="100%">
</picture>

You need Linux on x86-64, git, Docker and Go 1.27, and nothing else: every measured tool is downloaded and checked by its hash. Keep about 6 GB of disk free, 3 GB for the inputs and the rest for the container image. No API key, no account, no cost: no AI model is called.

```sh
git clone https://github.com/versatile-sh/ai-tool-bench
cd ai-tool-bench
go run ./cmd/aibench verify
```

`verify` downloads the pinned inputs, measures everything again and compares each result file with the published one. It starts thousands of short containers, so it takes long on a small computer; `verify calibration` checks one case first. It ends with:

```text
<n> of <n> files identical to the published ones
```

One different byte makes it fail. The same command runs [in public on GitHub Actions](https://github.com/versatile-sh/ai-tool-bench/actions/workflows/verify.yml), on every change and once a week, on a machine that has nothing to do with the author's.

| Command | What it does |
|---|---|
| `go run ./cmd/aibench verify` | Measures again and fails on any difference |
| `go run ./cmd/aibench run` | Measures and rewrites `results/`, the chart and the table above |
| `go run ./cmd/aibench run rtk-commands` | The same for one case |
| `go run ./cmd/aibench settle` | Computes the statistics and the pages again from the stored texts, in seconds and without a container |
| `go run ./cmd/aibench speed rtk-commands` | Times each side of a case and saves the times. Time is the one number that differs between machines |

Cases run shell commands. They run in a container without a network and without your files, but a container is not a security sandbox: read a case from a stranger before you run it.

<a id="test-your-own-tool"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-test-your-own-tool-dark.svg">
  <img src="docs/assets/section-test-your-own-tool-light.svg" alt="Test your own tool" width="100%">
</picture>

Create `cases/<name>/case.toml`. This is a complete case for a tool that filters text:

```toml
id = "my-filter"
title = "my-filter on two logs"
question = "How much shorter is the log, and are the error codes still in it?"
limits = "Two short logs. Says nothing about long ones."
expect_items = 2
independent_items = "each log comes from another program"

[harness]
board = "Command output"
concept = "Send the same log through the filter and look for each error code of the original."
agent = "none: the commands run directly"
model = "none"
tasks = "2 logs of failed builds"
runs = "1 per log and side, because the output never changes"
isolation = "a new container for each run, no network, read-only inputs"
judge = "a program that looks for each error code in the shorter log"
quality = "Error codes still visible, exit code kept."
measured_by = "this benchmark; you can run it yourself"
measured_by_kind = "this-bench"
example = "build"

[source]
evidence = "executed"

[[arms]]
name = "raw"
role = "baseline"
run = "cat {file}"

[[arms]]
name = "my-filter"
role = "candidate"
run = "my-filter < {file}"

[[comparisons]]
arm = "my-filter"
against = "raw"
thesis = "my-filter makes a log smaller and keeps its error codes."

[[metrics]]
name = "tokens"

[[metrics]]
name = "tokens_cl100k"

[[items]]
id = "build"
file = "build.log"
facts = 'error (E\d+)'

[[items]]
id = "deploy"
file = "deploy.log"
facts = 'error (E\d+)'
```

A skill or a prompt has no output of its own: it changes what a model writes. For those, save the replies once in a file and measure the file. [Add a case](docs/ADD-A-CASE.md) covers this, and tools in any language.

<a id="development-and-tests"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-development-and-tests-dark.svg">
  <img src="docs/assets/section-development-and-tests-light.svg" alt="Development and tests" width="100%">
</picture>

```sh
mise run check
go run ./cmd/aibench selftest
```

| Path | Content |
|---|---|
| `cases/` | One folder per test. All knowledge about a specific tool lives here |
| `cmd/`, `internal/` | The engine. Contains no tool name |
| `results/` | Every number, per item, as JSON and as a page |
| `docs/` | [Method](docs/METHOD.md), [the weights](docs/WEIGHTS.md), [the intervals](docs/INTERVALS.md), [findings](docs/FINDINGS.md), [add a case](docs/ADD-A-CASE.md) |

Each test is named after the wrong conclusion it prevents.

<a id="security-notes"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-security-notes-dark.svg">
  <img src="docs/assets/section-security-notes-light.svg" alt="Security notes" width="100%">
</picture>

A case runs commands, inside a container without a network. A container is not a security sandbox: read a case from a stranger before you run it, like a script. To report a vulnerability, see [SECURITY.md](SECURITY.md).

<a id="contributing"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-contributing-dark.svg">
  <img src="docs/assets/section-contributing-light.svg" alt="Contributing" width="100%">
</picture>

See [CONTRIBUTING.md](CONTRIBUTING.md).

<a id="license"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-license-dark.svg">
  <img src="docs/assets/section-license-light.svg" alt="License" width="100%">
</picture>

[MIT](LICENSE). The measured tools and data keep their own licenses and are downloaded from their sources. The texts in `results/evidence` were printed by those tools.
