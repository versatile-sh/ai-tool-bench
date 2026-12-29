//go:build go1.24

package small

import (
	"testing"

	"github.com/guptarohit/asciigraph"
)

func draws(t *testing.T, want string, data ...float64) {
	t.Helper()
	if got := asciigraph.Small(data); got != want {
		t.Errorf("%v gives %q and not %q", data, got, want)
	}
}

func TestFourSteps(t *testing.T) {
	draws(t, "_-=#", 0, 1, 2, 3)
}

func TestLowestAndHighest(t *testing.T) {
	draws(t, "_#_", 10, 40, 10)
}

func TestFallingValues(t *testing.T) {
	draws(t, "#=-_#", 9, 6, 3, 0, 9)
}

func TestValuesBelowZero(t *testing.T) {
	draws(t, "_#-=", -30, 0, -20, -10)
}

func TestTheLargeChartStaysTheSame(t *testing.T) {
	want := " 3.00 ┤  ╭\n 2.00 ┤ ╭╯\n 1.00 ┼─╯"
	if got := asciigraph.Plot([]float64{1, 1, 2, 3}); got != want {
		t.Errorf("Plot gives\n%s\nand not\n%s", got, want)
	}
}
