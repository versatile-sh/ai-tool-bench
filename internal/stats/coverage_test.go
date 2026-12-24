//go:build simulation

package stats

import (
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write docs/INTERVALS.md again; read the difference before you commit it")

const coverageIntro = `# Which 95% interval keeps its promise

A 95% interval should contain the truth in 95 of 100 experiments. Here the truth is known, so the promise can be counted: 1,000 experiments per row are drawn from a bell curve, or from the changes really measured in one comparison of this benchmark. A row uses one change per independent item. The changes were taken once, on 2026-12-23, and are not renewed when a case grows, because the table needs realistic shapes and not the newest ones.

- **Plain redraw** draws the items again 1,000 times and keeps the middle 95% of the averages. This benchmark used it first.
- **t interval** is the textbook formula on the logarithms of the ratios.
- **Bootstrap-t** draws the items again and also measures how uncertain each draw is. This benchmark uses it.

`

const coverageOutro = `
No method reaches 95%% in every row. The bootstrap-t falls short the least: its lowest row is %s, against %s for the plain redraw and %s for the t interval, so it is the one in use. The price is an interval that is sometimes wider than needed (the rows near 98%%). Where a few items change enormously and most change little, the real uncertainty is still larger than any of these intervals shows. A verdict therefore also needs the coin test, which does not depend on the shape.

Each number is itself uncertain by about 1.4 points. A test recomputes this table and fails when it differs.
`

const limits = `
## How the bootstrap-t is computed

All steps work on one value per independent item: the logarithm of its ratio, or the mean of these logarithms for a family. With changes of -50%% and -20%%, the two values are ln 0.5 and ln 0.8.

1. The mean and its standard error are computed from the original values.
2. As many values as there are items are drawn at random, and the same value may be drawn more than once. The distance of the draw is its own mean minus the original mean, divided by the standard error **of the draw**.
3. **Up to 10 values, every possible draw is counted** and nothing is left to luck: with 10 values there are 10,000,000,000 draws, and only 92,378 of them differ when the order does not matter. Each different draw counts as often as it can happen. **Above 10 values**, the draw is repeated 10,000 times with a fixed seed. The code uses the PCG generator of Go with the seed 20261223 and draws from the values in rising order. Another generator moves the ends a little. In both cases the distances are sorted.
4. The low end is the original mean minus the distance at 97.5%% times the original standard error. The high end uses the distance at 2.5%%. That is the first distance, counted from the smallest, at which more than 2.5%% of the draws are reached. The distance at 97.5%% is the same, counted from the largest.
5. **Below 6 values no interval is published**, and ` + "`ci95_pct`" + ` is absent. When two of three values are almost equal, one draw divides by almost nothing, and the interval reaches numbers without meaning.

**A draw without spread.** With six items, one draw can hold the same item six times. Its values are then all equal, its standard error is zero, and nothing can be divided by it. Such a draw is not left out: the standard error of the original values takes its place. When all original values are equal, for example six items that all changed by -30%%, every distance is zero, and the interval is the single point -30%% to -30%%.

## Known limit: the interval can reach zero although every item improved

Six invented items changed by %s. All six improved, and the coin test gives %.4f. The interval is still %s to %s, so the verdict is "%s".

The reason is a draw that holds only the values near -39%%. They lie so close together that the draw looks very certain, although its mean is far from the original one. Dividing by its tiny standard error gives a huge distance. When more than 2.5%% of the draws are like this, they push one end of the interval far out.

It is rare. In 2,000 random trials with 6 items, each down by 26 to 40%%, it happened %d times. In 2,000 trials with 8 items it happened %d times.

It can only make a verdict more careful. "Improves" and "worsens" both need the whole interval on one side of zero, so an interval that is too wide can take a proof away and never add one: it cannot turn anything into a saving. It works in both directions, though. A real increase can also be shown as "not proven", so read "not proven" as "we do not know" and not as "it costs nothing".
`

const falseIntro = `
## How often the rule finds something that is not there

Here nothing changed on average: every shape is moved so that the mean of its logarithms is zero. Each cell counts how often in 100 trials the verdict was still "improves" or "worsens". A careful rule stays at or below 2.5 on each side. Each cell comes from 2,000 trials and is uncertain by about 0.7 points.

| Shape of the changes | Items | Sign test (in use): improves | worsens | Random signs: improves | worsens |
|---|---|---|---|---|---|
`

const falseOutro = `
**The sign test stays the deciding test.** On 2026-12-23 random signs were tried as its replacement. The condition was written down first: at most 2.5 false answers in 100 on each side, for every shape, from 6 to 40 values. Random signs break it in %d of the %d rows above, with up to %.1f in 100.

**The rule in use breaks the same condition,** in %d of the %d rows, with up to %.1f in 100. In the shapes measured here a false "improves" stays at or below %.1f in 100, and a false "worsens" reaches %.1f. The reason is the shape: when a few items save very much and most cost a little, the average says "no change", while most items really are worse, and a small sample often misses the few that save.

**The mistake can also go the other way.** The invented lopsided shape is the mirror image: a few items get much worse, and most a little better. There the rule says "improves" falsely in up to 5.5 of 100 trials with 6 items, and in about 3 with 15 or 40. So read every verdict next to the median, the number of better and worse items, and the worst item. A verdict says what happens to most items, and it can be wrong for the sum.
`

const limitTrials = 2_000

func knownLimit(six, eight int) string {
	shown := make([]string, len(allBetter))
	for i, change := range allBetter {
		shown[i] = fmt.Sprintf("%.0f%%", change)
	}
	got := Compare(changed(allBetter), "lower", false)
	return fmt.Sprintf(limits, strings.Join(shown, ", "), got.SignTestP,
		fmt.Sprintf("%+.1f%%", got.CI95Pct[0]), fmt.Sprintf("%+.1f%%", got.CI95Pct[1]), got.Verdict,
		six, eight)
}

func reachesZero(items int) int {
	rng, logs, reached := rand.New(rand.NewPCG(uint64(items), 9)), make([]float64, items), 0
	for range limitTrials {
		for i := range logs {
			logs[i] = math.Log(0.60 + 0.14*rng.Float64())
		}
		if _, high := interval(logs, seed, resamples); high >= 1 {
			reached++
		}
	}
	return reached
}

type shape struct {
	Name, Case string
	Logs       []float64
}

func TestTheIntervalComparisonIsUpToDate(t *testing.T) {
	var measured []shape
	readData(t, "shapes.json", &measured)
	rows, rates := make([]string, 5+len(measured)), make([][3]float64, 5+len(measured))
	var six, eight int
	wrong, errors := make([]string, 4*(3+len(measured))), make([][4]float64, 4*(3+len(measured)))
	t.Run("rows", func(t *testing.T) {
		for items, reached := range map[int]*int{6: &six, 8: &eight} {
			t.Run(fmt.Sprintf("limit %d", items), func(t *testing.T) {
				t.Parallel()
				*reached = reachesZero(items)
			})
		}
		for i, s := range withoutAChange(measured) {
			for j, items := range []int{6, 8, 15, 40} {
				t.Run(fmt.Sprintf("false %s %d", s.name, items), func(t *testing.T) {
					t.Parallel()
					wrong[4*i+j], errors[4*i+j] = falseAnswers(s, items)
				})
			}
		}
		for i, items := range []int{6, 10, 12, 20, 39} {
			t.Run(fmt.Sprintf("bell %d", items), func(t *testing.T) {
				t.Parallel()
				rows[i], rates[i] = coverage(t, "bell curve", items, 0, func(r *rand.Rand) float64 { return 0.35 * r.NormFloat64() })
			})
		}
		for i, s := range measured {
			t.Run(s.Name, func(t *testing.T) {
				t.Parallel()
				rows[5+i], rates[5+i] = coverage(t, s.Case+": "+s.Name, len(s.Logs), mean(s.Logs), func(r *rand.Rand) float64 { return s.Logs[r.IntN(len(s.Logs))] })
			})
		}
	})
	lowest := [3]float64{100, 100, 100}
	for _, r := range rates {
		for i := range lowest {
			lowest[i] = min(lowest[i], r[i])
		}
	}
	if lowest[2] <= max(lowest[0], lowest[1]) {
		t.Errorf("the method in use has the lowest row: %v", lowest)
	}
	percent := func(v float64) string { return fmt.Sprintf("%.1f%%", v) }
	got := coverageIntro + "| Shape of the changes | Items | Plain redraw | t interval | Bootstrap-t |\n|---|---|---|---|---|\n" + strings.Join(rows, "") +
		fmt.Sprintf(coverageOutro, percent(lowest[2]), percent(lowest[0]), percent(lowest[1])) + knownLimit(six, eight) + falseIntro + strings.Join(wrong, "") + lessons(errors)
	const file = "../../docs/INTERVALS.md"
	if *update {
		if err := os.WriteFile(file, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil || string(want) != got {
		t.Fatalf("docs/INTERVALS.md is not the table this code gives (%v):\n%s", err, strings.Join(rows, ""))
	}
}

func lessons(errors [][4]float64) string {
	const allowed, invented = 2.5, 4 * 3
	var broken [2]int
	var worst [2]float64
	var measured [2]float64
	for i, row := range errors {
		for test := range 2 {
			largest := max(row[2*test], row[2*test+1])
			worst[test] = max(worst[test], largest)
			if largest > allowed {
				broken[test]++
			}
		}
		if i >= invented {
			measured[0], measured[1] = max(measured[0], row[0]), max(measured[1], row[1])
		}
	}
	return fmt.Sprintf(falseOutro, broken[1], len(errors), worst[1], broken[0], len(errors), worst[0], measured[0], measured[1])
}

func coverage(t *testing.T, name string, items int, truth float64, draw func(*rand.Rand) float64) (string, [3]float64) {
	t.Helper()
	const trials, draws = 1_000, 1_000
	rng, logs := rand.New(rand.NewPCG(uint64(items), 4)), make([]float64, items)
	var held [3]int
	for trial := range uint64(trials) {
		for i := range logs {
			logs[i] = draw(rng)
		}
		for i, method := range []func([]float64, uint64, int) (float64, float64){plainRedraw, tInterval, bootstrapT} {
			if low, high := method(logs, trial, draws); low <= truth+1e-12 && truth-1e-12 <= high {
				held[i]++
			}
		}
	}
	var rates [3]float64
	for i, n := range held {
		rates[i] = 100 * float64(n) / trials
	}
	if name == "bell curve" && rates[2] < 93 {
		t.Errorf("%d items: the bootstrap-t holds the truth in only %.1f%%", items, rates[2])
	}
	return fmt.Sprintf("| %s | %d | %.1f%% | %.1f%% | %.1f%% |\n", name, items, rates[0], rates[1], rates[2]), rates
}

type source struct {
	name string
	draw func(*rand.Rand) float64
}

func withoutAChange(measured []shape) []source {
	sources := []source{
		{"bell curve", func(r *rand.Rand) float64 { return 0.35 * r.NormFloat64() }},
		{"lopsided, invented", func(r *rand.Rand) float64 { return 0.35 * (r.ExpFloat64() - 1) }},
		{"wild, invented", func(r *rand.Rand) float64 { return 0.3 * r.NormFloat64() / math.Max(0.05, r.Float64()) }},
	}
	for _, s := range measured {
		center := mean(s.Logs)
		sources = append(sources, source{s.Case + ": " + s.Name, func(r *rand.Rand) float64 { return s.Logs[r.IntN(len(s.Logs))] - center }})
	}
	return sources
}

func falseAnswers(s source, items int) (string, [4]float64) {
	const trials = 2_000
	rng, logs := rand.New(rand.NewPCG(uint64(items), 77)), make([]float64, items)
	var sign, flip [2]int
	for range trials {
		for i := range logs {
			logs[i] = s.draw(rng)
		}
		if center, spread := meanAndError(logs); math.Abs(center) < 1.2*spread {
			continue
		}
		bySigns, _ := flipTest(logs)
		less, more := 0, 0
		for _, v := range logs {
			if v < 0 {
				less++
			} else if v > 0 {
				more++
			}
		}
		if bySigns >= significant && SignTest(less, more) >= significant {
			continue
		}
		d := decide(logs, "lower", seed, stressResamples)
		side := 0
		if d.low > 1 {
			side = 1
		} else if d.high >= 1 {
			continue
		}
		if d.verdict != notProven {
			sign[side]++
		}
		if bySigns < significant {
			flip[side]++
		}
	}
	share := func(n int) float64 { return 100 * float64(n) / trials }
	out := [4]float64{share(sign[0]), share(sign[1]), share(flip[0]), share(flip[1])}
	return fmt.Sprintf("| %s | %d | %.1f | %.1f | %.1f | %.1f |\n", s.name, items, out[0], out[1], out[2], out[3]), out
}

func plainRedraw(logs []float64, seed uint64, resamples int) (low, high float64) {
	rng, means := repeatable(seed), make([]float64, resamples)
	for i := range means {
		var sum float64
		for range logs {
			sum += logs[rng.IntN(len(logs))]
		}
		means[i] = sum / float64(len(logs))
	}
	slices.Sort(means)
	return means[resamples/40], means[resamples-1-resamples/40]
}

func tInterval(logs []float64, _ uint64, _ int) (low, high float64) {
	reach := StudentT(0.975, float64(len(logs)-1))
	center, spread := meanAndError(logs)
	return center - reach*spread, center + reach*spread
}
