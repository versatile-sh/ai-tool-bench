package blind

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Rule is one exchange of words in what the readers get.
type Rule struct {
	words   *regexp.Regexp
	instead string
}

// Rules reads one exchange from each line: a pattern in any case, a tab and the words that take its place.
func Rules(file string) (rules []Rule, err error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	for line := range strings.Lines(string(raw)) {
		if line = strings.TrimRight(line, "\n"); line == "" {
			continue
		}
		pattern, instead, ok := strings.Cut(line, "\t")
		if !ok {
			return nil, fmt.Errorf("%s: %q has no tab", file, line)
		}
		words, err := regexp.Compile("(?i)" + pattern)
		if err != nil {
			return nil, err
		}
		rules = append(rules, Rule{words, instead})
	}
	return rules, nil
}

// Changed says in how many different answers the readers got another text than the recorded one.
func Changed(answers []Answer) int {
	seen := map[string]bool{}
	for _, a := range answers {
		if a.read() != a.Text {
			seen[a.ID()] = true
		}
	}
	return len(seen)
}

// Reword exchanges words that tell what the agent had, rule after rule, and says in how many different answers.
// Every sentence stays, and the name of an answer still follows from its whole text.
func Reword(answers []Answer, rules []Rule) int {
	seen := map[string]bool{}
	for i, a := range answers {
		text := a.read()
		for _, r := range rules {
			text = r.words.ReplaceAllString(text, r.instead)
		}
		if text != a.read() {
			answers[i].shown, seen[a.ID()] = text, true
		}
	}
	return len(seen)
}
