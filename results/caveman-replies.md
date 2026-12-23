# caveman reply styles on ten developer questions

**Question.** How much shorter are replies with each caveman style, compared with no instruction and compared with two plain words: 'Answer concisely.'?

**Limits.** Ten questions, one recorded reply each, chosen and recorded by the caveman project with claude-opus-5-5 on 2026-10-02 using the 3.1.0 skill text. Length only: it does not judge whether the short reply is as good. Questions and answers, not coding sessions.

**Evidence.** Recorded. The meaning of each kind is in [the method](../docs/METHOD.md#three-kinds-of-evidence).

## Comparisons

| Comparison | Metric | Total before | Total after | Total change | Median change | Typical change | 95% interval | Better / worse / equal | Sign test p | Pairs dropped | Verdict |
|---|---|---|---|---|---|---|---|---|---|---|---|
| answer-concisely vs no-instruction | tokens | 6983 | 4334 | -37.9% | -38.7% | -37.4% | -43.2% to -31.2% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| answer-concisely vs no-instruction | tokens_cl100k | 6991 | 4356 | -37.7% | -38.4% | -37.1% | -42.9% to -30.9% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| answer-concisely vs no-instruction | bytes | 29161 | 18292 | -37.3% | -38.0% | -36.3% | -42.2% to -29.9% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| caveman vs no-instruction | tokens | 6983 | 4119 | -41.0% | -38.3% | -41.0% | -46.5% to -35.2% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| caveman vs no-instruction | tokens_cl100k | 6991 | 4120 | -41.1% | -38.5% | -41.0% | -46.4% to -35.2% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| caveman vs no-instruction | bytes | 29161 | 17087 | -41.4% | -39.5% | -41.4% | -46.4% to -36.0% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| caveman vs answer-concisely | tokens | 4334 | 4119 | -5.0% | -2.9% | -5.7% | -12.5% to +1.7% | 5 / 5 / 0 | 1.0000 | 0 | not proven |
| caveman vs answer-concisely | tokens_cl100k | 4356 | 4120 | -5.4% | -4.2% | -6.2% | -13.0% to +1.2% | 5 / 5 / 0 | 1.0000 | 0 | not proven |
| caveman vs answer-concisely | bytes | 18292 | 17087 | -6.6% | -6.2% | -8.1% | -15.0% to -0.6% | 7 / 3 / 0 | 0.3438 | 0 | not proven |
| ultracave vs answer-concisely | tokens | 4334 | 2693 | -37.9% | -34.7% | -38.8% | -45.4% to -32.7% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| ultracave vs answer-concisely | tokens_cl100k | 4356 | 2679 | -38.5% | -36.0% | -39.6% | -46.0% to -33.6% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| ultracave vs answer-concisely | bytes | 18292 | 10862 | -40.6% | -38.7% | -41.8% | -48.5% to -35.2% | 10 / 0 / 0 | 0.0020 | 0 | improves |
| megacave vs answer-concisely | tokens | 4334 | 3683 | -15.0% | -9.1% | -15.4% | -24.5% to -5.9% | 9 / 1 / 0 | 0.0215 | 0 | improves |
| megacave vs answer-concisely | tokens_cl100k | 4356 | 4494 | +3.2% | +11.3% | +3.4% | -8.8% to +15.6% | 3 / 7 / 0 | 0.3438 | 0 | not proven |
| megacave vs answer-concisely | bytes | 18292 | 11198 | -38.8% | -38.6% | -39.3% | -45.3% to -32.2% | 10 / 0 / 0 | 0.0020 | 0 | improves |

## Published claims, recomputed

| Claim | Published | Recomputed | Matches | Published in |
|---|---|---|---|---|
| caveman vs answer-concisely, tokens, median_change_pct | -3 | -2.9 | yes | caveman docs/HONEST-NUMBERS.md |
| ultracave vs answer-concisely, tokens, median_change_pct | -35 | -34.7 | yes | caveman docs/HONEST-NUMBERS.md |
| megacave vs answer-concisely, tokens, median_change_pct | -9 | -9.1 | yes | caveman docs/HONEST-NUMBERS.md |

## Text the tool adds

| What | Added once per | Tokens |
|---|---|---|
| rules added when a session starts | session | 1226 |
| reminder added to every message | turn | 90 |

## Net effect over a conversation

Unit: the price of one uncached input token. Positive is a gain. This is arithmetic on the measured sizes, with one text reply per turn; [how it is computed](../docs/METHOD.md#step-8-subtract-what-the-tool-itself-costs).

| Comparison | Saved per reply | 1 turn | 10 turns | 50 turns | 200 turns | Pays for itself at |
|---|---|---|---|---|---|---|
| caveman vs no-instruction | 286.4 tokens | -213 | +14,407 | +98,633 | +694,349 | turn 2 |
| caveman vs answer-concisely | 21.5 tokens | -1,538 | -2,772 | -14,970 | -158,325 | never, up to 2,000 turns |

## Every item, in tokens

| Item | no-instruction | answer-concisely | caveman | ultracave | megacave |
|---|---|---|---|---|---|
| `Why does my React component re-render every time the parent updates?` | 668 | 402 | 412 | 284 | 294 |
| `Explain database connection pooling.` | 1153 | 619 | 715 | 435 | 570 |
| `What's the difference between TCP and UDP?` | 413 | 310 | 255 | 129 | 263 |
| `How do I fix a memory leak in a long-running Node.js process?` | 1026 | 703 | 565 | 355 | 429 |
| `What does the SQL EXPLAIN command tell me?` | 674 | 416 | 353 | 267 | 465 |
| `How does a hash table handle collisions?` | 696 | 424 | 439 | 311 | 397 |
| `Why am I getting CORS errors in my browser console?` | 630 | 509 | 467 | 306 | 480 |
| `What's the point of using a debouncer on a search input?` | 382 | 270 | 279 | 148 | 242 |
| `How does git rebase differ from git merge?` | 630 | 333 | 274 | 221 | 217 |
| `When should I use a queue vs a topic in messaging systems?` | 711 | 348 | 360 | 237 | 326 |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| caveman | https://github.com/JuliusBrussee/caveman | `95227c7c981aa64e97c2398cb3d704e2612fe4b7` |
