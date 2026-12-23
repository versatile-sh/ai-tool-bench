# Add a case

A case is one folder with one `case.toml`. The engine needs no change. Pick the row that fits:

| Your tool | Evidence | Example to copy |
|---|---|---|
| Transforms text or replaces a command: filter, proxy, formatter, in any language | `executed` | [`rtk-commands`](../cases/rtk-commands/case.toml) |
| Changes what a model writes: skill, prompt, system message, model setting | `recorded` | [`caveman-replies`](../cases/caveman-replies/case.toml) |
| Already has a public table of results | `published` | [`ponytail-agentic`](../cases/ponytail-agentic/case.toml) |

Then run `uv run aibench run <id>`, read `results/<id>.md`, and run `uv run aibench run` to refresh the README.

## Fields every case has

| Field | Meaning | Why it is required |
|---|---|---|
| `id`, `title` | The id equals the folder name | Links and files are derived from it |
| `question` | What you want to know, in one sentence | A number without a question gets read as the answer to another one |
| `limits` | What the case cannot show | The author knows it best, and it is printed on the result page |
| `expect_items` | How many items must be read | Catches a pattern that silently skips rows |
| `[[arms]]` | `name` and `role`: `baseline`, `control` or `candidate` | Facts are extracted from the baseline |
| `[[comparisons]]` | `arm` and `against` | Comparisons are declared, not picked after seeing the numbers |
| `[[metrics]]` | `tokens`, `tokens_cl100k`, `bytes`, `lines`, or your own | The first one goes to the README |

Optional fields:

- `better = "higher"` on a metric where more is better.
- `[inputs.<name>]` to download something: `kind = "git"` with `url`, `commit` and `depth`; `kind = "archive"` (a tar file) or `kind = "file"` with `url` and `sha256`.
- `[[claims]]` to check a published number.
- `[[overhead]]` and `[[economics]]` to count what the tool itself adds.

## A tool that runs

In `run`, `{field}` is replaced by the field of the item, and `$INPUT_NAME` is the folder of the input called `name`.

- `source.cwd` names the input to run in. Without it, the command runs in the case folder.
- `source.path` lists inputs to add to `PATH`.
- `source.requires` lists programs that must already be installed.
- `facts` on an item is a regular expression with one group, matched line by line on the original. Pick what a reader would need: names, codes, line numbers.
- `sort_lines = true` on an item is for commands such as `find`, whose order depends on the disk.

## A skill or a prompt

Write a plan. `$PROMPT` holds the question, and the command is whatever answers it:

```toml
runs = 5
prompts = ["Why does my container exit at once?", "Explain database indexes."]

[[arms]]
name = "plain"
run = 'my-agent --ask "$PROMPT"'

[[arms]]
name = "concise"
run = 'my-agent --system "Answer concisely." --ask "$PROMPT"'

[[arms]]
name = "my-skill"
run = 'my-agent --system "$(cat SKILL.md)" --ask "$PROMPT"'
```

```sh
uv run aibench record cases/my-skill/record.toml        # says how many calls it would make
uv run aibench record cases/my-skill/record.toml --yes  # makes them; your provider may charge
```

This writes `recording.json` beside the plan. In `case.toml`, use `evidence = "recorded"` and `file = "recording.json"`. With several runs per prompt, the median is used.

Three pieces of advice, each from an error found in public benchmarks:

1. **Turn off your own skills and settings while recording.** Otherwise the plain arm uses them too.
2. **Include a one-line instruction as control.** It is often most of the effect.
3. **Read the recording before publishing it.** It holds everything the command printed.

The order of the arms rotates while recording, so a slow hour or a model change does not hit one arm only.

## A public table

`source.pattern` is one regular expression, applied to each line of `source.file`. Name the groups `id` and `metric__arm`, with `_` in place of `-`. Whitespace in the pattern is ignored, so write a space as `\ `. A cell that is not a number, such as `timeout`, is dropped from the pairs and counted on the result page.

## A metric of your own

Any command that reads the text and prints one number:

```toml
[[metrics]]
name = "words"
command = "wc -w"
```

It must give the same number for the same text. A metric that asks a model to judge breaks `verify`; record the verdicts and read them as a published table instead.

## Before opening a pull request

- `uv run python -m unittest` passes.
- `uv run aibench run` was run last, and `uv run aibench verify` reports every file identical.
- `limits` says who made the data, if it was not you.
