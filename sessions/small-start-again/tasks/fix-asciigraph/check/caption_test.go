//go:build go1.24

package caption

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/guptarohit/asciigraph"
)

func spaces(t *testing.T, caption string, points int, more ...asciigraph.Option) int {
	t.Helper()
	data := make([]float64, points)
	for i := range data {
		data[i] = 1
	}
	rows := strings.Split(asciigraph.Plot(data, append(more, asciigraph.Caption(caption))...), "\n")
	last := rows[len(rows)-1]
	at := strings.Index(last, caption)
	if at < 0 {
		t.Fatalf("no caption stands in %q", last)
	}
	return utf8.RuneCountInString(last[:at])
}

func like(t *testing.T, caption, plain string, points int, more ...asciigraph.Option) {
	t.Helper()
	if got, right := spaces(t, caption, points, more...), spaces(t, plain, points, more...); got != right {
		t.Errorf("%q starts after %d columns, and %q after %d", caption, got, plain, right)
	}
}

func TestCaptionInTheMiddle(t *testing.T) {
	like(t, "café", "test", 16)
	like(t, "θεός", "test", 16)
	like(t, "тест", "test", 16)
	like(t, "тесттест", "testtest", 16)
}

func TestLongCaptionFits(t *testing.T) {
	like(t, "температура", "temperature", 16)
	like(t, "температура", "temperature", 100, asciigraph.Width(20))
	like(t, "температура", "temperature", 5)
}

func TestOtherCaptionsStay(t *testing.T) {
	for caption, right := range map[string]int{"test": 13, "a": 14, "exactly sixteen!": 7, "a caption that is far too long": 7} {
		if got := spaces(t, caption, 16); got != right {
			t.Errorf("%q starts after %d columns, not %d", caption, got, right)
		}
	}
}
