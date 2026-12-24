// Package part splits a list, so that several machines can each do a piece of the same work.
package part

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Part is piece Number of Of pieces, counted from 1; the zero value is the whole.
type Part struct{ Number, Of int }

// Parse reads a text such as "2/4"; an empty text is the whole.
func Parse(text string) (Part, error) {
	if text == "" {
		return Part{}, nil
	}
	number, of, _ := strings.Cut(text, "/")
	n, err := strconv.Atoi(number)
	all, err2 := strconv.Atoi(of)
	if err != nil || err2 != nil || n < 1 || n > all {
		return Part{}, fmt.Errorf("%q is not a part such as 2/4", text)
	}
	return Part{n, all}, nil
}

// Whole tells whether nothing was left to another machine.
func (p Part) Whole() bool { return p.Of <= 1 }

// Pick returns every Of-th entry, so that the parts have nothing in common and miss nothing.
func Pick[T any](p Part, all []T) []T {
	if p.Whole() {
		return all
	}
	var own []T
	for i, one := range all {
		if i%p.Of == p.Number-1 {
			own = append(own, one)
		}
	}
	return own
}

// Share returns the own entries of a part when each entry has a weight, in the order in which they came.
// The heaviest entry is dealt first, and each goes to the part that has the least so far.
func Share[T any](p Part, all []T, weight func(T) float64) []T {
	order := make([]int, len(all))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(weight(all[b]), weight(all[a])) })
	load, own := make([]float64, max(1, p.Of)), []int{}
	for _, i := range order {
		least := slices.Index(load, slices.Min(load))
		load[least] += weight(all[i])
		if p.Whole() || least == p.Number-1 {
			own = append(own, i)
		}
	}
	slices.Sort(own)
	var out []T
	for _, i := range own {
		out = append(out, all[i])
	}
	return out
}
