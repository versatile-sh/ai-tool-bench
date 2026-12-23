# ai-tool-bench

**Does that AI tool really save anything, and what does it hide to do it?**

A benchmark for anything that changes what goes into or comes out of an AI model: skills, prompts, proxies, output filters, command-line tools. The engine knows no tool by name. Each test is one text file, and anyone can run it again and get the same bytes.

[Results](#results) · [Run it](#run-it) · [Test your own tool](#test-your-own-tool) · [How it works](#how-it-works) · [Why each step exists](docs/METHOD.md) · [What the results mean](docs/FINDINGS.md)

## Results

![Typical change of each comparison, with its 95% interval](docs/results.svg)

<!-- results:start -->
| Case | Comparison | Metric | Typical change | 95% interval | Better / worse / equal | Information still visible | Verdict |
|---|---|---|---|---|---|---|---|
| [calibration](results/calibration.md) | identity vs raw | tokens | **0.0%** | 0.0% to 0.0% | 0 / 0 / 10 | 614 of 614 (100.0%) | no change |
| [calibration](results/calibration.md) | jq-compact vs raw | tokens | **-31.8%** | -36.3% to -26.5% | 10 / 0 / 0 | 614 of 614 (100.0%) | improves |
| [calibration](results/calibration.md) | cut-400 vs raw | tokens | **-92.8%** | -95.4% to -87.9% | 10 / 0 / 0 | 94 of 614 (15.3%) | improves, but hides information |
| [rtk-commands](results/rtk-commands.md) | rtk vs raw | tokens | **-23.4%** | -35.9% to -10.3% | 10 / 1 / 9 | 1832 of 2188 (83.7%) | improves, but hides information |
| [rtk-test-output](results/rtk-test-output.md) | rtk vs raw | tokens | **-48.8%** | -61.8% to -35.6% | 29 / 1 / 0 | 33 of 33 (100.0%) | improves |
| [caveman-replies](results/caveman-replies.md) | answer-concisely vs no-instruction | tokens | **-37.4%** | -43.2% to -31.2% | 10 / 0 / 0 | not measured | improves |
| [caveman-replies](results/caveman-replies.md) | caveman vs no-instruction | tokens | **-41.0%** | -46.5% to -35.2% | 10 / 0 / 0 | not measured | improves |
| [caveman-replies](results/caveman-replies.md) | caveman vs answer-concisely | tokens | **-5.7%** | -12.5% to +1.7% | 5 / 5 / 0 | not measured | not proven |
| [caveman-replies](results/caveman-replies.md) | ultracave vs answer-concisely | tokens | **-38.8%** | -45.4% to -32.7% | 10 / 0 / 0 | not measured | improves |
| [caveman-replies](results/caveman-replies.md) | megacave vs answer-concisely | tokens | **-15.4%** | -24.5% to -5.9% | 9 / 1 / 0 | not measured | improves |
| [ponytail-agentic](results/ponytail-agentic.md) | ponytail-4 vs no-skill | lines | **-47.7%** | -58.3% to -35.8% | 31 / 2 / 5 | not measured | improves |
| [ponytail-agentic](results/ponytail-agentic.md) | ponytail-5 vs no-skill | lines | **-52.6%** | -62.8% to -40.8% | 30 / 3 / 5 | not measured | improves |
| [ponytail-agentic](results/ponytail-agentic.md) | ponytail-5 vs ponytail-4 | lines | **-8.6%** | -14.8% to -3.1% | 20 / 7 / 12 | not measured | improves |
| [ponytail-controls](results/ponytail-controls.md) | one-sentence vs no-skill | lines | **-34.0%** | -56.6% to -12.1% | 11 / 1 / 0 | not measured | improves |
| [ponytail-controls](results/ponytail-controls.md) | caveman vs no-skill | lines | **-12.0%** | -22.8% to -2.5% | 8 / 1 / 3 | not measured | improves |
| [ponytail-controls](results/ponytail-controls.md) | ponytail vs no-skill | lines | **-50.7%** | -72.2% to -21.4% | 11 / 0 / 1 | not measured | improves |
| [ponytail-controls](results/ponytail-controls.md) | ponytail vs one-sentence | lines | **-25.3%** | -47.0% to -4.8% | 8 / 4 / 0 | not measured | not proven |
<!-- results:end -->

**How to read a row.** "Typical change" is the average ratio over all items: -20% means the text is usually a fifth shorter. "Improves" needs two things at once: the whole interval is on the good side of zero, and more items got better than chance explains. "Hides information" means facts present in the original text are absent from the shorter one.

### In plain words

- **rtk** makes command output shorter, and part of that comes from leaving lines out. On 20 everyday commands, 10 got shorter, 9 stayed the same size and 1 grew by three tokens. Five long listings lost entries; rtk prints a command that brings them back. On failing test reports it cut about half and kept every failing test name.
- **caveman** makes replies about 41% shorter than no instruction at all. The two words "Answer concisely." already give 37%. The difference between the two is not proven on this data.
- **ponytail** cuts about half of the code an agent writes, and the project's published numbers follow from its own table: all seven claims checked here match. Against a one-sentence instruction it is ahead, but 12 tasks are too few to prove it.

These three tools act on different things (command output, replies, code). Their percentages cannot be ranked against each other, and none of them is a cut in the total bill. [What the results mean](docs/FINDINGS.md) explains both points.

## Run it

You need Linux on x86-64, [uv](https://docs.astral.sh/uv/), git and Node.js. No API key, no account, no cost: no AI model is called.

```sh
git clone https://github.com/javabetatester/ai-tool-bench
cd ai-tool-bench
uv run aibench verify
```

`verify` downloads the pinned inputs, measures everything again and compares each result file with the published one. It ends with:

```text
14 of 14 files identical to the published ones
```

One different byte makes it fail. The same command runs [in public on GitHub Actions](https://github.com/javabetatester/ai-tool-bench/actions/workflows/verify.yml), on every change and once a week, on a machine that has nothing to do with the author's.

| Command | What it does |
|---|---|
| `uv run aibench verify` | Measures again and fails on any difference |
| `uv run aibench run` | Measures and rewrites `results/`, the chart and the table above |
| `uv run aibench run rtk-commands` | The same for one case |
| `uv run aibench record plan.toml` | Records the replies of any command, to be measured later |

Cases run shell commands. They get an empty home folder and a clean environment, but not a security sandbox: read a case from a stranger before you run it.

## Test your own tool

Create `cases/<name>/case.toml`. This is a complete case for a tool that filters text:

```toml
id = "my-filter"
title = "my-filter on two logs"
question = "How much shorter is the log, and are the error codes still in it?"
limits = "Two short logs. Says nothing about long ones."
expect_items = 2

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

[[metrics]]
name = "tokens"

[[items]]
id = "build"
file = "build.log"
facts = 'error (E\d+)'

[[items]]
id = "deploy"
file = "deploy.log"
facts = 'error (E\d+)'
```

A skill or a prompt has no output of its own: it changes what a model writes. For those, record the replies once with `aibench record` and measure the recording. [Add a case](docs/ADD-A-CASE.md) covers this, published tables, custom metrics and tools in any language.

## How it works

```mermaid
flowchart LR
  A[Case file] --> B[Fetch pinned inputs]
  B --> C{Where does the text come from?}
  C -->|executed| D[Run each command 3 times]
  C -->|recorded| E[Read saved replies]
  C -->|published| F[Read a public table]
  D --> G[Refuse anything broken or unstable]
  E --> G
  F --> H
  G --> H[Compare pair by pair]
  H --> I[Results, chart, claims]
```

1. **Pin.** Every input has a full commit or a SHA-256, so it cannot change after publication.
2. **Collect.** The same item goes through every arm: the original, a control and the tool.
3. **Refuse.** A command that fails, prints nothing or varies between runs stops the case. A crash would otherwise look like a great saving.
4. **Measure.** Size, and how many facts of the original are still there.
5. **Compare.** Pair by pair, with an interval and a sign test, against the original and against the cheapest alternative.
6. **Check the instrument.** The `calibration` case runs tools whose answer is known: one that does nothing, one that loses nothing and one that throws text away.

[The method](docs/METHOD.md) gives the reason for each step, the mistake it prevents and what it cannot prove.

## Repository map

| Path | Content |
|---|---|
| `cases/` | One folder per test. All knowledge about a specific tool lives here |
| `aibench/` | The engine. Contains no tool name except the reading order of the report |
| `results/` | Every number, per item, as JSON and as a page |
| `docs/` | [Method](docs/METHOD.md), [findings](docs/FINDINGS.md), [add a case](docs/ADD-A-CASE.md) |
| `tests/` | Each test is named after the wrong conclusion it prevents |

## Independence

This project is not affiliated with rtk, caveman or ponytail. If a result about your tool is wrong or unfair, open an issue with the item and the command: the fix is one line in a case file and everyone can check it.

## License

[MIT](LICENSE). The measured tools and data keep their own licenses and are downloaded from their sources, not copied here.
