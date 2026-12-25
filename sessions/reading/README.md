# Work from a shorter text

Some tools print the same content in fewer tokens. The question here: **what happens when Claude really works from the shorter text?** Does it answer as well, does it think more, does the bill get smaller?

The plan is `../reading.toml`. It was written before the first session, and so was the rule on this page. What changed later stands [at the end](#what-changed-after-the-first-session).

**Published so far:**

<!-- table: published -->
- [Working from code that esbuild made shorter: the file is pasted](../../results/work-esbuild-paste.md)
- [Working with esbuild in a repository](../../results/work-esbuild-repo.md)
- [Working with the ast-grep outline in a repository](../../results/work-ast-grep-repo.md)
- [Asking about a folder that yek packed into one text](../../results/work-yek-repo.md)
- [Reviewing a change that difftastic shows by structure](../../results/work-difftastic-repo.md)
- [Working from a page that html-to-markdown made shorter: the page is pasted](../../results/work-html-to-markdown.md)
- [Working from data that TOON made shorter: the data is pasted](../../results/work-toon.md)
<!-- /table -->

These things are proven without a model, by the tests in [`reading_test.go`](../../internal/session/reading_test.go):

| What | Test |
|---|---|
| The check of each of the 82 questions takes our right answers and refuses our wrong ones, with [9 known mistakes](#how-we-chose-the-13-changes) | `TestEveryAnswerComesFromTheSourceAndNearMissesAreRefused` |
| The check of each of the 7 changes takes two different right solutions. It refuses the untouched code, a careless change, and a file that was replaced by its short copy | `TestEveryChangeIsCheckedByWhatItDoes` |
| No side receives an old form of a planted fact | `TestAPlantedFactIsTheOnlyTruthThatASideReceives` |
| Every listed fact stands in the source | `TestEveryFactOfAReadingJobStandsInItsSource` |
| The pasted text reaches the model in its own form on every side | `TestThePastedTextReachesTheModelInItsOwnFormOnEverySide` |
| The numbers about the answers of a second author, below, are those of the check | `TestTheAnswersOfASecondAuthorGiveTheNumbersOfThePage` |
| In a repository the agent can read through the tool and change the original | `TestTheAgentCanReadThroughTheToolAndChangeTheOriginal` |

Not checked: the projects' own test suites after the planted changes. The packages that they need are not part of the pinned source.

## What is compared

Each tool stands against the same work without it, never against another tool. The jobs, the wording, the model and the start time are the same on every side. A cheap control stands beside the tool where one exists.

| Part | How the text reaches the agent | Sides |
|---|---|---|
| `esbuild-paste` | The file is pasted into the talk. The agent has no repository | original, `esbuild --minify`, without indentation |
| `esbuild-repo` | The agent works in the repository and is told to read files through the command. It may open the original | no instruction, `esbuild --minify`, without indentation |
| `html-to-markdown` | A page of documentation is handed over, as in `curl address \| claude -p "question"`. The original is not on the computer of the agent | HTML, Markdown from `html2markdown`, text without tags from one line of Perl |
| `toon` | A file of data is handed over in the same way | JSON as its project stores it, TOON, JSON without spaces |

**Why two ways.** People paste minified code into a chat, and there nobody can look at the original. In a repository the agent has both, and it must change the original. The two can end differently, so each has its own recording and its own result.

**The jobs.** JavaScript projects at a pinned commit, one job for each project and part: 13 projects, 26 jobs.

- Pasted: 13 questions whose answer is in the code. Every answer survives minifying. A question about a comment would only prove that esbuild removes comments, and that is known.
- Repository: six questions whose answer stands only in a comment, and seven small changes. Here minifying removes something that the job needs.

**Nobody can answer from memory.** Each answer depends on one value or one remark that we changed in the pinned source. We call it the planted fact. The answer that fits the real project is refused. The pages and four files of data are not changed, and [a recording without them](#does-the-model-know-these-facts-without-the-page) counts how often the model knows the answer.

**The planted fact is the only truth in the text.** `start.patch` changes every place that states it: the code, the comments, the documents and the tests. `proof.json` lists what every side needs (`needs`), the old forms (`old`), and the lines where such a form may stay, each with the reason (`kept`). [`TestAPlantedFactIsTheOnlyTruthThatASideReceives`](../../internal/session/reading_test.go) searches everything that a side receives, the requests included, and fails when an old form is left.

**The check of a free answer looks for the planted fact, and for nothing else** ([`says`](lib/says.mjs)). It uses patterns and asks no model.

- A value: the answer has to settle on the changed value. The old value and near misses are refused.
- A remark: the answer has to name who the remark is about, and what it says about them. "Because of the scanners at the gate" is refused. "The scanners hang on a second subdomain" passes.
- A clipped or badly typed answer passes when the fact is in it.

Each job has right and wrong answers in `proof.json`. [`TestEveryAnswerComesFromTheSourceAndNearMissesAreRefused`](../../internal/session/reading_test.go) gives all of them to the check.

**What the check proves, and what it does not.** An answer that passes names the fact that we planted. The real project says something else, so the answer comes from the text that we handed over, or it is a lucky guess. The check does not prove that the rest of the answer is true. "The stocktaking form posts 1,140 fields, but 1000 is enough" names the fact, gives a wrong conclusion, and passes. We chose not to look for such sentences with patterns, because a pattern only knows the mistakes that its author thought of.

**How often that happens** we tried on five questions. Another agent wrote 120 right and 120 wrong answers without seeing the patterns ([`unseen-answers.json`](unseen-answers.json)). At least two thirds of the wrong ones had to name the right device, so this set is hard on purpose. The check refuses **23 of the 120 right ones** and accepts **31 of the 120 wrong ones**. By our reading, most of the refused ones name the device and not what it does, and nearly all of the accepted ones name the fact and say something false beside it. At the first try it refused 30 and accepted 31. Then we added words that it did not know, so a new set can do worse. [`TestTheAnswersOfASecondAuthorGiveTheNumbersOfThePage`](../../internal/session/reading_test.go) counts again.

**So the readings decide, and not the check.** Two readers read every recorded answer that a pattern judged. They see neither the side nor the verdict of the check, and they decide whether the whole answer is right. The published number of right answers comes from them.

**What the history shows:** in a repository job the planted change is the last commit, so `git log -p` shows it. It does so on every side alike.

**The requests** follow the measured lengths in `docs/HUMAN-REQUESTS.md`: five wordings for each job, from a few rough words to a long story. Run n uses wording n on every side.

**Facts** stand in `facts.toml` of each job. For pasted text the first part, facts in what the agent read, does not apply: the text is in the question and not in the output of a tool, and every answer in it survives minifying. In the repository a question needs the comment, and a change needs the place in the code.

## The jobs of ast-grep, yek and difftastic

39 jobs. Each tool has 13, each in another project, and a project can serve more than one tool. The names begin with `outline-`, `pack-` and `diff-`.

| Part | How the text reaches the agent | Sides |
|---|---|---|
| `ast-grep-repo` | The agent works in the repository and is told to look at the outline of a file before it reads the file. The words are those of the [guide of ast-grep](https://ast-grep.github.io/guide/outline-code.html#prompt-ai-agents "read 2026-12-24") without its last sentence, which names a skill. The agent may open every file | no instruction, `ast-grep outline`, a list of definitions from `grep` |
| `yek-repo` | The files of a folder come with the question, as in `yek src/ \| claude -p "question"`. The agent works in the repository and may open every file | only the question, the text from `yek`, the files of the folder through `cat -s` |
| `difftastic-repo` | A change lies in the repository and is not committed yet. The agent asks git for it and gets it in the form of its side | `git diff`, `git diff` through difftastic, `git diff` without the lines around the change |

**What was proven without a model** ([`reading_code_test.go`](../../internal/session/reading_code_test.go)):

- `TestEverySideOfACodeJobReceivesThePlantedFactAndOnlyItsOwnTool` sets up all 117 sides. A tool can be called on its own side only. Each side has the planted fact, and nothing that the job lists as an old form of it. The history has one commit, so it does not show the planted value beside the old one, as it does in `esbuild-repo`.
- `TestTheAgentOfACodeJobReachesTheToolOnItsOwnSideOnly` runs the real Claude Code with a made-up model in one job of each part. The instruction, the packed text and the display of difftastic arrive on their own side only.

### Requests that lead into the folder

The first requests for ast-grep and yek did not say that they were about the code in the folder. In the first round of `outline-argparse` all three sides answered without one call of a tool, so from memory. Such a session says nothing about ast-grep. It makes yek look expensive, because the packed text is paid for in any case.

We stopped both recordings and wrote the 130 requests again. Now each of them says that the code here is meant. Facts, checks and changes stayed the same, and no session from before is part of a result.

**The proof came before the recording.** On 2026-12-24 the side without a tool answered each request once. We had chosen that at most 3 of the 130 may end without a call of a tool. A request that fails is written again, never its check.

**129 of the 130 requests** led to a call of a tool ([record](led-to-a-call.jsonl)). The last one never reached the model: it began with `--inspect-brk`, so Claude Code took the whole text for an option and stopped. We changed the order of its words. In the recordings themselves, all 130 sessions of the side `agent-alone` called a tool, for ast-grep and for yek alike ([`TestNobodyAnsweredWithoutALookIntoTheFolder`](../../docs/plans_test.go)).

```sh
go run ./cmd/sessions record --plan sessions/reading.toml --part ast-grep-words --size normal --out .cache/sessions/ast-grep-words --yes
go run ./cmd/sessions record --plan sessions/reading.toml --part yek-words --size normal --out .cache/sessions/yek-words --yes
jq -c '.sessions[] | {task, request, status, tool_calls}' .cache/sessions/ast-grep-words/sessions.json .cache/sessions/yek-words/sessions.json >sessions/reading/led-to-a-call.jsonl
jq -s 'map(select(.tool_calls > 0)) | length' sessions/reading/led-to-a-call.jsonl
```

`TestTheRequestsForAstGrepAndYekLedToACallOfATool` compares the number with the record. A request that changes after its proof counts as one without proof.

Four of the 65 requests for difftastic can be answered without a look at the change, by our reading: 4 and 5 of `diff-gjson`, 5 of `diff-ky` and 1 of `diff-requests`. They are the same on every side, so they could hide a difference but not make one. It did not happen: none of the 390 sessions ended without a call of a tool ([`TestNobodyAnsweredWithoutALookIntoTheFolder`](../../docs/plans_test.go)).

### What is special about yek and difftastic

**yek and the facts in what the agent read.** This measure only knows what a tool printed. On the two packed sides the text is in the question. So these jobs list no such facts, and the measure stays empty for this part.

**difftastic is made for people.** Its README says: "Difftastic output is intended for human consumption" ([version 0.72.0](https://github.com/Wilfred/difftastic/blob/0.72.0/README.md#non-goals "read 2026-12-24")). In [our case without a model](../../results/difftastic-diff.md) its text was longer than `git diff` in most changes. We measure it anyway: its manual shows how to make it [the diff of git](https://github.com/Wilfred/difftastic/blob/0.72.0/manual/src/git.md#difftastic-by-default "read 2026-12-24"), and then an agent gets it for every `git diff`.

**An agent sees less of it than a person does.** By default difftastic ["only uses styling when stdout is a TTY"](https://github.com/Wilfred/difftastic/blob/0.72.0/CHANGELOG.md "read 2026-12-24"), and a command of an agent has none. Without colors the text can look as if two names were gone when it is only one. This happens in part 6 of 7 of the change in `diff-ws`: `client_no_context_takeover` stands on the old side only, and it is still in the new file. To see it, take ws at the commit of `inputs.ws-before` in [the plan](../reading.toml), apply [`start.patch`](tasks/diff-ws/start.patch) and run `git -c diff.external=difft diff lib/permessage-deflate.js | cat`. We kept the default, because whoever follows the manual gets the same.

### How we chose the 13 changes

The choice is in favor of difftastic. When a line only moves to another indentation, `git diff` shows it twice, as removed and as added. difftastic "understands when whitespace matters, and when it's just an indentation change" (the same README). So we looked for real changes that move code:

1. We searched the commits from June 2022 to December 2026 in 33 projects: those of the other two parts and eight more.
2. A commit counts when it changes at most 3 files of code and at most 220 lines in them. Tests, examples and documents do not count as code. At least 16 of these lines differ only in space, and at least 4 in more than that. `git show --numstat` counts all of them, and with `-w` only the second kind.
3. Of each project we took the newest such commit. ripgrep has two on the same day, and we took the one that moves more lines.
4. We kept the 13 projects whose commit is the newest, without two. The commit of redux changes its website. In the one of chi every name and number of the moved lines stands in a comment, too.

[The plan](../reading.toml) names each commit above its input. These jobs say nothing about other kinds of changes.

**The slip.** We put one mistake into the lines that a change moves, for example a lost name or another number, and the requests ask for it. The state before it is in the last commit. Some projects tell it in a document, a comment or a test, too, such as the documentation of flask. Whoever reviews a change has that at hand, and it is the same on all three sides.

**Most checks of these reviews know no old values.** A review names both, the value before and the one now, in any order. So an answer passes when it names the lost word and says that it is still there. The readers decide.

**The checks refuse some right answers.** In `diff-fd`, `diff-pluggy` and `diff-requests` the old value counts as a near miss, so "[An OSError became a ValueError.](tasks/diff-requests/proof.json "right[3]")" is refused. In six other jobs a name that is still there counts as one when it comes first. Each of these nine jobs lists one such answer under `known`, with the reason, and the test fails when the check learns it. We found this after the first part was published, and we changed no check: the readers decide about every recorded answer. The line "answer names the fact" in the result can be too low because of it.

## The pages of html-to-markdown

11 pages from 11 projects, each exactly as its project published it. Unlike in the other parts, nothing is changed. Every question asks for one name, number or version that stands on the page. The plan pins each page by commit and SHA-256. The folder of a job quotes the one sentence of the page that holds the answer, for example [in the job of Hatch](tasks/docs-hatch/facts.toml "This field was introduced in version 1.18.0").

**We chose and recorded 13.** Two of them count nowhere. What their page says was no longer so in public, some answers said that, and it had to count as wrong. [Withdrawn](withdrawn/README.md) says what was wrong with each. No others took their place.

| Project | Page made with | Kind of place | Place, counted from the top | Passed on the way |
|---|---|---|---|---|
| Bootstrap | Astro | text | paragraph 2 of 12 | 6 to 10: sample numbers. 11 and 1: no name. 12: a file name that we knew |
| Chart.js | VuePress | table | row 1 of 24 | 12 to 24: names of Vitest, which we knew |
| CMSIS | Doxygen | code | line 12 of 24, in the only block | |
| FlatBuffers | MkDocs Material | list | item 7 of 10 | 5 and 6: fields whose names we knew from the source code |
| Hatch | MkDocs Material | note | the only one | |
| Jujutsu | MkDocs Material | text | paragraph 15 of 27 | 14: says only that Fedora has a package |
| just | mdBook | table | row 14 of 40 | 20 to 40 and 1 to 13: older than November 2026 |
| Okio, withdrawn | MkDocs Material | code | line 5 of 6, in block 2 of 3 | lines 3 and 4: no name and no number to ask for |
| rustup, withdrawn | mdBook | list | item 20 of 35 | 18 and 19: older than November 2026 |
| RxJava | Javadoc | text | description 23 of 31 | 16 to 22: older than November 2026 |
| three.js | JSDoc | table | row 4 of 7 | |
| uv | MkDocs Material | note | 1 of 4 | 2: no single name or number. 3 and 4: `ca-certificates` and `--cert`, easy to guess |
| Uvicorn | Zensical | code | block 1 of 2 | |

"We" in the last column is a Claude Opus model that chose the places and wrote the questions. It may know other things than the agent under test. That is why the rule has point 4.

**The rule for the choice.** We wrote points 1 to 4 before the jobs, and point 5 after the first proof. Nobody runs the converter on a page, or looks at what it keeps, before the requests of all jobs on new pages are final.

1. **Thirteen projects** whose licence allows copying, and whose website was built again between 23 November and 24 December 2026. The commits in the plan have these dates. We pick one page of each by hand, because it must hold something that a person would ask.
2. **Five kinds of places take turns:** running text, a table, a block of code, a list, a note. The projects stand in the order of the alphabet. Each kind goes to the next project that has no place yet and whose page has such a thing.
3. **The place on the page.** We number all places of that kind in the main text from the top. We begin in the middle, at (n + 1) / 2, and go down to the first one that holds a name or a number that somebody can ask for in one sentence, and that we cannot say without the page. A block of code is read the same way, from its middle line down.
4. **The proof.** A small recording asks the same questions without the page, two runs for each job. A fact stays when no answer without the page names it and every answer with the page does. Otherwise another place takes over, and only that job is recorded again.
5. **The next place.** We go on down, and begin again at the top when the page ends. The text must have come to the project after 31 October 2026, and the question must not give the name away. When a page has no such place, we pick another page of the same project by hand. On a page of Javadoc without paragraphs, the descriptions of classes, methods and parameters are the text.

**Seven places were replaced.** [The first proof](#does-the-model-know-these-facts-without-the-page) took them away, and point 5 gave the new ones. Only just kept its page.

| Project | The answer that the model knew | The question now | Its answer | Came to the project |
|---|---|---|---|---|
| Bootstrap | `--bs-ratio` | the class for digits of one width | `.font-tabular-nums` | [22 November](https://github.com/twbs/bootstrap/pull/43321 "read 2026-12-24") |
| Chart.js | `proportional` | the file that runs the image tests | `test/specs/fixtures.spec.js` | [26 November](https://github.com/chartjs/Chart.js/pull/12516 "read 2026-12-24") |
| just | 1.50.0 | the first version with `[dotenv(path=PATH)]` | 1.60.0 | [20 December](https://github.com/casey/just/releases/tag/1.60.0 "read 2026-12-24") |
| rustup | 180 seconds | the command that updates `rustup-init.sh` | `cargo xtask bump-init-sh` | [4 December](https://github.com/rust-lang/rustup/pull/5298 "read 2026-12-24") |
| RxJava | `derive()` | the second argument of `setAllocationTrace` | `tag` | [14 December](https://github.com/ReactiveX/RxJava/pull/8653 "read 2026-12-24") |
| uv | `build-dependency-hashes` | the preview feature for the certificates of Linux | `system-certs-default` | [17 December](https://github.com/astral-sh/uv/pull/23655 "read 2026-12-24") |
| Uvicorn | `zttp` | the option that ends old connections | `--limit-connection-max-age` | [7 December](https://github.com/Kludex/uvicorn/pull/3275 "read 2026-12-24") |

By then the converter had run once on each of the first 13 pages, in [the test that counts tokens and lost facts](given_test.go). It had lost none of the 13 facts. On the six new pages it ran only after the requests were final.

By the history of their files, these pages last changed between 10 August and 24 December 2026.

**What we dropped.** A first set of 13 pages had one changed value each. In a pilot, the page of HTTPX said 8 seconds where the real one says 5. Five of the six answers said that this does not fit what the model knows, and two of them gave 5 seconds as the answer. That tests how a model treats a wrong page, and not what the converter does. These six sessions are not published.

**What the converter loses is a result.** It runs with its defaults. When it loses the place that a question asks for, only luck gives the right answer, and that counts against it. The control is treated the same way.

## The data of TOON

13 files of data from 13 projects, each as its project stores it, with its line breaks and spaces. The TOON project says where it helps: the ["sweet spot is uniform objects"](https://github.com/toon-format/toon/blob/92d7fc6d8af920afc99d1b6533cfc976c472fe7d/README.md "read 2026-12-24"), and for deeply nested data ["compact JSON often wins outright"](https://github.com/toon-format/toon/blob/92d7fc6d8af920afc99d1b6533cfc976c472fe7d/README.md "read 2026-12-24"). So the files have three shapes:

- **One flat table:** nearly every line of the TOON text is a row of the same table.
- **Tables inside other data:** at least one table has more than one row.
- **Nested:** no table at all, or only tables of one row. Such a table saves little, because it writes its names for that one row, as JSON does.

| File of | What it holds | Shape | Characters | Tables that TOON makes | Rows in them | What we changed |
|---|---|---|---|---|---|---|
| Chrome for Testing | versions of Chrome | one flat table | 16,028 | 1 | 249 | the revision of one version |
| Home Assistant | the price of power for each hour of a day | one flat table | 3,197 | 1 | 24 | which hour is the cheapest |
| Node.js | the number of each Node and Electron version | one flat table | 14,164 | 1 | 138 | nothing |
| Vega | measures of penguins | one flat table | 67,119 | 1 | 344 | the weight of one penguin |
| CycloneDX | the parts of a program with their licences | tables inside other data | 40,401 | 132 | 220 | one part is now a private one under the GPL |
| GitHub Advisory Database | one security notice | tables inside other data | 12,070 | 2 | 20 | nothing |
| Octokit | recorded answers of the GitHub API | tables inside other data | 13,274 | 1 | 9 | the colour of one label |
| Argo CD | one program that runs in Kubernetes | nested | 10,846 | 4 | 4 | how long a pod may take to stop |
| MDN | which browser can use the clipboard | nested | 13,863 | 0 | 0 | since which Chrome one event exists |
| openfootball | the matches of one season | nested | 41,499 | 0 | 0 | nothing |
| OpenTelemetry | one message with measurements | nested | 4,134 | 6 | 6 | the sum of one histogram |
| Trivy | the report of a security scan | nested | 15,658 | 12 | 12 | the installed version of one package |
| Visual Studio Code | the commands and packages of the editor | nested | 14,110 | 0 | 0 | nothing |

`start.patch` of each job has the change, together with everything that depends on it. The characters are those of the published file. The tables are those that TOON 4.4.0 makes of the text that the agent gets, and [`TestEverySideHandsOverWhatTheJobNeeds`](given_test.go) counts them.

**A changed value must not contradict something public.** We learned that from the first recording. The agent can use the internet, and in 27 of the 195 sessions, all sides together, it asked there about the value. All 27 were in six jobs. There it found another value, or knew it, and said so. We replaced these six. Their sessions are published and count nowhere, and [withdrawn](withdrawn/README.md) says what was wrong with each.

**Nothing is changed in four files.** Their questions ask for something that is new, or too small to be known by heart:

| File of | The question | Its answer | Since | Somebody else says the same |
|---|---|---|---|---|
| Node.js | the number of Electron 46 | 154 | [16 October 2026](https://github.com/nodejs/node/commit/9df97a7c2bdcf1966c691f217e4002f54f08a2b7 "read 2026-12-24") | |
| GitHub Advisory Database | the first release of Vaadin 24.10 with the fix | 24.10.14 | [22 December 2026](https://github.com/advisories/GHSA-hcrc-q55c-m29x "read 2026-12-24") | [Vaadin](https://vaadin.com/security/cve-2026-120326 "read 2026-12-24") |
| openfootball | the score of Cambuur against Feyenoord at half-time | 0:4 | [23 August 2026](https://www.espn.com/soccer/match/_/gameId/401875631 "read 2026-12-24") | [ESPN](https://www.espn.com/soccer/match/_/gameId/401875631 "read 2026-12-24"): four goals of Feyenoord until 45'+1' |
| Visual Studio Code | the Electron that version 1.151.1 runs on | 43.8.13 | [19 December 2026](https://github.com/microsoft/vscode/releases/tag/1.151.1 "read 2026-12-24") | [vscode-versions](https://github.com/ewanharris/vscode-versions "read 2026-12-24") |

**How we chose the last three.** Each took the place of a withdrawn file. It has the same shape, and between half and double the characters of the old one, so that the mix of the 13 stays the same.

- openfootball: the newest season, 2026/27. Among the matches of its eight files we took the largest lead at half-time that was not the score at the end, too.
- GitHub Advisory Database: among the 100 newest notices of 24 December 2026, the newest one that fits. It names a fix for at least three lines of releases, and has no block of code and no word about an exploit.
- Unicode CLDR: among the files that all languages share, we found none of that size with a new value that nobody can guess. So another project took its place. We picked it by hand: the `package.json` of the newest Visual Studio Code.

## Does the model know these facts without the page?

Nothing on the pages is changed, so an answer could come from memory. The part `memory` of the plan tests that before the big recording: the same questions, once with the page and once without it. The part `memory-data` does the same for the jobs of TOON that replaced others. The side without the text has [no tools](../reading.toml "It has no tools either, because a command could fetch the page.") either. [`TestWithoutItsTextTheModelHasTheQuestionAndNoTools`](client_test.go) proves both.

Each question is asked twice on each side, in its first two wordings. Those of a page name the project, so they make sense without it. All rounds are of 24 December 2026:

<!-- table: memory -->
| Part, round | Question about | Its answer | Answers that name it, with the text | Without the text |
|---|---|---|---|---|
| `memory`, 1 | Bootstrap | `--bs-ratio` | 2 of 2 | 1 of 2 |
| `memory`, 1 | Chart.js | `proportional` | 2 of 2 | 1 of 2 |
| `memory`, 1 | CMSIS | `425` | 2 of 2 | 0 of 2 |
| `memory`, 1 | FlatBuffers | `with_internal_capacity` | 2 of 2 | 0 of 2 |
| `memory`, 1 | Hatch | `1.18.0` | 2 of 2 | 0 of 2 |
| `memory`, 1 | Jujutsu | `1.97.1` | 2 of 2 | 0 of 2 |
| `memory`, 1 | just | `1.50.0` | 2 of 2 | 1 of 2 |
| `memory`, 1 | Okio | `3.20.0-SNAPSHOT` | 2 of 2 | 0 of 2 |
| `memory`, 1 | rustup | `180` | 2 of 2 | 2 of 2 |
| `memory`, 1 | RxJava | `derive` | 2 of 2 | 1 of 2 |
| `memory`, 1 | three.js | `256` | 2 of 2 | 0 of 2 |
| `memory`, 1 | uv | `build-dependency-hashes` | 2 of 2 | 1 of 2 |
| `memory`, 1 | Uvicorn | `zttp` | 2 of 2 | 2 of 2 |
| **`memory`, 1** | **all 13** | | **26 of 26** | **9 of 26** |
| `memory`, 2 | Bootstrap | `font-tabular-nums` | 2 of 2 | 0 of 2 |
| `memory`, 2 | Chart.js | `test/specs/fixtures.spec.js` | 2 of 2 | 0 of 2 |
| `memory`, 2 | just | `1.60.0` | 2 of 2 | 0 of 2 |
| `memory`, 2 | rustup | `bump-init-sh` | 2 of 2 | 0 of 2 |
| `memory`, 2 | RxJava | `tag` | 2 of 2 | 0 of 2 |
| `memory`, 2 | uv | `system-certs-default` | 2 of 2 | 0 of 2 |
| `memory`, 2 | Uvicorn | `--limit-connection-max-age` | 2 of 2 | 0 of 2 |
| **`memory`, 2** | **all 7** | | **14 of 14** | **0 of 14** |
| `memory-data`, 1 | CycloneDX | `vdm-scan-grammar` | 2 of 2 | 0 of 2 |
| `memory-data`, 1 | Node.js | `154` | 2 of 2 | 0 of 2 |
| `memory-data`, 1 | Trivy | `3.4.0` | 2 of 2 | 0 of 2 |
| **`memory-data`, 1** | **all 3** | | **6 of 6** | **0 of 6** |
| **`memory`, every round** | **the 11 that are in the test** | | **22 of 22** | **0 of 22** |
| **`memory-data`, every round** | **the 3 that are in the test** | | **6 of 6** | **0 of 6** |
<!-- /table -->

[`memory.json`](memory.json) has every question and every answer, word for word. [`TestTheTableOfTheMemoryIsCounted`](memory_test.go) counts the table from it.

**What followed.** In round 1 the model knew the answer to seven questions about pages, and [others took their place](#the-pages-of-html-to-markdown). Round 2 asked only these. So for the 11 pages of the test, **no answer without the page names the fact, and every answer with it does**. In `memory-data`, no answer without the file named the value, and no answer with the file doubted it. [Three more files](#the-data-of-toon) were chosen after that. Their round has 12 sessions and is **not recorded yet**.

**Two tries are few.** When the model names a fact in one of five tries, two tries miss that in 64 of 100 cases (0.8 × 0.8). So look at all jobs together, and not at one.

```sh
go run ./cmd/sessions record --plan sessions/reading.toml --part memory --size memory-again --out .cache/sessions/memory-2 --yes
go run ./cmd/sessions record --plan sessions/reading.toml --part memory-data --size memory-again --out .cache/sessions/memory-data-2 --yes
jq -r 'group_by(.arm)[] | "\(.[0].arm): \(map(select(.passed)) | length) of \(length) answers name the fact"' .cache/sessions/memory-2/measures.json
```

## The rule, fixed before the first session

**Main question of each part:** does the job have another list price with the tool than without it?

1. The size is fixed: **130 pairs for each tool and part**, a session with the tool beside one without it, from 13 jobs in 13 projects. Nothing that a recording shows changes this number. The pilot compares nothing. (Two jobs of `html-to-markdown` [left the count](../readings/DECISIONS.md) after their recording and took their pairs with them. That part has 110 from 11 projects.)
2. **Stage 1** is the first part of it, five runs of every job, one for each wording: 65 pairs. Its page says "first part" and that quality is not proven, and never "held".
3. **"Proven"** needs both: the projects go the same way more often than chance allows (sign test, below 2.5% at each of the two looks: 11 of 13, or 10 of 11), and the whole 95% interval is on that side of zero.
4. Anything else is "not proven", after stage 1 and at the end, with its interval. That does not mean "no saving". There is no third stage. (Until 24 December this rule had two phrases, "not proven yet" and "no difference shown". The program has one word for both, and it claims less.)
5. Jobs, wordings and checks do not change between the stages. If the recording stops after stage 1, it stays marked as a first part.

The limit is 2.5% because looking twice gives chance two tries. 11 of 13 projects by chance has a probability of 2.2%, and 10 of 11 one of 1.2%, so two looks stay below 5%.

**Quality** has its own question: were the answers as often right as without the tool? Stage 1 rarely proves that. Until it is proven, the page says beside a saving that quality is not proven. With fewer than 35 different jobs the page says "held on these jobs", never "held".

Right answers, facts, times, reasoning and requests are published beside the price, with their intervals. They are not main questions, and the page must not call them proven by this rule.

## What the size can show

Before the first session we had only an estimate from trials: 130 pairs show a change in price of about 11% to 16%, and stage 1 alone one of about 14% to 20%. The recordings say more. A real change of [this size](../../docs/EXACT-RULES.md#the-smallest-change-that-a-test-could-have-seen) would be proven in about four of five recordings like these: [-12.1%](../../results/work-esbuild-paste.json "comparisons[arm=esbuild,against=original].metrics.cost in dollars.visible_pct") for pasted files, [-11.4%](../../results/work-esbuild-repo.json "comparisons[arm=esbuild-command,against=no-tool].metrics.cost in dollars.visible_pct") in the repository. **A real change of 10% can stay unseen.** "Not proven" never means that there is none.

## Start

```
go run ./cmd/sessions sizes --plan sessions/reading.toml
go run ./cmd/sessions record --plan sessions/reading.toml --part esbuild-paste --size pilot
```

## What changed after the first session

**The requests are the recorded ones.** Each published recording holds the text of its requests, and [`TestEveryRequestIsTheOneThatWasRecorded`](../../docs/plans_test.go) compares them with the files here.

**The checks changed.** The recording of `esbuild-paste` started while the checks of the free answers were still being tested. The finished checks judged every stored answer again, on all sides alike. Our rule is that nobody reads a result before that.

**The planted facts and the listed facts** of the 26 jobs for esbuild did not change. That is our word: our working history would show it, and it is not public.

**The plan grew** by the parts of the other tools, and it got new estimates of what a session costs. One thing changed for an old part. Stage 1 of both recordings for esbuild ran in the home folder `/home/bench`. Since then it is `/home/dev`, as the [/home/dev/chat](../../cases/work-esbuild-paste/recording.json "commands.original.env.CHAT") of the published recording shows, because the old name speaks of a test. [Whether that changed anything](../../docs/LIMITS.md#the-agent-can-notice-that-it-is-tested).
