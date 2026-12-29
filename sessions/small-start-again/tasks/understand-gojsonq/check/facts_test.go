//go:build go1.24

package facts

import (
	"regexp"
	"strings"
	"testing"

	"github.com/thedevsaddam/gojsonq/v2"
	"github.com/thedevsaddam/gojsonq/v2/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

func items() *gojsonq.JSONQ {
	return gojsonq.New().FromString(`{"items":[{"p":1},{"p":2},{"p":3},{"p":4},{"p":5}]}`).From("items").Limit(2)
}

func TestCountTakesAll(t *testing.T) {
	if n := items().Count(); n != 5 {
		t.Fatalf("the question has another answer now: %d", n)
	}
	says(t, "that Count takes all of them", `\bcount\b[^\n]{0,160}\b(5|five|all|ignor\w*|whole|every|not|n't|without|before)\b|\b(5|five|all|ignor\w*)\b[^\n]{0,80}\bcount\b`)
}

func TestSumTakesTwo(t *testing.T) {
	if sum := items().Sum("p"); sum != 3 {
		t.Fatalf("the question has another answer now: %v", sum)
	}
	says(t, "that Sum takes the first two", `\bsum\b[^\n]{0,160}\b(3|three|two|2|limit\w*|respect\w*|appl(y|ies)|honou?rs?|does|only)\b|\b(3|three|two|respect\w*|applies)\b[^\n]{0,80}\bsum\b`)
}
