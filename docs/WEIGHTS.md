# Quality, price and time in one number

One number joins quality, price and time of whole jobs: 50 parts quality, 30 parts price, 20 parts time. We chose these weights, and another choice gives another number. It compares one tool with the agent alone, never one tool with another, and it changes no verdict.

**When was this fixed?** The weights and the form below on 24 December at 00:00, and which time counts at 00:24 ([the list of changes](CHANGES.md#the-rules-for-whole-jobs)). An earlier recording ran at that time. [It was stopped](CHANGES.md#recordings-and-jobs-that-count-for-nothing), and nobody had read a time of any side. The first session of a published recording began more than four hours later, at 04:52. The recorder writes the hour of Greenwich, which is three hours ahead of ours:

```sh
jq -r '.starts[].since' cases/*/recording.json | sort | head -1
```

```text
2026-12-24T07:52:50Z
```

One thing is younger. At 07:12 [the average of the runs](EXACT-RULES.md#the-number-of-a-job) took the place of the middle run, here and in every table. We knew then [how the two recordings of esbuild had ended](CHANGES.md#after-the-first-results). They have no number of this kind.

## The rule

1. **Quality first.** When quality is proven to be worse, there is no number, only the words "loses quality". No saving makes up for it.
2. **All parts or nothing.** When quality, price or time is missing, for the whole test or for one job, there is no number, and the page names the part. The weight of a missing part never moves to the others.
3. **One value per library.** Jobs in the same library resemble each other, so they count once. Below zero is good.
   - Quality: `q = ln(right share of the agent alone / right share with the tool)`. It says how many more attempts one right result needs. A share is `(right runs + 0.5) / (runs + 1)` over all runs in the library, so that it is never zero. The runs are judged by the first yes-or-no check of the case, and a run without an answer is left out.
   - Price and time: `p` and `t` are the means of `ln(with the tool / alone)` over the jobs of the library. The price is `cost` or `cost in dollars`, and the time is `time waiting for the model in ms`. In a recording in pairs, the number of a job is [the average of the runs that every side has](EXACT-RULES.md#the-number-of-a-job), as everywhere on its page. In another source with several runs of a job, it is their median.
   - A library is the `family` of a job. A job without one is a library of its own.
   - Together: `0.5 * q + 0.3 * p + 0.2 * t` ([`Together`](../internal/weigh/weigh.go), test [`TestEachPartCountsAsMuchAsItsWeight`](../internal/weigh/weigh_test.go)).
4. **The time is the time spent waiting for the model**, as the agent reports it at the end of a session. Requests at the same time are added up. It is not the total time.
5. **The number** is the mean over the libraries, shown as `100 * (e^mean - 1)` percent. Its interval is the [bootstrap-t](INTERVALS.md) that all main numbers use. Below 6 libraries there is no interval.

The three parts always stand beside the number. The published field is `weighted` of a comparison. It exists only on the board "Whole jobs", where a side with the role `candidate` is compared with the baseline.

| Field | Meaning |
|---|---|
| `independent` | The number of libraries, and 0 when there is no number |
| `attempts_pct`, `price_pct`, `time_pct` | `100 * (e^mean - 1)` over the libraries, for `q`, `p` and `t` |
| `change_pct`, `ci95_pct` | The number and its interval |
| `withheld` | Why there is no number. Then all fields above except `independent` are absent |

Percentages have one decimal, and nothing is rounded before. `withheld` is the first of these that is true: `loses quality`, when any quality check is "worse"; `a part is missing: quality`, `price` or `time`, when the test has no such metric; and then, in the order of the jobs, `a part is missing: quality of <job>` when a side has no judged run, or `a part is missing: price or time of <job>` when a value is absent or not above zero. A broken promise is no quality check here.

**Why the time with the model and not the whole time.** The first form of this rule took the whole time. That time also holds the commands of the agent, and [a busy computer makes them slower](TIME.md#why-a-busy-computer-spoils-a-time). While the model works, the agent mostly waits and needs almost no processor. So other programs on our computer should change this time less. A clock on this computer still measures it, so the times of a round are left out on all sides when a session had to wait too long.

What it leaves out is the time in tools. A tool that makes commands slower or faster does not show it here. Read "time in tools" on the page of the test for that.

**Why quality is half.** A wrong result costs at least one more attempt, so we chose that quality never weighs less than the bill. No measurement stands behind the sizes 50, 30 and 20.

## A real example

Graphify against the agent alone, over [15](../results/graphify-sessions.json "comparisons[arm=graphify,against=no-tool].weighted.independent") code bases:

| Part | Change | Weight |
|---|---|---|
| Attempts for one right result | [-3.3%](../results/graphify-sessions.json "comparisons[arm=graphify,against=no-tool].weighted.attempts_pct") | 50 |
| Price | [-13.8%](../results/graphify-sessions.json "comparisons[arm=graphify,against=no-tool].weighted.price_pct") | 30 |
| Time with the model | [-25.4%](../results/graphify-sessions.json "comparisons[arm=graphify,against=no-tool].weighted.time_pct") | 20 |
| **Together** | [-11.3%](../results/graphify-sessions.json "comparisons[arm=graphify,against=no-tool].weighted.change_pct"), from [-17.3%](../results/graphify-sessions.json "comparisons[arm=graphify,against=no-tool].weighted.ci95_pct[0]") to [-6.3%](../results/graphify-sessions.json "comparisons[arm=graphify,against=no-tool].weighted.ci95_pct[1]") | |

The three parts give the number back:

```calc
0.5 * ln(1 - 3.3%) + 0.3 * ln(1 - 13.8%) + 0.2 * ln(1 - 25.4%) = -0.1199
e^(-0.1199) - 1 = -11.3%
```

The time makes up almost half of it, with the smallest weight. And the price stands on the page as [-13.7%](../results/graphify-sessions.json "comparisons[arm=graphify,against=no-tool].metrics.cost in dollars.geomean_change_pct"), because a recording compares its prices [on another scale](EXACT-RULES.md#the-change-of-a-job).

## An invented example to compute by hand

Nine runs per side and library:

| Library | Right alone | Right with the tool | Price | Time | Together |
|---|---:|---:|---:|---:|---:|
| A | 9 | 9 | -20% | -10% | -8.4% |
| B | 9 | 8 | -30% | 0% | -5.0% |
| C | 8 | 9 | -10% | +10% | -6.6% |
| D | 9 | 9 | -40% | -20% | -18.0% |
| E | 7 | 7 | +10% | +20% | +6.7% |
| F | 9 | 7 | -20% | 0% | +5.3% |

For library F, the shares of right runs are (9 + 0.5) / 10 and (7 + 0.5) / 10. Two lost results weigh more there than a fifth of the price:

```calc
ln(0.95 / 0.75) = 0.236
ln(1 - 20%) = -0.223
0.5 * 0.236 + 0.3 * -0.223 + 0.2 * 0 = 0.051
e^0.051 - 1 = 5.2%
```

The table says +5.3%, because nothing is rounded on the way there. Over the six libraries, one right result needs 4.0% more attempts, the price is 19.8% lower and the time 0.8% shorter. **Together: -4.7%, from -14.3% to +6.2%.** The range contains zero, so this number says nothing about a direction ([`TestTheExampleOfTheDocument`](../internal/weigh/weigh_test.go)).

## What the number does not say

- It is not your bill. If you care only about the price, read the price.
- It is not a verdict. The verdicts come from the single parts, and this number changes none of them.
- Another choice of weights gives another number, and somebody else may have good reasons for it.
- A quality that is not proven to be held stays unproven. The number does not repair that.
