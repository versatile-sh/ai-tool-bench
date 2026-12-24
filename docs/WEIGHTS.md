# Quality, price and time in one number

The weights were fixed on 2026-12-23 and the form below on 2026-12-24, both before the first session of the recording was made. It applies to whole jobs only, and only to one tool against the agent alone. It never puts tools in order and never joins several tests.

## The rule

1. **Quality first.** When quality is proven to be worse, there is no number, only the words "loses quality". No saving makes up for it.
2. **All parts or nothing.** When quality, price or time is missing, for the whole test or for one job, there is no number, and the page names the part. The weight of a missing part never moves to the others.
3. **One value per library.** Jobs in the same library resemble each other, so they count once. Below zero is good.
   - Quality: `q = ln(right share of the agent alone / right share with the tool)`. It says how many more attempts one right result needs. A share is `(right runs + 0.5) / (runs + 1)` over all runs in the library, so that it is never zero. The runs are judged by the first yes-or-no check of the case, and a run without an answer is left out.
   - Price and time: `p` and `t` are the means of `ln(with the tool / alone)` over the jobs of the library. The price is `cost` or `cost in dollars`, and the time `latency in ms` or `total time in ms`. For a job with several runs it is the median of each side, as in every typical change.
   - A library is the `family` of a job. A job without one is a library of its own.
   - Together: `0.5 * q + 0.3 * p + 0.2 * t`.
4. **The number** is the mean over the libraries, shown as `100 * (e^mean - 1)` percent. Its interval is the [bootstrap-t](INTERVALS.md) that all main numbers use. Below 6 libraries there is no interval.

The three parts always stand beside the number. The published field is `weighted` of a comparison. It exists only on the board "Whole jobs", where a side with the role `candidate` is compared with the baseline.

| Field | Meaning |
|---|---|
| `independent` | The number of libraries, and 0 when there is no number |
| `attempts_pct`, `price_pct`, `time_pct` | `100 * (e^mean - 1)` over the libraries, for `q`, `p` and `t` |
| `change_pct`, `ci95_pct` | The number and its interval |
| `withheld` | Why there is no number. Then all fields above except `independent` are absent |

Percentages have one decimal, and nothing is rounded before. `withheld` is the first of these that is true: `loses quality`, when any quality check is "worse"; `a part is missing: quality`, `price` or `time`, when the test has no such metric; and then, in the order of the jobs, `a part is missing: quality of <job>` when a side has no judged run, or `a part is missing: price or time of <job>` when a value is absent or not above zero. A broken promise is no quality check here.

**Why quality is half.** A wrong result costs at least one more attempt, so quality may never weigh less than the bill. The exact sizes 50, 30 and 20 are our judgement and not a measurement.

## Example

Invented numbers, nine runs per side and library:

| Library | Right alone | Right with the tool | Price | Time | Together |
|---|---:|---:|---:|---:|---:|
| A | 9 | 9 | -20% | -10% | -8.4% |
| B | 9 | 8 | -30% | 0% | -5.0% |
| C | 8 | 9 | -10% | +10% | -6.6% |
| D | 9 | 9 | -40% | -20% | -18.0% |
| E | 7 | 7 | +10% | +20% | +6.7% |
| F | 9 | 7 | -20% | 0% | +5.3% |

For library F, `q = ln(0.95 / 0.75) = 0.236`, `p = ln(0.8) = -0.223` and `t = 0`. Together that is `0.118 - 0.067 = 0.051`, or +5.3%: two lost results weigh more than a fifth of the price.

Over the six libraries, one right result needs 4.0% more attempts, the price is 19.8% lower and the time 0.8% shorter. **Together: -4.7%, from -14.3% to +6.2%.** The interval contains zero, so nothing is proven.

## What the number does not say

- It is not your bill. If you care only about the price, read the price.
- It is not a verdict. The verdicts come from the single parts, and this number changes none of them.
- Another choice of weights gives another number, and somebody else may have good reasons for it.
- A quality that is not proven to be held stays unproven. The number does not repair that.
