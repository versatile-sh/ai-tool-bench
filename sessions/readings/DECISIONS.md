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
