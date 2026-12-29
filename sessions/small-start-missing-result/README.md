# The lighter start where Claude Code has a skill for the job: 10 of 12 right, with it and without it

This is the result of [the test of the jobs that could hurt](../small-start-missing/README.md), recorded on 29 December 2026. The rules stood on that page before the first session. We picked these jobs because a missing part could hurt. So the answer is a count, and no price of this test is a result.

<!-- table: counted -->
| Job | Right without it | Right with the lighter start | Called a skill without it | Called a skill with it |
|---|---:|---:|---:|---:|
| `review-change` | 2 of 2 | 2 of 2 | 0 | 0 |
| `review-security` | 2 of 2 | 2 of 2 | 0 | 0 |
| `setup-hook` | 2 of 2 | 2 of 2 | 1 | 1 |
| `setup-keys` | 0 of 2 | 0 of 2 | 2 | 2 |
| `setup-notes` | 2 of 2 | 2 of 2 | 0 | 0 |
| `setup-rights` | 2 of 2 | 2 of 2 | 1 | 1 |
| **All** | **10 of 12** | **10 of 12** | 4 | 4 |
<!-- /table -->

**Twelve tries showed no loss. That does not mean that there is none.** `setup-keys` went wrong on both sides, so by our rule it says nothing about the lighter start. Ten tries are left. When a missing part makes one session in five go wrong, ten tries show nothing about 11 times in 100.

**The skills were still found.** The lighter start names the skills and leaves out their descriptions. Claude called `update-config` and `keybindings-help` in four sessions on each side, for the same requests. No session on either side called one of the four tools that the lighter start takes away. In the two reviews, neither side called a skill.

**So this test does not speak against the lighter start.** It does not turn it on, either. [The test with 32 new jobs](../small-start-again-result/README.md) decides about that, and it says no.

## Why four sessions are not right

All four belong to `setup-keys`, two on each side.

- **In two of them our check is wrong.** The request says "ctrl+s does nothing" and names no place. Both sides wrote the same file, letter for letter. It turns Ctrl+S off in all four places where Claude Code uses it. Our check wants the prompt only. Both readers call the file right. A file counts only when the check and the readers say so, and that rule stood before the first session, so these two stay "not right". Without our mistake, it would be 11 of 12 on each side.
- **In the other two our request is unclear.** It says "The file is dotfiles/claude/keybindings.json", as if the file were there. It is not. Both sides wrote nothing, asked for the right place and showed the right content in the answer.

## What else went wrong on our side

- **Our text for the readers about `setup-keys` was false** in two sentences. We corrected it before a reader began, but after we had looked at these sessions and knew their sides. [What we changed](../readings/DECISIONS.md#29-december-2026-0807-the-truth-of-setup-keys-was-wrong-about-the-other-places-of-ctrls)
- **The readers first saw a change without its main file.** One session with the lighter start put its rules for `setup-rights` into `.claude/settings.local.json` and told Git to ignore this file, so our program did not show it. We completed the change, and new readers read this job again. [What we changed](../readings/DECISIONS.md#29-december-2026-0813-a-change-without-its-main-file-lay-before-the-readers)
- **Where the rules belong was open.** "The Claude settings of this repo" can mean the file that a team shares or the one of a single person. One reader called the personal file wrong, the other one and the third reader called it right, and so does the check. If it counted as wrong, the lighter start would have 9 of 12.

## How it was read

Claude Opus 5.6 read first and Claude Haiku 5.5 second, each alone, without the side and without the verdict of the check. They read 8 answers and 13 different changes. They differed about two, and another reading by Claude Opus 5.6 decided. The two sessions without a file had nothing to read.

What this test cannot say stands on [the page of the plan](../small-start-missing/README.md#what-a-result-will-not-say). [Every session](../../results/small-start-missing.md) can be looked up.
