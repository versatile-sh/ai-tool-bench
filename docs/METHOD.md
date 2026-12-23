# The method

Each step below answers three questions: what is done, why, and what it does not prove. Numbers quoted here come from [`results/`](../results/).

## What "deterministic" means here

Same inputs, same bytes out, on any Linux x86-64 machine. That is possible because **no AI model runs during a measurement**. A model gives a different answer each time, so a benchmark that calls one can be repeated but not checked exactly.

The price of this choice is that the benchmark measures texts, not agents at work. Where a model is needed, its replies are recorded once, published, and measured from the recording.

## Three kinds of evidence

Not all numbers deserve the same trust, so each case says which kind it has.

| Kind | What happens | What you have to trust |
|---|---|---|
| **Executed** | The tool runs here, on your machine | Nothing: you see it run |
| **Recorded** | Replies saved earlier are measured here | That the recording is honest |
| **Published** | Numbers from a public table are recomputed here | That the table is honest |

In this release, rtk is executed. caveman is recorded and ponytail is published, and in both cases **the data comes from the project being measured**. Recomputing shows that the conclusions follow from the data. It cannot show that the data is right.

## Step 1: pin every input

**What.** Git inputs name a full 40-character commit. Downloads name a SHA-256. A branch or a tag is refused.

**Why.** Branches move, and tags can be moved. With a loose reference, a different result next month could mean a different tool, a different test file or a mistake, and nobody could tell which.

**Does not prove** that the pinned version is the best or the latest one. A result belongs to that version only.

## Step 2: choose items by a rule

**What.** Where a set of files is used, a rule picks them, not a person:

- `calibration`: every JSON file at the top of rtk's fixture folder with 1,500 to 60,000 characters and more than 20 lines.
- `rtk-test-output`: every pytest capture in the same folder that shows a failing test.
- `caveman-replies`, `ponytail-agentic`, `ponytail-controls`: every row the source published.

`rtk-commands` is the exception: its 20 commands were chosen by hand, to cover the families an agent uses most (history, differences, search, listings, reading, counting). They run on Flask, a project unrelated to any tool measured here.

**Why.** Picking examples by hand is the easiest way to reach the answer one hopes for.

**Does not prove** that the mix matches your day. If you mostly read files, rtk changes almost nothing; if you mostly run wide searches, it changes a lot. Read the table per item and weigh it by your own use.

## Step 3: use a control, not only the original

**What.** Besides the original ("no tool"), a case includes the cheapest thing that could do the same job, when the data has it. For caveman it is the instruction "Answer concisely." For ponytail it is one sentence.

**Why.** "Better than nothing" is a low bar. The useful question is whether the tool beats what you could type yourself in five seconds. caveman is 41.0% shorter than no instruction, and the two plain words already reach 37.4%.

**Does not prove** that the simple alternative keeps working in long sessions, where instructions tend to fade. That needs a different recording.

## Step 4: run in an empty environment

**What.** Each command gets a new empty home folder, a fixed language and time zone, a fixed "today" for git, and only the tools the case names.

**Why.** Personal settings leak into results. The ponytail project [describes this error in its own first run](https://github.com/DietrichGebert/ponytail/blob/c01848810e995f356b91dfcf5d1d24fa8c5dda67/benchmarks/results/2026-06-18-agentic.md): the skill was installed on the machine, so the "no skill" side was using it too.

**Why the fixed date.** `rtk git log` writes "1 year, 4 months ago". Three runs in a row agree on that, and a run next month would not. Since repetition cannot catch this kind of drift, the public check also runs every week.

**Does not protect** your computer from a malicious case. It isolates settings, not permissions.

## Step 5: refuse what cannot be trusted

The case stops, with no number at all, when:

| Situation | Why it would mislead |
|---|---|
| The tool fails where the original worked | An error message is short, so a crash looks like a saving |
| An output is empty | Nothing is the shortest text there is |
| Three runs are not identical | The number would depend on luck |
| The original has more than 30,000 characters | Agent hosts cut or store long output themselves, so the tool would get credit for a cut that happens anyway |
| The number of items is not the expected one | A pattern that silently skips rows changes the answer |

**The first rule comes from a real mistake.** While this benchmark was being built, `jq` failed to start in the empty environment. Its error message was counted as a 94% saving. The information check in step 6 showed 1 fact of 614, which exposed it. The refusal was added after that.

**The 30,000 limit also changed a conclusion.** With one 121,522-token difference in the set, rtk's total saving was 78%. No agent receives a text of that size in one piece. Without it, the total is 21%.

## Step 6: count what is still visible

**What.** For each executed item, a pattern extracts facts from the original: file names, line numbers, commit ids, test names, changed lines. The benchmark counts how many are still in the shorter text.

**Why.** Size alone rewards deletion. In the calibration, keeping only the first 400 characters "saves" 92.8% and hides 520 of 614 facts. A saving that hides information is labelled so in every table and drawn in orange.

**Does not prove** that a hidden fact mattered, or that it is lost forever. rtk prints a command that brings the full text back. It does mean the agent has to notice and ask, and that second read is not subtracted here.

**Not available for replies and code.** Judging whether a short explanation is as good as a long one needs a reader. Those cases say "not measured" instead of guessing.

## Step 7: compare in pairs, and doubt the result

**What.** Each item is compared with itself. Four numbers come out:

| Number | Why it is there |
|---|---|
| **Typical change** (geometric mean of the ratios) | Every item weighs the same, and halving and doubling cancel out |
| **Median change** | Shows what happens to the item in the middle. For rtk on commands it is -1.8% while the typical change is -23.4%: half of the commands barely change |
| **95% interval** | 10,000 resamples of the items, with a fixed seed, show how much the answer depends on which items were chosen |
| **Sign test** | Asks whether "better" happened more often than a coin would give. It ignores size, so one spectacular item cannot carry the result |

"Improves" needs the whole interval on the good side **and** a sign test below 0.05. Two tests with different weaknesses are harder to fool than one.

**Not proven is not the same as useless.** ponytail against one sentence is typically 25.3% shorter, with 8 tasks better and 4 worse. With 12 tasks, that could be chance.

**No correction for many comparisons.** The table has many rows. With enough rows, one can pass by luck, so treat a sign test just under 0.05 as weak.

## Step 8: subtract what the tool itself costs

**What.** A skill adds its own text to the conversation. The real hooks of each project run here, and the text they print is counted: caveman adds 1,226 tokens per session and 90 per message; ponytail adds 738 per session.

For caveman the benchmark then adds up a conversation, turn by turn, in units of one uncached input token:

- A token written by the model costs 5, stored for later 1.25, read again 0.1. These are ratios between prices, stated in the case file, so you can change them.
- A shorter reply saves once when written and again at each later turn that reads it.
- The skill's text costs once when stored and again at each later turn.

**Why.** A tool can shorten every reply and still lose. Against no instruction, caveman pays for itself at turn 2. Against "Answer concisely.", the 21.5 tokens saved per reply never cover the 90-token reminder.

**Does not prove** your bill changes by that amount. The arithmetic assumes one written reply per turn. In coding sessions most turns are tool calls with little prose, where caveman pays its reminder's re-reading cost and saves little.

## Step 9: recompute the published claims

**What.** When a project publishes a number and the data behind it, the case states the claim and the benchmark recomputes it. All ten claims in this release match: three from caveman and seven from ponytail.

**Why.** It checks two parties at once. If the numbers differ, either the project or this benchmark is wrong, and both are worth knowing.

## Step 10: calibrate the instrument

**What.** The `calibration` case measures tools whose answer is known before running.

| Tool | Expected | Measured |
|---|---|---|
| Copies the text | No change, everything visible | 0.0%, 614 of 614 |
| `jq -c`, which removes only spacing | Smaller, everything visible | -31.8%, 614 of 614 |
| Keeps the first 400 characters | Much smaller, most facts gone | -92.8%, 94 of 614 |

**Why.** A thermometer is tested in ice water before anyone trusts its reading. If this case is wrong, no other result counts.

## How tokens are counted

The main count uses `o200k_base`, a public tokenizer from OpenAI, and `cl100k_base` as a second opinion. Anthropic does not publish a tokenizer for current Claude models that runs offline, so **absolute counts are not Claude's**. Ratios depend much less on the choice: rtk's typical change on commands is -23.4% with one, -23.1% with the other and -22.2% in plain bytes. Each case page shows the three.
