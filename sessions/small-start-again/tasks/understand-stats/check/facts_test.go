//go:build go1.24

package facts

import (
	"regexp"
	"strings"
	"testing"

	"github.com/montanaflynn/stats"
	"github.com/montanaflynn/stats/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

func TestTwoDifferentValues(t *testing.T) {
	data := stats.Float64Data{1, 2, 3, 4, 5}
	quarters, err := stats.Quartile(data)
	if err != nil {
		t.Fatal(err)
	}
	if part, err := stats.Percentile(data, 25); err != nil || part != 2 || quarters.Q1 != 1.5 || quarters.Q3 != 4.5 {
		t.Fatalf("the question has another answer now: %v, %v, %v", part, quarters, err)
	}
	says(t, "that the first quarter is 1.5", `\b1[.,]5\b`)
}

func TestWhyTheyDiffer(t *testing.T) {
	says(t, "how the two are calculated", `\b(halves|half|medians?)\b[^$]{0,600}\b(interpolat\w*|ranks?)\b|\b(interpolat\w*|ranks?)\b[^$]{0,600}\b(halves|half|medians?)\b`)
}
