package facts

import (
	"fmt"
	"regexp"
	"strings"
)

// Answer holds the right values of each named part; one value of a part is enough.
type Answer map[string][]string

var mark = regexp.MustCompile(`\{([a-z][A-Za-z0-9_]*)\}`)

// Finder looks for one answer in the text of a side.
type Finder []*regexp.Regexp

// NewFinder fills the patterns of a check; it is empty when the answer lacks a part of every pattern.
func NewFinder(patterns []string, answer Answer) (Finder, error) {
	var finder Finder
	for _, pattern := range patterns {
		lacking := false
		filled := mark.ReplaceAllStringFunc(pattern, func(found string) string {
			values := answer[found[1:len(found)-1]]
			lacking = lacking || len(values) == 0
			quoted := make([]string, len(values))
			for i, value := range values {
				quoted[i] = regexp.QuoteMeta(value)
			}
			return "(?:" + strings.Join(quoted, "|") + ")"
		})
		if lacking {
			continue
		}
		compiled, err := regexp.Compile("(?m)" + filled)
		if err != nil {
			return nil, fmt.Errorf("pattern %q: %w", pattern, err)
		}
		finder = append(finder, compiled)
	}
	return finder, nil
}

// Shows says whether one pattern matches the text.
func (f Finder) Shows(text string) bool {
	for _, pattern := range f {
		if pattern.MatchString(text) {
			return true
		}
	}
	return false
}
