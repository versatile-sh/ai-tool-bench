# Add a case

A case is one folder with one `case.toml`. The engine needs no change. Pick the row that fits:

| Your tool | Evidence | Example to copy |
|---|---|---|
| Transforms text or replaces a command: filter, proxy, formatter, in any language | `executed` | [`rtk-commands`](../cases/rtk-commands/case.toml) |
| Changes what an agent does: skill, prompt, setting. You recorded the sessions yourself | `recorded` | [the fields below](#a-skill-or-a-prompt) |

Only tests that we run ourselves belong here. A table that somebody else measured does not, however good it is.

Then run `go run ./cmd/aibench run <id>`, read `results/<id>.md`, and run `go run ./cmd/aibench run` to refresh the README. An unknown field is refused, so a spelling mistake cannot be silently ignored.

## Fields every case has

| Field | Meaning | Why it is required |
|---|---|---|
| `id`, `title` | The id equals the folder name | Links and files are derived from it |
| `question` | What you want to know, in one sentence | A number without a question gets read as the answer to another one |
| `limits` | What the case cannot show | The author knows it best, and it is printed on the result page |
| `expect_items` | How many items must be read | Catches a pattern that silently skips rows |
| `independent_items` | Why each item is its own evidence, such as "each item is another repository". Required when no item has a `family` | Similar items counted as separate evidence make a result look surer than it is |
| `[[arms]]` | `name` and `role`: `baseline`, `control` or `candidate` | Facts are extracted from the baseline |
| `[[comparisons]]` | `arm`, `against` and the `thesis` to test | Comparisons are declared, not picked after seeing the numbers |
| `[harness]` | How the test is built: jobs, runs, isolation, judge, who measured | A reader can judge the number only with this |
| `[[metrics]]` | `tokens`, `tokens_cl100k`, `bytes` or `lines`; in a list of sessions, any number of a session | The first one decides. A case that decides on `tokens` also needs `tokens_cl100k`, so that no verdict hangs on one counter |

Optional fields:

- `tool_runs = {used = 48, of = 110, where = "<link and section>"}` on an arm with a tool: in how many runs the agent used the tool at all. Give it whenever somebody counted it. A test with 0 used runs never stands in front.
- `better = "higher"` on a metric where more is better.
- `[inputs.<name>]` to download something: `kind = "git"` with `url`, `commit` and `depth`; `kind = "archive"` (a tar file) or `kind = "file"` with `url` and `sha256`.
- `[[claims]]` to check a published number.
- `no_saving = "<reason>"` when the change in size of the case is no saving. Its numbers are published, and the check over the whole benchmark leaves them out.
- `[[overhead]]` to count what the tool itself adds.

A text that holds the e-mail address of a person is measured and not published. The engine finds it by [one rule](METHOD.md#step-5-refuse-what-cannot-be-trusted), so a case has nothing to declare.

## A tool that runs

In `run`, `{field}` is replaced by the field of the item, and `$INPUT_NAME` is the folder of the input called `name`.

- `source.cwd` names the input to run in. Without it, the command runs in the case folder.
- `source.path` lists inputs to add to `PATH`.
- Every program comes from the pinned container image or from an input. Nothing installed on your computer is used.
- `hook` on an arm is the command that the tool itself gives to an agent to decide what runs. It gets the command of `run` as its last argument. What it prints is run; when it prints nothing, the command runs unchanged. The answer is published for each item.
- `facts` on an item is a regular expression with one group, matched line by line on the original. Pick what a reader would need: names, codes, line numbers. [Step 6 of the method](METHOD.md#step-6-count-what-is-still-visible) says when a fact counts as visible.
- `facts` can also be a table from a kind of fact to its pattern, such as `facts = { test = 'FAILED (\S+)', error = '^E\s+(.+)' }`. Each kind is then published next to the total. Every pattern must find something in the original.
- `family` on an item names what it shares with others: a kind of command, or the data it is about. Items of one family resemble each other, so together they are one piece of evidence. Below 6 families the case gives no verdict. [Why](METHOD.md#step-7-compare-in-pairs-and-doubt-the-result).
- `sort_lines = true` on an item is for commands such as `find`, whose order depends on the disk.
- `[[promises]]` checks what the project of a tool promises about every command: a `name`, the `arm`, the exact `words`, `where` they stand and the `check`. [The checks](METHOD.md#when-a-promise-of-the-project-is-kept) say what else each one needs: the `pattern` of a note about a cut, a `suffix` for the command in that note, or the `kinds` of fact that must stay. `groups` limits a promise to some items, and `except = { item = "<reason>" }` leaves out single ones.

## A skill or a prompt

A skill has no output of its own: it changes what a model does. Record the sessions outside this program and keep one object per session. In `case.toml`, use `evidence = "recorded"` and `file = "sessions.json"`:

```json
[
  {"job": "fix-parser", "side": "plain", "tokens": 41200, "solved": true},
  {"job": "fix-parser", "side": "my-skill", "tokens": 38900, "solved": true}
]
```

Under `[source]`, `id_field` names the field with the job and `arm_field` the one with the side. `group_field` and `family_field` are optional. Each metric takes its number from its `field`. With `yes_no = true` the field is a yes or no, or a count such as `4/5`. Several sessions of one job and side become their median, and their counts are added up. A session without a number stays in the list and is counted as left out.

Four pieces of advice, each from an error found in public benchmarks:

1. **Turn off your own skills and settings while recording.** Otherwise the plain arm uses them too.
2. **Include a one-line instruction as control.** It is often most of the effect.
3. **Rotate the order of the arms while recording**, so that a slow hour or a model change does not hit one arm only.
4. **Read the recording before publishing it.** It holds everything the model wrote.

The first arm has the role `baseline`: it is the reference of the case. When that choice is not obvious, say why on this arm: `why = "..."`. The page prints it beside the result.

After a change of a title, a limit, a thesis or a comparison, `go run ./cmd/aibench settle` computes the statistics and the pages again from the stored items, in seconds and without a container. It refuses a case whose sides, metrics or inputs changed. `go run ./cmd/aibench run <case>` measures one case and also updates the pages about all cases.

## Before opening a pull request

- `mise run check` passes.
- `go run ./cmd/aibench run` was run last, and `go run ./cmd/aibench verify` reports every file identical.
- `limits` says where the data come from, if they were not all made for this case.
