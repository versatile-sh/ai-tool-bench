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
