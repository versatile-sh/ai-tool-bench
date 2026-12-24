package stats

import "testing"

func nearAll(t *testing.T, label string, got, want []float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: got %v, want %v", label, got, want)
	}
	for i := range got {
		near(t, label, got[i], want[i])
	}
}

func TestHolm(t *testing.T) {
	nearAll(t, "worked by hand", Holm([]float64{0.01, 0.04, 0.03, 0.005}), []float64{0.03, 0.06, 0.06, 0.02})
	nearAll(t, "never above one", Holm([]float64{0.6, 0.9}), []float64{1, 1})
	nearAll(t, "one comparison", Holm([]float64{0.03}), []float64{0.03})
}

func TestPercentile(t *testing.T) {
	values := []float64{40, 10, 30, 20}
	nearAll(t, "documented example", []float64{Percentile(values, 0.9), Percentile(values, 0.25), Percentile(values, 0.5)}, []float64{37, 17.5, 25})
	near(t, "one value", Percentile([]float64{7}, 0.9), 7)
}

func TestWilson(t *testing.T) {
	share := Wilson(32, 32)
	near(t, "low", Round(share.Low, 4), 0.8928)
	near(t, "high", share.High, 1)
	share = Wilson(81, 263)
	near(t, "published example, low", Round(share.Low, 4), 0.2553)
	near(t, "published example, high", Round(share.High, 4), 0.3662)
}

func TestNewcombe(t *testing.T) {
	low, high := Newcombe(Wilson(48, 80), Wilson(56, 70))
	near(t, "published example, low", Round(low, 4), 0.0524)
	near(t, "published example, high", Round(high, 4), 0.3339)
}
