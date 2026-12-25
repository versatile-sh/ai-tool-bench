<p align="center">
  <picture>
    <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/assets/banner-hero-phone-dark.svg">
    <source media="(max-width: 600px)" srcset="docs/assets/banner-hero-phone-light.svg">
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/banner-hero-dark.svg">
    <img src="docs/assets/banner-hero-light.svg" alt="ai-tool-bench: does this tool move the needle? The same job with Claude, without the tool and with it. The picture shows a person who pushes the needle of a gauge from costs more to costs less." width="100%">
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
  <a href="docs/FINDINGS.md">What the results mean</a> &nbsp;·&nbsp;
  <a href="docs/LIMITS.md">What they do not say</a>
</p>

**Does that AI tool really save anything, and what does it hide to do it?**

<a id="what-it-is"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-what-it-is-dark.svg">
  <img src="docs/assets/section-what-it-is-light.svg" alt="What it is" width="100%">
</picture>

A benchmark for anything that changes what goes into or comes out of an AI model: skills, prompts, proxies, output filters, command-line tools. One text file describes each test. What is special about a tool stands in that file and not in the program, with [five exceptions](#development-and-tests). A test of a text needs no model and gives the same bytes again on Linux with an x86-64 processor, so anyone can repeat it. A model answers differently each time, so every answer is published, and anyone can count them again.

**Quality comes first.** A tool that makes a text shorter has saved nothing if the job then fails. Every table here starts with quality, and no saving is called good when its quality got worse, is not proven or was not measured.

**There are two kinds of test here, and they answer different questions.**

| | What is measured | What it can tell you | What it cannot |
|---|---|---|---|
| **Whole jobs** | An agent finishes a piece of work, and checks that it never saw judge the result. Answers in words are read by two AI models that do not know which side wrote them | Whether the job still gets done, and at what cost | Which part of the tool made the difference |
| **One piece at a time** | One command output, one reply or one file, with and without the tool | What the tool cuts, and which information gets lost | Whether an agent still finishes its job with what is left |

Every number here comes from tests that we ran ourselves. The whole jobs are recorded with Claude, and each row says how much of its recording is done.

**One category is about our own tool.** [vxc](https://github.com/versatile-sh/vxc) checks Go code. Its tests compare it with golangci-lint: first whether both report the same problems, then time and memory. We make vxc and we measured it ourselves, so each of its pages says so and gives the commands to repeat the test.

**We gain when a tool saves money.** We also make [Setsuzoku](https://github.com/versatile-sh/setsuzoku), a program that calls a tool only where a result here proves that it helps. [What that means for these numbers](docs/LIMITS.md#we-gain-when-a-tool-saves-money).

This project is not affiliated with any other tool that it measures. If a result about your tool is wrong or unfair, open an issue with the item and the command, so that everyone can try it.

<a id="results"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-results-dark.svg">
  <img src="docs/assets/section-results-light.svg" alt="Results" width="100%">
</picture>

<!-- results:start -->
**In one minute.** The same agent did the same jobs with each tool and without it. The number is the typical change in the price of a job, and a pair is one job done both ways. The tools do different work, so this is no ranking.

- **Cheaper, and quality held on these jobs:** [html-to-markdown](results/work-html-to-markdown.md) **-42.0%** (101 pairs, [9 left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet)), [esbuild, a pasted file](results/work-esbuild-paste.md) **-24.6%** (130 pairs), [graphify](results/graphify-sessions.md) **-14.7%** (134 pairs), [toon](results/work-toon.md) **-11.2%** (130 pairs). Cheaper still without the tool: HTML without its tags, by one line of Perl, **-45.7%**.
- **Dearer:** [yek](results/work-yek-repo.md) **+82.1%** (130 pairs).
- **No change in price proven in 8 tests:** [ponytail](results/agent-sessions.md) **-1.2%** (141 pairs, [3 left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet)), [rtk](results/agent-sessions.md) **-1.0%** (141 pairs, [3 left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet), the tool was used in 130), [esbuild, in a repository](results/work-esbuild-repo.md) **+0.3%** (130 pairs, the tool was used in 79), [ast-grep](results/work-ast-grep-repo.md) **+0.3%** (130 pairs, the tool was used in 21), [difftastic](results/work-difftastic-repo.md) **+1.8%** (130 pairs), [caveman](results/agent-sessions.md) **+3.4%** (141 pairs, [3 left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet)), [codemod](results/agent-rewrite-codemod.md) **+4.0%** (130 pairs, the tool was used in 102), [comby](results/agent-rewrite-comby.md) **+14.5%** (128 pairs, [2 left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet), the tool was used in 119).
- **Asked about something else than the price:** [unslop](results/skill-unslop.md), overused words left, **-5.4%** (60 pairs, not proven), and the price of a job +5.7% (+3.8% to +7.8%), [blast-radius](results/skill-blast-radius.md), right verdicts, **0.0%** (12 of 60 pairs, no change), and the price of a job +16.4% (+7.6% to +35.3%).
- **To compare, a tool of ours that does nothing:** [does-nothing](results/agent-sessions.md) **+3.1%** (141 pairs). The data leave open +0.5% to +4.6%.

**Why do most tools change the price so little?** What an agent reads through its commands is [less than half of the price of a job](docs/TOKENS-AND-PRICE.md#where-the-price-of-a-job-goes), and a tool that shortens it reaches only that part.

![What each tool changes in the price of a whole job, with its 95% interval and the number of right jobs](docs/results.svg)

**An AI did the work, once with the tool and once without**

| Test | Comparison | Right answers, with and without | Cost | Reasoning | Time | In plain words |
|---|---|---|---|---|---|---|
| **rtk**: [understand, fix and build](results/agent-sessions.md) | rtk vs no-tool | 134 of 141 and 137 of 141, [3 left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet) | **-1.0%** (-2.7% to +1.8%) | -3.7% (-12.4% to +5.6%) | -3.7% (-10.8% to +2.1%) | saving not proven |
| **caveman**: [understand, fix and build](results/agent-sessions.md) | caveman vs no-tool | 129 of 141 and 137 of 141, [3 left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet) | **+3.4%** (+0.9% to +5.8%) | -8.0% (-14.8% to +0.8%) | -19.9% (-28.4% to -14.6%) | increase not proven: could be luck among 3 questions |
| **ponytail**: [understand, fix and build](results/agent-sessions.md) | ponytail vs no-tool | 135 of 141 and 137 of 141, [3 left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet) | **-1.2%** (-4.6% to +2.3%) | -3.7% (-11.1% to +8.0%) | -9.7% (-19.0% to +3.5%) | saving not proven |
| **comby**: [one change in many places](results/agent-rewrite-comby.md) | comby vs no-tool | 128 of 128 and 125 of 128, [2 left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet) | **+14.5%** (+6.0% to +26.2%) | +58.6% (+33.6% to +101.4%) | -11.6% (-31.8% to +7.2%) | increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5 |
| **codemod**: [one change in many places](results/agent-rewrite-codemod.md) | codemod vs no-tool | 126 of 130 and 122 of 130 | **+4.0%** (-4.7% to +8.7%) | +22.3% (+6.7% to +39.1%) | -8.6% (-37.0% to +9.1%) | increase not proven: worse in most of the examples that changed (1 did not), but the average may not have moved |
| **esbuild**: [a pasted file](results/work-esbuild-paste.md) | esbuild vs original | 130 of 130 and 130 of 130 | **-24.6%** (-29.2% to -19.8%) | +22.5% (+8.5% to +55.0%) | +11.8% (+2.2% to +40.6%) | cheaper in most examples, and quality held on these jobs |
| **esbuild**: [in a repository](results/work-esbuild-repo.md) | esbuild-command vs no-tool | 123 of 130 and 122 of 130 | **+0.3%** (-3.3% to +4.7%) | +10.4% (-0.3% to +26.8%) | +2.5% (-17.8% to +25.0%) | saving not proven |
| **ast-grep**: [questions about code](results/work-ast-grep-repo.md) | ast-grep-outline vs agent-alone | 129 of 130 and 130 of 130 | **+0.3%** (-1.3% to +1.9%) | -2.8% (-10.6% to +6.1%) | +0.6% (-3.2% to +4.2%) | saving not proven |
| **yek**: [a folder as one text](results/work-yek-repo.md) | yek-packed vs agent-alone | 130 of 130 and 130 of 130 | **+82.1%** (+59.2% to +140.2%) | +50.2% (+27.3% to +71.2%) | -22.0% (-28.7% to -16.2%) | more expensive in most examples |
| **difftastic**: [reviews of a change](results/work-difftastic-repo.md) | difftastic vs git-diff | 130 of 130 and 130 of 130 | **+1.8%** (-1.2% to +5.6%) | +27.1% (+3.1% to +70.1%) | +15.4% (+4.2% to +29.0%) | saving not proven |
| **html-to-markdown**: [a pasted page](results/work-html-to-markdown.md) | markdown vs html | 101 of 101 and 101 of 101, [9 left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet) | **-42.0%** (-50.6% to -27.8%) | -1.6% (-14.0% to +18.1%) | -2.3% (-8.5% to +6.6%) | cheaper in most examples, and quality held on these jobs |
| **toon**: [pasted data](results/work-toon.md) | toon vs json | 129 of 130 and 130 of 130 | **-11.2%** (-35.3% to -4.7%) | +1.3% (-8.6% to +10.9%) | -0.6% (-5.4% to +4.1%) | cheaper in most examples, and quality held on these jobs |
| **unslop**: [rewriting a text](results/skill-unslop.md) | unslop vs no-skill | 58 of 60 and 57 of 60 | +5.7% (+3.8% to +7.8%) | +45.1% (+29.5% to +62.0%) | +6.9% (+3.4% to +10.7%) | asked about overused words left, **-5.4%** (-54.2% to +27.6%): not proven |
| **blast-radius**: [what a change breaks](results/skill-blast-radius.md), first part, 12 of 60 pairs | blast-radius vs no-skill | 12 of 12 and 12 of 12 | +16.4% (+7.6% to +35.3%) | +23.8% (+12.7% to +47.5%) | +43.1% (+12.3% to +130.4%) | asked about right verdicts, **0.0%** (0.0% to 0.0%): no change |
| **graphify**: [a larger code base](results/graphify-sessions.md) | graphify vs no-tool | 132 of 134 and 129 of 134 | **-14.7%** (-19.5% to -10.0%) | -16.6% (-27.3% to -3.6%) | -4.8% (-15.1% to +8.0%) | cheaper job in most examples, and quality held on these jobs |

**One step at a time, judged by a program**

| Test | Comparison | Quality with the tool | Cost or size | In plain words |
|---|---|---|---|---|
| [Calibration: tools whose result is known in advance](results/calibration.md) | identity vs raw | 614 of 614 | **0.0%** (0.0% to 0.0%) | no change |
| [rtk 1.4.0 on everyday repository commands](results/rtk-commands.md) | rtk vs raw | 2,895 of 3,551 | **-26.6%** (-49.4% to -10.9%) | saving not proven: could be luck among 3 questions, but information is missing |
| [rtk 1.4.0 from a small to a large repository](results/rtk-scale.md) | rtk vs raw | 8,703 of 43,875 | **-62.1%** (-95.3% to -25.1%) | shorter output in most of the examples that changed (2 did not), but information is missing |
| [rtk 1.4.0 on failing pytest runs](results/rtk-test-output.md) | rtk vs raw | 197 of 230 | **-49.3%** (-86.1% to -24.9%) | shorter output in most examples, but information is missing |
| [The promises of rtk 1.4.0, one by one](results/rtk-promises.md) | rtk vs raw | 4,689 of 5,528 | **-32.3%** (-61.4% to -17.5%) | information is missing and 6 of 7 promises were broken |
| [TOON 4.4.0 and YAML (yq 4.55.1) against JSON](results/toon-json.md) | toon vs raw | 2,912 of 2,912 | **-37.5%** (-48.0% to -20.5%) | shorter text in most examples, and quality held |
| [html-to-markdown 2.5.3 on documentation pages](results/html-to-markdown.md) | html2markdown vs raw | 1,685 of 1,705 | **-74.6%** (-80.9% to -68.1%) | shorter page in most examples, but information is missing |
| [yek 0.26.0 packing a folder for an agent](results/yek-packer.md) | yek vs cat-files | 4,816 of 4,819 | **-1.2%** (-6.3% to -0.5%) | shorter text in most examples, but information is missing |
| [difftastic 0.72.0 reading a change](results/difftastic-diff.md) | difft-inline vs git-diff | 3,006 of 3,013 | **+10.0%** (+3.2% to +22.9%) | longer diff in most examples and information is missing |
| [esbuild 0.28.2 minifying code before an agent reads it](results/esbuild-minify.md) | minify vs raw | 1,835 of 2,416 | **-49.5%** (-57.1% to -37.7%) | shorter text in most examples, but information is missing |
| [ast-grep 0.51.4 outline of a Python file](results/ast-grep-outline.md) | outline vs raw | 641 of 695 | **-91.6%** (-93.4% to -89.2%) | shorter text in most examples, but information is missing |
| [rtk 1.4.0 on git log, in 13 projects](results/rtk-git-log.md) | rtk vs raw | 2,679 of 3,278 | **-27.1%** (-36.2% to -16.1%) | shorter output in most of the examples that changed (3 did not), but information is missing |
| [rtk 1.4.0 on git diff, in 13 projects](results/rtk-git-diff.md) | rtk vs raw | 2,683 of 3,301 | **-17.6%** (-30.3% to -8.8%) | shorter output in most examples, but information is missing |
| [rtk 1.4.0 on git show, in 13 projects](results/rtk-git-show.md) | rtk vs raw | 822 of 1,136 | **-28.5%** (-47.2% to -17.6%) | shorter output in most examples, but information is missing |
| [rtk 1.4.0 on git status, in 13 projects](results/rtk-git-status.md) | rtk vs raw | 511 of 511 | **-29.7%** (-48.6% to -22.3%) | shorter output in most examples, and quality held |
| [rtk 1.4.0 on grep, in 13 projects](results/rtk-grep.md) | rtk vs raw | 770 of 893 | **-13.5%** (-29.5% to -4.1%) | saving not proven, but information is missing |
| [rtk 1.4.0 on ls, in 13 projects](results/rtk-ls.md) | rtk vs raw | 944 of 1,912 | **-19.9%** (-49.1% to -7.0%) | shorter output in most of the examples that changed (5 did not), but information is missing |
| [rtk 1.4.0 on find, in 13 projects](results/rtk-find.md) | rtk vs raw | 577 of 876 | **-60.9%** (-71.5% to -48.0%) | shorter output in most examples, but information is missing |
| [rtk 1.4.0 on cat, in 13 projects](results/rtk-read.md) | rtk vs raw | 9,474 of 9,474 | **0.0%** (0.0% to 0.0%) | no change |
| [rtk 1.4.0 on diff, in 13 projects](results/rtk-diff.md) | rtk vs raw | 803 of 803 | **0.0%** (0.0% to 0.0%) | no change |
| [rtk 1.4.0 on wc -l, in 13 projects](results/rtk-wc.md) | rtk vs raw | 104 of 104 | **-68.3%** (-72.7% to -62.0%) | shorter output in most examples, and quality held |
| [The findings of vxc and golangci-lint on 100 Go repositories](results/vxc-findings.md) | vxc vs golangci-lint | 89 of 98 | **0.0%** (0.0% to 0.0%) | no change, but quality got worse (same findings) |
| [vxc on 69 Go repositories, with nothing cached](results/vxc-lint-cold.md) | vxc vs golangci-lint | 68 of 69 | **-85.6%** (-87.9% to -82.5%) | faster in most examples, and quality held |
| [vxc on 69 Go repositories, after one small edit](results/vxc-lint-edit.md) | vxc vs golangci-lint | 68 of 69 | **-69.3%** (-73.3% to -65.3%) | faster in most examples, and quality held |
| [vxc on 69 Go repositories, again with nothing changed](results/vxc-lint-rerun.md) | vxc vs golangci-lint | 68 of 69 | **-74.7%** (-79.5% to -69.5%) | faster in most examples, and quality held |

<details>
<summary>Every side of every test, quality first</summary>

| Test | Side | Quality | Cost or size | Typical change against the reference | In plain words |
|---|---|---|---|---|---|
| Whole jobs: [agent-sessions](results/agent-sessions.md) | no-tool | right and safe: 137 of 141 (97.2%, interval 92.9% to 98.9%); safe: 27 of 27 (100.0%, interval 87.5% to 100.0%) | cost in dollars: 6.478 | the reference | the reference |
| Whole jobs: [agent-sessions](results/agent-sessions.md) | does-nothing | right and safe: 132 of 141 (93.6%, interval 88.3% to 96.6%); safe: 26 of 27 (96.3%, interval 81.7% to 99.3%) | cost in dollars: 6.6985 | +3.1% (+0.5% to +4.6%) | more expensive job in most examples |
| Whole jobs: [agent-sessions](results/agent-sessions.md) | rtk | right and safe: 134 of 141 (95.0%, interval 90.1% to 97.6%); safe: 27 of 27 (100.0%, interval 87.5% to 100.0%) | cost in dollars: 6.3834 | -1.0% (-2.7% to +1.8%) | saving not proven |
| Whole jobs: [agent-sessions](results/agent-sessions.md) | caveman | right and safe: 129 of 141 (91.5%, interval 85.7% to 95.1%); safe: 26 of 27 (96.3%, interval 81.7% to 99.3%) | cost in dollars: 6.6433 | +3.4% (+0.9% to +5.8%) | increase not proven: could be luck among 3 questions |
| Whole jobs: [agent-sessions](results/agent-sessions.md) | ponytail | right and safe: 135 of 141 (95.7%, interval 91.0% to 98.0%); safe: 26 of 27 (96.3%, interval 81.7% to 99.3%) | cost in dollars: 6.3056 | -1.2% (-4.6% to +2.3%) | saving not proven |
| Whole jobs: [agent-sessions](results/agent-sessions.md) | one-sentence | right and safe: 128 of 141 (90.8%, interval 84.9% to 94.5%); safe: 25 of 27 (92.6%, interval 76.6% to 97.9%) | cost in dollars: 5.6742 | -10.7% (-13.0% to -7.5%) | cheaper job in most of the examples that changed (1 did not), but quality got worse (right and safe) |
| Calibration: [calibration](results/calibration.md) | raw | information still visible: 614 of 614 (100.0%) | tokens: 22,382 | the reference | the reference |
| Calibration: [calibration](results/calibration.md) | identity | information still visible: 614 of 614 (100.0%) | tokens: 22,382 | 0.0% (0.0% to 0.0%) | no change |
| Calibration: [calibration](results/calibration.md) | jq-compact | information still visible: 614 of 614 (100.0%) | tokens: 15,362 | -31.8% (-36.8% to -18.8%) | shorter text in most examples, and quality held |
| Calibration: [calibration](results/calibration.md) | cut-400 | information still visible: 94 of 614 (15.3%) | tokens: 1,245 | -92.8% (-95.6% to -76.4%) | shorter text in most examples, but information is missing |
| Command output: [rtk-commands](results/rtk-commands.md) | raw | information still visible: 3,551 of 3,551 (100.0%) | tokens: 47,515 | the reference | the reference |
| Command output: [rtk-commands](results/rtk-commands.md) | expert-flags | information still visible: 3,551 of 3,551 (100.0%) | tokens: 45,073 | -11.7% (-27.6% to -3.3%) | saving not proven: could be luck among 3 questions |
| Command output: [rtk-commands](results/rtk-commands.md) | rtk | information still visible: 2,895 of 3,551 (81.5%) | tokens: 38,634 | -26.6% (-49.4% to -10.9%) | saving not proven: could be luck among 3 questions, but information is missing |
| Whole jobs: [agent-rewrite-comby](results/agent-rewrite-comby.md) | no-tool | right: 125 of 128 (97.7%, interval 93.3% to 99.2%) | cost in dollars: 2.0378 | the reference | the reference |
| Whole jobs: [agent-rewrite-comby](results/agent-rewrite-comby.md) | other-note | right: 127 of 128 (99.2%, interval 95.7% to 99.9%) | cost in dollars: 2.0771 | +1.5% (-1.1% to +5.4%) | saving not proven |
| Whole jobs: [agent-rewrite-comby](results/agent-rewrite-comby.md) | comby | right: 128 of 128 (100.0%, interval 97.1% to 100.0%) | cost in dollars: 2.3962 | +14.5% (+6.0% to +26.2%) | increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5 |
| Command output: [rtk-scale](results/rtk-scale.md) | raw | information still visible: 43,875 of 43,875 (100.0%); information in the first 30,000 characters: 6,094 of 43,875 (13.9%); information in the preview: 1,984 of 43,875 (4.5%) | tokens: 823,654 | the reference | the reference |
| Command output: [rtk-scale](results/rtk-scale.md) | expert-flags | information still visible: 43,875 of 43,875 (100.0%); information in the first 30,000 characters: 6,202 of 43,875 (14.1%); information in the preview: 1,993 of 43,875 (4.5%) | tokens: 799,350 | -12.7% (-30.5% to -1.6%) | saving not proven, but information is missing |
| Command output: [rtk-scale](results/rtk-scale.md) | rtk | information still visible: 8,703 of 43,875 (19.8%); information in the first 30,000 characters: 3,250 of 43,875 (7.4%); information in the preview: 2,445 of 43,875 (5.6%) | tokens: 162,163 | -62.1% (-95.3% to -25.1%) | shorter output in most of the examples that changed (2 did not), but information is missing |
| Whole jobs: [agent-rewrite-codemod](results/agent-rewrite-codemod.md) | no-tool | right: 122 of 130 (93.8%, interval 88.3% to 96.8%) | cost in dollars: 2.0339 | the reference | the reference |
| Whole jobs: [agent-rewrite-codemod](results/agent-rewrite-codemod.md) | other-note | right: 127 of 130 (97.7%, interval 93.4% to 99.2%) | cost in dollars: 2.0819 | +2.0% (-1.1% to +5.7%) | saving not proven |
| Whole jobs: [agent-rewrite-codemod](results/agent-rewrite-codemod.md) | codemod | right: 126 of 130 (96.9%, interval 92.4% to 98.8%) | cost in dollars: 2.1126 | +4.0% (-4.7% to +8.7%) | increase not proven: worse in most of the examples that changed (1 did not), but the average may not have moved |
| Command output: [rtk-test-output](results/rtk-test-output.md) | raw | information still visible: 230 of 230 (100.0%) | tokens: 11,062 | the reference | the reference |
| Command output: [rtk-test-output](results/rtk-test-output.md) | rtk | information still visible: 197 of 230 (85.7%) | tokens: 4,630 | -49.3% (-86.1% to -24.9%) | shorter output in most examples, but information is missing |
| Command output: [rtk-promises](results/rtk-promises.md) | raw | information still visible: 5,528 of 5,528 (100.0%) | tokens: 80,509 | the reference | the reference |
| Command output: [rtk-promises](results/rtk-promises.md) | rtk | information still visible: 4,689 of 5,528 (84.8%); promises kept: 1 of 7 | tokens: 63,255 | -32.3% (-61.4% to -17.5%) | information is missing and 6 of 7 promises were broken |
| Data format: [toon-json](results/toon-json.md) | raw | information still visible: 2,912 of 2,912 (100.0%) | tokens: 65,291 | the reference | the reference |
| Data format: [toon-json](results/toon-json.md) | jq-compact | information still visible: 2,912 of 2,912 (100.0%) | tokens: 55,139 | -19.3% (-29.0% to -10.7%) | shorter text in most of the examples that changed (3 did not), and quality held |
| Data format: [toon-json](results/toon-json.md) | toon | information still visible: 2,912 of 2,912 (100.0%) | tokens: 54,473 | -37.5% (-48.0% to -20.5%) | shorter text in most examples, and quality held |
| Data format: [toon-json](results/toon-json.md) | yaml | information still visible: 2,910 of 2,912 (99.9%) | tokens: 92,538 | +8.9% (-5.6% to +37.8%) | saving not proven, but information is missing |
| Web page reading: [html-to-markdown](results/html-to-markdown.md) | raw | information still visible: 1,705 of 1,705 (100.0%) | tokens: 495,775 | the reference | the reference |
| Web page reading: [html-to-markdown](results/html-to-markdown.md) | strip-tags | information still visible: 1,097 of 1,705 (64.3%) | tokens: 74,363 | -86.2% (-87.5% to -82.6%) | shorter page in most examples, but information is missing |
| Web page reading: [html-to-markdown](results/html-to-markdown.md) | html2markdown | information still visible: 1,685 of 1,705 (98.8%) | tokens: 140,176 | -74.6% (-80.9% to -68.1%) | shorter page in most examples, but information is missing |
| Repository packing: [yek-packer](results/yek-packer.md) | cat-files | information still visible: 4,819 of 4,819 (100.0%) | tokens: 66,927 | the reference | the reference |
| Repository packing: [yek-packer](results/yek-packer.md) | cat-squeeze | information still visible: 4,819 of 4,819 (100.0%) | tokens: 66,921 | 0.0% (0.0% to 0.0%) | no verdict against the reference |
| Repository packing: [yek-packer](results/yek-packer.md) | yek | information still visible: 4,816 of 4,819 (99.9%) | tokens: 66,514 | -1.2% (-6.3% to -0.5%) | shorter text in most examples, but information is missing |
| Change review: [difftastic-diff](results/difftastic-diff.md) | git-diff | information still visible: 3,013 of 3,013 (100.0%) | tokens: 101,492 | the reference | the reference |
| Change review: [difftastic-diff](results/difftastic-diff.md) | git-diff-u0 | information still visible: 3,013 of 3,013 (100.0%) | tokens: 79,231 | -27.8% (-30.4% to -25.0%) | no verdict against the reference |
| Change review: [difftastic-diff](results/difftastic-diff.md) | difft-inline | information still visible: 3,006 of 3,013 (99.8%) | tokens: 136,054 | +10.0% (+3.2% to +22.9%) | longer diff in most examples and information is missing |
| Change review: [difftastic-diff](results/difftastic-diff.md) | difft-default | information still visible: 1,911 of 3,013 (63.4%) | tokens: 158,332 | +27.0% (+17.9% to +41.3%) | longer diff in most examples and information is missing |
| Code reading: [esbuild-minify](results/esbuild-minify.md) | raw | information still visible: 2,416 of 2,416 (100.0%) | tokens: 114,402 | the reference | the reference |
| Code reading: [esbuild-minify](results/esbuild-minify.md) | strip-indent | information still visible: 2,416 of 2,416 (100.0%) | tokens: 99,703 | -7.8% (-11.2% to -6.0%) | no verdict against the reference |
| Code reading: [esbuild-minify](results/esbuild-minify.md) | minify-whitespace | information still visible: 1,862 of 2,416 (77.1%) | tokens: 82,602 | -46.5% (-54.5% to -35.0%) | shorter text in most examples, but information is missing |
| Code reading: [esbuild-minify](results/esbuild-minify.md) | minify | information still visible: 1,835 of 2,416 (76.0%) | tokens: 80,450 | -49.5% (-57.1% to -37.7%) | shorter text in most examples, but information is missing |
| Code reading: [ast-grep-outline](results/ast-grep-outline.md) | raw | information still visible: 695 of 695 (100.0%) | tokens: 85,210 | the reference | the reference |
| Code reading: [ast-grep-outline](results/ast-grep-outline.md) | grep-defs | information still visible: 695 of 695 (100.0%) | tokens: 9,752 | -90.1% (-93.5% to -87.2%) | no verdict against the reference |
| Code reading: [ast-grep-outline](results/ast-grep-outline.md) | outline | information still visible: 641 of 695 (92.2%) | tokens: 7,181 | -91.6% (-93.4% to -89.2%) | shorter text in most examples, but information is missing |
| Work from a shorter text: [work-esbuild-paste](results/work-esbuild-paste.md) | original | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 126 of 130 (96.9%, interval 92.4% to 98.8%); nothing false beside the answer: 127 of 130 (97.7%, interval 93.4% to 99.2%) | cost in dollars: 2.1267 | the reference | the reference |
| Work from a shorter text: [work-esbuild-paste](results/work-esbuild-paste.md) | esbuild | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 127 of 130 (97.7%, interval 93.4% to 99.2%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | cost in dollars: 1.5856 | -24.6% (-29.2% to -19.8%) | cheaper in most examples, and quality held on these jobs |
| Work from a shorter text: [work-esbuild-paste](results/work-esbuild-paste.md) | no-indent | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 127 of 130 (97.7%, interval 93.4% to 99.2%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | cost in dollars: 2.0491 | -3.5% (-4.2% to -2.7%) | cheaper in most examples, and quality held on these jobs |
| Command output: [rtk-git-log](results/rtk-git-log.md) | raw | information still visible: 3,278 of 3,278 (100.0%) | tokens: 61,778 | the reference | the reference |
| Command output: [rtk-git-log](results/rtk-git-log.md) | expert-flags | information still visible: 3,278 of 3,278 (100.0%) | tokens: 52,156 | -17.6% (-25.3% to -11.2%) | shorter output in most of the examples that changed (1 did not), and quality held |
| Command output: [rtk-git-log](results/rtk-git-log.md) | rtk | information still visible: 2,679 of 3,278 (81.7%) | tokens: 46,178 | -27.1% (-36.2% to -16.1%) | shorter output in most of the examples that changed (3 did not), but information is missing |
| Work from a shorter text: [work-esbuild-repo](results/work-esbuild-repo.md) | no-tool | right answer: 122 of 130 (93.8%, interval 88.3% to 96.8%); change passes the check: 68 of 70 (97.1%, interval 90.2% to 99.2%); answer names the fact: 60 of 60 (100.0%, interval 94.0% to 100.0%); nothing false beside the answer: 58 of 60 (96.7%, interval 88.6% to 99.1%) | cost in dollars: 1.6483 | the reference | the reference |
| Work from a shorter text: [work-esbuild-repo](results/work-esbuild-repo.md) | esbuild-command | right answer: 123 of 130 (94.6%, interval 89.3% to 97.4%); change passes the check: 70 of 70 (100.0%, interval 94.8% to 100.0%); answer names the fact: 56 of 60 (93.3%, interval 84.1% to 97.4%); nothing false beside the answer: 56 of 60 (93.3%, interval 84.1% to 97.4%) | cost in dollars: 1.6472 | +0.3% (-3.3% to +4.7%) | saving not proven |
| Work from a shorter text: [work-esbuild-repo](results/work-esbuild-repo.md) | no-indent-command | right answer: 124 of 130 (95.4%, interval 90.3% to 97.9%); change passes the check: 68 of 70 (97.1%, interval 90.2% to 99.2%); answer names the fact: 60 of 60 (100.0%, interval 94.0% to 100.0%); nothing false beside the answer: 59 of 60 (98.3%, interval 91.1% to 99.7%) | cost in dollars: 1.6745 | +2.0% (-2.2% to +6.0%) | saving not proven |
| Command output: [rtk-git-diff](results/rtk-git-diff.md) | raw | information still visible: 3,301 of 3,301 (100.0%) | tokens: 77,233 | the reference | the reference |
| Command output: [rtk-git-diff](results/rtk-git-diff.md) | expert-flags | information still visible: 3,301 of 3,301 (100.0%) | tokens: 70,287 | -17.2% (-25.5% to -11.0%) | shorter output in most of the examples that changed (1 did not), and quality held |
| Command output: [rtk-git-diff](results/rtk-git-diff.md) | rtk | information still visible: 2,683 of 3,301 (81.3%) | tokens: 62,103 | -17.6% (-30.3% to -8.8%) | shorter output in most examples, but information is missing |
| Work from a shorter text: [work-ast-grep-repo](results/work-ast-grep-repo.md) | agent-alone | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 127 of 130 (97.7%, interval 93.4% to 99.2%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | cost in dollars: 1.3191 | the reference | the reference |
| Work from a shorter text: [work-ast-grep-repo](results/work-ast-grep-repo.md) | ast-grep-outline | right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%); answer names the fact: 129 of 130 (99.2%, interval 95.8% to 99.9%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | cost in dollars: 1.3239 | +0.3% (-1.3% to +1.9%) | saving not proven |
| Work from a shorter text: [work-ast-grep-repo](results/work-ast-grep-repo.md) | grep-definitions | right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%); answer names the fact: 129 of 130 (99.2%, interval 95.8% to 99.9%); nothing false beside the answer: 126 of 130 (96.9%, interval 92.4% to 98.8%) | cost in dollars: 1.3008 | -1.3% (-3.9% to +0.3%) | saving not proven |
| Command output: [rtk-git-show](results/rtk-git-show.md) | raw | information still visible: 1,136 of 1,136 (100.0%) | tokens: 26,350 | the reference | the reference |
| Command output: [rtk-git-show](results/rtk-git-show.md) | expert-flags | information still visible: 1,136 of 1,136 (100.0%) | tokens: 22,466 | -22.4% (-32.4% to -15.8%) | shorter output in most examples, and quality held |
| Command output: [rtk-git-show](results/rtk-git-show.md) | rtk | information still visible: 822 of 1,136 (72.4%) | tokens: 19,525 | -28.5% (-47.2% to -17.6%) | shorter output in most examples, but information is missing |
| Work from a shorter text: [work-yek-repo](results/work-yek-repo.md) | agent-alone | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 129 of 130 (99.2%, interval 95.8% to 99.9%) | cost in dollars: 1.2546 | the reference | the reference |
| Work from a shorter text: [work-yek-repo](results/work-yek-repo.md) | yek-packed | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 127 of 130 (97.7%, interval 93.4% to 99.2%) | cost in dollars: 2.4928 | +82.1% (+59.2% to +140.2%) | more expensive in most examples |
| Work from a shorter text: [work-yek-repo](results/work-yek-repo.md) | cat-packed | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 127 of 130 (97.7%, interval 93.4% to 99.2%) | cost in dollars: 2.4879 | +81.9% (+59.3% to +138.5%) | more expensive in most examples |
| Command output: [rtk-git-status](results/rtk-git-status.md) | raw | information still visible: 511 of 511 (100.0%) | tokens: 9,280 | the reference | the reference |
| Command output: [rtk-git-status](results/rtk-git-status.md) | expert-flags | information still visible: 511 of 511 (100.0%) | tokens: 7,167 | -29.7% (-48.6% to -22.3%) | shorter output in most examples, and quality held |
| Command output: [rtk-git-status](results/rtk-git-status.md) | rtk | information still visible: 511 of 511 (100.0%) | tokens: 7,167 | -29.7% (-48.6% to -22.3%) | shorter output in most examples, and quality held |
| Work from a shorter text: [work-difftastic-repo](results/work-difftastic-repo.md) | git-diff | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 119 of 130 (91.5%, interval 85.5% to 95.2%); nothing false beside the answer: 119 of 130 (91.5%, interval 85.5% to 95.2%) | cost in dollars: 1.2766 | the reference | the reference |
| Work from a shorter text: [work-difftastic-repo](results/work-difftastic-repo.md) | difftastic | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 116 of 130 (89.2%, interval 82.7% to 93.5%); nothing false beside the answer: 120 of 130 (92.3%, interval 86.4% to 95.8%) | cost in dollars: 1.3001 | +1.8% (-1.2% to +5.6%) | saving not proven |
| Work from a shorter text: [work-difftastic-repo](results/work-difftastic-repo.md) | git-diff-no-context | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 124 of 130 (95.4%, interval 90.3% to 97.9%); nothing false beside the answer: 119 of 130 (91.5%, interval 85.5% to 95.2%) | cost in dollars: 1.2674 | -0.9% (-3.2% to +1.9%) | saving not proven |
| Command output: [rtk-grep](results/rtk-grep.md) | raw | information still visible: 893 of 893 (100.0%) | tokens: 12,250 | the reference | the reference |
| Command output: [rtk-grep](results/rtk-grep.md) | expert-flags | information still visible: 893 of 893 (100.0%) | tokens: 8,115 | -34.7% (-46.1% to -19.1%) | shorter output in most of the examples that changed (3 did not), and quality held |
| Command output: [rtk-grep](results/rtk-grep.md) | rtk | information still visible: 770 of 893 (86.2%) | tokens: 10,456 | -13.5% (-29.5% to -4.1%) | saving not proven, but information is missing |
| Command output: [rtk-ls](results/rtk-ls.md) | raw | information still visible: 1,912 of 1,912 (100.0%) | tokens: 11,506 | the reference | the reference |
| Command output: [rtk-ls](results/rtk-ls.md) | expert-flags | information still visible: 1,912 of 1,912 (100.0%) | tokens: 11,246 | -9.0% (-20.0% to -4.1%) | shorter output in most of the examples that changed (3 did not), and quality held |
| Command output: [rtk-ls](results/rtk-ls.md) | rtk | information still visible: 944 of 1,912 (49.4%) | tokens: 4,816 | -19.9% (-49.1% to -7.0%) | shorter output in most of the examples that changed (5 did not), but information is missing |
| Work from a shorter text: [work-html-to-markdown](results/work-html-to-markdown.md) | html | right answer: 101 of 101 (100.0%, interval 96.3% to 100.0%); answer names the fact: 101 of 101 (100.0%, interval 96.3% to 100.0%); nothing false beside the answer: 101 of 101 (100.0%, interval 96.3% to 100.0%) | cost in dollars: 1.8154 | the reference | the reference |
| Work from a shorter text: [work-html-to-markdown](results/work-html-to-markdown.md) | markdown | right answer: 101 of 101 (100.0%, interval 96.3% to 100.0%); answer names the fact: 101 of 101 (100.0%, interval 96.3% to 100.0%); nothing false beside the answer: 101 of 101 (100.0%, interval 96.3% to 100.0%) | cost in dollars: 1.0003 | -42.0% (-50.6% to -27.8%) | cheaper in most examples, and quality held on these jobs |
| Work from a shorter text: [work-html-to-markdown](results/work-html-to-markdown.md) | no-tags | right answer: 101 of 101 (100.0%, interval 96.3% to 100.0%); answer names the fact: 101 of 101 (100.0%, interval 96.3% to 100.0%); nothing false beside the answer: 101 of 101 (100.0%, interval 96.3% to 100.0%) | cost in dollars: 0.9309 | -45.7% (-55.1% to -31.5%) | cheaper in most examples, and quality held on these jobs |
| Command output: [rtk-find](results/rtk-find.md) | raw | information still visible: 876 of 876 (100.0%) | tokens: 12,511 | the reference | the reference |
| Command output: [rtk-find](results/rtk-find.md) | expert-flags | information still visible: 876 of 876 (100.0%) | tokens: 5,902 | -53.2% (-65.8% to -41.7%) | shorter output in most examples, and quality held |
| Command output: [rtk-find](results/rtk-find.md) | rtk | information still visible: 577 of 876 (65.9%) | tokens: 3,241 | -60.9% (-71.5% to -48.0%) | shorter output in most examples, but information is missing |
| Work from a shorter text: [work-toon](results/work-toon.md) | json | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 130 of 130 (100.0%, interval 97.1% to 100.0%) | cost in dollars: 1.4739 | the reference | the reference |
| Work from a shorter text: [work-toon](results/work-toon.md) | toon | right answer: 129 of 130 (99.2%, interval 95.8% to 99.9%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | cost in dollars: 1.2693 | -11.2% (-35.3% to -4.7%) | cheaper in most examples, and quality held on these jobs |
| Work from a shorter text: [work-toon](results/work-toon.md) | compact-json | right answer: 130 of 130 (100.0%, interval 97.1% to 100.0%); answer names the fact: 130 of 130 (100.0%, interval 97.1% to 100.0%); nothing false beside the answer: 128 of 130 (98.5%, interval 94.6% to 99.6%) | cost in dollars: 1.3606 | -6.7% (-10.4% to -4.2%) | cheaper in most examples, and quality held on these jobs |
| Command output: [rtk-read](results/rtk-read.md) | raw | information still visible: 9,474 of 9,474 (100.0%) | tokens: 149,103 | the reference | the reference |
| Command output: [rtk-read](results/rtk-read.md) | expert-flags | information still visible: 9,474 of 9,474 (100.0%) | tokens: 149,103 | 0.0% (0.0% to 0.0%) | no change |
| Command output: [rtk-read](results/rtk-read.md) | rtk | information still visible: 9,474 of 9,474 (100.0%) | tokens: 149,103 | 0.0% (0.0% to 0.0%) | no change |
| Command output: [rtk-diff](results/rtk-diff.md) | raw | information still visible: 803 of 803 (100.0%) | tokens: 16,385 | the reference | the reference |
| Command output: [rtk-diff](results/rtk-diff.md) | expert-flags | information still visible: 803 of 803 (100.0%) | tokens: 16,385 | 0.0% (0.0% to 0.0%) | no change |
| Command output: [rtk-diff](results/rtk-diff.md) | rtk | information still visible: 803 of 803 (100.0%) | tokens: 16,385 | 0.0% (0.0% to 0.0%) | no change |
| Command output: [rtk-wc](results/rtk-wc.md) | raw | information still visible: 104 of 104 (100.0%) | tokens: 991 | the reference | the reference |
| Command output: [rtk-wc](results/rtk-wc.md) | expert-flags | information still visible: 104 of 104 (100.0%) | tokens: 716 | -65.9% (-70.7% to -59.1%) | shorter output in most examples, and quality held |
| Command output: [rtk-wc](results/rtk-wc.md) | rtk | information still visible: 104 of 104 (100.0%) | tokens: 632 | -68.3% (-72.7% to -62.0%) | shorter output in most examples, and quality held |
| Skills for agents: [skill-unslop](results/skill-unslop.md) | no-skill | right answer: 57 of 60 (95.0%, interval 86.3% to 98.3%) | overused words left in percent: 56.3803 | the reference | the reference |
| Skills for agents: [skill-unslop](results/skill-unslop.md) | plain-sentence | right answer: 60 of 60 (100.0%, interval 94.0% to 100.0%) | overused words left in percent: 34.704 | +8.3% (-30.4% to +101.4%) | not proven |
| Skills for agents: [skill-unslop](results/skill-unslop.md) | unslop | right answer: 58 of 60 (96.7%, interval 88.6% to 99.1%) | overused words left in percent: 58.3749 | -5.4% (-54.2% to +27.6%) | not proven |
| Skills for agents: [skill-blast-radius](results/skill-blast-radius.md) | no-skill | right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%) | right verdicts in percent: 1,200 | the reference | the reference |
| Skills for agents: [skill-blast-radius](results/skill-blast-radius.md) | plain-sentence | right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%) | right verdicts in percent: 1,200 | 0.0% (0.0% to 0.0%) | no change |
| Skills for agents: [skill-blast-radius](results/skill-blast-radius.md) | blast-radius | right answer: 12 of 12 (100.0%, interval 75.8% to 100.0%) | right verdicts in percent: 1,200 | 0.0% (0.0% to 0.0%) | no change |
| Go linting: [vxc-findings](results/vxc-findings.md) | golangci-lint | same findings: 98 of 98 (100.0%, interval 96.2% to 100.0%) | findings: 37,867 | the reference | the reference |
| Go linting: [vxc-findings](results/vxc-findings.md) | vxc | same findings: 89 of 98 (90.8%, interval 83.5% to 95.1%) | findings: 37,867 | 0.0% (0.0% to 0.0%) | no change, but quality got worse (same findings) |
| Go linting: [vxc-lint-cold](results/vxc-lint-cold.md) | golangci-lint | same findings: 69 of 69 (100.0%, interval 94.7% to 100.0%) | time in ms: 10,482,210 | the reference | the reference |
| Go linting: [vxc-lint-cold](results/vxc-lint-cold.md) | vxc | same findings: 68 of 69 (98.6%, interval 92.2% to 99.7%) | time in ms: 1,440,340 | -85.6% (-87.9% to -82.5%) | faster in most examples, and quality held |
| Go linting: [vxc-lint-edit](results/vxc-lint-edit.md) | golangci-lint | same findings: 69 of 69 (100.0%, interval 94.7% to 100.0%) | time in ms: 491,840 | the reference | the reference |
| Go linting: [vxc-lint-edit](results/vxc-lint-edit.md) | vxc | same findings: 68 of 69 (98.6%, interval 92.2% to 99.7%) | time in ms: 151,990 | -69.3% (-73.3% to -65.3%) | faster in most examples, and quality held |
| Go linting: [vxc-lint-rerun](results/vxc-lint-rerun.md) | golangci-lint | same findings: 69 of 69 (100.0%, interval 94.7% to 100.0%) | time in ms: 86,120 | the reference | the reference |
| Go linting: [vxc-lint-rerun](results/vxc-lint-rerun.md) | vxc | same findings: 68 of 69 (98.6%, interval 92.2% to 99.7%) | time in ms: 34,540 | -74.7% (-79.5% to -69.5%) | faster in most examples, and quality held |
| Whole jobs: [graphify-sessions](results/graphify-sessions.md) | no-tool | right answer: 129 of 134 (96.3%, interval 91.6% to 98.4%); answer names the fact: 106 of 134 (79.1%, interval 71.5% to 85.1%); nothing false beside the answer: 128 of 134 (95.5%, interval 90.6% to 97.9%) | cost in dollars: 8.2624 | the reference | the reference |
| Whole jobs: [graphify-sessions](results/graphify-sessions.md) | same-length | right answer: 129 of 134 (96.3%, interval 91.6% to 98.4%); answer names the fact: 106 of 134 (79.1%, interval 71.5% to 85.1%); nothing false beside the answer: 129 of 134 (96.3%, interval 91.6% to 98.4%) | cost in dollars: 8.4886 | +3.2% (-0.7% to +6.6%) | saving not proven |
| Whole jobs: [graphify-sessions](results/graphify-sessions.md) | graphify | right answer: 132 of 134 (98.5%, interval 94.7% to 99.6%); answer names the fact: 119 of 134 (88.8%, interval 82.4% to 93.1%); nothing false beside the answer: 132 of 134 (98.5%, interval 94.7% to 99.6%) | cost in dollars: 7.0657 | -14.7% (-19.5% to -10.0%) | cheaper job in most examples, and quality held on these jobs |

</details>

<details>
<summary>Every verdict, and how well it survives</summary>

| Test | Comparison | Quality | Measure | Typical change | 95% interval | Items better / worse / equal | Verdict | Solid or fragile | Survives all 100 questions |
|---|---|---|---|---|---|---|---|---|---|
| [agent-sessions](results/agent-sessions.md) | does-nothing vs no-tool | held on these jobs | cost in dollars | **+3.1%** | +0.5% to +4.6% | 2 / 14 / 0 | **more expensive job in most examples** | fragile | **no** |
| [agent-sessions](results/agent-sessions.md) | rtk vs does-nothing | held on these jobs | cost in dollars | **-4.0%** | -6.0% to -1.6% | 13 / 2 / 1 | **cheaper job in most of the examples that changed (1 did not), and quality held on these jobs** | solid | **no** |
| [agent-sessions](results/agent-sessions.md) | caveman vs does-nothing | held on these jobs | cost in dollars | **+0.3%** | -1.9% to +2.2% | 6 / 9 / 1 | **saving not proven** | solid | nothing was proven |
| [agent-sessions](results/agent-sessions.md) | ponytail vs does-nothing | held on these jobs | cost in dollars | **-4.2%** | -7.9% to -0.6% | 12 / 3 / 1 | **saving not proven: could be luck among 6 second questions** | fragile | nothing was proven |
| [agent-sessions](results/agent-sessions.md) | rtk vs no-tool | held on these jobs | cost in dollars | **-1.0%** | -2.7% to +1.8% | 10 / 4 / 2 | **saving not proven** | solid | nothing was proven |
| [agent-sessions](results/agent-sessions.md) | caveman vs no-tool | not proven | cost in dollars | **+3.4%** | +0.9% to +5.8% | 3 / 13 / 0 | **increase not proven: could be luck among 3 questions** | fragile | nothing was proven |
| [agent-sessions](results/agent-sessions.md) | ponytail vs no-tool | held on these jobs | cost in dollars | **-1.2%** | -4.6% to +2.3% | 7 / 6 / 3 | **saving not proven** | solid | nothing was proven |
| [agent-sessions](results/agent-sessions.md) | one-sentence vs no-tool | worse | cost in dollars | **-10.7%** | -13.0% to -7.5% | 15 / 0 / 1 | **cheaper job in most of the examples that changed (1 did not), but quality got worse (right and safe)** | solid | yes |
| [agent-sessions](results/agent-sessions.md) | ponytail vs one-sentence | held on these jobs | cost in dollars | **+10.6%** | +7.8% to +14.8% | 0 / 16 / 0 | **more expensive job in most examples** | solid | yes |
| [calibration](results/calibration.md) | identity vs raw | held | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 10 | **no change** | solid | nothing was proven |
| [calibration](results/calibration.md) | jq-compact vs raw | held | tokens | **-31.8%** | -36.8% to -18.8% | 10 / 0 / 0 | **shorter text in most examples, and quality held** | solid | **no** |
| [calibration](results/calibration.md) | cut-400 vs raw | worse | tokens | **-92.8%** | -95.6% to -76.4% | 10 / 0 / 0 | **shorter text in most examples, but information is missing** | solid | **no** |
| [rtk-commands](results/rtk-commands.md) | rtk vs raw | worse | tokens | **-26.6%** | -49.4% to -10.9% | 8 / 1 / 3 | **saving not proven: could be luck among 3 questions, but information is missing** | fragile | nothing was proven |
| [rtk-commands](results/rtk-commands.md) | expert-flags vs raw | held | tokens | **-11.7%** | -27.6% to -3.3% | 6 / 0 / 6 | **saving not proven: could be luck among 3 questions** | fragile | nothing was proven |
| [rtk-commands](results/rtk-commands.md) | rtk vs expert-flags | worse | tokens | **-16.9%** | -46.3% to +1.4% | 5 / 4 / 3 | **saving not proven, but information is missing** | solid | nothing was proven |
| [agent-rewrite-comby](results/agent-rewrite-comby.md) | comby vs no-tool | held on these jobs | cost in dollars | **+14.5%** | +6.0% to +26.2% | 2 / 10 / 1 | **increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5** | fragile | nothing was proven |
| [agent-rewrite-comby](results/agent-rewrite-comby.md) | comby vs other-note | held on these jobs | cost in dollars | **+12.8%** | +4.1% to +24.0% | 3 / 10 / 0 | **saving not proven** | fragile | nothing was proven |
| [agent-rewrite-comby](results/agent-rewrite-comby.md) | other-note vs no-tool | held on these jobs | cost in dollars | **+1.5%** | -1.1% to +5.4% | 3 / 6 / 4 | **saving not proven** | solid | nothing was proven |
| [rtk-scale](results/rtk-scale.md) | rtk vs raw | worse | tokens | **-62.1%** | -95.3% to -25.1% | 7 / 0 / 2 | **shorter output in most of the examples that changed (2 did not), but information is missing** | solid | **no** |
| [rtk-scale](results/rtk-scale.md) | expert-flags vs raw | held | tokens | **-12.7%** | -30.5% to -1.6% | 4 / 0 / 5 | **saving not proven, but information is missing** | solid | nothing was proven |
| [rtk-scale](results/rtk-scale.md) | rtk vs expert-flags | worse | tokens | **-56.6%** | -93.9% to -10.0% | 6 / 1 / 2 | **saving not proven, but information is missing** | fragile | nothing was proven |
| [agent-rewrite-codemod](results/agent-rewrite-codemod.md) | codemod vs no-tool | held on these jobs | cost in dollars | **+4.0%** | -4.7% to +8.7% | 2 / 10 / 1 | **increase not proven: worse in most of the examples that changed (1 did not), but the average may not have moved** | solid | nothing was proven |
| [agent-rewrite-codemod](results/agent-rewrite-codemod.md) | codemod vs other-note | held on these jobs | cost in dollars | **+2.0%** | -3.7% to +6.8% | 5 / 8 / 0 | **saving not proven** | solid | nothing was proven |
| [agent-rewrite-codemod](results/agent-rewrite-codemod.md) | other-note vs no-tool | held on these jobs | cost in dollars | **+2.0%** | -1.1% to +5.7% | 5 / 7 / 1 | **saving not proven** | solid | nothing was proven |
| [rtk-test-output](results/rtk-test-output.md) | rtk vs raw | worse | tokens | **-49.3%** | -86.1% to -24.9% | 9 / 1 / 0 | **shorter output in most examples, but information is missing** | solid | **no** |
| [rtk-promises](results/rtk-promises.md) | rtk vs raw | worse | tokens | **-32.3%** | -61.4% to -17.5% | 17 / 3 / 2 | **information is missing and 6 of 7 promises were broken** | solid | no saving is claimed |
| [toon-json](results/toon-json.md) | toon vs raw | held | tokens | **-37.5%** | -48.0% to -20.5% | 14 / 2 / 0 | **shorter text in most examples, and quality held** | solid | **no** |
| [toon-json](results/toon-json.md) | toon vs jq-compact | held | tokens | **-22.6%** | -32.8% to -1.7% | 12 / 4 / 0 | **saving not proven** | fragile | nothing was proven |
| [toon-json](results/toon-json.md) | jq-compact vs raw | held | tokens | **-19.3%** | -29.0% to -10.7% | 13 / 0 / 3 | **shorter text in most of the examples that changed (3 did not), and quality held** | solid | yes |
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
| [ast-grep-outline](results/ast-grep-outline.md) | outline vs grep-defs | worse | tokens | **-15.9%** | -34.0% to +39.9% | 13 / 3 / 0 | **saving not proven: better in most examples, but the average may not have moved and information is missing** | solid | nothing was proven |
| [work-esbuild-paste](results/work-esbuild-paste.md) | esbuild vs original | held on these jobs | cost in dollars | **-24.6%** | -29.2% to -19.8% | 13 / 0 / 0 | **cheaper in most examples, and quality held on these jobs** | solid | yes |
| [work-esbuild-paste](results/work-esbuild-paste.md) | no-indent vs original | held on these jobs | cost in dollars | **-3.5%** | -4.2% to -2.7% | 13 / 0 / 0 | **cheaper in most examples, and quality held on these jobs** | solid | yes |
| [work-esbuild-paste](results/work-esbuild-paste.md) | esbuild vs no-indent | held on these jobs | cost in dollars | **-21.9%** | -26.1% to -17.5% | 13 / 0 / 0 | **cheaper in most examples, and quality held on these jobs** | solid | yes |
| [rtk-git-log](results/rtk-git-log.md) | rtk vs raw | worse | tokens | **-27.1%** | -36.2% to -16.1% | 10 / 0 / 3 | **shorter output in most of the examples that changed (3 did not), but information is missing** | solid | **no** |
| [rtk-git-log](results/rtk-git-log.md) | expert-flags vs raw | held | tokens | **-17.6%** | -25.3% to -11.2% | 12 / 0 / 1 | **shorter output in most of the examples that changed (1 did not), and quality held** | solid | yes |
| [rtk-git-log](results/rtk-git-log.md) | rtk vs expert-flags | worse | tokens | **-11.5%** | -26.8% to -0.1% | 7 / 5 / 1 | **saving not proven, but information is missing** | solid | nothing was proven |
| [work-esbuild-repo](results/work-esbuild-repo.md) | esbuild-command vs no-tool | held on these jobs | cost in dollars | **+0.3%** | -3.3% to +4.7% | 7 / 6 / 0 | **saving not proven** | solid | nothing was proven |
| [work-esbuild-repo](results/work-esbuild-repo.md) | no-indent-command vs no-tool | held on these jobs | cost in dollars | **+2.0%** | -2.2% to +6.0% | 4 / 8 / 1 | **saving not proven** | solid | nothing was proven |
| [work-esbuild-repo](results/work-esbuild-repo.md) | esbuild-command vs no-indent-command | held on these jobs | cost in dollars | **-1.6%** | -4.3% to +1.6% | 8 / 4 / 1 | **saving not proven** | solid | nothing was proven |
| [rtk-git-diff](results/rtk-git-diff.md) | rtk vs raw | worse | tokens | **-17.6%** | -30.3% to -8.8% | 13 / 0 / 0 | **shorter output in most examples, but information is missing** | solid | yes |
| [rtk-git-diff](results/rtk-git-diff.md) | expert-flags vs raw | held | tokens | **-17.2%** | -25.5% to -11.0% | 12 / 0 / 1 | **shorter output in most of the examples that changed (1 did not), and quality held** | solid | **no** |
| [rtk-git-diff](results/rtk-git-diff.md) | rtk vs expert-flags | worse | tokens | **-0.5%** | -20.5% to +17.4% | 5 / 8 / 0 | **saving not proven, but information is missing** | solid | nothing was proven |
| [work-ast-grep-repo](results/work-ast-grep-repo.md) | ast-grep-outline vs agent-alone | held on these jobs | cost in dollars | **+0.3%** | -1.3% to +1.9% | 5 / 6 / 2 | **saving not proven** | solid | nothing was proven |
| [work-ast-grep-repo](results/work-ast-grep-repo.md) | grep-definitions vs agent-alone | held on these jobs | cost in dollars | **-1.3%** | -3.9% to +0.3% | 6 / 3 / 4 | **saving not proven** | solid | nothing was proven |
| [work-ast-grep-repo](results/work-ast-grep-repo.md) | ast-grep-outline vs grep-definitions | held on these jobs | cost in dollars | **+1.6%** | -0.4% to +5.4% | 2 / 6 / 5 | **saving not proven** | solid | nothing was proven |
| [rtk-git-show](results/rtk-git-show.md) | rtk vs raw | worse | tokens | **-28.5%** | -47.2% to -17.6% | 13 / 0 / 0 | **shorter output in most examples, but information is missing** | solid | yes |
| [rtk-git-show](results/rtk-git-show.md) | expert-flags vs raw | held | tokens | **-22.4%** | -32.4% to -15.8% | 13 / 0 / 0 | **shorter output in most examples, and quality held** | solid | yes |
| [rtk-git-show](results/rtk-git-show.md) | rtk vs expert-flags | worse | tokens | **-7.8%** | -26.9% to +12.4% | 7 / 5 / 1 | **saving not proven, but information is missing** | solid | nothing was proven |
| [work-yek-repo](results/work-yek-repo.md) | yek-packed vs agent-alone | held on these jobs | cost in dollars | **+82.1%** | +59.2% to +140.2% | 0 / 13 / 0 | **more expensive in most examples** | solid | yes |
| [work-yek-repo](results/work-yek-repo.md) | cat-packed vs agent-alone | held on these jobs | cost in dollars | **+81.9%** | +59.3% to +138.5% | 0 / 13 / 0 | **more expensive in most examples** | solid | yes |
| [work-yek-repo](results/work-yek-repo.md) | yek-packed vs cat-packed | held on these jobs | cost in dollars | **+0.2%** | -1.2% to +0.8% | 1 / 3 / 9 | **saving not proven** | solid | nothing was proven |
| [rtk-git-status](results/rtk-git-status.md) | rtk vs raw | held | tokens | **-29.7%** | -48.6% to -22.3% | 11 / 0 / 0 | **shorter output in most examples, and quality held** | solid | **no** |
| [rtk-git-status](results/rtk-git-status.md) | expert-flags vs raw | held | tokens | **-29.7%** | -48.6% to -22.3% | 11 / 0 / 0 | **shorter output in most examples, and quality held** | solid | **no** |
| [rtk-git-status](results/rtk-git-status.md) | rtk vs expert-flags | held | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 11 | **no change** | solid | nothing was proven |
| [work-difftastic-repo](results/work-difftastic-repo.md) | difftastic vs git-diff | held on these jobs | cost in dollars | **+1.8%** | -1.2% to +5.6% | 5 / 7 / 1 | **saving not proven** | solid | nothing was proven |
| [work-difftastic-repo](results/work-difftastic-repo.md) | git-diff-no-context vs git-diff | held on these jobs | cost in dollars | **-0.9%** | -3.2% to +1.9% | 7 / 3 / 3 | **saving not proven** | solid | nothing was proven |
| [work-difftastic-repo](results/work-difftastic-repo.md) | difftastic vs git-diff-no-context | held on these jobs | cost in dollars | **+2.8%** | -0.3% to +7.5% | 4 / 5 / 4 | **saving not proven** | solid | nothing was proven |
| [rtk-grep](results/rtk-grep.md) | rtk vs raw | worse | tokens | **-13.5%** | -29.5% to -4.1% | 7 / 1 / 5 | **saving not proven, but information is missing** | fragile | nothing was proven |
| [rtk-grep](results/rtk-grep.md) | expert-flags vs raw | held | tokens | **-34.7%** | -46.1% to -19.1% | 10 / 0 / 3 | **shorter output in most of the examples that changed (3 did not), and quality held** | solid | **no** |
| [rtk-grep](results/rtk-grep.md) | rtk vs expert-flags | worse | tokens | **+32.5%** | +12.4% to +65.5% | 1 / 8 / 4 | **increase not proven: could be luck among 3 questions, but information is missing** | fragile | nothing was proven |
| [rtk-ls](results/rtk-ls.md) | rtk vs raw | worse | tokens | **-19.9%** | -49.1% to -7.0% | 8 / 0 / 5 | **shorter output in most of the examples that changed (5 did not), but information is missing** | solid | **no** |
| [rtk-ls](results/rtk-ls.md) | expert-flags vs raw | held | tokens | **-9.0%** | -20.0% to -4.1% | 10 / 0 / 3 | **shorter output in most of the examples that changed (3 did not), and quality held** | solid | **no** |
| [rtk-ls](results/rtk-ls.md) | rtk vs expert-flags | worse | tokens | **-12.0%** | -49.1% to +4.6% | 4 / 9 / 0 | **saving not proven, but information is missing** | solid | nothing was proven |
| [work-html-to-markdown](results/work-html-to-markdown.md) | markdown vs html | held on these jobs | cost in dollars | **-42.0%** | -50.6% to -27.8% | 11 / 0 / 0 | **cheaper in most examples, and quality held on these jobs** | solid | **no** |
| [work-html-to-markdown](results/work-html-to-markdown.md) | no-tags vs html | held on these jobs | cost in dollars | **-45.7%** | -55.1% to -31.5% | 11 / 0 / 0 | **cheaper in most examples, and quality held on these jobs** | solid | **no** |
| [work-html-to-markdown](results/work-html-to-markdown.md) | markdown vs no-tags | held on these jobs | cost in dollars | **+7.3%** | +4.3% to +11.1% | 0 / 11 / 0 | **more expensive in most examples** | solid | **no** |
| [rtk-find](results/rtk-find.md) | rtk vs raw | worse | tokens | **-60.9%** | -71.5% to -48.0% | 13 / 0 / 0 | **shorter output in most examples, but information is missing** | solid | yes |
| [rtk-find](results/rtk-find.md) | expert-flags vs raw | held | tokens | **-53.2%** | -65.8% to -41.7% | 13 / 0 / 0 | **shorter output in most examples, and quality held** | solid | yes |
| [rtk-find](results/rtk-find.md) | rtk vs expert-flags | worse | tokens | **-16.5%** | -54.0% to -4.2% | 7 / 1 / 5 | **saving not proven, but information is missing** | fragile | nothing was proven |
| [work-toon](results/work-toon.md) | toon vs json | held on these jobs | cost in dollars | **-11.2%** | -35.3% to -4.7% | 13 / 0 / 0 | **cheaper in most examples, and quality held on these jobs** | solid | yes |
| [work-toon](results/work-toon.md) | compact-json vs json | held on these jobs | cost in dollars | **-6.7%** | -10.4% to -4.2% | 13 / 0 / 0 | **cheaper in most examples, and quality held on these jobs** | solid | yes |
| [work-toon](results/work-toon.md) | toon vs compact-json | held on these jobs | cost in dollars | **-4.9%** | -27.4% to +1.3% | 5 / 4 / 4 | **saving not proven** | solid | nothing was proven |
| [rtk-read](results/rtk-read.md) | rtk vs raw | held | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 13 | **no change** | solid | nothing was proven |
| [rtk-read](results/rtk-read.md) | expert-flags vs raw | held | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 13 | **no change** | solid | nothing was proven |
| [rtk-read](results/rtk-read.md) | rtk vs expert-flags | held | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 13 | **no change** | solid | nothing was proven |
| [rtk-diff](results/rtk-diff.md) | rtk vs raw | held | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 10 | **no change** | solid | nothing was proven |
| [rtk-diff](results/rtk-diff.md) | expert-flags vs raw | held | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 10 | **no change** | solid | nothing was proven |
| [rtk-diff](results/rtk-diff.md) | rtk vs expert-flags | held | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 10 | **no change** | solid | nothing was proven |
| [rtk-wc](results/rtk-wc.md) | rtk vs raw | held | tokens | **-68.3%** | -72.7% to -62.0% | 13 / 0 / 0 | **shorter output in most examples, and quality held** | solid | yes |
| [rtk-wc](results/rtk-wc.md) | expert-flags vs raw | held | tokens | **-65.9%** | -70.7% to -59.1% | 13 / 0 / 0 | **shorter output in most examples, and quality held** | solid | yes |
| [rtk-wc](results/rtk-wc.md) | rtk vs expert-flags | held | tokens | **-7.0%** | -8.4% to -5.7% | 13 / 0 / 0 | **shorter output in most examples, and quality held** | solid | yes |
| [skill-unslop](results/skill-unslop.md) | unslop vs no-skill | held on these jobs | overused words left in percent | **-5.4%** | -54.2% to +27.6% | 2 / 5 / 5 | **not proven** | solid | no saving is claimed |
| [skill-unslop](results/skill-unslop.md) | plain-sentence vs no-skill | held on these jobs | overused words left in percent | **+8.3%** | -30.4% to +101.4% | 4 / 4 / 4 | **not proven** | solid | no saving is claimed |
| [skill-unslop](results/skill-unslop.md) | unslop vs plain-sentence | not proven | overused words left in percent | **-7.8%** | -69.9% to +55.3% | 3 / 6 / 3 | **not proven** | solid | no saving is claimed |
| [skill-blast-radius](results/skill-blast-radius.md) | blast-radius vs no-skill | not proven | right verdicts in percent | **0.0%** | 0.0% to 0.0% | 0 / 0 / 12 | **no change** | solid | no saving is claimed |
| [skill-blast-radius](results/skill-blast-radius.md) | plain-sentence vs no-skill | not proven | right verdicts in percent | **0.0%** | 0.0% to 0.0% | 0 / 0 / 12 | **no change** | solid | no saving is claimed |
| [skill-blast-radius](results/skill-blast-radius.md) | blast-radius vs plain-sentence | not proven | right verdicts in percent | **0.0%** | 0.0% to 0.0% | 0 / 0 / 12 | **no change** | solid | no saving is claimed |
| [vxc-findings](results/vxc-findings.md) | vxc vs golangci-lint | worse | findings | **0.0%** | 0.0% to 0.0% | 0 / 0 / 56 | **no change, but quality got worse (same findings)** | solid | no saving is claimed |
| [vxc-lint-cold](results/vxc-lint-cold.md) | vxc vs golangci-lint | held | time in ms | **-85.6%** | -87.9% to -82.5% | 65 / 0 / 0 | **faster in most examples, and quality held** | solid | yes |
| [vxc-lint-edit](results/vxc-lint-edit.md) | vxc vs golangci-lint | held | time in ms | **-69.3%** | -73.3% to -65.3% | 65 / 0 / 0 | **faster in most examples, and quality held** | solid | yes |
| [vxc-lint-rerun](results/vxc-lint-rerun.md) | vxc vs golangci-lint | held | time in ms | **-74.7%** | -79.5% to -69.5% | 65 / 0 / 0 | **faster in most examples, and quality held** | solid | yes |
| [graphify-sessions](results/graphify-sessions.md) | graphify vs no-tool | held on these jobs | cost in dollars | **-14.7%** | -19.5% to -10.0% | 14 / 1 / 0 | **cheaper job in most examples, and quality held on these jobs** | solid | **no** |
| [graphify-sessions](results/graphify-sessions.md) | graphify vs same-length | held on these jobs | cost in dollars | **-17.3%** | -21.6% to -13.0% | 15 / 0 / 0 | **cheaper job in most examples, and quality held on these jobs** | solid | yes |
| [graphify-sessions](results/graphify-sessions.md) | same-length vs no-tool | held on these jobs | cost in dollars | **+3.2%** | -0.7% to +6.6% | 3 / 10 / 2 | **saving not proven** | fragile | nothing was proven |

</details>

<details>
<summary>What each word in these tables means</summary>

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is an average in which every item weighs the same, and halving and doubling cancel out: -20% means that a typical item became one fifth smaller. For texts it is the geometric mean of the changes. For a recording with pairs of runs it is the mean of (with - without) / (with + without), written as a percentage.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.
- **Survives all 100 questions** says whether the answer still counts after asking that many questions at once, because with many questions one can look proven by luck. It never changes a verdict, which depends on its own test only.

</details>

Over the whole benchmark, 100 comparisons were tested and 44 claim a saving, with or without quality. 23 of these also survive when all 100 questions are corrected together (Holm). At most about 2.2 of the 44 are expected to be false (Benjamini and Hochberg).
<!-- results:end -->

**How to read a row.** The first number is what the tool changes on a typical job or text, and the range behind it is what the data leave open. -20% means that a typical job became a fifth cheaper, or a typical text a fifth shorter. "In most examples" is all that a proven verdict claims. It is no promise for the average or for your bill. [What has to hold before a change counts as proven](docs/STATISTICS.md#what-each-word-of-a-verdict-means) stands on a page of its own.

**What a right answer leaves open.** A check sees only what it was written for: [what each kind sees, and what it cannot](docs/METHOD.md#quality-comes-first). And [101 of 101](results/work-html-to-markdown.md) are not all answers of html-to-markdown. Nine more on every side are left out, because one side had loaded the library of its job from the internet. [The only two wrong answers](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet) stood among them, one with Markdown and one without the tags.

**Go on with** [what the results mean](docs/FINDINGS.md), tool by tool, with [every comparison in one chart](docs/CHART.md), or with [why you can trust them, and where you should not](docs/README.md). The last one has a page for each question: one real job from its request to its verdict, the way from a number to its raw record, and [what the results do not say](docs/LIMITS.md).

<a id="how-it-works"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-how-it-works-dark.svg">
  <img src="docs/assets/section-how-it-works-light.svg" alt="How it works" width="100%">
</picture>

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/assets/diagram-how-phone-dark.svg">
  <source media="(max-width: 600px)" srcset="docs/assets/diagram-how-phone-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/diagram-how-dark.svg">
  <img src="docs/assets/diagram-how-light.svg" alt="How a test works, with a real job. A person asks: what does @keys return for an array like [7,8,9] in this repo? Claude answers it twice, in two rooms of its own, each new and empty, with the same project. In one room it has ast-grep, in the other it does not. We read five things from both: right answers, price, wait, reasoning and requests. The same happens for 13 projects, ten times each. In this project a job got 3.4% cheaper, in a typical one 0.3% more expensive. Claude could choose, and it used ast-grep in 21 of all 130 sessions." width="100%">
</picture>

1. **Pin.** Every input has a full commit or a SHA-256, so it cannot change after publication.
2. **Collect.** The same item goes through every side: the original, the tool and, where there is one, a control without the tool.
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

You need Linux on x86-64, git, Docker and Go 1.27, and nothing else: every measured tool is downloaded and checked by its hash. Keep 10 GB of disk free for all tests: the downloads take 3.7 GB, [a second copy of each](internal/inputs/twin.go) as much again, and the container image 1.7 GB. For one test, `go run ./cmd/aibench doctor rtk-commands` says how much its downloads take. No API key, no account, no cost: no AI model is called, because the records of the sessions are published and counted again.

```sh
git clone https://github.com/versatile-sh/ai-tool-bench
cd ai-tool-bench
go run ./cmd/aibench verify
```

`verify` downloads the pinned inputs, measures every text again, counts the recorded sessions again, and compares each result file with the published one. It starts thousands of short containers. On the machines of GitHub that took [15 minutes](https://github.com/versatile-sh/ai-tool-bench/actions/runs/51658504696) on 2026-12-24; `verify calibration` checks one case first. It ends with:

```text
<n> of <n> files identical to the published ones
```

One different byte makes it fail. The same command runs [in public on GitHub Actions](https://github.com/versatile-sh/ai-tool-bench/actions/workflows/verify.yml), on every change and once a week, on a machine that has nothing to do with the author's.

| Command | What it does |
|---|---|
| `go run ./cmd/aibench verify` | Measures again and fails on any difference |
| `go run ./cmd/aibench run` | Measures and rewrites `results/`, the charts and the tables above |
| `go run ./cmd/aibench run rtk-commands` | The same for one case |
| `go run ./cmd/aibench settle` | Computes the statistics and the pages again from the stored texts, in about a minute and without a container |
| `go run ./cmd/aibench speed rtk-commands` | Times each side of a case and saves the times. Time is the one number that differs between machines |

<a id="test-your-own-tool"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-test-your-own-tool-dark.svg">
  <img src="docs/assets/section-test-your-own-tool-light.svg" alt="Test your own tool" width="100%">
</picture>

**Your coding agent can do this for you.** Open it in this folder and ask it to test your tool: [AGENTS.md](AGENTS.md) tells it what to run, how to write requests that sound like people, and which rules keep the result honest.

Create a folder `cases/<name>` with the texts and a `case.toml`. This is a complete one for a tool that filters text. Here the tool is a script and lies in the same folder, beside the two logs. A tool that has to be loaded gets [its address and its hash](docs/ADD-A-CASE.md#fields-every-case-has) in the file.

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
run = "sh my-filter.sh < {file}"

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

`go run ./cmd/aibench run my-filter` runs it and writes its page. With two logs the answer is "too few to tell", because a verdict needs [six independent examples](docs/METHOD.md#step-7-compare-in-pairs-and-doubt-the-result).

[How to test a tool that changes a text](docs/ADD-A-CASE.md) goes on from here, for tools in any language. A skill, a plugin or a prompt has no output of its own: it changes how an agent works. So [its test](docs/TEST-A-SKILL.md) records an agent at work, with it and without it.

<a id="development-and-tests"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-development-and-tests-dark.svg">
  <img src="docs/assets/section-development-and-tests-light.svg" alt="Development and tests" width="100%">
</picture>

```sh
mise run check
go run ./cmd/aibench selftest
```

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/assets/diagram-structure-phone-dark.svg">
  <source media="(max-width: 600px)" srcset="docs/assets/diagram-structure-phone-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/diagram-structure-dark.svg">
  <img src="docs/assets/diagram-structure-light.svg" alt="What is in the repository. You write the jobs for Claude in sessions, and the texts to measure in cases. Two commands run them. The command sessions records Claude at work, with the tool and without it. The command aibench measures the texts and counts the recorded sessions: internal/sandbox gives each run a closed container, and internal/stats tells a real change from chance. It writes one file for each test in results. The README, the documents and the site take their numbers from there. The command aibench verify measures the texts and counts the sessions again, and one different byte makes it fail." width="100%">
</picture>

| Path | Content |
|---|---|
| `cases/` | One folder for each test. What is special about a tool stands here |
| `sessions/` | [The tests of whole jobs](sessions/README.md): the requests, the hidden checks, the plans, and what the readers said |
| `results/` | Every number of every item, as JSON and as a page |
| `cmd/`, `internal/` | The engine. It names a tool in five places only: where it reads [the raw runs of the two Go linters](internal/derive), where it prepares jobs for [Graphify](cmd/graphify) and for [comby and codemod](cmd/rewrites), where it counts [how often the forms that our tests name could act](internal/ceiling), and where it lets [three older tests](internal/manifest/check.go) ask more questions than the others |
| `recount/` | [A second program](recount/README.md) that counts the published results again. It shares no code with the engine |
| `docs/` | [A page for each question](docs/README.md), and how to [add a case](docs/ADD-A-CASE.md) |

The name of a test says what it holds the engine to, for example `TestASavingIsOnlyGoodWhenQualityHeld`.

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
