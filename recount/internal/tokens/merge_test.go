package tokens

import "testing"

func TestCountMerged(t *testing.T) {
	ranks := map[string]int{"a": 0, "b": 1, "c": 2, "d": 3, "bc": 4, "ab": 5, "abc": 6, "aa": 7, "aaaa": 8}
	for piece, want := range map[string]int{
		"abc": 1, "abcd": 2, "abd": 2, "bcbc": 2, "aaa": 2, "aaaaa": 2, "aaaaaa": 2, "d": 1, "dd": 2,
	} {
		if got := countMerged(piece, ranks); got != want {
			t.Errorf("%q: got %d parts, want %d", piece, got, want)
		}
	}
}
