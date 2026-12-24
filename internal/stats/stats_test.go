package stats

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const intervalTolerance = 0.05

type rawPair [2]*float64

func readData(t *testing.T, file string, into any) {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
}

func pairsOf(raw []rawPair) []Pair {
	pairs := make([]Pair, len(raw))
	for i, p := range raw {
		pairs[i] = Pair{Reference: p[0], Candidate: p[1]}
	}
	return pairs
}

func pairsFrom(values ...float64) []Pair {
	pairs := make([]Pair, 0, len(values)/2)
	for i := 0; i+1 < len(values); i += 2 {
		pairs = append(pairs, Pair{Reference: &values[i], Candidate: &values[i+1]})
	}
	return pairs
}

func repeated(times int, reference, candidate float64) []Pair {
	pairs := make([]Pair, times)
	for i := range pairs {
		pairs[i] = Pair{Reference: &reference, Candidate: &candidate}
	}
	return pairs
}

func randomPairs(seed uint64, items int, shift float64) []Pair {
	rng := rand.New(rand.NewPCG(seed, 1))
	pairs := make([]Pair, items)
	for i := range pairs {
		before := math.Exp(6 + rng.NormFloat64())
		after := before * math.Exp(shift+0.3*rng.NormFloat64())
		pairs[i] = Pair{Reference: &before, Candidate: &after}
	}
	return pairs
}

func near(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

func sameInterval(got, want [2]float64) bool {
	tolerance := intervalTolerance*(want[1]-want[0]) + 0.101
	return near(got[0], want[0], tolerance) && near(got[1], want[1], tolerance)
}

func TestCompareMatchesThePythonVersion(t *testing.T) {
	var data struct {
		Comparisons []struct {
			Name, Better string
			Pairs        []rawPair
			Want         result.Paired
		}
	}
	readData(t, "python.json", &data)
	if len(data.Comparisons) < 79 {
		t.Fatalf("only %d comparisons", len(data.Comparisons))
	}
	for _, c := range data.Comparisons {
		t.Run(c.Name, func(t *testing.T) {
			got := Compare(pairsOf(c.Pairs), c.Better, 0, true)
			if got.N != c.Want.N || got.Dropped != c.Want.Dropped {
				t.Fatalf("got %d and %d dropped want %d and %d", got.N, got.Dropped, c.Want.N, c.Want.Dropped)
			}
			if c.Want.Effect == nil {
				if got.Effect != nil || got.Stress != nil || got.Verdict != noData {
					t.Fatal("no usable pair gave an effect")
				}
				return
			}
			if (got.Verdict == tooFew) != (got.N < FewestItems) || (got.Stress == nil) != (got.N < FewestItems) {
				t.Errorf("%d items gave %q", got.N, got.Verdict)
			}
			same := *got.Effect
			same.CI95Pct = c.Want.CI95Pct
			if same != *c.Want.Effect {
				t.Errorf("got  %+v\nwant %+v", same, *c.Want.Effect)
			}
			if got.Stress != nil && !near(got.Stress.FlipTestP, c.Want.Stress.FlipTestP, 0.0202) {
				t.Errorf("random signs: got p %v want %v", got.Stress.FlipTestP, c.Want.Stress.FlipTestP)
			}
		})
	}
}

func TestStatisticsMatchSciPy(t *testing.T) {
	var data struct {
		SignTests []struct {
			Wins, Losses int
			P            float64
		} `json:"sign_tests"`
		FlipTests []struct {
			Values []float64
			P      float64
			Exact  bool
		} `json:"flip_tests"`
		Intervals []struct {
			Values          []float64
			Geomean, Median float64
		}
		BootstrapT []struct {
			Values            []float64
			Low, High, Spread float64
		} `json:"bootstrap_t"`
		Holm []struct{ P, Corrected []float64 }
	}
	readData(t, "scipy.json", &data)
	if len(data.SignTests)*len(data.FlipTests)*len(data.Intervals)*len(data.BootstrapT)*len(data.Holm) == 0 {
		t.Fatal("a part of the reference is empty")
	}
	for _, c := range data.SignTests {
		if got := SignTest(c.Wins, c.Losses); !near(got, c.P, 1e-9*c.P) {
			t.Errorf("sign test %d to %d: got %v want %v", c.Wins, c.Losses, got, c.P)
		}
	}
	for _, c := range data.FlipTests {
		tolerance := 1e-12
		if !c.Exact {
			tolerance = 0.008
		}
		got, exact := flipTest(c.Values)
		if exact != c.Exact || !near(got, c.P, tolerance) {
			t.Errorf("random signs on %d items: got %v, exact %v want %v, exact %v", len(c.Values), got, exact, c.P, c.Exact)
		}
	}
	for _, c := range data.Intervals {
		if got := math.Exp(mean(c.Values)); !near(got, c.Geomean, 1e-12) {
			t.Errorf("geometric mean: got %v want %v", got, c.Geomean)
		}
		if got := Median(c.Values); !near(got, c.Median, 1e-12) {
			t.Errorf("median: got %v want %v", got, c.Median)
		}
	}
	for _, c := range data.BootstrapT {
		low, high := bootstrapT(c.Values, seed, resamples)
		tolerance := intervalTolerance * (c.High - c.Low)
		if !near(low, c.Low, tolerance) || !near(high, c.High, tolerance) {
			t.Errorf("interval of %d items: got %v to %v want %v to %v", len(c.Values), low, high, c.Low, c.High)
		}
		if _, spread := meanAndError(c.Values); !near(spread, c.Spread, 1e-12) {
			t.Errorf("standard error: got %v want %v", spread, c.Spread)
		}
	}
	for _, c := range data.Holm {
		got := Holm(c.P)
		for i := range got {
			if !near(got[i], c.Corrected[i], 1e-12) {
				t.Errorf("Holm of %v: got %v want %v", c.P, got, c.Corrected)
				break
			}
		}
	}
}

func TestTheRandomSignTestIsExactUpToTwentyItems(t *testing.T) {
	for _, items := range []int{6, 19, 20, 21} {
		s := Compare(repeated(items, 100, 90), "lower", 0, true).Stress
		if s.FlipTestExact != (items <= 20) {
			t.Errorf("%d items: exact is %v", items, s.FlipTestExact)
		}
		if want := round(math.Exp2(1-float64(items)), 4); s.FlipTestExact && s.FlipTestP != want {
			t.Errorf("%d items: got p %v want %v", items, s.FlipTestP, want)
		}
	}
	zeros := make([]float64, 6)
	if p, _ := flipTest(zeros); p != 1 {
		t.Errorf("no change at all gave p %v", p)
	}
}

func TestTheListedAndTheDrawnSignTestAgree(t *testing.T) {
	for items := 8; items <= 20; items += 4 {
		var logs []float64
		for _, s := range usableSamples(randomPairs(uint64(items), items, -0.1)) {
			logs = append(logs, s.log)
		}
		exact, _ := flipTest(logs)
		if drawn := flipSome(logs, math.Abs(mean(logs))*float64(items)-1e-9); !near(drawn, exact, 0.02) {
			t.Errorf("%d items: listed %v, drawn %v", items, exact, drawn)
		}
	}
}

func TestSwappingTheSidesMirrorsTheResult(t *testing.T) {
	t.Parallel()
	mirror := map[string]string{improves: worsens, worsens: improves, notProven: notProven, noChange: noChange}
	for seed := range uint64(24) {
		pairs := randomPairs(seed, 6+int(seed)*3/2, 0.05*(float64(seed%9)-4))
		swapped := make([]Pair, len(pairs))
		for i, p := range pairs {
			swapped[i] = Pair{Reference: p.Candidate, Candidate: p.Reference}
		}
		a, b := Compare(pairs, "lower", 0, true), Compare(swapped, "lower", 0, true)
		c := Compare(swapped, "higher", 0, true)
		if b.Better != a.Worse || b.Worse != a.Better || b.Equal != a.Equal || b.SignTestP != a.SignTestP {
			t.Errorf("seed %d: the counts are not mirrored: %+v %+v", seed, *a.Effect, *b.Effect)
		}
		if b.ReferenceTotal != a.CandidateTotal || b.CandidateTotal != a.ReferenceTotal {
			t.Errorf("seed %d: the totals are not mirrored", seed)
		}
		if a.Stress.FlipTestExact && a.Stress.FlipTestP != b.Stress.FlipTestP {
			t.Errorf("seed %d: random signs %v and %v", seed, a.Stress.FlipTestP, b.Stress.FlipTestP)
		}
		if back := percent(100 / (100 + b.GeomeanChangePct)); !near(back, a.GeomeanChangePct, 0.2) {
			t.Errorf("seed %d: typical change %v, mirrored %v", seed, a.GeomeanChangePct, back)
		}
		if !sameInterval([2]float64{percent(100 / (100 + b.CI95Pct[1])), percent(100 / (100 + b.CI95Pct[0]))}, *a.CI95Pct) {
			t.Errorf("seed %d: interval %v, mirrored %v", seed, a.CI95Pct, b.CI95Pct)
		}
		edge := math.Min(math.Abs(a.CI95Pct[0]), math.Abs(a.CI95Pct[1])) < intervalTolerance*(a.CI95Pct[1]-a.CI95Pct[0])
		if !edge && (b.Verdict != mirror[a.Verdict] || c.Verdict != a.Verdict) {
			t.Errorf("seed %d: verdicts %s, swapped %s, swapped with higher as better %s", seed, a.Verdict, b.Verdict, c.Verdict)
		}
	}
}

func TestMultiplyingBothSidesChangesOnlyTheTotals(t *testing.T) {
	t.Parallel()
	for _, factor := range []float64{0.25, 1024, 3, 0.001} {
		pairs := randomPairs(uint64(factor*1000), 17, -0.2)
		scaled := make([]Pair, len(pairs))
		for i, p := range pairs {
			before, after := *p.Reference*factor, *p.Candidate*factor
			scaled[i] = Pair{Reference: &before, Candidate: &after}
		}
		a, b := Compare(pairs, "lower", 0, true), Compare(scaled, "lower", 0, true)
		if !near(b.ReferenceTotal, a.ReferenceTotal*factor, 1e-3*(1+factor)) {
			t.Errorf("times %v: total %v became %v", factor, a.ReferenceTotal, b.ReferenceTotal)
		}
		b.ReferenceTotal, b.CandidateTotal = a.ReferenceTotal, a.CandidateTotal
		if !reflect.DeepEqual(a, b) {
			t.Errorf("times %v changed the answer:\n%+v\n%+v", factor, *a.Effect, *b.Effect)
		}
	}
}

func TestTheOrderOfTheItemsChangesNothing(t *testing.T) {
	t.Parallel()
	for seed := range uint64(20) {
		pairs := randomPairs(seed, 12+2*int(seed), -0.1)
		for i := range pairs[:len(pairs)*2/3] {
			pairs[i].Family = fmt.Sprint(i / 2)
		}
		want := Compare(pairs, "lower", 0, true)
		shuffled := slices.Clone(pairs)
		rand.New(rand.NewPCG(seed, 2)).Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		got := Compare(shuffled, "lower", 0, true)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("seed %d:\n%+v %+v\n%+v %+v", seed, *got.Effect, *got.Stress, *want.Effect, *want.Stress)
		}
	}
}

func TestAToolWithoutEffectIsRarelyCalledASuccess(t *testing.T) {
	t.Parallel()
	const trials = 1_000
	draws := map[string]func(*rand.Rand) float64{
		"regular changes": func(r *rand.Rand) float64 { return 0.3 * r.NormFloat64() },
		"wild changes":    func(r *rand.Rand) float64 { return 0.3 * r.NormFloat64() / math.Max(0.05, r.Float64()) },
	}
	for name, draw := range draws {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for _, c := range []struct {
				items int
				bound float64
			}{{5, 0}, {9, 0.0196}, {20, 0.0207}, {38, 0.0168}} {
				rng, wins, losses := rand.New(rand.NewPCG(uint64(c.items), 3)), 0, 0
				for range trials {
					logs := make([]float64, c.items)
					for i := range logs {
						logs[i] = draw(rng)
					}
					switch decide(logs, stillLogs(0), "lower", seed, stressResamples).verdict {
					case improves:
						wins++
					case worsens:
						losses++
					}
				}
				t.Logf("%d items: improves %.2f%%, worsens %.2f%%", c.items, 100*float64(wins)/trials, 100*float64(losses)/trials)
				allowed := c.bound*trials + 3*math.Sqrt(c.bound*trials)
				if float64(wins) > allowed || float64(losses) > allowed {
					t.Errorf("%d items: %d wins and %d losses in %d trials, at most %.0f expected", c.items, wins, losses, trials, allowed)
				}
			}
		})
	}
}

func TestSimilarItemsAreNoIndependentEvidence(t *testing.T) {
	t.Parallel()
	const trials, families, members = 1_000, 7, 3
	overFamilies, overItems := 0, 0
	for trial := range uint64(trials) {
		rng := rand.New(rand.NewPCG(trial, 5))
		var grouped, alone []Pair
		for family := range families {
			shared := rng.NormFloat64()
			for range members {
				before := 100.0
				after := before * math.Exp(0.35*(math.Sqrt(0.7)*shared+math.Sqrt(0.3)*rng.NormFloat64()))
				alone = append(alone, Pair{Reference: &before, Candidate: &after})
				grouped = append(grouped, Pair{Family: fmt.Sprint(family), Reference: &before, Candidate: &after})
			}
		}
		if Compare(grouped, "lower", 0, false).Verdict == improves {
			overFamilies++
		}
		if Compare(alone, "lower", 0, false).Verdict == improves {
			overItems++
		}
	}
	t.Logf("false successes with 21 items in 7 families: %.1f%% over families, %.1f%% when every item counts alone", 100*float64(overFamilies)/trials, 100*float64(overItems)/trials)
	if bound := trials * SignTest(7, 0) / 2; float64(overFamilies) > bound+3*math.Sqrt(bound) || overItems < 3*overFamilies {
		t.Errorf("%d false successes over families, %d over items, in %d trials", overFamilies, overItems, trials)
	}
}

func TestFiveItemsProveNothing(t *testing.T) {
	five, six := Compare(repeated(5, 100, 10), "lower", 0, true), Compare(repeated(6, 100, 10), "lower", 0, true)
	if five.Verdict != tooFew || five.Stress != nil || five.GeomeanChangePct != -90 || SignTest(5, 0) < significant {
		t.Errorf("five items: %s, %+v", five.Verdict, five.Effect)
	}
	if six.Verdict != improves || SignTest(FewestItems, 0) >= significant {
		t.Errorf("six items: %s", six.Verdict)
	}
	alike := repeated(20, 100, 10)
	for i := range alike {
		alike[i].Family = fmt.Sprint(i % 5)
	}
	if got := Compare(alike, "lower", 0, true); got.Verdict != tooFew || got.Independent != 5 {
		t.Errorf("twenty items in five families: %s, %d", got.Verdict, got.Independent)
	}
}

func TestAFamilyCountsOnce(t *testing.T) {
	pairs := pairsFrom(100, 50, 100, 200, 100, 25, 10, 10, 100, 50, 100, 50, 100, 50, 100, 50, 100, 50)
	pairs[0].Family, pairs[1].Family, pairs[2].Family, pairs[3].Family = "opposite", "opposite", "big", "big"
	got := Compare(pairs, "lower", 0, true)
	if got.N != 9 || got.Independent != 7 || got.Better != 6 || got.Worse != 0 || got.Equal != 1 || got.Stress.Items != 7 {
		t.Errorf("got %d items in %d families, %+v, %+v", got.N, got.Independent, *got.Effect, *got.Stress)
	}
	if got.GeomeanChangePct != -44.8 || got.MedianChangePct != -50 || got.ReferenceTotal != 810 || got.CandidateTotal != 535 {
		t.Errorf("got %+v", *got.Effect)
	}
}

func TestARealEffectIsFound(t *testing.T) {
	t.Parallel()
	found := 0
	for seed := range uint64(100) {
		if Compare(randomPairs(seed, 20, -0.3), "lower", 0, false).Verdict == improves {
			found++
		}
	}
	if found < 90 {
		t.Errorf("a typical saving of 26%% was found in only %d of 100 samples", found)
	}
}

func TestOneHugeItemDoesNotDecide(t *testing.T) {
	got := Compare(append(pairsFrom(100_000, 1_000), repeated(9, 100, 100)...), "lower", 0, false)
	if got.TotalChangePct > -97 || got.MedianChangePct != 0 || got.Verdict != notProven {
		t.Errorf("got %+v, %s", *got.Effect, got.Verdict)
	}
}

func TestARangeThatIsShownToEndAtZeroProvesNothing(t *testing.T) {
	for name, on := range map[string]struct {
		still
		place func(percent float64) float64
	}{
		"logarithms":       {stillLogs(0), func(percent float64) float64 { return math.Log1p(percent / 100) }},
		"between -1 and 1": {stillBalances(0), func(percent float64) float64 { return percent / (200 + percent) }},
	} {
		for _, items := range []int{9, 12} {
			for word, side := range map[string]float64{improves: -1, worsens: 1} {
				values := make([]float64, items)
				for i := range values {
					values[i] = side * (0.12 - 0.001*float64(i))
				}
				values[items-1] = side * 0.01
				slices.Sort(values)
				ends := [2]float64{}
				ends[0], ends[1] = interval(values, seed, resamples)
				at := 1
				if side > 0 {
					at = 0
				}
				for end, want := range map[float64]string{0.06: word, 0.04: notProven} {
					moved := slices.Clone(values)
					for i := range moved {
						moved[i] += on.place(side*end) - math.Log(ends[at])
					}
					d := decide(moved, on.still, "lower", seed, resamples)
					if d.ends[at] != round(side*end, 1) || d.verdict != want || d.wins+d.losses != items || d.wins*d.losses != 0 || d.mostOnly() != (want == notProven) {
						t.Errorf("%s, %d items, an end at %+.2f%%: want %q, got %+v", name, items, side*end, want, d)
					}
				}
			}
		}
	}
}

func TestALimitMeetsTheProbabilityThatIsShown(t *testing.T) {
	if p := SignTest(60, 37); p >= 0.025 || round(p, 4) != 0.025 || below(p, 0.025) {
		t.Errorf("%.6f is shown as %.4f, and that is not below 0.025", p, round(p, 4))
	}
	if !below(0.04994, significant) || below(0.04996, significant) {
		t.Error("the limit is compared with another number than the four decimals on the page")
	}
}

func TestAVerdictThatHangsOnOneItemIsNotRobust(t *testing.T) {
	six := Compare(repeated(6, 100, 90), "lower", 0, true)
	if six.Verdict != improves || six.Stress.SameWithoutOneItem != 0 || six.Stress.Robust {
		t.Errorf("six items: %s, %+v", six.Verdict, *six.Stress)
	}
	many := Compare(repeated(20, 100, 90), "lower", 0, true)
	if many.Verdict != improves || !many.Stress.Robust || many.Stress.SameWithOtherSeeds != 5 {
		t.Errorf("twenty items: %s, %+v", many.Verdict, *many.Stress)
	}
}

func TestADisagreeingSecondTestIsNotRobust(t *testing.T) {
	sure, even := slices.Repeat([]float64{-0.01}, 10), []float64{-0.3, -0.2, -0.1, 0.1, 0.2, 0.3}
	for verdict, logs := range map[string][]float64{notProven: sure, improves: even, worsens: even} {
		if s := overturn(logs, stillLogs(0), "lower", verdict); s.FlipTestAgrees || s.Robust {
			t.Errorf("a wrong %q passed: %+v", verdict, *s)
		}
	}
	few := []float64{-0.9, -0.9, -0.8, -0.8, -0.7, -0.7, -0.6, 0.01, 0.01, 0.01}
	if s := overturn(few, stillLogs(0), "lower", notProven); s.SameWithoutOneItem != 10 || s.SameWithOtherSeeds != stressSeeds || s.FlipTestAgrees || s.Robust {
		t.Errorf("only the second test sees this saving: %+v", *s)
	}
}

func TestUnusableSidesAreDroppedAndCounted(t *testing.T) {
	ten, five, zero, negative, nan, infinite := 10.0, 5.0, 0.0, -1.0, math.NaN(), math.Inf(1)
	pairs := []Pair{{Reference: &ten, Candidate: &five}, {Reference: nil, Candidate: &five}, {Reference: &ten, Candidate: nil}, {Reference: &zero, Candidate: &five}, {Reference: &ten, Candidate: &zero}, {Reference: &negative, Candidate: &five}, {Reference: &ten, Candidate: &nan}, {Reference: &ten, Candidate: &infinite}}
	if got := Compare(pairs, "lower", 0, false); got.N != 1 || got.Dropped != 7 || got.ReferenceTotal != 10 || got.CandidateTotal != 5 {
		t.Errorf("got %d usable and %d dropped", got.N, got.Dropped)
	}
	got := Compare(pairs[1:], "lower", 0, true)
	if got.Verdict != noData || got.Effect != nil || got.Stress != nil || got.Dropped != 7 {
		t.Errorf("no usable pair gave %+v", got)
	}
}

func TestAPercentileLiesOnTheLineBetweenItsNeighbours(t *testing.T) {
	values := []float64{40, 10, 30, 20}
	for share, want := range map[float64]float64{0: 10, 0.25: 17.5, 0.5: 25, 0.75: 32.5, 0.9: 37, 1: 40} {
		if got := Percentile(values, share); !near(got, want, 1e-12) {
			t.Errorf("share %v: got %v want %v", share, got, want)
		}
	}
	if !slices.Equal(values, []float64{40, 10, 30, 20}) {
		t.Error("the values were put in order in place")
	}
	if got := Percentile([]float64{7}, 0.9); got != 7 {
		t.Errorf("got %v", got)
	}
	if !math.IsNaN(Percentile(nil, 0.5)) {
		t.Error("no values gave a number")
	}
}

func TestMedian(t *testing.T) {
	values := []float64{9, 1, 5, 3}
	if got := Median(values); got != 4 {
		t.Errorf("even count: got %v", got)
	}
	if got := Median(values[:3]); got != 5 {
		t.Errorf("odd count: got %v", got)
	}
	if values[0] != 9 {
		t.Error("the input was reordered")
	}
	if !math.IsNaN(Median(nil)) {
		t.Error("no value gave a number")
	}
}

func TestHolmKeepsTheOrderAndTheInput(t *testing.T) {
	ps := []float64{0.04, 0.01}
	got := Holm(ps)
	if !slices.Equal(got, []float64{0.04, 0.02}) || !slices.Equal(ps, []float64{0.04, 0.01}) {
		t.Errorf("got %v from %v", got, ps)
	}
	if len(Holm(nil)) != 0 {
		t.Error("no question gave an answer")
	}
}
