package weigh

import (
	"math"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func library(alone, tool int, price, time float64) Library {
	return Library{
		Alone: result.Count{Passed: alone, Total: 9}, Tool: result.Count{Passed: tool, Total: 9},
		Price: []float64{math.Log(price)}, Time: []float64{math.Log(time)},
	}
}

func same(t *testing.T, name string, got *float64, want float64) {
	t.Helper()
	if got == nil || *got != want {
		t.Errorf("%s: got %v want %v", name, got, want)
	}
}

func TestTheExampleOfTheDocument(t *testing.T) {
	got := Together([]Library{library(9, 9, 0.8, 0.9), library(9, 8, 0.7, 1), library(8, 9, 0.9, 1.1), library(9, 9, 0.6, 0.8), library(7, 7, 1.1, 1.2), library(9, 7, 0.8, 1)})
	same(t, "attempts", got.AttemptsPct, 4)
	same(t, "price", got.PricePct, -19.8)
	same(t, "time", got.TimePct, -0.8)
	same(t, "together", got.ChangePct, -4.7)
	if got.Independent != 6 || got.CI95Pct == nil || *got.CI95Pct != [2]float64{-14.3, 6.2} {
		t.Errorf("got %+v, %v", got, got.CI95Pct)
	}
}

func TestEachPartCountsAsMuchAsItsWeight(t *testing.T) {
	for name, c := range map[string]struct {
		one  Library
		want float64
	}{
		"half as many right results": {Library{Alone: result.Count{Passed: 19, Total: 19}, Tool: result.Count{Passed: 9, Total: 18}, Price: []float64{0}, Time: []float64{0}}, 39.6},
		"half the price":             {library(9, 9, 0.5, 1), -18.8},
		"half the time":              {library(9, 9, 1, 0.5), -12.9},
	} {
		same(t, name, Together([]Library{c.one}).ChangePct, c.want)
	}
}

func TestAJobIsOneOfSeveralInItsLibrary(t *testing.T) {
	one := library(9, 9, 0.5, 1)
	one.Price = append(one.Price, 0, 0)
	got := Together([]Library{one, library(9, 9, 1, 1)})
	same(t, "price", got.PricePct, -10.9)
	if got.CI95Pct != nil {
		t.Errorf("two libraries have an interval: %v", *got.CI95Pct)
	}
}
