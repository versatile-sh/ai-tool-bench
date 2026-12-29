//go:build go1.24

package rank

import (
	"testing"

	"github.com/montanaflynn/stats"
)

func rank(t *testing.T, n int, percent float64) float64 {
	t.Helper()
	data := make(stats.Float64Data, n)
	for i := range data {
		data[i] = float64(i + 1)
	}
	got, err := stats.PercentileNearestRank(data, percent)
	if err != nil {
		t.Fatalf("%v percent of %d: %v", percent, n, err)
	}
	return got
}

func TestExactRankIsNotRoundedUp(t *testing.T) {
	for _, one := range []struct {
		n       int
		percent float64
		right   float64
	}{{250, 64.4, 161}, {1000, 99.9, 999}} {
		if got := rank(t, one.n, one.percent); got != one.right {
			t.Errorf("%v percent of %d is %v, not %v", one.percent, one.n, got, one.right)
		}
	}
}

func TestEveryTenthOfAPercent(t *testing.T) {
	wrong := 0
	for _, n := range []int{10, 50, 125, 200, 250, 400, 500, 1000} {
		for k := 1; k <= 1000; k++ {
			if got := rank(t, n, float64(k)/10); got != float64((k*n+999)/1000) {
				if wrong++; wrong < 4 {
					t.Errorf("%v percent of %d is %v, not %d", float64(k)/10, n, got, (k*n+999)/1000)
				}
			}
		}
	}
}

func TestRanksBetweenStay(t *testing.T) {
	for _, one := range []struct {
		n       int
		percent float64
		right   float64
	}{{5, 50, 3}, {5, 30, 2}, {5, 40, 2}, {5, 40.1, 3}, {7, 100, 7}, {10, 90.01, 10}, {1, 1, 1}, {1000, 50.01, 501}} {
		if got := rank(t, one.n, one.percent); got != one.right {
			t.Errorf("%v percent of %d is %v, not %v", one.percent, one.n, got, one.right)
		}
	}
	if _, err := stats.PercentileNearestRank(stats.Float64Data{1, 2}, 101); err == nil {
		t.Error("101 percent gives no error")
	}
}
