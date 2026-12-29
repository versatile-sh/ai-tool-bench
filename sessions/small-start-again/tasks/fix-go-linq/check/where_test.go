//go:build go1.24

package where

import (
	"slices"
	"testing"

	linq "github.com/ahmetb/go-linq/v5"
)

func positions[T any](q linq.Query[T], keep func(T) bool) (seen []int) {
	q.WhereIndexed(func(i int, item T) bool {
		seen = append(seen, i)
		return keep(item)
	}).ToSlice()
	return seen
}

func TestIndexCountsEveryElement(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	if got := positions(linq.FromSlice([]int{2, 4, 1, 6, 3, 8}), even); !slices.Equal(got, []int{0, 1, 2, 3, 4, 5}) {
		t.Errorf("the indexes are %v", got)
	}
	got := linq.FromSlice([]int{0, 30, 20, 15, 90, 85, 40, 75}).WhereIndexed(func(i, n int) bool { return n <= i*10 }).ToSlice()
	if !slices.Equal(got, []int{0, 20, 15, 40}) {
		t.Errorf("the numbers are %v", got)
	}
}

func TestSecondRunStartsAgain(t *testing.T) {
	q := linq.FromSlice([]string{"a", "b", "c", "d"}).WhereIndexed(func(i int, _ string) bool { return i < 2 })
	for run := range 3 {
		if got := q.ToSlice(); !slices.Equal(got, []string{"a", "b"}) {
			t.Errorf("run %d gives %v", run+1, got)
		}
	}
	if first, ok := q.First(); !ok || first != "a" {
		t.Errorf("the first one is %q", first)
	}
}

func TestOtherSourcesCountToo(t *testing.T) {
	if got := linq.FromString("abcde").WhereIndexed(func(i int, _ rune) bool { return i < 2 }).ToSlice(); string(got) != "ab" {
		t.Errorf("the letters are %q", string(got))
	}
	if got := linq.Range(10, 6).WhereIndexed(func(i, _ int) bool { return i%2 == 0 }).ToSlice(); !slices.Equal(got, []int{10, 12, 14}) {
		t.Errorf("the range gives %v", got)
	}
}
