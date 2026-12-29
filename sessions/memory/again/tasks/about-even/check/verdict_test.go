//go:build go1.24

package verdict

import (
	"testing"

	"github.com/montanaflynn/stats"
)

func says(t *testing.T, want string, before, after stats.Float64Data) {
	t.Helper()
	if got, err := stats.Verdict(before, after); err != nil || got != want {
		t.Errorf("%v and then %v gives %q, %v", before, after, got, err)
	}
}

var before = stats.Float64Data{90, 100, 110}

func TestASmallChangeHasOurWord(t *testing.T) {
	says(t, "calm", before, before)
	says(t, "calm", before, stats.Float64Data{103})
}

func TestMoreIsWorse(t *testing.T) {
	says(t, "slower", before, stats.Float64Data{105})
	says(t, "slower", before, stats.Float64Data{200, 210})
}

func TestLessIsBetter(t *testing.T) {
	says(t, "faster", before, stats.Float64Data{95})
	says(t, "faster", before, stats.Float64Data{20, 30})
}

func TestASmallChangeDownHasOurWord(t *testing.T) {
	says(t, "calm", before, stats.Float64Data{97})
}

func TestItComparesTheAverages(t *testing.T) {
	says(t, "slower", stats.Float64Data{10, 10, 10}, stats.Float64Data{10, 10, 100})
}

func TestAnEmptyListGivesAnError(t *testing.T) {
	for _, pair := range [][2]stats.Float64Data{{nil, before}, {before, nil}} {
		if got, err := stats.Verdict(pair[0], pair[1]); err == nil {
			t.Errorf("%v gives %q and no error", pair, got)
		}
	}
}
