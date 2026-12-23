# What the results mean

First release, measured on 2026-12-23. Each section ends with what the data cannot tell.

## The percentages cannot be compared with each other

| Tool | What it makes smaller | What the case measures |
|---|---|---|
| rtk | Command output the model reads | Tokens of one output |
| caveman | Replies the model writes to a person | Tokens of one reply |
| ponytail | Code the model writes | Lines of the change; cost of the session |

A 50% cut in code and a 23% cut in command output are answers to different questions. To know which matters more to you, first find out where your tokens go.

None of them is a cut in the total bill either. A tool only touches its own slice. Shortening a slice that is 5% of the cost by 40% changes the bill by 2%.

The one whole-session number here is ponytail's cost: 25.9% lower than no skill, on 38 tasks run by its authors.

## rtk 1.4.0

[Every item](../results/rtk-commands.md) · [Test reports](../results/rtk-test-output.md)

- **The effect is concentrated.** 10 of 20 commands got shorter. Reading files, short searches and statistics came out the same size.
- **Shorter came in two forms.** `git log` went from 1,466 to 559 tokens by writing one line per commit: all 20 ids stay, with title, author and age, while the exact date and the e-mail address go. `grep` for `import` went from 6,522 to 3,462 tokens by showing 200 of 371 matches: that is a cut.
- **Five listings hide entries:** three wide `grep` searches, the recursive `ls` and the `find`. Overall, 1,832 of 2,188 facts stayed visible. rtk says how many were left out and prints the command that recovers them.
- **Failing test reports are its best case:** typically 48.8% shorter, with all 33 failing test names present.
- **Exit codes were preserved** in all 20 commands, so scripts that depend on them keep working.

**Cannot tell:** how often an agent asks for the hidden part, or works with the incomplete list without noticing.

## caveman

[Every item](../results/caveman-replies.md)

- **It works against no instruction:** 41.0% shorter, in all 10 questions.
- **Two words do almost the same:** "Answer concisely." gives 37.4%. Head to head, caveman was shorter in 5 questions and longer in 5.
- **The stronger styles do beat the control:** ultracave by 38.8%. megacave by 15.4% only, although its replies have 63% fewer characters than the control: it answers in Classical Chinese, which takes more tokens per character.
- **The skill's own text matters.** It adds 1,226 tokens per session and 90 per message.

**Cannot tell:** whether replies stay as clear, what the current skill text does (the recording used version 3.1.0), or what happens in coding sessions, where prose is a small part of the output.

## ponytail

[39 tasks](../results/ponytail-agentic.md) · [Against one sentence](../results/ponytail-controls.md)

- **The published numbers hold.** Lines, cost and win counts recomputed from the per-task table match all seven claims.
- **Version 5:** 52.6% fewer lines and 25.9% lower cost than no skill; cheaper in 30 of 38 tasks.
- **Version 4 cost less on average, not reliably:** 16.4% lower, but 13 of 38 tasks got more expensive. By the rule of this benchmark that is not proven.
- **The gain depends on the task.** The date picker went from 335 lines to 10. Small fixes barely changed, because there was nothing to cut.
- **Against one sentence, ahead but not proven.** 25.3% fewer lines, 8 tasks better and 4 worse, on an older run with a smaller model.

**Cannot tell:** whether the same happens on your code. The authors ran the sessions. They report that hidden checks passed equally with and without the skill (87 and 86 of 90); this benchmark did not rerun them.

## What would settle the open questions

A paid run on real tasks: same task, with and without each tool, several repetitions, total cost and passing tests as the measures. `aibench record` exists to save such runs so that others can check them without paying again.
