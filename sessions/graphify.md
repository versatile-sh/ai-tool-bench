# Questions about a larger code base

An agent answers a question about a larger code base. Does a map from [Graphify](https://github.com/Graphify-Labs/graphify) make the answer cheaper, and is the answer still right?

This page says what we compare, and why. [`graphify.toml`](graphify.toml) is the plan, and [`graphify-case.toml`](graphify-case.toml) names every number that is published.

**Published so far:**

<!-- table: published -->
- [Questions about a larger code base, with and without a map from Graphify](../results/graphify-sessions.md)
<!-- /table -->

**The page is younger than the recording.** The plan points to it, and we forgot to write it. The sides, the questions, the sizes and the limit stood in the plan and in the case file before the first session of the recording. The author of this page had seen no price and no answer of a session. [One of the others had seen one round of the trial](../docs/CHANGES.md#what-somebody-saw-too-early). What changed after the first session stands [below](#what-changed-after-the-first-session).

## What is compared

Every side gets the same question in the same words at the same time.

| Side | What is added |
|---|---|
| `no-tool` | nothing |
| `graphify` | Graphify 0.9.133, its map of the code, and the instructions that it writes for Claude Code |
| `same-length` | as much text in the same places, but about the sea |

**Why a text about the sea.** Graphify adds instructions to every request, and every text costs money. This side shows what so much text costs when it holds no map. It adds as many tokens as Graphify, within 5% at the first request and within 12.5% after a search or a read. We tested that in one job with a made-up model: [`TestTheAgentCanAskTheMapAndTheControlAddsAsMuchText`](../cmd/graphify/sessions_test.go). The same test shows that an agent reaches the map on the side `graphify` only.

**The map** is made from the code alone, without a model and without a network. The commands stand in [the plan](graphify.toml). Each session gets a new map before its clock starts. So the result does not say how long the map takes, and not after how many questions it has paid for itself.

**What speaks against this choice.** The README in the package says: "Docs, PDFs, images and video use your assistant's model, or a configured API key, for a semantic pass." Whoever types `/graphify .` in a project with documents pays for that too. We did not measure it.

## What counts as proven

- **The main question.** Does an answer cost less at list price with the map than without one?
- **Proven** means two things: it is cheaper in at least 13 of the 15 code bases, and the whole range of the typical change is below zero. "Dearer" is proven by the same rule. A code base counts once, however many questions it has. [How its sessions become one number](../docs/EXACT-RULES.md#the-number-of-a-job).
- **Why 13.** A fair coin thrown 15 times has 32,768 possible rows. In 1 + 15 + 105 = 121 of them one side wins 13, 14 or 15 times. The other direction doubles that: 242 of 32,768, or 0.7 of 100. With 12 of 15 it would be 3.5 of 100, and our limit is 2.5. A code base that moves [by less than 1%](../docs/EXACT-RULES.md#which-change-is-too-small-to-count) counts for neither side, and then the number is another one.
- **One fixed size, two looks.** The first part asks every question in its first wording: 67 pairs. The whole recording adds the second wording: 134 pairs. We look at the price after each part, each time at 2.5 of 100, so luck wins in fewer than 5 of 100 recordings.
- **The first part is never a result of its own.** It can prove that the price is lower or higher. It never says that quality "held". [The rule](../docs/STATISTICS.md#the-size-and-when-we-may-look).
- **Cheaper is not better.** How often the answers are right stands beside the price.

## The code bases

| Code base | Language | Who calls it | What breaks | How one reaches another | Questions |
|---|---|---|---|---|---|
| [dive](https://github.com/wagoodman/dive/tree/a998451ea66676a37ec7fe690e0256db0f839004) | Go | 0 | 2 | 2 | 4 |
| [lazydocker](https://github.com/jesseduffield/lazydocker/tree/596fd59df6b088bb1e38c5bb08cd4fbf28b3ebfb) | Go | 2 | 2 | 1 | 5 |
| [frp](https://github.com/fatedier/frp/tree/6c534988bfb131eeda1657b66bf2d520a8abbfea) | Go | 1 | 2 | 1 | 4 |
| [act](https://github.com/nektos/act/tree/9ae6f10002ba61c3af7112d2a2df1458e22d872a) | Go | 1 | 2 | 2 | 5 |
| [hugo](https://github.com/gohugoio/hugo/tree/d15d5cb464d7c656f1c7e379dc2c15624222cc54) | Go | 2 | 1 | 1 | 4 |
| [etcd](https://github.com/etcd-io/etcd/tree/f85a0b355cd1fc7a80dd6bc58e0ecde7e41262c1) | Go | 2 | 1 | 2 | 5 |
| [code-server](https://github.com/coder/code-server/tree/751866207549b7ba49ae5a9145fb56ae07bf2ea7) | TypeScript | 1 | 1 | 2 | 4 |
| [vue](https://github.com/vuejs/vue/tree/9e88707940088cb1f4cd7dd210c9168a50dc347c) | TypeScript | 2 | 1 | 1 | 4 |
| [tailwindcss](https://github.com/tailwindlabs/tailwindcss/tree/4a74dde2ee972de7f58548ac6f8b626ffc19f002) | TypeScript | 1 | 1 | 2 | 4 |
| [fd](https://github.com/sharkdp/fd/tree/d5e53849ce96ee1dd8a9a8daa50942bc820d7811) | Rust | 1 | 2 | 1 | 4 |
| [alacritty](https://github.com/alacritty/alacritty/tree/407c3980a89f5e938d0bc3facfa2222fe0af2a79) | Rust | 2 | 2 | 1 | 5 |
| [tauri](https://github.com/tauri-apps/tauri/tree/3da58562fd5bf671610d2d71d169665b44710498) | Rust | 0 | 2 | 2 | 4 |
| [whisper](https://github.com/openai/whisper/tree/86098128c0b4f24f0e2aa2994de830614b474227) | Python | 2 | 2 | 1 | 5 |
| [manim](https://github.com/3b1b/manim/tree/fafa083a4fb274bba9cabde0b6e2f50ba6da0622) | Python | 2 | 2 | 1 | 5 |
| [youtube-dl](https://github.com/ytdl-org/youtube-dl/tree/41b8560994f9c9a6d1591cd48e0b5d768634b100) | Python | 2 | 2 | 1 | 5 |
| all | | 21 | 25 | 21 | 67 |

**How we chose them.** On 23 December 2026 we took GitHub's list by stars, before Graphify had run on any of them. A project had to be a program or a library with a permissive licence, older than three years, and with three quarters of its code in one language. No owner has two. In each language we took the first small, middle and large one that fitted, and two of each for Go.

**What we left out.** Graphify's own repository names gin and caddy as projects that it was tried on, so they could have favoured it. sherlock has too few functions.

**What speaks against this choice.** These projects are famous. The model has probably read many of them, and can answer a part from memory, on every side alike. In a private project the map can be worth more or less than here. We chose them all the same, because everybody can look up our answers.

## The questions

| Kind | An example |
|---|---|
| who calls it | "Where is ExitCode::exit called" |
| what breaks when it changes | "memStatsFromRM, one and two levels up, who uses it" |
| how one function reaches another | "how do we get from validateProp to toRawType" |

**A program drew them, and nobody picked one.** A language server gave the right functions. That is the program that also answers "go to definition" in an editor. Graphify took no part. [The rules of the draw](../docs/EXACT-RULES.md#where-questions-about-a-code-base-come-from).

**What is missing.** We only ask about a function when every caller is certain. A function that is called through an interface is therefore never asked about. There a map could help more, or be wrong more often. We do not know.

**14 of the 60 drawn questions about callers were left out.** 10 of them have fewer than two right functions outside of tests, and in 4 of them one place has two right names. This command prints the reason for each one, and writes the facts of the other 46 again:

```sh
go run ./cmd/graphify jobs -out .cache/graphify-jobs
```

The 21 questions of the third kind come from `go run ./cmd/graphify paths`: one or two for each code base.

**The wordings** follow [what people really type](../docs/HUMAN-REQUESTS.md): two for each question, 134 in all. [`TestTheQuestionsAreAskedAsPeopleAsk`](../cmd/graphify/requests_test.go) checks them, and [`TestARequestSaysWhichFunctionItMeansWhenANameExistsTwice`](../cmd/graphify/named_test.go) looks for wordings that could mean two functions.

## Who decides whether an answer is right

**Readers, and not our program.** [Two AI models read every answer](readings/README.md), and a third one decides where they differ. They see neither the side nor the verdict of our program. They compare the answer with [the truth of the question](readings/truth), which was written from the pinned source.

**Our program gives a second opinion.** It looks for the functions of the language server in the answer. The page shows its verdict apart, as "answer names the fact". For each question it has to take one right answer and refuse two wrong ones: [`TestEveryQuestionHasAnAnswerThatPassesAndTwoThatFail`](../cmd/graphify/sessions_test.go).

**We know three mistakes of our program.** We found them during the recording and left them in, because all sessions of a recording must be checked by the same program. [`TestEveryListIsReadInAllItsForms`](graphify-lib/forms_test.go) counts them, and it fails when a mistake is added or gone.

- `tailwindcss-path`: it refuses a right answer that uses the name under which a file imports the function.
- `frp-callers-1`: it takes the word `init` for the function `Init`, and accepts an answer with a wrong function.
- `tailwindcss-breaks-2`: it accepts `isMajor`, which does not belong to the answer.

## What changed after the first session

The recording started on 24 December 2026 at 06:05, by our own clock. Nobody who made these changes had compared the sides. The questions, the sides, the sizes, the limit and the main question stayed as they were.

| When | What changed | Why |
|---|---|---|
| 24 Dec 06:49 | Each of the 67 questions has a written truth | The readers need it. Our rule [asks for it](../docs/REQUESTS-AND-CHECKS.md#the-test-of-the-check) |
| 24 Dec 07:18 | The case file names the pairs of runs | Our rule compares pairs, and the file had missed it |
| 24 Dec 07:18 | "Right" is the verdict of the readers. The verdict of our program and "nothing false beside the answer" are shown apart | The case file still had the older rule, in which our program decided |
| 24 Dec 07:27 | One more limit: the code bases are well known | It was missing |
| 24 Dec 13:40 | Our program lost two patterns that it never used, and its test names the three mistakes above | The test was red, and a time limit had hidden it |

One side changed between the trial and the recording, at 05:31: the side `same-length` now keeps the settings that a project already has, as Graphify does.

## What this does not say

- Nothing about changes of code. Every job is a question.
- Nothing about other kinds of questions, such as "how does this module work".
- Nothing about the time to make the map. Every session got a map that was ready, and no number here counts that work.
- Nothing about other models. One agent, one model and one effort were used.
- Nothing about code bases in general. We chose 15, and [35 would be the least](../docs/STATISTICS.md#the-size-and-when-we-may-look) for that.
