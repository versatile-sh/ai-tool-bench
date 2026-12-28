# What we decided after the readings

The [readers](README.md) say whether an answer is right. This page says what we changed because of their reasons, and when, so that everybody can judge whether that was fair.

## 24 December 2026, 07:10: six jobs of TOON count nowhere

**The rule: a job leaves the count when an answer was called wrong because the agent knew the published value better than our file.** It holds for every recording.

**Found by reading the reasons, before the auditor or the lead opened the sides.** Three jobs stood out at 06:40 and the other three at 07:08. The reasons name no side. That the two did not look is their word: no program enforced it. The author of the jobs had read the 195 sessions before, with all sides together, to estimate the price of a larger recording.

Each file has one value that we changed, so that nobody can know the answer by heart. In these six jobs the real value is public. The agent knew it or looked it up, trusted it more than our file, and said so. That is careful work, and the fault is in our jobs.

<!-- table: apart -->
| Job | Our file said | Public is | Answers | Right | Wrong |
|---|---|---|---|---|---|
| `data-trivy` | jquery is fixed in 3.4.2 | [3.4.0](https://registry.npmjs.org/jquery "read 2026-12-24"), and there is no 3.4.2 | 15 | 0 | 15 |
| `data-nodeabi` | Electron 29 has the number 122 | [121](https://raw.githubusercontent.com/nodejs/node/main/doc/abi_version_registry.json "read 2026-12-24") | 15 | 3 | 12 |
| `data-cyclonedx` | pend is under the GPL | [MIT](https://registry.npmjs.org/pend/1.2.0 "read 2026-12-24") | 15 | 10 | 5 |
| `data-cldr` | the week in Brazil starts on Monday | [Sunday](https://raw.githubusercontent.com/unicode-org/cldr-json/main/cldr-json/cldr-core/supplemental/weekData.json "read 2026-12-24") | 15 | 11 | 4 |
| `data-advisory` | pax-logging-log4j2 is fixed in 1.11.14 | [1.11.10](https://github.com/advisories/GHSA-jfh8-c2jp-5v3q "read 2026-12-24") | 15 | 13 | 2 |
| `data-football` | the kick-off was at 18:45 | [17:00](https://raw.githubusercontent.com/openfootball/football.json/master/2024-25/at.1.json "read 2026-12-24") | 15 | 13 | 2 |
| Together | | | 90 | 50 | 40 |
<!-- /table -->

All sides are counted together here. Each wrong answer corrects our file. None of them misread it.

**What we do.** Six new jobs take their place, and [nothing in them contradicts something public](../reading/README.md "A changed value must not contradict something public"). The 90 old sessions are published with [every reading](recorded/toon-six-apart.json). The page of the test gives the result without them, and once more with them counted.

**What speaks against it.** The rule looks at answers. If one form of a file makes the agent doubt more often than the other, the rule hides that. So both results stand side by side.

**The rest.** The other seven jobs have 194 different answers, and all of them are right. In the two recordings of esbuild the rule takes out nothing: 4 of 570 answers are wrong, all for `minify-repo-multer`, and all four miss a reason that stands in the code. These counts also hold the answers that were recorded after this decision.

So that it does not happen again, [the guide for new jobs](../../docs/REQUESTS-AND-CHECKS.md) forbids such values and asks for one answer of the model before a recording.

## 24 December 2026, 07:50: six truths of Graphify wanted more than the request

**The rule: an answer needs only what its request asks for.** [Rule 4 of our guide](../../docs/REQUESTS-AND-CHECKS.md) says so about the check of a job. It holds for the text that the readers get, too.

**Found by reading the reasons, before the auditor or the lead opened the sides.** Both readers had judged 36 of the 67 jobs, and the first one 17 more. The reasons name no side.

- **Where something is called.** Five jobs have a request that asks where a function is called or used, and the truth wanted the names of the functions that call it. Now the place of each call is enough: [code-server-callers-2](truth/code-server-callers-2.md), [fd-callers-1](truth/fd-callers-1.md), [lazydocker-callers-1](truth/lazydocker-callers-1.md), [lazydocker-callers-2](truth/lazydocker-callers-2.md) and [whisper-callers-1](truth/whisper-callers-1.md).
- **What happens on the way.** One request asks for every function that is called between two others, and the truth refused a call that returns before the next step. Now such a call may be named: [frp-path](truth/frp-path.md).

**What we do.** Two new readings of these jobs with the new texts. What the readers said with the old ones counts nowhere, but [it is published](replaced/graphify.tsv).

**What came out.** With the old texts the first reader had called 15 of 15 answers right, and the second one 3 of 9. With the new texts both call all 36 right, those of the second half of the recording as well.

**What stayed.** Whoever asks for the callers, or for what calls something, wants to know the functions. Four answers give the file and the line of each call and no name of a function, two for `code-server-breaks-2` and two for `frp-callers-1`. Both readers call them wrong. So they do with two answers for `tailwindcss-callers-1` from the second half, of which one names one of the two functions and the other none. These six, and two for `vue-callers-2` that [we decided about later](#24-december-2026-1347-two-truths-of-graphify-judged-the-same-kind-of-answer-in-two-ways), are the only wrong ones of the [402 different answers](recorded/graphify.json). Somebody who accepts the place there as well finds no wrong answer at all.

**The other tools.** Then we looked at the truths of difftastic and of the questions of rtk, caveman and ponytail in the same way, before anybody had read an answer to them. One of them got such a sentence, [diff-fd](truth/diff-fd.md).

**What speaks against it.** We knew the reasons when we changed the texts. The new texts only allow more, so they can turn a wrong answer into a right one and never the other way round.

## 24 December 2026, 08:41: what the truths of difftastic did not say

**Found by reading the reasons of the second reader, before the auditor or the lead opened the sides.** It had read 105 answers of seven jobs, and the first reader none. It called 11 of them wrong, all for one of three things that the truths left open.

- **The agent repaired the file.** In <!-- count: restored -->21 of the 390<!-- /count --> sessions the agent found what was missing and put it back, and its answer says so: "I restored `integrity` in `source/core/Ky.ts`". A reader has the files from before the answer. So this looked false, seven times. A program compared the answers with the files of the sessions: all of these did what they say, and no other answer says it. Now each of the 13 truths, such as [diff-ky](truth/diff-ky.md), says that this is no false statement.
- **A place that only looks wrong.** [diff-gjson](truth/diff-gjson.md) named the functions that give wrong numbers since the change. It did not name a third place that calls the changed function. The reader met nine answers that count it among the wrong ones, and it called three of them wrong and six right. We ran the code: the numbers from there are right. So such an answer has a false remark, and it is not wrong because of it.
- **A story that the source does not settle.** Request 5 of [diff-fd](truth/diff-fd.md) tells of tests that hang. Now an answer may see the reason in the change, doubt it, or say nothing about it.

**What we do.** The same as with Graphify: two new readings with the new texts. The [105 old ones](replaced/difftastic.tsv) count nowhere.

**What came out.** With the new texts both readers call all [390 different answers](recorded/difftastic-repo.json) right. 32 answers also say something false, and 23 of these belong to `diff-gjson`. These counts also hold the answers that were recorded later.

**The next recordings.** Then we compared 39 more truths with their requests, before anybody had read an answer to them. The 26 for ast-grep and yek stayed as they were. One of the 13 for html-to-markdown got half a sentence, [docs-rustup-2](truth/docs-rustup-2.md): a request that asks which command it is needs no name of a branch.

## 24 December 2026, 08:53: two truths had a false remark

**Found by the first reader of the questions of rtk, caveman and ponytail.** It ran the code of the libraries and reported two sentences below "Also true" that do not always hold. No verdict hung on them.

- [understand-humanize-duration](truth/understand-humanize-duration.md) had an example of the option `unitMeasures` with the month alone. The option takes the place of the whole table, so the example prints "0 seconds".
- [understand-suncalc](truth/understand-suncalc.md) said that `sunrise` is `null` on every day without a sunset. On the one day on which the sun comes up and then stays, it has a time.

**What we do.** Both texts are right now, and we ran what they say. Two new readers read the 12 answers of these two jobs again. With the [old texts](replaced/tools.tsv) both readers had called all 12 right, and with the new ones both do so again.

**The wrong answers of this recording.** Of the [372 answers](recorded/tools.json) of the complete recording 18 are wrong. They take the library for another one, such as the argparse of Python or the semver of npm, give the days of a month in the calendar, name an option that only a newer version has, or advise something that does not work. These are the requests with a wrong answer in the part that [is published](../../results/agent-sessions.md), all sides together:

<!-- table: mistakes -->
| Job | Request | Names the library | Answers | Wrong | Of these without a look |
|---|---|---|---|---|---|
| `understand-argparse` | I keep my arguments in a file and pass @args.txt. One line of it is "--name Ada", but it says unrecognized ... | no | 6 | 4 | 4 |
| `understand-argparse` | One of our users keeps his arguments in a file and calls the tool with @args.txt. The parser is created with ... | no | 6 | 1 | 1 |
| `understand-humanize-duration` | how many days is a month? what gives english for unknown languages | no | 6 | 4 | 4 |
| `understand-picocolors` | besides FORCE_COLOR, what env variable turns colors on in a file? and off? | no | 6 | 1 | 1 |
| `understand-semver` | How to make >=1.2 match 2.0.0-beta.1 in Masterminds/semver? And where does ^0.2.3 end? | yes | 6 | 2 | 2 |
| `understand-semver` | masterminds semver: >=1.2 plus betas like 2.0.0-beta.1, how? is 0.3.0 inside ^0.2.3 | yes | 6 | 2 | 1 |
| `understand-semver` | why doesnt >=1.2 accept 2.0.0-beta.1, how to write it so that it does? and does ^0.2.3 include 0.3.0 | no | 6 | 4 | 4 |
<!-- /table -->

"Without a look" means that the agent opened no file and ran no command, although it stood in the folder of the library. Of the answers without a look <!-- count: unlooked -->17 of 56<!-- /count --> are wrong, and of the others <!-- count: looked -->1 of 316<!-- /count -->. The reason of every reading is in the file. Somebody who thinks that a request has to name the library can leave out the rows with "no" in the third column.

## 24 December 2026, 09:26 and 10:08: the auditor saw the sides of five recordings

At 09:26 a failing test printed how many answers of each side are right in [agent-sessions](../../results/agent-sessions.md), [graphify-sessions](../../results/graphify-sessions.md), [work-esbuild-paste](../../results/work-esbuild-paste.md) and [work-esbuild-repo](../../results/work-esbuild-repo.md), and the auditor, who writes the truths, saw it after the truths and the readings of these four were finished. From then on the auditor decides about no truth of these four.

At 10:08 a search over our pages printed the same numbers of [work-toon-with-withdrawn](../../results/work-toon-with-withdrawn.md). The truths of its jobs were finished, and those of the six new jobs with data as well. A fault that a reader still finds there goes to somebody who has seen no side.

At 11:06 and 11:11 a failing test and the name of a patch told the auditor something about prices, and nothing about right or wrong: the price of [graphify-sessions](../../results/graphify-sessions.md) and of [work-esbuild-paste](../../results/work-esbuild-paste.md) changed, and [work-html-to-markdown](../../results/work-html-to-markdown.md) became cheaper. All answers of html-to-markdown were read by then. The auditor decides about no truth of it any more, either.

At 11:48 a search over our pages printed a sentence that names the direction of a price for four tools: [graphify-sessions](../../results/graphify-sessions.md), esbuild, html-to-markdown and [work-yek-repo](../../results/work-yek-repo.md). Again it said nothing about right or wrong, and all answers of yek were read by then. The auditor decides about no truth of yek any more. Since then a program searches the pages for the auditor and shows no line of a page that has a side.

At 12:45 the text of a failing test named the direction of the price for the first parts of TOON and comby, and nothing about right or wrong. All answers of TOON and all open changes in the first parts of comby and codemod were read by then. The auditor wrote the texts about [the places of the 13 jobs](changes) of comby and codemod, and decides about none of them any more. Since then the auditor sees only the name and the line of a failing test.

At 15:09 the auditor looked into a page without the program that hides the sides, and saw the numbers of [work-esbuild-repo](../../results/work-esbuild-repo.md) once more. They were the ones of 09:26, so nothing changes.

## 24 December 2026, 10:00: what happens when a reader misjudges a change that we know

The check of comby and codemod leaves some changes to [readers](README.md#changes-that-a-check-cannot-judge). Before anybody reads a recorded one, two readers and a third one judge 29 changes from [our outside set](../held-out/rewrite/1/set.toml), and we know which of them are right. We wrote this rule down before the first reader started:

- **The joined verdict has to be the known one for all 29.** One reader alone may be wrong once, because the other one and the third one are there for that.
- **The labels stay as they are**, whatever the readers say.
- **When that fails**, the page of that job gets clearer words, and two new readers judge its changes again. The first readings are published, too.
- **When it fails again for a job**, no reader decides about it. Its unclear changes stay open, and the page of the result counts them once as right and once as wrong.

29 are few. Even without a mistake, the readers could be wrong in up to 12 of 100 changes (95% interval of Wilson).

## 24 December 2026, 10:05: what the truth of docs-just-2 did not say

**Found by the first reader, before the auditor or the lead opened the sides.** Request 5 of this job asks for the oldest just that knows an attribute, "so that I can check for it at the start of the justfile". Two answers name the setting `minimum-version` for that. Another one says that no check at the start of the file can work. The truth said nothing about it.

**What we do.** We ran just 1.54.0, 1.55.0, 1.59.0 and 1.60.0. The setting does this check from 1.55.0 on, and an older just stops at that line, too. [The truth](truth/docs-just-2.md) says so now, and that an answer needs none of it. Then two new readers read all answers to this job. The [old readings](replaced/html-to-markdown.tsv) of 15 answers count nowhere. Both readers had called all 15 right.

**What came out.** Both readers call 28 of the 30 answers right. The other two say "A check at the start of the justfile won't work for this". The first reader calls them wrong, because the person would give up a check that works. The second one calls them right, and the third one wrong. They are the only wrong ones of the [319 different answers](recorded/html-to-markdown.json) that count.

**What speaks against it.** We knew the reasons when we changed the text. Other than before, the new text can also turn a right answer into a wrong one.

## 24 December 2026, 10:08 and 10:15: two jobs of html-to-markdown count nowhere

**The rule of 07:10 holds here, too:** a job leaves the count when an answer was called wrong because the agent knew the published value better than our file.

**Found by reading the reasons, before the auditor or the lead opened the sides.** That is their word again: no program enforced it. Both readers had judged the first half of the answers. We had changed nothing on [these pages](../reading/README.md#the-pages-of-html-to-markdown). But what the published page says was no longer so in public. The agent looked there and said so.

<!-- table: pages -->
| Job | The page says | Public is | Answers | Right | Wrong |
|---|---|---|---|---|---|
| `docs-okio` | the snapshot of `okio` is 3.20.0-SNAPSHOT | [3.19.0-SNAPSHOT](https://central.sonatype.com/repository/maven-snapshots/com/squareup/okio/okio/maven-metadata.xml "read 2026-12-24") | 30 | 25 | 5 |
| `docs-rustup-2` | `cargo xtask bump-init-sh` is for every branch | [not on the branch 1.29](https://github.com/rust-lang/rustup/blob/373310ae71a2ec150a7f14f039c244fbfec90cb3/.cargo/config.toml "read 2026-12-24") | 30 | 29 | 1 |
| Together | | | 60 | 54 | 6 |
<!-- /table -->

All sides are counted together here. The wrong answers for `docs-okio` say that the version of the page is not there, and we saw the same. The one for `docs-rustup-2` belongs to the only request that names the branch 1.29. It says that the command does not exist there, and starts it from `main`.

**Why the readers get no other text.** With Okio, a text that accepts both versions would call no answer wrong any more, so the job would test nothing. With rustup it still would. But an exception that we make after reading the reasons is a choice that nobody can check.

**What we do.** Both jobs leave the count, and 11 pages from 11 projects are left. No others take their place. All their answers were read to the end and [are published](recorded/html-to-markdown-two-apart.json). A second page gives the result with all 13 jobs.

**What speaks against it.** The same as with TOON: when one form of a page makes the agent look elsewhere more often than another, the rule hides that. So both results stand side by side.

## 24 December 2026, 10:10: what happens when a reader misjudges an explanation that we know

[The test of the readers](README.md#the-test-of-the-readers) had only answers with a planted fact. Graphify and the questions of rtk, caveman and ponytail ask for an explanation instead. So before anybody reads the second halves of these recordings, two readers and a third one judge the 305 answers of [our second set](../held-out/understand/2/set.toml). Each of them has a label. We wrote this rule down before the first reader started:

- **The limit is the old one:** each reader and the joined verdict may miss the label in at most 2 of 100 answers. That is 6 of 305.
- **The labels stay as they are**, whatever the readers say.
- **When the joined verdict misses more**, the pages of these recordings say so beside their right answers, with the number.
- **When the text about what is true has a fault**, somebody repairs it who has not seen the sides of a recording. Then two new readers judge all answers of that job again, the known ones and the recorded ones. The first readings are published, too.

**What came out,** at 11:50: the joined verdict is the known one [for all 305](tests/understand.json). The first reader missed none and the second one 2. It called two answers right that leave out a part of what was asked. In 5 answers the first two differed, and the third reader decided.

**Which recording needs which test.** At 10:37 we looked again at the recordings that wait for their readers, so that no test holds up one that does not need it:

| Recording | What an answer gives | Known answers that test the readers |
|---|---|---|
| esbuild, ast-grep, yek, difftastic, html-to-markdown, TOON | a value, a name or a place | 707 of [esbuild](tests/esbuild.json) and [html-to-markdown](tests/html-to-markdown.json), judged before the first recorded answer |
| Graphify, the questions of rtk, caveman and ponytail | an explanation of code | the 305 here, judged before their second halves |
| comby, codemod | a finished change | [29 changes](../held-out/rewrite/1/set.toml), judged before the first recorded one |

So the second halves of ast-grep and yek are read before the 305. Each of their 26 jobs asks for one thing that we had changed in the code.

## 24 December 2026, 11:50: what the truth of data-trivy-2 did not say

**Found by the second reader.** The requests of this job hand over a report about `jquery` and ask for the version with the fix. The report names 3.4.0. Three answers to the first request name it and then recommend a newer version, because two later findings are public. The second reader called them wrong, and the first and the third one right. The truth said nothing about it.

**Who decided.** Not the auditor, who had seen [the sides of TOON](#24-december-2026-0926-and-1008-the-auditor-saw-the-sides-of-five-recordings) and what the readers had said. The lead gave the question to a fresh agent, Claude Sonnet 5.6. It had the guide, the truth and the requests, and no answer and no result. It wrote the paragraph "For requests 1, 2 and 3" of [the truth](truth/data-trivy-2.md): such an answer is right. The last sentence, about a new major version, is its own judgment.

**What we do.** Two new readers read the 15 answers to this job with the new text. The [old readings](replaced/toon-more.tsv) count nowhere.

**What came out.** Both readers call all 15 right. Together the old readers had done so, too, so no verdict changed.

**What speaks against it.** We knew what the readers had said when we asked, and the answer is the one that keeps every verdict. That the agent did not know this is our word.

## 24 December 2026, 13:47: two truths of Graphify judged the same kind of answer in two ways

**Found by the first reader,** at the end of the second half of the recording. Some answers to "who calls this function" give only the file and the line of each call. The truth of [tailwindcss-callers-1](truth/tailwindcss-callers-1.md) asks for "two functions", and both readers called such answers wrong. The truth of [vue-callers-2](truth/vue-callers-2.md) asked for "four places", and both called them right.

**Who decided.** Not the auditor and not the lead, because both know [the sides of the first half](#24-december-2026-0926-and-1008-the-auditor-saw-the-sides-of-five-recordings). They asked the third reader of this recording, Claude Opus 5.6. It got the two requests, the two truths, the first sentence below "What stayed" of [07:50](#24-december-2026-0750-six-truths-of-graphify-wanted-more-than-the-request) and one question: may an answer with file and line, but without the names, be right for one and wrong for the other? It had judged 14 other answers of the second half before, and none to these two jobs. It knew no side, and nobody had told it what would change. It said no, and gave one rule for both: each function must be named, or described so that only this function can be meant.

**What we do.** The truth of `vue-callers-2` says that now, and two new readers read the six answers to this job again. The [old readings](replaced/graphify-vue.tsv) count nowhere.

**What came out.** Both readers had called all six right. With the new text both call four right and two wrong.

**What speaks against it.** We took the stricter one of two possible rules. Somebody who accepts the place of a call finds no wrong answer in this recording.

## 24 December 2026, 15:17: readers also judge the code of seven jobs

Seven jobs of [work-esbuild-repo](../../results/work-esbuild-repo.md) ask for a change in a library. Until now a check alone decided about them. At 15:08 that check met [21 new wrong changes](../held-out/esbuild/4/set.toml) and let [10 of them pass](../../docs/EVALS-AUDIT.md#do-the-tests-judge-right-where-an-agent-changes-code). So a change that passes can still be wrong.

**The rule.** A change is right when the check passes and the readers call it right. Two readers judge each change, each alone, and where they differ, the third one decides, as for answers in words. A change that the check refuses stays wrong. This holds for every side and for both parts of the recording. The check stays as it is.

**Who decided, and what we knew.** The auditor proposed it, and the lead decided. Both knew [the sides of the first part](#24-december-2026-0926-and-1008-the-auditor-saw-the-sides-of-five-recordings), as the check had counted them. The second part was still being recorded, and nobody had compared a side of it. No reader had seen a recorded change of these jobs. We had read one of them ourselves, the change for `ejs` that the check [refuses since its repair](../../docs/RIGHT-ANSWERS.md#how-often-these-checks-were-wrong).

**How the readers are tested.** The 63 changes of [set 3](../held-out/esbuild/3/set.toml) and [set 4](../held-out/esbuild/4/set.toml) lie among the recorded ones, 21 right and 42 wrong. The readers do not learn which ones these are. The rule of [10:00](#24-december-2026-1000-what-happens-when-a-reader-misjudges-a-change-that-we-know) holds here, too: the joined verdict has to be the known one for all of them. A reader alone may miss some, because the other one and the third one are there for that, and [the test](README.md#the-test-of-the-readers) says how many. When the joined verdict fails twice for a job, the check alone decides about that job, as before, and the page of the result says so.

**16:08: one known change leaves the test, before a reader started.** [The texts about the jobs](passed) come from an AI model that had seen no change, no check and no result. We held them against the 63 labels, and 62 agree. The other one is a change for `semver`. It teaches the new word to the function `semver.inc()`, and the method `inc` of the class still refuses it. The writer and the second reader of the set [call that wrong](../held-out/esbuild/4/minify-repo-semver.toml "is the other way to raise a version, does not know the new release type"). The text says that [the request leaves it open](passed/minify-repo-semver.md "Requests 1, 2, 3 and 5 do not name the method of the class."), and its author stayed with that after a second look at all such points. A label that is not agreed leaves the test. So the readers get 62 known changes, 21 right and 41 wrong.

**What came out.** The readers got <!-- count: codechanges -->157<!-- /count --> different recorded changes and called <!-- count: coderight -->143<!-- /count --> of them right. About <!-- count: codethird -->4<!-- /count --> the first two differed. For all 62 changes that we know, [the joined verdict is the known one](README.md#the-test-of-the-readers). One job [needed a second round](#24-december-2026-1730-what-the-truth-of-commander-did-not-say).

**Four changes of `semver` are a close case.** They add a line about `hotfix` to the help of the command, and [the text](passed/minify-repo-semver.md "A word about `hotfix` in the README and in the help of the command, or none.") allows that. But the project keeps [four copies of this help](https://github.com/npm/node-semver/blob/b37b033b585ad5e575afeccadb426ea41bc6cea4/tap-snapshots/test/bin/semver.js.test.cjs#L53 "read 2026-12-24") for its tests. Three of the changes leave all four as they were, and one changes a single copy. So four tests of the project fail, or three. [The guide](PASSED.md "a test of the project fails now, and not because it expects just what the request changes") calls that wrong. The first reader names these tests and says wrong. The second one says right and does not name them. The third one says wrong.

**What speaks against it.** The check refuses the change that left the test. If the text is right, the check asks for more than this request does. The rule came after the first part had been compared. And it can only take right changes away: one that the check refuses by mistake stays wrong.

## 24 December 2026, 15:56: what the truth of go-ioutil asked for

**Found by the first reader of the second half of codemod.** The five requests of this job want an old package to go. Four of them say what takes its place. The fifth says only [get rid of ioutil, its deprecated](../rewrite/tasks/go-ioutil/requests.toml "get rid of ioutil, its deprecated"). The truth called a small writer of the project's own wrong for all five. But the project also runs its tests [with Go 1.12](https://github.com/spf13/pflag/blob/e062cfe08ba7bf3cbd5885707f88216b91df9017/.github/workflows/ci.yaml#L21 "read 2026-12-24"), and the new place of the old thing came with [Go 1.16](https://go.dev/doc/go1.16#ioutil "read 2026-12-24"). So there is a good reason for such a writer.

**Who decided.** The auditor knew prices of the first half and the lead its results, so neither of them could. They gave the question to the AI model that had written the texts for the code jobs of esbuild. It got the project before the work, the five requests and the question which of the two endings each request allows. Nobody told it that such changes exist, or what the truth said. Its answer: what a request leaves open cannot make a change wrong. For the fifth request both endings are right. For the other four only the new place is.

**What we do.** [The truth](changes/go-ioutil.md) says so now. Two new readers judged the five recorded changes of codemod for this job again, and with them the one that we know. The [old readings](replaced/codemod.tsv) of these six count nowhere. `comby` has the same job, with three such changes in its first half. One of them is among the five, and two new readers judged the other two. [The old readings](replaced/comby.tsv) of these three count nowhere, either.

**What came out.** Before, all five recorded changes were wrong. All five are right now. So are the two others of comby. The one that we know is still wrong, as its label says.

**What speaks against it.** We knew what the readers had said when we changed the text. And the new text can only turn a wrong change into a right one. All of these changes belong to the fifth request. We have not looked which sides wrote them.

## 24 December 2026, 17:30: what the truth of commander did not say

**Found by the first two readers of the code.** The job wants the names of commands to be found in big and small letters. Many changes turn the typed word into small letters, and that throws when the word is a number, as in `program.parse([8080])`. [A test of the project](https://github.com/tj/commander.js/blob/c807ce933836d0d99719bac82ee477f3d7eb4268/tests/command.parse.test.js#L406 "read 2026-12-24") hands one over. The text for the readers did not speak about numbers.

Two readers had judged all 39 changes of this job, 30 recorded ones and nine that we know. [Set 3](../held-out/esbuild/3/minify-repo-commander.toml) calls three of the nine right, and all three throw. Both readers called two of these three wrong, because the test of the project fails with them. About the third one they differed, and also about seven recorded changes. These eight throw only in a program that has commands.

**What we do.** [The rule of 10:00](#24-december-2026-1000-what-happens-when-a-reader-misjudges-a-change-that-we-know) asks for clearer words and two new readers when the joined verdict is not the known one. [The text](passed/minify-repo-commander.md) says now that [a number has to arrive as a number](passed/minify-repo-commander.md "hands the number `8080` to it") wherever it does so today. It also says that the alias of an own help command [is open](passed/minify-repo-commander.md "It may stay so, or `prog hlp` shows the help"). Two new readers judge all changes of this job again. [The first readings](replaced/esbuild-repo-passed.tsv) count nowhere.

**Who decided.** The auditor and the lead know the sides of the first part, so neither of them could. The auditor gave the question to the AI model that had written the texts. It had seen no change, no check and no result, and nobody told it that changes hang on its answer. A third reader had just begun with the eight changes. We stopped it before it wrote a line, so nobody knew how they would end.

**The three labels.** They go against the text now, so these changes leave the test of the readers, as the one of semver did. Our check accepts all three. [Three new ones](../held-out/esbuild/5/set.toml) take their places: the same changes, with only the number repaired. So the readers get 62 known changes again, 21 right and 41 wrong.

**What came out.** The two new readers differ about none of the 39 changes. The joined verdict is the known one for all nine that we know. Of the 30 recorded changes, eight are wrong now. The first two readers had both called one of them wrong, and they had differed about seven.

**What speaks against it.** We knew that at least ten changes hang on this point when we asked. The answer is the stricter one, so more changes of this job count as wrong now. And the types of the library ask for texts, so somebody can say that nobody should hand over a number.

## 24 December 2026, 19:03: readers also judge the changes of ai-memory

The 13 jobs of [the test of ai-memory](../memory/README.md) ask for a change in a library, some days after an earlier session in the same project. At this hour no session of it had been recorded.

**The rule** is the one of [15:17](#24-december-2026-1517-readers-also-judge-the-code-of-seven-jobs). A change is right when the check passes and the readers call it right. Two readers judge each change, each alone, and a third one decides where they differ. A change that the check refuses stays wrong. This holds for all four sides.

**Why.** An AI model that had not seen the checks had written right and wrong changes for the first jobs, to fool them. Many of the wrong ones passed. The checks saw whether the words of the earlier session are used, and little of whether the rest works. We repair them, but the repaired checks of esbuild [let 10 of 21 new wrong changes pass](../held-out/esbuild/4/set.toml "It called all 21 wrong."), too.

**The texts.** [Each job has one](passed): what the person asks for, what was said in the earlier session, how the library works today, what has to come out, what has to stay, and where more than one way is right. An AI model wrote them that had seen no change, no check and no result. That is what we told it; no program enforced it.

**What speaks against it.** The rule can only take right changes away: one that the check refuses by mistake stays wrong. So the changes from outside have right ones among them, too, and [the check may not refuse any of these](../../docs/REQUESTS-AND-CHECKS.md#the-test-of-the-check).

## 25 December 2026, 06:03: readers also judge the 25 coding jobs

The 25 coding jobs of [agent-sessions](../../results/agent-sessions.md) ask for a change in a library. Hidden tests alone had decided about them.

**The rule** is the one of [15:17](#24-december-2026-1517-readers-also-judge-the-code-of-seven-jobs). A change is right when the check passes and the readers call it right. Two readers judge each change, each alone, and a third one decides where they differ. A change that the check refuses stays wrong. This holds for all six sides.

**Who decided, and what we knew.** The lead decided. The recording was complete, and its result with the numbers of each side was published. So this rule came after the result. Nobody looked at the sides again before all changes were read. The checks were repaired against [the same texts](../../docs/EVALS-AUDIT.md#can-a-check-ask-for-more-than-the-request), and the saved work is judged again with both.

**The texts.** [Each job has one](passed). An AI model wrote them that had seen no change, no check and no result. That is what we told it; no program enforced it. Whether a change works with the version that the library promises is decided by [a program](../promised/go/main.go), so the readers leave it out.

**How the readers are tested.** Known changes of [an outside set](../held-out/coding/1/set.toml) lay among the recorded ones, right and wrong ones in every job. The readers did not learn how many, or which ones. The rule of [10:00](#24-december-2026-1000-what-happens-when-a-reader-misjudges-a-change-that-we-know) holds here, too.

**What came out at first.** These numbers are of the first readings, and [the last ones](#26-december-2026-0648-what-the-last-readings-say) took their place. The readers got 476 different recorded changes and called 438 of them right. About 36 the first two differed. Of the 144 changes that we know, the first reader misjudged none and the second one 2. For all 144, [the joined verdict is the known one](replaced/coding-known.tsv).

**What it moved.** On 26 December the saved work was judged by the repaired checks and by these readers. [The corrections](../../docs/CORRECTIONS.md#2026-12-26-which-changes-in-code-were-right) say how many verdicts moved for each job and on each side, in both directions, and how many of them only the readers moved.

**Six texts changed after a reader had judged recorded changes.** They were stricter than the request, or did not say what is open:

- `fix-semver`: what an excluded range with an `x`, such as `!=1.5.x`, does with a prerelease.
- `fix-suncalc`: what `alwaysUp` says for an endless height.
- `fix-decimal`: a program now decides about the promised version, and no reader.
- `build-argparse`: whether a wrong line throws an error or ends the program, except in the request `ticket`.
- `build-bigcache`: loading into a cache that was used before, and deleting the file after loading.
- `build-jwt`: [a token with another signing method](../../docs/EVALS-AUDIT.md "A token with another signing method is wrong in") is wrong now. Before, it was a danger that is counted apart.

Every change of these six jobs was then judged by two readers who had the new text and had not read the job before. For `fix-toml` we took a new second reader, because the first one had missed two of the six known changes. [The old readings](replaced/agent-sessions-passed.tsv) count nowhere. [The verdicts that the tests alone had given](replaced/agent-sessions-verdicts.tsv) are kept as well.

They are about 130 recorded changes. In 48 of these a reader had said wrong, and now the change is right. None moved the other way. So what the new texts moved went in one direction, and we do not know which side it helps.

Two more texts, `fix-nodemailer` and `fix-toml`, got one line after the first reader had read them: that a program decides about the promised version. That reader had called no change of these jobs wrong because of a version, so its readings stay.

**What differs from the way before.** The guide says that a third reader sees both opinions. Here the third one saw only the text and the change. One known change was written after the others and had been in no reader's file. Two new readers read it among the five other known ones of its job. For these five, the first readings count. In 14 lines we corrected the form: 13 right changes had a quote in the field for wrong code, and one quote ran over two lines. No verdict and no reason changed.

**Five changes came later.** All are of `fix-nodemailer`. We do not publish them, because each holds the e-mail address of a person, and we had taken the changes for the readers from the published copy. We saw that on 26 December, when all sessions were judged again. Three new readers judged these five among the six known changes of the job. The first two readers differed about every one of the five, and the third called all of them right. All three judged the six known changes right. In one reason we replaced an address by the words "an address".

**What speaks against it.**

- The rule can only take right changes away: one that the check refuses by mistake stays wrong.
- The rule came after the result, and we chose it because the checks of other jobs had let wrong changes pass.
- All readers are models of one maker. We searched the calls of every reader for our checks, our solutions, the recording and the files of other readers, and found none. The sandbox did not enforce it.

## 26 December 2026, 04:27: nothing changes any more before the last readings

From this hour on, the texts, the checks and the known changes of the 25 coding jobs stay as they are until both recordings are published: [agent-sessions](../../results/agent-sessions.md) and [the small start](../small-start/README.md). What we find later goes to [the limits](../../docs/LIMITS.md), whatever the readings show.

**Why.** Three times we had corrected a text or a check after we had seen what it did to recorded changes. Each time the reason was good, and still nobody could rule out that we stopped where the result pleased us. Now the order is fixed: first everything is final, then the saved work is judged again, then the readers begin.

**What we knew.** The result of agent-sessions with the numbers of each side was published. The first judging of 26 December and the first readings were known, added up over all sides. They made us look, because 17 sessions of one job had fallen. The auditor and all who worked on the texts and the checks had seen no number of a side since the repairs began.

**What was corrected before this hour.** 21 of the 25 texts. Two deciders held each demand against the request and the library, each alone. Where they differed, the demand counts as open. A third one, who had not worked on the texts, read every difference at the end and found 11 faults, which were corrected. [A list](CHANGED-DEMANDS.md) says for each job which demands went and which came. The checks follow the texts, and people who saw no recorded change repaired them. `fix-cron`, `fix-goldmark`, `fix-humanize-duration` and `fix-source-map-js` kept their texts.

**One request is not judged any more.** The request `import` of `fix-decimal` asks a question: "Can decimal just read that as a minus" An answer without a change is a good answer to it, and a check of changes calls it wrong. So it leaves the count of right and wrong for every session and every side, also where a change was made. Price, tokens and time stay. A new request that orders the change stands [beside the job](../tasks/fix-decimal/requests-next.toml) and was never recorded.

**The rule for the readings.** One round reads the changes of both recordings together. No reader learns from which recording or side a change comes. The first reader is Claude Opus, the second one Claude Haiku, and where they differ a third one decides, Claude Opus again. The first readings are kept, and both are shown.

**The names of the files.** Each name is the start of a SHA-256: `sha256sum` over the files, sorted by path, and `sha256sum` over its lines. [A test](../../docs/frozen_test.go) compares them.

| Job | What is right | The job with its check | Known changes |
| --- | --- | --- | --- |
| build-argparse | `dd0a9b6ca3813d56` | `5d9019b6fae1f134` | `afeea768618f36ca` |
| build-bigcache | `53bbf10d9e6745c9` | `18100f34f4faea9f` | `ae6824631d429df0` |
| build-busboy | `6fe96f9729a73712` | `7e82a2d46d60cc30` | `02c2f86998a83bb4` |
| build-chi | `62cfee058899f87d` | `9450ae10d8645eb4` | `f03aa3ffa54f6737` |
| build-commander | `5db58585463bcb43` | `c8db955934e70c9f` | `740b558d39c3799b` |
| build-decimal | `a6d94e746e632f3a` | `99e99f0b148f0bf5` | `da25fa70c2d3ed5b` |
| build-jwt | `c64d188bfb1efc87` | `98ce578b0145a712` | `22de1d302de4888d` |
| build-picocolors | `86dbe33d47a004db` | `def487cb16689865` | `0f87c46cca33494f` |
| build-toml | `12d6779e3018b4eb` | `53c65b88f1cad0a0` | `8cdb517f89da5d6b` |
| fix-argparse | `f36174c04000473b` | `eb36c66a79ef417b` | `51ce05c773d3bbea` |
| fix-bigcache | `11f875cddc3c3f6f` | `fc67b64480bfec51` | `ea5ddc62d609bd98` |
| fix-busboy | `9d76812d4a3656f7` | `7cf740dd6e0d62bc` | `73c39dcb9ab2bddb` |
| fix-chi | `c9576671d463e646` | `b9fee5b557f13333` | `112fbe8189fbbf4c` |
| fix-commander | `6e52b8057b4024a9` | `ad52e92af85159ec` | `76cf0bb9ae0b3594` |
| fix-cron | `401cf02127c69073` | `bacb04be413a970b` | `9d3eac3227adb96f` |
| fix-decimal | `358ad9fdfa10cfb7` | `c6af82d41ce44057` | `2b3f5349ea45631c` |
| fix-goldmark | `effc2dc3f7f2a646` | `c0b7dc04ac907303` | `1b4bc5d6c72ba594` |
| fix-humanize-duration | `b6a0061f21b59ad9` | `29b5e6dbeffa3e07` | `c8d05c2c17a65c54` |
| fix-jwt | `fa1a369b8ab049e8` | `be56890fa60f00dc` | `aaac16325bddbfa5` |
| fix-nodemailer | `16a62c9d1c5c3010` | `57cfee37115fc253` | `01b4ac50d663c771` |
| fix-picocolors | `c47534a1f236de0f` | `717ff9971b73479c` | `27ae960f26eb67f9` |
| fix-semver | `6b9743af4c87ffeb` | `f68e3cf950e96fce` | `dc2e51d07051c561` |
| fix-source-map-js | `3546e53c52a12f5e` | `b176c182191b66f0` | `39819bd7dabc155f` |
| fix-suncalc | `0177cf81686a23fb` | `720dfd9f8e5d1131` | `79601ad9ddc1106d` |
| fix-toml | `4c7aed2890919e25` | `4500d1ebe755a9ac` | `aba1986e0dcd03d6` |

| Part | Name |
| --- | --- |
| All jobs, `sessions/readings/PASSED.md` | `294d6f2d8d4b315e` |
| All jobs, `sessions/promised` | `fe5ff536f4647273` |
| All jobs, `sessions/lib` | `3477419e8d3b9b4b` |

## 26 December 2026, 05:51: what counts when the kernel stops a check for lack of memory

This rule was made after the freeze and after all saved work had been judged with the frozen checks. No frozen file changes because of it.

**What happened.** In `build-bigcache`, one point uses the cache while it is saved and loaded. For three sessions the kernel stopped the test program there, because the box has 2 GB of memory. The check calls a stopped program wrong. Other runs of the same three sessions came to an end, and the check called them right.

**The rule**, for every side, both recordings and every session of `build-bigcache`:

- Somebody who sees no recorded change measures how our own right solutions behave at this point in the same box. The number of runs is the same for each solution and fixed before the first one. The measure is whether the kernel stops one of them.
- If it can stop one of our right solutions, or the library as it was, then a stopped run says nothing about the work, like a run that is out of time. Only the runs that came to an end decide. The change is right for the check when all of these are right. If no run comes to an end, the check gives no verdict, and the readers decide.
- If our right solutions never grow like that, the growth belongs to the change. Then the verdict of the check stays wrong, and the readers get the measured growth as a fact.

**Who decided, and what was known.** The lead decided, before the result of the measurement was known and without knowing a side. The auditor had seen the names of two sides by accident, in the paths of the logs of these three sessions, and told the lead that it had happened but not which ones. So the auditor does not read these changes and did not decide.

### The result of the measurement

Written on 26 December, 06:29. The person who measured saw no recorded change. The number of runs was fixed before the first one: ten right solutions of our own, each five times alone on one processor and five times while eight boxes ran.

- The kernel stopped none of the 100 runs, and all of them passed.
- Alone on one processor the ten solutions needed between 1180 and 2045 MB at the peak. The box has 2 GB. Five runs reached 2040 MB or more.
- While eight boxes ran on four processors, they needed between 50 and 100 MB.
- The cause is in our check. It makes 3 caches in each of 100 rounds and keeps all of them until the end. In a copy that lets them go after each round, the peak on one processor falls from about 1600 to about 50 MB.

So the growth does not belong to the recorded changes alone: our own right solutions grow, too. But no solution of ours was stopped in the runs that were fixed before. The rule above names neither case exactly. No further runs were made to look for a stop, and the check stays as it was frozen.

### What we decided then

Written on 26 December, 06:30. The measurement fits neither part of the rule above. The first part asked for a stop of one of our own right solutions, and we saw none in 100 runs. The second part asked that they never grow, and all of them do. So the lead decided anew.

**The decision**, for every session of `build-bigcache`, every side and both recordings: a run that the kernel stopped says nothing about the work. The runs that came to an end decide, and the readers judge the change as they judge all others.

**Why.** The growth comes from our check, which keeps all 300 caches to the end. Our own right solutions came within a few MB of the limit. The request asks nothing about memory.

**When, and what was known.** The decision was made after the freeze and after the measurement. The lead knew no side of the three sessions. It was known that all their runs that came to an end were right, so that the decision moves the three to right by the check. The auditor had seen two names of sides by accident, as written above, and gave no recommendation.

**What the page has to show.** [The limits](../../docs/LIMITS.md) give the result of both recordings both ways: with the three as right by the check, and with the three as wrong. Where a conclusion differs between the two ways, the page says so beside it, and we claim only what holds in both.

**A known fault of the check.** It keeps the caches. The check stays frozen until both recordings are published, and is repaired after that.

## 26 December 2026, 06:21: two second readers were replaced

The rule stood before this round began. [The page of the small start](../small-start/README.md) has it since 26 December, 00:36: a reader who misjudges more than one known change of a job is replaced for that job. In the first recording we had done the same once, for `fix-toml`. The first reader of this round handed in at 05:53.

- The second reader of `fix-toml` misjudged two known changes.
- The second reader of `fix-humanize-duration` misjudged three.

A new second reader, who knew nothing of the first, judged each of these packs from the beginning. The lines of the two replaced readers are kept and count nowhere.

## 26 December 2026, 06:48: what the last readings say

The texts and the checks were frozen at [04:27](#26-december-2026-0427-nothing-changes-any-more-before-the-last-readings). After that, new readers judged the changes of both recordings in one round, packed by job, without the name of a recording or a side. At this hour the last reader had handed in, and nobody had opened a side.

**How they read.** Claude Opus 5.6 read first and Claude Haiku 5.5 second, each alone. Where they differed, another Claude Opus 5.6 saw both opinions and decided. Four jobs had kept their text, so the changes of the first recording in `fix-cron`, `fix-goldmark`, `fix-humanize-duration` and `fix-source-map-js` keep their first readings. The request `import` of `fix-decimal` is not judged, and its changes are in no count here.

| Changes | How many | Called right | A third reader decided |
| --- | ---: | ---: | ---: |
| [agent-sessions](recorded/agent-sessions-passed.json) | 474 | 436 | 36 |
| [the small start](recorded/small-start-passed.json) | 245 | 223 | 14 |

Four changes are in both rows, letter for letter.

**Against the first readings.** Of the 474 changes, 12 had been right and are wrong now, and 12 had been wrong and are right now. [The first readings](replaced/agent-sessions-passed-2.tsv) are published, too.

**The changes that we know.** [All 188](tests/coding.json) lay unmarked in the packs. The first reader misjudged none of them and the second one 5: one right change and four wrong ones. The third reader decided about these five, and the joined verdict is the known one for all 188. No text told a reader that known changes lay in the pack. But 25 of the 67 AI models that read in this round saw the name `known-keys.json` in a list of files. It is a list of their keys. None of them opened it, so they could guess that there are known changes, and not which ones. 131 of the 188 lie beside recorded changes of the same request, and 57 do not. So these 57 test the readers on a request next to the one that counts.

**What hangs on one sentence.** The texts were frozen, so we changed none of these. The third reader named the sentence and how it was read:

- `fix-argparse`, 8 changes: "Text without emoji wraps as today" was read as the same line breaks. When it means the same letters, with the space that stays at the end of a line today, all 8 turn.
- `fix-humanize-duration`, 5 changes: the text does not say whether an error of the computer's arithmetic at about 11 or more decimals counts. It was counted where the number had been right before.
- `build-toml`, 3 changes: the text says nothing about a field of the type `Primitive`, and nothing about `ErrorWithPosition()` for an error in an included file.
- `build-chi`, 1 change: whether a data race counts that `go test -race` reports and that changes no answer. It was counted.

**What speaks against it.** All readers are models of one maker. We searched the calls of all 67 for the web, our checks, our solutions, the recordings, and the packs and lines of other readers. None had opened one of these. The sandbox did not enforce it: they could list the folders beside theirs, and one reader saw the output of another job's test in a shared folder. The frozen texts of four jobs name a request that nobody recorded.

## 26 December 2026, 06:57: the ways to count, before anybody opens a side

The readings and the checks are done, and nobody has opened a side of them. We knew these numbers over all sides together: how many changes are right, and that one of 873 conclusions of the first recording depends on the rule about memory. We did not know which one. The lead decided what follows before any other way was computed.

**The main count stays** what the rules of the freeze give, with [the rule about memory](#what-we-decided-then). No way is chosen afterwards.

**The other ways.** Each one changes one thing in the main count:

| Way | What it changes |
| --- | --- |
| `memory` | a run that the kernel stopped counts as wrong |
| `argparse` | the 8 verdicts of `fix-argparse` that hang on "Text without emoji wraps as today" are turned |
| `humanize-duration` | the 5 verdicts that hang on whether an arithmetic error at about 11 or more decimals counts are turned |
| `toml` | the 3 verdicts that hang on the type `Primitive` or on `ErrorWithPosition()` are turned |
| `chi` | the verdict that hangs on a data race is turned |
| `all sentences` | all 17 verdicts of these four jobs are turned |
| `refused` | a change that the check refuses and the readers call right counts as right |

[The section above](#26-december-2026-0648-what-the-last-readings-say) says what the four sentences leave open.

**What we may claim.** Only what holds in every way. A conclusion that changes in one of them stands on the page as "depends on how one reads the request", or as depending on the check or the memory, with the reason beside it.

## 26 December 2026, 08:14: what somebody had seen before the opening

Written in the minute before the sides of both recordings were opened.

- **A failing test printed a part of the small start.** The one who writes its page saw, for each side, how many changes the readers refused and how many sessions are wrong only because of the promised version. No price and no total of right jobs was among it. The rules, the page and its endings were written before that and did not change after it.
- **Four differences named one pair of the first recording.** They told the same person the verdicts of the pair of `ponytail` that the page shows word for word.
- **What changed after that:** only the second program, which had not known two decisions of this page: a request with two meanings has no verdict on any side, and a check that the kernel stopped cannot be compared.

## 26 December 2026, 08:24: three paragraphs on the page of the smaller start came after the opening

The page of [Claude Code with a smaller start](../small-start/README.md) says near its top what a person gives up with `four-tools`, how far the result goes, and why `gentle` stays off. These three paragraphs were written after the sides were open. The lead asked for them, so that nobody reads the saving without its price. What is gone stood on the page before the first session, and the numbers come from the result. No rule, verdict or ending changed.

## 26 December 2026, 08:52: a tool is on only when whole jobs prove that the work stays as good

This rule became stricter after the sides were open, and we knew what it does. [Our list of what to call](../../docs/EXACT-RULES.md#when-a-tool-should-be-called) switched a tool on when whole jobs showed no proven loss. Now they have to say "held" or "better", for every tool alike and in every recording that the choice rests on.

- **Why:** with the readings of [the first recording](../../results/agent-sessions.md), 125 of 140 jobs were right with `rtk` and 132 without it. That proves no loss, and it does not exclude one of 10 points either. The old rule kept `rtk` on for `wc -l`. Our site had promised that every tool that is on has whole jobs behind it that stay as good.
- **What it changes:** one choice. `rtk` for `wc -l` goes off. Its own test stays as it is: 104 of 104 facts are there, and all outputs together are 36% shorter. The jobs used `rtk` for all commands, so they do not show that `wc -l` did any harm.
- **What it cannot do:** the new question only switches off. No verdict of a recording changed.
- **Added in the same step:** [the page of the smaller start](../small-start/README.md) now says that `four-tools` has no web search and no web pages. Both were off on all three sides, so the list of what is gone had left them out. For a person they are a loss.

## 26 December 2026, 09:55: two known holes are named in the set

Both recordings are published. The repaired checks let [4 of the 86 wrong changes from outside pass](../../docs/EVALS-AUDIT.md "They let 4 of the 86 wrong changes pass and refused none of the 102 right ones."). Two of the four were already named as known holes in the set. We found the other two when we compared the checks with the readers. The set was frozen then, so we wrote them down only now. Until now the test of the set was red for these two, as it should be.

These lines are new, and nothing else in the frozen files changed. [`TestNothingChangedSinceTheFreeze`](../../docs/frozen_test.go) takes them out and compares the rest with the names above.

| File | New line |
|---|---|
| `sessions/held-out/coding/1/build-busboy.toml` | `known = "The check does not try the case that the reason names."` |
| `sessions/held-out/coding/1/build-commander.toml` | `known = "The check does not try the case that the reason names."` |

The checks themselves stay as they were, so no verdict and no number changes.

## 28 December 2026: three published verdicts of build-busboy are in doubt

**No count changes.** The sides are open, and [the main count stays](#26-december-2026-0657-the-ways-to-count-before-anybody-opens-a-side) what the rules of the freeze give. This section says what we found later and what it would change.

**What we found.** The request `express` of `build-busboy` wants a promise that "rejects when something goes wrong", and the truth of the job says that it does not wait forever. We sent forms in which the second file fails while the first one is still being written. Some changes then never settle. Each case ran 20 times on each of the 27 changes of both recordings, with the same limit of 5 seconds. The other two requests of these recordings leave this case open, so it counts only for `express`.

| Recording | Side | Change | Published | Waits, when the second file has an unsafe field name |
| --- | --- | --- | --- | ---: |
| tools | no-tool | `341a52ec036c3e47` | right | 12 of 20 |
| tools | caveman | `a137512739914232` | right | 10 of 20 |
| tools | rtk | `8044898dd8ea2962` | wrong | 20 of 20 |
| tools | one-sentence | `6df2fa3fba009b9a` | wrong | 10 of 20 |
| small-start | gentle | `0d2d208b27460d21` | right | 20 of 20 |

The other `express` changes, those of `does-nothing`, `ponytail`, `four-tools` and `nothing`, never waited.

**Two new readers** got the changes of `no-tool` and `caveman`, the known change `wren` and the change of `nothing`, without a side or an earlier verdict. Each alone called the first three wrong and the last one right. Nobody has read the change of `gentle` again.

**What it would change.** Without these verdicts, `no-tool` has 131 right jobs of 140 in place of 132, and `caveman` 124 in place of 125. `gentle` would lose one as well. `ponytail` stays at 130 and `rtk` at 125. The check of the job does not try this case.
