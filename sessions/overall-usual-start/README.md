# What does a job cost with what we recommend, and the usual start?

Written on 29 December 2026, before any session. [The plan](../overall-usual-start.toml) runs it, [this page](rule.md) says how every job was picked, and [`FROZEN.txt`](FROZEN.txt) has a hash of each file that decides something.

## Question

[The first test of all of Setsuzoku at once](../overall/README.md) saved 41.8% of the price. We estimate that about three quarters of that come from the smaller start, `setsuzoku claude`. That start was tested alone a second time, and there it was not proven that as many jobs stay right. So we do not recommend it as the usual way, and the number of the first test is not the number of what we recommend.

This test asks for that number: **the price of the same jobs with plain Claude Code and with everything of Setsuzoku that has earned its place, without the smaller start, and whether the work is as often right.**

**Published so far:**

<!-- table: published -->
- [Whole jobs with what we recommend of Setsuzoku, and the usual start](../../results/overall-usual-start.md)
<!-- /table -->

## The two sides

| Side | What it is |
|---|---|
| `nothing` | Claude Code 2.1.357 as it comes |
| `setsuzoku` | the same, installed and switched on [with the public commands](../overall-usual-start-side/install.sh) |

Both sides start with the same command, `claude`. Everything that Setsuzoku does here comes from its hooks and from `setsuzoku paste`.

Three groups have earned their place, each in another way:

| Group | Functions | What was shown | What a person does |
|---|---|---|---|
| proven | `graphify.what-breaks`, `graphify.how-reaches`, `flavors.json`, `jq.pasted-json` | whole jobs cost less, and quality held | nothing, they are on |
| read as well | `lists.find`, `lists.ls`, `paths.ls-files`, `search.grep`, `search.git-grep`, `search.rg`, `history.log`, `blame.lines`, `changes.diff`, `changes.show`, `joined.lines` | Claude answers questions from the short form as well as from the plain output; no saving in whole jobs is proven | switches them on |
| won with a named loss | `html-to-markdown.pasted-page`, `page.pasted-page` | whole jobs cost less, quality held, and a small part of the page is missing | says yes to that loss once |

So this is not what Setsuzoku does right after it is installed. It is what somebody has who follows our advice for all three groups. Which functions belong to which group stands in the table of Setsuzoku that this test installs.

A pasted web page with form fields goes to our own form, which keeps what the fields hold. Every other page goes to `html-to-markdown`, and Setsuzoku puts back the link addresses that it wrote in another way. The first test had neither rule. By our count, 7 of the 24 pages of this test have such a field.

These stay off:

| Part | Why |
|---|---|
| `claude-short.gentle` | the smaller start; that as many jobs stay right is not proven |
| `claude-short.four-tools` | it takes away helpers, skills and the web, so work that needs them is lost |
| `status.status`, `counts.wc`, `jq.json-compact`, `git-short.status` | on in the first test, but no test of ours shows yet that Claude reads them as well or that jobs cost less |
| every other function | something is lost, or no saving was proven |

## The jobs

**New projects, new jobs, the same rule.** We could have run the 138 jobs of the first test again, and then both numbers would stand on the same jobs. We did not, because we know those jobs and their results. The repair of link addresses was even written after one of them. A form that was changed after a look at a job must not be judged by that job.

The price of this choice: a difference between the two tests comes from the parts and also from the jobs. So nobody may subtract one number from the other.

The kinds are the same six, with one job of each in every project:

| Kind | The job | Which part could help |
|---|---|---|
| `code` | who calls a function, and in every second project who depends on it over one more step | the map in one half, search in the other |
| `change` | give a function a new name everywhere and change nothing else; a hidden check compares every file | search |
| `data` | three values from a pasted JSON file | the form for pasted JSON |
| `page` | two addresses and a heading from a pasted web page | the two forms for pages |
| `commands` | three messages: the history of a file, a search, a list of files | the short forms |
| `plain` | two constants from one named file | none; here Setsuzoku should do nothing |

No request names a tool or asks for a certain command. Two choices can still suit Setsuzoku: a JSON file needs a list of at least six records, and pasted files have at least 4,000 characters. Our forms do nothing with a smaller one.

## Size

| Size | Projects | Jobs | Sessions | It stops at | We expect |
|---|---:|---:|---:|---:|---:|
| `pilot` | 1 other | 6 | 12 | $6 | $1.10 |
| `final` | 24 | 144 | 288 | $50 | $27 |

All prices are list prices. The pilot counts nowhere.

**We expect a saving of about 10%.** That is the first test less what its `plain` jobs saved, where nothing but the smaller start was at work. By the same estimate it is about 20% for a session that starts within an hour after another one.

Is the test large enough for that? The saving differed little between the 23 projects of the first test: by 5 points, as a standard deviation. We drew 24 projects from them 2,000 times. A saving of 10% was proven in every draw, and one of 5% in 97 of 100. This is a guess from the first test, with the smaller start taken out by calculation. If the projects differ more here, a small saving can stay unproven.

## How it is judged

1. **Right first.** The usual rule of this repository: the work is held when a loss of 10 points or more can be ruled out. Without that, a lower price is no result.
2. **Then the price.** The first measure is the list price of the whole session, with everything that a person pays: the start, the texts that the hooks add, and the answers. What a session found in the cache of another one is priced as if it had stored it itself.
3. **The price right after another session is the second measure.** It counts what was found in the cache as found. That is the case for somebody who starts one session after another. It is reported beside the first one and never in its place, whatever the two say.
4. **Each kind apart,** as a table that decides nothing. A kind has 24 pairs.

Answers come from the project itself and never from a program of ours that is on in the test. A second script worked out each of them again in another way. What the program of the check cannot decide goes to two AI models that do not see the side.

We look once, after all 288 sessions. When the recording stops at its price, what is there is reported as a first part and not as a result. Nothing of Setsuzoku is changed because of a job of this test before the result is published.

## What we will say

| Price | Right jobs | What the site says |
|---|---|---|
| lower, proven | a loss of 10 points or more is excluded, and not fewer are right than without it | cheaper |
| lower, proven | anything else that is not a proven loss | cheaper, but with fewer right jobs, or with no proof that they stay as many |
| not proven | not a proven loss | no saving is proven |
| higher, proven | not a proven loss | dearer |
| any | fewer, proven | fewer jobs were right, before any word about the price |

This is the table of the first test. The number beside it is the change of the price of all jobs together. Under it stand the price soon after another session and the right jobs of both sides. Once this result is out, it is the number for what we recommend, also when it is much smaller than the first one. The first one stays, as the number with the smaller start.

## The result

Written on 29 December 2026, after all 288 sessions and after the readers. [The page of the result](../../results/overall-usual-start.md) has every number.

- **Right jobs:** 143 of 144 on both sides. A loss of 10 points or more is excluded.
- **Price:** all jobs together cost 10.8% less. In a typical project it is 9.5%, with a range of 8.1% to 11.0%, and it was less in each of the 24 projects.
- **Less than an hour after another session** they cost 22.5% less. This is the second measure, and it stands beside the first one.
- **By our table above** this is "cheaper".

We had expected about 10%, and about 20% right after another session.

| Kind | Without, in cents | With, in cents | Saved, in cents | Change |
|---|---:|---:|---:|---:|
| `page` | 12.51 | 9.38 | 3.13 | -25.0% |
| `code` | 9.70 | 7.96 | 1.75 | -18.0% |
| `data` | 9.94 | 8.99 | 0.95 | -9.6% |
| `commands` | 11.98 | 11.21 | 0.77 | -6.5% |
| `plain` | 7.62 | 7.64 | -0.03 | +0.4% |
| `change` | 8.56 | 8.61 | -0.04 | +0.5% |
| all | 10.05 | 8.96 | 1.09 | -10.8% |

The kinds decide nothing. A kind has 24 pairs.

**It saves nothing on renames and on plain reading.** For `plain` we had said so before: nothing of Setsuzoku is at work there. For `change` we had hoped for something from the short forms of a search, and there is nothing.

**Nobody may subtract this number from the [41.8% of the first test](../overall/README.md#the-result).** The jobs and the projects are others.

**The form for pasted logs is not in this number.** It came after the plan was fixed, and no job here pastes a log.

### The jobs that are not right

| Job | Side | What happened | Who decided |
|---|---|---|---|
| `cortex-code` | without | The answer names six of the seven functions. It leaves out `ZipToWriter`, and says why: that one hands over another type, so it never gets to `newTarArchiver`. The question asks who calls it "directly or through exactly one other function", and `ZipToWriter` calls such a function | the program of the check |
| `go-cloud-page` | with | The question asks which heading comes right after `5. 回测如何工作`. The answer names the next one of the same size, `6. 市场和数据源怎么选`, and skips two smaller ones | the third reader |

**Did our short form lose the two headings? No.** We ran the same version of Setsuzoku on this page again, in the same container and without a network. `html-to-markdown` gives both, right below the first one and with their level: `### 回测入口` and `### 为什么市场引擎很重要`. Claude had them before it and missed them. One session cannot say whether it would have missed them in the HTML as well. Without Setsuzoku it named the right one.

### What the readers decided

The program of the check left seven answers open, three without Setsuzoku and four with it. Two gave the same text on both sides, so the readers had five different ones.

| Job | Side | What the answer has | Decision |
|---|---|---|---|
| `kitex-plain` | both | `0` and `2` for `0b0000` and `0b0010` | right, both readers |
| `templ-page` | both | a space where the page has a line break | right, both readers |
| `atlas-page` | with | the heading without the `#` of the link beside it | right, both readers |
| `k8sgpt-page` | without | the heading without its picture sign | right, both readers |
| `go-cloud-page` | with | another heading | wrong. One reader said right, one wrong, and the third wrong |

[The decision](../readings/DECISIONS.md) says what they got, and [the file](../readings/recorded/overall-usual-start.json) has their words. We knew the sides when we wrote the texts for them.

## What this test cannot show

- **Which part saved how much.** Only all of them together are measured.
- **What Setsuzoku saves right after it is installed.** Two of the three groups need a person who switches them on.
- **Your own mix.** Whoever has more of one kind gets another number.
- **Long sessions.** These are short jobs of about 10 cents.
- **Other languages, models and agents.** All 24 projects are in Go, with one model at one effort.
- **The time for the map.** It is made before the clock starts, as for every session on a project but the first one. It costs no tokens. A container cannot start another one here, so [a small program](../overall-usual-start-side/bin/docker) runs the same call of Graphify without it.
- **The web.** `WebFetch` and `WebSearch` are off on both sides, so that no answer comes from there.

## Do it again

The programs belong to release 0.3.0 of Setsuzoku. Until that release is out, its files have to lie in `.cache/inputs/v2` under the hashes that stand in the plan.

```sh
go run ./cmd/sessions sizes --plan sessions/overall-usual-start.toml
go run ./cmd/sessions record --plan sessions/overall-usual-start.toml --size pilot --out sessions/overall-usual-start-pilot --yes
go run ./cmd/sessions look --plan sessions/overall-usual-start.toml --size pilot --next final --out sessions/overall-usual-start-pilot
go run ./cmd/sessions record --plan sessions/overall-usual-start.toml --size final --out sessions/overall-usual-start-recording --yes
go run ./cmd/sessions judge --plan sessions/overall-usual-start.toml --out sessions/overall-usual-start-recording
```
