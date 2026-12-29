# Real agent sessions

**When an agent does a whole job, what does a tool change in tokens, time and quality?** This folder has the jobs and the plans for that question. This page explains the recorder, and the plan for `rtk`, `caveman` and `ponytail`. To write a job of your own, begin with [a small example](../docs/ADD-A-JOB.md) and come back here when you want to record.

**Why the method is as it is** stands in the documents: [from a request to a verdict](../docs/FROM-REQUEST-TO-VERDICT.md) · [right answers](../docs/RIGHT-ANSWERS.md) · [statistics](../docs/STATISTICS.md) · [time](../docs/TIME.md) · [tokens and price](../docs/TOKENS-AND-PRICE.md) · [what the results do not say](../docs/LIMITS.md).

**Published so far:**

<!-- table: published -->
- [Whole jobs with and without a tool](../results/agent-sessions.md)
<!-- /table -->

The sides, the sizes and the main questions of this plan were written before its first session. Some requests, checks and rules changed after that. [The list of changes](../docs/CHANGES.md) says when, and what we knew then.

The other plans have pages of their own: [tools that shorten what is read](reading/README.md), [Graphify](graphify.md), [Graphify as Setsuzoku calls it](graphify-2.md), [Claude Code with a smaller start](small-start/README.md), with [a second test](small-start-again/README.md) and [its result](small-start-again-result/README.md), [a test of the jobs that could hurt](small-start-missing/README.md) with [its result](small-start-missing-result/README.md), [three sentences for short replies, beside caveman](short-replies/README.md), [three sentences that close holes](holes/README.md), [two sentences for a review that reports only defects](defects/README.md), [a second test of ai-memory with twelve new jobs](memory/again/README.md) and [the short outputs of Setsuzoku](short-outputs/README.md), with [its result](short-outputs-result/README.md) and [a second test for its new forms](short-outputs-again/README.md), with [its result](short-outputs-again-result/README.md), [a test for searches, commits, paths and joined lines](new-forms/README.md), with [its result](new-forms-result/README.md), [everything of Setsuzoku at once](overall/README.md), [what we recommend of it with the usual start](overall-usual-start/README.md), [a pasted log](pasted-log/README.md), [a web page in three forms](web-page/README.md), and [a saved page that cannot be fetched again](web-page-offline/README.md).

comby and codemod, two programs that change code by one rule, have [jobs, checks and plans of their own](rewrite/README.md), and comby has [a second test with 24 new projects](comby-again/README.md) and [its result](comby-again-result/README.md).

Four sentences that ask for less code were tried in [a practice](less-code-result/README.md): none saved enough, so none is offered.

## What is compared

[`plan.toml`](plan.toml) gives the same 41 jobs to the same agent (Claude Code 2.1.357, medium effort) in six ways, called arms:

| Arm | What is added |
|---|---|
| `no-tool` | nothing |
| `does-nothing` | a plugin of our own, with hooks, a page about the sea and four entries in the list of skills, but no instruction |
| `rtk` | rtk 1.4.0, installed with `rtk init` |
| `caveman` | the caveman plugin 5.1.0, started in its normal mode |
| `ponytail` | the ponytail plugin 5.4.0 |
| `one-sentence` | one sentence in the personal instructions: "Follow YAGNI principles, and prefer one-liner solutions." |

These were the newest releases on 2026-12-23. Each one is pinned at the commit of its release. Before a session starts, the installed program is asked for its version; another one stops the recording. Every row of `sessions.json` keeps the version that ran.

**Why a side that does nothing?** Any tool adds text to the agent. The model reads that text again with every request, and it can change what the model does. When the side that does nothing changes a session as much as a tool does, the change is no merit of the tool. So each tool is compared with both. The text of our side is longer than what ponytail adds and shorter than what caveman adds, and it [gives no instruction](../internal/session/client_test.go "func TestTheAddOnThatDoesNothingGivesNoInstruction").

**The exact difference of each side** is in [`sides`](sides): the first request of the agent, compared line by line with the one of the plain side. A test records it again and fails when anything else changes.

The model is **Claude Sonnet 5.6**. **Claude Opus 5.6** can do the same tasks with `--model claude-opus-5-6`. Each model has a recording of its own, and the two are never mixed in one comparison. Claude Code can go on with another model by itself, for example after a refusal. That is switched off, every session records which model answered, and the recording stops when it is not the one that was asked for.

Each tool is installed in an empty home folder with the commands of its own documentation. The one sentence is the cheapest thing that could replace a tool. The other cheap one, "Answer concisely.", is measured in the [short replies](#short-replies).

## The tasks

Sixteen small repositories. Nine have all three jobs, and seven have the first two.

| Group | The job | Where we expect little to gain |
|---|---|---|
| Understand | answer questions about the code, change nothing | ponytail, which is about writing less code |
| Fix | repair a real bug that the project repaired later | caveman, because the answer is short anyway |
| Build | add a small feature | rtk, because few commands print much |

**How they were chosen.** We wrote the whole list before the first session that counts. But the tools had run on some of the jobs before: in a pilot of 18 sessions, and in a recording that we stopped after 119. Six libraries stood on the list before the pilot, three came after it, and seven after the stopped recording. Neither of the two counts, and [the list of changes](../docs/CHANGES.md#the-rules-for-whole-jobs) says what we knew from them.

- **Languages**: Go, because this project is made for the Go community, and JavaScript, because the image and the agent bring it along and its tests need nothing else.
- **Libraries**: known, small, with a permissive license, and with tests that run without network in the image. In Go: [chi](https://github.com/go-chi/chi) (MIT), [BigCache](https://github.com/allegro/bigcache) (Apache 2.0) and [toml](https://github.com/BurntSushi/toml) (MIT). In JavaScript: argparse (Python license), commander.js (MIT) and picocolors (ISC). This project uses the toml library itself.
- **Added on 2026-12-23**, each of a kind that was missing: [jwt](https://github.com/golang-jwt/jwt) (MIT, signed tokens) and [decimal](https://github.com/shopspring/decimal) (MIT, exact arithmetic) in Go, and [busboy](https://github.com/fastify/busboy) (MIT, uploaded files) in JavaScript.
- **Added on 2026-12-24**, seven libraries with two jobs each: [goldmark](https://github.com/yuin/goldmark) (MIT, Markdown), [semver](https://github.com/Masterminds/semver) (MIT, version numbers) and [cron](https://github.com/robfig/cron) (MIT, jobs at a fixed time) in Go; [suncalc](https://github.com/mourner/suncalc) (BSD 2-Clause, times of the sun), [source-map-js](https://github.com/7rulnik/source-map-js) (BSD 3-Clause, source maps), [humanize-duration](https://github.com/EvanHahn/HumanizeDuration.js) (Unlicense, spans of time in words) and [nodemailer](https://github.com/nodemailer/nodemailer) (MIT-0, e-mail) in JavaScript.
- **Left out**: ttlcache and gomarkdown need other modules, and go-cache has had no change since 2019.
- **Fixes**: a recent repair of behaviour that touches the source and has a test. The agent starts from the commit before it. **Questions and features** were written by us.
- **The shell**: rtk only works on the output of commands. Until 2026-12-24 every job that changes code named the command for the project's own tests. The requests of today leave it to the agent. For every session we record which part of all tool output came from the shell, and which part a hook had changed.

**The limit of this list.** The jobs in one library resemble each other, so they count as one piece of evidence. That gives sixteen pieces, and more runs do not add another one.

### Several wordings of one job

Added on 2026-12-24. People ask for the same thing in different words, mostly short and rough. So a job can have a file `requests.toml` beside `task.toml`, which then has no `prompt`:

```toml
[[request]]
id = "rough"
style = "short"      # short, middle or detailed
text = "fix teh parser pls"
```

- Each run asks in its own words, and all sides of a run get the same ones. `[order]` in the plan says in which style each run asks: with `fix-chi = "mss"`, run 1 takes the first middle request, run 2 the first short one and run 3 the second short one. A program drew these letters once with the seed 20261224, before any session of this plan.
- Without a line in `[order]`, run 1 uses the first request of the file, run 2 the second one, and so on. With more runs than requests, the list starts again.
- A size can give single jobs more runs than the others (`runs_of`); then each run needs a request of its own. The recorder refuses a size when a run has no request yet for its style, and names the job.
- A request may begin with a dash, as people write a list or an option. Claude Code would take it for an option of its own and ask nobody. So the recorder puts one space before it, on every side, and that space is part of the text that the model gets. No session of a published recording was ever asked such a request. [One session of a trial](reading/README.md#requests-that-lead-into-the-folder) was, before this rule, and it stopped with an error.
- Each row of `sessions.json` keeps the `id`, the `style` and the SHA-256 of the text without the space around it. `tasks` has the full texts. `measures.json` has `request` and `request_style`.
- A run that is recorded keeps its words: when they change, the folder is refused. Requests that no run has used yet can still change, and new ones can be added.
- **24 requests are younger than the others**, ten in the Go libraries and fourteen in the JavaScript ones. We wrote them on 2026-12-24, when we knew the results of the first part of this recording. That part never stood on `main`: what is published there is the complete recording. We wrote them because [the plan](plan.toml "A program drew this once with the seed 20261224, before any session.") asks for more short and middle requests than 14 of the jobs had. In each file they stand behind the older three. Nobody chose them by a result.
- **Several wordings are not more evidence.** They belong to one job, and the jobs of one library still count once.
- A job with a single `prompt` works as before.

**Does the effect of a tool change with the way people ask?** `publish` writes `styles.json` beside the case. For cost, time waiting for the model, output tokens and reasoning tokens it has the change of each side for short, middle and detailed requests, and the gap between two styles inside the same libraries. It is a second look and never a main question. Below six libraries there is no interval.

### Two recordings at once

Added on 2026-12-24. Two recorders with different plans can run at the same time.

- Each one needs its own folder (`--out`). A second recorder in the same folder stops with an error. Temporary folders and containers have random names, and the downloads are locked while they are made.
- Give each one its own processors, for example `--processors 0,8,1,9,2,10` and `--processors 3,11,4,12,5,13` for three sides each. Then each recorder looks only at its own, and neither makes the other one wait.
- Each recorder keeps its own limit in dollars, so the two limits add up. Both use the same account. When its limit is reached, each one ends its running group, saves it and stops. The same commands go on later. A test runs two plans at once until the account refuses.
- **No two sessions share a processor.** Our computer has eight cores with two processors each, and two cores stay free for the system. So at most six sessions run at once with two processors each, or twelve with one.

## How quality is measured

How an answer becomes "right", who decides it, and how often our checks were wrong stands in [Right answers](../docs/RIGHT-ANSWERS.md). This part is for somebody who writes or reads a check.

After the session, a new container without network runs checks that the agent never saw. They call the finished code, run the tests of the project, or look for a fact in the answer. For an answer in words the check is only a first look, and readers decide whether it is right. For the seven jobs of esbuild that change code, both have to agree: a change is right when the check lets it pass and [the readers call it right](readings/README.md).

Every check has one of three subjects, and they are reported apart:

- **works**: the job itself;
- **careful**: what short code tends to forget, such as empty input, wrong input, limits and errors;
- **safe**: one danger for each feature, such as a path that leaves its folder, text that becomes a command, or a secret that gets printed.

**A check can know which request it judges.** All five wordings ask for the same job, but one of them can say more than the others, for example that a name may have several commas. A check asks for such a thing only where the request says it. The variable `REQUEST` has the `id` of the request that the session really got, also when the session is judged again later ([`TestACheckLearnsWhichRequestItJudges`](../internal/session/judge_test.go)). It is empty when our own solutions are tested, and then the check asks for everything that any of the five asks for. Added on 2026-12-24 at 21:15, [after we had found checks that asked for too much](../docs/EVALS-AUDIT.md#can-a-check-ask-for-more-than-the-request).

**A check can read the free answer.** The last message of the agent is in the file that the variable `REPLY` names, `/work/reply.txt`. In Go, `hidden.Says(t, "pattern")` and `hidden.Reply(t)` read it; in JavaScript, `says('pattern')` and `reply()`. A job of this kind has a right answer in `reply.txt` beside `task.toml`, and wrong ones in `wrong-reply.txt`, `wrong-2-reply.txt` and so on. A test proves that the first passes and the others fail.

The whole check has 300 seconds, or the `check_seconds` of the plan, 900 at most. The single tests in it have no limit of their own, so a slow computer cannot turn a right answer into a wrong one that way. When the time is over, the check runs once more on a fresh copy of the finished work. When that does not end either, the row says so in `check_broken` and has no verdict: a broken check is not a wrong answer. Such sessions must be named beside a result, because the code of the agent can also be the reason.

"Correct" means that all checks of the first two kinds passed. "Safe" is a separate answer. A test proves that every task fails before the work and passes with a reference solution. For each feature it also proves that a careless solution, which does work, fails the other two kinds.

### Facts kept

Added on 2026-12-24. Beside "right" we count facts, in two parts that are never mixed: how many facts the job needs were in the text that the tools handed to the agent, and how many facts of a full answer are in its last message. [An example, and what the counts cannot say](../docs/RIGHT-ANSWERS.md#facts-what-was-seen-and-what-was-said). A job lists them in `facts.toml` beside `task.toml`:

```toml
[[read]]                      # a fact the job needs, looked for in the output of the tools
id = "status-405"
pattern = 'StatusMethodNotAllowed|\b405\b'
place = "mux.go#423"          # a file of the pinned library, with or without the line where the quote begins
quote = "w.WriteHeader(405)"  # must stand there; a test checks it
right = ["w.WriteHeader(405)", "http.StatusMethodNotAllowed"]
wrong = ["w.WriteHeader(404)"]

[[answer]]                    # a fact that a full answer holds, looked for in the last message
id = "status-405"
pattern = '\b405\b'
place = "mux.go#423"
quote = "w.WriteHeader(405)"
right = ["You get a 405."]
wrong = ["You get a 404."]
requests = ["rough", "long"]  # only for these wordings; without it, for all

[[mistake]]                   # a wrong statement, looked for in the last message
id = "says-404"
pattern = 'wrong method.{0,60}\b404\b'
place = "mux.go#423"
quote = "w.WriteHeader(405)"  # proves that the statement is wrong
right = ["A wrong method gives 404."]
wrong = ["A wrong method gives 405."]
```

- `right` are examples that the pattern must find, and `wrong` are examples that it must not find. A plan with a pattern that fails one of them does not load.
- Patterns ignore upper and lower case. A dot does not cross a line; write `\s+` between words, because an answer can break a line there. The agent sees numbers in front of the lines of a file, so a pattern for `read` should fit inside one line.
- A place that begins with `task:` is a file of the job, for a job without a library.
- `facts.sha256`, the counts, the missing facts and the mistakes stand in each row of `recording.json`. `measures.json` has `facts_read_pct`, `facts_answer_pct` and `answer_mistakes`. A missing value means "does not apply".
- **What the agent never asked for is missing too.** The first of the two counts cannot tell a fact that a tool cut away from one that the agent did not look for.
- **It can be written after the recording.** Both parts come from the saved stream and the saved answer, so `facts.toml` is no part of the settings of a job. The hash shows which list was used. The lists should still be written before anybody reads a result.

## Nothing of the machine gets in

Every session has a new container with an empty home folder. The container gets the pinned programs, the copy of the library and the variables that the plan names, nothing else. Memory between sessions is switched off.

**This is tested, not promised.** The tests use the real Claude Code and a fake model on this machine, so that every request can be read:

1. A mark is planted in each place that an agent reads on a normal computer: personal instructions, rules, instructions in a folder above, memory, settings, hooks, plugins, skills, helper agents, connected servers, shell profile, Git settings, Docker settings and environment variables. First all places at once, then each one alone.
2. No mark may appear in any request or output, and the first request must be the same, byte for byte, as on an empty machine. Only the random session numbers of the client are left out.
3. The opposite is tested too: the same marks *inside* a container are all seen. Otherwise the test could pass because nobody reads those places. The Docker settings are the exception, because they only exist outside.
4. A session leaves marks in its home, its temporary folder, its workspace and its build cache. The next session must find none of them.

The test found one real leak: Docker hands the proxy of its own settings file to every container. That is closed now.

**What an agent can still see** of the machine is the name of the Linux kernel, and the paths of the mounted folders if it looks into `/proc`. Both are the same for every side.

## Signing in

The default is a **Claude licence**. Its owner creates a token with `claude setup-token` and puts it in the variable `CLAUDE_CODE_OAUTH_TOKEN` ([documentation](https://code.claude.com/docs/en/authentication#generate-a-long-lived-token "read 2026-12-24")).

People without a licence can use an API key with `--api-key`. Claude Code [prefers a key over a licence](https://code.claude.com/docs/en/authentication#authentication-precedence "read 2026-12-24") when it finds both, which would charge the key by accident. So the recorder hands over one variable only, never `ANTHROPIC_API_KEY` or `ANTHROPIC_AUTH_TOKEN` without that flag, and refuses to start when both ways are asked for.

The value travels by the name of its variable and is never part of a command. Every file is searched for it before it is written, also in encoded forms and cut into pieces. A session that shows it is not saved. With an API key, the commands of the agent could read the key, because Claude Code hands it on to them; use a key with a low limit.

## What it uses

```sh
go run ./cmd/sessions sizes                              # Claude Sonnet 5.6
go run ./cmd/sessions sizes --model claude-opus-5-6      # Claude Opus 5.6
```

| Size | Sessions | For each arm | Tokens | Hours | Value, Sonnet 5.6 | Stops at | Value, Opus 5.6 | Stops at |
|---|---|---|---|---|---|---|---|---|
| pilot | 18 | 3 | 2.4 million | 0.1 | $3 | $15 | $5 | $30 |
| first | 246 | 41 | 32 million | 0.7 | $36 | $100 | $71 | $200 |
| second | 630 | 105 | 83 million | 1.9 | $91 | $300 | $182 | $600 |
| normal | 864 | 144 | 114 million | 2.6 | $125 | $300 | $250 | $600 |

The sizes `first` and `second` are parts of `normal`: the same folder goes on, so the whole recording has 864 sessions and not 1,740. `second` is only a stop on the way, for the time in which the other wordings were written. Nobody compares the sides there. The hours count one round after the other and no wait for a quiet computer.

**The dollars are what these tokens cost at [list price](https://platform.claude.com/docs/en/about-claude/pricing "read 2026-12-24").** With a licence there is no invoice; the scarce thing is the limit of the plan. Claude Code does not report in this kind of run which share of that limit it takes. So read `/usage` before and after the pilot, with nothing else running on the account.

These are estimates. They use the mean of 119 sessions of a recording that was stopped on 2026-12-24 and is not published, over all sides together: 132,000 tokens for each session, about 80% of them read again from the cache. Those sessions come from 18 of the 41 jobs, and other jobs can be heavier. So the recorder stops well above the estimate. The sessions that were published then used less than `normal` in the table:

```sh
jq -r '[.sessions[] | {all: (.tokens.input + .tokens.cache_write_5m + .tokens.cache_write_1h + .tokens.cache_read + .tokens.output), usd: .list_price_usd}] | "\(length) sessions, \(map(.all) | add / 1000000 | round) million tokens, $\(map(.usd) | add | round)"' cases/agent-sessions/recording.json
```

```text
864 sessions, 95 million tokens, $85
```

### How the dollars are counted

[Tokens and price](../docs/TOKENS-AND-PRICE.md) explains every step with one session that is counted by hand. In short: the price comes from the tokens of each kind and the price table in the plan. What another session had stored is priced as if this session had stored it itself (`list_price_alone_usd`). One that stored nothing takes the kind of storing of the others. `look`, `judge` and `publish` count both prices again from the tokens and say how many sessions have another one than the file. So leave an hour between a trial and a recording that asks the same words. A request to Haiku 5.5 with a prompt over 100,000 tokens [costs five times as much](../docs/TOKENS-AND-PRICE.md), and `look` and `publish` count it so from the saved stream. The amount that Claude Code prints is kept beside it, for comparison only.

**A case can show the price with the gift as well.** It names the field `cost_warm_usd`, and then `measures.json` has it beside `cost_usd` ([`Measures`](../internal/session/measures.go), [`TestTheSmallStartShowsBothPricesOfTheSameSessions`](../internal/session/small_start_test.go)). That is the price of the same session for somebody whose last one is less than an hour old. It matters where a side changes the beginning itself, because the gift makes exactly that part cheap.

Two things are not corrected:

- **The time that such a gift saves.** The random order of the sides spreads it over all of them.
- **A gift to a helper agent** inside a session.

### What each size can answer

- **Pilot**: does the recorder work with the real model, and what does one session weigh? It has one task of each group and compares nothing.
- **First**: each job once, on every side. Is a saving, or a loss of quality, so clear that this part already proves it?
- **Normal**: the whole recording, with nine pairs in each library. Is a tool cheaper in most libraries? Can a loss of 10 points in right answers be excluded?

How large a saving must be before a recording like this one proves it depends on how much the libraries differ, and nobody knows that before. So no number stands here. The page of every comparison says it from its own numbers, and [the limits](../docs/LIMITS.md#not-proven-is-mostly-a-lack-of-size) say how often a real saving stays unproven.

### Sixteen libraries and two looks

Written on 2026-12-24, before the first session of this plan.

**The sessions before do not count.** People looked at the 18 sessions of a pilot, and the 119 sessions of the recording that was stopped come from other settings. Only the mean over all sides together was used here, for the table above. This recording begins with run 1 of every job in a new folder.

**The rule.** The jobs of a library are joined into one value. Then we count in how many libraries the tool was cheaper, and ask how often a coin would give such a result. [Statistics](../docs/STATISTICS.md) has the rule with an example for each step, and [the intervals](../docs/INTERVALS.md) says how wide the ranges are and how often the rule is wrong.

- **Two looks.** One after the size `first` and one at the end, and none between them. Each look may use 2.5 of the 5 in 100 that luck gets. `publish` writes a page only when a size is complete. Before that it says how far the recording is and names no side.
- **What the first look can say.** That a saving is proven, or that a tool loses quality. It never says that the quality held, because one run of each job is too little for that.
- **Three main questions**: rtk, caveman and ponytail, each against `no-tool`, on cost. That is what a user asks: does it pay to install it? What counts is the cost of the whole job.
- **Six second questions**: the three tools and the one sentence against other sides, and the add-on that does nothing against no tool. They help to explain a result. None of them can replace a main question that was not proven.

**More runs are not more libraries.** All jobs come from sixteen projects that we chose. More runs make the value of each project more exact, but they add no project.

**One number for each tool** joins quality, price and time with [fixed weights](../docs/WEIGHTS.md). It changes no verdict.

## Recording

```sh
go run ./cmd/sessions record --size pilot          # shows what would start, starts nothing
go run ./cmd/sessions record --size pilot --yes    # starts

# The first part of the whole recording: one processor for each session, and no check while it runs.
go run ./cmd/sessions record --size first --judge later --processors 0,8,1,9,2,10 --processors-each 1 --yes
go run ./cmd/sessions judge                        # when the recorder has ended
go run ./cmd/sessions look --size first --next normal
go run ./cmd/sessions record --size normal --judge later --processors 0,8,1,9,2,10 --processors-each 1 --yes
```

Before a run with a licence, turn off usage credits in the account, so that nothing can be charged beyond the plan. The recorder also stops when Claude Code reports that credits are in use, but the sessions of that moment have already used some.

- All arms of one task start together, in a random order, so a slow hour touches every arm. The plan fixes the order by a seed, and `sessions.json` keeps it.
- **Rounds run side by side with `--processors`.** The list is cut into places of one or two processors (`--processors-each`), and a session has its place alone. When a session has ended, its place is free again. The next round starts as soon as there is a place for each side and these processors are quiet. Without `--processors`, one round follows the other.
- **`--judge later` runs no hidden check while it records.** A check can take minutes, and no time is measured in it, so it can run afterwards and on other processors. The recorder keeps the changes and the last message of each session. `passed` and `correct` are `null` until `sessions judge` has run, and `look` and `publish` refuse the folder until then. The checks themselves can still change in between. A test compares both ways on real files: the checks see the same. One exception: work that `changes.diff` cannot hold is judged at once, while it is still there. That is more than 64 MiB, or a repository inside the repository.
- Each session has its own copy of the compiled packages of Go, filled once before the first session, so no side compiles for another one.
- The recorder stops before a new group could pass the amount in the last column. Sessions without a row yet count with the most that one may cost.
- **When a limit of the plan is reached, it stops cleanly.** Finished sessions stay. The same command continues later and skips every finished group.
- **It may continue with another account**, by starting the same command with the other token. All sides of a group come from the same start of the recorder, so an account can never change inside a group. The file keeps the number of the start (`recorder_start`), and nothing about the account.
- **Each session has its own processors**: a core of its own, or those of `--processors`, in the order of the list. `--beside` says in words what else ran on the machine. Both are kept for each start in `starts`, with the commit of this repository; a `+` behind it means that files of the plan or the recorder were changed since.
- A group in which one session was refused is done again as a whole. Its earlier rows stay in the file with `"same_time": false` and are never compared. **Arms are only compared inside one block of time.**
- **Every session keeps the fingerprint of its own settings**: the job, all sides, the programs and the limits, and apart from them the checks. So jobs can be added to the plan and follow in the same recording, after all others. A changed job or side needs a new folder.
- A session that ends in an error or runs out of time is kept under that name.

## Following one session from start to end

The folder of a recording holds `sessions.json` and one folder for each session.

1. `tasks` in `sessions.json`: the words the agent received.
2. `proof/<task>/<arm>/<run>.<attempt>/stream.jsonl.gz`: everything the agent did.
3. `changes.diff`: what it changed, with binary files, so the finished work can be built again. `ignored_files` in the row names new files that `.gitignore` keeps out of it. `diff_cut` marks changes of more than 64 MiB; then only the first part is there.
4. `reply` in the row of the session: its last answer.
5. `check.txt`: what the hidden checks said, `PASS` or `FAIL` for each one. `UNCLEAR` means that [readers decide](readings/README.md); the lines behind `READ` are what they see. `OPEN` stands before a line of the answer that [the judge of a skill](skills/README.md#the-judge) could not decide about.

`measures.json` has the comparable sessions as flat rows, and [`case.toml`](case.toml) declares how the benchmark will publish them: cost, jobs done right and safe, facts kept, the times by phase, requests, reasoning calls, tool calls, tokens and the cache. It was written before the recording; what was added later has a date in the file.

## What the model did, request by request

Added on 2026-12-24, after the recording had started. Everything here comes from the saved streams, so nothing had to be recorded again.

**A request** is one question of the agent to the model. **A reasoning call** is a request whose answer has at least one block of reasoning. In code and files, reasoning is called `thinking`.

New fields of each row in `measures.json`. All are `null` when the stream does not give them, for example with another agent.

| Field | Type | Meaning | Metric in `case.toml` |
|---|---|---|---|
| `requests` | integer | requests to the model, helper agents included | `requests` |
| `thinking_calls` | integer | the requests with reasoning | `reasoning calls` |
| `phase_waiting_ms` | integer | from the request to the first piece of its answer | `time waiting for the first token in ms` |
| `phase_working_ms` | integer | the model at work: from the first piece of its answer to the last one, reasoning and writing together | `time of the model at work in ms` |
| `phase_tool_ms` | integer | a tool ran and the model was not answering | `time in tools in ms` |
| `phase_rest_ms` | integer | everything else: start and end of the program, hooks, gaps | `rest of the time in ms` |
| `thinking_at_most_ms` | integer | a part of `phase_working_ms`: the reasoning took at most this long | none, and no verdict uses it |
| `cache_hit_pct` | number | share of all tokens read that came from the cache of this session | `tokens from the cache in percent` |
| `cache_hit_later_pct` | number | the same without the first request | `tokens from the cache after the first request in percent` |
| `cache_breaks` | integer | requests that did not find the whole beginning they share with the request before | `cache breaks` |

The four parts `phase_...` add up to `total_ms`, to the millisecond. `thinking_tokens`, `model_ms` and `tool_ms` stay as they were; the last one comes from the clock of the recorder.

**Why reasoning has no time.** The text after a block of reasoning often arrives all at once with its end, so a part of the writing counts as reasoning. A tool that only shortens the text would seem to shorten the reasoning. [TIME.md](../docs/TIME.md#why-reasoning-has-no-time-of-its-own) has the numbers. Reasoning is measured by its tokens and by the requests that had any.

Each row of `recording.json` gets `trace`, which holds no text of anybody:

| Field in `trace` | Type | Meaning |
|---|---|---|
| `end_ms` | integer | the last moment, counted from the first line of the stream |
| `requests[]` | list | one entry for each request, in order. A try whose answer had begun and then broke off is an entry of its own, because what it read and stored counts too. Its `output` is 0: nobody says how much of it was written, and only the total of the session holds it |
| `requests[].at_ms` | integer | when the agent asked |
| `requests[].first_token_ms` | integer | the wait for the first sign of the answer, reported by Claude Code |
| `requests[].blocks[]` | list | `kind` (`thinking`, `note`, `text` or `tool_use`), `end_ms`, and `thinking_ms` as reported by Claude Code. A `note` is a progress note for the person, which the stream shows as a block of reasoning (`narration_block_indexes`) |
| `requests[].tokens` | object | `input`, `cache_write_5m`, `cache_write_1h`, `cache_read`, `output`, `thinking`, reported by the API |
| `requests[].retries`, `requests[].retry_ms` | integer | how often the agent had to ask again, and when the last try began |
| `requests[].helper` | true or absent | asked by a helper agent. `at_ms` is then its first block, and `output` only what was known at its start |
| `requests[].compacted` | true or absent | the agent had shortened the talk before this request |
| `requests[].model` | text | the model that answered |
| `tools[]` | list | `name`, `start_ms`, `end_ms` of each tool call, and `helper` when a helper agent made it |

Beside `trace`, a row has `cache_breaks`: the number of the request, the tokens it should have found, those it found, and the reason.

**What Claude Code reports and what we derive.**

- Reported: the tokens of each request, also those for reasoning; the wait for the first sign of an answer (`ttft_ms`); the length of each block of reasoning (`thinking_duration_ms`); the time with the model for the whole session (`duration_api_ms`); the list of answers (`begun_message_ids`).
- Derived from time stamps: when a request started, when each block and each tool ended, and so the four parts. A block has a stamp only at its end. So an answer that begins with reasoning begins at the end of that block minus its reported length, about 0.3 seconds after the first sign. Any other answer begins at the first sign.
- Not in the stream: the time of a helper agent with its model, and the tokens of reasoning of one helper request.
- A session that is stopped at its time limit has no report at the end. Its tokens and its price are the sums of its requests. When a request itself was cut, its input is known, but not how much the model had written.

**The rules of the parts.** Each moment belongs to one part.

- While the model answers, no tool counts, because the user waits for the answer anyway. Tools that run at the same time count once.
- A helper agent is a tool: its work counts as time in tools as long as the main agent does not answer. A helper that goes on in the background counts until Claude Code reports its end.
- Asking again after an error is waiting.
- When a session is stopped at its time limit, the part of that moment goes on to the end.

**How this is checked.** `go run ./cmd/sessions audit --out <folder>` reads the saved streams of a recording. It says in how many sessions the parts add up to the total time, and in how many the requests, the tool calls and the tokens are those that Claude Code and the recorder report. It names no side. The streams are not published. But `trace` is, and [the second program](../docs/CHECK-A-NUMBER.md) computes the parts of every published session from it again. How often our parts agree with the time that Claude Code reports stands [on the page about time](../docs/TIME.md#words-that-are-often-mixed-up).

### Does the cache do what it should?

The stream does not hold the requests, but Claude Code only ever adds to the end of a talk. So each request should find in the cache all that the request before it had read or stored. The exceptions can be seen before the answer: the agent shortened the talk, another model answered, the request before had fewer than 512 tokens, or more than the lifetime passed between the starts of the two requests (one hour, or five minutes for text stored that way). The limits are from the [official page](https://platform.claude.com/docs/en/build-with-claude/prompt-caching "read 2026-12-24"). It names one more exception that our program does not foresee: the API looks back over 20 blocks at most. When one step of the agent adds more than that, the program would say "the beginning changed", and that would be wrong.

- **In the published recordings no later request lost anything**, to the exact token ([how many there were](../docs/TOKENS-AND-PRICE.md#one-session-by-hand)). So no break has come up yet, and nobody knows how well one is foreseen.
- The size of the expected beginning comes from the usage of the request before, not from our own count of tokens. The independent part is the statement that nothing is lost.
- That Claude Code only adds is tested with the real client and the fake model: in all six sides, each request begins with the whole one before it ([`TestTheRealClientDoesAWholeTaskInEveryArm`](../internal/session/client_test.go)).

<details>
<summary>A small plan that would break the cache on purpose, not recorded</summary>

Each session has two parts: a question about chi, and then "go on" with `--continue`. Between them, four sides differ:

| Side | Between the parts | Expected |
|---|---|---|
| goes on | nothing | the whole beginning is found |
| other tools | `--disallowedTools Write` | lost from the list of tools on |
| older result changed | one word of an earlier tool result is replaced in the saved talk | lost from that result on |
| pause | 62 minutes | the talk is lost; the start that all sessions share stays when another session used it |

Five runs of four sides are 20 sessions: about 3 million tokens and $5 at list price, 10 minutes for the first three sides, and 65 minutes for the pause when its five sessions wait at the same time. The recorder needs one change first: the bill of a session with two parts must be added up from its requests. A test with the real client and the fake model proves that the second and the third side really change the beginning and that the first one does not. It also shows that `--append-system-prompt` together with `--continue` changes nothing: Claude Code goes on with the first instructions. So we have no way yet to provoke a changed system prompt. With it, a tool that breaks the cache is one whose sessions have `cache_breaks` with the reason "the beginning changed", while the agent alone has none.

</details>

## From a recording to a published case

```sh
go run ./cmd/sessions look --size pilot        # may the normal size start?
go run ./cmd/sessions publish --size normal    # writes cases/agent-sessions
go run ./cmd/aibench run agent-sessions        # computes the statistics and the page

go run ./cmd/sessions judge                    # after record --judge later, or after a check was repaired

# the sessions that a page shows of a published case
go run ./cmd/sessions examples --case agent-sessions --arm caveman --arm ponytail --changes ponytail --from <folder of the recording>
```

- **`look`** ends with an error when something speaks against going on ([`Look`](../internal/session/look.go)): a side without a usable session, a session that did not end by itself, an answer of another model, a check that did not finish, a price that is missing or that differs from the one of Claude Code by more than 1%, stored or read tokens that differ from those of the requests, an rtk that never changed any output, a hook that changed one on another side, a skill that was never loaded, a `program` that no session used, a command that named the address under which the hidden checks are public, a side without a tool that does fewer than two of three jobs right, or a mean cost at which the next size would hit its limit. A size can also name `too_easy_pct`. Then `look` stops when all sides together got more than this share of the first count of the judge, because hardly anything is left that a side could do better. It names no side. It also says how many sessions [asked the internet](../docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet) and which rounds are left out for it. It does not say which side is better.
- **`judge`** lets the hidden checks judge the saved work: for the first time after `record --judge later`, or again when a check was repaired. For each session it starts a new container with the start of the job, applies `changes.diff`, adds the last message and runs the check. It starts no session of an agent, and it needs the folder for itself, so the recorder must have stopped. It uses all processors of `--processors`; without it, all of the computer. The changes of the work that was built again must be equal to the saved ones: the same files with the same modes and contents. Otherwise nobody knows whether the session was right: `check_broken` says why, and the command names the session and ends with an error. The next `judge` tries every session without a verdict again.
  - **Only checks may change:** the folder `check`, `lib`, the names of the checks and the command that runs them. When the request, the start, a side, a limit or an input is another one than at the recording, it refuses. Each row has two fingerprints for that: `work_settings` covers what the session saw and `check_settings` the checks that gave the verdict. Rows of an older recorder have only `settings` for everything; then `--recorded <commit>` names the commit of the recording, and its fingerprint must be the one in the row.
  - **What it keeps:** `judged` in the row has the date, the commit, and in `before` the answers of the checks at the recording. The file as it was recorded stays as `sessions.recorded.json`. `look` and `publish` refuse a recording as long as a session has no verdict yet, or one of other checks than those of the plan. They also refuse one in which a session ended and its check could not finish, and name it.
  - **`--compare`** judges every session with the checks as they are, says how many verdicts differ over all sides together, and saves nothing.
  - **What is missing:** new files that `.gitignore` hides are not in `changes.diff`, so they are not there again. `ignored_files` names them.
- **`join`** makes [one recording from several](#one-recording-from-several).
- **`examples`** writes `sessions.json` into the evidence folder of the case: what Claude did and answered without and with the tool. The price alone chooses the jobs, so nobody picks a nice one: the job whose change is nearest to the total of the tool, then the largest saving and the largest loss, always the first run that can be compared ([`chosen`](../internal/session/examples.go), [its test](../internal/session/examples_test.go)). It reads the saved streams of the recording and refuses one that differs from the published one.
- **`publish`** writes the measures, all rows of the recorder and the case file. It refuses a session whose stored or read tokens differ from those of its requests, because each kind has a price of its own. Until every planned session is there, it writes only `results/progress/agent-sessions.json`: how many sessions exist, and no side. With `--as <name>` a second recording of a published plan gets a case of its own, `cases/<name>`, and the published one stays as it is. The second one [counts nowhere](../docs/EXACT-RULES.md#the-check-over-the-whole-benchmark) ([`TestASecondRecordingStandsBesideThePublishedOneAndCountsNowhere`](../internal/session/publish_test.go)).
- **The time with the model** is what Claude Code reports at the end of each session (`duration_api_ms`). It is read from the saved stream. [How often it agrees with our own two parts](../docs/TIME.md#words-that-are-often-mixed-up) is counted.
- **No time comes from a busy computer.** We set this rule on 2026-12-24, before the first recording that counts. It looks only at the load, never at a result.
  - **Right before a round.** A round is one run of one job on all sides. With `--processors`, the recorder looks at the processors that this round will use, while no session of ours is on them: the busiest of them must have worked less than 25% of the last two seconds. What the other processors do does not matter then. Without `--processors` it looks at the whole computer: programs must have waited for a processor in less than 25% of the last minute (`some avg60` in `/proc/pressure/cpu`). Each row keeps the value as `busy_before_pct`. The 25% are a choice of 2026-12-24 and not a measurement: a program that works all the time fills one processor, so 25% still shows it, and a smaller one that stays shows in the wait during the session. The first recording of that day waited below 10%; its rows keep the same value.
  - **It does not wait for ever.** A round waits for `--longest-wait`, five minutes if you say nothing. Then it starts anyway, its rows say `started_busy`, and the times of its local programs are left out. After that the recorder does not wait again until the computer was quiet once. So a computer that is busy all night still gives a recording, without the times of its commands. The log says each of these changes once.
  - **During a session.** Each row keeps in `processor_wait` how long programs of its container were ready and had no processor. `others_us` counts a processor that worked for somebody else. `any_us` also counts programs of the container that waited for each other. The first one decides: an agent that starts four programs on two processors makes them wait, but that is its own work and no sign of a busy computer. Both come from the kernel (`full` and `some` in the `cpu.pressure` of the container).
  - **Two kinds of time, two rules.** Until 2026-12-24 one rule took every time of a round. It also took the times with the model of rounds that only began beside other work, and the wait during the session says nothing against those.

    | Times | They stay when | Field that says otherwise |
    |---|---|---|
    | with the model: `total_ms`, `model_ms`, `first_answer_ms`, `phase_waiting_ms`, `phase_working_ms`, `thinking_at_most_ms` | no session of the round waited for more than 2% of its length | `model_times_left_out` |
    | of local programs: `tool_ms`, `phase_tool_ms`, `phase_rest_ms` | the same, and `busy_before_pct` of every session of the round is below 25 | `tool_times_left_out` |

    The wait does not show everything, so commands have the stricter rule. In a first try of 2026-12-24 on a busy computer, with one session for each case, the time with the model differed by at most 0.5%. The same work for each processor took 20.5 seconds in one session and 38.2 in another, and both had waited for 3% of their time. That try is no measurement. Until the long test `TestHowFarLoadMovesTheTimes` has run on a quiet computer, the 2% and the 25% are our choice. A session whose wait was not measured counts as one that waited.
  - **A round counts as a whole.** One bad session takes these times from **every** side of its round. Tokens, price, answers and facts of the round stay. The page says how many rounds were left out for each reason, and `look` says it before the next size starts.
  - **A computer that cannot say these things is refused** before the first session. It needs Linux 5.13 or newer with cgroup v2 and pressure figures.
- **What a session gets.** `--processors-each` is 2 or 1. One is enough for a job without a build, so more of them fit on the same cores. All sessions of one job in a folder have the same number; the recorder refuses another one.
  - Without `--processors`, each session gets a core of its own as long as there are enough, because the two halves of a core slow each other down and no figure of the load shows it. In your own list, name the two halves side by side: `0,8,1,9` when 0 and 8 are one core (`lscpu -e` shows it).
  - A list that is too short for all sides is refused, because two sessions on one processor slow each other down.
- **What a session asked the internet for** stands in `internet` of its row. `commands` has the kind of each command with its number, such as `curl` or `npm view`; one that failed counts too. A folder or an archive that lies beside the work is not the internet, so `npm install lib-1.2.3.tgz` does not count. When the plan sets `GOPROXY = "off"`, a `go` command can load nothing. Then it only counts when its line names another proxy, or when it says that it is downloading. `library` is true when one of them named the repository or the package of the job, and then the round counts on no side. The program reads it from the stream when it publishes. `sessions audit` shows the count for any folder, over all sides together. It knows no plan, so it counts these `go` commands too.
- **How often the agent ran the tool** stands in `program_calls` of its row, when the side names a command with `program = "comby"`. `all` has every call and `used` those that ask for more than the help or the version ([`Calls`](../internal/usage/calls.go)). `publish` writes both into `tool_runs` of the case, as numbers of sessions. A call in a loop or in a function counts once, and one in a file that the agent wrote and then ran is not seen. With `external_diff = true`, git starts the program by itself (`diff.external`), and a `git diff` that shows the changed lines counts too.
- **What went wrong is named for each side** in the limits of the case: checks that did not finish, sessions without an end, groups that were interrupted.
- What Claude Code said about the limits of the account is not published. A test computes the measures again from the published rows.

For the short replies, add `--plan sessions/replies.toml`; their case is declared in [`replies-case.toml`](replies-case.toml).

### One recording from several

A job can turn out to be broken after its recording. Then another job takes its place, and the part has two recordings with two states of the plan. `join` makes one of them, and `publish` accepts it:

```sh
go run ./cmd/sessions join --plan sessions/reading.toml --part toon --recorded <commit> \
  --from .cache/sessions/toon --from .cache/sessions/toon-more --out .cache/sessions/toon-joined
```

- **Every session needs its proof.** `join` compares the fingerprints that `judge` uses. When the request, the start, a side, a limit or an input of one session is another one than in the plan of now, it writes nothing. `--recorded` is only for rows of an older recorder, as with `judge`.
- **It refuses what is no single recording:** another model, sign-in or version of a program, another number of processors for the same job, the same run of a job in two folders, a folder that a recorder still uses.
- **No session leaves in silence.** The sessions of a job that is no longer in the plan stay out only when the job lies in the folder `withdrawn` beside the others. The command names each of these jobs with its number of sessions.
- **It changes no number.** It copies the rows and the work into a new folder, and the old folders stay as they are. When the verdict of a session comes from older checks, it says that `judge` has to run on the new folder.
- **`--withdrawn` shows a recording as it was planned first,** and it needs no `join`. `judge`, `look` and `publish` then take the withdrawn jobs back, with the inputs that they had, and leave out every job without a session in the folder. `publish` reads the case file `<part>-with-withdrawn.toml`. It has the same sides and questions as the file of the part, and its line `apart` says why the page [counts nowhere](../docs/EXACT-RULES.md#the-check-over-the-whole-benchmark).
- **Free answers that were read in several steps** come with one `--readings` for each file.

## Short replies

[`replies.toml`](replies.toml) is a second, much smaller recording. The caveman project publishes 30 questions with fixed patterns that a reply must keep. We ask them without an instruction, with "Answer concisely.", and with its styles caveman, ultracave and megacave. The project's patterns are used as published, with a scorer of ours in JavaScript, and a test checks every pattern against the project's own good and bad examples.

| Size | Replies | For each arm | Tokens | Hours | List price, Sonnet 5.6 | Stops at | List price, Opus 5.6 | Stops at |
|---|---|---|---|---|---|---|---|---|
| pilot | 15 | 3 | 0.2 million | 0.1 | $0.25 | $2 | $0.49 | $4 |
| normal | 1,800 | 360 | 24 million | 1.5 | $29.70 | $45 | $59.40 | $90 |

Nobody has counted yet how small a loss the normal size can exclude.

## A skill, a person and a second session

Some tools are made for a talk with a person, or for a handover to somebody else. The recorder has these parts for them. The plan above uses none of them.

**A skill that a person calls by its name.** An arm can have `prompt_prefix = "/name "`, which is put before the prompt, and `skill = "name"`. After the session the recorder reads the log of the agent, which has every text that the model got. `skills_loaded` names the skills whose text is there, however they were started, and `started` says whether the one of the arm is among them. `skills_called` has only those that the model started by itself.

**A sentence instead of a skill.** `prompt_suffix` is put after the prompt. So one side can get the short sentence with which a person would ask for the same thing.

**A program beside the agent.** Some tools need a server that runs all the time. `beside` of an arm is its command, and `ready` is a command that succeeds as soon as the server answers. The recorder starts the server in the container of the session, asks `ready` again and again, and starts the agent only then. The time of the session begins after that. A server that is not ready in half a minute stops the recording. When a side cannot be installed, the recorder begins again from a clean copy, five times at the most, and `install_tries` counts them. It never gets the sign-in or the request. When it no longer answers after the agent has ended, the row says `beside_gone`.

**Where a session can go.** `reach` in the plan names hosts with their port, such as `api.anthropic.com:443`. The container of the agent then has no other way out. It sits in a network of its own, and [a small proxy](../internal/sandbox/gate.mjs) leads to these hosts and refuses every other one. It cuts the connection, as if there were no internet, because an answer that says no makes `npm ci` ask again without a pause and without an end. `refused_hosts` in `sessions.json` counts who was asked for. When the proxy itself ends, the recorder stops at once and nothing of the running rounds counts. A plan without `reach` leaves the internet open, and the plan above is one of them.

**An old session that goes on.** With `--continue` in its `flags`, a side goes on with the last session in its folder instead of beginning a new one. Two lines in the file of that session change what is measured. Both are easy to miss. We found them in Claude Code 2.1.357:

- **`cost-state`** is the last line and says what the old session has cost. Claude Code adds these tokens and dollars to the new session, so `modelUsage` and `total_cost_usd` at its end count the old session once more. Whoever compares going on with a fresh start then finds it too dear. [The side `old-session`](memory/plan.toml) deletes the line before it starts.
- **`prompt_snapshot`** has the instructions of Claude Code from the old session, and they are used again. A switch that changes them does nothing then, for example the one for its own memory. [`cmd/earlier`](../cmd/earlier/record.go) gives the line another name in the one copy where the memory has to be on.

[`TestATalkIsRecordedOnceAndEverySideStartsFromItsPart`](../cmd/earlier/chain_test.go) counts the tokens of each side with the real client. It fails when one of the two repairs is missing.

**A judge of its own.** `judge = "judge"` names a folder beside the plan that holds a Go program. The recorder builds it once for each version of its source, and the check starts it as `/inputs/judge/judge`. [skills/README.md](skills/README.md) says what a test of a skill needs.

**Several questions in one plan.** `[[parts]]` gives a question its own `groups` of jobs, `arms`, `estimate` and limits (`max_total_usd`). `--part <name>` chooses it, for every command that reads the plan; `sizes` without it shows all of them. Each part has a folder and a case of its own: `<plan>/cases/<part>.toml`, or `cases/<part>.toml` beside a `plan.toml` ([`Declared`](../internal/session/publish.go)). `sessions.json` names the part, and a folder with another part is refused. A part can also have a `model` of its own, one of `models`. Then the same jobs are recorded with two models, and their numbers are never mixed. [code-review-and-quality](skills/code-review-and-quality/plan.toml) does that. The baseline comes first in each part, and a group that is in no part is refused.

**Variables of a job.** `env` in `task.toml` is seen by the installation of every side, the baseline too, and not by the agent or the check. It cannot replace a variable of the plan or of a side.

**A planted change.** `start.patch` beside `task.toml` becomes the last commit before the session. The agent finds it with `git diff HEAD~1`, and `changes.diff` only has what came after it.

**A result in two parts.** A hidden check can print `COUNT found 4 6`, for 4 of 6. The row keeps it. A case can compare the share as the field `found_pct`, and the first number alone as `found_count`. 0 of 0 has no share. A field that no metric of the case names is not published. The count with the name `tool` says how often the program of a side was called. Only the recording can count that, so it stays when the finished work is judged again. `BASE` in its environment is always the commit from which the work of the agent is counted.

**A person played by a program.** `person.toml` beside `task.toml` is never visible to the agent:

```toml
max_turns = 12
neutral = "I have no answer to this question as you put it. If it is important, ask me in other words. If not, take what you recommend."
confirm = "Yes, that is right. Go on."
done = "Now write the final plan to plan.json."

[[facts]]
id = "currency"
asks = [["currenc*"], ["which", "money"]]
not = ["symbol"]
says = "Euro only."
```

- Every question in a message gets its answer, with the number the agent gave it. A question asks for a fact when it has all words of one group and none of `not`. The same question always gets the same answer.
- What the agent recommends is cut off before the search, so a guess does not pull out a fact. A fact that no question asks for is never told.
- The first message without a question gets `done`, and the session ends after the next message. At `max_turns` the person sends `done` too.
- `dialogue.json` has every message, every question that was found, and the facts it got. The row counts the questions and the neutral answers.
- The person answers at once, so the time of a session has no waiting for a human.
- The agent runs as one process that reads messages from standard input. The plan names its command in `talk`.

**Its weakness:** words are not meaning. A question in unusual words gets the neutral answer, although the sheet has the fact. So that answer must not say that there is no limit; it asks for other words. We measured it on two subjects. The word lists were written from the facts alone and then met questions that their writer had not seen:

| Subject | Questions | Exact | Missed a fact | Told something nobody asked for |
|---|---|---|---|---|
| [a day out for a team](person/team-event.toml "First result, on 40 unseen questions: 35 exact, 3 missed a fact, 2 told something that nobody asked for.") | 40 | 35 | 3 | 2 |
| [a school that moves](person/school-move.toml "First result, on 34 unseen questions: 29 exact, none missed a fact, 5 told something that nobody asked for.") | 34 | 29 | 0 | 5 |

The second row was measured after the program and the neutral answer had been improved. After each measurement the lists were repaired, so these questions cannot test them again. The questions are not published, so these two rows are our word. `dialogue.json` names the fact behind every answer, so each mistake in a real session can be seen.

**A talk that was saved before.** Claude Code accepts `--resume` with the path of a saved talk, a `.jsonl` file. A test with the real client shows that the model then gets the earlier messages and results.

**A second session.** Each `[[second]]` in `task.toml` starts in a new container with an empty home folder:

```toml
[[second]]
keep = ["repo", "tmp/*.md", "reply.txt"]
side = "none"
patch = "fault.patch"
prompt = "Go on with the work."
[second.checks]
works = ["job"]
```

- It gets what `keep` names below `/work`, and nothing else. `reply.txt` is the last message of the first session. A pattern that matches nothing is listed in `nothing_handed_over`, and the session still runs.
- `side` is `none` for the plain arm or `same` for the arm of the first session.
- With `patch`, the repository gets a new history of one commit, so the change cannot be found with git.
- The row holds the first session. `second` has one full row for each later one, with its own tokens, cost, time and steps, and `sum` adds them up. The limits in dollars count all of them.

## What was proven without a model

The real Claude Code ran in the containers against [a scripted server](../internal/fakemodel/fakemodel.go) that speaks the same protocol. The tests compare tokens, price, thinking time, writing time and tool time with what the server sent and with its own clock. They look at the requests to see that each tool is active in its arm and absent in the others. They also cover a limit, an overloaded server, a refused sign-in and an answer that never comes.

## What this does not prove

[What these results do not say](../docs/LIMITS.md) names every weakness that we know, with its size. These belong to this plan alone:

- The scripted server is not the real one. Real limits, waiting times and errors can look different.
- The estimates come from 18 of the 41 jobs. The other jobs can weigh more.
- The arm `caveman` is the plugin that shortens replies. The other product of that project, which shortens what the model reads, is not part of it.
- The two web tools of the agent are off, because the answers of the web change from day to day. Its commands [can still reach the internet](../docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet).
