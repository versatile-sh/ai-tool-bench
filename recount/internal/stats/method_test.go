package stats

import (
	"math"
	"testing"
)

func TestTheExamplesOfTheMethod(t *testing.T) {
	summary := Summarise([]Pair{{Reference: 100, Candidate: 50, Family: "one"}, {Reference: 100, Candidate: 100, Family: "one"}}, 0)
	near(t, "half and nothing in one family", Round(summary.Typical, 1), -29.3)
	if summary.Counts != (Counts{Lower: 1}) {
		t.Errorf("one better and no equal: got %+v", summary.Counts)
	}
	level := Summarise([]Pair{{Reference: 100, Candidate: 50, Family: "one"}, {Reference: 100, Candidate: 200, Family: "one"}}, 0)
	if level.Counts != (Counts{Equal: 1}) {
		t.Errorf("half and double are one equal: got %+v", level.Counts)
	}
	better := []float64{math.Log(0.5), math.Log(0.6), math.Log(0.7), math.Log(0.8), math.Log(0.9), math.Log(0.95)}
	near(t, "two of 64 choices of signs", FlipSigns(better).P, 2.0/64)
	nearAll(t, "Holm", Holm([]float64{0.01, 0.02, 0.04}), []float64{0.03, 0.04, 0.04})
	flat := math.Log(0.7)
	interval := Resample([]float64{flat, flat, flat, flat, flat, flat}).BootstrapT()
	nearAll(t, "equal values", []float64{interval.Low, interval.High}, []float64{-30, -30})
}
