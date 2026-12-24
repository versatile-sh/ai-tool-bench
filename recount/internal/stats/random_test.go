package stats

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestFlipSignsMatchesACountByHand(t *testing.T) {
	near(t, "all on one side", FlipSigns([]float64{-1, -2, -3}).P, 2.0/8)
	near(t, "one against two", FlipSigns([]float64{-1, 3, 1}).P, 6.0/8)
	near(t, "zeros do not count", FlipSigns([]float64{-1, 0, -2, 0}).P, 2.0/4)
	near(t, "nothing changed", FlipSigns([]float64{0, 0}).P, 1)
}

func TestFlipSignsMatchesBruteForce(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	for size := 1; size <= 13; size++ {
		logs := make([]float64, size)
		observed := 0.0
		for i := range logs {
			logs[i] = random.NormFloat64() + 0.3
			observed += logs[i]
		}
		reached := 0
		for signs := range 1 << size {
			sum := 0.0
			for i, log := range logs {
				if signs>>i&1 == 1 {
					log = -log
				}
				sum += log
			}
			if math.Abs(sum) >= math.Abs(observed)-1e-9 {
				reached++
			}
		}
		near(t, "p", FlipSigns(logs).P, float64(reached)/float64(int(1)<<size))
	}
}

func TestFlipSignsDrawsWhenThereAreTooManyItems(t *testing.T) {
	logs := make([]float64, 60)
	for i := range logs {
		logs[i] = float64(i%2)*2 - 1
	}
	logs = append(logs, 1, 1, 1, 1, 1, 1, 1, 1)
	result := FlipSigns(logs)
	if result.Exact || math.Abs(result.P-0.396) > 0.01 {
		t.Errorf("got %+v, want about 0.396 and not exact", result)
	}
}

func TestAcceptsOnlyWhatChanceExplains(t *testing.T) {
	result := RandomSigns{P: 2.0 / 1024, Exact: true}
	if !result.Accepts(0.0015) || !result.Accepts(0.0027) {
		t.Error("a value within the noise of 10,000 draws was refused")
	}
	if result.Accepts(0.01) || result.Accepts(0.0001) {
		t.Error("a value outside the noise of 10,000 draws was accepted")
	}
	if certain := (RandomSigns{P: 1, Exact: true}); !certain.Accepts(1) || certain.Accepts(0.9) {
		t.Error("a certain result has no noise")
	}
}

func TestEnumerateHasEveryResampleOnce(t *testing.T) {
	draws := enumerate([]float64{0, 1, 5})
	total, average, flat := 0.0, 0.0, 0.0
	for _, draw := range draws {
		total += draw.weight
		average += draw.weight * draw.mean
		if draw.spread == 0 {
			flat += draw.weight
		}
	}
	if len(draws) != 10 {
		t.Errorf("got %d different resamples, want 10", len(draws))
	}
	near(t, "weights", total, 27)
	near(t, "mean", average, 2*27)
	near(t, "resamples of one value", flat, 3)
}

func TestPlainRedrawOfTwoValues(t *testing.T) {
	interval := Resample([]float64{math.Log(0.5), math.Log(2)}).PlainRedraw()
	near(t, "low", interval.Low, -50)
	near(t, "high", interval.High, 100)
}

func TestBootstrapTOfEqualValuesIsAPoint(t *testing.T) {
	interval := Resample([]float64{math.Log(0.5), math.Log(0.5), math.Log(0.5)}).BootstrapT()
	near(t, "low", interval.Low, -50)
	near(t, "high", interval.High, -50)
}

func TestAKnownLimitOfTheInterval(t *testing.T) {
	var logs []float64
	for _, change := range []float64{-28, -29, -39, -39, -39, -40} {
		logs = append(logs, math.Log(1+change/100))
	}
	interval := Resample(logs).BootstrapT()
	if Round(interval.Low, 1) != -39.5 || Round(interval.High, 1) != 24.4 {
		t.Errorf("got %+v, documented are -39.5 and 24.4", interval)
	}
}

func TestUpToTenValuesNothingIsLeftToLuck(t *testing.T) {
	logs := []float64{-0.5, -0.4, -0.1, 0.02, -0.7, -0.3, 0.1, -0.2, -0.6, -0.05}
	for size := 2; size <= len(logs); size++ {
		resamples := Resample(logs[:size])
		interval := resamples.BootstrapT()
		if !interval.Exact || interval.LowSpan != [2]float64{interval.Low, interval.Low} || interval.HighSpan != [2]float64{interval.High, interval.High} {
			t.Errorf("%d values: a range of ends is left in %+v", size, interval)
		}
		if got := resamples.Sides([2]float64{}); len(got) != 1 {
			t.Errorf("%d values: got the sides %v", size, got)
		}
	}
}

func TestTheEndNeedsMoreThanTheShare(t *testing.T) {
	points := []point{{4, 38}, {2, 1}, {1, 1}}
	small, large := Resamples{total: 40, Exact: true}.tails(points)
	if small[1] != 2 || large[1] != 4 {
		t.Errorf("got %v and %v: exactly 2.5%% is not more than 2.5%%", small, large)
	}
}

func seededRun(random *rand.Rand, logs []float64, studentised bool) (float64, float64) {
	center := mean(logs)
	spread := func(values []float64) float64 {
		middle, squares := mean(values), 0.0
		for _, value := range values {
			squares += (value - middle) * (value - middle)
		}
		return math.Sqrt(squares / float64(len(values)-1))
	}
	results := make([]float64, 0, publishedDraws)
	resample := make([]float64, len(logs))
	for len(results) < publishedDraws {
		for i := range resample {
			resample[i] = logs[random.IntN(len(logs))]
		}
		if !studentised {
			results = append(results, mean(resample))
			continue
		}
		own := spread(resample)
		if own < 1e-9 {
			own = spread(logs)
		}
		results = append(results, (mean(resample)-center)/own)
	}
	slices.Sort(results)
	low, high := results[250], results[9750]
	if studentised {
		low, high = center-high*spread(logs), center-low*spread(logs)
	}
	return Percent(low), Percent(high)
}

func TestIntervalSpansHoldASeededRun(t *testing.T) {
	random := rand.New(rand.NewPCG(5, 6))
	for _, size := range []int{11, 12, 20, 39} {
		logs := make([]float64, size)
		for i := range logs {
			logs[i] = random.NormFloat64()/2 - 0.2
		}
		resamples := Resample(logs)
		for studentised, interval := range map[bool]Interval{false: resamples.PlainRedraw(), true: resamples.BootstrapT()} {
			for range 10 {
				low, high := seededRun(random, logs, studentised)
				if low < interval.LowSpan[0]-1e-9 || low > interval.LowSpan[1]+1e-9 ||
					high < interval.HighSpan[0]-1e-9 || high > interval.HighSpan[1]+1e-9 {
					t.Errorf("%d values, bootstrap-t %v: %.3f to %.3f is outside %+v", size, studentised, low, high, interval)
				}
			}
		}
	}
}

func TestAnEndThatIsShownAsZeroTouchesZero(t *testing.T) {
	one := 1.0
	for name, on := range map[string]struct {
		edge  [2]float64
		place func(percent float64) float64
	}{
		"logarithms":       {Summarise([]Pair{{Reference: 1, Candidate: 1}}, 0).Edge, func(percent float64) float64 { return math.Log1p(percent / 100) }},
		"between -1 and 1": {SummariseRuns([]Run{{Reference: &one, Candidate: &one}}, 0).Edge, Place},
	} {
		values := []float64{-0.12, -0.118, -0.116, -0.114, -0.112, -0.11, -0.108, -0.106, -0.01}
		end := math.Log1p(Resample(values).BootstrapT().High / 100)
		for shown, want := range map[float64]Side{-0.06: -1, -0.04: 0, 0.04: 0} {
			moved := make([]float64, len(values))
			for i := range values {
				moved[i] = values[i] + on.place(shown) - end
			}
			if got := Sides(moved, on.edge); !slices.Equal(got, []Side{want}) {
				t.Errorf("%s, an end at %.2f%%: got %v, want only %v", name, shown, got, want)
			}
		}
	}
}

func TestSides(t *testing.T) {
	random := rand.New(rand.NewPCG(8, 9))
	for shift := -4; shift <= 4; shift++ {
		logs := make([]float64, 11)
		for i := range logs {
			logs[i] = random.NormFloat64() + float64(shift)/2
		}
		resamples := Resample(logs)
		interval := resamples.BootstrapT()
		want := []Side{0}
		if interval.High < 0 {
			want[0] = -1
		} else if interval.Low > 0 {
			want[0] = 1
		}
		if got := resamples.Sides([2]float64{}); !slices.Contains(got, want[0]) {
			t.Errorf("shift %d: got %v, the interval %+v says %v", shift, got, interval, want)
		}
	}
	for _, test := range []struct {
		logs []float64
		want []Side
	}{
		{[]float64{-1, -1, -1, -1}, []Side{-1}},
		{[]float64{1, 1.1, 0.9, 1, 1.05, 0.95}, []Side{1}},
		{[]float64{0, 0, 0}, []Side{0}},
	} {
		if got := Resample(test.logs).Sides([2]float64{}); !slices.Equal(got, test.want) {
			t.Errorf("%v: got %v, want %v", test.logs, got, test.want)
		}
	}
}
