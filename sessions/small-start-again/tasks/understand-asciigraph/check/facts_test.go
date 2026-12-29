//go:build go1.24

package facts

import (
	"regexp"
	"strings"
	"testing"

	"github.com/guptarohit/asciigraph"
	"github.com/guptarohit/asciigraph/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

func TestShortPeakIsLost(t *testing.T) {
	data := make([]float64, 1000)
	for i := range data {
		data[i] = 1
	}
	data[505] = 100
	if graph := asciigraph.Plot(data, asciigraph.Width(100)); strings.Contains(graph, "100") {
		t.Fatalf("the question has another answer now:\n%s", graph)
	}
	says(t, "that the peak can be lost", `\b(disappear\w*|vanish\w*|lost|los(e|es|ing)|miss(es|ed|ing)?|not|n't|cannot|drop\w*|gone|invisible|skip\w*|hidden|no)\b`)
}

func TestHowTheWidthIsReached(t *testing.T) {
	says(t, "how the points are reduced", `\b(interpolat\w*|sampl\w*|resampl\w*|downsampl\w*|pick\w*|every (10th|tenth|nth)|evenly|nearest|neighbou?rs?|positions?)\b`)
}
