# How to test a tool that changes a text

Such a test is one folder with one file, `cases/<name>/case.toml`, which names the tool, the commands and the examples. One command then runs everything in closed containers, counts what got shorter and what got lost, and writes a page. It is free, because no model is called.

This fits a filter, a formatter, a converter, a search, or a program that stands in place of a command, in any language. We call one such test a case. A skill, a plugin or a sentence in the instructions has no output of its own, so [its test is another one](TEST-A-SKILL.md). Only tests that we run ourselves belong here. A table that somebody else measured does not, however good it is.

## From nothing to a page

**1. Copy the nearest example** into a new folder `cases/<name>`. Its `id` is the name of the folder. Add the line `apart = "a test of my own"` as long as the test is only for you: then it gets a page, and no table and no sum of ours changes.

| Your tool | Copy |
|---|---|
| is a script of your own | [the example of the front page](../README.md#test-your-own-tool) |
| is a program that has to be loaded, and reads a file | [`calibration`](../cases/calibration/case.toml): one program and ten files |
| stands in place of a command, such as `rtk git status` | [`rtk-commands`](../cases/rtk-commands/case.toml) |
| finds something, such as places in the code | [the fields for right answers](#a-tool-that-finds-something) |

**2. Pin the tool.** A block `[inputs.<name>]` has the address and the hash of a release for Linux on x86-64, or the full commit of a repository. `curl -fsSL <address> | sha256sum` prints the hash. Other bytes are refused ([`TestADifferentDownloadIsRefusedAndNotKept`](../internal/inputs/inputs_test.go)).

With `path = ["<name>"]` under `[source]` you can call it by its name. A program that is a single file is [called like its input](../cases/calibration/case.toml "run = \"jq -c . {file}\""). For a program in a folder of an archive, name the folder too: `path = ["<name>/<folder>"]`. A package from npm [is such an archive](../cases/esbuild-minify/case.toml "https://registry.npmjs.org/").

The container is Debian with `node`, `npm`, `python3`, `perl`, `gcc`, `make`, `git` and `curl`. It has no `go`, `jq` or `rg` ([`TestTheContainerHasTheProgramsThatTheGuideNames`](guides_test.go)). There is [no network](METHOD.md#step-4-run-in-an-empty-box), and a command has [two minutes](../internal/sandbox/sandbox.go "zero means two minutes"). So nothing can be installed while it runs, and whatever else your tool needs is an input, too.

**3. Choose the examples by a rule,** before you see a number, and pin the place where they come from. At least six of them have nothing in common, for example because each one comes from another project. With fewer, [the page gives no verdict](METHOD.md#step-7-compare-in-pairs-and-doubt-the-result).

**4. Say what a reader needs from each text.** That is a pattern, `facts`, for example for the names of the tests that failed. The program counts how many of these are still there afterwards. Think of what your tool could lose, and not of what it keeps.

**5. Write the question, the thesis and the limits now.** A thesis can turn out to be wrong. Somebody who writes it after the first number finds one that fits.

**6. Run it.** A field that is unknown, missing or empty is refused, and the message names it.

```sh
go run ./cmd/aibench run <name> # long: it needs a case of yours
```

**7. Read `results/<name>.md`:** first what got lost, then how much shorter the texts became, and how sure that is. [Each word of a verdict](STATISTICS.md#what-each-word-of-a-verdict-means) has its rule. "Too few to tell" means that you need more examples, and not that the tool does nothing.

A shorter text is no proof that an agent works cheaper with it. Through `rtk` the output of a command typically changed by [-26.6%](../results/rtk-commands.json "comparisons[arm=rtk,against=raw].metrics.tokens.geomean_change_pct"), and for whole jobs with it [no saving is proven](FINDINGS.md#whole-jobs-of-an-agent). To learn that, you need [recorded sessions](TEST-A-SKILL.md).

## Fields every case has

| Field | Meaning | Why it is required |
|---|---|---|
| `id`, `title` | The id equals the folder name | Links and files are derived from it |
| `question` | What you want to know, in one sentence | A number without a question gets read as the answer to another one |
| `limits` | What the case cannot show | The author knows it best, and it is printed on the result page |
| `expect_items` | How many items must be read | Catches a pattern that silently skips rows |
| `independent_items` | Why each item is its own evidence, such as "each item is another repository". Required when no item has a `family` | Similar items counted as separate evidence make a result look surer than it is |
| `[[arms]]` | `name` and `role`: `baseline`, `control` or `candidate` | Facts are taken from the baseline |
| `[[comparisons]]` | `arm`, `against` and the `thesis` to test | Comparisons are declared, not picked after seeing the numbers |
| `[harness]` | How the test is built, each field in one sentence: `board` (its group in the list of results), `concept`, `agent`, `model`, `tasks`, `runs`, `isolation`, `judge`, `quality`, `measured_by`, `measured_by_kind` (`this-bench` when we ran it) and `example` (the item that the page shows) | A reader can judge the number only with this |
| `[source]` | `evidence = "executed"` for a tool that runs, `"recorded"` for [sessions](#sessions-that-you-recorded-yourself) | The page says what kind of evidence it shows |
| `[[items]]` | The examples. Each has an `id` and the fields that your commands name | They are what is counted |
| `[[metrics]]` | `tokens`, `tokens_cl100k`, `bytes` or `lines`; in a list of sessions, any number of a session | The first one decides. A case that decides on `tokens` also needs `tokens_cl100k`, so that no verdict hangs on one counter |

### Fields that you add when you need them

- `tool_runs = {used = 48, of = 110, where = "<link and section>"}` on an arm with a tool: in how many runs the agent used the tool at all. Give it whenever somebody counted it. A test with 0 used runs never stands in front. For a recording, [`sessions publish`](../internal/session/publish.go) counts it: the tool changed the output of a command, its skill was loaded, or its program ran for more than its help or its version.
- `function = "search in files"` when all items ask for the same thing. Only such a case can say [whether to call the tool](EXACT-RULES.md#when-a-tool-should-be-called). Take examples from at least 9 projects, with the project as `family`. [The list of functions](FUNCTIONS.md) says which tests are still missing.
- `tool = {name = "rtk", version = "1.4.0", input = "rtk"}` on an arm with a tool. `input` is the pinned download that holds it, so that other tests of the same version can be found. A recording has no download: leave `input` out there. Such an arm says whether jobs with Claude go against the tool. It gets a line of its own in `results/best.json` when the case has a `function`. Then give the `sha256` of the tool, and with `not_counted = "the time to build the index"` what the numbers leave out.
- `plain = "git status -sb"` on a control without a tool: the name of that way. In a case with a `function` the way gets a line under `plain` in `results/best.json`. In a recording the same words say that its jobs count for this way.
- `sentence = "Work short."` on a control of a recording: the text that this side had in its personal instructions, and nothing else. It gets a line under `sentences` in `results/best.json`. A test compares it with the recorded command that wrote it.
- `asks = "Answer in few words."` on an arm with a tool that changes the whole job and no single command, in a recording without a `function`: what it asks the agent to do, in plain words. It gets a line under `choices` in `results/best.json` and is judged like a sentence.
- `pasted = "esbuild-minify/minify"` on a side with a tool or a plain way, in a recording without a `function` whose jobs begin with a text that a person pasted: the test and the side that shortened single texts in the same way. It gets a line under `pasted` in `results/best.json`, and [the whole jobs decide about it](EXACT-RULES.md#text-that-a-person-pastes). A test compares the commands of the two sides.
- `ours = true` on a side with a tool or a plain way that we made ourselves. Such a way [has to do more](EXACT-RULES.md#our-own-ways-have-to-do-more) before the list switches it on.
- `pages = "with form fields"` or `pages = "without form fields"`: at the top of a case when every page of it is of that kind, or on a side with `pasted` for [the kind of page that its line is for](EXACT-RULES.md#text-that-a-person-pastes).
- `waits = "second recording"` or `waits = "person"` beside `ours`: what has to come before the list switches it on, whatever its numbers are.
- `better = "higher"` on a metric where more is better.
- `public_with = "0.3.0"` for a case whose program becomes public with a release that is not out yet, also when the case comes from a recording. Its pages then say "not released yet" where the address and the version would stand, and `verify` computes them again from the stored results and does not measure it. `docs/releases_test.go` asks for the line as long as an input lies in such a release, and refuses it afterwards. Take the line out when the release is out, and run `settle`.
- `draft = true` for a case that you declare before its first run. The commands for all cases leave it out, and so does the second program. Take the line out to measure it.
- `smallest_change = 0.02` when an example has to move by 2% to count as better or worse. Without it, 1% is enough. Name it before the first run. [The rule](EXACT-RULES.md#which-change-is-too-small-to-count).
- `[inputs.<name>]` to download something: `kind = "git"` with `url`, `commit` and `depth`; `kind = "archive"` (a tar file) or `kind = "file"` with `url` and `sha256`. `kind = "made"` is [built by a command](#a-tool-that-finds-something).
- `main = true` on a comparison: this is the question for which you make the test, and [the others are corrected apart from it](EXACT-RULES.md#main-questions-and-second-questions).
- `[[claims]]` to check a number that the project of a tool has published: `arm`, `against`, `metric`, the `stat` such as `total_change_pct`, the `published` value, the `tolerance`, and `where` it stands.
- `[[exhibits]]` to show a piece of a pinned source on the page: a `title`, its address as `source`, the command in `run` that prints it, and the `item` to which it belongs.
- `allow_oversize = true` under `[source]` lets an original be longer than [what an agent shows at once](METHOD.md#step-5-refuse-what-cannot-be-trusted). It is only for a case about long outputs.
- `order = 3` is the place of the case in the lists.
- `no_saving = "<reason>"` when the change in size of the case is no saving. Its numbers are published, and the check over the whole benchmark leaves them out.
- `short = "a pasted page"` names the jobs of a recording in at most 40 characters. The first lines, the chart and the table of the front page put it beside the name of the tool. Without it they use the title.
- `note = "short jobs only"` when a reader of the front page alone would take the number for more than it is: at most 90 characters, which stand beside the number in the first lines and in the table there.
- `apart = "<reason>"` when the case counts nowhere, for example because another case already has the same sessions. It gets its page and its file in `results`, and no index, table, chart or sum has it.
- `[[overhead]]` to count the text that the tool itself adds: a `name`, the command in `run` that prints it, and `per = "session"` or `per = "turn"`. `stdin` is what this command reads. When it prints JSON, `json_path` says where the text stands.

Leave `date`, `provisional` and `first_part` to the recorder. `sessions` and `sessions_url` under `[harness]` belong together: on how many recorded sessions of other people the choice of your examples rests, and where these are.

A text that holds the e-mail address of a person is measured and not published. The engine finds it by [one rule](METHOD.md#step-5-refuse-what-cannot-be-trusted), so a case has nothing to declare.

## A tool that runs

In `run`, `{field}` is replaced by the field of the item, and `$INPUT_NAME` is the folder of the input called `name`.

- `source.cwd` names the input to run in. Without it, the command runs in the case folder.
- `source.path` lists inputs to add to `PATH`.
- Every program comes from the pinned container image or from an input. Nothing installed on your computer is used.
- `hook` on an arm is the command that the tool itself gives to an agent to decide what runs. It gets the command of `run` as its last argument. What it prints is run; when it prints nothing, the command runs unchanged. The answer is published for each item.
- `facts` on an item is a regular expression with one group, matched line by line on the original. Pick what a reader would need: names, codes, line numbers. [Step 6 of the method](METHOD.md#step-6-count-what-is-still-visible) says when a fact counts as visible.
- `facts` can also be a table from a kind of fact to its pattern, such as `facts = { test = 'FAILED (\S+)', error = '^E\s+(.+)' }`. Each kind is then published next to the total. Name the kinds so that they fit into "some of the link addresses are missing", because [a user who accepts a loss](EXACT-RULES.md#won-with-a-named-loss) reads exactly that. Every pattern must find something in the original.
- `family` on an item names what it shares with others: a kind of command, or the data it is about. Items of one family resemble each other, so together they are one piece of evidence. Below 6 families the case gives no verdict. [Why](METHOD.md#step-7-compare-in-pairs-and-doubt-the-result).
- `sort_lines = true` on an item is for commands such as `find`, whose order depends on the disk.
- `closed_texts = true` on an item keeps its texts out of `results`, because the licence of its source does not let everybody publish a copy. [Everything else is still published](EXACT-RULES.md#which-text-is-not-published).
- `[[promises]]` checks what the project of a tool promises about every command: a `name`, the `arm`, the exact `words`, `where` they stand and the `check`. [The checks](EXACT-RULES.md#when-a-promise-of-the-project-is-kept) say what else each one needs: the `pattern` of a note about a cut, a `suffix` for the command in that note, or the `kinds` of fact that must stay. `groups` limits a promise to some items, and `except = { item = "<reason>" }` leaves out single ones.

## A tool that finds something

`facts` come from the output of the baseline. That is no measure for a search tool, because the baseline can miss the answer too. When the right answers are known before anybody runs, give them with the item:

```toml
[[answer_checks]]
name = "right places"
patterns = ['{file}:{line}\b', 'src={file} loc=L{line}\b']

[[items]]
id = "callers-of-close"
name = "Close"
answers = [
  {file = "shop/order.go", line = ["14", "15"]},
  {file = "shop/cart.go", line = "31"},
]
```

- Each part of an answer is a text, or a list of texts of which one is enough. The names of the parts are yours.
- A pattern names the parts in braces. One matching pattern is enough. [The exact rules](EXACT-RULES.md#which-right-answers-count) have an example.
- Call a check by what it counts, in the plural. The page writes "it misses 3 right places".
- Get the answers from something that is not tested here, such as a compiler, a language server or a person, and say which in `judge`. Commit them before the first run.
- An item has either `facts` or `answers`.
- To count wrong places as well, a check has `named` and `wrong`, and an item can have `neutral` places. [The exact rules](EXACT-RULES.md#how-many-wrong-places-a-text-names) explain the three.

For questions about public repositories, a program can draw them and find the answers. Add the repositories as `git` inputs to `case.toml` and say in `questions.toml` which language server to use. Then `go run ./cmd/aibench questions <case>` prints the items. It needs Docker, a network for the installation and up to 10 GB of memory. [How the questions are drawn](EXACT-RULES.md#where-questions-about-a-code-base-come-from).

A tool that needs its own index gets it as an input that a command makes:

```toml
[inputs.shop_index]
kind = "made"
from = ["tool", "shop"]
run = "cp -a $INPUT_SHOP/. . && $INPUT_TOOL/bin/tool build . && sha256sum index.json"
```

The command runs once for each of the two copies of the inputs, in the pinned container and without a network, and has 20 minutes. It starts in an empty folder, and what it leaves there is the input. Print something that shows the content, such as the checksum above: the case stops when the two texts differ. `from` names inputs that stand above this one.

## Sessions that you recorded yourself

For a new test of a skill, a plugin or a prompt, take [our recorder](TEST-A-SKILL.md). It keeps all of this in order by itself, and writes these fields. This part is for sessions that another program recorded. Keep one object per session, and in `case.toml` use `evidence = "recorded"` and `file = "sessions.json"`:

```json
[
  {"job": "fix-parser", "side": "plain", "tokens": 41200, "solved": true},
  {"job": "fix-parser", "side": "my-skill", "tokens": 38900, "solved": true}
]
```

Under `[source]`, `id_field` names the field with the job and `arm_field` the one with the side. `group_field` and `family_field` are optional. When the case calls a side by another name than your list, `key` on this arm has the name of the list. With `note_field` the page also prints one sentence of the source about each item, such as why there was nothing to compare. Each metric takes its number from its `field`. With `yes_no = true` the field is a yes or no, or a count such as `4/5`. For a share, let the field end with `_pct` and the name with "in percent": then the pages show [the average of the jobs](EXACT-RULES.md#the-typical-change) and not their sum. Several sessions of one job and side become their median, and their counts are added up. When run 1 of one side belongs to run 1 of the others, name the field with this number as `run_field`: then a job becomes [the average of the runs that every side has](EXACT-RULES.md#the-number-of-a-job). Such a case [asks ten questions at most](STATISTICS.md#several-questions-the-correction-of-holm): a metric with `question = false` is shown without a verdict. A yes or no that became a question only after the recording gets `asked_late = true`: it is counted in the correction, and its word stays "not asked". A session without a number stays in the list and is counted as left out.

Four pieces of advice:

1. **Turn off your own skills and settings while recording.** Otherwise the plain arm uses them too.
2. **Include a one-line instruction as control.** Without it, nobody knows whether the skill did it, or whether any sentence would have.
3. **Rotate the order of the arms while recording**, so that a slow hour or a model change does not hit one arm only.
4. **Read the recording before publishing it.** It holds everything the model wrote.

The first arm has the role `baseline`: it is the reference of the case. When that choice is not obvious, say why on this arm: `why = "..."`. The page prints it beside the result.

After a change of a title, a limit, a thesis or a comparison, `go run ./cmd/aibench settle` computes the statistics and the pages again from the stored items, in about a minute and without a container. It refuses a case whose sides, metrics or inputs changed. `go run ./cmd/aibench run <case>` measures one case and also updates the pages about all cases.

## Raw data in another shape

When your raw runs have one object per line, a case cannot read them directly. Pin them under `[inputs]`, add a reader to `internal/derive`, and run `go run ./cmd/aibench derive -write`. It writes `sessions.json` in the folder of the case. Without `-write` it downloads the raw runs again and fails when a number differs.

## Before opening a pull request

- `mise run check` passes.
- `go run ./cmd/aibench run` was run last, and `go run ./cmd/aibench verify` reports every file identical.
- `limits` says where the data come from, if they were not all made for this case.
