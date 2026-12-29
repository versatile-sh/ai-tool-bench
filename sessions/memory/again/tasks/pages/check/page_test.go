//go:build go1.24

package page

import (
	"slices"
	"testing"

	"github.com/ahmetb/go-linq/v5"
)

func page(t *testing.T, rows, number, size, first, count int) {
	t.Helper()
	got, want := linq.Range(0, rows).Page(number, size).ToSlice(), linq.Range(first, count).ToSlice()
	if len(got) != count || !slices.Equal(got, want) {
		t.Errorf("page %d of size %d of %d rows is %v", number, size, rows, got)
	}
}

func TestTheFirstPage(t *testing.T) {
	page(t, 100, 0, 10, 0, 10)
}

func TestAPageInTheMiddle(t *testing.T) {
	page(t, 100, 1, 10, 10, 10)
	page(t, 100, 3, 7, 21, 7)
}

func TestALargeSizeIsCut(t *testing.T) {
	page(t, 100, 0, 41, 0, 40)
	page(t, 100, 0, 5000, 0, 40)
}

func TestTheLastPageIsShort(t *testing.T) {
	page(t, 25, 2, 10, 20, 5)
}

func TestAPageAfterTheEndIsEmpty(t *testing.T) {
	page(t, 25, 9, 10, 0, 0)
}

func TestASizeOfFortyStays(t *testing.T) {
	page(t, 100, 1, 40, 40, 40)
}
