package part

import (
	"slices"
	"testing"
)

func TestThePartsTogetherAreTheWholeOnce(t *testing.T) {
	all := []int{0, 1, 2, 3, 4, 5, 6}
	for _, texts := range [][]string{{""}, {"1/1"}, {"1/3", "2/3", "3/3"}, {"1/9", "2/9", "3/9", "4/9", "5/9", "6/9", "7/9", "8/9", "9/9"}} {
		var got []int
		for _, text := range texts {
			p, err := Parse(text)
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, Pick(p, all)...)
		}
		slices.Sort(got)
		if !slices.Equal(got, all) {
			t.Errorf("%q gave %v", texts, got)
		}
	}
}

func TestAnImpossiblePartIsRefused(t *testing.T) {
	for _, text := range []string{"0/4", "5/4", "2", "a/b", "1/", "-1/2", "1/2/3"} {
		if _, err := Parse(text); err == nil {
			t.Errorf("%q was accepted", text)
		}
	}
}

func TestSharesHaveNothingInCommonAndAreBalancedByWeight(t *testing.T) {
	all := []float64{1, 50, 0, 30, 20, 2, 0, 5}
	for _, n := range []int{1, 2, 3, 9} {
		var got []float64
		most := 0.0
		for i := range n {
			sum := 0.0
			for _, one := range Share(Part{i + 1, n}, all, func(w float64) float64 { return w }) {
				got = append(got, one)
				sum += one
			}
			most = max(most, sum)
		}
		slices.Sort(got)
		if !slices.Equal(got, slices.Sorted(slices.Values(all))) {
			t.Errorf("%d shares hold %v", n, got)
		}
		if want := map[int]float64{1: 108, 2: 55, 3: 50, 9: 50}[n]; most != want {
			t.Errorf("the largest of %d shares is %g, not %g", n, most, want)
		}
	}
}
