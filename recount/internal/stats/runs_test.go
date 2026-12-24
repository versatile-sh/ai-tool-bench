package stats

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestPairsOfRunsMatchOtherPrograms(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "stats", "testdata", "pairs.json"))
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Tango []struct {
			Pairs, Wins, Losses int
			CI                  [2]float64
		}
		SignedRank []struct {
			Values []float64
			P      float64
		} `json:"signed_rank"`
		AroundMean []struct {
			Values []float64
			CI     [2]float64
		} `json:"around_mean"`
	}
	if err := json.Unmarshal(content, &data); err != nil || len(data.Tango) < 16 || len(data.SignedRank) < 12 {
		t.Fatalf("the reference is not complete: %v", err)
	}
	near := func(a, b, apart float64) bool { return math.Abs(a-b) <= apart }
	for _, c := range data.Tango {
		if got := ScoreInterval(c.Pairs, c.Wins, c.Losses); !near(got[0], c.CI[0], 1e-5) || !near(got[1], c.CI[1], 1e-5) {
			t.Errorf("%d, %d, %d: got %v want %v", c.Pairs, c.Wins, c.Losses, got, c.CI)
		}
	}
	for _, c := range data.SignedRank {
		if got := SignedRanks(c.Values); !near(got, c.P, 1e-9) {
			t.Errorf("%v: got %v want %v", c.Values, got, c.P)
		}
	}
	for _, c := range data.AroundMean {
		if got := studentInterval(c.Values); !near(got[0], c.CI[0], 1e-6) || !near(got[1], c.CI[1], 1e-6) {
			t.Errorf("%d values: got %v want %v", len(c.Values), got, c.CI)
		}
	}
}

func TestTheScaleKeepsZerosAndTurnsIntoPercent(t *testing.T) {
	for _, c := range [][3]float64{{100, 50, -50}, {100, 200, 100}, {5, 5, 0}, {0, 0, 0}, {4, 0, -100}, {0, 4, 199_800}} {
		if got := FromScale(scale(c[0], c[1])); math.Abs(got-c[2]) > 1e-6 {
			t.Errorf("%v to %v: got %v want %v", c[0], c[1], got, c[2])
		}
	}
	for _, percent := range []float64{-99, -30, -1, 0, 1, 50, 900} {
		if back := FromScale(Place(percent)); math.Abs(back-percent) > 1e-9 {
			t.Errorf("there and back: got %v want %v", back, percent)
		}
	}
}
