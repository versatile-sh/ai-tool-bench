# What does a job cost with everything of Setsuzoku on?

Written on 28 and 29 December 2026, before any session, but for [one project that left later](#one-project-left-during-the-recording). [The plan](../overall.toml) runs it, [this page](rule.md) says how every job was picked, and [`FROZEN.txt`](FROZEN.txt) has a hash of each file that decides something. Where a file changed since, the earlier hash stands there, too.

## Question

Our tests have asked about single parts of Setsuzoku, each on jobs that suit the part. Their savings come from different jobs, so nobody may add them up. This test asks for the one number that is missing: **the price of the same jobs with plain Claude Code and with the whole of Setsuzoku 0.3.0 on, and whether the work is as often right.**

**Published so far:**

<!-- table: published -->
- [Whole jobs with everything of Setsuzoku on](../../results/overall.md)
<!-- /table -->

## The two sides

| Side | What it is |
|---|---|
| `nothing` | Claude Code 2.1.357 as it comes |
| `setsuzoku` | the same, installed and switched on [with the public commands](../overall-side/install.sh), and started with `setsuzoku claude` |

On are all parts that a person can switch on in 0.3.0 and that lost no answers in our tests:

| Part | Functions |
|---|---|
| smaller start | `claude-short.gentle` |
| map of the code (Graphify) | `graphify.what-breaks`, `graphify.how-reaches` |
| pasted text | `flavors.json`, `html-to-markdown.pasted-page` |
| JSON in files | `jq.json-compact` |
| lists, search, history | `lists.find`, `lists.ls`, `paths.ls-files`, `search.grep`, `search.git-grep`, `search.rg`, `history.log`, `blame.lines` |
| changes and counts | `changes.diff`, `changes.show`, `status.status`, `git-short.status`, `counts.wc`, `joined.lines` |

`html-to-markdown` leaves out a few addresses of links, and Setsuzoku switches it on only after a person has said yes to that loss once, [with a public command](../overall-side/install.sh). An earlier draft of this page had our own form in its place. We changed it before the freeze and before any session, and no job was changed for it.

These stay off:

| Part | Why |
|---|---|
| `claude-short.four-tools` | it takes away helpers, skills and the web, so work that needs them is lost |
| `graphify.who-calls` | [no saving was proven](../../results/graphify-2-callers.md) |
| `esbuild`, `html-text` | they leave out comments and names, or the addresses of links |
| `page` | our own form for web pages. In a test of whole jobs it was as cheap as `html-to-markdown` and no better, so it leaves release 0.3.0 |
| `rtk`, `difftastic`, `toon`, `ast-grep`, `caveman`, `ponytail`, `one-sentence` | they lose something, or no saving was proven |
| `jq.pasted-json` and the older short forms of `find`, `ls`, `git`, `grep` and `wc` | another function that is on does the same and loses nothing; only `git-short.status` stays on, because no other function takes a plain `git status` |

## The jobs

Six kinds, one job of each in every project. Every kind has the same weight, because we know no honest count of how often people do each.

| Kind | The job | Which part could help |
|---|---|---|
| `code` | who calls a function, and in every second project who depends on it over one more step | the map in one half; in the other half it is off |
| `change` | give a function a new name everywhere and change nothing else; a hidden check compares every file | search |
| `data` | three values from a pasted JSON file | the form for pasted JSON |
| `page` | two addresses and a heading from a pasted web page | `html-to-markdown` |
| `commands` | three messages: the history of a file, a search, a list of files | the short forms |
| `plain` | two constants from one named file | none; here Setsuzoku should do nothing |

The smaller start is there in all six. It is the part that we expect to give most, because all these sessions are short.

No request names a tool or asks for a certain command, and the program that picks the jobs does not know what our forms do with a text. Two choices can still suit Setsuzoku: a JSON file needs a list of at least six records, and pasted files have at least 4,000 characters. Nobody needs help with a smaller one, and our forms do nothing there.

## Size

| Size | Projects | Jobs | Sessions | It stops at | We expect |
|---|---:|---:|---:|---:|---:|
| `pilot` | 1 other | 6 | 12 | $4 | $1.40 |
| `final`, as planned | 24 | 144 | 288 | $50 | $33 |
| `final`, as recorded | 23 | 138 | 276 | $50 | $32 |

All prices are list prices. The pilot counts nowhere.

We expect a saving of about 30%, and between 20% and 40%. [Our page about sizes](../../docs/INTERVALS.md#how-often-a-real-saving-is-proven) has a recording with 144 pairs in 16 projects. It proves a real saving of 20% in 62 to 100 of 100 recordings, and one of 30% in 97 to 100. Ours was planned with 144 pairs in 24 projects and has 138 in 23. A saving of 10% would be proven in 12 to 85 of 100, so this test can miss a small one.

## How it is judged

1. **Right first.** The usual rule of this repository: the work is held when a loss of 10 points or more can be ruled out. Without that, a lower price is no result.
2. **Then the price.** The first measure is the list price of the whole session, with everything that a person pays: the start, the texts that the hooks add, and the answers. What a session found in the cache of another one is priced as if it had stored it itself. The second price counts it as found, which is the case for somebody who starts one session after another.
3. **Each kind apart,** as a table that decides nothing. A kind has 23 pairs. That can show a large difference in price and no difference in quality.

Answers come from the project itself and never from a program of ours that is on in the test. A second script worked out each of them again in another way. What the program of the check cannot decide goes to two AI models that do not see the side.

We look once, after all 276 sessions. When the recording stops at its price, what is there is reported as a first part and not as a result.

## One project left during the recording

On 29 December 2026 at 05:11 UTC we took the six jobs of the project `iris` out of the size `final`.

- **What happened.** The recording stopped after 120 of 288 sessions, when it wanted to prepare `iris`. Seven text files of that project have Windows line endings, and its settings tell Git to change them. So the copy that the recorder commits is not the same as the commit of the project, and the step that looks for the real history found nothing.
- **Why the jobs left.** Another way to prepare the projects would have been a change for all of them, and the 120 sessions would have counted for nothing. All other projects of the test have the same files before and after.
- **What we knew.** No session of `iris` had started, on either side. Nobody had compared the two sides. The reason has nothing to do with a side, because the step comes before Setsuzoku is installed.
- **What stayed.** The other 138 jobs, their answers, their check, both sides, the order, the rule for the result and the price at which it stops. `sessions join` showed that the 120 sessions still fit the plan.

The six jobs are still in this folder. [A test](../../internal/session/same_tree_test.go "TestEveryRecordedProjectKeepsItsTreeWhenItIsCommittedAgain") now finds such a project before a recording.

On the same day we repaired [the file that publishes the result](../overall-case.toml), also before anybody had compared the sides. It described the side `setsuzoku` in a way that our program refuses. [A test with made-up sessions](../../internal/session/overall_case_test.go "TestTheRecordingOfEverythingCanBePublishedWhateverItSays") found that. No question and no measure changed.

## The result

Written on 29 December 2026, after all 276 sessions and after the readers. [The page of the result](../../results/overall.md) has every number.

- **Right jobs:** 137 of 138 with everything on, and 138 of 138 without. A loss of 10 points or more is excluded.
- **Price:** all jobs together cost 41.8% less. In a typical project it is 42.1%, with a range of 41.0% to 43.4%. Less than an hour after another session they cost 44.5% less.
- **By our table below** this is "cheaper, but with fewer right jobs", because one job fewer is right.

**These are short jobs of about 10 cents.** With everything on they cost about 6 cents. The same saving in cents is a smaller share of a longer session.

| Kind | Without, in cents | With, in cents | Saved, in cents |
|---|---:|---:|---:|
| `page` | 11.70 | 6.17 | 5.53 |
| `code` | 9.24 | 4.70 | 4.53 |
| `commands` | 11.89 | 7.39 | 4.50 |
| `data` | 11.42 | 7.07 | 4.35 |
| `change` | 8.51 | 5.36 | 3.15 |
| `plain` | 7.53 | 4.40 | 3.13 |
| all | 10.05 | 5.85 | 4.20 |

**Roughly three quarters of the saving comes from the smaller start.** This is an estimate, because we did not measure the parts apart. In the `plain` jobs nothing but the smaller start is at work, and they save 3.13 cents. If it saves the same in every other job, that is 3.13 of 4.20 cents. Less than an hour after another session it is less: 1.08 of 2.15 cents.

**The renames took longer.** In a typical `change` job the time with the model was 12% longer, with a range of 4% to 20%. Our rule does not call that proven, and we have no explanation. For all jobs together this time is 9% shorter, which is not proven either.

### The one job that is not right

The third question of `shiori-page` asks for the address of a link, as written in the page. The page has `?mimetype=text/plain`, and the answer has `?mimetype=text%2Fplain`. Both open the same page. `html-to-markdown` writes the part after the `?` in its own way, and [it has no option against that](https://github.com/JohannesKaufmann/html-to-markdown/blob/v2.5.3/converter/url.go) (read on 29 December 2026). Among the 836 links of our 25 pages this is the only address that it changes like this.

The program of the check leaves such a text to readers. One called it wrong, one called it right, and the third, who decides, called it wrong. [The decision](../readings/DECISIONS.md) says what they got, and [the file](../readings/recorded/overall.json) has their words. We knew the side when we wrote the text for them.

## What we will say

We wrote this on 29 December 2026, while the recording ran, before anybody had compared the sides. The site takes the numbers from the result and picks one of them.

| Price | Right jobs | What the site says |
|---|---|---|
| lower, proven | a loss of 10 points or more is excluded, and not fewer are right than without it | cheaper |
| lower, proven | anything else that is not a proven loss | cheaper, but with fewer right jobs, or with no proof that they stay as many |
| not proven | not a proven loss | no saving is proven |
| higher, proven | not a proven loss | dearer |
| any | fewer, proven | fewer jobs were right, before any word about the price |

The number beside it is the change of the price of all jobs together. Under it stand the price soon after another session and the right jobs of both sides.

## What this test cannot show

- **Which part saved how much.** Only all of them together are measured.
- **Your own mix.** Whoever has more of one kind gets another number.
- **Long sessions.** The smaller start saves about the same amount in each session, so its share gets smaller in a long one.
- **What is missed when four tools are gone.** `setsuzoku claude` leaves out `Workflow`, `ScheduleWakeup`, `ReportFindings` and `ListAgents`. None of these jobs needs one.
- **Other languages, models and agents.** All 23 projects are in Go, with one model at one effort.
- **The time for the map.** It is made before the clock starts, as for every session on a project but the first one. It costs no tokens. A container cannot start another one here, so [a small program](../overall-side/bin/docker) runs the same call of Graphify without it.
- **Web pages with form fields as they are handled later.** In this test Setsuzoku handed over every web page as the Markdown of `html-to-markdown`. The rule that came after it gives a pasted page with form fields to our own page form instead. 21 of the 23 pages of the recorded jobs have no such field and would be handled as measured. Two have one (`oauth2-proxy-page` and `posting-page`), and this test did not measure them with our form. Without a way for form pages switched on, those two stay HTML, and we expect their jobs to cost more than measured here.
- **The web.** `WebFetch` and `WebSearch` are off on both sides, so that no answer comes from there.

## Do it again

The programs belong to release 0.3.0 of Setsuzoku. Until that release is out, its files have to lie in `.cache/inputs/v2` under the hashes that stand in the plan.

```sh
go run ./cmd/sessions sizes --plan sessions/overall.toml
go run ./cmd/sessions record --plan sessions/overall.toml --size pilot --out sessions/overall-pilot --yes
go run ./cmd/sessions look --plan sessions/overall.toml --size pilot --next final --out sessions/overall-pilot
go run ./cmd/sessions record --plan sessions/overall.toml --size final --out sessions/overall-recording --yes
go run ./cmd/sessions judge --plan sessions/overall.toml --out sessions/overall-recording
```
