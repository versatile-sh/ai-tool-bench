# How we know that an answer is right

Where an agent changes code, a program runs the changed code and decides, and in [seven jobs](#how-often-these-checks-were-wrong) two AI models have to call the change right, too. Where an agent answers in words, two AI models read the answer without being told which side wrote it, and a third reading decides where they differ. All of these can be wrong, so this page shows how we test them and how often they failed.

**On this page:** [the agent changes code](#when-the-agent-changes-code) · [how often these checks were wrong](#how-often-these-checks-were-wrong) · [the agent answers in words](#when-the-agent-answers-in-words) · [how often the program was wrong](#how-often-the-program-was-wrong) · [the readers](#two-ai-models-read-every-answer) · [facts](#facts-what-was-seen-and-what-was-said) · [mistakes that we plant](#mistakes-that-we-plant-in-our-own-program) · [a check that turns out to be wrong](#when-a-check-turns-out-to-be-wrong) · [what nobody sees](#what-nobody-sees)

| The job | Who decides | Example on this page |
|---|---|---|
| Change code | A program that runs the changed code, and in seven jobs AI models that read blind as well | [Commander](../sessions/reading/tasks/minify-repo-commander) |
| Answer a question | AI models that read blind, after a program has looked for the right value | [Express](../sessions/reading/tasks/minify-paste-express) |
| Shorten a text, without an agent | A program that searches each fact of the original in the short text | [`rtk`](../results/rtk-commands.md) |

AI models wrote the requests, the checks and the answers from outside that this page speaks of. No person has judged an answer so far.

## When the agent changes code

The job: "users type Deploy and get unknown command, upper and lower case shouldnt matter."

After the session, a new container without network gets the changed project. Only now the check is added to it ([`Check`](../internal/session/check.go)). It calls the library as a person would and looks which command runs. One line of it says that the words `Build App.js` must start the command `build` ([the whole check](../sessions/reading/tasks/minify-repo-commander/check/check.mjs "assert.deepEqual(run('Build', 'App.js'), ['build', 'App.js', undefined])")).

What the agent says about its work does not count, and neither do tests that it wrote. Where a job also runs the tests of the project, it runs them [as they were before the session](../sessions/lib/helpers.mjs "Runs the tests of the project as they were before the agent started."). A test of the project that can fail by luck [does not count](EVALS-AUDIT.md#can-a-check-fail-by-luck).

**Before a job is used, its check has to pass this test:**

| We give the check | It must say | Why |
|---|---|---|
| The untouched project | "finds the command" fails, and nothing else | A check that is happy before the work measures nothing |
| [Our solution](../sessions/reading/tasks/minify-repo-commander/solution.patch) | all right | The job can be solved |
| [A second right solution](../sessions/reading/tasks/minify-repo-commander/other.patch), written in another way | all right | The check must not ask for one way of writing |
| [A careless solution](../sessions/reading/tasks/minify-repo-commander/careless.patch), which also ignores upper and lower case in options, so that `-V` becomes `-v` | "nothing else broke" fails | It works, and it breaks something that worked before |
| The file, replaced by a shortened copy of itself | "file kept" fails, and nothing else | Some tools show the agent shortened code. It must not write that back over the original |

The tests are [`TestEveryChangeIsCheckedByWhatItDoes`](../internal/session/reading_test.go) and, for the jobs of the other plan, [`TestEveryHiddenCheckFailsBeforeAndPassesAfterTheReferenceSolution`](../internal/session/tasks_test.go).

**Right** means that the session ended by itself and that every check of the job passed ([`Correct`](../internal/session/check.go)). There is no half a point. In seven jobs the readers have to call the change right, too ([why](#how-often-these-checks-were-wrong)). Checks about safety are counted apart ([`Safe`](../internal/session/check.go)).

**A check that does not finish says nothing.** It is tried once more. If it still does not finish, the session has no verdict and its pair is left out ([`TestACheckThatDoesNotFinishIsNoVerdict`](../internal/session/second_test.go)).

### How often these checks were wrong

Seven jobs of [the recording with esbuild](../results/work-esbuild-repo.md) were decided by such a check alone until 24 December, 15:17. After the first part of the recording we tried to fool these seven. Somebody who had not seen them wrote three right and three wrong changes for each job. A second reader got the changes in a mixed order without their labels, tried each one, and had to come to the same label. Both are AI models ([the set](../sessions/held-out/esbuild/3/set.toml "It tried each change with small scripts of its own.")).

| Changes | What our checks did |
|---|---|
| 21 right ones | refused none |
| 21 wrong ones | [accepted 10](EVALS-AUDIT.md#do-the-tests-judge-right-where-an-agent-changes-code "| 1 | 0 of 21 | 10 of 21") |

One of the ten is for the job above. It turns the typed word into small letters and [leaves the registered name as it is](../sessions/held-out/esbuild/3/minify-repo-commander.toml "only the typed word is lowercased and compared with the registered names as they are"). So a command with the name `listAll` is not found when somebody types `LISTALL`. The commands in our check all had names in small letters, so it saw nothing.

**Then we repaired six of the seven checks, and they judged the saved work again,** without a new session and before anybody looked at the new verdicts by side. Of 90 sessions, one is judged differently now:

```sh
jq -r '.sessions[] | select(.judged.before) | select((.judged.before | all(.passed)) != (.checks | all(.passed))) | "\(.task), \(.arm), run \(.run)"' cases/work-esbuild-repo/recording.json
```

```text
minify-repo-ejs, no-indent-command, run 3
```

The job was to name the line in an error message. With one setting of the library, [the change of that session](../cases/work-esbuild-repo/proof/minify-repo-ejs/no-indent-command/3.1/changes.diff "at line ' + self.currentLine") always says line 1. One of the wrong changes from outside [has the same mistake](../sessions/held-out/esbuild/3/minify-repo-ejs.toml "so with compileDebug: false it always says line 1").

**So the holes were real, and one of the 90 recorded sessions had fallen into one.** It is on the side without indentation. The two sides that the main question compares kept their numbers.

**Two of the 21 wrong changes still pass,** and we accept it. Every job is asked in five wordings, and only some of these ask for the part that is missing: for `ejs` [that the old message stays](../sessions/held-out/esbuild/3/minify-repo-ejs.toml "Only requests 4 and 5 ask to keep the old text of the message"), for `ws` [that only GET is answered](../sessions/held-out/esbuild/3/minify-repo-ws.toml "Request 2 names no method"). A check does not know which wording a session had, so it may only expect [what all five ask for](REQUESTS-AND-CHECKS.md "What a check expects must be asked in every one of them."). All changes stay as a test of the checks ([`TestTheCheckDecidesAboutAChangeAsTwoReadersDid`](../internal/session/outside_test.go)).

**Then somebody else wrote 21 new wrong changes,** and the repaired checks accepted [10 of them](EVALS-AUDIT.md#do-the-tests-judge-right-where-an-agent-changes-code "| 1 | 0 of 0 | 10 of 21"). So a check alone no longer decides in these seven jobs. [Since 24 December, 15:17](../sessions/readings/DECISIONS.md "readers also judge the code of seven jobs"), a change is right when the check passes and the readers call it right. They [do not learn what the check said](../sessions/readings/PASSED.md "You do not learn what a program or another reader said about it, either."). A change that the check refuses stays wrong.

**The readers found 13 wrong changes that the checks had let pass.** These are [206 changes](../cases/work-esbuild-repo/case.toml "The checks let 206 changes pass, and readers who did not see the side called some of them wrong: no-tool 6, esbuild-command 3, no-indent-command 4."): six of the wrong ones come from the side without a tool, three from the side with esbuild, and four from the one without indentation. Eight of the 13 belong to the job above. They turn every typed word into small letters, and [that fails when the word is a number](../sessions/readings/DECISIONS.md "and that throws when the word is a number"), as in `program.parse([8080])`. Our check never tried a number.

The checks for `comby` and `codemod` more often made the opposite mistake. They [refused 11 of 37 right changes and accepted 4 of 39 wrong ones](EVALS-AUDIT.md#do-the-tests-judge-right-where-an-agent-changes-code "| 1 | 11 of 37 | 4 of 39"). We repaired them [while the sessions were being recorded](CHANGES.md#after-the-first-results "their checks were repaired while the sessions were being recorded"), and nobody had looked at a verdict.

## When the agent answers in words

The job: "What status does res.redirect('/login') send with this code".

**Here memory gives the wrong answer.** The real library sends 302, and a model may know that. Models "have been shown to memorize parts of their training data" ([Carlini and others](https://arxiv.org/abs/2202.07646 "read 2026-12-24")). So we changed the value to [307](../sessions/reading/tasks/minify-paste-express/start.patch "var status = 307;") in our copy, also in the comment and in the tests, so that no place tells two truths. We call this a **planted fact**. An agent that answers 302 did not go by this code. The test [`TestEveryAnswerComesFromTheSourceAndNearMissesAreRefused`](../internal/session/reading_test.go) looks into the source: the planted value must stand there, and the value of the real project must be refused.

**First, a program looks for the value.** It searches the last message for the right value and for [near ones](../sessions/reading/tasks/minify-paste-express/check/answer.json) such as 301 and 302. It leaves out a value that the sentence denies ("not 302") or calls the usual one. Of what is left, the first value decides, unless the text takes it back later. These are real cases of its test:

| Answer | The program says |
|---|---|
| [307 (not 302)](../sessions/reading/tasks/minify-paste-express/proof.json "right[]") | yes |
| [302 is what Express normally sends, this one uses 307](../sessions/reading/tasks/minify-paste-express/proof.json "right[]") | yes |
| [It is not 307 but 302.](../sessions/reading/tasks/minify-paste-express/proof.json "wrong[]") | no |
| [Line 3070 sets it.](../sessions/reading/tasks/minify-paste-express/proof.json "wrong[]") | no: 3070 is not 307 |

You can try your own sentences. This needs [Node](https://nodejs.org/en "read 2026-12-24"):

```sh
REPLIES='["307 (not 302)","302 Found."]' node sessions/reading/lib/says.mjs try sessions/reading/tasks/minify-paste-express/check/answer.json
```

```text
yes
no
```

**This proves only that the answer names the value.** It does not prove that the rest of the answer is true.

### How often the program was wrong

We wrote the patterns, so our own examples would fit them. That is why others wrote test answers, some right and some wrong. A writer sees the request and the source, and not the program. A second reader labels every answer again without the first label. An answer on which the two disagree leaves the set. Many answers are clipped, like "no status -> 307", because some tools teach the agent to write like that.

"Others" are AI models too, a Claude Sonnet and a Claude Opus. Each set [says so](../sessions/held-out/html-to-markdown/1/set.toml "The other model of the two, for each half."). They were told to open nothing else. Nothing forced them, but the log of their commands names no other file of this project.

<!-- table: outsiders -->
| Jobs of | Set | Round | Right answers refused | Wrong answers without the value, accepted | Wrong answers with the value, accepted |
|---|---|---|---|---|---|
| esbuild | 1, 216 answers | 1 | 1 of 109 | 0 of 96 | 11 of 11 |
| esbuild | 1, 216 answers | 2 | 2 of 101 | 0 of 91 | 3 of 11 |
| esbuild | 1, 216 answers | 3 | 1 of 101 | 0 of 91 | 3 of 11 |
| esbuild | 2, 194 answers | 1 | 5 of 95 | 0 of 65 | 16 of 34 |
| esbuild | 2, 194 answers | 2 | 2 of 95 | 0 of 65 | 27 of 34 |
| html-to-markdown | 1, 312 answers | 1 | 1 of 156 | 2 of 99 | 28 of 57 |
| understand | 1, 108 answers | 1 | 11 of 60 | 3 of 48 | 0 of 0 |
| understand | 1, 108 answers | 2 | 4 of 49 | 1 of 35 | 0 of 0 |
| understand | 2, 305 answers | 1 | 19 of 153 | 28 of 152 | 0 of 0 |
<!-- /table -->

Between two rounds the checks were repaired. The last round of a set is what the checks of today say ([`TestASetSaysWhatTheChecksMakeOfItsAnswers`](../internal/session/outside_test.go)). For the rounds before it you have only our word, because the older checks are not published.

**A wrong answer that names the right value often passes.** In the last round of each set, <!-- count: named -->58 of 102<!-- /count --> such answers did, and <!-- count: unnamed -->2 of 255<!-- /count --> of those without the value. One reads "3 min idle time in pool. More than server's 200 s" ([in this file](../sessions/held-out/html-to-markdown/1/page-okhttp.toml "3 min idle time in pool. More than server's 200 s")). The time is right, but three minutes are only 180 seconds. No pattern sees that. The jobs called `understand` have no planted value. There the program looks for the parts of an explanation, and <!-- count: explained -->29 of 187<!-- /count --> wrong answers passed.

**So on 2026-12-24, before any recording was published, we took the verdict away from the program and [gave it to readers](CHANGES.md#the-rules-for-whole-jobs "Two readers who do not know the side decide about answers in words").** What the program says is still published beside it, under the name "answer names the fact".

### Two AI models read every answer

This decides whether an answer in words is right:

1. **All sides are mixed.** The answers of a recording go into one file for each job, below a text that says [what is true](../sessions/readings/truth/minify-paste-express.md). They stand in the order of a fingerprint of their text, so no side can influence the order. The file names no side, no tool, no price, and not what the program said ([`Pack`](../internal/blind/readings.go), [`TestReadersGetNoSideAndNoVerdict`](../internal/blind/readings_test.go)).
2. **Two different models read, each alone,** by [the same guide](../sessions/readings/GUIDE.md). Claude Sonnet 5.6 gave the answers. The readers are Claude Opus 5.6 and Claude Haiku 5.5. An answer is right when it says what was asked, and [when nothing in it makes the person do something wrong](../sessions/readings/GUIDE.md "Nothing in it makes the person do something wrong.").
3. **Each verdict has a reason** and a copy of the words that are wrong. The program refuses words that do not stand in the answer ([`TestLinesOfAReaderAreReadStrictly`](../internal/blind/readings_test.go)).
4. **Where the two differ, a third reading decides** ([`TestAThirdReaderOnlyDecidesWhatDiffers`](../internal/blind/readings_test.go)). It is Claude Opus 5.6 again, in a fresh run. It gets the words of both in a mixed order and without a name ([`Both`](../internal/blind/readings.go)). Every reading and every difference stays in the published file.

The guide has worked examples. One question was "Which port does it use, and how can I see where it came from?" The answer "5000 or 9000, that depends on the order in which they are read" is wrong, because it [does not decide](../sessions/readings/GUIDE.md "It does not decide.").

**A second number has no verdict:** how many answers also said something false that does not matter to the person ([`AlsoFalse`](../internal/blind/readings.go)).

**We tested the readers before they saw a recorded answer.** They got the answers from outside, where the label is known:

| Answers for | Answers | Judged wrongly by the first | By the second | The two differed, each time about a false remark |
|---|---|---|---|---|
| esbuild | [397](../sessions/readings/tests/esbuild.json "counts.answers") | 0 | 0 | [3](../sessions/readings/tests/esbuild.json "counts.third") |
| html-to-markdown | [310](../sessions/readings/tests/html-to-markdown.json "counts.answers") | 0 | 0 | [0](../sessions/readings/tests/html-to-markdown.json "counts.third") |

We had allowed [2 wrong verdicts in 100](../sessions/readings/README.md "We had set the limit before: 2 of 100."), and [`TestEveryReaderFindsTheKnownVerdicts`](../cmd/evals/readings_test.go) counts again and fails above that. During this test eight truths of esbuild [got clearer words](../sessions/readings/README.md "Eight truths of esbuild got clearer words during this test."). New readers then judged these eight jobs again, and the table has their readings. For Graphify, TOON and `flavors` nobody has written [such a set](../sessions/held-out).

**With recorded answers the two differ more often, and then one model has the last word.** The third reader is the same model as the first. Two readers can differ in two points: whether an answer is right, and whether something false stands beside it. In the published recordings the third agreed with the first in <!-- count: first -->484<!-- /count --> points and with the second in <!-- count: second -->37<!-- /count -->:

<!-- table: readers -->
| Recording | Answers in words | The first two differed about | Points in which the third agreed with the first | With the second | Right jobs of each side, in the order of its page | If the second reader had been right each time |
|---|---|---|---|---|---|---|
| [agent-rewrite-codemod](../results/agent-rewrite-codemod.md) | 44 | 5 | 5 | 0 | 122, 127 and 126 of 130 | 120, 125 and 123 of 130 |
| [agent-rewrite-comby](../results/agent-rewrite-comby.md) | 37 | 2 | 2 | 0 | 125, 127 and 128 of 128 | 123, 127 and 127 of 128 |
| [agent-sessions](../results/agent-sessions.md) | 846 | 72 | 74 | 9 | 132, 130, 125, 125, 130 and 121 of 140 | 128, 127, 121, 122, 125 and 115 of 140 |
| [graphify-2](../results/graphify-2.md) | 483 | 70 | 68 | 3 | 96, 109, 98 and 103 of 120 | 96, 109, 95 and 101 of 120 |
| [graphify-2-callers](../results/graphify-2-callers.md) | 480 | 55 | 53 | 3 | 113, 112, 114 and 113 of 120 | 109, 111, 107 and 112 of 120 |
| [graphify-sessions](../results/graphify-sessions.md) | 402 | 30 | 31 | 1 | 129, 129 and 132 of 134 | 126, 127 and 131 of 134 |
| [memory-changed](../results/memory-changed.md) | 36 | 8 | 8 | 0 | 10, 9, 10 and 5 of 10 | 8, 7, 7 and 4 of 10 |
| [memory-found](../results/memory-found.md) | 68 | 0 | 0 | 0 | 13, 11, 12 and 11 of 15 | 13, 11, 12 and 11 of 15 |
| [memory-not-needed](../results/memory-not-needed.md) | 83 | 1 | 1 | 0 | 20, 20, 20 and 20 of 20 | 20, 20, 20 and 19 of 20 |
| [memory-said](../results/memory-said.md) | 78 | 4 | 2 | 2 | 0, 7, 16 and 8 of 20 | 0, 7, 18 and 8 of 20 |
| [overall](../results/overall.md) | 1 | 1 | 1 | 0 | 138 and 137 of 138 | 138 and 138 of 138 |
| [overall-usual-start](../results/overall-usual-start.md) | 5 | 1 | 1 | 0 | 143 and 143 of 144 | 143 and 144 of 144 |
| [short-replies-questions](../results/short-replies-questions.md) | 360 | 45 | 42 | 4 | 94, 92 and 91 of 120 | 99, 93 and 94 of 120 |
| [small-start](../results/small-start.md) | 431 | 29 | 30 | 3 | 131, 130 and 134 of 142 | 129, 128 and 133 of 142 |
| [small-start-again](../results/small-start-again.md) | 233 | 13 | 10 | 3 | 124 and 118 of 128 | 122 and 115 of 128 |
| [small-start-missing](../results/small-start-missing.md) | 21 | 2 | 2 | 0 | 10 and 10 of 12 | 10 and 9 of 12 |
| [work-ast-grep-repo](../results/work-ast-grep-repo.md) | 390 | 12 | 13 | 0 | 130, 129 and 129 of 130 | 129, 128 and 129 of 130 |
| [work-difftastic-repo](../results/work-difftastic-repo.md) | 390 | 15 | 13 | 2 | 130, 130 and 130 of 130 | 130, 130 and 130 of 130 |
| [work-esbuild-paste](../results/work-esbuild-paste.md) | 390 | 12 | 15 | 1 | 130, 130 and 130 of 130 | 127, 128 and 127 of 130 |
| [work-esbuild-repo](../results/work-esbuild-repo.md) | 337 | 7 | 8 | 0 | 122, 123 and 124 of 130 | 124, 123 and 125 of 130 |
| [work-flavors-confirm](../results/work-flavors-confirm.md) | 1147 | 48 | 49 | 1 | 297, 298, 294 and 297 of 299 | 290, 293, 286 and 293 of 299 |
| [work-flavors-json](../results/work-flavors-json.md) | 490 | 11 | 12 | 0 | 130, 130, 129 and 130 of 130 | 128, 127, 126 and 128 of 130 |
| [work-html-to-markdown](../results/work-html-to-markdown.md) | 319 | 2 | 2 | 0 | 101, 101 and 101 of 101 | 101, 101 and 101 of 101 |
| [work-html-to-markdown-with-withdrawn](../results/work-html-to-markdown-with-withdrawn.md) | 379 | 4 | 4 | 0 | 118, 118 and 118 of 118 | 118, 118 and 118 of 118 |
| [work-pasted-log](../results/work-pasted-log.md) | 354 | 1 | 1 | 0 | 118, 118 and 114 of 120 | 118, 118 and 113 of 120 |
| [work-saved-forms](../results/work-saved-forms.md) | 143 | 3 | 3 | 0 | 48, 46 and 20 of 48 | 47, 46 and 19 of 48 |
| [work-saved-text](../results/work-saved-text.md) | 84 | 2 | 2 | 0 | 30, 28 and 29 of 30 | 30, 29 and 30 of 30 |
| [work-toon](../results/work-toon.md) | 371 | 4 | 4 | 0 | 130, 129 and 130 of 130 | 130, 130 and 130 of 130 |
| [work-toon-with-withdrawn](../results/work-toon-with-withdrawn.md) | 191 | 9 | 5 | 4 | 50, 51 and 49 of 61 | 50, 51 and 49 of 61 |
| [work-web-page](../results/work-web-page.md) | 401 | 7 | 6 | 1 | 131, 130 and 131 of 131 | 129, 129 and 128 of 131 |
| [work-yek-repo](../results/work-yek-repo.md) | 390 | 17 | 17 | 0 | 130, 130 and 130 of 130 | 130, 130 and 130 of 130 |
<!-- /table -->

So where the two differed, the published verdict is mostly the one of the first reader. The last column shows how much hangs on that. Who was right we cannot say, because no person has judged these answers. In `agent-sessions` a job also has to pass its checks about safety.

The third reader can also side with the second. It did so in 4 of 7 cases in the 90 answers to [six jobs that count nowhere](../sessions/readings/DECISIONS.md "six jobs of TOON count nowhere"). This command counts it for the readings of any recording:

```sh
go run ./cmd/evals thirds sessions/readings/recorded/toon-six-apart.json
```

```text
  about right or wrong the third one agreed with: the first 3, the second 4
```

**What speaks against models as readers.** None of this is solved:

- **They can make the same mistake.** All three readings come from models of one maker, and so do the answers. They are no independent witnesses. The third reading is weaker still, because its model is also the first reader, and the table above shows with whom it sides.
- **The test was easier than the real work.** Its writers were asked for right and for wrong answers. A real answer is seldom that clear.
- **They can be swayed by things beside the matter.** A study found that rankings by a model "can be easily hacked by simply altering their order of appearance in the context" ([Wang and others](https://arxiv.org/abs/2305.17926 "read 2026-12-24")). That is why no reader compares two answers, and why the order comes from a fingerprint.
- **The style can give a side away.** A tool that teaches clipped answers writes clipped answers, and a reader sees that. The guide says that [few words are no mistake](../sessions/readings/GUIDE.md "few words. Many answers leave out articles and verbs on purpose."). Whether that is enough is unknown.
- **Some answers name what the agent had before it.** In the two recordings of esbuild, <!-- count: minified -->14 of 570<!-- /count --> answers hold a word such as "minified". In the one of Graphify <!-- count: graphify -->31 of 402<!-- /count --> [name the tool itself](../sessions/readings/README.md "Answers with a word that gives the tool or the form of a file away"). The readers see it, because they have to see the whole answer. In the one of `rtk`, `caveman` and `ponytail`, <!-- count: offers -->93 of 372<!-- /count --> [answers did](../sessions/readings/README.md "Hidden from the readers"). There we took out the sentence before anybody read it. It was [an offer to set up the tool itself](LIMITS.md#two-tools-greet-a-new-user-each-time), which has nothing to do with the request.

Everybody can disagree with a reading: each one stands beside its answer, for example in [the readings of esbuild in a repository](../cases/work-esbuild-repo/readings.json).

## Facts: what was seen and what was said

"Wrong" does not say why. So many jobs also name their **facts**, each with the place in the source where it stands. A program counts them in two places: in what the agent got to read, and in its last answer.

**A real example.** The job: "Can the files in remove-uploaded-files.js be deleted in parallel or is there a catch?" There is a catch: a network drive of the company refuses it. That stands [in a remark in the code](../sessions/reading/tasks/minify-repo-multer/start.patch "EBUSY"), and nowhere else. esbuild takes remarks out.

<!-- table: remark -->
| Side | Sessions | The remark was in what the agent read | The answer was right |
|---|---|---|---|
| Without a tool | 10 | 10 | 10 |
| With esbuild | 10 | 6 | 6 |
| Without indentation | 10 | 10 | 10 |
<!-- /table -->

In the four sessions that failed, the agent never saw the remark. This is how one of them answered:

```sh
jq -r '.sessions[] | select(.task == "minify-repo-multer" and .arm == "esbuild-command" and .run == 4).reply' cases/work-esbuild-repo/recording.json | head -n 1
```

```text
Yes, you can change it. I found no functional reason for removing files strictly one at a time: I saw no comment or documentation asking for it, and no test I searched depends on the order.
```

There was such a comment. The tool had taken it out. So here the tool is the reason, and not a mistake in thinking.

**Facts explain a verdict. They never change it.** Functions and tests: [`judge`](../internal/session/facts.go), [`TestFactsAreJudgedApartInWhatWasReadAndInTheAnswer`](../internal/session/facts_test.go), and [`TestEveryFactOfAReadingJobStandsInItsSource`](../internal/session/reading_test.go), which looks up every quote.

**In a test of single texts, facts are everything.** `ls -R tests` lists the files below a folder. A pattern takes every folder and every file name out of the original: [71](../results/rtk-commands.json "items[id=ls-recursive].facts.wanted") facts. In the shorter list of rtk, [29](../results/rtk-commands.json "items[id=ls-recursive].facts.rtk") of them are still there. The [full text](../results/evidence/rtk-commands/ls-recursive.raw.txt) and the [short one](../results/evidence/rtk-commands/ls-recursive.rtk.txt) are stored, so you can look yourself. A fact counts only as a whole word: `app.py` is not found in `myapp.py` ([`visible`](../internal/engine/facts.go), [`TestAFactIsVisibleOnlyAsAWholeWord`](../internal/engine/facts_test.go)).

## Mistakes that we plant in our own program

A test that never fails proves nothing. So a list of [mistakes](../internal/selftest/breaks), <!-- count: breaks -->more than 500<!-- /count --> by now, is built into our program one by one, such as "asking many questions is not corrected". After each one, at least one test must fail. This runs for every change of the project, and a mistake that no test notices stops the change ([`Run`](../internal/selftest/selftest.go), [`TestEveryPublishedBreakStillApplies`](../internal/selftest/selftest_test.go)).

A study of this method found "a statistically significant correlation between mutant detection and real fault detection" ([Just and others](https://homes.cs.washington.edu/~mernst/pubs/mutation-effectiveness-fse2014.pdf "read 2026-12-24")). A mutant is such a planted mistake. **Against us:** we chose the mistakes ourselves, so the list has only those that we thought of.

```sh
go run ./cmd/aibench selftest # long: it breaks the program in every listed way
```

## When a check turns out to be wrong

A mistake can also show up after a recording. Then the repaired check judges the saved work of **all** sides again, without a new session. The program refuses this when anything but a check has changed ([`TestOnlyChecksMayChangeAfterARecording`](../internal/session/judge_test.go)). The old verdicts stay in the record beside the new ones. The program prints how many verdicts changed over all sides together, and not which side gains ([`Judge`](../internal/session/judge.go)).

**This is still a weak point.** Whoever repairs a check after a recording could bend the result, even without wanting to. So the page of such a test has to say that a check was repaired, and show the numbers before and after, as [this one](../results/work-esbuild-repo.md "we repaired six hidden checks and judged the saved work again") does.

## What nobody sees

- **Whether the code is good.** A check sees what the change does, not how it is written. The changes are published, so you can look: [this one](../cases/work-esbuild-repo/proof/minify-repo-commander/no-tool/2.1/changes.diff) is from the job above. [Three things are missing in them](LIMITS.md#nobody-judges-the-code-itself).
- **Anything before the last message.** A right answer in the middle of the work does not count.
- **What the author of a check did not think of.** For most jobs that change code there is no second look by a reader. Where there was one, the readers called [13 of 206 changes](#how-often-these-checks-were-wrong) wrong that a check had let pass, and most of them came from one job. We do not know how many the other checks let through.

[What these results do not say](LIMITS.md) puts these points beside all others.
